package cli

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"yawps/pkg/platform"
	rt "yawps/pkg/runtime"
	"yawps/pkg/tools/pkgman"
)

type cliPkgmanFake struct {
	mu    sync.Mutex
	fn    func(pkgman.CommandSpec) pkgman.CommandResult
	calls []pkgman.CommandSpec
}

func (f *cliPkgmanFake) Run(spec pkgman.CommandSpec) pkgman.CommandResult {
	f.mu.Lock()
	f.calls = append(f.calls, spec)
	fn := f.fn
	f.mu.Unlock()
	if fn == nil {
		return pkgman.CommandResult{}
	}
	return fn(spec)
}

func (f *cliPkgmanFake) Stream(spec pkgman.CommandSpec, onLine func(string)) (string, error) {
	result := f.Run(spec)
	output := result.Stdout + result.Stderr
	if onLine != nil && output != "" {
		for _, line := range strings.Split(strings.TrimRight(output, "\r\n"), "\n") {
			onLine(line)
		}
	}
	return output, result.Err
}

func (f *cliPkgmanFake) reset() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = nil
}

func cliPkgmanCommandLine(spec pkgman.CommandSpec) string {
	return strings.ToLower(spec.Name + " " + strings.Join(spec.Args, " "))
}

func defaultCLIPkgmanFake() *cliPkgmanFake {
	fake := &cliPkgmanFake{}
	fake.fn = func(spec pkgman.CommandSpec) pkgman.CommandResult {
		line := cliPkgmanCommandLine(spec)
		switch {
		case strings.Contains(line, "ls -g --json"):
			return pkgman.CommandResult{Stdout: `{"dependencies":{"npm":{"version":"10.9.0"},"typescript":{"version":"5.4.0"}}}`}
		case strings.Contains(line, "outdated -g --json"):
			return pkgman.CommandResult{Stdout: `{"typescript":{"current":"5.4.0","latest":"5.6.0"}}`, ExitCode: 1, Err: errors.New("exit status 1")}
		case strings.Contains(line, "list -g --json"):
			return pkgman.CommandResult{Stdout: `[{"dependencies":{"typescript":{"version":"5.4.0"},"pnpm":{"version":"9.12.0"}}}]`}
		case strings.Contains(line, "config list --json"):
			return pkgman.CommandResult{Stdout: `{"registry":"https://registry.npmjs.org/"}`}
		case strings.Contains(line, "bin -g"):
			return pkgman.CommandResult{Stdout: `C:\pnpm\bin` + "\n"}
		case strings.Contains(line, "store path"):
			return pkgman.CommandResult{Stdout: `C:\pnpm\store` + "\n"}
		case strings.Contains(line, "yarn") && strings.HasSuffix(line, "--version"):
			return pkgman.CommandResult{Stdout: "1.22.22\n"}
		case strings.Contains(line, "pnpm") && strings.HasSuffix(line, "--version"):
			return pkgman.CommandResult{Stdout: "9.12.0\n"}
		case strings.Contains(line, "corepack") && strings.HasSuffix(line, "--version"):
			return pkgman.CommandResult{Stdout: "0.31.0\n"}
		case strings.Contains(line, "global bin"):
			return pkgman.CommandResult{Stdout: `C:\Yarn\bin` + "\n"}
		case strings.Contains(line, "global dir"):
			return pkgman.CommandResult{Stdout: ""}
		case strings.Contains(line, "cache dir"):
			return pkgman.CommandResult{Stdout: `C:\Yarn\Cache` + "\n"}
		case strings.Contains(line, "enable") || strings.Contains(line, "disable") ||
			strings.Contains(line, "install -g") || strings.Contains(line, "cache clean") ||
			strings.Contains(line, "add -g") || strings.Contains(line, "update -g") ||
			strings.Contains(line, "remove -g") || strings.Contains(line, "global add") ||
			strings.Contains(line, "global upgrade") || strings.Contains(line, "global remove") ||
			strings.Contains(line, "cache verify") || strings.Contains(line, "store prune") ||
			strings.Contains(line, "store status"):
			return pkgman.CommandResult{Stdout: "ok\n"}
		default:
			return pkgman.CommandResult{}
		}
	}
	return fake
}

