package pkgman

import (
	"fmt"
	"strings"
)

func (t *Tool) toggleGlobalBinPath(managerID, dir string, enable, force bool) (bool, error) {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return false, fmt.Errorf("manager does not expose a global bin directory")
	}
	if enable {
		if err := t.addUserPathDir(dir); err != nil {
			return false, err
		}
		if err := t.addOwnedPath(managerID, dir); err != nil {
			return false, err
		}
		return true, nil
	}

	if !t.pathContainsDir(dir) {
		_ = t.removeOwnedPath(managerID, dir)
		return false, nil
	}
	state := t.loadState()
	owned := false
	manager := t.stateManager(state, managerID)
	for _, entry := range manager.OwnedPathEntries {
		if normalizePath(entry) == normalizePath(dir) {
			owned = true
			break
		}
	}
	if !owned && !force {
		return false, fmt.Errorf("PATH entry '%s' is pre-existing; confirmation or force is required", dir)
	}
	removed, err := t.removeUserPathDir(dir)
	if err != nil {
		return false, err
	}
	if !removed {
		return false, nil
	}
	if err := t.removeOwnedPath(managerID, dir); err != nil {
		return false, err
	}
	return true, nil
}

func (t *Tool) cleanupManager(manager Manager, status PackageManagerStatus, opts PackageManagerCleanupOptions, onLine func(string)) (*PackageManagerCleanupResult, error) {
	result := NewPackageManagerCleanupResult()
	result.ManagerID = manager.ID()
	currentDir := strings.TrimSpace(status.GlobalBinDir)

	stateErr := t.mutateState(func(state *PkgmanState) error {
		managerState := t.stateManager(state, manager.ID())

		if !opts.KeepPath {
			if currentDir != "" {
				switch t.globalBinPathState(manager.ID(), currentDir, state) {
				case GlobalBinPathYawpsOwned:
					removed, err := t.removeUserPathDir(currentDir)
					if err != nil {
						return err
					}
					if removed {
						result.PathRemoved = true
						result.DeletedPaths = append(result.DeletedPaths, currentDir)
					}
				case GlobalBinPathPreExisting:
					result.PreservedPathEntries = append(result.PreservedPathEntries, currentDir)
				}
			}

			kept := make([]string, 0, len(managerState.OwnedPathEntries))
			for _, owned := range managerState.OwnedPathEntries {
				if normalizePath(owned) == normalizePath(currentDir) {
					continue
				}
				if !t.pathContainsDir(owned) {
					continue
				}
				removed, err := t.removeUserPathDir(owned)
				if err != nil {
					kept = append(kept, owned)
					continue
				}
				if removed {
					result.StalePathRemoved = true
					result.DeletedPaths = append(result.DeletedPaths, owned)
				}
			}
			managerState.OwnedPathEntries = kept
			managerState.CurrentGlobalBinDir = ""
		}

		if !opts.KeepCorepackShims {
			shimsDir := t.ShimsDir()
			if state.Corepack.ShimsOwned {
				if t.pathContainsDir(shimsDir) {
					removed, err := t.removeUserPathDir(shimsDir)
					if err != nil {
						return err
					}
					if removed {
						result.CorepackShimsRemoved = true
						result.DeletedPaths = append(result.DeletedPaths, shimsDir)
					}
				}
				state.Corepack.ShimsOwned = false
				state.Corepack.Enabled = false
			} else if t.pathContainsDir(shimsDir) {
				result.PreservedPathEntries = append(result.PreservedPathEntries, shimsDir)
			}
		} else {
			shimsDir := t.ShimsDir()
			if !state.Corepack.ShimsOwned && t.pathContainsDir(shimsDir) {
				result.PreservedPathEntries = append(result.PreservedPathEntries, shimsDir)
			}
		}
		return nil
	})
	if stateErr != nil {
		return nil, stateErr
	}

	if opts.CleanCache || opts.PurgePackages {
		skip := PackageManagerSkip{}
		if err := t.requireDependency(); err != nil {
			skip = PackageManagerSkip{
				Name:   manager.ID(),
				Code:   PackageManagerSkipDependencyUnsatisfied,
				Detail: err.Error(),
			}
		} else if !status.Available {
			code := PackageManagerSkipManagerNotInstalled
			detail := fmt.Sprintf("%s is not available", manager.DisplayName())
			if status.Source == "corepack-disabled" {
				detail = "Corepack shims are not enabled; run: yawps corepack enable"
			}
			skip = PackageManagerSkip{Name: manager.ID(), Code: code, Detail: detail}
		}
		if skip.Name != "" {
			result.Skipped = append(result.Skipped, skip)
		}

		if skip.Name == "" && opts.CleanCache {
			action := cleanupCacheAction(status.Capabilities)
			if action != "" {
				cacheResult, err := manager.CleanCache(action, onLine)
				if err != nil {
					return nil, err
				}
				result.CacheCleaned = cacheResult != nil && cacheResult.Success
			}
		}

		if skip.Name == "" && opts.PurgePackages {
			packages, err := manager.GetGlobalPackages()
			if err != nil {
				return nil, err
			}
			removeNames := make([]string, 0, len(packages))
			for _, pkg := range packages {
				if pkg.Reserved {
					result.Skipped = append(result.Skipped, skippedReserved(pkg.Name))
					continue
				}
				removeNames = append(removeNames, pkg.Name)
			}
			if len(removeNames) > 0 {
				removeResult, err := manager.RemoveGlobalPackages(removeNames, onLine)
				if err != nil {
					return nil, err
				}
				result.PackagesPurged = removeResult != nil && removeResult.Success
				if removeResult != nil {
					result.Skipped = append(result.Skipped, removeResult.Skipped...)
				}
			} else {
				result.PackagesPurged = true
			}
		}
	}

	result.Success = true
	result.Message = fmt.Sprintf("Cleaned %s PATH/cache state", manager.DisplayName())
	if status.ConflictMessage != "" {
		result.Message += "; conflict: " + status.ConflictMessage
	}
	for _, note := range status.Notes {
		if strings.Contains(strings.ToLower(note), "pnpm runtime") {
			result.Message += "; " + note
			break
		}
	}
	return result, nil
}

