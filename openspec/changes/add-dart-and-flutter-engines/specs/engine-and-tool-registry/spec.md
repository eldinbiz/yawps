# Spec Delta

## ADDED Requirements

### Requirement: Dart and Flutter Engine Registration and Lifecycle Capabilities

The workstation registry SHALL register `dart` (`displayName: "Dart"`, `CurrentLink()` `engines/dart/current`, `PathEntry()` `engines/dart/current/bin`) and `flutter` (`displayName: "Flutter"`, `CurrentLink()` `engines/flutter/current`, `PathEntry()` `engines/flutter/current/bin`), both with `category: "language"` and capabilities `["installed", "download", "env"]`.

#### Scenario: Workspace Enumerates Dart and Flutter After Existing Engines

- **WHEN** `GetWorkspaceState()` or `yawps status` queries the registry
- **THEN** `engines` returns `php`, `go`, `node`, `dart`, and `flutter` in stable order with accurate enabled state, active version, installed count, `PathStatus`, and `["installed", "download", "env"]` capabilities

#### Scenario: Dart and Flutter Follow Registry Enable and Disable Semantics

- **WHEN** `EngineSetEnabled("dart", false)` or `EngineSetEnabled("flutter", false)` runs versus re-enabling
- **THEN** disabling removes `<baseDir>\engines\<id>\current\bin` from User `PATH`, unlinks `engines/<id>/current`, broadcasts `WM_SETTINGCHANGE`, and preserves version directories, while re-enabling restores `lastActiveId` or the newest installed version

### Requirement: Workspace Health, Cross-Engine Dart Shadowing and Full Cleanup

The registry SHALL include `dart` and `flutter` in `WorkspaceHealth` counters (including `dart.exe`/`dart.bat` shadowing warnings) and `FullCleanup`, decoupling both `current\bin` PATH entries and `current` junctions without touching `PUB_CACHE` or external `FLUTTER_ROOT`.

#### Scenario: Cross-Engine Dart Shadowing Contributes to Workspace Health Warnings

- **WHEN** `dart` is enabled with installed versions and `engines\flutter\current\bin\dart.bat` (or an external `dart` executable) precedes `engines\dart\current\bin\dart.exe` on effective `PATH`
- **THEN** `dart`'s `PathStatus.isPrimary` is `false` and `WorkspaceHealth.pathWarnings` counts the shadowing warning

#### Scenario: FullCleanup Decouples Dart and Flutter Without Touching External Caches

- **WHEN** `Registry.FullCleanup(false)` or `Registry.FullCleanup(true)` runs
- **THEN** both `engines/dart/current\bin` and `engines/flutter/current\bin` are removed from User `PATH`, both `current` junctions are unlinked, external `PUB_CACHE` and pre-existing `FLUTTER_ROOT` variables remain untouched, and `purgeAll: true` deletes `<baseDir>` recursively
