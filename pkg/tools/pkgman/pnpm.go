package pkgman

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type pnpmManager struct {
	tool *Tool
}

var _ Manager = (*pnpmManager)(nil)

func (t *Tool) pnpmManager() *pnpmManager { return &pnpmManager{tool: t} }

func (m *pnpmManager) ID() string          { return "pnpm" }
func (m *pnpmManager) DisplayName() string { return "pnpm" }

func (m *pnpmManager) Capabilities() PackageManagerCapabilities {
	return PackageManagerCapabilities{
		BundledWithNode:     false,
		GlobalPackages:      true,
		ProjectLocalOnly:    false,
		SettingsMode:        "shared",
		CacheKind:           "pnpm-store",
		VersionProvisioning: "external",
		ManagesNode:         true,
		OutdatedCheck:       true,
		CacheClean:          false,
		CacheVerify:         false,
		CachePrune:          true,
		CacheStatus:         true,
	}
}

func (t *Tool) pnpmHome() string {
	if value := strings.TrimSpace(t.lookupValue("PNPM_HOME")); value != "" {
		return filepath.Clean(value)
	}
	return filepath.Join(t.localAppDataDir(), "pnpm")
}

func (t *Tool) pnpmConfigPath() string {
	return filepath.Join(t.pnpmHome(), "config", "rc")
}

func pnpmEnvValue(env map[string]string, key string) (string, bool) {
	for name, value := range env {
		if strings.EqualFold(name, key) {
			return value, true
		}
	}
	return "", false
}

func pnpmSetEnv(env map[string]string, key, value string) {
	for name := range env {
		if strings.EqualFold(name, key) {
			env[name] = value
			return
		}
	}
	env[key] = value
}

func cloneStringMap(source map[string]string) map[string]string {
	if len(source) == 0 {
		return map[string]string{}
	}
	clone := make(map[string]string, len(source))
	for key, value := range source {
		clone[key] = value
	}
	return clone
}

// pnpmGlobalBin resolves the pnpm global bin for child processes. It prefers
// `pnpm bin -g` when available and falls back to <PNPM_HOME>\bin.
func (t *Tool) pnpmGlobalBin(exe, home string, env map[string]string) string {
	fallback := filepath.Join(home, "bin")
	probeEnv := cloneStringMap(env)
	if provided, ok := pnpmEnvValue(probeEnv, "PNPM_HOME"); !ok || strings.TrimSpace(provided) == "" {
		pnpmSetEnv(probeEnv, "PNPM_HOME", home)
	}
	result := t.execManager(CommandSpec{Name: exe, Args: []string{"bin", "-g"}, Env: probeEnv})
	if result.Err == nil {
		if value := strings.TrimSpace(result.Stdout); value != "" {
			return filepath.Clean(value)
		}
	}
	return fallback
}

func (t *Tool) pnpmCommand(args []string, env map[string]string) (CommandSpec, error) {
	candidates := t.managerCandidates("pnpm")
	if len(candidates) == 0 {
		return CommandSpec{}, fmt.Errorf("pnpm is not installed; install it through Corepack or PATH")
	}
	exe := candidates[0].Path
	home := t.pnpmHome()
	if provided, ok := pnpmEnvValue(env, "PNPM_HOME"); ok && strings.TrimSpace(provided) != "" {
		home = filepath.Clean(provided)
	}
	globalBin := t.pnpmGlobalBin(exe, home, env)

	childEnv := cloneStringMap(env)
	if provided, ok := pnpmEnvValue(childEnv, "PNPM_HOME"); !ok || strings.TrimSpace(provided) == "" {
		pnpmSetEnv(childEnv, "PNPM_HOME", home)
	}

	callerPath, hasCallerPath := pnpmEnvValue(childEnv, "PATH")
	processPath := t.lookupValue("PATH")
	pathParts := []string{globalBin}
	if hasCallerPath && strings.TrimSpace(callerPath) != "" {
		pathParts = append(pathParts, callerPath)
	}
	if strings.TrimSpace(processPath) != "" && !strings.EqualFold(strings.TrimSpace(processPath), strings.TrimSpace(callerPath)) {
		pathParts = append(pathParts, processPath)
	}
	pnpmSetEnv(childEnv, "PATH", strings.Join(pathParts, string(os.PathListSeparator)))

	return CommandSpec{Name: exe, Args: args, Env: childEnv}, nil
}

