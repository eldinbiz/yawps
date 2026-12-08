# Design

## Context

See `proposal.md` for motivation. YAWPS serves a single shared vanilla HTML/CSS/ES6+ SPA (`src/gui/renderer/{index.html,styles.css,app.js,bridge.js}`) embedded by Go/Wails (`main.go` via `//go:embed all:src/gui/renderer`, `wails.json` with empty `frontend:install`/`frontend:build`) and loaded by Electron (`src/gui/main.js` + `src/gui/preload.js`). Following the latest Stitch updates to `Brutalist UI Design Kit` (`projects/16520229811660812861`), Stitch now defines two coordinated muted Brutalist design systems: **`Neo-Raw Hybrid` (Light)** and **`Neo-Raw Hybrid (Dark)`**. The desktop workspace therefore supports both palettes natively via CSS custom properties and exposes a 2-state Light/Dark toggle in the header bar initialized from OS system settings (`prefers-color-scheme`) on first run.

## Goals / Non-Goals

**Goals:**
- Translate both **Neo-Raw Hybrid** (Light) and **Neo-Raw Hybrid (Dark)** design systems from Stitch `Brutalist UI Design Kit` (`projects/16520229811660812861`) into zero-bundler vanilla CSS + HTML + inline SVGs in `src/gui/renderer/`.
- Provide a compact 2-state Light/Dark toggle (`#btn-theme-toggle`) in the `68px` header bar initialized from OS system settings (`window.matchMedia('(prefers-color-scheme: dark)')`) on first run and persisted cleanly in `localStorage`.
- Ship `Space Grotesk`, `Public Sans`, and `JetBrains Mono` as embedded local `.woff2` assets under `src/gui/renderer/fonts/` alongside `LICENSES.txt` for 100% offline execution.
- Align initial host window backgrounds (`main.go` `#f5f2eb` + `windows.SystemDefault`; `src/gui/main.js` `nativeTheme.shouldUseDarkColors` `#18171a` / `#f5f2eb`) and apply pre-paint `data-theme` resolution in `index.html` to eliminate flash of wrong theme at launch.
- Retain all renderer UX/safety fixes (`#modal-confirm`, scoped `user-select`, non-Composer `escapeHtml()`, `showToast()` timer cancellation, `pathStatusPillEl.onclick` cleanup, and class-based `#env-os-badge` styling).

**Non-Goals:**
- Modifying `bridge.js`, `app.go`, `src/gui/preload.js`, `src/gui/renderer/wailsjs/{go/main/App.js,go/main/App.d.ts,go/models.ts}`, `pkg/core/*`, `src/core/*`, or CLI commands.
- Introducing Tailwind CSS, PostCSS, Vite, npm build steps, or runtime CDN links (`cdn.tailwindcss.com`, `fonts.googleapis.com`).
- Resolving backend/IPC parity bugs (`TODO-001`..`TODO-018`) or refactoring `Directives`/`UpdateVersion` DTO keys.

## Decisions

### 1. Dual-Theme Vanilla CSS Token System vs. Tailwind CDN or Bundler
- **Decision**: Express both **Neo-Raw Hybrid** (Light) and **Neo-Raw Hybrid (Dark)** as CSS custom properties (`:root, [data-theme="light"]` and `[data-theme="dark"]`) and component classes in `src/gui/renderer/styles.css`, keeping `wails.json` (`frontend:install: ""`, `frontend:build: ""`) unchanged.
- **Alternatives Considered**:
  1. *Tailwind CDN + Google Fonts CDN*: Violates offline reliability in portable Windows executables and adds startup latency.
  2. *Vite + Tailwind build step*: Requires modifying `wails.json`, CI workflows, and `package.json`, adding build complexity for a single-page desktop renderer.
- **Architectural Decoupling for Light & Dark Modes**:
  - Unlike Light mode (where `#2a292b` serves simultaneously as text ink, structural border stroke, and hard shadow color), Stitch `Neo-Raw Hybrid (Dark)` separates warm off-white text (`#e6e1d6`) from muted charcoal borders (`#6e685d` / `#45413b`) and deep shadow color (`#0a090b`), and keeps the Composer console dark in both themes.
  - Therefore, `styles.css` decouples `--ink` / `--text-main` from `--border-color`, `--shadow-color`, `--console-bg`, `--console-fg`, `--on-accent-primary`, `--on-secondary`, `--on-danger`, `--on-success`, and `--accent-primary-tint` across themes.
