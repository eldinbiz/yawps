package nodejs

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"yawps/pkg/platform"
	"yawps/pkg/runtime"
)

var nodeIDRegex = regexp.MustCompile(`(?i)^node-v(\d+\.\d+\.\d+(?:-[0-9a-z.-]+)?)-win-(x64|arm64|x86)$`)

func readNodeSidecar(dirPath string) (*nodeSidecar, bool) {
	raw, err := os.ReadFile(filepath.Join(dirPath, ".yawps-node.json"))
	if err != nil {
		return nil, false
	}
	var sidecar nodeSidecar
	if err := json.Unmarshal(raw, &sidecar); err != nil {
		return nil, false
	}
	return &sidecar, true
}

func parseVersionDir(id, dirPath string, isActive bool) runtime.VersionInfo {
	matches := nodeIDRegex.FindStringSubmatch(strings.TrimSuffix(id, ".zip"))
	version := strings.TrimPrefix(strings.ToLower(id), "node-v")
	arch := "x64"
	if len(matches) > 2 {
		version = strings.ToLower(matches[1])
		arch = strings.ToLower(matches[2])
	}

	relType := "current"
	if isPrereleaseVersion(version) {
		relType = "prerelease"
	}

	info := runtime.VersionInfo{
		ID:             id,
		EngineID:       "node",
		Path:           dirPath,
		Version:        version,
		Type:           relType,
		Arch:           arch,
		IsActive:       isActive,
		ExecutablePath: filepath.Join(dirPath, "node.exe"),
	}
	if sidecar, ok := readNodeSidecar(dirPath); ok {
		if !isPrereleaseVersion(version) && strings.TrimSpace(sidecar.LTS) != "" {
			info.Type = "lts"
		}
		info.Meta = map[string]string{
			"lts":      sidecar.LTS,
			"npm":      sidecar.NPM,
			"modules":  sidecar.Modules,
			"date":     sidecar.Date,
			"security": fmt.Sprintf("%t", sidecar.Security),
		}
	}
	return info
}

func (e *Engine) GetCurrent() *runtime.VersionInfo {
	_ = e.paths.EnsureEngineDirs("node")
	target, err := e.junctions.ReadTarget(e.CurrentLink())
	if err != nil || target == "" {
		return nil
	}
	if !fileExists(filepath.Join(target, "node.exe")) {
		return nil
	}
	info := parseVersionDir(filepath.Base(target), target, true)
	return &info
}

func (e *Engine) ListInstalled() []runtime.VersionInfo {
	_ = e.paths.EnsureEngineDirs("node")
	versionsDir := e.paths.EngineVersionsDir("node")
	current := e.GetCurrent()

	entries, err := os.ReadDir(versionsDir)
	if err != nil {
		return []runtime.VersionInfo{}
	}

	list := make([]runtime.VersionInfo, 0)
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		id := entry.Name()
		if !nodeIDRegex.MatchString(id) {
			continue
		}
		dirPath := filepath.Join(versionsDir, id)
		if !fileExists(filepath.Join(dirPath, "node.exe")) {
			continue
		}
		isActive := current != nil && strings.EqualFold(current.ID, id)
		list = append(list, parseVersionDir(id, dirPath, isActive))
	}

	sort.Slice(list, func(i, j int) bool {
		if cmp := CompareNodeVersions(list[i].Version, list[j].Version); cmp != 0 {
			return cmp > 0
		}
		return nodeArchOrderRank(list[i].Arch) > nodeArchOrderRank(list[j].Arch)
	})
	return list
}

func resolveInstalledMatch(installed []runtime.VersionInfo, query string) *runtime.VersionInfo {
	trimmed := strings.TrimSpace(query)
	if trimmed == "" {
		if len(installed) > 0 {
			v := installed[0]
			return &v
		}
		return nil
	}
	cleanQuery := strings.ToLower(strings.TrimPrefix(trimmed, "v"))

	for _, v := range installed {
		if strings.EqualFold(v.ID, trimmed) {
			copyV := v
			return &copyV
		}
	}
	for _, v := range installed {
		if strings.EqualFold(v.Version, cleanQuery) {
			copyV := v
			return &copyV
		}
	}
	for _, v := range installed {
		if codename := strings.TrimSpace(v.Meta["lts"]); codename != "" && strings.EqualFold(codename, trimmed) {
			copyV := v
			return &copyV
		}
	}
	for _, v := range installed {
		prefix := cleanQuery + "."
		if strings.HasPrefix(strings.ToLower(v.Version), prefix) {
			copyV := v
			return &copyV
		}
	}
	for _, v := range installed {
		if strings.HasPrefix(strings.ToLower(v.Version), cleanQuery) {
			copyV := v
			return &copyV
		}
	}
	return nil
}

func (e *Engine) ensureEnvWired() error {
	// AddDirectoryToUserPath deduplicates case-insensitively, preserves
	// REG_EXPAND_SZ, and prepends the root PATH entry so Node wins precedence.
	return e.env.AddDirectoryToUserPath(e.PathEntry())
}

