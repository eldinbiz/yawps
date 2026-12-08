# Tasks

## 1. Offline Typography & Window Host Chrome

- [x] 1.1 Bundle static Latin `.woff2` font files for `Space Grotesk` (600, 700), `Public Sans` (400, 500, 600, 700), and `JetBrains Mono` (400, 500, 600, 700) under `src/gui/renderer/fonts/` alongside `src/gui/renderer/fonts/LICENSES.txt` containing upstream copyright statements and full SIL OFL 1.1 text; verify every font asset path resolves locally with zero external CDN dependencies.
- [x] 1.2 Update initial window backgrounds from `#0f172a` to `#FCF8FB` in `main.go` (`BackgroundColour`) and `src/gui/main.js` (`backgroundColor`); verify `GOOS=windows GOARCH=amd64 go vet ./...`, `GOOS=windows GOARCH=amd64 go test ./...`, and `node --check src/gui/main.js` exit `0`.

## 2. Neo-Raw Hybrid CSS System & Workspace Shell Markup

- [x] 2.1 Rewrite `src/gui/renderer/styles.css` with `@font-face` declarations, Neo-Raw Hybrid `:root` tokens (`#FCF8FB`, `#F0EDF0`, `#FFFFFF`, `#1C1B1D`, `#FFE500`, `#8455EF`, `#10B981`, `#AE2F34`, `#F59E0B`, `#0EA5E9`), `2px`–`4px` solid ink strokes, zero-blur hard-cast shadows, active depress physics, `Split Vertical Rail` active left-bar styling, `48x28px` pill toggle switches, `24x24px` `4px`-radius checkboxes (including indeterminate state), `22px` animated striped progress tracks, inverted `#1C1B1D` console drawer, Brutalist modals/toasts, and scoped `user-select` allowing selection in paths, CLI commands, and logs; verify zero external URLs or dark-slate `#0f172a`/`#0b0f19` palette leftovers.
- [x] 2.2 Overhaul `src/gui/renderer/index.html` to preserve all existing functional IDs (`#installed-list`, `#remote-list`, `#extensions-list`, `#tab-directives`, `#tab-composer`, `#tab-env`, `#modal-uninstall`, `#modal-composer-uninstall`, `#toast`, etc.) while replacing emojis with inline SVG icons, adding `#modal-confirm` for Brutalist confirmation prompts, and switching `#env-os-badge` to semantic CSS classes; verify all element IDs queried in `src/gui/renderer/app.js` exist in `index.html`.

## 3. Renderer Logic, Inline SVG Helpers & UX/Safety Fixes

- [x] 3.1 Update `src/gui/renderer/app.js` with an inline `svgIcon()` helper and Neo-Raw Hybrid markup across Installed Versions, Download & Install, Extensions, Composer, and Environment & PATH templates, removing emoji strings and applying `escapeHtml()` to all non-Composer dynamic interpolations (`TODO-021`); verify `node --check src/gui/renderer/app.js` passes and add `node:test` coverage verifying HTML escaping of untrusted metadata strings across card/row rendering helpers.
- [x] 3.2 Replace native `window.confirm()` in `handleRemoveComposerPackages` (`src/gui/renderer/app.js`) with async Brutalist modal helper `showConfirmModal()`, cancel overlapping `showToast()` hide timers via a tracked timer reference, reset `pathStatusPillEl.onclick` and `cursor` when `isInUserPath` becomes `true`, and update `renderEnvironmentTab()` to toggle `.os-badge` classes instead of inline `rgba(...)` styles (`TODO-023`); verify with `node --check src/gui/renderer/app.js` and `node:test` assertions covering confirm cancellation, toast timer replacement, and PATH pill click cleanup.

## 4. Integration, Packaging & Verification

- [x] 4.1 Update `TODO.md` to reflect resolved renderer-only UI/safety items (`TODO-021`, `TODO-023`) while retaining untouched backend parity items, and verify `openspec validate brutalist-ui-overhaul --strict` succeeds without errors or warnings.
- [ ] 4.2 Run end-to-end cross-checks (`GOOS=windows GOARCH=amd64 go vet ./...`, `GOOS=windows GOARCH=amd64 go test ./...`, `node --check src/gui/main.js src/gui/preload.js src/gui/renderer/bridge.js src/gui/renderer/app.js`, and `node --test`) and run Windows build/CLI/GUI smoke verification (`build.cmd`, `yawps.exe --version`, `node bin/yawps.js --version`, and live Windows 10/11 GUI visual inspection across all 6 tabs, modals, toasts, console drawer, and `900x640` / `1100x780` layouts).
