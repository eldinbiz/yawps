package pkgman

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
)

type npmManager struct {
	tool *Tool
}

var _ Manager = (*npmManager)(nil)

func (t *Tool) npmManager() *npmManager { return &npmManager{tool: t} }

func (m *npmManager) ID() string          { return "npm" }
func (m *npmManager) DisplayName() string { return "npm" }

func (m *npmManager) Capabilities() PackageManagerCapabilities {
	return PackageManagerCapabilities{
		BundledWithNode:     true,
		GlobalPackages:      true,
		ProjectLocalOnly:    false,
		SettingsMode:        "editable",
		CacheKind:           "npm-cache",
		VersionProvisioning: "bundled",
		ManagesNode:         false,
		OutdatedCheck:       true,
		CacheClean:          true,
		CacheVerify:         true,
		CachePrune:          false,
		CacheStatus:         false,
	}
}

func (t *Tool) appDataDir() string {
	if value := strings.TrimSpace(t.lookupValue("APPDATA")); value != "" {
		return value
	}
	home, _ := t.homeDir()
	return filepath.Join(home, "AppData", "Roaming")
}

func (t *Tool) localAppDataDir() string {
	if value := strings.TrimSpace(t.lookupValue("LOCALAPPDATA")); value != "" {
		return value
	}
	home, _ := t.homeDir()
	return filepath.Join(home, "AppData", "Local")
}

func (t *Tool) npmPrefix() (prefix, source, userConfig, globalConfig string) {
	userConfig = t.npmConfigPath()
	if value := strings.TrimSpace(t.lookupValue("NPM_CONFIG_PREFIX")); value != "" {
		prefix = filepath.Clean(expandPathEnv(value))
		source = "env"
	} else if values, err := readNPMRCValues(userConfig); err == nil {
		if value := strings.TrimSpace(values["prefix"]); value != "" {
			prefix = filepath.Clean(expandPathEnv(value))
			source = "user"
		}
	}
	if prefix == "" {
		prefix = filepath.Join(t.appDataDir(), "npm")
		source = "default"
	}
	globalConfig = t.npmGlobalConfigPath(prefix)
	return prefix, source, userConfig, globalConfig
}

func (t *Tool) npmCacheDir() string {
	if value := strings.TrimSpace(t.lookupValue("NPM_CONFIG_CACHE")); value != "" {
		return filepath.Clean(expandPathEnv(value))
	}
	return filepath.Join(t.localAppDataDir(), "npm-cache")
}

func (t *Tool) npmSpec(args []string, env map[string]string) (CommandSpec, error) {
	ctx := t.nodeContext()
	if ctx.NodeExe != "" && fileExists(ctx.NPMCLI) {
		return CommandSpec{
			Name: ctx.NodeExe,
			Args: append([]string{ctx.NPMCLI}, args...),
			Env:  env,
		}, nil
	}
	npmCmd := filepath.Join(ctx.CurrentLink, "npm.cmd")
	if fileExists(npmCmd) {
		return CommandSpec{Name: npmCmd, Args: args, Env: env}, nil
	}
	return CommandSpec{}, fmt.Errorf("npm is not available; install or activate a Node.js version first")
}

func (t *Tool) npmVersion(ctx nodeContext) string {
	if strings.TrimSpace(ctx.NPMVersion) != "" {
		return strings.TrimSpace(ctx.NPMVersion)
	}
	spec, err := t.npmSpec([]string{"--version"}, nil)
	if err != nil {
		return ""
	}
	result := t.execManager(spec)
	if result.Err != nil {
		return ""
	}
	return parseManagerVersion(result.Stdout)
}

func (m *npmManager) Detect() (PackageManagerStatus, error) {
	t := m.tool
	ctx := t.nodeContext()
	status := managerStatusBase("npm", "npm", "npm")
	status.Capabilities = m.Capabilities()
	status.ConfigPaths = []string{}
	status.Notes = []string{}

	if ctx.NodeExe == "" || (!fileExists(ctx.NPMCLI) && !fileExists(filepath.Join(ctx.CurrentLink, "npm.cmd"))) {
		status.Variant = "missing"
		status.Source = "missing"
		status.Available = false
		status.Notes = append(status.Notes, "npm is bundled with Node.js; activate a Node.js version first")
		return status, nil
	}

	prefix, prefixSource, userConfig, globalConfig := t.npmPrefix()
	status.Available = true
	status.Source = "bundled"
	status.Version = t.npmVersion(ctx)
	status.ExecutablePath = ctx.NPMCLI
	if !fileExists(ctx.NPMCLI) {
		status.ExecutablePath = filepath.Join(ctx.CurrentLink, "npm.cmd")
	}
	status.Capabilities = m.Capabilities()
	status.Prefix = prefix
	status.PrefixSource = prefixSource
	status.ConfigPaths = []string{userConfig, globalConfig}
	status.GlobalBinDir = prefix
	status.CacheDir = t.npmCacheDir()
	status.IsGlobalBinInPath = t.pathContainsDir(prefix)
	state := t.loadState()
	status.GlobalBinPathState = t.globalBinPathState("npm", prefix, state)
	return status, nil
}

