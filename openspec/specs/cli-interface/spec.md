# CLI Interface Specification

## Purpose

Provide full command-line control via `yawps` and `win-php` entrypoints across Windows Command Prompt, PowerShell, and Git Bash for listing, installing, switching, updating, configuring extensions, managing Composer and User `PATH`, cleaning caches, and launching the desktop GUI.

## Requirements

### Requirement: Native Go CLI Entrypoint and Workspace Status

The CLI SHALL run exclusively via the compiled Go binary `yawps.exe`, expose `yawps status` for aggregate engine/tool inspection across all registered engines (`PHP`, `Go`) and tools (`Composer`), and reject removed bare PHP commands with explicit `yawps php <command>` guidance and non-zero exit status `1`.

#### Scenario: Aggregate Workspace Status Command

- **WHEN** a user runs `yawps status` on Windows 10+
- **THEN** the CLI prints Windows OS compatibility, legacy migration status if blocked, each registered engine (`php` and `go`: enabled state, active version, installed count, PATH status), and each registered tool (`Composer`: installed status, version, parent dependency state), exiting `0`

#### Scenario: Legacy Bare PHP Command Rejected With Migration Hint

- **WHEN** a user runs a removed bare PHP command such as `yawps install 8.3`, `yawps list`, `yawps use 8.3`, or `yawps ext list`
- **THEN** the CLI prints an error stating bare PHP commands were removed and instructing the user to run `yawps php <command>` (e.g. `yawps php install 8.3`) and exits with code `1`

### Requirement: Help and Version Commands

The Go CLI SHALL print multi-engine usage documentation (`YAWPS - YAWPS Ain't a Windows PHP-only Switcher`) covering workspace, `php`, `go`, and `composer` commands and report `0.2.0` version information.

#### Scenario: Version Smoke Check

- **WHEN** `yawps.exe --version` (`version`, `-v`, `-V`) or `yawps.exe --help` (`help`, `-h`) runs on Windows 10+
- **THEN** `--version` prints `YAWPS v0.2.0 (YAWPS Ain't a Windows PHP-only Switcher)` and `--help` documents `status`, `php ...`, `go ...`, `composer ...`, `cleanup`, and `gui`, both exiting `0`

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

### Requirement: Go Engine CLI Subcommands

The CLI SHALL provide engine-scoped `yawps go` subcommands (`list`/`ls`, `list-remote`/`available`, `install`, `use`, `current`, `update`, `enable`, `disable`, `env`, `config`, `cache clean`, `uninstall`/`remove`/`rm`) backed by shared multi-engine dispatch, Go settings `config` management, and Go-specific flags and environment output.

#### Scenario: List Remote and Install Go Releases via CLI

- **WHEN** a user runs `yawps go list-remote [--arch amd64|386|arm64] [--x86|--386|--arm64] [--unstable|--all] [--limit N]` or `yawps go install <version> [--arch ...] [--x86|--386|--arm64] [--no-use]`
- **THEN** `list-remote` fetches `go.dev/dl/` releases filtered to `stable` by default (including `unstable` when `--unstable`/`--all` is passed) and marks installed versions with `[installed]`
- **AND** `install` resolves and extracts the Go toolchain under `engines/go/versions/`, switches `engines/go/current` (unless `--no-use` with existing installations), wires `current\bin` into User `PATH` and `GOROOT`, and prints progress or exits `1` on invalid flags or missing `<version>`

#### Scenario: Inspect Active Go Version and Environment Wiring via CLI

- **WHEN** a user runs `yawps go current` or `yawps go env [check|fix|remove]`
- **THEN** `yawps go current` prints the `engines/go/current` junction target and executes `go.exe version` (or guides installation if none is active)
- **AND** `yawps go env check` displays the junction path, `PathEntry` (`engines/go/current/bin`), `User PATH` presence, configured `EnvVars` (`GOROOT`, detected `GOPATH`), and `go.exe` precedence, while `fix` / `remove` wires or unlinks Go `PATH`, junction, and YAWPS-managed `GOROOT`

#### Scenario: Update, Enable, Disable, Cache Clean and Uninstall Go via CLI

- **WHEN** a user runs `yawps go list`, `yawps go update [version]`, `yawps go enable`, `yawps go disable`, `yawps go cache clean [version]`, or `yawps go uninstall|remove|rm <version> [--clean-cache] [--no-switch] [-y]`
- **THEN** each subcommand executes the corresponding `golang.Engine` / `Registry` operation, prompts before uninstall in interactive TTYs unless `-y`/`--yes`/`--force`, and exits `0` on success or `1` on error

#### Scenario: Inspect, Set, Unset and Migrate Go Settings via CLI

- **WHEN** a user runs `yawps go config [list [--all]|get <KEY>|set <KEY> <VAL>|set <KEY=VAL>|unset <KEY...>|migrate-override <KEY> [-y|--yes]]`
- **THEN** `list` displays the `GOENV` path, curated keys (or all keys with `--all`), and any Windows OS override annotations (`User Env`, `System Env`, `Session`)
- **AND** `set` and `unset` invoke `SetSettings`/`UnsetSettings` for any non-protected key (exiting `1` for `GOROOT`/`GOENV` or missing Go toolchain), while `migrate-override` confirms in TTYs unless `-y`/`--yes`/`--force` and runs `MigrateUserEnvOverride`

### Requirement: Go Global Tools CLI Subcommands

The CLI SHALL provide `yawps go tools` subcommands (`list`, `check`, `install`, `update`, `rebuild`, `remove`/`rm`/`uninstall`, `path`) with live `go install` output, continue-on-error batch summaries, degraded offline inspection/removal/`PATH` support, and accurate non-zero exit codes.

#### Scenario: List Installed Tools Offline and Run On-Demand Check

- **WHEN** a user runs `yawps go tools` (or `list`) vs `yawps go tools check`
- **THEN** `list` scans `goBinDir` offline via `debug/buildinfo`, displays `goBinDir`, User `PATH` status, each binary's version, `GoVersion`, `[stale]` exact-drift tag, and `[local]`/`[non-go]` indicators (working cleanly even when Go is disabled)
- **AND** `check` runs on-demand `@latest` checks and exits `0` with `[outdated -> vX.Y.Z]` annotations, or exits `1` with an error if Go is inactive/disabled

#### Scenario: Install, Update All and Pinned Rebuild Stale via CLI

- **WHEN** a user runs `yawps go tools install golang.org/x/tools/gopls`, `yawps go tools update --all`, or `yawps go tools rebuild --stale`
- **THEN** `install` runs `go install` (defaulting to `@latest`) streaming output lines cleanly, `update --all` updates updatable binaries to `@latest`, and `rebuild --stale` runs pinned `@<currentVersion>` rebuilds on stale binaries, printing `Succeeded`/`Failed`/`Skipped` counts and exiting `1` if any target fails

#### Scenario: Remove Tools With Confirmation Flag and Toggle Go Bin User PATH

- **WHEN** a user runs `yawps go tools remove dlv.exe -y` (or `rm`/`uninstall`) or `yawps go tools path [status|add|remove]`
- **THEN** `remove` prompts `[y/N]` in interactive TTYs unless `-y`/`--yes`/`--force` is set and deletes the binary from `goBinDir` even when Go is disabled (exiting `1` on lock or missing errors), while `path` inspects or adds/removes `goBinDir` in `HKCU\Environment\Path`
- **AND** `yawps --help` and `yawps go` usage output document the `tools` subcommand cleanly
