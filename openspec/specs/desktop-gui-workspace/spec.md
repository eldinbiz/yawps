# Desktop GUI Workspace Specification

## Purpose

Provide the shared dark-slate Fluent desktop workspace across Go/Wails WebView2 and Electron BrowserWindow, comprising the `250px` 6-tab sidebar, persistent top status bar, progress banner, toast notifications, 6 operational tabs, live Composer output drawer, and confirmation modals.

## Requirements

### Requirement: Desktop Window Chrome, Theme Tokens and External Links

The desktop shell SHALL render a `1100x780` window (`minWidth: 900`, `minHeight: 640`) hosting `src/gui/renderer/index.html` with dual-theme Neo-Raw Hybrid Light and Dark CSS tokens, bundled SIL OFL 1.1 `.woff2` fonts, inline SVGs, and scoped `user-select`.

#### Scenario: Offline Assets Render Without External CDN Requests

- **WHEN** the desktop window launches on a Windows 10/11 host with no internet connectivity
- **THEN** all Light (`#f5f2eb`, `#e8e3d9`, `#faf8f3`, `#2a292b`, `#e6cc5c`, `#5c501b`, `#6d56a6`, `#3b8c6e`, `#c99642`, `#4d8ba6`, `#a63d3d`) and Dark (`#18171a`, `#2b292f`, `#252328`, `#e6e1d6`, `#6e685d`, `#0a090b`, `#c9b04a`, `#d6be5a`, `#7b63b5`, `#4fa37f`, `#c96a6a`) CSS tokens, bundled `.woff2` font faces (`Space Grotesk`, `Public Sans`, `JetBrains Mono` with embedded `LICENSES.txt`), and inline SVG icons load from embedded local assets without external network requests

#### Scenario: Copyable Code, Paths and Console Logs

- **WHEN** the user drags to select text inside a version folder path, `php.ini` path, CLI cheat-sheet command, or `#composer-console-output`
- **THEN** text selection succeeds for copy/paste while buttons, navigation rails, badges, and toggle labels remain non-selectable UI chrome

#### Scenario: Electron Opens External Packagist URL in System Browser

- **WHEN** a user clicks `Packagist` on a Composer global package row in Electron (`window.open('https://packagist.org/packages/' + encodeURIComponent(pkg.name), '_blank')`)
- **THEN** `setWindowOpenHandler` intercepts the `https:` URL, opens it with `shell.openExternal`, and denies creating a child Electron window (returning `{ action: 'allow' }` for non-HTTP schemes)

#### Scenario: Window Initializes State and Loads Remote Catalog

- **WHEN** `DOMContentLoaded` fires in the desktop renderer
- **THEN** the SPA initializes theme state, binds navigation, UI listeners, and progress/log streams, awaits `window.api.getState()`, and asynchronously invokes `fetchRemoteReleases()` followed by `checkUpdates()`

#### Scenario: Runtime Parity — Window Title, Asset Embedding and Wails External Links

- **WHEN** comparing Go/Wails (`main.go`, `wails.json`) and Electron (`src/gui/main.js`) window shells
- **THEN** Go/Wails initializes `#f5f2eb` `BackgroundColour` with `Windows.Theme: windows.SystemDefault`, sets title `"YAWPS - Yet Another Windows PHP Switcher"`, embeds `src/gui/renderer` (`WebviewIsTransparent: false`), and lacks an external browser `window.open` interceptor
- **AND** Electron initializes `backgroundColor` from `nativeTheme.shouldUseDarkColors` (`'#18171a'` dark or `'#f5f2eb'` light), sets window title `'Win PHP Switcher'` (despite `<title>` in `index.html`), sets `autoHideMenuBar: true`, defers `show()` until `ready-to-show`, and configures `nodeIntegration: false` + `contextIsolation: true`

### Requirement: Sidebar Navigation, Persistent Status Header, Progress Banner and Toasts

The workspace SHALL render a `250px` 6-tab Split Vertical Rail (`var(--accent-primary)` active left bar, `3px` `var(--border-color)` strokes, hard offset shadows via `var(--shadow-color)`), a `68px` top status bar including `#btn-theme-toggle` (a 2-state Light/Dark switch initialized from OS `prefers-color-scheme`), a striped animated `#progress-banner` auto-hiding `2500ms` after completion, and a bottom-right `#toast` card cancelling prior `3200ms` hide timers.

#### Scenario: First-Run Theme Defaults to OS System Setting

- **WHEN** the desktop renderer initializes with no prior `'yawps-theme'` entry in `localStorage`
- **THEN** the UI evaluates `window.matchMedia('(prefers-color-scheme: dark)').matches` before paint to set `document.documentElement.dataset.theme` to `'dark'` or `'light'` and renders `#btn-theme-toggle` matching the active mode

#### Scenario: Header 2-State Theme Toggle Flips Light and Dark Modes

