# node-package-managers Specification

## Purpose
Provide one `TOOLS` entry for Node package managers with capability-aware npm, pnpm, and Yarn adapters, Corepack version provisioning, per-manager global packages/settings/cache/PATH/drift behavior, and an explicit project-local boundary for Yarn Modern.

## Requirements

### Requirement: Unified Node Package Managers Tool Registration and Manager Selection

YAWPS SHALL register one companion tool `pkgman` (`displayName: "Node Package Managers"`) with `DependsOnEngine() == "node"`, expose npm, pnpm, and Yarn adapters, select managers by ID, and report per-manager availability and capability flags without adding a Node settings tab or separate per-manager `TOOLS` entries.

#### Scenario: Inactive Node Blocks Manager Mutations

- **WHEN** Node is disabled or has no active version and the pkgman tool or a manager operation is requested
- **THEN** the tool reports `dependencySatisfied: false` with an actionable message and mutating manager operations refuse before spawning npm, pnpm, Yarn, or Corepack

#### Scenario: Active Node Exposes the Manager Set

- **WHEN** `engines/node/current` resolves to a valid Node runtime and pkgman status is requested
- **THEN** the tool returns npm as bundled and available, plus pnpm and Yarn entries marked available or missing according to detection, without requiring all managers to be installed

#### Scenario: Manager Selection Is Explicit and Capability-Aware

- **WHEN** the caller selects manager ID `npm`, `pnpm`, or `yarn`
- **THEN** the returned status, settings, package, PATH, cache, and cleanup operations use that manager's adapter and capability flags rather than npm defaults

#### Scenario: Unknown Manager Fails Safely

- **WHEN** the caller selects an unsupported manager ID such as `bun`, `vlt`, `aube`, or `upm`
- **THEN** pkgman returns a clear unsupported-manager error without spawning a process or mutating PATH, settings, or package state

### Requirement: Manager Detection and Capability Matrix

Manager detection SHALL resolve npm from the active Node bundle, pnpm and Yarn from `PATH` or YAWPS Corepack shims, determine the Yarn major version, and publish capability flags `bundledWithNode`, `globalPackages`, `projectLocalOnly`, `settingsMode`, `cacheKind`, `versionProvisioning`, `managesNode`, `outdatedCheck`, `cacheClean`, `cacheVerify`, `cachePrune`, and `cacheStatus` for each manager.

#### Scenario: npm Is Detected as Bundled with Node

- **WHEN** the active Node version contains `node_modules\npm\bin\npm-cli.js`
- **THEN** npm reports `available: true`, `source: "bundled"`, `bundledWithNode: true`, `globalPackages: true`, `projectLocalOnly: false`, `settingsMode: "editable"`, `cacheKind: "npm-cache"`, `versionProvisioning: "bundled"`, `managesNode: false`, `outdatedCheck: true`, `cacheClean: true`, and `cacheVerify: true`

#### Scenario: pnpm Is Detected From PATH or YAWPS Shims

- **WHEN** `pnpm` resolves from `PATH` or `<baseDir>\tools\pkgman\shims`
- **THEN** pnpm reports its version, executable path, `source` of `path` or `corepack`, `versionProvisioning` of `external` for PATH/npm-global or `corepack` for YAWPS shims, `globalPackages: true`, `projectLocalOnly: false`, `settingsMode: "shared"`, `cacheKind: "pnpm-store"`, `managesNode: true`, `outdatedCheck: true`, `cachePrune: true`, and `cacheStatus: true`

#### Scenario: Yarn Classic and Modern Are Distinguished by Major

- **WHEN** `yarn --version` returns `1.x` versus `2.x` or newer
- **THEN** the adapter reports `variant: "yarn-classic"` with global packages enabled, read-only `.yarnrc`, `outdatedCheck: false`, `cacheClean: true`, `cacheStatus: true`, `versionProvisioning` of `external` for PATH/npm-global or `corepack` for YAWPS shims, and a Yarn cache, or `variant: "yarn-modern"` with `globalPackages: false`, `projectLocalOnly: true`, read-only `.yarnrc.yml`, `outdatedCheck: false`, `cacheClean: true`, `cacheStatus: true`, Corepack version provisioning, and `cacheKind: "yarn-modern"`

#### Scenario: Disabled Corepack Shims Report a Distinct Source

- **WHEN** Yarn or pnpm is installed through Corepack but the YAWPS shims are not enabled on `PATH`
- **THEN** the manager reports `available: false`, `source: "corepack-disabled"`, and an Enable-shims note rather than pretending the manager is available

