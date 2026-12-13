# Spec Delta

## MODIFIED Requirements

### Requirement: Native Go CLI Entrypoint and Workspace Status

The CLI SHALL run exclusively via the compiled Go binary `yawps.exe`, expose `yawps status` for aggregate engine/tool inspection across all registered engines (`PHP`, `Go`, `Node`) and tools (`Composer`, `Node Package Managers`), and reject removed bare PHP commands with explicit `yawps php <command>` guidance and non-zero exit status `1`.

#### Scenario: Aggregate Workspace Status Command

- **WHEN** a user runs `yawps status` on Windows 10+
- **THEN** the CLI prints Windows OS compatibility, legacy migration status if blocked, each registered engine (`php`, `go`, and `node`: enabled state, active version, installed count, PATH status), and each registered tool (`Composer` and `pkgman`/`Node Package Managers`: installed status, version, parent dependency state), exiting `0`

#### Scenario: Legacy Bare PHP Command Rejected With Migration Hint

- **WHEN** a user runs a removed bare PHP command such as `yawps install 8.3`, `yawps list`, `yawps use 8.3`, or `yawps ext list`
- **THEN** the CLI prints an error stating bare PHP commands were removed and instructing the user to run `yawps php <command>` (e.g. `yawps php install 8.3`) and exits with code `1`

### Requirement: Help and Version Commands

The Go CLI SHALL print multi-engine usage documentation (`YAWPS - YAWPS Ain't a Windows PHP-only Switcher`) covering workspace, `php`, `go`, `node`, `npm`, `pnpm`, `yarn`, `corepack`, `pkgman`, and `composer` commands and report `0.2.0` version information.

#### Scenario: Version Smoke Check

- **WHEN** `yawps.exe --version` (`version`, `-v`, `-V`) or `yawps.exe --help` (`help`, `-h`) runs on Windows 10+
- **THEN** `--version` prints `YAWPS v0.2.0 (YAWPS Ain't a Windows PHP-only Switcher)` and `--help` documents `status`, `php ...`, `go ...`, `node ...`, `npm ...`, `pnpm ...`, `yarn ...`, `corepack ...`, `pkgman status`, `composer ...`, `cleanup`, and `gui`, both exiting `0`

## ADDED Requirements

### Requirement: Node Engine CLI Subcommands

The CLI SHALL provide engine-scoped `yawps node` subcommands (`list`/`ls`, `list-remote`, `install`, `use`, `current`, `update`, `enable`, `disable`, `env`, `cache clean`, `uninstall`/`remove`/`rm`) with `--channel lts|current|all`, `--prerelease`, `--arch x64|arm64|x86`, `--no-use`, `--clean-cache`, `--no-switch`, and `-y`/`--yes`/`--force` flags, exiting `1` on errors.

#### Scenario: List Remote Node Releases With Channel, Architecture and Pre-Release Filters

- **WHEN** a user runs `yawps node list-remote [--channel lts|current|all] [--prerelease] [--arch x64|arm64|x86] [--limit N]`
- **THEN** the CLI lists matching Node releases with LTS codename or Current labeling, bundled npm and ABI metadata, `[installed]` markers, and respects `--limit` while hiding pre-releases unless `--prerelease` is supplied

#### Scenario: Install, Switch and Inspect Active Node

- **WHEN** a user runs `yawps node install 24 --arch x64`, followed by `yawps node use 24` and `yawps node current`
- **THEN** install downloads and verifies Node `24.x`, switches `engines/node/current` unless `--no-use`, `use` switches to the requested installed version, and `current` prints the junction target and executes `node --version` (or guides installation when none is active)

#### Scenario: Update, Enable, Disable and Uninstall Node

- **WHEN** a user runs `yawps node update [version]`, `yawps node enable`, `yawps node disable`, or `yawps node uninstall <version> [--clean-cache] [--no-switch] [-y]`
- **THEN** update stays within the installed major, enable/disable toggles the junction and root PATH without deleting versions, and uninstall prompts in interactive TTYs unless `-y`/`--yes`/`--force` and falls back to another installed version unless `--no-switch`

#### Scenario: Node Environment, Cache and Usage Diagnostics

- **WHEN** a user runs `yawps node env [check|fix|remove]`, `yawps node cache clean [version]`, or omits a required version argument
- **THEN** `env check` shows the junction, root PATH entry, `node.exe` precedence, and optional read-only `NODE_OPTIONS`/`NPM_CONFIG_PREFIX`, `fix`/`remove` wire or remove PATH and junction, `cache clean` deletes matching archives, and missing arguments print usage to stderr and exit `1`

#### Scenario: Node Help Documents the Command Group

- **WHEN** a user runs `yawps --help` or `yawps node`
- **THEN** the Node command group, flags, and examples are documented without displacing the existing PHP, Go, package-manager, Composer, cleanup, or GUI help sections

### Requirement: Node Package Manager CLI Subcommands

