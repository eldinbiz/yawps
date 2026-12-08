# Tasks

## 1. Retire Node/Electron Backend & Streamline Wails Packaging

- [x] 1.1 Remove retired Node/Electron backend files (`bin/yawps.js`, `bin/win-php.js`, `src/cli/index.js`, `src/core/*.js`, `src/gui/main.js`, `src/gui/preload.js`, `yawps.cmd`, `yawps.ps1`, `win-php.cmd`, `win-php.ps1`, `build/installer.nsh`, `package-lock.json`); verify `package.json` strips Electron/CLI dependencies and defines `"test": "node --test test/renderer.test.js"` while preserving zero-dependency renderer tests.
- [x] 1.2 Update `wails.json`, `build/windows/info.json`, `build.sh`, `build.cmd`, and `.github/workflows/build-windows.yml` to `"YAWPS - YAWPS Ain't a Windows PHP-only Switcher"` (`0.2.0`), update `build.sh`/`build.cmd` Go instructions from `go1.22.x` to `go1.27.0` with clean `GOBIN` isolation, and remove `build_electron` CI inputs/jobs while adding `go test ./...` and `node --test` CI steps; verify `.github/workflows/build-windows.yml` syntax and `build.sh` with `bash -n build.sh`.

## 2. Implement Shared Zero-UAC Platform Layer (`pkg/platform/`)

- [x] 2.1 Implement `pkg/platform/oscheck.go` and `pkg/platform/paths.go` preserving `YAWPS_HOME` > `WIN_PHP_HOME` > `.win-php` > `.yawps`, fail-closed `ntdll.dll!RtlGetVersion` diagnostics, and namespaced path helpers (`engines/<id>/{versions,downloads,current}`, `tools/<id>/bin`, `config.json`); verify with `pkg/platform/paths_test.go` covering precedence and path normalization.
- [x] 2.2 Implement `pkg/platform/env.go` and `pkg/platform/junction.go` behind testable registry/junction interfaces supporting `REG_EXPAND_SZ`-preserving `Path` mutations, non-`ErrNotExist` read error checks, named `HKCU\Environment` variable set/delete, `WM_SETTINGCHANGE`, exact path-boundary precedence scanning, and NTFS junction create/read/remove; verify with `pkg/platform/env_test.go` and `GOOS=windows GOARCH=amd64 go vet ./pkg/platform/...`.
- [x] 2.3 Implement `pkg/platform/archive.go` supporting streaming HTTP download to `.part` temp files with primary/fallback error propagation, mandatory `computeSHA256` error checking, and zip-slip-safe `.zip`/`.nupkg` extraction with optional `StripPrefix` (e.g. `"tools/"`); verify with `pkg/platform/archive_test.go` covering `.zip`/`.nupkg` prefix stripping, zip-slip rejection, fallback HTTP handling, and checksum error propagation.
- [x] 2.4 Implement `pkg/platform/config.go` (`schemaVersion: 2` atomic read/write) and `pkg/platform/migrate.go` for idempotent legacy flat-layout (`versions/php-*`, `current`, `downloads/*.zip`, `bin/composer*`) relocation into `engines/php/` and `tools/composer/bin/`, User `PATH` replacement, and lock-safe `MigrationStatus` reporting; verify with `pkg/platform/migrate_test.go` covering clean migration, locked-directory failure, and idempotent re-run.

## 3. Implement Engine & Tool Registry (`pkg/runtime/`)

- [x] 3.1 Create `pkg/runtime/types.go`, `pkg/runtime/engine.go`, `pkg/runtime/tool.go`, and `pkg/runtime/registry.go` defining `Engine` and `Tool` interfaces, canonical DTOs (`WorkspaceState`, `WorkspaceHealth`, `EngineSummary`, `EngineState`, `ToolSummary`, `VersionInfo`, `PathStatus`, `UpdateItem`, `UpdateResult`, `UninstallResult`, `CleanupResult`), `EngineSetEnabled`/`Disable` workstation wiring without deleting versions, and multi-engine `FullCleanup`; verify with `pkg/runtime/registry_test.go` covering Enable/Disable state persistence, dependency checks, `WorkspaceHealth`, and non-nil slices.

## 4. Migrate PHP Engine (`pkg/engines/php/`)

- [x] 4.1 Implement PHP release catalog, query resolver, installer, and cache cleaner in `pkg/engines/php/` using `pkg/platform/archive` under `engines/php/{versions,downloads}` and bootstrapping fresh `php.ini` files (`extension_dir = "ext"`, `date.timezone = UTC`, 8 starter extensions); verify with `pkg/engines/php/installer_test.go` covering query matching (`latest`, branch, exact ID), already-installed skip, and `php.ini` bootstrap.
- [x] 4.2 Implement PHP discovery, NTFS junction switcher, PATH precedence (`activeLocations`), uninstaller (`autoSwitch` + cache cleanup), extensions manager, dotted directive reader/updater (literal-safe `ReplaceAllStringFunc`, explicit missing-`php.ini` errors), and side-by-side patch updater (`UpdateResult`, resolved `InstalledID` migration lookup); verify with `pkg/engines/php/php_test.go` covering `$1` directive preservation, extension toggling, `CheckUpdates` error propagation, and `UpdateVersion` migration.

## 5. Migrate Composer Tool (`pkg/tools/composer/`)

