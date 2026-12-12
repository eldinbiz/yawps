//go:build windows

package platform

import (
	"os/exec"
	"syscall"
	"testing"
)

func TestConfigureHiddenCmdNilSafe(t *testing.T) {
	ConfigureHiddenCmd(nil)
}

func TestConfigureHiddenCmdInitializesHideWindowWithoutCreationFlags(t *testing.T) {
	cmd := exec.Command("cmd.exe", "/c", "echo", "ok")
	ConfigureHiddenCmd(cmd)

	if cmd.SysProcAttr == nil {
		t.Fatal("expected SysProcAttr to be initialized")
	}
	if !cmd.SysProcAttr.HideWindow {
		t.Fatal("expected SysProcAttr.HideWindow to be true")
	}
	if cmd.SysProcAttr.CreationFlags != 0 {
		t.Fatalf("expected CreationFlags == 0 (no CREATE_NO_WINDOW or CREATE_NEW_CONSOLE), got 0x%x", cmd.SysProcAttr.CreationFlags)
	}
}

func TestConfigureHiddenCmdPreservesExistingSysProcAttr(t *testing.T) {
	cmd := exec.Command("cmd.exe")
	cmd.SysProcAttr = &syscall.SysProcAttr{
		NoInheritHandles: true,
		CmdLine:          "custom-args",
	}

	ConfigureHiddenCmd(cmd)

	if !cmd.SysProcAttr.HideWindow {
		t.Fatal("expected SysProcAttr.HideWindow to be true")
	}
	if !cmd.SysProcAttr.NoInheritHandles {
		t.Fatal("expected NoInheritHandles to be preserved")
	}
	if cmd.SysProcAttr.CmdLine != "custom-args" {
		t.Fatalf("expected CmdLine preserved, got %q", cmd.SysProcAttr.CmdLine)
	}
}
