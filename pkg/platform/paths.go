package platform

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Paths encapsulates YAWPS namespaced zero-UAC workstation directories and legacy paths.
type Paths struct {
	BaseDir string
}

var (
	defaultPathsMu sync.RWMutex
	defaultPaths   *Paths
)

// DefaultPaths returns the process-wide resolved Paths instance.
func DefaultPaths() *Paths {
	defaultPathsMu.RLock()
	p := defaultPaths
	defaultPathsMu.RUnlock()
	if p != nil {
		return p
	}

	defaultPathsMu.Lock()
	defer defaultPathsMu.Unlock()
	if defaultPaths == nil {
		base := ResolveBaseDir(os.Getenv, resolveUserHome(), dirExists)
		defaultPaths = NewPaths(base)
	}
	return defaultPaths
}

// SetDefaultPaths overrides the process-wide default Paths instance (primarily for tests).
func SetDefaultPaths(p *Paths) {
	defaultPathsMu.Lock()
	defer defaultPathsMu.Unlock()
	defaultPaths = p
}

// NewPaths returns a Paths view rooted at baseDir.
func NewPaths(baseDir string) *Paths {
	return &Paths{BaseDir: filepath.Clean(baseDir)}
}

func resolveUserHome() string {
	if up := strings.TrimSpace(os.Getenv("USERPROFILE")); up != "" {
		return up
	}
	home, _ := os.UserHomeDir()
	return home
}

func dirExists(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && fi.IsDir()
}

// ResolveBaseDir resolves YAWPS root storage honoring YAWPS_HOME > WIN_PHP_HOME > legacy .win-php > .yawps.
func ResolveBaseDir(getenv func(string) string, userHome string, existsFn func(string) bool) string {
	if getenv == nil {
		getenv = os.Getenv
	}
	if existsFn == nil {
		existsFn = dirExists
	}

	if custom := strings.TrimSpace(getenv("YAWPS_HOME")); custom != "" {
		return filepath.Clean(custom)
	}
	if legacyEnv := strings.TrimSpace(getenv("WIN_PHP_HOME")); legacyEnv != "" {
		return filepath.Clean(legacyEnv)
	}

	if userHome == "" {
		userHome = strings.TrimSpace(getenv("USERPROFILE"))
	}
	if userHome == "" {
		userHome, _ = os.UserHomeDir()
	}

	yawpsDir := filepath.Join(userHome, ".yawps")
	legacyDir := filepath.Join(userHome, ".win-php")

	if existsFn(legacyDir) && !existsFn(yawpsDir) {
		return legacyDir
	}
	return yawpsDir
}

func (p *Paths) ConfigFile() string {
	return filepath.Join(p.BaseDir, "config.json")
}

func (p *Paths) EnginesDir() string {
	return filepath.Join(p.BaseDir, "engines")
}

func (p *Paths) ToolsDir() string {
	return filepath.Join(p.BaseDir, "tools")
}

func (p *Paths) EngineDir(engineID string) string {
	return filepath.Join(p.EnginesDir(), engineID)
}

func (p *Paths) EngineVersionsDir(engineID string) string {
	return filepath.Join(p.EngineDir(engineID), "versions")
}

func (p *Paths) EngineDownloadsDir(engineID string) string {
	return filepath.Join(p.EngineDir(engineID), "downloads")
}

func (p *Paths) EngineCurrentLink(engineID string) string {
	return filepath.Join(p.EngineDir(engineID), "current")
}

func (p *Paths) ToolDir(toolID string) string {
	return filepath.Join(p.ToolsDir(), toolID)
}

func (p *Paths) ToolBinDir(toolID string) string {
	return filepath.Join(p.ToolDir(toolID), "bin")
}

// Legacy paths from YAWPS 0.1.0 flat storage
func (p *Paths) LegacyVersionsDir() string {
	return filepath.Join(p.BaseDir, "versions")
}

func (p *Paths) LegacyCurrentLink() string {
	return filepath.Join(p.BaseDir, "current")
}

func (p *Paths) LegacyDownloadsDir() string {
	return filepath.Join(p.BaseDir, "downloads")
}

func (p *Paths) LegacyBinDir() string {
	return filepath.Join(p.BaseDir, "bin")
}

func (p *Paths) EnsureBaseDir() error {
	return os.MkdirAll(p.BaseDir, 0755)
}

func (p *Paths) EnsureEngineDirs(engineID string) error {
	for _, dir := range []string{
		p.BaseDir,
		p.EngineDir(engineID),
		p.EngineVersionsDir(engineID),
		p.EngineDownloadsDir(engineID),
	} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}
	return nil
}

func (p *Paths) EnsureToolDirs(toolID string) error {
	for _, dir := range []string{
		p.BaseDir,
		p.ToolDir(toolID),
		p.ToolBinDir(toolID),
	} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}
	return nil
}
