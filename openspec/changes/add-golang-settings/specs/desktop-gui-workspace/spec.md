# Spec Delta

## MODIFIED Requirements

### Requirement: Installed Versions and Download & Install Tabs

The shared **Engine Page** SHALL dynamically drive its header (active version, quick-switch `<select>`, clickable PATH pill, Workstation Enable/Disable switch), capability-gated sub-tabs (`summary.capabilities`), `Installed` cards, and `Download` release filters for the selected engine (`php` or `go`), escaping all dynamic metadata and handling canonical `UpdateResult` payloads.

#### Scenario: Capability-Gated Sub-Tabs Adapt Between PHP and Go

- **WHEN** the user switches between `ENGINES -> PHP` (capabilities `["installed", "download", "extensions", "directives", "env"]`) and `ENGINES -> Go` (capabilities `["installed", "download", "go-settings", "env"]`)
- **THEN** the Engine Page shows `Installed`, `Download`, `Extensions`, `PHP Settings`, and `Environment & PATH` for `php`, and shows `Installed`, `Download`, `Go Settings`, and `Environment & PATH` for `go` (hiding PHP-only tabs while reserving sub-tab expansion for future `go-tools`)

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
- **THEN** every displayed command uses the strict multi-engine syntax matching the selected engine (`yawps status`, `yawps <eng> list`, `yawps <eng> install ...`, `yawps <eng> use ...`, `yawps <eng> update`, `yawps <eng> enable` / `disable`, `yawps go config`, `yawps <eng> env fix`, `yawps cleanup`, `yawps gui`) with selectable text

## ADDED Requirements

### Requirement: Go Settings Sub-Tab and Read-Only go env Inspector

Inside the active **Engine Page** when `ENGINES -> Go` is selected, `#tab-go-settings` (`data-cap="go-settings"`) SHALL render `GOENV` file metadata, an active/enabled Go gate notice, 7 curated cards with presets, OS override warnings with confirmation-gated `HKCU` migration, and a collapsible searchable read-only `All go env` inspector while keeping `TOOLS -> Composer` untouched.

#### Scenario: Inactive or Disabled Go Toolchain Shows Dependency Notice

- **WHEN** the user opens `ENGINES -> Go -> Go Settings` while Go is disabled or has no installed active version (`dependencySatisfied === false`)
- **THEN** a Brutalist dependency banner explains that Go Settings require an active enabled Go version and disables `Save Settings` and mutation controls

#### Scenario: Seven Curated Cards Support Presets, 3-State CGO and Per-Field Reset

- **WHEN** Go Settings loads an active Go snapshot
- **THEN** it displays `GOPATH`, `GOBIN`, `GOMODCACHE`, `GOPROXY`, `GOPRIVATE`, `CGO_ENABLED` (`Auto (Default)` | `Enabled (1)` | `Disabled (0)`), and `GOTOOLCHAIN` (with `local` and `auto` presets), allows opening `GOPATH`/`GOMODCACHE`/`GOENV` folders via `openFolder()`, saves non-overridden edits via `goSetSettings()`, and resets individual keys via `goUnsetSettings([key])`

#### Scenario: Overridden Card Shows Non-Destructive Warning and Opt-In HKCU Migrate Action

- **WHEN** a curated key has an active Windows OS override (`user`, `system`, or `session`)
- **THEN** the card displays an override badge (`Overridden by User Env (HKCU)`, `Overridden by System Env (HKLM)`, or `Overridden in Session`) and skips silently mutating OS registry on `Save Settings`
- **AND** when `overrideScope === "user"` and `hasSystemOverride === false`, clicking `Migrate to go/env` opens `#modal-confirm` before invoking `goMigrateUserEnvOverride({ key, value })` and refreshing the UI

#### Scenario: Collapsible Searchable Read-Only All go env Inspector Escapes Values

- **WHEN** the user expands the `All go env Variables` inspector, enters a search filter, or toggles `Changed only`
- **THEN** the inspector filters `snapshot.entries` dynamically, highlights `changed` keys, and escapes all key names, scopes, and values through `escapeHtml()` before DOM insertion
