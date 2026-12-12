package cli

import (
	"fmt"
	"strings"

	"yawps/pkg/tools/pkgman"
)

func (r *Runner) requirePkgman() (*pkgman.Tool, error) {
	if r.Pkgman == nil {
		return nil, fmt.Errorf("Node Package Managers tool is not initialized")
	}
	return r.Pkgman, nil
}

func skipCodeLabel(skip pkgman.PackageManagerSkip) string {
	switch skip.Code {
	case pkgman.PackageManagerSkipReservedPackage:
		return "reserved package"
	case pkgman.PackageManagerSkipManagerNotInstalled:
		return "manager not installed"
	case pkgman.PackageManagerSkipUnsupportedByManager:
		return "unsupported by manager"
	case pkgman.PackageManagerSkipDependencyUnsatisfied:
		return "Node dependency unsatisfied"
	case pkgman.PackageManagerSkipNotRemovable:
		return "not removable"
	default:
		if strings.TrimSpace(skip.Detail) != "" {
			return skip.Detail
		}
		return "unknown"
	}
}

func printSkipLine(w interface{ Write([]byte) (int, error) }, skip pkgman.PackageManagerSkip) {
	fmt.Fprintf(w, "  - %s - %s\n", skip.Name, skipCodeLabel(skip))
}

func (r *Runner) printPkgmanOperation(res *pkgman.PackageManagerOperationResult) {
	if res == nil {
		return
	}
	fmt.Fprintf(r.Stdout, "\nSummary (%s %s): Succeeded: %d | Failed: %d | Skipped: %d\n",
		res.ManagerID, res.Action, len(res.Succeeded), len(res.Failed), len(res.Skipped))
	if len(res.Succeeded) > 0 {
		fmt.Fprintf(r.Stdout, "  Succeeded: %s\n", strings.Join(res.Succeeded, ", "))
	}
	for _, skip := range res.Skipped {
		printSkipLine(r.Stdout, skip)
	}
	for _, failure := range res.Failed {
		fmt.Fprintf(r.Stderr, "  [FAILED] %s: %s\n", failure.Name, failure.Error)
	}
	if res.Error != "" {
		fmt.Fprintf(r.Stderr, "  [ERROR] %s\n", res.Error)
	}
	fmt.Fprintln(r.Stdout, "")
}

func (r *Runner) printManagerStatus(status *pkgman.PackageManagerStatus) {
	if status == nil {
		return
	}
	fmt.Fprintf(r.Stdout, "\n%s (%s)\n", status.DisplayName, status.ID)
	fmt.Fprintf(r.Stdout, "  Available:        %v\n", status.Available)
	fmt.Fprintf(r.Stdout, "  Variant/Source:   %s / %s\n", emptyDash(status.Variant), emptyDash(status.Source))
	fmt.Fprintf(r.Stdout, "  Version:          %s\n", emptyDash(status.Version))
	fmt.Fprintf(r.Stdout, "  Executable:       %s\n", emptyDash(status.ExecutablePath))
	if status.Prefix != "" {
		fmt.Fprintf(r.Stdout, "  Prefix:           %s (%s)\n", status.Prefix, status.PrefixSource)
	}
	if status.Home != "" {
		fmt.Fprintf(r.Stdout, "  Home:             %s\n", status.Home)
	}
	if len(status.ConfigPaths) > 0 {
		fmt.Fprintf(r.Stdout, "  Config Paths:     %s\n", strings.Join(status.ConfigPaths, "; "))
	}
	fmt.Fprintf(r.Stdout, "  Global Bin:       %s\n", emptyDash(status.GlobalBinDir))
	fmt.Fprintf(r.Stdout, "  In User PATH:     %v (%s)\n", status.IsGlobalBinInPath, status.GlobalBinPathState)
	fmt.Fprintf(r.Stdout, "  Cache/Store:      %s\n", emptyDash(status.CacheDir))
	fmt.Fprintf(r.Stdout, "  Packages:         %d installed, %d outdated\n", status.PackagesCount, status.OutdatedCount)
	if status.OutdatedError != "" {
		fmt.Fprintf(r.Stdout, "  Outdated:         %s\n", status.OutdatedError)
	}
	if status.ConflictMessage != "" {
		fmt.Fprintf(r.Stdout, "  Conflict:         %s\n", status.ConflictMessage)
	}
	for _, shadowed := range status.ShadowedPaths {
		fmt.Fprintf(r.Stdout, "  Shadowed:         %s\n", shadowed)
	}
	if status.Drift != nil {
		fmt.Fprintf(r.Stdout, "  Drift:            %s%s\n", status.Drift.Message, map[bool]string{true: " (dismissed)"}[status.Drift.Dismissed])
	}
	for _, note := range status.Notes {
		fmt.Fprintf(r.Stdout, "  Note:             %s\n", note)
	}
	fmt.Fprintln(r.Stdout, "")
}

