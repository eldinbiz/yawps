package golang

import (
	"fmt"
	"os"
	"strings"

	"yawps/pkg/platform"
	"yawps/pkg/runtime"
)

func (e *Engine) Uninstall(opts runtime.UninstallOptions) (*runtime.UninstallResult, error) {
	installed := e.ListInstalled()
	target := resolveInstalledMatch(installed, opts.VersionID)
	if target == nil {
		return nil, fmt.Errorf("Go version '%s' is not installed", opts.VersionID)
	}

	cur := e.GetCurrent()
	wasActive := cur != nil && strings.EqualFold(cur.ID, target.ID)

	var switchedTo *runtime.VersionInfo
	if wasActive {
		var alternative *runtime.VersionInfo
		for _, v := range installed {
			if !strings.EqualFold(v.ID, target.ID) {
				altCopy := v
				alternative = &altCopy
				break
			}
		}

		if opts.AutoSwitch && alternative != nil {
			sw, err := e.Switch(alternative.ID)
			if err != nil {
				return nil, fmt.Errorf("failed to switch active Go version during uninstall: %w", err)
			}
			switchedTo = sw
		} else {
			if err := e.junctions.Remove(e.CurrentLink()); err != nil {
				return nil, err
			}
			_ = e.cleanupManagedEnvVars()
			cfg, _ := platform.LoadConfig(e.paths)
			goCfg := cfg.EngineSettings("go")
			if strings.EqualFold(goCfg.LastActiveID, target.ID) {
				goCfg.LastActiveID = ""
				_ = platform.SaveConfig(e.paths, cfg)
			}
		}
	}

	if err := os.RemoveAll(target.Path); err != nil {
		return nil, fmt.Errorf("failed to delete version directory: %w", err)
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
