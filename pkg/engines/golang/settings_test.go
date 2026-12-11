package golang

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"yawps/pkg/platform"
)

func seedDummyGoVersion(t *testing.T, eng *Engine, ver string) string {
	t.Helper()
	id := "go-" + ver + "-amd64"
	vDir := filepath.Join(eng.paths.EngineVersionsDir("go"), id)
	binDir := filepath.Join(vDir, "bin")
	if err := os.MkdirAll(binDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(binDir, "go.exe"), []byte("go"), 0755); err != nil {
		t.Fatal(err)
	}
	return id
}

func TestGoSettingsDependencyGateWhenInactiveOrDisabled(t *testing.T) {
	tmp := t.TempDir()
	paths := platform.NewPaths(tmp)
	store := platform.NewMemoryEnvStore()
	eng := NewEngine(paths, platform.NewEnvManager(store), platform.NewDefaultJunctionOps())

	called := false
	eng.SetSettingsHooksForTesting(
		func(exePath string, envOverrides map[string]string, unsetKeys []string, args ...string) ([]byte, []byte, error) {
			called = true
			return nil, nil, nil
		},
		func(string) (string, bool) { return "", false },
		func(string) error { return nil },
	)

	// No installed Go version
	snap, err := eng.GetSettings()
	if err != nil {
		t.Fatalf("unexpected GetSettings error: %v", err)
	}
	if snap.DependencySatisfied || called {
		t.Fatalf("expected dependencySatisfied=false without invoking go.exe; called=%v", called)
	}
	if _, err := eng.SetSettings(map[string]string{"GOTOOLCHAIN": "local"}); err == nil {
		t.Fatal("expected SetSettings error when Go is inactive")
	}

	// Install & activate, then disable Go
	seedDummyGoVersion(t, eng, "1.24.2")
	if _, err := eng.Switch("1.24.2"); err != nil {
		t.Fatal(err)
	}
	if err := eng.Disable(); err != nil {
		t.Fatal(err)
	}
	snap, err = eng.GetSettings()
	if err != nil {
		t.Fatalf("unexpected GetSettings error while disabled: %v", err)
	}
	if snap.DependencySatisfied || snap.EngineEnabled || called {
		t.Fatalf("expected disabled Go not to execute go.exe; snap=%+v called=%v", snap, called)
	}
}

