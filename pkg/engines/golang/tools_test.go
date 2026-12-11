package golang

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"
	"testing"

	"yawps/pkg/platform"
)

func TestGoEngineCapabilitiesIncludeGoTools(t *testing.T) {
	eng := NewEngine(platform.NewPaths(t.TempDir()), platform.NewEnvManager(platform.NewMemoryEnvStore()), platform.NewDefaultJunctionOps())
	got := eng.Capabilities()
	want := []string{"installed", "download", "go-settings", "go-tools", "env"}
	if len(got) != len(want) {
		t.Fatalf("Capabilities() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Capabilities()[%d] = %q, want %q (full=%v)", i, got[i], want[i], got)
		}
	}
}

func TestGoToolsRealBuildInfoReadFileSelfBinary(t *testing.T) {
	tmp := t.TempDir()
	paths := platform.NewPaths(tmp)
	store := platform.NewMemoryEnvStore()
	eng := NewEngine(paths, platform.NewEnvManager(store), platform.NewDefaultJunctionOps())

	binDir := filepath.Join(tmp, "go-bin")
	if err := os.MkdirAll(binDir, 0755); err != nil {
		t.Fatal(err)
	}

	selfExe, err := os.Executable()
	if err != nil {
		t.Skipf("cannot resolve os.Executable(): %v", err)
	}
	src, err := os.Open(selfExe)
	if err != nil {
		t.Fatal(err)
	}
	defer src.Close()

	destExe := filepath.Join(binDir, "self_tool.exe")
	dst, err := os.Create(destExe)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(dst, src); err != nil {
		dst.Close()
		t.Fatal(err)
	}
	dst.Close()

	store.Vars["GOBIN"] = binDir
	snap, err := eng.GetTools()
	if err != nil {
		t.Fatalf("GetTools failed: %v", err)
	}
	if len(snap.Tools) != 1 {
		t.Fatalf("expected 1 tool in %s, got %d", binDir, len(snap.Tools))
	}
	tool := snap.Tools[0]
	if !tool.IsGoBinary || tool.GoVersion == "" || tool.PackagePath == "" {
		t.Fatalf("expected stdlib debug/buildinfo metadata from self binary, got %+v", tool)
	}
}

