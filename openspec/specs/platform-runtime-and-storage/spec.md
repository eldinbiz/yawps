# Platform Runtime and Storage Specification

## Purpose

Enforce Windows 10 and Windows 11 execution requirements, route GUI and CLI invocations across both the Go/Wails and Node/Electron runtimes, resolve zero-UAC user storage paths (including legacy `.win-php` compatibility), and unify the frontend `window.api` bridge and Explorer folder helper.

## Requirements

### Requirement: Windows 10+ OS Compatibility Gate

The Go/Wails runtime MUST verify that the host operating system is Windows 10 or Windows 11 (`major >= 10`) via `ntdll.dll!RtlGetVersion` before executing CLI subcommands or launching the desktop UI, classifying `major == 10 && build >= 22000` as Windows 11 and `major == 10 && build < 22000` as Windows 10.

#### Scenario: Supported Windows 10 or Windows 11 Host

- **WHEN** `GetWindowsVersionInfo` inspects a Windows host with kernel `10.0.19045` or `10.0.22631`
- **THEN** it returns `isWindows: true` and `isSupported: true`
- **AND** it sets `osName` to `"Windows 10"` for `build < 22000` and `"Windows 11"` for `build >= 22000`

#### Scenario: Unsupported Windows Version or Non-Windows Host Aborts Startup

- **WHEN** `AssertWindows10OrAbove` detects `isSupported == false` (such as Windows 8.1 `6.3`)
- **THEN** it prints a boxed `UNSUPPORTED OPERATING SYSTEM` banner and error details to `stderr`
- **AND** when running in GUI mode it displays a native `user32.dll!MessageBoxW` error dialog
- **AND** startup exits immediately with code `1`

#### Scenario: Runtime Parity — Go RtlGetVersion vs Node Platform Detection

- **WHEN** `GetWindowsVersionInfo` executes in the Go/Wails single runtime
- **THEN** Node platform detection is retired, `ntdll.dll!RtlGetVersion` probes kernel version cleanly, and any non-zero NTSTATUS return fails closed (`isSupported: false` with a descriptive error message) instead of spoofing a fallback Windows 10 build

#### Scenario: Runtime Parity — Electron Startup Guard on Unsupported OS

- **WHEN** desktop startup executes without the retired Electron runtime
- **THEN** `AssertWindows10OrAbove(true)` in `main.go` handles the OS gate before creating the Wails window, displaying `user32.dll!MessageBoxW` and exiting `1` without importing or initializing any Electron host

### Requirement: Parent Console Attachment for Windows GUI Binary

When the Go/Wails executable is invoked with CLI arguments, the process SHALL attach to its caller's console handles prior to printing CLI output so a Windows GUI-subsystem binary writes to the parent terminal.

#### Scenario: Redirected or Inherited Stdout/Stderr Handles

- **WHEN** `yawps.exe` starts in CLI mode with valid non-`FILE_TYPE_UNKNOWN` standard handles
- **THEN** `attachParentConsole` rebinds `os.Stdout` and `os.Stderr` to the inherited `STD_OUTPUT_HANDLE` and `STD_ERROR_HANDLE`

#### Scenario: Interactive Parent Console Without Redirected Handles

- **WHEN** `yawps.exe` starts in CLI mode with `FILE_TYPE_UNKNOWN` standard output handles
- **THEN** `attachParentConsole` calls `kernel32.dll!AttachConsole(-1)` (`ATTACH_PARENT_PROCESS`) and reopens `CONOUT$` for `os.Stdout` and `os.Stderr`, silently continuing as a no-op if the parent process has no console

### Requirement: Dual-Mode GUI and CLI Entrypoint Routing

The Go/Wails binary MUST launch the Desktop GUI when invoked with zero arguments or `gui`/`ui`, and dispatch all other invocations to the strict multi-engine CLI router with attached parent console handles and non-zero failure exit codes.

#### Scenario: Zero-Argument Invocation Launches Desktop GUI

- **WHEN** a user invokes `yawps.exe` with no CLI arguments on Windows 10+
- **THEN** `main.go` skips parent console attachment and launches the embedded Wails Desktop GUI window (`"YAWPS - YAWPS Ain't a Windows PHP-only Switcher"`)

#### Scenario: Explicit GUI Subcommand Invocation

- **WHEN** a user runs `yawps gui` or `yawps ui`
- **THEN** Go treats `gui`/`ui` as `isGui = true`, executes legacy storage migration safely, and launches the embedded Wails window (`//go:embed all:src/gui/renderer`)

#### Scenario: Subcommand Arguments Route to CLI