func seedCLINode(t *testing.T, reg *platform.Paths) {
	t.Helper()
	id := "node-v24.11.1-win-x64"
	dir := filepath.Join(reg.EngineVersionsDir("node"), id)
	if err := os.MkdirAll(filepath.Join(dir, "node_modules", "npm", "bin"), 0755); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{
		filepath.Join(dir, "node.exe"),
		filepath.Join(dir, "npm.cmd"),
		filepath.Join(dir, "node_modules", "npm", "bin", "npm-cli.js"),
	} {
		if err := os.WriteFile(file, []byte("exe"), 0755); err != nil {
			t.Fatal(err)
		}
	}
	sidecar := map[string]interface{}{"lts": "Krypton", "npm": "10.9.0", "modules": "137", "arch": "x64", "date": "2025-03-01", "security": false}
	raw, _ := json.Marshal(sidecar)
	if err := os.WriteFile(filepath.Join(dir, ".yawps-node.json"), raw, 0644); err != nil {
		t.Fatal(err)
	}
	if err := platform.NewDefaultJunctionOps().Create(reg.EngineCurrentLink("node"), dir); err != nil {
		t.Fatal(err)
	}
}

func configureCLIPkgman(t *testing.T, runner *Runner, reg *rt.Registry, fake *cliPkgmanFake) (*platform.MemoryEnvStore, string, string) {
	t.Helper()
	store := reg.Env().Store.(*platform.MemoryEnvStore)
	home := t.TempDir()
	binDir := filepath.Join(t.TempDir(), "bin")
	prefix := filepath.Join(t.TempDir(), "npm-prefix")
	for _, name := range []string{"pnpm.cmd", "yarn.cmd"} {
		path := filepath.Join(binDir, name)
		if err := os.MkdirAll(binDir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("bin"), 0755); err != nil {
			t.Fatal(err)
		}
	}
	runner.Pkgman.SetUserHomeDirForTesting(func() (string, error) { return home, nil })
	runner.Pkgman.SetLookupEnvForTesting(func(key string) (string, bool) {
		if key == "NPM_CONFIG_PREFIX" {
			return prefix, true
		}
		return "", false
	})
	runner.Pkgman.SetLookPathForTesting(func(name string) (string, error) {
		path := filepath.Join(binDir, name+".cmd")
		if name == "corepack" {
			return "", errors.New("missing")
		}
		if _, err := os.Stat(path); err == nil {
			return path, nil
		}
		return "", errors.New("missing")
	})
	runner.Pkgman.SetCommandRunnersForTesting(fake.Run, fake.Run)
	runner.Pkgman.SetStreamRunnersForTesting(fake.Stream, fake.Stream)
	return store, prefix, home
}

