//go:build !windows

package golang

import "os/exec"

func configureHiddenCmd(cmd *exec.Cmd) {}
