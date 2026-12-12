# Spec Delta

## ADDED Requirements

### Requirement: Node and Node Package Manager Test, CI and Documentation Coverage

The build and verification baseline SHALL add Go unit tests for Node and `pkgman`, renderer tests for the manager matrix, Windows-targeted static checks, CI smoke checks for Node and all manager groups, and README/TODO coverage, without adding a new build toolchain or Go module dependency.

#### Scenario: Windows-Targeted Go Checks Cover New Packages

- **WHEN** `GOOS=windows GOARCH=amd64 go vet ./...` and `GOOS=windows GOARCH=amd64 go test ./...` run in the repository root
- **THEN** they exit `0`, and `pkg/engines/nodejs` plus `pkg/tools/pkgman` suites exercise catalog/install/switch/update/uninstall, manager detection, npm/pnpm/Yarn Classic/Yarn Modern adapters, reserved-name rejection, manager-independent presets, Corepack resolver/install/enable/disable/set-version, read-only status exit `0`, outdated exit-code-1-as-data and Yarn Classic degradation, manager status/drift/state/PATH ownership, settings masking, global package operations, cache capability matrix, conflicts, and cleanup

#### Scenario: Renderer Tests and Syntax Checks Cover Node and Manager Views

- **WHEN** `node --check` runs on modified `src/gui/renderer/*.js` files and `npm test` runs
- **THEN** syntax checks exit `0`, and renderer tests cover Node sub-tab capability gating, `Meta` badges, `TOOLS -> Node Package Managers`, manager selector switching, npm/pnpm/Yarn Classic/Yarn Modern panes, Corepack card, Yarn Modern notice, per-manager drift/conflict/cleanup, escaping, and `toolId` log isolation for `npm`, `pnpm`, `yarn`, and `corepack`

#### Scenario: CI Smoke Tests Exercise Node and Manager Commands

- **WHEN** `.github/workflows/build-windows.yml` runs
- **THEN** the Windows job keeps `go vet`, `go test`, renderer checks, and `wails build`, and adds non-destructive smoke checks for `yawps --help`, `yawps status`, `yawps node list`, `yawps pkgman status`, `yawps npm status`, `yawps pnpm status`, `yawps yarn status`, and `yawps corepack status` that tolerate an empty workspace and missing managers by reporting unavailable managers without a non-zero exit and without requiring downloads

#### Scenario: Documentation Covers the Manager Matrix Without a New Build Toolchain

- **WHEN** inspecting `README.md`, `TODO.md`, `go.mod`, and repository build scripts
- **THEN** `README.md` documents `ENGINES -> Node`, `TOOLS -> Node Package Managers`, `engines/node` and `tools/pkgman` storage, the `yawps node`/`npm`/`pnpm`/`yarn`/`corepack`/`pkgman` groups, npm/pnpm/Yarn/Corepack differences, and Yarn Modern project-local behavior, `TODO.md` records remaining risks, and no new Go module, Node package dependency, bundler, or build script is introduced

#### Scenario: Offline and Failure Paths Remain Tested

- **WHEN** the test suites simulate an unreachable Node catalog, missing or mismatched `SHASUMS256.txt`, missing npm CLI JS fallback, absent Corepack, failed Corepack bootstrap, missing pnpm/Yarn, unreachable manager registries, Yarn Modern global-mutation refusal, manager shim conflicts, and malformed manager configs/state
- **THEN** each case returns a descriptive error or degraded result without panicking, deleting unrelated files, editing project files, or mutating registry state
