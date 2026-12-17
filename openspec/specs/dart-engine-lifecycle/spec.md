# dart-engine-lifecycle Specification

## Purpose

Manage standalone Windows Dart SDK releases from the official Google Cloud Storage Dart archive (`storage.googleapis.com/dart-archive`), including SemVer-sorted `stable`/`beta` catalogs, explicit `dev` installs, `.sha256sum` verification, `dart-sdk/` prefix-stripped extraction, NTFS junction switching (`engines/dart/current\bin`), `dart.exe`/`dart.bat` shadowing detection, same-branch updates, and uninstallation.

## Requirements

### Requirement: Dart Release Catalog Fetch and SemVer Normalization

The Dart engine (`pkg/engines/dart`) SHALL query the official Dart GCS bucket prefix listing (`storage.googleapis.com/storage/v1/b/dart-archive/o`) for `stable` and `beta` channels (paginating `nextPageToken` and skipping `latest/`), map versions into `ReleaseInfo`, and sort descending by Dart SemVer precedence.

#### Scenario: Successful Catalog Parse and SemVer Descending Sort

- **WHEN** the GCS prefix API returns `stable` versions including `3.9.4`, `3.11.2`, and `latest/` alongside `beta` versions such as `3.12.0-113.1.beta`
- **THEN** `latest/` is excluded, `stable` entries set `type: "stable"`, `beta` entries set `type: "beta"`, `branch` is `<major>.<minor>`, and `Meta` records `channel`
- **AND** results sort descending by SemVer so `3.11.2` ranks above `3.9.4` despite lexicographic GCS ordering

#### Scenario: Remote Catalog Failure Returns a Descriptive Error

- **WHEN** querying the Dart GCS bucket listing fails due to network error, timeout, non-200 HTTP status, or malformed JSON
- **THEN** `FetchRemote` returns a descriptive error without returning partial release entries

### Requirement: Dart Release Query Resolution

Dart release lookup SHALL resolve `latest`, `stable`, `beta`, explicit `dev` queries (via `channels/dev/release/` without crawling `dev` during `FetchRemote`), exact versions, and `major.minor` prefixes, normalizing architectures to `x64`, `arm64`, or `ia32` (accepting `x86`/`386` aliases) and failing clearly when unmatched.

#### Scenario: Latest and Branch Queries Resolve Highest Stable Patch

- **WHEN** the caller queries `latest`, `stable`, or `"3.11"` with default architecture `x64`
- **THEN** `FindRelease` returns the highest `stable` patch matching the query (or newest `stable` release for `latest`), resolving `channels/<ch>/release/latest/VERSION` when available

#### Scenario: Explicit Dev Query Resolves Without Full Dev Catalog Crawl

- **WHEN** the caller queries `"dev"` or an explicit dev version such as `"3.15.0-210.0.dev"`
- **THEN** `FindRelease` resolves the `dev` channel target directly from `channels/dev/release/` metadata without requiring `FetchRemote` to list all `dev` snapshots

#### Scenario: Architecture Aliases and Unmatched Queries

- **WHEN** the caller passes `--x86` or `--386` versus an unsupported architecture such as `"ppc64"`
- **THEN** `x86` and `386` normalize to `ia32` (`dartsdk-windows-ia32-release.zip`), while unsupported architectures fail immediately with an actionable error

### Requirement: Dart Archive Download, Checksum Verification, Prefix Extraction and Sidecar

Dart `Install` SHALL skip if `<baseDir>/engines/dart/versions/<id>/bin/dart.exe` exists, otherwise download `dartsdk-windows-<arch>-release.zip` atomically via `.part`, fetch and verify its `<zip_url>.sha256sum` before extraction, extract with `StripPrefix: "dart-sdk/"`, write `.yawps-dart.json`, and support filtered `CleanCache`.

#### Scenario: Target Dart Version Already Installed

- **WHEN** `Install` runs for a release whose `<baseDir>/engines/dart/versions/<id>/bin/dart.exe` already exists on disk
- **THEN** no network download or extraction runs, a `completed` (`100%`) `install-progress` event (`engineId: "dart"`) is emitted, and `InstallResult` returns `alreadyInstalled: true`

#### Scenario: Download, .sha256sum Verification, Extraction and Sidecar

- **WHEN** installing an uncached Dart release such as `3.11.2` for `x64` or `arm64`
- **THEN** the downloader streams to `<zipPath>.part` (`0%-90%`), fetches `<zip_url>.sha256sum`, verifies SHA-256 (`92%`), extracts with `StripPrefix: "dart-sdk/"` (`95%`) so `bin/dart.exe` lands at `engines/dart/versions/<id>/bin/dart.exe`, and writes `.yawps-dart.json` (`98%`) recording `channel` and `arch`

