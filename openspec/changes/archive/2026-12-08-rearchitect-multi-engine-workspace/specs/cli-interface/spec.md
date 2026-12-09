# Spec Delta

## ADDED Requirements

### Requirement: Native Go CLI Entrypoint and Workspace Status

The CLI SHALL run exclusively via the compiled Go binary `yawps.exe`, expose `yawps status` for aggregate engine/tool inspection, and reject removed bare PHP commands with explicit `yawps php <command>` guidance and non-zero exit status `1`.

#### Scenario: Aggregate Workspace Status Command

- **WHEN** a user runs `yawps status` on Windows 10+
- **THEN** the CLI prints Windows OS compatibility, legacy migration status if blocked, each registered engine (`PHP`: enabled state, active version, installed count, PATH status), and each registered tool (`Composer`: installed status, version, parent dependency state), exiting `0`

#### Scenario: Legacy Bare PHP Command Rejected With Migration Hint

- **WHEN** a user runs a removed bare PHP command such as `yawps install 8.3`, `yawps list`, `yawps use 8.3`, or `yawps ext list`
- **THEN** the CLI prints an error stating bare PHP commands were removed and instructing the user to run `yawps php <command>` (e.g. `yawps php install 8.3`) and exits with code `1`

## REMOVED Requirements

### Requirement: Dual CLI Entrypoints and Shell Wrappers

**Reason**: Retiring the secondary Node/Electron runtime and `win-php` compatibility wrappers eliminates dual-runtime maintenance drift and batch/PowerShell exit-code masking.
**Migration**: Invoke the native portable executable `yawps.exe` directly in Command Prompt, PowerShell, or Git Bash (`yawps status`, `yawps php ...`, `yawps composer ...`).

## MODIFIED Requirements

### Requirement: Help and Version Commands

The Go CLI SHALL print multi-engine usage documentation (`YAWPS - YAWPS Ain't a Windows PHP-only Switcher`) and report `0.2.0` version information.

#### Scenario: Version Smoke Check

- **WHEN** `yawps.exe --version` (`version`, `-v`, `-V`) or `yawps.exe --help` (`help`, `-h`) runs on Windows 10+
- **THEN** `--version` prints `YAWPS v0.2.0 (YAWPS Ain't a Windows PHP-only Switcher)` and `--help` documents `status`, `php ...`, `composer ...`, `cleanup`, and `gui`, both exiting `0`

### Requirement: PHP Listing, Remote Catalog, Installation, Switching and Current Commands

The CLI SHALL provide engine-scoped `yawps php list` (`ls`), `yawps php list-remote` (`available`), `yawps php install <version>`, `yawps php use <version>`, `yawps php current`, and `yawps php enable` / `disable` commands.

#### Scenario: Install and Inspect Active PHP Version

- **WHEN** a user runs `yawps php install 8.3` followed by `yawps php current`
- **THEN** PHP `8.3` is installed under `engines/php/versions/`, enabled and switched to active (`engines/php/current`), User `PATH` is ensured, and `yawps php current` prints the junction path and executes `php.exe -v`

#### Scenario: Missing Required Argument Prints Usage

- **WHEN** a user runs `yawps php install` or `yawps php use` without `<version>`
- **THEN** Go prints a usage message to `stderr` and exits with code `1`

#### Scenario: Runtime Parity — Remote Flags, Caps, Auto-Switch and php -v Invocation

- **WHEN** running `yawps php list-remote`, `yawps php install`, or `yawps php current` in the Go single runtime
- **THEN** `list-remote` accepts `--ts`, `--x86`, and optional `--limit N`, prints accurate arch headers (`TS x86` rather than hardcoded `x64`), and displays `[installed]` indicators
- **AND** `install` accepts `--ts`, `--x86`, and `--no-use` regardless of flag order around `<version>`, ensures User `PATH`, and switches `engines/php/current` unless `--no-use` when another version is already active, while `current` invokes `php.exe -v` directly

### Requirement: Patch Update, Extension, Environment PATH and Cache Clean Commands

The CLI SHALL provide `yawps php update [version]`, `yawps php enable|disable`, `yawps php ext [list|enable|disable]`, `yawps php env [check|fix|remove]`, and `yawps php cache clean [version]` commands.

#### Scenario: Enable and List Extensions via CLI

- **WHEN** a user runs `yawps php ext enable curl` and then `yawps php ext list`
- **THEN** `extension=curl` is enabled in active `php.ini` and `curl` is displayed as enabled in the list

#### Scenario: Check Updates via CLI

- **WHEN** a user runs `yawps php update` without a version argument
- **THEN** Go queries `CheckUpdates` and displays available branch patch updates or an up-to-date confirmation

#### Scenario: Runtime Parity — update [version], env remove and cache clean [version]

- **WHEN** running `yawps php update <version>`, `yawps php enable|disable`, `yawps php env`, or `yawps php cache clean [version]`
- **THEN** `php update <version>` performs the side-by-side upgrade, migrates extensions/directives, and switches if active (exiting `1` on failure)
- **AND** `php disable` / `php enable` toggles PHP User `PATH` and `engines/php/current` without deleting versions, `php env remove` unlinks `current` and strips User `PATH`, and `php cache clean [version]` deletes matching `.zip` archives only

### Requirement: Destructive Uninstallation and Full Cleanup Commands

The CLI SHALL provide `yawps php uninstall <version>` (`remove`, `rm`) and multi-engine `yawps cleanup` commands with safe non-destructive defaults and explicit purge confirmation flags.

#### Scenario: Go vs Node Cleanup Flag Behavior

- **WHEN** `yawps cleanup` runs without flags vs with `--purge --yes`
- **THEN** default `yawps cleanup` decouples every registered engine and tool from `HKCU\Environment` and unlinks active junctions while preserving `engines/` and `tools/` (`purgeAll: false`)
- **AND** `--purge`/`--all` deletes `<baseDir>` recursively after confirmation (or without prompting when `-y`/`--yes`/`--force` or non-TTY)

#### Scenario: Runtime Parity — Uninstall Prompts, Aliases and --no-switch

- **WHEN** running `yawps php uninstall <version>`
- **THEN** Go accepts `uninstall`, `remove`, and `rm` along with `--clean-cache`, `--no-switch`, and `-y`/`--yes`/`--force`, prompting in interactive TTYs unless bypassed and exiting `1` on errors

### Requirement: Composer CLI Subcommands

The CLI SHALL provide `yawps composer` subcommands (`status`, `install`, `update`, `packages`, `require`, `remove`, `uninstall`) delegating to the Composer tool with full flag support and accurate non-zero exit codes.

#### Scenario: Require Global Composer Package via CLI

- **WHEN** a user runs `yawps composer require laravel/installer -v ^5.0`
- **THEN** the CLI runs `composer global require laravel/installer:^5.0 --no-interaction`, streams output lines to stdout, and prints completion status (or exits `1` on failure)

#### Scenario: Unknown CLI Command Feedback

- **WHEN** a user runs an unrecognized command `yawps bogus` or `yawps php bogus`
- **THEN** Go prints the unknown-command error with `--help` hint to `stderr` and exits with code `1`

#### Scenario: Runtime Parity — Composer Subcommand Aliases, Flags and Exit Codes

- **WHEN** invoking `yawps composer` subcommands in the single Go runtime
- **THEN** Go supports `status`/`info`, `packages`/`list`/`pkgs` (showing constraints and binaries), `require`/`add <pkg> [-v|--pkg-version <ver>]`, `remove`, and `uninstall`/`clean-uninstall` (`--purge-packages`/`--all`), and exits `1` whenever `err != nil` or `res.Success == false`
