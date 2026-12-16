package pkgman

import (
	"fmt"
	"strings"
)

func unsupportedOutdatedMessage(variant string) string {
	switch variant {
	case "yarn-classic":
		return "Outdated checks are not supported for Yarn Classic; use yarn global upgrade"
	case "yarn-modern":
		return "Outdated checks are not supported for Yarn Modern; use yarn dlx for one-off tools"
	default:
		return "Outdated checks are not supported for this manager"
	}
}

func (t *Tool) GetStatus() (*PackageManagerToolStatus, error) {
	status := NewPackageManagerToolStatus()
	ok, _, message := t.dependency(t.registry)
	status.DependencySatisfied = ok
	status.DependencyMessage = message

	ctx := t.nodeContext()
	status.NodeVersion = ctx.Version
	status.NodeAbi = ctx.ABI
	status.NodeEnabled = ctx.Enabled
	status.NodeCurrentLink = ctx.CurrentLink

	managers := []Manager{t.npmManager(), t.pnpmManager(), t.yarnManager()}
	currentDirs := make([]string, 0, len(managers))
	for _, manager := range managers {
		managerStatus, err := t.detectManagerStatus(manager.ID())
		if err != nil {
			managerStatus = managerStatusBase(manager.ID(), manager.DisplayName(), "missing")
			managerStatus.Notes = append(managerStatus.Notes, fmt.Sprintf("manager detection failed: %v", err))
		}

		t.populateManagerStatus(manager, &managerStatus)
		currentDirs = append(currentDirs, managerStatus.GlobalBinDir)
		if managerStatus.ConflictMessage != "" {
			status.Conflicts = append(status.Conflicts, managerStatus.ConflictMessage)
		}
		status.Managers = append(status.Managers, managerStatus)
	}

	status.Corepack = t.corepackStatus()
	if status.Corepack.ConflictMessage != "" {
		status.Conflicts = append(status.Conflicts, status.Corepack.ConflictMessage)
	}
	status.Conflicts = dedupeStrings(status.Conflicts)
	status.StalePathEntries = t.staleOwnedPaths(currentDirs)
	return status, nil
}

// populateManagerStatus enriches a detected manager status with package counts,
// outdated data, unsupported-outdated guidance, and ABI drift. It is shared by
// the aggregate Tool.GetStatus and the detailed per-manager facade so both
// report the same numbers.
func (t *Tool) populateManagerStatus(manager Manager, managerStatus *PackageManagerStatus) {
	if managerStatus.Available {
		if packages, pkgErr := manager.GetGlobalPackages(); pkgErr == nil {
			managerStatus.PackagesCount = len(packages)
		} else {
			managerStatus.Notes = append(managerStatus.Notes, fmt.Sprintf("failed to list global packages: %v", pkgErr))
		}
		if managerStatus.Capabilities.OutdatedCheck {
			if outdated, outdatedErr := manager.CheckGlobalPackageUpdates(); outdatedErr == nil {
				managerStatus.OutdatedCount = len(outdated)
				managerStatus.OutdatedError = ""
			} else {
				managerStatus.OutdatedError = outdatedErr.Error()
			}
		} else {
			managerStatus.OutdatedError = unsupportedOutdatedMessage(managerStatus.Variant)
		}
	} else if !managerStatus.Capabilities.OutdatedCheck && managerStatus.Variant != "missing" {
		managerStatus.OutdatedError = unsupportedOutdatedMessage(managerStatus.Variant)
	}

	if managerStatus.Variant == "yarn-modern" {
		managerStatus.Drift = nil
	} else {
		managerStatus.Drift = t.driftInfo(managerStatus.ID, managerStatus.PackagesCount)
	}
}

func dedupeStrings(values []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(values))
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed == "" {
			continue
		}
		if _, ok := seen[trimmed]; ok {
			continue
		}
		seen[trimmed] = struct{}{}
		out = append(out, trimmed)
	}
	return out
}

func (t *Tool) DismissDrift(managerID string) (*PackageManagerStatus, error) {
	manager, err := t.managerForID(managerID)
	if err != nil {
		return nil, err
	}
	status, err := manager.GetStatus()
	if err != nil {
		return nil, err
	}
	if strings.EqualFold(managerID, "yarn") && status.Variant == "yarn-modern" {
		if err := t.mutateState(func(state *PkgmanState) error {
			managerState := t.stateManager(state, "yarn")
			managerState.DismissedAbi = ""
			return nil
		}); err != nil {
			return nil, err
		}
		return t.GetManagerStatusDetailed(managerID)
	}
	if err := t.dismissDrift(managerID); err != nil {
		return nil, err
	}
	return t.GetManagerStatusDetailed(managerID)
}