The CLI SHALL provide manager-scoped `yawps npm`, `yawps pnpm`, and `yawps yarn` groups plus `yawps pkgman status`, with `status`, `packages`, `install`, `update`, `rebuild` (npm), `reinstall` (pnpm/Yarn Classic), `remove`, `settings`, `path`, `cache`, and `cleanup` where supported. Read-only status commands exit `0` with degraded output; mutations, invalid flags, missing arguments, and operation failures exit `1`.

#### Scenario: npm Commands Implement the Specified Surface

- **WHEN** a user runs `yawps npm status`, `packages [--outdated]`, `install <pkg>[@version]`, `update [pkg...]`, `rebuild [pkg...]`, `remove <pkg...>`, `settings`, `path`, `cache [clean|verify]`, or `cleanup`
- **THEN** the commands delegate to the npm adapter with its effective prefix, curated `.npmrc`, `npm ls -g --json --depth=0`, `npm outdated -g --json` (exit `1` treated as data), global packages, cache, PATH, drift, and safe cleanup behavior

#### Scenario: pnpm Commands Use PNPM_HOME, Global Bin and Store

- **WHEN** a user runs `yawps pnpm status`, `packages [--outdated]`, `install <pkg>[@version]`, `update [pkg...]`, `reinstall [pkg...]`, `remove <pkg...>`, `settings`, `path`, `cache [prune|status]`, or `cleanup`
- **THEN** the commands delegate to the pnpm adapter, report `PNPM_HOME` as a home directory and `pnpm bin -g` as the PATH entry, use `pnpm list -g --json`/`pnpm outdated -g --json` (exit `1` treated as data), reinstall via `pnpm add -g <pkg>@<version>`, show read-only `config.yaml` from `pnpm config list --json`, shared `.npmrc` keys, build-approval guidance, and the `pnpm runtime` warning

#### Scenario: Yarn Command Adapts to Classic or Modern

- **WHEN** a user runs `yawps yarn status`, `packages`, `install`, `update`, `reinstall`, `remove`, `settings`, `path`, `cache [clean|dir]`, or `cleanup` with Yarn Classic versus Yarn Modern installed
- **THEN** Classic lists via `yarn global list`/offline scan, performs global add/upgrade/reinstall/remove, reports read-only `.yarnrc` and cache/PATH support, and shows `yarn global upgrade` because outdated is unsupported, while Modern reports project-local-only status, refuses global mutations/repair with `yarn dlx` guidance, and treats cleanup as guidance-only with no PATH/package/cache/shim changes

#### Scenario: Missing Manager Status Reports Unavailable Without Failing

- **WHEN** a user runs `yawps pnpm status` or `yawps yarn status` for a manager that is not installed
- **THEN** the CLI prints `available: false` with installation/Corepack guidance and exits `0`, while mutation commands for that manager exit `1` with the same guidance

#### Scenario: Reserved Package Names Are Rejected

- **WHEN** a user attempts to install, update, rebuild, reinstall, or remove `npm`, `pnpm`, `yarn`, `yarnpkg`, or `corepack`, including scoped/version-suffixed forms
- **THEN** the CLI rejects the request case-insensitively with Node/Corepack provisioning guidance, spawns no manager process, and exits `1`

#### Scenario: Bulk Operations Skip Reserved Packages

- **WHEN** update-all, reinstall/rebuild-all, or `cleanup --purge-packages` runs and the installed package set includes a reserved package
- **THEN** the CLI skips each reserved package, prints it in the skipped list as `name — <code label>` (for example `corepack — reserved package`) with the reserved-name/Node-Corepack guidance, and continues the remaining operations; a mixed removal list processes non-reserved names and skips reserved names, while a named update/remove request containing only reserved names exits `1`

#### Scenario: Unsupported Outdated Checks Return Guidance and Exit Zero

- **WHEN** a user runs `packages --outdated` for Yarn Classic or Yarn Modern (`outdatedCheck: false`)
- **THEN** the CLI prints the manager's guidance (`yarn global upgrade` or project-local/`yarn dlx`) from the refreshed `PkgmanGetStatus`, reports no outdated data, and exits `0` because the read-only check is unsupported rather than failed

#### Scenario: Manager Settings Commands Mask Secrets

- **WHEN** a user runs `<manager> settings [list|get <key>|set <key> <value>|unset <key...>]`
- **THEN** the CLI prints curated and raw entries with scope badges, masks secrets, writes editable npm/shared `.npmrc` keys atomically, shows pnpm `config.yaml`/Yarn configs read-only, and exits `1` for protected or invalid round-trips

#### Scenario: Manager PATH and Cache Commands Respect Capabilities

- **WHEN** a user runs `<manager> path [status|enable|disable]` or `<manager> cache [clean|verify|prune|status|dir]`
- **THEN** PATH commands report ownership/toggle the manager's global bin; disabling a YAWPS-owned entry removes it, while a non-owned entry prompts in TTYs, bypasses with `--force`, or refuses in non-TTYs without `--force` and exits `1`; cache commands run only capability-supported operations, `dir` is the CLI alias for `cache-status`, and unsupported combinations exit `1` with guidance

