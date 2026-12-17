# YAWPS — YAWPS Ain't a Windows PHP-only Switcher

**Version `0.2.0`** · **Portable · Zero-UAC · Go/Wails Single Executable**

YAWPS is a portable, zero-UAC developer workstation manager for **Windows 10 and Windows 11 (x64)**. Re-architected around a multi-engine registry (`ENGINES` and `TOOLS`), YAWPS lets developers switch active runtimes, enable or disable engines on their workstation without deleting installed toolchains, tune configurations graphically, and operate entirely from a standalone GUI or CLI without Administrator rights.

> **Milestone 1 (`0.2.0`)**: Migrates to a single **Go/Wails** runtime (`yawps.exe`), retiring the legacy Node.js/Electron backend while keeping full support for **PHP**, **Go**, **Node.js**, **Dart**, and **Flutter** (`ENGINES`), plus **Composer** and **Node Package Managers** (`TOOLS`).

---

## Features

- **Workspace Multi-Engine Architecture**:
  - **Global `68px` Top Bar**: Displays workspace-wide health (`WorkspaceHealth`), Light/Dark theme toggle (persisted in `localStorage` with `prefers-color-scheme` fallback), and manual workspace refresh.
  - **Split `250px` Sidebar (`ENGINES` / `TOOLS`)**: Dynamically lists configured engines (`PHP`, `Go`, `Node`, `Dart`, `Flutter`) and tools (`Composer`, `Node Package Managers`) with live version/enable status badges.
  - **Workstation Enable / Disable Switch**: Toggle an engine off (`yawps php disable`, `yawps go disable`, `yawps node disable`, `yawps dart disable`, `yawps flutter disable`, or Engine Header switch) to unlink its `current` junction and clean managed User `PATH`/env vars while preserving all installed versions for instant re-enable.
- **PHP Engine (`ENGINES -> PHP`)**:
  - **Installed Versions**: Instant switching via NTFS directory junction (`engines\php\current`), branch patch update alerts, `php.ini` patch migration, and uninstall with optional cache cleanup.
  - **Download & Install**: Browse official `windows.php.net` releases filtered by **NTS / TS**, **x64 / x86**, and **branch**, verified with SHA-256 checksums and `.part` atomic staging.
  - **Extensions Manager**: Toggle standard and Zend extensions (`opcache`, `xdebug`, plus `enableCommonWebExtensions` Web Stack bootstrap) safely in `php.ini`.
  - **PHP Settings**: Edit canonical `php.ini` directives (`memory_limit`, `upload_max_filesize`, `post_max_size`, `max_execution_time`, `display_errors`, `opcache.enable`, `date.timezone` with custom timezone preservation).
  - **Environment & PATH**: Inspect Windows 10/11 compatibility, NTFS junction targets, `php.exe` precedence across User/System `PATH`, and configure/remove User `PATH` entries with zero UAC elevation.
- **Go Engine (`ENGINES -> Go`)**:
  - **Installed Versions**: Instant toolchain switching via NTFS directory junction (`engines\go\current`), branch patch update detection, and clean uninstall with optional archive cache removal.
  - **Download & Install**: Fetch official Windows archives directly from `go.dev/dl/?mode=json&include=all` (with `dl.google.com/go` mirror fallback), filter by **Stable Only / Include RC & Beta**, architecture (**amd64 / 386 / arm64**), branch, and search query, verified with SHA-256 checksums and extracted cleanly without an extra `go/` nesting folder.
  - **Go Settings**: Manage shared `go env -w`/`-u` settings across `GOPATH`, `GOBIN`, `GOMODCACHE`, `GOPROXY`, `GOPRIVATE`, `CGO_ENABLED`, and `GOTOOLCHAIN` (including `local` preset), browse a searchable read-only **All `go env`** inspector, detect `HKCU`/`HKLM`/Session overrides, and run zero-UAC opt-in `HKCU` -> `go/env` migration.
  - **Go Tools**: Scan compiled global Go CLI binaries under `GOBIN` / `GOPATH\bin` offline via `debug/buildinfo`, detect exact toolchain drift (`Stale`), run on-demand `@latest` checks, toggle the Go bin directory in User `PATH`, install via 8 curated presets (`gopls`, `dlv`, `staticcheck`, `govulncheck`, `air`, `gofumpt`, `goimports`, `golangci-lint`), and run continue-on-error `Update All` (`@latest`) or pinned `Rebuild All Stale` with live console log streaming.
  - **Environment, GOROOT & PATH**: Safely wires User `PATH` (`engines\go\current\bin`) and User `GOROOT` (`engines\go\current`), inspects read-only `GOPATH`, and displays `go.exe` resolution precedence in the GUI Environment sub-tab.
