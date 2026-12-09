# Engine and Tool Registry Specification

## Purpose

Provide the extensible multi-engine and companion-tool registry, workstation Enable/Disable activation semantics persisted in `config.json`, tool-to-engine dependency resolution, and aggregate workspace health reporting across YAWPS.

## Requirements

### Requirement: Engine Lifecycle Interface and Registry

The workstation registry MUST manage programming engines (`PHP` in Milestone 1, extensible to `Go`, `Java`, `Python`, `Node`) through a uniform `Engine` lifecycle contract exposing metadata, capabilities, installed versions, active version, `PATH`/environment status, and install/switch/update/uninstall actions.

#### Scenario: Workspace Enumerates Registered Engines Without Hardcoding PHP

- **WHEN** `GetWorkspaceState()` or `yawps status` queries the registry
- **THEN** it returns an ordered list of registered `EngineSummary` entries containing `id`, `displayName`, `category`, `enabled`, `capabilities`, `current`, `installedCount`, `pathStatus`, and `envVars`
- **AND** registering an additional engine implementation surfaces it in both workspace state and CLI dispatch without changing core registry logic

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

Enabling or disabling an engine or tool SHALL toggle its workstation activation (`HKCU\Environment\Path`, named user environment variables, and active `current` NTFS junction) while preserving all installed version directories and archives on disk and persisting state in `<baseDir>/config.json`.

#### Scenario: Disabling an Active Engine Preserves Installed Versions

- **WHEN** the user disables an enabled engine with installed versions (such as `EngineSetEnabled("php", false)` or `yawps php disable`)
- **THEN** the engine's managed directory and tool bin entries are removed from `HKCU\Environment\Path`, any engine-managed `HKCU\Environment` variables are removed, `WM_SETTINGCHANGE` is broadcast, and `<baseDir>/engines/php/current` is unlinked (while storing `lastActiveId` in `config.json`)
- **AND** all directories under `<baseDir>/engines/php/versions/` and `downloads/` remain intact on disk

#### Scenario: Re-Enabling an Engine Restores Previous Active Version and PATH

- **WHEN** the user re-enables a previously disabled engine (`EngineSetEnabled("php", true)` or `yawps php enable`)
- **THEN** `<baseDir>/config.json` records `enabled: true`, `<baseDir>/engines/php/current` is recreated to `lastActiveId` (or the newest installed version if `lastActiveId` is missing), and User `PATH` / managed environment variables are restored with `WM_SETTINGCHANGE`

#### Scenario: Switching or Installing Auto-Enables a Disabled Engine

- **WHEN** the user installs or switches a version for an engine whose `enabled` state is `false`
- **THEN** the engine automatically transitions to `enabled: true` in `config.json`, links `current`, and ensures User `PATH` and managed environment variables are configured

### Requirement: Aggregate Workspace Health Summary

The registry SHALL compute a global `WorkspaceHealth` summary across all registered engines and tools for the global desktop status bar and `yawps status`.

#### Scenario: Workspace Health Aggregates Engine and Tool States

- **WHEN** `GetWorkspaceState()` computes `WorkspaceHealth`
- **THEN** it reports `totalEngines`, `enabledEngines`, `activeEngines`, `totalTools`, `installedTools`, `pathWarnings` (enabled engines missing from User `PATH` or shadowed by external binaries), and `migrationBlocked` (`true` if legacy migration failed due to locked files)