func printPackage(w interface{ Write([]byte) (int, error) }, pkg pkgman.GlobalPackage, outdated bool) {
	var tags []string
	if pkg.Reserved {
		tags = append(tags, "[reserved]")
	}
	if pkg.IsPreset {
		tags = append(tags, "[preset]")
	}
	if outdated && pkg.IsOutdated {
		tags = append(tags, "[outdated -> "+pkg.Latest+"]")
	}
	suffix := ""
	if len(tags) > 0 {
		suffix = " " + strings.Join(tags, " ")
	}
	fmt.Fprintf(w, "  - %-28s %-14s%s %s\n", pkg.Name, emptyDash(pkg.Version), suffix, pkg.Description)
}

func (r *Runner) handlePackageManager(managerID string, args []string) int {
	tool, err := r.requirePkgman()
	if err != nil {
		fmt.Fprintf(r.Stderr, "Error: %v\n", err)
		return 1
	}
	sub := "status"
	rest := []string{}
	if len(args) > 0 {
		sub = strings.ToLower(strings.TrimSpace(args[0]))
		rest = args[1:]
	}

	switch sub {
	case "status", "info":
		if len(rest) > 0 {
			fmt.Fprintf(r.Stderr, "Unknown argument: %s\nUsage: yawps %s status\n", rest[0], managerID)
			return 1
		}
		status, err := tool.GetManagerStatusDetailed(managerID)
		if err != nil {
			fmt.Fprintf(r.Stderr, "Error checking %s: %v\n", managerID, err)
			return 1
		}
		r.printManagerStatus(status)
		return 0

	case "packages", "list", "pkgs":
		outdatedOnly := false
		for _, a := range rest {
			if a == "--outdated" || a == "-o" {
				outdatedOnly = true
			} else {
				fmt.Fprintf(r.Stderr, "Unknown flag: %s\nUsage: yawps %s packages [--outdated]\n", a, managerID)
				return 1
			}
		}
		var packages []pkgman.GlobalPackage
		if outdatedOnly {
			packages, err = tool.CheckManagerGlobalPackageUpdates(managerID)
		} else {
			packages, err = tool.GetManagerGlobalPackages(managerID)
		}
		if err != nil {
			fmt.Fprintf(r.Stderr, "Error fetching packages: %v\n", err)
			return 1
		}
		if outdatedOnly {
			if full, statusErr := tool.GetStatus(); statusErr == nil {
				for _, manager := range full.Managers {
					if manager.ID == managerID && manager.OutdatedError != "" {
						fmt.Fprintf(r.Stdout, "\n%s\n", manager.OutdatedError)
						return 0
					}
				}
			}
		}
		if len(packages) == 0 {
			if outdatedOnly {
				fmt.Fprintf(r.Stdout, "\nNo outdated global %s packages found.\n\n", managerID)
			} else {
				fmt.Fprintf(r.Stdout, "\nNo global %s packages found.\n\n", managerID)
			}
			return 0
		}
		fmt.Fprintf(r.Stdout, "\nGlobal %s Packages (%d):\n", managerID, len(packages))
		for _, pkg := range packages {
			printPackage(r.Stdout, pkg, outdatedOnly)
		}
		fmt.Fprintln(r.Stdout, "")
		return 0

	case "install", "add":
		name := ""
		version := ""
		for i := 0; i < len(rest); i++ {
			a := rest[i]
			switch {
			case (a == "-v" || a == "--version") && i+1 < len(rest):
				version = rest[i+1]
				i++
			case strings.HasPrefix(a, "--version="):
				version = strings.TrimPrefix(a, "--version=")
			case strings.HasPrefix(a, "-"):
				fmt.Fprintf(r.Stderr, "Unknown flag: %s\nUsage: yawps %s install <package>[@version]\n", a, managerID)
				return 1
			default:
				if name == "" {
					name = a
				}
			}
		}
		if strings.TrimSpace(name) == "" {
			fmt.Fprintf(r.Stderr, "Usage: yawps %s install <package>[@version]\n", managerID)
			return 1
		}
		res, err := tool.InstallManagerGlobalPackage(managerID, name, version, func(line string) {
			fmt.Fprintln(r.Stdout, "  "+line)
		})
		if err != nil {
			fmt.Fprintf(r.Stderr, "Error installing %s: %v\n", name, err)
			return 1
		}
		r.printPkgmanOperation(res)
		if res == nil || !res.Success {
			return 1
		}
		return 0

	case "update", "upgrade":
		all := false
		var names []string
		for _, a := range rest {
			if a == "--all" || a == "-a" {
				all = true
			} else if strings.HasPrefix(a, "-") {
				fmt.Fprintf(r.Stderr, "Unknown flag: %s\nUsage: yawps %s update [pkg...|--all]\n", a, managerID)
				return 1
			} else {
				names = append(names, a)
			}
		}
		if !all && len(names) == 0 {
			fmt.Fprintf(r.Stderr, "Usage: yawps %s update [pkg...|--all]\n", managerID)
			return 1
		}
		res, err := tool.UpdateManagerGlobalPackages(managerID, names, all, func(line string) {
			fmt.Fprintln(r.Stdout, "  "+line)
		})
		if err != nil {
			fmt.Fprintf(r.Stderr, "Error updating %s packages: %v\n", managerID, err)
			return 1
		}
		r.printPkgmanOperation(res)
		if res == nil || !res.Success {
			return 1
		}
		return 0

	case "rebuild", "reinstall", "repair":
		var names []string
		for _, a := range rest {
			if strings.HasPrefix(a, "-") {
				fmt.Fprintf(r.Stderr, "Unknown flag: %s\nUsage: yawps %s %s [pkg...]\n", a, managerID, sub)
				return 1
			}
			names = append(names, a)
		}
		res, err := tool.RebuildManagerGlobalPackages(managerID, names, func(line string) {
			fmt.Fprintln(r.Stdout, "  "+line)
		})
		if err != nil {
			fmt.Fprintf(r.Stderr, "Error repairing %s packages: %v\n", managerID, err)
			return 1
		}
		r.printPkgmanOperation(res)
		if res == nil || !res.Success {
			return 1
		}
		return 0

	case "remove", "rm", "uninstall":
		var names []string
		for _, a := range rest {
			if strings.HasPrefix(a, "-") {
				fmt.Fprintf(r.Stderr, "Unknown flag: %s\nUsage: yawps %s remove <pkg...>\n", a, managerID)
				return 1
			}
			names = append(names, a)
		}
		if len(names) == 0 {
			fmt.Fprintf(r.Stderr, "Usage: yawps %s remove <pkg...>\n", managerID)
			return 1
		}
		res, err := tool.RemoveManagerGlobalPackages(managerID, names, func(line string) {
			fmt.Fprintln(r.Stdout, "  "+line)
		})
		if err != nil {
			fmt.Fprintf(r.Stderr, "Error removing %s packages: %v\n", managerID, err)
			return 1
		}
		r.printPkgmanOperation(res)
		if res == nil || !res.Success {
			return 1
		}
		return 0

	case "settings", "config":
		return r.handlePackageManagerSettings(tool, managerID, rest)

	case "path":
		return r.handlePackageManagerPath(tool, managerID, rest)

	case "cache":
		if len(rest) == 0 {
			fmt.Fprintf(r.Stderr, "Usage: yawps %s cache [clean|verify|prune|status|dir]\n", managerID)
			return 1
		}
		action := strings.ToLower(strings.TrimSpace(rest[0]))
		if action == "dir" || action == "cache-status" {
			action = "status"
		}
		res, err := tool.CleanManagerCache(managerID, action, func(line string) {
			fmt.Fprintln(r.Stdout, "  "+line)
		})
		if err != nil {
			fmt.Fprintf(r.Stderr, "Error running %s cache %s: %v\n", managerID, action, err)
			return 1
		}
		r.printPkgmanOperation(res)
		if res == nil || !res.Success {
			return 1
		}
		return 0

	case "cleanup":
		return r.handlePackageManagerCleanup(tool, managerID, rest)

	default:
		fmt.Fprintf(r.Stderr, "Unknown %s command: %s\nAvailable: status, packages, install, update, rebuild/reinstall, remove, settings, path, cache, cleanup\n", managerID, sub)
		return 1
	}
}

