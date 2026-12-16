package pkgman

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type yarnManager struct {
	tool *Tool
}

var _ Manager = (*yarnManager)(nil)

func (t *Tool) yarnManager() *yarnManager { return &yarnManager{tool: t} }

func (m *yarnManager) ID() string          { return "yarn" }
func (m *yarnManager) DisplayName() string { return "Yarn" }

func classicCapabilities() PackageManagerCapabilities {
	return PackageManagerCapabilities{
		BundledWithNode:     false,
		GlobalPackages:      true,
		ProjectLocalOnly:    false,
		SettingsMode:        "readonly",
		CacheKind:           "yarn-classic",
		VersionProvisioning: "external",
		ManagesNode:         false,
		OutdatedCheck:       false,
		CacheClean:          true,
		CacheVerify:         false,
		CachePrune:          false,
		CacheStatus:         true,
	}
}

func modernCapabilities() PackageManagerCapabilities {
	return PackageManagerCapabilities{
		BundledWithNode:     false,
		GlobalPackages:      false,
		ProjectLocalOnly:    true,
		SettingsMode:        "readonly",
		CacheKind:           "yarn-modern",
		VersionProvisioning: "corepack",
		ManagesNode:         false,
		OutdatedCheck:       false,
		CacheClean:          true,
		CacheVerify:         false,
		CachePrune:          false,
		CacheStatus:         true,
	}
}

func (m *yarnManager) Capabilities() PackageManagerCapabilities {
	status, err := m.Detect()
	if err == nil && status.Variant == "yarn-modern" {
		return modernCapabilities()
	}
	return classicCapabilities()
}

func yarnMajor(version string) int {
	parts := strings.SplitN(strings.TrimSpace(version), ".", 2)
	if len(parts) == 0 {
		return 0
	}
	major, _ := strconv.Atoi(parts[0])
	return major
}

func (t *Tool) yarnConfigPath(modern bool) string {
	home, _ := t.homeDir()
	if modern {
		return filepath.Join(home, ".yarnrc.yml")
	}
	return filepath.Join(home, ".yarnrc")
}

func (t *Tool) yarnCommand(args []string, env map[string]string) (CommandSpec, error) {
	candidates := t.managerCandidates("yarn")
	if len(candidates) == 0 {
		return CommandSpec{}, fmt.Errorf("Yarn is not installed; install it through Corepack or PATH")
	}
	return CommandSpec{Name: candidates[0].Path, Args: args, Env: env}, nil
}