- **Node.js Engine (`ENGINES -> Node`)**:
  - **Installed Versions**: Instant switching via NTFS directory junction (`engines\node\current`), same-major update detection, and clean uninstall with optional archive cache removal. Disabling Node cleanly unlinks its junction/PATH without deleting installed versions.
  - **Download & Install**: Fetch the official Node.js catalog from `nodejs.org/dist/index.json`, defaulting to **LTS**, with **Current**, **All**, pre-release opt-in, architecture (`x64`/`arm64`/`x86`), search, and result limits. Releases are SHA-256 verified, installed atomically from ZIP, and retain LTS codename, bundled npm version, Node ABI, release date, and security metadata.
  - **Environment & PATH**: Exposes `engines\node\current` as the root PATH entry, shows `node.exe` precedence, and displays optional read-only `NODE_OPTIONS` / `NPM_CONFIG_PREFIX` values when present.
- **Dart Engine (`ENGINES -> Dart`)**:
  - **Installed Versions**: Side-by-side Dart SDK management via NTFS directory junction (`engines\dart\current`), same-`major.minor` patch updates within the active channel, and clean uninstall with cache purge options.
  - **Download & Install**: Discovers `stable` (default) and `beta` releases via the official Google Cloud Storage Dart archive (`storage.googleapis.com/dart-archive`), sorted newest-first by SemVer, plus explicit CLI `dev` snapshot installs (`yawps dart install dev`). Archives (`x64`, `arm64`, legacy `ia32`) are verified against `.sha256sum` files and extracted with `dart-sdk/` prefix stripping.
  - **Environment, PUB_CACHE & Shadowing**: Wires `engines\dart\current\bin` into User `PATH` without writing Dart registry variables, displays read-only `PUB_CACHE`, and scans both `dart.exe` and `dart.bat` so Flutter's bundled `bin\dart.bat` shadowing is immediately flagged if ordered earlier on `PATH`.
- **Flutter Engine (`ENGINES -> Flutter`)**:
  - **Installed Versions**: Manages official Windows `x64` Flutter SDK bundles via NTFS directory junction (`engines\flutter\current`), same-`major.minor` hotfix updates, and uninstall/cache purge. Prefer `yawps flutter update` or the YAWPS UI rather than mutating a managed directory via in-place `flutter upgrade`.
  - **Download & Install**: Parses `releases_windows.json` (`stable` default + `beta`, `x64`-only), displays bundled Dart SDK version and release date badges, downloads ~1 GB ZIPs atomically with an extended `60m` timeout, verifies inline SHA-256 digests, and extracts with `flutter/` prefix stripping.
  - **Environment, FLUTTER_ROOT & Git Check**: Wires `engines\flutter\current\bin` into User `PATH` **without** modifying or writing `FLUTTER_ROOT`, surfaces read-only `FLUTTER_ROOT` external override warnings and `PUB_CACHE`, and reports non-blocking `git` availability on `PATH` (required by `flutter.bat`).
