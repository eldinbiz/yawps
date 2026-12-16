package pkgman

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func TestGetStatusAggregatesCountsOutdatedStalePathsAndDegradation(t *testing.T) {
	tool, paths, store, _ := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{ABI: "137", CreateLink: true})
	binDir := filepath.Join(t.TempDir(), "bin")
	makeExecutableFile(t, binDir, "pnpm.cmd")
	makeExecutableFile(t, binDir, "yarn.cmd")
	setManagerPath(t, tool, store, binDir)
	globalDir := filepath.Join(t.TempDir(), "yarn-global")
	seedGlobalPackage(t, globalDir, "typescript", "5.4.0")
	prefix := filepath.Join(t.TempDir(), "npm-prefix")
	stale := filepath.Join(t.TempDir(), "npm-old")
	setNpmPrefixEnv(tool, prefix)

	fake := &fakeExecutor{}
	fake.setFunc(func(spec CommandSpec) CommandResult {
		line := strings.ToLower(commandLine(spec))
		switch {
		case strings.Contains(line, "ls -g --json"):
			return CommandResult{Stdout: `{"dependencies":{"npm":{"version":"10.9.0"},"typescript":{"version":"5.4.0"}}}`}
		case strings.Contains(line, "outdated -g --json") && strings.Contains(line, "npm"):
			return CommandResult{Stdout: `{"typescript":{"current":"5.4.0","latest":"5.6.0"}}`, ExitCode: 1, Err: errors.New("exit status 1")}
		case strings.Contains(line, "list -g --json"):
			return CommandResult{Stdout: `[{"dependencies":{"typescript":{"version":"5.4.0"},"pnpm":{"version":"9.12.0"}}}]`}
		case strings.Contains(line, "outdated -g --json"):
			return CommandResult{Stdout: `{"typescript":{"current":"5.4.0","latest":"5.6.0"}}`, ExitCode: 1, Err: errors.New("exit status 1")}
		case strings.Contains(line, "pnpm") && strings.HasSuffix(line, "--version"):
			return CommandResult{Stdout: "9.12.0\n"}
		case strings.Contains(line, "bin -g"):
			return CommandResult{Stdout: `C:\pnpm\bin` + "\n"}
		case strings.Contains(line, "store path"):
			return CommandResult{Stdout: `C:\pnpm\store` + "\n"}
		case strings.Contains(line, "yarn") && strings.HasSuffix(line, "--version"):
			return CommandResult{Stdout: "1.22.22\n"}
		case strings.Contains(line, "global dir"):
			return CommandResult{Stdout: globalDir + "\n"}
		case strings.Contains(line, "global bin"):
			return CommandResult{Stdout: `C:\Yarn\bin` + "\n"}
		case strings.Contains(line, "cache dir"):
			return CommandResult{Stdout: `C:\Yarn\Cache` + "\n"}
		default:
			return CommandResult{}
		}
	})
	tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
	tool.SetStreamRunnersForTesting(fake.Stream, fake.Stream)
	tool.SetLookPathForTesting(func(name string) (string, error) {
		if name == "corepack" {
			return "", errors.New("missing")
		}
		path := filepath.Join(binDir, name+".cmd")
		if fileExists(path) {
			return path, nil
		}
		return "", errors.New("missing")
	})

	state := NewPkgmanState()
	manager := tool.stateManager(state, "npm")
	manager.CurrentGlobalBinDir = prefix
	manager.OwnedPathEntries = []string{prefix, stale}
	if err := tool.saveState(state); err != nil {
		t.Fatal(err)
	}
	store.UserPath = stale

	status, err := tool.GetStatus()
	if err != nil {
		t.Fatal(err)
	}
	if !status.DependencySatisfied || status.NodeAbi != "137" || status.NodeVersion != "24.11.1" {
		t.Fatalf("unexpected Node dependency/version: %+v", status)
	}
	if len(status.Managers) != 3 {
		t.Fatalf("expected 3 managers, got %+v", status.Managers)
	}
	npm := status.Managers[0]
	if npm.PackagesCount != 2 || npm.OutdatedCount != 1 || npm.GlobalBinPathState != GlobalBinPathAbsent {
		t.Fatalf("unexpected npm counts/state: %+v", npm)
	}
	pnpm := status.Managers[1]
	if pnpm.PackagesCount != 2 || pnpm.OutdatedCount != 1 || !pnpm.Available {
		t.Fatalf("unexpected pnpm counts: %+v", pnpm)
	}
	yarn := status.Managers[2]
	if !strings.Contains(yarn.OutdatedError, "yarn global upgrade") || yarn.OutdatedCount != 0 {
		t.Fatalf("expected Yarn Classic degraded outdated status, got %+v", yarn)
	}
	if len(status.StalePathEntries) != 1 || !strings.EqualFold(filepath.Clean(status.StalePathEntries[0]), filepath.Clean(stale)) {
		t.Fatalf("expected stale owned PATH entry, got %+v", status.StalePathEntries)
	}
	if status.Corepack.Available || status.Corepack.Source != "missing" {
		t.Fatalf("expected degraded missing Corepack, got %+v", status.Corepack)
	}
}

