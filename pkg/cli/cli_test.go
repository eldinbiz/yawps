package cli

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"

	"yawps/pkg/engines/golang"
	"yawps/pkg/engines/nodejs"
	"yawps/pkg/engines/php"
	"yawps/pkg/platform"
	rt "yawps/pkg/runtime"
	"yawps/pkg/tools/composer"
	"yawps/pkg/tools/pkgman"
)

func newTestCLI(t *testing.T) (*Runner, *bytes.Buffer, *bytes.Buffer, *rt.Registry, *php.Engine) {
	t.Helper()
	tmp := t.TempDir()
	paths := platform.NewPaths(tmp)
	store := platform.NewMemoryEnvStore()
	env := platform.NewEnvManager(store)
	junctions := platform.NewDefaultJunctionOps()

	reg := rt.NewRegistry(paths, env, junctions)
	phpEng := php.NewEngine(paths, env, junctions)
	goEng := golang.NewEngine(paths, env, junctions)
	nodeEng := nodejs.NewEngine(paths, env, junctions)
	comp := composer.NewTool(reg)
	pkgmanTool := pkgman.NewTool(reg)
	reg.RegisterEngine(phpEng)
	reg.RegisterEngine(goEng)
	reg.RegisterEngine(nodeEng)
	reg.RegisterTool(comp)
	reg.RegisterTool(pkgmanTool)

	var outBuf, errBuf bytes.Buffer
	runner := &Runner{
		Reg:    reg,
		Php:    phpEng,
		Go:     goEng,
		Node:   nodeEng,
		Comp:   comp,
		Pkgman: pkgmanTool,
		Stdout: &outBuf,
		Stderr: &errBuf,
		Stdin:  strings.NewReader(""),
		IsTTY:  func() bool { return false },
	}
	return runner, &outBuf, &errBuf, reg, phpEng
}

func TestCLIGuiVersionHelpAndLegacyRejection(t *testing.T) {
	runner, out, errBuf, _, _ := newTestCLI(t)

	if handled, code := runner.Run(nil); handled || code != 0 {
		t.Fatalf("expected empty args to launch GUI, got handled=%v code=%d", handled, code)
	}
	if handled, code := runner.Run([]string{"gui"}); handled || code != 0 {
		t.Fatalf("expected gui subcommand to launch GUI, got handled=%v code=%d", handled, code)
	}

	handled, code := runner.Run([]string{"--version"})
	if !handled || code != 0 || !strings.Contains(out.String(), AppBanner) {
		t.Fatalf("unexpected --version output: handled=%v code=%d out=%q", handled, code, out.String())
	}

	// Bare legacy PHP commands must reject with exit code 1 and yawps php hint
	for _, legacy := range [][]string{{"list"}, {"install", "8.3"}, {"use", "8.3"}, {"ext", "list"}, {"env", "check"}} {
		out.Reset()
		errBuf.Reset()
		handled, code = runner.Run(legacy)
		if !handled || code != 1 {
			t.Fatalf("expected exit 1 for legacy cmd %v, got handled=%v code=%d", legacy, handled, code)
		}
		if !strings.Contains(errBuf.String(), "yawps php "+legacy[0]) {
			t.Fatalf("expected migration hint in stderr for %v, got %q", legacy, errBuf.String())
		}
	}

	// Unknown command returns exit 1
	errBuf.Reset()
	if _, code := runner.Run([]string{"bogus"}); code != 1 {
		t.Fatalf("expected exit 1 for unknown command, got %d", code)
	}
}

