# Spec Delta

## MODIFIED Requirements

### Requirement: Native Go CLI Entrypoint and Workspace Status

The CLI SHALL run exclusively via the compiled Go binary `yawps.exe`, expose `yawps status` for aggregate engine/tool inspection across all registered engines (`PHP`, `Go`, `Node`, `Dart`, `Flutter`) and tools (`Composer`, `Node Package Managers`), and reject removed bare PHP commands with explicit `yawps php <command>` guidance and non-zero exit status `1`.

#### Scenario: Aggregate Workspace Status Command

- **WHEN** a user runs `yawps status` on Windows 10+
- **THEN** the CLI prints Windows OS compatibility, legacy migration status if blocked, each registered engine (`php`, `go`, `node`, `dart`, and `flutter`: enabled state, active version, installed count, PATH status), and each registered tool (`Composer` and `pkgman`/`Node Package Managers`: installed status, version, parent dependency state), exiting `0`

#### Scenario: Legacy Bare PHP Command Rejected With Migration Hint

- **WHEN** a user runs a removed bare PHP command such as `yawps install 8.3`, `yawps list`, `yawps use 8.3`, or `yawps ext list`
- **THEN** the CLI prints an error stating bare PHP commands were removed and instructing the user to run `yawps php <command>` (e.g. `yawps php install 8.3`) and exits with code `1`

### Requirement: Help and Version Commands

The Go CLI SHALL print multi-engine usage documentation (`YAWPS - YAWPS Ain't a Windows PHP-only Switcher`) covering workspace, `php`, `go`, `node`, `dart`, `flutter`, `npm`, `pnpm`, `yarn`, `corepack`, `pkgman`, and `composer` commands and report `0.2.0` version information.

#### Scenario: Version Smoke Check

- **WHEN** `yawps.exe --version` (`version`, `-v`, `-V`) or `yawps.exe --help` (`help`, `-h`) runs on Windows 10+
- **THEN** `--version` prints `YAWPS v0.2.0 (YAWPS Ain't a Windows PHP-only Switcher)` and `--help` documents `status`, `php ...`, `go ...`, `node ...`, `dart ...`, `flutter ...`, `npm ...`, `pnpm ...`, `yarn ...`, `corepack ...`, `pkgman status`, `composer ...`, `cleanup`, and `gui`, both exiting `0`

## ADDED Requirements

### Requirement: Dart Engine CLI Subcommands

The CLI SHALL provide engine-scoped `yawps dart` subcommands (`list`/`ls`, `list-remote`/`available`, `install`, `use`, `current`, `update`, `enable`, `disable`, `env`, `cache clean`, `uninstall`/`remove`/`rm`) with `--channel stable|beta|all`, `--arch x64|arm64|ia32|x86`, `--limit N`, `--no-use`, `--clean-cache`, `--no-switch`, and `-y`/`--yes`/`--force`, exiting `1` on errors.

#### Scenario: List Remote and Install Dart Including Explicit Dev Queries

- **WHEN** a user runs `yawps dart list-remote [--channel stable|beta|all] [--arch x64|arm64|ia32] [--limit N]` or `yawps dart install <version|latest|dev> [--arch ...] [--no-use]`
- **THEN** `list-remote` fetches `stable` (default) or `beta` releases from the Dart GCS catalog with `[installed]` markers, while `install` resolves `stable`/`beta` or an explicit `dev` build (`3.15.0-210.0.dev`), verifies `.sha256sum`, extracts under `engines/dart/versions/`, and wires `engines/dart/current\bin` unless `--no-use` with existing installations

#### Scenario: Inspect Dart Environment Shadowing, Switch, Update and Uninstall

- **WHEN** a user runs `yawps dart current`, `yawps dart env [check|fix|remove]`, `yawps dart update [version]`, `yawps dart enable|disable`, `yawps dart cache clean [version]`, or `yawps dart uninstall <version> [-y]`
- **THEN** `current` prints the junction target and invokes `dart.exe --version`, `env check` prints `engines/dart/current\bin`, `dart.exe`/`dart.bat` precedence (including Flutter shadowing), and read-only `PUB_CACHE`, and mutating verbs exit `0` on success or `1` on invalid flags/errors

### Requirement: Flutter Engine CLI Subcommands

The CLI SHALL provide engine-scoped `yawps flutter` subcommands (`list`/`ls`, `list-remote`/`available`, `install`, `use`, `current`, `update`, `enable`, `disable`, `env`, `cache clean`, `uninstall`/`remove`/`rm`) with `--channel stable|beta|all`, `--limit N`, `--no-use`, `--clean-cache`, `--no-switch`, and `-y`/`--yes`/`--force`, exiting `1` on errors.

#### Scenario: List Remote and Install Flutter Releases via CLI

- **WHEN** a user runs `yawps flutter list-remote [--channel stable|beta|all] [--limit N]` or `yawps flutter install <version|latest|beta> [--no-use]`
- **THEN** `list-remote` fetches `releases_windows.json` displaying channel, bundled Dart version, and `[installed]` markers, and `install` verifies the inline SHA-256, extracts under `engines/flutter/versions/`, wires `engines/flutter/current\bin` without setting `FLUTTER_ROOT`, and surfaces a non-blocking Git-missing warning if `git` is absent from `PATH`

#### Scenario: Inspect Active Flutter via Batch Launcher, Env, Update and Uninstall

- **WHEN** a user runs `yawps flutter current`, `yawps flutter env [check|fix|remove]`, `yawps flutter update [version]`, `yawps flutter enable|disable`, `yawps flutter cache clean [version]`, or `yawps flutter uninstall <version> [-y]`
- **THEN** `current` invokes `flutter.bat --version` cleanly via `cmd.exe /c`, `env check` prints `engines/flutter/current\bin`, `flutter.bat` precedence, read-only `FLUTTER_ROOT`/`PUB_CACHE`, and Git availability status, and updates remain scoped to same-`major.minor` hotfixes
