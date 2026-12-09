# Design

## Context

See `proposal.md` for motivation and capability mapping. YAWPS currently couples PHP-only storage (`<baseDir>/{versions,current,downloads,bin}`), a 24-method flat `App` RPC surface, flat CLI verbs, and a PHP-specific 6-tab UI across two separate backends (Go/Wails + Node/Electron). Retiring the Node/Electron runtime leaves Go/Wails (`main.go`, `app.go`, `pkg/`) + the embedded vanilla SPA (`src/gui/renderer/`) as the single codebase, allowing Milestone 1 to establish a clean platform layer, engine/tool abstractions, and multi-engine UI shell before Milestone 2+ engines (`Go`, `Java`, `Python`, `Node`) and tools (`Git`, `Maven`, `Gradle`, `uv`) are added.

## Goals / Non-Goals

**Goals:**
- Separate cross-cutting Windows zero-UAC primitives (`pkg/platform/`) from multi-engine/tool contracts (`pkg/runtime/`) and concrete implementations (`pkg/engines/php/`, `pkg/tools/composer/`).
- Migrate existing `<baseDir>` PHP and Composer installations safely into `engines/php/` and `tools/composer/bin/`, surfacing Windows file locks cleanly for retry.
- Preserve strict zero-UAC execution (`wails.exe.manifest` without elevation, `HKCU\Environment`, NTFS junctions via `mklink /J` and `rmdir`, `ntdll.dll!RtlGetVersion` Windows 10+ gate).
- Expose a clean Go/Wails `App` -> `wailsjs/` -> `bridge.js` (`window.api`) contract and canonical DTO schemas eliminating prior runtime drift (`UpdateResult`, dotted `php.ini` keys, non-nil slices).
- Ensure every new Go package is cross-compilable and unit-testable on Linux (`GOOS=windows GOARCH=amd64 go test ./...` / `go test` via injected filesystem/registry/HTTP/exec seams).

**Non-Goals:**
- Implementing Milestone 2+ engines (`Go`, `Java`, `Python`, `Node`) or tools (`Git`, `Maven`, `Gradle`, `uv`).
- Preserving Node/Electron IPC (`src/gui/main.js`, `src/gui/preload.js`), `bin/*.js`, `*.cmd`/`*.ps1` wrappers, or NSIS packaging (`build/installer.nsh`).
- Supporting bare top-level PHP CLI aliases (`yawps install`, `yawps list`, etc.).

## Decisions

### 1. Layered Go Package Architecture (`pkg/`)
- **Decision**: Replace `pkg/core/` with four focused layers plus `pkg/cli/`:
  ```text
  pkg/
  +-- platform/          Cross-cutting Windows zero-UAC primitives & storage
  |   +-- oscheck.go     RtlGetVersion Win10/11 gate & MessageBoxW (fail-closed on NT error)
  |   +-- paths.go       <baseDir> resolution, engines/<id>/..., tools/<id>/bin
  |   +-- env.go         HKCU\Environment Path (REG_EXPAND_SZ-preserving) + named env vars + WM_SETTINGCHANGE
  |   +-- junction.go    NTFS directory junction create/read/remove (cmd /c mklink /J, rmdir)
  |   +-- archive.go     Streaming download + .part atomic file + SHA256 verify + .zip/.nupkg StripPrefix extractor
  |   +-- config.go      Atomic <baseDir>/config.json reader/writer (schemaVersion: 2)
  |   +-- migrate.go     Idempotent legacy -> engines/php & tools/composer migration with lock diagnostics
  +-- runtime/           Abstractions, canonical DTOs & Registry
  |   +-- types.go       Shared DTOs (WorkspaceState, EngineSummary, VersionInfo, PathStatus, UpdateResult, etc.)
  |   +-- engine.go      Engine interface + optional sub-capability interfaces
  |   +-- tool.go        Tool interface + DependencyCheck
  |   +-- registry.go    Engine & Tool registration, Enable/Disable orchestration, WorkspaceHealth, FullCleanup
  +-- engines/
  |   +-- php/           PHP Engine (catalog, installer, php.ini bootstrap, switcher, updater, uninstaller, ext/directives)
  +-- tools/
  |   +-- composer/      Composer Tool (status, install/update, uninstall, global packages, race-free runner)
  +-- cli/               Strict multi-engine CLI router (status, php ..., composer ..., cleanup, gui)
  ```
