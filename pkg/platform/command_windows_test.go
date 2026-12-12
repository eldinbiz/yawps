//go:build windows

package platform

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func writeBatchScript(t *testing.T, dir, name, body string) {
	t.Helper()
	body = strings.ReplaceAll(body, "\n", "\r\n")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestConfigureCommandHidesWindowAndAppliesNeutralEnvironment(t *testing.T) {
	dir := t.TempDir()
	cmd := exec.Command("cmd.exe", "/c", "echo", "ok")
	ConfigureCommand(cmd, dir, map[string]string{
		"YAWPS_TEST_OVERRIDE": "1",
	}, []string{"YAWPS_TEST_UNSET"})

	if cmd.SysProcAttr == nil || !cmd.SysProcAttr.HideWindow {
		t.Fatal("expected ConfigureCommand to set HideWindow")
	}
	if cmd.SysProcAttr.CreationFlags != 0 {
		t.Fatalf("expected no creation flags, got 0x%x", cmd.SysProcAttr.CreationFlags)
	}
	if cmd.Dir != dir {
		t.Fatalf("expected neutral command dir %q, got %q", dir, cmd.Dir)
	}

	overrides := 0
	for _, entry := range cmd.Env {
		if entry == "YAWPS_TEST_OVERRIDE=1" {
			overrides++
		}
		if strings.HasPrefix(strings.ToUpper(entry), "YAWPS_TEST_UNSET=") {
			t.Fatalf("expected unset env key to be removed, got %q", entry)
		}
	}
	if overrides != 1 {
		t.Fatalf("expected exactly one override env entry, got %d", overrides)
	}
}

func TestRunStreamingCommandDrainsInterleavedWindowsOutput(t *testing.T) {
	dir := t.TempDir()
	writeBatchScript(t, dir, "stream.cmd", "@echo off\nfor /L %%i in (1,1,40) do (\n  echo stdout-%%i\n  echo stderr-%%i 1>&2\n)\n")

	cmd := exec.Command("cmd.exe", "/c", "stream.cmd")
	ConfigureCommand(cmd, dir, nil, nil)

	var mu sync.Mutex
	var lines []string
	output, err := RunStreamingCommand(cmd, func(line string) {
		mu.Lock()
		lines = append(lines, line)
		mu.Unlock()
	})
	if err != nil {
		t.Fatalf("RunStreamingCommand failed: %v", err)
	}
	streamed := 0
	for _, line := range lines {
		if strings.HasPrefix(line, "stdout-") || strings.HasPrefix(line, "stderr-") {
			streamed++
		}
	}
	if streamed != 80 {
		t.Fatalf("expected 80 streamed lines drained before Wait, got %d (%#v)", streamed, lines)
	}
	for _, want := range []string{"stdout-1", "stderr-1", "stdout-40", "stderr-40"} {
		if !strings.Contains(output, want) {
			t.Fatalf("expected combined output to contain %q, got %q", want, output)
		}
	}
}

func TestRunHiddenCommandCapturesWindowsOutput(t *testing.T) {
	dir := t.TempDir()
	writeBatchScript(t, dir, "capture.cmd", "@echo off\necho hidden-stdout\necho hidden-stderr 1>&2\n")

	cmd := exec.Command("cmd.exe", "/c", "capture.cmd")
	ConfigureCommand(cmd, dir, nil, nil)
	stdout, stderr, err := RunHiddenCommand(cmd)
	if err != nil {
		t.Fatalf("RunHiddenCommand failed: %v", err)
	}
	if !strings.Contains(string(stdout), "hidden-stdout") || !strings.Contains(string(stderr), "hidden-stderr") {
		t.Fatalf("unexpected captured output stdout=%q stderr=%q", stdout, stderr)
	}
}

func TestRunStreamingCommandSerializesCallbacks(t *testing.T) {
	dir := t.TempDir()
	writeBatchScript(t, dir, "serialize.cmd", "@echo off\nfor /L %%i in (1,1,10) do (\n  echo stdout-%%i\n  echo stderr-%%i 1>&2\n)\n")

	cmd := exec.Command("cmd.exe", "/c", "serialize.cmd")
	ConfigureCommand(cmd, dir, nil, nil)

	var active int32
	var maxActive int32
	output, err := RunStreamingCommand(cmd, func(string) {
		current := atomic.AddInt32(&active, 1)
		for {
			observed := atomic.LoadInt32(&maxActive)
			if current <= observed || atomic.CompareAndSwapInt32(&maxActive, observed, current) {
				break
			}
		}
		time.Sleep(time.Millisecond)
		atomic.AddInt32(&active, -1)
	})
	if err != nil {
		t.Fatalf("RunStreamingCommand failed: %v", err)
	}
	if maxActive > 1 {
		t.Fatalf("expected serialized callbacks, got %d concurrent invocations", maxActive)
	}
	if !strings.Contains(output, "stdout-10") || !strings.Contains(output, "stderr-10") {
		t.Fatalf("unexpected combined output %q", output)
	}
}
