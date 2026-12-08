# Design

## Context

See `proposal.md` for motivation. YAWPS serves a single shared vanilla HTML/CSS/ES6+ SPA (`src/gui/renderer/{index.html,styles.css,app.js,bridge.js}`) embedded by Go/Wails (`main.go` via `//go:embed all:src/gui/renderer`, `wails.json` with empty `frontend:install`/`frontend:build`) and loaded by Electron (`src/gui/main.js` + `src/gui/preload.js`). Currently, both desktop host shells initialize `#0f172a` backgrounds, `styles.css` defines a dark-slate Fluent theme with `* { user-select: none; }`, and `index.html`/`app.js` rely on emojis, native `window.confirm()`, inline `rgba(...)` status styling on `#env-os-badge`, and unescaped `innerHTML` templates in non-Composer views.

## Goals / Non-Goals

**Goals:**
- Translate the **Neo-Raw Hybrid** system from Stitch `Brutalist UI Design Kit` (`projects/16520229811660812861`) into zero-bundler vanilla CSS + HTML + inline SVGs in `src/gui/renderer/`.
- Ship `Space Grotesk`, `Public Sans`, and `JetBrains Mono` as embedded local `.woff2` assets under `src/gui/renderer/fonts/` alongside their SIL OFL 1.1 copyright notices and license texts (`OFL.txt` / `LICENSES.txt`) for 100% offline execution.
- Synchronize initial host window backgrounds (`#FCF8FB`) in `main.go` and `src/gui/main.js` to avoid dark startup flashes.
- Fix renderer-only UX/safety issues (`window.confirm()` replacement with `#modal-confirm`, scoped `user-select`, non-Composer `escapeHtml()`, `showToast()` timer cancellation, `pathStatusPillEl.onclick` cleanup, and class-based `#env-os-badge` styling).

**Non-Goals:**
- Modifying `bridge.js`, `app.go`, `src/gui/preload.js`, `src/gui/renderer/wailsjs/{go/main/App.js,go/main/App.d.ts,go/models.ts}`, `pkg/core/*`, `src/core/*`, or CLI commands.
- Introducing Tailwind CSS, PostCSS, Vite, npm build steps, or runtime CDN links (`cdn.tailwindcss.com`, `fonts.googleapis.com`).
- Resolving backend/IPC parity bugs (`TODO-001`..`TODO-018`) or refactoring `Directives`/`UpdateVersion` DTO keys.

## Decisions

### 1. Vanilla CSS Token System vs. Tailwind CDN or Bundler
- **Decision**: Express the entire `Neo-Raw Hybrid` design system as CSS custom properties and component classes in `src/gui/renderer/styles.css`, keeping `wails.json` (`frontend:install: ""`, `frontend:build: ""`) unchanged.
- **Alternatives Considered**:
  1. *Tailwind CDN + Google Fonts CDN*: Violates offline reliability in portable Windows executables and adds startup latency.
  2. *Vite + Tailwind build step*: Requires modifying `wails.json`, CI workflows, and `package.json`, adding build complexity for a single-page desktop renderer.