- **Node Package Managers Tool (`TOOLS -> Node Package Managers`)**:
  - **Manager Matrix**: One pkgman view for **npm**, **pnpm**, **Yarn Classic**, and **Yarn Modern**, with availability/source/variant, Node dependency/ABI, manager selector, and per-manager Packages, Settings, and Environment & Cache panes.
  - **Manager Semantics**: npm uses its effective prefix, an **editable** user `.npmrc` for curated keys, and read-only global `etc/npmrc` plus raw user entries. pnpm distinguishes `PNPM_HOME` from the `pnpm bin -g` PATH entry, reads `<PNPM_HOME>\config\rc` read-only (values surfaced from `pnpm config list --json`), shares curated user `.npmrc` keys, and reports store/config/build-approval guidance. Yarn Classic exposes global packages/config/cache/PATH and `yarn global upgrade` guidance. Yarn Modern reads its user-level `~/.yarnrc.yml` read-only. Its capability remains project-local: project `.yarnrc.yml`, lockfiles, `package.json`, and `node_modules` are never read, edited, or managed; use `yarn dlx` guidance.
  - **Corepack**: Detects `bundled`, `npm`, `path`, or `missing` Corepack (including Node 25+ absence/bootstrap), manages YAWPS shims, provisions pnpm/Yarn versions with offline probes, reports `provisioned`/`available`/`source`/`reason`, surfaces shim conflicts, and supports install/enable/disable/set-version/cache clean.
  - **Safe Operations**: Global install/update/repair/remove with manager-independent presets, reserved-name (`npm`, `pnpm`, `yarn`, `yarnpkg`, `corepack`) rejection, typed skip codes, masked secrets, drift/conflict banners, PATH-ownership confirmation, cleanup with `Keep Corepack Shims`, and isolated `tool-log` consoles. YAWPS never self-updates npm, never directly installs pnpm/Yarn, and never invokes `pnpm runtime`.
- **Composer Tool (`TOOLS -> Composer`)**:
  - **PHP Engine Dependency Gate**: Automatically detects whether PHP is active and enabled before running installs, updates, or global package commands.
  - **Global Package Manager**: Install/update Composer (`tools\composer\bin`), toggle `%COMPOSER_HOME%\vendor\bin` in `PATH`, inspect packages from `composer.json`/`composer.lock`, require/update/remove packages with live console log streaming, and open Packagist pages in your system browser.

---

## System Requirements

- **OS**: Windows 10 or Windows 11 (x64)
- **GUI Runtime**: Microsoft Edge WebView2 Runtime (built into Windows 11 and modern Windows 10)
- **Permissions**: Standard non-admin user account (Zero UAC — uses HKCU User Registry and NTFS Directory Junctions)

---

## Portable Storage & Legacy Migration

YAWPS resolves its workspace directory with the following precedence:

1. `YAWPS_HOME` environment variable
2. `WIN_PHP_HOME` legacy environment variable (if set)
3. `%USERPROFILE%\.win-php` (only if an existing legacy directory is present and `.yawps` is not set)
4. `%USERPROFILE%\.yawps` (default)

Directory layout (`v0.2.0`):

```text
%USERPROFILE%\.yawps\
├── config.json                  # Schema v2 engine enable/active metadata
├── engines\
│   ├── php\
│   │   ├── current\             # NTFS Directory Junction -> active PHP version
│   │   ├── versions\            # Installed PHP builds (e.g. php-8.4.5-nts-x64)
│   │   └── downloads\           # Cached PHP release ZIPs
│   ├── go\
│   │   ├── current\             # NTFS Directory Junction -> active Go version (PATH -> current\bin)
│   │   ├── versions\            # Installed Go builds (e.g. go-1.24.2-amd64)
│   │   └── downloads\           # Cached Go release ZIPs
│   ├── node\
│   │   ├── current\             # NTFS Directory Junction -> active Node.js version (root PATH entry)
│   │   ├── versions\            # Installed Node.js builds (e.g. node-v24.11.1-win-x64)
│   │   └── downloads\           # Cached Node.js release ZIPs
│   ├── dart\
│   │   ├── current\             # NTFS Directory Junction -> active Dart version (PATH -> current\bin)
│   │   ├── versions\            # Installed Dart SDKs (e.g. dart-3.11.2-x64)
│   │   └── downloads\           # Cached Dart SDK ZIPs
│   └── flutter\
│       ├── current\             # NTFS Directory Junction -> active Flutter version (PATH -> current\bin)
│       ├── versions\            # Installed Flutter SDKs (e.g. flutter-3.50.0-stable)
│       └── downloads\           # Cached Flutter SDK ZIPs
└── tools\
    ├── composer\
    │   └── bin\                 # composer.phar, composer.bat, POSIX composer shim
    └── pkgman\
        ├── state.json           # Manager/Corepack ownership, versions, drift, PATH state
        └── shims\               # Corepack-managed pnpm/Yarn shims added to User PATH
```

