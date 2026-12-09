# Proposal

## Why

YAWPS currently hardcodes PHP across its storage paths (`versions/`, `current`), IPC surface (24 flat PHP/Composer RPCs), CLI commands (`yawps install`, `yawps list`), desktop sidebar, and dual Go/Wails + Node/Electron backends. Broadening YAWPS into a one-stop, zero-UAC portable workstation manager for multiple programming engines (PHP, Go, Java, Python, Node) and companion tools (Composer, Git, Maven, Gradle, `uv`) requires a clean architectural foundation first—reorganizing Milestone 1 around a single Go/Wails runtime, an extensible engine/tool registry, namespaced workstation storage, and a multi-engine UI shell while migrating PHP and Composer cleanly onto it.

## What Changes

- **Brand & Version Scope (`0.2.0`)**: Keep the repository (`eldinbiz/yawps`), Go module (`yawps`), executable (`yawps.exe`), and root storage (`%USERPROFILE%\.yawps`, `YAWPS_HOME` / `WIN_PHP_HOME` / legacy `.win-php` fallback), while adopting the recursive acronym tagline **"YAWPS - YAWPS Ain't a Windows PHP-only Switcher"** across the desktop shell, CLI help, and Windows PE metadata.
- **Explicit Runtime & File Scope (All layers affected)**:
  - **Go/Wails (`main.go`, `app.go`, `pkg/`)**: Refactor flat `pkg/core/` into modular packages (`pkg/platform/`, `pkg/runtime/`, `pkg/engines/php/`, `pkg/tools/composer/`, and strict multi-engine `pkg/cli/`). Replace the 24 flat PHP/Composer Wails methods with workspace, generic engine/tool, PHP-specific, and Composer-specific RPCs and multi-entity event payloads.
  - **Node/Electron Retirement (`bin/`, `src/cli/`, `src/core/`, `src/gui/{main,preload}.js`, wrappers) — **BREAKING** **: Retire and remove the Node/Electron backend, `win-php` / Node wrapper scripts (`bin/yawps.js`, `bin/win-php.js`, `yawps.cmd`, `yawps.ps1`, `win-php.cmd`, `win-php.ps1`), `build/installer.nsh`, `package-lock.json`, and Electron packaging/CI jobs. Retain zero-dependency Node test execution (`node --test test/renderer.test.js`) for frontend verification.
  - **Shared UI (`src/gui/renderer/`)**: Keep the Wails-embedded Neo-Raw Hybrid Light/Dark vanilla SPA (`index.html`, `styles.css`, `app.js`, `bridge.js`, regenerated `wailsjs/`). Reorganize the shell into a strictly global `68px` Top Bar (workspace health, theme toggle, refresh), a dynamic `250px` Split Vertical Sidebar (`ENGINES`: PHP; `TOOLS`: Composer — working entries only in Milestone 1), a **PHP Engine Page** (per-engine active header with quick switcher, PATH pill, and Enable/Disable toggle + 5 horizontal sub-tabs: `Installed`, `Download`, `Extensions`, `PHP Settings`, `Environment & PATH`), and a **Composer Tool Page** under `TOOLS`.
  - **Build, Packaging & Docs (`build.sh`, `build.cmd`, `wails.json`, `build/windows/info.json`, `.github/workflows/build-windows.yml`, `README.md`, `TODO.md`)**: Streamline to Go/Wails-only `windows/amd64` portable builds (`0.2.0`), add `go test ./...` and `node --test` CI checks, update `README.md` / `TODO.md`, and add Go `*_test.go` unit test coverage.
- **Workstation Storage Layout & Idempotent Legacy Migration — **BREAKING** **:
  - Namespace managed assets under `<baseDir>/engines/php/{current,versions,downloads}` and `<baseDir>/tools/composer/bin`, backed by active `<baseDir>/config.json` state (`schemaVersion: 2`, per-engine/tool activation flags).
  - Run an idempotent startup migration detecting legacy flat `versions/php-*`, `current`, `downloads/*.zip`, and `bin/composer*`, relocating them into the new tree, recreating NTFS junctions, swapping `HKCU\Environment\Path` entries, and reporting Windows file locks cleanly with retry capability instead of corrupting partial state.
