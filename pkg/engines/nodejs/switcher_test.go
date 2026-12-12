package nodejs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"yawps/pkg/platform"
)

func countUserPathEntry(store *platform.MemoryEnvStore, dir string) int {
	count := 0
	for _, part := range strings.Split(store.UserPath, ";") {
		if strings.EqualFold(filepath.Clean(strings.TrimSpace(part)), filepath.Clean(dir)) {
			count++
		}
	}
	return count
}

func TestInstalledDiscoverySidecarFallbackAndDanglingJunction(t *testing.T) {
	eng, paths, _ := newNodeTestEngine(t)
	seedInstalledNode(t, paths, "node-v24.11.1-win-x64", seedNodeOptions{LTS: "Krypton"})
	seedInstalledNode(t, paths, "node-v26.15.0-win-x64", seedNodeOptions{MalformedSidecar: true})
	seedInstalledNode(t, paths, "node-v25.0.0-rc.1-win-x64", seedNodeOptions{})
	seedInstalledNode(t, paths, "node-v23.5.0-win-x64", seedNodeOptions{SkipNodeExe: true})

	installed := eng.ListInstalled()
	if len(installed) != 3 {
		t.Fatalf("expected 3 installed versions, got %+v", installed)
	}
	if installed[0].ID != "node-v26.15.0-win-x64" || installed[1].ID != "node-v25.0.0-rc.1-win-x64" || installed[2].ID != "node-v24.11.1-win-x64" {
		t.Fatalf("unexpected installed order: %+v", installed)
	}
	if installed[0].Version != "26.15.0" || installed[0].Arch != "x64" || installed[0].Type != "current" || installed[0].Meta != nil {
		t.Fatalf("expected malformed sidecar fallback without Meta, got %+v", installed[0])
	}
	if installed[1].Type != "prerelease" {
		t.Fatalf("expected pre-release type, got %+v", installed[1])
	}
	rel24 := installed[2]
	if rel24.Type != "lts" || rel24.Meta["lts"] != "Krypton" || rel24.Meta["modules"] != "137" ||
		rel24.Meta["security"] != "false" || rel24.ExecutablePath != filepath.Join(rel24.Path, "node.exe") {
		t.Fatalf("unexpected Node 24 metadata: %+v", rel24)
	}
	if eng.GetCurrent() != nil {
		t.Fatal("expected no active version before switch")
	}

	if _, err := eng.Switch("24"); err != nil {
		t.Fatalf("Switch(24) failed: %v", err)
	}
	if cur := eng.GetCurrent(); cur == nil || cur.ID != "node-v24.11.1-win-x64" || !cur.IsActive {
		t.Fatalf("unexpected current after Switch(24): %+v", cur)
	}
	installed = eng.ListInstalled()
	for _, version := range installed {
		if version.ID == "node-v24.11.1-win-x64" && !version.IsActive {
			t.Fatalf("expected Node 24 marked active: %+v", version)
		}
		if version.ID == "node-v26.15.0-win-x64" && version.IsActive {
			t.Fatalf("expected Node 26 marked inactive: %+v", version)
		}
	}

	// Make the junction dangling by deleting its target directory.
	target := filepath.Join(paths.EngineVersionsDir("node"), "node-v24.11.1-win-x64")
	if err := os.RemoveAll(target); err != nil {
		t.Fatalf("failed to delete junction target: %v", err)
	}
	if cur := eng.GetCurrent(); cur != nil {
		t.Fatalf("expected nil current for dangling junction, got %+v", cur)
	}

	// A subsequent switch safely replaces the dangling junction.
	if _, err := eng.Switch("26"); err != nil {
		t.Fatalf("Switch(26) after dangling junction failed: %v", err)
	}
	if cur := eng.GetCurrent(); cur == nil || cur.ID != "node-v26.15.0-win-x64" {
		t.Fatalf("expected current 26 after replacing dangling junction, got %+v", cur)
	}
}