Node package manager data stays in its native location unless already external; YAWPS reads and reports it in place. pkgman state is stored at `tools\pkgman\state.json`, with YAWPS-owned Corepack shims under `tools\pkgman\shims`:

- **npm**: effective prefix from `NPM_CONFIG_PREFIX` or user `.npmrc` (default `%APPDATA%\npm`), an **editable** user `.npmrc` for curated keys, read-only global `etc/npmrc` and raw user entries, plus npm cache (`%LOCALAPPDATA%\npm-cache` unless overridden).
- **pnpm**: `PNPM_HOME` (default `%LOCALAPPDATA%\pnpm`), the `pnpm bin -g` PATH entry, store (`pnpm store path`), read-only `<PNPM_HOME>\config\rc` values surfaced from `pnpm config list --json`, and curated user `.npmrc` keys.
- **Yarn Classic**: `yarn global dir`, `yarn global bin`, read-only `~/.yarnrc`, and `yarn cache dir`.
- **Yarn Modern**: user-level `~/.yarnrc.yml` is read-only. Separately, its capability is project-local: project `.yarnrc.yml`, lockfiles, and `node_modules` are never read, edited, or managed.
- **Corepack**: `COREPACK_HOME` (default `%LOCALAPPDATA%\node\corepack`) plus the YAWPS shims directory above.

### Automatic `0.1.0` -> `0.2.0` Migration

On first startup, if legacy flat directories (`versions/`, `current`, `downloads/`, `bin/composer*`) exist alongside no `engines/php/versions/`, YAWPS automatically moves them into `engines/php/` and `tools/composer/bin/`, updates HKCU User `PATH` from `<baseDir>\current` to `<baseDir>\engines\php\current`, and updates the active junction target. If a running PHP process locks a directory on Windows, YAWPS aborts without losing files and surfaces a **Migration Blocked** banner with one-click **Retry Migration**.

---

## CLI Usage

Running `yawps.exe` with no arguments (or `yawps gui`) launches the Desktop GUI. Running from a terminal attaches console streams cleanly and propagates exit code `1` on errors.

> **Breaking Change (`0.2.0`)**: Legacy bare PHP commands (`yawps list`, `yawps install`, `yawps use`, etc.) were removed in favor of explicit domain-scoped commands (`yawps php <cmd>`, `yawps go <cmd>`, `yawps node <cmd>`, `yawps dart <cmd>`, `yawps flutter <cmd>`, `yawps npm|pnpm|yarn <cmd>`, `yawps corepack <cmd>`, and `yawps pkgman status`). Running a legacy verb prints guidance and exits with code `1`.

