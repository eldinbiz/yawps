package flutter

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"yawps/pkg/platform"
	"yawps/pkg/runtime"
)

func newTestFlutterEngine(t *testing.T) (*Engine, *platform.Paths, *platform.MemoryEnvStore) {
	t.Helper()
	tmp := t.TempDir()
	paths := platform.NewPaths(tmp)
	store := platform.NewMemoryEnvStore()
	env := platform.NewEnvManager(store)
	junctions := platform.NewDefaultJunctionOps()
	eng := NewEngine(paths, env, junctions)
	eng.SetLookupEnvForTesting(func(key string) (string, bool) {
		if strings.EqualFold(key, "LOCALAPPDATA") {
			return filepath.Join(tmp, "LocalAppData"), true
		}
		return "", false
	})
	return eng, paths, store
}

func makeFlutterZipBytes(t *testing.T, withTopPrefix bool, includeBat bool) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	addFile := func(name, content string) {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}

	prefix := ""
	if withTopPrefix {
		prefix = "flutter/"
	}
	if includeBat {
		addFile(prefix+"bin/flutter.bat", "@echo Flutter 3.50.0")
		addFile(prefix+"bin/dart.bat", "@echo Dart 3.11.2")
	}
	addFile(prefix+"version", "3.50.0\n")
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func TestFlutterCatalogTimeoutsAndQueryResolution(t *testing.T) {
	eng, _, _ := newTestFlutterEngine(t)

	if eng.httpClient.Timeout != 30*time.Second {
		t.Fatalf("expected 30s catalog timeout, got %v", eng.httpClient.Timeout)
	}
	if eng.downloadClient.Timeout != 60*time.Minute {
		t.Fatalf("expected 60m download timeout for large Flutter bundles, got %v", eng.downloadClient.Timeout)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"base_url": "https://storage.googleapis.com/flutter_infra_release/releases/",
			"current_release": {"beta": "hash-beta", "stable": "hash-stable"},
			"releases": [
				{
					"hash": "hash-old",
					"channel": "stable",
					"version": "3.48.4",
					"dart_sdk_version": "3.10.1",
					"dart_sdk_arch": "x64",
					"release_date": "2026-01-10T00:00:00Z",
					"archive": "stable/windows/flutter_windows_3.48.4-stable.zip",
					"sha256": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
				},
				{
					"hash": "hash-dev-ignored",
					"channel": "dev",
					"version": "3.99.0-dev",
					"archive": "dev/windows/flutter_windows_3.99.0-dev.zip",
					"sha256": "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
				},
				{
					"hash": "hash-beta",
					"channel": "beta",
					"version": "3.51.0-0.1.pre",
					"dart_sdk_version": "3.12.0-113.1.beta",
					"dart_sdk_arch": "x64",
					"release_date": "2026-06-05T00:00:00Z",
					"archive": "beta/windows/flutter_windows_3.51.0-0.1.pre-beta.zip",
					"sha256": "cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"
				},
				{
					"hash": "hash-stable",
					"channel": "stable",
					"version": "3.50.0",
					"dart_sdk_version": "3.11.2",
					"dart_sdk_arch": "x64",
					"release_date": "2026-06-01T00:00:00Z",
					"archive": "stable/windows/flutter_windows_3.50.0-stable.zip",
					"sha256": "dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd"
				}
			]
		}`))
	}))
	defer srv.Close()
	eng.SetEndpointsForTesting(srv.URL, srv.Client())

	releases, err := eng.FetchRemote()
	if err != nil {
		t.Fatalf("FetchRemote failed: %v", err)
	}
	if len(releases) != 3 {
		t.Fatalf("expected 3 stable+beta releases (dev skipped), got %d: %#v", len(releases), releases)
	}
	if releases[0].ID != "flutter-3.51.0-0.1.pre-beta" || releases[1].ID != "flutter-3.50.0-stable" || releases[2].ID != "flutter-3.48.4-stable" {
		t.Fatalf("unexpected release order: %s, %s, %s", releases[0].ID, releases[1].ID, releases[2].ID)
	}
	if releases[1].Meta["dart_sdk_version"] != "3.11.2" || releases[1].Meta["hash"] != "hash-stable" {
		t.Fatalf("unexpected bundled metadata: %#v", releases[1].Meta)
	}

	// Non-x64 architecture fails explicitly.
	for _, badArch := range []string{"arm64", "x86", "ia32"} {
		if _, err := eng.FindRelease("latest", "stable", badArch); err == nil || !strings.Contains(err.Error(), "x64") {
			t.Fatalf("expected x64-only error for %q, got %v", badArch, err)
		}
	}

	// latest -> 3.50.0-stable; beta -> 3.51.0-0.1.pre-beta; branch -> 3.48.4
	if rel, err := eng.FindRelease("latest", "stable", "x64"); err != nil || rel.ID != "flutter-3.50.0-stable" {
		t.Fatalf("unexpected latest release: %#v err=%v", rel, err)
	}
	if rel, err := eng.FindRelease("beta", "", ""); err != nil || rel.ID != "flutter-3.51.0-0.1.pre-beta" {
		t.Fatalf("unexpected beta release: %#v err=%v", rel, err)
	}
	if rel, err := eng.FindRelease("3.48", "stable", ""); err != nil || rel.ID != "flutter-3.48.4-stable" {
		t.Fatalf("unexpected branch match: %#v err=%v", rel, err)
	}

	// Error response returns error with zero partial entries.
	badSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("{invalid-json"))
	}))
	defer badSrv.Close()
	eng.SetEndpointsForTesting(badSrv.URL, badSrv.Client())
	if partial, err := eng.FetchRemote(); err == nil || len(partial) != 0 {
		t.Fatalf("expected error without partial entries, got len=%d err=%v", len(partial), err)
	}
}

func TestFlutterInstallVerifyExtractEnvAndMissingGit(t *testing.T) {
	eng, paths, store := newTestFlutterEngine(t)

	goodZip := makeFlutterZipBytes(t, true, true)
	goodSum := sha256Hex(goodZip)
	badZipNoLauncher := makeFlutterZipBytes(t, true, false)
	badNoLauncherSum := sha256Hex(badZipNoLauncher)

	var srvURL string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/releases_windows.json":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"base_url": "` + srvURL + `/archives",
				"releases": [
					{
						"hash": "hash-3500",
						"channel": "stable",
						"version": "3.50.0",
						"dart_sdk_version": "3.11.2",
						"dart_sdk_arch": "x64",
						"release_date": "2026-06-01T00:00:00Z",
						"archive": "flutter_windows_3.50.0-stable.zip",
						"sha256": "` + goodSum + `"
					},
					{
						"hash": "hash-badsum",
						"channel": "stable",
						"version": "3.49.1",
						"archive": "flutter_windows_3.49.1-stable.zip",
						"sha256": "` + strings.Repeat("e", 64) + `"
					},
					{
						"hash": "hash-nolauncher",
						"channel": "stable",
						"version": "3.49.0",
						"archive": "flutter_windows_3.49.0-stable.zip",
						"sha256": "` + badNoLauncherSum + `"
					}
				]
			}`))
		case "/archives/flutter_windows_3.50.0-stable.zip":
			_, _ = w.Write(goodZip)
		case "/archives/flutter_windows_3.49.1-stable.zip":
			_, _ = w.Write(goodZip)
		case "/archives/flutter_windows_3.49.0-stable.zip":
			_, _ = w.Write(badZipNoLauncher)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	srvURL = srv.URL
	eng.SetEndpointsForTesting(srv.URL+"/releases_windows.json", srv.Client())

	// SHA-256 mismatch aborts cleanly without touching current.
	if _, err := eng.Install(runtime.InstallOptions{Query: "3.49.1"}, nil); err == nil || !strings.Contains(err.Error(), "checksum") {
		t.Fatalf("expected checksum mismatch error for 3.49.1, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(paths.EngineDownloadsDir("flutter"), "flutter_windows_3.49.1-stable.zip")); !os.IsNotExist(err) {
		t.Fatal("expected mismatched Flutter archive removed")
	}

	// Missing bin/flutter.bat inside archive aborts cleanly.
	if _, err := eng.Install(runtime.InstallOptions{Query: "3.49.0"}, nil); err == nil || !strings.Contains(err.Error(), "flutter.bat") {
		t.Fatalf("expected missing flutter.bat error for 3.49.0, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(paths.EngineVersionsDir("flutter"), "flutter-3.49.0-stable")); !os.IsNotExist(err) {
		t.Fatal("expected incomplete 3.49.0 folder removed")
	}

	// Valid install strips flutter/, writes .yawps-flutter.json, wires PATH without FLUTTER_ROOT.
	res, err := eng.Install(runtime.InstallOptions{Query: "3.50.0", AutoSwitch: true}, nil)
	if err != nil {
		t.Fatalf("Install(3.50.0) failed: %v", err)
	}
	if res.AlreadyInstalled {
		t.Fatal("expected AlreadyInstalled=false")
	}
	if _, err := os.Stat(filepath.Join(res.TargetDir, "bin", "flutter.bat")); err != nil {
		t.Fatalf("expected stripped bin/flutter.bat: %v", err)
	}
	if _, err := os.Stat(filepath.Join(res.TargetDir, ".yawps-flutter.json")); err != nil {
		t.Fatalf("expected .yawps-flutter.json sidecar: %v", err)
	}
	if !strings.Contains(strings.ToLower(store.UserPath), strings.ToLower(eng.PathEntry())) {
		t.Fatalf("expected %q in UserPath %q", eng.PathEntry(), store.UserPath)
	}
	if _, wroteRoot := store.Vars["FLUTTER_ROOT"]; wroteRoot {
		t.Fatal("Flutter must NEVER write FLUTTER_ROOT into HKCU Environment")
	}

	// Missing git.exe + external FLUTTER_ROOT override are surfaced read-only & non-blocking.
	store.Vars["FLUTTER_ROOT"] = `C:\src\flutter`
	ps := eng.GetPathStatus()
	foundExternalRoot := false
	foundMissingGit := false
	for _, ev := range ps.EnvVars {
		if ev.Name == "FLUTTER_ROOT" && ev.IsConfigured && ev.Value == `C:\src\flutter` {
			foundExternalRoot = true
		}
		if ev.Name == "GIT_PATH" && !ev.IsConfigured {
			foundMissingGit = true
		}
	}
	if !foundExternalRoot || !foundMissingGit {
		t.Fatalf("expected external FLUTTER_ROOT warning & missing GIT_PATH notice, got %#v", ps.EnvVars)
	}

	// When git.exe is on PATH, GIT_PATH switches to IsConfigured=true.
	gitDir := filepath.Join(t.TempDir(), "Git", "cmd")
	_ = os.MkdirAll(gitDir, 0755)
	_ = os.WriteFile(filepath.Join(gitDir, "git.exe"), []byte("git"), 0755)
	store.EffectivePathDirs = []string{eng.PathEntry(), gitDir}
	psWithGit := eng.GetPathStatus()
	foundGit := false
	for _, ev := range psWithGit.EnvVars {
		if ev.Name == "GIT_PATH" && ev.IsConfigured && strings.EqualFold(filepath.Base(ev.Value), "git.exe") {
			foundGit = true
		}
	}
	if !foundGit {
		t.Fatalf("expected detected git.exe in GIT_PATH, got %#v", psWithGit.EnvVars)
	}

	// CleanCache filter works cleanly.
	deleted, err := eng.CleanCache("3.50.0")
	if err != nil || len(deleted) != 1 {
		t.Fatalf("expected 1 cached Flutter archive removed, got %v err=%v", deleted, err)
	}
}

func TestFlutterEnableDisableUpdateHotfixAndUninstall(t *testing.T) {
	eng, paths, _ := newTestFlutterEngine(t)

	for _, ver := range []string{"3.50.0", "3.48.4"} {
		id := "flutter-" + ver + "-stable"
		vDir := filepath.Join(paths.EngineVersionsDir("flutter"), id)
		_ = os.MkdirAll(filepath.Join(vDir, "bin"), 0755)
		_ = os.WriteFile(filepath.Join(vDir, "bin", "flutter.bat"), []byte("@echo "+ver), 0755)
		_ = os.WriteFile(filepath.Join(vDir, ".yawps-flutter.json"), []byte(`{"channel":"stable","dart_sdk_version":"3.11.0"}`), 0644)
	}

	if _, err := eng.Switch("3.50.0"); err != nil {
		t.Fatalf("Switch(3.50.0) failed: %v", err)
	}

	// Disable/Enable preserves installed versions & restores active.
	if err := eng.Disable(); err != nil {
		t.Fatal(err)
	}
	if eng.GetCurrent() != nil || len(eng.ListInstalled()) != 2 {
		t.Fatal("expected unlinked current and 2 installed SDKs after Disable")
	}
	if err := eng.Enable(); err != nil {
		t.Fatal(err)
	}
	if cur := eng.GetCurrent(); cur == nil || cur.ID != "flutter-3.50.0-stable" {
		t.Fatalf("expected Enable to restore flutter-3.50.0-stable, got %#v", cur)
	}

	hotfixZip := makeFlutterZipBytes(t, true, true)
	hotfixSum := sha256Hex(hotfixZip)
	var srvURL string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/releases_windows.json":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"base_url": "` + srvURL + `/archives",
				"releases": [
					{
						"hash": "hash-3530",
						"channel": "stable",
						"version": "3.53.0",
						"dart_sdk_version": "3.13.0",
						"release_date": "2026-08-01T00:00:00Z",
						"archive": "flutter_windows_3.53.0-stable.zip",
						"sha256": "` + hotfixSum + `"
					},
					{
						"hash": "hash-3502",
						"channel": "stable",
						"version": "3.50.2",
						"dart_sdk_version": "3.11.4",
						"release_date": "2026-07-01T00:00:00Z",
						"archive": "flutter_windows_3.50.2-stable.zip",
						"sha256": "` + hotfixSum + `"
					}
				]
			}`))
		case "/archives/flutter_windows_3.50.2-stable.zip":
			_, _ = w.Write(hotfixZip)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	srvURL = srv.URL
	eng.SetEndpointsForTesting(srv.URL+"/releases_windows.json", srv.Client())

	// Same-minor hotfix only: 3.50.0 -> 3.50.2 (ignores 3.53.0).
	updates, err := eng.CheckUpdates()
	if err != nil || len(updates) != 1 || updates[0].LatestVersion != "3.50.2" {
		t.Fatalf("expected single hotfix 3.50.2 update, got %#v err=%v", updates, err)
	}
	uRes, err := eng.Update("flutter-3.50.0-stable", nil)
	if err != nil || !uRes.Updated || !uRes.Switched || uRes.NewVersion != "3.50.2" {
		t.Fatalf("unexpected hotfix Update result: %#v err=%v", uRes, err)
	}

	// Lock-error hint on uninstall.
	eng.SetRemoveAllForTesting(func(string) error {
		return errors.New("sharing violation")
	})
	if _, err := eng.Uninstall(runtime.UninstallOptions{VersionID: "3.48.4"}); err == nil || !strings.Contains(err.Error(), "flutter") {
		t.Fatalf("expected flutter lock hint on uninstall error, got %v", err)
	}
	eng.SetRemoveAllForTesting(os.RemoveAll)

	// Uninstall active version falls back to next remaining; removing last unlinks PATH.
	unRes, err := eng.Uninstall(runtime.UninstallOptions{VersionID: "3.50.2", AutoSwitch: true})
	if err != nil || !unRes.WasActive || unRes.SwitchedTo == nil || unRes.SwitchedTo.ID != "flutter-3.50.0-stable" {
		t.Fatalf("unexpected Uninstall fallback: %#v err=%v", unRes, err)
	}
	if _, err := eng.Uninstall(runtime.UninstallOptions{VersionID: "3.50.0", AutoSwitch: false}); err != nil {
		t.Fatal(err)
	}
	if _, err := eng.Uninstall(runtime.UninstallOptions{VersionID: "3.48.4", AutoSwitch: false}); err != nil {
		t.Fatal(err)
	}
	if eng.GetCurrent() != nil || eng.GetPathStatus().IsInUserPath {
		t.Fatal("expected current junction and User PATH removed after last Flutter uninstall")
	}
}