- **WHEN** the user clicks `#btn-theme-toggle` in `.top-bar-controls`
- **THEN** the UI flips between `'light'` (`Neo-Raw Hybrid`) and `'dark'` (`Neo-Raw Hybrid (Dark)`), updates `document.documentElement.dataset.theme`, saves `'light'` or `'dark'` to `localStorage` (`yawps-theme`), updates the toggle icon, label, `aria-pressed` state, `<select>` dropdown chevron stroke, and applies matching surface, ink, border, hard-shadow, and console tokens immediately without reload

#### Scenario: Unset Preference Tracks Live OS Theme Changes

- **WHEN** no manual theme choice has been saved in `localStorage` (`yawps-theme`) and `window.matchMedia('(prefers-color-scheme: dark)')` emits a `change` event
- **THEN** the renderer updates `document.documentElement.dataset.theme` and `#btn-theme-toggle` to match the new OS color scheme without overwriting `'yawps-theme'` in `localStorage`

#### Scenario: Clickable PATH Warning Pill Fixes User PATH

- **WHEN** `appState.pathStatus.isInUserPath` is `false` and the user clicks `#path-status-pill` (`Not in PATH (Click to Fix)`)
- **THEN** the UI calls `window.api.fixPath()`, refreshes app state, updates the pill to the Sage success (`#3b8c6e` light / `#4fa37f` dark) `In User PATH` state, clears `onclick` and `cursor: pointer`, and shows a confirmation toast

#### Scenario: Rapid Consecutive Toasts Respect Latest Timer

- **WHEN** `showToast()` is called multiple times within `3200ms`
- **THEN** each call clears any pending hide timer before scheduling a fresh `3200ms` dismiss timeout and applies semantic Neo-Raw Hybrid styling for standard vs error notices

#### Scenario: Progress Banner Auto-Refreshes on Completion

- **WHEN** an `install-progress`, `update-progress`, or `composer-progress` event arrives with `stage === 'completed'` or `percent >= 100`
- **THEN** `#progress-banner` displays the `22px` striped pill track at `100%`, triggers `refreshAppState()` and `renderRemoteList()`, and hides after `2500ms`

#### Scenario: Shell Controls and Runtime UI Quirks

- **WHEN** interacting with the sidebar and top bar (`tab-installed` with `#installed-count-badge`, `tab-download`, `tab-extensions`, `tab-directives`, `tab-composer` with hidden `#composer-nav-badge`, `tab-env`, `v0.1 (Windows x64)`, active dot, quick-switch `<select>`, `#btn-theme-toggle`, Refresh button)
- **THEN** clicking `Open YAWPS Folder` invokes `window.api.openFolder()` with no path argument (opening `<baseDir>/versions` instead of `<baseDir>`)
- **AND** transitioning `isInUserPath` to `true` clears prior `onclick`/`cursor: pointer`, and rapid `showToast()` calls cancel prior `3200ms` timers

### Requirement: Installed Versions and Download & Install Tabs

The `Installed` tab SHALL display Neo-Raw Hybrid PHP cards (`3px` `var(--border-color)` borders, zero-blur offset shadows, inline SVG actions, `escapeHtml()` sanitization) with active highlights and update banners, while the `Download` tab SHALL filter remote releases by `NTS`/`TS` segmented toggle, branch chips (`All`, `8.5`..`7.4`), and `arch === 'x64'`.

#### Scenario: One-Click Install Transitions to Installed Versions Tab

- **WHEN** the user clicks `Download & Install` on a remote release card
- **THEN** the button disables (`"Installing..."`), invokes `window.api.installVersion({ release })`, refreshes state and remote cards on completion, shows a success toast, and clicks `[data-tab="tab-installed"]`

#### Scenario: Uninstall Confirmation Modal Flow

- **WHEN** the user clicks `Uninstall` on an installed card
- **THEN** `#modal-uninstall` opens with Brutalist `3px` borders, terracotta danger header (`var(--accent-red-soft)` — `#f2dada`/`#eed8d6` light, `#4a2c2e` dark), and `#modal-uninstall-active-warning` if `item.isActive` is true, and confirming invokes `window.api.uninstallVersion({ versionId, cleanCache })`, refreshes state/lists, and shows the uninstall toast

#### Scenario: Non-Composer Cards Escape Dynamic Strings

- **WHEN** `renderInstalledList()` or `renderRemoteList()` renders version metadata, folder IDs, `phpIni` paths, compiler tags, or release error states
- **THEN** all dynamic fields pass through `escapeHtml()` before DOM insertion so malformed metadata cannot inject HTML

#### Scenario: Runtime Parity — Post-Update Toast and Unescaped Card HTML

- **WHEN** `handleUpdateVersion` (`app.js`) runs or non-Composer cards render
- **THEN** `handleUpdateVersion` still checks `if (res.updated)` and reads `res.newVersion` (matching Node `performUpdate` while Wails returns `*core.InstallResult`, preserving backend RPC parity out of scope)
- **AND** non-Composer templates (`renderInstalledList`, `renderRemoteList`, `renderExtensionsList`, `renderEnvironmentTab`) sanitize interpolated values with `escapeHtml()`

