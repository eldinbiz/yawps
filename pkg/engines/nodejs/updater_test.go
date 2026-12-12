package nodejs

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"yawps/pkg/runtime"
)

func TestCheckUpdatesRestrictsToInstalledMajorAndArch(t *testing.T) {
	catalog := `[
	  {"version":"v26.15.0","date":"2025-05-01","files":["win-x64-zip"],"npm":"11.0.0","modules":"140","lts":false,"security":false},
	  {"version":"v24.12.0","date":"2025-04-01","files":["win-x64-zip"],"npm":"10.9.0","modules":"137","lts":"Krypton","security":false},
	  {"version":"v23.6.0","date":"2025-03-15","files":["win-x64-zip"],"npm":"10.8.0","modules":"131","lts":false,"security":false}
	]`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/dist/index.json" {
			_, _ = w.Write([]byte(catalog))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	eng, paths, _ := newNodeTestEngine(t)
	eng.SetEndpointsForTesting(srv.URL+"/dist/index.json", srv.URL+"/dist/", srv.URL+"/fallback/", srv.Client())
	seedInstalledNode(t, paths, "node-v24.11.1-win-x64", seedNodeOptions{LTS: "Krypton"})
	seedInstalledNode(t, paths, "node-v26.14.0-win-x64", seedNodeOptions{})

	updates, err := eng.CheckUpdates()
	if err != nil {
		t.Fatalf("CheckUpdates failed: %v", err)
	}
	if len(updates) != 2 {
		t.Fatalf("expected 2 same-major updates, got %+v", updates)
	}
	byInstalled := map[string]runtime.UpdateItem{}
	for _, update := range updates {
		byInstalled[update.InstalledID] = update
	}
	if got := byInstalled["node-v24.11.1-win-x64"].LatestVersion; got != "24.12.0" {
		t.Fatalf("expected 24.11.1 -> 24.12.0, got %q", got)
	}
	if got := byInstalled["node-v26.14.0-win-x64"].LatestVersion; got != "26.15.0" {
		t.Fatalf("expected 26.14.0 -> 26.15.0, got %q", got)
	}
}

func TestCheckUpdatesNeverCrossesMajor(t *testing.T) {
	catalog := `[
	  {"version":"v26.15.0","date":"2025-05-01","files":["win-x64-zip"],"npm":"11.0.0","modules":"140","lts":false,"security":false}
	]`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/dist/index.json" {
			_, _ = w.Write([]byte(catalog))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	eng, paths, _ := newNodeTestEngine(t)
	eng.SetEndpointsForTesting(srv.URL+"/dist/index.json", srv.URL+"/dist/", srv.URL+"/fallback/", srv.Client())
	seedInstalledNode(t, paths, "node-v24.11.1-win-x64", seedNodeOptions{LTS: "Krypton"})

	updates, err := eng.CheckUpdates()
	if err != nil {
		t.Fatalf("CheckUpdates failed: %v", err)
	}
	if len(updates) != 0 {
		t.Fatalf("expected no cross-major update, got %+v", updates)
	}
}

func TestUpdateActiveAndInactiveVersions(t *testing.T) {
	tmp := t.TempDir()
	id2412 := "node-v24.12.0-win-x64"
	id236 := "node-v23.6.0-win-x64"
	zip2412 := filepath.Join(tmp, id2412+".zip")
	zip236 := filepath.Join(tmp, id236+".zip")
	digest2412 := createNodeZip(t, zip2412, id2412, true)
	digest236 := createNodeZip(t, zip236, id236, true)
	bytes2412, err := os.ReadFile(zip2412)
	if err != nil {
		t.Fatal(err)
	}
	bytes236, err := os.ReadFile(zip236)
	if err != nil {
		t.Fatal(err)
	}

	catalog := `[
	  {"version":"v26.15.0","date":"2025-05-01","files":["win-x64-zip"],"npm":"11.0.0","modules":"140","lts":false,"security":false},
	  {"version":"v24.12.0","date":"2025-04-01","files":["win-x64-zip"],"npm":"10.9.0","modules":"137","lts":"Krypton","security":false},
	  {"version":"v23.6.0","date":"2025-03-15","files":["win-x64-zip"],"npm":"10.8.0","modules":"131","lts":false,"security":false}
	]`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/dist/index.json":
			_, _ = w.Write([]byte(catalog))
		case "/dist/v24.12.0/" + id2412 + ".zip":
			_, _ = w.Write(bytes2412)
		case "/dist/v24.12.0/SHASUMS256.txt":
			_, _ = fmt.Fprintf(w, "%s  %s.zip\n", digest2412, id2412)
		case "/dist/v23.6.0/" + id236 + ".zip":
			_, _ = w.Write(bytes236)
		case "/dist/v23.6.0/SHASUMS256.txt":
			_, _ = fmt.Fprintf(w, "%s  %s.zip\n", digest236, id236)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	eng, paths, _ := newNodeTestEngine(t)
	eng.SetEndpointsForTesting(srv.URL+"/dist/index.json", srv.URL+"/dist/", srv.URL+"/fallback/", srv.Client())
	seedInstalledNode(t, paths, "node-v24.11.1-win-x64", seedNodeOptions{LTS: "Krypton"})
	seedInstalledNode(t, paths, "node-v23.5.0-win-x64", seedNodeOptions{})
	if _, err := eng.Switch("24.11.1"); err != nil {
		t.Fatal(err)
	}

	activeRes, err := eng.Update("node-v24.11.1-win-x64", nil)
	if err != nil {
		t.Fatalf("active Update failed: %v", err)
	}
	if !activeRes.Updated || !activeRes.Switched || activeRes.NewVersion != "24.12.0" {
		t.Fatalf("unexpected active Update result: %+v", activeRes)
	}
	if cur := eng.GetCurrent(); cur == nil || cur.ID != id2412 {
		t.Fatalf("expected active version switched to %s, got %+v", id2412, cur)
	}

	inactiveRes, err := eng.Update("23.5.0", nil)
	if err != nil {
		t.Fatalf("inactive Update failed: %v", err)
	}
	if !inactiveRes.Updated || inactiveRes.Switched || inactiveRes.NewVersion != "23.6.0" {
		t.Fatalf("unexpected inactive Update result: %+v", inactiveRes)
	}
	if cur := eng.GetCurrent(); cur == nil || cur.ID != id2412 {
		t.Fatalf("expected active version to remain %s, got %+v", id2412, cur)
	}
}
