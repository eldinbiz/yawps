# Desktop GUI Workspace Specification

## Purpose

Provide the shared dark-slate Fluent desktop workspace across Go/Wails WebView2 and Electron BrowserWindow, comprising the `250px` 6-tab sidebar, persistent top status bar, progress banner, toast notifications, 6 operational tabs, live Composer output drawer, and confirmation modals.

## Requirements

### Requirement: Desktop Window Chrome, Theme Tokens and External Links

The Go/Wails desktop shell SHALL render a `1100x780` window (`minWidth: 900`, `minHeight: 640`) titled `"YAWPS - YAWPS Ain't a Windows PHP-only Switcher"` hosting `src/gui/renderer/index.html` with Neo-Raw Hybrid Light/Dark tokens, bundled SIL OFL 1.1 `.woff2` fonts, inline SVGs, scoped `user-select`, and Wails external URL opening.

#### Scenario: Offline Assets Render Without External CDN Requests

- **WHEN** the desktop window launches on a Windows 10/11 host with no internet connectivity
- **THEN** all Light (`#f5f2eb`, `#e8e3d9`, `#faf8f3`, `#2a292b`, `#e6cc5c`, `#5c501b`, `#6d56a6`, `#3b8c6e`, `#c99642`, `#4d8ba6`, `#a63d3d`) and Dark (`#18171a`, `#2b292f`, `#252328`, `#e6e1d6`, `#6e685d`, `#0a090b`, `#c9b04a`, `#d6be5a`, `#7b63b5`, `#4fa37f`, `#c96a6a`) CSS tokens, bundled `.woff2` font faces (`Space Grotesk`, `Public Sans`, `JetBrains Mono` with embedded `LICENSES.txt`), and inline SVG icons load from embedded local assets without external network requests

#### Scenario: Copyable Code, Paths and Console Logs

- **WHEN** the user drags to select text inside a version folder path, `php.ini` path, CLI cheat-sheet command, or `#composer-console-output`
- **THEN** text selection succeeds for copy/paste while buttons, navigation rails, badges, and toggle labels remain non-selectable UI chrome

#### Scenario: Electron Opens External Packagist URL in System Browser

- **WHEN** the Electron shell is retired and a user clicks `Packagist` on a Composer global package row (`vendor/package`, e.g. `laravel/installer`)
- **THEN** the renderer encodes path segments individually (`encodeURIComponent` per segment, preserving `/`) and invokes `window.api.openExternalUrl('https://packagist.org/packages/laravel/installer')` so Go/Wails opens the URL via `runtime.BrowserOpenURL`

#### Scenario: Window Initializes State and Loads Remote Catalog

- **WHEN** `DOMContentLoaded` fires in the desktop renderer
- **THEN** the SPA initializes theme state, binds navigation, UI listeners, and resilient progress/log streams, awaits `window.api.getWorkspaceState()`, selects the primary engine view (`php`), and asynchronously invokes `engineFetchReleases('php')` followed by `engineCheckUpdates('php')`

#### Scenario: Runtime Parity — Window Title, Asset Embedding and Wails External Links

- **WHEN** launching the desktop shell in the single Go/Wails runtime (`main.go`, `wails.json`)
- **THEN** Go/Wails initializes `#f5f2eb` `BackgroundColour` with `Windows.Theme: windows.SystemDefault`, sets title `"YAWPS - YAWPS Ain't a Windows PHP-only Switcher"`, embeds `src/gui/renderer`, and delegates `http:`/`https:` links via `App.OpenExternalURL` (`runtime.BrowserOpenURL`) with Node/Electron retired

### Requirement: Sidebar Navigation, Persistent Status Header, Progress Banner and Toasts

The workspace SHALL render a dynamic `250px` Split Vertical Rail (`ENGINES`: `PHP`; `TOOLS`: `Composer`; footer `v0.2 (Windows x64)` + `Open YAWPS Folder`), a strictly global `68px` Top Bar (workspace health indicator, `#btn-theme-toggle`, Refresh), a migration-warning banner, `#progress-banner`, and `#toast`.

#### Scenario: Global Top Bar Remains Strictly Engine-Agnostic

- **WHEN** the user switches between `ENGINES -> PHP` and `TOOLS -> Composer` in the sidebar
- **THEN** the `68px` global Top Bar displays only global workspace status (`WorkspaceHealth`), `#btn-theme-toggle`, and `#btn-refresh`, while per-engine active version, quick-switch `<select>`, PATH pill, and Enable/Disable switch render inside the selected Engine Page header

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

- **WHEN** PHP's `pathStatus.isInUserPath` is `false` and the user clicks the PHP Engine Header PATH pill (`Not in PATH (Click to Fix)`)
- **THEN** the UI calls `window.api.engineFixPath('php')`, refreshes workspace/engine state, updates the pill to Sage success `In User PATH`, clears `onclick` and `cursor: pointer`, and shows a confirmation toast