- [x] 5.1 Implement Composer under `pkg/tools/composer/` targeting `<baseDir>/tools/composer/bin/`, enforcing active+enabled PHP engine dependency checks, writing `composer.bat` and fixed POSIX `composer` (`php "$(dirname -- "$0")/composer.phar" "$@"`) shims, setting accurate `cacheDeleted`, parsing string/array `license`/`bin` sorted deterministically, and draining stdout/stderr with `sync.Mutex` + `sync.WaitGroup` before `cmd.Wait()`; verify with `pkg/tools/composer/composer_test.go` (`go test -race` on Linux host and `GOOS=windows GOARCH=amd64 go vet ./pkg/tools/composer/...`).

## 6. Update Wails Backend, IPC Bridge & Generated Bindings

- [x] 6.1 Remove retired `pkg/core/` once replaced and update `main.go` (title `"YAWPS - YAWPS Ain't a Windows PHP-only Switcher"`, CLI exit-code propagation, startup migration hook) and `app.go` (`GetWorkspaceState`, `RetryLegacyMigration`, `OpenFolder` defaulting to `baseDir`, `OpenExternalURL` with `http`/`https` validation, generic `Engine*` RPCs, `Php*` RPCs, `Composer*` RPCs, and `{ engineId / toolId, ... }` events); verify `GOOS=windows GOARCH=amd64 go vet ./...` passes.
- [x] 6.2 Update `src/gui/renderer/bridge.js` (multi-engine `window.api` contract + resilient `EventsOn` subscription wrapper) and regenerate/align `src/gui/renderer/wailsjs/go/main/App.js`, `App.d.ts`, and `wailsjs/go/models.ts` to match `app.go` and `pkg/runtime` structs; verify with `node --check src/gui/renderer/bridge.js` and symbol parity check against `app.go`.

## 7. Refactor Multi-Engine CLI (`pkg/cli/`)

- [x] 7.1 Implement strict engine-scoped routing in `pkg/cli/` (`status`, `php <list|list-remote|install|use|current|update|uninstall|enable|disable|ext|env|cache>`, `composer <status|install|update|packages|require|remove|uninstall>`, `cleanup [--purge] [-y]`, `gui|ui`, `version`, `help`), rejecting bare PHP verbs (`list`, `install`, `use`, `ext`, `env`, etc.) with `yawps php <cmd>` guidance and exit code `1`, fixing `php update <version>`, `php cache clean [version]`, `composer require -v`, and accurate `--x86` output; verify with `pkg/cli/cli_test.go` covering routing, legacy rejection exit code `1`, and flag parsing.

## 8. Reorganize Multi-Engine Desktop UI (`src/gui/renderer/`)

- [x] 8.1 Refactor `src/gui/renderer/index.html` and `src/gui/renderer/styles.css` into the strictly global `68px` Top Bar (`WorkspaceHealth`, `#btn-theme-toggle`, Refresh), dynamic `250px` Split Vertical Sidebar (`ENGINES`: PHP; `TOOLS`: Composer; `v0.2 (Windows x64)` + `Open YAWPS Folder`), legacy migration blocked alert banner (`Retry Migration`), PHP Engine Page (Engine Header + 5 horizontal sub-tabs: `Installed`, `Download`, `Extensions`, `PHP Settings`, `Environment & PATH`), and Composer Tool Page under `TOOLS`; verify offline CSS tokens, inline SVGs, and `0` emojis/CDN refs.
- [x] 8.2 Refactor `src/gui/renderer/app.js` to consume `getWorkspaceState()`, render dynamic sidebar sections, wire PHP Engine Header (`#php-quick-switch-select`, `#php-path-status-pill`, `#php-enable-toggle`), use canonical `UpdateResult.updated` + dotted `date.timezone`/`opcache.enable` keys with custom timezone option preservation and dropdown re-sync, wire Composer dependency notice + segmented `openExternalUrl` Packagist links, and update the CLI cheat sheet; update `test/renderer.test.js` and verify `node --check src/gui/renderer/app.js` and `node --test test/renderer.test.js` pass.

## 9. Documentation, Backlog Sync & End-to-End Verification

- [x] 9.1 Update `README.md` (documenting `YAWPS - YAWPS Ain't a Windows PHP-only Switcher`, Go/Wails-only builds with Go `1.27.0`, `YAWPS_HOME` / `.win-php` storage under `engines/` + `tools/`, and strict `yawps status` / `yawps php ...` / `yawps composer ...` CLI) and update `TODO.md` marking resolved `0.2.0` Go/Wails single-runtime and retired Electron items; verify links and command examples against `pkg/cli/`.
- [x] 9.2 Run full Linux cross-checks (`GOOS=windows GOARCH=amd64 go vet ./...`, `GOOS=windows GOARCH=amd64 go test ./...`, host `go test ./...`, `node --check src/gui/renderer/bridge.js src/gui/renderer/app.js`, `node --test test/renderer.test.js`, `openspec validate rearchitect-multi-engine-workspace --strict`) and verify zero remaining references to retired Node/Electron files.
- [ ] 9.3 Run Windows build, CLI, migration, and GUI smoke checks on Windows 10/11 (`build.cmd`, `yawps.exe --version`, `yawps.exe status`, `yawps.exe php list`, legacy `.yawps` migration smoke test, and visual GUI check across Light/Dark modes, Global Top Bar, PHP Engine Header + 5 sub-tabs, Enable/Disable toggle, Composer Tool page, and `900x640` / `1100x780` bounds).

## Workflow follow-up

- Run `openspec validate --all --strict` and verify implementation completeness via `openspec-verify-change` before archiving this change.
- Run `openspec-archive-change` once Windows verification passes to sync all 10 capability deltas into `openspec/specs/`.
