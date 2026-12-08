package php

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"yawps/pkg/platform"
	"yawps/pkg/runtime"
)

func seedInstalledPhp(t *testing.T, paths *platform.Paths, id, iniBody string, dlls ...string) string {
	t.Helper()
	vDir := filepath.Join(paths.EngineVersionsDir("php"), id)
	extDir := filepath.Join(vDir, "ext")
	if err := os.MkdirAll(extDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(vDir, "php.exe"), []byte("exe"), 0755); err != nil {
		t.Fatal(err)
	}
	if iniBody != "" {
		if err := os.WriteFile(filepath.Join(vDir, "php.ini"), []byte(iniBody), 0644); err != nil {
			t.Fatal(err)
		}
	}
	for _, dll := range dlls {
		if err := os.WriteFile(filepath.Join(extDir, dll), []byte("dll"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return vDir
}

func TestSwitchEnableDisableAndUninstallPhp(t *testing.T) {
	tmp := t.TempDir()
	paths := platform.NewPaths(tmp)
	store := platform.NewMemoryEnvStore()
	env := platform.NewEnvManager(store)
	junctions := platform.NewDefaultJunctionOps()
	eng := NewEngine(paths, env, junctions)

	seedInstalledPhp(t, paths, "php-8.3.10-nts-x64", "memory_limit = 128M\n", "php_curl.dll")
	seedInstalledPhp(t, paths, "php-8.4.5-nts-x64", "memory_limit = 256M\n", "php_curl.dll")

	// Switch to 8.3
	cur, err := eng.Switch("8.3")
	if err != nil || cur.ID != "php-8.3.10-nts-x64" {
		t.Fatalf("Switch(8.3) failed: cur=%+v err=%v", cur, err)
	}
	if !env.IsDirectoryInUserPath(eng.CurrentLink()) {
		t.Fatal("expected current link added to User PATH on switch")
	}

	// Disable unlinks current and removes User PATH without deleting versions
	if err := eng.Disable(); err != nil {
		t.Fatalf("Disable failed: %v", err)
	}
	if eng.GetCurrent() != nil {
		t.Fatal("expected GetCurrent nil after Disable")
	}
	if env.IsDirectoryInUserPath(eng.CurrentLink()) {
		t.Fatal("expected current link removed from User PATH after Disable")
	}
	if len(eng.ListInstalled()) != 2 {
		t.Fatalf("expected 2 installed versions preserved after Disable")
	}

	// Enable restores lastActiveId (8.3.10) and User PATH
	if err := eng.Enable(); err != nil {
		t.Fatalf("Enable failed: %v", err)
	}
	restored := eng.GetCurrent()
	if restored == nil || restored.ID != "php-8.3.10-nts-x64" {
		t.Fatalf("expected restored active 8.3.10, got %+v", restored)
	}
	if !env.IsDirectoryInUserPath(eng.CurrentLink()) {
		t.Fatal("expected current link restored to User PATH after Enable")
	}

	// Uninstall active 8.3.10 with autoSwitch=true switches to 8.4.5
	uRes, err := eng.Uninstall(runtime.UninstallOptions{
		VersionID:  "php-8.3.10-nts-x64",
		AutoSwitch: true,
	})
	if err != nil || !uRes.WasActive || uRes.SwitchedTo == nil || uRes.SwitchedTo.ID != "php-8.4.5-nts-x64" {
		t.Fatalf("unexpected Uninstall(autoSwitch=true): res=%+v err=%v", uRes, err)
	}

	// RemovePath removes User PATH AND unlinks current
	if err := eng.RemovePath(); err != nil {
		t.Fatalf("RemovePath failed: %v", err)
	}
	if eng.GetCurrent() != nil || env.IsDirectoryInUserPath(eng.CurrentLink()) {
		t.Fatal("expected RemovePath to unlink junction and strip User PATH")
	}
}

func TestExtensionsAndLiteralSafeDottedDirectives(t *testing.T) {
	tmp := t.TempDir()
	paths := platform.NewPaths(tmp)
	eng := NewEngine(paths, platform.NewEnvManager(platform.NewMemoryEnvStore()), platform.NewDefaultJunctionOps())

	// Missing php.ini must error on GetExtensions and GetDirectives
	seedInstalledPhp(t, paths, "php-8.4.1-nts-x64", "", "php_curl.dll")
	if _, err := eng.GetExtensions("php-8.4.1-nts-x64"); err == nil {
		t.Fatal("expected error when php.ini missing in GetExtensions")
	}
	if _, err := eng.GetDirectives("php-8.4.1-nts-x64"); err == nil {
		t.Fatal("expected error when php.ini missing in GetDirectives")
	}

	// Populated php.ini with mixed case DLL, Zend opcache, and $1 literal update check
	seedInstalledPhp(t, paths, "php-8.4.5-nts-x64", strings.Join([]string{
		"memory_limit = 256M",
		";date.timezone =",
		";opcache.enable = 0",
		"extension=curl",
		";zend_extension=opcache",
		"",
	}, "\r\n"), "PHP_CURL.DLL", "php_opcache.dll")

	exts, err := eng.GetExtensions("php-8.4.5-nts-x64")
	if err != nil {
		t.Fatalf("GetExtensions failed: %v", err)
	}
	if len(exts) != 2 {
		t.Fatalf("expected 2 extensions, got %d", len(exts))
	}

	// Enable opcache (Zend) and verify
	if err := eng.SetExtensionStatus("php-8.4.5-nts-x64", "opcache", true); err != nil {
		t.Fatalf("SetExtensionStatus(opcache, true) failed: %v", err)
	}
	iniBytes, _ := os.ReadFile(filepath.Join(paths.EngineVersionsDir("php"), "php-8.4.5-nts-x64", "php.ini"))
	if !strings.Contains(string(iniBytes), "zend_extension=opcache") {
		t.Fatalf("expected uncommented zend_extension=opcache, got:\n%s", string(iniBytes))
	}

	// Update directives including literal $1 token and custom timezone
	updated, err := eng.UpdateDirectives("php-8.4.5-nts-x64", map[string]string{
		"memory_limit":   "$1_512M",
		"date.timezone":  "Pacific/Auckland",
		"opcache.enable": "1",
		"display_errors": "On",
	})
	if err != nil {
		t.Fatalf("UpdateDirectives failed: %v", err)
	}
	if updated["memory_limit"] != "$1_512M" {
		t.Fatalf("expected literal $1 preserved in memory_limit, got %q", updated["memory_limit"])
	}
	if updated["date.timezone"] != "Pacific/Auckland" || updated["opcache.enable"] != "1" {
		t.Fatalf("unexpected updated directives: %+v", updated)
	}
}

func TestCheckUpdatesErrorPropagationAndSideBySideMigration(t *testing.T) {
	tmp := t.TempDir()
	zipPath := filepath.Join(tmp, "srv", "php-8.3.36-nts-Win32-vs16-x64.zip")
	zipSHA := createSamplePhpZip(t, zipPath, true)
	zipBytes, _ := os.ReadFile(zipPath)

	failMode := true
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if failMode {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		switch r.URL.Path {
		case "/releases.json":
			_, _ = w.Write([]byte(`{
				"8.3": {
					"version": "8.3.36",
					"nts-vs16-x64": {
						"zip": { "path": "php-8.3.36-nts-Win32-vs16-x64.zip", "size": "28 MB", "sha256": "` + zipSHA + `" }
					}
				}
			}`))
		case "/dl/php-8.3.36-nts-Win32-vs16-x64.zip":
			_, _ = w.Write(zipBytes)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	paths := platform.NewPaths(filepath.Join(tmp, "yawps"))
	env := platform.NewEnvManager(platform.NewMemoryEnvStore())
	eng := NewEngine(paths, env, platform.NewDefaultJunctionOps())
	eng.SetEndpointsForTesting(srv.URL+"/releases.json", srv.URL+"/dl/", srv.Client())

	seedInstalledPhp(t, paths, "php-8.3.10-nts-x64", strings.Join([]string{
		`extension_dir = "ext"`,
		"memory_limit = 768M",
		"date.timezone = Asia/Tokyo",
		"opcache.enable = 0",
		"extension=curl",
		";zend_extension=opcache",
		"",
	}, "\r\n"), "php_curl.dll", "php_opcache.dll")
	if _, err := eng.Switch("php-8.3.10-nts-x64"); err != nil {
		t.Fatal(err)
	}

	// 1. Fetch failure propagates cleanly from CheckUpdates
	if _, err := eng.CheckUpdates(); err == nil {
		t.Fatal("expected CheckUpdates to propagate HTTP 503 error")
	}

	// 2. Update using short query "8.3" migrates custom settings from resolved InstalledID and switches active link
	failMode = false
	var stages []string
	var lastPercent int
	uRes, err := eng.Update("8.3", func(p platform.ProgressInfo) {
		stages = append(stages, p.Stage)
		if p.Percent < lastPercent {
			t.Fatalf("progress went backward: %d -> %d (%s)", lastPercent, p.Percent, p.Stage)
		}
		lastPercent = p.Percent
	})
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if !uRes.Updated || uRes.OldVersion != "8.3.10" || uRes.NewVersion != "8.3.36" || !uRes.Switched {
		t.Fatalf("unexpected UpdateResult: %+v", uRes)
	}
	cur := eng.GetCurrent()
	if cur == nil || cur.ID != "php-8.3.36-nts-x64" {
		t.Fatalf("expected active junction switched to 8.3.36, got %+v", cur)
	}

	migratedDirs, err := eng.GetDirectives("php-8.3.36-nts-x64")
	if err != nil {
		t.Fatal(err)
	}
	if migratedDirs["memory_limit"] != "768M" || migratedDirs["date.timezone"] != "Asia/Tokyo" || migratedDirs["opcache.enable"] != "0" {
		t.Fatalf("expected migrated directives preserved, got %+v", migratedDirs)
	}

	// Up-to-date update call returns Updated: false cleanly
	upToDate, err := eng.Update("php-8.3.36-nts-x64", nil)
	if err != nil || upToDate.Updated || upToDate.Message != "Already up to date" {
		t.Fatalf("expected Already up to date result, got res=%+v err=%v", upToDate, err)
	}
}
