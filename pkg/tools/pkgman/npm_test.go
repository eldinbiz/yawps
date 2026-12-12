package pkgman

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func npmFake() *fakeExecutor {
	fake := &fakeExecutor{}
	fake.setFunc(func(spec CommandSpec) CommandResult {
		line := strings.ToLower(commandLine(spec))
		switch {
		case strings.Contains(line, "ls -g --json"):
			return CommandResult{Stdout: `{"dependencies":{}}`}
		case strings.Contains(line, "outdated -g --json"):
			return CommandResult{Stdout: `{}`}
		case strings.HasSuffix(line, "--version"):
			return CommandResult{Stdout: "10.9.0\n"}
		default:
			return CommandResult{}
		}
	})
	return fake
}

func TestNpmPrefixPrecedence(t *testing.T) {
	tool, paths, store, home := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
	fake := npmFake()
	tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
	tool.SetStreamRunnersForTesting(fake.Stream, fake.Stream)

	status, err := tool.npmManager().GetStatus()
	if err != nil {
		t.Fatal(err)
	}
	if status.PrefixSource != "default" || !strings.HasSuffix(status.Prefix, filepath.Join("AppData", "Roaming", "npm")) {
		t.Fatalf("unexpected default prefix: %+v", status)
	}
	if status.ConfigPaths[0] != filepath.Join(home, ".npmrc") {
		t.Fatalf("unexpected user config path: %+v", status.ConfigPaths)
	}
	if status.CacheDir != filepath.Join(home, "AppData", "Local", "npm-cache") {
		t.Fatalf("unexpected npm cache dir: %q", status.CacheDir)
	}

	writeTestFile(t, filepath.Join(home, ".npmrc"), "prefix=C:\\user-prefix\n")
	status, err = tool.npmManager().GetStatus()
	if err != nil || status.PrefixSource != "user" || status.Prefix != `C:\user-prefix` {
		t.Fatalf("expected user prefix, got %+v err=%v", status, err)
	}

	tool.SetLookupEnvForTesting(func(key string) (string, bool) {
		if key == "NPM_CONFIG_PREFIX" {
			return `C:\env-prefix`, true
		}
		return "", false
	})
	status, err = tool.npmManager().GetStatus()
	if err != nil || status.PrefixSource != "env" || status.Prefix != `C:\env-prefix` {
		t.Fatalf("expected env prefix, got %+v err=%v", status, err)
	}
	_ = store
}