- **Alternatives Considered**: Keeping `pkg/core/` and adding sub-packages inside it. Rejected because `pkg/core/` tightly couples PHP paths, PHP `VersionInfo`, and Composer home directly to globals.
- **Testability Seam**: Keep OS-specific syscalls (`windows` build-tagged where needed, or behind small `EnvStore`, `JunctionOps`, `CommandRunner` interfaces) so unit tests run cleanly under `GOOS=windows GOARCH=amd64` compilation checks and host Go test suites without mutating host registry/drives.

### 2. Storage Tree, `config.json` Schema, and Idempotent Migration
- **Decision**: Move all managed engines under `<baseDir>/engines/<engineId>/` and tools under `<baseDir>/tools/<toolId>/`, persisting workstation activation in `<baseDir>/config.json`:
  ```text
  %USERPROFILE%\.yawps\               (or YAWPS_HOME / WIN_PHP_HOME / legacy .win-php)
  +-- config.json
  +-- engines\
  |   +-- php\
  |       +-- current\                (NTFS junction -> engines\php\versions\<id>\)
  |       +-- versions\php-*\
  |       +-- downloads\*.zip
  +-- tools\
      +-- composer\
          +-- bin\                    (composer.phar, composer.bat, composer)
  ```
- **`config.json` (`schemaVersion: 2`)**:
  ```json
  {
    "schemaVersion": 2,
    "migratedFromLegacy": true,
    "engines": {
      "php": {
        "enabled": true,
        "lastActiveId": "php-8.4.5-nts-x64"
      }
    },
    "tools": {
      "composer": {
        "enabled": true
      }
    }
  }
  ```
- **Migration Algorithm (`migrate.go`)**:
  1. Inspect `<baseDir>` for legacy markers: `<baseDir>/versions/php-*`, `<baseDir>/current` junction, `<baseDir>/downloads/*.zip`, or `<baseDir>/bin/composer*`. If none exist and `config.json` has `schemaVersion >= 2`, return `{ status: "ok" }`.
  2. Read legacy `<baseDir>/current` target ID (if any) before mutating.
  3. Ensure `engines/php/{versions,downloads}` and `tools/composer/bin` exist.
  4. Move each `versions/php-*` folder into `engines/php/versions/`, each `downloads/*.zip` into `engines/php/downloads/`, and `bin/composer*` into `tools/composer/bin/`.
     - **Lock Handling**: On Windows, `os.Rename` returns `ERROR_SHARING_VIOLATION` / `ERROR_ACCESS_DENIED` if a running `php.exe` or IDE holds a handle. On any move failure, migration stops immediately, restores moved siblings if safe or preserves partial source safely, leaves `<baseDir>/config.json` unmarked as migrated, and returns `MigrationStatus { status: "blocked", lockedPath, message }` so the GUI banner and CLI `status` prompt the user to close the process and invoke `RetryLegacyMigration()`.
  5. Recreate `<baseDir>/engines/php/current` pointing to `engines/php/versions/<lastActiveId>`, remove legacy `<baseDir>/current` junction, remove empty legacy `versions/`, `downloads/`, `bin/`, replace `<baseDir>\current` and `<baseDir>\bin` entries in `HKCU\Environment\Path` with `<baseDir>\engines\php\current` and `<baseDir>\tools\composer\bin`, broadcast `WM_SETTINGCHANGE`, and write `config.json`.

### 3. Workstation Enable / Disable Semantics & Extensibility Proof
- **Decision**: `EngineSetEnabled(engineId, enabled)` toggles workstation wiring non-destructively:
  - `enabled = false`: captures `lastActiveId` (if active), removes managed PATH entries (`engines/<id>/current` or `current\bin`, plus tool bin if dependent or decoupled cleanly? Note: PHP disable removes PHP PATH and PHP `current` junction; Composer stays discoverable/blocked by missing active PHP dependency without deleting Composer packages!), clears managed `HKCU\Environment` vars (like `GOROOT`/`JAVA_HOME` in M2+), unlinks `current`, broadcasts `WM_SETTINGCHANGE`, and sets `enabled: false` in `config.json`. Installed version folders remain untouched.
  - `enabled = true`: sets `enabled: true` in `config.json`; if `lastActiveId` (or any installed version) exists, recreates `current`, sets `HKCU\Environment` vars, and prepends the engine's `PathEntry()` to `HKCU\Environment\Path`.
  - Calling `EngineSwitch` or `EngineInstall` when `enabled == false` auto-enables the engine.
