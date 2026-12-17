# Spec Delta

## ADDED Requirements

### Requirement: Dart and Flutter Storage Layout, Sidecars and Config Defaults

The platform storage layer SHALL scaffold `engines/dart/{versions,downloads}` and `engines/flutter/{versions,downloads}` lazily, read/write `.yawps-dart.json` and `.yawps-flutter.json` sidecars, initialize `dart` and `flutter` (`enabled: true`) in `DefaultConfig`/`normalize`, and reuse existing `Engine*` Wails RPCs and `Meta` DTOs without adding new RPC signatures.

#### Scenario: Directory Scaffolding and Prefix-Stripped Extraction

- **WHEN** `EnsureEngineDirs("dart")` or `EnsureEngineDirs("flutter")` runs and archives extract with `StripPrefix: "dart-sdk/"` or `"flutter/"`
- **THEN** `engines/<id>/{versions,downloads}` are created lazily without creating `current` until switched, `bin/dart.exe` or `bin/flutter.bat` lands directly under the version folder, and zip-slip traversal entries are rejected

#### Scenario: Config Normalization Preserves Existing Settings and Adds Dart and Flutter

- **WHEN** an older `config.json` (with `php`, `go`, `node`) or a fresh config is loaded
- **THEN** `DefaultConfig`/`normalize` initializes `engines.dart` and `engines.flutter` with `enabled: true` while preserving existing engine/tool state and `Meta` payloads round-trip through existing generic `Engine*` bindings

### Requirement: Windows Batch Launcher Execution for Engine Subcommands

The platform/CLI execution layer SHALL invoke Windows `.bat` / `.cmd` engine launchers (such as `flutter.bat`) via `cmd.exe /c` on Windows, applying `ConfigureHiddenCmd` for background probes and preserving inherited terminal streams for interactive `current` version checks.

#### Scenario: Flutter Batch Launcher Executes Cleanly in CLI Current

- **WHEN** `yawps flutter current` invokes `<baseDir>\engines\flutter\current\bin\flutter.bat --version` on Windows
- **THEN** the runner wraps `.bat`/`.cmd` executables with `cmd.exe /c` (avoiding `ERROR_BAD_EXE_FORMAT` from `CreateProcess`) and streams output to `Stdout`/`Stderr` cleanly