- **Token Mapping (`styles.css`)**:
  - **Light (`:root`, `[data-theme="light"]`) — Stitch `Neo-Raw Hybrid` & `Web Desktop` (`node_14371413792182584827`)**:
    - Surfaces: `--bg-primary: #f5f2eb` (`surface`), `--bg-surface-low: #efebe2`, `--bg-secondary: #e8e3d9` (`surface-container`), `--bg-surface-high: #e1dcd0`, `--bg-surface-highest: #dad4c7`, `--bg-surface-dim: #d1cbbe`, `--bg-card: #faf8f3` (`surface-container-lowest`), `--bg-card-hover: #efebe2`.
    - Ink, Borders & Shadows: `--ink: #2a292b`, `--text-main: #2a292b`, `--text-muted: #57534a`, `--text-dim: #787366`, `--outline-variant: #c7c1b4`, `--border-color: #2a292b`, `--shadow-color: #2a292b`.
    - Brand & Semantic Accents: `--accent-primary: #e6cc5c` (`primary-container`), `--accent-primary-fixed: #dcc048`, `--accent-primary-hover: #c9ad36`, `--accent-primary-dim: #c9ad36`, `--accent-primary-ink: #5c501b` (high-contrast olive-gold ink; `#6b5d22` in Web Desktop Tailwind config), `--on-accent-primary: #3d3300`, `--accent-primary-tint: rgba(230, 204, 92, 0.22)`; `--accent-secondary: #6d56a6`, `--accent-secondary-deep: #6c55a3`, `--accent-secondary-soft: #e2daef`, `--accent-secondary-ink: #2d1e54`, `--on-secondary: #ffffff`; `--accent-green: #3b8c6e`, `--accent-green-hover: #32795e`, `--accent-green-soft: #dcf0e7`, `--on-success: #ffffff`; `--accent-amber: #c99642`, `--accent-amber-soft: #f6ecd6`; `--accent-cyan: #4d8ba6`, `--accent-cyan-soft: #deedf3`; `--accent-red: #a63d3d`, `--accent-red-bright: #a64d4d`, `--accent-red-soft: #f2dada` (`#eed8d6` `tertiary-container`), `--on-danger: #ffffff`.
    - Console Drawer & Overlay: `--console-bg: #2a292b`, `--console-fg: #f0ede6`, `--overlay-backdrop: rgba(42, 41, 43, 0.58)`, `--progress-stripe: rgba(42, 41, 43, 0.16)`.
  - **Dark (`[data-theme="dark"]`) — Stitch `Neo-Raw Hybrid (Dark)`**:
    - Surfaces: `--bg-primary: #18171a`, `--bg-surface-dim: #121114`, `--bg-surface-low: #1f1e22`, `--bg-card: #252328` (`surface-container-lowest`), `--bg-card-hover: #2b292f`, `--bg-secondary: #2b292f` (`surface-container`), `--bg-surface-high: #333038`, `--bg-surface-highest: #3a3740`.
    - Ink, Borders & Shadows: `--ink: #e6e1d6`, `--text-main: #e6e1d6`, `--text-muted: #aba59a`, `--text-dim: #6e685d`, `--outline-variant: #45413b`, `--border-color: #6e685d`, `--shadow-color: #0a090b`.
    - Brand & Semantic Accents: `--accent-primary: #c9b04a`, `--accent-primary-fixed: #d6be5a`, `--accent-primary-hover: #d6be5a`, `--accent-primary-dim: #b39a39`, `--accent-primary-ink: #d6be5a`, `--on-accent-primary: #18171a`, `--accent-primary-tint: rgba(201, 176, 74, 0.18)`; `--accent-secondary: #7b63b5`, `--accent-secondary-deep: #6c55a3`, `--accent-secondary-soft: #382e54`, `--accent-secondary-ink: #e2daef`, `--on-secondary: #ffffff`; `--accent-green: #4fa37f`, `--accent-green-hover: #5fb48f`, `--accent-green-soft: #1d352b`, `--on-success: #18171a`; `--accent-amber: #d4a24e` (dark adaptation of `#c99642`), `--accent-amber-soft: #382c17`; `--accent-cyan: #5e9eb8` (dark adaptation of `#4d8ba6`), `--accent-cyan-soft: #1b313b`; `--accent-red: #c96a6a`, `--accent-red-bright: #9e4949`, `--accent-red-soft: #4a2c2e` (`tertiary-container`, text `#eed8d6`), `--on-danger: #18171a`.
    - Console Drawer, Overlay & Select Chevron: `--console-bg: #121114`, `--console-fg: #e6e1d6`, `--overlay-backdrop: rgba(10, 9, 11, 0.72)`, `--progress-stripe: rgba(230, 225, 214, 0.14)`, plus `[data-theme="dark"] select` inline SVG chevron stroke updated from `%232a292b` to `%23e6e1d6`.
  - **Geometry & Physics**: `--border-thin: 2px`, `--border-width: 3px`, `--border-heavy: 4px`, `--radius-sm: 4px`, `--radius-md: 8px`, `--radius-pill: 9999px`, `--shadow-xs: 2px 2px 0px var(--shadow-color)`, `--shadow-sm: 3px 3px 0px var(--shadow-color)`, `--shadow-md: 4px 4px 0px var(--shadow-color)`, `--shadow-lg: 6px 6px 0px var(--shadow-color)`, `--shadow-xl: 8px 8px 0px var(--shadow-color)`, active depress translations unchanged.

