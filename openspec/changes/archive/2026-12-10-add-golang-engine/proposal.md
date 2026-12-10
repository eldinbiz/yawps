# Proposal

## Why

YAWPS `v0.2.0` established a multi-engine registry (`pkg/runtime/`), namespaced storage (`<baseDir>/engines/<id>/`), generic `Engine*` Wails RPC bindings (`app.go`, `bridge.js`), and a dynamic sidebar, yet PHP remains the sole registered engine while the CLI router (`pkg/cli/cli.go`) and Desktop GUI Engine Page (`src/gui/renderer/`) are still hardcoded to PHP. Adding **Go (Golang)** as the second managed engine delivers zero-UAC Go version switching and toolchain installation on Windows and forces the CLI and Desktop UI seams to become genuinely multi-engine for subsequent runtimes (`Java`, `Python`, `Node`).

This proposal is **Change 1 of a 3-change sequential Go roadmap**:
1. `add-golang-engine` (this change): Core Go engine lifecycle + shared multi-engine CLI and GUI generalization.
2. `add-golang-settings` (follow-up): `Go Settings` sub-tab backed by `go env -w / -u` (`%APPDATA%\go\env`), OS-env shadow warnings, and `GOBIN` / `GOPATH\bin` User `PATH` toggling.
3. `add-golang-tools` (follow-up): `Go Tools` sub-tab for inspecting (`debug/buildinfo`), installing, updating, and removing global `go install` binaries.

## What Changes

- **Explicit Runtime & File Scope**:
  - **Go/Wails (`main.go`, `app.go`, `pkg/`)**: Affects `main.go` (registering the Go engine), `app.go` (removing the PHP-specific `"nts"` default from generic `App.EngineInstall`), `pkg/runtime/` (ensuring `FullCleanup` reports engine environment variable cleanup accurately in `CleanupResult.EnvVarsRemoved`), `pkg/engines/golang/` (new Go engine package and tests), and `pkg/cli/` (refactoring shared engine command handlers and adding `yawps go ...`).
  - **Node/Electron (`bin/`, `src/cli/`, `src/core/`, `src/gui/{main,preload}.js`)**: Already retired in `v0.2.0` and unaffected; only zero-dependency renderer tests (`test/renderer.test.js`) are updated alongside the shared UI.
  - **Shared UI (`src/gui/renderer/`)**: Affects `index.html`, `styles.css`, and `app.js` (converting the hardcoded PHP Engine Page into a capability-driven Engine Page supporting both `PHP` and `Go`, while preserving `Composer` under `TOOLS`). `src/gui/renderer/bridge.js` and `src/gui/renderer/wailsjs/` (`App.js`, `App.d.ts`, `models.ts`) require no new RPC methods in Change 1 and are verified for alignment.
  - **Build/Packaging & Docs**: Build scripts (`build.sh`, `build.cmd`, `wails.json`, `.github/workflows/build-windows.yml`) require no structural changes; `README.md` and `TODO.md` are updated to document Go engine usage and multi-engine status.
- **Go Engine (`pkg/engines/golang/`, `ID: "go"`, `DisplayName: "Go"`)**:
  - Name the Go package `golang` (`pkg/engines/golang`) because `go` is a reserved keyword in Go, while `Engine.ID()` returns `"go"`.
  - Expose capabilities `["installed", "download", "env"]`, reserving `"go-settings"` for Change 2 (`add-golang-settings`) and `"go-tools"` for Change 3 (`add-golang-tools`).
  - Fetch official releases from `https://go.dev/dl/?mode=json&include=all`, filtering to `os == "windows"` and `kind == "archive"` across `amd64` (default), `386`, and `arm64`. Primary downloads target `https://go.dev/dl/<filename>` with `https://dl.google.com/go/<filename>` as fallback, using atomic `.part` transfers, mandatory SHA-256 verification, and `platform.ExtractZipOptions{StripPrefix: "go/"}` extraction under `<baseDir>/engines/go/versions/go-<ver>-<arch>/`.
  - Filter to stable releases (`type: "stable"`) by default while supporting optional RC/Beta pre-releases (`type: "unstable"`), and compare versions with Go-aware precedence (handling 2-part tags such as `1.20` alongside `stable > rc > beta` ordering).
  - Apply **Option A (Non-Invasive) Windows Environment Wiring**: create the NTFS junction `<baseDir>\engines\go\current`, prepend `<baseDir>\engines\go\current\bin` (`PathEntry`) to User `PATH`, and set `HKCU\Environment\GOROOT = <baseDir>\engines\go\current`. On `Disable()`, `RemovePath()`, final-version `Uninstall()`, or `FullCleanup()`, delete `HKCU\Environment\GOROOT` **only** if its current value points to `<baseDir>\engines\go\current`, preserving any unrelated user-configured `GOROOT`. Leave `GOPATH` and `GOTOOLCHAIN` unmodified in Change 1 while displaying `GOROOT` and detected `GOPATH` (`%GOPATH%` or `%USERPROFILE%\go`) in `Environment & PATH`.