func (e *Engine) ensureJunctionFromConfig() error {
	if e.GetCurrent() != nil {
		return nil
	}
	installed := e.ListInstalled()
	if len(installed) == 0 {
		return nil
	}
	cfg, _ := platform.LoadConfig(e.paths)
	target := resolveInstalledMatch(installed, cfg.EngineSettings("node").LastActiveID)
	if target == nil {
		v := installed[0]
		target = &v
	}
	return e.junctions.Create(e.CurrentLink(), target.Path)
}

func (e *Engine) Switch(query string) (*runtime.VersionInfo, error) {
	if err := e.paths.EnsureEngineDirs("node"); err != nil {
		return nil, err
	}
	installed := e.ListInstalled()
	if len(installed) == 0 {
		return nil, fmt.Errorf("no Node.js versions installed yet. Install one using: yawps node install <version>")
	}

	target := resolveInstalledMatch(installed, query)
	if target == nil {
		return nil, fmt.Errorf("Node.js version '%s' is not installed", query)
	}

	if err := e.junctions.Create(e.CurrentLink(), target.Path); err != nil {
		return nil, err
	}

	cfg, _ := platform.LoadConfig(e.paths)
	nodeCfg := cfg.EngineSettings("node")
	nodeCfg.Enabled = true
	nodeCfg.LastActiveID = target.ID
	if err := platform.SaveConfig(e.paths, cfg); err != nil {
		return nil, err
	}
	if err := e.ensureEnvWired(); err != nil {
		return nil, err
	}

	target.IsActive = true
	return target, nil
}

func (e *Engine) Enable() error {
	if err := e.paths.EnsureEngineDirs("node"); err != nil {
		return err
	}
	cfg, _ := platform.LoadConfig(e.paths)
	nodeCfg := cfg.EngineSettings("node")
	nodeCfg.Enabled = true

	if e.GetCurrent() == nil {
		installed := e.ListInstalled()
		if len(installed) > 0 {
			target := resolveInstalledMatch(installed, nodeCfg.LastActiveID)
			if target == nil {
				v := installed[0]
				target = &v
			}
			if err := e.junctions.Create(e.CurrentLink(), target.Path); err != nil {
				return err
			}
			nodeCfg.LastActiveID = target.ID
		}
	}

	if err := platform.SaveConfig(e.paths, cfg); err != nil {
		return err
	}
	return e.ensureEnvWired()
}

func (e *Engine) Disable() error {
	cfg, _ := platform.LoadConfig(e.paths)
	nodeCfg := cfg.EngineSettings("node")
	if current := e.GetCurrent(); current != nil {
		nodeCfg.LastActiveID = current.ID
	}
	nodeCfg.Enabled = false
	if err := platform.SaveConfig(e.paths, cfg); err != nil {
		return err
	}
	if err := e.junctions.Remove(e.CurrentLink()); err != nil {
		return err
	}
	return e.env.RemoveDirectoryFromUserPath(e.PathEntry())
}

func (e *Engine) FixPath() error {
	if err := e.ensureJunctionFromConfig(); err != nil {
		return err
	}
	return e.ensureEnvWired()
}

func (e *Engine) RemovePath() error {
	var firstErr error
	if err := e.env.RemoveDirectoryFromUserPath(e.PathEntry()); err != nil {
		firstErr = err
	}
	if err := e.junctions.Remove(e.CurrentLink()); err != nil && firstErr == nil {
		firstErr = err
	}
	return firstErr
}

func (e *Engine) readNodeEnvVar(name string) (string, bool) {
	if value, exists, err := e.env.GetUserEnvVar(name); err == nil && exists && strings.TrimSpace(value) != "" {
		return value, true
	}
	if e.lookupEnv != nil {
		return e.lookupEnv(name)
	}
	return "", false
}

func (e *Engine) GetPathStatus() runtime.PathStatus {
	currentLink := e.CurrentLink()
	pathEntry := e.PathEntry()
	locations := e.env.ScanExecutableLocations("node.exe")
	isPrimary := len(locations) > 0 && platform.IsPathManagedByDir(locations[0], pathEntry)

	envVars := make([]runtime.EnvVarEntry, 0, 2)
	for _, name := range []string{"NODE_OPTIONS", "NPM_CONFIG_PREFIX"} {
		if value, ok := e.readNodeEnvVar(name); ok {
			envVars = append(envVars, runtime.EnvVarEntry{
				Name:         name,
				Value:        value,
				IsConfigured: true,
			})
		}
	}

	return runtime.NormalizePathStatus(runtime.PathStatus{
		CurrentLink:     currentLink,
		PathEntry:       pathEntry,
		IsInUserPath:    e.env.IsDirectoryInUserPath(pathEntry),
		ActiveLocations: locations,
		IsPrimary:       isPrimary,
		EnvVars:         envVars,
	})
}