#### Scenario: Missing Manager Is Reported Without Failing the Tool

- **WHEN** pnpm or Yarn is not installed and no Corepack shim resolves it
- **THEN** that manager reports `available: false`, a source of `missing`, a clear installation/Corepack note, and npm status remains available

#### Scenario: Resolved Manager Source and Conflicts Are Shown

- **WHEN** more than one pnpm or Yarn executable resolves on the effective `PATH`, including a YAWPS Corepack shim and an npm-global shim
- **THEN** pkgman reports the winning executable path and source, lists the shadowed paths, warns about the conflict, and does not auto-remove either installation

### Requirement: npm Adapter Prefix, Settings, Packages, Drift and PATH

The npm adapter SHALL use the active Node's bundled npm, resolve its effective prefix from `NPM_CONFIG_PREFIX`, then the user `.npmrc` `prefix`, then `%APPDATA%\npm`, manage global packages, curated `.npmrc` settings, cache, global-bin `PATH`, and per-manager ABI drift, and MUST NOT force a prefix or self-update npm.

#### Scenario: npm Prefix Precedence Is Honored

- **WHEN** `NPM_CONFIG_PREFIX` is set, or unset while the user `.npmrc` or the default AppData path supplies a prefix
- **THEN** npm status reports the winning prefix and `prefixSource` of `env`, `user`, or `default`, and YAWPS writes neither a forced prefix nor a user-wide `NPM_CONFIG_PREFIX`

#### Scenario: npm Global Package Operations

- **WHEN** the caller lists, checks outdated, installs, updates, rebuilds, or removes global npm packages
- **THEN** YAWPS runs the corresponding npm operation through the active Node runtime, streams output, returns per-package results, and refreshes npm status

#### Scenario: npm Outdated and List Exit Code One Are Data

- **WHEN** `npm outdated -g --json` or `npm ls -g --json --depth=0` exits `1` with valid JSON because outdated, extraneous, or missing packages exist
- **THEN** YAWPS parses stdout as data even if stderr contains warnings, treats the result as a successful read, treats valid JSON without expected keys as an empty package list, and only fails when stdout is empty or unparseable with an error that includes stderr

#### Scenario: npm Read-Only Commands Are Defined

- **WHEN** npm status or packages are requested
- **THEN** listing uses `npm ls -g --json --depth=0`, outdated uses `npm outdated -g --json`, and cache maintenance uses `npm cache clean --force` or `npm cache verify` per capability

#### Scenario: npm Settings Are Curated and Raw

- **WHEN** npm settings are read or edited
- **THEN** curated non-secret user `.npmrc` keys are editable with override detection and atomic comment-preserving writes, raw effective entries are read-only with scope badges, and secrets are masked

#### Scenario: npm Drift Is Recorded Per Manager

- **WHEN** a successful npm global mutation runs under Node ABI `137` and a later status checks active Node ABI `147`
- **THEN** npm reports an ABI drift banner with `Rebuild All` and `Update All`, and dismissal is stored per manager without suppressing other managers' drift
- **AND** `Rebuild All` maps to `npm rebuild -g`

#### Scenario: npm Is Never Self-Updated

- **WHEN** the user inspects or invokes package-manager operations
- **THEN** no npm self-update action is offered and npm remains the version bundled with the active Node release

### Requirement: pnpm Adapter Home, Store, Global Packages and Node Authority

The pnpm adapter SHALL detect `pnpm --version`, resolve `PNPM_HOME` (default `%LOCALAPPDATA%\pnpm`) and the PATH entry via `pnpm bin -g`, expose global packages, store/cache maintenance, read-only `pnpm config.yaml`, shared user `.npmrc` curated keys, and warn that `pnpm runtime` can manage Node outside YAWPS.

#### Scenario: pnpm Home, Global Bin and Store Are Resolved

- **WHEN** pnpm status runs
- **THEN** it reports the pnpm version and executable, `PNPM_HOME`, the `pnpm bin -g` directory (normally `%LOCALAPPDATA%\pnpm\bin`), `pnpm store path`, the global config path from `pnpm config list --json` with default fallback, whether the global bin is in User `PATH`, and package/outdated counts
- **AND** `PNPM_HOME` itself is never added to `PATH`; the default bin path is used only when `pnpm bin -g` is unavailable

#### Scenario: pnpm Global Package Operations

