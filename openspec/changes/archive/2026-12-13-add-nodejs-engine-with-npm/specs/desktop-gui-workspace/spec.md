# Spec Delta

## MODIFIED Requirements

### Requirement: Sidebar Navigation, Persistent Status Header, Progress Banner and Toasts

The workspace SHALL render a dynamic `250px` Split Vertical Rail (`ENGINES`: `PHP`, `Go`, `Node`, and any registered engine; `TOOLS`: `Composer` and `Node Package Managers`; footer `v0.2 (Windows x64)` + `Open YAWPS Folder`), a strictly global `68px` Top Bar (workspace health indicator, `#btn-theme-toggle`, Refresh), a migration-warning banner, `#progress-banner`, and `#toast`.

#### Scenario: Global Top Bar Remains Strictly Engine-Agnostic

- **WHEN** the user switches between `ENGINES -> PHP`, `ENGINES -> Go`, `ENGINES -> Node`, `TOOLS -> Composer`, and `TOOLS -> Node Package Managers` in the sidebar
- **THEN** the `68px` global Top Bar displays only global workspace status (`WorkspaceHealth`), `#btn-theme-toggle`, and `#btn-refresh`, while per-engine active version, quick-switch `<select>`, PATH pill, and Enable/Disable switch render inside the active Engine Page header

#### Scenario: Blocked Legacy Migration Banner Supports Retry

- **WHEN** `workspaceState.migrationStatus.status === 'blocked'`
- **THEN** a prominent Brutalist warning banner above the content scroll area displays the locked path/error and a `Retry Migration` button calling `window.api.retryLegacyMigration()` and refreshing workspace state

#### Scenario: First-Run Theme Defaults to OS System Setting

- **WHEN** the desktop renderer initializes with no prior `'yawps-theme'` entry in `localStorage`
- **THEN** the UI evaluates `window.matchMedia('(prefers-color-scheme: dark)').matches` before paint to set `document.documentElement.dataset.theme` to `'dark'` or `'light'` and renders `#btn-theme-toggle` matching the active mode

#### Scenario: Header 2-State Theme Toggle Flips Light and Dark Modes

- **WHEN** the user clicks `#btn-theme-toggle` in `.top-bar-controls`
- **THEN** the UI flips between `'light'` and `'dark'`, updates `document.documentElement.dataset.theme`, persists `'yawps-theme'` in `localStorage`, and updates icon, label, `aria-checked`, `<select>` chevron stroke, and theme tokens immediately without reload

#### Scenario: Unset Preference Tracks Live OS Theme Changes

- **WHEN** no manual theme choice has been saved in `localStorage` (`yawps-theme`) and `window.matchMedia('(prefers-color-scheme: dark)')` emits a `change` event
- **THEN** the renderer updates `document.documentElement.dataset.theme` and `#btn-theme-toggle` to match the new OS color scheme without overwriting `'yawps-theme'`

#### Scenario: Clickable PATH Warning Pill Fixes User PATH

- **WHEN** the active engine (`php`, `go`, or `node`) has `pathStatus.isInUserPath === false` and the user clicks the Engine Header PATH pill (`Not in PATH (Click to Fix)`)
- **THEN** the UI calls `window.api.engineFixPath(activeEngineId)`, refreshes workspace/engine state, updates the pill to Sage success `In User PATH`, clears `onclick` and `cursor: pointer`, and shows a confirmation toast

#### Scenario: Rapid Consecutive Toasts Respect Latest Timer

- **WHEN** `showToast()` is called multiple times within `3200ms`
- **THEN** each call clears any pending hide timer before scheduling a fresh `3200ms` dismiss timeout and applies semantic Neo-Raw Hybrid styling for standard vs error notices

#### Scenario: Progress Banner Auto-Refreshes on Completion