func (r *Runner) handlePackageManagerSettings(tool *pkgman.Tool, managerID string, args []string) int {
	sub := "list"
	rest := []string{}
	if len(args) > 0 {
		sub = strings.ToLower(strings.TrimSpace(args[0]))
		rest = args[1:]
	}
	switch sub {
	case "list", "ls":
		if len(rest) > 0 {
			fmt.Fprintf(r.Stderr, "Unknown argument: %s\nUsage: yawps %s settings [list|get <key>|set <key> <value>|unset <key...>]\n", rest[0], managerID)
			return 1
		}
		snap, err := tool.GetManagerSettings(managerID)
		if err != nil {
			fmt.Fprintf(r.Stderr, "Error reading %s settings: %v\n", managerID, err)
			return 1
		}
		fmt.Fprintf(r.Stdout, "\n%s Settings (%s):\n", managerID, snap.SettingsMode)
		for _, entry := range snap.ConfigPaths {
			fmt.Fprintf(r.Stdout, "  Config: %s\n", entry)
		}
		if len(snap.Curated) > 0 {
			fmt.Fprintln(r.Stdout, "\n  Curated:")
			for _, entry := range snap.Curated {
				r.printSettingEntry(entry)
			}
		}
		if len(snap.Entries) > 0 {
			fmt.Fprintln(r.Stdout, "\n  Entries:")
			for _, entry := range snap.Entries {
				r.printSettingEntry(entry)
			}
		}
		for _, note := range snap.Notes {
			fmt.Fprintf(r.Stdout, "  Note: %s\n", note)
		}
		fmt.Fprintln(r.Stdout, "")
		return 0

	case "get":
		if len(rest) != 1 || strings.TrimSpace(rest[0]) == "" {
			fmt.Fprintf(r.Stderr, "Usage: yawps %s settings get <key>\n", managerID)
			return 1
		}
		snap, err := tool.GetManagerSettings(managerID)
		if err != nil {
			fmt.Fprintf(r.Stderr, "Error reading %s settings: %v\n", managerID, err)
			return 1
		}
		key := strings.TrimSpace(rest[0])
		for _, entry := range append(append([]pkgman.PackageManagerSettingEntry{}, snap.Curated...), snap.Entries...) {
			if strings.EqualFold(entry.Key, key) {
				fmt.Fprintf(r.Stdout, "%s=%s (%s%s)\n", entry.Key, entry.Value, entry.Scope, map[bool]string{true: ", read-only"}[entry.ReadOnly])
				return 0
			}
		}
		fmt.Fprintf(r.Stderr, "Setting '%s' was not found.\n", key)
		return 1

	case "set":
		var key, value string
		if len(rest) == 1 {
			k, v, ok := strings.Cut(rest[0], "=")
			if !ok {
				fmt.Fprintf(r.Stderr, "Usage: yawps %s settings set <key> <value> (or key=value)\n", managerID)
				return 1
			}
			key, value = k, v
		} else if len(rest) == 2 {
			key, value = rest[0], rest[1]
		} else {
			fmt.Fprintf(r.Stderr, "Usage: yawps %s settings set <key> <value> (or key=value)\n", managerID)
			return 1
		}
		if _, err := tool.SetManagerSettings(managerID, map[string]string{key: value}); err != nil {
			fmt.Fprintf(r.Stderr, "Error saving %s setting: %v\n", managerID, err)
			return 1
		}
		fmt.Fprintf(r.Stdout, "\n[OK] Updated %s setting %s.\n\n", managerID, key)
		return 0

	case "unset":
		if len(rest) == 0 {
			fmt.Fprintf(r.Stderr, "Usage: yawps %s settings unset <key...>\n", managerID)
			return 1
		}
		if _, err := tool.UnsetManagerSettings(managerID, rest); err != nil {
			fmt.Fprintf(r.Stderr, "Error resetting %s setting(s): %v\n", managerID, err)
			return 1
		}
		fmt.Fprintf(r.Stdout, "\n[OK] Reset %s setting(s): %s\n\n", managerID, strings.Join(rest, ", "))
		return 0

	default:
		fmt.Fprintf(r.Stderr, "Usage: yawps %s settings [list|get <key>|set <key> <value>|unset <key...>]\n", managerID)
		return 1
	}
}