func TestCLIPkgmanReadOnlyStatusAndHelp(t *testing.T) {
	runner, out, errBuf, reg, _ := newTestCLI(t)
	runner.Pkgman.SetUserHomeDirForTesting(func() (string, error) { return t.TempDir(), nil })
	runner.Pkgman.SetLookupEnvForTesting(func(string) (string, bool) { return "", false })
	runner.Pkgman.SetLookPathForTesting(func(string) (string, error) { return "", errors.New("missing") })
	fake := &cliPkgmanFake{}
	runner.Pkgman.SetCommandRunnersForTesting(fake.Run, fake.Run)
	runner.Pkgman.SetStreamRunnersForTesting(fake.Stream, fake.Stream)
	_ = reg

	for _, args := range [][]string{
		{"pkgman", "status"},
		{"npm", "status"},
		{"pnpm", "status"},
		{"yarn", "status"},
		{"corepack", "status"},
	} {
		out.Reset()
		errBuf.Reset()
		if _, code := runner.Run(args); code != 0 {
			t.Fatalf("%v should exit 0 on fresh runner, code=%d err=%q", args, code, errBuf.String())
		}
	}

	// Mutations still fail when Node is unavailable.
	errBuf.Reset()
	if _, code := runner.Run([]string{"npm", "install", "typescript"}); code != 1 {
		t.Fatalf("expected npm install dependency failure, got %d", code)
	}
	errBuf.Reset()
	if _, code := runner.Run([]string{"corepack", "install"}); code != 1 {
		t.Fatalf("expected corepack install dependency failure, got %d", code)
	}

	// Read-only subcommands must reject unexpected flags/arguments.
	invalid := [][]string{
		{"npm", "status", "--bogus"},
		{"pnpm", "status", "--bogus"},
		{"yarn", "status", "--bogus"},
		{"pkgman", "status", "--bogus"},
		{"pkgman", "status", "extra"},
		{"corepack", "status", "--bogus"},
		{"corepack", "install", "--bogus"},
		{"corepack", "enable", "--bogus"},
		{"corepack", "disable", "--bogus"},
		{"npm", "settings", "list", "--bogus"},
	}
	for _, args := range invalid {
		out.Reset()
		errBuf.Reset()
		if _, code := runner.Run(args); code != 1 {
			t.Fatalf("%v should exit 1, code=%d out=%q err=%q", args, code, out.String(), errBuf.String())
		}
		if strings.TrimSpace(errBuf.String()) == "" {
			t.Fatalf("%v should print usage to stderr", args)
		}
	}

	out.Reset()
	if _, code := runner.Run([]string{"--help"}); code != 0 {
		t.Fatal("help failed")
	}
	for _, want := range []string{"node list-remote", "npm|pnpm|yarn status", "corepack", "pkgman status", "Node Package Managers"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("expected help to contain %q, got:\n%s", want, out.String())
		}
	}
	out.Reset()
	if _, code := runner.Run([]string{"status"}); code != 0 {
		t.Fatalf("status failed: %s", errBuf.String())
	}
	if !strings.Contains(out.String(), "node") || !strings.Contains(out.String(), "pkgman") || !strings.Contains(out.String(), "Node Package Managers") {
		t.Fatalf("expected status to include node and Node Package Managers, got:\n%s", out.String())
	}
}

