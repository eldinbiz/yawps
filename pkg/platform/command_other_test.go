//go:build !windows

package platform

import (
	"os/exec"
	"strings"
	"sync"
	"testing"
)

func TestConfigureCommandNonWindowsStaysNoOpForHiddenWindow(t *testing.T) {
	dir := t.TempDir()
	cmd := exec.Command("true")
	ConfigureCommand(cmd, dir, map[string]string{"YAWPS_TEST_OVERRIDE": "1"}, nil)

	if cmd.SysProcAttr != nil {
		t.Fatalf("expected no SysProcAttr on non-Windows, got %#v", cmd.SysProcAttr)
	}
	if cmd.Dir != dir {
		t.Fatalf("expected neutral command dir %q, got %q", dir, cmd.Dir)
	}
}

func TestRunStreamingCommandDrainsInterleavedOutput(t *testing.T) {
	script := `i=0; while [ $i -lt 40 ]; do echo "stdout-$i"; echo "stderr-$i" >&2; i=$((i+1)); done`
	cmd := exec.Command("sh", "-c", script)
	ConfigureCommand(cmd, t.TempDir(), nil, nil)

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
		t.Fatalf("expected 80 streamed lines drained before Wait, got %d", streamed)
	}
	if !strings.Contains(output, "stdout-39") || !strings.Contains(output, "stderr-39") {
		t.Fatalf("unexpected combined output %q", output)
	}
}
