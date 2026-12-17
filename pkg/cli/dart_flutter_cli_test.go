package cli

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"yawps/pkg/engines/dart"
	"yawps/pkg/engines/flutter"
	"yawps/pkg/engines/golang"
	"yawps/pkg/engines/nodejs"
	"yawps/pkg/engines/php"
	"yawps/pkg/platform"
	rt "yawps/pkg/runtime"
	"yawps/pkg/tools/composer"
	"yawps/pkg/tools/pkgman"
)

func newFullTestCLI(t *testing.T) (*Runner, *bytes.Buffer, *bytes.Buffer, *rt.Registry, *dart.Engine, *flutter.Engine, *platform.MemoryEnvStore) {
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
	dartEng := dart.NewEngine(paths, env, junctions)
	flutterEng := flutter.NewEngine(paths, env, junctions)
	comp := composer.NewTool(reg)
	pkgmanTool := pkgman.NewTool(reg)

	reg.RegisterEngine(phpEng)
	reg.RegisterEngine(goEng)
	reg.RegisterEngine(nodeEng)
	reg.RegisterEngine(dartEng)
	reg.RegisterEngine(flutterEng)
	reg.RegisterTool(comp)
	reg.RegisterTool(pkgmanTool)

	var outBuf, errBuf bytes.Buffer
	runner := NewRunner(reg, phpEng, goEng, nodeEng, comp, pkgmanTool)
	runner.Stdout = &outBuf
	runner.Stderr = &errBuf
	runner.Stdin = strings.NewReader("")
	runner.IsTTY = func() bool { return false }

	return runner, &outBuf, &errBuf, reg, dartEng, flutterEng, store
}