func TestCLIPkgmanMutationsAndYarnGuidance(t *testing.T) {
	runner, out, errBuf, reg, _ := newTestCLI(t)
	seedCLINode(t, reg.Paths())
	fake := defaultCLIPkgmanFake()
	store, prefix, home := configureCLIPkgman(t, runner, reg, fake)

	// packages
	out.Reset()
	if _, code := runner.Run([]string{"npm", "packages"}); code != 0 || !strings.Contains(out.String(), "typescript") {
		t.Fatalf("unexpected npm packages: code=%d out=%q err=%q", code, out.String(), errBuf.String())
	}
	originalFn := fake.fn
	fake.fn = func(spec pkgman.CommandSpec) pkgman.CommandResult {
		line := cliPkgmanCommandLine(spec)
		if strings.Contains(line, "outdated -g --json") {
			return pkgman.CommandResult{Stdout: `{}`}
		}
		return originalFn(spec)
	}
	out.Reset()
	if _, code := runner.Run([]string{"npm", "packages", "--outdated"}); code != 0 || !strings.Contains(out.String(), "No outdated global npm packages") {
		t.Fatalf("unexpected npm outdated empty output: code=%d out=%q err=%q", code, out.String(), errBuf.String())
	}
	fake.fn = originalFn

	// install + reserved rejection
	out.Reset()
	if _, code := runner.Run([]string{"npm", "install", "typescript"}); code != 0 {
		t.Fatalf("npm install failed: %s", errBuf.String())
	}
	if !strings.Contains(out.String(), "Succeeded: typescript") {
		t.Fatalf("unexpected npm install output: %s", out.String())
	}
	errBuf.Reset()
	if _, code := runner.Run([]string{"npm", "install", "npm"}); code != 1 || !strings.Contains(errBuf.String(), "managed by Node/Corepack") {
		t.Fatalf("expected reserved install rejection, code=%d err=%q", code, errBuf.String())
	}

	// bulk update skips reserved with code label
	out.Reset()
	if _, code := runner.Run([]string{"npm", "update", "--all"}); code != 0 {
		t.Fatalf("npm update all failed: %s", errBuf.String())
	}
	if !strings.Contains(out.String(), "npm - reserved package") || !strings.Contains(out.String(), "Succeeded: typescript") {
		t.Fatalf("expected reserved skip label, got %s", out.String())
	}

	// mixed remove succeeds, reserved-only fails
	out.Reset()
	if _, code := runner.Run([]string{"npm", "remove", "pnpm", "typescript"}); code != 0 {
		t.Fatalf("npm mixed remove failed: %s", errBuf.String())
	}
	if !strings.Contains(out.String(), "pnpm - reserved package") || !strings.Contains(out.String(), "Succeeded: typescript") {
		t.Fatalf("expected mixed remove skip label, got %s", out.String())
	}
	errBuf.Reset()
	if _, code := runner.Run([]string{"npm", "remove", "pnpm"}); code != 1 || !strings.Contains(errBuf.String(), "managed by Node/Corepack") {
		t.Fatalf("expected reserved-only remove failure, code=%d err=%q", code, errBuf.String())
	}

	// PATH status/toggle and non-TTY pre-existing refusal
	out.Reset()
	if _, code := runner.Run([]string{"npm", "path", "status"}); code != 0 || !strings.Contains(out.String(), prefix) {
		t.Fatalf("unexpected npm path status: code=%d out=%q", code, out.String())
	}
	if _, code := runner.Run([]string{"npm", "path", "enable"}); code != 0 {
		t.Fatalf("npm path enable failed: %s", errBuf.String())
	}
	if _, code := runner.Run([]string{"npm", "path", "disable"}); code != 0 {
		t.Fatalf("npm path disable failed: %s", errBuf.String())
	}
	store.UserPath = prefix
	errBuf.Reset()
	if _, code := runner.Run([]string{"npm", "path", "disable"}); code != 1 || !strings.Contains(errBuf.String(), "--force") {
		t.Fatalf("expected non-TTY pre-existing refusal, code=%d err=%q", code, errBuf.String())
	}
	if _, code := runner.Run([]string{"npm", "path", "disable", "--force"}); code != 0 {
		t.Fatalf("forced path disable failed: %s", errBuf.String())
	}

	// TTY confirmation removes a pre-existing entry after explicit confirmation.
	store.UserPath = prefix
	runner.IsTTY = func() bool { return true }
	runner.Stdin = strings.NewReader("y\n")
	if _, code := runner.Run([]string{"npm", "path", "disable"}); code != 0 {
		t.Fatalf("TTY-confirmed path disable failed: %s", errBuf.String())
	}
	if store.UserPath != "" {
		t.Fatalf("expected TTY-confirmed PATH removal, got %q", store.UserPath)
	}
	runner.IsTTY = func() bool { return false }

	// cache verify
	out.Reset()
	if _, code := runner.Run([]string{"npm", "cache", "verify"}); code != 0 || !strings.Contains(out.String(), "cache-verify") {
		t.Fatalf("unexpected npm cache verify: code=%d out=%q err=%q", code, out.String(), errBuf.String())
	}

	// settings set/list/get/unset
	if _, code := runner.Run([]string{"npm", "settings", "set", "registry", "https://example.invalid/"}); code != 0 {
		t.Fatalf("npm settings set failed: %s", errBuf.String())
	}
	out.Reset()
	if _, code := runner.Run([]string{"npm", "settings", "list"}); code != 0 || !strings.Contains(out.String(), "registry") {
		t.Fatalf("unexpected npm settings list: code=%d out=%q err=%q", code, out.String(), errBuf.String())
	}
	out.Reset()
	if _, code := runner.Run([]string{"npm", "settings", "get", "registry"}); code != 0 || !strings.Contains(out.String(), "https://example.invalid/") {
		t.Fatalf("unexpected npm settings get: code=%d out=%q err=%q", code, out.String(), errBuf.String())
	}
	if _, code := runner.Run([]string{"npm", "settings", "unset", "registry"}); code != 0 {
		t.Fatalf("npm settings unset failed: %s", errBuf.String())
	}

	// pnpm packages and Yarn cache dir alias
	out.Reset()
	if _, code := runner.Run([]string{"pnpm", "packages"}); code != 0 || !strings.Contains(out.String(), "typescript") {
		t.Fatalf("unexpected pnpm packages: code=%d out=%q err=%q", code, out.String(), errBuf.String())
	}
	out.Reset()
	if _, code := runner.Run([]string{"yarn", "cache", "dir"}); code != 0 || !strings.Contains(out.String(), "cache-status") {
		t.Fatalf("unexpected yarn cache dir: code=%d out=%q err=%q", code, out.String(), errBuf.String())
	}

	// Manager cleanup honors --keep-corepack-shims and reports reserved purge skips.
	toolDir := reg.Paths().ToolDir("pkgman")
	if err := os.MkdirAll(toolDir, 0755); err != nil {
		t.Fatal(err)
	}
	state := pkgman.NewPkgmanState()
	npmState := pkgman.NewPkgmanManagerState()
	npmState.CurrentGlobalBinDir = prefix
	npmState.OwnedPathEntries = []string{prefix}
	state.Managers["npm"] = npmState
	state.Corepack.Enabled = true
	state.Corepack.ShimsOwned = true
	state.Corepack.ShimsDir = filepath.Join(toolDir, "shims")
	raw, _ := json.Marshal(state)
	if err := os.WriteFile(filepath.Join(toolDir, "state.json"), raw, 0644); err != nil {
		t.Fatal(err)
	}
	store.UserPath = prefix + ";" + filepath.Join(toolDir, "shims")
	out.Reset()
	if _, code := runner.Run([]string{"npm", "cleanup", "--keep-corepack-shims", "-y"}); code != 0 {
		t.Fatalf("npm cleanup failed: %s", errBuf.String())
	}
	if strings.Contains(strings.ToLower(store.UserPath), strings.ToLower(prefix)) || !strings.Contains(strings.ToLower(store.UserPath), "shims") {
		t.Fatalf("expected npm PATH removed and shims preserved, got %q", store.UserPath)
	}
	out.Reset()
	if _, code := runner.Run([]string{"npm", "cleanup", "--purge-packages", "--clean-cache", "-y"}); code != 0 {
		t.Fatalf("npm purge cleanup failed: %s", errBuf.String())
	}
	if !strings.Contains(out.String(), "npm - reserved package") {
		t.Fatalf("expected reserved purge skip label, got %s", out.String())
	}

	// Yarn Classic outdated guidance exits 0.
	out.Reset()
	if _, code := runner.Run([]string{"yarn", "packages", "--outdated"}); code != 0 || !strings.Contains(out.String(), "yarn global upgrade") {
		t.Fatalf("expected Yarn Classic outdated guidance, code=%d out=%q err=%q", code, out.String(), errBuf.String())
	}

	// Yarn Modern global mutation refusal.
	fake.fn = func(spec pkgman.CommandSpec) pkgman.CommandResult {
		line := cliPkgmanCommandLine(spec)
		if strings.Contains(line, "yarn") && strings.HasSuffix(line, "--version") {
			return pkgman.CommandResult{Stdout: "4.5.0\n"}
		}
		if strings.Contains(line, "cache dir") {
			return pkgman.CommandResult{Stdout: `C:\Yarn\Berry\cache` + "\n"}
		}
		return pkgman.CommandResult{}
	}
	errBuf.Reset()
	if _, code := runner.Run([]string{"yarn", "install", "typescript"}); code != 1 ||
		(!strings.Contains(errBuf.String(), "project-local") && !strings.Contains(errBuf.String(), "yarn dlx")) {
		t.Fatalf("expected Yarn Modern refusal, code=%d err=%q", code, errBuf.String())
	}
	_ = home
}

