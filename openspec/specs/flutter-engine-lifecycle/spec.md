# flutter-engine-lifecycle Specification

## Purpose

Manage official Windows Flutter SDK releases from `releases_windows.json` with inline SHA-256 verified large-archive installation, `flutter/` prefix-stripped extraction, NTFS junction switching (`engines/flutter/current\bin`), PATH-only wiring with read-only `FLUTTER_ROOT`/`PUB_CACHE` and `git` inspection, same-branch hotfix updates, and uninstallation.

## Requirements

### Requirement: Flutter Release Catalog Fetch and Normalization

The Flutter engine (`pkg/engines/flutter`) SHALL fetch `https://storage.googleapis.com/flutter_infra_release/releases/releases_windows.json` with a `30s` timeout and `User-Agent: YAWPS/0.2.0`, retain `stable` and `beta` Windows releases, populate `Meta` (`channel`, `dart_sdk_version`, `dart_sdk_arch`, `release_date`, `hash`), and sort descending by version precedence.

#### Scenario: Successful Catalog Parse With Bundled Dart Metadata

- **WHEN** `releases_windows.json` returns `base_url`, `current_release`, and `releases` entries across `stable` (`3.50.0`), `beta` (`3.51.0-0.1.pre`), and legacy entries
- **THEN** `FetchRemote` keeps `stable` and `beta` entries (`branch` set to `<major>.<minor>`, `arch` normalized to `"x64"`, `url` built from `base_url + "/" + archive`, inline `sha256` preserved)
- **AND** `Meta` records `channel`, `dart_sdk_version`, `dart_sdk_arch`, `release_date`, and `hash`, sorted newest first

#### Scenario: Remote Catalog Failure Returns a Descriptive Error

- **WHEN** fetching `releases_windows.json` fails due to network error, timeout, non-200 HTTP status, or malformed JSON
- **THEN** `FetchRemote` returns a descriptive error without returning partial release entries

### Requirement: Flutter Release Query Resolution

Flutter release lookup SHALL resolve `latest`, `stable`, `beta`, exact versions, and `major.minor` branches, default to `stable` and `x64`, and return an explicit error when a non-`x64` architecture or unmatched version is requested.

#### Scenario: Latest and Branch Queries Resolve Highest Matching Channel Release

- **WHEN** the caller queries `latest`, `stable`, `beta`, or `"3.50"` with default `x64`
- **THEN** `FindRelease` returns the newest matching `stable` release (or `beta` when requested), preferring exact ID/version matches before `major.minor` prefix matches

#### Scenario: Unsupported Non-x64 Architecture Fails Clearly

- **WHEN** a caller explicitly requests `arch: "arm64"` or `"x86"` for Flutter on Windows
- **THEN** `FindRelease` returns a clear error stating that official Windows Flutter SDK bundles are distributed for `x64` only

### Requirement: Flutter Archive Download, Verification, Prefix Extraction and Cache Clean

Flutter `Install` SHALL skip if `<baseDir>/engines/flutter/versions/<id>/bin/flutter.bat` exists, otherwise download the ~1 GB ZIP atomically via `.part` using an extended download timeout (`60m`), verify the JSON-provided SHA-256 before extraction, extract with `StripPrefix: "flutter/"`, write `.yawps-flutter.json`, and support `CleanCache`.

#### Scenario: Target Flutter Version Already Installed

- **WHEN** `Install` runs for a release whose `<baseDir>/engines/flutter/versions/<id>/bin/flutter.bat` already exists on disk
- **THEN** no network download or extraction runs, a `completed` (`100%`) `install-progress` event (`engineId: "flutter"`) is emitted, and `InstallResult` returns `alreadyInstalled: true`

#### Scenario: Large Archive Download, SHA-256 Verification and Extraction

- **WHEN** installing an uncached Flutter release such as `3.50.0` (`stable`)
- **THEN** the downloader streams to `<zipPath>.part` (`0%-90%`) with a `60m` client timeout, verifies the inline `sha256` digest (`92%`), extracts with `StripPrefix: "flutter/"` (`95%`) so `bin/flutter.bat` and `bin/dart.bat` land under `engines/flutter/versions/<id>/bin/`, and writes `.yawps-flutter.json` (`98%`)

#### Scenario: Checksum Mismatch or Missing Launcher Fails Cleanly