### 2. Offline SIL OFL 1.1 Font Bundling (`src/gui/renderer/fonts/`)
- **Decision**: Bundle static `.woff2` Latin webfont weights for `Space Grotesk` (600, 700), `Public Sans` (400, 500, 600, 700), and `JetBrains Mono` (400, 500, 600, 700) in `src/gui/renderer/fonts/`, registered via `@font-face` (`font-display: swap`) at the top of `styles.css`, alongside `src/gui/renderer/fonts/LICENSES.txt` containing the upstream copyright statements and full SIL OFL 1.1 text for all three font families.
- **Compliance Rationale**: All three families are licensed under SIL OFL 1.1 with **no Reserved Font Names**. Condition 2 allows bundling with MIT-licensed software provided the fonts are not sold standalone and each distributed copy carries the copyright notice and OFL text inside embedded assets (`//go:embed all:src/gui/renderer` and Electron `files: ["src/**/*"]`).
- **Fallback Stack**: `'Space Grotesk', 'Segoe UI Variable Display', 'Segoe UI', sans-serif` (display/headings), `'Public Sans', 'Segoe UI', sans-serif` (body), `'JetBrains Mono', 'Cascadia Mono', 'Consolas', monospace` (labels, codes, paths, console).

### 3. Inline SVG Iconography Replacing Emojis & Material Symbols CDN
- **Decision**: Define crisp `16px`/`18px`/`20px` `stroke="currentColor"` `stroke-width="2.2"` inline SVGs directly in `index.html` and via `svgIcon(name, className)` inside `app.js` — including `sun` and `moon` icons for the 2-state header theme switch — removing all platform-dependent Unicode emojis from GUI markup and JS templates.
- **Rationale**: Eliminates OS emoji rendering inconsistencies across Windows 10/11 WebView2 and Electron while maintaining offline operation and automatic theme contrast via `currentColor`.

