package pkgman

import (
	"errors"
	"testing"

	"yawps/pkg/platform"
)

func newTestTool(t *testing.T) *Tool {
	t.Helper()
	paths := platform.NewPaths(t.TempDir())
	env := platform.NewEnvManager(platform.NewMemoryEnvStore())
	return newTool(paths, env, nil)
}

func TestToolManagerAndCorepackCommandSeams(t *testing.T) {
	tool := newTestTool(t)
	tool.SetCommandRunnersForTesting(
		func(spec CommandSpec) CommandResult {
			return CommandResult{Stdout: "pnpm 9.12.0"}
		},
		func(spec CommandSpec) CommandResult {
			return CommandResult{Stdout: "0.31.0"}
		},
	)
	tool.SetStreamRunnersForTesting(
		func(spec CommandSpec, onLine func(string)) (string, error) {
			if onLine != nil {
				onLine("manager stream")
			}
			return "manager stream", nil
		},
		func(spec CommandSpec, onLine func(string)) (string, error) {
			if onLine != nil {
				onLine("corepack stream")
			}
			return "corepack stream", nil
		},
	)

	managerRes := tool.execManager(CommandSpec{Name: "pnpm", Args: []string{"--version"}})
	if managerRes.Err != nil || managerRes.Stdout != "pnpm 9.12.0" {
		t.Fatalf("manager runner returned %+v", managerRes)
	}
	corepackRes := tool.execCorepack(CommandSpec{Name: "corepack", Args: []string{"--version"}})
	if corepackRes.Err != nil || corepackRes.Stdout != "0.31.0" {
		t.Fatalf("corepack runner returned %+v", corepackRes)
	}

	var lines []string
	if output, err := tool.streamManager(CommandSpec{Name: "pnpm"}, func(line string) { lines = append(lines, line) }); err != nil || output != "manager stream" {
		t.Fatalf("manager stream returned %q, %v", output, err)
	}
	if output, err := tool.streamCorepack(CommandSpec{Name: "corepack"}, func(line string) { lines = append(lines, line) }); err != nil || output != "corepack stream" {
		t.Fatalf("corepack stream returned %q, %v", output, err)
	}
	if len(lines) != 2 || lines[0] != "manager stream" || lines[1] != "corepack stream" {
		t.Fatalf("unexpected streamed lines: %#v", lines)
	}
}

func TestToolEnvironmentHomeAndManagerDetectionSeams(t *testing.T) {
	tool := newTestTool(t)

	tool.SetLookupEnvForTesting(func(key string) (string, bool) {
		if key == "PNPM_HOME" {
			return "C:\\Users\\tester\\AppData\\Local\\pnpm", true
		}
		return "", false
	})
	if got, ok := tool.lookupEnv("PNPM_HOME"); !ok || got == "" {
		t.Fatalf("environment seam returned %q, %v", got, ok)
	}

	tool.SetUserHomeDirForTesting(func() (string, error) {
		return "C:\\Users\\tester", nil
	})
	if home, err := tool.userHomeDir(); err != nil || home != "C:\\Users\\tester" {
		t.Fatalf("home seam returned %q, %v", home, err)
	}

	tool.SetManagerDetectorForTesting(func(id string) (PackageManagerStatus, error) {
		status := NewPackageManagerStatus()
		status.ID = id
		status.Variant = "npm"
		status.Available = true
		return status, nil
	})
	status, err := tool.detectManagerStatus("npm")
	if err != nil || status.ID != "npm" || !status.Available || status.Variant != "npm" {
		t.Fatalf("manager detector seam returned %+v, %v", status, err)
	}

	tool.SetManagerDetectorForTesting(func(string) (PackageManagerStatus, error) {
		return PackageManagerStatus{}, errors.New("detection failed")
	})
	if _, err := tool.detectManagerStatus("pnpm"); err == nil {
		t.Fatal("expected detection error")
	}
}
