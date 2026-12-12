package runtime

import (
	"fmt"
	"os"
	"strings"
	"sync"

	"yawps/pkg/platform"
)

// Registry manages registered engines, companion tools, configuration state, and workspace aggregation.
type Registry struct {
	mu              sync.RWMutex
	paths           *platform.Paths
	env             *platform.EnvManager
	junctions       platform.JunctionOps
	enginesOrder    []string
	engines         map[string]Engine
	toolsOrder      []string
	tools           map[string]Tool
	migrationStatus platform.MigrationStatus
}

func NewRegistry(paths *platform.Paths, env *platform.EnvManager, junctions platform.JunctionOps) *Registry {
	if paths == nil {
		paths = platform.DefaultPaths()
	}
	if env == nil {
		env = platform.DefaultEnvManager()
	}
	if junctions == nil {
		junctions = platform.NewDefaultJunctionOps()
	}
	return &Registry{
		paths:     paths,
		env:       env,
		junctions: junctions,
		engines:   make(map[string]Engine),
		tools:     make(map[string]Tool),
		migrationStatus: platform.MigrationStatus{
			Status: "ok",
		},
	}
}

func (r *Registry) Paths() *platform.Paths {
	return r.paths
}

func (r *Registry) Env() *platform.EnvManager {
	return r.env
}

func (r *Registry) Junctions() platform.JunctionOps {
	return r.junctions
}

func (r *Registry) RegisterEngine(e Engine) {
	r.mu.Lock()
	defer r.mu.Unlock()
	id := strings.ToLower(strings.TrimSpace(e.ID()))
	if _, exists := r.engines[id]; !exists {
		r.enginesOrder = append(r.enginesOrder, id)
	}
	r.engines[id] = e
}

func (r *Registry) RegisterTool(t Tool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	id := strings.ToLower(strings.TrimSpace(t.ID()))
	if _, exists := r.tools[id]; !exists {
		r.toolsOrder = append(r.toolsOrder, id)
	}
	r.tools[id] = t
}

func (r *Registry) GetEngine(id string) (Engine, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	key := strings.ToLower(strings.TrimSpace(id))
	e, ok := r.engines[key]
	if !ok {
		return nil, fmt.Errorf("unknown engine '%s'", id)
	}
	return e, nil
}

func (r *Registry) GetTool(id string) (Tool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	key := strings.ToLower(strings.TrimSpace(id))
	t, ok := r.tools[key]
	if !ok {
		return nil, fmt.Errorf("unknown tool '%s'", id)
	}
	return t, nil
}

func (r *Registry) Engines() []Engine {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Engine, 0, len(r.enginesOrder))
	for _, id := range r.enginesOrder {
		out = append(out, r.engines[id])
	}
	return out
}

func (r *Registry) Tools() []Tool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Tool, 0, len(r.toolsOrder))
	for _, id := range r.toolsOrder {
		out = append(out, r.tools[id])
	}
	return out
}

func (r *Registry) RunStartupMigration() platform.MigrationStatus {
	status := platform.MigrateLegacyLayout(r.paths, r.env, r.junctions, nil)
	r.mu.Lock()
	r.migrationStatus = status
	r.mu.Unlock()
	return status
}

func (r *Registry) RetryMigration() platform.MigrationStatus {
	return r.RunStartupMigration()
}

func (r *Registry) MigrationStatus() platform.MigrationStatus {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.migrationStatus
}

func (r *Registry) IsEngineEnabled(engineID string) bool {
	cfg, err := platform.LoadConfig(r.paths)
	if err != nil {
		return true
	}
	return cfg.EngineSettings(strings.ToLower(strings.TrimSpace(engineID))).Enabled
}

// CheckDependency checks whether engineID is registered, enabled in config.json, and has an active version.
func (r *Registry) CheckDependency(engineID string) (bool, *VersionInfo, string) {
	if strings.TrimSpace(engineID) == "" {
		return true, nil, ""
	}
	eng, err := r.GetEngine(engineID)
	if err != nil {
		return false, nil, fmt.Sprintf("Required engine '%s' is not registered.", engineID)
	}
	if !r.IsEngineEnabled(engineID) {
		return false, nil, fmt.Sprintf("%s engine is currently disabled. Enable %s first.", eng.DisplayName(), eng.DisplayName())
	}
	cur := eng.GetCurrent()
	if cur == nil {
		return false, nil, fmt.Sprintf("No active %s version selected. Install or switch to a %s version first.", eng.DisplayName(), eng.DisplayName())
	}
	return true, cur, ""
}

func (r *Registry) buildEngineSummary(e Engine, cfg *platform.Config) EngineSummary {
	enabled := true
	if cfg != nil {
		enabled = cfg.EngineSettings(e.ID()).Enabled
	}
	caps := e.Capabilities()
	if caps == nil {
		caps = []string{}
	}
	installed := e.ListInstalled()
	cur := e.GetCurrent()
	ps := NormalizePathStatus(e.GetPathStatus())

	return EngineSummary{
		ID:             e.ID(),
		DisplayName:    e.DisplayName(),
		Category:       e.Category(),
		Enabled:        enabled,
		Capabilities:   caps,
		Current:        cur,
		InstalledCount: len(installed),
		PathStatus:     ps,
	}
}

