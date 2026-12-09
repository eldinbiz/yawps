# Spec Delta

## REMOVED Requirements

### Requirement: Electron Portable and NSIS Packaging With Windows Hooks

**Reason**: The Node/Electron runtime and NSIS installer (`build/installer.nsh`, `electron-builder` targets, `package-lock.json`) are retired in favor of a single portable zero-UAC Go/Wails binary (`yawps.exe`).
**Migration**: Build and distribute the standalone Wails executable (`dist/yawps.exe`) via `./build.sh`, `build.cmd`, or the `build-wails` GitHub Actions job.

## MODIFIED Requirements

### Requirement: Zero-UAC Portable Go and Wails Build Scripts

`build.sh` and `build.cmd` SHALL compile `dist/yawps.exe` (`windows/amd64`) using a portable Go toolchain matching `go.mod` (`1.27.0+`) under `.tools/go/` and portable Wails CLI (`v2.17.0`) under `.tools/wails/` without administrator rights or global installs.

#### Scenario: Portable Build Succeeds With Local Go Toolchain

- **WHEN** `.tools/go/bin/go.exe` exists and the user runs `./build.sh` or `build.cmd` on Windows
- **THEN** Wails CLI `v2.17.0` is resolved or compiled under `.tools/wails` (`GOPATH` = `.tools/wails`, `GOBIN` unset or `.tools/wails/bin`), `wails build -platform windows/amd64` executes with forwarded flags (such as `-upx`), and `build/bin/yawps.exe` is copied to `dist/yawps.exe`

#### Scenario: CMD Fallback Without Invoking System32 Bash or PowerShell

- **WHEN** `build.cmd` runs on a machine without Git Bash (`%LOCALAPPDATA%\Programs\Git\bin\bash.exe`, `%ProgramFiles%\Git\bin\bash.exe`, `%ProgramFiles(x86)%\Git\bin\bash.exe`, or `where git.exe` excluding `C:\Windows\System32\bash.exe`)
- **THEN** `build.cmd` executes its pure CMD fallback without invoking PowerShell

#### Scenario: Missing Portable Go Aborts Build Clearly

- **WHEN** neither `.tools/go/bin/go.exe` nor `.tools/go/go/bin/go.exe` exists
- **THEN** `build.sh` and `build.cmd` print extraction instructions aligned with `go.mod` (`go1.27.0` / `https://go.dev/dl/`) and exit with status `1`
- **AND** `package.json` keeps only `build:wails`, `build:wails:upx`, `dist:wails`, and `"test": "node --test test/renderer.test.js"` without Electron scripts or runtime dependencies

### Requirement: Wails Application Metadata and Zero-UAC DPI Manifest

Wails packaging SHALL embed `src/gui/renderer` without a frontend bundler (`wails.json`), populate Windows PE resources (`build/windows/info.json`), and apply `build/windows/wails.exe.manifest` declaring Common-Controls v6 and `permonitorv2,permonitor` DPI awareness without UAC elevation.

#### Scenario: Wails Config Embeds Vanilla Renderer Assets

- **WHEN** Wails builds the `windows/amd64` target using `wails.json`
- **THEN** `frontend:install` and `frontend:build` are skipped, `src/gui/renderer` is embedded into the binary, and PE metadata uses `productName: "YAWPS - YAWPS Ain't a Windows PHP-only Switcher"` and `productVersion: "0.2.0"`

### Requirement: GitHub Actions Windows Portable Build Workflow

`.github/workflows/build-windows.yml` SHALL provide a Go/Wails-only Windows pipeline (`windows-latest`) that runs `go vet ./...`, `go test ./...`, JS syntax/renderer checks, `wails build`, CLI `--version`/`status` smoke tests, and publishes `.exe`, `.zip`, and `.sha256` artifacts.

#### Scenario: Default Wails-Only CI Dispatch

- **WHEN** `build-windows.yml` runs on `workflow_dispatch` (or `push`/`pull_request`)
- **THEN** `build-wails` runs `go vet ./...`, executes `go test ./...` and `node --test test/renderer.test.js`, installs `wails@v2.17.0`, builds `wails build -clean -platform windows/amd64 -trimpath`, asserts `yawps.exe --version` and `yawps.exe status` exit `0`, and uploads `yawps.exe`, `yawps-v0.2.0-windows-amd64-wails.zip`, and `yawps-wails-windows-amd64.sha256`

#### Scenario: Optional Electron Portable CI Build

- **WHEN** inspecting `.github/workflows/build-windows.yml` after Electron retirement
- **THEN** `build_electron` input and the `build-electron` job are removed so CI targets only the Go/Wails portable executable

### Requirement: Repository Ignore Rules, Documentation and Test Baseline

`.gitignore` SHALL exclude `/build/bin/`, `/dist/`, `/.tools/`, `node_modules/`, and compiled binaries while preserving `build/appicon.png` and `build/windows/*`, `README.md` SHALL document the multi-engine Wails architecture, and automated Go and renderer tests SHALL run cleanly.

#### Scenario: Cross-Platform Static Checks Pass Without Automated Test Files

- **WHEN** `GOOS=windows GOARCH=amd64 go vet ./...`, `GOOS=windows GOARCH=amd64 go test ./...`, and `node --test test/renderer.test.js` run in the repository root
- **THEN** `go vet` exits `0` cleanly, `*_test.go` unit test suites across `pkg/platform`, `pkg/runtime`, `pkg/engines/php`, `pkg/tools/composer`, and `pkg/cli` compile and run, and `package.json` defines `"test": "node --test test/renderer.test.js"` passing with zero npm dependencies

#### Scenario: README.md Baseline Documentation Scope

- **WHEN** inspecting `README.md` against the codebase
- **THEN** `README.md` documents `YAWPS - YAWPS Ain't a Windows PHP-only Switcher`, Windows 10/11 + WebView2 + zero-UAC requirements, Go `1.27.0` portable/global Wails builds, `YAWPS_HOME`/`WIN_PHP_HOME`/`.win-php` storage under `engines/` + `tools/`, and strict `yawps status` / `yawps php ...` / `yawps composer ...` CLI commands