- **WHEN** the caller lists, checks outdated, installs, updates, reinstalls, or removes global pnpm packages
- **THEN** YAWPS runs `pnpm list -g --json`, `pnpm outdated -g --json` (exit `1` with valid JSON is data), `pnpm add -g`, `pnpm update -g`, `pnpm remove -g`, or reinstall at current version via `pnpm add -g <pkg>@<version>`, streams output, and returns per-package results
- **AND** YAWPS never claims or runs `pnpm rebuild -g`

#### Scenario: pnpm List Exit Code One Is Data

- **WHEN** `pnpm list -g --json` exits `1` with valid JSON for extraneous or missing packages
- **THEN** YAWPS parses stdout and keeps the read successful even with stderr warnings, treats valid JSON without expected keys as an empty package list, and fails only when stdout is empty or unparseable with an error that includes stderr

#### Scenario: pnpm Store Maintenance

- **WHEN** the user invokes pnpm cache maintenance
- **THEN** YAWPS reports the store path and runs `pnpm store status` or `pnpm store prune` per capability, only on explicit request, without deleting unrelated package data

#### Scenario: pnpm Config Is Read-Only and Shared npmrc Keys Are Curated

- **WHEN** pnpm settings are inspected or edited
- **THEN** `pnpm config list --json` populates read-only `config.yaml` entries with a default-path fallback, curated shared keys come from the user `.npmrc`, and `_auth`, `_authToken`, `_password`, and credential URLs are masked

#### Scenario: pnpm Runtime Is Warned About and Never Called

- **WHEN** the user views pnpm status or any pnpm operation completes
- **THEN** YAWPS warns that `pnpm runtime` can install or switch Node outside YAWPS, states that YAWPS Node switching remains authoritative, and never invokes `pnpm runtime`

#### Scenario: Build-Script Approval Guidance Is Surfaced

- **WHEN** pnpm reports packages with blocked or pending build scripts
- **THEN** pkgman notes that the user can run `pnpm approve-builds -g` and does not approve build scripts automatically

### Requirement: Yarn Adapter Classic Global and Modern Project-Local Modes

The Yarn adapter SHALL distinguish Classic (1.x) from Modern (2+), expose Classic global packages/read-only `.yarnrc`/cache/PATH with no outdated check or rebuild, and treat Modern as project-local only with read-only `.yarnrc.yml`, no global packages/repair, Corepack shims, and `yarn dlx` guidance.

#### Scenario: Yarn Classic Exposes Global Directories

- **WHEN** `yarn --version` reports `1.x`
- **THEN** status reports `yarn global dir`, `yarn global bin`, the `.yarnrc` path, the Yarn cache, global package count, and whether the global bin is in User `PATH`
- **AND** outdated checking is unsupported (`outdatedCheck: false`), so no outdated count or latest data is required and the UI/CLI show "use `yarn global upgrade`" guidance

#### Scenario: Yarn Classic Global Package Operations

- **WHEN** the caller lists, installs, upgrades, reinstalls, or removes global Yarn Classic packages
- **THEN** YAWPS uses `yarn global list` and/or an offline scan of the Yarn global `node_modules` package.json files, `yarn global add`, `yarn global upgrade`, or `yarn global remove` as appropriate, streams output, records ABI after successful mutations, and returns per-package results
- **AND** repair/reinstall uses `yarn global add <pkg>@<version>`; Yarn Classic has no rebuild command

#### Scenario: Yarn Classic Settings and Cache Are Read-Only

- **WHEN** Yarn Classic settings or cache are inspected
- **THEN** `.yarnrc` entries are read-only with masking, the cache directory is reported via `yarn cache dir`, and `yarn cache clean` runs only on explicit request without editing `.yarnrc`; no verify command is offered

#### Scenario: Yarn Modern Has No Global Packages

- **WHEN** `yarn --version` reports `2.x` or newer and a global package mutation or repair is requested
- **THEN** pkgman refuses with project-local guidance, states that Yarn Modern installs dependencies inside the project, suggests `yarn dlx` for one-off executables, and performs no global mutation or repair

#### Scenario: Yarn Modern Config and Cache Are Project-Local Read-Only

- **WHEN** Yarn Modern settings, cache, or version provisioning are inspected
- **THEN** `.yarnrc.yml` is shown read-only as raw lines or best-effort top-level keys with no YAML dependency, Corepack-managed Yarn versions/shims are reported, project `packageManager` pins affect user shells through shims but not YAWPS-invoked commands (neutral temp directory), and cache commands are `yarn cache clean`/`yarn config get cacheFolder` with no verify

#### Scenario: Unsupported Outdated Checks Return Guidance Without Error

