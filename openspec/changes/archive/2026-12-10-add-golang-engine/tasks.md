# Tasks

## 1. Implement Go Engine Core (`pkg/engines/golang/`)

- [x] 1.1 Create `pkg/engines/golang/engine.go` implementing `runtime.Engine` (`ID: "go"`, `DisplayName: "Go"`, `Category: "language"`, `Capabilities: ["installed", "download", "env"]`, `CurrentLink: engines/go/current`, `PathEntry: engines/go/current/bin`) with testable HTTP endpoints and client overrides.
- [x] 1.2 Implement `pkg/engines/golang/releases.go` to fetch `https://go.dev/dl/?mode=json&include=all` (`15s` timeout, `User-Agent: YAWPS/0.2.0`), filter Windows `.zip` archives (`amd64`, `386`, `arm64`), normalize into `ReleaseInfo` (`stable`/`unstable`, `dl.google.com/go/` fallback URL, formatted size), implement `CompareGoVersions` (2-part versions + `stable > rc > beta`), and implement `FindRelease` (`latest`, exact ID, exact version, branch, dotted prefix, arch normalization, and default-stable / explicit-unstable filtering).
- [x] 1.3 Implement `pkg/engines/golang/installer.go` with idempotent `bin/go.exe` detection, `.part` atomic download with `dl.google.com/go/` fallback, mandatory SHA-256 verification, `ExtractZipOptions{StripPrefix: "go/"}` extraction under `engines/go/versions/go-<ver>-<arch>/`, optional auto-switch, and filtered `.zip` `CleanCache`.
- [x] 1.4 Implement `pkg/engines/golang/switcher.go` (`GetCurrent`, `ListInstalled`, `Switch`, `Enable`, `Disable`, `FixPath`, `RemovePath`, `GetPathStatus`) managing `engines/go/current` NTFS junction, `engines\go\current\bin` in User `PATH` (`REG_EXPAND_SZ`-preserving), safe `HKCU\Environment\GOROOT` wiring/deletion (removing `GOROOT` only when it equals `CurrentLink()`), read-only `GOPATH` detection, and `go.exe` precedence checks.
- [x] 1.5 Implement `pkg/engines/golang/updater.go` (`CheckUpdates`, `Update` for branch patch and pre-release upgrades returning `UpdateResult`) and `pkg/engines/golang/uninstaller.go` (`Uninstall` with active fallback switch or sole-version junction + safe `GOROOT` cleanup and optional cache deletion).
- [x] 1.6 Add unit tests in `pkg/engines/golang/golang_test.go` covering catalog parsing/sorting (`1.20`, `rc`/`beta` vs stable), query resolution, primary/fallback downloads, checksum mismatch rejection, `StripPrefix: "go/"` extraction, junction switching, safe custom-`GOROOT` preservation, `CheckUpdates` / `Update`, `Uninstall`, and `CleanCache`.

## 2. Wire Registry, App Bindings & Cleanup (`main.go`, `app.go`, `pkg/runtime/`)

- [x] 2.1 Register `golang.NewEngine(paths, env, junctions)` in `main.go` alongside `phpEng` and `compTool`, and remove the PHP-only `opts.Type == ""` -> `"nts"` and `opts.Arch == ""` -> `"x64"` defaults from `App.EngineInstall` in `app.go` so each engine applies its own defaults.
- [x] 2.2 Update `Registry.FullCleanup` in `pkg/runtime/registry.go` so engine `RemovePath()` failures accurately set `CleanupResult.EnvVarsRemoved = false`, and verify `src/gui/renderer/bridge.js` and `src/gui/renderer/wailsjs/` alignment with `app.go`.
- [x] 2.3 Expand `pkg/runtime/registry_test.go` to cover multi-engine workspace enumeration (`php` + `go`), `EngineSetEnabled("go", ...)` state persistence, and `FullCleanup` `EnvVarsRemoved` error propagation.

