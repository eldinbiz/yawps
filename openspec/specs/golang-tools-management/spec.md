# Golang Tools Management Specification

## Purpose

Inspect and manage global Go CLI binaries installed under `GOBIN` or `<first GOPATH>\bin` via pure-Go `debug/buildinfo` offline scanning, exact toolchain drift detection, on-demand `go list -m` outdated checks, isolated streaming `go install` / pinned rebuild / update / batch operations / safe deletion, and zero-UAC User `PATH` integration.

## Requirements

### Requirement: Go Bin Directory Resolution and Offline buildinfo Tool Scanning

The Go engine (`pkg/engines/golang`) SHALL resolve `goBinDir` (`GOBIN` or first `GOPATH\bin`), scan `*.exe` files via stdlib `debug/buildinfo.ReadFile`, classify local/non-Go binaries cleanly, and degrade safely offline when Go is disabled or inactive.

#### Scenario: Active Enabled Go Resolves Bin Directory and Scans PE Metadata

- **WHEN** `GetTools()` runs while an active YAWPS Go toolchain is enabled (`dependencySatisfied: true`)
- **THEN** YAWPS resolves `goBinDir` from active `go.exe env -json` (`GOBIN` if non-empty, else `<first entry of filepath.SplitList(GOPATH)>\bin`), checks `IsDirectoryInUserPath(goBinDir)`, and reads each `*.exe` in `goBinDir` using `debug/buildinfo.ReadFile`
- **AND** populates `GoToolInfo` fields (`name`, `binaryName`, `path`, `packagePath`, `modulePath`, `version`, `goVersion`, `sizeBytes`, `modTime`, `isGoBinary`, `isLocalBuild`, `canUpdate`, `canRebuild`, `isStaleToolchain`) sorted deterministically by lowercase `binaryName`

#### Scenario: Disabled or Inactive Go Toolchain Uses Degraded Offline Fallback Resolution

- **WHEN** `GetTools()` runs while Go is disabled in `config.json` or no active Go version is installed (`dependencySatisfied: false`)
- **THEN** YAWPS never executes an external system `go.exe` from `PATH`, resolves `goBinDir` using offline precedence (`HKCU`/process `GOBIN` -> `GOENV` file `GOBIN` -> `GOPATH\bin` -> `%USERPROFILE%\go\bin`), still scans existing `*.exe` binaries cleanly, and sets `isStaleToolchain: false` on all entries

#### Scenario: Local Development Builds and Non-Go Executables Classified Without Failing Scan

- **WHEN** `goBinDir` contains a `(devel)`, `+dirty`, or `command-line-arguments` Go binary alongside a non-Go `.exe` utility
- **THEN** the scan completes cleanly without error, marks `(devel)`/`+dirty`/`command-line-arguments` tools `isLocalBuild: true` and `canUpdate: false`/`canRebuild: false` (unless a clean package path + valid semver exists for rebuild), marks the non-Go binary `isGoBinary: false` and `canUpdate: false`/`canRebuild: false`, and keeps deletion enabled for both

### Requirement: On-Demand Outdated Tool Checking and Exact Toolchain Drift Detection

YAWPS SHALL flag exact Go toolchain mismatches (`bi.GoVersion != "go"+activeVersion`) automatically during scans and run `go list -m -json <module>@latest` strictly on demand respecting `GOPROXY` and `GOPRIVATE` without aborting on offline or private modules.

#### Scenario: Exact Toolchain Drift Marks Stale Binaries Across Patch Releases

- **WHEN** the active Go version is `1.24.2` and `goBinDir` holds `dlv.exe` built with `go1.24.1` and `gopls.exe` built with `go1.24.2`
- **THEN** `dlv.exe` is marked `isStaleToolchain: true` (exact match check `"go1.24.1" != "go1.24.2"`) while `gopls.exe` is marked `isStaleToolchain: false`, and `snapshot.staleCount` equals `1`

#### Scenario: On-Demand CheckToolUpdates Resolves Latest Versions via Bounded Concurrency

- **WHEN** `CheckToolUpdates()` runs with an active enabled Go toolchain
- **THEN** YAWPS runs `go.exe list -m -json <modulePath>@latest` (with `GOROOT=<current>`, `GOWORK=off`, neutral temp working dir, hidden console window, and bounded worker concurrency) deduplicated across unique module paths, sets `latestVersion` and semver-compared `isOutdated: true` on updatable tools, and requires active Go (`dependencySatisfied` error if disabled/inactive)

