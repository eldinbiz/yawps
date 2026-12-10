package golang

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

	"yawps/pkg/platform"
	"yawps/pkg/runtime"
)

func createSampleGoZip(t *testing.T, zipPath string, versionText string) string {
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
	add("go/bin/go.exe", "go-bin-"+versionText)
	add("go/bin/gofmt.exe", "gofmt-bin")
	add("go/VERSION", "go"+versionText+"\n")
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

func seedInstalledGo(t *testing.T, paths *platform.Paths, id string) string {
	t.Helper()
	vDir := filepath.Join(paths.EngineVersionsDir("go"), id)
	binDir := filepath.Join(vDir, "bin")
	if err := os.MkdirAll(binDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(binDir, "go.exe"), []byte("exe"), 0755); err != nil {
		t.Fatal(err)
	}
	return vDir
}

func TestCompareGoVersionsAndCatalogParsing(t *testing.T) {
	if CompareGoVersions("1.25.0", "1.25rc2") <= 0 {
		t.Fatal("expected 1.25.0 > 1.25rc2")
	}
	if CompareGoVersions("1.25rc2", "1.25rc1") <= 0 {
		t.Fatal("expected 1.25rc2 > 1.25rc1")
	}
	if CompareGoVersions("1.25rc1", "1.25beta1") <= 0 {
		t.Fatal("expected 1.25rc1 > 1.25beta1")
	}
	if CompareGoVersions("1.20", "1.20.0") != 0 {
		t.Fatal("expected 1.20 == 1.20.0")
	}
	if CompareGoVersions("1.24.2", "1.20") <= 0 {
		t.Fatal("expected 1.24.2 > 1.20")
	}

	tmp := t.TempDir()
	zip1242 := createSampleGoZip(t, filepath.Join(tmp, "go1.24.2.windows-amd64.zip"), "1.24.2")
	zip1242Bytes, err := os.ReadFile(filepath.Join(tmp, "go1.24.2.windows-amd64.zip"))
	if err != nil {
		t.Fatal(err)
	}

	catalogJSON := fmt.Sprintf(`[
		{
			"version": "go1.20",
			"stable": true,
			"files": [
				{"filename": "go1.20.windows-amd64.zip", "os": "windows", "arch": "amd64", "sha256": "abc", "size": 65000000, "kind": "archive"}
			]
		},
		{
			"version": "go1.25beta1",
			"stable": false,
			"files": [
				{"filename": "go1.25beta1.windows-amd64.zip", "os": "windows", "arch": "amd64", "sha256": "beta1", "size": 70000000, "kind": "archive"}
			]
		},
		{
			"version": "go1.25rc2",
			"stable": false,
			"files": [
				{"filename": "go1.25rc2.windows-amd64.zip", "os": "windows", "arch": "amd64", "sha256": "rc2", "size": 71000000, "kind": "archive"}
			]
		},
		{
			"version": "go1.24.2",
			"stable": true,
			"files": [
				{"filename": "go1.24.2.windows-amd64.zip", "os": "windows", "arch": "amd64", "sha256": "%s", "size": 78643200, "kind": "archive"},
				{"filename": "go1.24.2.windows-amd64.msi", "os": "windows", "arch": "amd64", "sha256": "msi", "size": 78643200, "kind": "installer"},
				{"filename": "go1.24.2.windows-386.zip", "os": "windows", "arch": "386", "sha256": "sha386", "size": 68157440, "kind": "archive"},
				{"filename": "go1.24.2.windows-arm64.zip", "os": "windows", "arch": "arm64", "sha256": "shaarm", "size": 73400320, "kind": "archive"},
				{"filename": "go1.24.2.linux-amd64.tar.gz", "os": "linux", "arch": "amd64", "sha256": "lin", "size": 70000000, "kind": "archive"}
			]
		}
	]`, zip1242)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/dl/":
			_, _ = w.Write([]byte(catalogJSON))
		case "/primary/go1.24.2.windows-amd64.zip":
			// Force fallback to /fallback/
			w.WriteHeader(http.StatusNotFound)
		case "/fallback/go1.24.2.windows-amd64.zip":
			_, _ = w.Write(zip1242Bytes)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	baseDir := filepath.Join(tmp, "yawps")
	paths := platform.NewPaths(baseDir)
	store := platform.NewMemoryEnvStore()
	env := platform.NewEnvManager(store)
	eng := NewEngine(paths, env, platform.NewDefaultJunctionOps())
	eng.SetEndpointsForTesting(srv.URL+"/dl/", srv.URL+"/primary/", srv.URL+"/fallback/", srv.Client())

	all, err := eng.FetchRemote()
	if err != nil {
		t.Fatalf("FetchRemote failed: %v", err)
	}
	if len(all) != 6 {
		t.Fatalf("expected 6 Windows archive releases (excluding msi/linux), got %d", len(all))
	}
	// Descending sort: 1.25rc2 > 1.25beta1 > 1.24.2 > 1.20
	if all[0].Version != "1.25rc2" || all[1].Version != "1.25beta1" || all[2].Version != "1.24.2" || all[len(all)-1].Version != "1.20" {
		t.Fatalf("unexpected release sort order: %+v", []string{all[0].Version, all[1].Version, all[2].Version, all[len(all)-1].Version})
	}
	if all[2].Type != "stable" || all[0].Type != "unstable" {
		t.Fatalf("expected stable/unstable type mapping, got %s/%s", all[2].Type, all[0].Type)
	}
	if all[2].URL != srv.URL+"/primary/go1.24.2.windows-amd64.zip" || all[2].ArchiveURL != srv.URL+"/fallback/go1.24.2.windows-amd64.zip" {
		t.Fatalf("unexpected primary/fallback URLs: %+v", all[2])
	}

	// Query resolution: latest ignores pre-releases
	rLatest, err := eng.FindRelease("latest", "", "")
	if err != nil || rLatest.ID != "go-1.24.2-amd64" {
		t.Fatalf("FindRelease(latest) = %+v err=%v", rLatest, err)
	}
	// Explicit pre-release query succeeds under default stable filter
	rRC, err := eng.FindRelease("1.25rc2", "", "")
	if err != nil || rRC.ID != "go-1.25rc2-amd64" {
		t.Fatalf("FindRelease(1.25rc2) = %+v err=%v", rRC, err)
	}
	// Unstable flag matches branch 1.25
	rUnstable, err := eng.FindRelease("1.25", "unstable", "amd64")
	if err != nil || rUnstable.ID != "go-1.25rc2-amd64" {
		t.Fatalf("FindRelease(1.25, unstable) = %+v err=%v", rUnstable, err)
	}
	// Exact ID & x86 normalization
	r386, err := eng.FindRelease("1.24.2", "", "x86")
	if err != nil || r386.ID != "go-1.24.2-386" {
		t.Fatalf("FindRelease(x86) = %+v err=%v", r386, err)
	}
	if _, err := eng.FindRelease("9.9", "", ""); err == nil {
		t.Fatal("expected unmatched query error")
	}

	// Install via fallback URL + SHA-256 + StripPrefix("go/") + AutoSwitch
	var stages []string
	res, err := eng.Install(runtime.InstallOptions{
		Query:      "1.24",
		AutoSwitch: true,
	}, func(p platform.ProgressInfo) {
		stages = append(stages, p.Stage)
	})
	if err != nil || res.AlreadyInstalled {
		t.Fatalf("Install failed: res=%+v err=%v", res, err)
	}
	goExePath := filepath.Join(res.TargetDir, "bin", "go.exe")
	if _, err := os.Stat(goExePath); err != nil {
		t.Fatalf("expected stripped go/bin/go.exe at %s: %v", goExePath, err)
	}
	if !env.IsDirectoryInUserPath(eng.PathEntry()) {
		t.Fatal("expected engines/go/current/bin in User PATH after AutoSwitch install")
	}
	goroot, ok, _ := env.GetUserEnvVar("GOROOT")
	if !ok || goroot != filepath.Clean(eng.CurrentLink()) {
		t.Fatalf("expected GOROOT=%q, got %q (ok=%v)", eng.CurrentLink(), goroot, ok)
	}

	// Idempotent repeat install
	res2, err := eng.Install(runtime.InstallOptions{Release: res.Release}, nil)
	if err != nil || !res2.AlreadyInstalled {
		t.Fatalf("expected AlreadyInstalled=true on second install, got res=%+v err=%v", res2, err)
	}

	// Filtered CleanCache
	otherZip := filepath.Join(paths.EngineDownloadsDir("go"), "go1.20.windows-amd64.zip")
	if err := os.WriteFile(otherZip, []byte("other"), 0644); err != nil {
		t.Fatal(err)
	}
	deleted, err := eng.CleanCache("1.24.2")
	if err != nil || len(deleted) != 1 {
		t.Fatalf("expected 1 deleted zip for 1.24.2, got %v err=%v", deleted, err)
	}
	if _, err := os.Stat(otherZip); err != nil {
		t.Fatalf("expected go1.20 zip preserved, err=%v", err)
	}
}

func TestInstallChecksumMismatchAndRemoteError(t *testing.T) {
	tmp := t.TempDir()
	zipPath := filepath.Join(tmp, "bad.zip")
	_ = createSampleGoZip(t, zipPath, "1.24.2")
	badBytes, _ := os.ReadFile(zipPath)

	errSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/dl/" {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write(badBytes)
	}))
	defer errSrv.Close()

	paths := platform.NewPaths(filepath.Join(tmp, "yawps"))
	eng := NewEngine(paths, platform.NewEnvManager(platform.NewMemoryEnvStore()), platform.NewDefaultJunctionOps())
	eng.SetEndpointsForTesting(errSrv.URL+"/dl/", errSrv.URL+"/files/", errSrv.URL+"/files/", errSrv.Client())

	if _, err := eng.FetchRemote(); err == nil {
		t.Fatal("expected error on HTTP 503 catalog response")
	}

	_, err := eng.Install(runtime.InstallOptions{
		Release: &runtime.ReleaseInfo{
			ID:      "go-1.24.2-amd64",
			Version: "1.24.2",
			Arch:    "amd64",
			ZipName: "go1.24.2.windows-amd64.zip",
			URL:     errSrv.URL + "/files/go1.24.2.windows-amd64.zip",
			SHA256:  strings.Repeat("0", 64),
		},
	}, nil)
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "checksum") {
		t.Fatalf("expected checksum mismatch error, got %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(paths.EngineVersionsDir("go"), "go-1.24.2-amd64")); !os.IsNotExist(statErr) {
		t.Fatal("expected version dir not created on checksum mismatch")
	}
}