### 4. Workspace Shell, Header Theme Toggle & Component Architecture
- **Workspace Shell**: Preserve the `250px` sidebar + `68px` top bar layout and add `#btn-theme-toggle` inside `.top-bar-controls`:
  ```text
  +-------------------------------------------------------------------+
  | TOP BAR (68px, var(--bg-card), border-bottom: 3px var(--border))  |
  |  [dot] ACTIVE PHP: <id>  [PATH PILL] [SELECT] [THEME] [REFRESH]   |
  +-------------------+-----------------------------------------------+
  | SIDEBAR (250px)   | PROGRESS BANNER (22px pill + striped fill)    |
  | var(--bg-second)  +-----------------------------------------------+
  | 3px right border  | CONTENT SCROLL (var(--bg-primary))            |
  | - [YAWPS] stamp   | - Pane header + Space Grotesk uppercase title |
  | - Split Vertical  | - Cards (3px border, 4px/6px hard shadow)     |
  |   Rail tabs       | - Pill switches (48x28px) & 4px checkboxes    |
  |   (active bar:    | - Dark Console Drawer (var(--console-bg))     |
  |    accent-primary)|                                               |
  | - Footer + folder | [TOAST: bottom-right, 3px border, 4px shadow] |
  +-------------------+-----------------------------------------------+
  ```
- **2-State Theme Initialization & Header Toggle (`index.html` + `app.js`)**:
  - **Pre-paint Resolution (`index.html` `<head>`)**: Synchronous inline `<script>` runs before first paint to read `localStorage.getItem('yawps-theme')` (`'light'` or `'dark'`); when unset, evaluates `window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'` and sets `document.documentElement.dataset.theme` immediately.
  - **Runtime Toggle & Live System Tracking (`app.js`)**: `initTheme()` syncs `#btn-theme-toggle` (`type="button"`, `role="switch"`, `aria-checked="true|false"` for dark mode, `sun`/`moon` SVG + compact `LIGHT`/`DARK` monospace label, `title` indicating target mode) with the resolved `dataset.theme`. Clicking `#btn-theme-toggle` calls `toggleTheme()`, flipping `'light' <-> 'dark'` and persisting `'yawps-theme'` in `localStorage`. When no explicit `'yawps-theme'` preference is stored yet, a `matchMedia('(prefers-color-scheme: dark)')` `'change'` listener updates `dataset.theme` and the toggle UI dynamically if OS appearance changes.
- **DOM ID Preservation**: Retain all existing element IDs (`#installed-count-badge`, `#composer-nav-badge`, `#active-status-dot`, `#active-version-name`, `#path-status-pill`, `#path-status-text`, `#quick-switch-select`, `#btn-refresh`, `#btn-open-root-folder`, `#progress-banner`, `#installed-list`, `#remote-list`, `#extensions-list`, `#tab-directives` form IDs, `#tab-composer` IDs, `#tab-env` IDs, `#modal-uninstall`, `#modal-composer-uninstall`, `#modal-confirm`, `#toast`) alongside new `#btn-theme-toggle` so event wiring stays deterministic.
- **Custom Confirmation Modal (`#modal-confirm`)**: Preserve the reusable Brutalist confirmation modal in `index.html` with `#modal-confirm-title`, `#modal-confirm-desc`, `#modal-confirm-list` (for multi-package bullets), `#btn-modal-confirm-cancel`, and `#btn-modal-confirm-ok`, wired to async Promise helper `showConfirmModal({ title, message, items, confirmLabel })` in `app.js` replacing `window.confirm()` in `handleRemoveComposerPackages`.

### 5. Host Shell, IPC & Canonical DTO Contract Preservation
- **Host Shells**:
  - `main.go` (`wails.Run` options): Update `BackgroundColour` to `&options.RGBA{R: 245, G: 242, B: 235, A: 1}` (`#f5f2eb`) and set `Windows.Theme: windows.SystemDefault` (matching OS light/dark native frame/titlebar). Title remains `"YAWPS - Yet Another Windows PHP Switcher"`.
  - `src/gui/main.js` (`createWindow`): Import `nativeTheme` from `'electron'`, initialize `backgroundColor: nativeTheme.shouldUseDarkColors ? '#18171a' : '#f5f2eb'`, and optionally sync `mainWindow.setBackgroundColor(...)` on `nativeTheme.on('updated')`. Keep `title: 'Win PHP Switcher'`, `nodeIntegration: false`, `contextIsolation: true`, and `setWindowOpenHandler`.