func (r *Runner) printSettingEntry(entry pkgman.PackageManagerSettingEntry) {
	var tags []string
	if entry.Scope != "" {
		tags = append(tags, entry.Scope)
	}
	if entry.IsCurated {
		tags = append(tags, "curated")
	}
	if entry.ReadOnly {
		tags = append(tags, "read-only")
	}
	if entry.IsSecret {
		tags = append(tags, "secret")
	}
	if entry.HasOverride {
		tags = append(tags, "override:"+entry.OverrideScope)
	}
	fmt.Fprintf(r.Stdout, "    %-24s = %-40s [%s]\n", entry.Key, entry.Value, strings.Join(tags, ", "))
}

func (r *Runner) handlePackageManagerPath(tool *pkgman.Tool, managerID string, args []string) int {
	action := "status"
	force := false
	for _, a := range args {
		switch {
		case a == "--force":
			force = true
		case strings.HasPrefix(a, "-"):
			fmt.Fprintf(r.Stderr, "Unknown flag: %s\nUsage: yawps %s path [status|enable|disable] [--force]\n", a, managerID)
			return 1
		default:
			action = strings.ToLower(strings.TrimSpace(a))
		}
	}
	status, err := tool.GetManagerStatus(managerID)
	if err != nil {
		fmt.Fprintf(r.Stderr, "Error checking %s PATH status: %v\n", managerID, err)
		return 1
	}
	switch action {
	case "status", "check":
		fmt.Fprintf(r.Stdout, "\n%s Global Bin: %s\nIn User PATH: %v (%s)\n\n", managerID, emptyDash(status.GlobalBinDir), status.IsGlobalBinInPath, status.GlobalBinPathState)
		return 0
	case "enable", "add", "fix":
		changed, err := tool.ToggleManagerGlobalBinPath(managerID, true, false)
		if err != nil {
			fmt.Fprintf(r.Stderr, "Error adding %s global bin to PATH: %v\n", managerID, err)
			return 1
		}
		if changed {
			fmt.Fprintf(r.Stdout, "\n[OK] Added %s global bin to User PATH.\n\n", managerID)
		}
		return 0
	case "disable", "remove", "rm":
		preExisting := status.GlobalBinPathState == pkgman.GlobalBinPathPreExisting
		if preExisting && !force {
			if r.IsTTY == nil || !r.IsTTY() {
				fmt.Fprintf(r.Stderr, "PATH entry '%s' is pre-existing; re-run with --force to remove it.\n", status.GlobalBinDir)
				return 1
			}
			if !r.confirmPrompt(fmt.Sprintf("Remove pre-existing PATH entry %s?", status.GlobalBinDir)) {
				fmt.Fprintln(r.Stdout, "Cancelled.")
				return 0
			}
			force = true
		}
		changed, err := tool.ToggleManagerGlobalBinPath(managerID, false, force)
		if err != nil {
			fmt.Fprintf(r.Stderr, "Error removing %s global bin from PATH: %v\n", managerID, err)
			return 1
		}
		if changed {
			fmt.Fprintf(r.Stdout, "\n[OK] Removed %s global bin from User PATH.\n\n", managerID)
		}
		return 0
	default:
		fmt.Fprintf(r.Stderr, "Usage: yawps %s path [status|enable|disable] [--force]\n", managerID)
		return 1
	}
}