- **WHEN** `PkgmanCheckGlobalPackageUpdates` or `packages --outdated` targets Yarn Classic or Yarn Modern (`outdatedCheck: false`)
- **THEN** pkgman returns an empty list with no error and updates `outdatedError` to "Outdated checks are not supported for <manager>; use <guidance>"; callers re-fetch `PkgmanGetStatus`, the CLI prints that guidance from the refreshed status and exits `0`, and the GUI hides the Check Updates action

### Requirement: Corepack Detection, Bootstrap, Shims and Version Provisioning

YAWPS SHALL resolve Corepack from bundled Node below 25, npm-prefix `corepack.cmd`/`corepack.js`, or PATH; `install` bootstraps through npm, `enable` creates YAWPS shims, `set-version` installs and validates manager versions online, `disable --install-directory <baseDir>\tools\pkgman\shims` removes shims, and `cache clean` clears Corepack cache; conflicts are surfaced without auto-removal.

#### Scenario: Bundled Corepack Is Detected on Node Below 25

- **WHEN** the active Node release includes Corepack under its `node_modules` or command shim
- **THEN** Corepack status reports `available: true`, `source: "bundled"`, its version, `COREPACK_HOME`, and the YAWPS shims directory using the explicit resolver order

#### Scenario: npm-Prefix Corepack Reports Source npm

- **WHEN** Corepack resolves from the npm prefix (`corepack.cmd` or `corepack.js`) rather than the Node bundle or PATH
- **THEN** `CorepackStatus.source` is `npm` and the resolved executable/version are reported

#### Scenario: Corepack Probes Managed Managers Offline

- **WHEN** Corepack status runs
- **THEN** YAWPS executes the resolved Corepack as `corepack yarn --version` and `corepack pnpm --version` with `COREPACK_ENABLE_NETWORK=0`; each success records a `CorepackManagedManager` with `id`, `version`, `provisioned: true`, `available`, `source`, and optional `reason`; a state record without a successful probe reports `provisioned: false` with a re-provision reason, while a failure records that manager unavailable

#### Scenario: Corepack Is Bootstrapped or Validated

- **WHEN** Corepack is absent and the user runs `corepack install`, or Corepack is already resolved and the command is repeated
- **THEN** the absent case runs `npm install -g corepack@latest` through the active Node and then `corepack --version`, while the already-present case runs only `corepack --version` to validate and returns status without reinstalling; neither installs pnpm or Yarn Classic directly with npm and neither has other side effects

#### Scenario: Manager Versions Are Provisioned Through Corepack

- **WHEN** the user runs `corepack set-version yarn@<version>` or `corepack set-version pnpm@<version>`
- **THEN** YAWPS runs `corepack install -g yarn@<version>`, `corepack install -g pnpm@<version>`, or the combined form, primes the manager with a network-enabled `corepack <manager> --version` validation, confirms the offline managed probe reports it `provisioned`, and only then records the provisioned version and reports the resulting manager version/source
- **AND** `corepack install -g` alone does not make the manager available; if shims are not enabled, status reports `available: false`, `source: "corepack-disabled"`, and the detected cached version, and the UI prompts Enable

#### Scenario: Provision Is Explicit and Passive Status Stays Offline

- **WHEN** passive pkgman/Corepack status runs versus the user invokes the Provision action
- **THEN** passive status performs no online provisioning and reports `provisioned` from the offline probe only; Provision calls `PkgmanCorepackAction("set-version", manager, version)` (and enables shims if the user has shims enabled); offline status cannot know uncached installable versions, so provisioning is network-dependent and user-initiated

#### Scenario: YAWPS Shims Are the Only New Manager PATH Entry

- **WHEN** the user enables Corepack shims
- **THEN** YAWPS runs `corepack enable --install-directory <baseDir>\tools\pkgman\shims`, ensures that shims directory is the only new package-manager User `PATH` entry, preserves `REG_EXPAND_SZ`, and broadcasts `WM_SETTINGCHANGE`

#### Scenario: Corepack Disable and Cache Clean

- **WHEN** the user runs Corepack disable or cache clean
- **THEN** YAWPS runs `corepack disable --install-directory <baseDir>\tools\pkgman\shims` or `corepack cache clean`, reports success, and leaves manager package data and project files untouched

#### Scenario: Corepack Shim Conflicts Are Reported

- **WHEN** a Corepack shim and an npm-global pnpm or Yarn executable both resolve on `PATH`
- **THEN** pkgman shows the winning executable and shadowed paths, warns about the conflict, and does not remove either shim automatically

### Requirement: Unified Manager Status, State and Per-Manager Drift