### Requirement: Extensions Manager and PHP Settings Tabs

The `Extensions` tab SHALL render Brutalist extension rows with `48x28px` pill toggle switches, Standard Web Stack batch activation, real-time search/category chips, `escapeHtml()` sanitization, and error revert, while `PHP Settings` SHALL style the 7 core `php.ini` controls (`memory_limit`, `upload_max_filesize`, `post_max_size`, `max_execution_time`, `display_errors`, `opcache.enable`, `date.timezone`) with `3px`-bordered inputs, preset chips, and pill switches.

#### Scenario: Extension Toggle Reverts on Backend Error

- **WHEN** toggling an extension switch triggers `window.api.setExtensionStatus` and the backend rejects
- **THEN** the checkbox state reverts to `!enabled` and an error toast displays

#### Scenario: Standard Web Stack Batch Activation

- **WHEN** the user clicks `Enable Standard Web Stack`
- **THEN** the UI sequentially enables `curl`, `fileinfo`, `gd`, `intl`, `mbstring`, `openssl`, `pdo_mysql`, `pdo_sqlite`, `sqlite3`, and `zip` and reloads the extension list

#### Scenario: Preset Chip Populates Directive Input

- **WHEN** the user clicks the `512M` chip under `memory_limit`
- **THEN** `#input-memory-limit` updates to `"512M"` pending `Save Settings`

#### Scenario: Runtime Parity — Wails Directives Key Mismatch and Dropdown Sync

- **WHEN** loading or saving `PHP Settings` or refreshing version dropdowns
- **THEN** `app.js` continues reading and sending `opcache_enable` and `date_timezone` (matching Node `keyMap`, preserving existing backend parity behavior out of scope for this UI overhaul)
- **AND** non-listed `php.ini` timezones leave the 12-option `#select-timezone` blank and save `""`, and uninstalling a selected target keeps stale `appState.selectedExtVersion`/`selectedDirectivesVersion`

### Requirement: Composer Tab, Multi-Select Toolbar, Console Drawer and Removal Modal

The `Composer` tab SHALL render a Brutalist health card, Global Bin PATH toggle, `Require New Global Package` form with 8 Popular CLI chips, search, tri-state `Select All` square checkbox toolbar, escaped package rows, dedicated dark `#composer-console-drawer` (`var(--console-bg)` `#2a292b` light / `#121114` dark with `var(--console-fg)` text and `var(--accent-primary)` header), 5-checkbox `#modal-composer-uninstall`, and a Brutalist `#modal-confirm` dialog replacing native `window.confirm()`.

#### Scenario: Brutalist Modal Replaces Native Confirm for Package Removal

- **WHEN** a user selects 2 global packages and clicks `Remove Selected (2)` (or clicks `Remove` on a single package row)
- **THEN** the Brutalist `#modal-confirm` dialog opens listing the target package(s) without calling browser `window.confirm()`, and cancelling closes the modal with no backend invocation

#### Scenario: Bulk Package Selection and Streaming Console Removal

- **WHEN** a user selects 2 global packages, clicks `Remove Selected (2)`, and confirms in `#modal-confirm`
- **THEN** `#composer-console-drawer` clears, opens with spinner visible, logs `> composer global remove ... --no-interaction`, streams `composer-log` output lines in high-contrast `var(--console-fg)` on `var(--console-bg)`, hides the spinner on completion, and refreshes the Composer tab

#### Scenario: Clean Composer Removal Modal Submits Five Flags

- **WHEN** the user clicks `Remove Composer`, adjusts checkboxes in `#modal-composer-uninstall`, and clicks `Confirm Clean Removal`
- **THEN** the UI invokes `window.api.uninstallComposer({ removeBin, removeFromPath, cleanCache, purgePackages, removeGlobalBinFromPath })` and reloads Composer status

### Requirement: Environment & PATH Tab

The `Environment & PATH` tab SHALL render Brutalist info cards for Windows OS compatibility, the NTFS junction diagram (`currentLink` -> active `path`), escaped numbered `PATH` `php.exe` precedence rows (`Managed by YAWPS` vs `External PHP`), a selectable 10-row CLI Cheat Sheet, and `Configure User PATH` / `Remove from User PATH` action buttons.

#### Scenario: Configure or Remove User PATH From Environment Tab

- **WHEN** the user clicks `Configure User PATH` or `Remove from User PATH`
- **THEN** the UI calls `window.api.fixPath()` or `window.api.removePath()`, updates `appState.pathStatus`, refreshes the header pill and escaped precedence list, and displays a toast notification

#### Scenario: Windows Unsupported OS Badge State

- **WHEN** `appState.osInfo.isSupported` is `false`
- **THEN** `#env-os-badge` renders with terracotta danger badge styling (`var(--accent-red-soft)` / `var(--accent-red)` — `#eed8d6`/`#a63d3d` light, `#4a2c2e`/`#eed8d6` dark — with `2px` `var(--border-color)` border) indicating an unsupported Windows version