- **Milestone 2+ Extensibility Proof** (no core plumbing changes needed):
  - **Go Engine (`pkg/engines/go/`)**: Implements `runtime.Engine` with `PathSubdir: "bin"` (`engines/go/current/bin` in User `Path`), `EnvVars: [{ Name: "GOROOT", Value: "<baseDir>/engines/go/current" }]`, catalog parser for `https://go.dev/dl/?mode=json`, and `platform.ExtractZipOptions{ StripPrefix: "go/" }`.
  - **Python Engine (future milestone)**: Implements `runtime.Engine` with NuGet `.nupkg` catalog, `platform.ExtractZipOptions{ StripPrefix: "tools/" }`, and `PathDirs: ["<current>", "<current>\\Scripts"]`.

### 4. Wails IPC, `bridge.js`, `app.go`, `wailsjs/`, and Electron Retirement
- **Retired IPC Files**: Remove `src/gui/main.js`, `src/gui/preload.js`, `bin/yawps.js`, `bin/win-php.js`, `src/cli/index.js`, `src/core/*.js`, `yawps.{cmd,ps1}`, `win-php.{cmd,ps1}`, and `build/installer.nsh`. Keep `test/renderer.test.js` using Node's built-in `node:test` runner (zero npm deps).
- **`app.go` (`main.App`) & `src/gui/renderer/bridge.js` (`window.api`) Contract**:

| `window.api` Method (`bridge.js`) | Go `App` Binding (`app.go`) | Arguments & Return Type |
|---|---|---|
| `getWorkspaceState()` | `GetWorkspaceState()` | `-> WorkspaceState` |
| `retryLegacyMigration()` | `RetryLegacyMigration()` | `-> (MigrationStatus, error)` |
| `openFolder(targetPath)` | `OpenFolder(targetPath string)` | `-> (bool, error)` (defaults to `platform.GetBaseDir()`) |
| `openExternalUrl(rawUrl)` | `OpenExternalURL(rawURL string)` | `-> (bool, error)` (`http`/`https` check -> `runtime.BrowserOpenURL`) |
| `fullCleanup(options)` | `FullCleanup(payload map[string]interface{})` | `-> (CleanupResult, error)` |
| `engineGetState(engineId)` | `EngineGetState(engineId string)` | `-> (*EngineState, error)` |
| `engineFetchReleases(engineId)` | `EngineFetchReleases(engineId string)` | `-> ([]ReleaseInfo, error)` |
| `engineInstall(engineId, options)` | `EngineInstall(engineId string, options map[string]interface{})` | `-> (*InstallResult, error)` |
| `engineSwitch(engineId, versionId)` | `EngineSwitch(engineId string, versionId string)` | `-> (SwitchResult, error)` |
| `engineCheckUpdates(engineId)` | `EngineCheckUpdates(engineId string)` | `-> ([]UpdateItem, error)` |
| `engineUpdate(engineId, versionId)` | `EngineUpdate(engineId string, versionId string)` | `-> (*UpdateResult, error)` |
| `engineUninstall(engineId, options)` | `EngineUninstall(engineId string, options map[string]interface{})` | `-> (*UninstallResult, error)` |
| `engineSetEnabled(engineId, enabled)` | `EngineSetEnabled(engineId string, enabled bool)` | `-> (*EngineState, error)` |
| `engineFixPath(engineId)` | `EngineFixPath(engineId string)` | `-> (PathStatus, error)` |
| `engineRemovePath(engineId)` | `EngineRemovePath(engineId string)` | `-> (PathStatus, error)` |
| `phpGetExtensions(versionId)` | `PhpGetExtensions(versionId string)` | `-> ([]ExtensionInfo, error)` |
| `phpSetExtensionStatus(payload)` | `PhpSetExtensionStatus(payload map[string]interface{})` | `-> ([]ExtensionInfo, error)` |
| `phpGetDirectives(versionId)` | `PhpGetDirectives(versionId string)` | `-> (map[string]string, error)` |
| `phpUpdateDirectives(payload)` | `PhpUpdateDirectives(payload map[string]interface{})` | `-> (map[string]string, error)` |
| `composerGetStatus()` | `ComposerGetStatus()` | `-> (*ComposerStatus, error)` |
| `composerInstall()` | `ComposerInstall()` | `-> (*ComposerOperationResult, error)` |
| `composerUpdate()` | `ComposerUpdate()` | `-> (*ComposerOperationResult, error)` |
| `composerUninstall(options)` | `ComposerUninstall(payload map[string]interface{})` | `-> (*ComposerUninstallResult, error)` |
| `composerGetGlobalPackages()` | `ComposerGetGlobalPackages()` | `-> ([]ComposerGlobalPackage, error)` |
| `composerInstallGlobalPackage(payload)` | `ComposerInstallGlobalPackage(payload map[string]interface{})` | `-> (*ComposerOperationResult, error)` |
| `composerRemoveGlobalPackage(payload)` | `ComposerRemoveGlobalPackage(payload map[string]interface{})` | `-> (*ComposerOperationResult, error)` |
| `composerUpdateGlobalPackage(payload)` | `ComposerUpdateGlobalPackage(payload map[string]interface{})` | `-> (*ComposerOperationResult, error)` |
| `composerToggleGlobalBinPath(payload)` | `ComposerToggleGlobalBinPath(payload map[string]interface{})` | `-> (bool, error)` |

