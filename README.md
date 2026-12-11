# YAWPS — YAWPS Ain't a Windows PHP-only Switcher

**Version `0.2.0`** · **Portable · Zero-UAC · Go/Wails Single Executable**

YAWPS is a portable, zero-UAC developer workstation manager for **Windows 10 and Windows 11 (x64)**. Re-architected around a multi-engine registry (`ENGINES` and `TOOLS`), YAWPS lets developers switch active runtimes, enable or disable engines on their workstation without deleting installed toolchains, tune configurations graphically, and operate entirely from a standalone GUI or CLI without Administrator rights.

> **Milestone 1 (`0.2.0`)**: Migrates to a single **Go/Wails** runtime (`yawps.exe`), retiring the legacy Node.js/Electron backend while keeping full support for **PHP** (`ENGINES`) and **Composer** (`TOOLS`) and establishing the registry architecture for additional engines (`go`, `java`, `python`, etc.).

---

## Features

- **Workspace Multi-Engine Architecture**:
  - **Global `68px` Top Bar**: Displays workspace-wide health (`WorkspaceHealth`), Light/Dark theme toggle (persisted in `localStorage` with `prefers-color-scheme` fallback), and manual workspace refresh.
  - **Split `250px` Sidebar (`ENGINES` / `TOOLS`)**: Dynamically lists configured engines (`PHP`, `Go`) and tools (`Composer`) with live version/enable status badges.
  - **Workstation Enable / Disable Switch**: Toggle an engine off (`yawps php disable`, `yawps go disable`, or Engine Header switch) to unlink its `current` junction and clean managed User `PATH`/env vars while preserving all installed versions for instant re-enable.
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
│   └── go\
│       ├── current\             # NTFS Directory Junction -> active Go version (PATH -> current\bin)
│       ├── versions\            # Installed Go builds (e.g. go-1.24.2-amd64)
│       └── downloads\           # Cached Go release ZIPs
└── tools\
    └── composer\
        └── bin\                 # composer.phar, composer.bat, POSIX composer shim
```

### Automatic `0.1.0` -> `0.2.0` Migration

On first startup, if legacy flat directories (`versions/`, `current`, `downloads/`, `bin/composer*`) exist alongside no `engines/php/versions/`, YAWPS automatically moves them into `engines/php/` and `tools/composer/bin/`, updates HKCU User `PATH` from `<baseDir>\current` to `<baseDir>\engines\php\current`, and updates the active junction target. If a running PHP process locks a directory on Windows, YAWPS aborts without losing files and surfaces a **Migration Blocked** banner with one-click **Retry Migration**.

---

## CLI Usage

Running `yawps.exe` with no arguments (or `yawps gui`) launches the Desktop GUI. Running from a terminal attaches console streams cleanly and propagates exit code `1` on errors.

> **Breaking Change (`0.2.0`)**: Legacy bare PHP commands (`yawps list`, `yawps install`, `yawps use`, etc.) were removed in favor of explicit domain-scoped commands (`yawps php <cmd>` and `yawps go <cmd>`). Running a legacy verb prints guidance and exits with code `1`.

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

Composer Tool Commands:
  composer status                                 Inspect Composer and active PHP dependency
  composer install                                Download & configure Composer (requires active PHP)
  composer update                                 Update Composer to latest release
  composer packages                               List globally installed PHP packages
  composer require <pkg> [-v <ver>]               Install a global PHP package
  composer remove <pkg...>                        Remove globally installed PHP package(s)
  composer uninstall [--purge-packages]           Cleanly uninstall Composer
```

*(Invoke Composer commands as `yawps composer <subcommand>`).*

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

---

## Running Automated Tests

All unit tests run natively with zero third-party npm dependencies:

```bash
# Go backend & CLI tests (race detector enabled)
go test -race ./...

# Windows cross-compilation & static vet (from Linux or Windows)
GOOS=windows GOARCH=amd64 go vet ./...
GOOS=windows GOARCH=amd64 go build ./...

# Frontend JS syntax checks & DOM/state unit tests (Node.js 22+)
node --check src/gui/renderer/bridge.js
node --check src/gui/renderer/app.js
npm test
```
