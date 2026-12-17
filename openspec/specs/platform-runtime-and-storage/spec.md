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

The Wails desktop frontend MUST communicate exclusively with Go `App` bindings via `src/gui/renderer/bridge.js` (`window.api`), exposing workspace, generic engine, PHP-specific, Go-settings, Go-tools, Composer, and Node Package Managers RPC methods alongside multi-entity progress/log event subscriptions and external URL delegation.

#### Scenario: Electron Preload Short-Circuit

- **WHEN** `src/gui/renderer/bridge.js` loads inside the Wails WebView2 shell after Electron retirement
- **THEN** `preload.js` is absent and `bridge.js` unconditionally defines `window.api` over the Wails `window.go.main.App` RPC surface

#### Scenario: Wails Binding Injection Delay

- **WHEN** the Wails frontend invokes any `window.api` RPC (`getWorkspaceState`, `retryLegacyMigration`, `openFolder`, `openExternalUrl`, `fullCleanup`, `engineGetState`, `engineFetchReleases`, `engineInstall`, `engineSwitch`, `engineCheckUpdates`, `engineUpdate`, `engineUninstall`, `engineSetEnabled`, `engineFixPath`, `engineRemovePath`, `phpGetExtensions`, `phpSetExtensionStatus`, `phpGetDirectives`, `phpUpdateDirectives`, `goGetSettings`, `goSetSettings`, `goUnsetSettings`, `goMigrateUserEnvOverride`, `goGetTools`, `goCheckToolUpdates`, `goInstallTool`, `goUpdateTools`, `goRebuildTools`, `goRemoveTool`, `goToggleBinPath`, the 9 `composer*` RPCs, and the 15 `Pkgman*` RPCs (`PkgmanGetStatus`, `PkgmanGetSettings`, `PkgmanSetSettings`, `PkgmanUnsetSettings`, `PkgmanGetGlobalPackages`, `PkgmanCheckGlobalPackageUpdates`, `PkgmanInstallGlobalPackage`, `PkgmanUpdateGlobalPackages`, `PkgmanRebuildGlobalPackages`, `PkgmanRemoveGlobalPackages`, `PkgmanToggleGlobalBinPath`, `PkgmanCleanCache`, `PkgmanDismissDrift`, `PkgmanCleanup`, `PkgmanCorepackAction`)) while `window.go.main.App` is still initializing
- **THEN** `bridge.js` polls every `50ms` up to `20` times (`1000ms` max) and invokes `window.go.main.App.<Method>` once available, or throws `"Go backend method App.<method> not found"` if still missing

#### Scenario: Real-Time Event Channel Subscriptions

- **WHEN** the frontend registers callbacks via `onInstallProgress`, `onUpdateProgress`, `onToolProgress`, or `onToolLog` even before `window.runtime.EventsOn` has injected
- **THEN** `bridge.js` attaches via `window.runtime.EventsOn` immediately or polls cleanly until ready, returning an unsubscribe function and delivering `{ engineId / toolId, stage, percent, message, receivedBytes, totalBytes }` or `{ toolId, text }` payloads, including `tool-log` events with `toolId` set to `npm`, `pnpm`, `yarn`, or `corepack`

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

### Requirement: Node Engine Storage Layout and Version Sidecar

The platform path and archive layer SHALL support `engines/node/{versions,downloads}` storage, `engines/node/current` NTFS junction linkage, version directories named `node-v<version>-win-<arch>`, `node.exe` at the version root, and a `.yawps-node.json` sidecar holding `lts`, `npm`, `modules`, `arch`, `date`, and `security`.

#### Scenario: Node Directory Scaffolding Is Lazy and Namespaced

- **WHEN** `EnsureEngineDirs("node")` runs
- **THEN** it creates `<baseDir>/engines/node/versions` and `<baseDir>/engines/node/downloads` without creating `<baseDir>/engines/node/current` until a Node version is switched

#### Scenario: Version Sidecar Is Written and Read

