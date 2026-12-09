package php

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

var versionDirRegex = regexp.MustCompile(`(?i)^php-(\d+\.\d+\.\d+)(?:-(nts|ts))?(?:-(x64|x86))?`)

func parseVersionDir(id, dirPath string, isActive bool) runtime.VersionInfo {
	matches := versionDirRegex.FindStringSubmatch(id)
	ver := id
	relType := "nts"
	arch := "x64"

	if len(matches) > 1 && matches[1] != "" {
		ver = matches[1]
	}
	if len(matches) > 2 && matches[2] != "" {
		relType = strings.ToLower(matches[2])
	}
	if len(matches) > 3 && matches[3] != "" {
		arch = strings.ToLower(matches[3])
	}

	return runtime.VersionInfo{
		ID:             id,
		EngineID:       "php",
		Path:           dirPath,
		Version:        ver,
		Type:           relType,
		Arch:           arch,
		IsActive:       isActive,
		ExecutablePath: filepath.Join(dirPath, "php.exe"),
		ConfigPath:     filepath.Join(dirPath, "php.ini"),
	}
}

func (e *Engine) GetCurrent() *runtime.VersionInfo {
	_ = e.paths.EnsureEngineDirs("php")
	target, err := e.junctions.ReadTarget(e.CurrentLink())
	if err != nil || target == "" {
		return nil
	}
	if _, err := os.Stat(filepath.Join(target, "php.exe")); err != nil {
		return nil
	}
	info := parseVersionDir(filepath.Base(target), target, true)
	return &info
}

func (e *Engine) ListInstalled() []runtime.VersionInfo {
	_ = e.paths.EnsureEngineDirs("php")
	vDir := e.paths.EngineVersionsDir("php")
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
		if _, err := os.Stat(filepath.Join(dirPath, "php.exe")); os.IsNotExist(err) {
			continue
		}
		isActive := cur != nil && strings.EqualFold(cur.ID, entry.Name())
		list = append(list, parseVersionDir(entry.Name(), dirPath, isActive))
	}

	sort.Slice(list, func(i, j int) bool {
		return CompareVersions(list[i].Version, list[j].Version) > 0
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
	cleanQuery := strings.ToLower(strings.TrimPrefix(strings.ToLower(trimmed), "php-"))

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
		if strings.HasPrefix(v.Version, cleanQuery+".") {
			copyV := v
			return &copyV
		}
	}
	for _, v := range installed {
		if strings.HasPrefix(v.Version, cleanQuery) {
			copyV := v
			return &copyV
		}
	}
	return nil
}

func (e *Engine) Switch(query string) (*runtime.VersionInfo, error) {
	if err := e.paths.EnsureEngineDirs("php"); err != nil {
		return nil, err
	}
	installed := e.ListInstalled()
	if len(installed) == 0 {
		return nil, fmt.Errorf("no PHP versions installed yet. Install one using: yawps php install <version>")
	}

	target := resolveInstalledMatch(installed, query)
	if target == nil {
		return nil, fmt.Errorf("PHP version '%s' is not installed", query)
	}

	if err := e.junctions.Create(e.CurrentLink(), target.Path); err != nil {
		return nil, err
	}

	cfg, _ := platform.LoadConfig(e.paths)
	phpCfg := cfg.EngineSettings("php")
	phpCfg.Enabled = true
	phpCfg.LastActiveID = target.ID
	if err := platform.SaveConfig(e.paths, cfg); err != nil {
		return nil, err
	}

	if !e.env.IsDirectoryInUserPath(e.CurrentLink()) {
		if err := e.env.AddDirectoryToUserPath(e.CurrentLink()); err != nil {
			return nil, err
		}
	}

	target.IsActive = true
	return target, nil
}

func (e *Engine) Enable() error {
	if err := e.paths.EnsureEngineDirs("php"); err != nil {
		return err
	}
	cfg, _ := platform.LoadConfig(e.paths)
	phpCfg := cfg.EngineSettings("php")
	phpCfg.Enabled = true

	installed := e.ListInstalled()
	cur := e.GetCurrent()
	if cur == nil && len(installed) > 0 {
		target := resolveInstalledMatch(installed, phpCfg.LastActiveID)
		if target == nil {
			v := installed[0]
			target = &v
		}
		if err := e.junctions.Create(e.CurrentLink(), target.Path); err != nil {
			return err
		}
		phpCfg.LastActiveID = target.ID
	}

	if err := platform.SaveConfig(e.paths, cfg); err != nil {
		return err
	}
	if !e.env.IsDirectoryInUserPath(e.CurrentLink()) {
		return e.env.AddDirectoryToUserPath(e.CurrentLink())
	}
	return nil
}

func (e *Engine) Disable() error {
	cfg, _ := platform.LoadConfig(e.paths)
	phpCfg := cfg.EngineSettings("php")
	if cur := e.GetCurrent(); cur != nil {
		phpCfg.LastActiveID = cur.ID
	}
	phpCfg.Enabled = false
	if err := platform.SaveConfig(e.paths, cfg); err != nil {
		return err
	}

	if err := e.junctions.Remove(e.CurrentLink()); err != nil {
		return err
	}
	return e.env.RemoveDirectoryFromUserPath(e.CurrentLink())
}

func (e *Engine) FixPath() error {
	return e.env.AddDirectoryToUserPath(e.CurrentLink())
}

func (e *Engine) RemovePath() error {
	var firstErr error
	if err := e.env.RemoveDirectoryFromUserPath(e.CurrentLink()); err != nil {
		firstErr = err
	}
	if err := e.junctions.Remove(e.CurrentLink()); err != nil && firstErr == nil {
		firstErr = err
	}
	return firstErr
}

func (e *Engine) GetPathStatus() runtime.PathStatus {
	curLink := e.CurrentLink()
	isInPath := e.env.IsDirectoryInUserPath(curLink)
	locations := e.env.ScanExecutableLocations("php.exe")
	isPrimary := len(locations) > 0 && platform.IsPathManagedByDir(locations[0], curLink)

	return runtime.NormalizePathStatus(runtime.PathStatus{
		CurrentLink:     curLink,
		PathEntry:       curLink,
		IsInUserPath:    isInPath,
		ActiveLocations: locations,
		IsPrimary:       isPrimary,
		EnvVars:         []runtime.EnvVarEntry{},
	})
}
