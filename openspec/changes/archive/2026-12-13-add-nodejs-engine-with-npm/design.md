# Design

## Context

See `proposal.md` for motivation. The change directory keeps the historical name `add-nodejs-engine-with-npm`; npm remains the default manager. YAWPS already has a generic `runtime.Engine` lifecycle, a companion `runtime.Tool` contract, an ordered `Registry` that aggregates engine/tool/workspace health, and a single Go/Wails runtime embedding `src/gui/renderer`. PHP, Go, and Composer establish the patterns to mirror. Node is a lifecycle-only engine; package-manager behavior belongs to one capability-aware `TOOLS` tool because npm, pnpm, and Yarn have materially different global-package, settings, cache, PATH, and version-provisioning semantics.

Locked boundaries:

- Tool ID `pkgman`, display name `Node Package Managers`, `DependsOnEngine() == "node"`.
- Adapters: `npm`, `pnpm`, `yarn` (Yarn Classic and Modern variants). Corepack is version provisioning, not an adapter.
- Node remains lifecycle-only (`installed`, `download`, `env`).
- Yarn Classic supports global packages/settings (read-only)/cache/PATH; Yarn Modern is project-local only.
- pnpm supports full global packages/store/config read-only/shared `.npmrc`/Node-authority warning.
- npm implements the specified adapter behavior; the earlier npm-only draft was never implemented.
- Corepack is detected or bootstrapped through npm and owns YAWPS shims.
- No npm self-update, no direct pnpm/Yarn installs, no project-local installs, no Bun/vlt/aube/upm, no project file edits, no new Go deps, and no PHP/Go/Composer behavior changes.

Compatibility note: the MODIFIED desktop GUI requirement corrects the pre-existing Go capability text to include `go-tools`. This is an intentional documentation fix included because that requirement is being modified, not a new Go behavior change.

## Goals / Non-Goals

**Goals:**

- Add `pkg/engines/nodejs` implementing the lifecycle-only Node engine with LTS-first catalogs, verified installs, junction/PATH switching, major-scoped updates, uninstall, cache, and environment status.
- Add `pkg/tools/pkgman`: a `runtime.Tool` plus a `Manager` adapter interface for npm, pnpm, and Yarn, a Corepack service, per-manager status/settings/packages/drift/cleanup, and persistent state.
- Expose the manager matrix through 15 `Pkgman*` RPCs, CLI groups (`npm`, `pnpm`, `yarn`, `corepack`, `pkgman status`), and one GUI `TOOLS -> Node Package Managers` view with a manager selector.
- Reuse the registry, generic engine RPCs, `tool-log`/progress events, sub-tab styles, CLI router, and hidden-subprocess helper.
- Keep all writable state portable and zero-UAC: Node under `engines/node`, pkgman under `tools/pkgman`, manager-external paths read in place.

**Non-Goals:**

- No npm self-update, no direct pnpm/Yarn installation via npm global, and no project-local `node_modules` management.
- No editing project `package.json`, `.yarnrc.yml`, lockfiles, or project files.
- No Bun, vlt, aube, or upm in this change; they are future/out-of-scope.
- No forced npm prefix, no `NPM_CONFIG_PREFIX` registry write, and no relocation of existing manager data.
- No new Go module, Node package, bundler, Electron, or build-toolchain dependency.
- No breaking changes to PHP, Go, Composer, Node lifecycle behavior, existing RPCs, or existing event channels.

## Decisions

### 1. Package boundaries

- `pkg/engines/nodejs`: `engine.go`, `releases.go`, `installer.go`, `switcher.go`, `updater.go`, `uninstaller.go`, plus tests. Lifecycle-only and unchanged by the package-manager revision.
- `pkg/tools/pkgman`: `pkgman.go` (Tool contract, registry, shared execution), `manager.go` (adapter interface/capability flags), `npm.go`, `pnpm.go`, `yarn.go`, `corepack.go`, `status.go`, `settings.go`, `packages.go`, `cleanup.go`, `state.go`, plus tests.
- `pkg/platform`: shared hidden/streaming command helpers and path helpers; existing Go/Composer call sites remain untouched.
- `pkg/runtime/types.go`: additive `Meta` field.
- `pkg/platform/config.go`: default/normalize `node` engine and `pkgman` tool entries.
- `app.go`, `main.go`, `pkg/cli/cli.go`: registration, 15 RPCs, CLI groups.
- `src/gui/renderer`: Node engine page, pkgman tool page, bridge, tests; generated `wailsjs/` regenerated.

Alternative considered: keep one TOOLS entry per manager. Rejected because npm/pnpm/Yarn share package operations, settings masking, drift, PATH, and cleanup, and separate entries would fragment the UI and duplicate RPCs. Alternative considered: put managers in the Node engine. Rejected because Node must stay lifecycle-only.

### 2. Node storage layout and sidecar

```
<baseDir>/engines/node/
  versions/node-v<version>-win-<arch>/
    node.exe
    npm.cmd
    node_modules/npm/bin/npm-cli.js
    .yawps-node.json
  downloads/node-v<version>-win-<arch>.zip
  current -> versions/node-v<version>-win-<arch>   (NTFS junction)
```

- Version directory name equals the archive root; `VersionInfo.ID` and `ReleaseInfo.ID` use the same string.
- `PathEntry()` is `<baseDir>/engines/node/current` because `node.exe` sits at the archive root.
- `.yawps-node.json` records `lts`, `npm`, `modules`, `arch`, `date`, `security`; `security` is a boolean stored in the sidecar and exposed as `"true"`/`"false"` in `Meta`.
- Missing/malformed sidecars fall back to directory-name parsing and catalog data.
- `EnsureEngineDirs("node")` creates only `versions/` and `downloads/`; `current` appears on first switch.

### 3. Node catalog fetch and channel model

- Fetch `https://nodejs.org/dist/index.json` with a 15s HTTP client and `User-Agent: YAWPS/0.2.0`.
- Keep only `win-x64-zip`, `win-arm64-zip`, and `win-x86-zip` entries; derive available architectures per release from the catalog (Node 22 has x86, Node 23+ generally does not).
- Normalize to `ReleaseInfo`:
  - `ID`/`ZipName`: `node-v<version>-win-<arch>`
  - `Version`: normalized without leading `v`
  - `Branch`: major number
  - `Type`: `"prerelease"` when the version contains a pre-release suffix (this wins over channel classification), otherwise `"lts"` when `lts` is a string or `"current"` when `lts` is `false`
  - `Arch`: `x64`, `arm64`, or `x86`
  - `URL`: `https://nodejs.org/dist/v<version>/<zipName>`
  - `ArchiveURL`: `https://nodejs.org/download/release/v<version>/<zipName>`
  - `SHA256`: empty in the catalog (resolved from `SHASUMS256.txt` at install)
  - `Size`: empty/unknown because `index.json` does not publish archive sizes
  - `Meta`: `lts`, `npm`, `modules`, `date`, `security`
- Sort descending by Node-aware semver precedence, then architecture rank `x64`, `arm64`, `x86`.
- Channels: `lts`, `current`, and `all`; pre-releases hidden unless explicitly requested. `latest` defaults to the newest LTS.

### 4. Node query resolution

Resolution order in `FindRelease(query, channel, arch, includePrerelease)`:

