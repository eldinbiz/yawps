# Design

## Context

See `proposal.md` for motivation and capability mapping. In `v0.2.0`, YAWPS established `pkg/platform/` (NTFS junctions, `HKCU\Environment` `Path` + named variable management, `.zip` extraction with `StripPrefix`), `pkg/runtime/` (`Engine` interface, `Registry`, `PathStatus{CurrentLink, PathEntry, EnvVars}`), and generic `Engine*` Wails RPC bindings (`app.go`, `bridge.js`, `wailsjs/`). However, `php` is still the only registered engine, `App.EngineInstall` defaults empty `Type` to `"nts"`, `pkg/cli/cli.go` implements lifecycle commands exclusively inside `handlePhp`, and `src/gui/renderer/` hardcodes `#view-engine-php` in DOM IDs, filter bars, cards, and sub-tabs.

This design covers **Change 1 (`add-golang-engine`)** of the 3-change sequential Go roadmap, delivering the core Go toolchain engine (`pkg/engines/golang/`) and generalizing the CLI and GUI Engine Page so Change 2 (`add-golang-settings`) and Change 3 (`add-golang-tools`) can plug in cleanly via capability flags (`"go-settings"`, `"go-tools"`).

## Goals / Non-Goals

**Goals:**
- Implement a complete, cross-compilable, unit-testable Go engine in `pkg/engines/golang/` (`ID: "go"`, `DisplayName: "Go"`, `Capabilities: ["installed", "download", "env"]`).
- Apply Option A (non-invasive) Windows environment wiring: `engines/go/current` NTFS junction, `engines\go\current\bin` User `PATH` entry, safe `HKCU\Environment\GOROOT` management, and read-only `GOPATH` detection.
- Generalize `App.EngineInstall`, `Registry.FullCleanup`, `pkg/cli/cli.go`, and the shared GUI Engine Page (`src/gui/renderer/`) to support both `php` and `go` cleanly while keeping `Composer` under `TOOLS` (Model A).

**Non-Goals:**
- Change 2 (`add-golang-settings`): `Go Settings` sub-tab (`go env -w / -u` over `%APPDATA%\go\env`, OS-env shadow alerts, `GOBIN` / `GOPATH\bin` User `PATH` toggle, `yawps go config`).
- Change 3 (`add-golang-tools`): `Go Tools` sub-tab (`debug/buildinfo` binary scanning, `go install` live console drawer, `yawps go tools`).
- Reintroducing any retired Node/Electron runtime files (`src/gui/main.js`, `src/gui/preload.js`, `bin/*.js`).

## Decisions

### 1. Package Layout & Go Keyword Safety (`pkg/engines/golang/`)
- **Decision**: Place the Go engine implementation in `pkg/engines/golang/` (`package golang`) with:
  - `engine.go`: `Engine` struct, `NewEngine(paths, env, junctions)`, `SetEndpointsForTesting`, `ID() -> "go"`, `DisplayName() -> "Go"`, `Category() -> "language"`, `Capabilities() -> []string{"installed", "download", "env"}`, `CurrentLink() -> <baseDir>/engines/go/current`, `PathEntry() -> <baseDir>/engines/go/current/bin`.
  - `releases.go`: `go.dev/dl/?mode=json&include=all` fetcher, Windows archive normalization, `CompareGoVersions`, `FindRelease`.
  - `installer.go`: `Install` (idempotency check on `bin/go.exe`, atomic `.part` download + `dl.google.com/go/` fallback, SHA-256 verification, `StripPrefix: "go/"` extraction, optional `Switch`), `CleanCache`.
  - `switcher.go`: `GetCurrent`, `ListInstalled`, `Switch`, `Enable`, `Disable`, `FixPath`, `RemovePath`, `GetPathStatus` (including safe `GOROOT` guard and read-only `GOPATH` detection).
  - `updater.go`: `CheckUpdates` and `Update` (side-by-side minor-branch patch / pre-release upgrade returning canonical `UpdateResult`).
  - `uninstaller.go`: `Uninstall` (active fallback switch, or unlink + safe `GOROOT` cleanup when sole version, plus optional download cache cleanup).
  - `golang_test.go`: unit tests using `httptest.Server`, `t.TempDir()`, `platform.MemoryEnvStore`, and in-process mock `JunctionOps`.