func (m *pnpmManager) Detect() (PackageManagerStatus, error) {
	t := m.tool
	status := managerStatusBase("pnpm", "pnpm", "pnpm")
	status.Capabilities = m.Capabilities()
	status.Notes = []string{}
	status.ConfigPaths = []string{}

	winner, shadowed, version := t.managerCandidatesWithVersion("pnpm")
	if winner.Path == "" {
		status.Variant = "missing"
		status.Source = "missing"
		status.Available = false
		status.Notes = append(status.Notes, "pnpm is not installed; install it through Corepack or add it to PATH")
		status.Home = t.pnpmHome()
		fallbackBin := filepath.Join(status.Home, "bin")
		if dirExists(fallbackBin) {
			status.GlobalBinDir = fallbackBin
		}
		status.ConfigPaths = []string{t.npmConfigPath(), t.pnpmConfigPath()}
		status.GlobalBinPathState = GlobalBinPathAbsent
		return status, nil
	}

	status.Version = version
	status.ExecutablePath = winner.Path
	status.ShadowedPaths = shadowed
	status.ConflictMessage = conflictMessageFor("pnpm", winner, shadowed)
	status.Source = winner.Source
	status.Available = winner.InPath
	status.Home = t.pnpmHome()
	status.ConfigPaths = []string{t.npmConfigPath(), t.pnpmConfigPath()}

	if winner.Source == "corepack" {
		status.Capabilities.VersionProvisioning = "corepack"
	}
	if winner.Source == "corepack-disabled" {
		status.Capabilities.VersionProvisioning = "corepack"
		status.Notes = append(status.Notes, "Corepack shims are not enabled; run: yawps corepack enable")
	}

	if strings.TrimSpace(version) == "" {
		status.Available = false
		if winner.Source == "corepack" || winner.Source == "corepack-disabled" {
			status.Capabilities.VersionProvisioning = "corepack"
			status.Notes = append(status.Notes, "pnpm version could not be resolved offline; re-provision with: yawps corepack set-version pnpm@<version>")
		}
	}

	if result := t.execManager(CommandSpec{Name: winner.Path, Args: []string{"bin", "-g"}}); result.Err == nil && strings.TrimSpace(result.Stdout) != "" {
		status.GlobalBinDir = filepath.Clean(strings.TrimSpace(result.Stdout))
	} else {
		fallbackBin := filepath.Join(status.Home, "bin")
		if dirExists(fallbackBin) {
			status.GlobalBinDir = fallbackBin
		}
	}
	if result := t.execManager(CommandSpec{Name: winner.Path, Args: []string{"store", "path"}}); result.Err == nil {
		if value := strings.TrimSpace(result.Stdout); value != "" {
			status.CacheDir = value
		}
	}

	status.IsGlobalBinInPath = t.pathContainsDir(status.GlobalBinDir)
	state := t.loadState()
	status.GlobalBinPathState = t.globalBinPathState("pnpm", status.GlobalBinDir, state)
	status.Notes = append(status.Notes, "pnpm runtime can install or switch Node outside YAWPS; YAWPS Node switching remains authoritative.")
	status.Notes = append(status.Notes, "Blocked build scripts can be approved with: pnpm approve-builds -g")
	return status, nil
}

func (m *pnpmManager) GetStatus() (*PackageManagerStatus, error) {
	status, err := m.Detect()
	if err != nil {
		return nil, err
	}
	return &status, nil
}

