package pkgman

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func pnpmFake() *fakeExecutor {
	fake := &fakeExecutor{}
	fake.setFunc(func(spec CommandSpec) CommandResult {
		line := strings.ToLower(commandLine(spec))
		switch {
		case strings.HasSuffix(line, "--version"):
			return CommandResult{Stdout: "9.12.0\n"}
		case strings.Contains(line, "config list --json"):
			return CommandResult{Stdout: `{"store-dir":"C:\\pnpm\\store","registry":"https://registry.npmjs.org/"}`}
		case strings.Contains(line, "bin -g"):
			return CommandResult{Stdout: `C:\pnpm\bin` + "\n"}
		case strings.Contains(line, "store path"):
			return CommandResult{Stdout: `C:\pnpm\store` + "\n"}
		case strings.Contains(line, "list -g --json"):
			return CommandResult{Stdout: `[{"dependencies":{"typescript":{"version":"5.4.0"},"pnpm":{"version":"9.12.0"}}}]`, Stderr: "pnpm warn", ExitCode: 1, Err: errors.New("exit status 1")}
		case strings.Contains(line, "outdated -g --json"):
			return CommandResult{Stdout: `{"typescript":{"current":"5.4.0","latest":"5.6.0"}}`, ExitCode: 1, Err: errors.New("exit status 1")}
		default:
			return CommandResult{}
		}
	})
	return fake
}