- **Token Mapping (`styles.css :root`)**:
  - Surfaces: `--bg-primary: #FCF8FB` (`surface`), `--bg-surface-low: #F6F2F5`, `--bg-secondary: #F0EDF0` (`surface-container`), `--bg-surface-high: #EAE7EA`, `--bg-surface-highest: #E5E1E4`, `--bg-card: #FFFFFF` (`surface-container-lowest`).
  - Ink & Borders: `--ink: #1C1B1D` (`on-surface`), `--text-main: #1C1B1D`, `--text-muted: #4B4731` (`on-surface-variant`), `--text-dim: #7D775F` (`outline`).
  - Accents: `--accent-primary: #FFE500` (`primary-container`), `--accent-primary-hover: #FEE400`, `--accent-primary-dim: #DEC800`, `--accent-secondary: #8455EF` (`secondary-container`), `--accent-secondary-deep: #6B38D4`, `--accent-secondary-soft: #E9DDFF`, `--accent-green: #10B981`, `--accent-amber: #F59E0B`, `--accent-red: #AE2F34`, `--accent-red-soft: #FFDADA`, `--accent-sky: #0EA5E9`.
  - Geometry & Physics: `--border-width: 3px` (`2px` on compact pills/chips, `4px` on structural shell bars/hero cards), `--radius-sm: 4px`, `--radius-md: 8px`, `--radius-pill: 9999px`, `--shadow-xs: 2px 2px 0px #1C1B1D`, `--shadow-sm: 3px 3px 0px #1C1B1D`, `--shadow-md: 4px 4px 0px #1C1B1D`, `--shadow-lg: 6px 6px 0px #1C1B1D`, `--shadow-xl: 8px 8px 0px #1C1B1D`.
  - Tactile Interaction: Interactive buttons/chips use `transition: transform 0.1s ease, box-shadow 0.1s ease, background-color 0.15s ease`; `:hover` shifts `(-1px, -1px)` with expanded shadow or crisp tint; `:active` translates `(2px, 2px)` (or `(3px, 3px)`) with `box-shadow: none`.

### 2. Offline SIL OFL 1.1 Font Bundling (`src/gui/renderer/fonts/`)
- **Decision**: Bundle static `.woff2` Latin webfont weights for `Space Grotesk` (600, 700), `Public Sans` (400, 500, 600, 700), and `JetBrains Mono` (400, 500, 600, 700) in `src/gui/renderer/fonts/`, registered via `@font-face` (`font-display: swap`) at the top of `styles.css`, alongside `src/gui/renderer/fonts/LICENSES.txt` containing the upstream copyright statements and full SIL OFL 1.1 text for all three font families.
- **Compliance Rationale**: All three families are licensed under SIL OFL 1.1 with **no Reserved Font Names**. Condition 2 allows bundling with MIT-licensed software provided the fonts are not sold standalone and each distributed copy carries the copyright notice and OFL text inside embedded assets (`//go:embed all:src/gui/renderer` and Electron `files: ["src/**/*"]`).
- **Fallback Stack**: `'Space Grotesk', 'Segoe UI Variable Display', 'Segoe UI', sans-serif` (display/headings), `'Public Sans', 'Segoe UI', sans-serif` (body), `'JetBrains Mono', 'Cascadia Mono', 'Consolas', monospace` (labels, codes, paths, console).

### 3. Inline SVG Iconography Replacing Emojis & Material Symbols CDN
- **Decision**: Define crisp `16px`/`18px`/`20px` `stroke="currentColor"` `stroke-width="2.25"` inline SVGs directly in `index.html` and via a small `svgIcon(name, size)` helper inside `app.js`, removing all platform-dependent Unicode emojis (`⚡`, `📦`, `📥`, `🧩`, `⚙️`, `🎼`, `🌐`, `✔`, `⚠`, `❌`, `🗑`, `🔄`, `🔍`, `★`, `📁`, `⏳`) from GUI markup and JS templates.
- **Rationale**: Eliminates OS emoji rendering inconsistencies across Windows 10/11 WebView2 and Electron while maintaining offline operation and crisp contrast against `#FFE500`, `#1C1B1D`, `#AE2F34`, and `#FFFFFF`.

### 4. Workspace Shell & Component Architecture
- **Workspace Shell**: Preserve the `250px` sidebar + `68px` top bar layout:
  ```text
  +-------------------------------------------------------------------+
  | TOP BAR (68px, #FFFFFF, border-bottom: 3px solid #1C1B1D)         |
  |  [dot] ACTIVE PHP VERSION: <id>   [PATH PILL] [SELECT] [REFRESH]  |
  +-------------------+-----------------------------------------------+
  | SIDEBAR (250px)   | PROGRESS BANNER (22px pill + striped fill)    |
  | #F0EDF0, 3px      +-----------------------------------------------+
  | right border      | CONTENT SCROLL (#FCF8FB)                      |
  | - [YAWPS] stamp   | - Pane header + Space Grotesk uppercase title |
  | - Split Vertical  | - Cards (3px border, 4px/6px hard shadow)     |
  |   Rail tabs       | - Pill switches (48x28px) & 4px checkboxes    |
  |   (active: #FFF + | - Inverted #1C1B1D Console Drawer             |
  |   6px #FFE500 bar)|                                               |
  | - Footer + folder | [TOAST: bottom-right, 3px ink, 4px shadow]    |
  +-------------------+-----------------------------------------------+
  ```
