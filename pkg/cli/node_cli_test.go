package cli

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func createCLINodeZip(t *testing.T, zipPath, id string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(zipPath), 0755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	add := func(name, body string) {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	add(id+"/node.exe", "node")
	add(id+"/npm.cmd", "npm")
	add(id+"/node_modules/npm/bin/npm-cli.js", "npm-cli")
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func TestCLINodeEnvMessages(t *testing.T) {
	runner, out, errBuf, reg, _ := newTestCLI(t)
	seedCLINode(t, reg.Paths())

	out.Reset()
	if _, code := runner.Run([]string{"node", "env", "fix"}); code != 0 || !strings.Contains(out.String(), "Added Node.js current junction to User PATH") {
		t.Fatalf("unexpected node env fix: code=%d out=%q err=%q", code, out.String(), errBuf.String())
	}
	out.Reset()
	if _, code := runner.Run([]string{"node", "env", "remove"}); code != 0 || !strings.Contains(out.String(), "Removed Node.js current junction from User PATH") {
		t.Fatalf("unexpected node env remove: code=%d out=%q err=%q", code, out.String(), errBuf.String())
	}
}

func TestCLINodeCommands(t *testing.T) {
	runner, out, errBuf, reg, _ := newTestCLI(t)
	nodeEng := runner.Node
	paths := reg.Paths()

	const id24 = "node-v24.11.1-win-x64"
	const id26 = "node-v26.15.0-win-x64"
	zip24 := filepath.Join(t.TempDir(), id24+".zip")
	digest24 := createCLINodeZip(t, zip24, id24)
	zip26 := filepath.Join(t.TempDir(), id26+".zip")
	digest26 := createCLINodeZip(t, zip26, id26)
	bytes24, _ := os.ReadFile(zip24)
	bytes26, _ := os.ReadFile(zip26)

	catalog := `[
	  {"version":"v27.0.0-rc.1","date":"2025-06-01","files":["win-x64-zip"],"npm":"11.0.0","modules":"140","lts":false,"security":false},
	  {"version":"v26.15.0","date":"2025-05-01","files":["win-x64-zip","win-arm64-zip"],"npm":"11.0.0","modules":"140","lts":false,"security":true},
	  {"version":"v24.12.0","date":"2025-04-01","files":["win-x64-zip"],"npm":"10.9.0","modules":"137","lts":"Krypton","security":false},
	  {"version":"v24.11.1","date":"2025-03-01","files":["win-x64-zip","win-x86-zip"],"npm":"10.9.0","modules":"137","lts":"Krypton","security":false}
	]`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/dist/index.json":
			_, _ = w.Write([]byte(catalog))
		case "/dist/v24.11.1/" + id24 + ".zip":
			_, _ = w.Write(bytes24)
		case "/dist/v24.11.1/SHASUMS256.txt":
			_, _ = fmt.Fprintf(w, "%s  %s.zip\n", digest24, id24)
		case "/dist/v26.15.0/" + id26 + ".zip":
			_, _ = w.Write(bytes26)
		case "/dist/v26.15.0/SHASUMS256.txt":
			_, _ = fmt.Fprintf(w, "%s  %s.zip\n", digest26, id26)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	nodeEng.SetEndpointsForTesting(srv.URL+"/dist/index.json", srv.URL+"/dist/", srv.URL+"/download/release/", srv.Client())

	// No active version guidance.
	out.Reset()
	if _, code := runner.Run([]string{"node", "current"}); code != 0 || !strings.Contains(out.String(), "No Node.js version currently active") {
		t.Fatalf("unexpected node current output: code=%d out=%q", code, out.String())
	}

	// list-remote channels/arch/prerelease.
	out.Reset()
	if _, code := runner.Run([]string{"node", "list-remote", "--channel", "lts", "--arch", "x64"}); code != 0 {
		t.Fatalf("node list-remote lts failed: %s", errBuf.String())
	}
	if !strings.Contains(out.String(), id24) || !strings.Contains(out.String(), "LTS Krypton") || strings.Contains(out.String(), id26) {
		t.Fatalf("unexpected lts list: %s", out.String())
	}
	out.Reset()
	if _, code := runner.Run([]string{"node", "list-remote", "--channel", "current", "--arch", "arm64", "--limit", "1"}); code != 0 {
		t.Fatalf("node list-remote current failed: %s", errBuf.String())
	}
	if !strings.Contains(out.String(), "node-v26.15.0-win-arm64") {
		t.Fatalf("expected current arm64 release, got %s", out.String())
	}
	out.Reset()
	if _, code := runner.Run([]string{"node", "list-remote", "--channel", "all", "--prerelease", "--arch", "x64", "--limit", "1"}); code != 0 {
		t.Fatalf("node list-remote prerelease failed: %s", errBuf.String())
	}
	if !strings.Contains(out.String(), "node-v27.0.0-rc.1-win-x64") || !strings.Contains(out.String(), "Prerelease") {
		t.Fatalf("expected prerelease release, got %s", out.String())
	}
	errBuf.Reset()
	if _, code := runner.Run([]string{"node", "list-remote", "--channel", "bogus"}); code != 1 || !strings.Contains(errBuf.String(), "Unsupported Node channel") {
		t.Fatalf("expected invalid channel failure, code=%d err=%q", code, errBuf.String())
	}

	// install, use, list, env, update check, cache clean, disable/enable, uninstall.
	out.Reset()
	if _, code := runner.Run([]string{"node", "install", "24.11.1", "--no-use"}); code != 0 {
		t.Fatalf("node install failed: %s", errBuf.String())
	}
	if !strings.Contains(out.String(), "Successfully installed Node.js 24.11.1") {
		t.Fatalf("unexpected node install output: %s", out.String())
	}
	if _, err := os.Stat(filepath.Join(paths.EngineVersionsDir("node"), id24, "node.exe")); err != nil {
		t.Fatalf("expected installed node.exe: %v", err)
	}

	out.Reset()
	if _, code := runner.Run([]string{"node", "use", "24"}); code != 0 {
		t.Fatalf("node use failed: %s", errBuf.String())
	}
	out.Reset()
	if _, code := runner.Run([]string{"node", "list"}); code != 0 || !strings.Contains(out.String(), id24) {
		t.Fatalf("unexpected node list: code=%d out=%q", code, out.String())
	}
	out.Reset()
	if _, code := runner.Run([]string{"node", "env", "check"}); code != 0 || !strings.Contains(out.String(), "Current Junction") {
		t.Fatalf("unexpected node env: code=%d out=%q err=%q", code, out.String(), errBuf.String())
	}
	out.Reset()
	if _, code := runner.Run([]string{"node", "update"}); code != 0 || !strings.Contains(out.String(), "24.12.0") {
		t.Fatalf("expected node same-major update guidance, code=%d out=%q err=%q", code, out.String(), errBuf.String())
	}

	// Cache clean only removes matching archives.
	downloads := paths.EngineDownloadsDir("node")
	if err := os.MkdirAll(downloads, 0755); err != nil {
		t.Fatal(err)
	}
	otherZip := filepath.Join(downloads, id26+".zip")
	if err := os.WriteFile(otherZip, []byte("other"), 0644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if _, code := runner.Run([]string{"node", "cache", "clean", "24.11.1"}); code != 0 {
		t.Fatalf("node cache clean failed: %s", errBuf.String())
	}
	if _, err := os.Stat(otherZip); err != nil {
		t.Fatal("expected 26 cache archive preserved")
	}

	if _, code := runner.Run([]string{"node", "disable"}); code != 0 {
		t.Fatalf("node disable failed: %s", errBuf.String())
	}
	if nodeEng.GetCurrent() != nil {
		t.Fatal("expected no current after node disable")
	}
	if _, code := runner.Run([]string{"node", "enable"}); code != 0 {
		t.Fatalf("node enable failed: %s", errBuf.String())
	}
	if nodeEng.GetCurrent() == nil {
		t.Fatal("expected current restored after node enable")
	}

	out.Reset()
	if _, code := runner.Run([]string{"node", "uninstall", "24", "--no-switch", "-y"}); code != 0 {
		t.Fatalf("node uninstall failed: %s", errBuf.String())
	}
	if len(nodeEng.ListInstalled()) != 0 {
		t.Fatalf("expected no installed Node versions, got %+v", nodeEng.ListInstalled())
	}
	if _, code := runner.Run([]string{"node", "install"}); code != 1 {
		t.Fatalf("expected missing node install arg exit 1, got %d", code)
	}
}
