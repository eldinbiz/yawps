# nodejs-engine-lifecycle Specification

## Purpose
Manage official Windows Node.js releases from `nodejs.org/dist/` with LTS-first selection, SHA-256 verified `.zip` installation, NTFS junction switching, `engines/node/current` User `PATH` wiring, major-scoped updates, environment inspection, cache cleaning, and uninstallation.

## Requirements

### Requirement: Node Release Catalog Fetch and Normalization

The Node.js engine (`pkg/engines/nodejs`) SHALL fetch `https://nodejs.org/dist/index.json` with a `15s` timeout and `User-Agent: YAWPS/0.2.0`, keep only Windows `.zip` files (`win-x64-zip`, `win-arm64-zip`, `win-x86-zip` when present), derive each release's available architectures, map files into `ReleaseInfo` with populated `Meta`, and sort descending by Node-aware version precedence.

#### Scenario: Successful Catalog Parse and Windows Zip Filtering

- **WHEN** `index.json` returns `v24.11.1` with `win-x64-zip`, `win-arm64-zip`, and `win-x86-zip` files alongside Linux tarballs and Windows `.msi`/`.7z` files
- **THEN** only the three Windows `.zip` archives are kept with IDs `node-v24.11.1-win-x64`, `node-v24.11.1-win-arm64`, and `node-v24.11.1-win-x86`
- **AND** each `ReleaseInfo` sets `Meta` keys `lts` (codename or empty for Current), `npm`, `modules`, `date`, and `security` as strings, uses `https://nodejs.org/dist/v24.11.1/node-v24.11.1-win-<arch>.zip` for `url`, and the official `/download/release/` URL for `archiveUrl`
- **AND** releases sort descending so `26.x` ranks above `24.x` and higher patches rank above lower patches

#### Scenario: Architecture Availability Is Derived From the Catalog

- **WHEN** the catalog contains `win-x86-zip` for Node `22.x` releases but no x86 file for Node `23.x` or newer releases
- **THEN** the engine offers `x86` only for releases whose catalog entry lists `win-x86-zip` while still offering `x64` and `arm64` where listed

#### Scenario: Remote Catalog Failure Returns a Descriptive Error

- **WHEN** fetching `https://nodejs.org/dist/index.json` fails due to network error, timeout, non-200 HTTP status, or malformed JSON
- **THEN** `FetchRemote` returns a descriptive error without returning partial release entries

### Requirement: LTS-First Channel Filtering and Pre-Release Suppression

YAWPS SHALL present Node releases in `LTS`, `Current`, and `All` channels, resolve default `latest` to the newest LTS release, and hide pre-release versions unless the caller explicitly requests them through `--prerelease` or an exact pre-release query.

#### Scenario: Default Latest Resolves the Newest LTS

- **WHEN** the catalog contains Current `26.15.0` and LTS `24.11.1` while the caller uses default `latest`
- **THEN** the engine resolves `24.11.1` rather than `26.15.0`

#### Scenario: Current Channel Selects the Newest Current Release

- **WHEN** the caller requests channel `current`
- **THEN** the engine selects the newest catalog release whose `lts` value is `false` while excluding pre-releases

#### Scenario: Pre-Releases Are Hidden Unless Explicitly Requested

- **WHEN** the catalog contains `25.0.0-rc.1` and the caller omits `--prerelease` versus passes it or queries the exact pre-release version
- **THEN** default listing and resolution skip the pre-release, while the explicit request surfaces or resolves it

### Requirement: Node Release Query Resolution

Node release lookup SHALL accept `latest`, `lts`, `current`, exact `26.15.0` or `v26.15.0`, major `26`, major.minor `26.15`, and LTS codenames case-insensitively, default to the `lts` channel and catalog-derived x64 architecture, and return a clear error when no release matches.

#### Scenario: Latest, LTS, and Current Aliases Resolve

- **WHEN** the caller queries `latest`, `lts`, or `current`
- **THEN** `latest` and `lts` resolve the newest LTS release and `current` resolves the newest Current release for the selected architecture

#### Scenario: Exact, Major, Minor, and Codename Queries Resolve

- **WHEN** the caller queries `26.15.0`, `v26.15.0`, `26`, `26.15`, or an LTS codename such as `krypton`
- **THEN** the engine resolves the matching release, preferring the highest stable patch within the requested major or major.minor range and matching codenames case-insensitively

#### Scenario: Unmatched Query Returns a Clear Error

- **WHEN** no catalog release matches the requested version, channel, or architecture
- **THEN** the engine returns an error identifying the unmatched query and architecture without starting a download

#### Scenario: CLI and GUI Share the Same Resolution Rules

- **WHEN** `yawps node install 24` and the GUI Download action both resolve Node `24`
- **THEN** both surfaces use the same release resolver and choose the same highest stable patch within major `24`

### Requirement: Node Archive Download, Checksum Verification, Dynamic Prefix Extraction and Sidecar

Node `Install` SHALL skip when both `node.exe` and `node_modules\npm\bin\npm-cli.js` already exist, otherwise download the archive atomically with the official fallback URL, fetch and apply `SHASUMS256.txt` (primary then `/download/release/` fallback), fail on a missing or mismatched SHA-256, extract with `StripPrefix: "node-v<version>-win-<arch>/"`, verify both files, and write `.yawps-node.json`.

#### Scenario: Target Node Version Already Installed

- **WHEN** `Install` is invoked for a release whose `<baseDir>/engines/node/versions/node-v<version>-win-<arch>/node.exe` and `node_modules\npm\bin\npm-cli.js` already exist
- **THEN** no network download or extraction runs, a completed `install-progress` event (`engineId: "node"`) is emitted, and `InstallResult` returns `alreadyInstalled: true`