func (r *Runner) handlePackageManagerCleanup(tool *pkgman.Tool, managerID string, args []string) int {
	opts := pkgman.PackageManagerCleanupOptions{ManagerID: managerID}
	yes := false
	for _, a := range args {
		switch a {
		case "--keep-path":
			opts.KeepPath = true
		case "--keep-corepack-shims":
			opts.KeepCorepackShims = true
		case "--clean-cache":
			opts.CleanCache = true
		case "--purge-packages", "--all":
			opts.PurgePackages = true
		case "-y", "--yes", "--force":
			yes = true
		default:
			fmt.Fprintf(r.Stderr, "Unknown flag for cleanup: %s\nUsage: yawps %s cleanup [--keep-path] [--keep-corepack-shims] [--clean-cache] [--purge-packages] [-y]\n", a, managerID)
			return 1
		}
	}
	if !yes && r.IsTTY != nil && r.IsTTY() {
		if !r.confirmPrompt(fmt.Sprintf("Clean up %s PATH entries and optional cache/packages?", managerID)) {
			fmt.Fprintln(r.Stdout, "Cancelled.")
			return 0
		}
	}
	res, err := tool.CleanupManager(managerID, opts, func(line string) {
		fmt.Fprintln(r.Stdout, "  "+line)
	})
	if err != nil {
		fmt.Fprintf(r.Stderr, "[ERROR] %s cleanup failed: %v\n", managerID, err)
		return 1
	}
	if res == nil {
		fmt.Fprintf(r.Stderr, "[ERROR] %s cleanup returned no result\n", managerID)
		return 1
	}
	fmt.Fprintf(r.Stdout, "\n[OK] %s\n", res.Message)
	if res.PathRemoved {
		fmt.Fprintln(r.Stdout, "  - Removed YAWPS-owned manager PATH entry.")
	}
	if res.StalePathRemoved {
		fmt.Fprintln(r.Stdout, "  - Removed stale YAWPS-owned PATH entry.")
	}
	if res.CorepackShimsRemoved {
		fmt.Fprintln(r.Stdout, "  - Removed YAWPS-owned Corepack shims.")
	}
	if res.CacheCleaned {
		fmt.Fprintln(r.Stdout, "  - Cleaned manager cache/store.")
	}
	if res.PackagesPurged {
		fmt.Fprintln(r.Stdout, "  - Purged non-reserved global packages.")
	}
	for _, preserved := range res.PreservedPathEntries {
		fmt.Fprintf(r.Stdout, "  - Preserved pre-existing PATH entry: %s\n", preserved)
	}
	for _, skip := range res.Skipped {
		printSkipLine(r.Stdout, skip)
	}
	for _, deleted := range res.DeletedPaths {
		fmt.Fprintf(r.Stdout, "  - Deleted: %s\n", deleted)
	}
	fmt.Fprintln(r.Stdout, "")
	if !res.Success {
		return 1
	}
	return 0
}

