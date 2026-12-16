package pkgman

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type corepackResolution struct {
	Command    string
	ArgsPrefix []string
	Source     string
	Version    string
	Path       string
}

func (t *Tool) resolveCorepack() corepackResolution {
	ctx := t.nodeContext()
	if ctx.CurrentLink != "" && ctx.Major > 0 && ctx.Major < 25 {
		for _, name := range []string{"corepack.cmd", "corepack.exe", "corepack"} {
			candidate := filepath.Join(ctx.CurrentLink, name)
			if fileExists(candidate) {
				return t.finishCorepackResolution(corepackResolution{Command: candidate, Source: "bundled", Path: candidate})
			}
		}
		for _, name := range []string{"corepack.js", "corepack.cjs"} {
			candidate := filepath.Join(ctx.CurrentLink, "node_modules", "corepack", "dist", name)
			if fileExists(candidate) && ctx.NodeExe != "" {
				return t.finishCorepackResolution(corepackResolution{
					Command:    ctx.NodeExe,
					ArgsPrefix: []string{candidate},
					Source:     "bundled",
					Path:       candidate,
				})
			}
		}
	}

	prefix, _, _, _ := t.npmPrefix()
	for _, name := range []string{"corepack.cmd", "corepack.exe"} {
		candidate := filepath.Join(prefix, name)
		if fileExists(candidate) {
			return t.finishCorepackResolution(corepackResolution{Command: candidate, Source: "npm", Path: candidate})
		}
	}
	for _, name := range []string{"corepack.js", "corepack.cjs"} {
		candidate := filepath.Join(prefix, name)
		if fileExists(candidate) {
			command := ctx.NodeExe
			if command == "" {
				command = "node"
			}
			return t.finishCorepackResolution(corepackResolution{
				Command:    command,
				ArgsPrefix: []string{candidate},
				Source:     "npm",
				Path:       candidate,
			})
		}
	}
	if path, err := t.lookupPath("corepack"); err == nil && strings.TrimSpace(path) != "" {
		return t.finishCorepackResolution(corepackResolution{Command: path, Source: "path", Path: path})
	}
	return corepackResolution{Source: "missing"}
}

func (t *Tool) finishCorepackResolution(res corepackResolution) corepackResolution {
	args := append(append([]string{}, res.ArgsPrefix...), "--version")
	result := t.execCorepack(CommandSpec{Name: res.Command, Args: args})
	if result.Err == nil {
		res.Version = parseManagerVersion(result.Stdout + "\n" + result.Stderr)
	}
	return res
}

func (t *Tool) corepackSpec(res corepackResolution, args []string, env map[string]string) CommandSpec {
	allArgs := append(append([]string{}, res.ArgsPrefix...), args...)
	return CommandSpec{Name: res.Command, Args: allArgs, Env: env}
}

func (t *Tool) corepackHome() string {
	if value := strings.TrimSpace(t.lookupValue("COREPACK_HOME")); value != "" {
		return filepath.Clean(value)
	}
	return filepath.Join(t.localAppDataDir(), "node", "corepack")
}