func TestCLIStatusPhpEnableDisableCacheAndListRemoteFlags(t *testing.T) {
	runner, out, errBuf, reg, phpEng := newTestCLI(t)
	paths := reg.Paths()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{
			"8.3": {
				"version": "8.3.36",
				"ts-vs16-x86": { "zip": { "path": "php-8.3.36-Win32-vs16-x86.zip", "size": "25 MB" } },
				"nts-vs16-x64": { "zip": { "path": "php-8.3.36-nts-Win32-vs16-x64.zip", "size": "28 MB" } }
			}
		}`))
	}))
	defer srv.Close()
	phpEng.SetEndpointsForTesting(srv.URL, srv.URL+"/", srv.Client())

	// Seed installed PHP + cached zips
	vDir := filepath.Join(paths.EngineVersionsDir("php"), "php-8.3.10-nts-x64")
	_ = os.MkdirAll(vDir, 0755)
	_ = os.WriteFile(filepath.Join(vDir, "php.exe"), []byte("exe"), 0755)
	_ = os.WriteFile(filepath.Join(vDir, "php.ini"), []byte("extension_dir = \"ext\"\r\n;extension=curl\r\n"), 0644)
	_ = os.MkdirAll(paths.EngineDownloadsDir("php"), 0755)
	_ = os.WriteFile(filepath.Join(paths.EngineDownloadsDir("php"), "php-8.3.10.zip"), []byte("1"), 0644)
	_ = os.WriteFile(filepath.Join(paths.EngineDownloadsDir("php"), "php-8.4.5.zip"), []byte("2"), 0644)

	if _, code := runner.Run([]string{"php", "use", "8.3"}); code != 0 {
		t.Fatalf("php use failed: %s", errBuf.String())
	}

	out.Reset()
	if _, code := runner.Run([]string{"status"}); code != 0 {
		t.Fatalf("status failed: %s", errBuf.String())
	}
	if !strings.Contains(out.String(), "php-8.3.10-nts-x64") || !strings.Contains(out.String(), "composer") {
		t.Fatalf("unexpected status output:\n%s", out.String())
	}

	// list-remote --ts --x86 prints accurate TS x86 header (not TS x64)
	out.Reset()
	if _, code := runner.Run([]string{"php", "list-remote", "--ts", "--x86"}); code != 0 {
		t.Fatalf("list-remote failed: %s", errBuf.String())
	}
	if !strings.Contains(out.String(), "TS x86") {
		t.Fatalf("expected accurate TS x86 summary in output:\n%s", out.String())
	}

	// php disable & php enable preserve installed versions
	if _, code := runner.Run([]string{"php", "disable"}); code != 0 {
		t.Fatalf("php disable failed: %s", errBuf.String())
	}
	if phpEng.GetCurrent() != nil || len(phpEng.ListInstalled()) != 1 {
		t.Fatal("expected current nil and installed version preserved after disable")
	}
	if _, code := runner.Run([]string{"php", "enable"}); code != 0 {
		t.Fatalf("php enable failed: %s", errBuf.String())
	}
	if phpEng.GetCurrent() == nil {
		t.Fatal("expected active version restored after php enable")
	}

	// php cache clean <version> filters accurately
	if _, code := runner.Run([]string{"php", "cache", "clean", "8.3.10"}); code != 0 {
		t.Fatalf("cache clean failed: %s", errBuf.String())
	}
	if _, err := os.Stat(filepath.Join(paths.EngineDownloadsDir("php"), "php-8.4.5.zip")); err != nil {
		t.Fatal("expected 8.4.5 archive preserved when cleaning 8.3.10")
	}

	// Missing arg in install/use/composer require exits 1
	if _, code := runner.Run([]string{"php", "install"}); code != 1 {
		t.Fatalf("expected exit 1 on missing php install arg, got %d", code)
	}
	if _, code := runner.Run([]string{"composer", "require"}); code != 1 {
		t.Fatalf("expected exit 1 on missing composer require arg, got %d", code)
	}
}

func TestCLIGoCommandsAndStatus(t *testing.T) {
	runner, out, errBuf, reg, _ := newTestCLI(t)
	goEng := runner.Go.(*golang.Engine)
	paths := reg.Paths()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[
			{
				"version": "go1.25rc1",
				"stable": false,
				"files": [
					{"filename": "go1.25rc1.windows-amd64.zip", "os": "windows", "arch": "amd64", "sha256": "rc", "size": 71000000, "kind": "archive"}
				]
			},
			{
				"version": "go1.24.2",
				"stable": true,
				"files": [
					{"filename": "go1.24.2.windows-amd64.zip", "os": "windows", "arch": "amd64", "sha256": "s1", "size": 75000000, "kind": "archive"},
					{"filename": "go1.24.2.windows-arm64.zip", "os": "windows", "arch": "arm64", "sha256": "", "size": 72000000, "kind": "archive"}
				]
			}
		]`))
	}))
	defer srv.Close()
	goEng.SetEndpointsForTesting(srv.URL+"/dl/", srv.URL+"/", srv.URL+"/", srv.Client())

	// Seed installed Go versions + cached zips
	for _, id := range []string{"go-1.23.6-amd64", "go-1.24.2-amd64"} {
		binDir := filepath.Join(paths.EngineVersionsDir("go"), id, "bin")
		_ = os.MkdirAll(binDir, 0755)
		_ = os.WriteFile(filepath.Join(binDir, "go.exe"), []byte("exe"), 0755)
	}
	_ = os.MkdirAll(paths.EngineDownloadsDir("go"), 0755)
	_ = os.WriteFile(filepath.Join(paths.EngineDownloadsDir("go"), "go1.23.6.windows-amd64.zip"), []byte("1"), 0644)
	_ = os.WriteFile(filepath.Join(paths.EngineDownloadsDir("go"), "go1.24.2.windows-amd64.zip"), []byte("2"), 0644)

	// yawps --help includes go commands
	out.Reset()
	if _, code := runner.Run([]string{"--help"}); code != 0 || !strings.Contains(out.String(), "go list-remote") {
		t.Fatalf("expected --help to include go commands, got code=%d out=%q", code, out.String())
	}

	// yawps go use + status
	if _, code := runner.Run([]string{"go", "use", "1.24"}); code != 0 {
		t.Fatalf("go use failed: %s", errBuf.String())
	}
	out.Reset()
	if _, code := runner.Run([]string{"status"}); code != 0 {
		t.Fatalf("status failed: %s", errBuf.String())
	}
	if !strings.Contains(out.String(), "go") || !strings.Contains(out.String(), "go-1.24.2-amd64") {
		t.Fatalf("expected active Go in yawps status, got:\n%s", out.String())
	}

	// yawps go list
	out.Reset()
	if _, code := runner.Run([]string{"go", "list"}); code != 0 || !strings.Contains(out.String(), "go-1.24.2-amd64") {
		t.Fatalf("go list failed: code=%d out=%q", code, out.String())
	}

	// yawps go list-remote defaults to stable amd64, --unstable/--all includes pre-releases, --arm64 filters arm64
	out.Reset()
	if _, code := runner.Run([]string{"go", "list-remote"}); code != 0 {
		t.Fatalf("go list-remote failed: %s", errBuf.String())
	}
	if strings.Contains(out.String(), "1.25rc1") || !strings.Contains(out.String(), "go-1.24.2-amd64") || !strings.Contains(out.String(), "[installed]") {
		t.Fatalf("unexpected default stable list-remote output:\n%s", out.String())
	}

	out.Reset()
	if _, code := runner.Run([]string{"go", "list-remote", "--all"}); code != 0 {
		t.Fatalf("go list-remote --all failed: %s", errBuf.String())
	}
	if !strings.Contains(out.String(), "go-1.25rc1-amd64") {
		t.Fatalf("expected 1.25rc1 under --all, got:\n%s", out.String())
	}

	out.Reset()
	if _, code := runner.Run([]string{"go", "list-remote", "--arm64"}); code != 0 {
		t.Fatalf("go list-remote --arm64 failed: %s", errBuf.String())
	}
	if !strings.Contains(out.String(), "go-1.24.2-arm64") || strings.Contains(out.String(), "go-1.24.2-amd64") {
		t.Fatalf("expected arm64-only output, got:\n%s", out.String())
	}

	// yawps go env check displays PathEntry, GOROOT, and GOPATH
	out.Reset()
	if _, code := runner.Run([]string{"go", "env", "check"}); code != 0 {
		t.Fatalf("go env check failed: %s", errBuf.String())
	}
	if !strings.Contains(out.String(), "PATH Entry:") || !strings.Contains(out.String(), "GOROOT") || !strings.Contains(out.String(), "GOPATH") {
		t.Fatalf("expected PATH Entry, GOROOT, and GOPATH in go env check:\n%s", out.String())
	}

	// yawps go disable & enable
	if _, code := runner.Run([]string{"go", "disable"}); code != 0 {
		t.Fatalf("go disable failed: %s", errBuf.String())
	}
	if goEng.GetCurrent() != nil || len(goEng.ListInstalled()) != 2 {
		t.Fatal("expected current nil and installed versions preserved after go disable")
	}
	if _, code := runner.Run([]string{"go", "enable"}); code != 0 {
		t.Fatalf("go enable failed: %s", errBuf.String())
	}
	if cur := goEng.GetCurrent(); cur == nil || cur.ID != "go-1.24.2-amd64" {
		t.Fatalf("expected restored 1.24.2 after go enable, got %+v", cur)
	}

	// yawps go cache clean <version>
	if _, code := runner.Run([]string{"go", "cache", "clean", "1.23.6"}); code != 0 {
		t.Fatalf("go cache clean failed: %s", errBuf.String())
	}
	if _, err := os.Stat(filepath.Join(paths.EngineDownloadsDir("go"), "go1.24.2.windows-amd64.zip")); err != nil {
		t.Fatal("expected 1.24.2 archive preserved when cleaning 1.23.6")
	}

	// yawps go uninstall with -y
	if _, code := runner.Run([]string{"go", "uninstall", "1.23.6", "-y"}); code != 0 {
		t.Fatalf("go uninstall failed: %s", errBuf.String())
	}
	if len(goEng.ListInstalled()) != 1 {
		t.Fatalf("expected 1 remaining installed version, got %d", len(goEng.ListInstalled()))
	}

	// Missing / invalid Go arguments exit 1
	for _, badArgs := range [][]string{
		{"go"},
		{"go", "bogus"},
		{"go", "install"},
		{"go", "install", "1.24", "--arch", "mips"},
		{"go", "list-remote", "--bogus"},
		{"go", "use"},
		{"go", "env", "bogus"},
		{"go", "cache"},
		{"go", "uninstall"},
	} {
		errBuf.Reset()
		if _, code := runner.Run(badArgs); code != 1 {
			t.Fatalf("expected exit 1 for %v, got %d", badArgs, code)
		}
	}
}