- **Generated Wails Bindings (`src/gui/renderer/wailsjs/`)**: Regenerate `src/gui/renderer/wailsjs/go/main/App.js`, `App.d.ts`, and `src/gui/renderer/wailsjs/go/models.ts` (matching `app.go` and `pkg/runtime` / `pkg/engines/php` / `pkg/tools/composer` structs).
- **Resilient Event Bridge (`bridge.js`)**:
  - Channels: `install-progress`, `update-progress`, `tool-progress`, `tool-log` via `onInstallProgress`, `onUpdateProgress`, `onToolProgress`, `onToolLog`.
  - If `window.runtime?.EventsOn` is not yet injected at subscription time, `bridge.js` polls briefly (`50ms` intervals up to `20` attempts) and registers once ready, returning a clean unsubscribe function that works in both immediate and deferred paths.

### 5. Canonical DTO Schemas & Serialization Contracts
All JSON struct fields use lower-camelCase, non-nil empty slices serialized as `[]`:
- `WindowsVersionInfo`: `{ isWindows: bool, isSupported: bool, major: uint32, minor: uint32, build: uint32, kernel: string, osName: string, errorMessage: string }`
- `MigrationStatus`: `{ status: "ok"|"migrated"|"blocked", migratedFromLegacy: bool, lockedPath: string, message: string }`
- `WorkspaceHealth`: `{ totalEngines: int, enabledEngines: int, activeEngines: int, totalTools: int, installedTools: int, pathWarnings: int, migrationBlocked: bool }`
- `EnvVarEntry`: `{ name: string, value: string, isConfigured: bool }`
- `PathStatus`: `{ currentLink: string, pathEntry: string, isInUserPath: bool, activeLocations: string[], isPrimary: bool, envVars: EnvVarEntry[] }`
- `VersionInfo`: `{ id: string, engineId: string, path: string, version: string, type: string, arch: string, isActive: bool, executablePath: string, configPath: string }`
- `EngineSummary`: `{ id: string, displayName: string, category: string, enabled: bool, capabilities: string[], current: VersionInfo|null, installedCount: int, pathStatus: PathStatus }`
- `EngineState`: `{ summary: EngineSummary, installed: VersionInfo[], currentLink: string }`
- `ToolSummary`: `{ id: string, displayName: string, installed: bool, version: string, enabled: bool, dependsOnEngine: string, dependencySatisfied: bool, dependencyMessage: string }`
- `WorkspaceState`: `{ osInfo: WindowsVersionInfo, migrationStatus: MigrationStatus, health: WorkspaceHealth, engines: EngineSummary[], tools: ToolSummary[], baseDir: string }`
- `ReleaseInfo`: `{ id: string, branch: string, version: string, type: string, compiler: string, arch: string, zipName: string, url: string, archiveUrl: string, sha256: string, size: string }`
- `InstallResult`: `{ targetDir: string, alreadyInstalled: bool, release: ReleaseInfo|null }`
- `UpdateItem`: `{ installedId: string, currentVersion: string, latestVersion: string, type: string, arch: string, isActive: bool, release: ReleaseInfo|null, hasUpdate: bool }`
- `UpdateResult`: `{ updated: bool, oldVersion: string, newVersion: string, switched: bool, message: string, currentVersion: string, targetDir: string, release: ReleaseInfo|null }`
- `UninstallResult`: `{ success: bool, target: VersionInfo|null, wasActive: bool, switchedTo: VersionInfo|null, deletedCacheFiles: string[] }`
- `CleanupResult`: `{ baseDirDeleted: bool, pathRemoved: bool, junctionRemoved: bool, envVarsRemoved: bool }`
- `ExtensionInfo`: `{ id: string, name: string, dll: string, category: string, description: string, isZend: bool, enabled: bool }`
- `Directives` (`map[string]string` over 7 canonical dotted keys): `{ "memory_limit", "upload_max_filesize", "post_max_size", "max_execution_time", "display_errors", "date.timezone", "opcache.enable" }`
- `ComposerStatus` (17 fields): `{ installed, version, releaseDate, location, pharPath, isYawpsManaged, latestVersion, isUpToDate, activePhp, activePhpPath, dependencySatisfied, dependencyMessage, composerHome, globalBinDir, isBinInPath, isGlobalBinInPath, packagesCount }`
- `ComposerGlobalPackage`: `{ name, version, constraint, description, homepage, license: string[], binaries: string[], time, isOutdated: bool, latest }`
- `ComposerOperationResult`: `{ success: bool, output: string, error?: string }`
- `ComposerUninstallOptions` / `ComposerUninstallResult`: preserve all 5 booleans (`removeBin`, `removeFromPath`, `cleanCache`, `purgePackages`, `removeGlobalBinFromPath`) and `{ success, executablesDeleted, pathCleaned, cacheDeleted, packagesPurged, globalBinPathRemoved, deletedPaths, message }`
- **Events**:
  - `install-progress` / `update-progress`: `{ engineId: string, stage: string, percent: int, message: string, receivedBytes: int64, totalBytes: int64 }`
  - `tool-progress`: `{ toolId: string, stage: string, percent: int, message: string, receivedBytes: int64, totalBytes: int64 }`
  - `tool-log`: `{ toolId: string, text: string }`

