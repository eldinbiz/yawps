package platform

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultConfigIncludesNodeAndPkgman(t *testing.T) {
	cfg := DefaultConfig()

	for _, id := range []string{"php", "node", "dart", "flutter"} {
		ec, ok := cfg.Engines[id]
		if !ok || ec == nil || !ec.Enabled {
			t.Fatalf("expected enabled %s engine in DefaultConfig, got %#v", id, cfg.Engines[id])
		}
	}
	for _, id := range []string{"composer", "pkgman"} {
		tc, ok := cfg.Tools[id]
		if !ok || tc == nil || !tc.Enabled {
			t.Fatalf("expected enabled %s tool in DefaultConfig, got %#v", id, cfg.Tools[id])
		}
	}
}

func TestNormalizePreservesLegacyEntriesAndAddsNodePkgman(t *testing.T) {
	cfg := &Config{
		SchemaVersion: 1,
		Engines: map[string]*EngineConfig{
			"php":     {Enabled: true},
			"go":      {Enabled: false, LastActiveID: "go-1.24.2-amd64"},
			"dart":    {Enabled: false, LastActiveID: "dart-3.11.2-x64"},
			"ruby":    {Enabled: false},
		},
		Tools: map[string]*ToolConfig{
			"composer": {Enabled: false},
			"custom":   {Enabled: true},
		},
	}

	cfg.normalize()

	if cfg.SchemaVersion != 1 {
		t.Fatalf("expected legacy schema version preserved, got %d", cfg.SchemaVersion)
	}
	if ec := cfg.Engines["go"]; ec == nil || ec.Enabled || ec.LastActiveID != "go-1.24.2-amd64" {
		t.Fatalf("expected legacy Go config preserved, got %#v", ec)
	}
	if ec := cfg.Engines["dart"]; ec == nil || ec.Enabled || ec.LastActiveID != "dart-3.11.2-x64" {
		t.Fatalf("expected existing Dart config preserved, got %#v", ec)
	}
	if ec := cfg.Engines["ruby"]; ec == nil || ec.Enabled {
		t.Fatalf("expected unrelated engine config preserved, got %#v", ec)
	}
	if ec := cfg.Engines["node"]; ec == nil || !ec.Enabled {
		t.Fatalf("expected node engine added enabled, got %#v", ec)
	}
	if ec := cfg.Engines["flutter"]; ec == nil || !ec.Enabled {
		t.Fatalf("expected flutter engine added enabled, got %#v", ec)
	}
	if tc := cfg.Tools["composer"]; tc == nil || tc.Enabled {
		t.Fatalf("expected legacy Composer config preserved, got %#v", tc)
	}
	if tc := cfg.Tools["custom"]; tc == nil || !tc.Enabled {
		t.Fatalf("expected unrelated tool config preserved, got %#v", tc)
	}
	if tc := cfg.Tools["pkgman"]; tc == nil || !tc.Enabled {
		t.Fatalf("expected pkgman tool added enabled, got %#v", tc)
	}
}

func TestLoadConfigFreshAndLegacyAddsDefaults(t *testing.T) {
	tmp := t.TempDir()
	paths := NewPaths(tmp)

	fresh, err := LoadConfig(paths)
	if err != nil {
		t.Fatalf("LoadConfig(fresh) failed: %v", err)
	}
	if !fresh.EngineSettings("node").Enabled || !fresh.EngineSettings("dart").Enabled || !fresh.EngineSettings("flutter").Enabled || !fresh.ToolSettings("pkgman").Enabled {
		t.Fatal("expected fresh config to include enabled node, dart, flutter, and pkgman entries")
	}

	legacy := `{
  "schemaVersion": 1,
  "engines": {
    "php": {"enabled": true},
    "go": {"enabled": true, "lastActiveId": "go-1.24.2-amd64"}
  },
  "tools": {
    "composer": {"enabled": false}
  }
}`
	if err := os.MkdirAll(filepath.Dir(paths.ConfigFile()), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(paths.ConfigFile(), []byte(legacy), 0644); err != nil {
		t.Fatal(err)
	}

	loaded, err := LoadConfig(paths)
	if err != nil {
		t.Fatalf("LoadConfig(legacy) failed: %v", err)
	}
	if !loaded.EngineSettings("node").Enabled {
		t.Fatal("expected legacy config to gain enabled node entry")
	}
	if !loaded.EngineSettings("dart").Enabled || !loaded.EngineSettings("flutter").Enabled {
		t.Fatal("expected legacy config to gain enabled dart and flutter entries")
	}
	if !loaded.ToolSettings("pkgman").Enabled {
		t.Fatal("expected legacy config to gain enabled pkgman entry")
	}
	if got := loaded.EngineSettings("go"); !got.Enabled || got.LastActiveID != "go-1.24.2-amd64" {
		t.Fatalf("expected legacy Go entry preserved, got %#v", got)
	}
	if got := loaded.ToolSettings("composer"); got.Enabled {
		t.Fatalf("expected legacy disabled Composer entry preserved, got %#v", got)
	}
}
