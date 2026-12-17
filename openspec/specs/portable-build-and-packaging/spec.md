# Portable Build and Packaging Specification

## Purpose

Compile standalone `windows/amd64` Go/Wails executables with zero UAC using portable toolchains in `.tools/`, package Electron portable and NSIS installers with Windows 10+ and uninstall hooks, automate Windows artifact builds in GitHub Actions, and maintain repository ignore/documentation conventions.

## Requirements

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

### Requirement: Node and Node Package Manager Test, CI and Documentation Coverage

The build and verification baseline SHALL add Go unit tests for Node and `pkgman`, renderer tests for the manager matrix, Windows-targeted static checks, CI smoke checks for Node and all manager groups, and README/TODO coverage, without adding a new build toolchain or Go module dependency.

#### Scenario: Windows-Targeted Go Checks Cover New Packages

- **WHEN** `GOOS=windows GOARCH=amd64 go vet ./...` and `GOOS=windows GOARCH=amd64 go test ./...` run in the repository root
- **THEN** they exit `0`, and `pkg/engines/nodejs` plus `pkg/tools/pkgman` suites exercise catalog/install/switch/update/uninstall, manager detection, npm/pnpm/Yarn Classic/Yarn Modern adapters, reserved-name rejection, manager-independent presets, Corepack resolver/install/enable/disable/set-version, read-only status exit `0`, outdated exit-code-1-as-data and Yarn Classic degradation, manager status/drift/state/PATH ownership, settings masking, global package operations, cache capability matrix, conflicts, and cleanup

#### Scenario: Renderer Tests and Syntax Checks Cover Node and Manager Views

- **WHEN** `node --check` runs on modified `src/gui/renderer/*.js` files and `npm test` runs
- **THEN** syntax checks exit `0`, and renderer tests cover Node sub-tab capability gating, `Meta` badges, `TOOLS -> Node Package Managers`, manager selector switching, npm/pnpm/Yarn Classic/Yarn Modern panes, Corepack card, Yarn Modern notice, per-manager drift/conflict/cleanup, escaping, and `toolId` log isolation for `npm`, `pnpm`, `yarn`, and `corepack`

#### Scenario: CI Smoke Tests Exercise Node and Manager Commands

- **WHEN** `.github/workflows/build-windows.yml` runs
- **THEN** the Windows job keeps `go vet`, `go test`, renderer checks, and `wails build`, and adds non-destructive smoke checks for `yawps --help`, `yawps status`, `yawps node list`, `yawps pkgman status`, `yawps npm status`, `yawps pnpm status`, `yawps yarn status`, and `yawps corepack status` that tolerate an empty workspace and missing managers by reporting unavailable managers without a non-zero exit and without requiring downloads

#### Scenario: Documentation Covers the Manager Matrix Without a New Build Toolchain

- **WHEN** inspecting `README.md`, `TODO.md`, `go.mod`, and repository build scripts
- **THEN** `README.md` documents `ENGINES -> Node`, `TOOLS -> Node Package Managers`, `engines/node` and `tools/pkgman` storage, the `yawps node`/`npm`/`pnpm`/`yarn`/`corepack`/`pkgman` groups, npm/pnpm/Yarn/Corepack differences, and Yarn Modern project-local behavior, `TODO.md` records remaining risks, and no new Go module, Node package dependency, bundler, or build script is introduced

#### Scenario: Offline and Failure Paths Remain Tested

- **WHEN** the test suites simulate an unreachable Node catalog, missing or mismatched `SHASUMS256.txt`, missing npm CLI JS fallback, absent Corepack, failed Corepack bootstrap, missing pnpm/Yarn, unreachable manager registries, Yarn Modern global-mutation refusal, manager shim conflicts, and malformed manager configs/state
- **THEN** each case returns a descriptive error or degraded result without panicking, deleting unrelated files, editing project files, or mutating registry state

### Requirement: Dart and Flutter Test, CI and Documentation Coverage

The build and verification baseline SHALL add Go unit tests for `pkg/engines/dart` and `pkg/engines/flutter`, CLI and renderer tests, Windows-targeted `go vet`/`go test` checks, non-destructive CI smoke checks, and `README.md`/`TODO.md` updates without introducing new Go module dependencies, npm packages, or build toolchains.

#### Scenario: Windows-Targeted Go Checks Exercise Dart and Flutter Packages

- **WHEN** `GOOS=windows GOARCH=amd64 go vet ./...` and `go test ./...` run in the repository root
- **THEN** they exit `0`, and `pkg/engines/dart`, `pkg/engines/flutter`, `pkg/platform`, `pkg/runtime`, and `pkg/cli` suites cover GCS SemVer sorting, `releases_windows.json` parsing, `.sha256sum`/inline SHA-256 verification and mismatch aborts, `StripPrefix` extraction, `dart.exe`/`dart.bat` shadowing detection, `.bat` `cmd.exe /c` invocation, same-minor updates, and uninstall/cleanup

#### Scenario: Renderer Tests, CI Smoke Checks and Documentation Stay Aligned

- **WHEN** `node --check src/gui/renderer/app.js`, `npm test`, and `.github/workflows/build-windows.yml` smoke steps run
- **THEN** syntax and renderer tests validate `dart` and `flutter` views, filter bars, metadata badges, read-only env tags, and cheat sheets, CI adds non-destructive `yawps dart list` and `yawps flutter list` smoke checks exiting `0` on an empty workspace, and `README.md`/`TODO.md` document both engines with zero new `go.mod` or `package.json` dependencies
