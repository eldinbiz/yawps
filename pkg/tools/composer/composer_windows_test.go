//go:build windows

package composer

import (
	"os/exec"
	"testing"

	"yawps/pkg/platform"
	"yawps/pkg/runtime"
)

func TestComposerCommandsUseHiddenWindowOnWindows(t *testing.T) {
	tmp := t.TempDir()
	paths := platform.NewPaths(tmp)
	reg := runtime.NewRegistry(paths, platform.NewEnvManager(platform.NewMemoryEnvStore()), platform.NewDefaultJunctionOps())
	compTool := NewTool(reg)

	cmd := compTool.newCmd("cmd.exe", "/c", "echo", "ok")
	if cmd.SysProcAttr == nil || !cmd.SysProcAttr.HideWindow {
		t.Fatalf("expected newCmd to set SysProcAttr.HideWindow=true, got %+v", cmd.SysProcAttr)
	}
	if cmd.SysProcAttr.CreationFlags != 0 {
		t.Fatalf("expected CreationFlags == 0 (no CREATE_NO_WINDOW), got 0x%x", cmd.SysProcAttr.CreationFlags)
	}

	// Custom makeCmd test seam must still receive ConfigureHiddenCmd
	compTool.SetTestSeams("", "", nil, nil, nil, func(name string, args ...string) *exec.Cmd {
		return exec.Command("cmd.exe", "/c", "composer", "--version")
	})

	cur := &runtime.VersionInfo{ExecutablePath: `C:\yawps\engines\php\current\php.exe`}
	verCmd := compTool.buildVersionCmd(cur, `C:\yawps\tools\composer\bin\composer.bat`, `C:\yawps\tools\composer\bin\composer.phar`)
	if verCmd == nil {
		t.Fatal("expected non-nil buildVersionCmd")
	}
	if verCmd.SysProcAttr == nil || !verCmd.SysProcAttr.HideWindow {
		t.Fatalf("expected buildVersionCmd with custom makeCmd seam to set HideWindow=true, got %+v", verCmd.SysProcAttr)
	}
	if verCmd.SysProcAttr.CreationFlags != 0 {
		t.Fatalf("expected buildVersionCmd CreationFlags == 0, got 0x%x", verCmd.SysProcAttr.CreationFlags)
	}
}
