package pkgman

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"yawps/pkg/platform"
)

func managerFake() *fakeExecutor {
	fake := &fakeExecutor{}
	fake.setFunc(func(spec CommandSpec) CommandResult {
		line := strings.ToLower(commandLine(spec))
		switch {
		case strings.Contains(line, "ls -g --json") || strings.Contains(line, "list -g --json"):
			return CommandResult{Stdout: `{"dependencies":{}}`}
		case strings.Contains(line, "outdated -g --json"):
			return CommandResult{Stdout: `{}`}
		case strings.Contains(line, "pnpm") && strings.HasSuffix(line, "--version"):
			return CommandResult{Stdout: "9.12.0\n"}
		case strings.Contains(line, "bin -g"):
			return CommandResult{Stdout: `C:\Users\tester\AppData\Local\pnpm\bin` + "\n"}
		case strings.Contains(line, "store path"):
			return CommandResult{Stdout: `C:\Users\tester\AppData\Local\pnpm\store` + "\n"}
		case strings.Contains(line, "yarn") && strings.HasSuffix(line, "--version"):
			return CommandResult{Stdout: "1.22.22\n"}
		case strings.Contains(line, "yarn global bin"):
			return CommandResult{Stdout: `C:\Users\tester\AppData\Local\Yarn\bin` + "\n"}
		case strings.Contains(line, "yarn cache dir"):
			return CommandResult{Stdout: `C:\Users\tester\AppData\Local\Yarn\Cache` + "\n"}
		case strings.Contains(line, "corepack") && strings.HasSuffix(line, "--version"):
			return CommandResult{Stdout: "0.31.0\n"}
		default:
			return CommandResult{Stdout: ""}
		}
	})
	return fake
}

func setManagerPath(t *testing.T, tool *Tool, store *platform.MemoryEnvStore, dir string) {
	t.Helper()
	store.EffectivePathDirs = []string{dir}
	tool.SetLookPathForTesting(func(name string) (string, error) {
		for _, ext := range []string{".cmd", ".exe", ".bat", ""} {
			path := filepath.Join(dir, name+ext)
			if fileExists(path) {
				return path, nil
			}
		}
		return "", fmt.Errorf("not found")
	})
}

func TestMutatingOperationsRequireNodeDependency(t *testing.T) {
	tool, _, _, _ := newPkgmanHarness(t)
	fake := &fakeExecutor{}
	stream := &fakeExecutor{}
	tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
	tool.SetStreamRunnersForTesting(stream.Stream, stream.Stream)

	if _, err := tool.npmManager().InstallGlobalPackage("typescript", "", nil); err == nil {
		t.Fatal("expected npm install to fail without active Node")
	}
	if _, err := tool.pnpmManager().CleanCache("status", nil); err == nil {
		t.Fatal("expected pnpm cache mutation to fail without active Node")
	}
	if _, err := tool.CorepackAction("enable", "", ""); err == nil {
		t.Fatal("expected Corepack enable to fail without active Node")
	}
	if len(stream.snapshot()) != 0 || len(fake.snapshot()) != 0 {
		t.Fatalf("dependency gate must refuse before spawning processes: stream=%#v exec=%#v", stream.snapshot(), fake.snapshot())
	}

	// Read-only status remains degraded, not an error.
	if status, err := tool.GetStatus(); err != nil || status.DependencySatisfied {
		t.Fatalf("read-only status should degrade without Node: status=%+v err=%v", status, err)
	}
}

func TestDisabledCorepackShimMutationsRefuse(t *testing.T) {
	tool, paths, _, _ := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
	makeExecutableFile(t, tool.ShimsDir(), "pnpm.cmd")
	fake := managerFake()
	stream := &fakeExecutor{}
	tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
	tool.SetStreamRunnersForTesting(stream.Stream, stream.Stream)

	status, err := tool.pnpmManager().GetStatus()
	if err != nil || status.Available || status.Source != "corepack-disabled" {
		t.Fatalf("expected corepack-disabled pnpm, got %+v err=%v", status, err)
	}
	if _, err := tool.pnpmManager().InstallGlobalPackage("typescript", "", nil); err == nil {
		t.Fatal("expected disabled-shim pnpm install refusal")
	}
	if _, err := tool.pnpmManager().SetSettings(map[string]string{"registry": "https://example/"}); err == nil {
		t.Fatal("expected disabled-shim pnpm settings refusal")
	}
	if _, err := tool.pnpmManager().ToggleGlobalBinPath(true, false); err == nil {
		t.Fatal("expected disabled-shim pnpm PATH toggle refusal")
	}
	if _, err := tool.pnpmManager().CleanCache("status", nil); err == nil {
		t.Fatal("expected disabled-shim pnpm cache refusal")
	}
	if len(stream.snapshot()) != 0 {
		t.Fatalf("disabled shims must not run manager commands: %#v", stream.snapshot())
	}
}

