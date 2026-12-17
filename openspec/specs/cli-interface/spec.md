# CLI Interface Specification

## Purpose

Provide full command-line control via `yawps` and `win-php` entrypoints across Windows Command Prompt, PowerShell, and Git Bash for listing, installing, switching, updating, configuring extensions, managing Composer and User `PATH`, cleaning caches, and launching the desktop GUI.

## Requirements

### Requirement: Native Go CLI Entrypoint and Workspace Status

The CLI SHALL run exclusively via the compiled Go binary `yawps.exe`, expose `yawps status` for aggregate engine/tool inspection across all registered engines (`PHP`, `Go`, `Node`, `Dart`, `Flutter`) and tools (`Composer`, `Node Package Managers`), and reject removed bare PHP commands with explicit `yawps php <command>` guidance and non-zero exit status `1`.

#### Scenario: Aggregate Workspace Status Command

- **WHEN** a user runs `yawps status` on Windows 10+
- **THEN** the CLI prints Windows OS compatibility, legacy migration status if blocked, each registered engine (`php`, `go`, `node`, `dart`, and `flutter`: enabled state, active version, installed count, PATH status), and each registered tool (`Composer` and `pkgman`/`Node Package Managers`: installed status, version, parent dependency state), exiting `0`

#### Scenario: Legacy Bare PHP Command Rejected With Migration Hint

- **WHEN** a user runs a removed bare PHP command such as `yawps install 8.3`, `yawps list`, `yawps use 8.3`, or `yawps ext list`
- **THEN** the CLI prints an error stating bare PHP commands were removed and instructing the user to run `yawps php <command>` (e.g. `yawps php install 8.3`) and exits with code `1`

### Requirement: Help and Version Commands

The Go CLI SHALL print multi-engine usage documentation (`YAWPS - YAWPS Ain't a Windows PHP-only Switcher`) covering workspace, `php`, `go`, `node`, `dart`, `flutter`, `npm`, `pnpm`, `yarn`, `corepack`, `pkgman`, and `composer` commands and report `0.2.0` version information.

#### Scenario: Version Smoke Check

- **WHEN** `yawps.exe --version` (`version`, `-v`, `-V`) or `yawps.exe --help` (`help`, `-h`) runs on Windows 10+
- **THEN** `--version` prints `YAWPS v0.2.0 (YAWPS Ain't a Windows PHP-only Switcher)` and `--help` documents `status`, `php ...`, `go ...`, `node ...`, `dart ...`, `flutter ...`, `npm ...`, `pnpm ...`, `yarn ...`, `corepack ...`, `pkgman status`, `composer ...`, `cleanup`, and `gui`, both exiting `0`

### Requirement: PHP Listing, Remote Catalog, Installation, Switching and Current Commands

The CLI SHALL provide engine-scoped `yawps php list` (`ls`), `yawps php list-remote` (`available`), `yawps php install <version>`, `yawps php use <version>`, `yawps php current`, and `yawps php enable` / `disable` commands.

#### Scenario: Install and Inspect Active PHP Version

- **WHEN** a user runs `yawps php install 8.3` followed by `yawps php current`
- **THEN** PHP `8.3` is installed under `engines/php/versions/`, enabled and switched to active (`engines/php/current`), User `PATH` is ensured, and `yawps php current` prints the junction path and executes `php.exe -v`

#### Scenario: Missing Required Argument Prints Usage

- **WHEN** a user runs `yawps php install` or `yawps php use` without `<version>`
- **THEN** Go prints a usage message to `stderr` and exits with code `1`

#### Scenario: Runtime Parity — Remote Flags, Caps, Auto-Switch and php -v Invocation

