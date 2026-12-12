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
	"sync/atomic"
	"testing"
	"time"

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

func TestComposerVersionCacheStatKeyInvalidationAndLiveRemote(t *testing.T) {
	tmp := t.TempDir()
	paths := platform.NewPaths(filepath.Join(tmp, "yawps"))
	store := platform.NewMemoryEnvStore()
	env := platform.NewEnvManager(store)
	junctions := platform.NewDefaultJunctionOps()

	reg := runtime.NewRegistry(paths, env, junctions)
	phpEng := php.NewEngine(paths, env, junctions)
	reg.RegisterEngine(phpEng)

	// Install two PHP versions so switching changes activePhpExecutablePath
	php1Dir := filepath.Join(paths.EngineVersionsDir("php"), "php-8.4.5-nts-x64")
	php2Dir := filepath.Join(paths.EngineVersionsDir("php"), "php-8.3.10-nts-x64")
	for _, dir := range []string{php1Dir, php2Dir} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "php.exe"), []byte("exe"), 0755); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := phpEng.Switch("php-8.4.5-nts-x64"); err != nil {
		t.Fatal(err)
	}

	if err := paths.EnsureToolDirs("composer"); err != nil {
		t.Fatal(err)
	}
	pharPath := filepath.Join(paths.ToolBinDir("composer"), "composer.phar")
	if err := os.WriteFile(pharPath, []byte("phar-v1"), 0644); err != nil {
		t.Fatal(err)
	}
	fixedTime := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
	if err := os.Chtimes(pharPath, fixedTime, fixedTime); err != nil {
		t.Fatal(err)
	}

	var versionEndpointHits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/versions":
			hit := versionEndpointHits.Add(1)
			ver := fmt.Sprintf("2.8.%d", 4+hit)
			_, _ = w.Write([]byte(fmt.Sprintf(`{"stable":[{"version":%q,"path":"/download/latest/composer.phar"}]}`, ver)))
		case "/download/latest/composer.phar":
			_, _ = w.Write([]byte("phar-v1"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	var cmdCalls atomic.Int32
	var mu sync.Mutex
	var versionOutput = `\x1b[32mComposer version 2.8.5 2026-01-01\x1b[0m\n`
	var createdCmds []*exec.Cmd

	compTool := NewTool(reg)
	reg.RegisterTool(compTool)
	compTool.SetTestSeams(
		srv.URL+"/versions",
		srv.URL,
		srv.Client(),
		func(k string) string {
			if k == "USERPROFILE" {
				return filepath.Join(tmp, "home")
			}
			return ""
		},
		func(string) (string, error) { return "", exec.ErrNotFound },
		func(name string, args ...string) *exec.Cmd {
			cmdCalls.Add(1)
			mu.Lock()
			out := versionOutput
			mu.Unlock()
			cmd := exec.Command("sh", "-c", fmt.Sprintf("printf '%s'", out))
			mu.Lock()
			createdCmds = append(createdCmds, cmd)
			mu.Unlock()
			return cmd
		},
	)

	// 1. Summary() probes once and sets active PHP + Composer PATH
	sum1 := compTool.Summary(reg)
	if sum1.Version != "2.8.5" {
		t.Fatalf("expected Summary version 2.8.5, got %q", sum1.Version)
	}
	if got := cmdCalls.Load(); got != 1 {
		t.Fatalf("expected 1 probe call after Summary, got %d", got)
	}
	mu.Lock()
	firstEnv := strings.Join(createdCmds[0].Env, "\n")
	mu.Unlock()
	expectedPathPrefix := "PATH=" + paths.EngineCurrentLink("php") + ";" + compTool.BinDir() + ";"
	if !strings.Contains(firstEnv, expectedPathPrefix) {
		t.Fatalf("expected Summary cmd.Env to include %q, got env:\n%s", expectedPathPrefix, firstEnv)
	}

	// 2. GetStatus() hits stat cache (zero new subprocesses) while still querying remote /versions live
	st1, err := compTool.GetStatus()
	if err != nil {
		t.Fatalf("GetStatus failed: %v", err)
	}
	if st1.Version != "2.8.5" || st1.ReleaseDate != "2026-01-01" {
		t.Fatalf("unexpected GetStatus version/date: %+v", st1)
	}
	if got := cmdCalls.Load(); got != 1 {
		t.Fatalf("expected GetStatus to reuse cached version (1 probe), got %d", got)
	}
	if hits := versionEndpointHits.Load(); hits != 1 {
		t.Fatalf("expected 1 live /versions HTTP fetch, got %d", hits)
	}

	// 3. Second GetStatus() again reuses local version cache AND fetches /versions live (Option 2C excluded)
	st2, err := compTool.GetStatus()
	if err != nil {
		t.Fatalf("second GetStatus failed: %v", err)
	}
	if st2.LatestVersion != "2.8.6" {
		t.Fatalf("expected live FetchLatestVersion on repeat GetStatus (2.8.6), got %q", st2.LatestVersion)
	}
	if got := cmdCalls.Load(); got != 1 {
		t.Fatalf("expected second GetStatus to reuse cached version (1 probe), got %d", got)
	}
	if hits := versionEndpointHits.Load(); hits != 2 {
		t.Fatalf("expected 2 live /versions HTTP fetches across 2 GetStatus calls, got %d", hits)
	}

	// 4. Stat change (mtime or size) invalidates cache automatically
	mu.Lock()
	versionOutput = `\x1b[32mComposer version 2.8.6 2026-02-01\x1b[0m\n`
	mu.Unlock()
	if err := os.WriteFile(pharPath, []byte("phar-v2-longer"), 0644); err != nil {
		t.Fatal(err)
	}
	sum2 := compTool.Summary(reg)
	if sum2.Version != "2.8.6" {
		t.Fatalf("expected cache miss after phar stat change -> 2.8.6, got %q", sum2.Version)
	}
	if got := cmdCalls.Load(); got != 2 {
		t.Fatalf("expected 2 probe calls after phar stat change, got %d", got)
	}

	// 5. Switching active PHP invalidates cache automatically
	if _, err := phpEng.Switch("php-8.3.10-nts-x64"); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	versionOutput = `\x1b[32mComposer version 2.8.7 2026-03-01\x1b[0m\n`
	mu.Unlock()
	sum3 := compTool.Summary(reg)
	if sum3.Version != "2.8.7" {
		t.Fatalf("expected cache miss after PHP switch -> 2.8.7, got %q", sum3.Version)
	}
	if got := cmdCalls.Load(); got != 3 {
		t.Fatalf("expected 3 probe calls after PHP switch, got %d", got)
	}

	// 6. Install() explicitly invalidates cache even if phar retains identical size/mtime
	if err := os.Chtimes(pharPath, fixedTime, fixedTime); err != nil {
		t.Fatal(err)
	}
	beforeInstall := cmdCalls.Load()
	if _, err := compTool.Install(nil); err != nil {
		t.Fatalf("Install failed: %v", err)
	}
	// Restore exact original phar size and mtime to prove explicit invalidation works independently of stat
	if err := os.WriteFile(pharPath, []byte("phar-v1"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(pharPath, fixedTime, fixedTime); err != nil {
		t.Fatal(err)
	}
	afterInstall := cmdCalls.Load() // Install ran 1 --version verification command
	if afterInstall != beforeInstall+1 {
		t.Fatalf("expected Install to invoke 1 verification command, got delta %d", afterInstall-beforeInstall)
	}
	_ = compTool.Summary(reg)
	if cmdCalls.Load() != afterInstall+1 {
		t.Fatalf("expected Summary after Install to bypass invalidated cache")
	}

	// 7. Update() explicitly invalidates cache (preserve phar size/mtime)
	beforeUpdate := cmdCalls.Load()
	if _, err := compTool.Update(nil); err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	afterUpdate := cmdCalls.Load()
	if afterUpdate <= beforeUpdate {
		t.Fatalf("expected Update to execute install verification")
	}
	_ = compTool.Summary(reg)
	if cmdCalls.Load() != afterUpdate+1 {
		t.Fatalf("expected Summary after Update to bypass invalidated cache")
	}

	// 8. Uninstall() explicitly invalidates cache
	if _, err := compTool.Uninstall(ComposerUninstallOptions{RemoveBin: true}); err != nil {
		t.Fatalf("Uninstall failed: %v", err)
	}
	if err := os.MkdirAll(compTool.BinDir(), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pharPath, []byte("phar-v1"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(pharPath, fixedTime, fixedTime); err != nil {
		t.Fatal(err)
	}
	beforeSummaryAfterUninstall := cmdCalls.Load()
	_ = compTool.Summary(reg)
	if cmdCalls.Load() != beforeSummaryAfterUninstall+1 {
		t.Fatalf("expected Summary after Uninstall to bypass invalidated cache")
	}
}

func TestComposerNoCacheOnFailedProbeAndBatOnlyExternalInstall(t *testing.T) {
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
	pharPath := filepath.Join(paths.ToolBinDir("composer"), "composer.phar")
	_ = os.WriteFile(pharPath, []byte("phar"), 0644)

	var calls atomic.Int32
	var shouldFail atomic.Bool
	shouldFail.Store(true)

	compTool := NewTool(reg)
	reg.RegisterTool(compTool)
	compTool.SetTestSeams("", "", nil, func(string) string { return tmp }, func(string) (string, error) {
		return "", exec.ErrNotFound
	}, func(name string, args ...string) *exec.Cmd {
		calls.Add(1)
		if shouldFail.Load() {
			return exec.Command("sh", "-c", "exit 1")
		}
		return exec.Command("sh", "-c", "printf 'Composer version 2.8.9 2026-04-01\\n'")
	})

	// Failed probe must not be cached
	sumFail := compTool.Summary(reg)
	if sumFail.Version != "" {
		t.Fatalf("expected empty version on failed probe, got %q", sumFail.Version)
	}
	shouldFail.Store(false)
	sumRecovered := compTool.Summary(reg)
	if sumRecovered.Version != "2.8.9" {
		t.Fatalf("expected recovery probe to return 2.8.9, got %q", sumRecovered.Version)
	}
	if calls.Load() != 2 {
		t.Fatalf("expected 2 probe invocations when first probe failed, got %d", calls.Load())
	}

	// Bat-only external install (no composer.phar) must bypass cache
	_ = os.Remove(pharPath)
	extDir := filepath.Join(tmp, "external")
	_ = os.MkdirAll(extDir, 0755)
	extBat := filepath.Join(extDir, "composer.bat")
	_ = os.WriteFile(extBat, []byte("@echo off\r\n"), 0755)

	calls.Store(0)
	compTool.SetTestSeams("", "", nil, nil, func(name string) (string, error) {
		if name == "composer.bat" {
			return extBat, nil
		}
		return "", exec.ErrNotFound
	}, nil)

	s1 := compTool.Summary(reg)
	s2 := compTool.Summary(reg)
	if s1.Version != "2.8.9" || s2.Version != "2.8.9" {
		t.Fatalf("expected bat-only external probes to parse 2.8.9, got %q and %q", s1.Version, s2.Version)
	}
	if calls.Load() != 2 {
		t.Fatalf("expected bat-only external Composer to bypass cache (2 calls), got %d", calls.Load())
	}
}