func TestToolSummaryUsesDefaultNpmManager(t *testing.T) {
	tool, paths, _, _ := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{ABI: "137", NPMVersion: "10.9.0", CreateLink: true})
	fake := managerFake()
	tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
	tool.SetStreamRunnersForTesting(fake.Stream, fake.Stream)

	summary := tool.Summary(nil)
	if summary.ID != "pkgman" || summary.DisplayName != "Node Package Managers" ||
		summary.DependsOnEngine != "node" || !summary.DependencySatisfied ||
		!summary.Installed || summary.Version != "10.9.0" || !summary.Enabled {
		t.Fatalf("unexpected pkgman summary: %+v", summary)
	}
}

func TestToolContractAndFreshRunnerStatus(t *testing.T) {
	tool, _, _, _ := newPkgmanHarness(t)
	fake := &fakeExecutor{}
	tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
	tool.SetStreamRunnersForTesting(fake.Stream, fake.Stream)
	if tool.ID() != "pkgman" || tool.DisplayName() != "Node Package Managers" || tool.DependsOnEngine() != "node" {
		t.Fatalf("unexpected tool identity: %s %s %s", tool.ID(), tool.DisplayName(), tool.DependsOnEngine())
	}

	status, err := tool.GetStatus()
	if err != nil {
		t.Fatalf("GetStatus failed: %v", err)
	}
	if status.DependencySatisfied {
		t.Fatal("expected unsatisfied Node dependency on a fresh runner")
	}
	if len(status.Managers) != 3 {
		t.Fatalf("expected npm/pnpm/yarn managers, got %+v", status.Managers)
	}
	for i, id := range []string{"npm", "pnpm", "yarn"} {
		if status.Managers[i].ID != id || status.Managers[i].Available {
			t.Fatalf("expected unavailable manager %s, got %+v", id, status.Managers[i])
		}
	}
	if status.Corepack.Available || status.Corepack.Source != "missing" {
		t.Fatalf("expected missing Corepack on fresh runner, got %+v", status.Corepack)
	}
}