- **Multi-Engine Plumbing & CLI (`app.go`, `pkg/runtime/registry.go`, `pkg/cli/cli.go`)**:
  - Move PHP's `"nts"` flavor fallback exclusively inside `pkg/engines/php` instead of defaulting empty `opts.Type` to `"nts"` inside `App.EngineInstall`.
  - Refactor `pkg/cli/cli.go` to dispatch shared engine subcommands across registered engines (`yawps go list|ls|list-remote|available|install|use|current|update|uninstall|remove|rm|enable|disable|env|cache`), invoking `go.exe version` for `yawps go current`, reporting `GOROOT`, detected `GOPATH`, and `go.exe` precedence in `yawps go env`, and updating `yawps status` and `yawps --help`.
- **Capability-Driven Desktop GUI (`src/gui/renderer/`)**:
  - Replace the PHP-only `#view-engine-php` surface with a capability-driven Engine Page hosting `PHP` and `Go` using per-engine state maps, capability-gated sub-tabs (so `Go` displays `Installed`, `Download`, and `Environment & PATH` now while leaving clean slots for `Go Settings` and `Go Tools`), Go Download filters (`Stable` vs `All (incl. RC & Beta)`, `amd64`/`386`/`arm64`, search + compact branch selector), Go Installed cards without PHP-only `php.ini`/Extensions controls, an `EnvVars` section in `Environment & PATH`, exact-directory `pathEntry || currentLink` precedence matching, and an engine-aware CLI cheat sheet.
  - Retain the **Model A** sidebar boundary: `Composer` remains under `TOOLS` in the sidebar, while Go-specific sub-tabs live inside `ENGINES -> Go`.
- **Windows OS APIs & Zero-UAC Constraints**:
  - All Go engine operations preserve standard-user zero-UAC execution (`build/windows/wails.exe.manifest` without elevation), gated by `ntdll.dll!RtlGetVersion` + `user32.dll!MessageBoxW` (`Windows 10/11`), managing NTFS directory junctions via `cmd.exe /c mklink /J` and `rmdir`, preserving `REG_EXPAND_SZ` on `HKCU\Environment\Path`, writing/deleting `HKCU\Environment\GOROOT` (`REG_SZ`), and broadcasting `WM_SETTINGCHANGE` via `user32.dll!SendMessageTimeoutW`.
- **Deferred to Follow-Up Changes**:
  - Change 2 (`add-golang-settings`) for `go env -w/-u` management (`GOPATH`, `GOBIN` + User `PATH` toggle, `GOTOOLCHAIN`, `CGO_ENABLED`, `GOPROXY`, `GOPRIVATE`, `GOSUMDB`) and Change 3 (`add-golang-tools`) for `go install` binary inspection and management are out of scope for Change 1.

## Capabilities

### New Capabilities

- `golang-engine-lifecycle`: Official Go release catalog parsing and resolution (`go.dev/dl/?mode=json&include=all`), SHA-256 verified zip installation with `StripPrefix: "go/"`, installed version discovery and Go-aware semver comparison, zero-UAC NTFS junction switching with `current\bin` `PATH` and safe `GOROOT` wiring, branch/pre-release updates, uninstallation, and download cache cleanup.

### Modified Capabilities

- `engine-and-tool-registry`: Register `go` alongside `php` at startup, remove the PHP-only `"nts"` default from generic `App.EngineInstall`, and reflect engine environment variable cleanup status in `FullCleanup` (`CleanupResult.EnvVarsRemoved`).
- `cli-interface`: Generalize engine CLI command routing to support `yawps go <subcommand>` (`go.exe version`, `--arch`/`--unstable`/`--all` flags, `GOROOT`/`GOPATH` in `go env`) alongside `yawps php ...`, and include Go in `yawps status` and `--help`.
- `desktop-gui-workspace`: Generalize the Engine Page into a capability-driven workspace view supporting both `PHP` and `Go`, rendering Go Download filters, Go Installed cards, `EnvVars` (`GOROOT`/`GOPATH`) and exact `PathEntry` precedence in `Environment & PATH`, and an engine-aware CLI cheat sheet while keeping `Composer` under `TOOLS`.

## Impact

- **Affected Code**: `main.go`, `app.go`, `pkg/runtime/registry.go`, `pkg/runtime/registry_test.go`, `pkg/engines/golang/*` (new), `pkg/cli/cli.go`, `pkg/cli/cli_test.go`, `src/gui/renderer/index.html`, `src/gui/renderer/styles.css`, `src/gui/renderer/app.js`, `test/renderer.test.js`, `README.md`, `TODO.md`.
- **APIs & Contracts**: Reuses the existing generic 10-method `Engine*` Wails/IPC contract in `app.go`, `src/gui/renderer/bridge.js`, and `src/gui/renderer/wailsjs/` with no breaking RPC signature changes; updates `App.EngineInstall` to delegate default release `type` to each engine.
- **Testing & Verification**: Adds Go unit tests (`pkg/engines/golang/*_test.go`, `pkg/runtime/registry_test.go`, `pkg/cli/cli_test.go`) and JS renderer tests (`test/renderer.test.js`), verified via `GOOS=windows GOARCH=amd64 go vet ./...`, `GOOS=windows GOARCH=amd64 go build ./...`, `go test -race ./...`, `node --check`, and `node --test test/renderer.test.js`.