- **WHEN** an `install-progress`, `update-progress`, or `tool-progress` event arrives with `stage === 'completed'` or `percent >= 100`
- **THEN** `#progress-banner` displays the `22px` striped pill track at `100%`, triggers `refreshWorkspaceState()` and `renderRemoteList()`, and hides after `2500ms`

#### Scenario: Shell Controls and Runtime UI Quirks

- **WHEN** interacting with the dynamic `ENGINES` (`PHP`, `Go`, `Node`) and `TOOLS` (`Composer`, `Node Package Managers`) sidebar (`v0.2 (Windows x64)` footer) and global top bar
- **THEN** clicking `Open YAWPS Folder` invokes `window.api.openFolder()` with no path argument (opening `<baseDir>`), sidebar items render dynamically from `workspaceState.engines` and `workspaceState.tools` with `Composer` and `Node Package Managers` remaining under `TOOLS`, and clicking `Go`, `Node`, or `Node Package Managers` switches the active Engine Page to `engine:go`, `engine:node`, or the pkgman Tool Page

### Requirement: Installed Versions and Download & Install Tabs

The shared **Engine Page** SHALL dynamically drive its header (active version, quick-switch `<select>`, clickable PATH pill, Workstation Enable/Disable switch), capability-gated sub-tabs (`summary.capabilities`), engine-scoped `Installed` tab refreshes, deduplicated install-completion refreshes, `Installed` cards, and `Download` release filters for the selected engine (`php`, `go`, or `node`), escaping all dynamic metadata and handling canonical `UpdateResult` payloads.

#### Scenario: Capability-Gated Sub-Tabs Adapt Between PHP and Go

- **WHEN** the user switches between `ENGINES -> PHP` (capabilities `["installed", "download", "extensions", "directives", "env"]`) and `ENGINES -> Go` (capabilities `["installed", "download", "go-settings", "go-tools", "env"]`)
- **THEN** the Engine Page shows `Installed`, `Download`, `Extensions`, `PHP Settings`, and `Environment & PATH` for `php`, and shows `Installed`, `Download`, `Go Settings`, `Go Tools`, and `Environment & PATH` for `go` (hiding PHP-only tabs)

#### Scenario: Node Capability-Gated Sub-Tabs Show Only Lifecycle Panels

- **WHEN** the user switches to `ENGINES -> Node` (capabilities `["installed", "download", "env"]`)
- **THEN** the Engine Page shows only `Installed`, `Download`, and `Environment & PATH`, hiding `Extensions`, `PHP Settings`, `Go Settings`, and `Go Tools`

#### Scenario: Engine Header Controls Active Switching, PATH Fix and Workstation Enable Toggle

- **WHEN** the user interacts with the active Engine Header (`quick-switch`, `path-status-pill`, or `enable-toggle`) for `php`, `go`, or `node`
- **THEN** switching updates `engines/<id>/current` via `engineSwitch(activeEngineId, id)`, clicking an unconfigured PATH pill invokes `engineFixPath(activeEngineId)`, and toggling the enable switch invokes `engineSetEnabled(activeEngineId, enabled)` to wire or cleanly unlink PATH/junction/env-vars without deleting installed versions

#### Scenario: Installed Cards Adapt Metadata for Non-PHP Engines

- **WHEN** `renderInstalledList()` renders installed `Go`, `Node`, and `PHP` versions
- **THEN** `Go` cards display `Go <version>`, stability/arch badges, folder ID, and `Executable` (`go.exe`) without PHP-only `php.ini` labels or `Extensions` buttons, `Node` cards display `Node <version>`, `LTS <codename>` or `Current`, bundled npm, Node ABI, security, and release date badges with `Executable` (`node.exe`) and no `php.ini`/`Extensions`, while `PHP` cards retain `Config: php.ini` and `Extensions`

#### Scenario: Go Download Filters Support Channel, Arch, Search and Compact Branch Filter