func TestSwitchPathDedupExpandSZAndConfigPersistence(t *testing.T) {
	eng, paths, store := newNodeTestEngine(t)
	seedInstalledNode(t, paths, "node-v24.11.1-win-x64", seedNodeOptions{LTS: "Krypton"})
	seedInstalledNode(t, paths, "node-v26.15.0-win-x64", seedNodeOptions{})

	store.UserPath = `C:\other;` + strings.ToUpper(eng.PathEntry()) + `\`
	store.ExpandSZ = true

	if _, err := eng.Switch("24"); err != nil {
		t.Fatalf("Switch failed: %v", err)
	}
	if countUserPathEntry(store, eng.PathEntry()) != 1 {
		t.Fatalf("expected exactly one deduplicated root PATH entry, got %q", store.UserPath)
	}
	parts := strings.Split(store.UserPath, ";")
	if len(parts) == 0 || filepath.Clean(strings.TrimSpace(parts[0])) != filepath.Clean(eng.PathEntry()) {
		t.Fatalf("expected root PATH entry first, got %q", store.UserPath)
	}
	if !store.ExpandSZ {
		t.Fatal("expected REG_EXPAND_SZ preservation")
	}
	if store.BroadcastCount == 0 {
		t.Fatal("expected WM_SETTINGCHANGE broadcast after Switch")
	}

	cfg, err := platform.LoadConfig(paths)
	if err != nil {
		t.Fatal(err)
	}
	nodeCfg := cfg.EngineSettings("node")
	if !nodeCfg.Enabled || nodeCfg.LastActiveID != "node-v24.11.1-win-x64" {
		t.Fatalf("unexpected node config after switch: %+v", nodeCfg)
	}
	if len(store.Vars) != 0 {
		t.Fatalf("expected no named Node environment variable writes, got %#v", store.Vars)
	}
}

func TestEnableDisableFixRemovePathPreservesVersions(t *testing.T) {
	eng, paths, store := newNodeTestEngine(t)
	seedInstalledNode(t, paths, "node-v24.11.1-win-x64", seedNodeOptions{LTS: "Krypton"})
	seedInstalledNode(t, paths, "node-v26.15.0-win-x64", seedNodeOptions{})
	if _, err := eng.Switch("24"); err != nil {
		t.Fatal(err)
	}
	if err := paths.EnsureEngineDirs("node"); err != nil {
		t.Fatal(err)
	}
	download := filepath.Join(paths.EngineDownloadsDir("node"), "node-v26.15.0-win-x64.zip")
	if err := os.WriteFile(download, []byte("cached"), 0644); err != nil {
		t.Fatal(err)
	}

	if err := eng.Disable(); err != nil {
		t.Fatalf("Disable failed: %v", err)
	}
	if eng.GetCurrent() != nil {
		t.Fatal("expected junction removed on Disable")
	}
	if store.UserPath != "" {
		t.Fatalf("expected root PATH removed on Disable, got %q", store.UserPath)
	}
	cfg, _ := platform.LoadConfig(paths)
	nodeCfg := cfg.EngineSettings("node")
	if nodeCfg.Enabled || nodeCfg.LastActiveID != "node-v24.11.1-win-x64" {
		t.Fatalf("unexpected config after Disable: %+v", nodeCfg)
	}
	if len(eng.ListInstalled()) != 2 {
		t.Fatal("expected installed versions preserved on Disable")
	}
	if _, err := os.Stat(download); err != nil {
		t.Fatal("expected downloads preserved on Disable")
	}

	if err := eng.Enable(); err != nil {
		t.Fatalf("Enable failed: %v", err)
	}
	if cur := eng.GetCurrent(); cur == nil || cur.ID != "node-v24.11.1-win-x64" {
		t.Fatalf("expected lastActiveId restored on Enable, got %+v", cur)
	}
	if !userPathHas(store, eng.PathEntry()) {
		t.Fatal("expected root PATH restored on Enable")
	}

	if err := eng.Disable(); err != nil {
		t.Fatal(err)
	}
	if err := eng.FixPath(); err != nil {
		t.Fatalf("FixPath failed: %v", err)
	}
	if cur := eng.GetCurrent(); cur == nil || cur.ID != "node-v24.11.1-win-x64" {
		t.Fatalf("expected FixPath to restore junction from lastActiveId, got %+v", cur)
	}
	if !userPathHas(store, eng.PathEntry()) {
		t.Fatal("expected FixPath to restore root PATH")
	}

	if err := eng.RemovePath(); err != nil {
		t.Fatalf("RemovePath failed: %v", err)
	}
	if eng.GetCurrent() != nil || store.UserPath != "" {
		t.Fatalf("expected junction and PATH removed, current=%+v path=%q", eng.GetCurrent(), store.UserPath)
	}
	if len(eng.ListInstalled()) != 2 {
		t.Fatal("expected versions preserved on RemovePath")
	}
	if _, err := os.Stat(download); err != nil {
		t.Fatal("expected downloads preserved on RemovePath")
	}
}

func TestGetPathStatusPrecedenceAndOptionalReadOnlyEnv(t *testing.T) {
	eng, paths, store := newNodeTestEngine(t)
	// Keep this test independent of ambient CI process variables such as NPM_CONFIG_PREFIX.
	eng.SetLookupEnvForTesting(func(string) (string, bool) { return "", false })
	seedInstalledNode(t, paths, "node-v24.11.1-win-x64", seedNodeOptions{LTS: "Krypton"})
	if _, err := eng.Switch("24"); err != nil {
		t.Fatal(err)
	}

	externalDir := filepath.Join(t.TempDir(), "external-node")
	if err := os.MkdirAll(externalDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(externalDir, "node.exe"), []byte("external"), 0755); err != nil {
		t.Fatal(err)
	}
	store.EffectivePathDirs = []string{externalDir, eng.PathEntry()}

	ps := eng.GetPathStatus()
	if ps.CurrentLink != eng.CurrentLink() || ps.PathEntry != eng.PathEntry() {
		t.Fatalf("unexpected current link/path entry: %+v", ps)
	}
	if !ps.IsInUserPath || ps.IsPrimary || len(ps.ActiveLocations) != 2 {
		t.Fatalf("unexpected precedence status: %+v", ps)
	}
	if len(ps.EnvVars) != 0 {
		t.Fatalf("expected optional Node env vars omitted when unset, got %+v", ps.EnvVars)
	}

	eng.SetLookupEnvForTesting(func(key string) (string, bool) {
		switch key {
		case "NODE_OPTIONS":
			return "--max-old-space-size=2048", true
		case "NPM_CONFIG_PREFIX":
			return `C:\npm-prefix`, true
		}
		return "", false
	})
	ps = eng.GetPathStatus()
	if len(ps.EnvVars) != 2 || ps.EnvVars[0].Name != "NODE_OPTIONS" || ps.EnvVars[1].Name != "NPM_CONFIG_PREFIX" ||
		!ps.EnvVars[0].IsConfigured || !ps.EnvVars[1].IsConfigured {
		t.Fatalf("unexpected optional env rows: %+v", ps.EnvVars)
	}
	if len(store.Vars) != 0 {
		t.Fatalf("expected no named Node environment variable writes, got %#v", store.Vars)
	}

	// HKCU user env wins over process env, matching the Go engine.
	store.Vars["NODE_OPTIONS"] = "--user-env"
	store.Vars["NPM_CONFIG_PREFIX"] = `C:\user-prefix`
	eng.SetLookupEnvForTesting(func(key string) (string, bool) {
		switch key {
		case "NODE_OPTIONS":
			return "--process-env", true
		case "NPM_CONFIG_PREFIX":
			return `C:\process-prefix`, true
		}
		return "", false
	})
	ps = eng.GetPathStatus()
	if len(ps.EnvVars) != 2 ||
		ps.EnvVars[0].Value != "--user-env" ||
		ps.EnvVars[1].Value != `C:\user-prefix` {
		t.Fatalf("expected user env to win over process env, got %+v", ps.EnvVars)
	}

	store.EffectivePathDirs = []string{eng.PathEntry()}
	if ps = eng.GetPathStatus(); !ps.IsPrimary || len(ps.ActiveLocations) != 1 {
		t.Fatalf("expected YAWPS node.exe to be primary, got %+v", ps)
	}
}
