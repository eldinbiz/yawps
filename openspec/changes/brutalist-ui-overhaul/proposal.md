# Proposal

## Why

YAWPS currently renders a dark-slate Fluent interface in `src/gui/renderer/` using system fonts and emoji glyphs, while leaving rough renderer UX gaps (native `window.confirm()` prompts for Composer package removal, global `* { user-select: none; }` blocking path/CLI copy-paste, unescaped non-Composer `innerHTML`, overlapping toast timers, and stale `pathStatusPillEl.onclick` handlers). Overhauling the desktop workspace to match the **Neo-Raw Hybrid** aesthetic from the Google Stitch project `Brutalist UI Design Kit` creates a cohesive, high-contrast, tactile UI while bundling offline fonts and resolving those renderer-only UX/safety defects.

## What Changes

- **Runtime & File Scope**:
  - **Shared UI (`src/gui/renderer/`)**: Redesign `index.html`, `styles.css`, and `app.js` into the `Neo-Raw Hybrid` Brutalist design system while preserving the `250px` 6-tab left rail, `68px` top bar, and all `window.api` integrations. Add offline SIL OFL 1.1 `.woff2` fonts (`Space Grotesk`, `Public Sans`, `JetBrains Mono`) and accompanying license notices under `src/gui/renderer/fonts/`. Leave `src/gui/renderer/bridge.js` and `src/gui/renderer/wailsjs/` unchanged.
  - **Go/Wails (`main.go`)**: Update initial Wails `BackgroundColour` from `#0f172a` to `#FCF8FB` so the window chrome matches the light-paper Brutalist canvas at startup (`app.go`, `pkg/` core, and CLI remain untouched).
  - **Node/Electron (`src/gui/main.js`)**: Update `BrowserWindow` `backgroundColor` from `'#0f172a'` to `'#FCF8FB'` (`src/gui/preload.js`, `bin/`, `src/cli/`, and `src/core/` remain untouched).
  - **Build/Packaging**: Preserve the zero-bundler pipeline (`wails.json` `frontend:install`/`frontend:build` empty; `//go:embed all:src/gui/renderer` and `package.json` `files: ["src/**/*", ...]` embed `src/gui/renderer/fonts/` and OFL license files automatically with no build-script changes).
- **Brutalist Design System Overhaul**:
  - Adopt the `Neo-Raw Hybrid` palette (`#FCF8FB` paper canvas, `#F0EDF0` containers, `#FFFFFF` cards, `#1C1B1D` deep ink strokes/text, `#FFE500` Electric Canary primary, `#8455EF`/`#E9DDFF` Violet secondary, `#10B981` Mint success, `#AE2F34`/`#FFDADA` Crimson danger, `#F59E0B` Amber warning, `#0EA5E9` Sky info).
  - Replace `1px` translucent borders and soft shadows with `2px`–`4px` solid `#1C1B1D` strokes, zero-blur offset shadows (`2px`/`4px`/`6px`), physical active depress states, `Split Vertical Rail` active left-stripe tabs, custom `48x28px` pill switches, `24x24px` `4px`-radius checkboxes, `22px` striped animated progress tracks, inverted `#1C1B1D` Composer console output, and Brutalist modals/toasts.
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

- `desktop-gui-workspace`: Overhaul desktop window background (`#FCF8FB`), theme tokens, typography, icons, component geometry (`Split Vertical Rail`, cards, inputs, switches, checkboxes, progress tracks, toasts, modals, inverted console drawer), replace native `confirm()` with a Brutalist modal, permit text selection in code/path/log areas, and enforce XSS-safe escaping and clean timer/PATH-pill state transitions across all 6 tabs.

_(Other canonical capabilities — including `platform-runtime-and-storage`, `portable-build-and-packaging`, `composer-lifecycle-and-packages`, `php-ini-and-extension-management`, `php-patch-updater`, `php-release-catalog-and-installer`, `php-version-switching-and-path`, and `cli-interface` — retain identical runtime behavior, IPC schemas, and build mechanics.)_

## Impact

- **Modified Files**: `src/gui/renderer/index.html`, `src/gui/renderer/styles.css`, `src/gui/renderer/app.js`, `main.go`, `src/gui/main.js`, and `TODO.md` (marking resolved `TODO-021`/`TODO-023` renderer items if applicable).
- **New Static Assets**: `src/gui/renderer/fonts/*.woff2` (`Space Grotesk`, `Public Sans`, `JetBrains Mono`) plus `src/gui/renderer/fonts/OFL.txt` / attribution notices (SIL OFL 1.1 compliant bundling).
- **APIs & Contracts**: Zero breaking changes to the 24 `window.api` RPCs, 4 event channels, Go/Node DTOs, or CLI subcommands.