#### Scenario: Missing Archive or Checksum Mismatch Aborts Cleanly

- **WHEN** the target architecture ZIP or `.sha256sum` returns HTTP `404` (for example `arm64` on a legacy Dart version) or the SHA-256 digest mismatches
- **THEN** installation removes any partial or corrupt archive, leaves `engines/dart/versions/` clean, and returns a descriptive error

#### Scenario: Clean Cached Dart Archives With Optional Filter

- **WHEN** `CleanCache("3.11.2")` or `CleanCache("")` runs
- **THEN** only matching `.zip` archives (or all `.zip` archives when empty) under `<baseDir>/engines/dart/downloads/` are deleted and returned

### Requirement: Dart Version Discovery, Junction Switching and PATH-Only Wiring

The Dart engine SHALL discover `engines/dart/versions/*/bin/dart.exe`, switch `<baseDir>/engines/dart/current` via NTFS junction, prepend `<baseDir>\engines\dart\current\bin` to User `PATH` preserving `REG_EXPAND_SZ` and broadcasting `WM_SETTINGCHANGE`, persist `enabled`/`lastActiveId` in `config.json`, and write no Dart-specific registry variables.

#### Scenario: Switch Wires NTFS Junction and Bin PATH Entry

- **WHEN** `Switch("3.11")` runs with `dart-3.11.2-x64` installed
- **THEN** `<baseDir>/engines/dart/current` points to `engines/dart/versions/dart-3.11.2-x64`, `<baseDir>\engines\dart\current\bin` is prepended to `HKCU\Environment\Path` preserving `REG_EXPAND_SZ`, `config.json` sets `enabled: true` and `lastActiveId`, and `WM_SETTINGCHANGE` is broadcast

#### Scenario: Disable and Re-Enable Preserve Installed Versions

- **WHEN** `Disable` then `Enable` runs on the Dart engine
- **THEN** disabling unlinks `engines/dart/current` and removes `engines/dart/current\bin` from User `PATH` while keeping all installed versions and archives, and re-enabling restores `lastActiveId` (or the newest installed version) and User `PATH`

### Requirement: Dart Environment Inspection and Shadowing Detection

Dart `GetPathStatus` SHALL report `engines/dart/current`, `PathEntry` (`engines/dart/current\bin`), `isInUserPath`, executable precedence across both `dart.exe` and `dart.bat`, `isPrimary`, and read-only `PUB_CACHE` inspection without writing any Dart environment variable.

#### Scenario: Flutter Bundled dart.bat Shadowing Is Detected

- **WHEN** `<baseDir>\engines\flutter\current\bin\dart.bat` (or another external `dart.bat`/`dart.exe`) precedes `<baseDir>\engines\dart\current\bin\dart.exe` in effective `PATH`
- **THEN** `GetPathStatus` lists both executables in `activeLocations` and sets `isPrimary: false`, surfacing that Flutter or an external installation owns the `dart` command

#### Scenario: Read-Only PUB_CACHE Reporting Without Registry Writes

- **WHEN** `GetPathStatus` inspects `PUB_CACHE` (configured via User/System/Session env or default `%LOCALAPPDATA%\Pub\Cache`)
- **THEN** `envVars` includes `PUB_CACHE` read-only (`isConfigured` reflecting explicit env override vs default path) and YAWPS never creates or deletes `PUB_CACHE` in `HKCU\Environment`

### Requirement: Dart Branch Updates and Version Uninstallation

Dart `CheckUpdates` and `Update` SHALL detect newer releases only within the same `major.minor` branch, channel (`stable`/`beta`), and architecture, install side-by-side, switch if the updated version was active (`UpdateResult`), and support `Uninstall` with fallback switching or cleanup.

#### Scenario: Same-Minor Patch Update Switches Active Version

- **WHEN** `dart-3.11.1-x64` (`stable`) is active and `3.11.6` (`stable`) and `3.12.0` (`stable`) exist
- **THEN** `CheckUpdates` reports only `3.11.6` and `Update` installs it side-by-side, switches `engines/dart/current` (`switched: true`), and returns canonical `UpdateResult`

#### Scenario: Uninstall Active Dart Version Falls Back or Unlinks

- **WHEN** uninstalling the active Dart version with another installed version present (`autoSwitch: true`) versus uninstalling the sole version
- **THEN** with another version present `current` switches to the highest remaining version before deletion, whereas removing the sole version unlinks `current`, clears `lastActiveId`, removes `engines/dart/current\bin` from User `PATH`, and surfaces file-lock hints on failure