func (m *yarnManager) Detect() (PackageManagerStatus, error) {
	t := m.tool
	status := managerStatusBase("yarn", "Yarn", "missing")
	status.Capabilities = classicCapabilities()
	status.Notes = []string{}
	status.ConfigPaths = []string{}

	winner, shadowed, version := t.managerCandidatesWithVersion("yarn")
	if winner.Path == "" {
		status.Source = "missing"
		status.Available = false
		status.Notes = append(status.Notes, "Yarn is not installed; install it through Corepack or add it to PATH")
		status.ConfigPaths = []string{t.yarnConfigPath(false), t.yarnConfigPath(true)}
		status.GlobalBinPathState = GlobalBinPathAbsent
		return status, nil
	}

	// A Corepack shim whose version cannot be resolved offline must stay
	// attributed to Corepack instead of collapsing to a missing PATH manager.
	if strings.TrimSpace(version) == "" && (winner.Source == "corepack" || winner.Source == "corepack-disabled") {
		status.Variant = "missing"
		status.Capabilities = classicCapabilities()
		status.Capabilities.VersionProvisioning = "corepack"
		status.Available = false
		status.Source = winner.Source
		status.Version = version
		status.ExecutablePath = winner.Path
		status.ShadowedPaths = shadowed
		status.ConflictMessage = conflictMessageFor("yarn", winner, shadowed)
		if winner.Source == "corepack-disabled" {
			status.Notes = append(status.Notes, "Corepack shims are not enabled; run: yawps corepack enable")
		}
		status.Notes = append(status.Notes, "Yarn version could not be resolved offline; re-provision with: yawps corepack set-version yarn@<version>")
		return status, nil
	}

	major := yarnMajor(version)
	switch {
	case major == 1:
		status.Variant = "yarn-classic"
		status.Capabilities = classicCapabilities()
	case major >= 2:
		status.Variant = "yarn-modern"
		status.Capabilities = modernCapabilities()
	default:
		status.Variant = "missing"
		status.Capabilities = classicCapabilities()
		status.Available = false
		status.Source = "missing"
		status.Version = version
		status.ExecutablePath = winner.Path
		status.Notes = append(status.Notes, "Unable to determine the Yarn major version")
		return status, nil
	}

	status.Version = version
	status.ExecutablePath = winner.Path
	status.Source = winner.Source
	status.Available = winner.InPath
	status.ShadowedPaths = shadowed
	status.ConflictMessage = conflictMessageFor("yarn", winner, shadowed)
	if winner.Source == "corepack" || winner.Source == "corepack-disabled" {
		status.Capabilities.VersionProvisioning = "corepack"
	}
	if winner.Source == "corepack-disabled" {
		status.Notes = append(status.Notes, "Corepack shims are not enabled; run: yawps corepack enable")
	}

	if status.Variant == "yarn-classic" {
		status.ConfigPaths = []string{t.yarnConfigPath(false)}
		if result := t.execManager(CommandSpec{Name: winner.Path, Args: []string{"global", "bin"}}); result.Err == nil {
			status.GlobalBinDir = strings.TrimSpace(result.Stdout)
		}
		if result := t.execManager(CommandSpec{Name: winner.Path, Args: []string{"cache", "dir"}}); result.Err == nil {
			if value := strings.TrimSpace(result.Stdout); value != "" {
				status.CacheDir = value
			}
		}
		if status.CacheDir == "" {
			status.CacheDir = filepath.Join(t.localAppDataDir(), "Yarn", "Cache")
		}
		status.IsGlobalBinInPath = t.pathContainsDir(status.GlobalBinDir)
		state := t.loadState()
		status.GlobalBinPathState = t.globalBinPathState("yarn", status.GlobalBinDir, state)
		status.Notes = append(status.Notes, "Outdated checks are not supported for Yarn Classic; use: yarn global upgrade")
	} else {
		status.ConfigPaths = []string{t.yarnConfigPath(true)}
		status.GlobalBinDir = ""
		status.GlobalBinPathState = GlobalBinPathAbsent
		status.CacheDir = filepath.Join(t.localAppDataDir(), "Yarn", "Berry", "cache")
		if result := t.execManager(CommandSpec{Name: winner.Path, Args: []string{"config", "get", "cacheFolder"}}); result.Err == nil {
			if value := strings.TrimSpace(result.Stdout); value != "" {
				status.CacheDir = value
			}
		}
		status.Notes = append(status.Notes,
			"Yarn Modern is project-local only; YAWPS never edits package.json, .yarnrc.yml, lockfiles, or project node_modules.",
			"Use yarn dlx for one-off executables; project packageManager pins affect user shells through Corepack shims.",
			"Outdated checks and global mutations are not supported for Yarn Modern.")
	}
	return status, nil
}

func (m *yarnManager) GetStatus() (*PackageManagerStatus, error) {
	status, err := m.Detect()
	if err != nil {
		return nil, err
	}
	return &status, nil
}

func (m *yarnManager) GetSettings() (*PackageManagerSettingsSnapshot, error) {
	t := m.tool
	status, err := m.Detect()
	if err != nil {
		return nil, err
	}
	snapshot := NewPackageManagerSettingsSnapshot()
	snapshot.ManagerID = "yarn"
	snapshot.Variant = status.Variant
	snapshot.SettingsMode = "readonly"
	if status.Variant == "yarn-modern" {
		configPath := t.yarnConfigPath(true)
		snapshot.ConfigPaths = []string{configPath}
		entries, err := readYarnModernEntries(configPath)
		if err != nil {
			return nil, err
		}
		snapshot.Entries = entries
		snapshot.Notes = append(snapshot.Notes, "Yarn Modern config is read-only; .yarnrc.yml is shown as top-level keys/raw lines without a YAML dependency")
	} else {
		configPath := t.yarnConfigPath(false)
		snapshot.ConfigPaths = []string{configPath}
		entries, err := readYarnClassicEntries(configPath)
		if err != nil {
			return nil, err
		}
		snapshot.Entries = entries
		snapshot.Notes = append(snapshot.Notes, "Yarn Classic .yarnrc is read-only")
	}
	snapshot.HasSecrets = snapshotHasSecrets(snapshot.Entries)
	return snapshot, nil
}

