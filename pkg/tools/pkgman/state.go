package pkgman

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var percentEnvRegex = regexp.MustCompile(`%([A-Za-z_][A-Za-z0-9_]*)%`)

func expandPathEnv(value string) string {
	expanded := os.ExpandEnv(value)
	return percentEnvRegex.ReplaceAllStringFunc(expanded, func(match string) string {
		name := strings.Trim(match, "%")
		return os.Getenv(name)
	})
}

func normalizeState(state *PkgmanState) {
	if state.Managers == nil {
		state.Managers = make(map[string]*PkgmanManagerState)
	}
	if state.Corepack.Provisioned == nil {
		state.Corepack.Provisioned = make(map[string]string)
	}
	for _, id := range []string{"npm", "pnpm", "yarn"} {
		if state.Managers[id] == nil {
			state.Managers[id] = NewPkgmanManagerState()
		}
	}
	for id, manager := range state.Managers {
		if manager == nil {
			manager = NewPkgmanManagerState()
			state.Managers[id] = manager
		}
		if manager.OwnedPathEntries == nil {
			manager.OwnedPathEntries = []string{}
		}
	}
}

func (t *Tool) loadState() *PkgmanState {
	raw, err := os.ReadFile(t.StatePath())
	if err != nil {
		state := NewPkgmanState()
		normalizeState(state)
		return state
	}
	state := NewPkgmanState()
	if err := json.Unmarshal(raw, state); err != nil {
		state = NewPkgmanState()
		normalizeState(state)
		return state
	}
	normalizeState(state)
	return state
}

func (t *Tool) saveState(state *PkgmanState) error {
	if state == nil {
		state = NewPkgmanState()
	}
	normalizeState(state)
	if err := os.MkdirAll(t.paths.ToolDir("pkgman"), 0755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	statePath := t.StatePath()
	tmpPath := statePath + ".tmp"
	if err := os.WriteFile(tmpPath, raw, 0644); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, statePath); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return nil
}

func (t *Tool) stateManager(state *PkgmanState, id string) *PkgmanManagerState {
	key := strings.ToLower(strings.TrimSpace(id))
	if state.Managers == nil {
		state.Managers = make(map[string]*PkgmanManagerState)
	}
	manager, ok := state.Managers[key]
	if !ok || manager == nil {
		manager = NewPkgmanManagerState()
		state.Managers[key] = manager
	}
	if manager.OwnedPathEntries == nil {
		manager.OwnedPathEntries = []string{}
	}
	return manager
}

func normalizePath(dir string) string {
	trimmed := strings.TrimSpace(dir)
	if trimmed == "" {
		return ""
	}
	return strings.ToLower(filepath.Clean(expandPathEnv(trimmed)))
}

func (t *Tool) userPathEntries() []string {
	raw, _, err := t.env.Store.ReadUserPath()
	if err != nil {
		return nil
	}
	parts := strings.Split(raw, ";")
	entries := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			entries = append(entries, trimmed)
		}
	}
	return entries
}

// pathContainsDir compares User PATH entries after expanding environment
// variables and normalizing separators/case, so %APPDATA%\npm matches the
// expanded npm prefix.
func (t *Tool) pathContainsDir(dir string) bool {
	target := normalizePath(dir)
	if target == "" {
		return false
	}
	for _, entry := range t.userPathEntries() {
		if normalizePath(entry) == target {
			return true
		}
	}
	return false
}

func (t *Tool) addUserPathDir(dir string) error {
	cleanDir := filepath.Clean(strings.TrimSpace(dir))
	target := normalizePath(cleanDir)
	if target == "" {
		return nil
	}
	raw, expandSZ, err := t.env.Store.ReadUserPath()
	if err != nil {
		return err
	}
	entries := make([]string, 0)
	for _, part := range strings.Split(raw, ";") {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" || normalizePath(trimmed) == target {
			continue
		}
		entries = append(entries, trimmed)
	}
	entries = append([]string{cleanDir}, entries...)
	if err := t.env.Store.WriteUserPath(strings.Join(entries, ";"), expandSZ); err != nil {
		return err
	}
	t.env.Store.BroadcastSettingChange()
	return nil
}

func (t *Tool) removeUserPathDir(dir string) (bool, error) {
	target := normalizePath(dir)
	if target == "" {
		return false, nil
	}
	raw, expandSZ, err := t.env.Store.ReadUserPath()
	if err != nil {
		return false, err
	}
	parts := strings.Split(raw, ";")
	kept := make([]string, 0, len(parts))
	removed := false
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			continue
		}
		if normalizePath(trimmed) == target {
			removed = true
			continue
		}
		kept = append(kept, trimmed)
	}
	if !removed {
		return false, nil
	}
	if err := t.env.Store.WriteUserPath(strings.Join(kept, ";"), expandSZ); err != nil {
		return false, err
	}
	t.env.Store.BroadcastSettingChange()
	return true, nil
}

func (t *Tool) mutateState(fn func(*PkgmanState) error) error {
	t.stateMu.Lock()
	defer t.stateMu.Unlock()
	state := t.loadState()
	if err := fn(state); err != nil {
		return err
	}
	return t.saveState(state)
}

