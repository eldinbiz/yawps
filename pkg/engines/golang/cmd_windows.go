//go:build windows

package golang

import (
	"os/exec"
	"syscall"
)

func configureHiddenCmd(cmd *exec.Cmd) {
	if cmd == nil {
		return
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}
