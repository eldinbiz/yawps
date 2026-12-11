# Spec Delta

## ADDED Requirements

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
