# Composer Lifecycle and Packages Specification

## Purpose

Resolve `COMPOSER_HOME`, discover YAWPS-managed or external Composer installations, query official Composer version metadata over IPv4, install/update/uninstall `composer.phar` and shell wrappers cleanly, inspect global packages from `composer.lock`/`composer.json`, and execute streaming global package commands.

## Requirements

### Requirement: COMPOSER_HOME and Global Bin Directory Resolution

The Composer tool (`pkg/tools/composer`) SHALL resolve `COMPOSER_HOME` using `COMPOSER_HOME` env var first, then `%USERPROFILE%\.composer` if it exists as a directory, then `%APPDATA%\Composer` if it exists as a directory, defaulting to `%USERPROFILE%\.composer`, and derive `globalBinDir` as `<composerHome>/vendor/bin`.

#### Scenario: Custom COMPOSER_HOME Override

- **WHEN** `COMPOSER_HOME` is set in the environment
- **THEN** `GetComposerHome` returns the cleaned `COMPOSER_HOME` path and `globalBinDir` resolves to `<COMPOSER_HOME>/vendor/bin`

#### Scenario: Default and AppData Composer Home Fallback

- **WHEN** `COMPOSER_HOME` is unset, `%USERPROFILE%\.composer` does not exist, and `%APPDATA%\Composer` exists as a directory
- **THEN** `GetComposerHome` returns `%APPDATA%\Composer`

### Requirement: Composer Executable Discovery and Status Inspection

Composer discovery SHALL inspect `<baseDir>/tools/composer/bin/composer.phar` first (`isYawpsManaged: true`), then `PATH`, then standard Windows install locations, and aggregate `--version` output (ANSI-stripped via `\x1b\[[0-9;]*[a-zA-Z]`), IPv4 remote latest version, `PATH` status, active PHP engine state, and package count into `ComposerStatus`.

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

### Requirement: Active-PHP-Gated Composer Installation and Self-Update

Installing or self-updating Composer SHALL require an active and enabled PHP engine, download `composer.phar` atomically via `composer.phar.tmp` with `tool-progress` events (`toolId: "composer"`), write `composer.bat` and POSIX `composer` (`php "$(dirname -- "$0")/composer.phar" "$@"`) shims under `<baseDir>/tools/composer/bin`, configure User `PATH`, and verify `--version`.

#### Scenario: Install Fails Without Active PHP

- **WHEN** `ComposerInstall` is invoked while no PHP version is active or PHP is disabled (`enabled: false`)
- **THEN** installation aborts immediately with a dependency error without writing files to `<baseDir>/tools/composer/bin`

#### Scenario: Atomic Composer Install and Wrapper Setup

- **WHEN** `ComposerInstall` succeeds with an active enabled PHP version
- **THEN** `composer.phar` is finalized from `composer.phar.tmp`, `composer.bat` (`php "%~dp0composer.phar" %*`) and POSIX `composer` (`php "$(dirname -- "$0")/composer.phar" "$@"`) shims exist in `<baseDir>/tools/composer/bin`, `<baseDir>/tools/composer/bin` and `<composerHome>/vendor/bin` are added to User `PATH`, and `ComposerOperationResult.success` is `true`

#### Scenario: Runtime Parity — Download Verification, Shims and Self-Update

- **WHEN** installing or updating Composer in the Go single runtime
- **THEN** Go checks HTTP `200` with a `3m` client timeout, emits `tool-progress` (`toolId: "composer"`), executes `php` inside the POSIX `composer` shim, returns `ComposerOperationResult` with `Error` if `--version` fails, and updates external binaries via `composer self-update`

### Requirement: Granular Five-Option Composer Uninstallation

`UninstallComposer` SHALL selectively clean Composer artifacts via five boolean flags (`removeBin=true`, `removeFromPath=true`, `cleanCache=true`, `purgePackages=false`, `removeGlobalBinFromPath=false`) under `<baseDir>/tools/composer/bin`, protecting `ProgramData` binaries and accurately reporting `cacheDeleted`.

#### Scenario: Default Clean Uninstall Preserves Global Packages