## 3. Refactor Multi-Engine CLI (`pkg/cli/`)

- [x] 3.1 Refactor `pkg/cli/cli.go` to extract shared engine lifecycle handlers (`list`, `list-remote`, `install`, `use`, `current`, `update`, `enable`, `disable`, `env`, `cache clean`, `uninstall`) parameterized for `php` and `go` while preserving `php ext` and strict legacy bare-command rejection.
- [x] 3.2 Wire `yawps go <subcommand>` (`go.exe version` in `current`, `--arch`/`--amd64`/`--x64`/`--386`/`--x86`/`--arm64`/`--unstable`/`--all`/`--limit`/`--no-use` flags, `PathEntry` + `GOROOT` + detected `GOPATH` display in `go env`, `uninstall` TTY confirmation and `--clean-cache`/`--no-switch`/`-y`), and update `yawps status` and `yawps --help`.
- [x] 3.3 Expand `pkg/cli/cli_test.go` to verify `yawps status` with `php` + `go`, `yawps go list|list-remote|use|enable|disable|env|cache|uninstall` flag parsing, and non-zero exit codes on invalid/missing Go arguments.

## 4. Generalize Desktop GUI to Capability-Driven Multi-Engine Page (`src/gui/renderer/`)

- [x] 4.1 Refactor `src/gui/renderer/index.html` and `src/gui/renderer/styles.css` to replace the PHP-hardcoded Engine Page with a capability-driven Engine Page hosting `PHP` and `Go` (`ENGINES` sidebar dynamic, `Composer` retained under `TOOLS`), adding Go Download channel/arch/branch/search filters, capability-gated sub-tabs (reserving future `go-settings` and `go-tools` slots), and `Environment & PATH` `PathEntry` + `EnvVars` (`GOROOT`, `GOPATH`) display.
- [x] 4.2 Refactor `src/gui/renderer/app.js` to track per-engine workspace/release/update/filter state, switch between `engine:php` and `engine:go` lazily fetching remote catalogs/updates, render Go-appropriate Installed/Download/Uninstall copy without `php.ini`/Extensions assumptions, match `activeLocations` by exact directory equality against `pathEntry || currentLink`, and update the CLI Cheat Sheet dynamically for the active engine.
- [x] 4.3 Update and expand `test/renderer.test.js` covering multi-engine sidebar switching (`engine:php` <-> `engine:go` <-> `tool:composer`), capability-gated sub-tabs, Go release filtering (`stable` vs `unstable`, `amd64`/`386`/`arm64`), Go `EnvVars` + `PathEntry` exact-match rendering, and Model A `TOOLS -> Composer` isolation.

## 5. Documentation & End-to-End Verification

- [x] 5.1 Update `README.md` (documenting `yawps go ...` CLI commands, `engines/go/` storage, and Go workspace features) and `TODO.md` (recording Change 1 completion and remaining Tier 2 `add-golang-settings` / Tier 3 `add-golang-tools` items).
- [x] 5.2 Run automated tests and Windows-targeted static checks from repo root: `GOOS=windows GOARCH=amd64 go vet ./...`, `GOOS=windows GOARCH=amd64 go build ./...`, `go test -race ./...`, `node --check src/gui/renderer/bridge.js src/gui/renderer/app.js test/renderer.test.js`, `node --test test/renderer.test.js`, and `npx -y @fission-ai/openspec validate add-golang-engine --strict`.
- [x] 5.3 Run Windows 10/11 build and runtime smoke checks (`build.cmd`, `yawps.exe --version`, `yawps.exe status`, `yawps.exe go list-remote --limit 5`, `yawps.exe go install` / `use` / `current` / `env` / `disable` / `enable`, and GUI smoke verification across `ENGINES -> PHP`, `ENGINES -> Go`, `TOOLS -> Composer`, Light/Dark modes, and `900x640` / `1100x780` bounds). *(Verified via GitHub Actions workflow run #48568073659 per user confirmation.)*
