package dart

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

var dartIDRegex = regexp.MustCompile(`(?i)^dart-(\d+\.\d+\.\d+(?:-[0-9a-z.-]+)?)-(x64|arm64|ia32)$`)

func readDartSidecar(dirPath string) (*dartSidecar, bool) {
	raw, err := os.ReadFile(filepath.Join(dirPath, ".yawps-dart.json"))
	if err != nil {
		return nil, false
	}
	var sidecar dartSidecar
	if err := json.Unmarshal(raw, &sidecar); err != nil {
		return nil, false
	}
	return &sidecar, true
}

func parseVersionDir(id, dirPath string, isActive bool) runtime.VersionInfo {
	matches := dartIDRegex.FindStringSubmatch(strings.TrimSuffix(id, ".zip"))
	version := strings.TrimPrefix(strings.ToLower(id), "dart-")
	arch := "x64"
	if len(matches) == 3 {
		version = strings.ToLower(matches[1])
		arch = strings.ToLower(matches[2])
	}

	channel := "stable"
	switch {
	case strings.Contains(version, ".dev") || strings.Contains(version, "-dev"):
		channel = "dev"
	case strings.Contains(version, ".beta") || strings.Contains(version, "-beta"):
		channel = "beta"
	}

	if sidecar, ok := readDartSidecar(dirPath); ok {
		if strings.TrimSpace(sidecar.Channel) != "" {
			channel = strings.ToLower(strings.TrimSpace(sidecar.Channel))
		}
		if normArch, okArch := NormalizeDartArch(sidecar.Arch); okArch {
			arch = normArch
		}
	}

	return runtime.VersionInfo{
		ID:             id,
		EngineID:       "dart",
		Path:           dirPath,
		Version:        version,
		Type:           channel,
		Arch:           arch,
		IsActive:       isActive,
		ExecutablePath: filepath.Join(dirPath, "bin", "dart.exe"),
		Meta: map[string]string{
			"channel": channel,
			"arch":    arch,
		},
	}
}

func (e *Engine) GetCurrent() *runtime.VersionInfo {
	_ = e.paths.EnsureEngineDirs("dart")
	target, err := e.junctions.ReadTarget(e.CurrentLink())
	if err != nil || target == "" {
		return nil
	}
	if !fileExists(filepath.Join(target, "bin", "dart.exe")) {
		return nil
	}
	info := parseVersionDir(filepath.Base(target), target, true)
	return &info
}

func (e *Engine) ListInstalled() []runtime.VersionInfo {
	_ = e.paths.EnsureEngineDirs("dart")
	versionsDir := e.paths.EngineVersionsDir("dart")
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
		if !dartIDRegex.MatchString(id) {
			continue
		}
		dirPath := filepath.Join(versionsDir, id)
		if !fileExists(filepath.Join(dirPath, "bin", "dart.exe")) {
			continue
		}
		isActive := current != nil && strings.EqualFold(current.ID, id)
		list = append(list, parseVersionDir(id, dirPath, isActive))
	}

	sort.Slice(list, func(i, j int) bool {
		if cmp := CompareDartVersions(list[i].Version, list[j].Version); cmp != 0 {
			return cmp > 0
		}
		return dartArchOrderRank(list[i].Arch) > dartArchOrderRank(list[j].Arch)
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
	target := resolveInstalledMatch(installed, cfg.EngineSettings("dart").LastActiveID)
	if target == nil {
		v := installed[0]
		target = &v
	}
	return e.junctions.Create(e.CurrentLink(), target.Path)
}

func (e *Engine) Switch(query string) (*runtime.VersionInfo, error) {
	if err := e.paths.EnsureEngineDirs("dart"); err != nil {
		return nil, err
	}
	installed := e.ListInstalled()
	if len(installed) == 0 {
		return nil, fmt.Errorf("no Dart versions installed yet. Install one using: yawps dart install <version>")
	}

	target := resolveInstalledMatch(installed, query)
	if target == nil {
		return nil, fmt.Errorf("Dart version '%s' is not installed", query)
	}

	if err := e.junctions.Create(e.CurrentLink(), target.Path); err != nil {
		return nil, err
	}

	cfg, _ := platform.LoadConfig(e.paths)
	dartCfg := cfg.EngineSettings("dart")
	dartCfg.Enabled = true
	dartCfg.LastActiveID = target.ID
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
	if err := e.paths.EnsureEngineDirs("dart"); err != nil {
		return err
	}
	cfg, _ := platform.LoadConfig(e.paths)
	dartCfg := cfg.EngineSettings("dart")
	dartCfg.Enabled = true

	if e.GetCurrent() == nil {
		installed := e.ListInstalled()
		if len(installed) > 0 {
			target := resolveInstalledMatch(installed, dartCfg.LastActiveID)
			if target == nil {
				v := installed[0]
				target = &v
			}
			if err := e.junctions.Create(e.CurrentLink(), target.Path); err != nil {
				return err
			}
			dartCfg.LastActiveID = target.ID
		}
	}

	if err := platform.SaveConfig(e.paths, cfg); err != nil {
		return err
	}
	return e.ensureEnvWired()
}

func (e *Engine) Disable() error {
	cfg, _ := platform.LoadConfig(e.paths)
	dartCfg := cfg.EngineSettings("dart")
	if current := e.GetCurrent(); current != nil {
		dartCfg.LastActiveID = current.ID
	}
	dartCfg.Enabled = false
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

func (e *Engine) readEnvReadOnly(name string) (string, bool) {
	if value, exists, err := e.env.GetUserEnvVar(name); err == nil && exists && strings.TrimSpace(value) != "" {
		return value, true
	}
	if value, exists, err := e.env.GetSystemEnvVar(name); err == nil && exists && strings.TrimSpace(value) != "" {
		return value, true
	}
	if e.lookupEnv != nil {
		if value, ok := e.lookupEnv(name); ok && strings.TrimSpace(value) != "" {
			return value, true
		}
	}
	return "", false
}

func (e *Engine) resolvePubCacheReadOnly() (string, bool) {
	if value, ok := e.readEnvReadOnly("PUB_CACHE"); ok {
		return value, true
	}
	if e.lookupEnv != nil {
		if localAppData, ok := e.lookupEnv("LOCALAPPDATA"); ok && strings.TrimSpace(localAppData) != "" {
			return filepath.Join(strings.TrimSpace(localAppData), "Pub", "Cache"), false
		}
	}
	if home, err := os.UserHomeDir(); err == nil && strings.TrimSpace(home) != "" {
		return filepath.Join(home, "AppData", "Local", "Pub", "Cache"), false
	}
	return filepath.Join("%LOCALAPPDATA%", "Pub", "Cache"), false
}

func (e *Engine) GetPathStatus() runtime.PathStatus {
	currentLink := e.CurrentLink()
	pathEntry := e.PathEntry()
	locations := e.env.ScanExecutableLocations("dart.exe", "dart.bat")
	isPrimary := len(locations) > 0 && platform.IsPathManagedByDir(locations[0], pathEntry)

	pubCacheVal, pubCacheConfigured := e.resolvePubCacheReadOnly()
	envVars := []runtime.EnvVarEntry{
		{
			Name:         "PUB_CACHE",
			Value:        pubCacheVal,
			IsConfigured: pubCacheConfigured,
		},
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
