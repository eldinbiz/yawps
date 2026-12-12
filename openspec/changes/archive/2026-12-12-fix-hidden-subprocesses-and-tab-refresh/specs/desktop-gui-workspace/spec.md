# Spec Delta

## MODIFIED Requirements

### Requirement: Installed Versions and Download & Install Tabs

The shared **Engine Page** SHALL dynamically drive its header (active version, quick-switch `<select>`, clickable PATH pill, Workstation Enable/Disable switch), capability-gated sub-tabs (`summary.capabilities`), engine-scoped `Installed` tab refreshes, deduplicated install-completion refreshes, `Installed` cards, and `Download` release filters for the selected engine (`php` or `go`), escaping all dynamic metadata and handling canonical `UpdateResult` payloads.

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
- **THEN** the button disables (`"Installing..."`), invokes `window.api.engineInstall(activeEngineId, { release })`, performs a single deduplicated workspace refresh, updates remote cards on completion, shows a success toast, and activates the engine's `Installed` sub-tab (`skipRefresh: true`) without issuing redundant workspace refreshes

#### Scenario: Uninstall Confirmation Modal Flow

- **WHEN** the user clicks `Uninstall` on an installed card for the active engine (`php` or `go`)
- **THEN** `#modal-uninstall` opens with Brutalist `3px` borders, terracotta danger header, engine-appropriate warning text (without referencing `php.ini` for non-PHP engines), and `#modal-uninstall-active-warning` if `item.isActive` is true, and confirming invokes `window.api.engineUninstall(activeEngineId, { versionId, cleanCache })`, refreshes state/lists, and shows the uninstall toast

#### Scenario: Non-Composer Cards Escape Dynamic Strings

- **WHEN** `renderInstalledList()` or `renderRemoteList()` renders version metadata, folder IDs, paths, compiler tags, or release error states
- **THEN** all dynamic fields pass through `escapeHtml()` before DOM insertion so malformed metadata cannot inject HTML

#### Scenario: Runtime Parity — Post-Update Toast and Unescaped Card HTML

- **WHEN** `handleUpdateVersion` runs after clicking `Update` on a version card or non-Composer cards render
- **THEN** `handleUpdateVersion` awaits `window.api.engineUpdate(activeEngineId, item.id)`, evaluates canonical `res.updated` and `res.newVersion`, displays `"Updated to <Engine> <newVersion>"`, refreshes workspace state and updates, and sanitizes all card HTML via `escapeHtml()`

#### Scenario: Installed Sub-Tab Uses Engine-Scoped Refresh Without Polling Composer

- **WHEN** the user clicks the `Installed` sub-tab (`tab-installed`) on the PHP or Go Engine Page or switches between `ENGINES -> PHP` and `ENGINES -> Go` in the sidebar once workspace state is loaded
- **THEN** `switchEngineSubTab('tab-installed')` invokes `refreshEngineState(activeEngineId)` (`window.api.engineGetState(activeEngineId)`) instead of `window.api.getWorkspaceState()`
- **AND** it updates `appState.engineStates[engineId]`, the matching `appState.workspace.engines` summary, workspace health engine counters, sidebar, Engine Header, installed list, and version dropdowns without polling Composer or unrelated engines

#### Scenario: Full Workspace Refresh Coalesces Concurrent Calls and Covers Cross-Workspace Actions

- **WHEN** multiple callers invoke `refreshWorkspaceState()` concurrently (such as `install-progress` completion coinciding with post-install UI refresh), or when startup, top-bar `Refresh`, migration retry, or cross-workspace mutations run
- **THEN** concurrent `refreshWorkspaceState()` calls share a single in-flight `window.api.getWorkspaceState()` request while full workspace refreshes continue updating all engines and tools
