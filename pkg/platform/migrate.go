package platform

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type MigrationStatus struct {
	Status             string `json:"status"`
	MigratedFromLegacy bool   `json:"migratedFromLegacy"`
	LockedPath         string `json:"lockedPath"`
	Message            string `json:"message"`
}

type moveItem struct {
	src string
	dst string
}

// MigrateLegacyLayout idempotently relocates flat 0.1.0 PHP/Composer directories into engines/php and tools/composer.
func MigrateLegacyLayout(
	paths *Paths,
	env *EnvManager,
	junctions JunctionOps,
	renameFn func(oldPath, newPath string) error,
) MigrationStatus {
	if paths == nil {
		paths = DefaultPaths()
	}
	if env == nil {
		env = DefaultEnvManager()
	}
	if junctions == nil {
		junctions = NewDefaultJunctionOps()
	}
	if renameFn == nil {
		renameFn = os.Rename
	}

	cfg, _ := LoadConfig(paths)

	var legacyVersionDirs []string
	if entries, err := os.ReadDir(paths.LegacyVersionsDir()); err == nil {
		for _, e := range entries {
			if e.IsDir() && strings.HasPrefix(strings.ToLower(e.Name()), "php-") {
				legacyVersionDirs = append(legacyVersionDirs, e.Name())
			}
		}
	}

	var legacyDownloadZips []string
	if entries, err := os.ReadDir(paths.LegacyDownloadsDir()); err == nil {
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".zip") {
				legacyDownloadZips = append(legacyDownloadZips, e.Name())
			}
		}
	}

	var legacyBinFiles []string
	for _, binName := range []string{"composer.phar", "composer.bat", "composer"} {
		if _, err := os.Stat(filepath.Join(paths.LegacyBinDir(), binName)); err == nil {
			legacyBinFiles = append(legacyBinFiles, binName)
		}
	}

	hasLegacyCurrent := false
	if _, err := os.Lstat(paths.LegacyCurrentLink()); err == nil {
		hasLegacyCurrent = true
	}

	if len(legacyVersionDirs) == 0 && len(legacyDownloadZips) == 0 && len(legacyBinFiles) == 0 && !hasLegacyCurrent {
		return MigrationStatus{
			Status:             "ok",
			MigratedFromLegacy: cfg.MigratedFromLegacy,
		}
	}

	// Capture active PHP ID from legacy junction before moving folders
	lastActiveID := ""
	if hasLegacyCurrent {
		if target, err := junctions.ReadTarget(paths.LegacyCurrentLink()); err == nil && target != "" {
			lastActiveID = filepath.Base(target)
		} else if rawTarget, rErr := os.Readlink(paths.LegacyCurrentLink()); rErr == nil && rawTarget != "" {
			lastActiveID = filepath.Base(rawTarget)
		}
	}

	if err := paths.EnsureEngineDirs("php"); err != nil {
		return MigrationStatus{
			Status:     "blocked",
			LockedPath: paths.EngineDir("php"),
			Message:    fmt.Sprintf("Failed to create engine directory: %v", err),
		}
	}
	if err := paths.EnsureToolDirs("composer"); err != nil {
		return MigrationStatus{
			Status:     "blocked",
			LockedPath: paths.ToolDir("composer"),
			Message:    fmt.Sprintf("Failed to create tool directory: %v", err),
		}
	}

	var moves []moveItem
	for _, name := range legacyVersionDirs {
		src := filepath.Join(paths.LegacyVersionsDir(), name)
		dst := filepath.Join(paths.EngineVersionsDir("php"), name)
		if _, err := os.Stat(dst); os.IsNotExist(err) {
			moves = append(moves, moveItem{src: src, dst: dst})
		}
	}
	for _, name := range legacyDownloadZips {
		src := filepath.Join(paths.LegacyDownloadsDir(), name)
		dst := filepath.Join(paths.EngineDownloadsDir("php"), name)
		if _, err := os.Stat(dst); os.IsNotExist(err) {
			moves = append(moves, moveItem{src: src, dst: dst})
		}
	}
	for _, name := range legacyBinFiles {
		src := filepath.Join(paths.LegacyBinDir(), name)
		dst := filepath.Join(paths.ToolBinDir("composer"), name)
		if _, err := os.Stat(dst); os.IsNotExist(err) {
			moves = append(moves, moveItem{src: src, dst: dst})
		}
	}

	moved := make([]moveItem, 0, len(moves))
	for _, m := range moves {
		if err := renameFn(m.src, m.dst); err != nil {
			// Roll back prior moves cleanly before reporting lock block
			for i := len(moved) - 1; i >= 0; i-- {
				_ = renameFn(moved[i].dst, moved[i].src)
			}
			return MigrationStatus{
				Status:     "blocked",
				LockedPath: m.src,
				Message:    fmt.Sprintf("Migration blocked because %s could not be moved (%v). Close any running PHP or editor process locking it and retry migration.", m.src, err),
			}
		}
		moved = append(moved, m)
	}

	// Recreate PHP current junction in new namespace if target exists
	if lastActiveID != "" {
		newTarget := filepath.Join(paths.EngineVersionsDir("php"), lastActiveID)
		if fi, err := os.Stat(newTarget); err == nil && fi.IsDir() {
			if err := junctions.Create(paths.EngineCurrentLink("php"), newTarget); err == nil {
				phpCfg := cfg.EngineSettings("php")
				phpCfg.Enabled = true
				phpCfg.LastActiveID = lastActiveID
			}
		}
	}

	// Remove legacy junction and empty legacy folders
	if hasLegacyCurrent {
		_ = junctions.Remove(paths.LegacyCurrentLink())
	}
	for _, legacyDir := range []string{paths.LegacyVersionsDir(), paths.LegacyDownloadsDir(), paths.LegacyBinDir()} {
		if entries, err := os.ReadDir(legacyDir); err == nil && len(entries) == 0 {
			_ = os.Remove(legacyDir)
		}
	}

	// Swap User PATH entries in HKCU\Environment\Path
	_ = env.ReplaceDirectoryInUserPath(paths.LegacyCurrentLink(), paths.EngineCurrentLink("php"))
	_ = env.ReplaceDirectoryInUserPath(paths.LegacyBinDir(), paths.ToolBinDir("composer"))

	cfg.SchemaVersion = CurrentSchemaVersion
	cfg.MigratedFromLegacy = true
	_ = SaveConfig(paths, cfg)

	return MigrationStatus{
		Status:             "migrated",
		MigratedFromLegacy: true,
		Message:            "Migrated legacy PHP and Composer storage to namespaced workstation directories.",
	}
}