func (t *Tool) recordABI(managerID string) {
	ctx := t.nodeContext()
	if strings.TrimSpace(ctx.ABI) == "" {
		return
	}
	_ = t.mutateState(func(state *PkgmanState) error {
		manager := t.stateManager(state, managerID)
		manager.LastNodeAbi = ctx.ABI
		manager.LastNodeVersion = ctx.Version
		return nil
	})
}

func (t *Tool) driftInfo(managerID string, affectedPackages int) *PackageManagerDriftInfo {
	ctx := t.nodeContext()
	currentABI := strings.TrimSpace(ctx.ABI)
	state := t.loadState()
	manager := t.stateManager(state, managerID)
	lastABI := strings.TrimSpace(manager.LastNodeAbi)
	if lastABI == "" || currentABI == "" || lastABI == currentABI {
		return nil
	}
	dismissed := strings.TrimSpace(manager.DismissedAbi) == currentABI
	info := &PackageManagerDriftInfo{
		ManagerID:          strings.ToLower(managerID),
		HasDrift:           !dismissed,
		Dismissed:          dismissed,
		LastNodeAbi:        lastABI,
		CurrentNodeAbi:     currentABI,
		LastNodeVersion:    manager.LastNodeVersion,
		CurrentNodeVersion: ctx.Version,
		AffectedPackages:   affectedPackages,
		Message:            fmt.Sprintf("Node ABI changed from %s to %s", lastABI, currentABI),
	}
	if dismissed {
		info.Message = fmt.Sprintf("Drift dismissed for Node ABI %s", currentABI)
	}
	return info
}

func (t *Tool) dismissDrift(managerID string) error {
	ctx := t.nodeContext()
	if strings.TrimSpace(ctx.ABI) == "" {
		return fmt.Errorf("unable to determine the active Node ABI")
	}
	return t.mutateState(func(state *PkgmanState) error {
		manager := t.stateManager(state, managerID)
		manager.DismissedAbi = ctx.ABI
		return nil
	})
}

func (t *Tool) globalBinPathState(managerID, dir string, state *PkgmanState) string {
	normalized := normalizePath(dir)
	if normalized == "" {
		return GlobalBinPathAbsent
	}
	if !t.pathContainsDir(dir) {
		return GlobalBinPathAbsent
	}
	manager := t.stateManager(state, managerID)
	for _, owned := range manager.OwnedPathEntries {
		if normalizePath(owned) == normalized {
			return GlobalBinPathYawpsOwned
		}
	}
	return GlobalBinPathPreExisting
}

func (t *Tool) addOwnedPath(managerID, dir string) error {
	if normalizePath(dir) == "" {
		return nil
	}
	return t.mutateState(func(state *PkgmanState) error {
		manager := t.stateManager(state, managerID)
		manager.CurrentGlobalBinDir = filepath.Clean(strings.TrimSpace(dir))
		found := false
		for _, owned := range manager.OwnedPathEntries {
			if normalizePath(owned) == normalizePath(dir) {
				found = true
				break
			}
		}
		if !found {
			manager.OwnedPathEntries = append(manager.OwnedPathEntries, filepath.Clean(strings.TrimSpace(dir)))
		}
		return nil
	})
}

func (t *Tool) removeOwnedPath(managerID, dir string) error {
	return t.mutateState(func(state *PkgmanState) error {
		manager := t.stateManager(state, managerID)
		normalized := normalizePath(dir)
		kept := make([]string, 0, len(manager.OwnedPathEntries))
		for _, owned := range manager.OwnedPathEntries {
			if normalizePath(owned) == normalized {
				continue
			}
			kept = append(kept, owned)
		}
		manager.OwnedPathEntries = kept
		if normalizePath(manager.CurrentGlobalBinDir) == normalized {
			manager.CurrentGlobalBinDir = ""
		}
		return nil
	})
}

func (t *Tool) staleOwnedPaths(currentDirs []string) []string {
	current := make(map[string]struct{}, len(currentDirs))
	for _, dir := range currentDirs {
		if normalized := normalizePath(dir); normalized != "" {
			current[normalized] = struct{}{}
		}
	}
	state := t.loadState()
	seen := map[string]struct{}{}
	stale := make([]string, 0)
	for _, manager := range state.Managers {
		if manager == nil {
			continue
		}
		for _, owned := range manager.OwnedPathEntries {
			normalized := normalizePath(owned)
			if normalized == "" {
				continue
			}
			if _, ok := current[normalized]; ok {
				continue
			}
			if !t.pathContainsDir(owned) {
				continue
			}
			if _, ok := seen[normalized]; ok {
				continue
			}
			seen[normalized] = struct{}{}
			stale = append(stale, filepath.Clean(strings.TrimSpace(owned)))
		}
	}
	return stale
}

func (t *Tool) stateManagerSnapshot(managerID string) *PkgmanManagerState {
	state := t.loadState()
	manager := t.stateManager(state, managerID)
	copyManager := *manager
	copyManager.OwnedPathEntries = append([]string(nil), manager.OwnedPathEntries...)
	return &copyManager
}