- **WHEN** `UninstallComposer` runs with defaults (`removeBin: true`, `removeFromPath: true`, `cleanCache: true`, `purgePackages: false`, `removeGlobalBinFromPath: false`)
- **THEN** YAWPS Composer binaries (plus empty `tools/composer/bin/`), `<baseDir>/tools/composer/bin` `PATH` entry, and `%LOCALAPPDATA%\Composer\cache` + `<composerHome>/cache` are removed while `<composerHome>/vendor` and `composer.json` remain untouched

#### Scenario: Purge Global Packages Resets composer.json

- **WHEN** `UninstallComposer` runs with `purgePackages: true` and `removeGlobalBinFromPath: true`
- **THEN** `<composerHome>/vendor` and `composer.lock` are deleted, `composer.json` is reset to `"{}\n"`, and `globalBinDir` is removed from User `PATH`

#### Scenario: ProgramData External Composer Protected From Deletion

- **WHEN** an external Composer installation is located at `C:\ProgramData\ComposerSetup\bin\composer.bat` and `removeBin` is `true`
- **THEN** `UninstallComposer` skips deleting the `ProgramData` executable

#### Scenario: Runtime Parity — CacheDeleted Flag Reporting

- **WHEN** `cleanCache` is `true` and cache directories do not exist on disk
- **THEN** Go sets `CacheDeleted: true` only when at least one cache directory actually existed and was deleted

### Requirement: Offline Global Package Inspection

`GetComposerGlobalPackages` SHALL return an empty slice if no Composer executable is found, or merge `<composerHome>/composer.lock` and `composer.json` `require` constraints (accepting both string and array `license`/`bin` JSON fields) sorted deterministically by package name.

#### Scenario: Locked and Unlocked Packages Combined

- **WHEN** `composer.lock` contains `laravel/installer` and `composer.json` requires both `laravel/installer` (`^5.0`) and un-downloaded `phpstan/phpstan` (`^1.10`)
- **THEN** `laravel/installer` returns locked `version`, `binaries`, `license`, and `constraint: "^5.0"`, while `phpstan/phpstan` returns `version: "(Not installed)"` and `"Required in composer.json but not yet downloaded"`

#### Scenario: Runtime Parity — JSON Array Parsing, Fields and Ordering

- **WHEN** parsing `composer.lock` and `composer.json` in `pkg/tools/composer`
- **THEN** Go accepts both JSON string and string-array values for `license` and `bin`, guarantees non-nil `License`/`Binaries` slices, sets `isOutdated: false` and `latest: ""`, and sorts returned packages deterministically by lowercase package name

### Requirement: Streaming Global Package Commands and Vendor Bin PATH Toggle

Running `require`, `remove`, or `update` global package commands SHALL require an active enabled PHP engine and Composer, run `composer global <action> ... --no-interaction` with `COMPOSER_HOME` and active engine `PATH`, drain stdout/stderr safely under synchronization before `cmd.Wait()` emitting `tool-log`, and support toggling `<composerHome>/vendor/bin` in User `PATH`.

#### Scenario: Stream Global Package Require Logs

- **WHEN** `ComposerInstallGlobalPackage({ packageName: "laravel/installer", version: "^5.0" })` runs with active enabled PHP and Composer installed
- **THEN** the backend executes `composer global require laravel/installer:^5.0 --no-interaction` with `COMPOSER_HOME` set and streams output lines via `tool-log` (`toolId: "composer"`)

#### Scenario: Toggle Global Vendor Bin in User PATH

- **WHEN** `ComposerToggleGlobalBinPath({ enable: true })` or `{ enable: false }` is called
- **THEN** `<composerHome>/vendor/bin` is created if needed and added to or removed from `HKCU\Environment\Path`, returning the updated `IsDirectoryInUserPath` boolean

#### Scenario: Runtime Parity — Streaming Pipe Concurrency and Validation

- **WHEN** `RunComposerCommand` executes global commands in the Go single runtime
- **THEN** Go validates active enabled PHP and non-empty package names, drains stdout and stderr scanners via `sync.WaitGroup` + `sync.Mutex`-guarded builder before calling `cmd.Wait()`, and sets `Success: false` + captured `Output` on non-zero exit
