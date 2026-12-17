package dart

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"yawps/pkg/platform"
	"yawps/pkg/runtime"
)

func newTestDartEngine(t *testing.T) (*Engine, *platform.Paths, *platform.MemoryEnvStore) {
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

func makeDartZipBytes(t *testing.T, withTopPrefix bool, includeExe bool) []byte {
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
		prefix = "dart-sdk/"
	}
	if includeExe {
		addFile(prefix+"bin/dart.exe", "fake-dart-binary")
	}
	addFile(prefix+"version", "3.11.2\n")
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func TestDartCatalogFetchPaginationSemVerAndErrors(t *testing.T) {
	eng, _, _ := newTestDartEngine(t)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		prefix := r.URL.Query().Get("prefix")
		pageToken := r.URL.Query().Get("pageToken")

		w.Header().Set("Content-Type", "application/json")
		switch prefix {
		case "channels/stable/release/":
			if pageToken == "" {
				_ = json.NewEncoder(w).Encode(gcsListResponse{
					Prefixes: []string{
						"channels/stable/release/2.19.6/",
						"channels/stable/release/3.9.4/",
						"channels/stable/release/latest/",
					},
					NextPageToken: "page-2",
				})
				return
			}
			_ = json.NewEncoder(w).Encode(gcsListResponse{
				Prefixes: []string{
					"channels/stable/release/3.11.2/",
					"channels/stable/release/3.7.2/",
				},
			})
		case "channels/beta/release/":
			_ = json.NewEncoder(w).Encode(gcsListResponse{
				Prefixes: []string{
					"channels/beta/release/3.12.0-113.1.beta/",
					"channels/beta/release/latest/",
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	eng.SetEndpointsForTesting(srv.URL+"/o", srv.URL+"/archive", srv.Client())

	releases, err := eng.FetchRemote()
	if err != nil {
		t.Fatalf("FetchRemote failed: %v", err)
	}

	var versions []string
	has3112Arm64 := false
	has372IA32 := false
	has3112IA32 := false
	for _, rel := range releases {
		if rel.Version == "latest" {
			t.Fatal("latest/ prefix must be skipped")
		}
		if rel.Arch == "x64" {
			versions = append(versions, rel.Version)
		}
		if rel.ID == "dart-3.11.2-arm64" {
			has3112Arm64 = true
		}
		if rel.ID == "dart-3.7.2-ia32" {
			has372IA32 = true
		}
		if rel.ID == "dart-3.11.2-ia32" {
			has3112IA32 = true
		}
	}
	wantOrder := []string{"3.12.0-113.1.beta", "3.11.2", "3.9.4", "3.7.2", "2.19.6"}
	if len(versions) != len(wantOrder) {
		t.Fatalf("got versions %v, want %v", versions, wantOrder)
	}
	for i := range wantOrder {
		if versions[i] != wantOrder[i] {
			t.Fatalf("version[%d] = %s, want %s (full: %v)", i, versions[i], wantOrder[i], versions)
		}
	}
	if !has3112Arm64 || !has372IA32 || has3112IA32 {
		t.Fatalf("unexpected arch coverage: arm64=%v ia32(3.7.2)=%v ia32(3.11.2)=%v", has3112Arm64, has372IA32, has3112IA32)
	}

	// Failure scenario: HTTP 500 or malformed JSON
	errSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer errSrv.Close()
	eng.SetEndpointsForTesting(errSrv.URL+"/o", errSrv.URL+"/archive", errSrv.Client())
	if partial, err := eng.FetchRemote(); err == nil || len(partial) != 0 {
		t.Fatalf("expected error without partial entries, got len=%d err=%v", len(partial), err)
	}
}

func TestDartFindReleaseLatestBetaDevAndArches(t *testing.T) {
	eng, _, _ := newTestDartEngine(t)
	gcsHits := 0

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/o":
			gcsHits++
			prefix := r.URL.Query().Get("prefix")
			if prefix == "channels/stable/release/" {
				_ = json.NewEncoder(w).Encode(gcsListResponse{
					Prefixes: []string{
						"channels/stable/release/3.11.1/",
						"channels/stable/release/3.11.2/",
						"channels/stable/release/3.7.2/",
						"channels/stable/release/2.19.6/",
					},
				})
				return
			}
			_ = json.NewEncoder(w).Encode(gcsListResponse{
				Prefixes: []string{"channels/beta/release/3.12.0-113.1.beta/"},
			})
		case "/archive/channels/stable/release/latest/VERSION":
			_, _ = w.Write([]byte(`{"version":"3.11.2"}`))
		case "/archive/channels/dev/release/latest/VERSION":
			_, _ = w.Write([]byte(`{"version":"3.15.0-210.0.dev"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	eng.SetEndpointsForTesting(srv.URL+"/o", srv.URL+"/archive", srv.Client())

	// Explicit unsupported architecture fails immediately.
	if _, err := eng.FindRelease("latest", "stable", "ppc64"); err == nil {
		t.Fatal("expected unsupported arch error for ppc64")
	}

	// Dev query must NOT trigger FetchRemote GCS catalog crawl.
	devRel, err := eng.FindRelease("dev", "", "")
	if err != nil {
		t.Fatalf("FindRelease(dev) failed: %v", err)
	}
	if devRel.Type != "dev" || devRel.Version != "3.15.0-210.0.dev" || gcsHits != 0 {
		t.Fatalf("unexpected dev release or GCS hits (%d): %#v", gcsHits, devRel)
	}

	// Explicit dev version with x86 alias -> ia32.
	devExplicit, err := eng.FindRelease("3.15.0-210.0.dev", "", "x86")
	if err != nil {
		t.Fatalf("FindRelease(explicit dev, x86) failed: %v", err)
	}
	if devExplicit.Arch != "ia32" || devExplicit.ZipName != "dartsdk-windows-ia32-release.zip" || gcsHits != 0 {
		t.Fatalf("unexpected explicit dev release: %#v", devExplicit)
	}

	// latest via VERSION file.
	latestRel, err := eng.FindRelease("latest", "stable", "x64")
	if err != nil {
		t.Fatalf("FindRelease(latest) failed: %v", err)
	}
	if latestRel.ID != "dart-3.11.2-x64" {
		t.Fatalf("got latest %q, want dart-3.11.2-x64", latestRel.ID)
	}

	// major.minor query picks highest stable patch.
	branchRel, err := eng.FindRelease("3.11", "stable", "arm64")
	if err != nil {
		t.Fatalf("FindRelease(3.11, arm64) failed: %v", err)
	}
	if branchRel.ID != "dart-3.11.2-arm64" {
		t.Fatalf("got branch match %q, want dart-3.11.2-arm64", branchRel.ID)
	}

	// 386 alias maps to ia32.
	ia32Rel, err := eng.FindRelease("3.7.2", "stable", "386")
	if err != nil {
		t.Fatalf("FindRelease(3.7.2, 386) failed: %v", err)
	}
	if ia32Rel.ID != "dart-3.7.2-ia32" {
		t.Fatalf("got %q, want dart-3.7.2-ia32", ia32Rel.ID)
	}
}

func TestDartInstallChecksumAbortVerifyAndCacheClean(t *testing.T) {
	eng, paths, store := newTestDartEngine(t)

	goodZip := makeDartZipBytes(t, true, true)
	goodSum := sha256Hex(goodZip)
	badZip := []byte("not-a-valid-zip-or-wrong-digest")

	var serveBadChecksum bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/o":
			prefix := r.URL.Query().Get("prefix")
			if prefix == "channels/stable/release/" {
				_ = json.NewEncoder(w).Encode(gcsListResponse{
					Prefixes: []string{
						"channels/stable/release/3.11.2/",
						"channels/stable/release/2.19.6/",
					},
				})
				return
			}
			_ = json.NewEncoder(w).Encode(gcsListResponse{})
		case "/archive/channels/stable/release/3.11.2/sdk/dartsdk-windows-x64-release.zip":
			_, _ = w.Write(goodZip)
		case "/archive/channels/stable/release/3.11.2/sdk/dartsdk-windows-x64-release.zip.sha256sum":
			if serveBadChecksum {
				_, _ = w.Write([]byte(strings.Repeat("0", 64) + " *dartsdk-windows-x64-release.zip\n"))
				return
			}
			_, _ = w.Write([]byte(goodSum + " *dartsdk-windows-x64-release.zip\n"))
		case "/archive/channels/stable/release/2.19.6/sdk/dartsdk-windows-arm64-release.zip":
			_, _ = w.Write(badZip)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	eng.SetEndpointsForTesting(srv.URL+"/o", srv.URL+"/archive", srv.Client())

	// Missing .sha256sum (404) aborts cleanly and deletes cached zip.
	if _, err := eng.Install(runtime.InstallOptions{Query: "2.19.6", Type: "stable", Arch: "arm64"}, nil); err == nil {
		t.Fatal("expected error when .sha256sum returns 404")
	}
	if _, err := os.Stat(filepath.Join(paths.EngineVersionsDir("dart"), "dart-2.19.6-arm64")); !os.IsNotExist(err) {
		t.Fatal("expected failed 2.19.6 install to leave versions/ clean")
	}
	if _, err := os.Stat(filepath.Join(paths.EngineDownloadsDir("dart"), "dart-2.19.6-arm64.zip")); !os.IsNotExist(err) {
		t.Fatal("expected failed 2.19.6 install to delete cached zip")
	}

	// Checksum mismatch aborts cleanly.
	serveBadChecksum = true
	if _, err := eng.Install(runtime.InstallOptions{Query: "3.11.2", Type: "stable", Arch: "x64"}, nil); err == nil {
		t.Fatal("expected checksum mismatch error")
	}
	if _, err := os.Stat(filepath.Join(paths.EngineVersionsDir("dart"), "dart-3.11.2-x64")); !os.IsNotExist(err) {
		t.Fatal("expected checksum mismatch to leave versions/ clean")
	}

	// Valid install extracts dart-sdk/ stripped, writes .yawps-dart.json, switches PATH-only.
	serveBadChecksum = false
	var events []platform.ProgressInfo
	res, err := eng.Install(runtime.InstallOptions{Query: "3.11.2", Type: "stable", Arch: "x64", AutoSwitch: true}, func(p platform.ProgressInfo) {
		events = append(events, p)
	})
	if err != nil {
		t.Fatalf("Install(3.11.2) failed: %v", err)
	}
	if res.AlreadyInstalled {
		t.Fatal("expected AlreadyInstalled=false on first install")
	}
	if _, err := os.Stat(filepath.Join(res.TargetDir, "bin", "dart.exe")); err != nil {
		t.Fatalf("expected stripped bin/dart.exe: %v", err)
	}
	if _, err := os.Stat(filepath.Join(res.TargetDir, ".yawps-dart.json")); err != nil {
		t.Fatalf("expected .yawps-dart.json sidecar: %v", err)
	}
	if !strings.Contains(strings.ToLower(store.UserPath), strings.ToLower(eng.PathEntry())) {
		t.Fatalf("expected PATH entry %q in UserPath %q", eng.PathEntry(), store.UserPath)
	}
	if len(store.Vars) != 0 {
		t.Fatalf("Dart must not write any registry env vars, got %#v", store.Vars)
	}

	// Re-installing skips network and returns AlreadyInstalled=true.
	again, err := eng.Install(runtime.InstallOptions{Query: "3.11.2", Type: "stable", Arch: "x64"}, nil)
	if err != nil || !again.AlreadyInstalled {
		t.Fatalf("expected AlreadyInstalled=true on repeat install, got %#v err=%v", again, err)
	}

	// Filtered CleanCache only removes matching zips.
	extraZip := filepath.Join(paths.EngineDownloadsDir("dart"), "dart-3.11.20-x64.zip")
	if err := os.WriteFile(extraZip, []byte("other"), 0644); err != nil {
		t.Fatal(err)
	}
	deleted, err := eng.CleanCache("3.11.2")
	if err != nil || len(deleted) != 1 || filepath.Base(deleted[0]) != "dart-3.11.2-x64.zip" {
		t.Fatalf("unexpected CleanCache filtered result: deleted=%v err=%v", deleted, err)
	}
	if _, err := os.Stat(extraZip); err != nil {
		t.Fatalf("expected dart-3.11.20-x64.zip preserved by token boundary filter: %v", err)
	}
	allDeleted, err := eng.CleanCache("")
	if err != nil || len(allDeleted) != 1 {
		t.Fatalf("expected remaining zip deleted on empty filter, got %v err=%v", allDeleted, err)
	}
}

func TestDartShadowingPubCacheEnableDisableUpdateUninstall(t *testing.T) {
	eng, paths, store := newTestDartEngine(t)

	// Seed two stable 3.11 versions + standalone flutter/bin/dart.bat directory.
	for _, id := range []string{"dart-3.11.1-x64", "dart-3.11.0-x64"} {
		vDir := filepath.Join(paths.EngineVersionsDir("dart"), id)
		if err := os.MkdirAll(filepath.Join(vDir, "bin"), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(vDir, "bin", "dart.exe"), []byte("exe"), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(vDir, ".yawps-dart.json"), []byte(`{"channel":"stable","arch":"x64"}`), 0644); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := eng.Switch("3.11.1"); err != nil {
		t.Fatalf("Switch(3.11.1) failed: %v", err)
	}

	// Simulate Flutter's bin\dart.bat preceding Dart's current\bin\dart.exe on PATH.
	flutterBin := filepath.Join(paths.EngineCurrentLink("flutter"), "bin")
	if err := os.MkdirAll(flutterBin, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(flutterBin, "dart.bat"), []byte("@echo off"), 0755); err != nil {
		t.Fatal(err)
	}
	store.EffectivePathDirs = []string{flutterBin, eng.PathEntry()}

	ps := eng.GetPathStatus()
	if ps.IsPrimary {
		t.Fatal("expected IsPrimary=false when flutter/current/bin/dart.bat precedes dart/current/bin/dart.exe")
	}
	if len(ps.ActiveLocations) != 2 || !strings.HasSuffix(ps.ActiveLocations[0], "dart.bat") || !strings.HasSuffix(ps.ActiveLocations[1], "dart.exe") {
		t.Fatalf("unexpected ActiveLocations: %#v", ps.ActiveLocations)
	}
	if len(ps.EnvVars) != 1 || ps.EnvVars[0].Name != "PUB_CACHE" || ps.EnvVars[0].IsConfigured {
		t.Fatalf("expected default read-only PUB_CACHE entry, got %#v", ps.EnvVars)
	}
	if len(store.Vars) != 0 {
		t.Fatal("GetPathStatus must never write PUB_CACHE to User Env")
	}

	// Explicit PUB_CACHE override shows IsConfigured=true read-only.
	store.Vars["PUB_CACHE"] = `D:\custom\pub-cache`
	ps2 := eng.GetPathStatus()
	if !ps2.EnvVars[0].IsConfigured || ps2.EnvVars[0].Value != `D:\custom\pub-cache` {
		t.Fatalf("expected explicit PUB_CACHE reported read-only, got %#v", ps2.EnvVars)
	}

	// Disable unlinks junction & removes PATH, preserving installed versions; Enable restores 3.11.1.
	if err := eng.Disable(); err != nil {
		t.Fatalf("Disable failed: %v", err)
	}
	if eng.GetCurrent() != nil || len(eng.ListInstalled()) != 2 {
		t.Fatalf("expected current=nil and 2 installed versions after Disable")
	}
	if err := eng.Enable(); err != nil {
		t.Fatalf("Enable failed: %v", err)
	}
	if cur := eng.GetCurrent(); cur == nil || cur.ID != "dart-3.11.1-x64" {
		t.Fatalf("expected Enable to restore dart-3.11.1-x64, got %#v", cur)
	}

	// CheckUpdates & Update: must pick 3.11.6 (same 3.11 branch) and ignore 3.12.0.
	patchZip := makeDartZipBytes(t, true, true)
	patchSum := sha256Hex(patchZip)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/o":
			if r.URL.Query().Get("prefix") == "channels/stable/release/" {
				_ = json.NewEncoder(w).Encode(gcsListResponse{
					Prefixes: []string{
						"channels/stable/release/3.12.0/",
						"channels/stable/release/3.11.6/",
						"channels/stable/release/3.11.1/",
					},
				})
				return
			}
			_ = json.NewEncoder(w).Encode(gcsListResponse{})
		case "/archive/channels/stable/release/3.11.6/sdk/dartsdk-windows-x64-release.zip":
			_, _ = w.Write(patchZip)
		case "/archive/channels/stable/release/3.11.6/sdk/dartsdk-windows-x64-release.zip.sha256sum":
			_, _ = w.Write([]byte(patchSum + " *dartsdk-windows-x64-release.zip\n"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	eng.SetEndpointsForTesting(srv.URL+"/o", srv.URL+"/archive", srv.Client())

	updates, err := eng.CheckUpdates()
	if err != nil || len(updates) != 2 {
		t.Fatalf("expected 2 same-branch updates (for 3.11.1 and 3.11.0), got %#v err=%v", updates, err)
	}
	for _, u := range updates {
		if u.LatestVersion != "3.11.6" {
			t.Fatalf("expected update only to 3.11.6 (not 3.12.0), got %#v", u)
		}
	}

	uRes, err := eng.Update("dart-3.11.1-x64", nil)
	if err != nil || !uRes.Updated || !uRes.Switched || uRes.NewVersion != "3.11.6" {
		t.Fatalf("unexpected Update result: %#v err=%v", uRes, err)
	}
	if cur := eng.GetCurrent(); cur == nil || cur.ID != "dart-3.11.6-x64" {
		t.Fatalf("expected current switched to dart-3.11.6-x64, got %#v", cur)
	}

	// File-lock error on Uninstall surfaces actionable hint.
	eng.SetRemoveAllForTesting(func(string) error {
		return errors.New("The process cannot access the file because it is being used by another process.")
	})
	if _, err := eng.Uninstall(runtime.UninstallOptions{VersionID: "3.11.0", AutoSwitch: true}); err == nil || !strings.Contains(err.Error(), "dart") {
		t.Fatalf("expected lock hint on uninstall error, got %v", err)
	}
	eng.SetRemoveAllForTesting(os.RemoveAll)

	// Uninstall active version falls back to 3.11.1; removing remaining versions unlinks PATH.
	unRes, err := eng.Uninstall(runtime.UninstallOptions{VersionID: "3.11.6", AutoSwitch: true})
	if err != nil || !unRes.WasActive || unRes.SwitchedTo == nil || unRes.SwitchedTo.ID != "dart-3.11.1-x64" {
		t.Fatalf("unexpected Uninstall fallback: %#v err=%v", unRes, err)
	}
	if _, err := eng.Uninstall(runtime.UninstallOptions{VersionID: "3.11.1", AutoSwitch: false}); err != nil {
		t.Fatal(err)
	}
	if _, err := eng.Uninstall(runtime.UninstallOptions{VersionID: "3.11.0", AutoSwitch: false}); err != nil {
		t.Fatal(err)
	}
	if eng.GetCurrent() != nil || eng.GetPathStatus().IsInUserPath {
		t.Fatal("expected junction and PATH removed after last Dart version uninstalled")
	}
}
