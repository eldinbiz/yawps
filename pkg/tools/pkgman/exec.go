package pkgman

import (
	"os/exec"

	"yawps/pkg/platform"
)

// CommandSpec describes a hidden subprocess invocation.
type CommandSpec struct {
	Name    string
	Args    []string
	Env     map[string]string
	Unset   []string
	WorkDir string
}

// CommandResult captures a completed subprocess.
type CommandResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
	Err      error
}

type CommandRunner func(spec CommandSpec) CommandResult
type StreamRunner func(spec CommandSpec, onLine func(string)) (string, error)

func defaultCommandRunner(spec CommandSpec) CommandResult {
	cmd := exec.Command(spec.Name, spec.Args...)
	platform.ConfigureCommand(cmd, spec.WorkDir, spec.Env, spec.Unset)
	stdout, stderr, err := platform.RunHiddenCommand(cmd)
	exitCode := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		}
	}
	return CommandResult{Stdout: string(stdout), Stderr: string(stderr), ExitCode: exitCode, Err: err}
}

func defaultStreamRunner(spec CommandSpec, onLine func(string)) (string, error) {
	cmd := exec.Command(spec.Name, spec.Args...)
	platform.ConfigureCommand(cmd, spec.WorkDir, spec.Env, spec.Unset)
	return platform.RunStreamingCommand(cmd, onLine)
}