- **WHEN** a Node version installs or is discovered on disk
- **THEN** `.yawps-node.json` in the version directory exposes `lts`, `npm`, `modules`, `arch`, `date`, and `security`, and missing or malformed sidecars degrade to catalog-derived or empty metadata without failing version discovery

#### Scenario: Dynamic Archive Prefix Extraction Targets the Version Root

- **WHEN** `platform.ExtractZip` extracts `node-v24.11.1-win-x64.zip` with `StripPrefix: "node-v24.11.1-win-x64/"`
- **THEN** `node.exe`, `npm.cmd`, and `node_modules/npm/bin/npm-cli.js` land directly under `<baseDir>/engines/node/versions/node-v24.11.1-win-x64/`, path traversal entries are rejected, and no other prefix is used

#### Scenario: Dangling Node Junction Is Treated as No Active Version

- **WHEN** `<baseDir>/engines/node/current` exists but its target is missing or lacks `node.exe`
- **THEN** `GetCurrent()` returns no active version and a subsequent switch safely replaces the junction instead of failing permanently

### Requirement: Node Package Manager State, Corepack Shims and External Paths

The platform layer SHALL store pkgman state at `<baseDir>/tools/pkgman/state.json` with `managers` and `corepack` sections, including per-manager `currentGlobalBinDir`/`ownedPathEntries` and Corepack `shimsOwned`/`provisioned` state, create `<baseDir>/tools/pkgman/shims` for Corepack, and treat npm prefix/userconfig/cache, pnpm `PNPM_HOME`/store/config, Yarn global/cache/config, and `COREPACK_HOME` as externally owned paths that YAWPS reads or edits only as directed.

#### Scenario: pkgman State Uses Managers, Ownership and Corepack Sections

- **WHEN** pkgman records manager ABI drift, global-bin ownership, dismissal, Corepack shim ownership, or provisioned versions
- **THEN** the values are read from and atomically written to `<baseDir>/tools/pkgman/state.json` under a `managers` map keyed by `npm`, `pnpm`, and `yarn` with `currentGlobalBinDir`/`ownedPathEntries`, plus a `corepack` section with `shimsOwned` and `provisioned`, not `<baseDir>/config.json`

#### Scenario: Path Ownership Is Exact and Current

- **WHEN** `PkgmanGetStatus` evaluates a manager's current `GlobalBinDir`
- **THEN** it reports `globalBinPathState` of `absent`, `yawps-owned`, or `pre-existing` using exact normalized equality against the current User `PATH` entry (case-insensitive, separator/trailing-slash normalized, environment-variable expanded), and `yawps-owned` only when the exact current directory is listed in `ownedPathEntries`; historical or unrelated entries are never associated

#### Scenario: Corepack Shims Directory Is Namespaced Under the Tool

- **WHEN** Corepack shims are enabled
- **THEN** `corepack enable --install-directory <baseDir>\tools\pkgman\shims` creates shims there, and that directory is the only new PATH entry Corepack adds (manager PATH toggles are separate)

#### Scenario: npm Paths Remain External and Prefix-Derived

- **WHEN** the npm adapter resolves its environment
- **THEN** prefix `NPM_CONFIG_PREFIX`/user `.npmrc`/`%APPDATA%\npm`, user config `%USERPROFILE%\.npmrc`, and cache `%LOCALAPPDATA%\npm-cache` are reported as external paths, and YAWPS does not force a prefix or relocate packages

#### Scenario: pnpm Paths Are Reported Without Relocation

- **WHEN** the pnpm adapter resolves its environment
- **THEN** `PNPM_HOME` (home directory, default `%LOCALAPPDATA%\pnpm`), `pnpm bin -g` (the PATH entry, normally `%LOCALAPPDATA%\pnpm\bin`), `pnpm store path`, `pnpm config list --json` global config with default fallback, and shared user `.npmrc` are reported without YAWPS moving or deleting them
- **AND** `PNPM_HOME` itself is never added to `PATH`

#### Scenario: Yarn Classic and Modern Paths Are Distinct

