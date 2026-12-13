package pkgman

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"yawps/pkg/platform"
	"yawps/pkg/runtime"
)

// ManagerDetector resolves a manager's status without spawning adapters.
type ManagerDetector func(id string) (PackageManagerStatus, error)

// Tool implements runtime.Tool for Node package managers.
type Tool struct {
	registry *runtime.Registry
	paths    *platform.Paths
	env      *platform.EnvManager

	runManagerCommand     CommandRunner
	runCorepackCommand    CommandRunner
	streamManagerCommand  StreamRunner
	streamCorepackCommand StreamRunner
	lookPath              func(string) (string, error)
	lookupEnv             func(string) (string, bool)
	userHomeDir           func() (string, error)
	managerDetector       ManagerDetector

	mu              sync.RWMutex
	stateMu         sync.Mutex
	managerLocks    map[string]*sync.Mutex
	cleanupWarnings []string
}

var _ runtime.Tool = (*Tool)(nil)

func NewTool(reg *runtime.Registry) *Tool {
	var paths *platform.Paths
	var env *platform.EnvManager
	if reg != nil {
		paths = reg.Paths()
		env = reg.Env()
	} else {
		paths = platform.DefaultPaths()
		env = platform.DefaultEnvManager()
	}
	return newTool(paths, env, reg)
}

func newTool(paths *platform.Paths, env *platform.EnvManager, reg *runtime.Registry) *Tool {
	if paths == nil {
		paths = platform.DefaultPaths()
	}
	if env == nil {
		env = platform.DefaultEnvManager()
	}
	return &Tool{
		registry:              reg,
		paths:                 paths,
		env:                   env,
		runManagerCommand:     defaultCommandRunner,
		runCorepackCommand:    defaultCommandRunner,
		streamManagerCommand:  defaultStreamRunner,
		streamCorepackCommand: defaultStreamRunner,
		lookPath:              exec.LookPath,
		lookupEnv:             os.LookupEnv,
		userHomeDir:           os.UserHomeDir,
		managerLocks:          make(map[string]*sync.Mutex),
	}
}

func (t *Tool) ID() string              { return "pkgman" }
func (t *Tool) DisplayName() string     { return "Node Package Managers" }
func (t *Tool) DependsOnEngine() string { return "node" }

func (t *Tool) ShimsDir() string {
	return filepath.Join(t.paths.ToolDir("pkgman"), "shims")
}

func (t *Tool) StatePath() string {
	return filepath.Join(t.paths.ToolDir("pkgman"), "state.json")
}

func (t *Tool) Summary(reg *runtime.Registry) runtime.ToolSummary {
	ok, current, message := t.dependency(reg)
	cfg, _ := platform.LoadConfig(t.paths)
	enabled := cfg.ToolSettings("pkgman").Enabled
	installed := false
	version := ""
	if status, err := t.detectManagerStatus("npm"); err == nil {
		installed = status.Available
		version = status.Version
	}
	if current != nil && version == "" {
		version = current.Version
	}
	return runtime.ToolSummary{
		ID:                  t.ID(),
		DisplayName:         t.DisplayName(),
		Installed:           installed,
		Version:             version,
		Enabled:             enabled,
		DependsOnEngine:     t.DependsOnEngine(),
		DependencySatisfied: ok,
		DependencyMessage:   message,
	}
}

func (t *Tool) Cleanup() (pathRemoved bool, envVarsRemoved bool, err error) {
	return t.cleanupAll()
}

func (t *Tool) CleanupWarnings() []string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	out := make([]string, len(t.cleanupWarnings))
	copy(out, t.cleanupWarnings)
	return out
}

func (t *Tool) setCleanupWarnings(warnings []string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cleanupWarnings = append([]string(nil), warnings...)
}

func (t *Tool) dependency(reg *runtime.Registry) (bool, *runtime.VersionInfo, string) {
	if reg == nil {
		reg = t.registry
	}
	if reg != nil {
		return reg.CheckDependency("node")
	}
	ctx := t.nodeContext()
	if !ctx.Enabled {
		return false, nil, "Node.js engine is disabled. Enable Node.js first."
	}
	if ctx.CurrentLink == "" || ctx.NodeExe == "" {
		return false, nil, "No active Node.js version selected. Install or switch to a Node.js version first."
	}
	current := &runtime.VersionInfo{
		ID:             ctx.ID,
		EngineID:       "node",
		Path:           ctx.CurrentLink,
		Version:        ctx.Version,
		Arch:           ctx.Arch,
		ExecutablePath: ctx.NodeExe,
		IsActive:       true,
		Meta:           ctx.Meta,
	}
	return true, current, ""
}

func (t *Tool) managerLock(id string) *sync.Mutex {
	t.mu.Lock()
	defer t.mu.Unlock()
	key := strings.ToLower(strings.TrimSpace(id))
	if t.managerLocks == nil {
		t.managerLocks = make(map[string]*sync.Mutex)
	}
	lock, ok := t.managerLocks[key]
	if !ok {
		lock = &sync.Mutex{}
		t.managerLocks[key] = lock
	}
	return lock
}

