package pkgman

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"yawps/pkg/platform"
	rt "yawps/pkg/runtime"
)

func setNpmPrefixEnv(tool *Tool, prefix string) {
	tool.SetLookupEnvForTesting(func(key string) (string, bool) {
		if key == "NPM_CONFIG_PREFIX" {
			return prefix, true
		}
		return "", false
	})
}

func TestToggleGlobalBinPathOwnedPreExistingAndForce(t *testing.T) {
	tool, paths, store, _ := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
	prefix := filepath.Join(t.TempDir(), "npm-prefix")
	setNpmPrefixEnv(tool, prefix)
	fake := npmFake()
	tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
	tool.SetStreamRunnersForTesting(fake.Stream, fake.Stream)

	changed, err := tool.npmManager().ToggleGlobalBinPath(true, false)
	if err != nil || !changed {
		t.Fatalf("enable failed: %v %v", changed, err)
	}
	if countUserPathEntry(store, prefix) != 1 {
		t.Fatalf("expected npm prefix in PATH, got %q", store.UserPath)
	}
	state := tool.loadState()
	if state.Managers["npm"] == nil || len(tool.stateManager(state, "npm").OwnedPathEntries) != 1 {
		t.Fatalf("expected owned npm PATH entry, got %+v", state.Managers["npm"])
	}

	changed, err = tool.npmManager().ToggleGlobalBinPath(false, false)
	if err != nil || !changed {
		t.Fatalf("disable owned failed: %v %v", changed, err)
	}
	if store.UserPath != "" {
		t.Fatalf("expected owned PATH removed, got %q", store.UserPath)
	}
	state = tool.loadState()
	if len(tool.stateManager(state, "npm").OwnedPathEntries) != 0 {
		t.Fatalf("expected owned state cleared, got %+v", tool.stateManager(state, "npm"))
	}

	store.UserPath = prefix
	if _, err := tool.npmManager().ToggleGlobalBinPath(false, false); err == nil || !strings.Contains(err.Error(), "pre-existing") {
		t.Fatalf("expected pre-existing confirmation error, got %v", err)
	}
	changed, err = tool.npmManager().ToggleGlobalBinPath(false, true)
	if err != nil || !changed {
		t.Fatalf("force disable failed: %v %v", changed, err)
	}
	if store.UserPath != "" {
		t.Fatalf("expected forced PATH removal, got %q", store.UserPath)
	}
}