1. Exact `ReleaseInfo.ID` match.
2. `""`, `latest`, `lts` → newest LTS (unless channel `current`).
3. `current` → newest Current release.
4. Exact version (`26.15.0`, `v26.15.0`, or an exact pre-release).
5. LTS codename (case-insensitive).
6. Major (`26`) or major.minor (`26.15`) → highest stable patch.
7. Otherwise return an error naming query and architecture.

`arch` defaults to `x64`; a missing architecture fails rather than silently changing architecture.

### 5. Node archive download, checksum, extraction

- Skip when `node.exe` and `node_modules/npm/bin/npm-cli.js` both exist; emit completed and `alreadyInstalled: true`.
- Download to `engines/node/downloads/<zipName>` with primary `nodejs.org/dist` and fallback `nodejs.org/download/release` via `platform.DownloadFileWithProgress` (`.part`).
- Fetch `SHASUMS256.txt` from the same primary/fallback order; locate `<zipName>` and fail on fetch failure, missing filename, or digest mismatch before extraction.
- Extract with `platform.ExtractZip(..., StripPrefix: "node-v<version>-win-<arch>/")`.
- Verify `node.exe` and `node_modules/npm/bin/npm-cli.js`; remove incomplete target directories.
- Write `.yawps-node.json`.
- Progress: resolving 5%, downloading 0–90%, verifying 92%, extracting 95%, configuring 98%, completed 100%.

### 6. Node switching, PATH, and environment

`Switch(query)` resolves an installed version, creates/replaces `engines/node/current` via `platform.JunctionOps`, persists `engines.node.enabled`/`lastActiveId`, prepends `engines/node/current` to User `PATH` (preserving `REG_EXPAND_SZ`, broadcasting `WM_SETTINGCHANGE`), and does not create a named Node environment variable. `NODE_OPTIONS` and `NPM_CONFIG_PREFIX` remain read-only observations.

`Disable()` stores `lastActiveId`, sets `enabled: false`, removes the root PATH entry, unlinks `current`, and preserves versions/downloads. `Enable()` restores `lastActiveId` or the newest installed version. Install/switch auto-enable.

`GetPathStatus()` reports `currentLink`/`pathEntry` as `engines/node/current`, `isInUserPath`, `activeLocations` from `ScanExecutableLocations("node.exe")`, `isPrimary`, and optional read-only `NODE_OPTIONS`/`NPM_CONFIG_PREFIX`.

### 7. Node updates, uninstall, and cache

- `CheckUpdates()` groups installed versions by `(major, arch)`, selects the highest stable same-major release, and never considers a different major.
- `Update()` installs side-by-side, switches only if the old version was active, and returns `UpdateResult`.
- `Uninstall()` switches to the highest remaining version when active and `autoSwitch`, otherwise unlinks `current`, clears `lastActiveId`, and removes the root PATH entry. Optional cache cleanup; file-lock errors include a close-process hint.
- `CleanCache(filter)` deletes matching `.zip` files under `engines/node/downloads/`.

### 8. Unified pkgman tool and Manager adapter interface

`pkgman.Tool` implements `runtime.Tool` with ID `pkgman`, display `Node Package Managers`, and `DependsOnEngine() "node"`. It owns a manager registry keyed by `npm`, `pnpm`, `yarn` and a separate Corepack service.

`Manager` adapter contract:

```go
type Manager interface {
    ID() string
    DisplayName() string
    Detect() (PackageManagerStatus, error)
    Capabilities() PackageManagerCapabilities
    GetStatus() (*PackageManagerStatus, error)
    GetSettings() (*PackageManagerSettingsSnapshot, error)
    SetSettings(map[string]string) (*PackageManagerSettingsSnapshot, error)
    UnsetSettings([]string) (*PackageManagerSettingsSnapshot, error)
    GetGlobalPackages() ([]GlobalPackage, error)
    CheckGlobalPackageUpdates() ([]GlobalPackage, error)
    InstallGlobalPackage(name, version string, onLine func(string)) (*PackageManagerOperationResult, error)
    UpdateGlobalPackages(names []string, all bool, onLine func(string)) (*PackageManagerOperationResult, error)
    RebuildGlobalPackages(names []string, onLine func(string)) (*PackageManagerOperationResult, error)
    RemoveGlobalPackages(names []string, onLine func(string)) (*PackageManagerOperationResult, error)
    ToggleGlobalBinPath(enable bool, force bool) (bool, error)
    CleanCache(action string, onLine func(string)) (*PackageManagerOperationResult, error)
    Cleanup(opts PackageManagerCleanupOptions, onLine func(string)) (*PackageManagerCleanupResult, error)
    DriftState() PackageManagerDriftInfo
}
```

`PackageManagerCapabilities` flags: `bundledWithNode`, `globalPackages`, `projectLocalOnly`, `settingsMode`, `cacheKind`, `versionProvisioning`, `managesNode`, `outdatedCheck`, `cacheClean`, `cacheVerify`, `cachePrune`, `cacheStatus`.

The tool-level mutex is manager-scoped so npm, pnpm, and Yarn mutations cannot run concurrently per manager. Global package mutations and settings edits use the selected adapter; status aggregates every adapter.

Alternative considered: one interface per command with no shared contract. Rejected because the UI, CLI, and RPC layer need a uniform manager matrix.

### 9. Manager detection and capability matrix

| Manager | Detection | bundledWithNode | globalPackages | projectLocalOnly | settingsMode | cacheKind | versionProvisioning | managesNode |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| npm | active Node `node_modules/npm/bin/npm-cli.js`; version from sidecar then `npm --version` | true | true | false | editable + raw | npm-cache | bundled | false |
| pnpm | `pnpm --version` from PATH or YAWPS Corepack shims | false | true | false | shared `.npmrc` + read-only `config.yaml` | pnpm-store | external (PATH/npm-global) or corepack (YAWPS shims) | true |
| Yarn Classic | `yarn --version` major 1 | false | true | false | read-only `.yarnrc` | yarn-classic | external (PATH/npm-global) or corepack (YAWPS shims) | false |
| Yarn Modern | `yarn --version` major 2+ | false | false | true | read-only `.yarnrc.yml` | yarn-modern | corepack | false |
| Corepack | bundled under active Node below 25, npm-prefix `corepack.cmd`/`corepack.js`, or `corepack --version` on PATH | false | false | false | none | corepack-cache | corepack | false |

Detection records the winning executable and source (`bundled`, `path`, `corepack`, `corepack-disabled`, `missing`). `versionProvisioning` is exactly `bundled` (npm), `corepack` (YAWPS shims), `external` (PATH/npm-global-detected pnpm/Yarn Classic), or `none` (Yarn Modern global provisioning). When multiple pnpm/Yarn executables resolve, pkgman lists shadowed paths and warns; it never auto-removes either installation. YAWPS Node switching remains authoritative over pnpm runtime.

| Manager | outdatedCheck | cacheClean | cacheVerify | cachePrune | cacheStatus |
| --- | --- | --- | --- | --- | --- |
| npm | true | true | true | false | false |
| pnpm | true | false | false | true | true |
| Yarn Classic | false | true | false | false | true |
| Yarn Modern | false | true | false | false | true |
| Corepack | false | true | false | false | false |

### 10. npm adapter

Implement the specified behavior (the earlier npm-only draft was never implemented):