func (m *pnpmManager) GetSettings() (*PackageManagerSettingsSnapshot, error) {
	t := m.tool
	snapshot := NewPackageManagerSettingsSnapshot()
	snapshot.ManagerID = "pnpm"
	snapshot.Variant = "pnpm"
	snapshot.SettingsMode = "shared"
	snapshot.ConfigPaths = []string{t.npmConfigPath()}

	userValues, err := readNPMRCValues(t.npmConfigPath())
	if err != nil {
		return nil, err
	}
	envEntries := t.npmEnvEntries()
	for _, key := range pnpmCuratedKeys {
		value, ok := userValues[key]
		if !ok {
			continue
		}
		entry := configEntry(key, value, "user", true, false)
		for _, override := range envEntries {
			if strings.EqualFold(override.Key, key) {
				entry.HasOverride = true
				entry.OverrideScope = override.Scope
				entry.OverrideValue = override.Value
				break
			}
		}
		snapshot.Curated = append(snapshot.Curated, entry)
	}
	for _, key := range sortedKeys(userValues) {
		curated := isCuratedKey(pnpmCuratedKeys, key)
		snapshot.Entries = append(snapshot.Entries, configEntry(key, userValues[key], "user", curated, !curated))
	}
	configEntries, configPaths, notes := t.readPNPMConfigEntries()
	for i := range snapshot.Curated {
		if snapshot.Curated[i].HasOverride {
			continue
		}
		for _, entry := range configEntries {
			if strings.EqualFold(entry.Key, snapshot.Curated[i].Key) {
				snapshot.Curated[i].HasOverride = true
				snapshot.Curated[i].OverrideScope = "manager"
				snapshot.Curated[i].OverrideValue = entry.Value
				break
			}
		}
	}
	snapshot.Entries = append(snapshot.Entries, configEntries...)
	snapshot.ConfigPaths = append(snapshot.ConfigPaths, configPaths...)
	snapshot.Notes = append(snapshot.Notes, notes...)
	snapshot.Entries = append(snapshot.Entries, envEntries...)
	snapshot.HasSecrets = snapshotHasSecrets(snapshot.Entries)
	return snapshot, nil
}

func (m *pnpmManager) SetSettings(updates map[string]string) (*PackageManagerSettingsSnapshot, error) {
	lock := m.tool.managerLock("pnpm")
	lock.Lock()
	defer lock.Unlock()
	if err := m.tool.requireManager("pnpm"); err != nil {
		return nil, err
	}
	for key, value := range updates {
		if !isCuratedKey(pnpmCuratedKeys, key) {
			return nil, fmt.Errorf("setting '%s' is not editable for pnpm", key)
		}
		if isSecretConfigKey(key) && isMaskedPlaceholder(value) {
			return nil, fmt.Errorf("masked placeholder cannot be written to secret key '%s'", key)
		}
	}
	if err := setNPMRCValues(m.tool.npmConfigPath(), updates); err != nil {
		return nil, err
	}
	return m.GetSettings()
}

func (m *pnpmManager) UnsetSettings(keys []string) (*PackageManagerSettingsSnapshot, error) {
	lock := m.tool.managerLock("pnpm")
	lock.Lock()
	defer lock.Unlock()
	if err := m.tool.requireManager("pnpm"); err != nil {
		return nil, err
	}
	if err := unsetNPMRCValues(m.tool.npmConfigPath(), keys); err != nil {
		return nil, err
	}
	return m.GetSettings()
}

type pnpmDependencyList struct {
	Dependencies map[string]struct {
		Version string `json:"version"`
	} `json:"dependencies"`
}