- **WHEN** Yarn is detected
- **THEN** Classic reports `yarn global dir`, `yarn global bin`, `.yarnrc`, and cache, while Modern reports read-only `.yarnrc.yml` (raw lines/top-level keys), Corepack-managed version/shims, and project-local cache guidance without adding a global package bin

#### Scenario: pkgman State Is Corruption-Tolerant

- **WHEN** the existing `state.json` is malformed or a write is interrupted
- **THEN** the atomic `.tmp` plus rename write avoids truncation, and malformed state is treated as empty without blocking status or manager operations

### Requirement: Cleanup Result Warnings and Tool Warning Collection

`runtime.CleanupResult` SHALL expose `Warnings []string` serialized as `warnings` (non-nil, `[]` when empty) while keeping existing flags, and `Registry.FullCleanup` SHALL append warnings from tools/engines implementing `CleanupWarner { CleanupWarnings() []string }`; generated `models.ts` SHALL include the field.

#### Scenario: FullCleanup Collects Preserved-PATH Warnings

- **WHEN** `Registry.FullCleanup(false)` preserves a pre-existing manager PATH entry
- **THEN** it appends a warning such as `"preserved pre-existing PATH entry: <dir>"` to `CleanupResult.Warnings` through `CleanupWarner` while leaving existing flags unchanged

#### Scenario: Warnings Are Non-Nil When Empty

- **WHEN** `FullCleanup` completes with no warnings
- **THEN** `CleanupResult.Warnings` is `[]`, not null, in Go and generated `models.ts`

#### Scenario: FullCleanup True Collects Warnings Before Purge

- **WHEN** `Registry.FullCleanup(true)` runs
- **THEN** warnings are collected from tools/engines before `<baseDir>` and its state are purged, and YAWPS-owned PATH entries/shims are decoupled first

#### Scenario: CLI and GUI Surface Cleanup Warnings

- **WHEN** `FullCleanup` returns warnings via the CLI or GUI cleanup flow
- **THEN** the CLI prints each warning and the GUI displays them after cleanup, while existing flags remain unchanged

### Requirement: Meta DTO Propagation, Config Defaults and Bridge Exposure

`runtime.ReleaseInfo` and `runtime.VersionInfo` SHALL expose `Meta map[string]string` serialized as `meta` (omitted when empty), `platform.DefaultConfig`/`normalize` SHALL add `node` and `pkgman` entries, and the Wails bridge SHALL pass `Meta` through generic engine RPCs and the 15 `Pkgman*` RPCs without loss.

#### Scenario: Node Populates Meta and Existing Engines Leave It Empty

- **WHEN** `EngineFetchReleases("node")` or `EngineGetState("node")` returns Node releases and installed versions
- **THEN** each Node `ReleaseInfo`/`VersionInfo` includes `meta` with `lts`, `npm`, `modules`, `date`, and `security`, while PHP and Go responses omit `meta` and remain backward compatible

#### Scenario: EngineInstall Preserves Meta From the UI Payload

- **WHEN** `EngineInstall("node", { release: { ..., meta: {...} } })` runs
- **THEN** `app.go` copies the `meta` map into `runtime.ReleaseInfo` before delegating to the engine, so install progress, results, and refreshed state retain LTS/npm/ABI metadata

#### Scenario: Default Config and Normalize Include Node and pkgman

- **WHEN** a fresh `config.json` is created or an older config is loaded
- **THEN** `DefaultConfig`/`normalize` add `engines.node` and `tools.pkgman` with `enabled: true` while preserving existing PHP, Go, and Composer entries and removing no prior state

#### Scenario: Bridge and Generated Bindings Expose Node and pkgman Surfaces

- **WHEN** the Wails bindings are regenerated
- **THEN** `bridge.js` exposes the 15 `Pkgman*` RPC methods, `App.js`/`App.d.ts`/`models.ts` include the Node `Meta` field plus manager DTOs including `CorepackManagedManager`, `PackageManagerSkip`, and `GlobalBinPathState`, existing generic `engine*` methods continue to serve Node, and no npm-only RPC/DTO surface is generated