#### Scenario: Fallback Download, Dynamic StripPrefix Extraction, and Sidecar

- **WHEN** the cached `.zip` is absent, the primary `nodejs.org/dist` archive URL fails, and the official `/download/release/` fallback returns HTTP `200`
- **THEN** the downloader streams to `<zipPath>.part`, renames to `<baseDir>/engines/node/downloads/node-v<version>-win-<arch>.zip`, verifies the checksum, and extracts with `StripPrefix: "node-v<version>-win-<arch>/"` so `node.exe` lands at the version root
- **AND** `.yawps-node.json` records `lts`, `npm`, `modules`, `arch`, `date`, and `security` inside the version directory

#### Scenario: Missing or Mismatched Checksum Aborts Before Extraction

- **WHEN** `SHASUMS256.txt` cannot be fetched from either URL, lacks an entry for the archive filename, or the computed digest differs from the published value
- **THEN** installation deletes the partial or cached archive as appropriate and fails without writing to `engines/node/versions/`

#### Scenario: Extracted Archive Missing Required Files Fails Cleanly

- **WHEN** extraction completes but `node.exe` or `node_modules\npm\bin\npm-cli.js` is absent
- **THEN** the engine removes the incomplete version directory and returns an actionable extraction error

### Requirement: Node Version Discovery, Junction Switching and PATH Wiring

Node `Switch` SHALL create an NTFS junction at `engines/node/current`, prepend `engines/node/current` (not `current\bin`) to User `PATH`, persist `enabled`/`lastActiveId`, broadcast `WM_SETTINGCHANGE`, auto-enable on install or switch, and never require a Node-specific named environment variable.

#### Scenario: Switch Wires the Junction and Root PATH Entry

- **WHEN** `Switch("24")` runs with `node-v24.11.1-win-x64` installed
- **THEN** `<baseDir>/engines/node/current` becomes an NTFS junction to the version directory, `<baseDir>\engines\node\current` is prepended to `HKCU\Environment\Path` preserving `REG_EXPAND_SZ`, `config.json` stores `enabled: true` and `lastActiveId`, and `WM_SETTINGCHANGE` is broadcast

#### Scenario: Disable and Re-Enable Preserve Installed Versions

- **WHEN** the user disables then re-enables Node
- **THEN** disabling removes the `current` root PATH entry, unlinks the junction, and preserves every version directory and archive, while re-enabling restores `lastActiveId` (or the newest installed version), the junction, and User `PATH`

#### Scenario: Installing or Switching Auto-Enables a Disabled Node Engine

- **WHEN** `engines.node.enabled` is `false` and the user installs or switches a Node version
- **THEN** the engine sets `enabled: true`, links `current`, and ensures the root PATH entry without deleting existing versions

### Requirement: Node Environment Inspection

Node `GetPathStatus` SHALL report the `engines/node/current` junction, the same directory as `PathEntry`, `node.exe` executable precedence, User `PATH` presence, and read-only optional `NODE_OPTIONS` and `NPM_CONFIG_PREFIX` values without creating or managing a Node-specific environment variable.

#### Scenario: No Named Environment Variable Is Required

- **WHEN** `GetPathStatus` runs for Node with no `NODE_OPTIONS` or `NPM_CONFIG_PREFIX` defined
- **THEN** it succeeds, reporting the junction and root PATH entry as configured while omitting optional environment values rather than inventing or writing a Node variable

#### Scenario: Precedence and PATH Status Are Reported

- **WHEN** `C:\Program Files\nodejs\node.exe` precedes `<baseDir>\engines\node\current\node.exe` in the effective `PATH`
- **THEN** `PathStatus` lists both executables, sets `isPrimary: false`, and shows whether the YAWPS root PATH entry is present

#### Scenario: Optional Environment Values Are Read-Only and Masked by Policy

- **WHEN** the Environment tab displays `NODE_OPTIONS` and `NPM_CONFIG_PREFIX`
- **THEN** both are rendered read-only and only when present, and YAWPS never writes either value during switching, enabling, or disabling

### Requirement: Node Major-Scoped Updates and Version Uninstallation

Node `CheckUpdates` and `Update` SHALL only offer newer stable releases within the installed major and architecture (for example `24.11.1 -> 24.x`), never auto-jump to a different major, install the replacement side-by-side, and switch the active version when it was updated.

#### Scenario: Same-Major Patch Update Is Offered and Installed

- **WHEN** `node-v24.11.1-win-x64` is installed and the catalog contains `24.12.0` and `26.15.0`
- **THEN** `CheckUpdates` reports only `24.12.0` for that installation and `Update` installs it side-by-side with `switched: true` when the older version is active

#### Scenario: Cross-Major Auto-Jump Is Never Offered

- **WHEN** the installed version is `24.11.1` and the only newer releases are `26.x`
- **THEN** `CheckUpdates` returns no update for that installation and `Update` reports it as already up to date rather than installing a different major

#### Scenario: Uninstall Falls Back or Cleans Up the Last Version

- **WHEN** the user uninstalls the active Node version while another version exists versus uninstalling the sole version
- **THEN** with another version present the engine switches `current` to the highest remaining version before deleting the target, while removing the sole version unlinks `current`, clears `lastActiveId`, and removes the YAWPS root PATH entry

#### Scenario: Cache Clean Accepts an Optional Version Filter

- **WHEN** `cache clean 24` or `cache clean` runs
- **THEN** only matching `.zip` archives (or all `.zip` archives when no filter is supplied) under `<baseDir>/engines/node/downloads/` are removed and returned