func (r *Runner) printCorepackStatus(status *pkgman.CorepackStatus) {
	if status == nil {
		return
	}
	fmt.Fprintln(r.Stdout, "\nCorepack Status:")
	fmt.Fprintf(r.Stdout, "  Available:      %v\n", status.Available)
	fmt.Fprintf(r.Stdout, "  Version:        %s\n", emptyDash(status.Version))
	fmt.Fprintf(r.Stdout, "  Source:         %s\n", emptyDash(status.Source))
	fmt.Fprintf(r.Stdout, "  COREPACK_HOME:  %s\n", emptyDash(status.CorepackHome))
	fmt.Fprintf(r.Stdout, "  Shims Dir:      %s\n", emptyDash(status.ShimsDir))
	fmt.Fprintf(r.Stdout, "  Shims in PATH:  %v\n", status.IsShimsInPath)
	fmt.Fprintf(r.Stdout, "  Enabled:        %v\n", status.Enabled)
	if status.LastAction != "" {
		fmt.Fprintf(r.Stdout, "  Last Action:    %s\n", status.LastAction)
	}
	if status.ConflictMessage != "" {
		fmt.Fprintf(r.Stdout, "  Conflict:       %s\n", status.ConflictMessage)
	}
	for _, manager := range status.ManagedManagers {
		reason := ""
		if manager.Reason != "" {
			reason = " - " + manager.Reason
		}
		fmt.Fprintf(r.Stdout, "  Managed %-6s version=%s provisioned=%v available=%v source=%s%s\n",
			manager.ID, emptyDash(manager.Version), manager.Provisioned, manager.Available, emptyDash(manager.Source), reason)
	}
	for _, note := range status.Notes {
		fmt.Fprintf(r.Stdout, "  Note: %s\n", note)
	}
	fmt.Fprintln(r.Stdout, "")
}

