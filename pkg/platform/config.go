package platform

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const CurrentSchemaVersion = 2

type EngineConfig struct {
	Enabled      bool   `json:"enabled"`
	LastActiveID string `json:"lastActiveId,omitempty"`
}

type ToolConfig struct {
	Enabled bool `json:"enabled"`
}

type Config struct {
	SchemaVersion      int                      `json:"schemaVersion"`
	MigratedFromLegacy bool                     `json:"migratedFromLegacy,omitempty"`
	Engines            map[string]*EngineConfig `json:"engines"`
	Tools              map[string]*ToolConfig   `json:"tools"`
}

func DefaultConfig() *Config {
	return &Config{
		SchemaVersion: CurrentSchemaVersion,
		Engines: map[string]*EngineConfig{
			"php":     {Enabled: true},
			"node":    {Enabled: true},
			"dart":    {Enabled: true},
			"flutter": {Enabled: true},
		},
		Tools: map[string]*ToolConfig{
			"composer": {Enabled: true},
			"pkgman":   {Enabled: true},
		},
	}
}

func (c *Config) normalize() {
	if c.SchemaVersion == 0 {
		c.SchemaVersion = CurrentSchemaVersion
	}
	if c.Engines == nil {
		c.Engines = make(map[string]*EngineConfig)
	}
	if _, ok := c.Engines["php"]; !ok {
		c.Engines["php"] = &EngineConfig{Enabled: true}
	}
	if _, ok := c.Engines["node"]; !ok {
		c.Engines["node"] = &EngineConfig{Enabled: true}
	}
	if _, ok := c.Engines["dart"]; !ok {
		c.Engines["dart"] = &EngineConfig{Enabled: true}
	}
	if _, ok := c.Engines["flutter"]; !ok {
		c.Engines["flutter"] = &EngineConfig{Enabled: true}
	}
	if c.Tools == nil {
		c.Tools = make(map[string]*ToolConfig)
	}
	if _, ok := c.Tools["composer"]; !ok {
		c.Tools["composer"] = &ToolConfig{Enabled: true}
	}
	if _, ok := c.Tools["pkgman"]; !ok {
		c.Tools["pkgman"] = &ToolConfig{Enabled: true}
	}
}

// EngineSettings returns or initializes the config entry for engineID.
func (c *Config) EngineSettings(engineID string) *EngineConfig {
	c.normalize()
	ec, ok := c.Engines[engineID]
	if !ok || ec == nil {
		ec = &EngineConfig{Enabled: true}
		c.Engines[engineID] = ec
	}
	return ec
}

// ToolSettings returns or initializes the config entry for toolID.
func (c *Config) ToolSettings(toolID string) *ToolConfig {
	c.normalize()
	tc, ok := c.Tools[toolID]
	if !ok || tc == nil {
		tc = &ToolConfig{Enabled: true}
		c.Tools[toolID] = tc
	}
	return tc
}

// LoadConfig reads <baseDir>/config.json or returns DefaultConfig when absent.
func LoadConfig(paths *Paths) (*Config, error) {
	if paths == nil {
		paths = DefaultPaths()
	}
	cfgPath := paths.ConfigFile()
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		if os.IsNotExist(err) {
			cfg := DefaultConfig()
			return cfg, nil
		}
		return DefaultConfig(), err
	}

	cfg := &Config{}
	if err := json.Unmarshal(data, cfg); err != nil {
		def := DefaultConfig()
		return def, err
	}
	cfg.normalize()
	return cfg, nil
}

// SaveConfig atomically writes <baseDir>/config.json via a temp file + rename.
func SaveConfig(paths *Paths, cfg *Config) error {
	if paths == nil {
		paths = DefaultPaths()
	}
	if cfg == nil {
		cfg = DefaultConfig()
	}
	cfg.normalize()
	if err := paths.EnsureBaseDir(); err != nil {
		return err
	}

	cfgPath := paths.ConfigFile()
	tmpPath := cfgPath + ".tmp"
	raw, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')

	if err := os.WriteFile(tmpPath, raw, 0644); err != nil {
		return err
	}
	_ = os.Remove(cfgPath)
	if err := os.Rename(tmpPath, cfgPath); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	_ = filepath.Clean(cfgPath)
	return nil
}
