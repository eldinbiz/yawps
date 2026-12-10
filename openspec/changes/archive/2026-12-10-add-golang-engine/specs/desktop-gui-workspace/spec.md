# Spec Delta

## MODIFIED Requirements

### Requirement: Sidebar Navigation, Persistent Status Header, Progress Banner and Toasts

The workspace SHALL render a dynamic `250px` Split Vertical Rail (`ENGINES`: `PHP`, `Go`, and any registered engine; `TOOLS`: `Composer`; footer `v0.2 (Windows x64)` + `Open YAWPS Folder`), a strictly global `68px` Top Bar (workspace health indicator, `#btn-theme-toggle`, Refresh), a migration-warning banner, `#progress-banner`, and `#toast`.

#### Scenario: Global Top Bar Remains Strictly Engine-Agnostic

- **WHEN** the user switches between `ENGINES -> PHP`, `ENGINES -> Go`, and `TOOLS -> Composer` in the sidebar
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

- **WHEN** the active engine (`php` or `go`) has `pathStatus.isInUserPath === false` and the user clicks the Engine Header PATH pill (`Not in PATH (Click to Fix)`)
- **THEN** the UI calls `window.api.engineFixPath(activeEngineId)`, refreshes workspace/engine state, updates the pill to Sage success `In User PATH`, clears `onclick` and `cursor: pointer`, and shows a confirmation toast

#### Scenario: Rapid Consecutive Toasts Respect Latest Timer

- **WHEN** `showToast()` is called multiple times within `3200ms`
- **THEN** each call clears any pending hide timer before scheduling a fresh `3200ms` dismiss timeout and applies semantic Neo-Raw Hybrid styling for standard vs error notices

#### Scenario: Progress Banner Auto-Refreshes on Completion

- **WHEN** an `install-progress`, `update-progress`, or `tool-progress` event arrives with `stage === 'completed'` or `percent >= 100`
- **THEN** `#progress-banner` displays the `22px` striped pill track at `100%`, triggers `refreshWorkspaceState()` and `renderRemoteList()`, and hides after `2500ms`

#### Scenario: Shell Controls and Runtime UI Quirks

- **WHEN** interacting with the dynamic `ENGINES` (`PHP`, `Go`) and `TOOLS` (`Composer`) sidebar (`v0.2 (Windows x64)` footer) and global top bar
- **THEN** clicking `Open YAWPS Folder` invokes `window.api.openFolder()` with no path argument (opening `<baseDir>`), sidebar items render dynamically from `workspaceState.engines` and `workspaceState.tools` with `Composer` remaining under `TOOLS`, and clicking `Go` switches the active Engine Page to `engine:go`

### Requirement: Installed Versions and Download & Install Tabs

The shared **Engine Page** SHALL dynamically drive its header (active version, quick-switch `<select>`, clickable PATH pill, Workstation Enable/Disable switch), capability-gated sub-tabs (`summary.capabilities`), `Installed` cards, and `Download` release filters for the selected engine (`php` or `go`), escaping all dynamic metadata and handling canonical `UpdateResult` payloads.

#### Scenario: Capability-Gated Sub-Tabs Adapt Between PHP and Go

- **WHEN** the user switches between `ENGINES -> PHP` (capabilities `["installed", "download", "extensions", "directives", "env"]`) and `ENGINES -> Go` (capabilities `["installed", "download", "env"]`)
- **THEN** the Engine Page shows `Installed`, `Download`, `Extensions`, `PHP Settings`, and `Environment & PATH` for `php`, and shows `Installed`, `Download`, and `Environment & PATH` for `go` (hiding PHP-only tabs and leaving sub-tab registration extensible for future `go-settings` and `go-tools` capabilities)

#### Scenario: Engine Header Controls Active Switching, PATH Fix and Workstation Enable Toggle

- **WHEN** the user interacts with the active Engine Header (`quick-switch`, `path-status-pill`, or `enable-toggle`) for `php` or `go`
- **THEN** switching updates `engines/<id>/current` via `engineSwitch(activeEngineId, id)`, clicking an unconfigured PATH pill invokes `engineFixPath(activeEngineId)`, and toggling the enable switch invokes `engineSetEnabled(activeEngineId, enabled)` to wire or cleanly unlink PATH/junction/env-vars without deleting installed versions

#### Scenario: Installed Cards Adapt Metadata for Non-PHP Engines

- **WHEN** `renderInstalledList()` renders installed `Go` versions vs `PHP` versions
- **THEN** `Go` cards display `Go <version>`, stability/arch badges, folder ID, and `Executable` (`go.exe`) without PHP-only `php.ini` labels or `Extensions` buttons, while `PHP` cards retain `Config: php.ini` and `Extensions`

