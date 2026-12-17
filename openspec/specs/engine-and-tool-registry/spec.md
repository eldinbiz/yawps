# Engine and Tool Registry Specification

## Purpose

Provide the extensible multi-engine and companion-tool registry, workstation Enable/Disable activation semantics persisted in `config.json`, tool-to-engine dependency resolution, and aggregate workspace health reporting across YAWPS.

## Requirements

### Requirement: Engine Lifecycle Interface and Registry

The workstation registry MUST manage programming engines (`PHP` and `Go`, extensible to `Java`, `Python`, `Node`) through a uniform `Engine` lifecycle contract exposing metadata, capabilities, installed versions, active version, `PATH`/environment status, and install/switch/update/uninstall actions without PHP-specific defaults in generic RPC dispatch.

#### Scenario: Workspace Enumerates Registered Engines Without Hardcoding PHP

- **WHEN** `GetWorkspaceState()` or `yawps status` queries the registry
- **THEN** it returns an ordered list of registered `EngineSummary` entries (`php`, `go`, and any future engines) containing `id`, `displayName`, `category`, `enabled`, `capabilities`, `current`, `installedCount`, `pathStatus`, and `envVars`
- **AND** registering an additional engine implementation surfaces it in both workspace state and CLI dispatch without changing core registry logic

#### Scenario: Generic EngineInstall Delegates Type Defaults to Target Engine

- **WHEN** a caller invokes `App.EngineInstall(engineId, options)` with an empty `options.type`
- **THEN** `App.EngineInstall` preserves empty `InstallOptions.Type` rather than forcing `"nts"`, allowing `php` to default to `"nts"` and `go` to default to `"stable"`

#### Scenario: Unknown Engine Identifier Fails Safely

- **WHEN** a caller invokes an engine operation with an unregistered `engineId` (such as `"ruby"`)
- **THEN** the registry returns an explicit `"unknown engine 'ruby'"` error without mutating filesystem or Windows Registry state

### Requirement: Companion Tool Lifecycle Interface and Dependency Binding

The registry SHALL manage companion developer tools (`Composer` in Milestone 1, extensible to `Git`, `Maven`, `Gradle`, `uv`) via a `Tool` lifecycle contract declaring metadata, optional parent engine dependencies, status inspection, installation, updates, and uninstallation.

#### Scenario: Companion Tool Reports Dependency on Parent Engine

- **WHEN** `Composer` is queried while no PHP version is installed or PHP is disabled
- **THEN** its `ToolSummary` reports `dependsOnEngine: "php"` and `dependencySatisfied: false` alongside an actionable reason
- **AND** install/update operations requiring PHP refuse cleanly before downloading or modifying `<baseDir>/tools/composer/`

#### Scenario: Companion Tool Succeeds When Parent Engine Is Active and Enabled

- **WHEN** PHP has an active version (`engines/php/current` resolved) and `engines.php.enabled` is `true`
- **THEN** `ToolSummary.dependencySatisfied` is `true` and tool lifecycle operations run against that active engine path

### Requirement: Workstation Enable and Disable Activation Semantics

Enabling or disabling an engine or tool SHALL toggle its workstation activation (`HKCU\Environment\Path`, named user environment variables, and active `current` NTFS junction) while preserving all installed version directories and archives on disk, persisting state in `<baseDir>/config.json`, and reporting accurate `CleanupResult` flags.

#### Scenario: Disabling an Active Engine Preserves Installed Versions

- **WHEN** the user disables an enabled engine with installed versions (such as `EngineSetEnabled("php", false)`, `EngineSetEnabled("go", false)`, or `yawps go disable`)
- **THEN** the engine's `PathEntry()` (`engines/php/current` or `engines/go/current/bin`) is removed from `HKCU\Environment\Path`, any YAWPS-managed `HKCU\Environment` variables (such as `GOROOT` when pointing to `engines/go/current`) are removed, `WM_SETTINGCHANGE` is broadcast, and `<baseDir>/engines/<id>/current` is unlinked (while storing `lastActiveId` in `config.json`)
- **AND** all directories under `<baseDir>/engines/<id>/versions/` and `downloads/` remain intact on disk

#### Scenario: Re-Enabling an Engine Restores Previous Active Version and PATH

- **WHEN** the user re-enables a previously disabled engine (`EngineSetEnabled("php", true)` or `EngineSetEnabled("go", true)`)
- **THEN** `<baseDir>/config.json` records `enabled: true`, `<baseDir>/engines/<id>/current` is recreated to `lastActiveId` (or the newest installed version if `lastActiveId` is missing), and `PathEntry()` / managed environment variables (such as `GOROOT`) are restored with `WM_SETTINGCHANGE`

#### Scenario: Switching or Installing Auto-Enables a Disabled Engine

- **WHEN** the user installs or switches a version for an engine whose `enabled` state is `false`
- **THEN** the engine automatically transitions to `enabled: true` in `config.json`, links `current`, and ensures User `PATH` and managed environment variables are configured

#### Scenario: FullCleanup Reports Accurate Engine EnvVar Removal Status

