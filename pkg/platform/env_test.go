package platform

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnvManagerPreservesExpandSZAndAbortsOnReadError(t *testing.T) {
	store := NewMemoryEnvStore()
	store.UserPath = `%USERPROFILE%\bin;C:\Tools`
	store.ExpandSZ = true
	mgr := NewEnvManager(store)

	dirA := filepath.Join(string(filepath.Separator), "yawps", "engines", "php", "current")
	if err := mgr.AddDirectoryToUserPath(dirA); err != nil {
		t.Fatalf("AddDirectoryToUserPath failed: %v", err)
	}
	if !store.ExpandSZ {
		t.Fatal("expected ExpandSZ to remain true after AddDirectoryToUserPath")
	}
	if !strings.HasPrefix(store.UserPath, dirA+";") {
		t.Fatalf("expected %q prepended, got %q", dirA, store.UserPath)
	}
	if store.BroadcastCount != 1 {
		t.Fatalf("expected 1 WM_SETTINGCHANGE broadcast, got %d", store.BroadcastCount)
	}

	// Replacing directory in-place preserves REG_EXPAND_SZ
	dirB := filepath.Join(string(filepath.Separator), "yawps", "engines", "php", "next")
	if err := mgr.ReplaceDirectoryInUserPath(dirA, dirB); err != nil {
		t.Fatalf("ReplaceDirectoryInUserPath failed: %v", err)
	}
	if !store.ExpandSZ || !strings.HasPrefix(store.UserPath, dirB+";") {
		t.Fatalf("expected in-place replace preserving ExpandSZ, got %q (expand=%v)", store.UserPath, store.ExpandSZ)
	}

	// Read error must abort without wiping existing UserPath
	savedPath := store.UserPath
	store.ReadErr = errors.New("registry access denied")
	if err := mgr.AddDirectoryToUserPath(filepath.Join(string(filepath.Separator), "other")); err == nil {
		t.Fatal("expected error when ReadUserPath fails")
	}
	if store.UserPath != savedPath {
		t.Fatalf("UserPath corrupted on read error: got %q, want %q", store.UserPath, savedPath)
	}
	store.ReadErr = nil

	// RemoveDirectoryFromUserPath preserves remaining entries and REG_EXPAND_SZ
	if err := mgr.RemoveDirectoryFromUserPath(dirB); err != nil {
		t.Fatalf("RemoveDirectoryFromUserPath failed: %v", err)
	}
	if store.UserPath != `%USERPROFILE%\bin;C:\Tools` || !store.ExpandSZ {
		t.Fatalf("unexpected UserPath after removal: %q (expand=%v)", store.UserPath, store.ExpandSZ)
	}
}

func TestEnvManagerNamedVarsAndBoundaryChecks(t *testing.T) {
	store := NewMemoryEnvStore()
	mgr := NewEnvManager(store)

	if err := mgr.SetUserEnvVar("GOROOT", `C:\Users\dev\.yawps\engines\go\current`); err != nil {
		t.Fatalf("SetUserEnvVar failed: %v", err)
	}
	val, ok, err := mgr.GetUserEnvVar("GOROOT")
	if err != nil || !ok || val != `C:\Users\dev\.yawps\engines\go\current` {
		t.Fatalf("unexpected GetUserEnvVar result: val=%q ok=%v err=%v", val, ok, err)
	}
	if err := mgr.DeleteUserEnvVar("GOROOT"); err != nil {
		t.Fatalf("DeleteUserEnvVar failed: %v", err)
	}
	if _, ok, _ := mgr.GetUserEnvVar("GOROOT"); ok {
		t.Fatal("expected GOROOT to be deleted")
	}

	// Exact directory boundary check avoids false prefix match on current-backup
	curDir := filepath.Join("/tmp", "yawps", "engines", "php", "current")
	siblingExe := filepath.Join("/tmp", "yawps", "engines", "php", "current-backup", "php.exe")
	if IsPathManagedByDir(siblingExe, curDir) {
		t.Fatalf("expected sibling dir %q not to match %q", siblingExe, curDir)
	}
	managedExe := filepath.Join(curDir, "php.exe")
	if !IsPathManagedByDir(managedExe, curDir) {
		t.Fatalf("expected managed exe %q to match %q", managedExe, curDir)
	}
}

