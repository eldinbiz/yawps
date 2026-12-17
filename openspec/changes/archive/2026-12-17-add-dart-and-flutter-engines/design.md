# Design

## Context

See `proposal.md` for motivation and capability boundaries, and `specs/` for normative behavior contracts. YAWPS v0.2.0 already provides a generic `runtime.Engine` lifecycle (`pkg/runtime/engine.go`), ordered `Registry` aggregation (`pkg/runtime/registry.go`), `platform.Paths` / `platform.EnvManager` / `platform.JunctionOps` / `platform.ExtractZip`, generic `App.Engine*` Wails RPCs (`app.go`), and capability-gated UI views (`src/gui/renderer/`). Node.js (`pkg/engines/nodejs`) established the lifecycle-only engine pattern (`["installed", "download", "env"]`) and `ReleaseInfo.Meta` / `VersionInfo.Meta` propagation without requiring new Wails RPC methods.

Locked boundaries from discovery:

- Two separate lifecycle-only engines (`dart` and `flutter`), both advertising `["installed", "download", "env"]`; `pub` global packages and `flutter doctor` wrappers are deferred to a future change.
- Both use `HKCU\Environment\Path` (`engines/<id>/current\bin`) without writing `FLUTTER_ROOT` or `PUB_CACHE` to the Windows Registry.
- Dart inspects both `dart.exe` and `dart.bat` on effective `PATH` so Flutter's `bin\dart.bat` is flagged when shadowing standalone `dart.exe`.
- Dart browses `stable` (default) and `beta` via GCS prefix listing and supports explicit `dev` resolution via CLI query; Flutter reads `releases_windows.json` (`stable` default + `beta`, `x64` only). Both scope `CheckUpdates` / `Update` to same-`major.minor` patches within the installed channel.

## Goals / Non-Goals

**Goals:**

- Implement `pkg/engines/dart` and `pkg/engines/flutter` conforming to `runtime.Engine` with zero new Go module dependencies.
- Reuse generic `Engine*` RPCs, `Meta` maps, `bridge.js`, and existing `wailsjs/` generated models without breaking contract changes.
- Handle Dart's lack of a monolithic release JSON (GCS prefix pagination + SemVer sort + on-demand `.sha256sum`) and Flutter's Windows specifics (~1 GB archives, `releases_windows.json`, `flutter.bat` via `cmd.exe /c`, external `FLUTTER_ROOT` warning, non-blocking `git` check).
- Provide CLI groups (`yawps dart`, `yawps flutter`), capability-gated GUI views/filters, comprehensive unit/renderer tests, and updated CI/docs.

**Non-Goals:**

- No `pub` global package manager or `flutter doctor` / `flutter config` UI tabs.
- No writing `FLUTTER_ROOT`, `DART_SDK`, or `PUB_CACHE` to `HKCU\Environment`.
- No full `dev`-channel GCS crawl during `FetchRemote`, and no unofficial Windows `arm64` Flutter repurposing.
- No Electron code (retired in `0.2.0`) and no new `app.go` RPC methods.

## Decisions

### 1. Package Boundaries, Registration and Zero-Breakage Wiring

- **New packages**:
  - `pkg/engines/dart`: `engine.go`, `releases.go`, `installer.go`, `switcher.go`, `updater.go`, `uninstaller.go`, plus `*_test.go`.
  - `pkg/engines/flutter`: `engine.go`, `releases.go`, `installer.go`, `switcher.go`, `updater.go`, `uninstaller.go`, plus `*_test.go`.
- **Workspace & Config**:
  - `workspace.go`: `buildWorkspace` instantiates `dart.NewEngine(paths, env, junctions)` and `flutter.NewEngine(paths, env, junctions)` and registers them in order `php`, `go`, `node`, `dart`, `flutter`.
  - `pkg/platform/config.go`: `DefaultConfig()` and `normalize()` add `dart: {Enabled: true}` and `flutter: {Enabled: true}` while preserving existing entries.
  - `pkg/cli/cli.go`: `Runner.resolveEngine` already falls back to `r.Reg.GetEngine(id)`; keep `NewRunner` and `Run` signatures compatible while routing `"dart"` and `"flutter"` in `Runner.Run`.

*Alternative considered*: Combining Dart and Flutter into one engine with a toggle. Rejected because standalone Dart (`dart.exe`, `arm64`/`x64`/`ia32`, GCS archive, independent lifecycle) and Flutter (`flutter.bat`, `x64`-only, `releases_windows.json`, ~1 GB archives) have distinct release catalogs, update cadences, and installation lifecycles.

