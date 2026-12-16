# Spec Delta

## ADDED Requirements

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