#### Scenario: Rapid Consecutive Toasts Respect Latest Timer

- **WHEN** `showToast()` is called multiple times within `3200ms`
- **THEN** each call clears any pending hide timer before scheduling a fresh `3200ms` dismiss timeout and applies semantic Neo-Raw Hybrid styling for standard vs error notices

#### Scenario: Progress Banner Auto-Refreshes on Completion

- **WHEN** an `install-progress`, `update-progress`, or `tool-progress` event arrives with `stage === 'completed'` or `percent >= 100`
- **THEN** `#progress-banner` displays the `22px` striped pill track at `100%`, triggers `refreshWorkspaceState()` and `renderRemoteList()`, and hides after `2500ms`

#### Scenario: Shell Controls and Runtime UI Quirks

- **WHEN** interacting with the dynamic `ENGINES` (`PHP`) and `TOOLS` (`Composer`) sidebar (`v0.2 (Windows x64)` footer) and global top bar
- **THEN** clicking `Open YAWPS Folder` invokes `window.api.openFolder()` with no path argument (opening `<baseDir>` rather than `versions/`), and sidebar items render dynamically from `workspaceState.engines` and `workspaceState.tools` (working entries only in Milestone 1)

### Requirement: Installed Versions and Download & Install Tabs

Inside the **PHP Engine Page**, an Engine Header (active PHP version, quick-switch `<select>`, clickable PATH status pill, and Workstation Enable/Disable switch) and 5 horizontal sub-tabs SHALL wrap the `Installed` and `Download` sub-tabs with Neo-Raw Hybrid cards, `x64`/`x86` + `NTS`/`TS` + branch filters, and canonical `UpdateResult` handling.

#### Scenario: Engine Header Controls Active Switching, PATH Fix and Workstation Enable Toggle

- **WHEN** the user interacts with the PHP Engine Header (`#php-quick-switch-select`, `#php-path-status-pill`, or `#php-enable-toggle`)
- **THEN** switching updates `engines/php/current` via `engineSwitch('php', id)`, clicking an unconfigured PATH pill invokes `engineFixPath('php')`, and toggling `#php-enable-toggle` invokes `engineSetEnabled('php', enabled)` to wire or cleanly unlink PHP PATH/junction without deleting installed versions

#### Scenario: One-Click Install Transitions to Installed Versions Tab

- **WHEN** the user clicks `Download & Install` on a remote release card
- **THEN** the button disables (`"Installing..."`), invokes `window.api.engineInstall('php', { release })`, refreshes workspace state and remote cards on completion, shows a success toast, and activates the PHP `Installed` sub-tab

#### Scenario: Uninstall Confirmation Modal Flow

- **WHEN** the user clicks `Uninstall` on an installed card
- **THEN** `#modal-uninstall` opens with Brutalist `3px` borders, terracotta danger header, and `#modal-uninstall-active-warning` if `item.isActive` is true, and confirming invokes `window.api.engineUninstall('php', { versionId, cleanCache })`, refreshes state/lists, and shows the uninstall toast

#### Scenario: Non-Composer Cards Escape Dynamic Strings

- **WHEN** `renderInstalledList()` or `renderRemoteList()` renders version metadata, folder IDs, `configPath`, compiler tags, or release error states
- **THEN** all dynamic fields pass through `escapeHtml()` before DOM insertion so malformed metadata cannot inject HTML

#### Scenario: Runtime Parity — Post-Update Toast and Unescaped Card HTML

- **WHEN** `handleUpdateVersion` runs after clicking `Update` on a PHP version card or non-Composer cards render
- **THEN** `handleUpdateVersion` awaits `window.api.engineUpdate('php', item.id)`, evaluates canonical `res.updated` and `res.newVersion`, displays `"Updated to PHP <newVersion>"`, refreshes workspace state and updates, and sanitizes all card HTML via `escapeHtml()`

### Requirement: Extensions Manager and PHP Settings Tabs

Inside the **PHP Engine Page**, the `Extensions` and `PHP Settings` sub-tabs SHALL operate via `phpGetExtensions`, `phpSetExtensionStatus`, `phpGetDirectives`, and `phpUpdateDirectives` using canonical dotted `php.ini` keys, synchronized target-version dropdowns, and custom timezone preservation.

#### Scenario: Extension Toggle Reverts on Backend Error

- **WHEN** toggling an extension switch triggers `window.api.phpSetExtensionStatus` and the backend rejects
- **THEN** the checkbox state reverts to `!enabled` and an error toast displays

#### Scenario: Standard Web Stack Batch Activation

