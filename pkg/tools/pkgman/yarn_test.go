package pkgman

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func yarnClassicFake(globalDir string) *fakeExecutor {
	fake := &fakeExecutor{}
	fake.setFunc(func(spec CommandSpec) CommandResult {
		line := strings.ToLower(commandLine(spec))
		switch {
		case strings.HasSuffix(line, "--version"):
			return CommandResult{Stdout: "1.22.22\n"}
		case strings.Contains(line, "global bin"):
			return CommandResult{Stdout: `C:\Yarn\bin` + "\n"}
		case strings.Contains(line, "global dir"):
			return CommandResult{Stdout: globalDir + "\n"}
		case strings.Contains(line, "cache dir"):
			return CommandResult{Stdout: `C:\Yarn\Cache` + "\n"}
		default:
			return CommandResult{}
		}
	})
	return fake
}

func TestYarnClassicDetectionPackagesSettingsAndOperations(t *testing.T) {
	tool, paths, store, home := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
	binDir := filepath.Join(t.TempDir(), "bin")
	makeExecutableFile(t, binDir, "yarn.cmd")
	setManagerPath(t, tool, store, binDir)
	globalDir := filepath.Join(t.TempDir(), "yarn-global")
	seedGlobalPackage(t, globalDir, "typescript", "5.4.0")
	seedGlobalPackage(t, globalDir, "@scope/tool", "1.0.0")
	seedGlobalPackage(t, globalDir, "yarn", "1.22.22")
	fake := yarnClassicFake(globalDir)
	stream := &fakeExecutor{}
	tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
	tool.SetStreamRunnersForTesting(stream.Stream, stream.Stream)

	status, err := tool.yarnManager().GetStatus()
	if err != nil {
		t.Fatal(err)
	}
	if status.Variant != "yarn-classic" || !status.Available || status.Source != "path" || status.Version != "1.22.22" {
		t.Fatalf("unexpected Yarn Classic status: %+v", status)
	}
	if status.Capabilities.OutdatedCheck || !status.Capabilities.GlobalPackages || status.Capabilities.ProjectLocalOnly ||
		status.Capabilities.CacheVerify || status.Capabilities.CachePrune {
		t.Fatalf("unexpected Yarn Classic capabilities: %+v", status.Capabilities)
	}
	if status.GlobalBinDir != `C:\Yarn\bin` || status.CacheDir != `C:\Yarn\Cache` {
		t.Fatalf("unexpected Yarn Classic paths: %+v", status)
	}
	if !strings.Contains(strings.Join(status.Notes, " "), "yarn global upgrade") {
		t.Fatalf("expected Yarn Classic outdated guidance, got %v", status.Notes)
	}

	packages, err := tool.yarnManager().GetGlobalPackages()
	if err != nil {
		t.Fatal(err)
	}
	if len(packages) != 3 {
		t.Fatalf("expected 3 scanned Yarn global packages, got %+v", packages)
	}
	if packages[0].Name != "@scope/tool" || packages[1].Name != "typescript" || packages[2].Name != "yarn" {
		t.Fatalf("unexpected scanned package order: %+v", packages)
	}
	if !packages[2].Reserved || packages[2].Removable {
		t.Fatalf("expected reserved yarn package: %+v", packages[2])
	}
	outdated, err := tool.yarnManager().CheckGlobalPackageUpdates()
	if err != nil || len(outdated) != 0 {
		t.Fatalf("expected empty unsupported outdated result, got %+v err=%v", outdated, err)
	}

	yarnrc := filepath.Join(home, ".yarnrc")
	writeTestFile(t, yarnrc, "registry \"https://registry.yarnpkg.com\"\n_authToken \"secret\"\n")
	settings, err := tool.yarnManager().GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if settings.SettingsMode != "readonly" {
		t.Fatalf("expected read-only Yarn settings, got %+v", settings)
	}
	for _, entry := range settings.Entries {
		if !entry.ReadOnly {
			t.Fatalf("expected all Yarn Classic entries read-only, got %+v", entry)
		}
	}
	if !settings.HasSecrets {
		t.Fatal("expected secret masking for Yarn Classic")
	}
	if _, err := tool.yarnManager().SetSettings(map[string]string{"registry": "x"}); err == nil {
		t.Fatal("expected Yarn Classic set rejection")
	}

	stream.reset()
	installed, err := tool.yarnManager().InstallGlobalPackage("typescript", "5.6.0", nil)
	if err != nil || installed == nil || !installed.Success || !hasCall(stream.snapshot(), "global add typescript@5.6.0") {
		t.Fatalf("unexpected Yarn install: %+v err=%v", installed, err)
	}
	state := tool.loadState()
	if state.Managers["yarn"] == nil || state.Managers["yarn"].LastNodeAbi != "137" {
		t.Fatalf("expected Yarn Classic ABI drift state, got %+v", state.Managers)
	}

	stream.reset()
	reinstalled, err := tool.yarnManager().RebuildGlobalPackages([]string{"typescript"}, nil)
	if err != nil || reinstalled == nil || !reinstalled.Success {
		t.Fatalf("unexpected Yarn reinstall: %+v err=%v", reinstalled, err)
	}
	if !hasCall(stream.snapshot(), "global add typescript@5.4.0") || hasCall(stream.snapshot(), "rebuild") {
		t.Fatalf("Yarn repair must re-add current version: %#v", stream.snapshot())
	}

	stream.reset()
	updated, err := tool.yarnManager().UpdateGlobalPackages(nil, true, nil)
	if err != nil || updated == nil || !updated.Success {
		t.Fatalf("unexpected Yarn update all: %+v err=%v", updated, err)
	}
	if specsHaveArg(stream.snapshot(), "yarn") || !hasCall(stream.snapshot(), "global upgrade") ||
		!specsHaveArg(stream.snapshot(), "typescript") {
		t.Fatalf("unexpected Yarn bulk update: %#v", stream.snapshot())
	}
	if len(updated.Skipped) != 1 || updated.Skipped[0].Name != "yarn" {
		t.Fatalf("expected reserved yarn skip, got %+v", updated.Skipped)
	}

	stream.reset()
	if _, err := tool.yarnManager().UpdateGlobalPackages([]string{"yarn", "typescript"}, true, nil); err == nil {
		t.Fatal("expected explicit named Yarn update to reject reserved package")
	}
	if len(stream.snapshot()) != 0 {
		t.Fatalf("explicit reserved Yarn update must not run a command: %#v", stream.snapshot())
	}

	stream.reset()
	removed, err := tool.yarnManager().RemoveGlobalPackages([]string{"yarn", "typescript"}, nil)
	if err != nil || removed == nil || !removed.Success {
		t.Fatalf("unexpected Yarn mixed remove: %+v err=%v", removed, err)
	}
	if specsHaveArg(stream.snapshot(), "yarn") || !hasCall(stream.snapshot(), "global remove typescript") {
		t.Fatalf("unexpected Yarn remove command: %#v", stream.snapshot())
	}
	if len(removed.Skipped) != 1 || removed.Skipped[0].Name != "yarn" || removed.Skipped[0].Code != PackageManagerSkipReservedPackage {
		t.Fatalf("expected reserved Yarn skip, got %+v", removed.Skipped)
	}
	if len(removed.Succeeded) != 1 || removed.Succeeded[0] != "typescript" {
		t.Fatalf("expected typescript success, got %+v", removed.Succeeded)
	}

	stream.reset()
	if _, err := tool.yarnManager().RemoveGlobalPackages([]string{"yarn"}, nil); err == nil || !strings.Contains(err.Error(), "managed by Node/Corepack") {
		t.Fatalf("expected reserved-only Yarn remove guidance, got %v", err)
	}
	if len(stream.snapshot()) != 0 {
		t.Fatalf("reserved-only Yarn remove must spawn no command: %#v", stream.snapshot())
	}

	stream.reset()
	if _, err := tool.yarnManager().CleanCache("clean", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := tool.yarnManager().CleanCache("status", nil); err != nil {
		t.Fatal(err)
	}
	if !hasCall(stream.snapshot(), "cache clean") || !hasCall(stream.snapshot(), "cache dir") {
		t.Fatalf("expected Yarn cache commands, got %#v", stream.snapshot())
	}
	if _, err := tool.yarnManager().CleanCache("verify", nil); err == nil {
		t.Fatal("expected Yarn cache verify rejection")
	}

	// Repair must not install latest when the installed package list is unavailable.
	fake.setFunc(func(spec CommandSpec) CommandResult {
		line := strings.ToLower(commandLine(spec))
		switch {
		case strings.HasSuffix(line, "--version"):
			return CommandResult{Stdout: "1.22.22\n"}
		case strings.Contains(line, "global dir"):
			return CommandResult{Stdout: "", Stderr: "global dir failed", Err: errors.New("exit status 1")}
		default:
			return CommandResult{}
		}
	})
	stream.reset()
	repair, err := tool.yarnManager().RebuildGlobalPackages([]string{"typescript"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(repair.Skipped) != 1 || repair.Skipped[0].Code != PackageManagerSkipUnknown || len(stream.snapshot()) != 0 {
		t.Fatalf("expected unknown-version skip without bare add, got %+v calls=%#v", repair, stream.snapshot())
	}

	// All-package failures must not report success or record ABI.
	fake.setFunc(yarnClassicFake(globalDir).Run)
	state = tool.loadState()
	tool.stateManager(state, "yarn").LastNodeAbi = ""
	if err := tool.saveState(state); err != nil {
		t.Fatal(err)
	}
	stream.setFunc(func(spec CommandSpec) CommandResult {
		return CommandResult{Stdout: "failed", Stderr: "failed", Err: errors.New("exit status 1")}
	})
	failedRepair, err := tool.yarnManager().RebuildGlobalPackages([]string{"typescript"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if failedRepair.Success || len(failedRepair.Failed) == 0 || failedRepair.Error == "" {
		t.Fatalf("expected failed Yarn repair result, got %+v", failedRepair)
	}
	state = tool.loadState()
	if tool.stateManager(state, "yarn").LastNodeAbi != "" {
		t.Fatalf("failed Yarn repair must not record ABI, got %+v", tool.stateManager(state, "yarn"))
	}
}

func TestYarnModernProjectLocalAndReadOnly(t *testing.T) {
	tool, paths, store, home := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
	binDir := filepath.Join(t.TempDir(), "bin")
	makeExecutableFile(t, binDir, "yarn.cmd")
	setManagerPath(t, tool, store, binDir)
	fake := &fakeExecutor{}
	fake.setFunc(func(spec CommandSpec) CommandResult {
		line := strings.ToLower(commandLine(spec))
		if strings.HasSuffix(line, "--version") {
			return CommandResult{Stdout: "4.5.0\n"}
		}
		if strings.Contains(line, "config get cachefolder") {
			return CommandResult{Stdout: " \n"}
		}
		return CommandResult{}
	})
	stream := &fakeExecutor{}
	tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
	tool.SetStreamRunnersForTesting(stream.Stream, stream.Stream)

	status, err := tool.yarnManager().GetStatus()
	if err != nil {
		t.Fatal(err)
	}
	if status.Variant != "yarn-modern" || !status.Available || !status.Capabilities.ProjectLocalOnly ||
		status.Capabilities.GlobalPackages || status.Capabilities.OutdatedCheck {
		t.Fatalf("unexpected Yarn Modern status: %+v", status)
	}
	if status.CacheDir != filepath.Join(home, "AppData", "Local", "Yarn", "Berry", "cache") {
		t.Fatalf("expected default Yarn Modern cache dir on blank output, got %q", status.CacheDir)
	}
	if status.GlobalBinDir != "" || status.GlobalBinPathState != GlobalBinPathAbsent {
		t.Fatalf("Yarn Modern must have no global bin: %+v", status)
	}
	if !strings.Contains(strings.Join(status.Notes, " "), "yarn dlx") {
		t.Fatalf("expected yarn dlx guidance, got %v", status.Notes)
	}
	packages, err := tool.yarnManager().GetGlobalPackages()
	if err != nil || len(packages) != 0 {
		t.Fatalf("expected no Yarn Modern global packages, got %+v err=%v", packages, err)
	}

	yarnrc := filepath.Join(home, ".yarnrc.yml")
	writeTestFile(t, yarnrc, "nodeLinker: node-modules\npackageManager: \"yarn@4.5.0\"\nnested:\n  key: value\n")
	settings, err := tool.yarnManager().GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if settings.SettingsMode != "readonly" || len(settings.Entries) != 3 {
		t.Fatalf("expected read-only top-level .yarnrc.yml entries, got %+v", settings)
	}
	for _, entry := range settings.Entries {
		if !entry.ReadOnly {
			t.Fatalf("expected read-only Yarn Modern entry: %+v", entry)
		}
	}
	if _, err := tool.yarnManager().SetSettings(map[string]string{"nodeLinker": "pnp"}); err == nil {
		t.Fatal("expected Yarn Modern set rejection")
	}

	stream.reset()
	if _, err := tool.yarnManager().InstallGlobalPackage("typescript", "", nil); err == nil {
		t.Fatal("expected Yarn Modern install refusal")
	}
	if _, err := tool.yarnManager().UpdateGlobalPackages(nil, true, nil); err == nil {
		t.Fatal("expected Yarn Modern update refusal")
	}
	if _, err := tool.yarnManager().RebuildGlobalPackages(nil, nil); err == nil {
		t.Fatal("expected Yarn Modern repair refusal")
	}
	if _, err := tool.yarnManager().RemoveGlobalPackages([]string{"typescript"}, nil); err == nil {
		t.Fatal("expected Yarn Modern remove refusal")
	}
	if len(stream.snapshot()) != 0 {
		t.Fatalf("Yarn Modern refusals must not spawn global commands: %#v", stream.snapshot())
	}

	if _, err := tool.yarnManager().CleanCache("clean", nil); err != nil {
		t.Fatalf("Yarn Modern cache clean should work: %v", err)
	}
	if _, err := tool.yarnManager().CleanCache("status", nil); err != nil {
		t.Fatalf("Yarn Modern cache status should work: %v", err)
	}
	if !hasCall(stream.snapshot(), "cache clean") || !hasCall(stream.snapshot(), "config get cachefolder") {
		t.Fatalf("expected Yarn Modern cache commands, got %#v", stream.snapshot())
	}
	if hasCall(stream.snapshot(), "cache dir") {
		t.Fatalf("Yarn 4 removed yarn cache dir; got %#v", stream.snapshot())
	}
	if !hasCall(fake.snapshot(), "config get cachefolder") || hasCall(fake.snapshot(), "cache dir") {
		t.Fatalf("Yarn Modern detection must use config get cacheFolder, got %#v", fake.snapshot())
	}

	cleanup, err := tool.yarnManager().Cleanup(PackageManagerCleanupOptions{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !cleanup.Success || !strings.Contains(cleanup.Message, "guidance-only") {
		t.Fatalf("expected guidance-only Yarn Modern cleanup, got %+v", cleanup)
	}

	state := tool.loadState()
	manager := tool.stateManager(state, "yarn")
	manager.LastNodeAbi = "100"
	manager.DismissedAbi = "100"
	_ = tool.saveState(state)
	if drift := tool.yarnManager().DriftState(); drift.HasDrift || drift.ManagerID != "yarn" {
		t.Fatalf("Yarn Modern must never report global drift, got %+v", drift)
	}
	if _, err := tool.DismissDrift("yarn"); err != nil {
		t.Fatalf("Yarn Modern DismissDrift should be a no-op/clear: %v", err)
	}
	state = tool.loadState()
	if got := tool.stateManager(state, "yarn").DismissedAbi; got != "" {
		t.Fatalf("Yarn Modern DismissDrift must not persist dismissedAbi, got %q", got)
	}
}

func TestYarnModernNeverEditsProjectFiles(t *testing.T) {
	tool, paths, store, _ := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
	binDir := filepath.Join(t.TempDir(), "bin")
	makeExecutableFile(t, binDir, "yarn.cmd")
	setManagerPath(t, tool, store, binDir)
	fake := &fakeExecutor{}
	fake.setFunc(func(spec CommandSpec) CommandResult {
		line := strings.ToLower(commandLine(spec))
		if strings.HasSuffix(line, "--version") {
			return CommandResult{Stdout: "4.5.0\n"}
		}
		if strings.Contains(line, "config get cachefolder") {
			return CommandResult{Stdout: `C:\Yarn\Berry\cache` + "\n"}
		}
		return CommandResult{}
	})
	stream := &fakeExecutor{}
	tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
	tool.SetStreamRunnersForTesting(stream.Stream, stream.Stream)

	projectDir := t.TempDir()
	packageJSON := filepath.Join(projectDir, "package.json")
	lockFile := filepath.Join(projectDir, "yarn.lock")
	yarnrcYml := filepath.Join(projectDir, ".yarnrc.yml")
	packageLock := filepath.Join(projectDir, "package-lock.json")
	pnpmLock := filepath.Join(projectDir, "pnpm-lock.yaml")
	nodeMarker := filepath.Join(projectDir, "node_modules", ".keep")
	writeTestFile(t, packageJSON, `{"name":"demo","packageManager":"yarn@4.5.0"}`)
	writeTestFile(t, lockFile, "# lock")
	writeTestFile(t, yarnrcYml, "nodeLinker: node-modules\n")
	writeTestFile(t, packageLock, `{"lockfileVersion":3}`)
	writeTestFile(t, pnpmLock, "lockfileVersion: '9.0'\n")
	writeTestFile(t, nodeMarker, "keep")
	projectFiles := []string{packageJSON, lockFile, yarnrcYml, packageLock, pnpmLock, nodeMarker}
	before := make(map[string]string, len(projectFiles))
	for _, file := range projectFiles {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		before[file] = string(raw)
	}
	t.Chdir(projectDir)

	if _, err := tool.yarnManager().InstallGlobalPackage("typescript", "", nil); err == nil {
		t.Fatal("expected Yarn Modern global install refusal")
	}
	if _, err := tool.yarnManager().UpdateGlobalPackages(nil, true, nil); err == nil {
		t.Fatal("expected Yarn Modern global update refusal")
	}
	if _, err := tool.yarnManager().RebuildGlobalPackages(nil, nil); err == nil {
		t.Fatal("expected Yarn Modern repair refusal")
	}
	if _, err := tool.yarnManager().RemoveGlobalPackages([]string{"typescript"}, nil); err == nil {
		t.Fatal("expected Yarn Modern global remove refusal")
	}
	if _, err := tool.yarnManager().Cleanup(PackageManagerCleanupOptions{}, nil); err != nil {
		t.Fatal(err)
	}
	if len(stream.snapshot()) != 0 {
		t.Fatalf("Yarn Modern refusals must not run global commands: %#v", stream.snapshot())
	}
	for _, file := range projectFiles {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("project file missing after Yarn Modern operations: %s: %v", file, err)
		}
		if string(raw) != before[file] {
			t.Fatalf("Yarn Modern operations must not edit project file %s", file)
		}
	}
}

func TestYarnModernSettingsMaskCamelCaseCredentials(t *testing.T) {
	tool, paths, store, home := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
	binDir := filepath.Join(t.TempDir(), "bin")
	makeExecutableFile(t, binDir, "yarn.cmd")
	setManagerPath(t, tool, store, binDir)
	fake := &fakeExecutor{}
	fake.setFunc(func(spec CommandSpec) CommandResult {
		line := strings.ToLower(commandLine(spec))
		switch {
		case strings.HasSuffix(line, "--version"):
			return CommandResult{Stdout: "4.5.0\n"}
		case strings.Contains(line, "config get cachefolder"):
			return CommandResult{Stdout: `C:\Yarn\Berry\cache` + "\n"}
		default:
			return CommandResult{}
		}
	})
	tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
	tool.SetStreamRunnersForTesting(fake.Stream, fake.Stream)

	writeTestFile(t, filepath.Join(home, ".yarnrc.yml"),
		"npmRegistryServer: \"https://registry.yarnpkg.com\"\nnpmAuthToken: \"secret-token\"\nnpmAuthIdent: \"user:pass\"\n")
	settings, err := tool.yarnManager().GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if !settings.HasSecrets {
		t.Fatal("expected HasSecrets for camelCase Yarn Modern credentials")
	}
	for _, key := range []string{"npmAuthToken", "npmAuthIdent"} {
		entry, ok := keyExists(settings.Entries, key)
		if !ok || !entry.IsSecret || entry.Value == "" || entry.Value == "secret-token" ||
			entry.Value == "user:pass" || entry.MaskedValue == "" {
			t.Fatalf("expected masked %s entry, got %+v", key, entry)
		}
	}
}

func TestYarnCorepackShimWithoutVersionKeepsCorepackSource(t *testing.T) {
	tool, paths, store, _ := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
	makeExecutableFile(t, tool.ShimsDir(), "yarn.cmd")
	store.EffectivePathDirs = nil
	tool.SetLookPathForTesting(func(string) (string, error) { return "", errors.New("not found") })
	fake := &fakeExecutor{}
	fake.setFunc(func(spec CommandSpec) CommandResult {
		if strings.HasSuffix(strings.ToLower(commandLine(spec)), "--version") {
			return CommandResult{Stderr: "offline", Err: errors.New("exit status 1")}
		}
		return CommandResult{}
	})
	tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
	tool.SetStreamRunnersForTesting(fake.Stream, fake.Stream)

	status, err := tool.yarnManager().GetStatus()
	if err != nil {
		t.Fatal(err)
	}
	if status.Source != "corepack-disabled" || status.Available {
		t.Fatalf("expected unavailable corepack-disabled Yarn shim, got %+v", status)
	}
	if status.Capabilities.VersionProvisioning != "corepack" {
		t.Fatalf("expected Corepack version provisioning, got %+v", status.Capabilities)
	}
	notes := strings.ToLower(strings.Join(status.Notes, " "))
	if !strings.Contains(notes, "corepack enable") || !strings.Contains(notes, "re-provision") {
		t.Fatalf("expected disabled and re-provision notes, got %v", status.Notes)
	}
}