- **WHEN** the user opens `ENGINES -> Go -> Download`
- **THEN** the UI shows Go-specific channel toggles (`Stable` default vs `All (incl. RC & Beta)`), architecture toggles (`amd64`, `386`, `arm64`), and compact branch/search filtering suitable for `go.dev/dl/?mode=json&include=all`, while `ENGINES -> PHP -> Download` retains `NTS`/`TS`, `x64`/`x86`, and branch chips

#### Scenario: Node Download Filters Support LTS, Current, Catalog Architecture and Search

- **WHEN** the user opens `ENGINES -> Node -> Download`
- **THEN** the UI shows `LTS` (default), `Current`, and `All` channel controls, architecture toggles (`x64`, `arm64`, `x86`) only where the Node catalog lists them, a pre-release toggle, and search/limit filtering suitable for `nodejs.org/dist/index.json` and sourced from `engineFetchReleases('node')`
- **AND** Node release cards render `LTS <codename>` or `Current`, bundled npm, Node ABI, release date, and security metadata with all dynamic values passing through `escapeHtml()`, while PHP and Go retain their existing filters

#### Scenario: One-Click Install Transitions to Installed Versions Tab

- **WHEN** the user clicks `Download & Install` on a remote release card for the active engine (`php`, `go`, or `node`)
- **THEN** the button disables (`"Installing..."`), invokes `window.api.engineInstall(activeEngineId, { release })`, performs a single deduplicated workspace refresh, updates remote cards on completion, shows a success toast, and activates the engine's `Installed` sub-tab (`skipRefresh: true`) without issuing redundant workspace refreshes

#### Scenario: Uninstall Confirmation Modal Flow

- **WHEN** the user clicks `Uninstall` on an installed card for the active engine (`php`, `go`, or `node`)
- **THEN** `#modal-uninstall` opens with Brutalist `3px` borders, terracotta danger header, engine-appropriate warning text (without referencing `php.ini` for non-PHP engines), and `#modal-uninstall-active-warning` if `item.isActive` is true, and confirming invokes `window.api.engineUninstall(activeEngineId, { versionId, cleanCache })`, refreshes state/lists, and shows the uninstall toast

#### Scenario: Non-Composer Cards Escape Dynamic Strings

- **WHEN** `renderInstalledList()` or `renderRemoteList()` renders version metadata, folder IDs, paths, compiler tags, or release error states
- **THEN** all dynamic fields pass through `escapeHtml()` before DOM insertion so malformed metadata cannot inject HTML

#### Scenario: Runtime Parity — Post-Update Toast and Unescaped Card HTML

- **WHEN** `handleUpdateVersion` runs after clicking `Update` on a version card or non-Composer cards render
- **THEN** `handleUpdateVersion` awaits `window.api.engineUpdate(activeEngineId, item.id)`, evaluates canonical `res.updated` and `res.newVersion`, displays `"Updated to <Engine> <newVersion>"`, refreshes workspace state and updates, and sanitizes all card HTML via `escapeHtml()`

#### Scenario: Installed Sub-Tab Uses Engine-Scoped Refresh Without Polling Composer

- **WHEN** the user clicks the `Installed` sub-tab (`tab-installed`) on the PHP, Go, or Node Engine Page or switches between `ENGINES -> PHP`, `ENGINES -> Go`, and `ENGINES -> Node` in the sidebar once workspace state is loaded
- **THEN** `switchEngineSubTab('tab-installed')` invokes `refreshEngineState(activeEngineId)` (`window.api.engineGetState(activeEngineId)`) instead of `window.api.getWorkspaceState()`
- **AND** it updates `appState.engineStates[engineId]`, the matching `appState.workspace.engines` summary, workspace health engine counters, sidebar, Engine Header, installed list, and version dropdowns without polling Composer or unrelated engines

#### Scenario: Full Workspace Refresh Coalesces Concurrent Calls and Covers Cross-Workspace Actions

