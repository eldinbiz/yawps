# Golang Engine Lifecycle Specification

## Purpose

Manage official Windows Go (Golang) toolchain releases from `go.dev/dl/`, SHA-256 verified `.zip` installation with `go/` prefix stripping, zero-UAC NTFS junction switching with `current\bin` `PATH` and safe `GOROOT` wiring, branch updates, and uninstallation.

## Requirements

### Requirement: Remote Go Release Catalog Fetch and Normalization

The Go engine (`pkg/engines/golang`) SHALL fetch `https://go.dev/dl/?mode=json&include=all` with a `15s` timeout and `User-Agent: YAWPS/0.2.0`, filter files to `os == "windows"` and `kind == "archive"` across `amd64`, `386`, and `arm64`, map each into `ReleaseInfo`, and sort descending using Go-aware version precedence.

#### Scenario: Successful Catalog Parse and Go-Aware Descending Sort

- **WHEN** `go.dev/dl/?mode=json&include=all` returns entries including `go1.25.0`, `go1.25rc2`, `go1.25beta1`, `go1.20`, Linux tarballs, Windows `.msi` installers, and Windows `.zip` archives (`amd64`, `386`, `arm64`)
- **THEN** only `os == "windows"` and `kind == "archive"` files for `amd64`, `386`, or `arm64` are kept
- **AND** each `ReleaseInfo` sets `id: "go-<version>-<arch>"`, `type` to `"stable"` when `entry.stable` is `true` or `"unstable"` otherwise, `url: "https://go.dev/dl/<filename>"`, `archiveUrl: "https://dl.google.com/go/<filename>"`, `sha256`, and formatted `size`
- **AND** results sort descending so `1.25.0` ranks above `1.25rc2`, `1.25rc2` ranks above `1.25beta1`, and 2-part tags such as `1.20` parse accurately

#### Scenario: Remote Catalog Network Failure or Non-200 HTTP Response

- **WHEN** fetching `https://go.dev/dl/?mode=json&include=all` fails due to network error, timeout, malformed JSON, or non-200 HTTP status
- **THEN** `FetchRemote` returns a descriptive error without returning partial release entries

### Requirement: Go Release Query Resolution

Go release lookup SHALL resolve `"latest"` (or empty query), exact release IDs, exact versions (including explicit pre-release versions such as `1.25rc1`), `major.minor` branches, and dotted major prefixes (`"1"`), defaulting to `arch: "amd64"` and `stable` releases unless unstable releases are explicitly requested.

#### Scenario: Branch Query Resolves Highest Stable Patch

- **WHEN** the caller queries `"1.24"` with default `type` and `arch: "amd64"` while `1.24rc1` and `1.24.2` exist
- **THEN** `FindRelease` ignores pre-release entries and returns the highest stable release in branch `1.24` (`go-1.24.2-amd64`)

#### Scenario: Explicit Pre-Release Query or Unstable Flag Matches RC and Beta

- **WHEN** the caller queries `"1.25rc1"` directly or passes `type: "unstable"` / `"all"` with `"1.25"`
- **THEN** `FindRelease` matches the requested pre-release (`go-1.25rc1-amd64`)

#### Scenario: Unmatched Query Returns Clear Error

- **WHEN** no Windows archive release matches the requested query and architecture
- **THEN** `FindRelease` returns an error identifying the unmatched query and architecture

### Requirement: Go Archive Download, Verification, Prefix-Stripped Extraction and Cache Clean

Before downloading, Go `Install` SHALL skip if `<baseDir>/engines/go/versions/<id>/bin/go.exe` already exists, otherwise download atomically via `.part` with `dl.google.com/go/` fallback, verify SHA-256, extract with `StripPrefix: "go/"`, optionally auto-switch, and clean matching `.zip` cache files.

#### Scenario: Target Go Version Already Installed

- **WHEN** `Install` is invoked for a release whose `<baseDir>/engines/go/versions/<id>/bin/go.exe` already exists on disk
- **THEN** no network download or extraction runs, a `completed` (`100%`) `install-progress` event (`engineId: "go"`) is emitted, and `InstallResult` returns `alreadyInstalled: true`

#### Scenario: Fallback Download, SHA-256 Verification and StripPrefix Extraction

- **WHEN** the cached `.zip` is absent, primary `go.dev/dl/<filename>` fails, and fallback `dl.google.com/go/<filename>` returns HTTP `200`
- **THEN** the downloader streams to `<zipPath>.part` (`0%–90%` progress), renames to `<baseDir>/engines/go/downloads/<zipName>`, verifies SHA-256 (`92%`), and extracts with `StripPrefix: "go/"` (`95%`) so `bin/go.exe` lands at `<baseDir>/engines/go/versions/<id>/bin/go.exe`

#### Scenario: Checksum Mismatch Aborts Before Extraction

