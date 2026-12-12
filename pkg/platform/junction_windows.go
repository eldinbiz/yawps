//go:build windows

package platform

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

type WindowsJunctionOps struct{}

func NewDefaultJunctionOps() JunctionOps {
	return &WindowsJunctionOps{}
}

func (w *WindowsJunctionOps) Remove(linkPath string) error {
	fi, err := os.Lstat(linkPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	if fi.IsDir() || fi.Mode()&os.ModeSymlink != 0 || fi.Mode()&os.ModeIrregular != 0 {
		cmd := exec.Command("cmd.exe", "/c", "rmdir", linkPath)
		ConfigureHiddenCmd(cmd)
		_ = cmd.Run()
	}
	err = os.Remove(linkPath)
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

func (w *WindowsJunctionOps) Create(linkPath, targetPath string) error {
	if err := w.Remove(linkPath); err != nil {
		return fmt.Errorf("failed to remove existing junction: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(linkPath), 0755); err != nil {
		return err
	}

	cmd := exec.Command("cmd.exe", "/c", "mklink", "/J", linkPath, targetPath)
	ConfigureHiddenCmd(cmd)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to create directory junction: %s (%w)", string(out), err)
	}
	return nil
}

func (w *WindowsJunctionOps) ReadTarget(linkPath string) (string, error) {
	fi, err := os.Lstat(linkPath)
	if err != nil {
		return "", err
	}

	if fi.Mode()&os.ModeSymlink == 0 && fi.Mode()&os.ModeIrregular == 0 && !fi.IsDir() {
		return "", fmt.Errorf("%s is not a junction or directory", linkPath)
	}

	target, err := os.Readlink(linkPath)
	if err != nil {
		return "", err
	}

	if !filepath.IsAbs(target) {
		target = filepath.Join(filepath.Dir(linkPath), target)
	}
	target = filepath.Clean(target)

	// Guard against dangling junctions pointing to deleted directories
	tInfo, err := os.Stat(target)
	if err != nil || !tInfo.IsDir() {
		return "", fmt.Errorf("junction target %s does not exist", target)
	}
	return target, nil
}
