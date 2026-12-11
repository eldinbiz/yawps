# Spec Delta

## MODIFIED Requirements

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
