package php

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"yawps/pkg/platform"
	"yawps/pkg/runtime"
)

func createSamplePhpZip(t *testing.T, zipPath string, includeIniTemplate bool) string {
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
	add("php.exe", "php-bin")
	add("ext/php_curl.dll", "curl")
	add("ext/php_mbstring.dll", "mbstring")
	add("ext/php_opcache.dll", "opcache")
	if includeIniTemplate {
		add("php.ini-development", strings.Join([]string{
			"[PHP]",
			`;extension_dir = "ext"`,
			";extension=curl",
			";extension=mbstring",
			";extension=fileinfo",
			";extension=gd",
			";extension=intl",
			";extension=openssl",
			";extension=pdo_mysql",
			";extension=pdo_sqlite",
			";extension=sqlite3",
			";extension=zip",
			";zend_extension=opcache",
			";date.timezone =",
			"memory_limit = 128M",
			"",
		}, "\r\n"))
	}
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

func TestFindReleaseInstallAndPhpIniBootstrap(t *testing.T) {
	tmp := t.TempDir()
	zipSrc := filepath.Join(tmp, "srv", "php-8.3.36-nts-Win32-vs16-x64.zip")
	zipSHA := createSamplePhpZip(t, zipSrc, true)
	zipBytes, err := os.ReadFile(zipSrc)
	if err != nil {
		t.Fatal(err)
	}

	releasesJSON := `{
		"8.3": {
			"version": "8.3.36",
			"nts-vs16-x64": {
				"zip": { "path": "php-8.3.36-nts-Win32-vs16-x64.zip", "size": "28 MB", "sha256": "` + zipSHA + `" }
			},
			"ts-vs16-x86": {
				"zip": { "path": "php-8.3.36-Win32-vs16-x86.zip", "size": "27 MB", "sha256": "abc" }
			}
		},
		"8.4": {
			"version": "8.4.5",
			"nts-vs17-x64": {
				"zip": { "path": "php-8.4.5-nts-Win32-vs17-x64.zip", "size": "30 MB", "sha256": "def" }
			},
			"source": { "zip": { "path": "php-8.4.5.tar.gz" } },
			"test_pack": { "zip": { "path": "php-test-pack-8.4.5.zip" } }
		}
	}`

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/releases.json":
			_, _ = w.Write([]byte(releasesJSON))
		case "/dl/php-8.3.36-nts-Win32-vs16-x64.zip":
			_, _ = w.Write(zipBytes)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	baseDir := filepath.Join(tmp, "yawps")
	paths := platform.NewPaths(baseDir)
	env := platform.NewEnvManager(platform.NewMemoryEnvStore())
	eng := NewEngine(paths, env, platform.NewDefaultJunctionOps())
	eng.SetEndpointsForTesting(srv.URL+"/releases.json", srv.URL+"/dl/", srv.Client())

	// FetchRemote filters out source & *pack* and sorts descending
	all, err := eng.FetchRemote()
	if err != nil || len(all) != 3 {
		t.Fatalf("FetchRemote = %d items, err=%v", len(all), err)
	}
	if all[0].Version != "8.4.5" {
		t.Fatalf("expected descending version sort with 8.4.5 first, got %s", all[0].Version)
	}

	// FindRelease: latest, branch, exact ID (case-insensitive)
	rLatest, err := eng.FindRelease("latest", "nts", "x64")
	if err != nil || rLatest.ID != "php-8.4.5-nts-x64" {
		t.Fatalf("FindRelease(latest) = %+v err=%v", rLatest, err)
	}
	rBranch, err := eng.FindRelease("8.3", "nts", "x64")
	if err != nil || rBranch.ID != "php-8.3.36-nts-x64" {
		t.Fatalf("FindRelease(8.3) = %+v err=%v", rBranch, err)
	}
	rExact, err := eng.FindRelease("PHP-8.3.36-TS-X86", "nts", "x64")
	if err != nil || rExact.Arch != "x86" || rExact.Type != "ts" {
		t.Fatalf("FindRelease(exact ID) = %+v err=%v", rExact, err)
	}
	if _, err := eng.FindRelease("9.9", "nts", "x64"); err == nil {
		t.Fatal("expected error for unmatched release query")
	}

	// Install PHP 8.3.36 and verify php.ini bootstrap defaults
	res, err := eng.Install(runtime.InstallOptions{
		Query: "8.3",
		Type:  "nts",
		Arch:  "x64",
	}, nil)
	if err != nil || res.AlreadyInstalled {
		t.Fatalf("Install failed: res=%+v err=%v", res, err)
	}
	if !strings.HasPrefix(res.TargetDir, paths.EngineVersionsDir("php")) {
		t.Fatalf("expected target under engines/php/versions, got %q", res.TargetDir)
	}

	dirs, err := eng.GetDirectives(res.Release.ID)
	if err != nil {
		t.Fatalf("GetDirectives after bootstrap failed: %v", err)
	}
	if dirs["date.timezone"] != "UTC" {
		t.Fatalf("expected bootstrapped date.timezone=UTC, got %q", dirs["date.timezone"])
	}
	exts, err := eng.GetExtensions(res.Release.ID)
	if err != nil {
		t.Fatalf("GetExtensions after bootstrap failed: %v", err)
	}
	extMap := map[string]bool{}
	for _, ex := range exts {
		extMap[ex.ID] = ex.Enabled
	}
	if !extMap["curl"] || !extMap["mbstring"] || extMap["opcache"] {
		t.Fatalf("unexpected bootstrapped extensions: %v", extMap)
	}

	// Idempotent second install returns AlreadyInstalled: true
	res2, err := eng.Install(runtime.InstallOptions{Release: res.Release}, nil)
	if err != nil || !res2.AlreadyInstalled {
		t.Fatalf("expected AlreadyInstalled=true on repeat install, got res=%+v err=%v", res2, err)
	}

	// Cache cleanup filtered vs all
	otherZip := filepath.Join(paths.EngineDownloadsDir("php"), "php-8.4.5-nts.zip")
	if err := os.WriteFile(otherZip, []byte("zip"), 0644); err != nil {
		t.Fatal(err)
	}
	cleaned, err := eng.CleanCache("8.3.36")
	if err != nil || len(cleaned) != 1 {
		t.Fatalf("expected 1 deleted cached archive matching 8.3.36, got %v err=%v", cleaned, err)
	}
	if _, err := os.Stat(otherZip); err != nil {
		t.Fatalf("expected 8.4.5 archive preserved, err=%v", err)
	}
}
