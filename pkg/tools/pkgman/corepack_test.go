package pkgman

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"yawps/pkg/platform"
)

func corepackFake() *fakeExecutor {
	fake := &fakeExecutor{}
	fake.setFunc(func(spec CommandSpec) CommandResult {
		line := strings.ToLower(commandLine(spec))
		switch {
		case strings.HasSuffix(line, "--version") && strings.Contains(line, "yarn"):
			return CommandResult{Stdout: "4.5.0\n"}
		case strings.HasSuffix(line, "--version") && strings.Contains(line, "pnpm"):
			return CommandResult{Stdout: "9.12.0\n"}
		case strings.HasSuffix(line, "--version"):
			return CommandResult{Stdout: "0.31.0\n"}
		case strings.Contains(line, "enable") || strings.Contains(line, "disable") ||
			strings.Contains(line, "install -g") || strings.Contains(line, "cache clean"):
			return CommandResult{Stdout: "ok\n"}
		default:
			return CommandResult{}
		}
	})
	return fake
}

func managerDetectFake() *fakeExecutor {
	fake := &fakeExecutor{}
	fake.setFunc(func(spec CommandSpec) CommandResult {
		line := strings.ToLower(commandLine(spec))
		switch {
		case strings.Contains(line, "ls -g --json") || strings.Contains(line, "list -g --json"):
			return CommandResult{Stdout: `{"dependencies":{}}`}
		case strings.Contains(line, "outdated -g --json"):
			return CommandResult{Stdout: `{}`}
		case strings.Contains(line, "yarn") && strings.HasSuffix(line, "--version"):
			return CommandResult{Stdout: "4.5.0\n"}
		case strings.Contains(line, "pnpm") && strings.HasSuffix(line, "--version"):
			return CommandResult{Stdout: "9.12.0\n"}
		case strings.Contains(line, "bin -g"):
			return CommandResult{Stdout: `C:\pnpm\bin` + "\n"}
		case strings.Contains(line, "store path"):
			return CommandResult{Stdout: `C:\pnpm\store` + "\n"}
		case strings.Contains(line, "config get cachefolder"):
			return CommandResult{Stdout: `C:\Yarn\Berry\cache` + "\n"}
		default:
			return CommandResult{}
		}
	})
	return fake
}

func TestCorepackResolverBranches(t *testing.T) {
	t.Run("bundled", func(t *testing.T) {
		tool, paths, _, _ := newPkgmanHarness(t)
		versionDir := seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
		writeTestFile(t, filepath.Join(versionDir, "corepack.cmd"), "corepack")
		corepack := corepackFake()
		manager := managerDetectFake()
		tool.SetCommandRunnersForTesting(manager.Run, corepack.Run)
		tool.SetStreamRunnersForTesting(manager.Stream, corepack.Stream)
		status := tool.corepackStatus()
		if !status.Available || status.Source != "bundled" || status.Version != "0.31.0" {
			t.Fatalf("unexpected bundled Corepack status: %+v", status)
		}
	})

	t.Run("npm prefix", func(t *testing.T) {
		tool, paths, _, _ := newPkgmanHarness(t)
		seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
		prefix := filepath.Join(t.TempDir(), "npm-prefix")
		writeTestFile(t, filepath.Join(prefix, "corepack.cmd"), "corepack")
		tool.SetLookupEnvForTesting(func(key string) (string, bool) {
			if key == "NPM_CONFIG_PREFIX" {
				return prefix, true
			}
			return "", false
		})
		corepack := corepackFake()
		tool.SetCommandRunnersForTesting(managerDetectFake().Run, corepack.Run)
		tool.SetStreamRunnersForTesting(managerDetectFake().Stream, corepack.Stream)
		status := tool.corepackStatus()
		if !status.Available || status.Source != "npm" {
			t.Fatalf("expected npm-prefix Corepack source, got %+v", status)
		}
	})

	t.Run("path", func(t *testing.T) {
		tool, paths, store, _ := newPkgmanHarness(t)
		seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
		binDir := filepath.Join(t.TempDir(), "bin")
		makeExecutableFile(t, binDir, "corepack.cmd")
		setManagerPath(t, tool, store, binDir)
		corepack := corepackFake()
		tool.SetCommandRunnersForTesting(managerDetectFake().Run, corepack.Run)
		tool.SetStreamRunnersForTesting(managerDetectFake().Stream, corepack.Stream)
		status := tool.corepackStatus()
		if !status.Available || status.Source != "path" {
			t.Fatalf("expected PATH Corepack source, got %+v", status)
		}
	})

	t.Run("missing", func(t *testing.T) {
		tool, paths, _, _ := newPkgmanHarness(t)
		seedNodeCurrent(t, paths, "node-v26.15.0-win-x64", nodeSeedOptions{CreateLink: true})
		tool.SetLookPathForTesting(func(string) (string, error) { return "", errors.New("missing") })
		status := tool.corepackStatus()
		if status.Available || status.Source != "missing" {
			t.Fatalf("expected missing Corepack, got %+v", status)
		}
	})
}