func cleanupCacheAction(caps PackageManagerCapabilities) string {
	switch {
	case caps.CacheClean:
		return "clean"
	case caps.CachePrune:
		return "prune"
	case caps.CacheStatus:
		return "status"
	default:
		return ""
	}
}

func (t *Tool) cleanupAll() (bool, bool, error) {
	t.stateMu.Lock()
	defer t.stateMu.Unlock()
	state := t.loadState()
	pathRemoved := true
	warnings := make([]string, 0)

	for _, manager := range []Manager{t.npmManager(), t.pnpmManager(), t.yarnManager()} {
		status, err := manager.Detect()
		if err != nil {
			pathRemoved = false
			continue
		}
		if strings.TrimSpace(status.GlobalBinDir) == "" {
			continue
		}
		switch t.globalBinPathState(manager.ID(), status.GlobalBinDir, state) {
		case GlobalBinPathYawpsOwned:
			if _, err := t.removeUserPathDir(status.GlobalBinDir); err != nil {
				pathRemoved = false
			}
		case GlobalBinPathPreExisting:
			warnings = append(warnings, fmt.Sprintf("preserved pre-existing PATH entry: %s", status.GlobalBinDir))
		}
	}

	for _, manager := range state.Managers {
		if manager == nil {
			continue
		}
		kept := make([]string, 0, len(manager.OwnedPathEntries))
		for _, owned := range manager.OwnedPathEntries {
			if !t.pathContainsDir(owned) {
				continue
			}
			removed, err := t.removeUserPathDir(owned)
			if err != nil {
				pathRemoved = false
				kept = append(kept, owned)
				continue
			}
			if !removed {
				kept = append(kept, owned)
			}
		}
		manager.OwnedPathEntries = kept
		if len(kept) == 0 {
			manager.CurrentGlobalBinDir = ""
		}
	}

	shimsDir := t.ShimsDir()
	shimsInPath := t.pathContainsDir(shimsDir)
	if state.Corepack.ShimsOwned {
		if shimsInPath {
			removed, err := t.removeUserPathDir(shimsDir)
			if err != nil {
				pathRemoved = false
			} else if removed || !t.pathContainsDir(shimsDir) {
				state.Corepack.ShimsOwned = false
				state.Corepack.Enabled = false
			}
		} else {
			state.Corepack.ShimsOwned = false
			state.Corepack.Enabled = false
		}
	} else if shimsInPath {
		warnings = append(warnings, fmt.Sprintf("preserved pre-existing PATH entry: %s", shimsDir))
	}

	if err := t.saveState(state); err != nil {
		return false, false, err
	}
	t.setCleanupWarnings(warnings)
	return pathRemoved, true, nil
}
