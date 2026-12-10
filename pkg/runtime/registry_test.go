package runtime

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"yawps/pkg/platform"
)

type fakeEngine struct {
	id          string
	displayName string
	currentLink string
	installed   []VersionInfo
	current     *VersionInfo
	inPath      bool
	removeErr   error
	env         *platform.EnvManager
	paths       *platform.Paths
}

func (f *fakeEngine) ID() string            { return f.id }
func (f *fakeEngine) DisplayName() string   { return f.displayName }
func (f *fakeEngine) Category() string      { return "language" }
func (f *fakeEngine) Capabilities() []string { return []string{"installed", "download"} }
func (f *fakeEngine) CurrentLink() string   { return f.currentLink }
func (f *fakeEngine) PathEntry() string     { return f.currentLink }
func (f *fakeEngine) ListInstalled() []VersionInfo {
	return f.installed
}
func (f *fakeEngine) GetCurrent() *VersionInfo { return f.current }
func (f *fakeEngine) FetchRemote() ([]ReleaseInfo, error) {
	return nil, nil
}
func (f *fakeEngine) Install(InstallOptions, platform.ProgressCallback) (*InstallResult, error) {
	return nil, nil
}
func (f *fakeEngine) Switch(string) (*VersionInfo, error) { return f.current, nil }
func (f *fakeEngine) CheckUpdates() ([]UpdateItem, error) { return nil, nil }
func (f *fakeEngine) Update(string, platform.ProgressCallback) (*UpdateResult, error) {
	return nil, nil
}
func (f *fakeEngine) Uninstall(UninstallOptions) (*UninstallResult, error) { return nil, nil }
func (f *fakeEngine) Enable() error {
	cfg, _ := platform.LoadConfig(f.paths)
	cfg.EngineSettings(f.id).Enabled = true
	if err := platform.SaveConfig(f.paths, cfg); err != nil {
		return err
	}
	f.inPath = true
	return f.env.AddDirectoryToUserPath(f.currentLink)
}
func (f *fakeEngine) Disable() error {
	cfg, _ := platform.LoadConfig(f.paths)
	cfg.EngineSettings(f.id).Enabled = false
	if f.current != nil {
		cfg.EngineSettings(f.id).LastActiveID = f.current.ID
	}
	if err := platform.SaveConfig(f.paths, cfg); err != nil {
		return err
	}
	f.inPath = false
	return f.env.RemoveDirectoryFromUserPath(f.currentLink)
}
func (f *fakeEngine) FixPath() error {
	f.inPath = true
	return f.env.AddDirectoryToUserPath(f.currentLink)
}
func (f *fakeEngine) RemovePath() error {
	if f.removeErr != nil {
		return f.removeErr
	}
	f.inPath = false
	return f.env.RemoveDirectoryFromUserPath(f.currentLink)
}
func (f *fakeEngine) GetPathStatus() PathStatus {
	return PathStatus{
		CurrentLink:  f.currentLink,
		PathEntry:    f.currentLink,
		IsInUserPath: f.inPath,
	}
}
func (f *fakeEngine) CleanCache(string) ([]string, error) { return nil, nil }

type fakeTool struct {
	id        string
	name      string
	depEngine string
	installed bool
	cleaned   bool
}

func (t *fakeTool) ID() string              { return t.id }
func (t *fakeTool) DisplayName() string     { return t.name }
func (t *fakeTool) DependsOnEngine() string { return t.depEngine }
func (t *fakeTool) Summary(reg *Registry) ToolSummary {
	ok, _, msg := reg.CheckDependency(t.depEngine)
	return ToolSummary{
		ID:                  t.id,
		DisplayName:         t.name,
		Installed:           t.installed,
		Version:             "2.8.5",
		Enabled:             true,
		DependsOnEngine:     t.depEngine,
		DependencySatisfied: ok,
		DependencyMessage:   msg,
	}
}
func (t *fakeTool) Cleanup() (bool, bool, error) {
	t.cleaned = true
	return true, true, nil
}