func (m *npmManager) GetStatus() (*PackageManagerStatus, error) {
	status, err := m.Detect()
	if err != nil {
		return nil, err
	}
	return &status, nil
}

func (m *npmManager) GetSettings() (*PackageManagerSettingsSnapshot, error) {
	return m.tool.npmSettingsSnapshot()
}

func (m *npmManager) SetSettings(updates map[string]string) (*PackageManagerSettingsSnapshot, error) {
	lock := m.tool.managerLock("npm")
	lock.Lock()
	defer lock.Unlock()
	if err := m.tool.requireManager("npm"); err != nil {
		return nil, err
	}
	return m.tool.setNPMConfig(updates)
}

func (m *npmManager) UnsetSettings(keys []string) (*PackageManagerSettingsSnapshot, error) {
	lock := m.tool.managerLock("npm")
	lock.Lock()
	defer lock.Unlock()
	if err := m.tool.requireManager("npm"); err != nil {
		return nil, err
	}
	return m.tool.unsetNPMConfig(keys)
}

type npmListOutput struct {
	Dependencies map[string]struct {
		Version string `json:"version"`
	} `json:"dependencies"`
}

func parseNPMPackageList(stdout, stderr string, err error, exitCode int) ([]GlobalPackage, error) {
	if strings.TrimSpace(stdout) == "" {
		return nil, fmt.Errorf("npm returned empty output: %s", strings.TrimSpace(stderr))
	}
	var parsed npmListOutput
	if jsonErr := json.Unmarshal([]byte(stdout), &parsed); jsonErr != nil {
		return nil, fmt.Errorf("failed to parse npm package JSON: %v (%s)", jsonErr, strings.TrimSpace(stderr))
	}
	_ = err
	_ = exitCode
	packages := make([]GlobalPackage, 0, len(parsed.Dependencies))
	for name, dependency := range parsed.Dependencies {
		packages = append(packages, newGlobalPackage(name, dependency.Version))
	}
	sortGlobalPackages(packages)
	return packages, nil
}

func (m *npmManager) GetGlobalPackages() ([]GlobalPackage, error) {
	spec, err := m.tool.npmSpec([]string{"ls", "-g", "--json", "--depth=0"}, nil)
	if err != nil {
		return nil, err
	}
	result := m.tool.execManager(spec)
	return parseNPMPackageList(result.Stdout, result.Stderr, result.Err, result.ExitCode)
}

type npmOutdatedOutput map[string]struct {
	Current string `json:"current"`
	Latest  string `json:"latest"`
	Wanted  string `json:"wanted"`
}

func parseNPMOutdated(stdout, stderr string) ([]GlobalPackage, error) {
	if strings.TrimSpace(stdout) == "" {
		return nil, fmt.Errorf("npm outdated returned empty output: %s", strings.TrimSpace(stderr))
	}
	var parsed npmOutdatedOutput
	if err := json.Unmarshal([]byte(stdout), &parsed); err != nil {
		return nil, fmt.Errorf("failed to parse npm outdated JSON: %v (%s)", err, strings.TrimSpace(stderr))
	}
	packages := make([]GlobalPackage, 0, len(parsed))
	for name, data := range parsed {
		pkg := newGlobalPackage(name, data.Current)
		pkg.Latest = data.Latest
		pkg.IsOutdated = data.Latest != "" && data.Latest != data.Current
		packages = append(packages, pkg)
	}
	sortGlobalPackages(packages)
	return packages, nil
}

func (m *npmManager) CheckGlobalPackageUpdates() ([]GlobalPackage, error) {
	if !m.Capabilities().OutdatedCheck {
		return []GlobalPackage{}, nil
	}
	spec, err := m.tool.npmSpec([]string{"outdated", "-g", "--json"}, nil)
	if err != nil {
		return nil, err
	}
	result := m.tool.execManager(spec)
	return parseNPMOutdated(result.Stdout, result.Stderr)
}

