package pkgman

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestStateShapeAtomicMalformedRecoveryAndOwnership(t *testing.T) {
	tool, paths, store, _ := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})

	state := NewPkgmanState()
	manager := tool.stateManager(state, "npm")
	manager.CurrentGlobalBinDir = `C:\npm\bin`
	manager.OwnedPathEntries = []string{`C:\npm\bin`, `C:\npm\old`}
	manager.LastNodeAbi = "137"
	state.Corepack.Enabled = true
	state.Corepack.ShimsOwned = true
	state.Corepack.ShimsDir = tool.ShimsDir()
	state.Corepack.Provisioned["yarn"] = "4.5.0"
	if err := tool.saveState(state); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(tool.StatePath())
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]interface{}
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatal(err)
	}
	managers := fields["managers"].(map[string]interface{})
	npm := managers["npm"].(map[string]interface{})
	if npm["currentGlobalBinDir"] != `C:\npm\bin` {
		t.Fatalf("unexpected state shape: %#v", npm)
	}
	owned, ok := npm["ownedPathEntries"].([]interface{})
	if !ok || len(owned) != 2 {
		t.Fatalf("unexpected ownedPathEntries: %#v", npm["ownedPathEntries"])
	}
	corepack := fields["corepack"].(map[string]interface{})
	if corepack["shimsOwned"] != true {
		t.Fatalf("unexpected corepack state: %#v", corepack)
	}
	if _, ok := corepack["provisioned"].(map[string]interface{}); !ok {
		t.Fatalf("expected provisioned map, got %#v", corepack["provisioned"])
	}
	if _, err := os.Stat(tool.StatePath() + ".tmp"); !os.IsNotExist(err) {
		t.Fatal("expected atomic write to remove .tmp")
	}

	writeTestFile(t, tool.StatePath(), "{not json")
	recovered := tool.loadState()
	if recovered == nil || len(recovered.Managers) != 3 || recovered.Corepack.Provisioned == nil {
		t.Fatalf("expected malformed state to recover as empty normalized state, got %+v", recovered)
	}
	for _, id := range []string{"npm", "pnpm", "yarn"} {
		if recovered.Managers[id] == nil {
			t.Fatalf("expected normalized manager %s in recovered state", id)
		}
	}

	// Exact ownership: absent, pre-existing, yawps-owned, env expansion.
	store.UserPath = ""
	if got := tool.globalBinPathState("npm", `C:\npm\bin`, state); got != GlobalBinPathAbsent {
		t.Fatalf("expected absent, got %s", got)
	}
	store.UserPath = `C:\other;c:\NPM\BIN\`
	if got := tool.globalBinPathState("npm", `C:\npm\bin`, NewPkgmanState()); got != GlobalBinPathPreExisting {
		t.Fatalf("expected pre-existing, got %s", got)
	}
	if got := tool.globalBinPathState("npm", `C:\npm\bin`, state); got != GlobalBinPathYawpsOwned {
		t.Fatalf("expected yawps-owned, got %s", got)
	}

	t.Setenv("YAWPS_TEST_BIN", `C:\npm\bin`)
	expandedState := NewPkgmanState()
	expandedManager := tool.stateManager(expandedState, "npm")
	expandedManager.OwnedPathEntries = []string{`%YAWPS_TEST_BIN%`}
	if got := tool.globalBinPathState("npm", `C:\npm\bin`, expandedState); got != GlobalBinPathYawpsOwned {
		t.Fatalf("expected env-expanded yawps-owned state, got %s", got)
	}

	// Stale owned entries remain recorded until cleanup/status inspection.
	staleState := NewPkgmanState()
	staleManager := tool.stateManager(staleState, "npm")
	staleManager.OwnedPathEntries = []string{`C:\npm\bin`, `C:\npm\old`}
	if err := tool.saveState(staleState); err != nil {
		t.Fatal(err)
	}
	store.UserPath = `C:\npm\bin;C:\npm\old`
	stale := tool.staleOwnedPaths([]string{`C:\npm\bin`})
	if len(stale) != 1 || !strings.EqualFold(filepath.Clean(stale[0]), `C:\npm\old`) {
		t.Fatalf("expected stale owned entry retained, got %#v", stale)
	}

	if err := tool.removeOwnedPath("npm", `C:\npm\old`); err != nil {
		t.Fatal(err)
	}
	loaded := tool.loadState()
	if len(tool.stateManager(loaded, "npm").OwnedPathEntries) != 1 {
		t.Fatalf("expected stale owned entry removed from state, got %+v", tool.stateManager(loaded, "npm"))
	}
}

func TestGlobalBinPathStateExpandsUserPathVariables(t *testing.T) {
	tool, _, store, _ := newPkgmanHarness(t)
	prefix := filepath.Join(t.TempDir(), "npm-prefix")
	t.Setenv("YAWPS_TEST_BIN", prefix)
	store.UserPath = "%YAWPS_TEST_BIN%"

	state := tool.loadState()
	if got := tool.globalBinPathState("npm", prefix, state); got != GlobalBinPathPreExisting {
		t.Fatalf("expected env-expanded PATH entry to be pre-existing, got %s", got)
	}

	changed, err := tool.toggleGlobalBinPath("npm", prefix, true, false)
	if err != nil || !changed {
		t.Fatalf("toggle enable failed: %v %v", changed, err)
	}
	state = tool.loadState()
	if got := tool.globalBinPathState("npm", prefix, state); got != GlobalBinPathPreExisting {
		t.Fatalf("expected pre-existing entry to stay unowned after toggle, got %s", got)
	}
	if len(tool.stateManager(state, "npm").OwnedPathEntries) != 0 {
		t.Fatalf("pre-existing entry must not be adopted, got %+v", tool.stateManager(state, "npm"))
	}
	if store.UserPath != "%YAWPS_TEST_BIN%" {
		t.Fatalf("pre-existing no-op enable must not rewrite PATH, got %q", store.UserPath)
	}
	if !tool.pathContainsDir(prefix) {
		t.Fatalf("env-expanded PATH entry must remain present, got %q", store.UserPath)
	}

	exactState := NewPkgmanState()
	exactManager := tool.stateManager(exactState, "npm")
	exactManager.CurrentGlobalBinDir = `C:\npm\bin`
	exactManager.OwnedPathEntries = []string{`C:\npm\bin`}
	store.UserPath = `C:\npm\bin`
	if got := tool.globalBinPathState("npm", `C:\npm\bin`, exactState); got != GlobalBinPathYawpsOwned {
		t.Fatalf("expected exact owned PATH match, got %s", got)
	}
	for _, near := range []string{`C:\npm`, `C:\npm\bin-old`} {
		if got := tool.globalBinPathState("npm", near, exactState); got == GlobalBinPathYawpsOwned {
			t.Fatalf("near-match %q must not be treated as YAWPS-owned, got %s", near, got)
		}
	}
}

func TestConcurrentStateMutationsDoNotLoseManagers(t *testing.T) {
	tool, paths, _, _ := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{ABI: "137", CreateLink: true})

	var wg sync.WaitGroup
	for i := 0; i < 40; i++ {
		for _, id := range []string{"npm", "pnpm"} {
			wg.Add(1)
			go func(managerID string) {
				defer wg.Done()
				tool.recordABI(managerID)
			}(id)
		}
	}
	wg.Wait()

	state := tool.loadState()
	if tool.stateManager(state, "npm").LastNodeAbi != "137" || tool.stateManager(state, "pnpm").LastNodeAbi != "137" {
		t.Fatalf("concurrent state mutations lost ABIs: %+v", state.Managers)
	}
}

func TestDriftIsolationAndDismissal(t *testing.T) {
	tool, paths, _, _ := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{ABI: "137", CreateLink: true})
	fake := &fakeExecutor{}
	fake.setFunc(func(spec CommandSpec) CommandResult {
		line := strings.ToLower(commandLine(spec))
		switch {
		case strings.Contains(line, "ls -g --json"):
			return CommandResult{Stdout: `{"dependencies":{"typescript":{"version":"5.4.0"}}}`}
		case strings.Contains(line, "outdated -g --json"):
			return CommandResult{Stdout: `{"typescript":{"current":"5.4.0","latest":"5.6.0"}}`, ExitCode: 1}
		default:
			return CommandResult{}
		}
	})
	tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
	tool.SetStreamRunnersForTesting(fake.Stream, fake.Stream)

	state := NewPkgmanState()
	npmState := tool.stateManager(state, "npm")
	npmState.LastNodeAbi = "100"
	npmState.LastNodeVersion = "22.0.0"
	pnpmState := tool.stateManager(state, "pnpm")
	pnpmState.LastNodeAbi = "137"
	pnpmState.LastNodeVersion = "24.11.1"
	yarnState := tool.stateManager(state, "yarn")
	yarnState.LastNodeAbi = "100"
	yarnState.LastNodeVersion = "22.0.0"
	if err := tool.saveState(state); err != nil {
		t.Fatal(err)
	}

	npmDrift := tool.driftInfo("npm", 3)
	if npmDrift == nil || !npmDrift.HasDrift || npmDrift.Dismissed || npmDrift.LastNodeAbi != "100" ||
		npmDrift.CurrentNodeAbi != "137" || npmDrift.AffectedPackages != 3 {
		t.Fatalf("unexpected npm drift: %+v", npmDrift)
	}
	if pnpmDrift := tool.driftInfo("pnpm", 3); pnpmDrift != nil {
		t.Fatalf("expected no pnpm drift, got %+v", pnpmDrift)
	}

	dismissed, err := tool.DismissDrift("npm")
	if err != nil {
		t.Fatal(err)
	}
	if dismissed.Drift == nil || dismissed.Drift.HasDrift || !dismissed.Drift.Dismissed {
		t.Fatalf("expected dismissed npm drift from detailed status, got %+v", dismissed.Drift)
	}
	if dismissed.PackagesCount != 1 || dismissed.OutdatedCount != 1 {
		t.Fatalf("expected detailed package counts after dismissal, got %+v", dismissed)
	}
	npmDrift = tool.driftInfo("npm", 3)
	if npmDrift == nil || npmDrift.HasDrift || !npmDrift.Dismissed {
		t.Fatalf("expected dismissed npm drift, got %+v", npmDrift)
	}
	state = tool.loadState()
	if tool.stateManager(state, "npm").DismissedAbi != "137" {
		t.Fatalf("expected npm dismissedAbi, got %+v", tool.stateManager(state, "npm"))
	}
	if tool.stateManager(state, "pnpm").DismissedAbi != "" || tool.stateManager(state, "yarn").DismissedAbi != "" {
		t.Fatalf("dismissal must not suppress other managers: %+v", state.Managers)
	}
}