`pkgman` status SHALL report dependency, Node version/ABI, each manager's variant/source/paths/capabilities/counts, Corepack status, conflicts, and per-manager drift; successful npm, pnpm, and Yarn Classic global mutations SHALL persist Node ABI and YAWPS-owned PATH entries in `<baseDir>/tools/pkgman/state.json` under a `managers` map and Corepack data under `corepack`.

#### Scenario: Unified Status Covers All Managers and Corepack

- **WHEN** `PkgmanGetStatus` or `yawps pkgman status` runs
- **THEN** it reports Node dependency/version/ABI, npm/pnpm/Yarn entries with variant, source, executable, prefix/home, config paths, global bin/PATH state (`globalBinPathState`), tool-level stale YAWPS-owned entries, cache, package counts, outdated counts only where `outdatedCheck` is true, drift, notes, and a Corepack section

#### Scenario: State File Uses Managers, Ownership and Corepack Sections

- **WHEN** pkgman persists state
- **THEN** `tools/pkgman/state.json` contains a `managers` map keyed by `npm`, `pnpm`, and `yarn` with `lastNodeAbi`, `lastNodeVersion`, `currentGlobalBinDir`, `ownedPathEntries`, and `dismissedAbi`, plus a `corepack` section with shims, `shimsOwned`, enabled state, `provisioned` versions, and last action/version, written atomically

#### Scenario: Drift Is Isolated Per Manager

- **WHEN** npm was last mutated under ABI `137` and pnpm under ABI `147`, and the active Node reports ABI `147`
- **THEN** npm reports drift, pnpm does not, and dismissing npm drift stores only npm's `dismissedAbi`

#### Scenario: Drift Repair Is Manager-Appropriate

- **WHEN** drift repair is requested for npm, pnpm, or Yarn Classic
- **THEN** npm uses `npm rebuild -g`; pnpm reinstalls each affected global package at its current version via `pnpm add -g <pkg>@<version>` (update path `pnpm update -g`); Yarn Classic reinstalls via `yarn global add <pkg>@<version>` (update path `yarn global upgrade`); Yarn Modern returns a clear project-local unsupported error

#### Scenario: Tool-Level StalePathEntries Reports YAWPS-Owned Stale Entries

- **WHEN** a manager's `ownedPathEntries` contains a path that is no longer any manager's `currentGlobalBinDir` and is still present in User `PATH`
- **THEN** `PackageManagerToolStatus.StalePathEntries` includes that path, while `PackageManagerStatus.GlobalBinPathState` continues to describe only the current `GlobalBinDir` and exposes no per-manager path list

#### Scenario: Yarn Modern Never Records Global Drift

- **WHEN** Yarn Modern is selected
- **THEN** it reports `projectLocalOnly: true`, no global package mutations or repair are recorded, and no global ABI drift state is written for Yarn Modern

#### Scenario: Offline Status Remains Readable

- **WHEN** the registry or a manager executable is unavailable
- **THEN** pkgman still returns local manager paths, installed package data where readable, and descriptive per-manager errors or notes without failing the whole status call
- **AND** Yarn Classic/Modern omit outdated counts because `outdatedCheck` is false and show upgrade/project-local guidance instead

### Requirement: Global Package Operations Across Managers

Global package operations SHALL validate and serialize per-manager npm, pnpm, and Yarn Classic commands, stream output through `tool-log` (`toolId` = manager), report per-package success/failure, refresh ABI state after success, and refuse Yarn Modern mutations or repair with project-local `yarn dlx` guidance.

#### Scenario: Install a Global Package per Manager

- **WHEN** the user installs a package with the selected manager
- **THEN** YAWPS runs `npm install -g`, `pnpm add -g`, or `yarn global add` with the requested version/range, streams output, and returns a success result with refreshed status

#### Scenario: Update and Repair Global Packages

- **WHEN** the user updates or repairs all or selected global packages
- **THEN** npm uses `npm update -g` and `npm rebuild -g`; pnpm uses `pnpm update -g` and reinstalls affected packages via `pnpm add -g <pkg>@<version>` (never `pnpm rebuild -g`); Yarn Classic uses `yarn global upgrade` and repairs via `yarn global add <pkg>@<version>` (no rebuild); the result reports succeeded, failed, and `PackageManagerSkip` entries with codes

#### Scenario: Remove Multiple Global Packages

- **WHEN** the user removes multiple global packages
- **THEN** YAWPS validates every name, runs the manager's remove command, reports per-package outcomes, and exits or returns failure if any requested removal fails

