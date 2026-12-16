package nodejs

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"yawps/pkg/platform"
	"yawps/pkg/runtime"
)

func TestUninstallActiveFallbackSoleVersionAndCache(t *testing.T) {
	eng, paths, store := newNodeTestEngine(t)
	seedInstalledNode(t, paths, "node-v24.11.1-win-x64", seedNodeOptions{LTS: "Krypton"})
	seedInstalledNode(t, paths, "node-v26.15.0-win-x64", seedNodeOptions{})
	if _, err := eng.Switch("24.11.1"); err != nil {
		t.Fatal(err)
	}
	if err := paths.EnsureEngineDirs("node"); err != nil {
		t.Fatal(err)
	}
	cache24 := filepath.Join(paths.EngineDownloadsDir("node"), "node-v24.11.1-win-x64.zip")
	if err := os.WriteFile(cache24, []byte("cached"), 0644); err != nil {
		t.Fatal(err)
	}

	res, err := eng.Uninstall(runtime.UninstallOptions{VersionID: "24.11.1", AutoSwitch: true, CleanCache: true})
	if err != nil {
		t.Fatalf("Uninstall active fallback failed: %v", err)
	}
	if !res.WasActive || res.SwitchedTo == nil || res.SwitchedTo.ID != "node-v26.15.0-win-x64" {
		t.Fatalf("unexpected fallback result: %+v", res)
	}
	if len(res.DeletedCacheFiles) != 1 || res.DeletedCacheFiles[0] != cache24 {
		t.Fatalf("unexpected deleted cache files: %v", res.DeletedCacheFiles)
	}
	if _, statErr := os.Stat(filepath.Join(paths.EngineVersionsDir("node"), "node-v24.11.1-win-x64")); !os.IsNotExist(statErr) {
		t.Fatalf("expected removed version directory, err=%v", statErr)
	}
	if cur := eng.GetCurrent(); cur == nil || cur.ID != "node-v26.15.0-win-x64" {
		t.Fatalf("expected current 26 after fallback, got %+v", cur)
	}

	res, err = eng.Uninstall(runtime.UninstallOptions{VersionID: "26.15.0", AutoSwitch: true})
	if err != nil {
		t.Fatalf("Uninstall sole version failed: %v", err)
	}
	if !res.WasActive || res.SwitchedTo != nil {
		t.Fatalf("unexpected sole-version uninstall result: %+v", res)
	}
	if eng.GetCurrent() != nil {
		t.Fatal("expected no current after uninstalling sole version")
	}
	if store.UserPath != "" {
		t.Fatalf("expected root PATH removed after sole uninstall, got %q", store.UserPath)
	}
	cfg, _ := platform.LoadConfig(paths)
	if cfg.EngineSettings("node").LastActiveID != "" {
		t.Fatalf("expected lastActiveId cleared, got %q", cfg.EngineSettings("node").LastActiveID)
	}
	if len(eng.ListInstalled()) != 0 {
		t.Fatalf("expected no installed versions, got %+v", eng.ListInstalled())
	}
}

func TestUninstallNonActiveLastVersionCleansState(t *testing.T) {
	eng, paths, store := newNodeTestEngine(t)
	seedInstalledNode(t, paths, "node-v24.11.1-win-x64", seedNodeOptions{LTS: "Krypton"})

	res, err := eng.Uninstall(runtime.UninstallOptions{VersionID: "node-v24.11.1-win-x64", AutoSwitch: true})
	if err != nil {
		t.Fatalf("Uninstall inactive sole version failed: %v", err)
	}
	if res.WasActive || res.SwitchedTo != nil {
		t.Fatalf("unexpected inactive uninstall result: %+v", res)
	}
	if eng.GetCurrent() != nil || store.UserPath != "" {
		t.Fatalf("expected no current/PATH after removing last version, current=%+v path=%q", eng.GetCurrent(), store.UserPath)
	}
	cfg, _ := platform.LoadConfig(paths)
	if cfg.EngineSettings("node").LastActiveID != "" {
		t.Fatalf("expected empty lastActiveId, got %q", cfg.EngineSettings("node").LastActiveID)
	}
}

func TestUninstallFileLockErrorHint(t *testing.T) {
	eng, paths, _ := newNodeTestEngine(t)
	target := seedInstalledNode(t, paths, "node-v24.11.1-win-x64", seedNodeOptions{LTS: "Krypton"})
	if _, err := eng.Switch("24.11.1"); err != nil {
		t.Fatal(err)
	}
	eng.SetRemoveAllForTesting(func(string) error {
		return &os.PathError{Op: "remove", Path: target, Err: errors.New("Access is denied.")}
	})

	_, err := eng.Uninstall(runtime.UninstallOptions{VersionID: "24.11.1", AutoSwitch: true})
	if err == nil {
		t.Fatal("expected remove failure")
	}
	msg := strings.ToLower(err.Error())
	if !strings.Contains(msg, "failed to delete version directory") || !strings.Contains(msg, "close any running node") {
		t.Fatalf("expected file-lock hint, got %v", err)
	}
	if _, statErr := os.Stat(target); statErr != nil {
		t.Fatal("expected target preserved when remove fails")
	}
}

func TestFileLockHintMarkers(t *testing.T) {
	cases := []string{
		"Access is denied.",
		"The process cannot access the file because it is being used by another process.",
		"A sharing violation occurred.",
	}
	for _, message := range cases {
		if hint := fileLockHint(errors.New(message)); !strings.Contains(hint, "close any running node") {
			t.Fatalf("expected lock hint for %q, got %q", message, hint)
		}
	}
	if hint := fileLockHint(errors.New("not found")); hint != "" {
		t.Fatalf("expected no lock hint for unrelated error, got %q", hint)
	}
}