func TestCorepackInstallBootstrapValidateAndFailure(t *testing.T) {
	t.Run("bootstrap absent", func(t *testing.T) {
		tool, paths, _, _ := newPkgmanHarness(t)
		seedNodeCurrent(t, paths, "node-v26.15.0-win-x64", nodeSeedOptions{CreateLink: true})
		prefix := filepath.Join(t.TempDir(), "bootstrap-prefix")
		corepackPath := filepath.Join(prefix, "corepack.cmd")
		tool.SetLookupEnvForTesting(func(key string) (string, bool) {
			if key == "NPM_CONFIG_PREFIX" {
				return prefix, true
			}
			return "", false
		})
		tool.SetLookPathForTesting(func(string) (string, error) { return "", errors.New("missing") })
		corepack := corepackFake()
		manager := managerDetectFake()
		manager.setFunc(func(spec CommandSpec) CommandResult {
			line := strings.ToLower(commandLine(spec))
			if strings.Contains(line, "install -g corepack@latest") {
				writeTestFile(t, corepackPath, "corepack")
				return CommandResult{Stdout: "installed\n"}
			}
			return managerDetectFake().Run(spec)
		})
		tool.SetCommandRunnersForTesting(manager.Run, corepack.Run)
		tool.SetStreamRunnersForTesting(manager.Stream, corepack.Stream)

		status, err := tool.CorepackAction("install", "", "")
		if err != nil {
			t.Fatalf("bootstrap install failed: %v", err)
		}
		if !status.Available || status.Source != "npm" {
			t.Fatalf("expected npm Corepack after bootstrap, got %+v", status)
		}
		if !hasCall(manager.snapshot(), "install -g corepack@latest") {
			t.Fatalf("expected npm bootstrap command, got %#v", manager.snapshot())
		}
		if state := tool.loadState(); state.Corepack.LastAction != "install" {
			t.Fatalf("expected install state, got %+v", state.Corepack)
		}
	})

	t.Run("already present validates only", func(t *testing.T) {
		tool, paths, _, _ := newPkgmanHarness(t)
		seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
		writeTestFile(t, filepath.Join(paths.EngineCurrentLink("node"), "corepack.cmd"), "corepack")
		corepack := corepackFake()
		manager := managerDetectFake()
		tool.SetCommandRunnersForTesting(manager.Run, corepack.Run)
		tool.SetStreamRunnersForTesting(manager.Stream, corepack.Stream)
		if _, err := tool.CorepackAction("install", "", ""); err != nil {
			t.Fatal(err)
		}
		if hasCall(manager.snapshot(), "corepack@latest") {
			t.Fatalf("already-present install must not reinstall: %#v", manager.snapshot())
		}
		if !hasCall(corepack.snapshot(), "--version") {
			t.Fatalf("expected corepack --version validation, got %#v", corepack.snapshot())
		}
	})

	t.Run("bootstrap failure", func(t *testing.T) {
		tool, paths, _, _ := newPkgmanHarness(t)
		seedNodeCurrent(t, paths, "node-v26.15.0-win-x64", nodeSeedOptions{CreateLink: true})
		tool.SetLookPathForTesting(func(string) (string, error) { return "", errors.New("missing") })
		manager := managerDetectFake()
		manager.setFunc(func(spec CommandSpec) CommandResult {
			if strings.Contains(strings.ToLower(commandLine(spec)), "install -g corepack@latest") {
				return CommandResult{Stdout: "network failed", Stderr: "network failed", Err: errors.New("exit status 1")}
			}
			return CommandResult{}
		})
		tool.SetCommandRunnersForTesting(manager.Run, corepackFake().Run)
		tool.SetStreamRunnersForTesting(manager.Stream, corepackFake().Stream)
		if _, err := tool.CorepackAction("install", "", ""); err == nil || !strings.Contains(err.Error(), "bootstrap") {
			t.Fatalf("expected bootstrap failure, got %v", err)
		}
	})
}

