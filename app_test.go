package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"yawps/pkg/engines/nodejs"
	"yawps/pkg/platform"
	rt "yawps/pkg/runtime"
	"yawps/pkg/tools/pkgman"
)

type captureEngine struct {
	opts rt.InstallOptions
}

func (e *captureEngine) ID() string                      { return "fake" }
func (e *captureEngine) DisplayName() string             { return "Fake" }
func (e *captureEngine) Category() string                { return "language" }
func (e *captureEngine) Capabilities() []string          { return []string{"installed", "download"} }
func (e *captureEngine) CurrentLink() string             { return "" }
func (e *captureEngine) PathEntry() string               { return "" }
func (e *captureEngine) ListInstalled() []rt.VersionInfo { return []rt.VersionInfo{} }
func (e *captureEngine) GetCurrent() *rt.VersionInfo     { return nil }
func (e *captureEngine) FetchRemote() ([]rt.ReleaseInfo, error) {
	return []rt.ReleaseInfo{}, nil
}
func (e *captureEngine) Install(opts rt.InstallOptions, _ platform.ProgressCallback) (*rt.InstallResult, error) {
	e.opts = opts
	return &rt.InstallResult{TargetDir: "/fake", Release: opts.Release}, nil
}
func (e *captureEngine) Switch(string) (*rt.VersionInfo, error) { return nil, nil }
func (e *captureEngine) CheckUpdates() ([]rt.UpdateItem, error) { return []rt.UpdateItem{}, nil }
func (e *captureEngine) Update(string, platform.ProgressCallback) (*rt.UpdateResult, error) {
	return nil, nil
}
func (e *captureEngine) Uninstall(rt.UninstallOptions) (*rt.UninstallResult, error) { return nil, nil }
func (e *captureEngine) Enable() error                                              { return nil }
func (e *captureEngine) Disable() error                                             { return nil }
func (e *captureEngine) FixPath() error                                             { return nil }
func (e *captureEngine) RemovePath() error                                          { return nil }
func (e *captureEngine) GetPathStatus() rt.PathStatus                               { return rt.PathStatus{} }
func (e *captureEngine) CleanCache(string) ([]string, error)                        { return nil, nil }

