package platform

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setupLegacyFixture(t *testing.T) (*Paths, *MemoryEnvStore, *EnvManager, JunctionOps) {
	t.Helper()
	tmp := t.TempDir()
	paths := NewPaths(tmp)
	store := NewMemoryEnvStore()
	env := NewEnvManager(store)
	junctions := NewDefaultJunctionOps()

	phpVerDir := filepath.Join(paths.LegacyVersionsDir(), "php-8.3.10-nts-x64")
	if err := os.MkdirAll(phpVerDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(phpVerDir, "php.exe"), []byte("php"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(paths.LegacyDownloadsDir(), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(paths.LegacyDownloadsDir(), "php-8.3.10-nts-x64.zip"), []byte("zip"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(paths.LegacyBinDir(), 0755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"composer.phar", "composer.bat", "composer"} {
		if err := os.WriteFile(filepath.Join(paths.LegacyBinDir(), f), []byte(f), 0755); err != nil {
			t.Fatal(err)
		}
	}

	if err := junctions.Create(paths.LegacyCurrentLink(), phpVerDir); err != nil {
		t.Fatal(err)
	}

	store.ExpandSZ = true
	store.UserPath = paths.LegacyCurrentLink() + ";" + paths.LegacyBinDir() + `;C:\Windows\System32`
	return paths, store, env, junctions
}

func TestMigrateLegacyLayoutLockedRollbackAndRetry(t *testing.T) {
	paths, store, env, junctions := setupLegacyFixture(t)

	// 1. Locked file aborts and rolls back cleanly
	status := MigrateLegacyLayout(paths, env, junctions, func(oldPath, newPath string) error {
		if strings.Contains(oldPath, "composer.phar") {
			return errors.New("process cannot access the file because it is being used by another process")
		}
		return os.Rename(oldPath, newPath)
	})
	if status.Status != "blocked" || !strings.Contains(status.LockedPath, "composer.phar") {
		t.Fatalf("expected blocked status naming composer.phar, got %+v", status)
	}
	// PHP version folder must be rolled back to legacy location
	if _, err := os.Stat(filepath.Join(paths.LegacyVersionsDir(), "php-8.3.10-nts-x64", "php.exe")); err != nil {
		t.Fatalf("expected rolled-back legacy PHP version dir, err=%v", err)
	}
	// User PATH must remain untouched
	if !strings.Contains(store.UserPath, paths.LegacyCurrentLink()) {
		t.Fatalf("expected legacy PATH untouched on rollback, got %q", store.UserPath)
	}

	// 2. Retry after lock clears completes migration
	status = MigrateLegacyLayout(paths, env, junctions, nil)
	if status.Status != "migrated" || !status.MigratedFromLegacy {
		t.Fatalf("expected migrated status on retry, got %+v", status)
	}

	// Verify moved artifacts + new junction
	newPhpExe := filepath.Join(paths.EngineVersionsDir("php"), "php-8.3.10-nts-x64", "php.exe")
	if _, err := os.Stat(newPhpExe); err != nil {
		t.Fatalf("expected migrated php.exe at %q, err=%v", newPhpExe, err)
	}
	if _, err := os.Stat(filepath.Join(paths.EngineDownloadsDir("php"), "php-8.3.10-nts-x64.zip")); err != nil {
		t.Fatalf("expected migrated zip in engine downloads, err=%v", err)
	}
	if _, err := os.Stat(filepath.Join(paths.ToolBinDir("composer"), "composer.phar")); err != nil {
		t.Fatalf("expected migrated composer.phar in tool bin, err=%v", err)
	}
	target, err := junctions.ReadTarget(paths.EngineCurrentLink("php"))
	if err != nil || filepath.Base(target) != "php-8.3.10-nts-x64" {
		t.Fatalf("expected engines/php/current -> php-8.3.10-nts-x64, got target=%q err=%v", target, err)
	}
	if _, err := os.Lstat(paths.LegacyCurrentLink()); !os.IsNotExist(err) {
		t.Fatalf("expected legacy current link removed, err=%v", err)
	}

	// Verify User PATH swapped preserving REG_EXPAND_SZ
	wantPath := paths.EngineCurrentLink("php") + ";" + paths.ToolBinDir("composer") + `;C:\Windows\System32`
	if store.UserPath != wantPath || !store.ExpandSZ {
		t.Fatalf("unexpected UserPath=%q (expand=%v), want %q", store.UserPath, store.ExpandSZ, wantPath)
	}

	// Verify config.json persisted
	cfg, err := LoadConfig(paths)
	if err != nil || cfg.SchemaVersion != CurrentSchemaVersion || !cfg.MigratedFromLegacy {
		t.Fatalf("unexpected migrated config: %+v err=%v", cfg, err)
	}
	if cfg.EngineSettings("php").LastActiveID != "php-8.3.10-nts-x64" || !cfg.EngineSettings("php").Enabled {
		t.Fatalf("unexpected php config after migration: %+v", cfg.EngineSettings("php"))
	}

	// 3. Re-running migration is an idempotent no-op
	again := MigrateLegacyLayout(paths, env, junctions, nil)
	if again.Status != "ok" || !again.MigratedFromLegacy {
		t.Fatalf("expected idempotent ok on re-run, got %+v", again)
	}
}
