# PHP Version Switching and PATH Specification

## Purpose

Discover installed PHP runtimes, atomically switch the active PHP version using zero-UAC NTFS directory junctions, inspect and update Windows User `PATH` registry precedence with `WM_SETTINGCHANGE` notifications, and uninstall individual versions or clean up the YAWPS environment.

## Requirements

### Requirement: Installed and Active PHP Version Discovery

The PHP engine SHALL scan `<baseDir>/engines/php/versions/*` for `php.exe`, parse version/type/arch metadata (`^php-(\d+\.\d+\.\d+)(?:-(nts|ts))?(?:-(x64|x86))?`), resolve `<baseDir>/engines/php/current`, and sort installed versions descending by semver.

#### Scenario: Enumerate Multiple Installed Versions With One Active

- **WHEN** `engines/php/versions/` contains `php-8.2.20-ts-x64` and `php-8.4.1-nts-x64` (each with `php.exe`), and `engines/php/current` points to `php-8.4.1-nts-x64`
- **THEN** `ListInstalled` returns `php-8.4.1-nts-x64` first (`isActive: true`) followed by `php-8.2.20-ts-x64` (`isActive: false`)

#### Scenario: No Active Junction Present

- **WHEN** `<baseDir>/engines/php/current` does not exist or points to a deleted directory
- **THEN** `GetCurrent` returns `nil` without failing `ListInstalled`

#### Scenario: Runtime Parity — VersionInfo Fields and Missing Directory Handling

- **WHEN** `GetCurrent` and `ListInstalled` execute in the Go single runtime after Node retirement
- **THEN** `VersionInfo` populates all canonical fields (`id`, `engineId: "php"`, `path`, `version`, `type`, `arch`, `isActive`, `executablePath`, `configPath`) and `ListInstalled` returns `[]VersionInfo{}` if `engines/php/versions/` is missing or empty

### Requirement: Atomic Zero-UAC NTFS Directory Junction Switching

When switching PHP versions, the engine SHALL resolve the query against installed versions (newest when empty, exact ID, exact version, then dotted prefix), auto-enable PHP in `config.json`, replace `<baseDir>/engines/php/current` via NTFS directory junction without UAC elevation, and prepend it to User `PATH`.

#### Scenario: Switch Active Version by Branch or Exact ID

- **WHEN** `Switch("8.4")` or `Switch("php-8.4.1-nts-x64")` is invoked with matching versions installed
- **THEN** any existing `engines/php/current` junction is removed, a new NTFS directory junction is created from `<baseDir>/engines/php/current` to the resolved version folder, `config.json` records `enabled: true` and `lastActiveId`, and `<baseDir>/engines/php/current` is added to Windows User `PATH`

#### Scenario: Switch Fails When No Versions Installed or Query Unmatched

- **WHEN** zero versions are installed or the query matches no installed version
- **THEN** the switch fails with `"no PHP versions installed yet. Install one using: yawps php install <version>"` or `"PHP version '<query>' is not installed"` without altering `<baseDir>/engines/php/current`

#### Scenario: Runtime Parity — Junction Creation and Removal Commands

- **WHEN** replacing `<baseDir>/engines/php/current` in the Go single runtime
- **THEN** `pkg/platform/junction.go` executes `cmd.exe /c rmdir <curLink>` + `os.Remove` (ignoring not-exist) followed by `cmd.exe /c mklink /J <curLink> <target.Path>` without invoking Node `fs.symlinkSync`

### Requirement: Windows User PATH Inspection and Registry Mutation

The PHP engine SHALL inspect `HKCU\Environment\Path` and effective `PATH` `php.exe` precedence (reading fresh User+Machine registry `PATH` alongside process `PATH`, returning non-nil `activeLocations`, `isInUserPath`, `isPrimary`), deduplicate and prepend target directories, and broadcast `WM_SETTINGCHANGE`.

#### Scenario: External PHP Precedence Detected Over YAWPS

- **WHEN** `C:\xampp\php\php.exe` appears ahead of `<baseDir>\engines\php\current` in `PATH`
- **THEN** `CheckPathStatus` lists `C:\xampp\php\php.exe` first in `activeLocations` and reports `isPrimary: false`, using exact clean-directory equality so sibling directories like `...\current-backup` are not misclassified

#### Scenario: Prepend Current Junction to User PATH

- **WHEN** `EngineFixPath("php")` runs while `<baseDir>\engines\php\current` is absent or buried later in `HKCU\Environment\Path`
- **THEN** `<baseDir>\engines\php\current` is deduplicated and prepended while preserving `REG_EXPAND_SZ` if present, `WM_SETTINGCHANGE` is broadcast, and `PathStatus.activeLocations` serializes as `[]` when empty