func TestRegistryEnableDisableDependencyAndNonNilSlices(t *testing.T) {
	tmp := t.TempDir()
	paths := platform.NewPaths(tmp)
	store := platform.NewMemoryEnvStore()
	env := platform.NewEnvManager(store)
	junctions := platform.NewDefaultJunctionOps()
	reg := NewRegistry(paths, env, junctions)

	ver := VersionInfo{ID: "php-8.4.5-nts-x64", EngineID: "php", Version: "8.4.5", IsActive: true}
	eng := &fakeEngine{
		id:          "php",
		displayName: "PHP",
		currentLink: paths.EngineCurrentLink("php"),
		installed:   []VersionInfo{ver},
		current:     &ver,
		inPath:      false,
		env:         env,
		paths:       paths,
	}
	tool := &fakeTool{id: "composer", name: "Composer", depEngine: "php", installed: true}

	reg.RegisterEngine(eng)
	reg.RegisterTool(tool)

	if _, err := reg.GetEngine("ruby"); err == nil {
		t.Fatal("expected error for unknown engine")
	}

	ws := reg.GetWorkspaceState()
	if ws.Health.TotalEngines != 1 || ws.Health.EnabledEngines != 1 || ws.Health.ActiveEngines != 1 {
		t.Fatalf("unexpected workspace health: %+v", ws.Health)
	}
	// PHP is enabled with installed version and not in PATH -> 1 path warning
	if ws.Health.PathWarnings != 1 {
		t.Fatalf("expected 1 path warning, got %d", ws.Health.PathWarnings)
	}
	if !ws.Tools[0].DependencySatisfied {
		t.Fatal("expected Composer dependency satisfied when PHP is active and enabled")
	}

	// Non-nil empty slices check via JSON serialization
	raw, err := json.Marshal(ws)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]interface{}
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	engMap := decoded["engines"].([]interface{})[0].(map[string]interface{})
	psMap := engMap["pathStatus"].(map[string]interface{})
	if psMap["activeLocations"] == nil || psMap["envVars"] == nil {
		t.Fatalf("expected non-nil empty arrays in PathStatus JSON, got %v", psMap)
	}

	// Disable PHP updates config.json, removes PATH, and marks Composer dependency unsatisfied
	state, err := reg.SetEngineEnabled("php", false)
	if err != nil {
		t.Fatalf("SetEngineEnabled(false) failed: %v", err)
	}
	if state.Summary.Enabled {
		t.Fatal("expected engine disabled")
	}
	wsAfterDisable := reg.GetWorkspaceState()
	if wsAfterDisable.Tools[0].DependencySatisfied {
		t.Fatal("expected Composer dependency unsatisfied while PHP is disabled")
	}
	if wsAfterDisable.Health.PathWarnings != 0 {
		t.Fatalf("expected 0 path warnings when PHP is disabled, got %d", wsAfterDisable.Health.PathWarnings)
	}

	// Re-enable restores enabled state and adds PATH
	state, err = reg.SetEngineEnabled("php", true)
	if err != nil || !state.Summary.Enabled {
		t.Fatalf("SetEngineEnabled(true) failed: state=%+v err=%v", state, err)
	}
	if !env.IsDirectoryInUserPath(paths.EngineCurrentLink("php")) {
		t.Fatal("expected PHP current link restored to User PATH")
	}
}

