# Spec Delta

## ADDED Requirements

### Requirement: Go Tools Sub-Tab, Popular Tool Chips and Streaming Output Console

Inside the active **Engine Page** when `ENGINES -> Go` is selected, `#tab-go-tools` (`data-cap="go-tools"`) SHALL manage global Go binaries with degraded offline safety, a `Go Bin Dir` User `PATH` toggle, 8 scoped `.go-tool-chip` presets, exact-drift `Stale` and on-demand `Outdated` badges, `Update All` / `Rebuild All Stale`, `#modal-confirm` deletion, and a streaming `#go-tools-console-drawer`.

#### Scenario: Go Tools Sub-Tab Gates by Capability and Supports Degraded Offline Mode

- **WHEN** switching between `ENGINES -> PHP` and `ENGINES -> Go`, or viewing `ENGINES -> Go -> Go Tools` while Go is disabled/inactive (`dependencySatisfied === false`)
- **THEN** `.sub-tab-btn[data-cap="go-tools"]` (`Go Tools`) appears only for engines advertising `"go-tools"` (`go`, positioned between `Go Settings` and `Environment & PATH`) while keeping `TOOLS -> Composer` untouched
- **AND** when `dependencySatisfied === false`, `#go-tools-dependency-alert` displays prominently and `Install`, `Check Updates`, `Update`, `Rebuild`, `Update All`, and `Rebuild All Stale` disable cleanly, while fallback `goBinDir`, `Open Bin Folder`, User `PATH` toggle, inspected binaries, and `Remove` remain enabled

#### Scenario: Eight Scoped Popular Tool Chips Populate Go Tool Input Safely

- **WHEN** the user clicks any of the 8 popular tool chips (`.go-tool-chip` for `gopls`, `dlv`, `staticcheck`, `govulncheck`, `air`, `gofumpt`, `goimports`, `golangci-lint`) inside `#tab-go-tools`
- **THEN** `#input-go-tool-pkg` populates with that tool's canonical `@latest` install path and focuses ready for `Install Tool` without modifying `#input-pkg-name` on the Composer page

#### Scenario: Installed Tool Cards Render Drift/Update Badges, Batch Actions and Escaped Metadata

- **WHEN** `renderGoTools()` renders binaries returned by `goGetTools()` or `goCheckToolUpdates()` and the user deletes a tool or triggers batch `Update All` / `Rebuild All Stale`
- **THEN** cards escape all fields via `escapeHtml()`, render `Stale` (exact `GoVersion` mismatch), `Update: vX.Y.Z`, and `Local Build`/`Non-Go Binary` badges with matching enabled buttons, clicking `Remove` confirms via Brutalist `#modal-confirm` before invoking `goRemoveTool({ name })`, and `Environment & PATH` Go CLI Cheat Sheet includes `yawps go tools` rows with zero emojis or external CDNs

#### Scenario: Streaming Console Drawer Captures go-tools Log Events Exclusively

- **WHEN** `goInstallTool`, `goUpdateTools`, or `goRebuildTools` runs and emits `tool-log` events with `toolId: "go-tools"`
- **THEN** `#go-tools-console-drawer` opens with spinner visible and appends only `data.toolId === "go-tools"` lines in terminal monospace styling without leaking into `#composer-console-output`
