# Proposal

## Why

YAWPS already manages PHP, Go, and Node.js runtimes on Windows 10/11 without administrator privileges, but Dart and Flutter developers still lack a portable side-by-side SDK switcher inside the same workspace. Adding both `dart` and `flutter` together ensures their overlapping `dart` command (`dart.exe` vs Flutter's bundled `dart.bat`), `PUB_CACHE` / `FLUTTER_ROOT` read-only reporting, and shared `PATH` precedence rules are designed cohesively from the start.

## What Changes

- Add a lifecycle-only **Dart** engine (`id: "dart"`, `displayName: "Dart"`, capabilities `["installed", "download", "env"]`) under `pkg/engines/dart/`:
  - Fetch `stable` (default) and `beta` releases from the official Dart Google Cloud Storage bucket prefix API (`storage.googleapis.com/storage/v1/b/dart-archive/o`) plus `latest/VERSION`, sorted descending by Dart SemVer rather than lexicographic GCS order; allow explicit `dev` channel/build installs via CLI query resolution without crawling thousands of `dev` snapshots during normal catalog listing.
  - Support Windows `x64`, `arm64`, and legacy `ia32` (`x86` alias) archives (`dartsdk-windows-<arch>-release.zip`), verified against per-archive `.sha256sum` files at install time, extracted with `StripPrefix: "dart-sdk/"`, and tracked with a `.yawps-dart.json` sidecar.
  - Wire `engines/dart/current\bin` into `HKCU\Environment\Path` via NTFS directory junction (`engines/dart/current`), keep `PUB_CACHE` read-only, detect `dart.exe` + `dart.bat` precedence (surfacing shadowing from Flutter's `bin\dart.bat`), support same-`major.minor` patch updates within the installed channel, cache cleaning, and uninstallation.
- Add a lifecycle-only **Flutter** engine (`id: "flutter"`, `displayName: "Flutter"`, capabilities `["installed", "download", "env"]`) under `pkg/engines/flutter/`:
  - Fetch `https://storage.googleapis.com/flutter_infra_release/releases/releases_windows.json` (`stable` default + `beta`, official `x64` Windows bundles), using inline `sha256` checksums and retaining `channel`, `dart_sdk_version`, `dart_sdk_arch`, `release_date`, and `hash` metadata.
  - Download large (~900 MB–1.3 GB) ZIP archives atomically with an extended download timeout (`60m`), verify SHA-256, extract with `StripPrefix: "flutter/"`, and record `.yawps-flutter.json` sidecars.
  - Wire `engines/flutter/current\bin` into `HKCU\Environment\Path` via NTFS directory junction (`engines/flutter/current`) without writing `FLUTTER_ROOT` to the Windows Registry; inspect `FLUTTER_ROOT` (warning on external overrides) and `PUB_CACHE` read-only; check `git` availability on `PATH` as a non-blocking prerequisite note; support same-`major.minor` hotfix updates within the installed channel, cache cleaning, and uninstallation.
- Register `dart` and `flutter` in `workspace.go`, `pkg/platform/config.go` (`DefaultConfig`/`normalize`), and `pkg/cli/`:
  - Add `yawps dart` and `yawps flutter` CLI command groups, update `yawps status` and `yawps --help`, and update `handleEngineCurrent` (`pkg/cli/cli.go`) so `.bat` engine executables (`flutter.bat`) run via hidden/passthrough `cmd.exe /c`.
- Extend the shared frontend (`src/gui/renderer/`) with `dart` and `flutter` metadata, capability-gated UI pages, engine-specific Download filter bars (`stable`/`beta`, `x64`/`arm64`/`ia32` for Dart; `stable`/`beta`/`all`, `x64` for Flutter, search & limit), bundled Dart version badges on Flutter cards, read-only `PUB_CACHE`/`FLUTTER_ROOT` rows + warning tags, and engine CLI cheat sheets.
- Extend Go unit tests, renderer unit tests (`test/renderer.test.js`), non-destructive CI smoke checks (`.github/workflows/build-windows.yml`), and documentation (`README.md`, `TODO.md`).
- **Explicitly deferred / non-goals**: `pub` global package manager tool, `flutter doctor` / `flutter config` wrappers or GUI sub-tabs, writing `FLUTTER_ROOT` into `HKCU\Environment`, and unofficial Windows `arm64` Flutter repurposing. No breaking changes to PHP, Go, Node, Composer, pkgman, or existing RPCs.

## Capabilities

### New Capabilities

- `dart-engine-lifecycle`: Owns standalone Windows Dart SDK discovery (GCS prefix catalog for `stable`+`beta`, explicit `dev` resolution, SemVer sorting), `.sha256sum` verified `.zip` installation with `dart-sdk/` prefix stripping, NTFS junction switching (`engines/dart/current\bin`), `dart.exe`/`dart.bat` shadowing detection, read-only `PUB_CACHE` inspection, same-`major.minor` updates, cache cleaning, and uninstallation under `pkg/engines/dart`.
- `flutter-engine-lifecycle`: Owns Windows Flutter SDK catalog normalization from `releases_windows.json`, inline SHA-256 verified large `.zip` installation with `flutter/` prefix stripping, NTFS junction switching (`engines/flutter/current\bin`), PATH-only environment wiring with read-only `FLUTTER_ROOT`/`PUB_CACHE` and `git` availability checks, same-`major.minor` hotfix updates, cache cleaning, and uninstallation under `pkg/engines/flutter`.

*(Justified alongside existing `golang-engine-lifecycle` and `nodejs-engine-lifecycle` capabilities in `openspec/specs/` so each engine owns its upstream release format, verification mechanism, and update/environment semantics cleanly.)*

### Modified Capabilities

- `engine-and-tool-registry`: Register `dart` and `flutter` engines in stable order after `php`, `go`, and `node`, include both in `WorkspaceHealth` (`totalEngines`, `enabledEngines`, `activeEngines`, `pathWarnings`) and `FullCleanup`, and enforce cross-engine `dart.exe`/`dart.bat` shadowing rules in health warnings.
- `platform-runtime-and-storage`: Add `engines/dart/{versions,downloads,current}` and `engines/flutter/{versions,downloads,current}` directory layout + `.yawps-dart.json` / `.yawps-flutter.json` sidecars, default/normalize `dart` and `flutter` in `platform.Config`, and support `.bat` command execution in shared CLI/subprocess paths without changing existing `window.api` RPC signatures.
- `cli-interface`: Add `yawps dart` and `yawps flutter` subcommand groups (including `--channel`, `--arch`, `--limit`, `--no-use`, `--clean-cache`, `--no-switch`, `-y`), update `handleEngineCurrent` to invoke `.bat` launchers via `cmd.exe /c`, and update `yawps status` and `yawps --help`.
- `desktop-gui-workspace`: Add `dart` and `flutter` entries to the dynamic sidebar, Download filter panels, Flutter bundled-Dart metadata badges, read-only `FLUTTER_ROOT`/`PUB_CACHE` environment cards, `dart.bat` external/shadowing awareness, and CLI cheat sheets using existing generic `Engine*` IPCs.
- `portable-build-and-packaging`: Extend Go and renderer unit tests, `GOOS=windows GOARCH=amd64 go vet ./...`, non-destructive CI smoke checks (`yawps dart list`, `yawps flutter list`), and `README.md`/`TODO.md` documentation without adding Go dependencies or build toolchains.

## Impact

- **Go/Wails**: Affected — `workspace.go`, `pkg/platform/config.go`, new `pkg/engines/dart/` and `pkg/engines/flutter/` packages, `pkg/cli/` (`dart.go`, `flutter.go`, `cli.go`, `cli_test.go`), and `app_test.go`. `main.go` and `app.go` require no new RPC methods because Dart and Flutter reuse generic `Engine*` RPCs and `ReleaseInfo.Meta` / `VersionInfo.Meta` (`wailsjs/` signatures remain unchanged).
- **Node/Electron**: Retired in `0.2.0`; unaffected (`bin/` and `src/core/` do not exist).
- **Shared UI**: Affected — `src/gui/renderer/app.js`, `src/gui/renderer/index.html`, `src/gui/renderer/styles.css`, and `test/renderer.test.js`.
- **Build/Packaging/CI/Docs**: Affected — `.github/workflows/build-windows.yml`, `README.md`, `TODO.md`. No changes to `go.mod`, `wails.json`, `build.sh`, or `build.cmd`.
- **Windows APIs / Zero-UAC**: NTFS junctions via hidden `cmd.exe /c mklink /J` and `rmdir`; hidden `.bat` execution via `cmd.exe /c` + `ConfigureHiddenCmd` (`HideWindow: true`, no `CREATE_NO_WINDOW`); `HKCU\Environment\Path` edits preserving `REG_EXPAND_SZ` + `user32.dll!SendMessageTimeoutW` (`WM_SETTINGCHANGE`); read-only `HKCU`/`HKLM` lookup for `FLUTTER_ROOT` and `PUB_CACHE`; zero UAC elevation.
- **External Endpoints**: `https://storage.googleapis.com/storage/v1/b/dart-archive/o`, `https://storage.googleapis.com/dart-archive/channels/...`, and `https://storage.googleapis.com/flutter_infra_release/releases/releases_windows.json` (plus `https://storage.googleapis.com/flutter_infra_release/releases/...`).