func TestNormalizeToolLogID(t *testing.T) {
	cases := map[string]string{
		" NPM ":     "npm",
		"pnpm":      "pnpm",
		"Yarn":      "yarn",
		" corepack": "corepack",
		"":          "",
	}
	for input, want := range cases {
		if got := normalizeToolLogID(input); got != want {
			t.Fatalf("normalizeToolLogID(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestAppEngineInstallCopiesReleaseMeta(t *testing.T) {
	paths := platform.NewPaths(t.TempDir())
	reg := rt.NewRegistry(paths, platform.NewEnvManager(platform.NewMemoryEnvStore()), platform.NewDefaultJunctionOps())
	eng := &captureEngine{}
	reg.RegisterEngine(eng)
	app := NewApp(reg, nil, nil, nil, nil, nil)

	_, err := app.EngineInstall("fake", map[string]interface{}{
		"release": map[string]interface{}{
			"id":      "node-v24.11.1-win-x64",
			"version": "24.11.1",
			"arch":    "x64",
			"meta": map[string]interface{}{
				"lts":      "Krypton",
				"npm":      "10.9.0",
				"modules":  "137",
				"date":     "2025-03-01",
				"security": "false",
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if eng.opts.Release == nil || eng.opts.Release.Meta["lts"] != "Krypton" || eng.opts.Release.Meta["modules"] != "137" {
		t.Fatalf("expected EngineInstall to copy meta, got %+v", eng.opts.Release)
	}
}

type appPkgmanFake struct {
	mu sync.Mutex
	fn func(pkgman.CommandSpec) pkgman.CommandResult
}

func (f *appPkgmanFake) Run(spec pkgman.CommandSpec) pkgman.CommandResult {
	f.mu.Lock()
	fn := f.fn
	f.mu.Unlock()
	if fn == nil {
		return pkgman.CommandResult{}
	}
	return fn(spec)
}

func (f *appPkgmanFake) Stream(spec pkgman.CommandSpec, onLine func(string)) (string, error) {
	result := f.Run(spec)
	output := result.Stdout + result.Stderr
	if onLine != nil && output != "" {
		for _, line := range strings.Split(strings.TrimRight(output, "\r\n"), "\n") {
			onLine(line)
		}
	}
	return output, result.Err
}

func seedAppNode(t *testing.T, paths *platform.Paths) {
	t.Helper()
	id := "node-v24.11.1-win-x64"
	dir := filepath.Join(paths.EngineVersionsDir("node"), id)
	if err := os.MkdirAll(filepath.Join(dir, "node_modules", "npm", "bin"), 0755); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{
		filepath.Join(dir, "node.exe"),
		filepath.Join(dir, "node_modules", "npm", "bin", "npm-cli.js"),
	} {
		if err := os.WriteFile(file, []byte("exe"), 0755); err != nil {
			t.Fatal(err)
		}
	}
	sidecar := map[string]interface{}{
		"lts": "Krypton", "npm": "10.9.0", "modules": "137", "arch": "x64", "date": "2025-03-01", "security": false,
	}
	raw, _ := json.Marshal(sidecar)
	if err := os.WriteFile(filepath.Join(dir, ".yawps-node.json"), raw, 0644); err != nil {
		t.Fatal(err)
	}
	if err := platform.NewDefaultJunctionOps().Create(paths.EngineCurrentLink("node"), dir); err != nil {
		t.Fatal(err)
	}
}

func TestAppPkgmanCleanupWithoutNode(t *testing.T) {
	paths := platform.NewPaths(t.TempDir())
	store := platform.NewMemoryEnvStore()
	env := platform.NewEnvManager(store)
	reg := rt.NewRegistry(paths, env, platform.NewDefaultJunctionOps())
	tool := pkgman.NewTool(reg)
	app := NewApp(reg, nil, nil, nil, nil, tool)

	prefix := filepath.Join(t.TempDir(), "npm-prefix")
	state := pkgman.NewPkgmanState()
	npmState := pkgman.NewPkgmanManagerState()
	npmState.CurrentGlobalBinDir = prefix
	npmState.OwnedPathEntries = []string{prefix}
	state.Managers["npm"] = npmState
	state.Corepack.ShimsOwned = true
	state.Corepack.Enabled = true
	toolDir := paths.ToolDir("pkgman")
	if err := os.MkdirAll(toolDir, 0755); err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(state)
	if err := os.WriteFile(filepath.Join(toolDir, "state.json"), raw, 0644); err != nil {
		t.Fatal(err)
	}
	shims := filepath.Join(toolDir, "shims")
	store.UserPath = prefix + ";" + shims

	res, err := app.PkgmanCleanup(pkgman.PackageManagerCleanupOptions{ManagerID: "npm"})
	if err != nil {
		t.Fatalf("PkgmanCleanup without Node failed: %v", err)
	}
	if !res.StalePathRemoved || store.UserPath != "" {
		t.Fatalf("expected owned PATH/shims decoupled without Node, got %+v path=%q", res, store.UserPath)
	}
}

func TestAppPkgmanRPCs(t *testing.T) {
	paths := platform.NewPaths(t.TempDir())
	store := platform.NewMemoryEnvStore()
	env := platform.NewEnvManager(store)
	reg := rt.NewRegistry(paths, env, platform.NewDefaultJunctionOps())
	nodeEng := nodejs.NewEngine(paths, env, platform.NewDefaultJunctionOps())
	tool := pkgman.NewTool(reg)
	reg.RegisterEngine(nodeEng)
	tool.SetUserHomeDirForTesting(func() (string, error) { return t.TempDir(), nil })
	seedAppNode(t, paths)
	prefix := filepath.Join(t.TempDir(), "npm-prefix")
	tool.SetLookupEnvForTesting(func(key string) (string, bool) {
		if key == "NPM_CONFIG_PREFIX" {
			return prefix, true
		}
		return "", false
	})
	tool.SetLookPathForTesting(func(string) (string, error) { return "", errors.New("missing") })
	fake := &appPkgmanFake{}
	fake.fn = func(spec pkgman.CommandSpec) pkgman.CommandResult {
		line := strings.ToLower(spec.Name + " " + strings.Join(spec.Args, " "))
		switch {
		case strings.Contains(line, "ls -g --json"):
			return pkgman.CommandResult{Stdout: `{"dependencies":{"typescript":{"version":"5.4.0"}}}`}
		case strings.Contains(line, "outdated -g --json"):
			return pkgman.CommandResult{Stdout: `{"typescript":{"current":"5.4.0","latest":"5.6.0"}}`, ExitCode: 1, Err: errors.New("exit status 1")}
		case strings.HasSuffix(line, "--version"):
			return pkgman.CommandResult{Stdout: "10.9.0\n"}
		default:
			return pkgman.CommandResult{}
		}
	}
	tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
	tool.SetStreamRunnersForTesting(fake.Stream, fake.Stream)

	app := NewApp(reg, nil, nil, nodeEng, nil, tool)

	status, err := app.PkgmanGetStatus()
	if err != nil || status == nil || !status.DependencySatisfied || len(status.Managers) != 3 {
		t.Fatalf("unexpected PkgmanGetStatus: %+v err=%v", status, err)
	}
	settings, err := app.PkgmanGetSettings("npm")
	if err != nil || settings.ManagerID != "npm" {
		t.Fatalf("unexpected PkgmanGetSettings: %+v err=%v", settings, err)
	}
	if _, err := app.PkgmanSetSettings(map[string]interface{}{"managerId": "npm", "updates": map[string]interface{}{"registry": "https://example.invalid/"}}); err != nil {
		t.Fatalf("unexpected PkgmanSetSettings: %v", err)
	}
	if _, err := app.PkgmanUnsetSettings(map[string]interface{}{"managerId": "npm", "keys": []interface{}{"registry"}}); err != nil {
		t.Fatalf("unexpected PkgmanUnsetSettings: %v", err)
	}
	packages, err := app.PkgmanGetGlobalPackages("npm")
	if err != nil || len(packages) != 1 || packages[0].Name != "typescript" {
		t.Fatalf("unexpected PkgmanGetGlobalPackages: %+v err=%v", packages, err)
	}
	outdated, err := app.PkgmanCheckGlobalPackageUpdates("npm")
	if err != nil || len(outdated) != 1 || outdated[0].Latest != "5.6.0" {
		t.Fatalf("unexpected PkgmanCheckGlobalPackageUpdates: %+v err=%v", outdated, err)
	}
	installed, err := app.PkgmanInstallGlobalPackage(map[string]interface{}{
		"managerId": "npm", "packageName": "typescript",
	})
	if err != nil || installed == nil || !installed.Success {
		t.Fatalf("unexpected PkgmanInstallGlobalPackage: %+v err=%v", installed, err)
	}
	updated, err := app.PkgmanUpdateGlobalPackages(map[string]interface{}{"managerId": "npm", "all": true})
	if err != nil || updated == nil || !updated.Success {
		t.Fatalf("unexpected PkgmanUpdateGlobalPackages: %+v err=%v", updated, err)
	}
	rebuilt, err := app.PkgmanRebuildGlobalPackages(map[string]interface{}{"managerId": "npm", "names": []interface{}{"typescript"}})
	if err != nil || rebuilt == nil || !rebuilt.Success {
		t.Fatalf("unexpected PkgmanRebuildGlobalPackages: %+v err=%v", rebuilt, err)
	}
	removed, err := app.PkgmanRemoveGlobalPackages(map[string]interface{}{"managerId": "npm", "packageNames": []interface{}{"typescript"}})
	if err != nil || removed == nil || !removed.Success {
		t.Fatalf("unexpected PkgmanRemoveGlobalPackages: %+v err=%v", removed, err)
	}
	cache, err := app.PkgmanCleanCache(map[string]interface{}{"managerId": "npm", "action": "verify"})
	if err != nil || cache == nil || !cache.Success {
		t.Fatalf("unexpected PkgmanCleanCache: %+v err=%v", cache, err)
	}
	if ok, err := app.PkgmanToggleGlobalBinPath(map[string]interface{}{"managerId": "npm", "enable": true}); err != nil || !ok {
		t.Fatalf("unexpected PkgmanToggleGlobalBinPath enable: %v %v", ok, err)
	}
	if ok, err := app.PkgmanToggleGlobalBinPath(map[string]interface{}{"managerId": "npm", "enable": false, "force": true}); err != nil || !ok {
		t.Fatalf("unexpected PkgmanToggleGlobalBinPath disable: %v %v", ok, err)
	}
	beforePath := store.UserPath
	if _, err := app.PkgmanToggleGlobalBinPath(map[string]interface{}{"managerId": "npm"}); err == nil {
		t.Fatal("expected missing enable to fail closed")
	}
	if _, err := app.PkgmanToggleGlobalBinPath(map[string]interface{}{"managerId": "npm", "enable": "yes"}); err == nil {
		t.Fatal("expected non-boolean enable to fail closed")
	}
	if store.UserPath != beforePath {
		t.Fatalf("invalid enable must not mutate PATH, before=%q after=%q", beforePath, store.UserPath)
	}
	if _, err := app.PkgmanDismissDrift("npm"); err != nil {
		t.Fatalf("unexpected PkgmanDismissDrift: %v", err)
	}
	if corepack, err := app.PkgmanCorepackAction(map[string]interface{}{"action": "status"}); err != nil || corepack == nil || corepack.Source != "missing" {
		t.Fatalf("unexpected PkgmanCorepackAction status: %+v err=%v", corepack, err)
	}
	if _, err := app.PkgmanCorepackAction(map[string]interface{}{"action": "bogus"}); err == nil {
		t.Fatal("expected invalid Corepack action rejection")
	}
	cleanup, err := app.PkgmanCleanup(pkgman.PackageManagerCleanupOptions{ManagerID: "npm"})
	if err != nil || cleanup == nil || cleanup.ManagerID != "npm" {
		t.Fatalf("unexpected PkgmanCleanup: %+v err=%v", cleanup, err)
	}
	if _, err := app.PkgmanGetSettings("bun"); err == nil {
		t.Fatal("expected unsupported manager RPC error")
	}
}

func TestWorkspaceRegistersDartAndFlutterShadowingAndCleanup(t *testing.T) {
	paths := platform.NewPaths(t.TempDir())
	store := platform.NewMemoryEnvStore()
	store.Vars["PUB_CACHE"] = `D:\Shared\PubCache`
	store.Vars["FLUTTER_ROOT"] = `C:\legacy\flutter`
	env := platform.NewEnvManager(store)
	junctions := platform.NewDefaultJunctionOps()

	ws := buildWorkspace(paths, env, junctions)
	engines := ws.reg.Engines()
	gotIDs := make([]string, 0, len(engines))
	for _, e := range engines {
		gotIDs = append(gotIDs, e.ID())
	}
	wantIDs := []string{"php", "go", "node", "dart", "flutter"}
	if strings.Join(gotIDs, ",") != strings.Join(wantIDs, ",") {
		t.Fatalf("unexpected engine order %v, want %v", gotIDs, wantIDs)
	}

	// Seed installed Dart and Flutter, and put Flutter ahead of Dart on effective PATH.
	dartDir := filepath.Join(paths.EngineVersionsDir("dart"), "dart-3.11.2-x64")
	_ = os.MkdirAll(filepath.Join(dartDir, "bin"), 0755)
	_ = os.WriteFile(filepath.Join(dartDir, "bin", "dart.exe"), []byte("dart"), 0755)

	flutterDir := filepath.Join(paths.EngineVersionsDir("flutter"), "flutter-3.50.0-stable")
	_ = os.MkdirAll(filepath.Join(flutterDir, "bin"), 0755)
	_ = os.WriteFile(filepath.Join(flutterDir, "bin", "flutter.bat"), []byte("flutter"), 0755)
	_ = os.WriteFile(filepath.Join(flutterDir, "bin", "dart.bat"), []byte("dart.bat"), 0755)

	if _, err := ws.dart.Switch("3.11.2"); err != nil {
		t.Fatal(err)
	}
	if _, err := ws.flutter.Switch("3.50.0"); err != nil {
		t.Fatal(err)
	}

	// Switch("3.50.0") prepended Flutter ahead of Dart; verify Dart detects shadowing and Health warns.
	store.EffectivePathDirs = []string{ws.flutter.PathEntry(), ws.dart.PathEntry()}
	state := ws.reg.GetWorkspaceState()
	if state.Health.TotalEngines != 5 || state.Health.EnabledEngines != 5 || state.Health.ActiveEngines != 2 {
		t.Fatalf("unexpected health counters: %+v", state.Health)
	}
	if state.Health.PathWarnings == 0 {
		t.Fatalf("expected PathWarnings > 0 when flutter dart.bat precedes dart.exe: %+v", state.Health)
	}

	// FullCleanup(false) decouples junctions & PATH without mutating PUB_CACHE or FLUTTER_ROOT.
	cleanupRes, err := ws.reg.FullCleanup(false)
	if err != nil {
		t.Fatalf("FullCleanup(false) failed: %v", err)
	}
	if !cleanupRes.PathRemoved || !cleanupRes.JunctionRemoved {
		t.Fatalf("expected PATH and junctions removed, got %+v", cleanupRes)
	}
	if store.Vars["PUB_CACHE"] != `D:\Shared\PubCache` || store.Vars["FLUTTER_ROOT"] != `C:\legacy\flutter` {
		t.Fatalf("FullCleanup must preserve external PUB_CACHE and FLUTTER_ROOT, got %+v", store.Vars)
	}
	if ws.dart.GetCurrent() != nil || ws.flutter.GetCurrent() != nil {
		t.Fatal("expected dart and flutter junctions unlinked after FullCleanup")
	}
}