#### Scenario: Manager Cleanup Flags and Defaults

- **WHEN** a user runs `<manager> cleanup [--keep-path] [--keep-corepack-shims] [--clean-cache] [--purge-packages] [-y|--yes|--force]`
- **THEN** cleanup removes only YAWPS-owned manager global-bin PATH entries (current plus stale owned entries) and YAWPS-owned Corepack shims, never removes pre-existing PATH entries (reports them as preserved), and preserves packages, caches, and manager binaries; opt-in flags perform cache cleaning or package purging; `--keep-corepack-shims` preserves the shims; confirmation is required in interactive TTYs unless bypassed
- **AND** `yawps cleanup` (`FullCleanup`) always removes YAWPS-owned PATH entries/shims before deleting `<baseDir>` and does not honor `--keep-corepack-shims`
- **AND** `--purge-packages` reports reserved packages in `Skipped` with code `reserved-package`
- **AND** `FullCleanup` warnings are printed after cleanup
- **AND** `yawps yarn cleanup` for Yarn Modern is guidance-only: it prints `yarn dlx`/Corepack-disable guidance and exits `0` without changing PATH, packages, cache, or shims

#### Scenario: Package Managers Refuse Mutations When Node Is Missing

- **WHEN** a user runs a manager mutation while Node is disabled or has no active version
- **THEN** the CLI prints the dependency error, performs no manager mutation, and exits `1`

#### Scenario: Read-Only Status Exits Zero on a Fresh Runner

- **WHEN** a user runs `yawps pkgman status`, `<manager> status`, or `yawps corepack status` with no active Node or missing managers
- **THEN** the CLI reports `dependencySatisfied: false` and degraded/unavailable output and exits `0`; only mutation/invalid-argument/operation failures exit `1`

#### Scenario: pkgman Status Summarizes the Manager Matrix

- **WHEN** a user runs `yawps pkgman status`
- **THEN** the CLI prints Node dependency/ABI, npm/pnpm/Yarn availability, variant, source, executable, prefix/home, config paths, `globalBinPathState`, stale YAWPS-owned entries, cache, package counts, drift, conflicts, and Corepack status

#### Scenario: Package Manager Help Documents All Groups

- **WHEN** a user runs `yawps --help` or `yawps pkgman`
- **THEN** the `npm`, `pnpm`, `yarn`, `corepack`, and `pkgman status` groups, flags, reserved-name rules, and examples are documented alongside the other tool and engine groups

### Requirement: Corepack CLI Subcommands

The CLI SHALL provide `yawps corepack` subcommands (`status`, `install` to bootstrap Corepack, `enable`, `disable`, `set-version <manager>@<version>`, `cache clean`) delegating to pkgman Corepack; status exits `0` even when Corepack is missing, while install/enable/disable/set-version/cache failures exit `1`.

#### Scenario: Corepack Status

- **WHEN** a user runs `yawps corepack status`
- **THEN** the CLI prints Corepack availability, version, source (`bundled`, `npm`, `path`, or `missing`), `COREPACK_HOME`, YAWPS shims directory, shim PATH state, enabled state, typed managed-manager entries (`id`, `version`, `provisioned`, `available`, `source`, `reason` including `corepack-disabled`), and conflicts
- **AND** the command exits `0` even when Corepack is absent or no active Node is available

#### Scenario: Install Bootstraps or Validates Corepack

- **WHEN** Corepack is absent and the user runs `yawps corepack install`, or Corepack is already resolved and the user runs it again
- **THEN** the absent case runs `npm install -g corepack@latest` through the active Node and then `corepack --version`, while the already-present case runs only `corepack --version` to validate and returns status without reinstalling; neither has other side effects

#### Scenario: Set Manager Versions Through Corepack

- **WHEN** a user runs `yawps corepack set-version yarn@4.5.0` or `yawps corepack set-version pnpm@9.12.0`
- **THEN** the CLI runs `corepack install -g <manager>@<version>`, reports the resulting manager version, and does not install pnpm or Yarn Classic directly through npm
- **AND** the manager is reported as `corepack-disabled` until shims are enabled

#### Scenario: Enable and Disable Shims

- **WHEN** a user runs `yawps corepack enable` or `yawps corepack disable`
- **THEN** enable creates shims via `corepack enable --install-directory <baseDir>\tools\pkgman\shims` and ensures only that directory is added to User `PATH`, while disable runs `corepack disable --install-directory <baseDir>\tools\pkgman\shims` and removes the YAWPS shims PATH entry

#### Scenario: Corepack Cache Clean

- **WHEN** a user runs `yawps corepack cache clean`
- **THEN** the CLI runs `corepack cache clean`, streams the result, and leaves manager package data, project files, and YAWPS Node versions untouched

#### Scenario: Corepack Help Documents the Command Group

- **WHEN** a user runs `yawps --help` or `yawps corepack`
- **THEN** the Corepack subcommands, flags, install/bootstrap, set-version, shims directory, and status exit-code behavior are documented alongside the manager groups