func TestGoSettingsInspectionOverridesAndLegacyFallback(t *testing.T) {
	tmp := t.TempDir()
	paths := platform.NewPaths(tmp)
	store := platform.NewMemoryEnvStore()
	store.Vars["GOPATH"] = `D:\work\go`
	store.Vars["GOPROXY"] = "https://user.proxy,direct"
	store.SystemVars["GOPROXY"] = "https://sys.proxy,direct"
	store.SystemVars["GOMODCACHE"] = `C:\ProgramData\go\pkg\mod`
	eng := NewEngine(paths, platform.NewEnvManager(store), platform.NewDefaultJunctionOps())

	seedDummyGoVersion(t, eng, "1.20.14")
	if _, err := eng.Switch("1.20.14"); err != nil {
		t.Fatal(err)
	}

	goEnvFile := filepath.Join(tmp, "appdata-go", "env")
	if err := os.MkdirAll(filepath.Dir(goEnvFile), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(goEnvFile, []byte("# comment\nGOTOOLCHAIN=local\nCGO_ENABLED=\"0\"\n"), 0644); err != nil {
		t.Fatal(err)
	}

	eng.SetSettingsHooksForTesting(
		func(exePath string, envOverrides map[string]string, unsetKeys []string, args ...string) ([]byte, []byte, error) {
			if envOverrides["GOROOT"] != eng.CurrentLink() {
				t.Fatalf("expected GOROOT=%q, got %q", eng.CurrentLink(), envOverrides["GOROOT"])
			}
			if len(args) == 2 && args[0] == "env" && args[1] == "-json" {
				out, _ := json.Marshal(map[string]string{
					"GOENV":       goEnvFile,
					"GOROOT":      eng.CurrentLink(),
					"GOPATH":      `D:\work\go`,
					"GOBIN":       "",
					"GOMODCACHE":  `C:\ProgramData\go\pkg\mod`,
					"GOPROXY":     "https://user.proxy,direct",
					"GOPRIVATE":   "github.com/myorg/*",
					"CGO_ENABLED": "0",
					"GOTOOLCHAIN": "local",
					"GOCACHE":     `C:\Users\dev\AppData\Local\go-build`,
				})
				return out, nil, nil
			}
			// Simulate Go <= 1.20 rejecting -changed flag
			return nil, []byte("flag provided but not defined: -changed"), errors.New("exit status 2")
		},
		func(key string) (string, bool) {
			if key == "GOPRIVATE" {
				return "github.com/myorg/*", true
			}
			if key == "GOROOT" {
				return eng.CurrentLink(), true
			}
			return "", false
		},
		func(string) error { return nil },
	)

	snap, err := eng.GetSettings()
	if err != nil {
		t.Fatalf("GetSettings failed: %v", err)
	}
	if !snap.DependencySatisfied || snap.GoEnvPath != goEnvFile {
		t.Fatalf("unexpected snapshot header: %+v", snap)
	}
	if len(snap.Curated) != 7 {
		t.Fatalf("expected 7 curated entries, got %d", len(snap.Curated))
	}

	wantOrder := []string{"GOPATH", "GOBIN", "GOMODCACHE", "GOPROXY", "GOPRIVATE", "CGO_ENABLED", "GOTOOLCHAIN"}
	byKey := map[string]GoEnvEntry{}
	for i, entry := range snap.Curated {
		if entry.Key != wantOrder[i] {
			t.Fatalf("curated[%d].Key = %q, want %q", i, entry.Key, wantOrder[i])
		}
		byKey[entry.Key] = entry
	}

	if byKey["GOPATH"].OverrideScope != "user" || byKey["GOPATH"].HasSystemOverride {
		t.Fatalf("unexpected GOPATH override metadata: %+v", byKey["GOPATH"])
	}
	if byKey["GOMODCACHE"].OverrideScope != "system" || !byKey["GOMODCACHE"].HasSystemOverride {
		t.Fatalf("unexpected GOMODCACHE override metadata: %+v", byKey["GOMODCACHE"])
	}
	if byKey["GOPROXY"].OverrideScope != "user" || !byKey["GOPROXY"].HasUserOverride || !byKey["GOPROXY"].HasSystemOverride {
		t.Fatalf("expected dual HKCU+HKLM flags on GOPROXY, got %+v", byKey["GOPROXY"])
	}
	if byKey["GOPRIVATE"].OverrideScope != "session" {
		t.Fatalf("expected session override on GOPRIVATE, got %+v", byKey["GOPRIVATE"])
	}
	if !byKey["GOTOOLCHAIN"].Changed || !byKey["CGO_ENABLED"].Changed {
		t.Fatalf("expected Go <= 1.20 fallback parser to mark GOTOOLCHAIN & CGO_ENABLED changed")
	}

	var foundGoroot, foundGoEnv GoEnvEntry
	for _, entry := range snap.Entries {
		if entry.Key == "GOROOT" {
			foundGoroot = entry
		}
		if entry.Key == "GOENV" {
			foundGoEnv = entry
		}
	}
	if !foundGoroot.ReadOnly || foundGoroot.OverrideScope != "user" {
		t.Fatalf("expected GOROOT ReadOnly=true with user scope, got %+v", foundGoroot)
	}
	if !foundGoEnv.ReadOnly {
		t.Fatalf("expected GOENV ReadOnly=true, got %+v", foundGoEnv)
	}
}

func TestGoSettingsSetUnsetValidationAndHKCUMigration(t *testing.T) {
	tmp := t.TempDir()
	paths := platform.NewPaths(tmp)
	store := platform.NewMemoryEnvStore()
	store.Vars["GOPROXY"] = "https://custom.proxy,direct"
	store.Vars["GOPATH"] = `D:\dual-go`
	store.SystemVars["GOPATH"] = `C:\SysGo`
	eng := NewEngine(paths, platform.NewEnvManager(store), platform.NewDefaultJunctionOps())

	seedDummyGoVersion(t, eng, "1.24.2")
	if _, err := eng.Switch("1.24.2"); err != nil {
		t.Fatal(err)
	}

	envState := map[string]string{
		"GOENV":       filepath.Join(tmp, "env"),
		"GOROOT":      eng.CurrentLink(),
		"GOPATH":      `D:\dual-go`,
		"GOBIN":       "",
		"GOMODCACHE":  `C:\Users\dev\go\pkg\mod`,
		"GOPROXY":     "https://proxy.golang.org,direct",
		"GOPRIVATE":   "",
		"CGO_ENABLED": "1",
		"GOTOOLCHAIN": "auto",
	}
	processEnv := map[string]string{
		"GOPROXY": "https://custom.proxy,direct",
	}
	var recordedCalls [][]string
	var failNextWrite bool

	eng.SetSettingsHooksForTesting(
		func(exePath string, envOverrides map[string]string, unsetKeys []string, args ...string) ([]byte, []byte, error) {
			recordedCalls = append(recordedCalls, append([]string(nil), args...))
			for _, u := range unsetKeys {
				if !strings.EqualFold(u, "GOPROXY") {
					t.Fatalf("unexpected unsetKeys: %v", unsetKeys)
				}
			}
			if len(args) >= 2 && args[0] == "env" && args[1] == "-json" {
				effective := make(map[string]string, len(envState))
				for k, v := range envState {
					effective[k] = v
				}
				for k, v := range processEnv {
					skip := false
					for _, u := range unsetKeys {
						if strings.EqualFold(u, k) {
							skip = true
						}
					}
					if !skip {
						effective[k] = v
					}
				}
				if len(args) == 3 && args[2] == "-changed" {
					out, _ := json.Marshal(map[string]string{"GOTOOLCHAIN": envState["GOTOOLCHAIN"]})
					return out, nil, nil
				}
				out, _ := json.Marshal(effective)
				return out, nil, nil
			}
			if len(args) >= 2 && args[0] == "env" && args[1] == "-w" {
				if failNextWrite {
					failNextWrite = false
					return nil, []byte("simulated go env -w failure"), errors.New("exit status 1")
				}
				for _, kv := range args[2:] {
					k, v, ok := strings.Cut(kv, "=")
					if ok {
						envState[k] = v
					}
				}
				return nil, nil, nil
			}
			if len(args) >= 2 && args[0] == "env" && args[1] == "-u" {
				for _, k := range args[2:] {
					envState[k] = ""
				}
				return nil, nil, nil
			}
			return nil, nil, nil
		},
		func(key string) (string, bool) {
			v, ok := processEnv[key]
			return v, ok
		},
		func(key string) error {
			delete(processEnv, key)
			return nil
		},
	)

	// Protected and invalid keys rejected cleanly
	for _, bad := range []string{"GOROOT", "goroot", "GOENV", "BAD=KEY", ""} {
		if _, err := eng.SetSettings(map[string]string{bad: "x"}); err == nil {
			t.Fatalf("expected validation error for SetSettings(%q)", bad)
		}
		if _, err := eng.UnsetSettings([]string{bad}); err == nil {
			t.Fatalf("expected validation error for UnsetSettings(%q)", bad)
		}
	}

	// Overridden keys cannot be silently mutated via SetSettings / UnsetSettings
	if _, err := eng.SetSettings(map[string]string{"GOPROXY": "direct"}); err == nil {
		t.Fatal("expected error saving HKCU-overridden GOPROXY")
	}

	// Dual HKCU + HKLM override refuses migration
	if _, err := eng.MigrateUserEnvOverride("GOPATH", ""); err == nil || !strings.Contains(err.Error(), "HKLM") {
		t.Fatalf("expected HKLM block on GOPATH migration, got %v", err)
	}

	// Batch SetSettings splits env -w and env -u
	recordedCalls = nil
	snap, err := eng.SetSettings(map[string]string{
		"gotoolchain": "local",
		"CGO_ENABLED": "",
	})
	if err != nil {
		t.Fatalf("SetSettings failed: %v", err)
	}
	if envState["GOTOOLCHAIN"] != "local" || envState["CGO_ENABLED"] != "" {
		t.Fatalf("expected GOTOOLCHAIN=local and CGO_ENABLED unset, got %+v", envState)
	}
	_ = snap

	// UnsetSettings
	if _, err := eng.UnsetSettings([]string{"GOTOOLCHAIN"}); err != nil {
		t.Fatalf("UnsetSettings failed: %v", err)
	}
	if envState["GOTOOLCHAIN"] != "" {
		t.Fatalf("expected GOTOOLCHAIN unset, got %q", envState["GOTOOLCHAIN"])
	}

	// Rollback if go env -w fails during HKCU migration
	failNextWrite = true
	beforeBroadcasts := store.BroadcastCount
	if _, err := eng.MigrateUserEnvOverride("GOPROXY", ""); err == nil {
		t.Fatal("expected error when go env -w fails")
	}
	if val, ok, _ := eng.env.GetUserEnvVar("GOPROXY"); !ok || val != "https://custom.proxy,direct" {
		t.Fatalf("expected HKCU GOPROXY rolled back on failure, got ok=%v val=%q", ok, val)
	}

	// Restore processEnv for clean successful migration
	processEnv["GOPROXY"] = "https://custom.proxy,direct"
	snap, err = eng.MigrateUserEnvOverride("GOPROXY", "")
	if err != nil {
		t.Fatalf("MigrateUserEnvOverride failed: %v", err)
	}
	if _, ok, _ := eng.env.GetUserEnvVar("GOPROXY"); ok {
		t.Fatal("expected HKCU GOPROXY deleted after migration")
	}
	if store.BroadcastCount <= beforeBroadcasts {
		t.Fatal("expected WM_SETTINGCHANGE broadcast")
	}
	if _, stillInProc := processEnv["GOPROXY"]; stillInProc {
		t.Fatal("expected processEnv GOPROXY scrubbed via unsetEnv")
	}
	if envState["GOPROXY"] != "https://custom.proxy,direct" {
		t.Fatalf("expected migrated value written via go env -w, got %q", envState["GOPROXY"])
	}
	for _, entry := range snap.Curated {
		if entry.Key == "GOPROXY" && entry.OverrideScope != "" {
			t.Fatalf("expected GOPROXY override cleared after migration, got %+v", entry)
		}
	}
}