func TestRegistryFullCleanup(t *testing.T) {
	tmp := t.TempDir()
	paths := platform.NewPaths(tmp)
	if err := paths.EnsureEngineDirs("php"); err != nil {
		t.Fatal(err)
	}
	store := platform.NewMemoryEnvStore()
	env := platform.NewEnvManager(store)
	junctions := platform.NewDefaultJunctionOps()
	reg := NewRegistry(paths, env, junctions)

	eng := &fakeEngine{
		id:          "php",
		displayName: "PHP",
		currentLink: paths.EngineCurrentLink("php"),
		inPath:      true,
		env:         env,
		paths:       paths,
	}
	tool := &fakeTool{id: "composer", name: "Composer", depEngine: "php"}
	reg.RegisterEngine(eng)
	reg.RegisterTool(tool)

	_ = env.AddDirectoryToUserPath(paths.EngineCurrentLink("php"))
	_ = env.AddDirectoryToUserPath(paths.LegacyCurrentLink())

	// Preserve baseDir when purgeAll=false
	res, err := reg.FullCleanup(false)
	if err != nil {
		t.Fatalf("FullCleanup(false) failed: %v", err)
	}
	if res.BaseDirDeleted || !res.PathRemoved || !res.JunctionRemoved || !tool.cleaned {
		t.Fatalf("unexpected FullCleanup(false) result: %+v", res)
	}
	if _, statErr := os.Stat(paths.BaseDir); statErr != nil {
		t.Fatalf("expected baseDir preserved when purgeAll=false, err=%v", statErr)
	}
	if env.IsDirectoryInUserPath(paths.LegacyCurrentLink()) {
		t.Fatal("expected legacy current removed from User PATH")
	}

	// Purge baseDir when purgeAll=true
	if err := os.WriteFile(filepath.Join(paths.BaseDir, "marker.txt"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	res, err = reg.FullCleanup(true)
	if err != nil || !res.BaseDirDeleted {
		t.Fatalf("FullCleanup(true) failed: res=%+v err=%v", res, err)
	}
	if _, statErr := os.Stat(paths.BaseDir); !os.IsNotExist(statErr) {
		t.Fatalf("expected baseDir deleted when purgeAll=true")
	}
}

func TestRegistryMultiEngineAndFullCleanupEnvVarsError(t *testing.T) {
	tmp := t.TempDir()
	paths := platform.NewPaths(tmp)
	store := platform.NewMemoryEnvStore()
	env := platform.NewEnvManager(store)
	junctions := platform.NewDefaultJunctionOps()
	reg := NewRegistry(paths, env, junctions)

	phpVer := VersionInfo{ID: "php-8.4.5-nts-x64", EngineID: "php", Version: "8.4.5", IsActive: true}
	goVer := VersionInfo{ID: "go-1.24.2-amd64", EngineID: "go", Version: "1.24.2", IsActive: true}

	phpEng := &fakeEngine{
		id:          "php",
		displayName: "PHP",
		currentLink: paths.EngineCurrentLink("php"),
		installed:   []VersionInfo{phpVer},
		current:     &phpVer,
		inPath:      true,
		env:         env,
		paths:       paths,
	}
	goEng := &fakeEngine{
		id:          "go",
		displayName: "Go",
		currentLink: paths.EngineCurrentLink("go"),
		installed:   []VersionInfo{goVer},
		current:     &goVer,
		inPath:      true,
		env:         env,
		paths:       paths,
		removeErr:   os.ErrPermission,
	}
	reg.RegisterEngine(phpEng)
	reg.RegisterEngine(goEng)

	ws := reg.GetWorkspaceState()
	if ws.Health.TotalEngines != 2 || ws.Health.EnabledEngines != 2 || ws.Health.ActiveEngines != 2 {
		t.Fatalf("unexpected multi-engine health: %+v", ws.Health)
	}
	if len(ws.Engines) != 2 || ws.Engines[0].ID != "php" || ws.Engines[1].ID != "go" {
		t.Fatalf("unexpected ordered engines: %+v", ws.Engines)
	}

	// Disable/enable Go via registry persists config.json
	state, err := reg.SetEngineEnabled("go", false)
	if err != nil || state.Summary.Enabled {
		t.Fatalf("SetEngineEnabled(go, false) failed: state=%+v err=%v", state, err)
	}
	if reg.IsEngineEnabled("go") {
		t.Fatal("expected IsEngineEnabled(go) false after disable")
	}
	state, err = reg.SetEngineEnabled("go", true)
	if err != nil || !state.Summary.Enabled {
		t.Fatalf("SetEngineEnabled(go, true) failed: state=%+v err=%v", state, err)
	}

	// Engine RemovePath failure must surface in both PathRemoved and EnvVarsRemoved
	res, err := reg.FullCleanup(false)
	if err == nil {
		t.Fatal("expected FullCleanup error when go RemovePath fails")
	}
	if res.PathRemoved || res.EnvVarsRemoved {
		t.Fatalf("expected PathRemoved=false and EnvVarsRemoved=false on engine RemovePath error, got %+v", res)
	}
}
