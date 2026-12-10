# Spec Delta

## MODIFIED Requirements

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

## ADDED Requirements

### Requirement: Go Engine CLI Subcommands

The CLI SHALL provide engine-scoped `yawps go` subcommands (`list`/`ls`, `list-remote`/`available`, `install`, `use`, `current`, `update`, `enable`, `disable`, `env`, `cache clean`, `uninstall`/`remove`/`rm`) backed by shared multi-engine dispatch and Go-specific flags and environment output.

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