```text
Workspace Commands:
  yawps status                                    Show status across all engines & tools
  yawps cleanup [--purge] [-y]                    Decouple PATH/junctions (and optionally purge data)
  yawps gui, ui                                   Launch the Desktop Window GUI
  yawps version, --version                        Show version information
  help, --help                                    Show this help message

PHP Engine Commands:
  yawps php list, ls                              List installed PHP versions
  yawps php list-remote [--ts] [--x86] [--limit N] List official releases from windows.php.net
  yawps php install <version> [--ts] [--x86] [--no-use]  Install and configure a PHP version
  yawps php use <version>                         Switch active PHP version
  yawps php current                               Show active PHP version and run php -v
  yawps php update [version]                      Check or install branch patch updates
  yawps php enable | disable                      Enable or disable PHP on workstation PATH/junction
  yawps php ext [list|enable|disable] <ext> [ver] Manage PHP extensions in php.ini
  yawps php env [check|fix|remove]                Inspect or mutate PHP User PATH & junction
  yawps php cache clean [version]                 Clean cached PHP zip archives
  yawps php uninstall <version> [--clean-cache] [--no-switch] [-y]  Uninstall a PHP version

Go Engine Commands:
  yawps go list, ls                               List installed Go versions
  yawps go list-remote [--unstable] [--arch amd64|386|arm64] [--limit N] List official releases from go.dev/dl/
  yawps go install <version> [--arch amd64|386|arm64] [--unstable] [--no-use] Install a Go release
  yawps go use <version>                          Switch active Go version
  yawps go current                                Show active Go version and run go version
  yawps go update [version]                       Check or install branch patch updates
  yawps go enable | disable                       Enable or disable Go on workstation PATH, junction & GOROOT
  yawps go env [check|fix|remove]                 Inspect or mutate Go User PATH (current\bin), GOROOT & GOPATH
  yawps go config [list|get|set|unset|migrate-override] [--all] Manage go env settings & HKCU overrides
  yawps go tools [list|check|install|update|rebuild|remove|path] Manage global Go CLI binaries
  yawps go cache clean [version]                  Clean cached Go zip archives
  yawps go uninstall <version> [--clean-cache] [--no-switch] [-y] Uninstall a Go version

Node.js Engine Commands:
  yawps node list, ls                             List installed Node.js versions
  yawps node list-remote [--channel lts|current|all] [--prerelease] [--arch x64|arm64|x86] [--limit N] List official Node.js releases
  yawps node install <version> [--channel lts|current|all] [--prerelease] [--arch x64|arm64|x86] [--no-use] Install Node.js
  yawps node use <version>                        Switch active Node.js version
  yawps node current                              Show active Node.js version and run node --version
  yawps node update [version]                     Check or install same-major Node.js updates
  yawps node enable | disable                     Enable or disable Node.js PATH/junction
  yawps node env [check|fix|remove]               Inspect or mutate Node.js User PATH & junction
  yawps node cache clean [version]                Clean cached Node.js zip archives
  yawps node uninstall <version> [--clean-cache] [--no-switch] [-y] Uninstall a Node.js version

Dart Engine Commands:
  yawps dart list, ls                             List installed Dart versions
  yawps dart list-remote [--channel stable|beta|all] [--arch x64|arm64|ia32|x86] [--limit N] List official Dart releases
  yawps dart install <version|latest|dev> [--channel stable|beta|dev|all] [--arch x64|arm64|ia32|x86] [--no-use] Install Dart SDK
  yawps dart use <version>                        Switch active Dart version
  yawps dart current                              Show active Dart version and run dart --version
  yawps dart update [version]                     Check or install same-branch Dart updates
  yawps dart enable | disable                     Enable or disable Dart PATH/junction
  yawps dart env [check|fix|remove]               Inspect or mutate Dart User PATH & junction (surfaces dart.bat shadowing & PUB_CACHE)
  yawps dart cache clean [version]                Clean cached Dart zip archives
  yawps dart uninstall <version> [--clean-cache] [--no-switch] [-y] Uninstall a Dart version

Flutter Engine Commands:
  yawps flutter list, ls                          List installed Flutter versions
  yawps flutter list-remote [--channel stable|beta|all] [--limit N] List official Flutter releases (x64)
  yawps flutter install <version|latest|beta> [--channel stable|beta|all] [--no-use] Install Flutter SDK
  yawps flutter use <version>                     Switch active Flutter version
  yawps flutter current                           Show active Flutter version and run flutter --version
  yawps flutter update [version]                  Check or install same-branch Flutter hotfix updates
  yawps flutter enable | disable                  Enable or disable Flutter PATH/junction
  yawps flutter env [check|fix|remove]            Inspect or mutate Flutter User PATH (surfaces FLUTTER_ROOT, PUB_CACHE, Git status)
  yawps flutter cache clean [version]             Clean cached Flutter zip archives
  yawps flutter uninstall <version> [--clean-cache] [--no-switch] [-y] Uninstall a Flutter version

Node Package Manager Commands:
  yawps npm|pnpm|yarn status                     Show manager status and capability summary
  yawps npm|pnpm|yarn packages [--outdated]      List global packages (outdated where supported)
  yawps npm|pnpm|yarn install <pkg>[@version]    Install a global package
  yawps npm|pnpm|yarn update [pkg...|--all]      Update global packages
  yawps npm rebuild [pkg...] | pnpm|yarn reinstall [pkg...] Repair global packages
  yawps npm|pnpm|yarn remove <pkg...>            Remove global packages
  yawps npm|pnpm|yarn settings [list|get|set|unset] Inspect or edit manager settings
  yawps npm|pnpm|yarn path [status|enable|disable] [--force] Manage manager global-bin PATH
  yawps npm|pnpm|yarn cache [clean|verify|prune|status|dir] Manager cache/store maintenance
  yawps npm|pnpm|yarn cleanup [--keep-path] [--keep-corepack-shims] [--clean-cache] [--purge-packages] [-y] Safe cleanup
  yawps corepack [status|install|enable|disable|set-version <manager>@<version>|cache clean] Manage Corepack and shims
  yawps pkgman status                            Show the unified Node Package Managers matrix

Composer Tool Commands:
  yawps composer status                          Inspect Composer and active PHP dependency
  yawps composer install                         Download & configure Composer (requires active PHP)
  yawps composer update                          Update Composer to latest release
  yawps composer packages                        List globally installed PHP packages
  yawps composer require <pkg> [-v <ver>]        Install a global PHP package
  yawps composer remove <pkg...>                 Remove globally installed PHP package(s)
  yawps composer uninstall [--purge-packages]    Cleanly uninstall Composer
```

