# Proposal: Fix Hidden Windows Subprocesses and Tab Refresh (`fix-hidden-subprocesses-and-tab-refresh`)

## Why

In desktop GUI mode, `yawps.exe` executes as a console-less Windows GUI-subsystem binary (`main.go` skips `attachParentConsole()`), so any child console executable (`php.exe`, `cmd.exe`) spawned without `syscall.SysProcAttr{HideWindow: true}` causes Windows to allocate and immediately tear down a visible console window (`<1s` flash). Two gaps combine to trigger this flash repeatedly during normal UI navigation:

1. **Unhidden background subprocesses**: `pkg/tools/composer/composer.go` (`t.makeCmd = exec.Command`) and `pkg/platform/junction_windows.go` (`cmd.exe /c rmdir`, `cmd.exe /c mklink /J`) spawn Windows console processes without setting `HideWindow: true`, unlike `pkg/engines/golang` which already hides `go.exe`.
2. **Unscoped `INSTALLED` tab & install-completion refreshes**: Clicking the `INSTALLED` sub-tab on either the **PHP** or **Go** engine page invokes `refreshWorkspaceState()` -> `GetWorkspaceState()` -> `composer.Tool.Summary()`, shelling out to `php.exe composer.phar --version --no-ansi` (or `cmd.exe /c composer.bat --version --no-ansi`) on every tab visit, while finishing an engine installation triggers three overlapping `refreshWorkspaceState()` calls. Clicking `TOOLS -> Composer` also runs the same unhidden version probe inside `ComposerGetStatus()`.

## What Changes

This change affects the **Go/Wails backend** (`pkg/platform/`, `pkg/tools/composer/`, `pkg/engines/golang/`), the **shared Wails UI** (`src/gui/renderer/app.js`), and Go/Node test suites (`pkg/platform/`, `pkg/tools/composer/`, `test/renderer.test.js`). `main.go`, `app.go`, `pkg/cli/`, `src/gui/renderer/bridge.js`, `src/gui/renderer/wailsjs/`, `build.sh`/`build.cmd` build/packaging scripts, and the retired Node/Electron runtime are unaffected (zero IPC, DTO, or packaging changes).

1. **Shared Windows Hidden Subprocess Helper (`pkg/platform/`, `pkg/engines/golang/`)**:
   - Introduce `platform.ConfigureHiddenCmd(cmd *exec.Cmd)` in `pkg/platform/cmd_windows.go` (`//go:build windows`), non-destructively setting `SysProcAttr.HideWindow = true` without adding `CREATE_NO_WINDOW` (which breaks grandchild console inheritance for `composer.bat -> php.exe`, `composer -> git.exe`, and `go install -> git.exe/compile.exe`) or `CREATE_NEW_CONSOLE` (which breaks Ctrl+C handling in CLI mode), alongside a no-op `pkg/platform/cmd_other.go` stub.
   - Apply `ConfigureHiddenCmd` to `pkg/platform/junction_windows.go` (`Remove` `cmd.exe /c rmdir` and `Create` `cmd.exe /c mklink /J`).
   - Switch `pkg/engines/golang/engine.go` to `platform.ConfigureHiddenCmd` and retire duplicate `pkg/engines/golang/cmd_{windows,other}.go`.
   - Keep `console_windows.go` (`explorer.exe`) and `pkg/cli/cli.go` (`yawps <eng> current` passthrough) untouched.
2. **Hidden Composer Spawns, Unified Version Probe & Stat-Keyed Cache (`pkg/tools/composer/`)**:
   - Route all Composer subprocess creation (`buildVersionCmd`, `Install`, `Update`, `RunCommand`) through an internal `t.newCmd` wrapper that invokes `platform.ConfigureHiddenCmd` after `t.makeCmd`, keeping `SetTestSeams` intact.
   - Unify `Summary()` and `GetStatus()` onto a shared `detectInstalledVersion` helper that consistently populates `cmd.Env` `PATH` (`<phpCurrent>;<composerBinDir>;<PATH>`) for both paths.
   - Cache `(version, releaseDate)` in memory under a mutex keyed on `(composerPhar, fileSize, modTimeUnixNano, activePhpExecutablePath)` when `composerPhar != ""`, never caching empty/failed probes, bypassing the cache for bat-only external installs without a resolved `.phar`, and explicitly invalidating the cache on `Install()`, `Update()`, and `Uninstall()`.
3. **Engine-Scoped `INSTALLED` Tab Refresh & Install Deduplication (`src/gui/renderer/app.js`)**:
   - Add `refreshEngineState(engineId)` calling only `window.api.engineGetState(engineId)` to refresh `appState.engineStates[engineId]`, the matching `appState.workspace.engines` entry, derived workspace health engine counts, sidebar, header chrome, installed cards, and dropdowns without probing Composer or unrelated engines.
   - Route `switchEngineSubTab('tab-installed')` through `refreshEngineState(engineId)` (unless `{ skipRefresh: true }` is passed), coalesce concurrent `refreshWorkspaceState()` calls via an in-flight promise guard, and pass `{ skipRefresh: true }` when `btnInstall` switches to `tab-installed` after refreshing.
4. **Explicit Non-Goal (Option 2C excluded)**:
   - Remote Composer release checks (`FetchLatestVersion()` querying `https://getcomposer.org/versions`) remain live on every `ComposerGetStatus()` / `TOOLS -> Composer` tab visit; no remote release TTL cache or `loadComposerTab()` bypass is added.

## Capabilities

### New Capabilities
*(None — all changes refine existing workstation capabilities.)*

### Modified Capabilities
- `platform-runtime-and-storage`: Add shared `platform.ConfigureHiddenCmd` hidden Windows background subprocess requirement covering NTFS directory junction spawns (`cmd.exe /c rmdir`, `mklink /J`), Go engine spawns, and Composer spawns.
- `composer-lifecycle-and-packages`: Require hidden subprocess execution across all Composer commands, unify `Summary()` and `GetStatus()` version probing with consistent `PATH`, add stat-keyed `.phar` version caching with explicit invalidation, and keep remote Composer release checks live.
- `desktop-gui-workspace`: Use engine-scoped `refreshEngineState(engineId)` on `INSTALLED` sub-tab selection and deduplicate install-completion / concurrent workspace refreshes in `src/gui/renderer/app.js`.

## Impact

- **Go Backend & Tests**: `pkg/platform/{cmd_windows.go,cmd_other.go,cmd_windows_test.go,junction_windows.go}`, `pkg/engines/golang/engine.go` (removing `pkg/engines/golang/cmd_{windows,other}.go`), `pkg/tools/composer/{composer.go,composer_test.go,composer_windows_test.go}`.
- **Desktop Frontend & Tests**: `src/gui/renderer/app.js`, `test/renderer.test.js`.
- **Windows OS APIs & Zero-UAC Invariants**: Uses standard-user `syscall.SysProcAttr{HideWindow: true}` (`STARTF_USESHOWWINDOW` + `SW_HIDE`) for background `cmd.exe`, `php.exe`, and `go.exe` invocations, preserves NTFS directory junction creation/removal (`cmd.exe /c mklink /J`, `rmdir`) under zero-UAC user directories, and introduces no `HKLM` or `HKCU\Environment` registry changes.