### 6. UI Layout & Navigation (`src/gui/renderer/`)
- **Decision**: Keep the Neo-Raw Hybrid Light/Dark theme system (`styles.css`), bundled `.woff2` fonts, inline SVGs, and `250px` sidebar + `68px` top bar geometry while splitting global vs engine vs tool surfaces:
  ```text
  +--------------------+--------------------------------------------------------+
  | YAWPS              | [Workspace Health: 1/1 Active]         [Theme] [Refr]  |
  | Portable Stack     +--------------------------------------------------------+
  +--------------------+ [!] Migration Blocked Banner (only when locked) [Retry]|
  | ENGINES            +--------------------------------------------------------+
  | > PHP     [8.4.5]  | ENGINE HEADER: PHP 8.4.5 NTS | Switch:[v] | [PATH] [ON]|
  |                    +--------------------------------------------------------+
  | TOOLS              | [Installed][Download][Extensions][Settings][Env & PATH]|
  |   Composer [2.8.5] +--------------------------------------------------------+
  |                    | Active Engine Sub-Tab OR Tool Page Content             |
  |--------------------|                                                        |
  | v0.2 (Win x64)     |                                                        |
  | [Open YAWPS Folder]|                                                        |
  +--------------------+--------------------------------------------------------+
  ```
- **Alternatives Considered**: Showing all engines' active versions inside the global Top Bar or creating a separate global Overview page. Rejected per user direction: global Top Bar stays strictly workspace-wide while each Engine owns its active-version header and `Environment & PATH` lives as PHP's 5th horizontal sub-tab.

### 7. Strict Multi-Engine CLI (`pkg/cli/`)
- **Decision**: Organize `pkg/cli/` around explicit top-level domains:
  - Workspace: `(empty)|gui|ui`, `status`, `cleanup [--purge|--all] [-y|--yes|--force]`, `version|-v|-V|--version`, `help|-h|--help`.
  - Engines: `php <list|list-remote|install|use|current|update|uninstall|enable|disable|ext|env|cache>` (routing dynamically via engine IDs).
  - Tools: `composer <status|install|update|packages|require|remove|uninstall>`.
  - Legacy bare PHP verbs (`list`, `install`, `use`, `current`, `update`, `ext`, `env`, `cache`, `uninstall`, `remove`) immediately return exit code `1` with an explicit `"use 'yawps php <cmd>'"` message.
  - CLI `Run(args []string) (launchedGui bool, exitCode int)` returns non-zero `1` for any command failure or missing argument.