func (m *yarnManager) SetSettings(map[string]string) (*PackageManagerSettingsSnapshot, error) {
	return nil, fmt.Errorf("Yarn settings are read-only")
}

func (m *yarnManager) UnsetSettings([]string) (*PackageManagerSettingsSnapshot, error) {
	return nil, fmt.Errorf("Yarn settings are read-only")
}

func scanNodeModulesPackages(globalDir string) []GlobalPackage {
	modulesDir := filepath.Join(globalDir, "node_modules")
	packages := make([]GlobalPackage, 0)
	entries, err := os.ReadDir(modulesDir)
	if err != nil {
		return packages
	}
	readPackage := func(path string) {
		raw, err := os.ReadFile(filepath.Join(path, "package.json"))
		if err != nil {
			return
		}
		var data struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		}
		if err := json.Unmarshal(raw, &data); err != nil || data.Name == "" {
			return
		}
		pkg := newGlobalPackage(data.Name, data.Version)
		pkg.Path = path
		packages = append(packages, pkg)
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if strings.HasPrefix(entry.Name(), "@") {
			scopedDir := filepath.Join(modulesDir, entry.Name())
			scopedEntries, err := os.ReadDir(scopedDir)
			if err != nil {
				continue
			}
			for _, scoped := range scopedEntries {
				if scoped.IsDir() {
					readPackage(filepath.Join(scopedDir, scoped.Name()))
				}
			}
			continue
		}
		readPackage(filepath.Join(modulesDir, entry.Name()))
	}
	sortGlobalPackages(packages)
	return packages
}

func (m *yarnManager) GetGlobalPackages() ([]GlobalPackage, error) {
	status, err := m.Detect()
	if err != nil {
		return nil, err
	}
	if status.Variant == "yarn-modern" {
		return []GlobalPackage{}, nil
	}
	winner, _, _ := m.tool.managerCandidatesWithVersion("yarn")
	if winner.Path == "" {
		return []GlobalPackage{}, nil
	}
	result := m.tool.execManager(CommandSpec{Name: winner.Path, Args: []string{"global", "dir"}})
	globalDir := strings.TrimSpace(result.Stdout)
	if globalDir == "" {
		return []GlobalPackage{}, nil
	}
	return scanNodeModulesPackages(globalDir), nil
}

func (m *yarnManager) CheckGlobalPackageUpdates() ([]GlobalPackage, error) {
	return []GlobalPackage{}, nil
}

func (m *yarnManager) requireClassic(action string) (PackageManagerStatus, error) {
	status, err := m.Detect()
	if err != nil {
		return PackageManagerStatus{}, err
	}
	if status.Variant == "yarn-modern" {
		return status, fmt.Errorf("Yarn Modern is project-local only; use yarn dlx instead of %s", action)
	}
	if status.Variant == "missing" || !status.Available {
		return status, fmt.Errorf("Yarn Classic is not available")
	}
	return status, nil
}

func (m *yarnManager) runMutation(action string, args []string, names []string, onLine func(string)) (*PackageManagerOperationResult, error) {
	spec, err := m.tool.yarnCommand(args, nil)
	if err != nil {
		return nil, err
	}
	output, runErr := m.tool.streamManager(spec, onLine)
	result := newOperationResult("yarn", action)
	result.Output = output
	if runErr != nil {
		result.Failed = append(result.Failed, PackageManagerOpFailure{Name: strings.Join(names, ", "), Error: runErr.Error()})
	} else {
		result.Succeeded = append(result.Succeeded, names...)
	}
	return m.tool.finalizeOperation(m, result, runErr)
}