func TestCleanupMatrixOwnedStalePreExistingShimsCachePurge(t *testing.T) {
	t.Run("owned and stale removed", func(t *testing.T) {
		tool, paths, store, _ := newPkgmanHarness(t)
		seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
		prefix := filepath.Join(t.TempDir(), "npm-prefix")
		stale := filepath.Join(t.TempDir(), "npm-old")
		setNpmPrefixEnv(tool, prefix)
		fake := npmFake()
		tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
		tool.SetStreamRunnersForTesting(fake.Stream, fake.Stream)

		state := NewPkgmanState()
		manager := tool.stateManager(state, "npm")
		manager.CurrentGlobalBinDir = prefix
		manager.OwnedPathEntries = []string{prefix, stale}
		if err := tool.saveState(state); err != nil {
			t.Fatal(err)
		}
		store.UserPath = prefix + ";" + stale

		result, err := tool.npmManager().Cleanup(PackageManagerCleanupOptions{}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if !result.Success || !result.PathRemoved || !result.StalePathRemoved || len(result.PreservedPathEntries) != 0 {
			t.Fatalf("unexpected owned cleanup result: %+v", result)
		}
		if len(result.DeletedPaths) != 2 || store.UserPath != "" {
			t.Fatalf("expected both owned paths removed, result=%+v path=%q", result, store.UserPath)
		}
		state = tool.loadState()
		if len(tool.stateManager(state, "npm").OwnedPathEntries) != 0 {
			t.Fatalf("expected cleanup to clear owned state, got %+v", tool.stateManager(state, "npm"))
		}

		second, err := tool.npmManager().Cleanup(PackageManagerCleanupOptions{}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if !second.Success || second.PathRemoved || second.StalePathRemoved || len(second.DeletedPaths) != 0 {
			t.Fatalf("expected idempotent cleanup, got %+v", second)
		}
	})

	t.Run("pre-existing preserved", func(t *testing.T) {
		tool, paths, store, _ := newPkgmanHarness(t)
		seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
		prefix := filepath.Join(t.TempDir(), "npm-prefix")
		setNpmPrefixEnv(tool, prefix)
		fake := npmFake()
		tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
		tool.SetStreamRunnersForTesting(fake.Stream, fake.Stream)
		store.UserPath = prefix

		result, err := tool.npmManager().Cleanup(PackageManagerCleanupOptions{}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if result.PathRemoved || len(result.PreservedPathEntries) != 1 || result.PreservedPathEntries[0] != prefix {
			t.Fatalf("expected pre-existing entry preserved, got %+v", result)
		}
		if store.UserPath != prefix {
			t.Fatalf("pre-existing PATH entry must not be removed, got %q", store.UserPath)
		}
	})

	t.Run("keep corepack shims", func(t *testing.T) {
		tool, paths, store, _ := newPkgmanHarness(t)
		seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
		prefix := filepath.Join(t.TempDir(), "npm-prefix")
		setNpmPrefixEnv(tool, prefix)
		fake := npmFake()
		tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
		tool.SetStreamRunnersForTesting(fake.Stream, fake.Stream)

		state := NewPkgmanState()
		state.Corepack.Enabled = true
		state.Corepack.ShimsOwned = true
		state.Corepack.ShimsDir = tool.ShimsDir()
		if err := tool.saveState(state); err != nil {
			t.Fatal(err)
		}
		store.UserPath = tool.ShimsDir()

		result, err := tool.npmManager().Cleanup(PackageManagerCleanupOptions{KeepCorepackShims: true}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if result.CorepackShimsRemoved || countUserPathEntry(store, tool.ShimsDir()) == 0 {
			t.Fatalf("expected KeepCorepackShims to preserve shims, got %+v path=%q", result, store.UserPath)
		}

		result, err = tool.npmManager().Cleanup(PackageManagerCleanupOptions{}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if !result.CorepackShimsRemoved || countUserPathEntry(store, tool.ShimsDir()) != 0 {
			t.Fatalf("expected shims removed, got %+v path=%q", result, store.UserPath)
		}
	})

	t.Run("cache and purge skip reserved", func(t *testing.T) {
		tool, paths, _, _ := newPkgmanHarness(t)
		seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
		prefix := filepath.Join(t.TempDir(), "npm-prefix")
		setNpmPrefixEnv(tool, prefix)
		fake := &fakeExecutor{}
		fake.setFunc(func(spec CommandSpec) CommandResult {
			line := strings.ToLower(commandLine(spec))
			switch {
			case strings.Contains(line, "ls -g --json"):
				return CommandResult{Stdout: `{"dependencies":{"npm":{"version":"10.9.0"},"typescript":{"version":"5.4.0"}}}`}
			case strings.Contains(line, "outdated -g --json"):
				return CommandResult{Stdout: `{}`}
			default:
				return CommandResult{}
			}
		})
		stream := &fakeExecutor{}
		tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
		tool.SetStreamRunnersForTesting(stream.Stream, stream.Stream)

		result, err := tool.npmManager().Cleanup(PackageManagerCleanupOptions{CleanCache: true, PurgePackages: true}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if !result.CacheCleaned || !result.PackagesPurged {
			t.Fatalf("expected cache/purge flags, got %+v", result)
		}
		if len(result.Skipped) != 1 || result.Skipped[0].Name != "npm" || result.Skipped[0].Code != PackageManagerSkipReservedPackage {
			t.Fatalf("expected reserved npm purge skip, got %+v", result.Skipped)
		}
		if !hasCall(stream.snapshot(), "cache clean --force") || !hasCall(stream.snapshot(), "uninstall -g typescript") {
			t.Fatalf("expected cache and purge commands, got %#v", stream.snapshot())
		}
		if specsHaveArg(stream.snapshot(), "npm") {
			t.Fatalf("purge must not remove reserved npm: %#v", stream.snapshot())
		}
	})
}

func TestCleanupPreservesOwnershipOnPathWriteFailure(t *testing.T) {
	tool, paths, store, _ := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
	prefix := filepath.Join(t.TempDir(), "npm-prefix")
	setNpmPrefixEnv(tool, prefix)
	tool.SetLookPathForTesting(func(string) (string, error) { return "", errors.New("missing") })
	fake := npmFake()
	tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
	tool.SetStreamRunnersForTesting(fake.Stream, fake.Stream)

	state := NewPkgmanState()
	manager := tool.stateManager(state, "npm")
	manager.CurrentGlobalBinDir = prefix
	manager.OwnedPathEntries = []string{prefix}
	state.Corepack.Enabled = true
	state.Corepack.ShimsOwned = true
	state.Corepack.ShimsDir = tool.ShimsDir()
	if err := tool.saveState(state); err != nil {
		t.Fatal(err)
	}
	store.UserPath = prefix + ";" + tool.ShimsDir()
	store.WriteErr = errors.New("access denied")

	pathRemoved, _, err := tool.Cleanup()
	if err != nil {
		t.Fatalf("cleanup should degrade on PATH write failure: %v", err)
	}
	if pathRemoved {
		t.Fatal("expected pathRemoved=false on PATH write failure")
	}
	state = tool.loadState()
	if len(tool.stateManager(state, "npm").OwnedPathEntries) != 1 || !state.Corepack.ShimsOwned {
		t.Fatalf("expected ownership retained after failed removal, got %+v", state)
	}

	store.WriteErr = nil
	pathRemoved, _, err = tool.Cleanup()
	if err != nil || !pathRemoved {
		t.Fatalf("cleanup retry failed: path=%v err=%v", pathRemoved, err)
	}
	state = tool.loadState()
	if len(tool.stateManager(state, "npm").OwnedPathEntries) != 0 || state.Corepack.ShimsOwned {
		t.Fatalf("expected ownership cleared after successful removal, got %+v", state)
	}
}

func TestCleanupWorksWithoutActiveNodeAndSkipsCachePurge(t *testing.T) {
	tool, _, store, _ := newPkgmanHarness(t)
	prefix := filepath.Join(t.TempDir(), "npm-prefix")
	state := NewPkgmanState()
	manager := tool.stateManager(state, "npm")
	manager.CurrentGlobalBinDir = prefix
	manager.OwnedPathEntries = []string{prefix}
	state.Corepack.Enabled = true
	state.Corepack.ShimsOwned = true
	state.Corepack.ShimsDir = tool.ShimsDir()
	if err := tool.saveState(state); err != nil {
		t.Fatal(err)
	}
	store.UserPath = prefix + ";" + tool.ShimsDir()

	res, err := tool.CleanupManager("npm", PackageManagerCleanupOptions{
		ManagerID:     "npm",
		CleanCache:    true,
		PurgePackages: true,
	}, nil)
	if err != nil {
		t.Fatalf("cleanup without Node should decouple PATH/shims: %v", err)
	}
	if res.PathRemoved || !res.StalePathRemoved || !res.CorepackShimsRemoved {
		t.Fatalf("expected stale PATH/shims decoupled without Node, got %+v", res)
	}
	if store.UserPath != "" {
		t.Fatalf("expected PATH entries removed, got %q", store.UserPath)
	}
	foundDependencySkip := false
	for _, skip := range res.Skipped {
		if skip.Code == PackageManagerSkipDependencyUnsatisfied {
			foundDependencySkip = true
		}
	}
	if !foundDependencySkip || res.CacheCleaned || res.PackagesPurged {
		t.Fatalf("expected cache/purge dependency skips, got %+v", res)
	}
}

func TestToolCleanupRemovesOwnedPathsShimsAndCollectsWarnings(t *testing.T) {
	tool, paths, store, _ := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
	prefix := filepath.Join(t.TempDir(), "npm-prefix")
	setNpmPrefixEnv(tool, prefix)
	tool.SetLookPathForTesting(func(string) (string, error) { return "", errors.New("missing") })
	fake := npmFake()
	tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
	tool.SetStreamRunnersForTesting(fake.Stream, fake.Stream)

	state := NewPkgmanState()
	manager := tool.stateManager(state, "npm")
	manager.CurrentGlobalBinDir = prefix
	manager.OwnedPathEntries = []string{prefix}
	state.Corepack.Enabled = true
	state.Corepack.ShimsOwned = true
	state.Corepack.ShimsDir = tool.ShimsDir()
	if err := tool.saveState(state); err != nil {
		t.Fatal(err)
	}
	store.UserPath = prefix + ";" + tool.ShimsDir()

	pathRemoved, envVarsRemoved, err := tool.Cleanup()
	if err != nil || !pathRemoved || !envVarsRemoved {
		t.Fatalf("Cleanup failed: path=%v env=%v err=%v", pathRemoved, envVarsRemoved, err)
	}
	if store.UserPath != "" {
		t.Fatalf("expected owned paths/shims removed, got %q", store.UserPath)
	}
	state = tool.loadState()
	if len(tool.stateManager(state, "npm").OwnedPathEntries) != 0 || state.Corepack.ShimsOwned {
		t.Fatalf("expected owned state cleared, got %+v", state)
	}

	// Pre-existing entries produce CleanupWarner warnings.
	store.UserPath = prefix
	pathRemoved, _, err = tool.Cleanup()
	if err != nil || !pathRemoved {
		t.Fatalf("warning cleanup failed: %v", err)
	}
	warnings := tool.CleanupWarnings()
	if len(warnings) != 1 || !strings.Contains(warnings[0], "preserved pre-existing PATH entry") {
		t.Fatalf("expected preserved PATH warning, got %v", warnings)
	}
	if store.UserPath != prefix {
		t.Fatalf("pre-existing path must remain, got %q", store.UserPath)
	}
}

func TestCleanupWarnsPreExistingManagerBinWithoutActiveNode(t *testing.T) {
	tool, _, store, _ := newPkgmanHarness(t)
	prefix := filepath.Join(t.TempDir(), "npm-prefix")
	setNpmPrefixEnv(tool, prefix)

	// Simulate the post-Node state that FullCleanup leaves behind: no current
	// junction, no manager-owned/current PATH entries, only the pre-existing
	// NPM_CONFIG_PREFIX entry in User PATH.
	if err := tool.saveState(NewPkgmanState()); err != nil {
		t.Fatal(err)
	}
	store.UserPath = prefix

	pathRemoved, envVarsRemoved, err := tool.Cleanup()
	if err != nil || !envVarsRemoved {
		t.Fatalf("cleanup should succeed without active Node: path=%v env=%v err=%v", pathRemoved, envVarsRemoved, err)
	}
	if !pathRemoved {
		t.Fatalf("expected pathRemoved=true when only a pre-existing entry remains, got %v", pathRemoved)
	}

	want := "preserved pre-existing PATH entry: " + prefix
	found := false
	for _, warning := range tool.CleanupWarnings() {
		if strings.Contains(warning, want) {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected warning %q without active Node, got %v", want, tool.CleanupWarnings())
	}
	if countUserPathEntry(store, prefix) != 1 {
		t.Fatalf("pre-existing npm prefix must remain in User PATH, got %q", store.UserPath)
	}
}

func TestRegistryFullCleanupPkgmanWarningsBeforeBaseDirPurge(t *testing.T) {
	tmp := t.TempDir()
	paths := platform.NewPaths(filepath.Join(tmp, "yawps"))
	store := platform.NewMemoryEnvStore()
	env := platform.NewEnvManager(store)
	reg := rt.NewRegistry(paths, env, platform.NewDefaultJunctionOps())
	tool := NewTool(reg)
	reg.RegisterTool(tool)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})

	preExisting := filepath.Join(t.TempDir(), "pre-existing-npm-prefix")
	owned := filepath.Join(t.TempDir(), "owned-npm-bin")
	setNpmPrefixEnv(tool, preExisting)
	shims := tool.ShimsDir()

	state := NewPkgmanState()
	manager := NewPkgmanManagerState()
	manager.CurrentGlobalBinDir = owned
	manager.OwnedPathEntries = []string{owned}
	state.Managers["npm"] = manager
	state.Corepack.Enabled = true
	state.Corepack.ShimsOwned = true
	state.Corepack.ShimsDir = shims
	toolDir := paths.ToolDir("pkgman")
	if err := os.MkdirAll(toolDir, 0755); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(toolDir, "state.json"), raw, 0644); err != nil {
		t.Fatal(err)
	}

	store.UserPath = strings.Join([]string{owned, shims, preExisting}, ";")
	result, err := reg.FullCleanup(true)
	if err != nil {
		t.Fatalf("FullCleanup(true) failed: %v", err)
	}
	if env.IsDirectoryInUserPath(owned) {
		t.Fatalf("expected owned manager PATH entry removed, got %q", store.UserPath)
	}
	if env.IsDirectoryInUserPath(shims) {
		t.Fatalf("expected owned Corepack shims PATH entry removed, got %q", store.UserPath)
	}
	if !env.IsDirectoryInUserPath(preExisting) {
		t.Fatalf("expected pre-existing PATH entry preserved, got %q", store.UserPath)
	}
	wantWarning := "preserved pre-existing PATH entry: " + preExisting
	foundWarning := false
	for _, warning := range result.Warnings {
		if strings.Contains(warning, wantWarning) {
			foundWarning = true
		}
	}
	if !foundWarning {
		t.Fatalf("expected preserved pre-existing warning before purge, got %v", result.Warnings)
	}
	if !result.BaseDirDeleted {
		t.Fatal("expected baseDir deleted with FullCleanup(true)")
	}
}

func TestEnableGlobalBinPathDoesNotAdoptPreExistingEntry(t *testing.T) {
	tool, paths, store, _ := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
	prefix := filepath.Join(t.TempDir(), "npm-prefix")
	setNpmPrefixEnv(tool, prefix)
	originalPath := strings.Join([]string{`C:\first`, prefix, `C:\last`}, ";")
	store.UserPath = originalPath

	changed, err := tool.npmManager().ToggleGlobalBinPath(true, false)
	if err != nil || !changed {
		t.Fatalf("enable on pre-existing entry failed: %v %v", changed, err)
	}
	if store.UserPath != originalPath {
		t.Fatalf("no-op enable must not rewrite PATH order, got %q want %q", store.UserPath, originalPath)
	}
	if countUserPathEntry(store, prefix) != 1 {
		t.Fatalf("expected pre-existing entry kept once, got %q", store.UserPath)
	}
	state := tool.loadState()
	if len(tool.stateManager(state, "npm").OwnedPathEntries) != 0 {
		t.Fatalf("pre-existing entry must not be adopted, got %+v", tool.stateManager(state, "npm"))
	}
	if got := tool.globalBinPathState("npm", prefix, state); got != GlobalBinPathPreExisting {
		t.Fatalf("expected pre-existing PATH state, got %q", got)
	}

	pathRemoved, _, err := tool.Cleanup()
	if err != nil || !pathRemoved {
		t.Fatalf("cleanup failed: path=%v err=%v", pathRemoved, err)
	}
	want := "preserved pre-existing PATH entry: " + prefix
	found := false
	for _, warning := range tool.CleanupWarnings() {
		if strings.Contains(warning, want) {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected preserved warning %q, got %v", want, tool.CleanupWarnings())
	}
	if countUserPathEntry(store, prefix) != 1 {
		t.Fatalf("cleanup must preserve the pre-existing entry, got %q", store.UserPath)
	}
}