### 8. Single-Runtime Defect Fixes Absorbed Cleanly
During migration from `pkg/core/` into `pkg/platform/`, `pkg/engines/php/`, and `pkg/tools/composer/`, resolve all high-severity defects recorded in `TODO.md`:
- `pkg/platform/env.go`: check non-`ErrNotExist` registry read errors before writing, preserve `REG_EXPAND_SZ`, clean exact path-boundary matching, scan fresh HKLM+HKCU PATH alongside process `PATH`.
- `pkg/platform/archive.go`: download to `.part` temp file before rename, handle non-200 primary/fallback responses without nil `resp` dereference, propagate `computeSHA256` errors.
- `pkg/engines/php/`: fix `UpdateVersion` to inspect `targetUpdate.InstalledID` (not raw `versionId`), return canonical `UpdateResult`, use literal-safe `ReplaceAllStringFunc` for `php.ini` directives, propagate missing `php.ini` errors, handle `gd`/`gd2` and case-insensitive `php_` stripping cleanly, bootstrap fresh `php.ini` with `date.timezone = UTC` + 8 starter extensions.
- `pkg/tools/composer/`: synchronize `strings.Builder` + `WaitGroup` draining stdout/stderr before `cmd.Wait()`, fix ANSI regex (`\x1b\[[0-9;]*[a-zA-Z]`), fix POSIX shim (`php "$(dirname -- "$0")/composer.phar" "$@"`), parse string/array `license`/`bin`, sort packages deterministically, set `CacheDeleted` accurately.

## Risks / Trade-offs

- **Windows File Locks During Legacy Migration** → Never overwrite or partially delete versions on rename failure; halt cleanly with the exact locked path, mark `migrationStatus.status = "blocked"`, and expose one-click `RetryLegacyMigration()`.
- **Breaking CLI Removal of Bare PHP Commands** → Any user script running `yawps install 8.3` breaks immediately in `0.2.0`; mitigate by printing an explicit migration error (`Run 'yawps php install 8.3'`) with exit code `1` rather than silent fallback or generic unknown-command output.
- **Registry `PATH` Refresh Within Running GUI Process** → Changing `HKCU\Environment\Path` broadcasts `WM_SETTINGCHANGE` for new terminals, while the running Wails process's own `os.Getenv("PATH")` stays stale unless refreshed; `CheckPathStatus` reads fresh registry HKCU/HKLM `Path` (expanding `%VAR%` references) alongside `os.Getenv("PATH")` so precedence reports accurately immediately after `FixPath`/`RemovePath`.
- **No Windows Build Host in Linux Devbox** → `wails generate module` / Windows `.exe` builds cannot run natively inside Linux; mitigate by checking `GOOS=windows GOARCH=amd64 go vet ./...`, running full Go unit tests via injected filesystem/registry/HTTP seams, verifying `node --test test/renderer.test.js`, and regenerating `wailsjs/` files cleanly to match `app.go` (validated during Windows CI / `build.cmd`).

## Migration Plan

1. **Repo & Build Transition**: Remove Node/Electron runtime files and Electron packaging/CI configuration; update `wails.json`, `build/windows/info.json`, `build.sh`, and `build.cmd` to `0.2.0`.
2. **Backend Refactor & Tests**: Implement `pkg/platform/`, `pkg/runtime/`, `pkg/engines/php/`, `pkg/tools/composer/`, `pkg/cli/`, `app.go`, and `main.go` with unit test suites (`*_test.go`) covering migration, registry seams, `.nupkg`/`.zip` prefix extraction, PHP `php.ini`/updates, Composer concurrency, and CLI exit codes.
3. **Frontend & Bridge Overhaul**: Update `src/gui/renderer/{index.html,styles.css,app.js,bridge.js,wailsjs/*}` and `test/renderer.test.js`.
4. **End-User Upgrade Flow**: When an existing `0.1.0` user launches `0.2.0` (`yawps.exe` GUI or CLI), startup automatically executes `MigrateLegacyLayout()` before loading `GetWorkspaceState()`, relocating existing PHP installs and Composer into `engines/php/` and `tools/composer/bin/` transparently (or displaying the retryable lock banner if a PHP process is running).
