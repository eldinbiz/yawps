# Proposal: Add Go Global Tools Management (`add-golang-tools`)

## Why

Change 1 (`add-golang-engine`) delivered Go toolchain installation, NTFS junction version switching, and `current\bin` / `GOROOT` wiring, while Change 2 (`add-golang-settings`) added shared `go env -w`/`-u` management (`Go Settings` + `yawps go config`). As the third and final part of the 3-stage Go roadmap in `TODO.md`, Go developers still lack a GUI or YAWPS CLI interface to inspect installed global Go binaries under `GOBIN` / `GOPATH\bin`, spot binaries compiled by stale Go toolchains after switching Go versions, toggle the Go bin directory in Windows User `PATH`, or install, update, rebuild, and remove global Go CLI tools cleanly.

## What Changes

Implement **Tier 3 (`add-golang-tools`)** strictly across the Go/Wails backend (`app.go`, `pkg/engines/golang/`, `pkg/cli/`), the shared Wails desktop frontend & bindings (`src/gui/renderer/{index.html,styles.css,app.js,bridge.js,wailsjs/}`), automated tests, and documentation (`README.md`, `TODO.md`). *(The legacy Node/Electron runtime was retired in `0.2.0` and is absent; build/packaging scripts require no structural changes.)*

1. **Pure-Go `debug/buildinfo` Tool Scanner & Backend Service (`pkg/engines/golang/`)**:
   - Advertise `"go-tools"` in `golang.Engine.Capabilities()` (`["installed", "download", "go-settings", "go-tools", "env"]`), building sequentially on Tier 2 (`add-golang-settings`).
   - Implement `tools.go` using Go stdlib `debug/buildinfo.ReadFile` (zero new `go.mod` dependencies) to scan `*.exe` files in `goBinDir` offline (`GOBIN` -> first `GOPATH\bin`).
   - Support **Composer-style degraded offline mode**: when Go is disabled or no active version is selected, resolve `goBinDir` via fallback (`HKCU`/process `GOBIN` -> `GOENV` file `GOBIN` -> `GOPATH\bin` -> `%USERPROFILE%\go\bin`) so users can still inspect installed binaries, open the folder, delete binaries, and toggle `Go Bin Dir` in User `PATH`, while gating `go.exe` actions (`Install`, `Check Updates`, `Update`, `Rebuild`) behind `dependencySatisfied: false`.
   - Classify `(devel)` / `+dirty` / `command-line-arguments` local builds and non-Go `.exe` binaries cleanly, detect **exact toolchain drift** (`bi.GoVersion != "go"+activeVersion`), and support **on-demand** `@latest` version checking (`go list -m -json <module>@latest` respecting `GOPROXY`/`GOPRIVATE`).
   - Provide **Pinned Rebuild** (`go install <bi.Path>@<currentVersion>`), **Update** (`go install <bi.Path>@latest`), batch **Update All** & **Rebuild All Stale** with **continue-on-error** semantics, safe `Install` (appending `@latest` when omitted, rejecting leading `-`/whitespace/metacharacters), `GOWORK=off` + neutral `os.TempDir()` isolation, hidden console windows (`SysProcAttr{HideWindow: true}`), safe removal with path-traversal guards & Windows file-lock hints, and zero-UAC `Go Bin Dir` User `PATH` toggling (`HKCU\Environment\Path` + `WM_SETTINGCHANGE`).
2. **Wails RPCs, Bindings & Streaming Logs (`app.go`, `bridge.js`, `wailsjs/`)**:
   - Expose 7 Wails RPCs on `App`, `window.api`, and `src/gui/renderer/wailsjs/`: `GoGetTools`, `GoCheckToolUpdates`, `GoInstallTool`, `GoUpdateTools`, `GoRebuildTools`, `GoRemoveTool`, and `GoToggleBinPath`.
   - Reuse the existing `tool-log` event channel (`toolId: "go-tools"`) for live `go install` / `update` / `rebuild` output streaming.