- **Engine/Tool Abstraction & Workstation Activation**:
  - Introduce `Engine` and `Tool` lifecycle contracts in `pkg/runtime/`, including **Enable/Disable** workstation activation semantics (disabling removes an engine's `PATH`/env vars and unlinks `current` without deleting installed versions; enabling restores them).
  - Extend `pkg/platform/` archive and environment primitives to support `.zip` and NuGet `.nupkg` extraction (with optional inner root prefix stripping such as `tools/` for future Python packages) and named `HKCU\Environment` user variables alongside `Path`.
- **Strict Multi-Engine CLI — **BREAKING** **:
  - Remove bare PHP command aliases (`yawps list`, `yawps install`, `yawps use`, `yawps ext`, `yawps env`, `yawps cache`, `yawps uninstall`) in favor of `yawps php <subcommand>`, alongside `yawps composer <subcommand>`, `yawps status`, `yawps cleanup [--purge]`, `yawps gui|ui`, `yawps version`, and `yawps help`.
- **Single-Runtime Quality & Parity Fixes**:
  - Fix Wails `php.ini` dotted directive key handling (`date.timezone`, `opcache.enable`) and literal-safe regex replacement, `UpdateVersion` DTO (`UpdateResult`) and migration target ID lookup, `OpenFolder()` defaulting to `<baseDir>`, `HKCU\Environment\Path` `REG_EXPAND_SZ` preservation, `composer.go` stdout/stderr pipe race and POSIX shim, `installer.go` SHA256 read error propagation and initial `php.ini` web defaults, `PathStatus` non-nil slices, and Go CLI `php update <ver>`, `php cache clean [ver]`, `composer require -v`, and non-zero error exit codes.
- **Windows OS APIs & Zero-UAC Constraints**:
  - Preserve strict standard-user zero-UAC execution (`build/windows/wails.exe.manifest` omitting `requestedExecutionLevel` elevation) gated by `ntdll.dll!RtlGetVersion` and `user32.dll!MessageBoxW` (`Windows 10/11` `major >= 10`), `kernel32.dll!AttachConsole(-1)`, NTFS directory junctions via `cmd.exe /c mklink /J` and `rmdir`, `HKCU\Environment` registry edits via `golang.org/x/sys/windows/registry` (`REG_EXPAND_SZ` preserved for `Path`, `REG_SZ` for named vars), and `user32.dll!SendMessageTimeoutW` (`WM_SETTINGCHANGE`).
- **Deferred to Milestone 2+**:
  - Go engine (Milestone 2 PoC), Java engine, Python engine (via NuGet `.nupkg`), Node engine, and additional tools (`Git`, `Maven`, `Gradle`, `uv`) are intentionally out of scope for Milestone 1 implementation.

## Capabilities

### New Capabilities

- `engine-and-tool-registry`: Multi-engine and companion-tool lifecycle contracts, dynamic sidebar/workspace registration, workstation Enable/Disable activation semantics (`config.json` persistence, PATH/env/junction toggling without deleting versions), tool-to-engine dependency binding, and aggregate workspace health reporting.

### Modified Capabilities

- `platform-runtime-and-storage`: Retire Node runtime; introduce Go-only `pkg/platform/` storage layout (`engines/<id>/`, `tools/<id>/`, `config.json`), idempotent lock-safe legacy migration, `HKCU\Environment` named variable + `REG_EXPAND_SZ` `Path` edits, `.zip`/`.nupkg` prefix-stripping extractor, Wails external URL helper, `OpenFolder` root default, and updated `window.api` multi-engine RPC/event bridge.
- `desktop-gui-workspace`: Move to Go/Wails-only shell (`YAWPS - YAWPS Ain't a Windows PHP-only Switcher`), strictly global Top Bar, dynamic `ENGINES` (`PHP`) + `TOOLS` (`Composer`) sidebar, PHP Engine Page with own active header + 5 horizontal sub-tabs (absorbing `Environment & PATH`), standalone Composer Tool Page, legacy migration alert banner, and canonical `UpdateResult` + dotted `php.ini` directive bindings.
- `cli-interface`: **BREAKING** Remove Node CLI and `win-php` shell wrappers; drop bare PHP aliases and require `yawps php <subcommand>`; add `yawps status` and `yawps php enable|disable`; align `php update <version>`, `php cache clean [version]`, `composer require -v`, and non-zero error exit codes.
- `portable-build-and-packaging`: Remove Electron/NSIS packaging (`build/installer.nsh`, `build_electron` CI job, Electron/CLI npm deps); update Wails metadata (`0.2.0`, new product name) and `build.sh`/`build.cmd`; add automated Go `*_test.go` + `node:test` CI verification and updated `README.md`.
- `php-release-catalog-and-installer`: Refactor PHP release catalog and installer onto Go-only `pkg/engines/php/` + `pkg/platform/archive` under `engines/php/{versions,downloads}`, propagate SHA256 read errors, fix primary/fallback error handling, and standardize fresh `php.ini` web-stack bootstrap defaults.
- `php-version-switching-and-path`: Refactor PHP discovery, NTFS junction switching (`engines/php/current`), `UninstallVersion`, and multi-engine `FullCleanup` to Go-only with `REG_EXPAND_SZ` preservation, non-nil `ActiveLocations`, and `Enable`/`Disable` integration.
- `php-ini-and-extension-management`: Refactor `ResolveVersionDir`, extension listing/toggling, and `php.ini` directives onto `pkg/engines/php/` using canonical 7 dotted keys, literal-safe replacement, and missing-`php.ini` consistency.
- `php-patch-updater`: Refactor PHP patch discovery and side-by-side upgrade onto `pkg/engines/php/`, returning canonical `UpdateResult`, fixing raw `versionId` migration lookup, and respecting engine-namespaced storage.
- `composer-lifecycle-and-packages`: Refactor Composer onto Go-only `pkg/tools/composer/` under `tools/composer/bin/`, enforce active+enabled PHP engine gating, fix POSIX `composer` shim (`php ...`) and `ansiRegex`, synchronize stdout/stderr pipes before `cmd.Wait()`, sort global packages deterministically, and report accurate `cacheDeleted` status.

## Impact

- **Affected Code**: `main.go`, `app.go`, `pkg/platform/*` (new), `pkg/runtime/*` (new), `pkg/engines/php/*` (new), `pkg/tools/composer/*` (new), `pkg/cli/*`, `pkg/core/*` (retired/replaced), `src/gui/renderer/{index.html,styles.css,app.js,bridge.js,wailsjs/*}`, `test/renderer.test.js`, `build.sh`, `build.cmd`, `wails.json`, `build/windows/info.json`, `.github/workflows/build-windows.yml`, `package.json`, `README.md`, `TODO.md`.
- **Removed Files**: `bin/{yawps,win-php}.js`, `src/cli/*`, `src/core/*`, `src/gui/{main,preload}.js`, `yawps.{cmd,ps1}`, `win-php.{cmd,ps1}`, `build/installer.nsh`, `package-lock.json`.
- **APIs & Contracts**: Breaking redesign of `window.api` / `App` Wails bindings and CLI command hierarchy (`yawps php ...`, no bare PHP aliases); `wailsjs/` generated TypeScript/JS bindings updated to match `app.go`.
- **Testing & Verification**: Introduces automated `GOOS=windows GOARCH=amd64 go test ./...` (`*_test.go`) across platform/runtime/PHP/Composer/CLI packages alongside `node --test test/renderer.test.js` and `GOOS=windows GOARCH=amd64 go vet ./...`.