func TestCLIGoConfigSubcommands(t *testing.T) {
	runner, out, errBuf, reg, _ := newTestCLI(t)
	goEng := runner.Go.(*golang.Engine)
	paths := reg.Paths()

	// When Go is inactive, yawps go config fails clearly with exit 1
	errBuf.Reset()
	if _, code := runner.Run([]string{"go", "config"}); code != 1 {
		t.Fatalf("expected exit 1 when Go is inactive, got %d", code)
	}

	binDir := filepath.Join(paths.EngineVersionsDir("go"), "go-1.24.2-amd64", "bin")
	_ = os.MkdirAll(binDir, 0755)
	_ = os.WriteFile(filepath.Join(binDir, "go.exe"), []byte("exe"), 0755)
	if _, err := goEng.Switch("1.24.2"); err != nil {
		t.Fatal(err)
	}

	// Wire HKCU + HKLM overrides via env manager store?Wait: newTestCLI uses MemoryEnvStore attached to reg/goEng
	// Add HKCU override on GOPROXY and HKLM override on GOMODCACHE via go.env hooks + env manager
	envState := map[string]string{
		"GOENV":       filepath.Join(paths.BaseDir, "go-env"),
		"GOROOT":      goEng.CurrentLink(),
		"GOPATH":      `C:\Users\dev\go`,
		"GOBIN":       "",
		"GOMODCACHE":  `C:\Users\dev\go\pkg\mod`,
		"GOPROXY":     "https://user-override.example,direct",
		"GOPRIVATE":   "",
		"CGO_ENABLED": "1",
		"GOTOOLCHAIN": "auto",
		"GOCACHE":     `C:\Users\dev\AppData\Local\go-build`,
	}
	processEnv := map[string]string{
		"GOPROXY": "https://user-override.example,direct",
	}

	goEng.SetSettingsHooksForTesting(
		func(exePath string, envOverrides map[string]string, unsetKeys []string, args ...string) ([]byte, []byte, error) {
			if len(args) >= 2 && args[0] == "env" && args[1] == "-json" {
				if len(args) == 3 && args[2] == "-changed" {
					return []byte(`{"GOTOOLCHAIN":"auto"}`), nil, nil
				}
				var b strings.Builder
				b.WriteString("{")
				first := true
				for k, v := range envState {
					if !first {
						b.WriteString(",")
					}
					first = false
					esc := strings.ReplaceAll(v, `\`, `\\`)
					b.WriteString(`"` + k + `":"` + esc + `"`)
				}
				b.WriteString("}")
				return []byte(b.String()), nil, nil
			}
			if len(args) >= 2 && args[0] == "env" && args[1] == "-w" {
				for _, kv := range args[2:] {
					k, v, ok := strings.Cut(kv, "=")
					if ok {
						envState[k] = v
					}
				}
				return nil, nil, nil
			}
			if len(args) >= 2 && args[0] == "env" && args[1] == "-u" {
				for _, k := range args[2:] {
					envState[k] = ""
				}
				return nil, nil, nil
			}
			return nil, nil, nil
		},
		func(key string) (string, bool) {
			v, ok := processEnv[key]
			return v, ok
		},
		func(key string) error {
			delete(processEnv, key)
			return nil
		},
	)

	// Set HKCU GOPROXY & HKLM GOMODCACHE through env manager store
	store := reg.Env().Store.(*platform.MemoryEnvStore)
	store.Vars["GOPROXY"] = "https://user-override.example,direct"
	store.SystemVars["GOMODCACHE"] = `D:\SysCache`

	// yawps go config list (curated) & list --all
	out.Reset()
	if _, code := runner.Run([]string{"go", "config"}); code != 0 {
		t.Fatalf("go config failed: %s", errBuf.String())
	}
	if !strings.Contains(out.String(), "GOTOOLCHAIN") || strings.Contains(out.String(), "GOCACHE") || !strings.Contains(out.String(), "User Env (HKCU)") {
		t.Fatalf("unexpected curated go config output:\n%s", out.String())
	}

	out.Reset()
	if _, code := runner.Run([]string{"go", "config", "list", "--all"}); code != 0 || !strings.Contains(out.String(), "GOCACHE") {
		t.Fatalf("expected GOCACHE in --all output, code=%d out:\n%s", code, out.String())
	}

	// get
	out.Reset()
	if _, code := runner.Run([]string{"go", "config", "get", "GOPROXY"}); code != 0 || !strings.Contains(out.String(), "https://user-override.example,direct") {
		t.Fatalf("go config get GOPROXY failed: code=%d out=%q", code, out.String())
	}
	if _, code := runner.Run([]string{"go", "config", "get", "NO_SUCH_KEY"}); code != 1 {
		t.Fatalf("expected exit 1 on unknown key, got %d", code)
	}

	// set (two-arg & KEY=VAL) + unset
	if _, code := runner.Run([]string{"go", "config", "set", "GOTOOLCHAIN", "local"}); code != 0 {
		t.Fatalf("go config set GOTOOLCHAIN failed: %s", errBuf.String())
	}
	if envState["GOTOOLCHAIN"] != "local" {
		t.Fatalf("expected GOTOOLCHAIN=local, got %q", envState["GOTOOLCHAIN"])
	}
	if _, code := runner.Run([]string{"go", "config", "set", "GOPRIVATE=github.com/acme/*"}); code != 0 || envState["GOPRIVATE"] != "github.com/acme/*" {
		t.Fatalf("go config set KEY=VAL failed: %s", errBuf.String())
	}
	if _, code := runner.Run([]string{"go", "config", "unset", "GOPRIVATE"}); code != 0 || envState["GOPRIVATE"] != "" {
		t.Fatalf("go config unset failed: %s", errBuf.String())
	}

	// Protected keys exit 1
	for _, bad := range [][]string{
		{"go", "config", "set", "GOROOT", `C:\other`},
		{"go", "config", "unset", "GOENV"},
		{"go", "config", "set", "GOPROXY", "direct"},             // blocked by HKCU override
		{"go", "config", "migrate-override", "GOMODCACHE", "-y"}, // HKLM only -> error
		{"go", "config", "bogus"},
	} {
		errBuf.Reset()
		if _, code := runner.Run(bad); code != 1 {
			t.Fatalf("expected exit 1 for %v, got %d", bad, code)
		}
	}

	// Interactive TTY decline cancels without removing HKCU GOPROXY
	runner.IsTTY = func() bool { return true }
	runner.Stdin = strings.NewReader("n\n")
	out.Reset()
	if _, code := runner.Run([]string{"go", "config", "migrate-override", "GOPROXY"}); code != 0 {
		t.Fatalf("expected decline to exit 0, got %d (%s)", code, errBuf.String())
	}
	if _, ok, _ := reg.Env().GetUserEnvVar("GOPROXY"); !ok {
		t.Fatal("expected GOPROXY still in HKCU after decline")
	}

	// Non-interactive -y migrates HKCU GOPROXY -> go/env
	out.Reset()
	if _, code := runner.Run([]string{"go", "config", "migrate-override", "GOPROXY", "-y"}); code != 0 {
		t.Fatalf("go config migrate-override -y failed: %s", errBuf.String())
	}
	if _, ok, _ := reg.Env().GetUserEnvVar("GOPROXY"); ok {
		t.Fatal("expected HKCU GOPROXY deleted after migrate-override -y")
	}
	if !strings.Contains(out.String(), "Migrated GOPROXY") {
		t.Fatalf("expected migration confirmation in output:\n%s", out.String())
	}
}

func TestCLIGoToolsSubcommands(t *testing.T) {
	runner, out, errBuf, reg, _ := newTestCLI(t)
	goEng := runner.Go.(*golang.Engine)
	paths := reg.Paths()
	store := reg.Env().Store.(*platform.MemoryEnvStore)

	// Help output mentions go tools
	out.Reset()
	if _, code := runner.Run([]string{"--help"}); code != 0 || !strings.Contains(out.String(), "go tools") {
		t.Fatalf("expected 'go tools' in --help, code=%d", code)
	}

	// Setup fallback GOBIN directory for degraded inspection when Go is inactive/disabled
	fallbackBin := filepath.Join(paths.BaseDir, "gobin")
	if err := os.MkdirAll(fallbackBin, 0755); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"dlv.exe", "air.exe", "local.exe", "external.exe"} {
		if err := os.WriteFile(filepath.Join(fallbackBin, n), []byte("mz"), 0755); err != nil {
			t.Fatal(err)
		}
	}
	store.Vars["GOBIN"] = fallbackBin

	failUpdateForAir := false
	var streamCalls [][]string

	goEng.SetSettingsHooksForTesting(
		func(exePath string, envOverrides map[string]string, unsetKeys []string, args ...string) ([]byte, []byte, error) {
			if len(args) >= 2 && args[0] == "env" && args[1] == "-json" {
				return []byte(`{"GOBIN":"` + strings.ReplaceAll(fallbackBin, `\`, `\\`) + `"}`), nil, nil
			}
			if len(args) == 4 && args[0] == "list" && args[1] == "-m" {
				mod := strings.TrimSuffix(args[3], "@latest")
				switch mod {
				case "github.com/go-delve/delve":
					return []byte(`{"Path":"github.com/go-delve/delve","Version":"v1.24.2"}`), nil, nil
				case "github.com/air-verse/air":
					return []byte(`{"Path":"github.com/air-verse/air","Version":"v1.61.0"}`), nil, nil
				}
			}
			return nil, nil, nil
		},
		func(string) (string, bool) { return "", false },
		nil,
	)

	goEng.SetToolsHooksForTesting(
		func(p string) (*debug.BuildInfo, error) {
			switch filepath.Base(p) {
			case "dlv.exe":
				return &debug.BuildInfo{Path: "github.com/go-delve/delve/cmd/dlv", GoVersion: "go1.23.6", Main: debug.Module{Path: "github.com/go-delve/delve", Version: "v1.23.1"}}, nil
			case "air.exe":
				return &debug.BuildInfo{Path: "github.com/air-verse/air", GoVersion: "go1.24.2", Main: debug.Module{Path: "github.com/air-verse/air", Version: "v1.61.0"}}, nil
			case "local.exe":
				return &debug.BuildInfo{Path: "command-line-arguments", GoVersion: "go1.24.2", Main: debug.Module{Path: "command-line-arguments", Version: "(devel)"}}, nil
			default:
				return nil, errors.New("not a Go exe")
			}
		},
		func(exePath, workDir string, envOverrides map[string]string, unsetKeys []string, onLine func(string), args ...string) (string, error) {
			streamCalls = append(streamCalls, append([]string(nil), args...))
			target := args[len(args)-1]
			if failUpdateForAir && strings.Contains(target, "air") {
				return "sharing violation", errors.New("being used by another process")
			}
			if onLine != nil {
				onLine("building " + target)
			}
			return "building " + target + "\n", nil
		},
		func() string { return "" },
		func() (string, error) { return paths.BaseDir, nil },
	)

	// 1. Degraded offline inspection succeeds when Go is inactive; check exits 1
	out.Reset()
	if _, code := runner.Run([]string{"go", "tools", "list"}); code != 0 || !strings.Contains(out.String(), "dlv.exe") || !strings.Contains(out.String(), "offline inspection") {
		t.Fatalf("degraded go tools list failed: code=%d out=%q err=%q", code, out.String(), errBuf.String())
	}
	errBuf.Reset()
	if _, code := runner.Run([]string{"go", "tools", "check"}); code != 1 {
		t.Fatalf("expected go tools check to exit 1 when Go inactive, got %d", code)
	}

	// Offline path toggle works when Go inactive
	out.Reset()
	if _, code := runner.Run([]string{"go", "tools", "path", "add"}); code != 0 {
		t.Fatalf("go tools path add failed: %s", errBuf.String())
	}
	if !reg.Env().IsDirectoryInUserPath(fallbackBin) {
		t.Fatal("expected fallbackBin added to User PATH")
	}
	out.Reset()
	if _, code := runner.Run([]string{"go", "tools", "path", "status"}); code != 0 || !strings.Contains(out.String(), "In User PATH:     Yes") {
		t.Fatalf("go tools path status failed: code=%d out=%q", code, out.String())
	}

	// Activate Go 1.24.2
	goVerBin := filepath.Join(paths.EngineVersionsDir("go"), "go-1.24.2-amd64", "bin")
	_ = os.MkdirAll(goVerBin, 0755)
	_ = os.WriteFile(filepath.Join(goVerBin, "go.exe"), []byte("exe"), 0755)
	if _, err := goEng.Switch("1.24.2"); err != nil {
		t.Fatal(err)
	}

	// Active list shows [stale], [local], [non-go]
	out.Reset()
	if _, code := runner.Run([]string{"go", "tools"}); code != 0 {
		t.Fatalf("go tools failed: %s", errBuf.String())
	}
	if !strings.Contains(out.String(), "[stale]") || !strings.Contains(out.String(), "[local]") || !strings.Contains(out.String(), "[non-go]") {
		t.Fatalf("expected [stale]/[local]/[non-go] tags in output:\n%s", out.String())
	}

	// check shows outdated dlv -> v1.24.2 and up-to-date air
	out.Reset()
	if _, code := runner.Run([]string{"go", "tools", "check"}); code != 0 {
		t.Fatalf("go tools check failed: %s", errBuf.String())
	}
	if !strings.Contains(out.String(), "[outdated -> v1.24.2]") || !strings.Contains(out.String(), "[up-to-date]") {
		t.Fatalf("unexpected go tools check output:\n%s", out.String())
	}

	// install
	streamCalls = nil
	out.Reset()
	if _, code := runner.Run([]string{"go", "tools", "install", "mvdan.cc/gofumpt"}); code != 0 {
		t.Fatalf("go tools install failed: %s", errBuf.String())
	}
	if len(streamCalls) != 1 || streamCalls[0][1] != "mvdan.cc/gofumpt@latest" || !strings.Contains(out.String(), "building mvdan.cc/gofumpt@latest") {
		t.Fatalf("unexpected install streamCalls=%v out=%q", streamCalls, out.String())
	}

	// rebuild --stale runs pinned @v1.23.1 for dlv only
	streamCalls = nil
	out.Reset()
	if _, code := runner.Run([]string{"go", "tools", "rebuild", "--stale"}); code != 0 {
		t.Fatalf("go tools rebuild --stale failed: %s", errBuf.String())
	}
	if len(streamCalls) != 1 || streamCalls[0][1] != "github.com/go-delve/delve/cmd/dlv@v1.23.1" {
		t.Fatalf("expected single pinned rebuild for dlv@v1.23.1, got %v", streamCalls)
	}

	// update --all continues on failure and exits 1
	streamCalls = nil
	failUpdateForAir = true
	out.Reset()
	errBuf.Reset()
	if _, code := runner.Run([]string{"go", "tools", "update", "--all"}); code != 1 {
		t.Fatalf("expected exit 1 on partial batch failure, got %d", code)
	}
	if !strings.Contains(out.String(), "Succeeded: 1") || !strings.Contains(errBuf.String(), "locked by a running process") {
		t.Fatalf("expected batch summary + lock hint; out=%q err=%q", out.String(), errBuf.String())
	}

	// Disable Go and confirm offline remove (TTY decline cancels, -y deletes, traversal exits 1)
	if err := goEng.Disable(); err != nil {
		t.Fatal(err)
	}
	runner.IsTTY = func() bool { return true }
	runner.Stdin = strings.NewReader("n\n")
	if _, code := runner.Run([]string{"go", "tools", "remove", "external.exe"}); code != 0 {
		t.Fatalf("expected cancelled remove exit 0, got %d", code)
	}
	if _, err := os.Stat(filepath.Join(fallbackBin, "external.exe")); err != nil {
		t.Fatal("expected external.exe preserved after decline")
	}

	out.Reset()
	if _, code := runner.Run([]string{"go", "tools", "rm", "external.exe", "-y"}); code != 0 {
		t.Fatalf("offline go tools rm -y failed: %s", errBuf.String())
	}
	if _, err := os.Stat(filepath.Join(fallbackBin, "external.exe")); !os.IsNotExist(err) {
		t.Fatal("expected external.exe deleted by go tools rm -y")
	}

	for _, bad := range [][]string{
		{"go", "tools", "bogus"},
		{"go", "tools", "install"},
		{"go", "tools", "update"},
		{"go", "tools", "update", "--all", "dlv"},
		{"go", "tools", "rebuild"},
		{"go", "tools", "remove", "../evil.exe", "-y"},
		{"go", "tools", "path", "bogus"},
	} {
		errBuf.Reset()
		if _, code := runner.Run(bad); code != 1 {
			t.Fatalf("expected exit 1 for %v, got %d", bad, code)
		}
	}
}

func TestBuildEngineCurrentCmdBatchWrapping(t *testing.T) {
	batPath := `C:\Users\dev\.yawps\engines\flutter\current\bin\flutter.bat`
	cmd := buildEngineCurrentCmd("windows", batPath, []string{"--version"})
	if !strings.EqualFold(filepath.Base(cmd.Path), "cmd.exe") {
		t.Fatalf("expected cmd.exe wrapper for .bat on windows, got %q", cmd.Path)
	}
	wantArgs := []string{"cmd.exe", "/c", batPath, "--version"}
	if len(cmd.Args) != len(wantArgs) {
		t.Fatalf("unexpected args %#v", cmd.Args)
	}
	for i := range wantArgs {
		if cmd.Args[i] != wantArgs[i] {
			t.Fatalf("arg[%d] = %q, want %q", i, cmd.Args[i], wantArgs[i])
		}
	}

	cmdPath := `C:\tools\sample.CMD`
	cmd2 := buildEngineCurrentCmd("windows", cmdPath, []string{"-v"})
	if !strings.EqualFold(filepath.Base(cmd2.Path), "cmd.exe") {
		t.Fatalf("expected cmd.exe wrapper for .CMD on windows, got %q", cmd2.Path)
	}

	exePath := `C:\Users\dev\.yawps\engines\dart\current\bin\dart.exe`
	cmd3 := buildEngineCurrentCmd("windows", exePath, []string{"--version"})
	if cmd3.Path != exePath && filepath.Base(cmd3.Path) != exePath {
		t.Fatalf("expected direct exe invocation for .exe, got %q", cmd3.Path)
	}

	linuxCmd := buildEngineCurrentCmd("linux", "/usr/local/bin/script.bat", []string{"--version"})
	if linuxCmd.Path != "/usr/local/bin/script.bat" {
		t.Fatalf("expected direct invocation on non-windows, got %q", linuxCmd.Path)
	}
}
