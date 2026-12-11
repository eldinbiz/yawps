# Spec Delta

## MODIFIED Requirements

### Requirement: Zero-UAC Named Environment Variables and Safe PATH Registry Mutations

The platform environment module SHALL inspect and mutate `HKCU\Environment` (`Path` plus named user environment variables such as `GOROOT` or `JAVA_HOME`), perform read-only `HKLM` System environment queries under `registry.QUERY_VALUE` without administrator elevation, preserve `REG_EXPAND_SZ` for `Path`, and abort safely on registry read errors.

#### Scenario: Existing REG_EXPAND_SZ Path Value Type Is Preserved

- **WHEN** `HKCU\Environment\Path` is stored as `REG_EXPAND_SZ` (for example containing `%USERPROFILE%\bin`) and YAWPS prepends or removes an engine directory
- **THEN** `AddDirectoryToUserPath` / `RemoveDirectoryFromUserPath` reads the existing value type via `GetStringValue`, fails without overwriting `Path` if a non-`ErrNotExist` read error occurs, writes back with `SetExpandStringValue` when the original type was `REG_EXPAND_SZ` (or `SetStringValue` otherwise), and broadcasts `WM_SETTINGCHANGE` (`"Environment"`) via `user32.dll!SendMessageTimeoutW`

#### Scenario: Set and Remove Named User Environment Variables

- **WHEN** an engine or cleanup routine invokes `SetUserEnvVar("JAVA_HOME", targetDir)` or `DeleteUserEnvVar("JAVA_HOME")`
- **THEN** the value is written to or deleted from `HKCU\Environment` under standard-user permissions and `WM_SETTINGCHANGE` is broadcast immediately

#### Scenario: Read-Only System Environment Variable Inspection Runs Without Elevation

- **WHEN** YAWPS calls `GetSystemEnvVar("GOPROXY")` via `EnvStore.ReadSystemEnvVar` on Windows 10+
- **THEN** it opens `HKLM\SYSTEM\CurrentControlSet\Control\Session Manager\Environment` strictly with `registry.QUERY_VALUE` under a standard user account, returning `(value, exists, err)` without attempting any `HKLM` registry write

### Requirement: Unified Frontend window.api IPC and Event Bridge

The Wails desktop frontend MUST communicate exclusively with Go `App` bindings via `src/gui/renderer/bridge.js` (`window.api`), exposing workspace, generic engine, PHP-specific, Go-settings, and Composer RPC methods alongside multi-entity progress/log event subscriptions and external URL delegation.

#### Scenario: Electron Preload Short-Circuit

- **WHEN** `src/gui/renderer/bridge.js` loads inside the Wails WebView2 shell after Electron retirement
- **THEN** `preload.js` is absent and `bridge.js` unconditionally defines `window.api` over the Wails `window.go.main.App` RPC surface

#### Scenario: Wails Binding Injection Delay

- **WHEN** the Wails frontend invokes any `window.api` RPC (`getWorkspaceState`, `retryLegacyMigration`, `openFolder`, `openExternalUrl`, `fullCleanup`, `engineGetState`, `engineFetchReleases`, `engineInstall`, `engineSwitch`, `engineCheckUpdates`, `engineUpdate`, `engineUninstall`, `engineSetEnabled`, `engineFixPath`, `engineRemovePath`, `phpGetExtensions`, `phpSetExtensionStatus`, `phpGetDirectives`, `phpUpdateDirectives`, `goGetSettings`, `goSetSettings`, `goUnsetSettings`, `goMigrateUserEnvOverride`, and the 9 `composer*` RPCs) while `window.go.main.App` is still initializing
- **THEN** `bridge.js` polls every `50ms` up to `20` times (`1000ms` max) and invokes `window.go.main.App.<Method>` once available, or throws `"Go backend method App.<method> not found"` if still missing

#### Scenario: Real-Time Event Channel Subscriptions

- **WHEN** the frontend registers callbacks via `onInstallProgress`, `onUpdateProgress`, `onToolProgress`, or `onToolLog` even before `window.runtime.EventsOn` has injected
- **THEN** `bridge.js` attaches via `window.runtime.EventsOn` immediately or polls cleanly until ready, returning an unsubscribe function and delivering `{ engineId / toolId, stage, percent, message, receivedBytes, totalBytes }` or `{ toolId, text }` payloads

#### Scenario: Validated External Browser Opening in Wails

- **WHEN** the UI invokes `window.api.openExternalUrl("https://packagist.org/packages/laravel/installer")`
- **THEN** Go validates that the scheme is `http` or `https` (rejecting `file:`, `javascript:`, or shell schemes) and calls Wails `runtime.BrowserOpenURL(a.ctx, rawURL)`
