# Spec Delta

## MODIFIED Requirements

### Requirement: Composer Executable Discovery and Status Inspection

Composer discovery SHALL inspect `<baseDir>/tools/composer/bin/composer.phar` first (`isYawpsManaged: true`), then `PATH`, then standard Windows install locations, and aggregate unified hidden `--version` output (ANSI-stripped via `\x1b\[[0-9;]*[a-zA-Z]` with stat-keyed caching for `.phar` installs), live IPv4 remote latest version, `PATH` status, active PHP engine state, and package count into `ComposerStatus` and `ToolSummary`.

#### Scenario: YAWPS-Managed Composer Found

- **WHEN** `<baseDir>/tools/composer/bin/composer.phar` exists and PHP is active and enabled
- **THEN** `ComposerGetStatus` reports `installed: true`, `isYawpsManaged: true`, `dependencySatisfied: true`, parsed `version`, `releaseDate`, `isBinInPath`, `isGlobalBinInPath`, and `packagesCount`

#### Scenario: External System Composer Locations Checked

- **WHEN** `<baseDir>/tools/composer/bin/composer.phar` does not exist and Composer is absent from `PATH`
- **THEN** discovery checks `C:\ProgramData\ComposerSetup\bin\composer.bat`, `%APPDATA%\Composer\vendor\bin\composer.bat`, `%USERPROFILE%\scoop\shims\composer.exe`, and `C:\ProgramData\chocolatey\bin\composer.bat`, setting `isYawpsManaged: false`

#### Scenario: Offline Status Check Degrades Gracefully

- **WHEN** `https://getcomposer.org/versions` is unreachable or times out
- **THEN** `ComposerGetStatus` succeeds without error, reporting `latestVersion: ""` and `isUpToDate: false`

#### Scenario: Runtime Parity — PATH Lookup, IPv4 Transport and Concurrency

- **WHEN** checking Composer status in the Go single runtime
- **THEN** Go uses `exec.LookPath` (`composer.bat` then `composer`), strips ANSI escapes cleanly (`\x1b\[[0-9;]*[a-zA-Z]`), runs version fetch and `--version` concurrently in goroutines, and enforces `tcp4` (3s dial/response, 4s total timeout) on `getcomposer.org/versions`

#### Scenario: Unified Hidden Version Probe Applies Consistent PATH in Summary and GetStatus

- **WHEN** either `Tool.Summary` or `Tool.GetStatus` probes the installed Composer version
- **THEN** both use the shared hidden version probe with `PATH` prepended (`<phpCurrent>;<composerBinDir>;<PATH>`) so `Summary` and `GetStatus` resolve the active YAWPS PHP binary consistently without flashing a console window

#### Scenario: Stat-Keyed Version Cache Reuses Parsed Version and Invalidates on Change

- **WHEN** Composer has a resolved `composerPhar` file and `Tool.Summary` or `Tool.GetStatus` runs repeatedly with identical `(pharPath, size, modTimeUnixNano, activePhpExecutablePath)`
- **THEN** the cached `(version, releaseDate)` is returned without spawning a child `--version` process
- **AND** any change to `composer.phar` stat metadata, active PHP executable, or calling `Install`, `Update`, or `Uninstall` invalidates the cache, while failed/empty probes and bat-only external installs without a resolved `.phar` never serve cached results

#### Scenario: Remote Composer Release Check Remains Live on Every Status Inspection

- **WHEN** `ComposerGetStatus` is called repeatedly while visiting `TOOLS -> Composer`
- **THEN** `FetchLatestVersion` still queries `https://getcomposer.org/versions` live on every `GetStatus` call without TTL caching remote release metadata

## ADDED Requirements

### Requirement: Hidden Composer Subprocess Execution

Every subprocess spawned by `pkg/tools/composer` (`Summary`, `GetStatus`, `Install`, `Update`, `RunCommand`) MUST apply `platform.ConfigureHiddenCmd` on Windows so GUI operations never flash transient console windows while preserving grandchild console inheritance and CLI `Ctrl+C` propagation.

#### Scenario: All Composer Lifecycle and Global Package Subprocesses Hide Console Windows

- **WHEN** `pkg/tools/composer` executes `--version`, `composer.phar --version`, external `composer self-update`, or `composer global <require|remove|update>` on Windows
- **THEN** the constructed `*exec.Cmd` has `SysProcAttr.HideWindow == true` (without `CREATE_NO_WINDOW`) before starting

#### Scenario: Test Command Seams Still Receive Hidden Subprocess Configuration

- **WHEN** a custom `makeCmd` seam is injected via `SetTestSeams`
- **THEN** `pkg/tools/composer` still routes the returned `*exec.Cmd` through `platform.ConfigureHiddenCmd` before execution