- **WHEN** running `yawps php list-remote`, `yawps php install`, or `yawps php current` in the Go single runtime
- **THEN** `list-remote` accepts `--ts`, `--x86`, and optional `--limit N`, prints accurate arch headers (`TS x86` rather than hardcoded `x64`), and displays `[installed]` indicators
- **AND** `install` accepts `--ts`, `--x86`, and `--no-use` regardless of flag order around `<version>`, ensures User `PATH`, and switches `engines/php/current` unless `--no-use` when another version is already active, while `current` invokes `php.exe -v` directly

### Requirement: Patch Update, Extension, Environment PATH and Cache Clean Commands

The CLI SHALL provide `yawps php update [version]`, `yawps php enable|disable`, `yawps php ext [list|enable|disable]`, `yawps php env [check|fix|remove]`, and `yawps php cache clean [version]` commands.

#### Scenario: Enable and List Extensions via CLI

- **WHEN** a user runs `yawps php ext enable curl` and then `yawps php ext list`
- **THEN** `extension=curl` is enabled in active `php.ini` and `curl` is displayed as enabled in the list

#### Scenario: Check Updates via CLI

- **WHEN** a user runs `yawps php update` without a version argument
- **THEN** Go queries `CheckUpdates` and displays available branch patch updates or an up-to-date confirmation

#### Scenario: Runtime Parity — update [version], env remove and cache clean [version]

- **WHEN** running `yawps php update <version>`, `yawps php enable|disable`, `yawps php env`, or `yawps php cache clean [version]`
- **THEN** `php update <version>` performs the side-by-side upgrade, migrates extensions/directives, and switches if active (exiting `1` on failure)
- **AND** `php disable` / `php enable` toggles PHP User `PATH` and `engines/php/current` without deleting versions, `php env remove` unlinks `current` and strips User `PATH`, and `php cache clean [version]` deletes matching `.zip` archives only

### Requirement: Destructive Uninstallation and Full Cleanup Commands

The CLI SHALL provide `yawps php uninstall <version>` (`remove`, `rm`) and multi-engine `yawps cleanup` commands with safe non-destructive defaults and explicit purge confirmation flags.

#### Scenario: Go vs Node Cleanup Flag Behavior

- **WHEN** `yawps cleanup` runs without flags vs with `--purge --yes`
- **THEN** default `yawps cleanup` decouples every registered engine and tool from `HKCU\Environment` and unlinks active junctions while preserving `engines/` and `tools/` (`purgeAll: false`)
- **AND** `--purge`/`--all` deletes `<baseDir>` recursively after confirmation (or without prompting when `-y`/`--yes`/`--force` or non-TTY)

#### Scenario: Runtime Parity — Uninstall Prompts, Aliases and --no-switch

- **WHEN** running `yawps php uninstall <version>`
- **THEN** Go accepts `uninstall`, `remove`, and `rm` along with `--clean-cache`, `--no-switch`, and `-y`/`--yes`/`--force`, prompting in interactive TTYs unless bypassed and exiting `1` on errors

### Requirement: Composer CLI Subcommands

The CLI SHALL provide `yawps composer` subcommands (`status`, `install`, `update`, `packages`, `require`, `remove`, `uninstall`) delegating to the Composer tool with full flag support and accurate non-zero exit codes.

#### Scenario: Require Global Composer Package via CLI

- **WHEN** a user runs `yawps composer require laravel/installer -v ^5.0`
- **THEN** the CLI runs `composer global require laravel/installer:^5.0 --no-interaction`, streams output lines to stdout, and prints completion status (or exits `1` on failure)

#### Scenario: Unknown CLI Command Feedback

- **WHEN** a user runs an unrecognized command `yawps bogus` or `yawps php bogus`
- **THEN** Go prints the unknown-command error with `--help` hint to `stderr` and exits with code `1`

#### Scenario: Runtime Parity — Composer Subcommand Aliases, Flags and Exit Codes