func (r *Registry) GetEngineState(engineID string) (*EngineState, error) {
	eng, err := r.GetEngine(engineID)
	if err != nil {
		return nil, err
	}
	cfg, _ := platform.LoadConfig(r.paths)
	installed := eng.ListInstalled()
	if installed == nil {
		installed = []VersionInfo{}
	}
	return &EngineState{
		Summary:     r.buildEngineSummary(eng, cfg),
		Installed:   installed,
		CurrentLink: eng.CurrentLink(),
	}, nil
}

func (r *Registry) SetEngineEnabled(engineID string, enabled bool) (*EngineState, error) {
	eng, err := r.GetEngine(engineID)
	if err != nil {
		return nil, err
	}
	if enabled {
		if err := eng.Enable(); err != nil {
			return nil, err
		}
	} else {
		if err := eng.Disable(); err != nil {
			return nil, err
		}
	}
	return r.GetEngineState(engineID)
}

func (r *Registry) GetWorkspaceState() WorkspaceState {
	cfg, _ := platform.LoadConfig(r.paths)
	engines := r.Engines()
	tools := r.Tools()

	engineSummaries := make([]EngineSummary, 0, len(engines))
	health := WorkspaceHealth{
		TotalEngines:     len(engines),
		TotalTools:       len(tools),
		MigrationBlocked: r.MigrationStatus().Status == "blocked",
	}

	for _, e := range engines {
		sum := r.buildEngineSummary(e, cfg)
		engineSummaries = append(engineSummaries, sum)
		if sum.Enabled {
			health.EnabledEngines++
		}
		if sum.Enabled && sum.Current != nil {
			health.ActiveEngines++
		}
		if sum.Enabled && sum.InstalledCount > 0 {
			if !sum.PathStatus.IsInUserPath || (len(sum.PathStatus.ActiveLocations) > 0 && !sum.PathStatus.IsPrimary) {
				health.PathWarnings++
			}
		}
	}

	toolSummaries := make([]ToolSummary, 0, len(tools))
	for _, t := range tools {
		ts := t.Summary(r)
		toolSummaries = append(toolSummaries, ts)
		if ts.Installed {
			health.InstalledTools++
		}
	}

	return WorkspaceState{
		OsInfo:          platform.GetWindowsVersionInfo(),
		MigrationStatus: r.MigrationStatus(),
		Health:          health,
		Engines:         engineSummaries,
		Tools:           toolSummaries,
		BaseDir:         r.paths.BaseDir,
	}
}

// FullCleanup decouples all registered engines and tools (plus legacy PATH/junction artifacts) and optionally purges baseDir.
func (r *Registry) FullCleanup(purgeAll bool) (CleanupResult, error) {
	res := CleanupResult{Warnings: []string{}}
	var errs []string

	// 1. Decouple all engines
	pathRemovedAll := true
	junctionRemovedAll := true
	envVarsRemovedAll := true
	for _, e := range r.Engines() {
		if err := e.RemovePath(); err != nil {
			pathRemovedAll = false
			envVarsRemovedAll = false
			errs = append(errs, fmt.Sprintf("%s: %v", e.ID(), err))
		}
		if _, err := os.Lstat(e.CurrentLink()); err == nil {
			if err := r.junctions.Remove(e.CurrentLink()); err != nil {
				junctionRemovedAll = false
				errs = append(errs, fmt.Sprintf("%s junction: %v", e.ID(), err))
			}
		}
	}

	// 2. Clean up legacy flat PATH entries and junction if lingering
	if err := r.env.RemoveDirectoryFromUserPath(r.paths.LegacyCurrentLink()); err != nil {
		pathRemovedAll = false
		errs = append(errs, fmt.Sprintf("legacy current path: %v", err))
	}
	if err := r.env.RemoveDirectoryFromUserPath(r.paths.LegacyBinDir()); err != nil {
		pathRemovedAll = false
		errs = append(errs, fmt.Sprintf("legacy bin path: %v", err))
	}
	if err := r.junctions.Remove(r.paths.LegacyCurrentLink()); err != nil {
		junctionRemovedAll = false
		errs = append(errs, fmt.Sprintf("legacy junction: %v", err))
	}

	// 3. Clean up all registered tools
	for _, t := range r.Tools() {
		pRem, eRem, err := t.Cleanup()
		if !pRem {
			pathRemovedAll = false
		}
		if !eRem {
			envVarsRemovedAll = false
		}
		if err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", t.ID(), err))
		}
	}

	res.PathRemoved = pathRemovedAll
	res.JunctionRemoved = junctionRemovedAll
	res.EnvVarsRemoved = envVarsRemovedAll

	// 4. Collect cleanup warnings from engines/tools before an optional purge.
	// Concrete tools such as pkgman provide preserved-PATH warnings in task 3.12.
	for _, e := range r.Engines() {
		if warner, ok := e.(CleanupWarner); ok {
			res.Warnings = append(res.Warnings, warner.CleanupWarnings()...)
		}
	}
	for _, t := range r.Tools() {
		if warner, ok := t.(CleanupWarner); ok {
			res.Warnings = append(res.Warnings, warner.CleanupWarnings()...)
		}
	}

	// 5. Purge root baseDir if requested
	if purgeAll {
		if err := os.RemoveAll(r.paths.BaseDir); err != nil {
			errs = append(errs, fmt.Sprintf("purge %s: %v", r.paths.BaseDir, err))
		} else {
			res.BaseDirDeleted = true
		}
	}

	if len(errs) > 0 {
		return res, fmt.Errorf("%s", strings.Join(errs, "; "))
	}
	return res, nil
}