#### Scenario: Offline or Private Module Lookup Failure Preserves Remaining Update Results

- **WHEN** `CheckToolUpdates()` checks two tools and one fails due to an offline network error or unreachable `GOPRIVATE` host
- **THEN** the failing tool records a descriptive `updateCheckError` without crashing or discarding results for the remaining reachable tools

### Requirement: Isolated Streaming Go Tool Install, Update, Pinned Rebuild and Safe Removal

Go tool mutations SHALL validate targets safely, run hidden `go.exe install` isolated with `GOWORK=off` and neutral `cmd.Dir` while streaming `tool-log` lines, distinguish `@latest` updates from `@currentVersion` pinned rebuilds with continue-on-error batch runs, and guard binary removal against path traversal and Windows file locks.

#### Scenario: InstallTool Defaults to Latest and Isolates Active Workspace Modules

- **WHEN** `InstallTool("golang.org/x/tools/gopls")` runs (with or without explicit `@version`)
- **THEN** YAWPS rejects targets containing whitespace, quotes, shell metacharacters, or leading `-`, appends `@latest` when no `@` version suffix is present, executes `<current>/bin/go.exe install golang.org/x/tools/gopls@latest` with `GOROOT=<current>`, `GOWORK=off`, `cmd.Dir = os.TempDir()`, and hidden console window, streams output lines via callback, ensures `goBinDir`, and returns refreshed `snapshot`

#### Scenario: Pinned Rebuild vs Update Execution

- **WHEN** `RebuildTools` runs for `dlv.exe` (`v1.24.0`) vs `UpdateTools` for `dlv.exe`
- **THEN** `RebuildTools` executes `go install <packagePath>@v1.24.0` to recompile the exact pinned version using the active Go toolchain, whereas `UpdateTools` executes `go install <packagePath>@latest`

#### Scenario: Batch Update All and Rebuild All Stale Continue on Error

- **WHEN** `UpdateTools(nil)` (All) or `RebuildTools(nil, true)` (Stale Only) runs across multiple binaries including a `(devel)` binary and a file-locked `.exe`
- **THEN** local `(devel)` and non-Go binaries are recorded in `skipped`, remaining eligible targets execute sequentially without aborting on failure, the file-locked failure is captured in `failed` with an actionable close-running-process hint, `succeeded` lists completed binaries, and `result.snapshot` reflects the post-run state

#### Scenario: Safe Binary Removal Blocks Path Traversal and Explains Windows File Locks

- **WHEN** `RemoveTool("../evil.exe")` is called vs `RemoveTool("gopls.exe")` while `gopls.exe` is locked by an IDE process
- **THEN** path-traversal names containing `/` or `\` or `..` are rejected before touching disk, non-Windows-locked deletions remove only `<goBinDir>/<binaryName>` cleanly even when Go is disabled, and Windows sharing-violation / `Access is denied` errors return an explicit hint to close processes using that binary

### Requirement: Zero-UAC Go Bin Directory User PATH Toggle and Go Tools Capability Exposure

YAWPS SHALL manage the resolved `goBinDir` entry in `HKCU\Environment\Path` using standard-user permissions preserving `REG_EXPAND_SZ` and advertise `"go-tools"` in `golang.Engine.Capabilities()`.

#### Scenario: ToggleBinPath Modifies HKCU User PATH Even in Degraded Offline Mode

- **WHEN** `ToggleBinPath(true)` or `ToggleBinPath(false)` runs (with active Go or degraded fallback `goBinDir`)
- **THEN** enabling creates `goBinDir` if missing and prepends it via `AddDirectoryToUserPath`, disabling calls `RemoveDirectoryFromUserPath`, both preserve `REG_EXPAND_SZ` and broadcast `WM_SETTINGCHANGE`, and the returned boolean reflects `IsDirectoryInUserPath(goBinDir)`

#### Scenario: Go Engine Advertises go-tools Capability in Ordered Registry List

- **WHEN** `Registry.GetWorkspaceState()` or `Registry.GetEngineState("go")` builds engine metadata
- **THEN** `golang.Engine.Capabilities()` returns `["installed", "download", "go-settings", "go-tools", "env"]` without altering PHP capabilities or `TOOLS -> Composer`