- **WHEN** a user passes a subcommand such as `yawps status` or `yawps php install badver`
- **THEN** Go attaches parent console handles (`attachParentConsole`), executes `cli.Run(args)`, and exits `0` on success or `1` on command failure without starting Wails

### Requirement: Zero-UAC Base Directory Resolution and Legacy Fallback

The Go platform layer SHALL resolve the YAWPS root storage directory strictly under user-accessible paths without requiring administrator rights, honoring environment overrides and preserving legacy `.win-php` root compatibility.

#### Scenario: Explicit Environment Override Precedence

- **WHEN** `YAWPS_HOME` is set in the environment
- **THEN** `baseDir` resolves to the cleaned `YAWPS_HOME` path
- **AND** when `YAWPS_HOME` is unset and `WIN_PHP_HOME` is set, `baseDir` resolves to `WIN_PHP_HOME`

#### Scenario: Legacy .win-php Fallback When .yawps Does Not Exist

- **WHEN** neither `YAWPS_HOME` nor `WIN_PHP_HOME` is set, `%USERPROFILE%\.win-php` exists as a directory, and `%USERPROFILE%\.yawps` does not exist
- **THEN** `baseDir` resolves to `%USERPROFILE%\.win-php`

#### Scenario: Default .yawps Directory Selection

- **WHEN** neither `YAWPS_HOME` nor `WIN_PHP_HOME` is set, and either `%USERPROFILE%\.yawps` exists or `%USERPROFILE%\.win-php` does not exist
- **THEN** `baseDir` resolves to `%USERPROFILE%\.yawps`

### Requirement: Managed Directory Tree Scaffolding

Core storage initialization SHALL lazily scaffold the namespaced workstation layout (`<baseDir>`, `engines/<engineId>/{versions,downloads}`, `tools/<toolId>/bin`) on demand while persisting workstation activation state in `<baseDir>/config.json`.

#### Scenario: Lazy Directory Initialization

- **WHEN** `EnsureEngineDirs("php")` or `EnsureToolDirs("composer")` runs
- **THEN** it recursively creates `<baseDir>/engines/php/versions` and `downloads` (or `<baseDir>/tools/composer/bin`) if absent without creating `<baseDir>/engines/php/current` until a version is switched

#### Scenario: Runtime Parity — Unused config.json Helpers

- **WHEN** managing `<baseDir>/config.json` after retiring the Node runtime
- **THEN** `pkg/platform/config.go` actively reads and atomically persists `config.json` (`schemaVersion: 2`, `migratedFromLegacy`, per-engine `enabled` and `lastActiveId`, per-tool `enabled`) instead of leaving unused helpers

### Requirement: Idempotent Legacy Storage Migration

On startup or workspace state initialization, the platform layer MUST detect legacy flat YAWPS storage (`<baseDir>/versions/php-*`, `<baseDir>/current`, `<baseDir>/downloads/*.zip`, `<baseDir>/bin/composer*`), migrate assets idempotently into `<baseDir>/engines/php/` and `<baseDir>/tools/composer/bin/`, recreate junctions, and swap User `PATH` entries.

#### Scenario: Clean Legacy Layout Migrates to Namespaced Tree

- **WHEN** `<baseDir>/versions/php-8.3.10-nts-x64` and `<baseDir>/bin/composer.phar` exist with `<baseDir>/current` pointing to `php-8.3.10-nts-x64` and `HKCU\Environment\Path` referencing `<baseDir>\current` and `<baseDir>\bin`
- **THEN** the migrator creates `engines/php/{versions,downloads}` and `tools/composer/bin`, moves the version folders, `.zip` archives, and Composer binaries into the new layout, recreates `<baseDir>/engines/php/current` to `engines/php/versions/php-8.3.10-nts-x64`, replaces legacy User `PATH` entries with `<baseDir>\engines\php\current` and `<baseDir>\tools\composer\bin`, removes the legacy `<baseDir>/current` junction, and records `migratedFromLegacy: true` in `<baseDir>/config.json`

#### Scenario: Locked Legacy Directory Aborts Safely With Retryable Notice

- **WHEN** a running `php.exe` or editor process locks `<baseDir>/versions/php-8.3.10-nts-x64` during legacy migration
- **THEN** migration halts without deleting data, preserves the remaining layout intact, records `migrationStatus.status = "blocked"` with the locked path and error details, and exposes `RetryLegacyMigration()` so the user can retry after closing the locking process

#### Scenario: Already-Migrated Layout Is a Fast No-Op