### 2. IPC Bridge, Wails Bindings and Canonical DTO Contracts

- **IPC & Binding Surface**:
  - `app.go`: **Unchanged** — existing generic RPCs (`EngineGetState`, `EngineFetchReleases`, `EngineInstall`, `EngineSwitch`, `EngineCheckUpdates`, `EngineUpdate`, `EngineUninstall`, `EngineSetEnabled`, `EngineFixPath`, `EngineRemovePath`) and events (`install-progress`, `update-progress`) already carry `engineId`, `Meta`, `PathStatus.EnvVars`, and `UpdateResult`.
  - `src/gui/renderer/bridge.js`: **Unchanged** — already exposes all generic `engine*` methods and progress listeners.
  - `src/gui/preload.js` & `src/gui/main.js`: **Absent** (Electron retired in `0.2.0`).
  - `src/gui/renderer/wailsjs/` (`App.js`, `App.d.ts`, `models.ts`): **Unchanged** (no new Go methods or struct fields added to `App` or `pkg/runtime/types.go`).
- **Canonical DTO Field Contracts for `dart` and `flutter`**:
  - `ReleaseInfo` (Dart):
    - `id`: `"dart-<version>-<arch>"` (e.g., `"dart-3.11.2-x64"`)
    - `branch`: `"<major>.<minor>"` (e.g., `"3.11"`)
    - `version`: normalized SemVer string (e.g., `"3.11.2"`, `"3.12.0-113.1.beta"`)
    - `type`: `"stable"` | `"beta"` | `"dev"`
    - `arch`: `"x64"` | `"arm64"` | `"ia32"`
    - `zipName`: `"dartsdk-windows-<arch>-release.zip"`
    - `url`: `"https://storage.googleapis.com/dart-archive/channels/<channel>/release/<version>/sdk/<zipName>"`
    - `sha256`: `""` in catalog (resolved from `<url>.sha256sum` during `Install`)
    - `meta`: `{"channel": "stable|beta|dev"}`
  - `ReleaseInfo` (Flutter):
    - `id`: `"flutter-<version>-<channel>"` (e.g., `"flutter-3.50.0-stable"`)
    - `branch`: `"<major>.<minor>"` (e.g., `"3.50"`)
    - `version`: string (e.g., `"3.50.0"`, `"3.51.0-0.1.pre"`)
    - `type`: `"stable"` | `"beta"`
    - `arch`: `"x64"`
    - `zipName`: basename of `archive` (e.g., `"flutter_windows_3.50.0-stable.zip"`)
    - `url`: `base_url + "/" + archive`
    - `sha256`: inline hex string from `releases_windows.json`
    - `meta`: `{"channel": "...", "dart_sdk_version": "...", "dart_sdk_arch": "...", "release_date": "...", "hash": "..."}`
  - `VersionInfo`:
    - Dart: `engineId: "dart"`, `executablePath: "<dir>\\bin\\dart.exe"`, `meta` loaded from `.yawps-dart.json` (`channel`, `arch`)
    - Flutter: `engineId: "flutter"`, `executablePath: "<dir>\\bin\\flutter.bat"`, `meta` loaded from `.yawps-flutter.json` (`channel`, `dart_sdk_version`, `dart_sdk_arch`, `release_date`, `hash`)
  - `PathStatus`:
    - Dart: `currentLink` `engines/dart/current`, `pathEntry` `engines/dart/current\bin`, `activeLocations` (non-nil `[]`) from `ScanExecutableLocations("dart.exe", "dart.bat")`, `isPrimary` (`IsPathManagedByDir(locations[0], pathEntry)`), `envVars` containing read-only `PUB_CACHE`
    - Flutter: `currentLink` `engines/flutter/current`, `pathEntry` `engines/flutter/current\bin`, `activeLocations` (non-nil `[]`) from `ScanExecutableLocations("flutter.bat")`, `isPrimary`, `envVars` containing read-only `FLUTTER_ROOT` (flagged when externally set), `PUB_CACHE`, and `GIT_PATH` (non-blocking availability indicator)
  - `UpdateItem` / `UpdateResult` / `InstallResult` / `UninstallResult` / `CleanupResult`: unchanged canonical structs in `pkg/runtime/types.go`; `install-progress` and `update-progress` emit `{ engineId: "dart"|"flutter", stage, percent, message, receivedBytes, totalBytes }`.

### 3. Dart Storage Layout, Catalog Strategy and Checksum Verification

