# Spec Delta

## MODIFIED Requirements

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

## ADDED Requirements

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