- Effective prefix: `NPM_CONFIG_PREFIX` → user `.npmrc` `prefix` → `%APPDATA%\npm`. `PrefixSource` is `env`, `user`, or `default`; `global` is only a settings-scope badge.
- User config `%USERPROFILE%\.npmrc`, global config `<prefix>\etc\npmrc`, cache `%LOCALAPPDATA%\npm-cache`, global bin = effective prefix.
- Execute `<current>\node.exe <current>\node_modules\npm\bin\npm-cli.js ...`, with `npm.cmd` fallback only if the CLI JS is absent.
- Read commands: `npm ls -g --json --depth=0` for listing and `npm outdated -g --json` for outdated data. npm may exit `1` for either command with valid JSON, even with stderr warnings; YAWPS parses stdout regardless of exit code and keeps status successful. If stdout is empty or unparseable, return an error including stderr; valid JSON that lacks expected keys is treated as an empty package list.
- Global package operations, curated `.npmrc` edits, raw effective entries, `npm cache clean --force` / `npm cache verify`, PATH toggle, and per-manager ABI drift.
- Never force a prefix, never write user-wide `NPM_CONFIG_PREFIX`, and never self-update npm.

### 11. pnpm adapter

- Detect `pnpm --version` from PATH or YAWPS Corepack shims; resolve source `path` or `corepack`.
- `PNPM_HOME` is a home directory (default `%LOCALAPPDATA%\pnpm`); the PATH entry is `pnpm bin -g` (normally `%LOCALAPPDATA%\pnpm\bin`). Use `pnpm bin -g` as authoritative and the default bin path only when the command is unavailable; never add `PNPM_HOME` itself to PATH. Store from `pnpm store path`; global config from `pnpm config list --json` primary with a default-path fallback (do not require `pnpm config get globalconfig`).
- Settings: shared user `.npmrc` curated keys (same masking/atomic rules as npm) plus read-only `pnpm config.yaml` entries from `pnpm config list --json`; scope badge `manager` for pnpm-specific config.
- Packages: `pnpm list -g --json`, `pnpm outdated -g --json` (exit `1` with valid JSON is data for both, even with stderr warnings), `pnpm add -g`, `pnpm update -g`, `pnpm remove -g`. Empty/unparseable stdout returns an error including stderr; valid JSON without expected keys is an empty package list. Repair/reinstall each affected package at its current version via `pnpm add -g <pkg>@<version>`; never claim or run `pnpm rebuild -g`.
- Cache: `pnpm store prune` and `pnpm store status` only; no cache verify action.
- PATH: `pnpm bin -g`; cleanup removes only YAWPS-owned entries.
- Drift: record Node ABI after successful global mutations.
- Build-script approval guidance via `pnpm approve-builds -g`; never approve automatically.
- Node authority: warn that `pnpm runtime` can install/switch Node outside YAWPS; YAWPS never calls `pnpm runtime`.

### 12. Yarn adapter

Detection uses `yarn --version` major.

Yarn Classic (1.x):

- `yarn global dir`, `yarn global bin`, `.yarnrc`, cache directory.
- Global packages from `yarn global list` and/or an offline scan of the Yarn global `node_modules` package.json files. Outdated checking is unsupported (`outdatedCheck: false`): do not require outdated counts or latest data, and show "use `yarn global upgrade`" guidance.
- Operations `yarn global add`, `yarn global upgrade`, `yarn global remove`; repair/reinstall at current version via `yarn global add <pkg>@<version>`; no rebuild command.
- `.yarnrc` is read-only; cache commands are `yarn cache clean` / `yarn cache dir` with no verify; PATH toggles `yarn global bin`.
- Drift records Node ABI after successful global mutations.

Yarn Modern (2+):

- No global packages; `globalPackages: false`, `projectLocalOnly: true`.
- `.yarnrc.yml` is read-only, represented as raw lines or best-effort top-level keys with no YAML dependency.
- Corepack provides Yarn versions/shims. Project `packageManager` pins affect user shells through Corepack shims, not YAWPS-invoked commands because YAWPS runs in a neutral temp directory.
- Global mutations/repair refuse with project-local guidance and `yarn dlx` suggestions; YAWPS never edits project files.
- Cache commands are `yarn cache clean` / `yarn config get cacheFolder` with no verify and never change project files.

### 13. Corepack lifecycle

- Resolve Corepack explicitly in order: bundled Node below 25 (`node_modules/corepack` or command shim), npm-prefix `corepack.cmd`/`corepack.js`, then `corepack --version` on PATH. `CorepackStatus.Source` is exactly `bundled`, `npm`, `path`, or `missing`; the npm-prefix case reports `npm`. Node 25+ may lack Corepack.
- `CorepackStatus.ManagedManagers` is populated by running the resolved Corepack as `corepack yarn --version` and `corepack pnpm --version` with `COREPACK_ENABLE_NETWORK=0`: success records `CorepackManagedManager{id, version, provisioned: true, available, source, reason}`; failure records `provisioned: false`. The offline probe is authoritative; `corepack.provisioned` state is advisory, so a state record without a successful probe reports `provisioned: false` with a re-provision reason. Passive status never provisions online; when shims are not enabled, a responding manager reports `available: false`, `source: "corepack-disabled"`, and the detected version. The UI distinguishes "Not provisioned" from "Unavailable" and offers an explicit Provision action (`PkgmanCorepackAction("set-version", manager, version)`, plus enable if the user has shims enabled). Offline status cannot know uncached installable versions; provisioning requires network and is user-initiated.
- `install` bootstraps Corepack through npm (`npm install -g corepack@latest`) when absent, then runs `corepack --version`; when Corepack is already resolved, it runs `corepack --version` to validate and returns status without reinstalling. No other side effects. This is an internal exception and never goes through the user package-install path.
- `enable` creates shims with `corepack enable --install-directory <baseDir>\tools\pkgman\shims`. The shims directory is the only new PATH entry Corepack adds; manager PATH toggles are separate.
- `set-version` installs the requested manager version with `corepack install -g yarn@<version>` / `pnpm@<version>` (combined form supported). After the install it runs a network-enabled `corepack <manager> --version` priming validation and then confirms the offline managed probe reports the manager `provisioned` before recording state; a failure in either step is an error and records nothing. `corepack install -g` alone does not make the manager available to YAWPS; `enable` must create shims, while passive status remains offline.
- `disable` runs `corepack disable --install-directory <baseDir>\tools\pkgman\shims` and removes the YAWPS shim PATH entry; `cache clean` runs `corepack cache clean`.
- `COREPACK_HOME` default `%LOCALAPPDATA%\node\corepack`; report it read-only.
- Surface Corepack/npm-global pnpm/Yarn conflicts; do not auto-remove.
- Project `packageManager` pins are honored by shims for user shells; YAWPS does not edit project files.

### 14. Manager status, state, and per-manager drift

State file `<baseDir>/tools/pkgman/state.json`:

```json
{
  "managers": {
    "npm": {"lastNodeAbi":"137","lastNodeVersion":"24.11.1","currentGlobalBinDir":"C:\\Users\\me\\AppData\\Roaming\\npm","ownedPathEntries":["C:\\Users\\me\\AppData\\Roaming\\npm","C:\\Users\\me\\AppData\\Roaming\\npm-old"],"dismissedAbi":""},
    "pnpm": {"lastNodeAbi":"137","lastNodeVersion":"24.11.1","currentGlobalBinDir":"C:\\Users\\me\\AppData\\Local\\pnpm\\bin","ownedPathEntries":["C:\\Users\\me\\AppData\\Local\\pnpm\\bin"],"dismissedAbi":""},
    "yarn": {"lastNodeAbi":"137","lastNodeVersion":"24.11.1","currentGlobalBinDir":"C:\\Users\\me\\AppData\\Local\\Yarn\\bin","ownedPathEntries":["C:\\Users\\me\\AppData\\Local\\Yarn\\bin"],"dismissedAbi":""}
  },
  "corepack": {"enabled":true,"shimsDir":"C:\\Users\\me\\.yawps\\tools\\pkgman\\shims","shimsOwned":true,"lastAction":"enable","lastVersion":"0.31.0","provisioned":{"yarn":"4.5.0","pnpm":"9.12.0"}}
}
```

- After successful npm/pnpm/Yarn Classic global mutations, record active Node ABI/version; Yarn Modern never records global drift.
- Drift is per manager: `lastNodeAbi` differs from active ABI and `dismissedAbi` is not the active ABI.
- Drift repair is manager-appropriate: npm runs `npm rebuild -g`; pnpm reinstalls each affected global package at its current version via `pnpm add -g <pkg>@<version>` (update path `pnpm update -g`); Yarn Classic reinstalls via `yarn global add <pkg>@<version>` (update path `yarn global upgrade`); Yarn Modern returns a clear project-local unsupported error.
- `currentGlobalBinDir` and `ownedPathEntries` record the current manager bin and every path YAWPS actually added (current or stale). `GlobalBinPathState` describes only the current `GlobalBinDir`: `absent` when no exact normalized match exists, `yawps-owned` when the exact current match is listed in `ownedPathEntries`, otherwise `pre-existing`. Normalization is case-insensitive, separator/trailing-slash normalized, and environment-variable expanded; YAWPS never associates historical or unrelated entries.
- `PackageManagerToolStatus.StalePathEntries` lists YAWPS-owned entries from state that are no longer any manager's `currentGlobalBinDir` and are still present in User `PATH`; there are no per-manager path lists in status.
- Cleanup for a selected manager removes its current `yawps-owned` entry plus its stale `ownedPathEntries` that remain in User `PATH`, removes YAWPS-owned Corepack shims when applicable, updates/clears the state entries, and preserves pre-existing/non-owned entries in `PackageManagerCleanupResult.PreservedPathEntries` (current manager bin plus Corepack shims where applicable).
- `corepack.provisioned` records YAWPS-provisioned manager versions, but the offline `COREPACK_ENABLE_NETWORK=0` probe is authoritative for `CorepackManagedManager.Provisioned`; a state record without a successful probe reports `provisioned: false` with a re-provision reason.
- Status is offline-tolerant: installed data remains readable; `outdatedCheck` is true only for npm/pnpm, so Yarn Classic/Modern omit outdated counts. `PkgmanCheckGlobalPackageUpdates` for those managers returns an empty list with no error and updates `PackageManagerStatus.OutdatedError` with "Outdated checks are not supported for <manager>; use <guidance>"; callers re-fetch `PkgmanGetStatus`, the CLI prints guidance from the refreshed status and exits `0`, and the GUI hides Check Updates.

### 15. Manager settings matrix and secret masking

| Manager | Editable | Read-only |
| --- | --- | --- |
| npm | curated user `.npmrc` keys | raw effective entries, global config, secrets |
| pnpm | curated shared user `.npmrc` keys | `pnpm config.yaml`, pnpm-specific effective entries |
| Yarn Classic | none | `.yarnrc`, cache, global config |
| Yarn Modern | none | `.yarnrc.yml`, project-local state |

- Scope badges: `env`, `user`, `global`, `default`, `manager`.
- Overrides: `hasOverride`, `overrideScope`, masked `overrideValue`; writes go only to editable files.
- Secrets: keys/values containing `_auth`, `_authToken`, `_password`, and credential-bearing registry URLs are masked in GUI/CLI/logs. Masked placeholders cannot be written back as real values.
- Editable `.npmrc` writes preserve comments, unknown lines, ordering, and use `.tmp` + rename atomic replacement. Read-only manager files are never written.
- `.yarnrc.yml` is represented read-only as raw lines or best-effort top-level keys; no YAML dependency is introduced.

### 16. Global package operations, presets, validation, mutex

- Validation: allow npm package specs (`name`, `@scope/name`, optional `@version`/range), reject whitespace, quotes, shell metacharacters, and leading `-`.
- Reserved package names: explicitly named install/update/remove/rebuild requests reject `npm`, `pnpm`, `yarn`, `yarnpkg`, and `corepack` case-insensitively, including scoped/version-suffixed forms, with an error directing users to Node/Corepack provisioning and exit `1`. A mixed-list remove processes non-reserved names and reports each reserved name in `skipped` as a `PackageManagerSkip` entry without rejecting the whole request. The Corepack bootstrap is an internal exception and never uses the user package-install path.
- Presets are manager-independent: `typescript`, `ts-node`, `eslint`, `prettier`, `nodemon`, `serve`, `tsx`, `vitest`.
- Commands:
  - npm: `npm install -g`, `npm update -g`, `npm rebuild -g`, `npm uninstall -g`
  - pnpm: `pnpm add -g`, `pnpm update -g`, `pnpm remove -g`; repair/reinstall at current version via `pnpm add -g <pkg>@<version>`, never `pnpm rebuild -g`
  - Yarn Classic: `yarn global add`, `yarn global upgrade`, `yarn global remove`; repair/reinstall via `yarn global add <pkg>@<version>`, no rebuild
  - Yarn Modern: no global command; refuse with project-local/`yarn dlx` guidance and no global repair
- Results include `managerId`, `action`, `succeeded`, `failed` (`{name,error}`), `skipped` (`[]PackageManagerSkip` with `name` + `code` + optional `detail`), captured output, and refreshed manager status.
- Package lists mark reserved entries (`reserved: true`, `removable: false`). Bulk update/rebuild/reinstall and `purgePackages` skip reserved packages, report them in `Skipped []PackageManagerSkip` with code `reserved-package`, and continue remaining operations.
- `PackageManagerSkip.Code` is typed: `reserved-package`, `manager-not-installed`, `unsupported-by-manager`, `dependency-unsatisfied`, `not-removable`, or `unknown`; `Detail` carries optional human context. CLI/GUI map codes to standard labels, and unknown codes fall back to `detail` or the raw code.
- A manager-scoped mutex serializes mutations; stdout/stderr drain before `Wait()`.

### 17. Manager PATH, cache, cleanup matrix

| Manager | PATH entry | Cache action | Cleanup |
| --- | --- | --- | --- |
| npm | effective prefix | `npm cache clean --force`, `npm cache verify` | remove YAWPS-owned prefix PATH, stale owned paths; opt-in cache/purge |
| pnpm | `pnpm bin -g` (not `PNPM_HOME`) | `pnpm store prune`, `pnpm store status` | remove YAWPS-owned global-bin PATH; opt-in store prune/purge |
| Yarn Classic | `yarn global bin` | `yarn cache clean`, `yarn cache dir` (no verify) | remove YAWPS-owned global-bin PATH; opt-in cache/purge |
| Yarn Modern | none | guidance only (project-local) | guidance only: no global PATH/package/cache/shim changes; message points to `yarn dlx` and the Corepack card/`PkgmanCorepackAction("disable")` |
| Corepack | `<baseDir>\tools\pkgman\shims` | `corepack cache clean` | remove YAWPS-owned Corepack shims unless `--keep-corepack-shims` |