```text
<baseDir>/engines/dart/
  versions/dart-<version>-<arch>/
    bin/dart.exe
    .yawps-dart.json
  downloads/dartsdk-windows-<arch>-release.zip
  current -> versions/dart-<version>-<arch>   (NTFS junction)
```

- **Catalog (`FetchRemote`)**:
  - Query `https://storage.googleapis.com/storage/v1/b/dart-archive/o?prefix=channels/stable/release/&delimiter=/&maxResults=1000` and the equivalent `channels/beta/release/` endpoint with a `15s` timeout (following `nextPageToken` if returned).
  - Strip prefix/trailing `/` to extract version strings, skip `latest`, parse with a Dart SemVer parser (handling `major.minor.patch` and `-<pre>` segments like `3.12.0-113.1.beta`), and sort descending.
  - Because GCS prefix listings do not advertise per-version `arm64`/`ia32` availability without N+1 HTTP calls, emit catalog entries across supported architectures (`x64`, `arm64` for `>= 3.3.0`, `ia32` for `< 3.8.0` or selectable with `.sha256sum` verification at install time) — keeping `FetchRemote` fast (2 HTTP GETs total).
  - For explicit `dev` installs via CLI (`yawps dart install dev` or `yawps dart install 3.15.0-210.0.dev`), `FindRelease` queries `channels/dev/release/latest/VERSION` (JSON `{"version": "..."}`) or constructs the exact `dev` release URL and validates `.sha256sum` before downloading.
- **Checksums & Extraction**:
  - Before extraction, download `<url>.sha256sum` (`<hex> *<filename>` or `<hex>  <filename>`), extract the 64-hex digest, and call `platform.VerifySHA256(zipPath, digest)`.
  - Extract with `platform.ExtractZip(..., ExtractZipOptions{StripPrefix: "dart-sdk/"})`, verify `bin/dart.exe`, and write `.yawps-dart.json`.

*Alternative considered*: Crawling `channels/dev/release/` or probing every historical version folder during `FetchRemote`. Rejected because `dev` contains thousands of snapshots and per-version probing would issue hundreds of HTTP requests on startup.

### 4. Flutter Storage Layout, Large Archive Handling and `.bat` Execution

```text
<baseDir>/engines/flutter/
  versions/flutter-<version>-<channel>/
    bin/flutter.bat
    bin/dart.bat
    bin/cache/dart-sdk/bin/dart.exe
    .yawps-flutter.json
  downloads/flutter_windows_<version>-<channel>.zip
  current -> versions/flutter-<version>-<channel>   (NTFS junction)
```

- **Catalog & Checksums**:
  - Fetch `https://storage.googleapis.com/flutter_infra_release/releases/releases_windows.json` (`30s` HTTP client timeout).
  - Filter `channel == "stable"` or `"beta"`; normalize `version` (stripping any `-stable`/`-beta` suffix if present on `archive` while preserving tag semantics), `arch: "x64"`, `url: strings.TrimRight(base_url, "/") + "/" + archive`, and inline `sha256`.
  - Sort descending by version precedence (`stable` vs `pre` prerelease tags).
- **Large Archive Timeout & Verification**:
  - Use a `60 * time.Minute` `downloadClient` timeout because Flutter Windows ZIPs exceed 1 GB.
  - Verify `release.SHA256` via `platform.VerifySHA256` before extraction; extract with `StripPrefix: "flutter/"`; verify `bin/flutter.bat` exists; write `.yawps-flutter.json`.
- **Windows `.bat` Execution in CLI**:
  - `handleEngineCurrent` (`pkg/cli/cli.go`) currently runs `exec.Command(cur.ExecutablePath, cfg.versionArgs...)`. On Windows, if `strings.HasSuffix(strings.ToLower(cur.ExecutablePath), ".bat")` or `.cmd`, invoke `exec.Command("cmd.exe", append([]string{"/c", cur.ExecutablePath}, cfg.versionArgs...)...)` so `yawps flutter current` executes `flutter.bat --version` cleanly instead of hitting `ERROR_BAD_EXE_FORMAT`.

### 5. Cross-Engine `dart` Precedence, Environment Inspection & Update Semantics

