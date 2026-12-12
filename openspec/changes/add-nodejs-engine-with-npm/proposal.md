# Proposal

> Historical name: the change folder remains `add-nodejs-engine-with-npm` for continuity, but the scope now includes npm, pnpm, Yarn, and Corepack. npm remains the default package manager.
>
> Compatibility note: the modified GUI requirement also corrects the pre-existing Go capability text to include `go-tools`; this is an intentional documentation fix, not a Go behavior change.

## Why

YAWPS manages PHP + Composer and Go, but not Node.js or the Node package-manager ecosystem. npm is bundled with Node, yet pnpm and Yarn are mainstream alternatives, Yarn 2+ is project-local by design, and Corepack is absent from Node 25+. A single capability-aware package-manager tool avoids pretending every manager has npm-style global packages while still giving npm, pnpm, and Yarn Classic first-class global workflows.

## What Changes

- Keep the lifecycle-only **Node.js engine** (`installed`, `download`, `env`) unchanged: LTS-first catalog, verified `.zip` install, junction switching, root `PATH`, major-scoped updates, environment status, cache, and uninstall.
- Add a unified **`TOOLS -> Node Package Managers`** tool (`id: "pkgman"`, `DependsOnEngine() == "node"`) exposing capability-aware **npm**, **pnpm**, and **Yarn** adapters. The earlier npm-only draft was never implemented; this change adds the manager tool fresh.
- **npm adapter**: implement the specified behavior — bundled npm, effective prefix `NPM_CONFIG_PREFIX` → user `.npmrc` → `%APPDATA%\npm`, curated `.npmrc`, global packages, cache, global-bin PATH, and ABI drift.
- **pnpm adapter**: full global package management, `PNPM_HOME` (default `%LOCALAPPDATA%\pnpm`), `pnpm bin -g`, store maintenance, read-only `pnpm config.yaml`, shared user `.npmrc` curated keys, and an explicit warning that `pnpm runtime` can manage Node outside YAWPS (never invoked by YAWPS).
- **Yarn adapter**: Yarn Classic (1.x) supports global packages, read-only `.yarnrc`, cache, and PATH; Yarn Modern (2+) is project-local-only with no global packages, read-only `.yarnrc.yml`, Corepack shims, and `yarn dlx` guidance.
- **Corepack**: detect bundled (Node < 25), npm-prefix, or PATH Corepack; bootstrap through npm when absent; install manager versions, enable YAWPS-owned shims, disable, and clean the Corepack cache. The YAWPS shims directory is the only new PATH entry Corepack adds; manager PATH toggles are separate.
- Add manager-scoped DTOs and **15 `Pkgman*` RPCs**, per-manager drift/state under `<baseDir>/tools/pkgman/state.json`, and manager conflict reporting.
- Add **CLI groups** `yawps npm ...`, `yawps pnpm ...`, `yawps yarn ...`, `yawps corepack ...`, and `yawps pkgman status`; the install verb remains `install`.
- Add a **Node Package Managers GUI view** with a manager selector, persistent status header, `Packages`/`Settings`/`Environment & Cache` sub-tabs, Corepack card, Yarn Modern notice, per-manager console, drift banner, conflict warning, and cleanup modal.
- Use manager-independent presets (`typescript`, `ts-node`, `eslint`, `prettier`, `nodemon`, `serve`, `tsx`, `vitest`) and reject reserved package names (`npm`, `pnpm`, `yarn`, `yarnpkg`, `corepack`) with Node/Corepack provisioning guidance.
- Add manager-matrix tests, renderer tests, CI smoke checks, and README/TODO coverage.
- Explicitly **no direct pnpm/Yarn installs**, **no npm self-update**, **no project-local `node_modules` management**, **no project file edits**, **no Bun/vlt/aube/upm**, and no breaking changes. PHP, Go, Composer, Node lifecycle behavior, and existing RPC/event contracts remain additive.

## Capabilities

### New Capabilities

