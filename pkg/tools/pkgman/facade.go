package pkgman

import (
	"fmt"
	"strings"
)

// The exported facade below keeps app.go/CLI wiring independent of private
// adapter types while preserving the canonical manager DTOs.

func (t *Tool) GetManagerStatus(managerID string) (*PackageManagerStatus, error) {
	manager, err := t.managerForID(managerID)
	if err != nil {
		return nil, err
	}
	return manager.GetStatus()
}

// GetManagerStatusDetailed returns a manager status enriched with global package
// counts, outdated data, and ABI drift, matching the per-manager view produced by
// Tool.GetStatus. Read-only callers that need accurate package/drift reporting
// (such as the CLI status command) should use this instead of the cheap
// GetManagerStatus facade.
func (t *Tool) GetManagerStatusDetailed(managerID string) (*PackageManagerStatus, error) {
	manager, err := t.managerForID(managerID)
	if err != nil {
		return nil, err
	}
	managerStatus, detectErr := t.detectManagerStatus(manager.ID())
	if detectErr != nil {
		managerStatus = managerStatusBase(manager.ID(), manager.DisplayName(), "missing")
		managerStatus.Notes = append(managerStatus.Notes, fmt.Sprintf("manager detection failed: %v", detectErr))
	}
	t.populateManagerStatus(manager, &managerStatus)
	return &managerStatus, nil
}

func (t *Tool) decorateSettingsSnapshot(snapshot *PackageManagerSettingsSnapshot) *PackageManagerSettingsSnapshot {
	if snapshot == nil {
		return nil
	}
	ok, _, message := t.dependency(t.registry)
	snapshot.DependencySatisfied = ok
	snapshot.DependencyMessage = message
	return snapshot
}

func (t *Tool) GetManagerSettings(managerID string) (*PackageManagerSettingsSnapshot, error) {
	manager, err := t.managerForID(managerID)
	if err != nil {
		return nil, err
	}
	snapshot, err := manager.GetSettings()
	if err != nil {
		return nil, err
	}
	return t.decorateSettingsSnapshot(snapshot), nil
}

func (t *Tool) SetManagerSettings(managerID string, updates map[string]string) (*PackageManagerSettingsSnapshot, error) {
	manager, err := t.managerForID(managerID)
	if err != nil {
		return nil, err
	}
	snapshot, err := manager.SetSettings(updates)
	if err != nil {
		return nil, err
	}
	return t.decorateSettingsSnapshot(snapshot), nil
}

func (t *Tool) UnsetManagerSettings(managerID string, keys []string) (*PackageManagerSettingsSnapshot, error) {
	manager, err := t.managerForID(managerID)
	if err != nil {
		return nil, err
	}
	snapshot, err := manager.UnsetSettings(keys)
	if err != nil {
		return nil, err
	}
	return t.decorateSettingsSnapshot(snapshot), nil
}

func (t *Tool) GetManagerGlobalPackages(managerID string) ([]GlobalPackage, error) {
	manager, err := t.managerForID(managerID)
	if err != nil {
		return nil, err
	}
	return manager.GetGlobalPackages()
}

func (t *Tool) CheckManagerGlobalPackageUpdates(managerID string) ([]GlobalPackage, error) {
	manager, err := t.managerForID(managerID)
	if err != nil {
		return nil, err
	}
	return manager.CheckGlobalPackageUpdates()
}

func (t *Tool) InstallManagerGlobalPackage(managerID, name, version string, onLine func(string)) (*PackageManagerOperationResult, error) {
	manager, err := t.managerForID(managerID)
	if err != nil {
		return nil, err
	}
	return manager.InstallGlobalPackage(name, version, onLine)
}

func (t *Tool) UpdateManagerGlobalPackages(managerID string, names []string, all bool, onLine func(string)) (*PackageManagerOperationResult, error) {
	manager, err := t.managerForID(managerID)
	if err != nil {
		return nil, err
	}
	return manager.UpdateGlobalPackages(names, all, onLine)
}

func (t *Tool) RebuildManagerGlobalPackages(managerID string, names []string, onLine func(string)) (*PackageManagerOperationResult, error) {
	manager, err := t.managerForID(managerID)
	if err != nil {
		return nil, err
	}
	return manager.RebuildGlobalPackages(names, onLine)
}

func (t *Tool) RemoveManagerGlobalPackages(managerID string, names []string, onLine func(string)) (*PackageManagerOperationResult, error) {
	manager, err := t.managerForID(managerID)
	if err != nil {
		return nil, err
	}
	return manager.RemoveGlobalPackages(names, onLine)
}

func (t *Tool) ToggleManagerGlobalBinPath(managerID string, enable, force bool) (bool, error) {
	manager, err := t.managerForID(managerID)
	if err != nil {
		return false, err
	}
	return manager.ToggleGlobalBinPath(enable, force)
}

func (t *Tool) CleanManagerCache(managerID, action string, onLine func(string)) (*PackageManagerOperationResult, error) {
	manager, err := t.managerForID(managerID)
	if err != nil {
		return nil, err
	}
	return manager.CleanCache(action, onLine)
}

func (t *Tool) CleanupManager(managerID string, opts PackageManagerCleanupOptions, onLine func(string)) (*PackageManagerCleanupResult, error) {
	manager, err := t.managerForID(managerID)
	if err != nil {
		return nil, err
	}
	if opts.ManagerID != "" && !equalFoldTrim(opts.ManagerID, managerID) {
		return nil, fmt.Errorf("cleanup managerId %q does not match selected manager %q", opts.ManagerID, managerID)
	}
	opts.ManagerID = managerID
	return manager.Cleanup(opts, onLine)
}

func equalFoldTrim(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}