func TestCorepackEnableDisableSetVersionAndCache(t *testing.T) {
	tool, paths, store, _ := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
	writeTestFile(t, filepath.Join(paths.EngineCurrentLink("node"), "corepack.cmd"), "corepack")
	corepack := corepackFake()
	manager := managerDetectFake()
	tool.SetCommandRunnersForTesting(manager.Run, corepack.Run)
	tool.SetStreamRunnersForTesting(manager.Stream, corepack.Stream)

	enabled, err := tool.CorepackAction("enable", "", "")
	if err != nil || !enabled.Enabled || !enabled.IsShimsInPath {
		t.Fatalf("enable failed: %+v err=%v", enabled, err)
	}
	if countUserPathEntry(store, tool.ShimsDir()) != 1 {
		t.Fatalf("expected one shims PATH entry, got %q", store.UserPath)
	}
	state := tool.loadState()
	if !state.Corepack.ShimsOwned || !state.Corepack.Enabled {
		t.Fatalf("unexpected enabled Corepack state: %+v", state.Corepack)
	}
	if !hasCall(corepack.snapshot(), "enable --install-directory") {
		t.Fatalf("expected corepack enable --install-directory, got %#v", corepack.snapshot())
	}

	disabled, err := tool.CorepackAction("disable", "", "")
	if err != nil || disabled.Enabled || disabled.IsShimsInPath {
		t.Fatalf("disable failed: %+v err=%v", disabled, err)
	}
	state = tool.loadState()
	if state.Corepack.ShimsOwned || state.Corepack.Enabled {
		t.Fatalf("unexpected disabled Corepack state: %+v", state.Corepack)
	}

	setStatus, err := tool.CorepackAction("set-version", "yarn", "4.5.0")
	if err != nil {
		t.Fatalf("set-version failed: %v", err)
	}
	if !hasCall(corepack.snapshot(), "install -g yarn@4.5.0") {
		t.Fatalf("expected corepack install -g, got %#v", corepack.snapshot())
	}
	primingFound := false
	for _, spec := range callsContaining(corepack.snapshot(), "yarn", "--version") {
		if spec.Env["COREPACK_ENABLE_NETWORK"] != "0" {
			primingFound = true
		}
	}
	if !primingFound {
		t.Fatalf("expected network-enabled priming validation, got %#v", corepack.snapshot())
	}
	provisioned := false
	for _, entry := range setStatus.ManagedManagers {
		if entry.ID == "yarn" && entry.Provisioned {
			provisioned = true
		}
	}
	if !provisioned {
		t.Fatalf("expected provisioned Yarn status, got %+v", setStatus.ManagedManagers)
	}
	state = tool.loadState()
	if state.Corepack.Provisioned["yarn"] != "4.5.0" || state.Corepack.LastAction != "set-version" {
		t.Fatalf("unexpected provisioned state: %+v", state.Corepack)
	}
	if setStatus.LastAction != "set-version" {
		t.Fatalf("unexpected returned Corepack status: %+v", setStatus)
	}

	if _, err := tool.CorepackAction("cache-clean", "", ""); err != nil {
		t.Fatal(err)
	}
	if !hasCall(corepack.snapshot(), "cache clean") {
		t.Fatalf("expected corepack cache clean, got %#v", corepack.snapshot())
	}
	if _, err := tool.CorepackAction("set-version", "npm", "10.0.0"); err == nil {
		t.Fatal("expected unsupported manager for set-version")
	}
}

