package nodejs

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newNodeCatalogServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/dist/index.json" {
			_, _ = w.Write([]byte(nodeCatalogFixture))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func configureNodeCatalogEngine(t *testing.T, eng *Engine, srv *httptest.Server) {
	t.Helper()
	eng.SetEndpointsForTesting(srv.URL+"/dist/index.json", srv.URL+"/dist/", srv.URL+"/download/release/", srv.Client())
}

func TestCompareNodeVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"26.15.0", "24.11.1", 1},
		{"24.11.1", "24.11.0", 1},
		{"24.11.1", "24.11.1", 0},
		{"24.11.1", "v24.11.1", 0},
		{"25.0.0", "25.0.0-rc.1", 1},
		{"25.0.0-rc.2", "25.0.0-rc.1", 1},
		{"25.0.0-rc.1", "25.0.0-beta.1", 1},
		{"25.0.0-rc.1", "24.11.1", 1},
	}
	for _, tc := range cases {
		if got := CompareNodeVersions(tc.a, tc.b); got != tc.want {
			t.Fatalf("CompareNodeVersions(%q,%q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestFetchRemoteFiltersArchitecturesMetaAndSorts(t *testing.T) {
	srv := newNodeCatalogServer(t)
	eng, _, _ := newNodeTestEngine(t)
	configureNodeCatalogEngine(t, eng, srv)

	releases, err := eng.FetchRemote()
	if err != nil {
		t.Fatalf("FetchRemote failed: %v", err)
	}
	if len(releases) != 8 {
		t.Fatalf("expected 8 Windows zip releases, got %d: %#v", len(releases), releases)
	}

	wantOrder := []string{
		"node-v27.0.0-rc.1-win-x64",
		"node-v27.0.0-rc.1-win-arm64",
		"node-v26.15.0-win-x64",
		"node-v26.15.0-win-arm64",
		"node-v25.0.0-rc.1-win-x64",
		"node-v24.11.1-win-x64",
		"node-v24.11.1-win-x86",
		"node-v23.5.0-win-x64",
	}
	for i, want := range wantOrder {
		if releases[i].ID != want {
			t.Fatalf("release[%d] = %s, want %s", i, releases[i].ID, want)
		}
	}

	for _, rel := range releases {
		if rel.ID == "node-v26.15.0-win-x86" {
			t.Fatal("expected Node 26 x86 to be absent from the catalog")
		}
	}

	rel24 := releases[5]
	if rel24.Version != "24.11.1" || rel24.Branch != "24" || rel24.Type != "lts" || rel24.Arch != "x64" {
		t.Fatalf("unexpected Node 24 release: %+v", rel24)
	}
	if rel24.Meta["lts"] != "Krypton" || rel24.Meta["npm"] != "10.9.0" ||
		rel24.Meta["modules"] != "137" || rel24.Meta["date"] != "2025-03-01" || rel24.Meta["security"] != "false" {
		t.Fatalf("unexpected Node 24 Meta: %#v", rel24.Meta)
	}
	if rel24.URL != srv.URL+"/dist/v24.11.1/node-v24.11.1-win-x64.zip" ||
		rel24.ArchiveURL != srv.URL+"/download/release/v24.11.1/node-v24.11.1-win-x64.zip" {
		t.Fatalf("unexpected Node 24 URLs: %+v", rel24)
	}
	if rel24.SHA256 != "" || rel24.Size != "" {
		t.Fatalf("expected empty catalog SHA256/size, got %+v", rel24)
	}

	rel26 := releases[2]
	if rel26.Type != "current" || rel26.Meta["lts"] != "" || rel26.Meta["security"] != "true" {
		t.Fatalf("unexpected Node 26 release/meta: %+v", rel26)
	}
	if releases[0].Type != "prerelease" {
		t.Fatalf("expected Node 27 rc type prerelease, got %s", releases[0].Type)
	}
}

func TestChannelFilteringAndPrereleaseOptIn(t *testing.T) {
	srv := newNodeCatalogServer(t)
	eng, _, _ := newNodeTestEngine(t)
	configureNodeCatalogEngine(t, eng, srv)

	all, err := eng.FetchRemote()
	if err != nil {
		t.Fatalf("FetchRemote failed: %v", err)
	}
	if got := len(FilterReleases(all, "lts", false)); got != 2 {
		t.Fatalf("expected 2 stable LTS releases, got %d", got)
	}
	if got := len(FilterReleases(all, "current", false)); got != 3 {
		t.Fatalf("expected 3 stable Current releases, got %d", got)
	}
	if got := len(FilterReleases(all, "all", false)); got != 5 {
		t.Fatalf("expected 5 stable releases, got %d", got)
	}
	if got := len(FilterReleases(all, "all", true)); got != 8 {
		t.Fatalf("expected 8 releases including pre-releases, got %d", got)
	}
	if got := len(FilterReleases(all, "current", true)); got != 6 {
		t.Fatalf("expected 6 Current releases including pre-releases, got %d", got)
	}

	cases := []struct {
		name    string
		channel string
		pre     bool
		want    string
	}{
		{"default latest is newest LTS", "lts", false, "node-v24.11.1-win-x64"},
		{"current channel latest", "current", false, "node-v26.15.0-win-x64"},
		{"all channel hides pre-release", "all", false, "node-v26.15.0-win-x64"},
		{"all channel includes pre-release", "all", true, "node-v27.0.0-rc.1-win-x64"},
	}
	for _, tc := range cases {
		rel, err := eng.FindRelease("latest", tc.channel, "x64", tc.pre)
		if err != nil {
			t.Fatalf("%s: FindRelease failed: %v", tc.name, err)
		}
		if rel.ID != tc.want {
			t.Fatalf("%s: got %s, want %s", tc.name, rel.ID, tc.want)
		}
	}
}

func TestFindReleaseResolutionAndArchValidation(t *testing.T) {
	srv := newNodeCatalogServer(t)
	eng, _, _ := newNodeTestEngine(t)
	configureNodeCatalogEngine(t, eng, srv)

	cases := []struct {
		name    string
		query   string
		channel string
		arch    string
		pre     bool
		wantID  string
		wantErr bool
	}{
		{"latest lts", "latest", "lts", "x64", false, "node-v24.11.1-win-x64", false},
		{"lts alias", "lts", "lts", "x64", false, "node-v24.11.1-win-x64", false},
		{"current alias", "current", "lts", "x64", false, "node-v26.15.0-win-x64", false},
		{"exact version", "26.15.0", "lts", "x64", false, "node-v26.15.0-win-x64", false},
		{"exact version with v", "v26.15.0", "lts", "x64", false, "node-v26.15.0-win-x64", false},
		{"major", "26", "lts", "x64", false, "node-v26.15.0-win-x64", false},
		{"major.minor", "24.11", "lts", "x64", false, "node-v24.11.1-win-x64", false},
		{"lts codename", "krypton", "lts", "x64", false, "node-v24.11.1-win-x64", false},
		{"exact id other arch", "node-v24.11.1-win-x86", "lts", "x86", false, "node-v24.11.1-win-x86", false},
		{"arm64 available", "26.15.0", "lts", "arm64", false, "node-v26.15.0-win-arm64", false},
		{"x86 latest lts", "latest", "lts", "x86", false, "node-v24.11.1-win-x86", false},
		{"exact pre-release", "25.0.0-rc.1", "lts", "x64", false, "node-v25.0.0-rc.1-win-x64", false},
		{"pre-release hidden for major", "25", "all", "x64", false, "", true},
		{"pre-release opt-in for major", "25", "all", "x64", true, "node-v25.0.0-rc.1-win-x64", false},
		{"arch missing for release", "24.11.1", "lts", "arm64", false, "", true},
		{"id arch mismatch", "node-v24.11.1-win-arm64", "lts", "x64", false, "", true},
		{"unmatched", "99", "all", "x64", false, "", true},
	}

	for _, tc := range cases {
		rel, err := eng.FindRelease(tc.query, tc.channel, tc.arch, tc.pre)
		if tc.wantErr {
			if err == nil {
				t.Fatalf("%s: expected error, got %+v", tc.name, rel)
			}
			if !strings.Contains(strings.ToLower(err.Error()), strings.ToLower(tc.query)) {
				t.Fatalf("%s: error should name query %q, got %v", tc.name, tc.query, err)
			}
			continue
		}
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", tc.name, err)
		}
		if rel.ID != tc.wantID {
			t.Fatalf("%s: got %s, want %s", tc.name, rel.ID, tc.wantID)
		}
	}
}

func TestFetchRemoteFailures(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	eng, _, _ := newNodeTestEngine(t)
	eng.SetEndpointsForTesting(srv.URL+"/index.json", srv.URL+"/dist/", srv.URL+"/fallback/", srv.Client())
	if _, err := eng.FetchRemote(); err == nil {
		t.Fatal("expected HTTP failure from FetchRemote")
	}

	badSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("{not json"))
	}))
	defer badSrv.Close()
	eng.SetEndpointsForTesting(badSrv.URL+"/index.json", badSrv.URL+"/dist/", badSrv.URL+"/fallback/", badSrv.Client())
	if _, err := eng.FetchRemote(); err == nil {
		t.Fatal("expected malformed JSON error from FetchRemote")
	}
}

func TestFindReleasePrefersStableMajorMatch(t *testing.T) {
	catalog := `[
	  {"version":"v25.1.0-rc.1","date":"2025-05-01","files":["win-x64-zip"],"npm":"11.0.0","modules":"140","lts":false,"security":false},
	  {"version":"v25.0.0","date":"2025-04-01","files":["win-x64-zip"],"npm":"10.9.0","modules":"137","lts":false,"security":false}
	]`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/dist/index.json" {
			_, _ = w.Write([]byte(catalog))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	eng, _, _ := newNodeTestEngine(t)
	configureNodeCatalogEngine(t, eng, srv)

	rel, err := eng.FindRelease("25", "all", "x64", true)
	if err != nil {
		t.Fatalf("FindRelease(25, include pre) failed: %v", err)
	}
	if rel.Version != "25.0.0" {
		t.Fatalf("expected highest stable 25.0.0, got %s", rel.Version)
	}

	rel, err = eng.FindRelease("25", "all", "x64", false)
	if err != nil || rel.Version != "25.0.0" {
		t.Fatalf("expected stable 25.0.0 without pre-release, got %+v err=%v", rel, err)
	}
}