- **WHEN** multiple callers invoke `refreshWorkspaceState()` concurrently (such as `install-progress` completion coinciding with post-install UI refresh), or when startup, top-bar `Refresh`, migration retry, or cross-workspace mutations run
- **THEN** concurrent `refreshWorkspaceState()` calls share a single in-flight `window.api.getWorkspaceState()` request while full workspace refreshes continue updating all engines and tools

### Requirement: Environment & PATH Tab

Inside the active **Engine Page**, `Environment & PATH` SHALL adapt to the selected engine (`php`, `go`, or `node`), displaying Windows compatibility, junction & `PathEntry` wiring, `PathStatus.envVars` (`GOROOT`, detected `GOPATH`, and optional read-only `NODE_OPTIONS`/`NPM_CONFIG_PREFIX` for Node), exact-directory precedence rows (`pathEntry || currentLink`), `Configure User PATH` / `Remove from User PATH` buttons (`engineFixPath` / `engineRemovePath`), and an engine-aware CLI Cheat Sheet.

#### Scenario: Configure or Remove User PATH From Environment Tab

- **WHEN** the user clicks `Configure User PATH` or `Remove from User PATH` on the active Engine Page (`php`, `go`, or `node`)
- **THEN** the UI calls `window.api.engineFixPath(activeEngineId)` or `window.api.engineRemovePath(activeEngineId)`, updates engine `pathStatus`, refreshes the Engine Header PATH pill and escaped precedence list, and displays a toast notification

#### Scenario: Go Environment Tab Renders PathEntry, GOROOT, Detected GOPATH and Exact Precedence

- **WHEN** `Environment & PATH` renders for `engine:go`
- **THEN** it displays both `CurrentLink` (`engines/go/current`) and `PathEntry` (`engines/go/current/bin`), renders `pathStatus.envVars` entries showing `GOROOT` (`Configured` / `Not Configured`) and detected `GOPATH`, and tags `activeLocations` rows as `Managed by YAWPS` when the executable's directory matches `pathEntry || currentLink` case-insensitively (rather than `startsWith(currentLink)`)

#### Scenario: Node Environment Tab Renders Root PATH Wiring and Optional Read-Only Variables

- **WHEN** `Environment & PATH` renders for `engine:node`
- **THEN** it displays `CurrentLink` and `PathEntry` as `engines/node/current`, renders `node.exe` executable precedence, shows optional read-only `NODE_OPTIONS` and `NPM_CONFIG_PREFIX` only when present, and does not display or manage a required Node-specific named environment variable

#### Scenario: Windows Unsupported OS Badge State

- **WHEN** `workspaceState.osInfo.isSupported` is `false`
- **THEN** `#env-os-badge` renders with terracotta danger badge styling (`var(--accent-red-soft)` / `var(--accent-red)` with `2px` `var(--border-color)` border) indicating an unsupported Windows version

#### Scenario: Updated Multi-Engine CLI Cheat Sheet

- **WHEN** viewing the CLI Commands Cheat Sheet inside `Environment & PATH` for `php`, `go`, or `node`
- **THEN** every displayed command uses the strict multi-engine syntax matching the selected engine (`yawps status`, `yawps <eng> list`, `yawps <eng> install ...`, `yawps <eng> use ...`, `yawps <eng> update`, `yawps <eng> enable` / `disable`, `yawps go config` for Go, `yawps <eng> env fix`, `yawps npm` / `pnpm` / `yarn` / `corepack` / `pkgman status` for Node, `yawps cleanup`, `yawps gui`) with selectable text

## ADDED Requirements

### Requirement: Node Package Managers Tool Page and Manager Selector

Selecting `TOOLS -> Node Package Managers` SHALL render `#view-tool-pkgman` with a persistent `#pkgman-status-card` header, a manager selector for npm/pnpm/Yarn, manager variant/source/capability badges, `Packages`, `Settings`, and `Environment & Cache` sub-tabs using existing sub-tab styles, and `#pkgman-console-drawer` fed only by `tool-log` events for the selected manager.

#### Scenario: pkgman Sidebar Entry, Header and Manager Selector

