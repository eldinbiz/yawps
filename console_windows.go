//go:build windows

package main

import (
	"os"
	"os/exec"
	"syscall"
)

func attachParentConsole() {
	hStdout, _ := syscall.GetStdHandle(syscall.STD_OUTPUT_HANDLE)
	hStderr, _ := syscall.GetStdHandle(syscall.STD_ERROR_HANDLE)

	fileType, _ := syscall.GetFileType(hStdout)
	if fileType != syscall.FILE_TYPE_UNKNOWN && hStdout != 0 && hStdout != syscall.InvalidHandle {
		os.Stdout = os.NewFile(uintptr(hStdout), "/dev/stdout")
		if hStderr != 0 && hStderr != syscall.InvalidHandle {
			os.Stderr = os.NewFile(uintptr(hStderr), "/dev/stderr")
		}
		return
	}

	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	attachConsole := kernel32.NewProc("AttachConsole")
	r, _, _ := attachConsole.Call(^uintptr(0)) // ATTACH_PARENT_PROCESS (-1)
	if r != 0 {
		if stdout, err := os.OpenFile("CONOUT$", os.O_WRONLY, 0); err == nil {
			os.Stdout = stdout
		}
		if stderr, err := os.OpenFile("CONOUT$", os.O_WRONLY, 0); err == nil {
			os.Stderr = stderr
		}
	}
}

func openFolderNative(targetPath string) error {
	cmd := exec.Command("explorer.exe", targetPath)
	return cmd.Start()
}