- `PkgmanCleanCache` actions are `clean`, `verify`, `prune`, and `status`; `status` means "cache directory/status" for Yarn (Classic `yarn cache dir`, Modern `yarn config get cacheFolder`) and "store status" for pnpm (`pnpm store status`). The CLI exposes `dir` as an alias for the canonical `cache-status` action.
- `PkgmanCleanup` for Yarn Modern is guidance-only: it returns success with a message directing users to `yarn dlx` for one-off tools and to the Corepack card/`PkgmanCorepackAction("disable")` to remove shims, and performs no global PATH, package, cache, or shim change.
- `PackageManagerCleanupOptions` defaults: remove only the selected manager's current `yawps-owned` entry, its stale `ownedPathEntries` still in User `PATH`, and YAWPS-owned Corepack shims; pre-existing PATH entries are never removed by cleanup, only preserved and reported in `preservedPathEntries`. Cache clean and package purge are opt-in, and `KeepCorepackShims` preserves the shims. `purgePackages` skips reserved packages and reports them in `Skipped []PackageManagerSkip` with code `"reserved-package"`.
- `PkgmanToggleGlobalBinPath` disabling a YAWPS-owned entry removes it without force; disabling a non-owned/pre-existing entry returns a confirmation-required error unless `force: true`, in which case it removes the entry. CLI `path disable` prompts in TTYs and `--force` bypasses; GUI uses the Brutalist confirmation modal and passes `force: true`.
- `--keep-corepack-shims` applies only to `PkgmanCleanup`. `FullCleanup(false)` removes only YAWPS-owned manager PATH entries and YAWPS-owned Corepack shims, preserves pre-existing entries, and surfaces them through `CleanupResult.Warnings`; existing flags are unchanged. `PkgmanCleanup` exposes flat `preservedPathEntries` and `PkgmanGetStatus` exposes per-manager `globalBinPathState`. `FullCleanup(true)` must decouple owned PATH entries/shims before deleting `<baseDir>` and its state.

Runtime cleanup warnings:

- `runtime.CleanupResult` gains `Warnings []string` (`json:"warnings"`, non-nil/empty `[]`), leaving existing flags unchanged.
- Tools/engines may implement `CleanupWarner { CleanupWarnings() []string }`; `Registry.FullCleanup` appends warnings from registered tools/engines implementing it.
- `FullCleanup(false)` appends warnings such as `"preserved pre-existing PATH entry: <dir>"` for pkgman checks. `FullCleanup(true)` collects warning data before purge and still decouples owned entries/shims before deleting `<baseDir>`/state.
- The CLI prints warnings after cleanup; the GUI displays them after cleanup. Cleanup error/status flags remain unchanged.
- Never delete manager binaries, npm bundled with Node, Node versions, project files, or unrelated caches. Cleanup is idempotent.

### 18. Canonical DTOs

All slices non-nil; optional strings use `omitempty`; pointer fields are nullable.