- **WHEN** `Registry.FullCleanup` decouples all registered engines and tools
- **THEN** `CleanupResult.EnvVarsRemoved` reflects failures from engine env-var cleanup (`e.RemovePath()`) as well as tool env-var cleanup rather than masking engine env-var errors as `true`

### Requirement: Aggregate Workspace Health Summary

The registry SHALL compute a global `WorkspaceHealth` summary across all registered engines and tools for the global desktop status bar and `yawps status`.

#### Scenario: Workspace Health Aggregates Engine and Tool States

- **WHEN** `GetWorkspaceState()` computes `WorkspaceHealth`
- **THEN** it reports `totalEngines`, `enabledEngines`, `activeEngines`, `totalTools`, `installedTools`, `pathWarnings` (enabled engines missing from User `PATH` or shadowed by external binaries), and `migrationBlocked` (`true` if legacy migration failed due to locked files)

### Requirement: Node Engine Registration and Lifecycle Capabilities

The workstation registry SHALL register the Node.js engine with `id: "node"`, `displayName: "Node.js"`, `category: "language"`, capabilities `["installed", "download", "env"]`, `CurrentLink()` `<baseDir>/engines/node/current`, and `PathEntry()` `<baseDir>/engines/node/current`, persisting its enabled state in `config.json` without adding Node settings or Node tools sub-tabs.

#### Scenario: Workspace Enumerates Node as a Registered Engine

- **WHEN** `GetWorkspaceState()` or `yawps status` queries the registry after Node is registered
- **THEN** the engine list includes `node` with its display name, enabled state, active version, installed count, root PATH status, and the `["installed", "download", "env"]` capability list in a stable order after `php` and `go`

#### Scenario: Node Advertises Lifecycle-Only Capabilities

- **WHEN** the GUI resolves sub-tabs for `ENGINES -> Node`
- **THEN** only `Installed`, `Download`, and `Environment & PATH` are capability-enabled, while `Extensions`, `PHP Settings`, `Go Settings`, and `Go Tools` are hidden

#### Scenario: Node Enable and Disable Follow Registry Activation Semantics

- **WHEN** `EngineSetEnabled("node", false)` or `yawps node disable` runs versus re-enabling Node
- **THEN** disabling removes the root `engines/node/current` PATH entry, unlinks the junction, broadcasts `WM_SETTINGCHANGE`, and preserves all version directories, while re-enabling restores `lastActiveId` or the newest installed version

#### Scenario: Unknown Engine Identifier Still Fails Safely

- **WHEN** a caller invokes an engine operation with an unregistered `engineId` such as `"ruby"`
- **THEN** the registry still returns `"unknown engine 'ruby'"` without mutating filesystem or Windows Registry state

### Requirement: Node Package Managers Companion Tool Dependency Gate and Workspace Summary

The registry SHALL register a single companion tool `pkgman` (`displayName: "Node Package Managers"`, `DependsOnEngine() == "node"`) and expose `ToolSummary` fields (`installed`, `version`, `enabled`, `dependsOnEngine`, `dependencySatisfied`, `dependencyMessage`) so workspace health counts it alongside Composer.

#### Scenario: pkgman Reports a Missing Node Dependency

- **WHEN** Node is disabled or has no active version and the workspace summarizes tools
- **THEN** the `pkgman` `ToolSummary` reports `dependsOnEngine: "node"`, `dependencySatisfied: false`, and an actionable dependency message while remaining visible under `TOOLS`

#### Scenario: pkgman Is Available When Active Node Provides npm

- **WHEN** `engines/node/current` resolves to a valid Node version with bundled npm
- **THEN** the `pkgman` summary reports `installed: true`, `dependencySatisfied: true`, its enabled state, and a version summary derived from the default npm manager while pnpm/Yarn availability remains per-manager status

#### Scenario: Workspace Health Counts pkgman Once

- **WHEN** `GetWorkspaceState()` computes `WorkspaceHealth`
- **THEN** `totalTools` includes `composer` and `pkgman` exactly once, and `installedTools` counts `pkgman` as installed when npm is available rather than counting each manager separately

#### Scenario: Unknown Tool Identifier Still Fails Safely

- **WHEN** a caller requests a tool operation for an unregistered tool such as `"bun"`
- **THEN** the registry returns an explicit unknown-tool error without spawning a manager or mutating PATH, settings, or package state

### Requirement: Workspace Health and Full Cleanup Include Node and pkgman

The registry SHALL include Node and `pkgman` in health counters and `FullCleanup`, removing Node's PATH/junction and only YAWPS-owned manager PATH entries/shims (current plus stale owned entries). Pre-existing entries and manager data are preserved; `PkgmanGetStatus` exposes `globalBinPathState`, `PkgmanCleanup` exposes flat `preservedPathEntries`, and `FullCleanup` appends `CleanupWarner` warnings.

#### Scenario: Node PATH Warnings Are Aggregated

- **WHEN** Node is enabled and has installed versions but its root `engines/node/current` entry is missing from User `PATH` or `node.exe` is shadowed by an external installation
- **THEN** `WorkspaceHealth.pathWarnings` counts the Node warning using the same rule as PHP and Go