func (t *Tool) corepackStatus() CorepackStatus {
	res := t.resolveCorepack()
	state := t.loadState()
	shimsDir := t.ShimsDir()
	status := NewCorepackStatus()
	status.CorepackHome = t.corepackHome()
	status.ShimsDir = shimsDir
	status.IsShimsInPath = t.pathContainsDir(shimsDir)
	status.Enabled = state.Corepack.Enabled && state.Corepack.ShimsOwned
	status.LastAction = state.Corepack.LastAction
	status.Source = res.Source
	status.Available = res.Source != "missing"
	status.Version = res.Version
	status.Notes = []string{}

	if !status.Available {
		status.Notes = append(status.Notes, "Corepack is not available; run: yawps corepack install")
	}
	if !status.IsShimsInPath {
		status.Notes = append(status.Notes, "Corepack shims are not enabled; run: yawps corepack enable")
	}

	status.ManagedManagers = make([]CorepackManagedManager, 0, 2)
	for _, managerID := range []string{"yarn", "pnpm"} {
		entry := CorepackManagedManager{ID: managerID, Source: "missing"}
		if !status.Available {
			entry.Reason = "Corepack is not available"
			status.ManagedManagers = append(status.ManagedManagers, entry)
			continue
		}
		probe := t.execCorepack(t.corepackSpec(res, []string{managerID, "--version"}, map[string]string{"COREPACK_ENABLE_NETWORK": "0"}))
		if probe.Err != nil {
			entry.Provisioned = false
			entry.Available = false
			entry.Source = "missing"
			if recorded := state.Corepack.Provisioned[managerID]; recorded != "" {
				entry.Reason = fmt.Sprintf("Version %s is recorded in state but could not be resolved offline; re-provision with yawps corepack set-version %s@%s", recorded, managerID, recorded)
			} else {
				entry.Reason = fmt.Sprintf("Not provisioned; run yawps corepack set-version %s@<version>", managerID)
			}
			status.ManagedManagers = append(status.ManagedManagers, entry)
			continue
		}

		entry.Provisioned = true
		entry.Version = parseManagerVersion(probe.Stdout + "\n" + probe.Stderr)
		managerStatus, err := t.detectManagerStatus(managerID)
		if err != nil {
			entry.Available = false
			entry.Source = "corepack-disabled"
			entry.Reason = "Unable to detect manager availability"
		} else if managerStatus.Available && managerStatus.Source == "corepack" {
			entry.Available = true
			entry.Source = "corepack"
		} else if managerStatus.Available {
			entry.Available = true
			entry.Source = "corepack"
			if managerStatus.ConflictMessage != "" && status.ConflictMessage == "" {
				status.ConflictMessage = managerStatus.ConflictMessage
			}
		} else {
			entry.Available = false
			entry.Source = "corepack-disabled"
			entry.Reason = "Corepack shims are not enabled; run: yawps corepack enable"
		}
		status.ManagedManagers = append(status.ManagedManagers, entry)
	}
	return status
}