3. **Go Tools CLI (`pkg/cli/cli.go`)**:
   - Add `yawps go tools [list | check | install <pkg[@ver]> | update <name|--all> | rebuild <name|--stale> | remove <name...> [-y|--yes|--force] | path [status|add|remove]]` with tabular drift/status markers, TTY confirmation for removal, degraded offline inspection/removal/PATH toggling, and accurate non-zero exit codes.
4. **Desktop GUI `Go Tools` Sub-Tab (`src/gui/renderer/`)**:
   - Add `.sub-tab-btn[data-cap="go-tools"]` (`Go Tools`) and `#tab-go-tools` inside `#view-engine` when `ENGINES -> Go` is selected, preserving Model A sidebar navigation (`TOOLS -> Composer` untouched) with zero emojis and zero external CDNs.
   - Include `#go-tools-dependency-alert`, Go Bin Dir + User `PATH` toggle + Open Bin Folder, install form with 8 scoped click-to-fill `.go-tool-chip` presets (`gopls`, `dlv`, `staticcheck`, `govulncheck`, `air`, `gofumpt`, `goimports`, `golangci-lint`), search bar, `Check Updates`, `Rebuild All Stale`, `Update All`, per-tool `Rebuild` / `Update` / `Remove` (`#modal-confirm`), and `#go-tools-console-drawer`.
5. **Non-Goals**:
   - Automatic remote `@latest` network requests when opening `Go Tools` (remote checks remain explicitly on-demand).
   - Cross-major-version Go module import path rewriting (e.g., `/v1` to `/v2`) or editing `HKLM` System Registry.

## Capabilities

### New Capabilities
- `golang-tools-management`: Offline `debug/buildinfo` scanning of global Go binaries in `GOBIN`/`GOPATH\bin`, exact toolchain drift detection, on-demand `go list -m` outdated checks, isolated streaming `go install` / pinned rebuild / update / batch operations / safe deletion, and zero-UAC `Go Bin Dir` User `PATH` integration (justified as the Go global CLI manager counterpart to `composer-lifecycle-and-packages`, rendered inside the Go Engine Page under `"go-tools"`).

### Modified Capabilities
- `cli-interface`: Add `Go Global Tools CLI Subcommands` (`yawps go tools [list|check|install|update|rebuild|remove|path]`).
- `desktop-gui-workspace`: Add `Go Tools Sub-Tab, Popular Tool Chips and Streaming Output Console` inside the shared Engine Page (`ENGINES -> Go -> Go Tools`) and update the Go CLI cheat sheet rows.

## Impact

- **Go Backend & CLI**: `app.go`, `pkg/engines/golang/{engine.go,tools.go,tools_test.go}`, `pkg/cli/{cli.go,cli_test.go}`. *(Reuses `pkg/engines/golang/cmd_{windows,other}.go`, `pkg/engines/golang/settings.go` `parseGoEnvFile`, and `pkg/platform/env.go`.)*
- **Desktop UI & Bindings**: `src/gui/renderer/{index.html,styles.css,app.js,bridge.js}`, `src/gui/renderer/wailsjs/go/main/{App.js,App.d.ts}`, `src/gui/renderer/wailsjs/go/models.ts`, `test/renderer.test.js`.
- **Docs**: `README.md`, `TODO.md`.
- **Windows APIs & Zero-UAC Invariants**: Modifies only standard-user `HKCU\Environment\Path` (preserving `REG_EXPAND_SZ` + broadcasting `user32.dll!SendMessageTimeoutW` `WM_SETTINGCHANGE`), executes `go.exe` hidden with `SysProcAttr{HideWindow: true}`, reads PE binaries cleanly in-process via `debug/buildinfo`, and detects Windows sharing violations / `Access is denied` errors with actionable guidance. Does not touch `HKLM` or NTFS directory junctions.