#### Scenario: Yarn Modern Mutations and Repair Refuse

- **WHEN** a global install, update, rebuild, reinstall, or remove is requested for Yarn Modern
- **THEN** pkgman refuses with project-local guidance and `yarn dlx` suggestions without running a global Yarn command

#### Scenario: Manager Operations Are Serialized

- **WHEN** two mutation requests target the same manager concurrently
- **THEN** a manager-scoped mutex serializes them so only one manager process mutates global state at a time

### Requirement: Reserved Package Names and Manager-Independent Presets

Global package mutations SHALL reject reserved names `npm`, `pnpm`, `yarn`, `yarnpkg`, and `corepack` case-insensitively, including scoped and version-suffixed forms, with an error directing users to Node/Corepack provisioning; presets SHALL be manager-independent and contain only non-manager developer CLIs.

#### Scenario: Reserved Manager Names Are Rejected

- **WHEN** a user attempts to install, update, rebuild, reinstall, or remove `npm`, `pnpm`, `yarn`, `yarnpkg`, or `corepack` in any case
- **THEN** pkgman rejects the request before spawning a manager, explains that Node/Corepack provisioning owns those packages, and does not modify global packages

#### Scenario: Scoped and Versioned Reserved Forms Are Rejected

- **WHEN** a user supplies a reserved name with a scope or version suffix, such as `@scope/pnpm@9` or `corepack@latest`
- **THEN** the same reserved-name error is returned case-insensitively and no package operation runs

#### Scenario: Package Lists Mark Reserved and Non-Removable Entries

- **WHEN** global package lists are returned
- **THEN** every `GlobalPackage` includes `reserved` and `removable`, with reserved names flagged `reserved: true`/`removable: false` and available for display but not mutation

#### Scenario: Bulk Operations Skip Reserved Packages

- **WHEN** update-all, rebuild/reinstall-all, or `purgePackages` processes the installed package set and encounters a reserved package
- **THEN** the reserved package is skipped, reported in `Skipped []PackageManagerSkip` with code `reserved-package`, and the remaining operations continue

#### Scenario: Mixed Removal Processes Non-Reserved and Skips Reserved

- **WHEN** `PkgmanRemoveGlobalPackages` receives a mixed list containing non-reserved and reserved package names
- **THEN** YAWPS removes the non-reserved packages, reports each reserved name in `Skipped []PackageManagerSkip` with code `reserved-package`, and does not reject the whole request; a request containing only reserved names exits `1`

#### Scenario: Skip Codes Use Standard Values

- **WHEN** package operations or cleanup report a skipped entry
- **THEN** `PackageManagerSkip.Code` is one of `reserved-package`, `manager-not-installed`, `unsupported-by-manager`, `dependency-unsatisfied`, `not-removable`, or `unknown`, with optional `Detail` for human context; CLI/GUI map codes to standard labels, and unknown codes fall back to `Detail` or the raw code

#### Scenario: Corepack Bootstrap Is the Internal Exception

- **WHEN** YAWPS bootstraps Corepack through npm because Corepack is absent
- **THEN** that internal operation is not routed through the user package-install validation and remains unavailable as a user-facing global package install

#### Scenario: Presets Are Manager-Independent Developer CLIs

- **WHEN** presets are listed in the GUI or CLI guidance
- **THEN** the list is `typescript`, `ts-node`, `eslint`, `prettier`, `nodemon`, `serve`, `tsx`, and `vitest`, and no preset is treated differently by npm, pnpm, or Yarn Classic

### Requirement: Manager Settings, Overrides and Secret Masking

Settings SHALL expose npm curated `.npmrc` keys plus raw effective entries, pnpm shared `.npmrc` curated keys plus read-only `config.yaml`, Yarn Classic read-only `.yarnrc`, and Yarn Modern read-only `.yarnrc.yml`, with scope badges, override detection, atomic writes where editable, and masking of `_auth`, `_authToken`, `_password`, and credential URLs.

#### Scenario: npm Settings Are Editable and Raw Entries Read-Only

- **WHEN** npm settings are read, set, or unset
- **THEN** curated non-secret user `.npmrc` keys are editable with atomic comment-preserving writes, raw effective entries are read-only with `env`/`user`/`global`/`default` scope badges, and overrides are reported

#### Scenario: pnpm Shares npmrc Keys and Shows Config Read-Only

- **WHEN** pnpm settings are read or edited
- **THEN** curated shared keys are written to the user `.npmrc`, `pnpm config.yaml` entries from `pnpm config list --json` are read-only with a `manager` scope badge and default fallback, and overrides between them are reported