*(Composer commands are available as `yawps composer <subcommand>`.)*

---

## Building from Source (Portable / Zero-UAC)

YAWPS compiles to a single standalone executable (`dist/yawps.exe`) via **Go `1.27.0+`** and **Wails `v2.17.0`**.

### Portable Toolchain Setup

Place a portable Windows zip archive of Go `1.27.0+` inside `.tools/go/` (no system installer required). Wails `v2.17.0` is automatically compiled into `.tools/wails/` on first build:

- **Windows CMD / PowerShell**:
  ```cmd
  build.cmd
  REM or via npm script:
  npm run build:wails
  npm run build:wails:upx
  ```
- **Git Bash / MSYS2 / Linux shell**:
  ```bash
  ./build.sh
  ```

Outputs are placed at `dist/yawps.exe`.

The CI build invocation remains:

```bash
wails build -clean -platform windows/amd64 -trimpath
```

---

## Running Automated Tests

All unit tests run natively with zero third-party npm dependencies:

```bash
# Node.js, Dart, Flutter, pkgman, and CLI tests
go test ./pkg/engines/nodejs ./pkg/engines/dart ./pkg/engines/flutter ./pkg/tools/pkgman ./pkg/cli

# Full Go backend & CLI tests (race detector enabled)
go test -race ./...

# Windows cross-compilation & static vet (from Linux or Windows)
GOOS=windows GOARCH=amd64 go vet ./...
GOOS=windows GOARCH=amd64 go build ./...

# Renderer JS syntax checks and DOM/state tests (Node.js 22+)
node --check src/gui/renderer/bridge.js
node --check src/gui/renderer/app.js
node --check test/renderer.test.js
npm test
```

Composer tests invoke a POSIX `sh` helper; on a Windows PATH without `sh` those specific Composer tests are expected to fail, so run them from Git Bash/MSYS2 or another environment that provides `sh`.

A separate manual destructive Node/pkgman smoke job is available via `.github/workflows/build-windows.yml` (`destructive_smoke=true`) and `.github/scripts/windows-smoke.ps1`. It requires PowerShell 7, runs only on a disposable `windows-latest` runner, refuses to run outside GitHub Actions unless `-AllowLocal` is passed, isolates installer data under `RUNNER_TEMP`, and restores the runner User `PATH` in `finally`.