func parsePNPMPackageList(stdout, stderr string) ([]GlobalPackage, error) {
	if strings.TrimSpace(stdout) == "" {
		return nil, fmt.Errorf("pnpm returned empty output: %s", strings.TrimSpace(stderr))
	}
	trimmed := strings.TrimSpace(stdout)
	dependencies := map[string]string{}
	if strings.HasPrefix(trimmed, "[") {
		var blocks []pnpmDependencyList
		if err := json.Unmarshal([]byte(trimmed), &blocks); err != nil {
			return nil, fmt.Errorf("failed to parse pnpm package JSON: %v (%s)", err, strings.TrimSpace(stderr))
		}
		for _, block := range blocks {
			for name, dep := range block.Dependencies {
				dependencies[name] = dep.Version
			}
		}
	} else {
		var block pnpmDependencyList
		if err := json.Unmarshal([]byte(trimmed), &block); err != nil {
			return nil, fmt.Errorf("failed to parse pnpm package JSON: %v (%s)", err, strings.TrimSpace(stderr))
		}
		for name, dep := range block.Dependencies {
			dependencies[name] = dep.Version
		}
	}
	packages := make([]GlobalPackage, 0, len(dependencies))
	for name, version := range dependencies {
		packages = append(packages, newGlobalPackage(name, version))
	}
	sortGlobalPackages(packages)
	return packages, nil
}

func (m *pnpmManager) GetGlobalPackages() ([]GlobalPackage, error) {
	spec, err := m.tool.pnpmCommand([]string{"list", "-g", "--json"}, nil)
	if err != nil {
		return nil, err
	}
	result := m.tool.execManager(spec)
	return parsePNPMPackageList(result.Stdout, result.Stderr)
}

type pnpmOutdatedEntry struct {
	Current string `json:"current"`
	Latest  string `json:"latest"`
	Wanted  string `json:"wanted"`
}

func parsePNPMOutdated(stdout, stderr string) ([]GlobalPackage, error) {
	if strings.TrimSpace(stdout) == "" {
		return nil, fmt.Errorf("pnpm outdated returned empty output: %s", strings.TrimSpace(stderr))
	}
	trimmed := strings.TrimSpace(stdout)
	packages := make([]GlobalPackage, 0)
	if strings.HasPrefix(trimmed, "[") {
		var entries []struct {
			Name string `json:"name"`
			pnpmOutdatedEntry
		}
		if err := json.Unmarshal([]byte(trimmed), &entries); err != nil {
			return nil, fmt.Errorf("failed to parse pnpm outdated JSON: %v (%s)", err, strings.TrimSpace(stderr))
		}
		for _, entry := range entries {
			pkg := newGlobalPackage(entry.Name, entry.Current)
			pkg.Latest = entry.Latest
			pkg.IsOutdated = entry.Latest != "" && entry.Latest != entry.Current
			packages = append(packages, pkg)
		}
	} else {
		var entries map[string]pnpmOutdatedEntry
		if err := json.Unmarshal([]byte(trimmed), &entries); err != nil {
			return nil, fmt.Errorf("failed to parse pnpm outdated JSON: %v (%s)", err, strings.TrimSpace(stderr))
		}
		for name, entry := range entries {
			pkg := newGlobalPackage(name, entry.Current)
			pkg.Latest = entry.Latest
			pkg.IsOutdated = entry.Latest != "" && entry.Latest != entry.Current
			packages = append(packages, pkg)
		}
	}
	sortGlobalPackages(packages)
	return packages, nil
}

func (m *pnpmManager) CheckGlobalPackageUpdates() ([]GlobalPackage, error) {
	spec, err := m.tool.pnpmCommand([]string{"outdated", "-g", "--json"}, nil)
	if err != nil {
		return nil, err
	}
	result := m.tool.execManager(spec)
	return parsePNPMOutdated(result.Stdout, result.Stderr)
}

func (m *pnpmManager) runMutation(action string, args []string, names []string, onLine func(string)) (*PackageManagerOperationResult, error) {
	spec, err := m.tool.pnpmCommand(args, nil)
	if err != nil {
		return nil, err
	}
	output, runErr := m.tool.streamManager(spec, onLine)
	result := newOperationResult("pnpm", action)
	result.Output = output
	if runErr != nil {
		result.Failed = append(result.Failed, PackageManagerOpFailure{Name: strings.Join(names, ", "), Error: runErr.Error()})
	} else {
		result.Succeeded = append(result.Succeeded, names...)
	}
	return m.tool.finalizeOperation(m, result, runErr)
}

