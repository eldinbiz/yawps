# Proposal: Add Go Settings & Environment Management (`add-golang-settings`)

## Why

Change 1 (`add-golang-engine`) brought Go toolchain installation, NTFS junction version switching, and `current\bin` / `GOROOT` wiring to YAWPS, intentionally deferring toolchain configuration (Change 2 of the 3-part Go roadmap tracked in `TODO.md`). While `ENGINES -> PHP` already provides a dedicated `PHP Settings` tab for tuning `php.ini`, Go developers currently have no GUI or YAWPS CLI interface to inspect or persist shared Go configuration via `go env -w` / `go env -u` (such as `GOPATH`, `GOBIN`, `GOMODCACHE`, `GOPROXY`, `GOPRIVATE`, `CGO_ENABLED`, and `GOTOOLCHAIN=local`), nor any visibility or safe zero-UAC remediation when Windows `HKCU` or `HKLM` environment variables silently override `go env -w`.

## What Changes

Implement **Tier 2 (`add-golang-settings`)** strictly across the Go/Wails backend (`main.go`, `app.go`, `pkg/platform/`, `pkg/engines/golang/`, `pkg/cli/`), the shared Wails frontend & bindings (`src/gui/renderer/{index.html,styles.css,app.js,bridge.js,wailsjs/}`), automated tests, and documentation (`README.md`, `TODO.md`). *(The legacy Node/Electron runtime was retired in `0.2.0` and is no longer present.)*

1. **Read-Only System Env Inspection (`pkg/platform/`)**:
   - Add read-only `ReadSystemEnvVar` (`HKLM\SYSTEM\CurrentControlSet\Control\Session Manager\Environment` via `registry.QUERY_VALUE`) and `GetSystemEnvVar` on `EnvStore` / `EnvManager` / `MemoryEnvStore` without requiring Administrator privileges or mutating `HKLM`.
2. **Go Engine Settings Service & Capability Exposure (`pkg/engines/golang/`)**:
   - Add `"go-settings"` to `golang.Engine.Capabilities()` (`["installed", "download", "go-settings", "env"]`).
   - Add `settings.go` + platform-specific subprocess hiding (`cmd_windows.go` with `SysProcAttr{HideWindow: true}`, `cmd_other.go` stub) exposing `GetSettings`, `SetSettings`, `UnsetSettings`, and `MigrateUserEnvOverride`.
   - Execute the YAWPS-active `<current>/bin/go.exe` (`GOROOT=<current>`) cleanly for `go env -json`, `go env -json -changed` (with fallback `GOENV` file parsing for Go `<= 1.20`), `go env -w`, and `go env -u`.
   - Classify each variable's Windows OS override scope (`user`, `system`, `session`, or empty), protect `GOROOT` (managed by Tier 1 `Environment & PATH`) and `GOENV` from edits, warn non-destructively on overrides by default, and provide opt-in zero-UAC migration from `HKCU\Environment\<KEY>` into `go/env` (`DeleteUserEnvVar` + `WM_SETTINGCHANGE` + `os.Unsetenv` / child-env scrubbing + `go env -w`, refusing when an `HKLM` System override is also present).
3. **Wails RPC Bindings & Frontend Bridge (`main.go`, `app.go`, `bridge.js`, `wailsjs/`)**:
   - Wire `goEng` into `NewApp` and `cli.Run`.
   - Expose 4 RPCs: `GoGetSettings`, `GoSetSettings`, `GoUnsetSettings`, and `GoMigrateUserEnvOverride` on `App`, `window.api`, and regenerated/updated `wailsjs/` TypeScript/JS declarations (`models.ts`, `App.js`, `App.d.ts`).
4. **Go Config CLI (`pkg/cli/cli.go`)**:
   - Add `yawps go config [list [--all] | get <KEY> | set <KEY> <VAL> | unset <KEY...> | migrate-override <KEY> [-y|--yes]]` supporting any valid `go env` key (blocking `GOROOT`/`GOENV`), surfacing OS override warnings, and exiting `1` on errors.
5. **Capability-Driven `Go Settings` GUI Sub-Tab (`src/gui/renderer/`)**:
   - Render `tab-go-settings` (`data-cap="go-settings"`) inside `#view-engine` when `ENGINES -> Go` is active (preserving Model A sidebar IA with `TOOLS -> Composer` untouched).
   - Provide **Option A** UI: `GOENV` file path + `Open Folder` + `Save Settings`, Brutalist inactive/disabled Go gate notice, **7 curated cards** (`GOPATH`, `GOBIN`, `GOMODCACHE`, `GOPROXY`, `GOPRIVATE`, `CGO_ENABLED` 3-state control, `GOTOOLCHAIN` with `local` preset), per-field `Reset`, OS override badges + confirmation-gated `Migrate to go/env` for `HKCU`, and a collapsible searchable **Read-Only "All `go env`" Inspector** with `"Changed only"` toggle.
6. **Non-Goals**:
   - Tier 3 (`add-golang-tools` / `go-tools` global binary manager via `debug/buildinfo`) remains out of scope for this change.
   - `HKLM` System Registry writes are intentionally out of scope to preserve strict zero-UAC invariants.

## Capabilities

### New Capabilities
- `golang-settings-and-env`: Go toolchain `go env` inspection, `go env -w`/`-u` persistence, Windows `HKCU`/`HKLM`/Session override detection, protected-key enforcement (`GOROOT`/`GOENV`), and opt-in zero-UAC `HKCU\Environment` override migration (justified as the Go counterpart to `php-ini-and-extension-management` in the multi-engine capability catalog alongside Tier 1 `golang-engine-lifecycle`).

### Modified Capabilities
- `platform-runtime-and-storage`: Add standard-user read-only `HKLM` System env var inspection on `EnvStore`/`EnvManager` and document the 4 new `go*Settings` / `goMigrateUserEnvOverride` methods on the `App` / `window.api` contract.
- `cli-interface`: Expand `Go Engine CLI Subcommands` with `yawps go config` (`list [--all]`, `get`, `set`, `unset`, `migrate-override`), override warnings, and exit-code behavior.
- `desktop-gui-workspace`: Add `"go-settings"` capability visibility for Go sub-tabs, update the Go CLI Cheat Sheet scenario, and specify the Option A `Go Settings` sub-tab (7 curated cards, override badges/migration modal, and collapsible read-only `All go env` inspector).

## Impact

- **Go Backend & CLI**: `main.go`, `app.go`, `pkg/platform/{env.go,env_windows.go,env_test.go}`, `pkg/engines/golang/{engine.go,settings.go,cmd_windows.go,cmd_other.go,settings_test.go}`, `pkg/cli/{cli.go,cli_test.go}`.
- **Desktop UI & Bindings**: `src/gui/renderer/{index.html,styles.css,app.js,bridge.js}`, `src/gui/renderer/wailsjs/go/main/{App.js,App.d.ts}`, `src/gui/renderer/wailsjs/go/models.ts`, `test/renderer.test.js`.
- **Docs**: `README.md`, `TODO.md`.
- **Windows APIs & Zero-UAC Invariants**: Uses standard-user `HKCU\Environment` reads/deletes + `user32.dll!SendMessageTimeoutW` (`WM_SETTINGCHANGE`), read-only `HKLM\...\Environment` (`registry.QUERY_VALUE`) checks without elevation, and hidden console window creation (`CREATE_NO_WINDOW` / `SysProcAttr{HideWindow: true}`) when invoking `<current>/bin/go.exe` from the GUI. Does not touch NTFS junctions or `HKLM` writes.