- **WHEN** the archive SHA-256 mismatches or extraction produces a directory without `bin/flutter.bat`
- **THEN** installation removes the corrupt archive or incomplete version directory and returns an actionable error without touching `engines/flutter/current`

#### Scenario: Clean Cached Flutter Archives With Optional Filter

- **WHEN** `CleanCache("3.50.0")` or `CleanCache("")` runs
- **THEN** only matching `.zip` archives (or all `.zip` archives when empty) under `<baseDir>/engines/flutter/downloads/` are deleted and returned

### Requirement: Flutter Version Discovery, Junction Switching and PATH-Only Wiring

The Flutter engine SHALL discover `engines/flutter/versions/*/bin/flutter.bat`, switch `<baseDir>/engines/flutter/current` via NTFS junction, prepend `<baseDir>\engines\flutter\current\bin` to User `PATH` preserving `REG_EXPAND_SZ` and broadcasting `WM_SETTINGCHANGE`, persist `enabled`/`lastActiveId` in `config.json`, and never write `FLUTTER_ROOT`.

#### Scenario: Switch Wires NTFS Junction and Bin PATH Entry Without Writing FLUTTER_ROOT

- **WHEN** `Switch("3.50")` runs with `flutter-3.50.0-stable` installed
- **THEN** `<baseDir>/engines/flutter/current` becomes an NTFS junction to `engines/flutter/versions/flutter-3.50.0-stable`, `<baseDir>\engines\flutter\current\bin` is prepended to `HKCU\Environment\Path`, `config.json` stores `enabled: true` and `lastActiveId`, `WM_SETTINGCHANGE` is broadcast, and `HKCU\Environment\FLUTTER_ROOT` is left untouched

#### Scenario: Disable and Re-Enable Preserve Installed Versions

- **WHEN** `Disable` then `Enable` runs on Flutter
- **THEN** disabling removes `engines/flutter/current\bin` from User `PATH` and unlinks `engines/flutter/current` while preserving installed SDK directories and ZIPs, and re-enabling restores `lastActiveId` (or the newest installed version) and User `PATH`

### Requirement: Flutter Environment Inspection, External FLUTTER_ROOT Warning and Git Check

Flutter `GetPathStatus` SHALL scan `"flutter.bat"` via `ScanExecutableLocations`, inspect `FLUTTER_ROOT` (flagging pre-existing external overrides) and `PUB_CACHE` read-only, and surface non-blocking `git`-on-`PATH` availability and `flutter upgrade` drift notes.

#### Scenario: Pre-Existing External FLUTTER_ROOT Is Flagged Read-Only

- **WHEN** `FLUTTER_ROOT` is already set in `HKCU`, `HKLM`, or the session environment (for example `C:\src\flutter`)
- **THEN** `GetPathStatus` includes `FLUTTER_ROOT` read-only in `envVars` flagged as an external override without mutating or deleting it

#### Scenario: Missing Git on PATH Surfaces Non-Blocking Prerequisite Warning

- **WHEN** `git.exe` is not resolved in the effective `PATH`
- **THEN** status/environment inspection continues succeeding while reporting an actionable notice that `flutter.bat` requires Git on `PATH`

### Requirement: Flutter Hotfix Updates and Version Uninstallation

Flutter `CheckUpdates` and `Update` SHALL detect newer releases only within the same `major.minor` branch and channel (`stable` or `beta`), install side-by-side, switch if the updated version was active (`UpdateResult`), and support `Uninstall` with fallback switching or cleanup.

#### Scenario: Same-Minor Hotfix Updates Without Jumping Feature Releases

- **WHEN** `flutter-3.50.0-stable` is installed and `3.50.2` (`stable`) and `3.53.0` (`stable`) are published
- **THEN** `CheckUpdates` reports only `3.50.2` (`3.53.0` is ignored) and `Update` installs `flutter-3.50.2-stable` side-by-side and switches `current` if `3.50.0` was active

#### Scenario: Uninstall Active Flutter Version Falls Back or Unlinks

- **WHEN** uninstalling the active Flutter version with another version on disk (`autoSwitch: true`) versus uninstalling the sole version
- **THEN** with another version present `current` switches to the newest remaining version before deletion, while removing the sole version unlinks `current`, clears `lastActiveId`, and removes `engines/flutter/current\bin` from User `PATH`
