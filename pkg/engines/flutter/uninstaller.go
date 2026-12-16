package flutter

import (
	"fmt"
	"os"
	"strings"

	"yawps/pkg/platform"
	"yawps/pkg/runtime"
)

func fileLockHint(err error) string {
	if err == nil {
		return ""
	}
	msg := strings.ToLower(err.Error())
	for _, marker := range []string{
		"access is denied",
		"being used by another process",
		"sharing violation",
		"process cannot access the file",
		"used by another process",
	} {
		if strings.Contains(msg, marker) {
			return " (close any running flutter, dart, gradle, or IDE processes and retry)"
		}
	}
	return ""
}

func (e *Engine) Uninstall(opts runtime.UninstallOptions) (*runtime.UninstallResult, error) {
	installed := e.ListInstalled()
	target := resolveInstalledMatch(installed, opts.VersionID)
	if target == nil {
		return nil, fmt.Errorf("Flutter version '%s' is not installed", opts.VersionID)
	}

	current := e.GetCurrent()
	wasActive := current != nil && strings.EqualFold(current.ID, target.ID)

	var switchedTo *runtime.VersionInfo
	if wasActive {
		var alternative *runtime.VersionInfo
		for _, version := range installed {
			if !strings.EqualFold(version.ID, target.ID) {
				altCopy := version
				alternative = &altCopy
				break
			}
		}

		if opts.AutoSwitch && alternative != nil {
			switched, err := e.Switch(alternative.ID)
			if err != nil {
				return nil, fmt.Errorf("failed to switch active Flutter version during uninstall: %w", err)
			}
			switchedTo = switched
		} else {
			if err := e.junctions.Remove(e.CurrentLink()); err != nil {
				return nil, err
			}
			if err := e.env.RemoveDirectoryFromUserPath(e.PathEntry()); err != nil {
				return nil, err
			}
			cfg, _ := platform.LoadConfig(e.paths)
			flutterCfg := cfg.EngineSettings("flutter")
			if strings.EqualFold(flutterCfg.LastActiveID, target.ID) {
				flutterCfg.LastActiveID = ""
				_ = platform.SaveConfig(e.paths, cfg)
			}
		}
	}

	removeAll := e.removeAll
	if removeAll == nil {
		removeAll = os.RemoveAll
	}
	if err := removeAll(target.Path); err != nil {
		return nil, fmt.Errorf("failed to delete version directory: %w%s", err, fileLockHint(err))
	}

	if !wasActive {
		remaining := e.ListInstalled()
		if len(remaining) == 0 {
			_ = e.junctions.Remove(e.CurrentLink())
			_ = e.env.RemoveDirectoryFromUserPath(e.PathEntry())
		}
		cfg, _ := platform.LoadConfig(e.paths)
		flutterCfg := cfg.EngineSettings("flutter")
		if strings.EqualFold(flutterCfg.LastActiveID, target.ID) {
			flutterCfg.LastActiveID = ""
			_ = platform.SaveConfig(e.paths, cfg)
		}
	}

	deletedCacheFiles := make([]string, 0)
	if opts.CleanCache {
		if cleaned, err := e.CleanCache(target.Version); err == nil && len(cleaned) > 0 {
			deletedCacheFiles = cleaned
		}
	}

	return &runtime.UninstallResult{
		Success:           true,
		Target:            target,
		WasActive:         wasActive,
		SwitchedTo:        switchedTo,
		DeletedCacheFiles: deletedCacheFiles,
	}, nil
}
