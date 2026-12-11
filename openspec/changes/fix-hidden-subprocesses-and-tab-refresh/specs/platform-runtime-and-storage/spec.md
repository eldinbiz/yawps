# Spec Delta

## ADDED Requirements

### Requirement: Hidden Windows Background Subprocess Execution

The platform layer SHALL provide a shared hidden-subprocess helper that non-destructively sets `HideWindow` on Windows background commands without setting `CREATE_NO_WINDOW` or `CREATE_NEW_CONSOLE`, while remaining a no-op on non-Windows hosts.

#### Scenario: Hidden Subprocess Preserves Existing SysProcAttr and Grandchild Console Inheritance

- **WHEN** `ConfigureHiddenCmd(cmd)` configures a background `exec.Cmd` on Windows (both when `cmd.SysProcAttr` is `nil` and when `cmd.SysProcAttr` already carries other fields)
- **THEN** `cmd.SysProcAttr.HideWindow` is `true` while preserving existing `SysProcAttr` fields and leaving `CreationFlags` without `CREATE_NO_WINDOW` or `CREATE_NEW_CONSOLE`
- **AND** child and grandchild console processes inherit the hidden GUI console cleanly without flashing transient console windows or breaking CLI `Ctrl+C` signal propagation

#### Scenario: NTFS Junction Create and Remove Run Without Flashing Console Windows

- **WHEN** `WindowsJunctionOps.Create` executes `cmd.exe /c mklink /J` or `WindowsJunctionOps.Remove` executes `cmd.exe /c rmdir` on Windows
- **THEN** both subprocesses are configured via `ConfigureHiddenCmd` before starting so switching, enabling, disabling, uninstalling, migrating, or cleaning up engines never flashes visible `cmd.exe` windows

#### Scenario: Go Engine Delegates to Shared Platform Hidden Subprocess Helper

- **WHEN** `golang.Engine` executes `go.exe` via `defaultRunGoCmd` or `defaultStreamGoCmd`
- **THEN** it invokes the shared `platform.ConfigureHiddenCmd` helper rather than a duplicate package-local helper

#### Scenario: Non-Windows Builds and Intentional Visible Spawns Remain Unchanged

- **WHEN** `ConfigureHiddenCmd(cmd)` is called on non-Windows platforms, or when `OpenFolder` launches `explorer.exe` or the CLI `current` command runs an interactive passthrough version check
- **THEN** `ConfigureHiddenCmd` acts as a safe no-op on non-Windows hosts while Explorer folder launches and CLI passthrough invocations remain unhidden
