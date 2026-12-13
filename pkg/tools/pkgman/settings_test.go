package pkgman

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestPNPMMalformedConfigJSONFallsBackWithoutPanic(t *testing.T) {
	tool, paths, store, _ := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
	binDir := filepath.Join(t.TempDir(), "bin")
	makeExecutableFile(t, binDir, "pnpm.cmd")
	setManagerPath(t, tool, store, binDir)

	fake := &fakeExecutor{}
	fake.setFunc(func(spec CommandSpec) CommandResult {
		line := strings.ToLower(commandLine(spec))
		switch {
		case strings.Contains(line, "config list --json"):
			return CommandResult{Stdout: "{not valid json"}
		case strings.HasSuffix(strings.TrimSpace(line), "--version"):
			return CommandResult{Stdout: "9.12.0\n"}
		case strings.Contains(line, "bin -g"):
			return CommandResult{Stdout: "C:\\pnpm\\bin\n"}
		case strings.Contains(line, "store path"):
			return CommandResult{Stdout: "C:\\pnpm\\store\n"}
		default:
			return CommandResult{}
		}
	})
	tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
	tool.SetStreamRunnersForTesting(fake.Stream, fake.Stream)

	snapshot, err := tool.pnpmManager().GetSettings()
	if err != nil {
		t.Fatalf("malformed pnpm config must degrade without error: %v", err)
	}
	if !strings.Contains(strings.Join(snapshot.Notes, " "), "not valid JSON") {
		t.Fatalf("expected malformed-config note, got %v", snapshot.Notes)
	}
	foundDefault := false
	for _, path := range snapshot.ConfigPaths {
		if strings.EqualFold(filepath.Clean(path), filepath.Clean(tool.pnpmConfigPath())) {
			foundDefault = true
		}
	}
	if !foundDefault {
		t.Fatalf("expected default pnpm config path, got %+v", snapshot.ConfigPaths)
	}
}

func TestPNPMSettingsReadOnlyConfigSecretsAndSharedOverrides(t *testing.T) {
	tool, paths, store, home := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
	binDir := filepath.Join(t.TempDir(), "bin")
	makeExecutableFile(t, binDir, "pnpm.cmd")
	setManagerPath(t, tool, store, binDir)
	writeTestFile(t, filepath.Join(home, ".npmrc"), "registry=https://user.example/\n_authToken=user-secret\n")

	fake := &fakeExecutor{}
	fake.setFunc(func(spec CommandSpec) CommandResult {
		line := strings.ToLower(commandLine(spec))
		switch {
		case strings.Contains(line, "config list --json"):
			return CommandResult{Stdout: `{"registry":"https://manager.example/","//registry.example/:_authToken":"manager-secret"}`}
		case strings.HasSuffix(line, "--version"):
			return CommandResult{Stdout: "9.12.0\n"}
		case strings.Contains(line, "bin -g"):
			return CommandResult{Stdout: `C:\pnpm\bin` + "\n"}
		case strings.Contains(line, "store path"):
			return CommandResult{Stdout: `C:\pnpm\store` + "\n"}
		default:
			return CommandResult{}
		}
	})
	tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
	tool.SetStreamRunnersForTesting(fake.Stream, fake.Stream)
	tool.SetLookupEnvForTesting(func(key string) (string, bool) {
		if key == "NPM_CONFIG_REGISTRY" {
			return "https://env.example/", true
		}
		return "", false
	})

	snapshot, err := tool.pnpmManager().GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	registry, ok := keyExists(snapshot.Curated, "registry")
	if !ok || !registry.IsCurated || registry.ReadOnly {
		t.Fatalf("expected editable shared registry, got %+v", registry)
	}
	if !registry.HasOverride || registry.OverrideScope != "env" || registry.OverrideValue != "https://env.example/" {
		t.Fatalf("expected env override on shared registry, got %+v", registry)
	}
	userToken, ok := keyExists(snapshot.Entries, "_authToken")
	if !ok || !userToken.IsSecret || userToken.Value == "user-secret" {
		t.Fatalf("expected masked shared npmrc secret, got %+v", userToken)
	}
	managerToken, ok := keyExists(snapshot.Entries, "//registry.example/:_authToken")
	if !ok || !managerToken.ReadOnly || managerToken.Scope != "manager" || !managerToken.IsSecret {
		t.Fatalf("expected read-only manager-scope secret, got %+v", managerToken)
	}
	if !snapshot.HasSecrets {
		t.Fatal("expected HasSecrets for pnpm settings")
	}

	if _, err := tool.pnpmManager().SetSettings(map[string]string{"registry": "https://shared-write.example/"}); err != nil {
		t.Fatal(err)
	}
	raw, _ := readConfigFile(filepath.Join(home, ".npmrc"))
	if !strings.Contains(raw, "registry=https://shared-write.example/") {
		t.Fatalf("expected shared npmrc write, got %q", raw)
	}
	if _, err := tool.pnpmManager().SetSettings(map[string]string{"_authToken": "********"}); err == nil {
		t.Fatal("expected pnpm secret/masked write rejection")
	}
	beforeMasked, _ := readConfigFile(filepath.Join(home, ".npmrc"))
	if _, err := tool.pnpmManager().SetSettings(map[string]string{"registry": "********"}); err == nil {
		t.Fatal("expected pnpm non-secret masked write rejection")
	}
	afterMasked, _ := readConfigFile(filepath.Join(home, ".npmrc"))
	if beforeMasked != afterMasked {
		t.Fatal("expected masked-placeholder rejection to leave shared .npmrc unchanged")
	}
	if _, err := tool.pnpmManager().UnsetSettings([]string{"registry"}); err != nil {
		t.Fatal(err)
	}
	raw, _ = readConfigFile(filepath.Join(home, ".npmrc"))
	if strings.Contains(raw, "registry=https://shared-write.example/") {
		t.Fatalf("expected registry unset, got %q", raw)
	}
}

func TestGetManagerSettingsReportsNodeDependency(t *testing.T) {
	t.Run("active node", func(t *testing.T) {
		tool, paths, _, _ := newPkgmanHarness(t)
		seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
		snapshot, err := tool.GetManagerSettings("npm")
		if err != nil {
			t.Fatal(err)
		}
		if !snapshot.DependencySatisfied || snapshot.DependencyMessage != "" {
			t.Fatalf("expected satisfied Node dependency, got %+v", snapshot)
		}
	})

	t.Run("no active node", func(t *testing.T) {
		tool, _, _, _ := newPkgmanHarness(t)
		snapshot, err := tool.GetManagerSettings("npm")
		if err != nil {
			t.Fatal(err)
		}
		if snapshot.DependencySatisfied || strings.TrimSpace(snapshot.DependencyMessage) == "" {
			t.Fatalf("expected unsatisfied Node dependency message, got %+v", snapshot)
		}
	})
}

func TestSetAndUnsetManagerSettingsReportNodeDependency(t *testing.T) {
	tool, paths, _, _ := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})

	set, err := tool.SetManagerSettings("npm", map[string]string{"registry": "https://example.invalid/"})
	if err != nil {
		t.Fatal(err)
	}
	if !set.DependencySatisfied || set.DependencyMessage != "" {
		t.Fatalf("expected satisfied Node dependency after set, got %+v", set)
	}

	unset, err := tool.UnsetManagerSettings("npm", []string{"registry"})
	if err != nil {
		t.Fatal(err)
	}
	if !unset.DependencySatisfied || unset.DependencyMessage != "" {
		t.Fatalf("expected satisfied Node dependency after unset, got %+v", unset)
	}
}