func TestCorepackSetVersionPrimingFailureDoesNotRecord(t *testing.T) {
	tool, paths, _, _ := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
	writeTestFile(t, filepath.Join(paths.EngineCurrentLink("node"), "corepack.cmd"), "corepack")
	base := corepackFake()
	fake := &fakeExecutor{}
	fake.setFunc(func(spec CommandSpec) CommandResult {
		line := strings.ToLower(commandLine(spec))
		offline := spec.Env["COREPACK_ENABLE_NETWORK"] == "0"
		switch {
		case strings.Contains(line, "install -g yarn@4.5.0"):
			return CommandResult{Stdout: "ok\n"}
		case strings.Contains(line, "yarn") && strings.HasSuffix(line, "--version") && !offline:
			return CommandResult{Stderr: "download failed", Err: errors.New("exit status 1")}
		default:
			return base.Run(spec)
		}
	})
	tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
	tool.SetStreamRunnersForTesting(fake.Stream, fake.Stream)

	_, err := tool.CorepackAction("set-version", "yarn", "4.5.0")
	if err == nil || !strings.Contains(err.Error(), "validation failed") {
		t.Fatalf("expected priming validation failure, got %v", err)
	}
	if got := tool.loadState().Corepack.Provisioned["yarn"]; got != "" {
		t.Fatalf("priming failure must not record a provisioned version, got %q", got)
	}
}

func TestCorepackSetVersionOfflineProvisionCheckFailureDoesNotRecord(t *testing.T) {
	tool, paths, _, _ := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
	writeTestFile(t, filepath.Join(paths.EngineCurrentLink("node"), "corepack.cmd"), "corepack")
	base := corepackFake()
	fake := &fakeExecutor{}
	fake.setFunc(func(spec CommandSpec) CommandResult {
		line := strings.ToLower(commandLine(spec))
		offline := spec.Env["COREPACK_ENABLE_NETWORK"] == "0"
		switch {
		case strings.Contains(line, "install -g yarn@4.5.0"):
			return CommandResult{Stdout: "ok\n"}
		case strings.Contains(line, "yarn") && strings.HasSuffix(line, "--version") && offline:
			return CommandResult{Stderr: "offline cache missing", Err: errors.New("exit status 1")}
		case strings.Contains(line, "yarn") && strings.HasSuffix(line, "--version"):
			return CommandResult{Stdout: "4.5.0\n"}
		default:
			return base.Run(spec)
		}
	})
	tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
	tool.SetStreamRunnersForTesting(fake.Stream, fake.Stream)

	_, err := tool.CorepackAction("set-version", "yarn", "4.5.0")
	if err == nil || !strings.Contains(err.Error(), "could not provision") {
		t.Fatalf("expected offline provision failure, got %v", err)
	}
	if !strings.Contains(err.Error(), "Not provisioned") && !strings.Contains(err.Error(), "could not be resolved offline") {
		t.Fatalf("expected provision reason in error, got %v", err)
	}
	if got := tool.loadState().Corepack.Provisioned["yarn"]; got != "" {
		t.Fatalf("provision failure must not record a provisioned version, got %q", got)
	}
}