func TestNpmPackagesExitOneDataAndFailures(t *testing.T) {
	tool, paths, _, _ := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
	fake := &fakeExecutor{}
	tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
	tool.SetStreamRunnersForTesting(fake.Stream, fake.Stream)

	fake.setFunc(func(spec CommandSpec) CommandResult {
		line := strings.ToLower(commandLine(spec))
		switch {
		case strings.Contains(line, "ls -g --json"):
			return CommandResult{
				Stdout:   `{"dependencies":{"typescript":{"version":"5.4.0"},"npm":{"version":"10.9.0"}}}`,
				Stderr:   "npm warn something",
				ExitCode: 1,
				Err:      errors.New("exit status 1"),
			}
		case strings.Contains(line, "outdated -g --json"):
			return CommandResult{
				Stdout:   `{"typescript":{"current":"5.4.0","latest":"5.6.0","wanted":"5.6.0"}}`,
				Stderr:   "npm warn outdated",
				ExitCode: 1,
				Err:      errors.New("exit status 1"),
			}
		}
		return CommandResult{}
	})

	packages, err := tool.npmManager().GetGlobalPackages()
	if err != nil {
		t.Fatalf("expected exit-1 JSON data, got %v", err)
	}
	if len(packages) != 2 || packages[0].Name != "npm" || packages[1].Name != "typescript" {
		t.Fatalf("unexpected packages: %+v", packages)
	}
	if !packages[0].Reserved || packages[0].Removable {
		t.Fatalf("expected reserved npm package, got %+v", packages[0])
	}
	if !packages[1].IsPreset || !packages[1].Removable || packages[1].Version != "5.4.0" {
		t.Fatalf("unexpected typescript package: %+v", packages[1])
	}

	outdated, err := tool.npmManager().CheckGlobalPackageUpdates()
	if err != nil || len(outdated) != 1 || outdated[0].Latest != "5.6.0" || !outdated[0].IsOutdated {
		t.Fatalf("unexpected outdated data: %+v err=%v", outdated, err)
	}

	fake.setFunc(func(spec CommandSpec) CommandResult {
		if strings.Contains(strings.ToLower(commandLine(spec)), "ls -g --json") {
			return CommandResult{Stdout: "", Stderr: "npm error", ExitCode: 1, Err: errors.New("exit status 1")}
		}
		return CommandResult{}
	})
	if _, err := tool.npmManager().GetGlobalPackages(); err == nil || !strings.Contains(err.Error(), "empty output") {
		t.Fatalf("expected empty-output error, got %v", err)
	}

	fake.setFunc(func(spec CommandSpec) CommandResult {
		if strings.Contains(strings.ToLower(commandLine(spec)), "ls -g --json") {
			return CommandResult{Stdout: "{not json"}
		}
		return CommandResult{}
	})
	if _, err := tool.npmManager().GetGlobalPackages(); err == nil || !strings.Contains(err.Error(), "failed to parse") {
		t.Fatalf("expected parse error, got %v", err)
	}

	fake.setFunc(func(spec CommandSpec) CommandResult {
		if strings.Contains(strings.ToLower(commandLine(spec)), "ls -g --json") {
			return CommandResult{Stdout: `{}`}
		}
		return CommandResult{}
	})
	empty, err := tool.npmManager().GetGlobalPackages()
	if err != nil || len(empty) != 0 {
		t.Fatalf("expected missing-key JSON as empty package list, got %+v err=%v", empty, err)
	}

	fake.setFunc(func(spec CommandSpec) CommandResult {
		if strings.Contains(strings.ToLower(commandLine(spec)), "outdated -g --json") {
			return CommandResult{Stdout: "", Stderr: "network down", ExitCode: 1, Err: errors.New("exit status 1")}
		}
		return CommandResult{}
	})
	if _, err := tool.npmManager().CheckGlobalPackageUpdates(); err == nil || !strings.Contains(err.Error(), "empty output") {
		t.Fatalf("expected outdated empty-output error, got %v", err)
	}
}