- **PATH Precedence & Shadowing**:
  - Both engines use `PathEntry() = filepath.Join(CurrentLink(), "bin")` (`engines/dart/current\bin` and `engines/flutter/current\bin`).
  - Dart's `GetPathStatus` calls `e.env.ScanExecutableLocations("dart.exe", "dart.bat")`. If Flutter is ahead in `HKCU\Environment\Path`, `locations[0]` is `engines\flutter\current\bin\dart.bat`, making `IsPrimary = false` for `dart` and automatically flagging a `WorkspaceHealth.pathWarnings` count and UI `External Dart` / shadowing indicator.
- **Read-Only Environment Variables**:
  - Neither engine writes `HKCU\Environment\FLUTTER_ROOT` or `PUB_CACHE`.
  - Flutter `GetPathStatus` reads `FLUTTER_ROOT` (User/System/Session): if set externally, includes `EnvVarEntry{Name: "FLUTTER_ROOT", Value: val, IsConfigured: true}` (rendered with an external-override warning badge in the UI); reads `PUB_CACHE` (falling back to `%LOCALAPPDATA%\Pub\Cache`); and probes `git.exe` via effective `PATH` (`GIT_PATH` entry) so missing `git` is surfaced non-blockingly.
  - Dart `GetPathStatus` reads `PUB_CACHE` (falling back to `%LOCALAPPDATA%\Pub\Cache`).
- **Updates (`CheckUpdates` / `Update`)**:
  - Both engines group installed versions by `(branch, type/channel, arch)` — where `branch` is `<major>.<minor>` — and compare against remote releases in the same `(branch, channel, arch)`, preventing accidental jumps across minor feature releases (`3.11 -> 3.12` or `3.50 -> 3.53`) or channels (`stable` vs `beta`).

### 6. Shared Frontend (`src/gui/renderer/`) Design

- Add `dart` and `flutter` entries to `ENGINE_METADATA`, `activeSubTabByEngine`, and `engineFilters` (`dart: { channel: 'stable', arch: 'x64', search: '', limit: 30 }`, `flutter: { channel: 'stable', arch: 'x64', search: '', limit: 30 }`) in `src/gui/renderer/app.js`.
- Add `#dart-download-filters` and `#flutter-download-filters` panels inside `src/gui/renderer/index.html` matching `#node-download-filters` Brutalist styling (`Channel`, `Arch` for Dart, search input, limit `<select>`), toggled cleanly by `syncEngineChrome`.
- Add `renderFlutterMetaBadges(meta, type)` (channel badge, `Dart <dart_sdk_version>` badge, `release_date` badge) with every dynamic field passed through `escapeHtml()`.
- Extend `renderEnvironmentTab()` env-var tag styling for `PUB_CACHE`, `FLUTTER_ROOT` (warning badge when set externally), and `GIT_PATH` (`Detected` vs `Missing (Required by Flutter)`), and add `dart` and `flutter` branches to `renderCliCheatSheet()`.

## Risks / Trade-offs

- **Dart GCS listing omits per-version arch metadata** -> Emit selectable `x64` / `arm64` / `ia32` entries using version-era heuristics (`arm64` from 3.3+, `ia32` legacy) and validate exact `.sha256sum` + archive availability during `Install`, failing before extraction if absent.
- **Flutter ZIP downloads (~1 GB) can hit default HTTP timeouts or fail mid-extract on low disk** -> Use a `60m` download timeout, atomic `.part` download staging, pre-extraction `sha256` verification, and cleanup of incomplete `targetDir` on extraction errors.
- **In-place `flutter upgrade` mutates a YAWPS version folder** -> Surface a clear note in Flutter's UI/CLI docs/Environment tab advising users to upgrade via `yawps flutter update` / `Download` rather than mutating a versioned directory via `flutter upgrade`.
- **Both `dart` and `flutter` enabled cause `dart.bat` vs `dart.exe` PATH ambiguity** -> Scanning `"dart.exe", "dart.bat"` in Dart's `GetPathStatus` makes shadowing immediately visible in `yawps status`, `yawps dart env check`, and the GUI Environment tab without blocking either engine.
- **Missing `git` on Windows breaks `flutter.bat` commands** -> Surface non-blocking `GIT_PATH` diagnostics in Flutter status/UI rather than silently failing or bundling Git inside YAWPS.

## Migration Plan

- Purely additive change: existing `<baseDir>/config.json` files without `engines.dart` or `engines.flutter` are normalized on startup/load to `{ enabled: true }` with zero filesystem moves or registry mutations until the user installs or switches Dart or Flutter.
- Rollback requires only disabling/uninstalling Dart or Flutter (or running `yawps cleanup`) and reverting the change; external `PUB_CACHE` and pre-existing `FLUTTER_ROOT` entries are never altered.