func (m *pnpmManager) InstallGlobalPackage(name, version string, onLine func(string)) (*PackageManagerOperationResult, error) {
	lock := m.tool.managerLock("pnpm")
	lock.Lock()
	defer lock.Unlock()
	if err := m.tool.requireManager("pnpm"); err != nil {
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
	return m.runMutation("install", []string{"add", "-g", specName}, []string{name}, onLine)
}

func (m *pnpmManager) UpdateGlobalPackages(names []string, all bool, onLine func(string)) (*PackageManagerOperationResult, error) {
	lock := m.tool.managerLock("pnpm")
	lock.Lock()
	defer lock.Unlock()
	if err := m.tool.requireManager("pnpm"); err != nil {
		return nil, err
	}
	if !all && len(names) == 0 {
		return nil, fmt.Errorf("update requires at least one package or all=true")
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
		result := newOperationResult("pnpm", "update")
		result.Skipped = skipped
		result.Success = true
		return m.tool.finalizeOperation(m, result, nil)
	}
	result, err := m.runMutation("update", append([]string{"update", "-g"}, targets...), targets, onLine)
	if result != nil {
		result.Skipped = skipped
	}
	return result, err
}

func (m *pnpmManager) RebuildGlobalPackages(names []string, onLine func(string)) (*PackageManagerOperationResult, error) {
	lock := m.tool.managerLock("pnpm")
	lock.Lock()
	defer lock.Unlock()
	if err := m.tool.requireManager("pnpm"); err != nil {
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
		result := newOperationResult("pnpm", "reinstall")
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

	result := newOperationResult("pnpm", "reinstall")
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
		spec, specErr := m.tool.pnpmCommand([]string{"add", "-g", name + "@" + version}, nil)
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

func (m *pnpmManager) RemoveGlobalPackages(names []string, onLine func(string)) (*PackageManagerOperationResult, error) {
	lock := m.tool.managerLock("pnpm")
	lock.Lock()
	defer lock.Unlock()
	if err := m.tool.requireManager("pnpm"); err != nil {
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
	result, err := m.runMutation("remove", append([]string{"remove", "-g"}, targets...), targets, onLine)
	if result != nil {
		result.Skipped = skipped
	}
	return result, err
}

func (m *pnpmManager) ToggleGlobalBinPath(enable bool, force bool) (bool, error) {
	if err := m.tool.requireManager("pnpm"); err != nil {
		return false, err
	}
	status, err := m.Detect()
	if err != nil {
		return false, err
	}
	return m.tool.toggleGlobalBinPath("pnpm", status.GlobalBinDir, enable, force)
}

func (m *pnpmManager) CleanCache(action string, onLine func(string)) (*PackageManagerOperationResult, error) {
	if err := m.tool.requireManager("pnpm"); err != nil {
		return nil, err
	}
	var args []string
	var resultAction string
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "prune":
		args = []string{"store", "prune"}
		resultAction = "cache-prune"
	case "status":
		args = []string{"store", "status"}
		resultAction = "cache-status"
	default:
		return nil, fmt.Errorf("pnpm does not support cache action '%s'", action)
	}
	spec, err := m.tool.pnpmCommand(args, nil)
	if err != nil {
		return nil, err
	}
	output, runErr := m.tool.streamManager(spec, onLine)
	result := newOperationResult("pnpm", resultAction)
	result.Output = output
	return m.tool.finalizeOperation(m, result, runErr)
}

func (m *pnpmManager) Cleanup(opts PackageManagerCleanupOptions, onLine func(string)) (*PackageManagerCleanupResult, error) {
	status, err := m.Detect()
	if err != nil {
		return nil, err
	}
	return m.tool.cleanupManager(m, status, opts, onLine)
}

func (m *pnpmManager) DriftState() PackageManagerDriftInfo {
	if info := m.tool.driftInfo("pnpm", 0); info != nil {
		return *info
	}
	return PackageManagerDriftInfo{ManagerID: "pnpm"}
}