func (t *Tool) CorepackAction(action, manager, version string) (*CorepackStatus, error) {
	action = strings.ToLower(strings.TrimSpace(action))
	if action != "status" {
		if err := t.requireDependency(); err != nil {
			return nil, err
		}
	}
	res := t.resolveCorepack()

	switch action {
	case "status":
		status := t.corepackStatus()
		return &status, nil

	case "install":
		if res.Source != "missing" {
			result := t.execCorepack(t.corepackSpec(res, []string{"--version"}, nil))
			if result.Err != nil {
				return nil, fmt.Errorf("Corepack validation failed: %w", result.Err)
			}
			if err := t.mutateState(func(state *PkgmanState) error {
				state.Corepack.LastAction = "install"
				state.Corepack.LastVersion = res.Version
				return nil
			}); err != nil {
				return nil, err
			}
			status := t.corepackStatus()
			return &status, nil
		}
		spec, err := t.npmSpec([]string{"install", "-g", "corepack@latest"}, nil)
		if err != nil {
			return nil, fmt.Errorf("Corepack is absent and npm is unavailable for bootstrap: %w", err)
		}
		result := t.execManager(spec)
		if result.Err != nil {
			return nil, fmt.Errorf("Corepack bootstrap through npm failed: %v (%s)", result.Err, strings.TrimSpace(result.Stderr))
		}
		res = t.resolveCorepack()
		if res.Source == "missing" {
			return nil, fmt.Errorf("Corepack bootstrap completed but Corepack could not be resolved")
		}
		validation := t.execCorepack(t.corepackSpec(res, []string{"--version"}, nil))
		if validation.Err != nil {
			return nil, fmt.Errorf("Corepack bootstrap validation failed: %w", validation.Err)
		}
		if err := t.mutateState(func(state *PkgmanState) error {
			state.Corepack.LastAction = "install"
			state.Corepack.LastVersion = res.Version
			return nil
		}); err != nil {
			return nil, err
		}
		status := t.corepackStatus()
		return &status, nil

	case "enable":
		if res.Source == "missing" {
			return nil, fmt.Errorf("Corepack is not available; run: yawps corepack install")
		}
		if err := osMkdirAll(t.ShimsDir()); err != nil {
			return nil, err
		}
		result := t.execCorepack(t.corepackSpec(res, []string{"enable", "--install-directory", t.ShimsDir()}, nil))
		if result.Err != nil {
			return nil, fmt.Errorf("corepack enable failed: %v (%s)", result.Err, strings.TrimSpace(result.Stderr))
		}
		if err := t.addUserPathDir(t.ShimsDir()); err != nil {
			return nil, err
		}
		if err := t.mutateState(func(state *PkgmanState) error {
			state.Corepack.Enabled = true
			state.Corepack.ShimsOwned = true
			state.Corepack.ShimsDir = t.ShimsDir()
			state.Corepack.LastAction = "enable"
			return nil
		}); err != nil {
			return nil, err
		}
		status := t.corepackStatus()
		return &status, nil

	case "disable":
		if res.Source == "missing" {
			return nil, fmt.Errorf("Corepack is not available; run: yawps corepack install")
		}
		result := t.execCorepack(t.corepackSpec(res, []string{"disable", "--install-directory", t.ShimsDir()}, nil))
		if result.Err != nil {
			return nil, fmt.Errorf("corepack disable failed: %v (%s)", result.Err, strings.TrimSpace(result.Stderr))
		}
		if _, err := t.removeUserPathDir(t.ShimsDir()); err != nil {
			return nil, err
		}
		if err := t.mutateState(func(state *PkgmanState) error {
			state.Corepack.Enabled = false
			state.Corepack.ShimsOwned = false
			state.Corepack.LastAction = "disable"
			return nil
		}); err != nil {
			return nil, err
		}
		status := t.corepackStatus()
		return &status, nil

	case "set-version":
		manager = strings.ToLower(strings.TrimSpace(manager))
		version = strings.TrimSpace(version)
		if manager != "yarn" && manager != "pnpm" {
			return nil, fmt.Errorf("set-version supports yarn or pnpm")
		}
		if version == "" {
			return nil, fmt.Errorf("set-version requires a version")
		}
		if res.Source == "missing" {
			return nil, fmt.Errorf("Corepack is not available; run: yawps corepack install")
		}
		result := t.execCorepack(t.corepackSpec(res, []string{"install", "-g", manager + "@" + version}, nil))
		if result.Err != nil {
			return nil, fmt.Errorf("corepack set-version failed: %v (%s)", result.Err, strings.TrimSpace(result.Stderr))
		}
		// `corepack install -g` can exit 0 without populating the offline cache.
		// Prime with network enabled so Corepack resolves/downloads the manager.
		priming := t.execCorepack(t.corepackSpec(res, []string{manager, "--version"}, nil))
		if priming.Err != nil {
			return nil, fmt.Errorf("corepack set-version validation failed for %s@%s: %v (%s)", manager, version, priming.Err, strings.TrimSpace(priming.Stderr))
		}
		// The offline managed probe is authoritative for provisioned state.
		provisionStatus := t.corepackStatus()
		provisioned := false
		reason := "manager was not reported by corepack status"
		for _, entry := range provisionStatus.ManagedManagers {
			if !strings.EqualFold(entry.ID, manager) {
				continue
			}
			if entry.Provisioned {
				provisioned = true
			} else if strings.TrimSpace(entry.Reason) != "" {
				reason = entry.Reason
			}
			break
		}
		if !provisioned {
			return nil, fmt.Errorf("corepack set-version could not provision %s@%s offline: %s", manager, version, reason)
		}
		if err := t.mutateState(func(state *PkgmanState) error {
			if state.Corepack.Provisioned == nil {
				state.Corepack.Provisioned = map[string]string{}
			}
			state.Corepack.Provisioned[manager] = version
			state.Corepack.LastAction = "set-version"
			state.Corepack.LastVersion = version
			return nil
		}); err != nil {
			return nil, err
		}
		status := t.corepackStatus()
		return &status, nil

	case "cache-clean":
		if res.Source == "missing" {
			return nil, fmt.Errorf("Corepack is not available; run: yawps corepack install")
		}
		result := t.execCorepack(t.corepackSpec(res, []string{"cache", "clean"}, nil))
		if result.Err != nil {
			return nil, fmt.Errorf("corepack cache clean failed: %v (%s)", result.Err, strings.TrimSpace(result.Stderr))
		}
		if err := t.mutateState(func(state *PkgmanState) error {
			state.Corepack.LastAction = "cache-clean"
			return nil
		}); err != nil {
			return nil, err
		}
		status := t.corepackStatus()
		return &status, nil
	default:
		return nil, fmt.Errorf("unsupported Corepack action '%s'", action)
	}
}

func osMkdirAll(path string) error {
	return os.MkdirAll(path, 0755)
}