- **DOM ID Preservation**: Retain all existing element IDs (`#installed-count-badge`, `#composer-nav-badge`, `#active-status-dot`, `#active-version-name`, `#path-status-pill`, `#path-status-text`, `#quick-switch-select`, `#btn-refresh`, `#btn-open-root-folder`, `#progress-banner`, `#installed-list`, `#remote-list`, `#extensions-list`, `#tab-directives` form IDs, `#tab-composer` IDs, `#tab-env` IDs, `#modal-uninstall`, `#modal-composer-uninstall`, `#toast`) so event wiring stays deterministic.
- **Custom Confirmation Modal (`#modal-confirm`)**: Add a reusable Brutalist confirmation modal to `index.html` with `#modal-confirm-title`, `#modal-confirm-desc`, `#modal-confirm-list` (for multi-package bullets), `#btn-modal-confirm-cancel`, and `#btn-modal-confirm-ok`, wired to an async Promise helper `showConfirmModal({ title, message, items, confirmLabel })` in `app.js` replacing `window.confirm()` in `handleRemoveComposerPackages`.

### 5. Host Shell, IPC & Canonical DTO Contract Preservation
- **Host Shells**:
  - `main.go` (`wails.Run` options): Change `BackgroundColour` from `&options.RGBA{R: 15, G: 23, B: 42, A: 1}` to `&options.RGBA{R: 252, G: 248, B: 251, A: 1}` (`#FCF8FB`). Title remains `"YAWPS - Yet Another Windows PHP Switcher"`.
  - `src/gui/main.js` (`createWindow`): Change `backgroundColor` from `'#0f172a'` to `'#FCF8FB'`. Keep `title: 'Win PHP Switcher'`, `nodeIntegration: false`, `contextIsolation: true`, and `setWindowOpenHandler`.
- **Unchanged IPC & Wails Bindings**:
  - `src/gui/renderer/bridge.js`, `app.go`, `src/gui/preload.js`, and generated `src/gui/renderer/wailsjs/` (`App.js`, `App.d.ts`, `models.ts`) are **not modified**; all 24 RPCs (`getState`, `fetchRemoteReleases`, `switchVersion`, `installVersion`, `checkUpdates`, `updateVersion`, `getExtensions`, `setExtensionStatus`, `getDirectives`, `updateDirectives`, `fixPath`, `removePath`, `uninstallVersion`, `fullCleanup`, `openFolder`, `getComposerStatus`, `installComposer`, `updateComposer`, `uninstallComposer`, `getComposerGlobalPackages`, `installComposerGlobalPackage`, `removeComposerGlobalPackage`, `updateComposerGlobalPackage`, `toggleComposerGlobalBinPath`) and 4 events (`install-progress`, `update-progress`, `composer-progress`, `composer-log`) remain identical.
