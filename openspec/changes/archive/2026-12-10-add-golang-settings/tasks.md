# Tasks: `add-golang-settings`

## 1. Platform Environment & Subprocess Helpers (`pkg/platform/`, `pkg/engines/golang/`)

- [x] 1.1 Add read-only `ReadSystemEnvVar(name string) (string, bool, error)` to `EnvStore` in `pkg/platform/env.go`, `WindowsEnvStore` in `pkg/platform/env_windows.go` (`HKLM\SYSTEM\CurrentControlSet\Control\Session Manager\Environment` using `registry.QUERY_VALUE` strictly), `MemoryEnvStore` (`SystemVars` + optional read error), and `EnvManager.GetSystemEnvVar(name string)`.
- [x] 1.2 Add unit tests in `pkg/platform/env_test.go` covering `GetSystemEnvVar` via `MemoryEnvStore` and verifying user (`Vars`), system (`SystemVars`), and missing variable paths.
- [x] 1.3 Add `pkg/engines/golang/cmd_windows.go` (`//go:build windows` setting `SysProcAttr{HideWindow: true}`) and `pkg/engines/golang/cmd_other.go` (`//go:build !windows` stub) for hidden GUI-safe `go.exe` subprocess execution.

## 2. Go Engine Settings Backend & Tests (`pkg/engines/golang/`)

- [x] 2.1 Update `pkg/engines/golang/engine.go` to advertise `"go-settings"` in `Engine.Capabilities()` (`["installed", "download", "go-settings", "env"]`), expose `IsEnabled() bool`, and hold injectable command/env hooks (`runGoCmd`, `lookupEnv`, `unsetEnv`) for deterministic cross-platform tests.
- [x] 2.2 Create `pkg/engines/golang/settings.go` defining `GoEnvEntry`, `GoSettingsSnapshot`, protected-key validation (`GOROOT`, `GOENV`), `GetSettings()` (`go env -json` + `go env -json -changed` with `GOENV` file fallback + 3-scope `user`/`system`/`session` override detection), `SetSettings(updates)`, `UnsetSettings(keys)`, and `MigrateUserEnvOverride(key, value)` (opt-in `HKCU` delete + `WM_SETTINGCHANGE` + `os.Unsetenv` + child env scrubbing + `go env -w`, refusing dual `HKCU`+`HKLM` overrides).
- [x] 2.3 Add comprehensive unit tests in `pkg/engines/golang/settings_test.go` covering inactive/disabled dependency gating, curated ordering + full `go env` entries, Go `<= 1.20` `-changed` fallback, multi-scope override classification (`user`, `system`, `session`, dual `user+system`), protected key rejection (`GOROOT`, `GOENV`), batch `SetSettings` (`env -w` vs `-u`), `UnsetSettings`, and `MigrateUserEnvOverride` (success, rollback on write failure, and `HKLM` block).

## 3. App Wiring, Wails Bindings & Bridge (`main.go`, `app.go`, `src/gui/renderer/`)

- [x] 3.1 Update `main.go` and `app.go` to pass `goEng *golang.Engine` into `NewApp` (and `cli.Run` / `cli.NewRunner`), and expose `GoGetSettings()`, `GoSetSettings(updates)`, `GoUnsetSettings(keys)`, and `GoMigrateUserEnvOverride(payload)` on `App`.
- [x] 3.2 Update `src/gui/renderer/bridge.js` with `goGetSettings`, `goSetSettings`, `goUnsetSettings`, and `goMigrateUserEnvOverride`, and update `src/gui/renderer/wailsjs/go/main/App.js`, `src/gui/renderer/wailsjs/go/main/App.d.ts`, and `src/gui/renderer/wailsjs/go/models.ts` (`golang` namespace DTOs) to match `app.go`.

## 4. Go Config CLI Subcommands & Tests (`pkg/cli/`)

- [x] 4.1 Extend `pkg/cli/cli.go` (`handleGo`, `printHelp`, and `cliCLIConfig`) to add `yawps go config [list [--all] | get <KEY> | set <KEY> <VALUE> | set <KEY=VALUE> | unset <KEY...> | migrate-override <KEY> [-y|--yes|--force]]` with formatted override tags, TTY confirmation for `migrate-override`, protected-key errors, and non-zero exit code `1` on failures.
- [x] 4.2 Expand `pkg/cli/cli_test.go` covering `yawps go config` (curated list vs `--all`), `get`, `set` (`K V` and `K=V`), `unset`, `migrate-override` (TTY decline vs `-y` flag vs `HKLM` refusal), protected `GOROOT`/`GOENV` exit `1`, and disabled Go engine failure.

## 5. Desktop GUI `Go Settings` Sub-Tab & Renderer Tests (`src/gui/renderer/`, `test/`)

- [x] 5.1 Update `src/gui/renderer/index.html` and `src/gui/renderer/styles.css` to add `.sub-tab-btn[data-cap="go-settings"]` and `#tab-go-settings` inside `#view-engine` (`GOENV` header + `Open go/env Folder` + `Save Settings`, `#go-settings-dependency-alert`, 7 curated cards with `CGO_ENABLED` 3-state control and `GOTOOLCHAIN` `local`/`auto` presets, OS override warnings + `Migrate to go/env`, and collapsible searchable `All go env` inspector with `Changed only` filter), keeping `TOOLS -> Composer` untouched and using zero emojis/CDNs.
- [x] 5.2 Refactor `src/gui/renderer/app.js` to set `ENGINE_METADATA.go.defaultCapabilities` to `['installed', 'download', 'go-settings', 'env']`, trigger `loadGoSettings()` on `tab-go-settings` activation, implement `renderGoSettings()`, `saveGoSettings()` (skipping overridden fields), `resetGoSetting(key)`, `handleMigrateGoOverride(key)` via Brutalist `#modal-confirm`, collapsible inspector filtering with `escapeHtml()`, and updated Go CLI cheat sheet rows (`yawps go config`).
- [x] 5.3 Update and expand `test/renderer.test.js` covering Go sub-tab capability gating (`go-settings` visible for Go, hidden for PHP), inactive Go dependency banner, 7 curated cards + `CGO_ENABLED` 3-state & `GOTOOLCHAIN=local` save/reset, `HKCU` vs `HKLM` vs `session` override rendering & `#modal-confirm` `goMigrateUserEnvOverride` flow, collapsible `All go env` search/`Changed only` filtering, and XSS HTML escaping.

## 6. Documentation & End-to-End Verification

- [x] 6.1 Update `README.md` (documenting `Go Settings` sub-tab, `yawps go config` CLI commands, and zero-UAC `HKCU` override migration) and `TODO.md` (recording Tier 2 `add-golang-settings` progress and remaining Tier 3 `add-golang-tools`).
- [x] 6.2 Run Linux/cross-compilation checks from repo root: `GOOS=windows GOARCH=amd64 go vet ./...`, `GOOS=windows GOARCH=amd64 go build ./...`, `go test -race ./...`, `node --check src/gui/renderer/bridge.js src/gui/renderer/app.js test/renderer.test.js`, `node --test test/renderer.test.js`, and `npx -y @fission-ai/openspec validate add-golang-settings --strict`.
- [x] 6.3 Run Windows 10/11 / GitHub workflow build & runtime smoke checks (`build.cmd`, `yawps.exe go config` subcommands, GUI `ENGINES -> Go -> Go Settings` load/save/reset/migrate-override & inspector, Light/Dark modes, zero flashed console windows).