```go
type PackageManagerCapabilities struct {
    BundledWithNode     bool   `json:"bundledWithNode"`
    GlobalPackages      bool   `json:"globalPackages"`
    ProjectLocalOnly    bool   `json:"projectLocalOnly"`
    SettingsMode        string `json:"settingsMode"`        // editable|shared|readonly|none
    CacheKind           string `json:"cacheKind"`           // npm-cache|pnpm-store|yarn-classic|yarn-modern|corepack-cache|none
    VersionProvisioning string `json:"versionProvisioning"` // bundled|corepack|external|none
    ManagesNode         bool   `json:"managesNode"`
    OutdatedCheck       bool   `json:"outdatedCheck"`
    CacheClean          bool   `json:"cacheClean"`
    CacheVerify         bool   `json:"cacheVerify"`
    CachePrune          bool   `json:"cachePrune"`
    CacheStatus         bool   `json:"cacheStatus"`
}

type PackageManagerDriftInfo struct {
    ManagerID          string `json:"managerId"`
    HasDrift           bool   `json:"hasDrift"`
    Dismissed          bool   `json:"dismissed"`
    LastNodeAbi        string `json:"lastNodeAbi"`
    CurrentNodeAbi     string `json:"currentNodeAbi"`
    LastNodeVersion    string `json:"lastNodeVersion"`
    CurrentNodeVersion string `json:"currentNodeVersion"`
    AffectedPackages   int    `json:"affectedPackages"`
    Message            string `json:"message"`
}

type PackageManagerStatus struct {
    ID              string                     `json:"id"` // npm|pnpm|yarn
    DisplayName     string                     `json:"displayName"`
    Variant         string                     `json:"variant"` // npm|pnpm|yarn-classic|yarn-modern|missing
    Available       bool                       `json:"available"`
    Version         string                     `json:"version"`
    Source          string                     `json:"source"` // bundled|path|corepack|corepack-disabled|missing
    ExecutablePath  string                     `json:"executablePath"`
    ShadowedPaths   []string                   `json:"shadowedPaths"`
    ConflictMessage string                     `json:"conflictMessage,omitempty"`
    Capabilities    PackageManagerCapabilities `json:"capabilities"`
    Prefix          string                     `json:"prefix,omitempty"`
    PrefixSource    string                     `json:"prefixSource,omitempty"` // env|user|default
    Home            string                     `json:"home,omitempty"`
    ConfigPaths     []string                   `json:"configPaths"`
    GlobalBinDir    string                     `json:"globalBinDir"`
    IsGlobalBinInPath bool                     `json:"isGlobalBinInPath"`
    GlobalBinPathState string                  `json:"globalBinPathState"` // absent|yawps-owned|pre-existing
    CacheDir        string                     `json:"cacheDir"`
    PackagesCount   int                        `json:"packagesCount"`
    OutdatedCount   int                        `json:"outdatedCount"`
    OutdatedError   string                     `json:"outdatedError,omitempty"`
    Drift           *PackageManagerDriftInfo   `json:"drift"` // null when none
    Notes           []string                   `json:"notes"`
}

type CorepackManagedManager struct {
    ID          string `json:"id"` // yarn|pnpm
    Version     string `json:"version"`
    Provisioned bool   `json:"provisioned"` // Corepack can resolve the version offline
    Available   bool   `json:"available"`   // YAWPS shims/executable are active
    Source      string `json:"source"`      // corepack|corepack-disabled|missing
    Reason      string `json:"reason,omitempty"`
}

type CorepackStatus struct {
    Available           bool                     `json:"available"`
    Version             string                   `json:"version"`
    Source              string                   `json:"source"` // bundled|npm|path|missing
    CorepackHome        string                   `json:"corepackHome"`
    ShimsDir            string                   `json:"shimsDir"`
    IsShimsInPath       bool                     `json:"isShimsInPath"`
    Enabled             bool                     `json:"enabled"`
    ManagedManagers     []CorepackManagedManager `json:"managedManagers"`
    LastAction          string                   `json:"lastAction,omitempty"`
    ConflictMessage     string                   `json:"conflictMessage,omitempty"`
    Notes               []string                 `json:"notes"`
}

type PackageManagerToolStatus struct {
    DependencySatisfied bool                   `json:"dependencySatisfied"`
    DependencyMessage   string                 `json:"dependencyMessage"`
    NodeVersion         string                 `json:"nodeVersion"`
    NodeAbi             string                 `json:"nodeAbi"`
    NodeEnabled         bool                   `json:"nodeEnabled"`
    NodeCurrentLink     string                 `json:"nodeCurrentLink"`
    Managers            []PackageManagerStatus `json:"managers"`
    Corepack            CorepackStatus         `json:"corepack"`
    Conflicts           []string               `json:"conflicts"`
    StalePathEntries    []string               `json:"stalePathEntries"`
}

type PackageManagerSettingEntry struct {
    Key           string   `json:"key"`
    Value         string   `json:"value"` // masked for secrets
    MaskedValue   string   `json:"maskedValue,omitempty"`
    Scope         string   `json:"scope"` // env|user|global|default|manager
    IsCurated     bool     `json:"isCurated"`
    ReadOnly      bool     `json:"readOnly"`
    IsSecret      bool     `json:"isSecret"`
    HasOverride   bool     `json:"hasOverride"`
    OverrideScope string   `json:"overrideScope,omitempty"`
    OverrideValue string   `json:"overrideValue,omitempty"`
    Description   string   `json:"description,omitempty"`
    Presets       []string `json:"presets"`
}

type PackageManagerSettingsSnapshot struct {
    DependencySatisfied bool                         `json:"dependencySatisfied"`
    DependencyMessage   string                       `json:"dependencyMessage"`
    ManagerID           string                       `json:"managerId"`
    Variant             string                       `json:"variant"`
    SettingsMode        string                       `json:"settingsMode"`
    ConfigPaths         []string                     `json:"configPaths"`
    Curated             []PackageManagerSettingEntry `json:"curated"`
    Entries             []PackageManagerSettingEntry `json:"entries"`
    HasSecrets          bool                         `json:"hasSecrets"`
    Notes               []string                     `json:"notes"`
}

type GlobalPackage struct {
    Name             string   `json:"name"`
    Version          string   `json:"version"`
    Latest           string   `json:"latest,omitempty"`
    Description      string   `json:"description,omitempty"`
    Homepage         string   `json:"homepage,omitempty"`
    License          string   `json:"license,omitempty"`
    Binaries         []string `json:"binaries"`
    EnginesNode      string   `json:"enginesNode,omitempty"`
    EngineCompatible bool     `json:"engineCompatible"`
    IsOutdated       bool     `json:"isOutdated"`
    IsPreset         bool     `json:"isPreset"`
    Reserved         bool     `json:"reserved"`
    Removable        bool     `json:"removable"`
    Path             string   `json:"path,omitempty"`
}

type PackageManagerOpFailure struct {
    Name  string `json:"name"`
    Error string `json:"error"`
}

type PackageManagerSkip struct {
    Name   string `json:"name"`
    Code   string `json:"code"`   // reserved-package|manager-not-installed|unsupported-by-manager|dependency-unsatisfied|not-removable|unknown
    Detail string `json:"detail,omitempty"`
}

type PackageManagerOperationResult struct {
    ManagerID string                       `json:"managerId"`
    Action    string                       `json:"action"` // install|update|rebuild|reinstall|remove|cache-clean|cache-verify|cache-prune|cache-status|cleanup (cache-dir is a CLI alias for cache-status)
    Success   bool                         `json:"success"`
    Output    string                       `json:"output"`
    Error     string                       `json:"error,omitempty"`
    Succeeded []string                     `json:"succeeded"`
    Failed    []PackageManagerOpFailure    `json:"failed"`
    Skipped   []PackageManagerSkip         `json:"skipped"`
    Snapshot  *PackageManagerStatus        `json:"snapshot"`
    Notes     []string                     `json:"notes"`
}

type PackageManagerCleanupOptions struct {
    ManagerID          string `json:"managerId"`
    KeepPath           bool   `json:"keepPath"`
    CleanCache         bool   `json:"cleanCache"`
    PurgePackages      bool   `json:"purgePackages"`
    KeepCorepackShims  bool   `json:"keepCorepackShims"`
}

type PackageManagerCleanupResult struct {
    ManagerID           string   `json:"managerId"`
    Success             bool     `json:"success"`
    PathRemoved         bool     `json:"pathRemoved"`
    StalePathRemoved    bool     `json:"stalePathRemoved"`
    PreservedPathEntries []string `json:"preservedPathEntries"`
    CacheCleaned        bool     `json:"cacheCleaned"`
    PackagesPurged      bool     `json:"packagesPurged"`
    CorepackShimsRemoved bool    `json:"corepackShimsRemoved"`
    Skipped             []PackageManagerSkip `json:"skipped"`
    DeletedPaths        []string `json:"deletedPaths"`
    Message             string   `json:"message"`
}
```

`OutdatedError` and per-manager `Drift` are nullable/omittable as shown. `PackageManagerToolStatus.Managers` is always ordered `npm`, `pnpm`, `yarn`. State uses the internal shape above and is not part of `config.json`.

`runtime.CleanupResult` additionally exposes `Warnings []string` (`json:"warnings"`, non-nil/empty `[]`) while keeping `BaseDirDeleted`, `PathRemoved`, `JunctionRemoved`, and `EnvVarsRemoved` unchanged. Optional `CleanupWarner { CleanupWarnings() []string }` lets tools/engines supply warnings to `Registry.FullCleanup`; generated `models.ts` includes `CleanupResult.Warnings`.

### 19. RPC surface and wiring

Node uses existing generic engine RPCs (`EngineGetState`, `EngineFetchReleases`, `EngineInstall`, `EngineSwitch`, `EngineCheckUpdates`, `EngineUpdate`, `EngineUninstall`, `EngineSetEnabled`, `EngineFixPath`, `EngineRemovePath`) with `engineId: "node"`. `app.go` copies `meta` from the `EngineInstall` payload.

Add 15 pkgman RPCs:

| RPC | Parameters | Returns |
| --- | --- | --- |
| `PkgmanGetStatus` | none | `*PackageManagerToolStatus` |
| `PkgmanGetSettings` | `managerId` | `*PackageManagerSettingsSnapshot` |
| `PkgmanSetSettings` | `{ managerId, updates }` | `*PackageManagerSettingsSnapshot` |
| `PkgmanUnsetSettings` | `{ managerId, keys }` | `*PackageManagerSettingsSnapshot` |
| `PkgmanGetGlobalPackages` | `managerId` | `[]GlobalPackage` |
| `PkgmanCheckGlobalPackageUpdates` | `managerId` | `[]GlobalPackage` |
| `PkgmanInstallGlobalPackage` | `{ managerId, packageName, version }` | `*PackageManagerOperationResult` |
| `PkgmanUpdateGlobalPackages` | `{ managerId, names, all }` | `*PackageManagerOperationResult` |
| `PkgmanRebuildGlobalPackages` | `{ managerId, names }` | `*PackageManagerOperationResult` |
| `PkgmanRemoveGlobalPackages` | `{ managerId, packageNames }` | `*PackageManagerOperationResult` |
| `PkgmanToggleGlobalBinPath` | `{ managerId, enable, force }` | `bool` |
| `PkgmanCleanCache` | `{ managerId, action }` where action is `clean`, `verify`, `prune`, or `status` | `*PackageManagerOperationResult` |
| `PkgmanDismissDrift` | `managerId` | `*PackageManagerStatus` |
| `PkgmanCleanup` | `PackageManagerCleanupOptions` | `*PackageManagerCleanupResult` |
| `PkgmanCorepackAction` | `{ action, manager, version }` | `*CorepackStatus` |

