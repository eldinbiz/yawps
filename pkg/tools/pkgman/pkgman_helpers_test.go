package pkgman

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"yawps/pkg/platform"
)

type fakeExecutor struct {
	mu    sync.Mutex
	calls []CommandSpec
	fn    func(CommandSpec) CommandResult
}

func (f *fakeExecutor) Run(spec CommandSpec) CommandResult {
	f.mu.Lock()
	f.calls = append(f.calls, spec)
	fn := f.fn
	f.mu.Unlock()
	if fn != nil {
		return fn(spec)
	}
	return CommandResult{}
}

func (f *fakeExecutor) Stream(spec CommandSpec, onLine func(string)) (string, error) {
	result := f.Run(spec)
	output := result.Stdout + result.Stderr
	if onLine != nil {
		for _, line := range strings.Split(strings.TrimRight(output, "\r\n"), "\n") {
			if line != "" {
				onLine(line)
			}
		}
	}
	return output, result.Err
}

func (f *fakeExecutor) setFunc(fn func(CommandSpec) CommandResult) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.fn = fn
}

func (f *fakeExecutor) snapshot() []CommandSpec {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]CommandSpec, len(f.calls))
	copy(out, f.calls)
	return out
}

func (f *fakeExecutor) reset() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = nil
}

func commandLine(spec CommandSpec) string {
	return spec.Name + " " + strings.Join(spec.Args, " ")
}

func callsContaining(specs []CommandSpec, parts ...string) []CommandSpec {
	out := make([]CommandSpec, 0)
	for _, spec := range specs {
		line := strings.ToLower(commandLine(spec))
		matched := true
		for _, part := range parts {
			if !strings.Contains(line, strings.ToLower(part)) {
				matched = false
				break
			}
		}
		if matched {
			out = append(out, spec)
		}
	}
	return out
}

func newPkgmanHarness(t *testing.T) (*Tool, *platform.Paths, *platform.MemoryEnvStore, string) {
	t.Helper()
	tmp := t.TempDir()
	paths := platform.NewPaths(filepath.Join(tmp, "yawps"))
	store := platform.NewMemoryEnvStore()
	env := platform.NewEnvManager(store)
	tool := newTool(paths, env, nil)
	home := filepath.Join(tmp, "home")
	if err := os.MkdirAll(home, 0755); err != nil {
		t.Fatal(err)
	}
	tool.SetUserHomeDirForTesting(func() (string, error) { return home, nil })
	tool.SetLookupEnvForTesting(func(string) (string, bool) { return "", false })
	tool.SetLookPathForTesting(func(string) (string, error) { return "", errors.New("not found") })
	return tool, paths, store, home
}

type nodeSeedOptions struct {
	Major      int
	ABI        string
	NPMVersion string
	LTS        string
	CreateLink bool
}

func seedNodeCurrent(t *testing.T, paths *platform.Paths, id string, opts nodeSeedOptions) string {
	t.Helper()
	if opts.ABI == "" {
		opts.ABI = "137"
	}
	if opts.NPMVersion == "" {
		opts.NPMVersion = "10.9.0"
	}
	versionDir := filepath.Join(paths.EngineVersionsDir("node"), id)
	if err := os.MkdirAll(filepath.Join(versionDir, "node_modules", "npm", "bin"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(versionDir, "node.exe"), []byte("node.exe"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(versionDir, "npm.cmd"), []byte("npm.cmd"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(versionDir, "node_modules", "npm", "bin", "npm-cli.js"), []byte("npm-cli"), 0644); err != nil {
		t.Fatal(err)
	}
	sidecar := nodeMetaFile{
		LTS:      opts.LTS,
		NPM:      opts.NPMVersion,
		Modules:  opts.ABI,
		Arch:     "x64",
		Date:     "2025-03-01",
		Security: false,
	}
	raw, _ := json.MarshalIndent(sidecar, "", "  ")
	if err := os.WriteFile(filepath.Join(versionDir, ".yawps-node.json"), append(raw, '\n'), 0644); err != nil {
		t.Fatal(err)
	}
	if opts.CreateLink {
		if err := platform.NewDefaultJunctionOps().Create(paths.EngineCurrentLink("node"), versionDir); err != nil {
			t.Fatal(err)
		}
	}
	return versionDir
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func makeExecutableFile(t *testing.T, dir, name string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	writeTestFile(t, path, "binary")
	return path
}

func seedGlobalPackage(t *testing.T, globalDir, name, version string) {
	t.Helper()
	packageDir := filepath.Join(globalDir, "node_modules", filepath.FromSlash(name))
	writeTestFile(t, filepath.Join(packageDir, "package.json"), `{"name":"`+name+`","version":"`+version+`"}`)
}

func writeStateJSON(t *testing.T, tool *Tool, state *PkgmanState) {
	t.Helper()
	if err := tool.saveState(state); err != nil {
		t.Fatal(err)
	}
}

func readStateJSON(t *testing.T, tool *Tool) *PkgmanState {
	t.Helper()
	return tool.loadState()
}

func hasCall(specs []CommandSpec, parts ...string) bool {
	return len(callsContaining(specs, parts...)) > 0
}

func specsHaveArg(specs []CommandSpec, arg string) bool {
	for _, spec := range specs {
		for _, candidate := range spec.Args {
			if candidate == arg {
				return true
			}
		}
	}
	return false
}