- **Canonical DTO Consumption Contract (`app.js`)**:
  - `StateResult` (`current`, `installed`, `pathStatus`, `osInfo`, `currentLink`) and `SwitchResult` (`success`, `target`, `current`, `pathStatus`): read verbatim; `activePhpLocations` guarded as array.
  - `VersionInfo` (`id`, `path`, `version`, `type`, `arch`, `isActive`, `phpExe`, `phpIni`) & `ReleaseInfo` (`id`, `branch`, `version`, `type`, `compiler`, `arch`, `zipName`, `url`, `archiveUrl`, `sha256`, `size`): all dynamic values sanitized via `escapeHtml()` before template insertion.
  - `PathStatus` (`currentLink`, `isInUserPath`, `activePhpLocations`, `isPrimary`): `updatePathStatusUI()` clears `pathStatusPillEl.onclick = null`, resets `cursor = 'default'`, and applies `.success` class when `isInUserPath` is `true`.
  - `ExtensionInfo` (`id`, `name`, `dll`, `category`, `description`, `isZend`, `enabled`): interpolated with `escapeHtml()`, toggle rendered as Stitch `48x28px` pill switch.
  - `Directives` (`memory_limit`, `upload_max_filesize`, `post_max_size`, `max_execution_time`, `display_errors`, `opcache_enable`, `date_timezone`) & `UpdateItem` / `UpdateResult` / `InstallResult` / `UninstallResult`: consumed via existing field names (`app.js` makes no breaking backend schema assumptions).
  - `ComposerStatus` (15 fields), `ComposerOperationResult` (`success`, `output`, `error?`), `ComposerUninstallOptions`/`Result`, `ComposerGlobalPackage`, and event payloads (`Progress` `{stage, percent, message, receivedBytes, totalBytes}`, `composer-log` `{text}`): consumed verbatim.

### 6. Renderer Safety & UX Cleanups
- **`escapeHtml()` Coverage**: Apply `escapeHtml()` to all HTML interpolations in `renderInstalledList`, `renderRemoteList`, `loadRemoteReleases` error view, `loadExtensions` error view, `renderExtensionsList`, and `renderEnvironmentTab` (`activePhpLocations`), plus `#modal-confirm` target package list.
- **`user-select` Scoping**: Remove `user-select: none` from `*` and apply it only to `.sidebar`, `.top-bar`, `.btn`, `.nav-item`, `.chip`, `.toggle-btn`, `.tool-chip`, `.switch`, and modal headers/footers; explicitly enable `user-select: text` on `code`, `pre`, `.card-meta`, `.grid-code`, `.cli-row`, `.path-item-row`, and `.console-output`.
- **Toast Timer & Styling**: Store `let toastTimer = null;` in `app.js`, call `clearTimeout(toastTimer)` before scheduling `3200ms` hide, and toggle `.toast-error` / `.toast-success` classes + close button rather than inline `borderColor`.
- **Environment OS Badge**: Replace inline `osBadgeEl.style.*` dark RGBA strings with `.os-badge.supported` and `.os-badge.unsupported` CSS classes so light-paper Brutalist contrast applies cleanly.

## Risks / Trade-offs

- **Bundled `.woff2` Asset Size** --> Only bundle needed weights (`Space Grotesk` 600/700, `Public Sans` 400/500/600/700, `JetBrains Mono` 400/500/600/700, Latin subset) to keep total added asset size under ~350 KB inside `yawps.exe` (`-upx` further compresses embedded assets).
- **High-Density Cards on `minWidth: 900` Windows** --> Thick `3px` borders and `4px`/`6px` offset shadows occupy slightly more spacing than `1px` borders; mitigate by tuning `.cards-grid` `minmax(290px, 1fr)` and keeping card padding compact (`16px`), plus testing layout overflow at `900x640` and `1100x780`.
- **Native `<select>` Styling Quirks in WebView2/Chromium** --> OS `<select>` popups still render native dropdown option lists even when the closed trigger uses `appearance: none` + `3px` border + custom SVG chevron; explicit `background: #FFFFFF; color: #1C1B1D;` on `select` and `option` ensures legible light-theme contrast in Windows WebView2 and Electron.
- **No Linux GUI Runtime for Live Rendering** --> Both Go/Wails and Electron GUI shells abort on non-Windows OS (`AssertWindows10OrAbove`); static checks (`go vet`, `node --check`), DOM/CSS assertions via `node:test`, and Windows CI/manual visual smoke checks verify the implementation.