Corepack actions: `install` (bootstrap Corepack), `enable`, `disable`, `set-version`, `cache-clean`, `status`.

`PkgmanRebuildGlobalPackages` means `npm rebuild -g` for npm, reinstall-at-current-version (`pnpm add -g <pkg>@<version>`) for pnpm, reinstall via `yarn global add <pkg>@<version>` for Yarn Classic, and an explicit unsupported project-local error for Yarn Modern. `PkgmanCleanCache` actions map to the manager capability matrix and unsupported combinations return a descriptive error.

Wiring:

- `main.go`: create/register the Node engine, then `pkgman.NewTool(reg)`, then register pkgman.
- `app.go`: add `nodeEng` and `pkgmanTool` to `App`, extend `NewApp`, add the 15 methods, and emit logs through `emitToolLog(managerID, line)` for npm/pnpm/yarn/corepack.
- `pkg/cli/cli.go`: extend `cli.Run`/`NewRunner` with Node and pkgman dependencies; add `node`, `npm`, `pnpm`, `yarn`, `corepack`, `pkgman` dispatch.
- `src/gui/renderer/bridge.js`: add the 15 `pkgman*` methods. No new event subscriptions.
- Generated `wailsjs/`: regenerate `App.js`, `App.d.ts`, `models.ts`; include `Meta` on `runtime.ReleaseInfo`/`VersionInfo`, manager DTOs, and generate no npm-only RPC/DTO surface.
- `src/gui/preload.js` and `src/gui/main.js` are retired with Electron and remain absent/unchanged; the shared SPA talks only to Wails via `bridge.js` and the generated bindings.

### 20. Events

- Node install/update: existing `install-progress`/`update-progress` with `{ engineId: "node", stage, percent, message, receivedBytes, totalBytes }`.
- npm/pnpm/Yarn/Corepack: existing `tool-log` with `{ toolId, text }` where `toolId` is `npm`, `pnpm`, `yarn`, or `corepack`.
- No new event channels. Cross-manager log isolation is enforced by `toolId`.

### 21. GUI design

- `ENGINE_METADATA.node` remains lifecycle-only. The dynamic sidebar renders `TOOLS -> Node Package Managers` from the registered `pkgman` tool with `data-view="tool:pkgman"`.
- New `#view-tool-pkgman`: `#pkgman-status-card` (Node dependency/ABI, manager summary), `#pkgman-manager-selector` (npm/pnpm/Yarn with availability/variant/source), `#pkgman-conflict-banner`, `#pkgman-drift-banner`, `#pkgman-sub-tabs-bar`, panes `#pkgman-tab-packages`, `#pkgman-tab-settings`, `#pkgman-tab-environment`, `#pkgman-corepack-card`, `#pkgman-yarn-modern-notice`, `#pkgman-console-drawer`, and `#modal-pkgman-cleanup`.
- Packages pane: manager-independent preset chips (`typescript`, `ts-node`, `eslint`, `prettier`, `nodemon`, `serve`, `tsx`, `vitest`), package input (`install` verb), reserved-name rejection with Node/Corepack provisioning guidance, status badges, `engines.node` badges, Check Updates only where `outdatedCheck` is true, Update All, and a capability-driven repair action: `Rebuild All` for npm, `Reinstall All` for pnpm/Yarn Classic, and no global repair for Yarn Modern. Reserved packages remain visible but are not selectable for update/remove; bulk select excludes them; multi-select removal uses `#modal-confirm`.
- Settings pane: npm curated editable + raw read-only; pnpm shared `.npmrc` curated + read-only `config.yaml`; Yarn Classic/Modern read-only configs; scope/override badges; masked secrets; never prefill raw secrets.
- Environment & Cache pane: manager paths, global bin/PATH toggle with ownership confirmation, capability-driven cache actions, stale PATH warnings, pnpm store/build approval notes, Yarn Modern project-local notice, Corepack card, and cleanup.
- Corepack card: shows `provisioned`, `available`, `source`, and `reason` per managed manager, `COREPACK_HOME`, shims dir/PATH state, enabled state, and conflicts; distinguishes "Not provisioned" from "Unavailable" and offers an explicit Provision action that calls `PkgmanCorepackAction("set-version", manager, version)` (plus enable shims if the user has shims enabled), alongside `install` (bootstrap/validate), `enable`, `disable`, and cache clean.
- Console drawer opens for npm/pnpm/yarn/corepack and filters `data.toolId` to the active manager or Corepack; no leakage into Composer/Go Tools.
- Drift banner per manager: `Rebuild All` for npm, `Reinstall All` for pnpm/Yarn Classic, `Update All` where supported, and no global repair for Yarn Modern.
- Cleanup modal defaults: remove YAWPS-owned manager PATH entries and YAWPS-owned Corepack shims; includes a `Keep Corepack Shims` checkbox, cache/purge opt-ins, and confirmation; pre-existing PATH entries are never removed by cleanup and are reported as preserved. After cleanup the GUI displays `CleanupResult.Warnings`.
- Every dynamic value uses `escapeHtml()`; external links limited to validated http/https; no external CDNs.

### 22. CLI design

- `yawps node ...`: unchanged lifecycle surface.
- `yawps npm ...`: the npm adapter commands specified here (`status`, `packages [--outdated]`, `install`, `update`, `rebuild`, `remove`, `settings`, `path`, `cache [clean|verify]`, `cleanup`).
- `yawps pnpm ...`: `status`, `packages [--outdated]`, `install`, `update`, `reinstall`, `remove`, `settings`, `path`, `cache [prune|status]`, `cleanup`; repair uses reinstall at current version, not `pnpm rebuild`.
- `yawps yarn ...`: `status`, `packages`, `install`, `update`, `reinstall`, `remove`, `settings`, `path`, `cache [clean|dir]`, `cleanup`; `dir` is the CLI alias for the canonical `cache-status` action; Classic runs global operations with read-only config and no outdated check, Modern refuses global mutations with project-local/`yarn dlx` guidance.
- `yawps corepack ...`: `status`, `install` (bootstrap Corepack), `enable`, `disable`, `set-version <manager>@<version>`, `cache clean`.
- `yawps pkgman status`: unified manager, Corepack, and conflict summary.
- `<manager> cleanup` supports `--keep-path`, `--keep-corepack-shims`, `--clean-cache`, and `--purge-packages`, never removes pre-existing/non-owned PATH entries, reports them as preserved, and prints `CleanupResult.Warnings`. `<manager> path disable` prompts in TTYs; `--force` bypasses; non-TTY without `--force` refuses with a confirmation-required error and exit `1`.
- Read-only status commands (`pkgman status`, `<manager> status`, `corepack status`) exit `0` with `dependencySatisfied: false` and degraded/unavailable output on a fresh runner. Exit `1` is reserved for mutations, invalid flags, missing required arguments, and actual operation failures. Install verb is `install` for all managers; reserved names are rejected; help documents all groups.

### 23. Security and robustness