- **Unchanged IPC & Wails Bindings**:
  - `src/gui/renderer/bridge.js`, `app.go`, `src/gui/preload.js`, and generated `src/gui/renderer/wailsjs/` (`App.js`, `App.d.ts`, `models.ts`) are **not modified**; all 24 RPCs (`getState`, `fetchRemoteReleases`, `switchVersion`, `installVersion`, `checkUpdates`, `updateVersion`, `getExtensions`, `setExtensionStatus`, `getDirectives`, `updateDirectives`, `fixPath`, `removePath`, `uninstallVersion`, `fullCleanup`, `openFolder`, `getComposerStatus`, `installComposer`, `updateComposer`, `uninstallComposer`, `getComposerGlobalPackages`, `installComposerGlobalPackage`, `removeComposerGlobalPackage`, `updateComposerGlobalPackage`, `toggleComposerGlobalBinPath`) and 4 events (`install-progress`, `update-progress`, `composer-progress`, `composer-log`) remain identical.
- **Canonical DTO Consumption Contract (`app.js`)**:
  - All `StateResult`, `SwitchResult`, `VersionInfo`, `ReleaseInfo`, `PathStatus`, `ExtensionInfo`, `Directives`, `UpdateItem`/`UpdateResult`/`InstallResult`/`UninstallResult`, `Composer*`, and event payloads remain consumed identically via existing field names with `escapeHtml()` sanitization across non-Composer views.

### 6. Renderer Safety & UX Cleanups
- **`escapeHtml()` Coverage**: Apply `escapeHtml()` to all HTML interpolations in `renderInstalledList`, `renderRemoteList`, `loadRemoteReleases` error view, `loadExtensions` error view, `renderExtensionsList`, and `renderEnvironmentTab` (`activePhpLocations`), plus `#modal-confirm` target package list.
- **`user-select` Scoping**: Remove `user-select: none` from `*` and apply it only to `.sidebar`, `.top-bar`, `.btn`, `.nav-item`, `.chip`, `.toggle-btn`, `.tool-chip`, `.switch`, and modal headers/footers; explicitly enable `user-select: text` on `code`, `pre`, `.card-meta`, `.grid-code`, `.cli-row`, `.path-item-row`, and `.console-output`.
- **Toast Timer & Styling**: Store `let toastTimer = null;` in `app.js`, call `clearTimeout(toastTimer)` before scheduling `3200ms` hide, and toggle `.toast-error` / `.toast-success` classes + close button rather than inline `borderColor`.
- **Environment OS Badge**: Replace inline `osBadgeEl.style.*` dark RGBA strings with `.os-badge.supported` and `.os-badge.unsupported` CSS classes so both Light and Dark Brutalist contrasts apply cleanly.

## Risks / Trade-offs

- **Bundled `.woff2` Asset Size** --> Only bundle needed weights (`Space Grotesk` 600/700, `Public Sans` 400/500/600/700, `JetBrains Mono` 400/500/600/700, Latin subset) to keep total added asset size under ~350 KB inside `yawps.exe` (`-upx` further compresses embedded assets).
- **High-Density Top Bar & Cards at `minWidth: 900`** --> Adding `#btn-theme-toggle` into `.top-bar-controls` reduces horizontal margin next to `#quick-switch-select` and `#path-status-pill` at `900px` width; keep `#btn-theme-toggle` compact (`padding: 0 10px`, `height: 36px`), `min-width: 0` on `.active-status-card`, and verify `900x640` layout overflow across both Light and Dark modes.
- **Native `<select>` Styling Quirks in WebView2/Chromium** --> OS `<select>` popups still render native dropdown option lists even when styled; explicit `background-color: var(--bg-card); color: var(--ink);` on `select` and `option`, `color-scheme: light dark` / `[data-theme="dark"] { color-scheme: dark; }`, and an explicit Dark chevron SVG stroke (`%23e6e1d6`) ensure legible contrast in Windows WebView2 and Electron across both modes.
- **No Linux GUI Runtime for Live Rendering** --> Both Go/Wails and Electron GUI shells abort on non-Windows OS (`AssertWindows10OrAbove`); static checks (`go vet`, `node --check`), DOM/CSS assertions via `node:test`, and Windows CI/manual visual smoke checks verify both themes.