func TestPnpmPathsSettingsPackagesAndCache(t *testing.T) {
	tool, paths, store, home := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
	binDir := filepath.Join(t.TempDir(), "bin")
	makeExecutableFile(t, binDir, "pnpm.cmd")
	setManagerPath(t, tool, store, binDir)
	writeTestFile(t, filepath.Join(home, ".npmrc"), "registry=https://shared.example/\n")
	fake := pnpmFake()
	stream := &fakeExecutor{}
	tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
	tool.SetStreamRunnersForTesting(stream.Stream, stream.Stream)

	status, err := tool.pnpmManager().GetStatus()
	if err != nil {
		t.Fatal(err)
	}
	if !status.Available || status.Source != "path" || status.Version != "9.12.0" {
		t.Fatalf("unexpected pnpm status: %+v", status)
	}
	if status.Home == status.GlobalBinDir {
		t.Fatalf("PNPM_HOME must not be the PATH entry: %+v", status)
	}
	if status.GlobalBinDir != `C:\pnpm\bin` || status.CacheDir != `C:\pnpm\store` {
		t.Fatalf("unexpected pnpm paths: %+v", status)
	}
	if !status.Capabilities.ManagesNode || !status.Capabilities.CachePrune || !status.Capabilities.CacheStatus ||
		status.Capabilities.CacheClean || status.Capabilities.CacheVerify {
		t.Fatalf("unexpected pnpm capabilities: %+v", status.Capabilities)
	}
	if !strings.Contains(strings.Join(status.Notes, " "), "pnpm runtime") ||
		!strings.Contains(strings.Join(status.Notes, " "), "approve-builds") {
		t.Fatalf("expected pnpm warnings/guidance, got %v", status.Notes)
	}

	settings, err := tool.pnpmManager().GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if !settings.HasSecrets {
		// no secrets in this fixture
	}
	managerEntry, ok := keyExists(settings.Entries, "store-dir")
	if !ok || !managerEntry.ReadOnly || managerEntry.Scope != "manager" || managerEntry.Value != `C:\pnpm\store` {
		t.Fatalf("expected read-only pnpm config entry, got %+v", managerEntry)
	}
	registry, ok := keyExists(settings.Curated, "registry")
	if !ok || !registry.IsCurated || registry.ReadOnly || registry.Value != "https://shared.example/" {
		t.Fatalf("expected shared npmrc curated registry, got %+v", registry)
	}
	if _, err := tool.pnpmManager().SetSettings(map[string]string{"registry": "https://pnpm.example/"}); err != nil {
		t.Fatal(err)
	}
	raw, _ := readConfigFile(filepath.Join(home, ".npmrc"))
	if !strings.Contains(raw, "registry=https://pnpm.example/") {
		t.Fatalf("expected shared npmrc write, got %q", raw)
	}

	packages, err := tool.pnpmManager().GetGlobalPackages()
	if err != nil || len(packages) != 2 || packages[0].Name != "pnpm" || packages[1].Name != "typescript" {
		t.Fatalf("unexpected pnpm packages: %+v err=%v", packages, err)
	}
	if !packages[0].Reserved || packages[0].Removable {
		t.Fatalf("expected reserved pnpm package: %+v", packages[0])
	}

	outdated, err := tool.pnpmManager().CheckGlobalPackageUpdates()
	if err != nil || len(outdated) != 1 || outdated[0].Latest != "5.6.0" {
		t.Fatalf("unexpected pnpm outdated: %+v err=%v", outdated, err)
	}

	if _, err := tool.pnpmManager().CleanCache("clean", nil); err == nil {
		t.Fatal("expected pnpm cache clean to be unsupported")
	}
	if _, err := tool.pnpmManager().CleanCache("prune", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := tool.pnpmManager().CleanCache("status", nil); err != nil {
		t.Fatal(err)
	}
	if !hasCall(stream.snapshot(), "store prune") || !hasCall(stream.snapshot(), "store status") {
		t.Fatalf("expected pnpm store commands, got %#v", stream.snapshot())
	}
}

func TestPnpmFallbackBinRequiresExistingDirectory(t *testing.T) {
	t.Run("missing manager leaves bin empty", func(t *testing.T) {
		tool, paths, _, _ := newPkgmanHarness(t)
		seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
		status, err := tool.pnpmManager().GetStatus()
		if err != nil {
			t.Fatal(err)
		}
		if status.GlobalBinDir != "" {
			t.Fatalf("expected empty bin for missing pnpm, got %q", status.GlobalBinDir)
		}
	})

	t.Run("command fallback only when directory exists", func(t *testing.T) {
		tool, paths, store, _ := newPkgmanHarness(t)
		seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
		binDir := filepath.Join(t.TempDir(), "bin")
		makeExecutableFile(t, binDir, "pnpm.cmd")
		setManagerPath(t, tool, store, binDir)
		fake := &fakeExecutor{}
		fake.setFunc(func(spec CommandSpec) CommandResult {
			line := strings.ToLower(commandLine(spec))
			switch {
			case strings.HasSuffix(line, "--version"):
				return CommandResult{Stdout: "9.12.0\n"}
			case strings.Contains(line, "bin -g"):
				return CommandResult{Stderr: "bin failed", Err: errors.New("exit status 1")}
			case strings.Contains(line, "store path"):
				return CommandResult{Stderr: "store failed", Err: errors.New("exit status 1")}
			default:
				return CommandResult{}
			}
		})
		tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
		tool.SetStreamRunnersForTesting(fake.Stream, fake.Stream)

		status, err := tool.pnpmManager().GetStatus()
		if err != nil {
			t.Fatal(err)
		}
		if status.GlobalBinDir != "" {
			t.Fatalf("expected empty bin when fallback directory is absent, got %q", status.GlobalBinDir)
		}
		if status.CacheDir != "" {
			t.Fatalf("expected empty store dir on blank/failed store path, got %q", status.CacheDir)
		}

		fallback := filepath.Join(status.Home, "bin")
		if err := os.MkdirAll(fallback, 0755); err != nil {
			t.Fatal(err)
		}
		status, err = tool.pnpmManager().GetStatus()
		if err != nil {
			t.Fatal(err)
		}
		if status.GlobalBinDir != fallback {
			t.Fatalf("expected existing fallback bin %q, got %q", fallback, status.GlobalBinDir)
		}
	})
}

func TestPnpmPackageParsingAndOperations(t *testing.T) {
	tool, paths, store, _ := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
	binDir := filepath.Join(t.TempDir(), "bin")
	makeExecutableFile(t, binDir, "pnpm.cmd")
	setManagerPath(t, tool, store, binDir)
	fake := pnpmFake()
	stream := &fakeExecutor{}
	tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
	tool.SetStreamRunnersForTesting(stream.Stream, stream.Stream)

	// Object-shaped list is also accepted; missing dependency keys mean empty.
	fake.setFunc(func(spec CommandSpec) CommandResult {
		if strings.Contains(strings.ToLower(commandLine(spec)), "list -g --json") {
			return CommandResult{Stdout: `{"dependencies":{}}`}
		}
		return CommandResult{}
	})
	empty, err := tool.pnpmManager().GetGlobalPackages()
	if err != nil || len(empty) != 0 {
		t.Fatalf("expected empty pnpm list, got %+v err=%v", empty, err)
	}
	fake.setFunc(func(spec CommandSpec) CommandResult {
		if strings.Contains(strings.ToLower(commandLine(spec)), "list -g --json") {
			return CommandResult{Stdout: "", Stderr: "boom", ExitCode: 1, Err: errors.New("exit status 1")}
		}
		return CommandResult{}
	})
	if _, err := tool.pnpmManager().GetGlobalPackages(); err == nil || !strings.Contains(err.Error(), "empty output") {
		t.Fatalf("expected empty-output error, got %v", err)
	}
	fake.setFunc(func(spec CommandSpec) CommandResult {
		if strings.Contains(strings.ToLower(commandLine(spec)), "list -g --json") {
			return CommandResult{Stdout: "{not json"}
		}
		return CommandResult{}
	})
	if _, err := tool.pnpmManager().GetGlobalPackages(); err == nil || !strings.Contains(err.Error(), "failed to parse") {
		t.Fatalf("expected pnpm list parse failure, got %v", err)
	}
	fake.setFunc(func(spec CommandSpec) CommandResult {
		if strings.Contains(strings.ToLower(commandLine(spec)), "outdated -g --json") {
			return CommandResult{Stdout: "{not json", ExitCode: 1, Err: errors.New("exit status 1")}
		}
		return CommandResult{}
	})
	if _, err := tool.pnpmManager().CheckGlobalPackageUpdates(); err == nil || !strings.Contains(err.Error(), "failed to parse") {
		t.Fatalf("expected pnpm outdated parse failure, got %v", err)
	}
	fake.setFunc(func(spec CommandSpec) CommandResult {
		if strings.Contains(strings.ToLower(commandLine(spec)), "outdated -g --json") {
			return CommandResult{Stdout: `{}`}
		}
		return CommandResult{}
	})
	emptyOutdated, err := tool.pnpmManager().CheckGlobalPackageUpdates()
	if err != nil || len(emptyOutdated) != 0 {
		t.Fatalf("expected missing-key outdated JSON as empty list, got %+v err=%v", emptyOutdated, err)
	}

	fake.setFunc(pnpmFake().Run)
	stream.reset()
	installed, err := tool.pnpmManager().InstallGlobalPackage("typescript", "5.6.0", nil)
	if err != nil || installed == nil || !installed.Success || !hasCall(stream.snapshot(), "add -g typescript@5.6.0") {
		t.Fatalf("unexpected pnpm install: %+v err=%v calls=%#v", installed, err, stream.snapshot())
	}
	if !strings.Contains(strings.ToLower(strings.Join(installed.Notes, " ")), "pnpm runtime") {
		t.Fatalf("expected pnpm runtime warning in operation notes, got %v", installed.Notes)
	}

	stream.reset()
	reinstalled, err := tool.pnpmManager().RebuildGlobalPackages([]string{"typescript"}, nil)
	if err != nil || reinstalled == nil || !reinstalled.Success {
		t.Fatalf("unexpected pnpm reinstall: %+v err=%v", reinstalled, err)
	}
	if !hasCall(stream.snapshot(), "add -g typescript@5.4.0") || hasCall(stream.snapshot(), "rebuild -g") {
		t.Fatalf("pnpm repair must reinstall at current version: %#v", stream.snapshot())
	}

	stream.reset()
	updated, err := tool.pnpmManager().UpdateGlobalPackages(nil, true, nil)
	if err != nil || updated == nil || !updated.Success {
		t.Fatalf("unexpected pnpm update all: %+v err=%v", updated, err)
	}
	if specsHaveArg(stream.snapshot(), "pnpm") || !hasCall(stream.snapshot(), "update -g typescript") {
		t.Fatalf("unexpected pnpm bulk update: %#v", stream.snapshot())
	}
	if len(updated.Skipped) != 1 || updated.Skipped[0].Name != "pnpm" {
		t.Fatalf("expected reserved pnpm skip, got %+v", updated.Skipped)
	}

	stream.reset()
	if _, err := tool.pnpmManager().UpdateGlobalPackages([]string{"pnpm", "typescript"}, true, nil); err == nil {
		t.Fatal("expected explicit named pnpm update to reject reserved package")
	}
	if len(stream.snapshot()) != 0 {
		t.Fatalf("explicit reserved pnpm update must not run a command: %#v", stream.snapshot())
	}

	stream.reset()
	removed, err := tool.pnpmManager().RemoveGlobalPackages([]string{"pnpm", "typescript"}, nil)
	if err != nil || removed == nil || !removed.Success {
		t.Fatalf("unexpected pnpm mixed remove: %+v err=%v", removed, err)
	}
	if specsHaveArg(stream.snapshot(), "pnpm") || !hasCall(stream.snapshot(), "remove -g typescript") {
		t.Fatalf("unexpected pnpm remove command: %#v", stream.snapshot())
	}
	if len(removed.Skipped) != 1 || removed.Skipped[0].Name != "pnpm" || removed.Skipped[0].Code != PackageManagerSkipReservedPackage {
		t.Fatalf("expected reserved pnpm skip, got %+v", removed.Skipped)
	}
	if len(removed.Succeeded) != 1 || removed.Succeeded[0] != "typescript" {
		t.Fatalf("expected typescript success, got %+v", removed.Succeeded)
	}

	stream.reset()
	if _, err := tool.pnpmManager().RemoveGlobalPackages([]string{"pnpm"}, nil); err == nil || !strings.Contains(err.Error(), "managed by Node/Corepack") {
		t.Fatalf("expected reserved-only pnpm remove guidance, got %v", err)
	}
	if len(stream.snapshot()) != 0 {
		t.Fatalf("reserved-only pnpm remove must spawn no command: %#v", stream.snapshot())
	}

	// pnpm config read-only data falls back to the default path when the command fails.
	fake.setFunc(func(spec CommandSpec) CommandResult {
		line := strings.ToLower(commandLine(spec))
		switch {
		case strings.Contains(line, "config list --json"):
			return CommandResult{Stdout: "", Stderr: "config failed", Err: errors.New("exit status 1")}
		case strings.HasSuffix(line, "--version"):
			return CommandResult{Stdout: "9.12.0\n"}
		case strings.Contains(line, "bin -g"):
			return CommandResult{Stdout: `C:\pnpm\bin` + "\n"}
		case strings.Contains(line, "store path"):
			return CommandResult{Stdout: `C:\pnpm\store` + "\n"}
		default:
			return CommandResult{}
		}
	})
	settings, err := tool.pnpmManager().GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(settings.Notes, " "), "default config path") {
		t.Fatalf("expected pnpm config fallback, got %v", settings.Notes)
	}
	foundDefaultPath := false
	for _, path := range settings.ConfigPaths {
		if strings.EqualFold(filepath.Clean(path), filepath.Clean(tool.pnpmConfigPath())) {
			foundDefaultPath = true
		}
	}
	if !foundDefaultPath {
		t.Fatalf("expected pnpm default config path, got %+v", settings.ConfigPaths)
	}
	cleanup, err := tool.pnpmManager().Cleanup(PackageManagerCleanupOptions{}, nil)
	if err != nil || !cleanup.Success || !strings.Contains(cleanup.Message, "pnpm runtime") {
		t.Fatalf("expected pnpm runtime warning in cleanup, got %+v err=%v", cleanup, err)
	}

	// Repair must not install latest when the installed package list fails.
	fake.setFunc(func(spec CommandSpec) CommandResult {
		line := strings.ToLower(commandLine(spec))
		if strings.Contains(line, "list -g --json") {
			return CommandResult{Stdout: "", Stderr: "list failed", Err: errors.New("exit status 1")}
		}
		return CommandResult{}
	})
	stream.reset()
	if _, err := tool.pnpmManager().RebuildGlobalPackages([]string{"typescript"}, nil); err == nil {
		t.Fatal("expected repair to fail when list fails")
	}
	if len(stream.snapshot()) != 0 {
		t.Fatalf("repair must not run bare add after list failure: %#v", stream.snapshot())
	}

	// All-package failures must not report success or record ABI.
	fake.setFunc(pnpmFake().Run)
	state := tool.loadState()
	tool.stateManager(state, "pnpm").LastNodeAbi = ""
	if err := tool.saveState(state); err != nil {
		t.Fatal(err)
	}
	stream.setFunc(func(spec CommandSpec) CommandResult {
		return CommandResult{Stdout: "failed", Stderr: "failed", Err: errors.New("exit status 1")}
	})
	failedRepair, err := tool.pnpmManager().RebuildGlobalPackages([]string{"typescript"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if failedRepair.Success || len(failedRepair.Failed) == 0 || failedRepair.Error == "" {
		t.Fatalf("expected failed repair result, got %+v", failedRepair)
	}
	state = tool.loadState()
	if tool.stateManager(state, "pnpm").LastNodeAbi != "" {
		t.Fatalf("failed repair must not record ABI, got %+v", tool.stateManager(state, "pnpm"))
	}
}

func TestPnpmNeverInvokesRuntimeSubcommand(t *testing.T) {
	tool, paths, store, _ := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
	binDir := filepath.Join(t.TempDir(), "bin")
	makeExecutableFile(t, binDir, "pnpm.cmd")
	setManagerPath(t, tool, store, binDir)
	fake := pnpmFake()
	stream := &fakeExecutor{}
	tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
	tool.SetStreamRunnersForTesting(stream.Stream, stream.Stream)

	if _, err := tool.pnpmManager().InstallGlobalPackage("typescript", "5.6.0", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := tool.pnpmManager().UpdateGlobalPackages(nil, true, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := tool.pnpmManager().RebuildGlobalPackages([]string{"typescript"}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := tool.pnpmManager().RemoveGlobalPackages([]string{"typescript"}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := tool.pnpmManager().CleanCache("status", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := tool.pnpmManager().CleanCache("prune", nil); err != nil {
		t.Fatal(err)
	}

	for _, specs := range [][]CommandSpec{fake.snapshot(), stream.snapshot()} {
		for _, spec := range specs {
			for _, arg := range spec.Args {
				if strings.EqualFold(strings.TrimSpace(arg), "runtime") {
					t.Fatalf("pnpm runtime must never be invoked: %#v", spec)
				}
			}
		}
	}
}

func TestPnpmCommandsInjectGlobalBinEnvironment(t *testing.T) {
	tool, paths, store, _ := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
	binDir := filepath.Join(t.TempDir(), "bin")
	makeExecutableFile(t, binDir, "pnpm.cmd")
	setManagerPath(t, tool, store, binDir)

	home := `C:\Users\dev\AppData\Local\pnpm`
	processPath := `C:\Windows\System32`
	tool.SetLookupEnvForTesting(func(key string) (string, bool) {
		switch key {
		case "LOCALAPPDATA":
			return `C:\Users\dev\AppData\Local`, true
		case "PATH":
			return processPath, true
		default:
			return "", false
		}
	})

	fake := pnpmFake()
	tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
	stream := &fakeExecutor{}
	tool.SetStreamRunnersForTesting(stream.Stream, stream.Stream)

	resolvedBin := `C:\pnpm\bin`
	assertEnv := func(t *testing.T, env map[string]string, wantHome, wantPathPrefix string) {
		t.Helper()
		if got := env["PNPM_HOME"]; got != wantHome {
			t.Fatalf("expected PNPM_HOME %q, got %q (env=%#v)", wantHome, got, env)
		}
		pathValue := env["PATH"]
		if !strings.HasPrefix(pathValue, wantPathPrefix+string(os.PathListSeparator)) {
			t.Fatalf("expected PATH to start with %q, got %q (env=%#v)", wantPathPrefix+string(os.PathListSeparator), pathValue, env)
		}
	}

	spec, err := tool.pnpmCommand([]string{"list", "-g", "--json"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertEnv(t, spec.Env, home, resolvedBin)
	if !strings.Contains(spec.Env["PATH"], processPath) {
		t.Fatalf("expected process PATH preserved, got %q", spec.Env["PATH"])
	}

	callerPath := `C:\custom-tools`
	callerHome := `C:\custom-pnpm`
	spec, err = tool.pnpmCommand([]string{"add", "-g", "typescript"}, map[string]string{
		"PATH":      callerPath,
		"PNPM_HOME": callerHome,
	})
	if err != nil {
		t.Fatal(err)
	}
	assertEnv(t, spec.Env, callerHome, resolvedBin)
	if !strings.Contains(spec.Env["PATH"], callerPath) || !strings.Contains(spec.Env["PATH"], processPath) {
		t.Fatalf("expected caller and process PATH preserved, got %q", spec.Env["PATH"])
	}

	operations := []struct {
		name string
		run  func() error
	}{
		{"install", func() error {
			_, err := tool.pnpmManager().InstallGlobalPackage("typescript", "5.6.0", nil)
			return err
		}},
		{"update", func() error {
			_, err := tool.pnpmManager().UpdateGlobalPackages([]string{"typescript"}, false, nil)
			return err
		}},
		{"reinstall", func() error {
			_, err := tool.pnpmManager().RebuildGlobalPackages([]string{"typescript"}, nil)
			return err
		}},
		{"remove", func() error {
			_, err := tool.pnpmManager().RemoveGlobalPackages([]string{"typescript"}, nil)
			return err
		}},
		{"cache-prune", func() error { _, err := tool.pnpmManager().CleanCache("prune", nil); return err }},
		{"cache-status", func() error { _, err := tool.pnpmManager().CleanCache("status", nil); return err }},
	}
	for _, operation := range operations {
		stream.reset()
		if err := operation.run(); err != nil {
			t.Fatalf("%s failed: %v", operation.name, err)
		}
		specs := stream.snapshot()
		if len(specs) == 0 {
			t.Fatalf("%s did not stream a pnpm command", operation.name)
		}
		assertEnv(t, specs[len(specs)-1].Env, home, resolvedBin)
	}

	// When `pnpm bin -g` is unavailable, fall back to <PNPM_HOME>\\bin.
	fallback := &fakeExecutor{}
	fallback.setFunc(func(spec CommandSpec) CommandResult {
		if hasCall([]CommandSpec{spec}, "bin -g") {
			return CommandResult{Stderr: "no global bin", Err: errors.New("exit status 1")}
		}
		return CommandResult{}
	})
	tool.SetCommandRunnersForTesting(fallback.Run, fallback.Run)
	spec, err = tool.pnpmCommand([]string{"list", "-g", "--json"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertEnv(t, spec.Env, home, filepath.Join(home, "bin"))
}

func TestPnpmCorepackShimWithoutVersionIsUnavailable(t *testing.T) {
	tool, paths, store, _ := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
	makeExecutableFile(t, tool.ShimsDir(), "pnpm.cmd")
	store.EffectivePathDirs = []string{tool.ShimsDir()}
	tool.SetLookPathForTesting(func(name string) (string, error) {
		path := filepath.Join(tool.ShimsDir(), name+".cmd")
		if fileExists(path) {
			return path, nil
		}
		return "", errors.New("not found")
	})
	fake := &fakeExecutor{}
	fake.setFunc(func(spec CommandSpec) CommandResult {
		if strings.HasSuffix(strings.ToLower(commandLine(spec)), "--version") {
			return CommandResult{Stderr: "offline", Err: errors.New("exit status 1")}
		}
		return CommandResult{}
	})
	tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
	tool.SetStreamRunnersForTesting(fake.Stream, fake.Stream)

	status, err := tool.pnpmManager().GetStatus()
	if err != nil {
		t.Fatal(err)
	}
	if status.Available || status.Source != "corepack" {
		t.Fatalf("expected unavailable corepack pnpm shim, got %+v", status)
	}
	if status.Capabilities.VersionProvisioning != "corepack" {
		t.Fatalf("expected Corepack version provisioning, got %+v", status.Capabilities)
	}
	if !strings.Contains(strings.ToLower(strings.Join(status.Notes, " ")), "re-provision") {
		t.Fatalf("expected re-provision note, got %v", status.Notes)
	}
}