func TestGetManagerStatusDetailedEnrichesPackagesOutdatedAndDrift(t *testing.T) {
	tool, paths, _, _ := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{ABI: "137", CreateLink: true})
	prefix := filepath.Join(t.TempDir(), "npm-prefix")
	setNpmPrefixEnv(tool, prefix)

	fake := &fakeExecutor{}
	fake.setFunc(func(spec CommandSpec) CommandResult {
		line := strings.ToLower(commandLine(spec))
		switch {
		case strings.Contains(line, "ls -g --json"):
			return CommandResult{Stdout: `{"dependencies":{"npm":{"version":"10.9.0"},"typescript":{"version":"5.4.0"}}}`}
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
	if err := tool.saveState(state); err != nil {
		t.Fatal(err)
	}

	status, err := tool.GetManagerStatusDetailed("npm")
	if err != nil {
		t.Fatal(err)
	}
	if !status.Available || status.PackagesCount != 2 || status.OutdatedCount != 1 {
		t.Fatalf("expected enriched npm counts, got %+v", status)
	}
	if status.Drift == nil {
		t.Fatalf("expected npm ABI drift, got %+v", status)
	}
	if status.Drift.LastNodeAbi != "100" || status.Drift.CurrentNodeAbi != "137" {
		t.Fatalf("unexpected drift ABI: %+v", status.Drift)
	}
	if status.Drift.AffectedPackages != 2 {
		t.Fatalf("expected drift to track the package count, got %+v", status.Drift)
	}
}

func TestGetManagerStatusDetailedYarnModernSuppressesDrift(t *testing.T) {
	tool, paths, store, _ := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{ABI: "137", CreateLink: true})
	binDir := filepath.Join(t.TempDir(), "bin")
	makeExecutableFile(t, binDir, "yarn.cmd")
	setManagerPath(t, tool, store, binDir)

	fake := &fakeExecutor{}
	fake.setFunc(func(spec CommandSpec) CommandResult {
		line := strings.ToLower(commandLine(spec))
		switch {
		case strings.Contains(line, "yarn") && strings.HasSuffix(line, "--version"):
			return CommandResult{Stdout: "4.5.0\n"}
		case strings.Contains(line, "config get cachefolder"):
			return CommandResult{Stdout: `C:\Yarn\Berry\cache` + "\n"}
		default:
			return CommandResult{}
		}
	})
	tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
	tool.SetStreamRunnersForTesting(fake.Stream, fake.Stream)

	state := NewPkgmanState()
	yarnState := tool.stateManager(state, "yarn")
	yarnState.LastNodeAbi = "100"
	yarnState.LastNodeVersion = "22.0.0"
	if err := tool.saveState(state); err != nil {
		t.Fatal(err)
	}

	status, err := tool.GetManagerStatusDetailed("yarn")
	if err != nil {
		t.Fatal(err)
	}
	if status.Variant != "yarn-modern" {
		t.Fatalf("expected yarn-modern variant, got %+v", status)
	}
	if status.Drift != nil {
		t.Fatalf("expected Yarn Modern to suppress drift, got %+v", status.Drift)
	}
}
