package cli

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"yawps/pkg/engines/php"
	"yawps/pkg/platform"
	rt "yawps/pkg/runtime"
	"yawps/pkg/tools/composer"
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
	comp := composer.NewTool(reg)
	reg.RegisterEngine(phpEng)
	reg.RegisterTool(comp)

	var outBuf, errBuf bytes.Buffer
	runner := &Runner{
		Reg:    reg,
		Php:    phpEng,
		Comp:   comp,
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
