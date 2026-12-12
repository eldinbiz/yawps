package main

import (
	"fmt"
	"strings"

	"yawps/pkg/tools/pkgman"
)

func (a *App) requirePkgman() (*pkgman.Tool, error) {
	if a.pkgmanTool == nil {
		return nil, fmt.Errorf("Node Package Managers tool is not initialized")
	}
	return a.pkgmanTool, nil
}

func (a *App) PkgmanGetStatus() (*pkgman.PackageManagerToolStatus, error) {
	tool, err := a.requirePkgman()
	if err != nil {
		return nil, err
	}
	return tool.GetStatus()
}

func (a *App) PkgmanGetSettings(managerID string) (*pkgman.PackageManagerSettingsSnapshot, error) {
	tool, err := a.requirePkgman()
	if err != nil {
		return nil, err
	}
	return tool.GetManagerSettings(managerID)
}

func (a *App) PkgmanSetSettings(payload map[string]interface{}) (*pkgman.PackageManagerSettingsSnapshot, error) {
	tool, err := a.requirePkgman()
	if err != nil {
		return nil, err
	}
	managerID := getString(payload, "managerId")
	updatesRaw, _ := payload["updates"].(map[string]interface{})
	updates := make(map[string]string, len(updatesRaw))
	for key, value := range updatesRaw {
		if text, ok := value.(string); ok {
			updates[key] = text
		}
	}
	return tool.SetManagerSettings(managerID, updates)
}

func (a *App) PkgmanUnsetSettings(payload map[string]interface{}) (*pkgman.PackageManagerSettingsSnapshot, error) {
	tool, err := a.requirePkgman()
	if err != nil {
		return nil, err
	}
	return tool.UnsetManagerSettings(getString(payload, "managerId"), getStringSlice(payload, "keys"))
}

func (a *App) PkgmanGetGlobalPackages(managerID string) ([]pkgman.GlobalPackage, error) {
	tool, err := a.requirePkgman()
	if err != nil {
		return nil, err
	}
	return tool.GetManagerGlobalPackages(managerID)
}

func (a *App) PkgmanCheckGlobalPackageUpdates(managerID string) ([]pkgman.GlobalPackage, error) {
	tool, err := a.requirePkgman()
	if err != nil {
		return nil, err
	}
	return tool.CheckManagerGlobalPackageUpdates(managerID)
}

func (a *App) PkgmanInstallGlobalPackage(payload map[string]interface{}) (*pkgman.PackageManagerOperationResult, error) {
	tool, err := a.requirePkgman()
	if err != nil {
		return nil, err
	}
	managerID := getString(payload, "managerId")
	return tool.InstallManagerGlobalPackage(managerID, getString(payload, "packageName"), getString(payload, "version"), func(line string) {
		a.emitToolLog(managerID, line)
	})
}

func (a *App) PkgmanUpdateGlobalPackages(payload map[string]interface{}) (*pkgman.PackageManagerOperationResult, error) {
	tool, err := a.requirePkgman()
	if err != nil {
		return nil, err
	}
	managerID := getString(payload, "managerId")
	return tool.UpdateManagerGlobalPackages(managerID, getStringSlice(payload, "names"), getBool(payload, "all", false), func(line string) {
		a.emitToolLog(managerID, line)
	})
}

func (a *App) PkgmanRebuildGlobalPackages(payload map[string]interface{}) (*pkgman.PackageManagerOperationResult, error) {
	tool, err := a.requirePkgman()
	if err != nil {
		return nil, err
	}
	managerID := getString(payload, "managerId")
	return tool.RebuildManagerGlobalPackages(managerID, getStringSlice(payload, "names"), func(line string) {
		a.emitToolLog(managerID, line)
	})
}

func (a *App) PkgmanRemoveGlobalPackages(payload map[string]interface{}) (*pkgman.PackageManagerOperationResult, error) {
	tool, err := a.requirePkgman()
	if err != nil {
		return nil, err
	}
	managerID := getString(payload, "managerId")
	names := getStringSlice(payload, "packageNames")
	if len(names) == 0 {
		if single := strings.TrimSpace(getString(payload, "packageName")); single != "" {
			names = []string{single}
		}
	}
	return tool.RemoveManagerGlobalPackages(managerID, names, func(line string) {
		a.emitToolLog(managerID, line)
	})
}

func (a *App) PkgmanToggleGlobalBinPath(payload map[string]interface{}) (bool, error) {
	tool, err := a.requirePkgman()
	if err != nil {
		return false, err
	}
	enableRaw, ok := payload["enable"]
	if !ok {
		return false, fmt.Errorf("enable is required and must be a boolean")
	}
	enable, ok := enableRaw.(bool)
	if !ok {
		return false, fmt.Errorf("enable must be a boolean")
	}
	return tool.ToggleManagerGlobalBinPath(getString(payload, "managerId"), enable, getBool(payload, "force", false))
}

func (a *App) PkgmanCleanCache(payload map[string]interface{}) (*pkgman.PackageManagerOperationResult, error) {
	tool, err := a.requirePkgman()
	if err != nil {
		return nil, err
	}
	managerID := getString(payload, "managerId")
	return tool.CleanManagerCache(managerID, getString(payload, "action"), func(line string) {
		a.emitToolLog(managerID, line)
	})
}

func (a *App) PkgmanDismissDrift(managerID string) (*pkgman.PackageManagerStatus, error) {
	tool, err := a.requirePkgman()
	if err != nil {
		return nil, err
	}
	return tool.DismissDrift(managerID)
}

func (a *App) PkgmanCleanup(opts pkgman.PackageManagerCleanupOptions) (*pkgman.PackageManagerCleanupResult, error) {
	tool, err := a.requirePkgman()
	if err != nil {
		return nil, err
	}
	return tool.CleanupManager(opts.ManagerID, opts, func(line string) {
		a.emitToolLog(opts.ManagerID, line)
	})
}

func (a *App) PkgmanCorepackAction(payload map[string]interface{}) (*pkgman.CorepackStatus, error) {
	tool, err := a.requirePkgman()
	if err != nil {
		return nil, err
	}
	action := strings.ToLower(strings.TrimSpace(getString(payload, "action")))
	switch action {
	case "install", "enable", "disable", "set-version", "cache-clean", "status":
	default:
		return nil, fmt.Errorf("unsupported Corepack action '%s'", action)
	}
	a.emitToolLog("corepack", fmt.Sprintf("corepack %s", action))
	return tool.CorepackAction(action, getString(payload, "manager"), getString(payload, "version"))
}
