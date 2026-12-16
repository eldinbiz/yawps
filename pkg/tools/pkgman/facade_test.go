package pkgman

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestExportedManagerFacade(t *testing.T) {
	tool, paths, _, _ := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
	fake := npmFake()
	stream := &fakeExecutor{}
	tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
	tool.SetStreamRunnersForTesting(stream.Stream, stream.Stream)

	status, err := tool.GetManagerStatus("npm")
	if err != nil || status.ID != "npm" || !status.Available {
		t.Fatalf("unexpected facade status: %+v err=%v", status, err)
	}
	settings, err := tool.GetManagerSettings("npm")
	if err != nil || settings.ManagerID != "npm" {
		t.Fatalf("unexpected facade settings: %+v err=%v", settings, err)
	}
	packages, err := tool.GetManagerGlobalPackages("npm")
	if err != nil || packages == nil {
		t.Fatalf("unexpected facade packages: %+v err=%v", packages, err)
	}
	result, err := tool.InstallManagerGlobalPackage("npm", "typescript", "", nil)
	if err != nil || result == nil || !result.Success {
		t.Fatalf("unexpected facade install: %+v err=%v", result, err)
	}
	if _, err := tool.CleanManagerCache("npm", "verify", nil); err != nil {
		t.Fatal(err)
	}
	cleanup, err := tool.CleanupManager("npm", PackageManagerCleanupOptions{ManagerID: "npm"}, nil)
	if err != nil || cleanup.ManagerID != "npm" {
		t.Fatalf("unexpected facade cleanup: %+v err=%v", cleanup, err)
	}
	if _, err := tool.GetManagerStatus("bun"); err == nil || !strings.Contains(err.Error(), "unsupported") {
		t.Fatalf("expected unsupported manager error, got %v", err)
	}
	if _, err := tool.CleanupManager("npm", PackageManagerCleanupOptions{ManagerID: "pnpm"}, nil); err == nil {
		t.Fatal("expected cleanup manager mismatch error")
	}

	prefix := filepath.Join(t.TempDir(), "npm-prefix")
	setNpmPrefixEnv(tool, prefix)
	if ok, err := tool.ToggleManagerGlobalBinPath("npm", true, false); err != nil || !ok {
		t.Fatalf("facade PATH toggle failed: %v %v", ok, err)
	}
	if ok, err := tool.ToggleManagerGlobalBinPath("npm", false, true); err != nil || !ok {
		t.Fatalf("facade PATH disable failed: %v %v", ok, err)
	}
}