func (m *yarnManager) InstallGlobalPackage(name, version string, onLine func(string)) (*PackageManagerOperationResult, error) {
	lock := m.tool.managerLock("yarn")
	lock.Lock()
	defer lock.Unlock()
	if err := m.tool.requireManager("yarn"); err != nil {
		return nil, err
	}
	if _, err := m.requireClassic("global package install"); err != nil {
		return nil, err
	}
	if err := validatePackageSpec(name); err != nil {
		return nil, err
	}
	if isReservedPackageSpec(name) {
		return nil, reservedError(name)
	}
	specName := strings.TrimSpace(name)
	if strings.TrimSpace(version) != "" {
		specName += "@" + strings.TrimSpace(version)
	}
	return m.runMutation("install", []string{"global", "add", specName}, []string{name}, onLine)
}

func (m *yarnManager) UpdateGlobalPackages(names []string, all bool, onLine func(string)) (*PackageManagerOperationResult, error) {
	lock := m.tool.managerLock("yarn")
	lock.Lock()
	defer lock.Unlock()
	if err := m.tool.requireManager("yarn"); err != nil {
		return nil, err
	}
	if !all && len(names) == 0 {
		return nil, fmt.Errorf("update requires at least one package or all=true")
	}
	if _, err := m.requireClassic("global package update"); err != nil {
		return nil, err
	}
	var targets []string
	var skipped []PackageManagerSkip
	var err error
	if all && len(names) == 0 {
		targets, skipped, err = m.tool.allNonReservedPackages(m)
	} else {
		targets, skipped, err = m.tool.resolveExplicitTargets(names, false)
	}
	if err != nil {
		return nil, err
	}
	if len(targets) == 0 {
		result := newOperationResult("yarn", "update")
		result.Skipped = skipped
		result.Success = true
		return m.tool.finalizeOperation(m, result, nil)
	}
	args := []string{"global", "upgrade"}
	args = append(args, targets...)
	result, err := m.runMutation("update", args, targets, onLine)
	if result != nil {
		result.Skipped = skipped
	}
	return result, err
}

func (m *yarnManager) RebuildGlobalPackages(names []string, onLine func(string)) (*PackageManagerOperationResult, error) {
	lock := m.tool.managerLock("yarn")
	lock.Lock()
	defer lock.Unlock()
	if err := m.tool.requireManager("yarn"); err != nil {
		return nil, err
	}
	if _, err := m.requireClassic("global package repair"); err != nil {
		return nil, err
	}
	var targets []string
	var skipped []PackageManagerSkip
	var err error
	if len(names) == 0 {
		targets, skipped, err = m.tool.allNonReservedPackages(m)
	} else {
		targets, skipped, err = m.tool.resolveExplicitTargets(names, false)
	}
	if err != nil {
		return nil, err
	}
	if len(targets) == 0 {
		result := newOperationResult("yarn", "reinstall")
		result.Skipped = skipped
		result.Success = true
		return m.tool.finalizeOperation(m, result, nil)
	}

	installed, listErr := m.GetGlobalPackages()
	if listErr != nil {
		return nil, fmt.Errorf("failed to resolve installed package versions for reinstall: %w", listErr)
	}
	versions := map[string]string{}
	for _, pkg := range installed {
		versions[strings.ToLower(pkg.Name)] = pkg.Version
	}
	result := newOperationResult("yarn", "reinstall")
	result.Skipped = skipped
	var output strings.Builder
	for _, name := range targets {
		version := versions[strings.ToLower(name)]
		if version == "" {
			result.Skipped = append(result.Skipped, PackageManagerSkip{
				Name:   name,
				Code:   PackageManagerSkipUnknown,
				Detail: "installed version unknown",
			})
			continue
		}
		spec, specErr := m.tool.yarnCommand([]string{"global", "add", name + "@" + version}, nil)
		if specErr != nil {
			return nil, specErr
		}
		lineOutput, runErr := m.tool.streamManager(spec, onLine)
		output.WriteString(lineOutput)
		if runErr != nil {
			result.Failed = append(result.Failed, PackageManagerOpFailure{Name: name, Error: runErr.Error()})
			continue
		}
		result.Succeeded = append(result.Succeeded, name)
	}
	result.Output = output.String()
	return m.tool.finalizeOperation(m, result, nil)
}

