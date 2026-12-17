# Spec Delta

## ADDED Requirements

### Requirement: Dart and Flutter Test, CI and Documentation Coverage

The build and verification baseline SHALL add Go unit tests for `pkg/engines/dart` and `pkg/engines/flutter`, CLI and renderer tests, Windows-targeted `go vet`/`go test` checks, non-destructive CI smoke checks, and `README.md`/`TODO.md` updates without introducing new Go module dependencies, npm packages, or build toolchains.

#### Scenario: Windows-Targeted Go Checks Exercise Dart and Flutter Packages

- **WHEN** `GOOS=windows GOARCH=amd64 go vet ./...` and `go test ./...` run in the repository root
- **THEN** they exit `0`, and `pkg/engines/dart`, `pkg/engines/flutter`, `pkg/platform`, `pkg/runtime`, and `pkg/cli` suites cover GCS SemVer sorting, `releases_windows.json` parsing, `.sha256sum`/inline SHA-256 verification and mismatch aborts, `StripPrefix` extraction, `dart.exe`/`dart.bat` shadowing detection, `.bat` `cmd.exe /c` invocation, same-minor updates, and uninstall/cleanup

#### Scenario: Renderer Tests, CI Smoke Checks and Documentation Stay Aligned

- **WHEN** `node --check src/gui/renderer/app.js`, `npm test`, and `.github/workflows/build-windows.yml` smoke steps run
- **THEN** syntax and renderer tests validate `dart` and `flutter` views, filter bars, metadata badges, read-only env tags, and cheat sheets, CI adds non-destructive `yawps dart list` and `yawps flutter list` smoke checks exiting `0` on an empty workspace, and `README.md`/`TODO.md` document both engines with zero new `go.mod` or `package.json` dependencies
