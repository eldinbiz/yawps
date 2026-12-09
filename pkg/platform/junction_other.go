//go:build !windows

package platform

import (
	"fmt"
	"os"
	"path/filepath"
)

type PosixJunctionOps struct{}

func NewDefaultJunctionOps() JunctionOps {
	return &PosixJunctionOps{}
}

func (p *PosixJunctionOps) Remove(linkPath string) error {
	if _, err := os.Lstat(linkPath); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	err := os.Remove(linkPath)
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

func (p *PosixJunctionOps) Create(linkPath, targetPath string) error {
	if err := p.Remove(linkPath); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(linkPath), 0755); err != nil {
		return err
	}
	return os.Symlink(targetPath, linkPath)
}

func (p *PosixJunctionOps) ReadTarget(linkPath string) (string, error) {
	if _, err := os.Lstat(linkPath); err != nil {
		return "", err
	}
	target, err := os.Readlink(linkPath)
	if err != nil {
		return "", err
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(filepath.Dir(linkPath), target)
	}
	target = filepath.Clean(target)
	tInfo, err := os.Stat(target)
	if err != nil || !tInfo.IsDir() {
		return "", fmt.Errorf("junction target %s does not exist", target)
	}
	return target, nil
}