func TestNpmSettingsAtomicMaskingAndReadOnlyMatrix(t *testing.T) {
	tool, paths, _, home := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
	fake := npmFake()
	tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
	tool.SetStreamRunnersForTesting(fake.Stream, fake.Stream)

	npmrc := filepath.Join(home, ".npmrc")
	prefix := filepath.Join(t.TempDir(), "npm-prefix")
	setNpmPrefixEnv(tool, prefix)
	writeTestFile(t, filepath.Join(prefix, "etc", "npmrc"), "registry=https://global.example/\n")
	writeTestFile(t, npmrc, "# keep this comment\nregistry=https://registry.npmjs.org/\n_authToken=secret-token\n")
	snapshot, err := tool.npmManager().GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	registry, ok := keyExists(snapshot.Curated, "registry")
	if !ok || !registry.IsCurated || registry.ReadOnly || registry.Value != "https://registry.npmjs.org/" {
		t.Fatalf("unexpected curated registry entry: %+v", registry)
	}
	if !registry.HasOverride || registry.OverrideScope != "global" || registry.OverrideValue != "https://global.example/" {
		t.Fatalf("expected global override detection, got %+v", registry)
	}
	token, ok := keyExists(snapshot.Entries, "_authToken")
	if !ok || !token.IsSecret || token.Value == "secret-token" || token.MaskedValue == "" {
		t.Fatalf("expected masked secret entry, got %+v", token)
	}
	if !snapshot.HasSecrets {
		t.Fatal("expected HasSecrets")
	}

	if _, err := tool.npmManager().SetSettings(map[string]string{"registry": "https://custom.example/"}); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(npmrc)
	content := string(raw)
	if !strings.Contains(content, "# keep this comment") || !strings.Contains(content, "registry=https://custom.example/") {
		t.Fatalf("expected comment-preserving atomic write, got %q", content)
	}
	if strings.Count(content, "registry=") != 1 {
		t.Fatalf("expected one registry line, got %q", content)
	}
	if _, err := tool.npmManager().UnsetSettings([]string{"registry"}); err != nil {
		t.Fatal(err)
	}
	raw, _ = os.ReadFile(npmrc)
	if strings.Contains(string(raw), "registry=") || !strings.Contains(string(raw), "# keep this comment") {
		t.Fatalf("unexpected unset result: %q", raw)
	}
	if _, err := tool.npmManager().SetSettings(map[string]string{"not-curated": "x"}); err == nil {
		t.Fatal("expected non-curated key rejection")
	}
	if err := setNPMRCValues(npmrc, map[string]string{"_authToken": "********"}); err == nil {
		t.Fatal("expected masked placeholder rejection for secret key")
	}
	beforeMasked, _ := os.ReadFile(npmrc)
	if err := setNPMRCValues(npmrc, map[string]string{"registry": "********"}); err == nil {
		t.Fatal("expected masked placeholder rejection for non-secret key")
	}
	afterMasked, _ := os.ReadFile(npmrc)
	if string(beforeMasked) != string(afterMasked) {
		t.Fatal("expected masked-placeholder rejection to leave .npmrc unchanged")
	}
	beforeInjection := append([]byte(nil), afterMasked...)
	if err := setNPMRCValues(npmrc, map[string]string{"registry": "https://ok/\nmalicious=true"}); err == nil {
		t.Fatal("expected newline injection in value to be rejected")
	}
	if err := setNPMRCValues(npmrc, map[string]string{"registry\nmalicious": "value"}); err == nil {
		t.Fatal("expected newline injection in key to be rejected")
	}
	afterInjection, _ := os.ReadFile(npmrc)
	if string(beforeInjection) != string(afterInjection) {
		t.Fatal("expected newline-injection rejection to leave .npmrc unchanged")
	}
	if _, statErr := os.Stat(npmrc + ".tmp"); !os.IsNotExist(statErr) {
		t.Fatal("expected no leftover .tmp file after newline rejection")
	}
}