func (r *Runner) handleCorepack(args []string) int {
	tool, err := r.requirePkgman()
	if err != nil {
		fmt.Fprintf(r.Stderr, "Error: %v\n", err)
		return 1
	}
	sub := "status"
	rest := []string{}
	if len(args) > 0 {
		sub = strings.ToLower(strings.TrimSpace(args[0]))
		rest = args[1:]
	}
	switch sub {
	case "status", "info":
		if len(rest) > 0 {
			fmt.Fprintf(r.Stderr, "Unknown argument: %s\nUsage: yawps corepack [status|install|enable|disable|set-version <manager>@<version>|cache clean]\n", rest[0])
			return 1
		}
		status, err := tool.CorepackAction("status", "", "")
		if err != nil {
			fmt.Fprintf(r.Stderr, "Error checking Corepack: %v\n", err)
			return 1
		}
		r.printCorepackStatus(status)
		return 0
	case "install":
		if len(rest) > 0 {
			fmt.Fprintf(r.Stderr, "Unknown argument: %s\nUsage: yawps corepack install\n", rest[0])
			return 1
		}
		status, err := tool.CorepackAction("install", "", "")
		if err != nil {
			fmt.Fprintf(r.Stderr, "Error installing Corepack: %v\n", err)
			return 1
		}
		r.printCorepackStatus(status)
		return 0
	case "enable", "disable":
		if len(rest) > 0 {
			fmt.Fprintf(r.Stderr, "Unknown argument: %s\nUsage: yawps corepack %s\n", rest[0], sub)
			return 1
		}
		status, err := tool.CorepackAction(sub, "", "")
		if err != nil {
			fmt.Fprintf(r.Stderr, "Error running corepack %s: %v\n", sub, err)
			return 1
		}
		r.printCorepackStatus(status)
		return 0
	case "set-version":
		if len(rest) != 1 {
			fmt.Fprintln(r.Stderr, "Usage: yawps corepack set-version <manager>@<version>")
			return 1
		}
		manager, version, ok := strings.Cut(rest[0], "@")
		if !ok || strings.TrimSpace(manager) == "" || strings.TrimSpace(version) == "" {
			fmt.Fprintln(r.Stderr, "Usage: yawps corepack set-version <manager>@<version>")
			return 1
		}
		status, err := tool.CorepackAction("set-version", manager, version)
		if err != nil {
			fmt.Fprintf(r.Stderr, "Error setting Corepack manager version: %v\n", err)
			return 1
		}
		r.printCorepackStatus(status)
		return 0
	case "cache":
		if len(rest) != 1 || strings.ToLower(rest[0]) != "clean" {
			fmt.Fprintln(r.Stderr, "Usage: yawps corepack cache clean")
			return 1
		}
		status, err := tool.CorepackAction("cache-clean", "", "")
		if err != nil {
			fmt.Fprintf(r.Stderr, "Error cleaning Corepack cache: %v\n", err)
			return 1
		}
		r.printCorepackStatus(status)
		return 0
	default:
		fmt.Fprintln(r.Stderr, "Usage: yawps corepack [status|install|enable|disable|set-version <manager>@<version>|cache clean]")
		return 1
	}
}

func (r *Runner) handlePkgman(args []string) int {
	tool, err := r.requirePkgman()
	if err != nil {
		fmt.Fprintf(r.Stderr, "Error: %v\n", err)
		return 1
	}
	if len(args) > 0 {
		sub := strings.ToLower(strings.TrimSpace(args[0]))
		if sub != "status" && sub != "info" {
			fmt.Fprintln(r.Stderr, "Usage: yawps pkgman status")
			return 1
		}
		if len(args) > 1 {
			fmt.Fprintf(r.Stderr, "Unknown argument: %s\nUsage: yawps pkgman status\n", args[1])
			return 1
		}
	}
	status, err := tool.GetStatus()
	if err != nil {
		fmt.Fprintf(r.Stderr, "Error checking Node Package Managers: %v\n", err)
		return 1
	}
	fmt.Fprintln(r.Stdout, "\nNode Package Managers Status:")
	if status.DependencySatisfied {
		fmt.Fprintf(r.Stdout, "  Node Dependency: satisfied (Node %s, ABI %s, enabled=%v)\n", emptyDash(status.NodeVersion), emptyDash(status.NodeAbi), status.NodeEnabled)
	} else {
		fmt.Fprintf(r.Stdout, "  Node Dependency: [!] %s\n", status.DependencyMessage)
	}
	fmt.Fprintf(r.Stdout, "  Node Current:    %s\n", emptyDash(status.NodeCurrentLink))
	for _, manager := range status.Managers {
		m := manager
		r.printManagerStatus(&m)
	}
	r.printCorepackStatus(&status.Corepack)
	for _, conflict := range status.Conflicts {
		fmt.Fprintf(r.Stdout, "  Conflict:        %s\n", conflict)
	}
	for _, stale := range status.StalePathEntries {
		fmt.Fprintf(r.Stdout, "  Stale PATH:      %s\n", stale)
	}
	fmt.Fprintln(r.Stdout, "")
	return 0
}
