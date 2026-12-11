//go:build windows

package platform

import (
	"os/exec"
	"syscall"
)

// ConfigureHiddenCmd hides a child console window on Windows without setting
// CREATE_NO_WINDOW (which causes console grandchildren to flash visible windows)
// or CREATE_NEW_CONSOLE (which breaks Ctrl+C propagation in CLI mode).
func ConfigureHiddenCmd(cmd *exec.Cmd) {
	if cmd == nil {
		return
	}
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.HideWindow = true
}