- **Rationale**: `go` is a reserved keyword in Go and cannot be used as a Go package name, whereas `Engine.ID()` and CLI/storage domain strings use `"go"` (`<baseDir>/engines/go/`, `yawps go ...`, `engine:go`).

### 2. Go Release Catalog & Version Comparator (`releases.go`)
- **Decision**: Fetch `https://go.dev/dl/?mode=json&include=all` (`15s` timeout, `User-Agent: YAWPS/0.2.0`), parsing each release object:
  ```json
  {
    "version": "go1.24.2",
    "stable": true,
    "files": [
      {
        "filename": "go1.24.2.windows-amd64.zip",
        "os": "windows",
        "arch": "amd64",
        "sha256": "...",
        "size": 78123456,
        "kind": "archive"
      }
    ]
  }
  ```
- Filter files where `os == "windows"`, `kind == "archive"`, and `arch` is one of `"amd64"`, `"386"`, `"arm64"`.
- Map each matching file to `runtime.ReleaseInfo`:
  - `Version`: stripped of leading `"go"` (e.g. `"1.24.2"`, `"1.20"`, `"1.25rc1"`).
  - `Branch`: `"major.minor"` extracted from leading numeric components (e.g. `"1.24"`, `"1.25"`, `"1.20"`).
  - `Type`: `"stable"` when `entry.Stable == true`, `"unstable"` otherwise.
  - `Compiler`: `"gc"` (or `""` if omitted; consistent `"gc"` badge in catalog).
  - `Arch`: `"amd64"`, `"386"`, or `"arm64"`.
  - `ID`: `fmt.Sprintf("go-%s-%s", version, arch)`.
  - `ZipName`: `file.Filename`.
  - `URL`: `baseDownloadURL + file.Filename` (`https://go.dev/dl/<filename>`).
  - `ArchiveURL`: `fallbackDownloadURL + file.Filename` (`https://dl.google.com/go/<filename>`).
  - `SHA256`: `file.SHA256`.
  - `Size`: formatted human-readable MB string from `file.Size` bytes (e.g. `"74.5 MB"`), or `"Unknown"` if `<= 0`.
- **Go-Aware Version Comparator (`CompareGoVersions`)**:
  - Parse `<major>.<minor>[.<patch>][<stage><num>]` where missing patch defaults to `0` (`1.20` == `1.20.0`) and stage rank is `stable (3) > rc (2) > beta (1) > alpha (0)`.
  - Thus `1.25.0 > 1.25rc2 > 1.25rc1 > 1.25beta1 > 1.24.9`.
- **Query Resolution (`FindRelease`)**:
  - Default `arch` to `"amd64"` (normalizing `"x64"` -> `"amd64"`, `"x86"` -> `"386"`).
  - Default stability to `"stable"` unless `opts.Type` is `"unstable"` or `"all"`, or the query itself explicitly targets a pre-release (`rc` or `beta`) or exact `go-<ver>-<arch>` ID.
  - Match priority: `"latest"` / empty -> exact `r.ID` -> exact `r.Version` -> branch (`r.Branch == cleanQuery`) -> dotted prefix (`strings.HasPrefix(r.Version, cleanQuery+".")`).