func TestCLIPkgmanStatusReportsDetailedPackagesAndDrift(t *testing.T) {
	runner, out, errBuf, reg, _ := newTestCLI(t)
	seedCLINode(t, reg.Paths())
	fake := defaultCLIPkgmanFake()
	configureCLIPkgman(t, runner, reg, fake)

	toolDir := reg.Paths().ToolDir("pkgman")
	if err := os.MkdirAll(toolDir, 0755); err != nil {
		t.Fatal(err)
	}
	state := pkgman.NewPkgmanState()
	npmState := pkgman.NewPkgmanManagerState()
	npmState.LastNodeAbi = "100"
	npmState.LastNodeVersion = "22.0.0"
	state.Managers["npm"] = npmState
	raw, _ := json.Marshal(state)
	if err := os.WriteFile(filepath.Join(toolDir, "state.json"), raw, 0644); err != nil {
		t.Fatal(err)
	}

	out.Reset()
	errBuf.Reset()
	if _, code := runner.Run([]string{"npm", "status"}); code != 0 {
		t.Fatalf("npm status failed: code=%d err=%q", code, errBuf.String())
	}
	text := out.String()
	if !strings.Contains(text, "2 installed, 1 outdated") {
		t.Fatalf("expected detailed package counts from npm status, got:\n%s", text)
	}
	if !strings.Contains(text, "Drift:") || !strings.Contains(text, "100") || !strings.Contains(text, "137") {
		t.Fatalf("expected drift line with last/current ABI from npm status, got:\n%s", text)
	}
}