- **WHEN** the user clicks `Enable Standard Web Stack`
- **THEN** the UI sequentially enables `curl`, `fileinfo`, `gd`, `intl`, `mbstring`, `openssl`, `pdo_mysql`, `pdo_sqlite`, `sqlite3`, and `zip` and reloads the extension list

#### Scenario: Preset Chip Populates Directive Input

- **WHEN** the user clicks the `512M` chip under `memory_limit`
- **THEN** `#input-memory-limit` updates to `"512M"` pending `Save Settings`

#### Scenario: Runtime Parity — Wails Directives Key Mismatch and Dropdown Sync

- **WHEN** loading or saving `PHP Settings` or refreshing version dropdowns after uninstall
- **THEN** `app.js` reads and sends canonical dotted keys (`opcache.enable`, `date.timezone`, etc.) matching Go `PhpGetDirectives` / `PhpUpdateDirectives`, dynamically adds a temporary `<option>` if `date.timezone` is not in the 12 preset choices so custom timezones are preserved, and clears stale `selectedExtVersion` / `selectedDirectivesVersion` if the selected version was uninstalled

### Requirement: Composer Tab, Multi-Select Toolbar, Console Drawer and Removal Modal

When the user selects `TOOLS -> Composer` in the sidebar, the **Composer Tool Page** SHALL render parent-PHP dependency warnings when inactive/disabled, the Brutalist health card, Global Bin PATH toggle, `Require New Global Package` form, tri-state bulk toolbar, dark `#composer-console-drawer`, `#modal-composer-uninstall`, and `#modal-confirm`.

#### Scenario: Composer Tool Warns When Parent PHP Engine Is Inactive or Disabled

- **WHEN** `TOOLS -> Composer` opens while PHP has no active version or `engines.php.enabled === false`
- **THEN** a Brutalist warning banner explains that Composer requires an active enabled PHP engine and disables install/update/require actions while still allowing status inspection or clean removal

#### Scenario: Brutalist Modal Replaces Native Confirm for Package Removal

- **WHEN** a user selects 2 global packages and clicks `Remove Selected (2)` (or clicks `Remove` on a single package row)
- **THEN** the Brutalist `#modal-confirm` dialog opens listing the target package(s) without calling browser `window.confirm()`, and cancelling closes the modal with no backend invocation

#### Scenario: Bulk Package Selection and Streaming Console Removal

- **WHEN** a user selects 2 global packages, clicks `Remove Selected (2)`, and confirms in `#modal-confirm`
- **THEN** `#composer-console-drawer` clears, opens with spinner visible, logs `> composer global remove ... --no-interaction`, streams `tool-log` (`toolId: "composer"`) output lines in `var(--console-fg)` on `var(--console-bg)`, hides the spinner on completion, and refreshes the Composer page

#### Scenario: Clean Composer Removal Modal Submits Five Flags

- **WHEN** the user clicks `Remove Composer`, adjusts checkboxes in `#modal-composer-uninstall`, and clicks `Confirm Clean Removal`
- **THEN** the UI invokes `window.api.composerUninstall({ removeBin, removeFromPath, cleanCache, purgePackages, removeGlobalBinFromPath })` and reloads Composer status

### Requirement: Environment & PATH Tab

Inside the **PHP Engine Page**, `Environment & PATH` SHALL be the 5th horizontal sub-tab displaying Windows compatibility, the `engines/php/current` NTFS junction diagram, escaped `PATH` `php.exe` precedence rows, `Configure User PATH` / `Remove from User PATH` buttons (`engineFixPath` / `engineRemovePath`), and the strict multi-engine CLI Cheat Sheet.

#### Scenario: Configure or Remove User PATH From Environment Tab

- **WHEN** the user clicks `Configure User PATH` or `Remove from User PATH`
- **THEN** the UI calls `window.api.engineFixPath('php')` or `window.api.engineRemovePath('php')`, updates engine `pathStatus`, refreshes the PHP Engine Header PATH pill and escaped precedence list, and displays a toast notification

#### Scenario: Windows Unsupported OS Badge State

- **WHEN** `workspaceState.osInfo.isSupported` is `false`
- **THEN** `#env-os-badge` renders with terracotta danger badge styling (`var(--accent-red-soft)` / `var(--accent-red)` with `2px` `var(--border-color)` border) indicating an unsupported Windows version

#### Scenario: Updated Multi-Engine CLI Cheat Sheet

- **WHEN** viewing the CLI Commands Cheat Sheet inside `Environment & PATH`
- **THEN** every displayed command uses the strict multi-engine syntax (`yawps status`, `yawps php list`, `yawps php install 8.3`, `yawps php use 8.3`, `yawps php update`, `yawps php enable` / `disable`, `yawps php ext list`, `yawps php env fix`, `yawps composer status`, `yawps cleanup`, `yawps gui`) with selectable text