### Requirement: Shared Hidden Node and Package Manager Streaming Subprocess Helpers

The platform layer SHALL provide shared hidden and streaming command helpers used by Node, npm, pnpm, Yarn, and Corepack that set `HideWindow`, use a neutral working directory and merged environment, stream stdout/stderr under synchronization before `Wait()`, and act as no-ops or compatible paths on non-Windows hosts.

#### Scenario: Node and Manager Commands Use the Shared Helper

- **WHEN** Node runs version probes, npm/pnpm/Yarn run status or package commands, or Corepack bootstraps/installs/enables shims on Windows
- **THEN** the constructed `*exec.Cmd` is routed through `platform.ConfigureHiddenCmd` with `HideWindow == true` and without `CREATE_NO_WINDOW` or `CREATE_NEW_CONSOLE`

#### Scenario: Neutral Working Directory and Merged Environment Prevent Project Leakage

- **WHEN** a manager executes from a YAWPS directory or a user project directory
- **THEN** `cmd.Dir` is a neutral temporary directory, the environment is the merged process environment plus explicit overrides, and project-local `.npmrc`, `pnpm-workspace.yaml`, or `node_modules` cannot silently alter YAWPS behavior

#### Scenario: Streaming Helpers Drain Output Before Wait

- **WHEN** a manager emits interleaved stdout and stderr lines
- **THEN** both pipes are drained by synchronized scanners before `cmd.Wait()` returns, log callbacks receive complete lines with the manager `toolId`, and the captured output matches the streamed output

#### Scenario: Existing Go and Composer Subprocess Behavior Remains Unchanged

- **WHEN** the shared helpers are introduced
- **THEN** Go and Composer continue using their existing call sites and hidden-subprocess behavior, and the Node/manager migration does not alter their output, timeouts, or exit-code handling

### Requirement: Dart and Flutter Storage Layout, Sidecars and Config Defaults

The platform storage layer SHALL scaffold `engines/dart/{versions,downloads}` and `engines/flutter/{versions,downloads}` lazily, read/write `.yawps-dart.json` and `.yawps-flutter.json` sidecars, initialize `dart` and `flutter` (`enabled: true`) in `DefaultConfig`/`normalize`, and reuse existing `Engine*` Wails RPCs and `Meta` DTOs without adding new RPC signatures.

#### Scenario: Directory Scaffolding and Prefix-Stripped Extraction

- **WHEN** `EnsureEngineDirs("dart")` or `EnsureEngineDirs("flutter")` runs and archives extract with `StripPrefix: "dart-sdk/"` or `"flutter/"`
- **THEN** `engines/<id>/{versions,downloads}` are created lazily without creating `current` until switched, `bin/dart.exe` or `bin/flutter.bat` lands directly under the version folder, and zip-slip traversal entries are rejected

#### Scenario: Config Normalization Preserves Existing Settings and Adds Dart and Flutter

- **WHEN** an older `config.json` (with `php`, `go`, `node`) or a fresh config is loaded
- **THEN** `DefaultConfig`/`normalize` initializes `engines.dart` and `engines.flutter` with `enabled: true` while preserving existing engine/tool state and `Meta` payloads round-trip through existing generic `Engine*` bindings

### Requirement: Windows Batch Launcher Execution for Engine Subcommands

The platform/CLI execution layer SHALL invoke Windows `.bat` / `.cmd` engine launchers (such as `flutter.bat`) via `cmd.exe /c` on Windows, applying `ConfigureHiddenCmd` for background probes and preserving inherited terminal streams for interactive `current` version checks.

#### Scenario: Flutter Batch Launcher Executes Cleanly in CLI Current

- **WHEN** `yawps flutter current` invokes `<baseDir>\engines\flutter\current\bin\flutter.bat --version` on Windows
- **THEN** the runner wraps `.bat`/`.cmd` executables with `cmd.exe /c` (avoiding `ERROR_BAD_EXE_FORMAT` from `CreateProcess`) and streams output to `Stdout`/`Stderr` cleanly