- **WHEN** invoking `yawps composer` subcommands in the single Go runtime
- **THEN** Go supports `status`/`info`, `packages`/`list`/`pkgs` (showing constraints and binaries), `require`/`add <pkg> [-v|--pkg-version <ver>]`, `remove`, and `uninstall`/`clean-uninstall` (`--purge-packages`/`--all`), and exits `1` whenever `err != nil` or `res.Success == false`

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

### Requirement: Dart Engine CLI Subcommands

The CLI SHALL provide engine-scoped `yawps dart` subcommands (`list`/`ls`, `list-remote`/`available`, `install`, `use`, `current`, `update`, `enable`, `disable`, `env`, `cache clean`, `uninstall`/`remove`/`rm`) with `--channel stable|beta|all`, `--arch x64|arm64|ia32|x86`, `--limit N`, `--no-use`, `--clean-cache`, `--no-switch`, and `-y`/`--yes`/`--force`, exiting `1` on errors.

#### Scenario: List Remote and Install Dart Including Explicit Dev Queries

- **WHEN** a user runs `yawps dart list-remote [--channel stable|beta|all] [--arch x64|arm64|ia32] [--limit N]` or `yawps dart install <version|latest|dev> [--arch ...] [--no-use]`
- **THEN** `list-remote` fetches `stable` (default) or `beta` releases from the Dart GCS catalog with `[installed]` markers, while `install` resolves `stable`/`beta` or an explicit `dev` build (`3.15.0-210.0.dev`), verifies `.sha256sum`, extracts under `engines/dart/versions/`, and wires `engines/dart/current\bin` unless `--no-use` with existing installations

#### Scenario: Inspect Dart Environment Shadowing, Switch, Update and Uninstall

- **WHEN** a user runs `yawps dart current`, `yawps dart env [check|fix|remove]`, `yawps dart update [version]`, `yawps dart enable|disable`, `yawps dart cache clean [version]`, or `yawps dart uninstall <version> [-y]`
- **THEN** `current` prints the junction target and invokes `dart.exe --version`, `env check` prints `engines/dart/current\bin`, `dart.exe`/`dart.bat` precedence (including Flutter shadowing), and read-only `PUB_CACHE`, and mutating verbs exit `0` on success or `1` on invalid flags/errors

### Requirement: Flutter Engine CLI Subcommands

The CLI SHALL provide engine-scoped `yawps flutter` subcommands (`list`/`ls`, `list-remote`/`available`, `install`, `use`, `current`, `update`, `enable`, `disable`, `env`, `cache clean`, `uninstall`/`remove`/`rm`) with `--channel stable|beta|all`, `--limit N`, `--no-use`, `--clean-cache`, `--no-switch`, and `-y`/`--yes`/`--force`, exiting `1` on errors.

#### Scenario: List Remote and Install Flutter Releases via CLI

- **WHEN** a user runs `yawps flutter list-remote [--channel stable|beta|all] [--limit N]` or `yawps flutter install <version|latest|beta> [--no-use]`
- **THEN** `list-remote` fetches `releases_windows.json` displaying channel, bundled Dart version, and `[installed]` markers, and `install` verifies the inline SHA-256, extracts under `engines/flutter/versions/`, wires `engines/flutter/current\bin` without setting `FLUTTER_ROOT`, and surfaces a non-blocking Git-missing warning if `git` is absent from `PATH`

#### Scenario: Inspect Active Flutter via Batch Launcher, Env, Update and Uninstall

- **WHEN** a user runs `yawps flutter current`, `yawps flutter env [check|fix|remove]`, `yawps flutter update [version]`, `yawps flutter enable|disable`, `yawps flutter cache clean [version]`, or `yawps flutter uninstall <version> [-y]`
- **THEN** `current` invokes `flutter.bat --version` cleanly via `cmd.exe /c`, `env check` prints `engines/flutter/current\bin`, `flutter.bat` precedence, read-only `FLUTTER_ROOT`/`PUB_CACHE`, and Git availability status, and updates remain scoped to same-`major.minor` hotfixes
