# Design: Fix Hidden Windows Subprocesses and Tab Refresh (`fix-hidden-subprocesses-and-tab-refresh`)

## Context

See `proposal.md` (`Why`) for the user-visible console flashes and redundant refreshes. At the implementation level:

- `main.go` builds a Windows GUI-subsystem binary and skips `attachParentConsole()` in GUI mode, leaving the Wails desktop process without an attached console.
- In [`pkg/engines/golang/engine.go`](file:///home/antigravity/eldinbiz/yawps/pkg/engines/golang/engine.go), `defaultRunGoCmd` and `defaultStreamGoCmd` already apply a package-local `configureHiddenCmd` (`SysProcAttr{HideWindow: true}`), whereas [`pkg/tools/composer/composer.go`](file:///home/antigravity/eldinbiz/yawps/pkg/tools/composer/composer.go) (`t.makeCmd = exec.Command`) and [`pkg/platform/junction_windows.go`](file:///home/antigravity/eldinbiz/yawps/pkg/platform/junction_windows.go) (`cmd.exe /c rmdir`, `cmd.exe /c mklink /J`) spawn console subprocesses directly without setting `HideWindow`.
- In [`src/gui/renderer/app.js`](file:///home/antigravity/eldinbiz/yawps/src/gui/renderer/app.js), `switchEngineSubTab('tab-installed')` calls `refreshWorkspaceState()` -> `window.api.getWorkspaceState()` -> `Registry.GetWorkspaceState()` -> `composer.Tool.Summary()`, spawning `php.exe composer.phar --version --no-ansi` (or `cmd.exe /c composer.bat`) on every `INSTALLED` tab click and sidebar engine switch. In addition, engine install completion triggers `refreshWorkspaceState()` from both the `install-progress` (`percent >= 100`) listener and `btnInstall`, followed immediately by `switchEngineSubTab('tab-installed')`.

## Goals / Non-Goals

**Goals:**
- Guarantee every background Windows console subprocess spawned by YAWPS (`pkg/platform`, `pkg/tools/composer`, `pkg/engines/golang`) inherits `SysProcAttr.HideWindow = true` without breaking grandchild console inheritance or CLI `Ctrl+C` signals.
- Unify Composer's `Summary()` and `GetStatus()` version probing onto one helper with consistent `PATH` wiring and a stat-keyed in-memory cache for `.phar`-backed installations.
- Make `INSTALLED` sub-tab navigation and sidebar engine switches engine-scoped (`engineGetState(engineId)`) and coalesce concurrent/post-install `refreshWorkspaceState()` cascades.

**Non-Goals:**
- **Remote Composer version caching (Option 2C)**: `FetchLatestVersion()` (`https://getcomposer.org/versions`) MUST remain live on every `ComposerGetStatus()` call and `TOOLS -> Composer` tab visit; `loadComposerTab()` MUST NOT skip calling `window.api.composerGetStatus()`.
- Changing any Wails RPC signatures, event channels, or DTO schemas (`app.go`, `bridge.js`, `wailsjs/`).
- Rewriting NTFS junction management away from `cmd.exe /c mklink /J` / `rmdir` (keeping zero-UAC behavior intact).

## Decisions

### 1. Shared `platform.ConfigureHiddenCmd` (`HideWindow: true` Only)

Add `pkg/platform/cmd_windows.go` (`//go:build windows`) and `pkg/platform/cmd_other.go` (`//go:build !windows`):

```go
func ConfigureHiddenCmd(cmd *exec.Cmd) {
	if cmd == nil {
		return
	}
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.HideWindow = true
}
```

- **Why `HideWindow: true` instead of `CREATE_NO_WINDOW` (`0x08000000`) or `CREATE_NEW_CONSOLE` (`0x00000010`)**:
  - `CREATE_NO_WINDOW` suppresses the child's own window, **but** gives the child zero console, so any console-subsystem **grandchild** spawned without explicit `CREATE_NO_WINDOW` (`cmd.exe /c composer.bat` -> `php.exe`, `composer` -> `git.exe`, `go install` -> `git.exe` / `compile.exe`) causes Windows to allocate a fresh **visible** console window for each grandchild. It also detaches CLI mode from `Ctrl+C`.
  - `HideWindow: true + CREATE_NEW_CONSOLE` detaches CLI child processes (`yawps composer require ...`, `yawps go tools install ...`) from the user's terminal and breaks `Ctrl+C`.
  - `HideWindow: true` alone (`STARTF_USESHOWWINDOW` + `SW_HIDE` in Go's `syscall/exec_windows.go`) handles both modes cleanly: in console-less GUI mode Windows allocates one hidden console inherited by all grandchildren (`0` flashes); in CLI mode the attached parent console is inherited naturally with working `Ctrl+C`.
- **Non-destructive guard**: Checking `if cmd.SysProcAttr == nil` preserves any existing `SysProcAttr` fields already populated by callers or test seams.
- **Call-site consolidation**:
  - [`pkg/platform/junction_windows.go`](file:///home/antigravity/eldinbiz/yawps/pkg/platform/junction_windows.go): call `ConfigureHiddenCmd(cmd)` before `cmd.Run()` (`rmdir`) and `cmd.CombinedOutput()` (`mklink /J`).
  - [`pkg/tools/composer/composer.go`](file:///home/antigravity/eldinbiz/yawps/pkg/tools/composer/composer.go): add `func (t *Tool) newCmd(name string, args ...string) *exec.Cmd` that calls `cmd := t.makeCmd(name, args...)`, applies `platform.ConfigureHiddenCmd(cmd)`, and returns `cmd`. Route `buildVersionCmd`, `Install`, `Update`, and `RunCommand` exclusively through `t.newCmd`, preserving `SetTestSeams` (`t.makeCmd`).
  - [`pkg/engines/golang/engine.go`](file:///home/antigravity/eldinbiz/yawps/pkg/engines/golang/engine.go): replace `configureHiddenCmd(cmd)` in `defaultRunGoCmd` and `defaultStreamGoCmd` with `platform.ConfigureHiddenCmd(cmd)` and remove `pkg/engines/golang/cmd_windows.go` and `pkg/engines/golang/cmd_other.go`.
- **Intentional exclusions**: [`console_windows.go`](file:///home/antigravity/eldinbiz/yawps/console_windows.go#L38) (`explorer.exe`) intentionally opens a visible Explorer window, and [`pkg/cli/cli.go`](file:///home/antigravity/eldinbiz/yawps/pkg/cli/cli.go#L632) (`yawps <eng> current`) only executes inside CLI mode where the parent terminal is already attached.

### 2. Unified Composer Version Probe & Stat-Keyed Cache (`pkg/tools/composer/composer.go`)

```text
detectInstalledVersion(cur, composerBat, composerPhar)
  |
  +-- pharInfo, statErr := os.Stat(composerPhar)   [when composerPhar != ""]
  |     key = { pharPath, size, modTimeUnixNano, activePhpExe }
  |     -> mutex cache hit with non-empty version? return cached (version, releaseDate)
  |
  +-- cache miss or composerPhar == "" (bat-only external install)
        cmd := t.buildVersionCmd(cur, composerBat, composerPhar)   // uses t.newCmd -> ConfigureHiddenCmd
        cmd.Env = append(os.Environ(), "PATH="+phpLink+";"+t.BinDir()+";"+t.getenv("PATH"))
        run cmd.Output(), strip ANSI, match composerVersionRegex -> (version, releaseDate)
        -> if pharKey valid && version != "": store under versionCacheMu
```

- **Consistent `PATH` across `Summary()` and `GetStatus()`**: Previously `GetStatus()` prepended `phpLink` + `t.BinDir()` to `cmd.Env` `PATH` while `Summary()` did not. Unifying both onto `detectInstalledVersion` guarantees identical resolution of YAWPS's active PHP and Composer shims.
- **Concurrency safety**: Add `versionCacheMu sync.Mutex` and `versionCache composerVersionCache` fields on `Tool` so concurrent `Summary()` and `GetStatus()` calls remain race-free under `go test -race ./...`.
- **Invalidation rules**:
  - Automatic miss whenever `composer.phar` size or `ModTime().UnixNano()` changes, `composerPhar` path changes, or `activePhpExe` (`cur.ExecutablePath` when `cur != nil`) changes (covering PHP switch/enable/disable).
  - Never cache empty or failed `--version` outputs (so installing/fixing PHP later immediately recovers).
  - Never cache when `composerPhar == ""` (bat-only external installs where `.bat` stat does not track `.phar`/script changes across external `composer self-update`).
  - Explicitly call `t.invalidateVersionCache()` inside `Install()`, `Update()`, and `Uninstall()` so even same-second fast updates/rewrites in tests or production cannot serve stale versions.
- **Live remote check preserved**: `GetStatus()` keeps spawning `t.FetchLatestVersion()` in its concurrent goroutine on every call (Option 2C explicitly excluded).

### 3. Engine-Scoped `INSTALLED` Refresh & Install Deduplication (`src/gui/renderer/app.js`)

```text
BEFORE:
  click INSTALLED (PHP or Go) -> switchEngineSubTab('tab-installed')
    -> refreshWorkspaceState()
       -> getWorkspaceState() [PHP + Go + composer --version!]
       -> engineGetState('php') + engineGetState('go')

AFTER:
  click INSTALLED (PHP or Go) -> switchEngineSubTab('tab-installed', ensureView, options)
    -> if (!options.skipRefresh) refreshEngineState(activeEngineId)
       -> if (!appState.workspace) fallback to refreshWorkspaceState()
       -> else: engineGetState(engineId) ONLY
          -> patch appState.engineStates[engineId]
          -> patch matching entry in appState.workspace.engines
          -> recompute workspace.health.{enabledEngines, activeEngines, pathWarnings}
          -> syncActiveEngineMirrors + render health/sidebar/chrome/installed/dropdowns
```

- **Install-completion deduplication**:
  - Add an in-flight `workspaceRefreshPromise` guard inside `refreshWorkspaceState()` so overlapping `refreshWorkspaceState()` calls (from `install-progress` at `percent >= 100` and `btnInstall`'s completion handler) share a single `getWorkspaceState()` + `engineGetState()` cycle instead of running in duplicate.
  - Have `btnInstall` call `await switchEngineSubTab('tab-installed', false, { skipRefresh: true })` right after `await refreshWorkspaceState()` so switching back to `INSTALLED` after install does not trigger a third refresh.
- **Where full `refreshWorkspaceState()` stays**: Startup (`DOMContentLoaded`), top-bar `Refresh`, `RetryLegacyMigration`, `install-progress`/`update-progress`/`tool-progress` completion, `engineSetEnabled`/`engineSwitch`/`engineUninstall`/`engineFixPath`/`engineRemovePath` (where PHP changes affect Composer dependency readiness), and Composer `Install`/`Update`/`Uninstall`.
- **Export for tests**: Export `refreshEngineState` from `module.exports` in `src/gui/renderer/app.js` alongside `refreshWorkspaceState` so `test/renderer.test.js` can assert both directly.

### 4. IPC, Bridge & Wails Binding Contract (`app.go`, `bridge.js`, `wailsjs/`)

- **Zero IPC/DTO changes**: `App.GetWorkspaceState`, `App.EngineGetState`, `App.ComposerGetStatus`, `window.api.*`, `src/gui/renderer/wailsjs/go/main/App.{js,d.ts}`, `src/gui/renderer/wailsjs/go/models.ts`, and all four event channels (`install-progress`, `update-progress`, `tool-progress`, `tool-log`) retain exact signatures and JSON schemas (`WorkspaceState`, `EngineState`, `ToolSummary`, `ComposerStatus`, `PathStatus`, `UpdateItem`, `InstallResult`/`UpdateResult`). Therefore `app.go`, `src/gui/renderer/bridge.js`, and `src/gui/renderer/wailsjs/` require no edits.

## Risks / Trade-offs

- **Same-second PHAR rewrite mtime collision** -> Explicitly calling `invalidateVersionCache()` in `Install()`, `Update()`, and `Uninstall()` plus including `fileSize` in the cache key prevents stale cache hits on rapid consecutive operations.
- **External Composer upgraded outside YAWPS via `composer.bat` without `.phar`** -> Bypassing cache whenever `composerPhar == ""` ensures bat-only installs probe live; `.phar`-based external installs automatically miss on `.phar` stat change.
- **Engine-scoped `INSTALLED` refresh skips re-probing Composer when switching PHP <-> Go** -> PHP mutations (`Switch`, `Enable`, `Disable`, `Uninstall`) continue calling `refreshWorkspaceState()`, keeping Composer's sidebar `dependencySatisfied` state accurate, while top-bar `Refresh` and `TOOLS -> Composer` perform live Composer probes.
- **Linux devbox cannot execute Windows `SysProcAttr.HideWindow` at runtime** -> Guarded with `//go:build windows` unit tests compiled via `GOOS=windows GOARCH=amd64 go test -c ...`, `GOOS=windows GOARCH=amd64 go vet ./...`, cross-platform `go test -race ./...`, `node --test`, and manual Windows 10/11 GUI/CLI verification tasks.
