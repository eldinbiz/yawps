package pkgman

import (
	"fmt"
	"sort"
	"strings"
)

var packagePresets = []string{
	"typescript",
	"ts-node",
	"eslint",
	"prettier",
	"nodemon",
	"serve",
	"tsx",
	"vitest",
}

// Presets returns the manager-independent global package presets.
func Presets() []string {
	out := make([]string, len(packagePresets))
	copy(out, packagePresets)
	return out
}

var presetNames = func() map[string]struct{} {
	out := make(map[string]struct{}, len(packagePresets))
	for _, name := range packagePresets {
		out[name] = struct{}{}
	}
	return out
}()

var reservedPackageNames = map[string]struct{}{
	"npm":      {},
	"pnpm":     {},
	"yarn":     {},
	"yarnpkg":  {},
	"corepack": {},
}

func validatePackageSpec(spec string) error {
	trimmed := strings.TrimSpace(spec)
	if trimmed == "" {
		return fmt.Errorf("package name cannot be empty")
	}
	if strings.HasPrefix(trimmed, "-") {
		return fmt.Errorf("invalid package name '%s': names cannot start with '-'", spec)
	}
	if strings.ContainsAny(trimmed, " \t\r\n\"'&|;()$`\\") {
		return fmt.Errorf("invalid package name '%s': contains unsupported characters", spec)
	}
	return nil
}

func packageBaseName(spec string) string {
	trimmed := strings.TrimSpace(spec)
	if strings.HasPrefix(trimmed, "@") {
		if slash := strings.IndexByte(trimmed, '/'); slash >= 0 {
			rest := trimmed[slash+1:]
			if at := strings.IndexByte(rest, '@'); at >= 0 {
				rest = rest[:at]
			}
			return strings.ToLower(rest)
		}
	}
	if at := strings.IndexByte(trimmed, '@'); at > 0 {
		trimmed = trimmed[:at]
	}
	return strings.ToLower(trimmed)
}

func isReservedPackageSpec(spec string) bool {
	_, ok := reservedPackageNames[packageBaseName(spec)]
	return ok
}

func isPresetPackage(name string) bool {
	_, ok := presetNames[strings.ToLower(strings.TrimSpace(name))]
	return ok
}

func newGlobalPackage(name, version string) GlobalPackage {
	pkg := NewGlobalPackage()
	pkg.Name = strings.TrimSpace(name)
	pkg.Version = strings.TrimSpace(version)
	pkg.IsPreset = isPresetPackage(pkg.Name)
	pkg.Reserved = isReservedPackageSpec(pkg.Name)
	pkg.Removable = !pkg.Reserved
	pkg.EngineCompatible = true
	return pkg
}

func sortGlobalPackages(packages []GlobalPackage) {
	sort.Slice(packages, func(i, j int) bool {
		return strings.ToLower(packages[i].Name) < strings.ToLower(packages[j].Name)
	})
}

func newOperationResult(managerID, action string) *PackageManagerOperationResult {
	result := NewPackageManagerOperationResult()
	result.ManagerID = managerID
	result.Action = action
	return result
}

func (t *Tool) finalizeOperation(manager Manager, result *PackageManagerOperationResult, runErr error) (*PackageManagerOperationResult, error) {
	switch {
	case runErr != nil:
		result.Success = false
		result.Error = runErr.Error()
	case len(result.Failed) > 0:
		result.Success = false
		if strings.TrimSpace(result.Error) == "" {
			result.Error = fmt.Sprintf("%d package operation(s) failed", len(result.Failed))
		}
	default:
		result.Success = true
	}
	if snapshot, err := manager.GetStatus(); err == nil {
		result.Snapshot = snapshot
		if snapshot.ConflictMessage != "" {
			result.Notes = append(result.Notes, snapshot.ConflictMessage)
		}
		for _, note := range snapshot.Notes {
			if strings.Contains(strings.ToLower(note), "pnpm runtime") {
				result.Notes = append(result.Notes, note)
				break
			}
		}
	} else {
		result.Notes = append(result.Notes, fmt.Sprintf("failed to refresh manager status: %v", err))
	}
	if result.Success {
		switch result.Action {
		case "install", "update", "rebuild", "reinstall", "remove":
			t.recordABI(manager.ID())
		}
	}
	return result, nil
}

func (t *Tool) allNonReservedPackages(manager Manager) ([]string, []PackageManagerSkip, error) {
	packages, err := manager.GetGlobalPackages()
	if err != nil {
		return nil, nil, err
	}
	targets := make([]string, 0, len(packages))
	skipped := make([]PackageManagerSkip, 0)
	for _, pkg := range packages {
		if pkg.Reserved || isReservedPackageSpec(pkg.Name) {
			skipped = append(skipped, skippedReserved(pkg.Name))
			continue
		}
		targets = append(targets, pkg.Name)
	}
	return targets, skipped, nil
}

func (t *Tool) resolveExplicitTargets(names []string, allowReservedSkip bool) ([]string, []PackageManagerSkip, error) {
	if len(names) == 0 {
		return nil, nil, nil
	}
	targets := make([]string, 0, len(names))
	skipped := make([]PackageManagerSkip, 0)
	for _, name := range names {
		if err := validatePackageSpec(name); err != nil {
			return nil, nil, err
		}
		if isReservedPackageSpec(name) {
			if allowReservedSkip {
				skipped = append(skipped, skippedReserved(name))
				continue
			}
			return nil, nil, reservedError(name)
		}
		targets = append(targets, name)
	}
	return targets, skipped, nil
}

func skippedReserved(name string) PackageManagerSkip {
	return PackageManagerSkip{
		Name:   name,
		Code:   PackageManagerSkipReservedPackage,
		Detail: "Node/Corepack provisioning owns this package",
	}
}

func reservedError(spec string) error {
	return fmt.Errorf("package '%s' is managed by Node/Corepack provisioning; use Node/Corepack commands instead", spec)
}
