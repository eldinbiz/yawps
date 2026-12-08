# Spec Delta

## MODIFIED Requirements

### Requirement: Desktop Window Chrome, Theme Tokens and External Links

The desktop shell SHALL render a `1100x780` window (`minWidth: 900`, `minHeight: 640`, background `#FCF8FB`) hosting `src/gui/renderer/index.html` with Neo-Raw Hybrid CSS tokens (`--bg-primary: #FCF8FB`, `--bg-secondary: #F0EDF0`, `--bg-card: #FFFFFF`, `--ink: #1C1B1D`, `--accent-primary: #FFE500`, `--accent-secondary: #8455EF`, `--accent-green: #10B981`, `--accent-red: #AE2F34`), bundled SIL OFL 1.1 `.woff2` fonts, inline SVGs, and scoped `user-select`.

#### Scenario: Offline Assets Render Without External CDN Requests

- **WHEN** the desktop window launches on a Windows 10/11 host with no internet connectivity
- **THEN** all Neo-Raw Hybrid CSS tokens, bundled `.woff2` font faces (`Space Grotesk`, `Public Sans`, `JetBrains Mono` with embedded `LICENSES.txt`), and inline SVG icons load from embedded local assets without external network requests

#### Scenario: Copyable Code, Paths and Console Logs

- **WHEN** the user drags to select text inside a version folder path, `php.ini` path, CLI cheat-sheet command, or `#composer-console-output`
- **THEN** text selection succeeds for copy/paste while buttons, navigation rails, badges, and toggle labels remain non-selectable UI chrome

#### Scenario: Electron Opens External Packagist URL in System Browser

- **WHEN** a user clicks `Packagist` on a Composer global package row in Electron (`window.open('https://packagist.org/packages/' + encodeURIComponent(pkg.name), '_blank')`)
- **THEN** `setWindowOpenHandler` intercepts the `https:` URL, opens it with `shell.openExternal`, and denies creating a child Electron window (returning `{ action: 'allow' }` for non-HTTP schemes)

#### Scenario: Window Initializes State and Loads Remote Catalog

- **WHEN** `DOMContentLoaded` fires in the desktop renderer
- **THEN** the SPA binds navigation, UI listeners, and progress/log streams, awaits `window.api.getState()`, and asynchronously invokes `fetchRemoteReleases()` followed by `checkUpdates()`

#### Scenario: Runtime Parity — Window Title, Asset Embedding and Wails External Links

- **WHEN** comparing Go/Wails (`main.go`, `wails.json`) and Electron (`src/gui/main.js`) window shells
- **THEN** both shells initialize `#FCF8FB` window backgrounds, while Go/Wails sets title `"YAWPS - Yet Another Windows PHP Switcher"`, embeds `src/gui/renderer` (`WebviewIsTransparent: false`), and lacks an external browser `window.open` interceptor
- **AND** Electron sets window title `'Win PHP Switcher'` (despite `<title>` in `index.html`), sets `autoHideMenuBar: true`, defers `show()` until `ready-to-show`, and configures `nodeIntegration: false` + `contextIsolation: true`

### Requirement: Sidebar Navigation, Persistent Status Header, Progress Banner and Toasts

The workspace SHALL render a `250px` 6-tab Split Vertical Rail (`#FFE500` active left bar, `3px` `#1C1B1D` ink strokes, hard offset shadows), a `68px` top status bar, a striped animated `#progress-banner` auto-hiding `2500ms` after completion, and a bottom-right `#toast` card cancelling prior `3200ms` hide timers.

#### Scenario: Clickable PATH Warning Pill Fixes User PATH

- **WHEN** `appState.pathStatus.isInUserPath` is `false` and the user clicks `#path-status-pill` (`Not in PATH (Click to Fix)`)
- **THEN** the UI calls `window.api.fixPath()`, refreshes app state, updates the pill to the Mint `#10B981` `In User PATH` state, clears `onclick` and `cursor: pointer`, and shows a confirmation toast

#### Scenario: Rapid Consecutive Toasts Respect Latest Timer

- **WHEN** `showToast()` is called multiple times within `3200ms`
- **THEN** each call clears any pending hide timer before scheduling a fresh `3200ms` dismiss timeout and applies semantic Neo-Raw Hybrid styling for standard vs error notices

#### Scenario: Progress Banner Auto-Refreshes on Completion

