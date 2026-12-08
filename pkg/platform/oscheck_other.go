//go:build !windows

package platform

import (
	"fmt"
	"os"
	"runtime"
)

func ShowNativeAlert(title, message string) {
	fmt.Fprintf(os.Stderr, "%s: %s\n", title, message)
}

func GetWindowsVersionInfo() WindowsVersionInfo {
	return WindowsVersionInfo{
		IsWindows:    false,
		IsSupported:  false,
		Kernel:       runtime.GOOS,
		OSName:       runtime.GOOS,
		ErrorMessage: fmt.Sprintf("YAWPS requires Windows 10 or Windows 11 (detected %s).", runtime.GOOS),
	}
}