#### Scenario: Go Download Filters Support Channel, Arch, Search and Compact Branch Filter

- **WHEN** the user opens `ENGINES -> Go -> Download`
- **THEN** the UI shows Go-specific channel toggles (`Stable` default vs `All (incl. RC & Beta)`), architecture toggles (`amd64`, `386`, `arm64`), and compact branch/search filtering suitable for `go.dev/dl/?mode=json&include=all`, while `ENGINES -> PHP -> Download` retains `NTS`/`TS`, `x64`/`x86`, and branch chips

#### Scenario: One-Click Install Transitions to Installed Versions Tab

- **WHEN** the user clicks `Download & Install` on a remote release card for the active engine (`php` or `go`)
- **THEN** the button disables (`"Installing..."`), invokes `window.api.engineInstall(activeEngineId, { release })`, refreshes workspace state and remote cards on completion, shows a success toast, and activates the engine's `Installed` sub-tab

#### Scenario: Uninstall Confirmation Modal Flow

- **WHEN** the user clicks `Uninstall` on an installed card for the active engine (`php` or `go`)
- **THEN** `#modal-uninstall` opens with Brutalist `3px` borders, terracotta danger header, engine-appropriate warning text (without referencing `php.ini` for non-PHP engines), and `#modal-uninstall-active-warning` if `item.isActive` is true, and confirming invokes `window.api.engineUninstall(activeEngineId, { versionId, cleanCache })`, refreshes state/lists, and shows the uninstall toast

#### Scenario: Non-Composer Cards Escape Dynamic Strings

- **WHEN** `renderInstalledList()` or `renderRemoteList()` renders version metadata, folder IDs, paths, compiler tags, or release error states
- **THEN** all dynamic fields pass through `escapeHtml()` before DOM insertion so malformed metadata cannot inject HTML

#### Scenario: Runtime Parity — Post-Update Toast and Unescaped Card HTML

- **WHEN** `handleUpdateVersion` runs after clicking `Update` on a version card or non-Composer cards render
- **THEN** `handleUpdateVersion` awaits `window.api.engineUpdate(activeEngineId, item.id)`, evaluates canonical `res.updated` and `res.newVersion`, displays `"Updated to <Engine> <newVersion>"`, refreshes workspace state and updates, and sanitizes all card HTML via `escapeHtml()`

### Requirement: Environment & PATH Tab

Inside the active **Engine Page**, `Environment & PATH` SHALL adapt to the selected engine (`php` or `go`), displaying Windows compatibility, junction & `PathEntry` wiring, `PathStatus.envVars` (`GOROOT`, detected `GOPATH`), exact-directory precedence rows (`pathEntry || currentLink`), `Configure User PATH` / `Remove from User PATH` buttons (`engineFixPath` / `engineRemovePath`), and an engine-aware multi-engine CLI Cheat Sheet.

#### Scenario: Configure or Remove User PATH From Environment Tab

- **WHEN** the user clicks `Configure User PATH` or `Remove from User PATH` on the active Engine Page (`php` or `go`)
- **THEN** the UI calls `window.api.engineFixPath(activeEngineId)` or `window.api.engineRemovePath(activeEngineId)`, updates engine `pathStatus`, refreshes the Engine Header PATH pill and escaped precedence list, and displays a toast notification

#### Scenario: Go Environment Tab Renders PathEntry, GOROOT, Detected GOPATH and Exact Precedence

- **WHEN** `Environment & PATH` renders for `engine:go`
- **THEN** it displays both `CurrentLink` (`engines/go/current`) and `PathEntry` (`engines/go/current/bin`), renders `pathStatus.envVars` entries showing `GOROOT` (`Configured` / `Not Configured`) and detected `GOPATH`, and tags `activeLocations` rows as `Managed by YAWPS` when the executable's directory matches `pathEntry || currentLink` case-insensitively (rather than `startsWith(currentLink)`)

#### Scenario: Windows Unsupported OS Badge State

- **WHEN** `workspaceState.osInfo.isSupported` is `false`
- **THEN** `#env-os-badge` renders with terracotta danger badge styling (`var(--accent-red-soft)` / `var(--accent-red)` with `2px` `var(--border-color)` border) indicating an unsupported Windows version

#### Scenario: Updated Multi-Engine CLI Cheat Sheet

- **WHEN** viewing the CLI Commands Cheat Sheet inside `Environment & PATH` for `php` or `go`
- **THEN** every displayed command uses the strict multi-engine syntax matching the selected engine (`yawps status`, `yawps <eng> list`, `yawps <eng> install ...`, `yawps <eng> use ...`, `yawps <eng> update`, `yawps <eng> enable` / `disable`, `yawps <eng> env fix`, `yawps cleanup`, `yawps gui`) with selectable text