func (m *yarnManager) RemoveGlobalPackages(names []string, onLine func(string)) (*PackageManagerOperationResult, error) {
	lock := m.tool.managerLock("yarn")
	lock.Lock()
	defer lock.Unlock()
	if err := m.tool.requireManager("yarn"); err != nil {
		return nil, err
	}
	if _, err := m.requireClassic("global package remove"); err != nil {
		return nil, err
	}
	targets, skipped, err := m.tool.resolveExplicitTargets(names, true)
	if err != nil {
		return nil, err
	}
	if len(targets) == 0 {
		if len(skipped) > 0 {
			return nil, reservedError(skipped[0].Name)
		}
		return nil, fmt.Errorf("no packages to remove")
	}
	result, err := m.runMutation("remove", append([]string{"global", "remove"}, targets...), targets, onLine)
	if result != nil {
		result.Skipped = skipped
	}
	return result, err
}

func (m *yarnManager) ToggleGlobalBinPath(enable bool, force bool) (bool, error) {
	if err := m.tool.requireManager("yarn"); err != nil {
		return false, err
	}
	status, err := m.Detect()
	if err != nil {
		return false, err
	}
	if status.Variant == "yarn-modern" {
		return false, fmt.Errorf("Yarn Modern does not add a global package bin to PATH")
	}
	return m.tool.toggleGlobalBinPath("yarn", status.GlobalBinDir, enable, force)
}

func (m *yarnManager) CleanCache(action string, onLine func(string)) (*PackageManagerOperationResult, error) {
	if err := m.tool.requireManager("yarn"); err != nil {
		return nil, err
	}
	modern := false
	if _, err := m.requireClassic("cache maintenance"); err != nil {
		// Yarn Modern supports cache clean/dir without global mutations.
		status, detectErr := m.Detect()
		if detectErr != nil || status.Variant != "yarn-modern" {
			return nil, err
		}
		modern = true
	}
	var args []string
	var resultAction string
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "clean":
		args = []string{"cache", "clean"}
		resultAction = "cache-clean"
	case "status":
		if modern {
			// Yarn 4 removed `yarn cache dir`; cacheFolder is the supported probe.
			args = []string{"config", "get", "cacheFolder"}
		} else {
			args = []string{"cache", "dir"}
		}
		resultAction = "cache-status"
	default:
		return nil, fmt.Errorf("Yarn does not support cache action '%s'", action)
	}
	spec, err := m.tool.yarnCommand(args, nil)
	if err != nil {
		return nil, err
	}
	output, runErr := m.tool.streamManager(spec, onLine)
	result := newOperationResult("yarn", resultAction)
	result.Output = output
	return m.tool.finalizeOperation(m, result, runErr)
}

func (m *yarnManager) Cleanup(opts PackageManagerCleanupOptions, onLine func(string)) (*PackageManagerCleanupResult, error) {
	status, err := m.Detect()
	if err != nil {
		return nil, err
	}
	if status.Variant == "yarn-modern" {
		result := NewPackageManagerCleanupResult()
		result.ManagerID = "yarn"
		result.Success = true
		result.Message = "Yarn Modern cleanup is guidance-only: use yarn dlx for one-off tools and the Corepack card/PkgmanCorepackAction(\"disable\") to remove shims."
		return result, nil
	}
	return m.tool.cleanupManager(m, status, opts, onLine)
}

func (m *yarnManager) DriftState() PackageManagerDriftInfo {
	status, err := m.Detect()
	if err == nil && status.Variant == "yarn-modern" {
		return PackageManagerDriftInfo{ManagerID: "yarn"}
	}
	if info := m.tool.driftInfo("yarn", 0); info != nil {
		return *info
	}
	return PackageManagerDriftInfo{ManagerID: "yarn"}
}
