package platform

import (
	"bufio"
	"bytes"
	"io"
	"os"
	"os/exec"
	"sort"
	"strings"
	"sync"
)

// MergeEnv returns base with unset keys removed and overrides applied. Keys are
// matched case-insensitively and override entries are collapsed to one entry per
// key (last key in sorted order wins) and appended in sorted order so repeated
// calls produce stable child-process environments.
func MergeEnv(base []string, overrides map[string]string, unsetKeys []string) []string {
	blocked := make(map[string]struct{}, len(unsetKeys)+len(overrides))
	for _, key := range unsetKeys {
		if normalized := normalizeEnvKey(key); normalized != "" {
			blocked[normalized] = struct{}{}
		}
	}

	type overrideEntry struct {
		key   string
		value string
	}
	overrideKeys := make([]string, 0, len(overrides))
	for key := range overrides {
		overrideKeys = append(overrideKeys, key)
	}
	sort.Strings(overrideKeys)

	canonicalOverrides := make(map[string]overrideEntry, len(overrides))
	for _, key := range overrideKeys {
		normalized := normalizeEnvKey(key)
		if normalized == "" {
			continue
		}
		blocked[normalized] = struct{}{}
		canonicalOverrides[normalized] = overrideEntry{key: strings.TrimSpace(key), value: overrides[key]}
	}

	merged := make([]string, 0, len(base)+len(canonicalOverrides))
	for _, entry := range base {
		key := entry
		if eq := strings.IndexByte(entry, '='); eq >= 0 {
			key = entry[:eq]
		}
		if _, skip := blocked[normalizeEnvKey(key)]; skip {
			continue
		}
		merged = append(merged, entry)
	}

	overrideNorms := make([]string, 0, len(canonicalOverrides))
	for normalized := range canonicalOverrides {
		overrideNorms = append(overrideNorms, normalized)
	}
	sort.Strings(overrideNorms)
	for _, normalized := range overrideNorms {
		entry := canonicalOverrides[normalized]
		merged = append(merged, entry.key+"="+entry.value)
	}
	return merged
}

func normalizeEnvKey(key string) string {
	return strings.ToUpper(strings.TrimSpace(key))
}

// MergeCommandEnv merges overrides/unsets into the current process environment.
func MergeCommandEnv(overrides map[string]string, unsetKeys []string) []string {
	return MergeEnv(os.Environ(), overrides, unsetKeys)
}

// NeutralTempDir returns preferred when it is an existing directory, otherwise
// the OS temporary directory when available, otherwise an empty string.
func NeutralTempDir(preferred string) string {
	if candidate := strings.TrimSpace(preferred); candidate != "" {
		if fi, err := os.Stat(candidate); err == nil && fi.IsDir() {
			return candidate
		}
	}
	if fallback := strings.TrimSpace(os.TempDir()); fallback != "" {
		if fi, err := os.Stat(fallback); err == nil && fi.IsDir() {
			return fallback
		}
	}
	return ""
}

// ConfigureCommand applies shared hidden-window, neutral working-directory, and
// merged-environment behavior to a child command. workDir may be empty to use
// the OS temporary directory.
func ConfigureCommand(cmd *exec.Cmd, workDir string, envOverrides map[string]string, unsetKeys []string) {
	if cmd == nil {
		return
	}
	ConfigureHiddenCmd(cmd)
	if dir := NeutralTempDir(workDir); dir != "" {
		cmd.Dir = dir
	}
	cmd.Env = MergeCommandEnv(envOverrides, unsetKeys)
}

// RunHiddenCommand runs cmd with stdout/stderr captured separately. Callers
// should configure the command with ConfigureCommand first.
func RunHiddenCommand(cmd *exec.Cmd) (stdout, stderr []byte, err error) {
	if cmd == nil {
		return nil, nil, nil
	}
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	err = cmd.Run()
	return outBuf.Bytes(), errBuf.Bytes(), err
}

// RunStreamingCommand starts cmd, forwards complete stdout/stderr lines to
// onLine, drains both pipes before Wait, and returns the combined output.
// Callers should configure the command with ConfigureCommand first.
func RunStreamingCommand(cmd *exec.Cmd, onLine func(string)) (string, error) {
	if cmd == nil {
		return "", nil
	}
	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return "", err
	}
	defer stdoutPipe.Close()
	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		return "", err
	}
	defer stderrPipe.Close()
	if err := cmd.Start(); err != nil {
		return "", err
	}

	var mu sync.Mutex
	var callbackMu sync.Mutex
	var output strings.Builder
	var scanErr error
	var wg sync.WaitGroup

	readScanner := func(r io.Reader) {
		defer wg.Done()
		scanner := bufio.NewScanner(r)
		buf := make([]byte, 0, 64*1024)
		scanner.Buffer(buf, 1024*1024)
		for scanner.Scan() {
			text := scanner.Text()
			mu.Lock()
			output.WriteString(text)
			output.WriteByte('\n')
			mu.Unlock()
			if onLine != nil {
				callbackMu.Lock()
				onLine(text)
				callbackMu.Unlock()
			}
		}
		if err := scanner.Err(); err != nil {
			mu.Lock()
			if scanErr == nil {
				scanErr = err
			}
			mu.Unlock()
		}
	}

	wg.Add(2)
	go readScanner(stdoutPipe)
	go readScanner(stderrPipe)

	// Both pipes must be fully drained before Wait reaps the process.
	wg.Wait()
	waitErr := cmd.Wait()

	mu.Lock()
	fullOutput := output.String()
	streamErr := scanErr
	mu.Unlock()
	if waitErr == nil && streamErr != nil {
		return fullOutput, streamErr
	}
	return fullOutput, waitErr
}