func (m *npmManager) InstallGlobalPackage(name, version string, onLine func(string)) (*PackageManagerOperationResult, error) {
	lock := m.tool.managerLock("npm")
	lock.Lock()
	defer lock.Unlock()
	if err := m.tool.requireManager("npm"); err != nil {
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
	return m.runMutation("install", []string{"install", "-g", specName}, []string{name}, onLine)
}

func (m *npmManager) UpdateGlobalPackages(names []string, all bool, onLine func(string)) (*PackageManagerOperationResult, error) {
	lock := m.tool.managerLock("npm")
	lock.Lock()
	defer lock.Unlock()
	if err := m.tool.requireManager("npm"); err != nil {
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
		result := newOperationResult("npm", "update")
		result.Skipped = skipped
		result.Success = true
		return m.tool.finalizeOperation(m, result, nil)
	}
	args := []string{"update", "-g"}
	args = append(args, targets...)
	result, err := m.runMutation("update", args, targets, onLine)
	if result != nil {
		result.Skipped = skipped
	}
	return result, err
}

func (m *npmManager) RebuildGlobalPackages(names []string, onLine func(string)) (*PackageManagerOperationResult, error) {
	lock := m.tool.managerLock("npm")
	lock.Lock()
	defer lock.Unlock()
	if err := m.tool.requireManager("npm"); err != nil {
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
		result := newOperationResult("npm", "rebuild")
		result.Skipped = skipped
		result.Success = true
		return m.tool.finalizeOperation(m, result, nil)
	}
	args := []string{"rebuild", "-g"}
	args = append(args, targets...)
	result, err := m.runMutation("rebuild", args, targets, onLine)
	if result != nil {
		result.Skipped = skipped
	}
	return result, err
}

func (m *npmManager) RemoveGlobalPackages(names []string, onLine func(string)) (*PackageManagerOperationResult, error) {
	lock := m.tool.managerLock("npm")
	lock.Lock()
	defer lock.Unlock()
	if err := m.tool.requireManager("npm"); err != nil {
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
	args := []string{"uninstall", "-g"}
	args = append(args, targets...)
	result, err := m.runMutation("remove", args, targets, onLine)
	if result != nil {
		result.Skipped = skipped
	}
	return result, err
}

func (m *npmManager) runMutation(action string, args []string, names []string, onLine func(string)) (*PackageManagerOperationResult, error) {
	spec, err := m.tool.npmSpec(args, nil)
	if err != nil {
		return nil, err
	}
	output, runErr := m.tool.streamManager(spec, onLine)
	result := newOperationResult("npm", action)
	result.Output = output
	if runErr != nil {
		result.Failed = append(result.Failed, PackageManagerOpFailure{Name: strings.Join(names, ", "), Error: runErr.Error()})
	} else {
		result.Succeeded = append(result.Succeeded, names...)
	}
	return m.tool.finalizeOperation(m, result, runErr)
}

func (m *npmManager) ToggleGlobalBinPath(enable bool, force bool) (bool, error) {
	if err := m.tool.requireManager("npm"); err != nil {
		return false, err
	}
	status, err := m.Detect()
	if err != nil {
		return false, err
	}
	return m.tool.toggleGlobalBinPath("npm", status.GlobalBinDir, enable, force)
}

func (m *npmManager) CleanCache(action string, onLine func(string)) (*PackageManagerOperationResult, error) {
	if err := m.tool.requireManager("npm"); err != nil {
		return nil, err
	}
	var args []string
	var resultAction string
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "clean":
		args = []string{"cache", "clean", "--force"}
		resultAction = "cache-clean"
	case "verify":
		args = []string{"cache", "verify"}
		resultAction = "cache-verify"
	default:
		return nil, fmt.Errorf("npm does not support cache action '%s'", action)
	}
	spec, err := m.tool.npmSpec(args, nil)
	if err != nil {
		return nil, err
	}
	output, runErr := m.tool.streamManager(spec, onLine)
	result := newOperationResult("npm", resultAction)
	result.Output = output
	return m.tool.finalizeOperation(m, result, runErr)
}

func (m *npmManager) Cleanup(opts PackageManagerCleanupOptions, onLine func(string)) (*PackageManagerCleanupResult, error) {
	status, err := m.Detect()
	if err != nil {
		return nil, err
	}
	return m.tool.cleanupManager(m, status, opts, onLine)
}

func (m *npmManager) DriftState() PackageManagerDriftInfo {
	if info := m.tool.driftInfo("npm", 0); info != nil {
		return *info
	}
	return PackageManagerDriftInfo{ManagerID: "npm"}
}