- **WHEN** the user clicks `TOOLS -> Node Package Managers`
- **THEN** `#view-tool-pkgman` activates, `#pkgman-status-card` shows Node dependency/version/ABI and each manager's availability, variant, source, executable, prefix/home, `globalBinPathState`, stale YAWPS-owned entries, cache, package counts, and drift, and `#pkgman-manager-selector` switches the active manager

#### Scenario: npm Manager Pane Implements the Specified Behavior

- **WHEN** npm is selected in `#pkgman-manager-selector`
- **THEN** the `Packages`, `Settings`, and `Environment & Cache` panes use npm's effective prefix, curated `.npmrc`, raw entries, `npm ls -g --json --depth=0`, `npm outdated -g --json` (exit `1` as data), cache, global bin/ownership, drift, and cleanup behavior

#### Scenario: pnpm Manager Pane Exposes PNPM_HOME, Store and Warnings

- **WHEN** pnpm is selected
- **THEN** the panes show `PNPM_HOME` as a home directory, `pnpm bin -g` as the PATH entry, the pnpm store, read-only `config.yaml` from `pnpm config list --json`, shared `.npmrc` curated keys, build-approval guidance, and the `pnpm runtime` Node-authority warning

#### Scenario: Yarn Manager Pane Adapts to Classic or Modern

- **WHEN** Yarn is selected and the detected major is Classic versus Modern
- **THEN** Classic shows global packages, read-only `.yarnrc`, cache (`yarn cache clean`/`yarn cache dir`), global bin/PATH controls, and `yarn global upgrade` guidance because outdated is unsupported, while Modern shows a project-local notice, read-only `.yarnrc.yml` (raw lines/top-level keys), Corepack version/shims, cache (`yarn cache clean`/`yarn config get cacheFolder`), and `yarn dlx` guidance with global mutations/repair disabled

#### Scenario: Packages Pane Is Capability-Driven and Reserved-Name Guarded

- **WHEN** the user opens `Packages`, clicks a preset, or enters a package name
- **THEN** preset chips are manager-independent (`typescript`, `ts-node`, `eslint`, `prettier`, `nodemon`, `serve`, `tsx`, `vitest`), `Check Updates` appears only where `outdatedCheck` is true (with guidance otherwise), repair is labeled `Rebuild All` for npm and `Reinstall All` for pnpm/Yarn Classic with none for Yarn Modern, and reserved names (`npm`, `pnpm`, `yarn`, `yarnpkg`, `corepack`, including scoped/version forms) are rejected with Node/Corepack provisioning guidance
- **AND** reserved installed packages remain visible but cannot be selected for update/remove, bulk select excludes them, bulk update/repair/purge reports them as skipped with `name — <code label>`, and mixed removal processes non-reserved entries while skipping reserved ones

#### Scenario: Manager Console Captures Only the Selected Manager

- **WHEN** npm, pnpm, Yarn, or Corepack operations emit `tool-log` events
- **THEN** `#pkgman-console-drawer` opens with its spinner and appends only lines whose `data.toolId` matches the active manager or `corepack`, without leaking into Composer or Go Tools consoles

### Requirement: Node Package Manager Settings, Drift, Corepack, Conflicts and Cleanup

The pkgman view SHALL expose per-manager settings with masked secrets and read-only manager configs, a per-manager ABI drift banner with capability-driven repair labels, a Corepack card for install/enable/set-version/shims, Yarn Modern project-local guidance, manager conflict warnings, PATH ownership confirmation, and a cleanup modal with keep-shims, with all dynamic values escaped and no external CDN.

#### Scenario: Per-Manager Settings and Masking

- **WHEN** the user opens `Settings` for npm, pnpm, or Yarn
- **THEN** npm curated `.npmrc` keys remain editable with raw read-only entries, pnpm shows shared `.npmrc` curated keys plus read-only `config.yaml`, Yarn Classic/Modern configs are read-only (`.yarnrc.yml` as raw lines/top-level keys), and `_auth`, `_authToken`, `_password`, and credential URLs are masked