func (t *Tool) execManager(spec CommandSpec) CommandResult {
	spec = t.withOfflineCorepackEnv(spec)
	if t.runManagerCommand == nil {
		return defaultCommandRunner(spec)
	}
	return t.runManagerCommand(spec)
}

// withOfflineCorepackEnv forces passive manager probes offline so an external
// Corepack shim cannot download a missing manager during status/list/settings.
// Streaming mutations stay online so install/update/set-version can provision.
func (t *Tool) withOfflineCorepackEnv(spec CommandSpec) CommandSpec {
	env := make(map[string]string, len(spec.Env)+1)
	for key, value := range spec.Env {
		env[key] = value
	}
	env["COREPACK_ENABLE_NETWORK"] = "0"
	spec.Env = env
	return spec
}

func (t *Tool) execCorepack(spec CommandSpec) CommandResult {
	if t.runCorepackCommand == nil {
		return defaultCommandRunner(spec)
	}
	return t.runCorepackCommand(spec)
}

func (t *Tool) streamManager(spec CommandSpec, onLine func(string)) (string, error) {
	if t.streamManagerCommand == nil {
		return defaultStreamRunner(spec, onLine)
	}
	return t.streamManagerCommand(spec, onLine)
}

func (t *Tool) streamCorepack(spec CommandSpec, onLine func(string)) (string, error) {
	if t.streamCorepackCommand == nil {
		return defaultStreamRunner(spec, onLine)
	}
	return t.streamCorepackCommand(spec, onLine)
}

func (t *Tool) lookupPath(name string) (string, error) {
	if t.lookPath == nil {
		return exec.LookPath(name)
	}
	return t.lookPath(name)
}

func (t *Tool) lookup(name string) (string, bool) {
	if t.lookupEnv == nil {
		return os.LookupEnv(name)
	}
	return t.lookupEnv(name)
}

func (t *Tool) homeDir() (string, error) {
	if t.userHomeDir == nil {
		return os.UserHomeDir()
	}
	return t.userHomeDir()
}

func (t *Tool) managerForID(id string) (Manager, error) {
	switch strings.ToLower(strings.TrimSpace(id)) {
	case "npm":
		return t.npmManager(), nil
	case "pnpm":
		return t.pnpmManager(), nil
	case "yarn":
		return t.yarnManager(), nil
	default:
		return nil, fmt.Errorf("unsupported package manager '%s'", id)
	}
}

func (t *Tool) requireDependency() error {
	ok, _, message := t.dependency(t.registry)
	if !ok {
		if strings.TrimSpace(message) == "" {
			message = "Node.js is not available; activate a Node.js version first"
		}
		return fmt.Errorf("%s", message)
	}
	return nil
}

func (t *Tool) requireManager(managerID string) error {
	if err := t.requireDependency(); err != nil {
		return err
	}
	status, err := t.detectManagerStatus(managerID)
	if err != nil {
		return err
	}
	if status.Available {
		return nil
	}
	if status.Source == "corepack-disabled" {
		return fmt.Errorf("%s is installed through Corepack but YAWPS shims are disabled; run: yawps corepack enable", status.DisplayName)
	}
	return fmt.Errorf("%s is not available; install it or enable Corepack shims", status.DisplayName)
}

func (t *Tool) detectManagerStatus(id string) (PackageManagerStatus, error) {
	if t.managerDetector != nil {
		return t.managerDetector(id)
	}
	manager, err := t.managerForID(id)
	if err != nil {
		return PackageManagerStatus{}, err
	}
	return manager.Detect()
}

// SetCommandRunnersForTesting overrides manager and Corepack command execution.
func (t *Tool) SetCommandRunnersForTesting(manager, corepack CommandRunner) {
	if manager != nil {
		t.runManagerCommand = manager
	}
	if corepack != nil {
		t.runCorepackCommand = corepack
	}
}

// SetStreamRunnersForTesting overrides manager and Corepack streaming execution.
func (t *Tool) SetStreamRunnersForTesting(manager, corepack StreamRunner) {
	if manager != nil {
		t.streamManagerCommand = manager
	}
	if corepack != nil {
		t.streamCorepackCommand = corepack
	}
}

// SetLookPathForTesting overrides executable PATH lookup.
func (t *Tool) SetLookPathForTesting(fn func(string) (string, error)) {
	if fn != nil {
		t.lookPath = fn
	}
}

// SetLookupEnvForTesting overrides environment lookup used for manager paths.
func (t *Tool) SetLookupEnvForTesting(fn func(string) (string, bool)) {
	if fn != nil {
		t.lookupEnv = fn
	}
}

// SetUserHomeDirForTesting overrides user home-directory resolution.
func (t *Tool) SetUserHomeDirForTesting(fn func() (string, error)) {
	if fn != nil {
		t.userHomeDir = fn
	}
}

// SetManagerDetectorForTesting overrides manager detection.
func (t *Tool) SetManagerDetectorForTesting(fn ManagerDetector) {
	if fn != nil {
		t.managerDetector = fn
	}
}

// SetRegistryForTesting attaches a registry used for Node dependency checks.
func (t *Tool) SetRegistryForTesting(reg *runtime.Registry) {
	t.registry = reg
}