### 3. Storage Layout, Option A Environment Wiring & Safe `GOROOT` Guard
- **Decision**: Reuse `platform.Paths` under `<baseDir>/engines/go/{current,versions,downloads}` with version directory `<baseDir>/engines/go/versions/go-<ver>-<arch>/` containing `bin/go.exe` directly after `platform.ExtractZipOptions{StripPrefix: "go/"}`.
- **Version Discovery**: `ListInstalled` scans `engines/go/versions/*` for `bin/go.exe` and parses `^go-([0-9]+(?:\.[0-9]+){1,2}(?:(?:rc|beta|alpha)[0-9]+)?)-(amd64|386|arm64)$`, populating `ExecutablePath: <dir>/bin/go.exe` and `ConfigPath: ""` (or omitting PHP-only ini path).
- **Option A Environment Wiring**:
  - `Switch` / `Enable` / `FixPath`:
    - Ensure junction `<baseDir>/engines/go/current` points to the target version directory (`Switch` / `Enable`).
    - Prepend `<baseDir>\engines\go\current\bin` (`PathEntry()`) to `HKCU\Environment\Path`, preserving `REG_EXPAND_SZ`.
    - Set `HKCU\Environment\GOROOT` to `<baseDir>\engines\go\current` (`CurrentLink()`), broadcasting `WM_SETTINGCHANGE`.
    - Leave `GOPATH` and `GOTOOLCHAIN` unmodified.
  - `Disable` / `RemovePath` / sole-version `Uninstall`:
    - Remove `<baseDir>\engines\go\current\bin` from User `PATH` and unlink `<baseDir>/engines/go/current`.
    - Read `HKCU\Environment\GOROOT` via `env.GetUserEnvVar("GOROOT")`; delete `GOROOT` **only** when `exists && strings.EqualFold(filepath.Clean(val), filepath.Clean(e.CurrentLink()))`. Unrelated user `GOROOT` values (e.g. `D:\custom-go`) are left intact.
  - `GetPathStatus`:
    - `CurrentLink`: `<baseDir>/engines/go/current`
    - `PathEntry`: `<baseDir>/engines/go/current/bin`
    - `IsInUserPath`: `env.IsDirectoryInUserPath(e.PathEntry())`
    - `ActiveLocations`: `env.ScanExecutableLocations("go.exe")`
    - `IsPrimary`: `len(ActiveLocations) > 0 && platform.IsPathManagedByDir(ActiveLocations[0], e.PathEntry())`
    - `EnvVars`:
      1. `{ Name: "GOROOT", Value: curGOROOT (or target e.CurrentLink() when unset), IsConfigured: exists && EqualFold(Clean(curGOROOT), Clean(e.CurrentLink())) }`
      2. `{ Name: "GOPATH", Value: detectedGOPATH, IsConfigured: detectedGOPATH != "" }` (read-only lookup checking `HKCU\Environment\GOPATH` -> `os.Getenv("GOPATH")` -> `<userHome>\go`).

### 4. IPC Surface, `app.go`, `bridge.js`, and `wailsjs/` Alignment
- **IPC Contract Stability**: No new Wails RPC methods or event channels are introduced in Change 1. The retired Node/Electron IPC files (`src/gui/preload.js`, `src/gui/main.js`) remain absent. `src/gui/renderer/bridge.js` (`window.api`) and generated `src/gui/renderer/wailsjs/go/main/App.{js,d.ts}` + `wailsjs/go/models.ts` already expose the exact generic engine contract used by Go:
  - `EngineGetState("go")`, `EngineFetchReleases("go")`, `EngineInstall("go", options)`, `EngineSwitch("go", versionId)`, `EngineCheckUpdates("go")`, `EngineUpdate("go", versionId)`, `EngineUninstall("go", options)`, `EngineSetEnabled("go", enabled)`, `EngineFixPath("go")`, `EngineRemovePath("go")`.
  - Progress events `install-progress` and `update-progress` emit `{ engineId: "go", stage, percent, message, receivedBytes, totalBytes }`.
- **`app.go` Change**: Remove the PHP-specific `if opts.Type == "" { opts.Type = "nts" }` and `if opts.Arch == "" { opts.Arch = "x64" }` defaults from `App.EngineInstall` (`app.go:137-142`) so each engine owns its defaults (`php` -> `"nts"` / `"x64"` inside `pkg/engines/php/releases.go`; `go` -> `"stable"` / `"amd64"` inside `pkg/engines/golang/releases.go`).
- **`pkg/runtime/registry.go` Change**: Update `FullCleanup` so any `e.RemovePath()` failure marks both `pathRemovedAll = false` and `envVarsRemovedAll = false`, accurately reflecting engine env-var cleanup failures in `CleanupResult.EnvVarsRemoved`.