func TestGoToolsActiveScanDriftAndClassification(t *testing.T) {
	tmp := t.TempDir()
	paths := platform.NewPaths(tmp)
	store := platform.NewMemoryEnvStore()
	eng := NewEngine(paths, platform.NewEnvManager(store), platform.NewDefaultJunctionOps())

	seedDummyGoVersion(t, eng, "1.24.2")
	if _, err := eng.Switch("1.24.2"); err != nil {
		t.Fatal(err)
	}

	gopathDir := filepath.Join(tmp, "gopath-main")
	binDir := filepath.Join(gopathDir, "bin")
	if err := os.MkdirAll(binDir, 0755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"localcli.exe", "dlv.exe", "air.exe", "dirty.exe", "external.exe"} {
		if err := os.WriteFile(filepath.Join(binDir, name), []byte("mz"), 0755); err != nil {
			t.Fatal(err)
		}
	}
	// Non-.exe and subdir should be ignored
	if err := os.MkdirAll(filepath.Join(binDir, "subdir.exe"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(binDir, "notes.txt"), []byte("ignore"), 0644); err != nil {
		t.Fatal(err)
	}

	eng.SetSettingsHooksForTesting(
		func(exePath string, envOverrides map[string]string, unsetKeys []string, args ...string) ([]byte, []byte, error) {
			if envOverrides["GOWORK"] != "off" {
				t.Fatalf("expected GOWORK=off, got %v", envOverrides)
			}
			b, _ := json.Marshal(map[string]string{
				"GOBIN":  "",
				"GOPATH": gopathDir + string(os.PathListSeparator) + filepath.Join(tmp, "secondary-gopath"),
			})
			return b, nil, nil
		},
		nil,
		nil,
	)

	mockBI := map[string]*debug.BuildInfo{
		"air.exe": {
			Path:      "github.com/air-verse/air",
			GoVersion: "go1.24.2",
			Main:      debug.Module{Path: "github.com/air-verse/air", Version: "v1.61.1"},
		},
		"dlv.exe": {
			Path:      "github.com/go-delve/delve/cmd/dlv",
			GoVersion: "go1.24.1", // exact patch drift
			Main:      debug.Module{Path: "github.com/go-delve/delve", Version: "v1.24.0"},
		},
		"localcli.exe": {
			Path:      "command-line-arguments",
			GoVersion: "go1.23.0",
			Main:      debug.Module{Path: "command-line-arguments", Version: "(devel)"},
		},
		"dirty.exe": {
			Path:      "github.com/acme/dirty",
			GoVersion: "go1.24.2",
			Main:      debug.Module{Path: "github.com/acme/dirty", Version: "v0.1.0+dirty"},
		},
	}

	eng.SetToolsHooksForTesting(
		func(p string) (*debug.BuildInfo, error) {
			bi, ok := mockBI[filepath.Base(p)]
			if !ok {
				return nil, errors.New("not a Go executable")
			}
			return bi, nil
		},
		nil,
		nil,
		nil,
	)

	snap, err := eng.GetTools()
	if err != nil {
		t.Fatalf("GetTools error: %v", err)
	}
	if !snap.DependencySatisfied || !snap.EngineEnabled {
		t.Fatalf("expected satisfied & enabled snapshot, got %+v", snap)
	}
	if snap.GoBinDir != binDir {
		t.Fatalf("GoBinDir = %q, want %q", snap.GoBinDir, binDir)
	}
	if snap.ToolsCount != 5 {
		t.Fatalf("ToolsCount = %d, want 5", snap.ToolsCount)
	}
	// dlv.exe (go1.24.1) and localcli.exe (go1.23.0) both have exact drift vs go1.24.2
	if snap.StaleCount != 2 {
		t.Fatalf("StaleCount = %d, want 2", snap.StaleCount)
	}

	// Deterministic lowercase alphabetical sort
	wantOrder := []string{"air.exe", "dirty.exe", "dlv.exe", "external.exe", "localcli.exe"}
	for i, w := range wantOrder {
		if snap.Tools[i].BinaryName != w {
			t.Fatalf("Tools[%d].BinaryName = %q, want %q", i, snap.Tools[i].BinaryName, w)
		}
	}

	byName := map[string]GoToolInfo{}
	for _, tl := range snap.Tools {
		byName[tl.BinaryName] = tl
	}

	if !byName["dlv.exe"].IsStaleToolchain || !byName["dlv.exe"].CanUpdate || !byName["dlv.exe"].CanRebuild {
		t.Fatalf("unexpected dlv metadata: %+v", byName["dlv.exe"])
	}
	if byName["air.exe"].IsStaleToolchain {
		t.Fatalf("air.exe built with go1.24.2 should not be stale: %+v", byName["air.exe"])
	}
	if !byName["dirty.exe"].IsLocalBuild || byName["dirty.exe"].CanUpdate || byName["dirty.exe"].CanRebuild {
		t.Fatalf("dirty build should not be updatable/rebuildable: %+v", byName["dirty.exe"])
	}
	if !byName["localcli.exe"].IsLocalBuild || byName["localcli.exe"].CanUpdate || byName["localcli.exe"].CanRebuild {
		t.Fatalf("localcli (devel) should be IsLocalBuild without update/rebuild: %+v", byName["localcli.exe"])
	}
	if byName["external.exe"].IsGoBinary || byName["external.exe"].CanUpdate || byName["external.exe"].IsStaleToolchain {
		t.Fatalf("non-Go exe misclassified: %+v", byName["external.exe"])
	}
}

func TestGoToolsDegradedOfflineModeAndPathToggle(t *testing.T) {
	tmp := t.TempDir()
	paths := platform.NewPaths(tmp)
	store := platform.NewMemoryEnvStore()
	eng := NewEngine(paths, platform.NewEnvManager(store), platform.NewDefaultJunctionOps())

	seedDummyGoVersion(t, eng, "1.24.2")
	if _, err := eng.Switch("1.24.2"); err != nil {
		t.Fatal(err)
	}
	if err := eng.Disable(); err != nil {
		t.Fatal(err)
	}

	goEnvFile := filepath.Join(tmp, "go-env-file")
	gobinDir := filepath.Join(tmp, "fallback-gobin")
	if err := os.MkdirAll(gobinDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(gobinDir, "dlv.exe"), []byte("dlv"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(goEnvFile, []byte("GOBIN="+gobinDir+"\n"), 0644); err != nil {
		t.Fatal(err)
	}

	cmdCalled := false
	eng.SetSettingsHooksForTesting(
		func(string, map[string]string, []string, ...string) ([]byte, []byte, error) {
			cmdCalled = true
			return nil, nil, nil
		},
		func(string) (string, bool) { return "", false },
		nil,
	)
	eng.SetToolsHooksForTesting(
		func(p string) (*debug.BuildInfo, error) {
			return &debug.BuildInfo{
				Path:      "github.com/go-delve/delve/cmd/dlv",
				GoVersion: "go1.23.0",
				Main:      debug.Module{Path: "github.com/go-delve/delve", Version: "v1.24.0"},
			}, nil
		},
		func(string, string, map[string]string, []string, func(string), ...string) (string, error) {
			cmdCalled = true
			return "", nil
		},
		func() string { return goEnvFile },
		func() (string, error) { return filepath.Join(tmp, "home"), nil },
	)

	snap, err := eng.GetTools()
	if err != nil {
		t.Fatalf("degraded GetTools failed: %v", err)
	}
	if snap.DependencySatisfied || snap.EngineEnabled || cmdCalled {
		t.Fatalf("expected degraded mode without calling go.exe; snap=%+v cmdCalled=%v", snap, cmdCalled)
	}
	if snap.GoBinDir != gobinDir || snap.ToolsCount != 1 {
		t.Fatalf("expected 1 tool in %q, got %+v", gobinDir, snap)
	}
	if snap.Tools[0].IsStaleToolchain || snap.StaleCount != 0 {
		t.Fatalf("degraded mode must not mark stale toolchain; got %+v", snap)
	}

	// Online actions blocked cleanly
	if _, err := eng.CheckToolUpdates(); err == nil {
		t.Fatal("expected CheckToolUpdates to fail when Go disabled")
	}
	if _, err := eng.InstallTool("mvdan.cc/gofumpt", nil); err == nil {
		t.Fatal("expected InstallTool to fail when Go disabled")
	}

	// User PATH toggle succeeds offline
	inPath, err := eng.ToggleBinPath(true)
	if err != nil || !inPath {
		t.Fatalf("ToggleBinPath(true) = (%v, %v), want (true, nil)", inPath, err)
	}
	if store.BroadcastCount == 0 {
		t.Fatal("expected WM_SETTINGCHANGE broadcast")
	}
	inPath, err = eng.ToggleBinPath(false)
	if err != nil || inPath {
		t.Fatalf("ToggleBinPath(false) = (%v, %v), want (false, nil)", inPath, err)
	}

	// Binary deletion works offline
	remRes, err := eng.RemoveTool("dlv")
	if err != nil || !remRes.Success || remRes.Snapshot.ToolsCount != 0 {
		t.Fatalf("offline RemoveTool failed: res=%+v err=%v", remRes, err)
	}
}

func TestGoToolsCheckUpdatesDedupSemverAndPartialFailure(t *testing.T) {
	tmp := t.TempDir()
	paths := platform.NewPaths(tmp)
	store := platform.NewMemoryEnvStore()
	eng := NewEngine(paths, platform.NewEnvManager(store), platform.NewDefaultJunctionOps())

	seedDummyGoVersion(t, eng, "1.24.2")
	if _, err := eng.Switch("1.24.2"); err != nil {
		t.Fatal(err)
	}
	binDir := filepath.Join(tmp, "bin")
	if err := os.MkdirAll(binDir, 0755); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"gopls.exe", "callgraph.exe", "dlv.exe", "private.exe"} {
		if err := os.WriteFile(filepath.Join(binDir, n), []byte("mz"), 0755); err != nil {
			t.Fatal(err)
		}
	}

	var mu sync.Mutex
	modCalls := map[string]int{}
	eng.SetSettingsHooksForTesting(
		func(exePath string, envOverrides map[string]string, unsetKeys []string, args ...string) ([]byte, []byte, error) {
			if len(args) >= 2 && args[0] == "env" {
				b, _ := json.Marshal(map[string]string{"GOBIN": binDir})
				return b, nil, nil
			}
			if len(args) == 4 && args[0] == "list" && args[1] == "-m" {
				mod := strings.TrimSuffix(args[3], "@latest")
				mu.Lock()
				modCalls[mod]++
				mu.Unlock()
				switch mod {
				case "golang.org/x/tools":
					return []byte(`{"Path":"golang.org/x/tools","Version":"v0.29.0"}`), nil, nil
				case "github.com/go-delve/delve":
					// Latest is prerelease < installed release -> NOT outdated
					return []byte(`{"Path":"github.com/go-delve/delve","Version":"v1.24.0-rc.1"}`), nil, nil
				case "corp.local/privtool":
					return []byte(`{"Path":"corp.local/privtool","Error":{"Err":"401 Unauthorized"}}`), []byte("401 Unauthorized"), errors.New("exit 1")
				}
			}
			return nil, nil, errors.New("unexpected command")
		},
		nil,
		nil,
	)

	eng.SetToolsHooksForTesting(
		func(p string) (*debug.BuildInfo, error) {
			switch filepath.Base(p) {
			case "gopls.exe":
				return &debug.BuildInfo{Path: "golang.org/x/tools/gopls", GoVersion: "go1.24.2", Main: debug.Module{Path: "golang.org/x/tools", Version: "v0.28.0"}}, nil
			case "callgraph.exe":
				return &debug.BuildInfo{Path: "golang.org/x/tools/cmd/callgraph", GoVersion: "go1.24.2", Main: debug.Module{Path: "golang.org/x/tools", Version: "v0.29.0"}}, nil
			case "dlv.exe":
				return &debug.BuildInfo{Path: "github.com/go-delve/delve/cmd/dlv", GoVersion: "go1.24.2", Main: debug.Module{Path: "github.com/go-delve/delve", Version: "v1.24.0"}}, nil
			default:
				return &debug.BuildInfo{Path: "corp.local/privtool/cmd/private", GoVersion: "go1.24.2", Main: debug.Module{Path: "corp.local/privtool", Version: "v1.0.0"}}, nil
			}
		},
		nil,
		nil,
		nil,
	)

	snap, err := eng.CheckToolUpdates()
	if err != nil {
		t.Fatalf("CheckToolUpdates error: %v", err)
	}
	if modCalls["golang.org/x/tools"] != 1 {
		t.Fatalf("expected deduplicated single go list call for golang.org/x/tools, got %d", modCalls["golang.org/x/tools"])
	}
	if snap.OutdatedCount != 1 {
		t.Fatalf("OutdatedCount = %d, want 1", snap.OutdatedCount)
	}

	byName := map[string]GoToolInfo{}
	for _, tl := range snap.Tools {
		byName[tl.BinaryName] = tl
	}
	if !byName["gopls.exe"].IsOutdated || byName["gopls.exe"].LatestVersion != "v0.29.0" {
		t.Fatalf("gopls should be outdated -> v0.29.0, got %+v", byName["gopls.exe"])
	}
	if byName["callgraph.exe"].IsOutdated {
		t.Fatalf("callgraph already v0.29.0, should not be outdated: %+v", byName["callgraph.exe"])
	}
	if byName["dlv.exe"].IsOutdated {
		t.Fatalf("dlv release v1.24.0 should outrank rc.1: %+v", byName["dlv.exe"])
	}
	if !strings.Contains(byName["private.exe"].UpdateCheckError, "401 Unauthorized") {
		t.Fatalf("expected updateCheckError preserved on private tool, got %+v", byName["private.exe"])
	}
}

func TestGoToolsInstallTargetValidationUpdateAllAndPinnedRebuild(t *testing.T) {
	tmp := t.TempDir()
	paths := platform.NewPaths(tmp)
	store := platform.NewMemoryEnvStore()
	eng := NewEngine(paths, platform.NewEnvManager(store), platform.NewDefaultJunctionOps())

	seedDummyGoVersion(t, eng, "1.24.2")
	if _, err := eng.Switch("1.24.2"); err != nil {
		t.Fatal(err)
	}
	binDir := filepath.Join(tmp, "bin")
	if err := os.MkdirAll(binDir, 0755); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"air.exe", "dlv.exe", "gopls.exe", "local.exe"} {
		if err := os.WriteFile(filepath.Join(binDir, n), []byte("mz"), 0755); err != nil {
			t.Fatal(err)
		}
	}

	// Target validation rejects flags/whitespace/traversal/invalid @
	badTargets := []string{"", "   ", "-race", "--mod=readonly", "mvdan.cc/gofumpt extra", "foo;whoami", "foo/../bar", "@latest", "foo@", "a@b@c"}
	for _, bad := range badTargets {
		if _, err := eng.InstallTool(bad, nil); err == nil {
			t.Fatalf("expected InstallTool to reject %q", bad)
		}
	}

	var calls [][]string
	eng.SetSettingsHooksForTesting(
		func(string, map[string]string, []string, ...string) ([]byte, []byte, error) {
			b, _ := json.Marshal(map[string]string{"GOBIN": binDir})
			return b, nil, nil
		},
		nil,
		nil,
	)
	eng.SetToolsHooksForTesting(
		func(p string) (*debug.BuildInfo, error) {
			switch filepath.Base(p) {
			case "air.exe":
				return &debug.BuildInfo{Path: "github.com/air-verse/air", GoVersion: "go1.24.2", Main: debug.Module{Path: "github.com/air-verse/air", Version: "v1.61.0"}}, nil
			case "dlv.exe":
				return &debug.BuildInfo{Path: "github.com/go-delve/delve/cmd/dlv", GoVersion: "go1.23.6", Main: debug.Module{Path: "github.com/go-delve/delve", Version: "v1.23.1"}}, nil
			case "gopls.exe":
				return &debug.BuildInfo{Path: "golang.org/x/tools/gopls", GoVersion: "go1.24.2", Main: debug.Module{Path: "golang.org/x/tools", Version: "v0.18.0"}}, nil
			default:
				return &debug.BuildInfo{Path: "command-line-arguments", GoVersion: "go1.23.0", Main: debug.Module{Path: "command-line-arguments", Version: "(devel)"}}, nil
			}
		},
		func(exePath, workDir string, envOverrides map[string]string, unsetKeys []string, onLine func(string), args ...string) (string, error) {
			if workDir != os.TempDir() {
				t.Fatalf("expected workDir == os.TempDir() (%q), got %q", os.TempDir(), workDir)
			}
			if envOverrides["GOWORK"] != "off" || envOverrides["GOROOT"] != eng.CurrentLink() {
				t.Fatalf("expected isolated GOWORK=off & GOROOOT=%q, got %v", eng.CurrentLink(), envOverrides)
			}
			calls = append(calls, append([]string(nil), args...))
			target := args[len(args)-1]
			if strings.Contains(target, "gopls") {
				msg := "cannot remove gopls.exe: The process cannot access the file because it is being used by another process."
				if onLine != nil {
					onLine(msg)
				}
				return msg, errors.New("exit status 1")
			}
			if onLine != nil {
				onLine("installed " + target)
			}
			return "installed " + target + "\n", nil
		},
		nil,
		nil,
	)

	// Install appends @latest and streams output
	var lines []string
	instRes, err := eng.InstallTool("mvdan.cc/gofumpt", func(l string) { lines = append(lines, l) })
	if err != nil || !instRes.Success {
		t.Fatalf("InstallTool failed: res=%+v err=%v", instRes, err)
	}
	if calls[0][0] != "install" || calls[0][1] != "mvdan.cc/gofumpt@latest" {
		t.Fatalf("expected install mvdan.cc/gofumpt@latest, got %v", calls[0])
	}
	if len(lines) < 2 {
		t.Fatalf("expected streamed log lines, got %v", lines)
	}

	// Rebuild All Stale runs pinned @v1.23.1 on dlv.exe ONLY (air/gopls match go1.24.2; stale local.exe skipped)
	calls = nil
	rebRes, err := eng.RebuildTools(nil, true, nil)
	if err != nil || !rebRes.Success {
		t.Fatalf("RebuildTools(staleOnly=true) failed: res=%+v err=%v", rebRes, err)
	}
	if len(calls) != 1 || calls[0][1] != "github.com/go-delve/delve/cmd/dlv@v1.23.1" {
		t.Fatalf("expected single pinned rebuild for dlv@v1.23.1, got %v", calls)
	}
	if len(rebRes.Succeeded) != 1 || rebRes.Succeeded[0] != "dlv.exe" {
		t.Fatalf("expected Succeeded=[dlv.exe], got %v", rebRes.Succeeded)
	}
	if len(rebRes.Skipped) != 1 || rebRes.Skipped[0] != "local.exe" {
		t.Fatalf("expected Skipped=[local.exe], got %v", rebRes.Skipped)
	}

	// Update All runs @latest and continues past locked gopls.exe
	calls = nil
	updRes, err := eng.UpdateTools(nil, nil)
	if err != nil {
		t.Fatalf("UpdateTools unexpected top-level err: %v", err)
	}
	if updRes.Success {
		t.Fatal("expected updRes.Success=false when gopls fails")
	}
	if len(updRes.Succeeded) != 2 || len(updRes.Failed) != 1 || len(updRes.Skipped) != 1 {
		t.Fatalf("expected 2 succeeded, 1 failed, 1 skipped; got %+v", updRes)
	}
	if updRes.Failed[0].Name != "gopls.exe" || !strings.Contains(updRes.Failed[0].Error, "locked by a running process") {
		t.Fatalf("expected lock guidance on gopls failure, got %+v", updRes.Failed[0])
	}
}

func TestGoToolsRemoveToolSafetyAndValidation(t *testing.T) {
	tmp := t.TempDir()
	paths := platform.NewPaths(tmp)
	store := platform.NewMemoryEnvStore()
	eng := NewEngine(paths, platform.NewEnvManager(store), platform.NewDefaultJunctionOps())

	binDir := filepath.Join(tmp, "home", "go", "bin")
	if err := os.MkdirAll(binDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(binDir, "air.exe"), []byte("mz"), 0755); err != nil {
		t.Fatal(err)
	}

	eng.SetSettingsHooksForTesting(nil, func(string) (string, bool) { return "", false }, nil)
	eng.SetToolsHooksForTesting(nil, nil, func() string { return "" }, func() (string, error) { return filepath.Join(tmp, "home"), nil })

	for _, bad := range []string{"", ".", "..", "../evil.exe", "dir/air.exe", `dir\air.exe`} {
		if _, err := eng.RemoveTool(bad); err == nil {
			t.Fatalf("expected RemoveTool to block invalid name %q", bad)
		}
	}
	if _, err := eng.RemoveTool("doesnotexist.exe"); err == nil {
		t.Fatal("expected error removing absent tool")
	}

	res, err := eng.RemoveTool("air")
	if err != nil || !res.Success {
		t.Fatalf("RemoveTool(air) failed: res=%+v err=%v", res, err)
	}
	if _, statErr := os.Stat(filepath.Join(binDir, "air.exe")); !os.IsNotExist(statErr) {
		t.Fatalf("expected air.exe deleted, statErr=%v", statErr)
	}
}