func TestManagerDetectionMatrix(t *testing.T) {
	t.Run("npm bundled and pnpm path", func(t *testing.T) {
		tool, paths, store, _ := newPkgmanHarness(t)
		seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{ABI: "137", NPMVersion: "10.9.0", LTS: "Krypton", CreateLink: true})
		binDir := filepath.Join(t.TempDir(), "bin")
		makeExecutableFile(t, binDir, "pnpm.cmd")
		setManagerPath(t, tool, store, binDir)
		fake := managerFake()
		tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
		tool.SetStreamRunnersForTesting(fake.Stream, fake.Stream)

		status, err := tool.GetStatus()
		if err != nil {
			t.Fatal(err)
		}
		if !status.DependencySatisfied || status.NodeVersion != "24.11.1" || status.NodeAbi != "137" {
			t.Fatalf("unexpected Node status: %+v", status)
		}
		npm := status.Managers[0]
		if !npm.Available || npm.Source != "bundled" || npm.Variant != "npm" || npm.Version != "10.9.0" ||
			!npm.Capabilities.BundledWithNode || !npm.Capabilities.CacheVerify || npm.Capabilities.ManagesNode {
			t.Fatalf("unexpected npm status: %+v", npm)
		}
		pnpm := status.Managers[1]
		if !pnpm.Available || pnpm.Source != "path" || pnpm.Variant != "pnpm" || pnpm.Version != "9.12.0" {
			t.Fatalf("unexpected pnpm status: %+v", pnpm)
		}
		if pnpm.GlobalBinDir == pnpm.Home {
			t.Fatalf("PNPM_HOME must not be used as the PATH entry: %+v", pnpm)
		}
		if pnpm.GlobalBinDir != `C:\Users\tester\AppData\Local\pnpm\bin` || pnpm.CacheDir != `C:\Users\tester\AppData\Local\pnpm\store` {
			t.Fatalf("unexpected pnpm paths: %+v", pnpm)
		}
		if !pnpm.Capabilities.ManagesNode || !pnpm.Capabilities.CachePrune || !pnpm.Capabilities.CacheStatus ||
			pnpm.Capabilities.CacheClean || pnpm.Capabilities.CacheVerify {
			t.Fatalf("unexpected pnpm capabilities: %+v", pnpm.Capabilities)
		}
		foundRuntimeWarning := false
		for _, note := range pnpm.Notes {
			if strings.Contains(note, "pnpm runtime") {
				foundRuntimeWarning = true
			}
		}
		if !foundRuntimeWarning {
			t.Fatalf("expected pnpm runtime warning, got %v", pnpm.Notes)
		}
		if status.Managers[2].Available || status.Managers[2].Source != "missing" {
			t.Fatalf("expected missing yarn, got %+v", status.Managers[2])
		}
	})

	t.Run("yarn classic", func(t *testing.T) {
		tool, paths, store, _ := newPkgmanHarness(t)
		seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
		binDir := filepath.Join(t.TempDir(), "bin")
		makeExecutableFile(t, binDir, "yarn.cmd")
		setManagerPath(t, tool, store, binDir)
		fake := managerFake()
		tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
		tool.SetStreamRunnersForTesting(fake.Stream, fake.Stream)

		status, err := tool.GetStatus()
		if err != nil {
			t.Fatal(err)
		}
		yarn := status.Managers[2]
		if yarn.Variant != "yarn-classic" || !yarn.Available || yarn.Source != "path" || yarn.Version != "1.22.22" {
			t.Fatalf("unexpected Yarn Classic status: %+v", yarn)
		}
		if yarn.Capabilities.OutdatedCheck || !yarn.Capabilities.GlobalPackages || yarn.Capabilities.ProjectLocalOnly ||
			!yarn.Capabilities.CacheClean || !yarn.Capabilities.CacheStatus {
			t.Fatalf("unexpected Yarn Classic capabilities: %+v", yarn.Capabilities)
		}
		if yarn.Capabilities.CacheKind != "yarn-classic" || yarn.Capabilities.SettingsMode != "readonly" {
			t.Fatalf("unexpected Yarn Classic capability values: %+v", yarn.Capabilities)
		}
		if !strings.Contains(yarn.OutdatedError, "yarn global upgrade") {
			t.Fatalf("expected Yarn Classic outdated guidance, got %q", yarn.OutdatedError)
		}
	})

	t.Run("yarn modern", func(t *testing.T) {
		tool, paths, store, _ := newPkgmanHarness(t)
		seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
		binDir := filepath.Join(t.TempDir(), "bin")
		makeExecutableFile(t, binDir, "yarn.cmd")
		setManagerPath(t, tool, store, binDir)
		fake := managerFake()
		fake.setFunc(func(spec CommandSpec) CommandResult {
			line := strings.ToLower(commandLine(spec))
			switch {
			case strings.Contains(line, "yarn") && strings.HasSuffix(line, "--version"):
				return CommandResult{Stdout: "4.5.0\n"}
			case strings.Contains(line, "config get cachefolder"):
				return CommandResult{Stdout: `C:\Users\tester\AppData\Local\Yarn\Berry\cache` + "\n"}
			case strings.Contains(line, "ls -g --json"):
				return CommandResult{Stdout: `{"dependencies":{}}`}
			case strings.Contains(line, "outdated -g --json"):
				return CommandResult{Stdout: `{}`}
			default:
				return CommandResult{}
			}
		})
		tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
		tool.SetStreamRunnersForTesting(fake.Stream, fake.Stream)

		status, err := tool.GetStatus()
		if err != nil {
			t.Fatal(err)
		}
		if hasCall(fake.snapshot(), "cache dir") {
			t.Fatalf("Yarn Modern detection must not call yarn cache dir: %#v", fake.snapshot())
		}
		yarn := status.Managers[2]
		if yarn.Variant != "yarn-modern" || !yarn.Available || yarn.Source != "path" {
			t.Fatalf("unexpected Yarn Modern status: %+v", yarn)
		}
		if !yarn.Capabilities.ProjectLocalOnly || yarn.Capabilities.GlobalPackages || yarn.Capabilities.OutdatedCheck ||
			yarn.Capabilities.VersionProvisioning != "corepack" || yarn.Capabilities.CacheKind != "yarn-modern" {
			t.Fatalf("unexpected Yarn Modern capabilities: %+v", yarn.Capabilities)
		}
		if yarn.GlobalBinDir != "" || yarn.GlobalBinPathState != GlobalBinPathAbsent {
			t.Fatalf("Yarn Modern must not expose a global bin: %+v", yarn)
		}
		if !strings.Contains(yarn.OutdatedError, "yarn dlx") {
			t.Fatalf("expected Yarn Modern guidance, got %q", yarn.OutdatedError)
		}
	})

	t.Run("corepack-disabled shim and conflict", func(t *testing.T) {
		tool, paths, store, _ := newPkgmanHarness(t)
		seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
		shims := tool.ShimsDir()
		makeExecutableFile(t, shims, "pnpm.cmd")
		store.EffectivePathDirs = nil
		tool.SetLookPathForTesting(func(string) (string, error) { return "", fmt.Errorf("not found") })
		fake := managerFake()
		tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
		tool.SetStreamRunnersForTesting(fake.Stream, fake.Stream)

		status, err := tool.GetStatus()
		if err != nil {
			t.Fatal(err)
		}
		pnpm := status.Managers[1]
		if pnpm.Available || pnpm.Source != "corepack-disabled" {
			t.Fatalf("expected corepack-disabled pnpm, got %+v", pnpm)
		}

		// Add a PATH pnpm alongside the shim to surface a conflict.
		binDir := filepath.Join(t.TempDir(), "bin")
		makeExecutableFile(t, binDir, "pnpm.cmd")
		setManagerPath(t, tool, store, binDir)
		status, err = tool.GetStatus()
		if err != nil {
			t.Fatal(err)
		}
		pnpm = status.Managers[1]
		if len(pnpm.ShadowedPaths) == 0 || pnpm.ConflictMessage == "" {
			t.Fatalf("expected shadowed/conflict reporting, got %+v", pnpm)
		}
		if len(status.Conflicts) == 0 {
			t.Fatalf("expected tool-level conflict, got %+v", status)
		}
	})
}