- **WHEN** `<baseDir>/config.json` already specifies `schemaVersion >= 2` and no legacy flat `versions/php-*` or `bin/composer.phar` artifacts remain
- **THEN** startup migration skips filesystem/registry mutations and reports `migrationStatus.status = "ok"`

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

### Requirement: Generic Zip and NuGet Portable Archive Extraction

The shared platform archive module SHALL provide streaming HTTP download with primary/archive fallback, mandatory SHA256 verification error propagation, and zip-slip-safe extraction supporting `.zip` and `.nupkg` packages with optional inner root-prefix stripping (such as `"tools/"`).

#### Scenario: Extract Archive With Root Prefix Stripping

- **WHEN** `ExtractZip` extracts a `.zip` or `.nupkg` archive configured with `StripPrefix: "tools/"`
- **THEN** entries under `tools/` (such as `tools/python.exe`) are extracted relative to `destDir` (`<destDir>/python.exe`) while non-matching metadata entries (such as `[Content_Types].xml`, `_rels/`, `package/`) are skipped and path-traversal entries (`../`) outside `destDir` are rejected

#### Scenario: Unreadable Archive During SHA256 Verification Fails Clearly

- **WHEN** computing the SHA256 digest of a downloaded archive fails due to an I/O or permission error
- **THEN** the downloader propagates the read error and aborts before extraction rather than silently ignoring the verification failure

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

### Requirement: Explorer Folder Delegation

The desktop backend SHALL open a specified directory in Windows Explorer via `OpenFolder`, defaulting to `<baseDir>` when no explicit target path is supplied.

#### Scenario: Open Specific Version or Composer Home Directory

- **WHEN** the UI calls `window.api.openFolder(targetPath)` with a non-empty folder path (such as a PHP version folder under `engines/php/versions/` or `composerHome`)
- **THEN** Go launches `explorer.exe <targetPath>` via `cmd.Start()`, returning `true` or propagating any start error

#### Scenario: Open Folder Without Explicit Path

- **WHEN** the UI calls `window.api.openFolder()` with an empty or undefined path (such as clicking `"Open YAWPS Folder"` in the sidebar)
- **THEN** Go defaults `targetPath` to `<baseDir>` (showing `config.json`, `engines/`, and `tools/`) rather than `versions/` and opens Windows Explorer

### Requirement: Hidden Windows Background Subprocess Execution

The platform layer SHALL provide a shared hidden-subprocess helper that non-destructively sets `HideWindow` on Windows background commands without setting `CREATE_NO_WINDOW` or `CREATE_NEW_CONSOLE`, while remaining a no-op on non-Windows hosts.

#### Scenario: Hidden Subprocess Preserves Existing SysProcAttr and Grandchild Console Inheritance

- **WHEN** `ConfigureHiddenCmd(cmd)` configures a background `exec.Cmd` on Windows (both when `cmd.SysProcAttr` is `nil` and when `cmd.SysProcAttr` already carries other fields)
- **THEN** `cmd.SysProcAttr.HideWindow` is `true` while preserving existing `SysProcAttr` fields and leaving `CreationFlags` without `CREATE_NO_WINDOW` or `CREATE_NEW_CONSOLE`
- **AND** child and grandchild console processes inherit the hidden GUI console cleanly without flashing transient console windows or breaking CLI `Ctrl+C` signal propagation

#### Scenario: NTFS Junction Create and Remove Run Without Flashing Console Windows

- **WHEN** `WindowsJunctionOps.Create` executes `cmd.exe /c mklink /J` or `WindowsJunctionOps.Remove` executes `cmd.exe /c rmdir` on Windows
- **THEN** both subprocesses are configured via `ConfigureHiddenCmd` before starting so switching, enabling, disabling, uninstalling, migrating, or cleaning up engines never flashes visible `cmd.exe` windows

#### Scenario: Go Engine Delegates to Shared Platform Hidden Subprocess Helper

- **WHEN** `golang.Engine` executes `go.exe` via `defaultRunGoCmd` or `defaultStreamGoCmd`
- **THEN** it invokes the shared `platform.ConfigureHiddenCmd` helper rather than a duplicate package-local helper

#### Scenario: Non-Windows Builds and Intentional Visible Spawns Remain Unchanged

- **WHEN** `ConfigureHiddenCmd(cmd)` is called on non-Windows platforms, or when `OpenFolder` launches `explorer.exe` or the CLI `current` command runs an interactive passthrough version check
- **THEN** `ConfigureHiddenCmd` acts as a safe no-op on non-Windows hosts while Explorer folder launches and CLI passthrough invocations remain unhidden
