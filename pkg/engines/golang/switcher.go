package golang

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"yawps/pkg/platform"
	"yawps/pkg/runtime"
)

var versionDirRegex = regexp.MustCompile(`(?i)^go-([0-9]+(?:\.[0-9]+){1,2}(?:(?:rc|beta|alpha)[0-9]+)?)(?:-(amd64|386|arm64))?$`)

func parseVersionDir(id, dirPath string, isActive bool) runtime.VersionInfo {
	matches := versionDirRegex.FindStringSubmatch(id)
	ver := id
	arch := "amd64"

	if len(matches) > 1 && matches[1] != "" {
		ver = strings.ToLower(matches[1])
	}
	if len(matches) > 2 && matches[2] != "" {
		arch = strings.ToLower(matches[2])
	}

	relType := "stable"
	if preRelMarker.MatchString(ver) {
		relType = "unstable"
	}

	return runtime.VersionInfo{
		ID:             id,
		EngineID:       "go",
		Path:           dirPath,
		Version:        ver,
		Type:           relType,
		Arch:           arch,
		IsActive:       isActive,
		ExecutablePath: filepath.Join(dirPath, "bin", "go.exe"),
		ConfigPath:     "",
	}
}

func (e *Engine) GetCurrent() *runtime.VersionInfo {
	_ = e.paths.EnsureEngineDirs("go")
	target, err := e.junctions.ReadTarget(e.CurrentLink())
	if err != nil || target == "" {
		return nil
	}
	if _, err := os.Stat(filepath.Join(target, "bin", "go.exe")); err != nil {
		return nil
	}
	info := parseVersionDir(filepath.Base(target), target, true)
	return &info
}