func TestNpmOperationsReservedSkipsAndNoSelfUpdate(t *testing.T) {
	tool, paths, _, _ := newPkgmanHarness(t)
	seedNodeCurrent(t, paths, "node-v24.11.1-win-x64", nodeSeedOptions{CreateLink: true})
	fake := &fakeExecutor{}
	fake.setFunc(func(spec CommandSpec) CommandResult {
		line := strings.ToLower(commandLine(spec))
		switch {
		case strings.Contains(line, "ls -g --json"):
			return CommandResult{Stdout: `{"dependencies":{"npm":{"version":"10.9.0"},"typescript":{"version":"5.4.0"}}}`}
		case strings.Contains(line, "outdated -g --json"):
			return CommandResult{Stdout: `{}`}
		}
		return CommandResult{}
	})
	stream := &fakeExecutor{}
	tool.SetCommandRunnersForTesting(fake.Run, fake.Run)
	tool.SetStreamRunnersForTesting(stream.Stream, stream.Stream)

	if _, err := tool.npmManager().InstallGlobalPackage("npm", "10.0.0", nil); err == nil {
		t.Fatal("expected reserved npm install rejection")
	}
	if len(stream.snapshot()) != 0 {
		t.Fatal("expected no manager command for reserved package")
	}

	result, err := tool.npmManager().InstallGlobalPackage("typescript", "5.6.0", func(string) {})
	if err != nil || result == nil || !result.Success {
		t.Fatalf("install failed: %+v err=%v", result, err)
	}
	if !hasCall(stream.snapshot(), "install -g typescript@5.6.0") {
		t.Fatalf("expected npm install command, got %#v", stream.snapshot())
	}
	state := tool.loadState()
	if state.Managers["npm"] == nil || state.Managers["npm"].LastNodeAbi != "137" {
		t.Fatalf("expected npm ABI refresh in state, got %+v", state.Managers)
	}

	stream.reset()
	update, err := tool.npmManager().UpdateGlobalPackages(nil, true, nil)
	if err != nil || update == nil || !update.Success {
		t.Fatalf("update all failed: %+v err=%v", update, err)
	}
	if specsHaveArg(stream.snapshot(), "npm") {
		t.Fatalf("bulk update must not mutate reserved npm: %#v", stream.snapshot())
	}
	if len(update.Skipped) != 1 || update.Skipped[0].Name != "npm" || update.Skipped[0].Code != PackageManagerSkipReservedPackage {
		t.Fatalf("expected reserved npm skip, got %+v", update.Skipped)
	}
	if !hasCall(stream.snapshot(), "update -g typescript") {
		t.Fatalf("expected typescript update, got %#v", stream.snapshot())
	}

	stream.reset()
	if _, err := tool.npmManager().UpdateGlobalPackages([]string{"npm", "typescript"}, true, nil); err == nil {
		t.Fatal("expected explicit named update with all=true to reject reserved npm")
	}
	if len(stream.snapshot()) != 0 {
		t.Fatalf("explicit reserved update must not run a manager command: %#v", stream.snapshot())
	}

	stream.reset()
	removed, err := tool.npmManager().RemoveGlobalPackages([]string{"pnpm", "typescript"}, nil)
	if err != nil || removed == nil || !removed.Success {
		t.Fatalf("mixed remove failed: %+v err=%v", removed, err)
	}
	if !hasCall(stream.snapshot(), "uninstall -g typescript") || specsHaveArg(stream.snapshot(), "pnpm") {
		t.Fatalf("mixed remove must only remove typescript: %#v", stream.snapshot())
	}
	if len(removed.Skipped) != 1 || removed.Skipped[0].Name != "pnpm" || removed.Skipped[0].Code != PackageManagerSkipReservedPackage {
		t.Fatalf("expected reserved pnpm skip, got %+v", removed.Skipped)
	}
	if len(removed.Succeeded) != 1 || removed.Succeeded[0] != "typescript" {
		t.Fatalf("expected typescript success, got %+v", removed.Succeeded)
	}

	stream.reset()
	if _, err := tool.npmManager().RemoveGlobalPackages([]string{"pnpm"}, nil); err == nil || !strings.Contains(err.Error(), "managed by Node/Corepack") {
		t.Fatalf("expected reserved-only remove guidance, got %v", err)
	}
	if len(stream.snapshot()) != 0 {
		t.Fatalf("reserved-only remove must spawn no command: %#v", stream.snapshot())
	}

	stream.reset()
	if _, err := tool.npmManager().CleanCache("clean", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := tool.npmManager().CleanCache("verify", nil); err != nil {
		t.Fatal(err)
	}
	if !hasCall(stream.snapshot(), "cache clean --force") || !hasCall(stream.snapshot(), "cache verify") {
		t.Fatalf("expected npm cache commands, got %#v", stream.snapshot())
	}
	for _, spec := range stream.snapshot() {
		line := strings.ToLower(commandLine(spec))
		if strings.Contains(line, "install -g npm") || strings.Contains(line, "update -g npm") {
			t.Fatalf("npm must never self-update: %s", line)
		}
	}
}