- Mask `_auth`, `_authToken`, `_password`, and credential URLs in GUI, CLI, logs, and status payloads; reject masked placeholders as real writes.
- Reject reserved package names (`npm`, `pnpm`, `yarn`, `yarnpkg`, `corepack`) in all user-facing global mutations, including scoped/version-suffixed forms, and direct users to Node/Corepack provisioning. Corepack bootstrap remains an internal path.
- Editable `.npmrc` writes preserve comments/unknown lines and use atomic temp+rename; read-only manager files are never written.
- All manager/Corepack subprocesses use hidden consoles, neutral temp `cmd.Dir`, merged env, and manager-scoped mutexes.
- Corepack bootstrap/version installs go through npm/Corepack only; never direct pnpm/Yarn installs; never npm self-update.
- PATH edits preserve `REG_EXPAND_SZ`, dedupe, and broadcast `WM_SETTINGCHANGE`; only YAWPS-owned entries are recorded in state, and only the YAWPS shims dir is added for Corepack.
- Cleanup and `FullCleanup(false)` remove only YAWPS-owned PATH entries/shims; pre-existing entries are preserved, `PkgmanGetStatus` exposes `globalBinPathState`, `PkgmanCleanup` exposes flat `preservedPathEntries`, and `FullCleanup` surfaces `CleanupResult.Warnings`. `PkgmanCleanup` honors `--keep-corepack-shims` / `KeepCorepackShims`, while `FullCleanup` always removes YAWPS-owned shims. Explicit `path disable` warns and does not mutate a pre-existing entry without confirmation or a force flag.
- Conflicts are surfaced (resolved executable, source, shadowed paths), never auto-removed.
- Offline behavior: read-only status/list/settings degrade to descriptive degraded output with exit `0`; installs/bootstrap/outdated checks report errors; Yarn Classic outdated is unsupported and guides `yarn global upgrade`.
- File locks yield close-process hints; project files are never edited.

### 24. Testing strategy

Go unit tests:

- `pkg/engines/nodejs`: unchanged lifecycle coverage.
- `pkg/tools/pkgman`: manager registry/capability matrix, npm/pnpm/Yarn detection, reserved-name rejection, manager-independent presets, npm prefix/settings/packages/PATH/drift, pnpm PNPM_HOME vs `pnpm bin -g`/store/config/runtime warning/build approvals, Yarn Classic global ops/read-only config/outdated unsupported/cache, Yarn Modern refusal/read-only, Corepack explicit resolver/install/enable/disable with install-directory/set-version/corepack-disabled/cache/conflicts, state/atomicity/currentGlobalBinDir/ownedPathEntries/corepack.provisioned, per-manager drift repair semantics, read-only status exit `0`, outdated/list exit-code-1-as-data, Yarn Classic degradation, cache capability matrix, settings masking, cleanup ownership/idempotence/keep-corepack-shims/warnings, reserved bulk skips, no manager binary deletion, no project edits.
- `pkg/cli`: npm/pnpm/yarn/corepack/pkgman parsing, reserved names, Yarn Modern refusal, Yarn Classic outdated guidance, read-only status exit `0`, mutation/exit codes, `path disable --force`, `cleanup --keep-corepack-shims`, help.
- `pkg/runtime`/`pkg/platform`: `Meta`, config defaults, state paths, hidden helpers.

Renderer tests:

- Node capability gating/meta badges; pkgman view/manager selector; npm/pnpm/Yarn panes; manager-independent presets and reserved-name guard; Yarn Modern notice; Corepack card and enable prompt; per-manager drift labels/conflict/cleanup/keep-shims checkbox; PATH ownership confirmation; outdated only where supported; escaping; `toolId` isolation for npm/pnpm/yarn/corepack.

Exact checks:

```
GOOS=windows GOARCH=amd64 go vet ./...
GOOS=windows GOARCH=amd64 go test ./...
node --check src/gui/renderer/app.js
node --check src/gui/renderer/bridge.js
node --check src/gui/renderer/wailsjs/go/main/App.js
node --check test/renderer.test.js
npm test
openspec validate --all --strict
```

Windows smoke: Node install/switch; `yawps pkgman status`; npm/pnpm/Yarn status/packages/install; Yarn Classic outdated guidance and Yarn Modern refusal; Corepack status/install/enable/set-version/disable/cache clean; manager conflict warning; PATH ownership/cleanup defaults and `--keep-corepack-shims`; zero-UAC PATH/junction checks.

### 25. Risks / Trade-offs

- **Corepack absence on Node 25+** → explicit resolver (bundled Node <25, npm-prefix `corepack.cmd`/`.js`, PATH), install bootstrap, and clear failure reporting.
- **Yarn Classic/Modern split** → major-version detection, separate capability matrices, Yarn Classic outdated unsupported, and mutation refusal for Modern.
- **pnpm `PNPM_HOME`/store variability** → `PNPM_HOME` is a home directory; use `pnpm bin -g` for PATH, `pnpm store path` for the store, and `pnpm config list` JSON with default fallback.
- **Build-script approvals** → surface `pnpm approve-builds -g` guidance; never approve automatically.
- **Shim conflicts** → report resolved source/shadowed paths; never auto-remove.
- **pnpm runtime can manage Node** → warn and never invoke `pnpm runtime`; YAWPS Node switching remains authoritative.
- **Manager detection/version differences** → capability-driven adapters, explicit `available: false`/`source: missing|corepack-disabled`, and read-only status exit `0`.
- **Reserved manager packages** → reject `npm`/`pnpm`/`yarn`/`yarnpkg`/`corepack` in user package flows and route users to Node/Corepack provisioning.
- **Cache command differences** → capability flags select `clean`/`verify`/`prune`/`status`; unsupported combinations fail with guidance.
- **PATH ownership** → track only YAWPS-added entries; preserve and report pre-existing manager paths, and gate non-owned removal behind confirmation/force.
- **`.npmrc`/manager secrets** → mask everywhere, reject placeholder writes, atomic preserve-only edits.
- **Global packages shared across Node versions** → per-manager ABI drift with manager-appropriate repair (`npm rebuild -g`, pnpm/Yarn Classic reinstall at current version) and no automatic package mutation.
- **No new Go dependencies** → hand-rolled semver-range checks, JSON parsing, and process execution.

### 26. Migration and rollout

- Additive: register Node + `pkgman`, add `tools.pkgman` config default, leave existing PHP/Go/Composer and npm-global state in place. The earlier npm-only draft was never implemented, so there is no npm tool/page/data to migrate.
- No data migration: pkgman state starts empty; existing npm/pnpm/Yarn/Corepack paths are read in place; YAWPS never relocates manager data.
- Regenerate Wails bindings, update README/TODO, renderer tests, and CI smoke steps.
- Rollback: unregister Node/pkgman, remove the new config default and RPCs, leave Node versions, manager binaries, and `tools/pkgman` state on disk; PHP/Go/Composer behavior is unaffected.

### 27. Out of scope

- Bun (future engine), vlt/aube/upm (emerging managers), direct pnpm/Yarn installation via npm global, npm self-update, project-local `node_modules` management, editing project `package.json`/`.yarnrc.yml`/lockfiles, and Electron work.

### 28. Open Questions

None. Remaining choices (exact curated key descriptions, package preset ordering, badge styling) can be answered during implementation without changing the specs or architecture.
