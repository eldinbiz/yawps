# Tasks

## 1. Platform Config & Launcher Preparation

- [x] 1.1 Update `pkg/platform/config.go` (`DefaultConfig` and `normalize`) so `engines.dart` and `engines.flutter` default to `enabled: true` without altering existing config entries, and verify `go test -race ./pkg/platform` passes with legacy-config normalization test cases.
- [x] 1.2 Update `pkg/cli/cli.go` (`handleEngineCurrent`) so `.bat`/`.cmd` launchers invoke via `cmd.exe /c` on Windows with inherited `Stdout`/`Stderr`, and verify `GOOS=windows GOARCH=amd64 go vet ./pkg/cli` and unit tests pass.

## 2. Dart Engine Lifecycle (`pkg/engines/dart`)

- [x] 2.1 Implement `pkg/engines/dart/engine.go` and `pkg/engines/dart/releases.go` for GCS prefix catalog discovery (`stable` + `beta`, `nextPageToken` pagination, `latest/` filtering, SemVer descending sort) and release lookup (`latest`, `stable`, `beta`, explicit `dev`, `major.minor`, `x64`/`arm64`/`ia32` + `x86`/`386` aliases), and verify `go test ./pkg/engines/dart` passes against mocked GCS responses.
- [x] 2.2 Implement `pkg/engines/dart/{installer,switcher,updater,uninstaller}.go` for `.sha256sum` verification, `StripPrefix: "dart-sdk/"` extraction, `.yawps-dart.json` sidecars, `engines/dart/current\bin` PATH-only switching, `ScanExecutableLocations("dart.exe", "dart.bat")` shadowing detection, read-only `PUB_CACHE`, same-`major.minor` updates, `CleanCache`, and `Uninstall`, and verify `go test -race ./pkg/engines/dart` passes across install, checksum abort, shadowing, enable/disable, update, and uninstall scenarios.

## 3. Flutter Engine Lifecycle (`pkg/engines/flutter`)

- [x] 3.1 Implement `pkg/engines/flutter/engine.go` and `pkg/engines/flutter/releases.go` for `releases_windows.json` catalog fetching (`30s` timeout, `stable` + `beta`, `x64`-only, inline `sha256`, `dart_sdk_version`/`hash`/`release_date` metadata) and query resolution (rejecting non-`x64` architectures), and verify `go test ./pkg/engines/flutter` passes against mocked release JSON.
- [x] 3.2 Implement `pkg/engines/flutter/{installer,switcher,updater,uninstaller}.go` for `60m` download timeout, inline SHA-256 verification, `StripPrefix: "flutter/"` extraction, `.yawps-flutter.json` sidecars, `engines/flutter/current\bin` PATH-only switching without writing `FLUTTER_ROOT`, read-only `FLUTTER_ROOT` (external override flag) + `PUB_CACHE` + non-blocking `GIT_PATH` detection, same-`major.minor` hotfixes, `CleanCache`, and `Uninstall`, and verify `go test -race ./pkg/engines/flutter` passes across offline, missing-Git, external-`FLUTTER_ROOT`, update, and lock-error scenarios.

## 4. Workspace Registration & CLI Integration

- [x] 4.1 Register `dart` and `flutter` in `workspace.go` (`buildWorkspace` order `php`, `go`, `node`, `dart`, `flutter`), verify `WorkspaceHealth` (`dart.bat` shadowing warnings) and `FullCleanup` decouple both engines cleanly, and verify `go test -race ./...` passes across `pkg/runtime` and root `app_test.go`.
- [x] 4.2 Implement `pkg/cli/dart.go` and `pkg/cli/flutter.go` and update `pkg/cli/cli.go` (`Runner.Run`, `resolveEngine`, `printHelp`) for `yawps dart` and `yawps flutter` subcommands and flags; add CLI unit tests covering `status`, `--help`, `list-remote`, `install`, `use`, `current` (`.bat`), `update`, `enable`/`disable`, `env`, `cache clean`, `uninstall`, and non-zero exit codes, and verify `go test -race ./pkg/cli` passes.

## 5. Desktop GUI Renderer & Interactive Views

- [x] 5.1 Update `src/gui/renderer/index.html`, `src/gui/renderer/app.js`, and `src/gui/renderer/styles.css` to add `dart` and `flutter` in `ENGINE_METADATA`, `#dart-download-filters` and `#flutter-download-filters`, Flutter bundled-Dart metadata badges, read-only `PUB_CACHE`/`FLUTTER_ROOT`/`GIT_PATH` tags, `dart.bat` shadowing indicator, `escapeHtml()` sanitization, and CLI cheat sheets, and verify `node --check src/gui/renderer/bridge.js src/gui/renderer/app.js` exits `0`.
- [x] 5.2 Add renderer unit tests in `test/renderer.test.js` covering `dart` and `flutter` sidebar navigation, capability-gated tabs (`installed`, `download`, `env`), Download filters, bundled Dart badges, shadowing/external-`FLUTTER_ROOT` display, HTML escaping, and CLI cheat sheets, and verify `node --check test/renderer.test.js` and `npm test` pass.

## 6. CI, Documentation & Integration Verification

- [x] 6.1 Update `.github/workflows/build-windows.yml` with non-destructive `yawps dart list` and `yawps flutter list` smoke checks, and document `ENGINES -> Dart` and `ENGINES -> Flutter` storage, CLI commands, `dart.bat` shadowing, `FLUTTER_ROOT`, `git` prerequisite, and `flutter upgrade` drift notes in `README.md` and `TODO.md`.
- [x] 6.2 Run full cross-platform and OpenSpec verification (`GOOS=windows GOARCH=amd64 go vet ./...`, `GOOS=windows GOARCH=amd64 go build ./...`, `go test -race ./...`, `node --check src/gui/renderer/bridge.js src/gui/renderer/app.js test/renderer.test.js`, `npm test`, and `openspec validate --all --strict`) and confirm all checks exit `0` with zero new `go.mod` or `package.json` dependencies.

## Workflow follow-up

- Review generated artifacts under `openspec/changes/add-dart-and-flutter-engines/` and run `/openspec-apply-change` when ready to implement.
- Archive the change (`openspec archive` / `/openspec-archive-change`) once implementation and verification on Windows are complete.
