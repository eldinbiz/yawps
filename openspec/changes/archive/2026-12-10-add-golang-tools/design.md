# Design: Go Global Tools Management (`add-golang-tools`)

## Context

`add-golang-tools` is Tier 3 of the 3-part Go roadmap tracked in `TODO.md`, building sequentially on Tier 1 (`add-golang-engine`) and Tier 2 (`add-golang-settings`). Tier 1 installed Go toolchains under `<baseDir>/engines/go/` and wired `engines/go/current/bin` + `GOROOT`; Tier 2 added `cmd_{windows,other}.go` (hidden Windows subprocesses), `Engine.IsEnabled()`, `parseGoEnvFile`, and `go env -json` settings orchestration. Unlike PHP Composer (an external PHAR managed under `tools/composer/` with a `composer.lock` file), Go compiles standalone static PE `.exe` binaries directly into `GOBIN` or `<GOPATH>\bin` with embedded Go module metadata readable in-process via Go's standard library `debug/buildinfo` package.

## Goals / Non-Goals

**Goals:**
- Advertise `"go-tools"` in `golang.Engine.Capabilities()` (`["installed", "download", "go-settings", "go-tools", "env"]`) and render `#tab-go-tools` inside `ENGINES -> Go` while preserving Model A (`TOOLS -> Composer` untouched).
- Implement **Option A + `Update All` + `Rebuild All Stale`**: fast 100% offline `debug/buildinfo` scanning on tab load, **exact toolchain drift detection** (`bi.GoVersion != "go"+activeVersion`), **on-demand** `@latest` outdated checking (`go list -m -json`), **Pinned Rebuild** (`@<currentVersion>`), **Update** (`@latest`), and **continue-on-error** batch runs.
- Support **Composer-style degraded offline mode**: when Go is disabled or has no active version, resolve `goBinDir` cleanly without invoking any system `go.exe` on `PATH` so users can still inspect `.exe` binaries, open the folder, remove files, and toggle `Go Bin Dir` in User `PATH`.
- Reuse the existing `tool-log` event infrastructure (`toolId: "go-tools"`) and add `yawps go tools` CLI subcommands matching GUI behavior with zero new `go.mod` dependencies.

**Non-Goals:**
- Executing network requests (`go list -m`) automatically on `GoGetTools()` or tab navigation.
- Editing `HKLM` System Environment Registry (strictly zero-UAC `HKCU\Environment\Path` only).
- Automatically rewriting cross-major-version Go import paths (e.g., `/v1` to `/v2` when upgrading `golangci-lint`).
- Managing non-`.exe` scripts or binaries outside `goBinDir`.

## Decisions

### 1. `goBinDir` Resolution (Active & Degraded Offline Precedence)

```text
  GetTools()
     |
     +-- Active Enabled Go (depOK == true)
     |     Run <current>/bin/go.exe env -json (GOROOT=<current>, HideWindow)
     |     -> non-empty GOBIN ? GOBIN
     |     -> else first filepath.SplitList(GOPATH) entry + "bin"
     |
     +-- Disabled or No Active Go (depOK == false)
           Never execute external go.exe on PATH; fallback order:
             1. HKCU\Environment\GOBIN -> process os.LookupEnv("GOBIN")
             2. parseGoEnvFile(goEnvPath)["GOBIN"]
             3. filepath.SplitList(HKCU/process/goenv GOPATH)[0] + "bin"
             4. filepath.Join(userHome, "go", "bin")
```
Wait — on Windows, a user might set `GOENV` or rely on default `%APPDATA%\go\env` (or `%USERPROFILE%\.config\go\env` on Linux tests), so `Engine` accepts an optional `resolveFallbackGoEnv` seam (defaulting to `os.UserConfigDir()` + `go/env` or `lookupEnv("GOENV")`) so Linux unit tests can test every precedence tier deterministically. Also normalize `filepath.Clean(goBinDir)` before `os.ReadDir` and `EnvManager.IsDirectoryInUserPath` / `AddDirectoryToUserPath` / `RemoveDirectoryFromUserPath`.

### 2. Offline `debug/buildinfo` Scanner, Classification & Exact Drift

Scan only non-directory `*.exe` entries inside `goBinDir` (case-insensitive `.exe` suffix check):
- Read metadata via injectable `readBuildInfo func(path string) (*debug.BuildInfo, error)` defaulting to `debug/buildinfo.ReadFile`.
- Derive `Name` (`strings.TrimSuffix(fileName, filepath.Ext(fileName))`) and `BinaryName` (`fileName`).
- If `readBuildInfo` returns an error:
  - Classify `IsGoBinary: false`, `CanUpdate: false`, `CanRebuild: false`, `IsLocalBuild: false`, `IsStaleToolchain: false`. Removal (`Del`) stays enabled.
