# PHP Release Catalog and Installer Specification

## Purpose

Fetch and normalize official Windows PHP release metadata from `windows.php.net`, resolve release queries by flavor and architecture, download and SHA256-verify zip archives with archive fallback, safely extract runtimes, bootstrap `php.ini`, and clean cached downloads.

## Requirements

### Requirement: Remote PHP Release Catalog Fetch and Normalization

The Go PHP engine (`pkg/engines/php`) SHALL fetch `https://windows.php.net/downloads/releases/releases.json` with a `15s` timeout and `User-Agent: YAWPS/0.2.0`, discard `version`, `source`, and `*pack*` keys, parse `(nts|ts)-(compiler)-(x64|x86)` entries into `ReleaseInfo`, and sort descending by semver.

#### Scenario: Successful Catalog Parse and Descending Semver Sort

- **WHEN** `releases.json` contains multiple PHP branches with `nts-vs16-x64`, `ts-vs16-x64`, `source`, and `test_pack` keys
- **THEN** `source` and `*pack*` keys are ignored
- **AND** valid builds are normalized with `id: "php-<version>-<type>-<arch>"`, `size` defaulting to `"Unknown"`, `url: "https://windows.php.net/downloads/releases/<zip.path>"`, and `archiveUrl: "https://windows.php.net/downloads/releases/archives/<zip.path>"`
- **AND** the returned list is sorted descending by `version`

#### Scenario: Remote Catalog Unreachable or Non-200 HTTP Response

- **WHEN** fetching `releases.json` fails due to network error, timeout, or non-200 HTTP status
- **THEN** the operation returns an error containing the failure or HTTP status without returning partial release data

#### Scenario: Runtime Parity — ReleaseInfo Schema and HTTP Timeout

- **WHEN** `FetchRemote` executes in the Go/Wails single runtime
- **THEN** Go uses a `15s` HTTP client timeout, sets `sha256` to `""` when absent, and `App.EngineFetchReleases("php")` returns `([]ReleaseInfo, error)` cleanly on failure with Node catalog code retired

### Requirement: Release Query Resolution

PHP release lookup SHALL resolve `"latest"` (or empty query), case-insensitive exact release IDs, exact versions, `major.minor` branches, and dotted major prefixes (`"8."`) filtered by thread-safety `type` (`nts` or `ts`) and `arch` (`x64` or `x86`).

#### Scenario: Resolve Branch Query to Highest Patch in Branch

- **WHEN** the caller queries `"8.3"` with `type: "nts"` and `arch: "x64"`
- **THEN** the resolver returns the highest descending semver release in branch `8.3` matching `nts` and `arch`

#### Scenario: Resolve Latest Query

- **WHEN** the caller queries `"latest"` or empty string with `type` and `arch`
- **THEN** the resolver returns the highest-version release matching that `type` and `arch`

#### Scenario: Runtime Parity — ID Matching, Prefix Stripping and Unmatched Return

- **WHEN** `FindRelease` resolves queries or misses a match
- **THEN** Go strips `php-` case-insensitively, checks exact `r.ID` (`EqualFold`), filters by `type` and `arch`, matches exact version, branch, or dotted major prefix (`HasPrefix(v, cleanQuery+".")`), and returns `"no PHP release found matching query..."` when unmatched

### Requirement: Idempotent Version Installation Check

Before downloading or extracting an archive, PHP `Install` SHALL inspect `<baseDir>/engines/php/versions/<id>/php.exe` and return immediately with `alreadyInstalled: true` and a `100%` `"completed"` progress event if `php.exe` already exists.

#### Scenario: Target PHP Version Already Installed

- **WHEN** `Install` is invoked for a release whose `<baseDir>/engines/php/versions/<id>/php.exe` already exists on disk
- **THEN** no network download or extraction runs, existing `php.ini` files are untouched, a `completed` (`100%`) `install-progress` event (`engineId: "php"`) is emitted, and `InstallResult` returns `alreadyInstalled: true`

### Requirement: Archive Download with Archive Fallback and Progress Streaming

When `<baseDir>/engines/php/downloads/<zipName>` is absent on disk, the platform downloader SHALL download atomically via a `.part` temp file from `url`, fall back to `archiveUrl` on failure or non-200 status, and emit throttled `install-progress` events (`0%–90%`).

#### Scenario: Primary Download Succeeds with Progress Events

- **WHEN** the archive is absent from `engines/php/downloads/` and `release.url` returns HTTP `200`
- **THEN** the archive is written to `<zipPath>.part` and atomically renamed to `<baseDir>/engines/php/downloads/<zipName>` while emitting `"downloading"` payloads (`engineId: "php"`, `message`, `receivedBytes`, `totalBytes`)

#### Scenario: Archived Release Falls Back to /archives/

- **WHEN** `release.url` returns HTTP `404` and `release.archiveUrl` returns HTTP `200`
- **THEN** the downloader retries `release.archiveUrl` transparently and saves the verified archive to `<baseDir>/engines/php/downloads/<zipName>`

