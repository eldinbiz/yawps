//go:build !windows

package platform

import "os/exec"

// ConfigureHiddenCmd is a no-op on non-Windows platforms.
func ConfigureHiddenCmd(cmd *exec.Cmd) {}