### 5. Canonical DTO Schemas & Serialization Contracts
All JSON struct fields use lower-camelCase and serialize empty slices as `[]`:
- `ReleaseInfo`: `{ id: string, branch: string, version: string, type: string ("nts"|"ts" for php; "stable"|"unstable" for go), compiler: string, arch: string ("x64"|"x86"|"amd64"|"386"|"arm64"), zipName: string, url: string, archiveUrl: string, sha256: string, size: string }`
- `VersionInfo`: `{ id: string, engineId: string, path: string, version: string, type: string, arch: string, isActive: bool, executablePath: string, configPath: string }`
- `EnvVarEntry`: `{ name: string, value: string, isConfigured: bool }`
- `PathStatus`: `{ currentLink: string, pathEntry: string, isInUserPath: bool, activeLocations: string[], isPrimary: bool, envVars: EnvVarEntry[] }`
- `EngineSummary`: `{ id: string, displayName: string, category: string, enabled: bool, capabilities: string[], current: VersionInfo|null, installedCount: int, pathStatus: PathStatus }`
- `EngineState`: `{ summary: EngineSummary, installed: VersionInfo[], currentLink: string }`
- `InstallResult`: `{ targetDir: string, alreadyInstalled: bool, release: ReleaseInfo|null }`
- `UpdateItem`: `{ installedId: string, currentVersion: string, latestVersion: string, type: string, arch: string, isActive: bool, release: ReleaseInfo|null, hasUpdate: bool }`
- `UpdateResult`: `{ updated: bool, oldVersion: string, newVersion: string, switched: bool, message: string, currentVersion: string, targetDir: string, release: ReleaseInfo|null }`
- `UninstallResult`: `{ success: bool, target: VersionInfo|null, wasActive: bool, switchedTo: VersionInfo|null, deletedCacheFiles: string[] }`
- `CleanupResult`: `{ baseDirDeleted: bool, pathRemoved: bool, junctionRemoved: bool, envVarsRemoved: bool }`
- `Directives` (PHP-only): `map[string]string` over 7 dotted keys (`memory_limit`, `upload_max_filesize`, `post_max_size`, `max_execution_time`, `display_errors`, `date.timezone`, `opcache.enable`)
- `ComposerStatus` / `ComposerOperationResult` (Composer-only): unchanged (`17` fields / `{ success, output, error? }`).
- Events: `install-progress` / `update-progress` -> `{ engineId, stage, percent, message, receivedBytes, totalBytes }`; `tool-progress` -> `{ toolId, stage, percent, message, receivedBytes, totalBytes }`; `tool-log` -> `{ toolId, text }`.

### 6. Shared Multi-Engine CLI Architecture (`pkg/cli/cli.go`)
- **Decision**: Refactor `Runner` to route `php` and `go` through shared engine lifecycle helpers parameterized by a lightweight `engineCLIConfig` descriptor rather than duplicating 400 lines of subcommand code:
  - Descriptor fields: `engineID`, `displayName`, `versionCmdArgs` (`[]string{"-v"}` for PHP, `[]string{"version"}` for Go), `exeName` (`"php.exe"` vs `"go.exe"`), `defaultType` (`"nts"` vs `"stable"`), `defaultArch` (`"x64"` vs `"amd64"`), and flag parser rules (`--ts`/`--nts`/`--x86`/`--x64` for PHP; `--arch <val>`/`--amd64`/`--x64`/`--386`/`--x86`/`--arm64`/`--unstable`/`--all` for Go).
  - `handleEngineEnv`: prints junction path (`status.CurrentLink`), `PathEntry` when different from `CurrentLink`, `In User PATH`, any `status.EnvVars` entries (`GOROOT`, `GOPATH`), and executable precedence (`platform.IsPathManagedByDir(loc, targetDir)` where `targetDir` prefers `status.PathEntry` over `status.CurrentLink`).
  - `php ext` remains an explicit PHP-only extension subcommand inside `handlePhp`; unknown `go` subcommands fail cleanly with usage and exit `1`.
  - Keep `Runner.Php` field or constructor compatible if needed while storing/resolving registered engines via `Reg.GetEngine(...)` and `Go *golang.Engine` (or `NewRunner(reg, phpEng, goEng, comp)`).