#### Scenario: Per-Manager ABI Drift Banner

- **WHEN** the selected manager reports `drift.hasDrift` and is not dismissed
- **THEN** `#pkgman-drift-banner` shows the previous/current Node ABI/version and affected package count, and offers capability-driven repair labels: `Rebuild All` for npm, `Reinstall All` for pnpm/Yarn Classic, `Update All` where supported, and no global repair for Yarn Modern

#### Scenario: Corepack Card

- **WHEN** the user views `Environment & Cache` or the pkgman header
- **THEN** a `#pkgman-corepack-card` shows Corepack availability/source/version (`bundled`, `npm`, `path`, or `missing`), `COREPACK_HOME`, YAWPS shims directory, shim PATH state, typed managed-manager entries (`id`, `version`, `provisioned`, `available`, `source`, `reason` including `corepack-disabled`), and actions for `install` (bootstrap/validate), `enable`, `disable`, `set-version`/Provision, and cache clean, with an Enable prompt when shims are not enabled and a distinct “Not provisioned” vs “Unavailable” state

#### Scenario: Yarn Modern Project-Local Notice

- **WHEN** Yarn Modern is selected
- **THEN** `#pkgman-yarn-modern-notice` explains that Yarn 2+ installs dependencies inside the project, that project `packageManager` pins affect user shells through Corepack shims but not YAWPS-invoked commands, that YAWPS does not edit `package.json`/`.yarnrc.yml`/lockfiles, and that `yarn dlx` is the supported one-off executable path

#### Scenario: Manager Conflict Warning

- **WHEN** a Corepack shim and an npm-global pnpm or Yarn executable both resolve
- **THEN** `#pkgman-conflict-banner` shows the resolved executable and shadowed paths, warns the user, and does not auto-remove either installation

#### Scenario: PATH Ownership Confirmation

- **WHEN** the user disables a manager PATH entry that YAWPS did not add
- **THEN** the UI explains that the entry is pre-existing, opens the Brutalist confirmation modal, and on confirmation calls the toggle with `force: true`; cancelling leaves PATH unchanged. YAWPS-owned entries are disabled without the modal.

#### Scenario: Cleanup Modal Defaults to Safe Options

- **WHEN** the user opens `#modal-pkgman-cleanup` and confirms
- **THEN** the modal presents `--keep-path`, `Keep Corepack Shims`, `--clean-cache`, and `--purge-packages` options with YAWPS-owned manager PATH removal (current plus stale owned entries) and YAWPS-owned Corepack shim removal enabled by default, never removes pre-existing PATH entries (reports them as preserved), and invokes `PkgmanCleanup` for the selected manager without calling browser `window.confirm()`
- **AND** when Yarn Modern is selected, the modal is guidance-only with no PATH/cache/package/shim controls, and directs users to `yarn dlx` for one-off tools and the Corepack card/`PkgmanCorepackAction("disable")` for shim removal
- **AND** purge results show reserved packages in the skipped list with code `reserved-package`
- **AND** after cleanup, the GUI displays `CleanupResult.Warnings` (for example preserved pre-existing PATH entries) without changing the existing cleanup flags

#### Scenario: Dynamic Values Are Escaped and No External CDN Loads

- **WHEN** the renderer displays manager names, versions, paths, settings, package metadata, conflicts, or error text
- **THEN** every value passes through `escapeHtml()` before insertion, external links are limited to validated `http`/`https` URLs, and no stylesheet, font, script, or image loads from an external CDN

#### Scenario: Manager Events Reuse Existing Channels

- **WHEN** npm, pnpm, Yarn, or Corepack operations run
- **THEN** each emits `tool-log` with `toolId` set to `npm`, `pnpm`, `yarn`, or `corepack` respectively, with no new event channel and no cross-manager log leakage