func TestCorepackManagedManagersOfflineProbesAndDisabledShims(t *testing.T) {
	tool, paths, store, _ := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
	writeTestFile(t, filepath.Join(paths.EngineCurrentLink("node"), "corepack.cmd"), "corepack")
	makeExecutableFile(t, tool.ShimsDir(), "pnpm.cmd")
	makeExecutableFile(t, tool.ShimsDir(), "yarn.cmd")
	store.EffectivePathDirs = nil
	tool.SetLookPathForTesting(func(string) (string, error) { return "", errors.New("not found") })
	corepack := corepackFake()
	manager := managerDetectFake()
	tool.SetCommandRunnersForTesting(manager.Run, corepack.Run)
	tool.SetStreamRunnersForTesting(manager.Stream, corepack.Stream)

	status := tool.corepackStatus()
	if len(status.ManagedManagers) != 2 {
		t.Fatalf("expected yarn/pnpm probes, got %+v", status.ManagedManagers)
	}
	for _, entry := range status.ManagedManagers {
		if !entry.Provisioned || entry.Available || entry.Source != "corepack-disabled" || entry.Reason == "" {
			t.Fatalf("expected disabled-shim manager entry, got %+v", entry)
		}
	}
	probeCalls := callsContaining(corepack.snapshot(), "--version")
	foundOfflineEnv := false
	for _, spec := range probeCalls {
		if spec.Env["COREPACK_ENABLE_NETWORK"] == "0" {
			foundOfflineEnv = true
		}
	}
	if !foundOfflineEnv {
		t.Fatalf("expected COREPACK_ENABLE_NETWORK=0 probes, got %#v", probeCalls)
	}

	// Enable shims by putting the directory on PATH; managers become available.
	store.EffectivePathDirs = []string{tool.ShimsDir()}
	tool.SetLookPathForTesting(func(name string) (string, error) {
		path := filepath.Join(tool.ShimsDir(), name+".cmd")
		if fileExists(path) {
			return path, nil
		}
		return "", errors.New("not found")
	})
	status = tool.corepackStatus()
	for _, entry := range status.ManagedManagers {
		if !entry.Available || entry.Source != "corepack" {
			t.Fatalf("expected corepack-managed available entry, got %+v", entry)
		}
	}

	// pnpm runtime must never be invoked.
	for _, spec := range corepack.snapshot() {
		if strings.Contains(strings.ToLower(commandLine(spec)), "runtime") {
			t.Fatalf("YAWPS must never invoke pnpm runtime: %#v", spec)
		}
	}
}

func countUserPathEntry(store *platform.MemoryEnvStore, dir string) int {
	count := 0
	for _, part := range strings.Split(store.UserPath, ";") {
		if strings.EqualFold(filepath.Clean(strings.TrimSpace(part)), filepath.Clean(dir)) {
			count++
		}
	}
	return count
}

func TestCorepackStatusHelper(t *testing.T) {
	tool, paths, _, _ := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
	writeTestFile(t, filepath.Join(paths.EngineCurrentLink("node"), "corepack.cmd"), "corepack")
	corepack := corepackFake()
	tool.SetCommandRunnersForTesting(managerDetectFake().Run, corepack.Run)
	tool.SetStreamRunnersForTesting(managerDetectFake().Stream, corepack.Stream)
	status, err := tool.CorepackAction("status", "", "")
	if err != nil || status == nil || status.Source != "bundled" {
		t.Fatalf("unexpected status action result: %+v err=%v", status, err)
	}
}

func TestCorepackStatusReportsManagerShimConflicts(t *testing.T) {
	tool, paths, store, _ := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
	writeTestFile(t, filepath.Join(paths.EngineCurrentLink("node"), "corepack.cmd"), "corepack")
	makeExecutableFile(t, tool.ShimsDir(), "pnpm.cmd")
	binDir := filepath.Join(t.TempDir(), "bin")
	makeExecutableFile(t, binDir, "pnpm.cmd")
	store.EffectivePathDirs = []string{binDir, tool.ShimsDir()}
	tool.SetLookPathForTesting(func(name string) (string, error) {
		path := filepath.Join(binDir, name+".cmd")
		if fileExists(path) {
			return path, nil
		}
		return "", errors.New("not found")
	})
	corepack := corepackFake()
	manager := managerDetectFake()
	tool.SetCommandRunnersForTesting(manager.Run, corepack.Run)
	tool.SetStreamRunnersForTesting(manager.Stream, corepack.Stream)

	status := tool.corepackStatus()
	if status.ConflictMessage == "" || !strings.Contains(strings.ToLower(status.ConflictMessage), "pnpm") {
		t.Fatalf("expected Corepack manager conflict message, got %+v", status)
	}
}