func TestSwitchDisableEnableCustomGorootAndPrecedence(t *testing.T) {
	tmp := t.TempDir()
	paths := platform.NewPaths(filepath.Join(tmp, "yawps"))
	store := platform.NewMemoryEnvStore()
	env := platform.NewEnvManager(store)
	eng := NewEngine(paths, env, platform.NewDefaultJunctionOps())

	seedInstalledGo(t, paths, "go-1.23.6-amd64")
	seedInstalledGo(t, paths, "go-1.24.2-amd64")

	// External go.exe precedes YAWPS in PATH
	extBin := filepath.Join(tmp, "external-go", "bin")
	_ = os.MkdirAll(extBin, 0755)
	_ = os.WriteFile(filepath.Join(extBin, "go.exe"), []byte("ext"), 0755)
	store.EffectivePathDirs = []string{extBin, eng.PathEntry()}

	cur, err := eng.Switch("1.23")
	if err != nil || cur.ID != "go-1.23.6-amd64" {
		t.Fatalf("Switch(1.23) failed: cur=%+v err=%v", cur, err)
	}

	ps := eng.GetPathStatus()
	if !ps.IsInUserPath || ps.IsPrimary || len(ps.ActiveLocations) != 2 {
		t.Fatalf("unexpected PathStatus with external precedence: %+v", ps)
	}
	if ps.PathEntry != eng.PathEntry() || ps.CurrentLink != eng.CurrentLink() {
		t.Fatalf("unexpected PathEntry/CurrentLink: %+v", ps)
	}
	if len(ps.EnvVars) < 2 || ps.EnvVars[0].Name != "GOROOT" || !ps.EnvVars[0].IsConfigured || ps.EnvVars[1].Name != "GOPATH" {
		t.Fatalf("unexpected EnvVars: %+v", ps.EnvVars)
	}

	// Disable cleans YAWPS-managed GOROOT, User PATH, and junction while keeping installed versions
	if err := eng.Disable(); err != nil {
		t.Fatalf("Disable failed: %v", err)
	}
	if eng.GetCurrent() != nil || env.IsDirectoryInUserPath(eng.PathEntry()) {
		t.Fatal("expected junction unlinked and PathEntry removed on Disable")
	}
	if _, exists, _ := env.GetUserEnvVar("GOROOT"); exists {
		t.Fatal("expected YAWPS-managed GOROOT removed on Disable")
	}
	if len(eng.ListInstalled()) != 2 {
		t.Fatal("expected installed Go versions preserved on Disable")
	}

	// Custom user GOROOT must NOT be deleted by Disable / RemovePath
	if err := env.SetUserEnvVar("GOROOT", `D:\custom-go`); err != nil {
		t.Fatal(err)
	}
	if err := eng.RemovePath(); err != nil {
		t.Fatalf("RemovePath failed: %v", err)
	}
	customVal, exists, _ := env.GetUserEnvVar("GOROOT")
	if !exists || customVal != `D:\custom-go` {
		t.Fatalf("expected custom GOROOT preserved, got %q (exists=%v)", customVal, exists)
	}

	// Enable restores lastActiveId (1.23.6), PATH, and GOROOT
	if err := eng.Enable(); err != nil {
		t.Fatalf("Enable failed: %v", err)
	}
	if cur := eng.GetCurrent(); cur == nil || cur.ID != "go-1.23.6-amd64" {
		t.Fatalf("expected restored active 1.23.6, got %+v", cur)
	}
	if gorootVal, ok, _ := env.GetUserEnvVar("GOROOT"); !ok || gorootVal != filepath.Clean(eng.CurrentLink()) {
		t.Fatalf("expected GOROOT restored to %q, got %q", eng.CurrentLink(), gorootVal)
	}
}