#### Scenario: Yarn Configurations Are Read-Only

- **WHEN** Yarn Classic `.yarnrc` or Yarn Modern `.yarnrc.yml` settings are read
- **THEN** all entries are read-only, source paths are shown, and YAWPS never edits either file
- **AND** `.yarnrc.yml` is represented as raw lines or best-effort top-level keys with no YAML dependency

#### Scenario: Secret Values Are Masked Everywhere

- **WHEN** a setting key or value contains `_auth`, `_authToken`, `_password`, or a credential-bearing registry URL
- **THEN** only masked placeholders reach the GUI, CLI, and logs, and setting a masked placeholder as a real secret is rejected

#### Scenario: Atomic Writes Preserve Unrelated Lines

- **WHEN** YAWPS writes an editable npm or shared pnpm `.npmrc` key
- **THEN** comments, unknown keys, ordering, and unrelated lines remain intact, and the file is replaced atomically

### Requirement: Manager PATH, Cache Maintenance and Safe Cleanup

YAWPS SHALL toggle each manager that exposes a global bin in User `PATH`, maintain capability-appropriate caches and YAWPS-owned Corepack shims, and clean up only YAWPS-owned PATH entries/shims while never removing pre-existing entries and cleaning caches/purging packages only when opted in; it MUST never delete manager binaries or bundled npm.

#### Scenario: npm PATH and Cache Maintenance

- **WHEN** the user toggles npm global-bin PATH or runs npm cache maintenance
- **THEN** YAWPS adds or removes the effective npm prefix in User `PATH` preserving `REG_EXPAND_SZ`, updates `ownedPathEntries`/`globalBinPathState` accordingly, runs `npm cache clean --force` or `npm cache verify` per capability, and reports membership/results

#### Scenario: GlobalBinPathState Reports Absent

- **WHEN** `PkgmanGetStatus` evaluates a manager's `GlobalBinDir` and no exact normalized match exists in the current User `PATH`
- **THEN** `globalBinPathState` is `absent`

#### Scenario: GlobalBinPathState Distinguishes YAWPS-Owned From Pre-Existing

- **WHEN** an exact normalized match exists for `GlobalBinDir` in User `PATH`
- **THEN** `globalBinPathState` is `yawps-owned` when the exact current directory is listed in the manager's `ownedPathEntries`, otherwise `pre-existing`

#### Scenario: GlobalBinPathState Ignores Historical or Unrelated Entries

- **WHEN** User `PATH` contains a historical or unrelated manager directory that does not exactly normalize to the current `GlobalBinDir`
- **THEN** YAWPS does not associate it; normalization is case-insensitive with separator/trailing-slash normalization and environment-variable expansion, and only the current exact entry determines the state

#### Scenario: pnpm PATH and Store Maintenance

- **WHEN** the user toggles pnpm PATH or runs pnpm cache maintenance
- **THEN** YAWPS adds or removes `pnpm bin -g` in User `PATH` (never `PNPM_HOME` itself), updates `ownedPathEntries`/`globalBinPathState`, and runs `pnpm store status` or `pnpm store prune` per capability, only on explicit request, without deleting unrelated data

#### Scenario: Yarn Classic PATH and Cache; Yarn Modern Has No PATH Entry

- **WHEN** Yarn Classic or Yarn Modern is selected
- **THEN** Classic toggles `yarn global bin` and can run `yarn cache clean`/`yarn cache dir` on request, while Modern runs only `yarn cache clean`/`yarn config get cacheFolder` and never adds a global package bin to `PATH`; each manager's cache-directory probe maps to the `cache-status` action, and neither offers cache verify

#### Scenario: Yarn Modern Cleanup Is Guidance-Only

- **WHEN** `PkgmanCleanup` runs for Yarn Modern
- **THEN** it returns success with a guidance message pointing to `yarn dlx` for one-off tools and to the Corepack card/`PkgmanCorepackAction("disable")` for shim removal, and performs no global PATH, package, cache, or shim change

#### Scenario: Cleanup Defaults Remove Only YAWPS-Owned Entries

- **WHEN** `PkgmanCleanup` runs without opt-in flags
- **THEN** it removes only the selected manager's YAWPS-owned global-bin `PATH` entry, stale YAWPS-owned prior entries, and YAWPS-owned Corepack shims while preserving pre-existing manager PATH entries and reporting only the current manager bin (plus Corepack shims where applicable) in `PackageManagerCleanupResult.PreservedPathEntries`
- **AND** cleanup never removes a `pre-existing` PATH entry; manager binaries, packages, caches, and project files are preserved