- If `readBuildInfo` succeeds:
  - `IsGoBinary = true`, `PackagePath = strings.TrimSpace(bi.Path)`, `ModulePath = strings.TrimSpace(bi.Main.Path)`, `Version = strings.TrimSpace(bi.Main.Version)`, `GoVersion = strings.TrimSpace(bi.GoVersion)`.
  - **Local / Non-reinstallable detection (`IsLocalBuild`)**: `true` when `Version == ""`, `Version == "(devel)"`, `strings.Contains(Version, "+dirty")`, `PackagePath == ""`, or `PackagePath == "command-line-arguments"` (also treat `bi.Main.Sum == ""` with relative/local path cleanly). When `IsLocalBuild` is true: `CanUpdate = false`, and `CanRebuild = false` (exception: if a clean `PackagePath != "" && PackagePath != "command-line-arguments"` has a valid non-`(devel)` non-`+dirty` version, both `CanUpdate` and `CanRebuild` are `true`).
  - **Exact toolchain drift (`IsStaleToolchain`)**: When `dependencySatisfied == true && activeVersion != nil && IsGoBinary`: normalize expected Go string as `"go" + strings.TrimPrefix(activeVersion.Version, "go")`; set `IsStaleToolchain = (GoVersion != "" && GoVersion != expectedGoVer)`. Any patch/minor/major mismatch flags as stale. When Go is disabled/inactive, `IsStaleToolchain` is always `false`.
- Sort entries deterministically by `strings.ToLower(entry.BinaryName)`.

### 3. On-Demand Update Check (`CheckToolUpdates`) & Internal Semver Comparator

- Requires active enabled Go toolchain (returns error if `!IsEnabled() || GetCurrent() == nil`).
- Collect unique `ModulePath` values across all tools where `CanUpdate == true` and `ModulePath != ""`.
- Run `go.exe list -m -json <modulePath>@latest` across a bounded worker pool (max `4` goroutines) with `GOROOT=<current>`, `GOWORK=off`, `cmd.Dir = os.TempDir()`, and hidden console window (`configureHiddenCmd`). Because `go list -m` runs through Go's native toolchain, it automatically honors user `GOPROXY`, `GOPRIVATE`, `GONOPROXY`, and `GONOSUMDB` configured in Tier 2 `go/env`!
- Parse streamed/single JSON object (`struct { Path, Version string; Error *struct { Err string } }`).
- Compare `entry.Version` vs `latest.Version` using a lightweight internal Go semver comparator (parses `vMAJOR.MINOR.PATCH` + prerelease tags & Go pseudo-versions; no new `go.mod` dependencies needed — or Go stdlib `golang.org/x/mod/semver` is NOT in `go.mod` direct deps, so a small ~60-line internal parser in `tools.go` keeps `go.mod` completely untouched).
- If an individual module fails (offline, private repo auth, retracted/unpublished), set `entry.UpdateCheckError` on affected tool(s) and continue checking all other modules.

### 4. Process Isolation, Streaming Runner, Batch Semantics & Safety Guards

- **Process isolation**: Every `go.exe install` and `go.exe list` sets:
  - `cmd.Dir = os.TempDir()` (prevents host repository `go.mod` / `go.work` from hijacking tool installs)
  - `GOWORK=off` + `GOROOT=<e.CurrentLink()>` (plus `GOBIN` untouched unless user set it, preserving natural Go target dir)
  - `configureHiddenCmd(cmd)` (`SysProcAttr{HideWindow: true}` on Windows)
