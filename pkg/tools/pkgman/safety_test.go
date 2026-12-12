package pkgman

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"yawps/pkg/platform"
)

func TestGlobalManagerMutationsKeepProjectFilesUntouched(t *testing.T) {
	tool, paths, store, _ := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
	binDir := filepath.Join(t.TempDir(), "bin")
	makeExecutableFile(t, binDir, "pnpm.cmd")
	setManagerPath(t, tool, store, binDir)

	fake := &fakeExecutor{}
	fake.setFunc(func(spec CommandSpec) CommandResult {
		line := strings.ToLower(commandLine(spec))
		switch {
		case strings.Contains(line, "ls -g --json"):
			return CommandResult{Stdout: `{"dependencies":{"typescript":{"version":"5.4.0"}}}`}
		case strings.Contains(line, "list -g --json"):
			return CommandResult{Stdout: `[{"dependencies":{"typescript":{"version":"5.4.0"}}}]`}
		case strings.Contains(line, "outdated -g --json"):
			return CommandResult{Stdout: `{}`}
		case strings.Contains(line, "config list --json"):
			return CommandResult{Stdout: `{"registry":"https://registry.npmjs.org/"}`}
		case strings.Contains(line, "bin -g"):
			return CommandResult{Stdout: "C:\\pnpm\\bin\n"}
		case strings.Contains(line, "store path"):
			return CommandResult{Stdout: "C:\\pnpm\\store\n"}
		case strings.HasSuffix(strings.TrimSpace(line), "--version"):
			return CommandResult{Stdout: "10.9.0\n"}
		default:
			return CommandResult{}
		}
	})
	stream := &fakeExecutor{}
	tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
	tool.SetStreamRunnersForTesting(stream.Stream, stream.Stream)

	projectDir := t.TempDir()
	projectFiles := []string{
		filepath.Join(projectDir, "package.json"),
		filepath.Join(projectDir, "package-lock.json"),
		filepath.Join(projectDir, "pnpm-lock.yaml"),
		filepath.Join(projectDir, "yarn.lock"),
		filepath.Join(projectDir, ".yarnrc.yml"),
		filepath.Join(projectDir, "node_modules", ".keep"),
	}
	writeTestFile(t, projectFiles[0], `{"name":"safety","private":true}`)
	writeTestFile(t, projectFiles[1], `{"lockfileVersion":3}`)
	writeTestFile(t, projectFiles[2], "lockfileVersion: '9.0'\n")
	writeTestFile(t, projectFiles[3], "# yarn lock\n")
	writeTestFile(t, projectFiles[4], "nodeLinker: node-modules\n")
	writeTestFile(t, projectFiles[5], "keep\n")
	before := make(map[string]string, len(projectFiles))
	for _, file := range projectFiles {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		before[file] = string(raw)
	}
	absProject, err := filepath.Abs(projectDir)
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(projectDir)

	npm := tool.npmManager()
	pnpm := tool.pnpmManager()
	if _, err := npm.InstallGlobalPackage("typescript", "5.6.0", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := npm.UpdateGlobalPackages(nil, true, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := npm.RebuildGlobalPackages([]string{"typescript"}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := npm.RemoveGlobalPackages([]string{"typescript"}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := pnpm.InstallGlobalPackage("typescript", "5.6.0", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := pnpm.UpdateGlobalPackages(nil, true, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := pnpm.RebuildGlobalPackages([]string{"typescript"}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := pnpm.RemoveGlobalPackages([]string{"typescript"}, nil); err != nil {
		t.Fatal(err)
	}

	for _, spec := range append(append([]CommandSpec{}, fake.snapshot()...), stream.snapshot()...) {
		workDir := platform.NeutralTempDir(spec.WorkDir)
		absWorkDir, err := filepath.Abs(workDir)
		if err != nil {
			t.Fatal(err)
		}
		if strings.EqualFold(absWorkDir, absProject) {
			t.Fatalf("manager command must not run in the project directory: %#v", spec)
		}
		if strings.Contains(strings.ToLower(commandLine(spec)), strings.ToLower(projectDir)) {
			t.Fatalf("manager command must not reference project paths: %#v", spec)
		}
	}
	for _, spec := range stream.snapshot() {
		if !hasGlobalArg(spec.Args) {
			t.Fatalf("global manager mutation must carry -g/--global: %#v", spec)
		}
	}
	for _, file := range projectFiles {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("project file missing after manager operations: %s: %v", file, err)
		}
		if string(raw) != before[file] {
			t.Fatalf("manager operations must not edit project file %s", file)
		}
	}
}

func hasGlobalArg(args []string) bool {
	for _, arg := range args {
		value := strings.ToLower(strings.TrimSpace(arg))
		if value == "-g" || value == "--global" || value == "global" {
			return true
		}
	}
	return false
}

func TestCorepackProvisioningAvoidsDirectManagerInstalls(t *testing.T) {
	tool, paths, _, _ := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
	writeTestFile(t, filepath.Join(paths.EngineCurrentLink("node"), "corepack.cmd"), "corepack")
	corepack := corepackFake()
	manager := managerDetectFake()
	tool.SetCommandRunnersForTesting(manager.Run, corepack.Run)
	tool.SetStreamRunnersForTesting(manager.Stream, corepack.Stream)

	if _, err := tool.CorepackAction("set-version", "pnpm", "9.12.0"); err != nil {
		t.Fatalf("pnpm provisioning failed: %v", err)
	}
	if _, err := tool.CorepackAction("set-version", "yarn", "4.5.0"); err != nil {
		t.Fatalf("Yarn provisioning failed: %v", err)
	}

	for _, spec := range corepack.snapshot() {
		base := strings.ToLower(filepath.Base(spec.Name))
		if base != "corepack" && base != "corepack.cmd" {
			t.Fatalf("Corepack provisioning must only invoke corepack, got %#v", spec)
		}
	}
	assertNoDirectManagerInstalls(t, corepack.snapshot())
	assertNoDirectManagerInstalls(t, manager.snapshot())
	if !hasCall(corepack.snapshot(), "install -g pnpm@9.12.0") || !hasCall(corepack.snapshot(), "install -g yarn@4.5.0") {
		t.Fatalf("expected Corepack install commands, got %#v", corepack.snapshot())
	}
}

func assertNoDirectManagerInstalls(t *testing.T, specs []CommandSpec) {
	t.Helper()
	for _, spec := range specs {
		line := strings.ToLower(commandLine(spec))
		for _, forbidden := range []string{
			"npm install -g pnpm",
			"npm install -g yarn",
			"npm install -g corepack",
			"pnpm add -g pnpm",
			"pnpm add -g yarn",
			"pnpm add -g corepack",
			"yarn global add pnpm",
			"yarn global add yarn",
			"yarn global add corepack",
		} {
			if strings.Contains(line, forbidden) {
				t.Fatalf("YAWPS must not directly install managers: %#v", spec)
			}
		}
	}
}

func TestYarnClassicGlobalMutationsUseGlobalFlagAndNeutralWorkDir(t *testing.T) {
	tool, paths, store, _ := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
	binDir := filepath.Join(t.TempDir(), "bin")
	makeExecutableFile(t, binDir, "yarn.cmd")
	setManagerPath(t, tool, store, binDir)
	globalDir := filepath.Join(t.TempDir(), "yarn-global")
	seedGlobalPackage(t, globalDir, "typescript", "5.4.0")
	seedGlobalPackage(t, globalDir, "yarn", "1.22.22")
	fake := yarnClassicFake(globalDir)
	stream := &fakeExecutor{}
	tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
	tool.SetStreamRunnersForTesting(stream.Stream, stream.Stream)

	projectDir := t.TempDir()
	writeTestFile(t, filepath.Join(projectDir, "package.json"), `{"name":"safety-yarn"}`)
	writeTestFile(t, filepath.Join(projectDir, "yarn.lock"), "# lock\n")
	writeTestFile(t, filepath.Join(projectDir, "node_modules", ".keep"), "keep\n")
	absProject, err := filepath.Abs(projectDir)
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(projectDir)

	if _, err := tool.yarnManager().InstallGlobalPackage("typescript", "5.6.0", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := tool.yarnManager().UpdateGlobalPackages(nil, true, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := tool.yarnManager().RebuildGlobalPackages([]string{"typescript"}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := tool.yarnManager().RemoveGlobalPackages([]string{"typescript"}, nil); err != nil {
		t.Fatal(err)
	}

	for _, spec := range append(append([]CommandSpec{}, fake.snapshot()...), stream.snapshot()...) {
		workDir := platform.NeutralTempDir(spec.WorkDir)
		absWorkDir, err := filepath.Abs(workDir)
		if err != nil {
			t.Fatal(err)
		}
		if strings.EqualFold(absWorkDir, absProject) {
			t.Fatalf("Yarn command must not run in the project directory: %#v", spec)
		}
	}
	for _, spec := range stream.snapshot() {
		if !hasGlobalArg(spec.Args) {
			t.Fatalf("Yarn Classic mutation must carry global: %#v", spec)
		}
	}
}