#### Scenario: FullCleanup Decouples Node and pkgman Without Touching Pre-Existing Entries

- **WHEN** `Registry.FullCleanup(false)` runs
- **THEN** Node's root PATH entry and `engines/node/current` junction are removed, pkgman removes only YAWPS-owned npm/pnpm/Yarn global-bin PATH entries (current plus stale `ownedPathEntries`) and YAWPS-owned Corepack shims through `Tool.Cleanup()`, pre-existing manager PATH entries are preserved with warnings, `PkgmanGetStatus` exposes `globalBinPathState`, `PkgmanCleanup` exposes flat `preservedPathEntries`, and `PathRemoved`, `JunctionRemoved`, and `EnvVarsRemoved` reflect actual success rather than being hardcoded

#### Scenario: Pre-Existing Manager PATH Entries Are Preserved With Warnings

- **WHEN** `%APPDATA%\npm` or another manager global-bin directory was already in User `PATH` before YAWPS added anything
- **THEN** `FullCleanup(false)` leaves it in place, appends a `Warnings` entry such as `"preserved pre-existing PATH entry: <dir>"` via `CleanupWarner`, and does not claim it as removed

#### Scenario: FullCleanup True Decouples Owned PATH Entries Before Deleting BaseDir

- **WHEN** `Registry.FullCleanup(true)` runs
- **THEN** YAWPS-owned manager PATH entries and YAWPS-owned Corepack shims are removed before `<baseDir>` and its state are deleted, pre-existing PATH entries remain untouched, the keep-shims flag does not apply to `FullCleanup`, and warning data is collected before purge

#### Scenario: Purge Does Not Reach Outside the YAWPS Base Directory

- **WHEN** `Registry.FullCleanup(true)` runs with npm, pnpm, Yarn, and Corepack data outside `<baseDir>`
- **THEN** `<baseDir>` is deleted recursively, but external manager binaries, global packages, caches, configs, and Corepack home are left intact because manager cleanup requires a separate opt-in

#### Scenario: FullCleanup Is Idempotent With No Node or Manager Artifacts

- **WHEN** `FullCleanup` runs and no Node junction, Node PATH entry, YAWPS-owned manager global-bin PATH entry, or YAWPS-owned Corepack shim entry exists
- **THEN** it completes successfully, reporting the corresponding flags without errors or duplicate PATH edits

### Requirement: Dart and Flutter Engine Registration and Lifecycle Capabilities

The workstation registry SHALL register `dart` (`displayName: "Dart"`, `CurrentLink()` `engines/dart/current`, `PathEntry()` `engines/dart/current/bin`) and `flutter` (`displayName: "Flutter"`, `CurrentLink()` `engines/flutter/current`, `PathEntry()` `engines/flutter/current/bin`), both with `category: "language"` and capabilities `["installed", "download", "env"]`.

#### Scenario: Workspace Enumerates Dart and Flutter After Existing Engines

- **WHEN** `GetWorkspaceState()` or `yawps status` queries the registry
- **THEN** `engines` returns `php`, `go`, `node`, `dart`, and `flutter` in stable order with accurate enabled state, active version, installed count, `PathStatus`, and `["installed", "download", "env"]` capabilities

#### Scenario: Dart and Flutter Follow Registry Enable and Disable Semantics

- **WHEN** `EngineSetEnabled("dart", false)` or `EngineSetEnabled("flutter", false)` runs versus re-enabling
- **THEN** disabling removes `<baseDir>\engines\<id>\current\bin` from User `PATH`, unlinks `engines/<id>/current`, broadcasts `WM_SETTINGCHANGE`, and preserves version directories, while re-enabling restores `lastActiveId` or the newest installed version

### Requirement: Workspace Health, Cross-Engine Dart Shadowing and Full Cleanup

The registry SHALL include `dart` and `flutter` in `WorkspaceHealth` counters (including `dart.exe`/`dart.bat` shadowing warnings) and `FullCleanup`, decoupling both `current\bin` PATH entries and `current` junctions without touching `PUB_CACHE` or external `FLUTTER_ROOT`.

#### Scenario: Cross-Engine Dart Shadowing Contributes to Workspace Health Warnings

- **WHEN** `dart` is enabled with installed versions and `engines\flutter\current\bin\dart.bat` (or an external `dart` executable) precedes `engines\dart\current\bin\dart.exe` on effective `PATH`
- **THEN** `dart`'s `PathStatus.isPrimary` is `false` and `WorkspaceHealth.pathWarnings` counts the shadowing warning

#### Scenario: FullCleanup Decouples Dart and Flutter Without Touching External Caches

- **WHEN** `Registry.FullCleanup(false)` or `Registry.FullCleanup(true)` runs
- **THEN** both `engines/dart/current\bin` and `engines/flutter/current\bin` are removed from User `PATH`, both `current` junctions are unlinked, external `PUB_CACHE` and pre-existing `FLUTTER_ROOT` variables remain untouched, and `purgeAll: true` deletes `<baseDir>` recursively