#### Scenario: Runtime Parity — Registry API vs PowerShell and Nil Slice Risk

- **WHEN** inspecting or mutating User `PATH` in the Go single runtime after retiring PowerShell-based Node code
- **THEN** `pkg/platform/env.go` checks registry read errors before writing, preserves `REG_EXPAND_SZ`, scans fresh HKCU+HKLM+process `PATH`, and guarantees non-nil `ActiveLocations` (`[]string{}`) and `EnvVars` (`[]EnvVarEntry{}`) across every RPC (`GetWorkspaceState`, `EngineGetState`, `EngineSwitch`, `EngineFixPath`, `EngineRemovePath`)

### Requirement: Environment PATH Removal Parity

Removing PHP from the environment (`EngineRemovePath("php")` or `yawps php env remove`) SHALL remove `<baseDir>\engines\php\current` from Windows User `PATH` and unlink `<baseDir>/engines/php/current`, propagating errors cleanly.

#### Scenario: Remove YAWPS From User PATH

- **WHEN** the user triggers `EngineRemovePath("php")` or `yawps php env remove`
- **THEN** `<baseDir>\engines\php\current` is stripped from `HKCU\Environment\Path` and `WM_SETTINGCHANGE` is broadcast

#### Scenario: Runtime Parity — Junction Unlinking on Path Removal

- **WHEN** `EngineRemovePath("php")` or `yawps php env remove` executes in Go
- **THEN** Go unlinks `<baseDir>/engines/php/current` AND removes `<baseDir>\engines\php\current` from User `PATH`, propagating any registry or junction error instead of returning silently

### Requirement: PHP Version Uninstallation With Active Fallback

Uninstalling a PHP version SHALL delete `<baseDir>/engines/php/versions/<id>`, optionally clean matching `.zip` archives from `engines/php/downloads/`, and when the target was active, switch `current` to the highest remaining version (when `autoSwitch` is `true`) or unlink `current`.

#### Scenario: Uninstall Active Version When Another Version Exists

- **WHEN** the active version is uninstalled with `autoSwitch: true` while at least one other PHP version remains installed
- **THEN** `engines/php/current` is switched to the highest remaining version, `lastActiveId` updates in `config.json`, the target folder is removed, and `UninstallResult` reports `wasActive: true` with `switchedTo` populated

#### Scenario: Uninstall Sole Remaining Active Version

- **WHEN** the only installed PHP version is uninstalled
- **THEN** the `engines/php/current` junction is unlinked, `lastActiveId` is cleared, the version directory is deleted, and `GetCurrent` returns `nil`

#### Scenario: Uninstall With Clean Cache Enabled

- **WHEN** `Uninstall` is called with `cleanCache: true`
- **THEN** matching `.zip` files in `<baseDir>/engines/php/downloads/` are deleted and returned in `deletedCacheFiles`

#### Scenario: Runtime Parity — Target Matching and autoSwitch Flag

- **WHEN** resolving and uninstalling a PHP version in the Go single runtime
- **THEN** Go matches case-insensitive `ID`, exact `Version`, or branch prefix, honors `autoSwitch` (defaulting `true`, skipping switch on `--no-switch`), and propagates any fallback switch error

### Requirement: Full Environment Cleanup

`FullCleanup` SHALL decouple all registered engines and companion tools from `HKCU\Environment` (including `Path`, named user env vars, and active junctions, plus any leftover legacy `.yawps/current` or `.yawps/bin` entries), and delete `<baseDir>` when `purgeAll` is `true`.

#### Scenario: Full Cleanup Preserving Installed Versions

- **WHEN** `FullCleanup({ purgeAll: false })` is executed
- **THEN** all engine junctions and User `PATH`/env entries are removed while `<baseDir>/engines/` and `<baseDir>/tools/` remain intact (`baseDirDeleted: false`)

#### Scenario: Full Cleanup Purging All Data

- **WHEN** `FullCleanup({ purgeAll: true })` is executed
- **THEN** all junctions and `HKCU\Environment` entries are removed and `<baseDir>` is recursively deleted (`baseDirDeleted: true`)

#### Scenario: Runtime Parity — CleanupResult Schema and Error Handling

- **WHEN** `FullCleanup` completes in the Go single runtime
- **THEN** Go sets `PathRemoved`, `JunctionRemoved`, `EnvVarsRemoved`, and `BaseDirDeleted` accurately from actual operation results and propagates errors if cleanup steps fail
