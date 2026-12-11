# Design: Go Settings & Environment Management (`add-golang-settings`)

## Context

Change 1 (`add-golang-engine`) registered the `go` engine in `YAWPS` with `Capabilities() = ["installed", "download", "env"]`, NTFS junction switching under `<baseDir>/engines/go/current`, `HKCU\Environment\Path` (`current\bin`), and safe `HKCU\Environment\GOROOT` wiring. Unlike PHP (which stores per-version configuration inside each version's `php.ini`), Go persists settings globally per user in a shared `go/env` file (`%APPDATA%\go\env` or `%GOENV%`) via `go env -w` and `go env -u`, while Windows User (`HKCU`), System (`HKLM`), or parent-process environment variables take precedence over `go/env`.

## Goals / Non-Goals

**Goals:**
- Expose a **Go Settings** sub-tab (`data-cap="go-settings"`) inside the shared Engine Page when `ENGINES -> Go` is active, implementing **Option A**: 7 curated configuration cards (`GOPATH`, `GOBIN`, `GOMODCACHE`, `GOPROXY`, `GOPRIVATE`, `CGO_ENABLED`, `GOTOOLCHAIN`) plus a collapsible searchable read-only **All `go env`** inspector.
- Execute the YAWPS-managed active `<current>/bin/go.exe` cleanly (`GOROOT=<current>`, hidden console window on Windows, graceful fallback for Go `<= 1.20` when `-changed` is unavailable), gating mutations when Go is disabled or inactive so an external system `go.exe` is never accidentally invoked.
- Classify Windows OS overrides accurately across `user` (`HKCU`), `system` (`HKLM` read-only via `registry.QUERY_VALUE`), and `session` (`os.LookupEnv`) scopes, defaulting strictly to non-destructive warnings while providing opt-in zero-UAC confirmation-gated remediation (`Migrate to go/env`) for `HKCU`-only overrides.
- Protect `GOROOT` (owned by Tier 1 `Environment & PATH`) and `GOENV` from mutations across GUI, RPC, and CLI.
- Provide `yawps go config` CLI commands supporting arbitrary valid `go env` keys with override warnings and accurate non-zero exit codes.

**Non-Goals:**
- Implementing Tier 3 (`add-golang-tools` / `go-tools` sub-tab and `yawps go tools`).
- Mutating `HKLM\SYSTEM\CurrentControlSet\Control\Session Manager\Environment` (preserves strict zero-UAC compliance).
- Auto-deleting or auto-modifying `HKCU\Environment` variables silently during `Save Settings`.

## Architecture & Decisions

### 1. Platform System Env Inspection (`pkg/platform/`)
Extend `EnvStore`, `EnvManager`, and `MemoryEnvStore` cleanly without elevating privileges:
- `EnvStore` adds `ReadSystemEnvVar(name string) (value string, exists bool, err error)`.
- `WindowsEnvStore.ReadSystemEnvVar` opens `HKLM\SYSTEM\CurrentControlSet\Control\Session Manager\Environment` strictly with `registry.QUERY_VALUE` (never `SET_VALUE`). If the key or value returns `registry.ErrNotExist`, returns `("", false, nil)`.
- `MemoryEnvStore` adds `SystemVars map[string]string` (and optional `SystemReadErr error` or `ReadErr`) so Linux unit tests simulate `HKCU`, `HKLM`, dual `HKCU+HKLM`, and session-only overrides cleanly.
- `EnvManager.GetSystemEnvVar(name string)` wraps `m.Store.ReadSystemEnvVar(name)`.

### 2. Go Subprocess Execution & Legacy Fallback (`pkg/engines/golang/`)
- Introduce build-tagged command helpers:
  - `pkg/engines/golang/cmd_windows.go` (`//go:build windows`): `configureHiddenCmd(cmd *exec.Cmd)` sets `cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}` so Wails GUI `go env` invocations never flash transient console windows.
  - `pkg/engines/golang/cmd_other.go` (`//go:build !windows`): no-op stub for cross-compilation and Linux unit tests.
- Injectable command runner on `Engine` (`runGoCmd func(exePath string, envOverrides map[string]string, unsetKeys []string, args ...string) ([]byte, []byte, error)`) defaulting to `os/exec.Command`:
  - Always forces `GOROOT=<e.CurrentLink()>` in the child environment so `go.exe` always resolves the YAWPS-managed toolchain.
  - Removes any keys listed in `unsetKeys` from `cmd.Env` before spawning.
- Inspection sequence in `GetSettings()`:
  1. Verify `e.IsEnabled()` (via `platform.LoadConfig(e.paths).EngineSettings("go").Enabled`) and `cur := e.GetCurrent()`. If either fails/is nil, return `&GoSettingsSnapshot{EngineEnabled: enabled, ActiveVersion: cur, DependencySatisfied: false, DependencyMessage: ..., Curated: [], Entries: []}` (never falling back to external `PATH` `go.exe`).
  2. Run `go.exe env -json` -> unmarshal into `map[string]string`. Extract `GOENV`.
  3. Run `go.exe env -json -changed` -> unmarshal into `changedMap`. If `-changed` exits non-zero (Go `<= 1.20`), fall back cleanly to `parseGoEnvFile(goEnvPath)` (ignoring comments/blank lines and parsing `KEY=VAL` entries) so legacy toolchains continue working.
  4. Resolve override metadata per key:
     - `userVal, hasUser, _ := e.env.GetUserEnvVar(key)`
     - `sysVal, hasSys, _ := e.env.GetSystemEnvVar(key)`
     - `procVal, hasProc := e.lookupEnv(key)` (injectable, defaults to `os.LookupEnv`)
     - Determine `overrideScope` precedence matching runtime Go lookup:
       - If `hasSys` and `hasUser` -> note `hasSystemOverride: true`, `hasUserOverride: true`; check Windows precedence (on Windows, User env overrides System env except for `Path` appending, so effective Windows `overrideScope = "user"` if `hasUser`, while `hasSystemOverride = true` explicitly blocks one-click HKCU migration so the developer isn't left with an active `HKLM` override).
       - Else if `hasUser` -> `overrideScope = "user"`, `overrideValue = userVal`.
       - Else if `hasSys` -> `overrideScope = "system"`, `overrideValue = sysVal`.
       - Else if `hasProc` && `!strings.EqualFold(key, "GOROOT")` (excluding YAWPS-injected `GOROOT`) && `(procVal == goEnvMap[key] || ...)` when not set only in `go/env` -> wait: `go env -json` reflects process env automatically! Specifically, if `!hasUser && !hasSys && hasProc`, classify `overrideScope = "session"`, `overrideValue = procVal`.

```text
  Key Resolution Flow (per key in GoSettingsSnapshot)
  +-------------------+    +-------------------+    +-------------------+
  | HKCU\Environment  |    | HKLM\...\Env      |    | os.LookupEnv      |
  | (hasUserOverride) |    | (hasSystemOverr.) |    | (session process) |
  +---------+---------+    +---------+---------+    +---------+---------+
            |                        |                        |
            +------------+-----------+------------------------+
                         v
      - hasUser && !hasSys  ==> overrideScope = "user"   (HKCU migrate OK)
      - hasUser && hasSys   ==> overrideScope = "user", hasSystemOverride = true (migration blocked w/ warning)
      - !hasUser && hasSys  ==> overrideScope = "system" (read-only HKLM guidance)
      - !hasUser && !hasSys && hasProc ==> overrideScope = "session" (launching shell only)
      - otherwise           ==> overrideScope = ""       (editable via go env -w / -u)
```

### 3. Protected Keys, Batch Writes & Safe HKCU Migration
- Protected keys (case-insensitive `strings.EqualFold`): `GOROOT` and `GOENV`. Also validate `key != ""`, no `=` or whitespace/newlines. `SetSettings`, `UnsetSettings`, and `MigrateUserEnvOverride` reject these before touching `go.exe` or Windows Registry.
- `SetSettings(updates map[string]string)`:
  - Normalize keys via `strings.ToUpper(strings.TrimSpace(k))`.
  - Reject protected/invalid keys immediately.
  - Partition into non-empty assignments (`KEY=VALUE`) and empty values (`KEY == ""`).
  - Reject if any key has an active OS override (`hasUserOverride || hasSystemOverride || overrideScope == "session"`) with an actionable error telling the user whether it is overridden by User Env (suggesting `migrate-override`), System Env (`HKLM`), or current shell session — guaranteeing non-destructive behavior on batch saves.
  - Run `go.exe env -w K1=V1 ...` for non-empty items and `go.exe env -u K2 ...` for empty items.
  - Return refreshed `e.GetSettings()`.
- `UnsetSettings(keys []string)`:
  - Normalize, validate against protected/invalid keys, reject if overridden by Windows/Session env, invoke `go.exe env -u K1 ...`, return refreshed `e.GetSettings()`.
- `MigrateUserEnvOverride(key, value string)`:
  1. Normalize `key := strings.ToUpper(strings.TrimSpace(key))`; reject if protected/invalid.
  2. Verify active enabled Go toolchain exists (`GetCurrent()` and `IsEnabled()`).
  3. Inspect `GetUserEnvVar(key)` and `GetSystemEnvVar(key)`.
     - Refuse if `hasSys` is true (`"cannot migrate %s cleanly because a System (HKLM) environment variable override is also set; remove the System variable with Administrator settings first"`).
     - Require `hasUser` to be true (unless returning clean error if no HKCU override exists).
  4. Resolve target value: use trimmed caller `value` if supplied explicitly, else preserve `userVal`.
  5. Delete `HKCU\Environment\<KEY>` via `e.env.DeleteUserEnvVar(key)` (broadcasts `WM_SETTINGCHANGE`).
  6. Scrub `key` from YAWPS's own process environment (`e.unsetEnv(key)` / `os.Unsetenv(key)`) AND pass `unsetKeys: []string{key}` to `runGoCmd` so the child `go.exe` process does not still see an inherited copy when running `go env -w`.
  7. Persist via `go.exe env -w <KEY>=<VAL>` (if target value non-empty) or `go.exe env -u <KEY>` (if empty). If `go.exe env -w` fails, attempt best-effort rollback restoring `HKCU\Environment\<KEY>` so the user never loses their old setting.
  8. Return refreshed `e.GetSettings()`.

### 4. Canonical DTOs, `app.go`, `bridge.js`, and `wailsjs/` Contract

#### Go Structs (`pkg/engines/golang/settings.go`)
```go
type GoEnvEntry struct {
	Key               string   `json:"key"`
	Value             string   `json:"value"`
	Changed           bool     `json:"changed"`
	ReadOnly          bool     `json:"readOnly"`
	ProtectedReason   string   `json:"protectedReason,omitempty"`
	OverrideScope     string   `json:"overrideScope,omitempty"` // "", "user", "system", "session"
	OverrideValue     string   `json:"overrideValue,omitempty"`
	HasUserOverride   bool     `json:"hasUserOverride"`
	HasSystemOverride bool     `json:"hasSystemOverride"`
	Description       string   `json:"description,omitempty"`
	Presets           []string `json:"presets,omitempty"`
}

type GoSettingsSnapshot struct {
	DependencySatisfied bool                `json:"dependencySatisfied"`
	DependencyMessage   string              `json:"dependencyMessage,omitempty"`
	EngineEnabled       bool                `json:"engineEnabled"`
	ActiveVersion       *runtime.VersionInfo `json:"activeVersion"`
	GoEnvPath           string              `json:"goEnvPath"`
	Curated             []GoEnvEntry        `json:"curated"`
	Entries             []GoEnvEntry        `json:"entries"`
}
```
Notice `Curated` and `Entries` are always initialized as non-nil `make([]GoEnvEntry, 0)` so JSON serialization never emits `null` to JavaScript.

#### Wails RPCs & Bridge Surface
- **`main.go`**: Pass `goEng` to `cli.Run(reg, phpEng, goEng, compTool, args)` (or `NewRunner`) and `NewApp(reg, phpEng, goEng, compTool)`.
- **`app.go`** adds `goEng *golang.Engine` and 4 bound methods:
  1. `GoGetSettings() (*golang.GoSettingsSnapshot, error)`
  2. `GoSetSettings(updates map[string]string) (*golang.GoSettingsSnapshot, error)`
  3. `GoUnsetSettings(keys []string) (*golang.GoSettingsSnapshot, error)`
  4. `GoMigrateUserEnvOverride(payload map[string]interface{}) (*golang.GoSettingsSnapshot, error)` (extracts `"key"` and optional `"value"` from `payload`, enforcing `goEng != nil`).
- **`src/gui/renderer/bridge.js`** adds:
  - `goGetSettings: () => callGo('GoGetSettings')`
  - `goSetSettings: (updates = {}) => callGo('GoSetSettings', updates)`
  - `goUnsetSettings: (keys = []) => callGo('GoUnsetSettings', keys)`
  - `goMigrateUserEnvOverride: (payload) => callGo('GoMigrateUserEnvOverride', payload)`
- **`src/gui/renderer/wailsjs/`**:
  - `models.ts`: add `export namespace golang` containing `GoEnvEntry` and `GoSettingsSnapshot` (nesting `runtime.VersionInfo` via `convertValues`).
  - `go/main/App.js` & `go/main/App.d.ts`: add `GoGetSettings`, `GoSetSettings`, `GoUnsetSettings`, `GoMigrateUserEnvOverride`.

### 5. CLI Design (`yawps go config ...`)
Extend `handleGo` in `pkg/cli/cli.go` before delegating to `handleEngine` (mirroring `handlePhp`'s handling of `ext`) to intercept `sub == "config"`:
- `yawps go config` or `yawps go config list [--all]`
  - Calls `goEng.GetSettings()`. If `!snap.DependencySatisfied`, prints error and exits `1`.
  - Prints `GOENV` path, active Go version, and curated table (or all `Entries` when `--all` is passed) with `[changed]` and `[OVERRIDE: User Env (HKCU) | System Env (HKLM) | Session]` tags.
- `yawps go config get <KEY>`
  - Case-insensitive lookup in `snap.Entries`; prints value, changed flag, and override details (or error if unknown key / Go inactive, exit `1`).
- `yawps go config set <KEY> <VALUE>` (also supports single-arg `KEY=VALUE`, rejecting extra unexpected args)
  - Calls `goEng.SetSettings(map[string]string{key: val})`, prints `[OK]` confirmation (or error if protected / overridden / invalid, exit `1`).
- `yawps go config unset <KEY...>`
  - Calls `goEng.UnsetSettings(keys)`, prints `[OK]` confirmation, exits `1` on error.
- `yawps go config migrate-override <KEY> [-y|--yes|--force]`
  - Inspects `snap`; if key lacks `user` override or is blocked by `system` override, prints clear error and exits `1`.
  - Prompts `[y/N]` in interactive TTY unless `-y`/`--yes`/`--force` is set (returning exit `0` or cancelling safely on decline).
  - Calls `goEng.MigrateUserEnvOverride(key, "")` and reminds user to restart open shells.

### 6. GUI Design (`src/gui/renderer/`)
- **`index.html` & `styles.css`**:
  - Inside `#engine-sub-tabs-bar`, add `<button class="sub-tab-btn hidden" data-subtab="tab-go-settings" data-cap="go-settings" role="tab" aria-selected="false" type="button"><span>Go Settings</span></button>` directly before `tab-env`.
  - Add `<section id="tab-go-settings" class="sub-tab-pane" role="tabpanel">` containing:
    - Pane header (`Go Settings & Environment`, `GOENV` subtitle/path display `#go-env-file-path`, `#btn-go-open-env-folder`, `#btn-go-save-settings`).
    - `#go-settings-dependency-alert` (Brutalist alert banner shown when Go is disabled or inactive).
    - `#go-curated-grid` (`.directives-form-grid` populated cleanly or declarative 7 cards with deterministic IDs: `input-go-GOPATH`, `input-go-GOBIN`, `input-go-GOMODCACHE`, `input-go-GOPROXY`, `input-go-GOPRIVATE`, `go-cgo-group` segmented 3-state buttons `[Auto | Enabled (1) | Disabled (0)]`, `input-go-GOTOOLCHAIN`, preset `.preset-buttons`, Open Folder actions for `GOPATH`/`GOMODCACHE`, Reset buttons, override warning badges, and `Migrate to go/env` buttons).
    - Collapsible **All `go env` Variables** inspector (`#btn-toggle-go-all-env`, `#go-all-env-panel`, `#go-env-search`, `#go-env-changed-only`, `#go-all-env-list`).
- **`app.js`**:
  - Update `ENGINE_METADATA.go.defaultCapabilities` to `['installed', 'download', 'go-settings', 'env']`.
  - Hook `switchEngineSubTab('tab-go-settings')` -> `loadGoSettings()`.
  - Ensure `saveGoSettings()` only sends **editable, non-overridden** dirty/form keys so overriding fields never block saving unrelated keys (`GOPROXY`, `GOTOOLCHAIN`, etc.), while explicit per-field `Reset` calls `goUnsetSettings([key])` and `Migrate to go/env` opens `#modal-confirm` (matching Composer's Brutalist modal pattern) and calls `goMigrateUserEnvOverride({ key, value })`.
  - Escape every `snapshot` field (`key`, `value`, `goEnvPath`, `overrideValue`, `overrideScope`, `protectedReason`) via `escapeHtml()`.

## Risks / Trade-offs

- **Stale Parent/Terminal Environment After `HKCU` Migration**: Migrating a variable removes it from `HKCU\Environment` and broadcasts `WM_SETTINGCHANGE`, plus scrubs YAWPS's own process via `os.Unsetenv`, so YAWPS sees the new `go/env` value immediately. However, already-open `powershell.exe` / `cmd.exe` terminals inherit env at launch and must be reopened; UI toast and CLI `[OK]` message will call this out explicitly.
- **Older Go Toolchains (`<= Go 1.20`)**: `go env -changed` was added in Go 1.21. Parsing the `GOENV` file directly as a fallback avoids breaking users managing Go 1.20 or 1.19 in YAWPS while giving exact `[changed]` indicators on Go 1.21+.
- **Cross-Platform Testing on Linux**: Since Windows Registry (`HKCU`/`HKLM`) and Windows `go.exe` cannot run on Linux devboxes, unit tests rely on injected `MemoryEnvStore` (`Vars` + `SystemVars`), injected `lookupEnv`, and mock `runGoCmd` stubs, validated alongside `GOOS=windows GOARCH=amd64 go vet ./...`, `go build ./...`, `go test -race ./...`, and `node --test`.