func TestCheckUpdatesUpdateAndUninstallGo(t *testing.T) {
	tmp := t.TempDir()
	zip1242 := createSampleGoZip(t, filepath.Join(tmp, "go1.24.2.windows-amd64.zip"), "1.24.2")
	zip1242Bytes, _ := os.ReadFile(filepath.Join(tmp, "go1.24.2.windows-amd64.zip"))
	zip1250 := createSampleGoZip(t, filepath.Join(tmp, "go1.25.0.windows-amd64.zip"), "1.25.0")
	zip1250Bytes, _ := os.ReadFile(filepath.Join(tmp, "go1.25.0.windows-amd64.zip"))

	catalog := fmt.Sprintf(`[
		{"version":"go1.25.0","stable":true,"files":[{"filename":"go1.25.0.windows-amd64.zip","os":"windows","arch":"amd64","sha256":"%s","size":75000000,"kind":"archive"}]},
		{"version":"go1.24.2","stable":true,"files":[{"filename":"go1.24.2.windows-amd64.zip","os":"windows","arch":"amd64","sha256":"%s","size":75000000,"kind":"archive"}]}
	]`, zip1250, zip1242)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/dl/":
			_, _ = w.Write([]byte(catalog))
		case "/files/go1.24.2.windows-amd64.zip":
			_, _ = w.Write(zip1242Bytes)
		case "/files/go1.25.0.windows-amd64.zip":
			_, _ = w.Write(zip1250Bytes)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	paths := platform.NewPaths(filepath.Join(tmp, "yawps"))
	store := platform.NewMemoryEnvStore()
	env := platform.NewEnvManager(store)
	eng := NewEngine(paths, env, platform.NewDefaultJunctionOps())
	eng.SetEndpointsForTesting(srv.URL+"/dl/", srv.URL+"/files/", srv.URL+"/files/", srv.Client())

	seedInstalledGo(t, paths, "go-1.24.1-amd64")
	seedInstalledGo(t, paths, "go-1.25rc1-amd64")
	if _, err := eng.Switch("1.24.1"); err != nil {
		t.Fatal(err)
	}

	updates, err := eng.CheckUpdates()
	if err != nil || len(updates) != 2 {
		t.Fatalf("expected 2 updates (1.24.1->1.24.2 and 1.25rc1->1.25.0), got %+v err=%v", updates, err)
	}

	// Update active 1.24.1 -> 1.24.2 switches active junction
	uRes, err := eng.Update("go-1.24.1-amd64", nil)
	if err != nil || !uRes.Updated || !uRes.Switched || uRes.NewVersion != "1.24.2" {
		t.Fatalf("unexpected Update result: res=%+v err=%v", uRes, err)
	}
	if cur := eng.GetCurrent(); cur == nil || cur.ID != "go-1.24.2-amd64" {
		t.Fatalf("expected active Go switched to 1.24.2, got %+v", cur)
	}

	// Update pre-release 1.25rc1 -> 1.25.0 (inactive remains inactive)
	uPre, err := eng.Update("1.25rc1", nil)
	if err != nil || !uPre.Updated || uPre.Switched || uPre.NewVersion != "1.25.0" {
		t.Fatalf("unexpected pre-release Update result: res=%+v err=%v", uPre, err)
	}

	// Uninstall active 1.24.2 with AutoSwitch falls back to highest remaining (1.25.0)
	unRes, err := eng.Uninstall(runtime.UninstallOptions{VersionID: "1.24.2", AutoSwitch: true, CleanCache: true})
	if err != nil || !unRes.WasActive || unRes.SwitchedTo == nil || unRes.SwitchedTo.ID != "go-1.25.0-amd64" {
		t.Fatalf("unexpected Uninstall fallback result: res=%+v err=%v", unRes, err)
	}
	if len(unRes.DeletedCacheFiles) != 1 {
		t.Fatalf("expected cached 1.24.2 zip deleted, got %v", unRes.DeletedCacheFiles)
	}

	// Uninstall remaining versions -> sole-version uninstall unlinks junction and cleans YAWPS GOROOT
	_, _ = eng.Uninstall(runtime.UninstallOptions{VersionID: "1.25rc1", AutoSwitch: false})
	_, _ = eng.Uninstall(runtime.UninstallOptions{VersionID: "1.24.1", AutoSwitch: false})
	unLast, err := eng.Uninstall(runtime.UninstallOptions{VersionID: "1.25.0", AutoSwitch: true})
	if err != nil || !unLast.WasActive || unLast.SwitchedTo != nil {
		t.Fatalf("unexpected final Uninstall result: res=%+v err=%v", unLast, err)
	}
	if eng.GetCurrent() != nil {
		t.Fatal("expected nil current after uninstalling sole remaining Go version")
	}
	if _, exists, _ := env.GetUserEnvVar("GOROOT"); exists {
		t.Fatal("expected YAWPS-managed GOROOT removed after uninstalling sole active Go version")
	}
}