#### Scenario: Both Primary and Fallback Downloads Fail

- **WHEN** both `release.url` and `release.archiveUrl` return non-200 responses
- **THEN** any `.part` temp file is deleted and installation aborts with a descriptive error before extraction

#### Scenario: Runtime Parity — Download Error Handling, Fallback Trigger and Progress Payloads

- **WHEN** `pkg/platform/archive` executes downloads after Node retirement
- **THEN** Go uses a `30m` client timeout, never dereferences a nil response or formats `<nil>` errors, deletes partial `.part` files on error, and emits throttled `100ms` updates scaled `0%–90%` with `engineId`, `message`, `receivedBytes`, and `totalBytes`

### Requirement: SHA256 Integrity Verification and Corrupt Cache Removal

When `release.sha256` is present, the platform installer SHALL compute the SHA256 digest of `<baseDir>/engines/php/downloads/<zipName>`, propagate any read error, and delete the archive and abort on mismatch.

#### Scenario: Checksum Mismatch Purges Corrupt Archive

- **WHEN** the computed SHA256 digest of `<baseDir>/engines/php/downloads/<zipName>` does not match `release.sha256`
- **THEN** the installer deletes `<zipPath>` and fails with a checksum mismatch error without extracting

#### Scenario: Runtime Parity — Verification Progress, Error Handling and Partial Cache

- **WHEN** `Install` verifies `<baseDir>/engines/php/downloads/<zipName>`
- **THEN** Go emits `"verifying"` (`92%`), propagates `computeSHA256` I/O errors immediately rather than ignoring them, skips verification when `release.sha256` is empty, and avoids partial cache poisoning via `.part` atomic download writes

### Requirement: Zip-Slip-Safe Archive Extraction

The platform extractor SHALL extract the verified PHP zip archive into `<baseDir>/engines/php/versions/<id>/` while emitting `"extracting"` (`95%`) progress and blocking path-traversal archive entries.

#### Scenario: Valid Archive Extraction

- **WHEN** extraction runs for a valid archive
- **THEN** runtime files (`php.exe`, `ext/`, `php.ini-development`, `php.ini-production`) are extracted under `<baseDir>/engines/php/versions/<id>/`

#### Scenario: Zip Slip Entry Skipped in Go

- **WHEN** an archive processed by Go `archive/zip` contains an entry attempting directory traversal (`../`) outside `destDir`
- **THEN** `ExtractZip` skips any entry whose cleaned path lacks `filepath.Clean(destDir) + PathSeparator`

#### Scenario: Runtime Parity — Windows Native tar.exe and PowerShell Fallback in Node

- **WHEN** archive extraction runs in the Go single runtime after Node retirement
- **THEN** Go `pkg/platform/archive.ExtractZip` handles all `.zip` and `.nupkg` extractions natively without shelling out to `tar.exe` or `powershell.exe`

### Requirement: Initial php.ini Configuration Bootstrap

After fresh extraction, the PHP installer SHALL create `<versionDir>/php.ini` from `php.ini-development` (falling back to `php.ini-production`) if absent, enable `extension_dir = "ext"`, set `date.timezone = UTC`, and enable core starter web extensions (`curl`, `fileinfo`, `mbstring`, `openssl`, `pdo_mysql`, `pdo_sqlite`, `sqlite3`, `zip`).

#### Scenario: Fresh Extraction Creates php.ini From Development Template

- **WHEN** `php.ini` does not exist and `php.ini-development` is present in `<versionDir>`
- **THEN** `php.ini` is created with `extension_dir = "ext"` enabled

#### Scenario: Missing Ini Templates Do Not Fail Installation

- **WHEN** neither `php.ini-development` nor `php.ini-production` exists in `<versionDir>`
- **THEN** `php.ini` bootstrap returns `nil` without aborting the installation

#### Scenario: Runtime Parity — Initial Extensions and Timezone Defaults

- **WHEN** bootstrapping `php.ini` on fresh installation in `pkg/engines/php`
- **THEN** Go emits `"configuring"` (`98%`), enables `extension_dir = "ext"`, sets `date.timezone = UTC`, enables the 8 starter extensions (`curl`, `fileinfo`, `mbstring`, `openssl`, `pdo_mysql`, `pdo_sqlite`, `sqlite3`, `zip`), and returns any I/O error instead of discarding it

### Requirement: Download Cache Cleanup

PHP cache cleanup SHALL remove cached `.zip` files from `<baseDir>/engines/php/downloads/`, deleting either all `.zip` files or only those whose filenames match a case-insensitive version substring filter.

#### Scenario: Clean All Cached Archives

- **WHEN** `CleanCachedArchives("")` runs without a filter
- **THEN** every `.zip` file in `<baseDir>/engines/php/downloads/` is deleted and the list of deleted file paths is returned

#### Scenario: Clean Cached Archives Matching Version Substring

- **WHEN** `CleanCachedArchives("8.3.36")` runs with a version filter
- **THEN** only `.zip` archives whose filename contains `"8.3.36"` (case-insensitive) are deleted, preserving cached archives for other versions
