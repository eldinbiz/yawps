# PHP Patch Updater Specification

## Purpose

Identify newer patch releases within the same `major.minor` branch, thread-safety flavor, and CPU architecture for installed PHP runtimes, and execute non-destructive side-by-side upgrades that migrate `php.ini` settings and preserve active status.

## Requirements

### Requirement: Same-Branch Patch Update Discovery

`CheckUpdates` SHALL compare each installed PHP version under `<baseDir>/engines/php/versions/` against remote `windows.php.net` releases matching the same `major.minor` branch, `type` (`nts` or `ts`), and `arch` (`x64` or `x86`), returning `UpdateItem[]` or propagating fetch errors.

#### Scenario: Newer Patch Available in Installed Branch

- **WHEN** `php-8.3.10-nts-x64` is installed and `windows.php.net` publishes `8.3.36` (`nts`, `x64`)
- **THEN** `CheckUpdates` includes an `UpdateItem` entry identifying `installedId: "php-8.3.10-nts-x64"`, `currentVersion: "8.3.10"`, `latestVersion: "8.3.36"`, `hasUpdate: true`, and its `ReleaseInfo`

#### Scenario: No Newer Patch or No Installed Versions

- **WHEN** zero PHP versions are installed or every installed version equals the latest remote patch in its branch/flavor/arch
- **THEN** `CheckUpdates` returns an empty list `[]`

#### Scenario: Runtime Parity — UpdateItem DTO Shape and Error Handling

- **WHEN** `CheckUpdates` executes in the Go/Wails single runtime after Node retirement
- **THEN** Go returns `[]UpdateItem` (`{ installedId, currentVersion, latestVersion, type, arch, isActive, release, hasUpdate: true }`) and `App.EngineCheckUpdates("php")` propagates fetch errors instead of swallowing them into `[]`

### Requirement: Non-Destructive Side-by-Side Patch Upgrade and Migration

Updating an installed PHP version SHALL install the target patch release into `<baseDir>/engines/php/versions/<newId>`, migrate enabled extensions and directives from `targetUpdate.InstalledID`, emit monotonic `update-progress` events (`engineId: "php"`), switch `current` if active, and return `UpdateResult`.

#### Scenario: Active PHP Version Upgraded Side-by-Side

- **WHEN** `EngineUpdate("php", "php-8.3.10-nts-x64")` (or branch prefix `"8.3"`) runs while `php-8.3.10-nts-x64` is active and `8.3.36` is available
- **THEN** `php-8.3.36-nts-x64` is installed without deleting `engines/php/versions/php-8.3.10-nts-x64`, `php.ini` settings are migrated from resolved `targetUpdate.InstalledID`, monotonic `update-progress` events (`engineId: "php"`) are emitted, and `<baseDir>/engines/php/current` switches to `php-8.3.36-nts-x64`

#### Scenario: Inactive PHP Version Upgraded Without Stealing Active Link

- **WHEN** an inactive PHP version is updated while another PHP version is active
- **THEN** the new patch version is installed side-by-side (`switched: false`) without changing the active `<baseDir>/engines/php/current` junction

#### Scenario: Already at Latest Patch Version

- **WHEN** no patch update exists for the requested `versionId`
- **THEN** `EngineUpdate` emits a `100%` completion event and resolves `UpdateResult` with `{ updated: false, message: "Already up to date", currentVersion }` (while CLI surfaces the up-to-date notice cleanly)

#### Scenario: Runtime Parity — Migration Lookup, Progress Order and Update Return Shape

- **WHEN** `Update` executes in the Go/Wails single runtime
- **THEN** Go resolves `targetUpdate.InstalledID` cleanly before reading old extensions and directives (returning migration errors if `php.ini` fails), emits monotonic progress (`updating` -> `downloading`/`extracting` -> `migrating` -> `switching` -> `completed`), and returns canonical `*UpdateResult` (`{ updated, oldVersion, newVersion, switched, message, currentVersion, targetDir, release }`) matching `app.js`