#### Scenario: Stale Owned Entry Is Removed While Unrelated Pre-Existing Entry Is Preserved

- **WHEN** a manager's `ownedPathEntries` contains a stale YAWPS-owned path still in User `PATH`, alongside an unrelated pre-existing PATH entry
- **THEN** cleanup removes the stale owned path, updates/clears the manager's state entry, preserves the unrelated pre-existing entry in `PackageManagerCleanupResult.PreservedPathEntries`, and reports the result

#### Scenario: Path Disable Requires Force for Pre-Existing Entries

- **WHEN** `PkgmanToggleGlobalBinPath` disables a YAWPS-owned entry versus a non-owned/pre-existing entry
- **THEN** the owned entry is removed without force, while the non-owned entry returns a confirmation-required error unless the payload includes `force: true`, in which case it is removed
- **AND** the CLI `path disable` prompts in TTYs, bypasses with `--force`, and refuses in non-TTYs without `--force`; the GUI opens the Brutalist confirmation modal and passes `force: true` on confirmation

#### Scenario: Keep Corepack Shims Is Honored

- **WHEN** cleanup is invoked with `--keep-corepack-shims` / `KeepCorepackShims`
- **THEN** YAWPS preserves YAWPS-owned Corepack shims in User `PATH` while still applying the requested manager PATH/cache/package cleanup

#### Scenario: Opt-In Cache and Package Purge

- **WHEN** cleanup includes `cleanCache` or `purgePackages`
- **THEN** YAWPS runs the manager's supported cache action or removes its non-reserved global packages, reports each reserved package in `Skipped []PackageManagerSkip` with code `"reserved-package"`, never deletes the manager binary or npm bundled with Node, and reports what was removed

#### Scenario: Cleanup Is Idempotent

- **WHEN** cleanup runs again after a successful cleanup
- **THEN** it returns success with empty deleted paths and no error on already-absent PATH entries, caches, shims, or package roots

### Requirement: Manager Security, Offline and Failure Behavior

The pkgman tool SHALL run all manager and Corepack subprocesses hidden with neutral working directories and merged environments, mask secrets, reject reserved package names, refuse unsupported manager mutations, and degrade to descriptive errors or read-only status when managers, Corepack, registry, or caches are unavailable.

#### Scenario: Hidden Neutral Subprocesses

- **WHEN** npm, pnpm, Yarn, or Corepack executes on Windows
- **THEN** the command uses `platform.ConfigureHiddenCmd`, a neutral temporary `cmd.Dir`, merged process env, and synchronized stdout/stderr streaming before wait, without flashing console windows

#### Scenario: Read-Only Status Succeeds on a Fresh Runner

- **WHEN** `pkgman status`, `<manager> status`, or `corepack status` runs with no active Node or missing managers
- **THEN** the read-only command exits `0`, reports `dependencySatisfied: false` and unavailable/degraded manager or Corepack output, and does not treat the missing dependency as a command failure

#### Scenario: Outdated Exit Code One Is Data

- **WHEN** npm or pnpm outdated exits `1` because outdated packages exist, and Yarn Classic/Modern outdated is unsupported
- **THEN** npm/pnpm parse stdout as outdated data and keep status successful; Yarn Classic/Modern omit outdated counts and show `yarn global upgrade` or project-local guidance

#### Scenario: Corepack Bootstrap Failure Is Descriptive

- **WHEN** Corepack is absent and `corepack install` bootstrap through npm fails due to network, permissions, or a missing active Node
- **THEN** pkgman reports the failing step and leaves existing managers, PATH, and project files unchanged

#### Scenario: Yarn Modern and Unsupported Managers Refuse Mutations

- **WHEN** a global mutation or repair targets Yarn Modern or an unsupported manager such as Bun, vlt, aube, or upm
- **THEN** pkgman returns explicit project-local or unsupported-manager guidance without spawning the manager or editing project files

#### Scenario: Manager Conflicts Are Surfaced Without Auto-Resolution

- **WHEN** Corepack shims and npm-global pnpm/Yarn installations conflict
- **THEN** pkgman reports the resolved executable, source, and shadowed paths, warns the user, and does not remove or rewrite either installation

#### Scenario: YAWPS Never Edits Project Files

- **WHEN** Yarn Modern or any project-local package-manager behavior is inspected
- **THEN** YAWPS leaves `package.json`, `.yarnrc.yml`, lockfiles, and project `node_modules` untouched
