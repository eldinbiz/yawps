# Proposal

## Why

YAWPS currently renders a dark-slate Fluent interface in `src/gui/renderer/` using system fonts and emoji glyphs, while leaving rough renderer UX gaps (native `window.confirm()` prompts for Composer package removal, global `* { user-select: none; }` blocking path/CLI copy-paste, unescaped non-Composer `innerHTML`, overlapping toast timers, and stale `pathStatusPillEl.onclick` handlers). Overhauling the desktop workspace to match the **Neo-Raw Hybrid** aesthetic from the Google Stitch project `Brutalist UI Design Kit` creates a cohesive, high-contrast, tactile UI while bundling offline fonts and resolving those renderer-only UX/safety defects.

## What Changes

- **Runtime & File Scope**:
  - **Shared UI (`src/gui/renderer/`)**: Redesign `index.html`, `styles.css`, and `app.js` into the `Neo-Raw Hybrid` Brutalist design system (supporting both Light and Dark modes) while preserving the `250px` 6-tab left rail, `68px` top bar, and all `window.api` integrations. Add a 2-state Light/Dark toggle (`#btn-theme-toggle`) in the top header bar initialized from OS system settings (`prefers-color-scheme`). Add offline SIL OFL 1.1 `.woff2` fonts (`Space Grotesk`, `Public Sans`, `JetBrains Mono`) and accompanying license notices under `src/gui/renderer/fonts/`. Leave `src/gui/renderer/bridge.js` and `src/gui/renderer/wailsjs/` unchanged.
  - **Go/Wails (`main.go`)**: Update initial Wails `BackgroundColour` from `#0f172a` to `#f5f2eb` (and enable `Windows.Theme: windows.SystemDefault` for native OS light/dark window chrome) (`app.go`, `pkg/` core, and CLI remain untouched).
  - **Node/Electron (`src/gui/main.js`)**: Update `BrowserWindow` `backgroundColor` to initialize dynamically from `nativeTheme.shouldUseDarkColors` (`'#18171a'` dark / `'#f5f2eb'` light) and track `nativeTheme` updates (`src/gui/preload.js`, `bin/`, `src/cli/`, and `src/core/` remain untouched).
  - **Build/Packaging**: Preserve the zero-bundler pipeline (`wails.json` `frontend:install`/`frontend:build` empty; `//go:embed all:src/gui/renderer` and `package.json` `files: ["src/**/*", ...]` embed `src/gui/renderer/fonts/` and OFL license files automatically with no build-script changes).
- **Brutalist Design System Overhaul (Dual-Theme Stitch Palette)**:
  - Adopt the updated muted **Light (`Neo-Raw Hybrid`)** palette (`#f5f2eb` warm ivory canvas, `#faf8f3` cards, `#efebe2`/`#e8e3d9` containers, `#2a292b` soft charcoal ink/borders/shadows, `#e6cc5c`/`#dcc048`/`#c9ad36` butter primary containers + `#5c501b` olive-gold ink, `#6d56a6`/`#e2daef` plum secondary, `#3b8c6e` sage success, `#a63d3d`/`#a64d4d`/`#f2dada`/`#eed8d6` terracotta/rose error/tertiary, `#c99642` ochre warning, `#4d8ba6` steel teal info) alongside **`Neo-Raw Hybrid (Dark)`** (`#18171a` charcoal canvas, `#252328`/`#1f1e22`/`#2b292f` dark containers, `#e6e1d6` warm off-white text, `#6e685d` structural borders, `#0a090b` hard cast shadows, `#c9b04a`/`#d6be5a` muted gold primary, `#7b63b5`/`#382e54` muted plum secondary, `#4fa37f` sage success, `#c96a6a`/`#9e4949`/`#4a2c2e` terracotta error/tertiary).
  - Include a 2-state Light/Dark toggle in the `68px` header bar initialized from OS `prefers-color-scheme` on first run and persisted across sessions.
  - Replace `1px` translucent borders and soft shadows with `2px`–`4px` solid structural borders, zero-blur offset shadows (`2px`/`4px`/`6px`), physical active depress states, `Split Vertical Rail` active left-stripe tabs, custom `48x28px` pill switches, `24x24px` `4px`-radius checkboxes, `22px` striped animated progress tracks, dedicated dark Composer console drawer (`#2a292b` light / `#121114` dark), and Brutalist modals/toasts.
  - Replace all UI emojis and external CDN icon/style references with self-contained inline SVGs and bundled offline `.woff2` typography.
- **Renderer-Only UX & Safety Improvements**:
  - Replace native `window.confirm()` on Composer global package removal with a custom Brutalist confirmation modal (`#modal-confirm`).
  - Scope `user-select: none` to interactive chrome/buttons rather than `*`, enabling users to select and copy paths, `php.ini` locations, CLI cheat-sheet commands, and Composer console output.
  - Apply `escapeHtml()` consistently across non-Composer card/row interpolations, cancel overlapping `showToast()` hide timers, and reset `pathStatusPillEl.onclick` and cursor when User `PATH` transitions to configured.
- **Windows OS / Zero-UAC Constraints**:
  - Introduces **no** new Windows OS API calls, NTFS directory junction mutations, User `PATH` registry edits (`HKCU\Environment\Path`, `WM_SETTINGCHANGE`), or UAC elevation changes; keeps standard-user zero-UAC execution intact and keeps all font/icon assets offline inside the desktop binary.

## Capabilities

### New Capabilities

_(None — all affected behavior belongs to existing canonical capability `desktop-gui-workspace`.)_

### Modified Capabilities

- `desktop-gui-workspace`: Overhaul desktop window background (`#f5f2eb` light / `#18171a` dark), updated muted `Neo-Raw Hybrid` Light + Dark theme tokens, header 2-state Light/Dark switch initialized from OS system settings, typography, icons, component geometry (`Split Vertical Rail`, cards, inputs, switches, checkboxes, progress tracks, toasts, modals, console drawer), replace native `confirm()` with a Brutalist modal, permit text selection in code/path/log areas, and enforce XSS-safe escaping and clean timer/PATH-pill state transitions across all 6 tabs.

_(Other canonical capabilities — including `platform-runtime-and-storage`, `portable-build-and-packaging`, `composer-lifecycle-and-packages`, `php-ini-and-extension-management`, `php-patch-updater`, `php-release-catalog-and-installer`, `php-version-switching-and-path`, and `cli-interface` — retain identical runtime behavior, IPC schemas, and build mechanics.)_

## Impact

- **Modified Files**: `src/gui/renderer/index.html`, `src/gui/renderer/styles.css`, `src/gui/renderer/app.js`, `main.go`, `src/gui/main.js`, `test/renderer.test.js`, and `TODO.md` (marking resolved `TODO-021`/`TODO-023` renderer items).
- **New Static Assets**: `src/gui/renderer/fonts/*.woff2` (`Space Grotesk`, `Public Sans`, `JetBrains Mono`) plus `src/gui/renderer/fonts/LICENSES.txt` (SIL OFL 1.1 compliant bundling).
- **APIs & Contracts**: Zero breaking changes to the 24 `window.api` RPCs, 4 event channels, Go/Node DTOs, or CLI subcommands.