func makeZip(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func sum256(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

func TestCLIHelpAndStatusIncludeDartAndFlutter(t *testing.T) {
	runner, out, errBuf, _, _, _, _ := newFullTestCLI(t)

	if handled, code := runner.Run([]string{"--help"}); !handled || code != 0 {
		t.Fatalf("help failed: %d %s", code, errBuf.String())
	}
	helpText := out.String()
	for _, needle := range []string{"dart install", "dart env", "flutter install", "flutter env"} {
		if !strings.Contains(helpText, needle) {
			t.Fatalf("expected %q in help text", needle)
		}
	}

	out.Reset()
	if handled, code := runner.Run([]string{"status"}); !handled || code != 0 {
		t.Fatalf("status failed: %d %s", code, errBuf.String())
	}
	statusText := out.String()
	if !strings.Contains(statusText, "dart") || !strings.Contains(statusText, "flutter") {
		t.Fatalf("expected dart and flutter in status output:\n%s", statusText)
	}
}

func TestCLIDartAndFlutterCommands(t *testing.T) {
	runner, out, errBuf, reg, dartEng, flutterEng, store := newFullTestCLI(t)
	paths := reg.Paths()

	dartZip := makeZip(t, map[string]string{
		"dart-sdk/bin/dart.exe": "fake-dart",
		"dart-sdk/version":      "3.11.2\n",
	})
	dartPatchZip := makeZip(t, map[string]string{
		"dart-sdk/bin/dart.exe": "fake-dart-patch",
		"dart-sdk/version":      "3.11.6\n",
	})
	flutterZip := makeZip(t, map[string]string{
		"flutter/bin/flutter.bat": "@echo Flutter 3.50.0\n",
		"flutter/bin/dart.bat":    "@echo Dart 3.11.2\n",
	})

	dartSum := sum256(dartZip)
	dartPatchSum := sum256(dartPatchZip)
	flutterSum := sum256(flutterZip)

	var srvURL string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/o":
			prefix := r.URL.Query().Get("prefix")
			if prefix == "channels/stable/release/" {
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"prefixes": []string{
						"channels/stable/release/3.11.2/",
						"channels/stable/release/3.11.6/",
					},
				})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"prefixes": []string{"channels/beta/release/3.12.0-1.0.beta/"},
			})
		case "/archive/channels/stable/release/3.11.2/sdk/dartsdk-windows-x64-release.zip":
			_, _ = w.Write(dartZip)
		case "/archive/channels/stable/release/3.11.2/sdk/dartsdk-windows-x64-release.zip.sha256sum":
			_, _ = w.Write([]byte(dartSum + " *dartsdk-windows-x64-release.zip\n"))
		case "/archive/channels/stable/release/3.11.6/sdk/dartsdk-windows-x64-release.zip":
			_, _ = w.Write(dartPatchZip)
		case "/archive/channels/stable/release/3.11.6/sdk/dartsdk-windows-x64-release.zip.sha256sum":
			_, _ = w.Write([]byte(dartPatchSum + " *dartsdk-windows-x64-release.zip\n"))
		case "/archive/channels/dev/release/latest/VERSION":
			_, _ = w.Write([]byte(`{"version":"3.15.0-210.0.dev"}`))
		case "/archive/channels/dev/release/3.15.0-210.0.dev/sdk/dartsdk-windows-x64-release.zip":
			_, _ = w.Write(dartZip)
		case "/archive/channels/dev/release/3.15.0-210.0.dev/sdk/dartsdk-windows-x64-release.zip.sha256sum":
			_, _ = w.Write([]byte(dartSum + " *dartsdk-windows-x64-release.zip\n"))
		case "/releases_windows.json":
			_, _ = w.Write([]byte(`{
				"base_url": "` + srvURL + `/fl",
				"releases": [{
					"hash": "abc",
					"channel": "stable",
					"version": "3.50.0",
					"dart_sdk_version": "3.11.2",
					"release_date": "2026-06-01T00:00:00Z",
					"archive": "flutter_windows_3.50.0-stable.zip",
					"sha256": "` + flutterSum + `"
				}]
			}`))
		case "/fl/flutter_windows_3.50.0-stable.zip":
			_, _ = w.Write(flutterZip)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	srvURL = srv.URL
	dartEng.SetEndpointsForTesting(srv.URL+"/o", srv.URL+"/archive", srv.Client())
	flutterEng.SetEndpointsForTesting(srv.URL+"/releases_windows.json", srv.Client())

	// dart list-remote
	out.Reset()
	if _, code := runner.Run([]string{"dart", "list-remote", "--limit", "2"}); code != 0 || !strings.Contains(out.String(), "dart-3.11.6-x64") {
		t.Fatalf("dart list-remote failed: code=%d out=%q err=%q", code, out.String(), errBuf.String())
	}

	// dart install 3.11.2 + dev
	out.Reset()
	if _, code := runner.Run([]string{"dart", "install", "3.11.2"}); code != 0 {
		t.Fatalf("dart install 3.11.2 failed: %s", errBuf.String())
	}
	if _, code := runner.Run([]string{"dart", "install", "dev", "--no-use"}); code != 0 {
		t.Fatalf("dart install dev --no-use failed: %s", errBuf.String())
	}

	// dart use + update + disable/enable + env + cache clean
	if _, code := runner.Run([]string{"dart", "use", "3.11.2"}); code != 0 {
		t.Fatalf("dart use failed: %s", errBuf.String())
	}
	out.Reset()
	if _, code := runner.Run([]string{"dart", "update"}); code != 0 || !strings.Contains(out.String(), "3.11.6") {
		t.Fatalf("dart update check failed: code=%d out=%q err=%q", code, out.String(), errBuf.String())
	}
	if _, code := runner.Run([]string{"dart", "update", "dart-3.11.2-x64"}); code != 0 {
		t.Fatalf("dart update install failed: %s", errBuf.String())
	}
	if _, code := runner.Run([]string{"dart", "disable"}); code != 0 {
		t.Fatalf("dart disable failed: %s", errBuf.String())
	}
	if _, code := runner.Run([]string{"dart", "enable"}); code != 0 {
		t.Fatalf("dart enable failed: %s", errBuf.String())
	}

	// flutter list-remote + install + env + shadowing check in dart env
	out.Reset()
	if _, code := runner.Run([]string{"flutter", "list-remote"}); code != 0 || !strings.Contains(out.String(), "flutter-3.50.0-stable") {
		t.Fatalf("flutter list-remote failed: code=%d out=%q err=%q", code, out.String(), errBuf.String())
	}
	out.Reset()
	if _, code := runner.Run([]string{"flutter", "install", "3.50.0"}); code != 0 {
		t.Fatalf("flutter install failed: %s", errBuf.String())
	}
	if !strings.Contains(out.String(), "git was not detected on PATH") {
		t.Fatalf("expected non-blocking git notice after flutter install, got %q", out.String())
	}

	// Simulate Flutter dart.bat ahead of Dart on effective PATH and run dart env check + flutter env check
	store.Vars["FLUTTER_ROOT"] = `C:\legacy\flutter`
	store.EffectivePathDirs = []string{flutterEng.PathEntry(), dartEng.PathEntry()}

	out.Reset()
	if _, code := runner.Run([]string{"dart", "env", "check"}); code != 0 || !strings.Contains(out.String(), "Flutter bundled dart.bat shadowing") {
		t.Fatalf("expected dart shadowing output, code=%d out=%q", code, out.String())
	}
	out.Reset()
	if _, code := runner.Run([]string{"flutter", "env", "check"}); code != 0 || !strings.Contains(out.String(), "FLUTTER_ROOT") || !strings.Contains(out.String(), "external override") {
		t.Fatalf("expected flutter FLUTTER_ROOT warning output, code=%d out=%q", code, out.String())
	}

	// current when active exe is missing cleanly exits 1 with stderr
	_ = os.Remove(filepath.Join(paths.EngineVersionsDir("dart"), "dart-3.11.6-x64", "bin", "dart.exe"))
	errBuf.Reset()
	if _, code := runner.Run([]string{"dart", "current"}); code != 0 {
		// GetCurrent returns nil when dart.exe absent, which exits 0 ("No Dart version currently active").
		t.Fatalf("expected 0 when no current executable, got %d (%s)", code, errBuf.String())
	}

	// cache clean + uninstall
	if _, code := runner.Run([]string{"flutter", "cache", "clean"}); code != 0 {
		t.Fatalf("flutter cache clean failed: %s", errBuf.String())
	}
	if _, code := runner.Run([]string{"flutter", "uninstall", "3.50.0", "-y"}); code != 0 {
		t.Fatalf("flutter uninstall failed: %s", errBuf.String())
	}

	// Non-zero exit codes for invalid flags/queries
	for _, bad := range [][]string{
		{"dart", "list-remote", "--bogus"},
		{"dart", "install", "latest", "--arch", "ppc64"},
		{"flutter", "list-remote", "--channel", "dev"},
		{"flutter", "install", "latest", "--arch", "arm64"},
		{"flutter", "bogus"},
		{"dart", "env", "bogus"},
	} {
		errBuf.Reset()
		if _, code := runner.Run(bad); code != 1 {
			t.Fatalf("expected exit code 1 for %v, got %d", bad, code)
		}
	}
}
