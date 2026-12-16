package runtime

import (
	"encoding/json"
	"testing"

	"yawps/pkg/platform"
)

type warningEngine struct {
	*fakeEngine
	warnings []string
}

func (e *warningEngine) CleanupWarnings() []string { return e.warnings }

type warningTool struct {
	*fakeTool
	warnings []string
}

func (t *warningTool) CleanupWarnings() []string { return t.warnings }

func TestRegistryFullCleanupCollectsWarningsAndDefaultsToEmptySlice(t *testing.T) {
	tmp := t.TempDir()
	paths := platform.NewPaths(tmp)
	store := platform.NewMemoryEnvStore()
	env := platform.NewEnvManager(store)
	reg := NewRegistry(paths, env, platform.NewDefaultJunctionOps())

	eng := &warningEngine{
		fakeEngine: &fakeEngine{
			id:          "php",
			displayName: "PHP",
			currentLink: paths.EngineCurrentLink("php"),
			env:         env,
			paths:       paths,
		},
		warnings: []string{"engine warning"},
	}
	tool := &warningTool{
		fakeTool: &fakeTool{id: "composer", name: "Composer", depEngine: "php"},
		warnings: []string{"tool warning"},
	}
	reg.RegisterEngine(eng)
	reg.RegisterTool(tool)

	res, err := reg.FullCleanup(false)
	if err != nil {
		t.Fatalf("FullCleanup(false) failed: %v", err)
	}
	if len(res.Warnings) != 2 || res.Warnings[0] != "engine warning" || res.Warnings[1] != "tool warning" {
		t.Fatalf("unexpected cleanup warnings: %#v", res.Warnings)
	}

	// FullCleanup(true) must collect warnings before the base directory is purged.
	res, err = reg.FullCleanup(true)
	if err != nil {
		t.Fatalf("FullCleanup(true) failed: %v", err)
	}
	if !res.BaseDirDeleted || len(res.Warnings) != 2 {
		t.Fatalf("expected collected warnings with baseDir deleted, got %+v", res)
	}
}

func TestRegistryFullCleanupWarningsAreEmptyJSONArray(t *testing.T) {
	tmp := t.TempDir()
	paths := platform.NewPaths(tmp)
	store := platform.NewMemoryEnvStore()
	env := platform.NewEnvManager(store)
	reg := NewRegistry(paths, env, platform.NewDefaultJunctionOps())

	reg.RegisterEngine(&fakeEngine{
		id:          "php",
		displayName: "PHP",
		currentLink: paths.EngineCurrentLink("php"),
		env:         env,
		paths:       paths,
	})
	reg.RegisterTool(&fakeTool{id: "composer", name: "Composer", depEngine: "php"})

	res, err := reg.FullCleanup(false)
	if err != nil {
		t.Fatalf("FullCleanup(false) failed: %v", err)
	}
	if res.Warnings == nil {
		t.Fatal("expected non-nil empty Warnings slice")
	}
	raw, err := json.Marshal(res)
	if err != nil {
		t.Fatalf("marshal CleanupResult: %v", err)
	}
	var fields map[string]interface{}
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatalf("unmarshal CleanupResult: %v", err)
	}
	if fields["warnings"] == nil {
		t.Fatal("expected warnings to serialize as [] rather than null")
	}
}
