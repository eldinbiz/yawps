package pkgman

import (
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestPackageSpecValidationPresetsAndReservedFlags(t *testing.T) {
	valid := []string{"typescript", "@scope/name", "typescript@5.6.0", "@scope/name@1.2.3", "typescript@^5.0", "typescript@~5.4", "typescript@>=5.0"}
	for _, spec := range valid {
		if err := validatePackageSpec(spec); err != nil {
			t.Fatalf("expected valid spec %q, got %v", spec, err)
		}
	}
	invalid := []string{"", "-g", "bad name", "foo;rm", "foo&bar", "foo|bar", `foo\bar`}
	for _, spec := range invalid {
		if err := validatePackageSpec(spec); err == nil {
			t.Fatalf("expected invalid spec %q", spec)
		}
	}
	for _, spec := range []string{"npm", "PNPM", "yarn@4.5.0", "yarnpkg", "corepack@latest", "@scope/pnpm@9"} {
		if !isReservedPackageSpec(spec) {
			t.Fatalf("expected reserved spec %q", spec)
		}
	}
	if isReservedPackageSpec("typescript") {
		t.Fatal("typescript must not be reserved")
	}

	for _, preset := range []string{"typescript", "ts-node", "eslint", "prettier", "nodemon", "serve", "tsx", "vitest"} {
		pkg := newGlobalPackage(preset, "1.0.0")
		if !pkg.IsPreset || !pkg.Removable || pkg.Reserved {
			t.Fatalf("unexpected preset flags for %s: %+v", preset, pkg)
		}
	}
	reserved := newGlobalPackage("corepack", "0.31.0")
	if !reserved.Reserved || reserved.Removable {
		t.Fatalf("expected reserved package flags: %+v", reserved)
	}
	if len(packagePresets) != 8 {
		t.Fatalf("unexpected preset count: %v", packagePresets)
	}
}

func TestPackageOperationStreamingAndPerPackageFailure(t *testing.T) {
	tool, paths, _, _ := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
	command := npmFake()
	stream := &fakeExecutor{}
	stream.setFunc(func(spec CommandSpec) CommandResult {
		return CommandResult{Stdout: "line-one\n", Stderr: "line-two\n", Err: errTestFailure}
	})
	tool.SetCommandRunnersForTesting(command.Run, command.Run)
	tool.SetStreamRunnersForTesting(stream.Stream, stream.Stream)

	var lines []string
	result, err := tool.npmManager().InstallGlobalPackage("typescript", "", func(line string) {
		lines = append(lines, line)
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Success || len(result.Failed) != 1 || result.Failed[0].Name != "typescript" {
		t.Fatalf("expected per-package failure result, got %+v", result)
	}
	if !strings.Contains(result.Output, "line-one") || !strings.Contains(result.Output, "line-two") {
		t.Fatalf("expected streamed output captured, got %q", result.Output)
	}
	if len(lines) != 2 {
		t.Fatalf("expected streamed callbacks, got %#v", lines)
	}
}

var errTestFailure = errors.New("manager failed")

func TestResolveExplicitTargetsMixedReservedBehavior(t *testing.T) {
	tool, _, _, _ := newPkgmanHarness(t)
	names := []string{"pnpm", "typescript"}
	targets, skipped, err := tool.resolveExplicitTargets(names, true)
	if err != nil {
		t.Fatalf("mixed allow-skip resolution failed: %v", err)
	}
	if len(targets) != 1 || targets[0] != "typescript" {
		t.Fatalf("expected only typescript target, got %+v", targets)
	}
	if len(skipped) != 1 || skipped[0].Name != "pnpm" || skipped[0].Code != PackageManagerSkipReservedPackage {
		t.Fatalf("expected reserved pnpm skip, got %+v", skipped)
	}
	if _, _, err := tool.resolveExplicitTargets(names, false); err == nil {
		t.Fatal("expected explicit-mode resolution to reject reserved package")
	}
}

func TestManagerScopedMutexSerializesPackageMutations(t *testing.T) {
	tool, paths, _, _ := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
	command := npmFake()
	stream := &fakeExecutor{}

	var active int32
	var maxActive int32
	stream.setFunc(func(spec CommandSpec) CommandResult {
		current := atomic.AddInt32(&active, 1)
		for {
			observed := atomic.LoadInt32(&maxActive)
			if current <= observed || atomic.CompareAndSwapInt32(&maxActive, observed, current) {
				break
			}
		}
		time.Sleep(20 * time.Millisecond)
		atomic.AddInt32(&active, -1)
		return CommandResult{Stdout: "ok"}
	})
	tool.SetCommandRunnersForTesting(command.Run, command.Run)
	tool.SetStreamRunnersForTesting(stream.Stream, stream.Stream)

	var wg sync.WaitGroup
	for _, name := range []string{"typescript", "eslint"} {
		wg.Add(1)
		go func(name string) {
			defer wg.Done()
			if _, err := tool.npmManager().InstallGlobalPackage(name, "", nil); err != nil {
				t.Errorf("install %s failed: %v", name, err)
			}
		}(name)
	}
	wg.Wait()
	if maxActive > 1 {
		t.Fatalf("expected manager-scoped serialization, saw %d concurrent mutations", maxActive)
	}
}
