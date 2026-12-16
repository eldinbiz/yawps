package nodejs

import (
	"encoding/json"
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

func TestResolveChecksumPrimaryFallbackMissingAndFailure(t *testing.T) {
	const digest = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	const filename = "node-v24.11.1-win-x64.zip"

	mode := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/dist/v24.11.1/SHASUMS256.txt":
			if mode == 0 {
				_, _ = fmt.Fprintf(w, "%s  %s\n", digest, filename)
				return
			}
			if mode == 2 {
				_, _ = w.Write([]byte("abc other.zip\n"))
				return
			}
			w.WriteHeader(http.StatusNotFound)
		case "/fallback/v24.11.1/SHASUMS256.txt":
			if mode == 1 {
				_, _ = fmt.Fprintf(w, "%s  %s\n", digest, filename)
				return
			}
			if mode == 2 {
				_, _ = w.Write([]byte("abc other.zip\n"))
				return
			}
			w.WriteHeader(http.StatusNotFound)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	eng, _, _ := newNodeTestEngine(t)
	eng.SetEndpointsForTesting(srv.URL+"/dist/index.json", srv.URL+"/dist/", srv.URL+"/fallback/", srv.Client())
	rel := &runtime.ReleaseInfo{Version: "24.11.1", Arch: "x64", ZipName: filename}

	got, err := eng.resolveChecksum(rel)
	if err != nil || got != digest {
		t.Fatalf("primary checksum: got %q err=%v", got, err)
	}

	mode = 1
	got, err = eng.resolveChecksum(rel)
	if err != nil || got != digest {
		t.Fatalf("fallback checksum: got %q err=%v", got, err)
	}

	mode = 2
	if _, err := eng.resolveChecksum(rel); err == nil || !strings.Contains(err.Error(), "does not contain") {
		t.Fatalf("expected missing filename error, got %v", err)
	}

	mode = 3
	if _, err := eng.resolveChecksum(rel); err == nil || !strings.Contains(err.Error(), "failed to fetch") {
		t.Fatalf("expected both-URL fetch failure, got %v", err)
	}
}

func TestInstallFullLayoutFallbackSidecarAndIdempotence(t *testing.T) {
	tmp := t.TempDir()
	id := "node-v24.11.1-win-x64"
	zipPath := filepath.Join(tmp, id+".zip")
	digest := createNodeZip(t, zipPath, id, true)
	zipBytes, err := os.ReadFile(zipPath)
	if err != nil {
		t.Fatal(err)
	}

	catalog := `[
	  {
	    "version": "v24.11.1",
	    "date": "2025-03-01",
	    "files": ["linux-x64", "win-x64-zip"],
	    "npm": "10.9.0",
	    "modules": "137",
	    "lts": "Krypton",
	    "security": false
	  }
	]`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/dist/index.json":
			_, _ = w.Write([]byte(catalog))
		case "/dist/v24.11.1/" + id + ".zip":
			w.WriteHeader(http.StatusNotFound)
		case "/fallback/v24.11.1/" + id + ".zip":
			_, _ = w.Write(zipBytes)
		case "/dist/v24.11.1/SHASUMS256.txt":
			w.WriteHeader(http.StatusNotFound)
		case "/fallback/v24.11.1/SHASUMS256.txt":
			_, _ = fmt.Fprintf(w, "%s  %s.zip\n", digest, id)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	eng, paths, store := newNodeTestEngine(t)
	eng.SetEndpointsForTesting(srv.URL+"/dist/index.json", srv.URL+"/dist/", srv.URL+"/fallback/", srv.Client())

	incompleteDir := filepath.Join(paths.EngineVersionsDir("node"), id)
	if err := os.MkdirAll(incompleteDir, 0755); err != nil {
		t.Fatal(err)
	}
	staleFile := filepath.Join(incompleteDir, "stale.txt")
	if err := os.WriteFile(staleFile, []byte("stale"), 0644); err != nil {
		t.Fatal(err)
	}

	var stages []string
	res, err := eng.Install(runtime.InstallOptions{Query: "24", AutoSwitch: true}, func(p platform.ProgressInfo) {
		stages = append(stages, p.Stage)
	})
	if err != nil {
		t.Fatalf("Install failed: %v", err)
	}
	if res.AlreadyInstalled {
		t.Fatal("expected fresh install")
	}
	if res.TargetDir != filepath.Join(paths.EngineVersionsDir("node"), id) {
		t.Fatalf("unexpected target dir %q", res.TargetDir)
	}
	for _, required := range []string{
		filepath.Join(res.TargetDir, "node.exe"),
		filepath.Join(res.TargetDir, "npm.cmd"),
		filepath.Join(res.TargetDir, "node_modules", "npm", "bin", "npm-cli.js"),
		filepath.Join(res.TargetDir, ".yawps-node.json"),
	} {
		if _, err := os.Stat(required); err != nil {
			t.Fatalf("expected extracted file %s: %v", required, err)
		}
	}
	if _, err := os.Stat(filepath.Join(res.TargetDir, id)); !os.IsNotExist(err) {
		t.Fatalf("expected dynamic StripPrefix to remove archive root, err=%v", err)
	}
	if _, err := os.Stat(staleFile); !os.IsNotExist(err) {
		t.Fatalf("expected stale incomplete-install file removed before extraction, err=%v", err)
	}
	cachedZip := filepath.Join(paths.EngineDownloadsDir("node"), id+".zip")
	if _, err := os.Stat(cachedZip); err != nil {
		t.Fatalf("expected cached archive %s: %v", cachedZip, err)
	}
	if _, err := os.Stat(cachedZip + ".part"); !os.IsNotExist(err) {
		t.Fatalf("expected atomic download to remove .part file, err=%v", err)
	}

	rawSidecar, err := os.ReadFile(filepath.Join(res.TargetDir, ".yawps-node.json"))
	if err != nil {
		t.Fatal(err)
	}
	var sidecar nodeSidecar
	if err := json.Unmarshal(rawSidecar, &sidecar); err != nil {
		t.Fatal(err)
	}
	if sidecar.LTS != "Krypton" || sidecar.NPM != "10.9.0" || sidecar.Modules != "137" ||
		sidecar.Arch != "x64" || sidecar.Date != "2025-03-01" || sidecar.Security {
		t.Fatalf("unexpected sidecar: %+v", sidecar)
	}

	if cur := eng.GetCurrent(); cur == nil || cur.ID != id {
		t.Fatalf("expected auto-switched current %s, got %+v", id, cur)
	}
	if !userPathHas(store, eng.PathEntry()) {
		t.Fatalf("expected root PATH entry %q after AutoSwitch", eng.PathEntry())
	}
	cfg, _ := platform.LoadConfig(paths)
	if nodeCfg := cfg.EngineSettings("node"); !nodeCfg.Enabled || nodeCfg.LastActiveID != id {
		t.Fatalf("expected AutoSwitch install to enable node with lastActiveId %s, got %+v", id, nodeCfg)
	}

	for _, want := range []string{"resolving", "downloading", "verifying", "extracting", "configuring", "completed"} {
		found := false
		for _, stage := range stages {
			if stage == want {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("expected progress stage %q in %v", want, stages)
		}
	}

	res2, err := eng.Install(runtime.InstallOptions{Release: res.Release}, nil)
	if err != nil || !res2.AlreadyInstalled {
		t.Fatalf("expected alreadyInstalled on repeat install, got res=%+v err=%v", res2, err)
	}
}

func userPathHas(store *platform.MemoryEnvStore, dir string) bool {
	for _, part := range strings.Split(store.UserPath, ";") {
		if strings.EqualFold(strings.TrimSpace(part), strings.TrimSpace(dir)) {
			return true
		}
	}
	return false
}

func TestNormalizeNodeReleaseCanonicalizesVersionAndArch(t *testing.T) {
	eng, _, _ := newNodeTestEngine(t)
	rel := &runtime.ReleaseInfo{Version: "v24.11.1", Arch: "amd64"}
	eng.normalizeNodeRelease(rel)
	if rel.Version != "24.11.1" || rel.Arch != "x64" {
		t.Fatalf("expected canonical version/arch, got %+v", rel)
	}
	if rel.ID != "node-v24.11.1-win-x64" || rel.ZipName != "node-v24.11.1-win-x64.zip" {
		t.Fatalf("unexpected canonical ID/ZipName: %+v", rel)
	}
	if !strings.HasSuffix(rel.URL, "/v24.11.1/node-v24.11.1-win-x64.zip") ||
		!strings.HasSuffix(rel.ArchiveURL, "/v24.11.1/node-v24.11.1-win-x64.zip") {
		t.Fatalf("unexpected canonical URLs: %+v", rel)
	}

	rel386 := &runtime.ReleaseInfo{Version: "V24.11.1", Arch: "386"}
	eng.normalizeNodeRelease(rel386)
	if rel386.Version != "24.11.1" || rel386.Arch != "x86" || rel386.ID != "node-v24.11.1-win-x86" {
		t.Fatalf("expected 386 -> x86 canonicalization, got %+v", rel386)
	}
}

func TestInstallAlreadyInstalledAutoSwitchReenablesDisabledEngine(t *testing.T) {
	eng, paths, store := newNodeTestEngine(t)
	seedInstalledNode(t, paths, "node-v24.11.1-win-x64", seedNodeOptions{LTS: "Krypton"})
	if _, err := eng.Switch("24.11.1"); err != nil {
		t.Fatal(err)
	}
	if err := eng.Disable(); err != nil {
		t.Fatal(err)
	}
	if eng.GetCurrent() != nil {
		t.Fatal("expected disabled engine with no current")
	}

	res, err := eng.Install(runtime.InstallOptions{
		Release:    &runtime.ReleaseInfo{Version: "24.11.1", Arch: "x64"},
		AutoSwitch: true,
	}, nil)
	if err != nil {
		t.Fatalf("Install already-installed failed: %v", err)
	}
	if !res.AlreadyInstalled {
		t.Fatal("expected alreadyInstalled result")
	}
	if cur := eng.GetCurrent(); cur == nil || cur.ID != "node-v24.11.1-win-x64" {
		t.Fatalf("expected AutoSwitch to re-enable and link Node, got %+v", cur)
	}
	if !userPathHas(store, eng.PathEntry()) {
		t.Fatal("expected root PATH restored by AutoSwitch already-installed path")
	}
}

func TestInstallWithoutAutoSwitchEnablesFreshEngineWithoutSwitchingActiveVersion(t *testing.T) {
	tmp := t.TempDir()
	id := "node-v26.15.0-win-x64"
	zipPath := filepath.Join(tmp, id+".zip")
	digest := createNodeZip(t, zipPath, id, true)
	zipBytes, _ := os.ReadFile(zipPath)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/dist/v26.15.0/" + id + ".zip":
			_, _ = w.Write(zipBytes)
		case "/dist/v26.15.0/SHASUMS256.txt":
			_, _ = fmt.Fprintf(w, "%s  %s.zip\n", digest, id)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	eng, paths, store := newNodeTestEngine(t)
	eng.SetEndpointsForTesting(srv.URL+"/dist/index.json", srv.URL+"/dist/", srv.URL+"/fallback/", srv.Client())

	// Fresh engine: AutoSwitch false still auto-enables/links the new version.
	if _, err := eng.Install(runtime.InstallOptions{
		Release: &runtime.ReleaseInfo{Version: "26.15.0", Arch: "x64"},
	}, nil); err != nil {
		t.Fatalf("fresh Install without AutoSwitch failed: %v", err)
	}
	if cur := eng.GetCurrent(); cur == nil || cur.ID != id {
		t.Fatalf("expected fresh install to auto-enable/link %s, got %+v", id, cur)
	}
	if !userPathHas(store, eng.PathEntry()) {
		t.Fatal("expected root PATH after fresh auto-enable")
	}

	// Existing active version must not be replaced by a non-auto-switch install.
	if _, err := eng.Switch("26.15.0"); err != nil {
		t.Fatal(err)
	}
	id24 := "node-v24.11.1-win-x64"
	seedInstalledNode(t, paths, id24, seedNodeOptions{LTS: "Krypton"})
	if _, err := eng.Install(runtime.InstallOptions{
		Release: &runtime.ReleaseInfo{Version: "24.11.1", Arch: "x64"},
	}, nil); err != nil {
		t.Fatalf("second Install without AutoSwitch failed: %v", err)
	}
	if cur := eng.GetCurrent(); cur == nil || cur.ID != id {
		t.Fatalf("expected active %s to remain, got %+v", id, cur)
	}
}

func TestInstallChecksumMismatchDeletesCachedArchive(t *testing.T) {
	tmp := t.TempDir()
	id := "node-v24.11.1-win-x64"
	zipPath := filepath.Join(tmp, id+".zip")
	_ = createNodeZip(t, zipPath, id, true)
	zipBytes, _ := os.ReadFile(zipPath)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/dist/v24.11.1/" + id + ".zip":
			_, _ = w.Write(zipBytes)
		case "/dist/v24.11.1/SHASUMS256.txt":
			_, _ = fmt.Fprintf(w, "%s  %s.zip\n", strings.Repeat("0", 64), id)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	eng, paths, _ := newNodeTestEngine(t)
	eng.SetEndpointsForTesting(srv.URL+"/dist/index.json", srv.URL+"/dist/", srv.URL+"/fallback/", srv.Client())

	_, err := eng.Install(runtime.InstallOptions{Release: &runtime.ReleaseInfo{Version: "24.11.1", Arch: "x64"}}, nil)
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "checksum") {
		t.Fatalf("expected checksum mismatch, got %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(paths.EngineVersionsDir("node"), id)); !os.IsNotExist(statErr) {
		t.Fatalf("expected no version dir after checksum mismatch, err=%v", statErr)
	}
	if _, statErr := os.Stat(filepath.Join(paths.EngineDownloadsDir("node"), id+".zip")); !os.IsNotExist(statErr) {
		t.Fatalf("expected cached archive removed after checksum mismatch, err=%v", statErr)
	}
}

func TestInstallRequiredFilesFailureCleansTarget(t *testing.T) {
	tmp := t.TempDir()
	id := "node-v24.11.1-win-x64"
	zipPath := filepath.Join(tmp, id+".zip")
	digest := createNodeZip(t, zipPath, id, false)
	zipBytes, _ := os.ReadFile(zipPath)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/dist/v24.11.1/" + id + ".zip":
			_, _ = w.Write(zipBytes)
		case "/dist/v24.11.1/SHASUMS256.txt":
			_, _ = fmt.Fprintf(w, "%s  %s.zip\n", digest, id)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	eng, paths, _ := newNodeTestEngine(t)
	eng.SetEndpointsForTesting(srv.URL+"/dist/index.json", srv.URL+"/dist/", srv.URL+"/fallback/", srv.Client())

	_, err := eng.Install(runtime.InstallOptions{Release: &runtime.ReleaseInfo{Version: "24.11.1", Arch: "x64"}}, nil)
	if err == nil || !strings.Contains(err.Error(), "missing node.exe") {
		t.Fatalf("expected required-file extraction failure, got %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(paths.EngineVersionsDir("node"), id)); !os.IsNotExist(statErr) {
		t.Fatalf("expected incomplete target removed, err=%v", statErr)
	}
}

func TestCleanCacheFilteredAndUnfiltered(t *testing.T) {
	eng, paths, _ := newNodeTestEngine(t)
	if err := paths.EnsureEngineDirs("node"); err != nil {
		t.Fatal(err)
	}
	downloads := paths.EngineDownloadsDir("node")
	zip24 := filepath.Join(downloads, "node-v24.11.1-win-x64.zip")
	zip26 := filepath.Join(downloads, "node-v26.15.0-win-x64.zip")
	zip1024 := filepath.Join(downloads, "node-v10.24.1-win-x64.zip")
	other := filepath.Join(downloads, "notes.txt")
	for _, path := range []string{zip24, zip26, zip1024, other} {
		if err := os.WriteFile(path, []byte("x"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	deleted, err := eng.CleanCache("24")
	if err != nil || len(deleted) != 1 || deleted[0] != zip24 {
		t.Fatalf("unexpected filtered clean: %v err=%v", deleted, err)
	}
	if _, err := os.Stat(zip26); err != nil {
		t.Fatal("expected 26 zip preserved")
	}
	if _, err := os.Stat(zip1024); err != nil {
		t.Fatal("expected node-v10.24.1 zip preserved (version-token boundary)")
	}
	if _, err := os.Stat(other); err != nil {
		t.Fatal("expected non-zip file preserved")
	}

	deleted, err = eng.CleanCache("")
	if err != nil || len(deleted) != 2 {
		t.Fatalf("unexpected unfiltered clean: %v err=%v", deleted, err)
	}
	if _, err := os.Stat(zip26); !os.IsNotExist(err) {
		t.Fatal("expected 26 zip deleted on unfiltered clean")
	}
	if _, err := os.Stat(zip1024); !os.IsNotExist(err) {
		t.Fatal("expected 10.24.1 zip deleted on unfiltered clean")
	}
	if _, err := os.Stat(other); err != nil {
		t.Fatal("expected non-zip file preserved after unfiltered clean")
	}

	deleted, err = eng.CleanCache("nomatch")
	if err != nil || len(deleted) != 0 {
		t.Fatalf("expected no matching cache files, got %v err=%v", deleted, err)
	}
}