- **Streaming runner**: Add `streamGoCmd` hook on `Engine` (defaulting to `defaultStreamGoCmd` using `StdoutPipe` + `StderrPipe` + `sync.WaitGroup` + `sync.Mutex`-guarded builder mirroring [`composer.go`](file:///home/antigravity/eldinbiz/yawps/pkg/tools/composer/composer.go#L878-L923) so GUI installs stream live output into `tool-log` and CLI calls stream live to `Stdout`).
- **Target validation (`validateGoToolInstallTarget`)**:
  - Trim whitespace; reject empty strings, leading `-` (prevents flag injection into `go install`), internal whitespace (` ` / `\t` / `\r` / `\n`), quotes, shell metacharacters (`;|&<>$`), `..` path traversal, or empty package/version around `@` (e.g. `@latest` with no pkg or `pkg@` trailing `@`).
  - If `@` is absent, normalize target to `<pkg>@latest`.
- **Pinned Rebuild vs Update & Continue-on-Error Batch**:
  - `RebuildTools(names []string, staleOnly bool, onLine func(string))`:
    - When `len(names) == 0`: select tools where `IsStaleToolchain` (if `staleOnly`) or `CanRebuild` (if `!staleOnly`), skipping non-Go and `(devel)` tools (reporting skipped names in `Result.Skipped`). Wait: if a user explicitly passes `names: ["mycli.exe"]` and it is non-Go or `(devel)`, record it cleanly in `Failed` with a descriptive reason!
    - Command executed: `go install <PackagePath>@<Version>`.
  - `UpdateTools(names []string, onLine func(string))`:
    - When `len(names) == 0` (**Update All**): select all `CanUpdate == true` tools, skip non-Go / `(devel)` into `Result.Skipped`, and run `go install <PackagePath>@latest` for each eligible tool.
  - Both batch helpers **continue on error**, collecting `Succeeded []string`, `Failed []GoToolOpFailure`, and `Skipped []string`, setting overall `Success: len(Failed) == 0`, and refreshing `Snapshot`.
- **Safe binary removal (`RemoveTool`) & Windows File Lock Hint**:
  - Reject empty names, `.`, `..`, `/` or `\` (`filepath.Base(name) != name`) so traversal outside `goBinDir` is impossible.
  - Match target binary case-insensitively inside `goBinDir` (accepting `dlv` or `dlv.exe`).
  - If `os.Remove(targetPath)` fails with Windows sharing violation / access denied (`strings.Contains(lowerErr, "used by another process")` / `"access is denied"` / `"sharing violation"`), return a clear actionable error (`"failed to remove %s: executable appears to be locked by a running process (such as gopls in an open IDE). Close the process using it and try again"`). Also surface the same lock hint if `go install` fails overwriting a running `.exe`.

### 5. Canonical DTOs, Wails RPCs & Bridge Contract (`app.go`, `bridge.js`, `wailsjs/`)

#### Go DTOs (`pkg/engines/golang/tools.go`)
```go
type GoToolInfo struct {
	Name             string `json:"name"`
	BinaryName       string `json:"binaryName"`
	Path             string `json:"path"`
	PackagePath      string `json:"packagePath"`
	ModulePath       string `json:"modulePath"`
	Version          string `json:"version"`
	GoVersion        string `json:"goVersion"`
	LatestVersion    string `json:"latestVersion,omitempty"`
	IsOutdated       bool   `json:"isOutdated"`
	UpdateCheckError string `json:"updateCheckError,omitempty"`
	IsGoBinary       bool   `json:"isGoBinary"`
	IsLocalBuild     bool   `json:"isLocalBuild"`
	IsStaleToolchain bool   `json:"isStaleToolchain"`
	CanUpdate        bool   `json:"canUpdate"`
	CanRebuild       bool   `json:"canRebuild"`
	SizeBytes        int64  `json:"sizeBytes"`
	ModTime          string `json:"modTime"`
}

type GoToolsSnapshot struct {
	DependencySatisfied bool                 `json:"dependencySatisfied"`
	DependencyMessage   string               `json:"dependencyMessage,omitempty"`
	EngineEnabled       bool                 `json:"engineEnabled"`
	ActiveVersion       *runtime.VersionInfo `json:"activeVersion"`
	GoBinDir            string               `json:"goBinDir"`
	IsBinInPath         bool                 `json:"isBinInPath"`
	ToolsCount          int                  `json:"toolsCount"`
	StaleCount          int                  `json:"staleCount"`
	OutdatedCount       int                  `json:"outdatedCount"`
	CheckedAt           string               `json:"checkedAt,omitempty"`
	Tools               []GoToolInfo         `json:"tools"`
}

type GoToolOpFailure struct {
	Name  string `json:"name"`
	Error string `json:"error"`
}

type GoToolsOperationResult struct {
	Success   bool              `json:"success"`
	Action    string            `json:"action"` // "install" | "update" | "rebuild" | "remove"
	Output    string            `json:"output"`
	Error     string            `json:"error,omitempty"`
	Succeeded []string          `json:"succeeded"`
	Failed    []GoToolOpFailure `json:"failed"`
	Skipped   []string          `json:"skipped"`
	Snapshot  *GoToolsSnapshot  `json:"snapshot"`
}
```
All slice fields (`Tools`, `Succeeded`, `Failed`, `Skipped`) initialize to non-nil empty slices so JSON never serializes `null`.

#### Wails RPCs (`app.go`, `src/gui/renderer/bridge.js`, `src/gui/renderer/wailsjs/`)
1. `GoGetTools() (*golang.GoToolsSnapshot, error)` -> `window.api.goGetTools()`
2. `GoCheckToolUpdates() (*golang.GoToolsSnapshot, error)` -> `window.api.goCheckToolUpdates()`
3. `GoInstallTool(payload map[string]interface{}) (*golang.GoToolsOperationResult, error)` -> `window.api.goInstallTool({ target })` (streams via `a.emitToolLog("go-tools", line)`)
4. `GoUpdateTools(payload map[string]interface{}) (*golang.GoToolsOperationResult, error)` -> `window.api.goUpdateTools({ names })` (`names: []` means Update All; streams via `a.emitToolLog("go-tools", line)`)
5. `GoRebuildTools(payload map[string]interface{}) (*golang.GoToolsOperationResult, error)` -> `window.api.goRebuildTools({ names, staleOnly })` (streams via `a.emitToolLog("go-tools", line)`)
6. `GoRemoveTool(payload map[string]interface{}) (*golang.GoToolsOperationResult, error)` -> `window.api.goRemoveTool({ name })`
7. `GoToggleBinPath(payload map[string]interface{}) (bool, error)` -> `window.api.goToggleBinPath({ enable })`

- **`src/gui/renderer/wailsjs/`**: Add `GoToolInfo`, `GoToolsSnapshot`, `GoToolOpFailure`, and `GoToolsOperationResult` inside `export namespace golang` in `models.ts`, and bind all 7 methods in `go/main/App.js` and `go/main/App.d.ts`.
- **Event contract**: No new event channel needed — reuse `tool-log` with `{ toolId: "go-tools", text }`.

### 6. CLI & Frontend Integration (`pkg/cli/cli.go`, `src/gui/renderer/`)
- **`pkg/cli/cli.go`**: Intercept `args[0] == "tools"` in `handleGo` alongside `"config"`:
  - `yawps go tools [list]` (offline scan)
  - `yawps go tools check` (on-demand `@latest` check; exit `1` if Go inactive/disabled)
  - `yawps go tools install <pkg[@ver]>` (streams stdout lines directly, exit `1` on error)
  - `yawps go tools update <name|--all>` (continue-on-error batch summary, exit `1` if any failure)
  - `yawps go tools rebuild <name|--stale>` (pinned `@currentVersion`, continue-on-error batch summary, exit `1` if any failure)
  - `yawps go tools remove|rm|uninstall <name...> [-y|--yes|--force]` (TTY prompt unless flag passed, works offline, exit `1` on failure)
  - `yawps go tools path [status|add|remove]` (inspect or mutate `HKCU\Environment\Path`)
- **`src/gui/renderer/`**:
  - Update `ENGINE_METADATA.go.defaultCapabilities` to `['installed', 'download', 'go-settings', 'go-tools', 'env']`.
  - Add `.sub-tab-btn[data-cap="go-tools"]` (`Go Tools`) between `Go Settings` and `Environment & PATH` in `index.html`.
  - Use **`.go-tool-chip`** (distinct from Composer's `.tool-chip` class!) so clicking any of the 8 chips (`gopls`, `dlv`, `staticcheck`, `govulncheck`, `air`, `gofumpt`, `goimports`, `golangci-lint`) populates `#input-go-tool-pkg` without colliding with `#input-pkg-name`.
  - Filter `window.api.onToolLog` so `toolId === 'go-tools'` routes to `#go-tools-console-output` inside `#go-tools-console-drawer`, while `toolId === 'composer'` stays scoped to `#composer-console-output`.
  - Update the Go CLI cheat sheet rows in `app.js` to include `yawps go tools` examples.

## Risks / Trade-offs

- **Windows Binary File Locks (`gopls.exe` / IDE Language Servers)**: If an editor holds `gopls.exe` open, Windows denies overwriting during `go install` and denies `os.Remove`. Surface clear lock detection hints in `GoToolsOperationResult.Failed` / error messages and keep continue-on-error active in batch runs so unrelated tools still finish cleanly.
- **Cross-Major Module Paths (e.g. `golangci-lint` v1 vs v2)**: Go's `go list -m <mod>@latest` and `go install <pkg>@latest` stay within the installed major version suffix unless the user explicitly installs a `/v2` path. Document this behavior clearly and keep the `golangci-lint` popular chip pointing directly to `github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest`.
- **Offline / Private Repo Timeouts**: Putting `@latest` resolution behind explicit **Check Updates** / `yawps go tools check` guarantees opening the `Go Tools` tab is instant and works offline; per-tool errors preserve partial results cleanly.
- **Linux Cross-Testing**: Linux hosts lack Windows PE registry/locks; unit tests inject `MemoryEnvStore`, `readBuildInfo` mocks, `streamGoCmd` mocks, plus real `debug/buildinfo.ReadFile(os.Executable())` verification on the Go test binary itself.