- **WHEN** an `install-progress`, `update-progress`, or `composer-progress` event arrives with `stage === 'completed'` or `percent >= 100`
- **THEN** `#progress-banner` displays the `22px` striped pill track at `100%`, triggers `refreshAppState()` and `renderRemoteList()`, and hides after `2500ms`

#### Scenario: Shell Controls and Runtime UI Quirks

- **WHEN** interacting with the sidebar and top bar (`tab-installed` with `#installed-count-badge`, `tab-download`, `tab-extensions`, `tab-directives`, `tab-composer` with hidden `#composer-nav-badge`, `tab-env`, `v0.1 (Windows x64)`, active dot, quick-switch `<select>`, Refresh button)
- **THEN** clicking `Open YAWPS Folder` invokes `window.api.openFolder()` with no path argument (opening `<baseDir>/versions` instead of `<baseDir>`)
- **AND** transitioning `isInUserPath` to `true` clears prior `onclick`/`cursor: pointer`, and rapid `showToast()` calls cancel prior `3200ms` timers

### Requirement: Installed Versions and Download & Install Tabs

The `Installed` tab SHALL display Neo-Raw Hybrid PHP cards (`3px` `#1C1B1D` borders, zero-blur offset shadows, inline SVG actions, `escapeHtml()` sanitization) with active highlights and update banners, while the `Download` tab SHALL filter remote releases by `NTS`/`TS` segmented toggle, branch chips (`All`, `8.5`..`7.4`), and `arch === 'x64'`.

#### Scenario: One-Click Install Transitions to Installed Versions Tab

- **WHEN** the user clicks `Download & Install` on a remote release card
- **THEN** the button disables (`"Installing..."`), invokes `window.api.installVersion({ release })`, refreshes state and remote cards on completion, shows a success toast, and clicks `[data-tab="tab-installed"]`

#### Scenario: Uninstall Confirmation Modal Flow

- **WHEN** the user clicks `Uninstall` on an installed card
- **THEN** `#modal-uninstall` opens with Brutalist `3px` borders, `#FFDADA` danger header, and `#modal-uninstall-active-warning` if `item.isActive` is true, and confirming invokes `window.api.uninstallVersion({ versionId, cleanCache })`, refreshes state/lists, and shows the uninstall toast

#### Scenario: Non-Composer Cards Escape Dynamic Strings

- **WHEN** `renderInstalledList()` or `renderRemoteList()` renders version metadata, folder IDs, `phpIni` paths, compiler tags, or release error states
- **THEN** all dynamic fields pass through `escapeHtml()` before DOM insertion so malformed metadata cannot inject HTML

#### Scenario: Runtime Parity — Post-Update Toast and Unescaped Card HTML

- **WHEN** `handleUpdateVersion` (`app.js`) runs or non-Composer cards render
- **THEN** `handleUpdateVersion` still checks `if (res.updated)` and reads `res.newVersion` (matching Node `performUpdate` while Wails returns `*core.InstallResult`, preserving backend RPC parity out of scope)
- **AND** non-Composer templates (`renderInstalledList`, `renderRemoteList`, `renderExtensionsList`, `renderEnvironmentTab`) now sanitize interpolated values with `escapeHtml()`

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

The `Composer` tab SHALL render a Brutalist health card, Global Bin PATH toggle, `Require New Global Package` form with 8 Popular CLI chips, search, tri-state `Select All` square checkbox toolbar, escaped package rows, inverted `#1C1B1D` `#composer-console-drawer`, 5-checkbox `#modal-composer-uninstall`, and a Brutalist `#modal-confirm` dialog replacing native `window.confirm()`.

#### Scenario: Brutalist Modal Replaces Native Confirm for Package Removal

- **WHEN** a user selects 2 global packages and clicks `Remove Selected (2)` (or clicks `Remove` on a single package row)
- **THEN** the Brutalist `#modal-confirm` dialog opens listing the target package(s) without calling browser `window.confirm()`, and cancelling closes the modal with no backend invocation

#### Scenario: Bulk Package Selection and Streaming Console Removal

- **WHEN** a user selects 2 global packages, clicks `Remove Selected (2)`, and confirms in `#modal-confirm`
- **THEN** the inverted `#1C1B1D` `#composer-console-drawer` clears, opens with spinner visible, logs `> composer global remove ... --no-interaction`, streams `composer-log` output lines, hides the spinner on completion, and refreshes the Composer tab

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
- **THEN** `#env-os-badge` renders with Crimson danger badge styling (`#FFDADA` / `#AE2F34` with `2px` `#1C1B1D` ink border) indicating an unsupported Windows version
