package composer

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"yawps/pkg/engines/php"
	"yawps/pkg/platform"
	"yawps/pkg/runtime"
)

func TestComposerDependencyGateInstallShimAndUninstallCache(t *testing.T) {
	tmp := t.TempDir()
	paths := platform.NewPaths(filepath.Join(tmp, "yawps"))
	store := platform.NewMemoryEnvStore()
	env := platform.NewEnvManager(store)
	junctions := platform.NewDefaultJunctionOps()

	reg := runtime.NewRegistry(paths, env, junctions)
	phpEng := php.NewEngine(paths, env, junctions)
	reg.RegisterEngine(phpEng)

	compTool := NewTool(reg)
	reg.RegisterTool(compTool)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/versions":
			_, _ = w.Write([]byte(`{"stable":[{"version":"2.8.5","path":"/download/2.8.5/composer.phar"}]}`))
		case "/download/2.8.5/composer.phar":
			_, _ = w.Write([]byte("fake-phar"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	homeDir := filepath.Join(tmp, "userhome")
	localAppData := filepath.Join(tmp, "localappdata")
	envFn := func(k string) string {
		switch k {
		case "USERPROFILE":
			return homeDir
		case "LOCALAPPDATA":
			return localAppData
		case "PATH":
			return ""
		}
		return ""
	}
	compTool.SetTestSeams(
		srv.URL+"/versions",
		srv.URL,
		srv.Client(),
		envFn,
		func(string) (string, error) { return "", exec.ErrNotFound },
		func(name string, args ...string) *exec.Cmd {
			return exec.Command("sh", "-c", "printf '\\x1b[32mComposer version 2.8.5 2026-01-01\\x1b[0m\\n'")
		},
	)

	// 1. Install must refuse when no PHP version is active
	if _, err := compTool.Install(nil); err == nil {
		t.Fatal("expected Composer Install to fail when PHP is not active")
	}

	// Install dummy PHP and switch active, then disable PHP -> still fails
	phpDir := filepath.Join(paths.EngineVersionsDir("php"), "php-8.4.5-nts-x64")
	if err := os.MkdirAll(phpDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(phpDir, "php.exe"), []byte("exe"), 0755); err != nil {
		t.Fatal(err)
	}
	if _, err := phpEng.Switch("php-8.4.5-nts-x64"); err != nil {
		t.Fatal(err)
	}
	if err := phpEng.Disable(); err != nil {
		t.Fatal(err)
	}
	if _, err := compTool.Install(nil); err == nil {
		t.Fatal("expected Composer Install to fail when PHP is disabled")
	}

	// Enable PHP -> Install succeeds under tools/composer/bin/ with fixed POSIX shim
	if err := phpEng.Enable(); err != nil {
		t.Fatal(err)
	}
	res, err := compTool.Install(nil)
	if err != nil || !res.Success {
		t.Fatalf("expected Composer Install to succeed, res=%+v err=%v", res, err)
	}

	shBytes, err := os.ReadFile(filepath.Join(compTool.BinDir(), "composer"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(shBytes), `php "$(dirname -- "$0")/composer.phar" "$@"`) {
		t.Fatalf("expected POSIX shim to invoke php explicitly, got %q", string(shBytes))
	}

	// Status should parse ANSI-stripped version and dependencySatisfied=true
	st, err := compTool.GetStatus()
	if err != nil || !st.Installed || st.Version != "2.8.5" || !st.DependencySatisfied || !st.IsYawpsManaged {
		t.Fatalf("unexpected ComposerStatus: %+v err=%v", st, err)
	}

	// Uninstall with CleanCache=true when cache dirs do not exist -> CacheDeleted must be false!
	uRes, err := compTool.Uninstall(ComposerUninstallOptions{
		RemoveBin:      true,
		RemoveFromPath: true,
		CleanCache:     true,
	})
	if err != nil || uRes.CacheDeleted {
		t.Fatalf("expected CacheDeleted=false when no cache dir existed, got %+v err=%v", uRes, err)
	}
}

func TestComposerGlobalPackagesStringArrayAndDeterministicSort(t *testing.T) {
	tmp := t.TempDir()
	paths := platform.NewPaths(filepath.Join(tmp, "yawps"))
	if err := paths.EnsureToolDirs("composer"); err != nil {
		t.Fatal(err)
	}
	// Create dummy phar so FindExecutable returns managed composer
	if err := os.WriteFile(filepath.Join(paths.ToolBinDir("composer"), "composer.phar"), []byte("phar"), 0644); err != nil {
		t.Fatal(err)
	}

	compHome := filepath.Join(tmp, "composer-home")
	if err := os.MkdirAll(compHome, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(compHome, "composer.lock"), []byte(`{
		"packages": [
			{"name":"zeta/pkg","version":"v1.0.0","license":"MIT","bin":"bin/zeta"},
			{"name":"alpha/tool","version":"v2.1.0","license":["BSD-3-Clause"],"bin":["bin/alpha","bin/alpha2"]}
		]
	}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(compHome, "composer.json"), []byte(`{
		"require": {
			"beta/pending": "^1.0",
			"alpha/tool": "^2.0"
		}
	}`), 0644); err != nil {
		t.Fatal(err)
	}

	reg := runtime.NewRegistry(paths, platform.NewEnvManager(platform.NewMemoryEnvStore()), platform.NewDefaultJunctionOps())
	compTool := NewTool(reg)
	compTool.SetTestSeams("", "", nil, func(k string) string {
		if k == "COMPOSER_HOME" {
			return compHome
		}
		return ""
	}, nil, nil)

	pkgs, err := compTool.GetGlobalPackages()
	if err != nil || len(pkgs) != 3 {
		t.Fatalf("GetGlobalPackages = %d items, err=%v", len(pkgs), err)
	}
	if pkgs[0].Name != "alpha/tool" || pkgs[1].Name != "beta/pending" || pkgs[2].Name != "zeta/pkg" {
		t.Fatalf("expected alphabetical deterministic order, got %v, %v, %v", pkgs[0].Name, pkgs[1].Name, pkgs[2].Name)
	}
	if pkgs[2].License[0] != "MIT" || pkgs[2].Binaries[0] != "zeta" {
		t.Fatalf("expected string license/bin parsed cleanly, got %+v", pkgs[2])
	}
	if pkgs[1].Version != "(Not installed)" || pkgs[1].License == nil || pkgs[1].Binaries == nil {
		t.Fatalf("expected unlocked non-nil slices on beta/pending, got %+v", pkgs[1])
	}
}

func TestComposerRunCommandRaceFreeStreaming(t *testing.T) {
	tmp := t.TempDir()
	paths := platform.NewPaths(filepath.Join(tmp, "yawps"))
	env := platform.NewEnvManager(platform.NewMemoryEnvStore())
	reg := runtime.NewRegistry(paths, env, platform.NewDefaultJunctionOps())
	phpEng := php.NewEngine(paths, env, platform.NewDefaultJunctionOps())
	reg.RegisterEngine(phpEng)

	phpDir := filepath.Join(paths.EngineVersionsDir("php"), "php-8.4.5-nts-x64")
	_ = os.MkdirAll(phpDir, 0755)
	_ = os.WriteFile(filepath.Join(phpDir, "php.exe"), []byte("exe"), 0755)
	_, _ = phpEng.Switch("php-8.4.5-nts-x64")

	_ = paths.EnsureToolDirs("composer")
	_ = os.WriteFile(filepath.Join(paths.ToolBinDir("composer"), "composer.phar"), []byte("phar"), 0644)

	compTool := NewTool(reg)
	compTool.SetTestSeams("", "", nil, func(string) string { return tmp }, nil, func(name string, args ...string) *exec.Cmd {
		script := ""
		for i := 0; i < 40; i++ {
			script += fmt.Sprintf("echo out-%d; echo err-%d >&2;", i, i)
		}
		return exec.Command("sh", "-c", script)
	})

	var mu sync.Mutex
	var lines []string
	res, err := compTool.InstallGlobalPackage("laravel/installer", "^5.0", func(line string) {
		mu.Lock()
		lines = append(lines, line)
		mu.Unlock()
	})
	if err != nil || !res.Success {
		t.Fatalf("RunCommand failed: res=%+v err=%v", res, err)
	}
	if len(lines) != 80 {
		t.Fatalf("expected all 80 stdout+stderr lines drained before Wait, got %d", len(lines))
	}
}