### 7. Capability-Driven Desktop GUI Engine Page (`src/gui/renderer/`)
- **Decision**: Convert the single PHP Engine Page in `index.html` / `app.js` into a capability-driven Engine Page driven by `appState.activeEngineId` (supporting `engine:php`, `engine:go`, and any future registered engine):
  - **Per-Engine State**: Store `engineStates[id]`, `remoteReleases[id]`, `updates[id]`, `engineFilters[id]` (`php`: `{ type: 'nts', arch: 'x64', branch: 'all' }`; `go`: `{ channel: 'stable', arch: 'amd64', branch: 'all', search: '' }`), and `activeSubTabByEngine[id]` while keeping `appState.current` / `appState.installed` / `appState.pathStatus` synced to the active engine (and preserving `appState.phpEnabled` / exported test helper compatibility so `test/renderer.test.js` keeps passing alongside new multi-engine tests).
  - **Capability-Gated Sub-Tab Bar**: Read `summary.capabilities` to show/hide sub-tab buttons (`installed`, `download`, `extensions`, `directives` [PHP Settings], `env`, and future `go-settings` / `go-tools` slots). When switching engines, if the active sub-tab isn't supported by the new engine, fall back to `tab-installed`.
  - **Go Download Filter Controls**: Because `go.dev/dl/?mode=json&include=all` spans ~25+ minor branches, show a compact branch `<select>` + version search input alongside `Channel` (`Stable` / `All incl. RC & Beta`) and `Arch` (`amd64` / `386` / `arm64`) toggles when `activeEngineId === 'go'`, rather than rendering 25+ horizontal chips.
  - **Go Installed Cards**: Adapt card rendering using `engine.id` (`Go <version>`, `stable`/`unstable` badge, `arch` badge, `Executable: go.exe`, `Folder`, `Set as Active`, `Update`, `Uninstall`) without PHP-only `php.ini` / `Extensions` actions.
  - **Environment & PATH Tab**: Display `PathEntry` alongside `CurrentLink`, render `pathStatus.envVars` cards (`GOROOT`, `GOPATH` with Configured/Detected/Not Configured badges), fix managed-executable precedence detection to compare `filepath.Dir`-equivalent directory paths against `pathStatus.pathEntry || pathStatus.currentLink` (case-insensitive exact dir match rather than `startsWith`), and render an engine-aware CLI Cheat Sheet.
  - **Lazy Catalog & Update Loading**: Cache `remoteReleases[engineId]` on first view of each engine (and allow manual refresh), and invoke `engineFetchReleases(engineId)` + `engineCheckUpdates(engineId)` when opening an engine whose catalog has not yet been fetched.

## Risks / Trade-offs

- **Locked `go.exe` / `gopls` on Windows during `Uninstall` or `Switch`**: Like PHP, an active process holding a file inside `engines/go/versions/<id>` can block directory deletion. Returning the OS error cleanly without partial junction corruption keeps behavior safe and predictable.
- **Large Historical Payload from `go.dev/dl/?mode=json&include=all`**: Includes 200+ historical Go releases across OSes (~350–500 KB JSON). Filtering immediately on `os == "windows" && kind == "archive"` in Go keeps the frontend array compact, and using a branch `<select>` + search box in the Go Download sub-tab prevents horizontal chip overflow at `900px` minimum width.
- **`GOTOOLCHAIN=auto` on Go 1.21+**: Leaving `GOTOOLCHAIN` untouched under Option A means a module's `go.mod` `toolchain` directive may prompt Go 1.21+ to download a toolchain automatically into `GOMODCACHE`. Change 2 (`add-golang-settings`) explicitly addresses this with a prominent `GOTOOLCHAIN` (`local` / `auto`) setting and preset chip.
- **Renderer Backward Compatibility (`test/renderer.test.js`)**: Existing tests assert specific DOM IDs and helper functions (`switchPhpSubTab`, `updatePhpEngineHeaderUI`, `#php-enable-toggle`, etc.). Refactoring cleanly while keeping compatibility aliases or clean DOM ID updates ensures both existing tests and new Go UI tests stay green.