- **WHEN** the computed SHA-256 digest of the cached or downloaded Go `.zip` does not match `release.sha256`
- **THEN** the archive is deleted and installation fails with a checksum mismatch error without writing to `engines/go/versions/`

#### Scenario: Clean Cached Go Archives With Optional Filter

- **WHEN** `CleanCache("1.24.2")` runs (or `CleanCache("")` without filter)
- **THEN** only `.zip` files in `<baseDir>/engines/go/downloads/` matching `"1.24.2"` case-insensitively (or all `.zip` files when empty) are deleted and returned

### Requirement: Go Version Discovery, Junction Switching and Option A Environment Wiring

The Go engine SHALL discover `engines/go/versions/*/bin/go.exe`, switch `<baseDir>/engines/go/current` via NTFS junction, wire `<baseDir>\engines\go\current\bin` into User `PATH` and `HKCU\Environment\GOROOT = <baseDir>\engines\go\current`, report read-only `GOPATH` status, and safely clear YAWPS-managed `GOROOT` without touching `GOPATH` or `GOTOOLCHAIN`.

#### Scenario: Switch Wires NTFS Junction, current\bin PATH and GOROOT

- **WHEN** `Switch("1.24")` runs with `go-1.24.2-amd64` installed
- **THEN** `<baseDir>/engines/go/current` is created as an NTFS junction to `engines/go/versions/go-1.24.2-amd64`, `config.json` persists `enabled: true` and `lastActiveId`, `<baseDir>\engines\go\current\bin` is prepended to `HKCU\Environment\Path` preserving `REG_EXPAND_SZ`, `HKCU\Environment\GOROOT` is set to `<baseDir>\engines\go\current`, and `WM_SETTINGCHANGE` is broadcast

#### Scenario: Disable or RemovePath Preserves Unrelated User GOROOT

- **WHEN** `Disable` or `RemovePath` runs while `HKCU\Environment\GOROOT` equals `<baseDir>\engines\go\current` vs when it holds an unrelated custom path (e.g. `D:\custom-go`)
- **THEN** `<baseDir>\engines\go\current\bin` is removed from User `PATH` and `<baseDir>/engines/go/current` is unlinked in both cases
- **AND** `HKCU\Environment\GOROOT` is deleted only when it points to `<baseDir>\engines\go\current`, leaving custom `GOROOT`, `GOPATH`, and `GOTOOLCHAIN` untouched

#### Scenario: Re-Enable Restores Last Active Version, PATH and GOROOT

- **WHEN** `Enable` runs on a disabled Go engine with `lastActiveId` (or installed versions) on disk
- **THEN** `config.json` sets `enabled: true`, `engines/go/current` is recreated to `lastActiveId` (or the newest installed version), `<baseDir>\engines\go\current\bin` is ensured in User `PATH`, and `HKCU\Environment\GOROOT` is restored

#### Scenario: PathStatus Reports go.exe Precedence, GOROOT and Detected GOPATH

- **WHEN** `GetPathStatus` inspects the environment while `C:\Program Files\Go\bin\go.exe` precedes `<baseDir>\engines\go\current\bin\go.exe`
- **THEN** `PathStatus` sets `currentLink` to `engines/go/current`, `pathEntry` to `engines/go/current/bin`, `isPrimary: false`, lists both executables in `activeLocations`, and populates `envVars` with `GOROOT` (`isConfigured: true` when matching `currentLink`) and read-only detected `GOPATH` (`%GOPATH%` or `%USERPROFILE%\go`)

### Requirement: Go Branch Updates and Version Uninstallation

The Go engine SHALL check minor-branch patch updates (and pre-release upgrades to newer candidates or stable on the same branch), perform side-by-side `Update` switching if active (`UpdateResult`), and uninstall versions with optional cache cleanup and active fallback switching.

#### Scenario: Branch Patch or Pre-Release Upgrade Switches Active Version

- **WHEN** `go-1.24.1-amd64` (or `go-1.25rc1-amd64`) is active and `1.24.2` (or `1.25.0`) is available on the same minor branch and arch
- **THEN** `CheckUpdates` reports the newer `UpdateItem` and `Update` installs the new version side-by-side, switches `engines/go/current` (`switched: true`), and returns canonical `UpdateResult` (`updated: true`, `oldVersion`, `newVersion`)

#### Scenario: Uninstall Active Go Version Falls Back or Cleans GOROOT

- **WHEN** uninstalling the active Go version while another Go version exists (`autoSwitch: true`) vs when uninstalling the sole Go version
- **THEN** if another version exists, `engines/go/current` switches to the highest remaining version (`switchedTo` populated) before deleting the target directory
- **AND** if no other version remains, `engines/go/current` is unlinked, `lastActiveId` is cleared, and YAWPS-managed `HKCU\Environment\GOROOT` is removed cleanly before deleting the target directory