func (e *Engine) ListInstalled() []runtime.VersionInfo {
	_ = e.paths.EnsureEngineDirs("go")
	vDir := e.paths.EngineVersionsDir("go")
	cur := e.GetCurrent()

	entries, err := os.ReadDir(vDir)
	if err != nil {
		return []runtime.VersionInfo{}
	}

	list := make([]runtime.VersionInfo, 0)
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		dirPath := filepath.Join(vDir, entry.Name())
		if _, err := os.Stat(filepath.Join(dirPath, "bin", "go.exe")); os.IsNotExist(err) {
			continue
		}
		isActive := cur != nil && strings.EqualFold(cur.ID, entry.Name())
		list = append(list, parseVersionDir(entry.Name(), dirPath, isActive))
	}

	sort.Slice(list, func(i, j int) bool {
		cmp := CompareGoVersions(list[i].Version, list[j].Version)
		if cmp != 0 {
			return cmp > 0
		}
		return archOrderRank(list[i].Arch) > archOrderRank(list[j].Arch)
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
	cleanQuery := cleanGoQuery(trimmed)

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
		if strings.HasPrefix(strings.ToLower(v.Version), cleanQuery+".") {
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
	if !e.env.IsDirectoryInUserPath(e.PathEntry()) {
		if err := e.env.AddDirectoryToUserPath(e.PathEntry()); err != nil {
			return err
		}
	}
	return e.env.SetUserEnvVar("GOROOT", filepath.Clean(e.CurrentLink()))
}

// cleanupManagedEnvVars deletes HKCU\Environment\GOROOT only when it points to YAWPS's Go current junction.
func (e *Engine) cleanupManagedEnvVars() error {
	val, exists, err := e.env.GetUserEnvVar("GOROOT")
	if err != nil {
		return err
	}
	if !exists {
		return nil
	}
	if strings.EqualFold(filepath.Clean(strings.TrimSpace(val)), filepath.Clean(e.CurrentLink())) {
		return e.env.DeleteUserEnvVar("GOROOT")
	}
	return nil
}

func (e *Engine) Switch(query string) (*runtime.VersionInfo, error) {
	if err := e.paths.EnsureEngineDirs("go"); err != nil {
		return nil, err
	}
	installed := e.ListInstalled()
	if len(installed) == 0 {
		return nil, fmt.Errorf("no Go versions installed yet. Install one using: yawps go install <version>")
	}

	target := resolveInstalledMatch(installed, query)
	if target == nil {
		return nil, fmt.Errorf("Go version '%s' is not installed", query)
	}

	if err := e.junctions.Create(e.CurrentLink(), target.Path); err != nil {
		return nil, err
	}

	cfg, _ := platform.LoadConfig(e.paths)
	goCfg := cfg.EngineSettings("go")
	goCfg.Enabled = true
	goCfg.LastActiveID = target.ID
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
	if err := e.paths.EnsureEngineDirs("go"); err != nil {
		return err
	}
	cfg, _ := platform.LoadConfig(e.paths)
	goCfg := cfg.EngineSettings("go")
	goCfg.Enabled = true

	installed := e.ListInstalled()
	cur := e.GetCurrent()
	if cur == nil && len(installed) > 0 {
		target := resolveInstalledMatch(installed, goCfg.LastActiveID)
		if target == nil {
			v := installed[0]
			target = &v
		}
		if err := e.junctions.Create(e.CurrentLink(), target.Path); err != nil {
			return err
		}
		goCfg.LastActiveID = target.ID
	}

	if err := platform.SaveConfig(e.paths, cfg); err != nil {
		return err
	}
	return e.ensureEnvWired()
}

func (e *Engine) Disable() error {
	cfg, _ := platform.LoadConfig(e.paths)
	goCfg := cfg.EngineSettings("go")
	if cur := e.GetCurrent(); cur != nil {
		goCfg.LastActiveID = cur.ID
	}
	goCfg.Enabled = false
	if err := platform.SaveConfig(e.paths, cfg); err != nil {
		return err
	}

	if err := e.junctions.Remove(e.CurrentLink()); err != nil {
		return err
	}
	if err := e.env.RemoveDirectoryFromUserPath(e.PathEntry()); err != nil {
		return err
	}
	return e.cleanupManagedEnvVars()
}

func (e *Engine) FixPath() error {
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
	if err := e.cleanupManagedEnvVars(); err != nil && firstErr == nil {
		firstErr = err
	}
	return firstErr
}

func detectGOPATH(env *platform.EnvManager) string {
	if val, exists, err := env.GetUserEnvVar("GOPATH"); err == nil && exists && strings.TrimSpace(val) != "" {
		return filepath.Clean(strings.TrimSpace(val))
	}
	if val := strings.TrimSpace(os.Getenv("GOPATH")); val != "" {
		return filepath.Clean(val)
	}
	home := strings.TrimSpace(os.Getenv("USERPROFILE"))
	if home == "" {
		home, _ = os.UserHomeDir()
	}
	if home == "" {
		return ""
	}
	return filepath.Join(home, "go")
}

func (e *Engine) GetPathStatus() runtime.PathStatus {
	curLink := e.CurrentLink()
	pathEntry := e.PathEntry()
	isInPath := e.env.IsDirectoryInUserPath(pathEntry)
	locations := e.env.ScanExecutableLocations("go.exe")
	isPrimary := len(locations) > 0 && platform.IsPathManagedByDir(locations[0], pathEntry)

	gorootVal, gorootExists, _ := e.env.GetUserEnvVar("GOROOT")
	gorootTrim := strings.TrimSpace(gorootVal)
	gorootConfigured := gorootExists && gorootTrim != "" &&
		strings.EqualFold(filepath.Clean(gorootTrim), filepath.Clean(curLink))
	displayGoroot := gorootTrim
	if displayGoroot == "" {
		displayGoroot = filepath.Clean(curLink)
	}

	gopathVal := detectGOPATH(e.env)

	envVars := []runtime.EnvVarEntry{
		{
			Name:         "GOROOT",
			Value:        displayGoroot,
			IsConfigured: gorootConfigured,
		},
		{
			Name:         "GOPATH",
			Value:        gopathVal,
			IsConfigured: gopathVal != "",
		},
	}

	return runtime.NormalizePathStatus(runtime.PathStatus{
		CurrentLink:     curLink,
		PathEntry:       pathEntry,
		IsInUserPath:    isInPath,
		ActiveLocations: locations,
		IsPrimary:       isPrimary,
		EnvVars:         envVars,
	})
}