func TestScanExecutableLocationsNonNilAndPrecedence(t *testing.T) {
	tmp := t.TempDir()
	extDir := filepath.Join(tmp, "external")
	curDir := filepath.Join(tmp, "current")
	if err := os.MkdirAll(extDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(curDir, 0755); err != nil {
		t.Fatal(err)
	}

	store := NewMemoryEnvStore()
	mgr := NewEnvManager(store)
	empty := mgr.ScanExecutableLocations("php.exe")
	if empty == nil || len(empty) != 0 {
		t.Fatalf("expected non-nil empty slice, got %#v", empty)
	}

	if err := os.WriteFile(filepath.Join(extDir, "php.exe"), []byte("ext"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(curDir, "php.exe"), []byte("cur"), 0755); err != nil {
		t.Fatal(err)
	}
	store.EffectivePathDirs = []string{extDir, curDir, extDir}

	locs := mgr.ScanExecutableLocations("php.exe")
	if len(locs) != 2 {
		t.Fatalf("expected 2 deduplicated locations, got %v", locs)
	}
	if locs[0] != filepath.Join(extDir, "php.exe") || locs[1] != filepath.Join(curDir, "php.exe") {
		t.Fatalf("unexpected precedence order: %v", locs)
	}
}

func TestJunctionCreateReadDanglingRemove(t *testing.T) {
	tmp := t.TempDir()
	ops := NewDefaultJunctionOps()
	target1 := filepath.Join(tmp, "versions", "php-8.3")
	target2 := filepath.Join(tmp, "versions", "php-8.4")
	link := filepath.Join(tmp, "current")

	if err := os.MkdirAll(target1, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(target2, 0755); err != nil {
		t.Fatal(err)
	}

	if err := ops.Create(link, target1); err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	got, err := ops.ReadTarget(link)
	if err != nil || got != target1 {
		t.Fatalf("ReadTarget = %q, err=%v; want %q", got, err, target1)
	}

	// Switch to target2
	if err := ops.Create(link, target2); err != nil {
		t.Fatalf("re-Create failed: %v", err)
	}
	got, err = ops.ReadTarget(link)
	if err != nil || got != target2 {
		t.Fatalf("ReadTarget after switch = %q, err=%v; want %q", got, err, target2)
	}

	// Dangling target fails cleanly
	if err := os.RemoveAll(target2); err != nil {
		t.Fatal(err)
	}
	if _, err := ops.ReadTarget(link); err == nil {
		t.Fatal("expected error for dangling junction")
	}

	if err := ops.Remove(link); err != nil {
		t.Fatalf("Remove failed: %v", err)
	}
	if _, err := os.Lstat(link); !os.IsNotExist(err) {
		t.Fatalf("expected link removed, err=%v", err)
	}
}

func TestEnvManagerSystemEnvVarLookup(t *testing.T) {
	store := NewMemoryEnvStore()
	store.Vars["GOPATH"] = `C:\Users\dev\go`
	store.SystemVars["GoProxy"] = "https://corp.proxy.example,direct"
	mgr := NewEnvManager(store)

	// Isolated user vs system lookup + case-insensitive match
	if val, ok, err := mgr.GetSystemEnvVar("GOPROXY"); err != nil || !ok || val != "https://corp.proxy.example,direct" {
		t.Fatalf("unexpected GetSystemEnvVar result: val=%q ok=%v err=%v", val, ok, err)
	}
	if _, ok, err := mgr.GetSystemEnvVar("GOPATH"); err != nil || ok {
		t.Fatalf("expected GOPATH absent from SystemVars, got ok=%v err=%v", ok, err)
	}
	if val, ok, err := mgr.GetUserEnvVar("gopath"); err != nil || !ok || val != `C:\Users\dev\go` {
		t.Fatalf("expected case-insensitive UserVar lookup, got val=%q ok=%v err=%v", val, ok, err)
	}

	// Missing key returns "", false, nil
	if val, ok, err := mgr.GetSystemEnvVar("GOTOOLCHAIN"); err != nil || ok || val != "" {
		t.Fatalf("expected missing SystemVar, got val=%q ok=%v err=%v", val, ok, err)
	}

	// SystemReadErr propagates cleanly
	store.SystemReadErr = errors.New("hklm query failed")
	if _, _, err := mgr.GetSystemEnvVar("GOPROXY"); err == nil {
		t.Fatal("expected SystemReadErr to propagate")
	}
}

