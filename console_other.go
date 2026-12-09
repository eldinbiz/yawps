//go:build !windows

package main

import "fmt"

func attachParentConsole() {}

func openFolderNative(targetPath string) error {
	return fmt.Errorf("explorer.exe is only available on Windows (target: %s)", targetPath)
}