func TestCLICorepackBootstrap(t *testing.T) {
	runner, out, errBuf, reg, _ := newTestCLI(t)
	seedCLINode(t, reg.Paths())
	fake := defaultCLIPkgmanFake()
	_, prefix, _ := configureCLIPkgman(t, runner, reg, fake)
	corepackPath := filepath.Join(prefix, "corepack.cmd")
	fake.fn = func(spec pkgman.CommandSpec) pkgman.CommandResult {
		line := cliPkgmanCommandLine(spec)
		switch {
		case strings.Contains(line, "install -g corepack@latest"):
			if err := os.MkdirAll(prefix, 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(corepackPath, []byte("corepack"), 0755); err != nil {
				t.Fatal(err)
			}
			return pkgman.CommandResult{Stdout: "installed\n"}
		case strings.Contains(line, "corepack") && strings.HasSuffix(line, "--version"):
			return pkgman.CommandResult{Stdout: "0.31.0\n"}
		default:
			return pkgman.CommandResult{}
		}
	}

	out.Reset()
	if _, code := runner.Run([]string{"corepack", "install"}); code != 0 {
		t.Fatalf("corepack bootstrap failed: code=%d err=%q", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "Source:         npm") {
		t.Fatalf("expected npm Corepack source after bootstrap, got:\n%s", out.String())
	}
	if _, err := os.Stat(corepackPath); err != nil {
		t.Fatal("expected bootstrapped corepack.cmd")
	}
}

func TestCLICorepackCommands(t *testing.T) {
	runner, out, errBuf, reg, _ := newTestCLI(t)
	seedCLINode(t, reg.Paths())
	writeCorepack := filepath.Join(reg.Paths().EngineCurrentLink("node"), "corepack.cmd")
	if err := os.WriteFile(writeCorepack, []byte("corepack"), 0755); err != nil {
		t.Fatal(err)
	}
	fake := defaultCLIPkgmanFake()
	store, _, _ := configureCLIPkgman(t, runner, reg, fake)
	_ = store

	for _, args := range [][]string{
		{"corepack", "status"},
		{"corepack", "install"},
		{"corepack", "enable"},
		{"corepack", "set-version", "yarn@4.5.0"},
		{"corepack", "disable"},
		{"corepack", "cache", "clean"},
	} {
		out.Reset()
		errBuf.Reset()
		if _, code := runner.Run(args); code != 0 {
			t.Fatalf("%v failed: code=%d err=%q", args, code, errBuf.String())
		}
	}
	if !strings.Contains(out.String(), "Corepack") {
		t.Fatalf("expected Corepack output, got %s", out.String())
	}
}