func TestManagerCandidatesCollapseSameDirectoryLaunchers(t *testing.T) {
	assertNoConflict := func(t *testing.T, tool *Tool, managerID string) {
		t.Helper()
		status, err := tool.detectManagerStatus(managerID)
		if err != nil {
			t.Fatal(err)
		}
		if len(status.ShadowedPaths) != 0 || status.ConflictMessage != "" {
			t.Fatalf("%s same-directory launchers must not conflict: %+v", managerID, status)
		}
		full, err := tool.GetStatus()
		if err != nil {
			t.Fatal(err)
		}
		if len(full.Conflicts) != 0 {
			t.Fatalf("%s same-directory launchers must not raise tool conflicts: %+v", managerID, full.Conflicts)
		}
		if full.Corepack.ConflictMessage != "" {
			t.Fatalf("%s same-directory launchers must not raise Corepack conflicts: %+v", managerID, full.Corepack)
		}
	}

	t.Run("pnpm cmd and ps1 in one PATH directory", func(t *testing.T) {
		tool, _, store, _ := newPkgmanHarness(t)
		binDir := filepath.Join(t.TempDir(), "bin")
		makeExecutableFile(t, binDir, "pnpm.cmd")
		makeExecutableFile(t, binDir, "pnpm.ps1")
		setManagerPath(t, tool, store, binDir)
		fake := managerFake()
		tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
		tool.SetStreamRunnersForTesting(fake.Stream, fake.Stream)

		candidates := tool.managerCandidates("pnpm")
		if len(candidates) != 1 || !strings.HasSuffix(strings.ToLower(candidates[0].Path), "pnpm.cmd") {
			t.Fatalf("expected a single .cmd candidate, got %#v", candidates)
		}
		assertNoConflict(t, tool, "pnpm")
	})

	t.Run("yarn cmd and ps1 in one PATH directory", func(t *testing.T) {
		tool, _, store, _ := newPkgmanHarness(t)
		binDir := filepath.Join(t.TempDir(), "bin")
		makeExecutableFile(t, binDir, "yarn.cmd")
		makeExecutableFile(t, binDir, "yarn.ps1")
		setManagerPath(t, tool, store, binDir)
		fake := managerFake()
		tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
		tool.SetStreamRunnersForTesting(fake.Stream, fake.Stream)

		candidates := tool.managerCandidates("yarn")
		if len(candidates) != 1 || !strings.HasSuffix(strings.ToLower(candidates[0].Path), "yarn.cmd") {
			t.Fatalf("expected a single .cmd candidate, got %#v", candidates)
		}
		assertNoConflict(t, tool, "yarn")
	})

	t.Run("corepack shim cmd and ps1 in one directory", func(t *testing.T) {
		tool, _, store, _ := newPkgmanHarness(t)
		makeExecutableFile(t, tool.ShimsDir(), "pnpm.cmd")
		makeExecutableFile(t, tool.ShimsDir(), "pnpm.ps1")
		store.EffectivePathDirs = []string{tool.ShimsDir()}
		tool.SetLookPathForTesting(func(name string) (string, error) {
			path := filepath.Join(tool.ShimsDir(), name+".cmd")
			if fileExists(path) {
				return path, nil
			}
			return "", fmt.Errorf("not found")
		})
		fake := managerFake()
		tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
		tool.SetStreamRunnersForTesting(fake.Stream, fake.Stream)

		candidates := tool.managerCandidates("pnpm")
		if len(candidates) != 1 || candidates[0].Source != "corepack" {
			t.Fatalf("expected a single corepack shim candidate, got %#v", candidates)
		}
		assertNoConflict(t, tool, "pnpm")
	})
}