- `nodejs-engine-lifecycle`: Owns the Node.js engine lifecycle (catalog, LTS/Current/All channels, query resolution, verified install/extraction, junction switching, `PATH`, major-scoped updates, uninstall, cache, environment status) under `pkg/engines/nodejs`. This capability is unchanged by the package-manager revision.
- `node-package-managers`: Owns the unified `pkgman` companion tool, manager adapters for npm/pnpm/Yarn, capability detection, per-manager global packages/settings/cache/PATH/drift, Corepack bootstrap/shims/version provisioning, manager state, conflicts, and safe cleanup under `pkg/tools/pkgman`. Replaces the former npm-only capability.

The new capability is justified because package-manager behavior is durable and distinct from the Node runtime: each manager has different global-package, settings, cache, PATH, version-provisioning, and Node-authority semantics. Keeping one capability for all managers avoids fragmenting near-identical package operations and explicitly models Yarn Classic vs Modern and Corepack.

### Modified Capabilities

- `engine-and-tool-registry`: Register Node and the unified `pkgman` tool, extend workspace summaries/health, and include YAWPS-owned manager PATH entries and Corepack shims in `FullCleanup`.
- `cli-interface`: Include `pkgman` in status/help; add `pnpm`, `yarn`, and `corepack` groups while adding the `npm` and Node groups defined in this change.
- `desktop-gui-workspace`: Add the Node Package Managers page, manager selector, Corepack card, Yarn Modern notice, per-manager console/drift/conflict/cleanup, and updated sidebar/cheat sheet.
- `platform-runtime-and-storage`: Add `tools/pkgman` state and shims, external npm/pnpm/Yarn/Corepack paths, 15 `Pkgman*` RPCs in `window.api`, config `tools.pkgman`, `Meta` DTO propagation, and shared hidden/streaming helpers for managers.
- `portable-build-and-packaging`: Extend tests, CI, README/TODO coverage to the manager matrix and Corepack without adding a new build toolchain.

The former npm-only capability is removed because its behavior is now owned by `node-package-managers`; no separate npm capability remains.

## Impact

- **Go/Wails**: `main.go` (register Node + `pkgman`), `app.go` (`App`/`NewApp`, 15 `Pkgman*` RPCs), `pkg/engines/nodejs/` (unchanged lifecycle), `pkg/tools/pkgman/` (adapter interface, npm/pnpm/Yarn adapters, Corepack service, state, cleanup), `pkg/runtime/types.go` (`Meta`), `pkg/cli/cli.go` (`node`, `npm`, `pnpm`, `yarn`, `corepack`, `pkgman` groups), `pkg/platform/config.go` (`node` engine and `pkgman` tool defaults), shared hidden/streaming command helpers.
- **Node/Electron**: Runtime is retired; no new Electron code. Node.js the managed runtime is unrelated to the retired Electron host.
- **Shared UI**: `src/gui/renderer/app.js`, `index.html`, `styles.css`, `bridge.js`, `test/renderer.test.js`, and generated `src/gui/renderer/wailsjs/` (`App.js`, `App.d.ts`, `models.ts`). Use `Pkgman*` and manager DTOs rather than npm-only RPC/DTO names.
- **Build/test/docs**: `README.md`, `TODO.md`, `.github/workflows/build-windows.yml`, new `*_test.go` suites for Node and `pkgman`, manager-matrix renderer tests, `GOOS=windows GOARCH=amd64 go vet ./...`, `go test ./...`, `node --check`, `npm test`, and `openspec validate --all --strict`.
- **Windows APIs / zero-UAC**: NTFS junctions for `engines/node/current`, `HKCU\Environment\Path` edits preserving `REG_EXPAND_SZ`, `WM_SETTINGCHANGE`, hidden subprocesses for `node.exe`, npm/pnpm/Yarn, and Corepack, and zero UAC elevation.
- **External endpoints**: `https://nodejs.org/dist/index.json`, Node checksum/archive endpoints, the npm registry accessed through the selected manager, and the Corepack/npm registry for Corepack bootstrap and manager versions. No new Go module dependencies.
- **Out of scope**: Bun (future engine), vlt/aube/upm (emerging managers), direct pnpm/Yarn installation via npm global, npm self-update, project-local `node_modules` management, and editing project `package.json`/`.yarnrc.yml`.
- **Historical name**: the change directory stays `add-nodejs-engine-with-npm`; npm remains the default manager.
