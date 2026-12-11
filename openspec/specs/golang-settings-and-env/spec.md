# Golang Settings and Env Specification

## Purpose

Inspect and manage shared Go toolchain configuration (`GOPATH`, `GOBIN`, `GOMODCACHE`, `GOPROXY`, `GOPRIVATE`, `CGO_ENABLED`, `GOTOOLCHAIN`, and full `go env` output) via `go env -w`/`-u`, OS override scope detection, protected-key enforcement, and opt-in zero-UAC `HKCU\Environment` remediation.

## Requirements

### Requirement: Active Go Environment Inspection and Override Scope Detection

The Go engine (`pkg/engines/golang`) SHALL inspect the active YAWPS Go toolchain's `go env -json` and changed-key state, classify Windows OS overrides across `user` (`HKCU\Environment`), `system` (`HKLM`), and `session` scopes without requiring administrator privileges, and fail cleanly when Go is inactive or disabled.

#### Scenario: Active Enabled Go Version Returns Full Snapshot and Curated Entries

- **WHEN** `GetSettings()` runs while `engines/go/current/bin/go.exe` is active and enabled in `config.json`
- **THEN** YAWPS invokes that active `go.exe` with `GOROOT=<currentLink>` (and hidden console window on Windows) running `env -json` and `env -json -changed`
- **AND** returns a `GoSettingsSnapshot` containing `activeVersion`, `goEnvPath`, ordered curated entries (`GOPATH`, `GOBIN`, `GOMODCACHE`, `GOPROXY`, `GOPRIVATE`, `CGO_ENABLED`, `GOTOOLCHAIN`), and all sorted `entries` from `go env -json`

#### Scenario: Legacy Go Releases Fall Back Cleanly When -changed Is Unsupported

- **WHEN** an active Go toolchain older than Go 1.21 rejects `go env -json -changed`
- **THEN** `GetSettings()` falls back to parsing the `GOENV` file to mark `changed: true` entries instead of aborting settings inspection

#### Scenario: Inactive or Disabled Go Engine Blocks System Fallback Execution

- **WHEN** `GetSettings()`, `SetSettings()`, `UnsetSettings()`, or `MigrateUserEnvOverride()` is called while Go is disabled in `config.json` or `GetCurrent()` is `nil`
- **THEN** the engine returns `dependencySatisfied: false` (on read) or an explicit error (on mutations) without executing any external `go.exe` binary from Windows `PATH`

#### Scenario: Multi-Scope Override Detection Without UAC Elevation

- **WHEN** a `go env` key is defined in `HKCU\Environment`, `HKLM\SYSTEM\CurrentControlSet\Control\Session Manager\Environment`, or the inherited process environment
- **THEN** `GetSettings()` tags each entry with `overrideScope` (`"user"`, `"system"`, `"session"`, or `""`), `overrideValue`, and booleans `hasUserOverride` and `hasSystemOverride` using standard-user read-only Registry queries

### Requirement: Curated and General Go Environment Persistence via go env -w and -u

Go settings mutations SHALL persist non-empty key updates via `<current>/bin/go.exe env -w`, unset empty or reset keys via `go env -u`, validate keys against protected system variables (`GOROOT`, `GOENV`), and return refreshed settings state.

#### Scenario: SetSettings Batches Updates and Unsets Empty Values

- **WHEN** `SetSettings(updates)` is called with curated or custom `go env` keys (where empty value means unset/reset to Go default)
- **THEN** non-empty normalized keys run via `go.exe env -w KEY=VAL`, empty keys (such as `GOBIN=""` or `CGO_ENABLED=""`) run via `go.exe env -u KEY`, and `SetSettings` returns the refreshed `GoSettingsSnapshot`

#### Scenario: UnsetSettings Resets Explicit Keys via go env -u

- **WHEN** `UnsetSettings(["GOPROXY", "CGO_ENABLED"])` runs with an active enabled Go toolchain
- **THEN** `<current>/bin/go.exe env -u GOPROXY CGO_ENABLED` executes cleanly and the returned `GoSettingsSnapshot` reflects the reset values

#### Scenario: Protected Keys Rejected Safely Without Mutating Environment

- **WHEN** a caller attempts `SetSettings`, `UnsetSettings`, or `MigrateUserEnvOverride` for `GOROOT` or `GOENV` (case-insensitively) or passes invalid key names (`=` or empty)
- **THEN** YAWPS rejects the request with a descriptive validation error before invoking `go.exe` or touching `HKCU\Environment`

### Requirement: Zero-UAC Opt-In User Environment Override Migration

On explicit opt-in invocation, YAWPS SHALL migrate a `HKCU\Environment` override into the `go/env` file using standard-user permissions, scrubbing process and child environments while refusing automatically whenever an `HKLM` System override would still shadow `go env -w`.

#### Scenario: Opt-In HKCU Override Migrates Value Into go/env Cleanly

- **WHEN** `MigrateUserEnvOverride(key, overrideVal)` is invoked for a key present in `HKCU\Environment` (with no `HKLM` System override)
- **THEN** YAWPS deletes `HKCU\Environment\<KEY>` and broadcasts `WM_SETTINGCHANGE`, clears `<KEY>` from `os.Unsetenv` and child `go.exe` execution env so the active process sees the clean state, writes the value into `go/env` via `go.exe env -w`, and returns the updated snapshot with `overrideScope: ""`

#### Scenario: Dual HKCU and HKLM System Override Refuses Automatic Migration

- **WHEN** `MigrateUserEnvOverride(key, val)` is called while `<KEY>` is also defined in `HKLM\SYSTEM\CurrentControlSet\Control\Session Manager\Environment`
- **THEN** YAWPS refuses before modifying `HKCU\Environment` or `go/env` and returns a clear error explaining that an administrator-managed System (`HKLM`) variable would continue overriding `go/env`

### Requirement: Go Engine Settings Capability Exposure

The Go engine SHALL advertise `"go-settings"` in `Engine.Capabilities()` alongside `"installed"`, `"download"`, and `"env"` so the workspace UI dynamically activates the **Go Settings** sub-tab.

#### Scenario: Go Engine Reports Ordered Capabilities Including go-settings

- **WHEN** `Registry.GetWorkspaceState()` or `Registry.GetEngineState("go")` summarizes registered engines
- **THEN** Go's `EngineSummary.Capabilities` returns `["installed", "download", "go-settings", "env"]` without altering PHP's capability list or Composer's `TOOLS` registration
