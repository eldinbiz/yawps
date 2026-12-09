package cli

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"yawps/pkg/engines/php"
	"yawps/pkg/platform"
	rt "yawps/pkg/runtime"
	"yawps/pkg/tools/composer"
)

const AppBanner = "YAWPS v0.2.0 (YAWPS Ain't a Windows PHP-only Switcher)"

type Runner struct {
	Reg    *rt.Registry
	Php    *php.Engine
	Comp   *composer.Tool
	Stdout io.Writer
	Stderr io.Writer
	Stdin  io.Reader
	IsTTY  func() bool
}

func NewRunner(reg *rt.Registry, phpEng *php.Engine, comp *composer.Tool) *Runner {
	return &Runner{
		Reg:    reg,
		Php:    phpEng,
		Comp:   comp,
		Stdout: os.Stdout,
		Stderr: os.Stderr,
		Stdin:  os.Stdin,
		IsTTY: func() bool {
			fi, err := os.Stdin.Stat()
			if err != nil {
				return false
			}
			return fi.Mode()&os.ModeCharDevice != 0
		},
	}
}

func Run(reg *rt.Registry, phpEng *php.Engine, comp *composer.Tool, args []string) (bool, int) {
	return NewRunner(reg, phpEng, comp).Run(args)
}

func isRemovedBarePhpCommand(cmd string) bool {
	switch cmd {
	case "list", "ls", "list-remote", "available", "install", "use", "current",
		"update", "ext", "env", "cache", "uninstall", "remove", "rm":
		return true
	default:
		return false
	}
}

func (r *Runner) Run(args []string) (bool, int) {
	if len(args) == 0 {
		return false, 0
	}

	cmd := strings.ToLower(strings.TrimSpace(args[0]))
	switch cmd {
	case "gui", "ui":
		return false, 0

	case "status":
		return true, r.handleStatus()

	case "php":
		return true, r.handlePhp(args[1:])

	case "composer":
		return true, r.handleComposer(args[1:])

	case "cleanup", "uninstall-self":
		return true, r.handleCleanup(args[1:])

	case "help", "--help", "-h":
		r.printHelp()
		return true, 0

	case "version", "--version", "-v", "-V":
		fmt.Fprintln(r.Stdout, AppBanner)
		return true, 0

	default:
		if isRemovedBarePhpCommand(cmd) {
			fmt.Fprintf(r.Stderr, "Error: bare PHP command '%s' was removed in YAWPS 0.2.0. Run 'yawps php %s' instead.\n", cmd, strings.Join(args, " "))
			return true, 1
		}
		fmt.Fprintf(r.Stderr, "Unknown command: %s\nRun 'yawps --help' for available commands.\n", args[0])
		return true, 1
	}
}

func (r *Runner) confirmPrompt(question string) bool {
	if r.IsTTY == nil || !r.IsTTY() {
		return true
	}
	fmt.Fprintf(r.Stdout, "%s [y/N]: ", question)
	reader := bufio.NewReader(r.Stdin)
	line, err := reader.ReadString('\n')
	if err != nil && len(line) == 0 {
		return false
	}
	ans := strings.ToLower(strings.TrimSpace(line))
	return ans == "y" || ans == "yes"
}

func (r *Runner) handleStatus() int {
	ws := r.Reg.GetWorkspaceState()
	fmt.Fprintf(r.Stdout, "\nYAWPS Workstation Status (%s)\n", ws.BaseDir)
	if ws.OsInfo.IsWindows {
		compat := "Supported"
		if !ws.OsInfo.IsSupported {
			compat = "Unsupported"
		}
		fmt.Fprintf(r.Stdout, "OS:        %s (%s) [%s]\n", ws.OsInfo.OSName, ws.OsInfo.Kernel, compat)
	}
	if ws.MigrationStatus.Status == "blocked" {
		fmt.Fprintf(r.Stderr, "Migration: BLOCKED (%s)\n", ws.MigrationStatus.Message)
	}

	fmt.Fprintln(r.Stdout, "\nEngines:")
	for _, eng := range ws.Engines {
		stateLabel := "enabled"
		if !eng.Enabled {
			stateLabel = "disabled"
		}
		activeStr := "none"
		if eng.Current != nil {
			activeStr = eng.Current.ID
		}
		pathLabel := "not in PATH"
		if eng.PathStatus.IsInUserPath {
			pathLabel = "in PATH"
		}
		fmt.Fprintf(r.Stdout, "  - %-10s [%s] active=%s installed=%d (%s)\n", eng.ID, stateLabel, activeStr, eng.InstalledCount, pathLabel)
	}

	fmt.Fprintln(r.Stdout, "\nTools:")
	for _, tool := range ws.Tools {
		instLabel := "not installed"
		if tool.Installed {
			instLabel = "installed"
			if tool.Version != "" {
				instLabel = "v" + tool.Version
			}
		}
		depLabel := "ok"
		if !tool.DependencySatisfied {
			depLabel = "waiting on " + tool.DependsOnEngine
		}
		fmt.Fprintf(r.Stdout, "  - %-10s [%s] (dependency: %s)\n", tool.ID, instLabel, depLabel)
	}
	fmt.Fprintln(r.Stdout, "")
	return 0
}

func (r *Runner) handlePhp(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(r.Stderr, "Usage: yawps php <list|list-remote|install|use|current|update|uninstall|enable|disable|ext|env|cache>")
		return 1
	}

	sub := strings.ToLower(strings.TrimSpace(args[0]))
	rest := args[1:]

	switch sub {
	case "list", "ls":
		return r.handlePhpList()
	case "list-remote", "available":
		return r.handlePhpListRemote(rest)
	case "install":
		return r.handlePhpInstall(rest)
	case "use":
		return r.handlePhpUse(rest)
	case "current":
		return r.handlePhpCurrent()
	case "update":
		return r.handlePhpUpdate(rest)
	case "enable":
		if _, err := r.Reg.SetEngineEnabled("php", true); err != nil {
			fmt.Fprintf(r.Stderr, "Error enabling PHP: %v\n", err)
			return 1
		}
		fmt.Fprint(r.Stdout, "\n[OK] PHP enabled on workstation (junction & PATH restored).\n\n")
		return 0
	case "disable":
		if _, err := r.Reg.SetEngineEnabled("php", false); err != nil {
			fmt.Fprintf(r.Stderr, "Error disabling PHP: %v\n", err)
			return 1
		}
		fmt.Fprint(r.Stdout, "\n[OK] PHP disabled on workstation (PATH removed & junction unlinked; installed versions kept).\n\n")
		return 0
	case "ext":
		return r.handlePhpExt(rest)
	case "env":
		return r.handlePhpEnv(rest)
	case "cache":
		return r.handlePhpCache(rest)
	case "uninstall", "remove", "rm":
		return r.handlePhpUninstall(rest)
	default:
		fmt.Fprintf(r.Stderr, "Unknown php subcommand: %s\nRun 'yawps --help' for available commands.\n", args[0])
		return 1
	}
}

func (r *Runner) handlePhpList() int {
	installed := r.Php.ListInstalled()
	if len(installed) == 0 {
		fmt.Fprintln(r.Stdout, "\nNo PHP versions installed yet.")
		fmt.Fprintln(r.Stdout, "Run 'yawps php install <version>' to install one (e.g. yawps php install 8.3).")
		return 0
	}

	fmt.Fprintln(r.Stdout, "\nInstalled PHP Versions:")
	for _, v := range installed {
		activeMarker := "  "
		tag := ""
		if v.IsActive {
			activeMarker = "* "
			tag = " (active)"
		}
		fmt.Fprintf(r.Stdout, " %s%-20s %-6s %-5s %s%s\n", activeMarker, v.ID, strings.ToUpper(v.Type), v.Arch, v.Path, tag)
	}
	fmt.Fprintln(r.Stdout, "")
	return 0
}

func (r *Runner) handlePhpListRemote(args []string) int {
	relType := "nts"
	arch := "x64"
	limit := 0

	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--ts":
			relType = "ts"
		case a == "--nts":
			relType = "nts"
		case a == "--x86":
			arch = "x86"
		case a == "--x64":
			arch = "x64"
		case a == "--limit" && i+1 < len(args):
			if n, err := strconv.Atoi(args[i+1]); err == nil && n > 0 {
				limit = n
			}
			i++
		case strings.HasPrefix(a, "--limit="):
			if n, err := strconv.Atoi(strings.TrimPrefix(a, "--limit=")); err == nil && n > 0 {
				limit = n
			}
		}
	}

	fmt.Fprintln(r.Stdout, "\nFetching official PHP releases from windows.php.net...")
	releases, err := r.Php.FetchRemote()
	if err != nil {
		fmt.Fprintf(r.Stderr, "Error fetching releases: %v\n", err)
		return 1
	}

	installedSet := make(map[string]bool)
	for _, v := range r.Php.ListInstalled() {
		installedSet[strings.ToLower(v.ID)] = true
	}

	fmt.Fprintf(r.Stdout, "\nAvailable Official Releases (%s %s):\n", strings.ToUpper(relType), arch)
	count := 0
	for _, rel := range releases {
		if rel.Type == relType && rel.Arch == arch {
			mark := ""
			if installedSet[strings.ToLower(rel.ID)] {
				mark = " [installed]"
			}
			fmt.Fprintf(r.Stdout, "  - %-20s (PHP %s, %s)%s\n", rel.ID, rel.Version, rel.Compiler, mark)
			count++
			if limit > 0 && count >= limit {
				break
			}
		}
	}
	fmt.Fprintf(r.Stdout, "\nShowing %d %s %s release(s). Use --ts for Thread Safe and --x86 for 32-bit.\n\n", count, strings.ToUpper(relType), arch)
	return 0
}

func (r *Runner) handlePhpInstall(args []string) int {
	query := ""
	relType := "nts"
	arch := "x64"
	noUse := false

	for _, a := range args {
		switch a {
		case "--ts":
			relType = "ts"
		case "--nts":
			relType = "nts"
		case "--x86":
			arch = "x86"
		case "--x64":
			arch = "x64"
		case "--no-use":
			noUse = true
		default:
			if strings.HasPrefix(a, "-") {
				fmt.Fprintf(r.Stderr, "Unknown flag for install: %s\nUsage: yawps php install <version> [--ts] [--x86] [--no-use]\n", a)
				return 1
			}
			if query == "" {
				query = a
			}
		}
	}

	if query == "" {
		fmt.Fprintln(r.Stderr, "Usage: yawps php install <version> [--ts] [--x86] [--no-use]")
		return 1
	}

	existing := r.Php.ListInstalled()
	autoSwitch := !noUse || len(existing) == 0

	fmt.Fprintf(r.Stdout, "\nStarting installation for PHP '%s' (%s %s)...\n", query, strings.ToUpper(relType), arch)
	res, err := r.Php.Install(rt.InstallOptions{
		Query:      query,
		Type:       relType,
		Arch:       arch,
		AutoSwitch: autoSwitch,
	}, func(p platform.ProgressInfo) {
		fmt.Fprintf(r.Stdout, "\r[%3d%%] %-60s", p.Percent, p.Message)
	})
	fmt.Fprintln(r.Stdout, "")

	if err != nil {
		fmt.Fprintf(r.Stderr, "\n[ERROR] Installation failed: %v\n\n", err)
		return 1
	}

	if res.AlreadyInstalled {
		fmt.Fprintf(r.Stdout, "\nPHP %s is already installed in %s\n", res.Release.Version, res.TargetDir)
	} else {
		fmt.Fprintf(r.Stdout, "\n[OK] Successfully installed PHP %s in %s\n", res.Release.Version, res.TargetDir)
	}

	if autoSwitch && res.Release != nil {
		fmt.Fprintf(r.Stdout, "* Active PHP set to: %s\n\n", res.Release.ID)
	}
	return 0
}

func (r *Runner) handlePhpUse(args []string) int {
	if len(args) == 0 || strings.TrimSpace(args[0]) == "" {
		fmt.Fprintln(r.Stderr, "Usage: yawps php use <version>")
		return 1
	}
	target, err := r.Php.Switch(args[0])
	if err != nil {
		fmt.Fprintf(r.Stderr, "\n[ERROR] %v\n\n", err)
		return 1
	}
	fmt.Fprintf(r.Stdout, "\n[OK] Active PHP switched to: %s (%s)\n\n", target.ID, target.Path)
	return 0
}

func (r *Runner) handlePhpCurrent() int {
	cur := r.Php.GetCurrent()
	if cur == nil {
		fmt.Fprintln(r.Stdout, "\nNo PHP version currently active. Use 'yawps php use <version>' to activate one.")
		return 0
	}

	fmt.Fprintf(r.Stdout, "\n* Active PHP Version: %s\n", cur.ID)
	fmt.Fprintf(r.Stdout, "  Junction: %s -> %s\n\n", r.Php.CurrentLink(), cur.Path)

	cmd := exec.Command(cur.ExecutablePath, "-v")
	cmd.Stdout = r.Stdout
	cmd.Stderr = r.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(r.Stderr, "Failed to invoke php -v: %v\n", err)
		return 1
	}
	fmt.Fprintln(r.Stdout, "")
	return 0
}

func (r *Runner) handlePhpUpdate(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(r.Stdout, "\nChecking for official PHP patch updates...")
		updates, err := r.Php.CheckUpdates()
		if err != nil {
			fmt.Fprintf(r.Stderr, "Error checking updates: %v\n", err)
			return 1
		}
		if len(updates) == 0 {
			fmt.Fprintln(r.Stdout, "[OK] All installed PHP versions are up to date!")
			return 0
		}
		for _, u := range updates {
			fmt.Fprintf(r.Stdout, "  - %s -> %s available\n", u.InstalledID, u.LatestVersion)
		}
		fmt.Fprintln(r.Stdout, "")
		return 0
	}

	versionID := args[0]
	fmt.Fprintf(r.Stdout, "\nUpdating PHP '%s'...\n", versionID)
	res, err := r.Php.Update(versionID, func(p platform.ProgressInfo) {
		fmt.Fprintf(r.Stdout, "\r[%3d%%] %-60s", p.Percent, p.Message)
	})
	fmt.Fprintln(r.Stdout, "")
	if err != nil {
		fmt.Fprintf(r.Stderr, "\n[ERROR] Update failed: %v\n\n", err)
		return 1
	}
	if !res.Updated {
		fmt.Fprintf(r.Stdout, "[OK] %s (%s)\n\n", res.Message, res.CurrentVersion)
		return 0
	}
	fmt.Fprintf(r.Stdout, "[OK] Updated PHP %s -> %s (switched=%v)\n\n", res.OldVersion, res.NewVersion, res.Switched)
	return 0
}

func (r *Runner) handlePhpExt(args []string) int {
	if len(args) == 0 || strings.EqualFold(args[0], "list") {
		versionID := ""
		if len(args) > 1 {
			versionID = args[1]
		}
		exts, err := r.Php.GetExtensions(versionID)
		if err != nil {
			fmt.Fprintf(r.Stderr, "Error: %v\n", err)
			return 1
		}
		fmt.Fprintln(r.Stdout, "\nPHP Extensions:")
		for _, e := range exts {
			status := "disabled"
			if e.Enabled {
				status = "enabled "
			}
			fmt.Fprintf(r.Stdout, "  [%s] %-14s (%s - %s)\n", status, e.ID, e.Category, e.Name)
		}
		fmt.Fprintln(r.Stdout, "")
		return 0
	}

	sub := strings.ToLower(args[0])
	if sub == "enable" || sub == "disable" {
		if len(args) < 2 {
			fmt.Fprintf(r.Stderr, "Usage: yawps php ext %s <extension> [version]\n", sub)
			return 1
		}
		extName := args[1]
		versionID := ""
		if len(args) > 2 {
			versionID = args[2]
		}
		enable := sub == "enable"
		if err := r.Php.SetExtensionStatus(versionID, extName, enable); err != nil {
			fmt.Fprintf(r.Stderr, "Error: %v\n", err)
			return 1
		}
		action := "Disabled"
		if enable {
			action = "Enabled"
		}
		fmt.Fprintf(r.Stdout, "\n[OK] %s extension '%s'.\n\n", action, extName)
		return 0
	}

	fmt.Fprintln(r.Stderr, "Usage: yawps php ext [list|enable|disable] <extension> [version]")
	return 1
}

func (r *Runner) handlePhpEnv(args []string) int {
	sub := "check"
	if len(args) > 0 {
		sub = strings.ToLower(args[0])
	}

	switch sub {
	case "check", "status":
		status := r.Php.GetPathStatus()
		osInfo := platform.GetWindowsVersionInfo()
		fmt.Fprintln(r.Stdout, "\nPHP Environment & PATH Status:")
		if osInfo.IsWindows {
			fmt.Fprintf(r.Stdout, "Operating System: %s (%s)\n", osInfo.OSName, osInfo.Kernel)
		}
		fmt.Fprintf(r.Stdout, "Current Junction: %s\n", status.CurrentLink)
		inPathStr := "No"
		if status.IsInUserPath {
			inPathStr = "Yes"
		}
		fmt.Fprintf(r.Stdout, "In User PATH:     %s\n", inPathStr)
		fmt.Fprintln(r.Stdout, "Active 'php.exe' precedence:")
		if len(status.ActiveLocations) > 0 {
			for _, loc := range status.ActiveLocations {
				note := "(external)"
				if platform.IsPathManagedByDir(loc, status.CurrentLink) {
					note = "(managed by YAWPS)"
				}
				fmt.Fprintf(r.Stdout, "  - %s %s\n", loc, note)
			}
		} else {
			fmt.Fprintln(r.Stdout, "  No php.exe detected in PATH.")
		}
		fmt.Fprintln(r.Stdout, "")
		return 0

	case "fix":
		if err := r.Php.FixPath(); err != nil {
			fmt.Fprintf(r.Stderr, "Error: %v\n", err)
			return 1
		}
		fmt.Fprintln(r.Stdout, "\n[OK] Added PHP current junction to User PATH.")
		return 0

	case "remove", "unlink":
		if err := r.Php.RemovePath(); err != nil {
			fmt.Fprintf(r.Stderr, "Error: %v\n", err)
			return 1
		}
		fmt.Fprintln(r.Stdout, "\n[OK] Removed PHP current junction from User PATH and unlinked junction.")
		return 0

	default:
		fmt.Fprintln(r.Stderr, "Usage: yawps php env [check|fix|remove]")
		return 1
	}
}

func (r *Runner) handlePhpCache(args []string) int {
	if len(args) == 0 || strings.ToLower(args[0]) != "clean" {
		fmt.Fprintln(r.Stderr, "Usage: yawps php cache clean [version]")
		return 1
	}
	filter := ""
	if len(args) > 1 {
		filter = args[1]
	}
	deleted, err := r.Php.CleanCache(filter)
	if err != nil {
		fmt.Fprintf(r.Stderr, "Error: %v\n", err)
		return 1
	}
	fmt.Fprintf(r.Stdout, "\n[OK] Deleted %d cached zip archive(s).\n\n", len(deleted))
	return 0
}

func (r *Runner) handlePhpUninstall(args []string) int {
	versionID := ""
	cleanCache := false
	autoSwitch := true
	yes := false

	for _, a := range args {
		switch a {
		case "--clean-cache":
			cleanCache = true
		case "--no-switch":
			autoSwitch = false
		case "-y", "--yes", "--force":
			yes = true
		default:
			if strings.HasPrefix(a, "-") {
				fmt.Fprintf(r.Stderr, "Unknown flag for uninstall: %s\nUsage: yawps php uninstall <version> [--clean-cache] [--no-switch] [-y]\n", a)
				return 1
			}
			if versionID == "" {
				versionID = a
			}
		}
	}

	if versionID == "" {
		fmt.Fprintln(r.Stderr, "Usage: yawps php uninstall <version> [--clean-cache] [--no-switch] [-y]")
		return 1
	}

	if !yes {
		if !r.confirmPrompt(fmt.Sprintf("Uninstall PHP '%s'?", versionID)) {
			fmt.Fprintln(r.Stdout, "Cancelled.")
			return 0
		}
	}

	res, err := r.Php.Uninstall(rt.UninstallOptions{
		VersionID:  versionID,
		CleanCache: cleanCache,
		AutoSwitch: autoSwitch,
	})
	if err != nil {
		fmt.Fprintf(r.Stderr, "Error: %v\n", err)
		return 1
	}

	msg := fmt.Sprintf("\n[OK] Successfully uninstalled PHP %s.", res.Target.Version)
	if res.SwitchedTo != nil {
		msg += fmt.Sprintf(" (Switched active to %s)", res.SwitchedTo.Version)
	}
	fmt.Fprintln(r.Stdout, msg)
	fmt.Fprintln(r.Stdout, "")
	return 0
}

func (r *Runner) handleCleanup(args []string) int {
	purgeAll := false
	yes := false

	for _, a := range args {
		switch a {
		case "--purge", "--all":
			purgeAll = true
		case "-y", "--yes", "--force":
			yes = true
		default:
			fmt.Fprintf(r.Stderr, "Unknown flag for cleanup: %s\nUsage: yawps cleanup [--purge] [-y]\n", a)
			return 1
		}
	}

	if purgeAll && !yes {
		if !r.confirmPrompt(fmt.Sprintf("Permanently delete %s and all managed engines/tools?", r.Reg.Paths().BaseDir)) {
			fmt.Fprintln(r.Stdout, "Cancelled.")
			return 0
		}
	}

	res, err := r.Reg.FullCleanup(purgeAll)
	if err != nil {
		fmt.Fprintf(r.Stderr, "[ERROR] Cleanup failed: %v\n", err)
		return 1
	}

	fmt.Fprintln(r.Stdout, "\n[OK] YAWPS workstation cleanup completed!")
	if res.PathRemoved {
		fmt.Fprintln(r.Stdout, "  - Removed YAWPS entries from Windows User PATH.")
	}
	if res.JunctionRemoved {
		fmt.Fprintln(r.Stdout, "  - Unlinked active directory junctions.")
	}
	if res.BaseDirDeleted {
		fmt.Fprintf(r.Stdout, "  - Deleted %s directory.\n", r.Reg.Paths().BaseDir)
	}
	fmt.Fprintln(r.Stdout, "")
	return 0
}

func (r *Runner) handleComposer(args []string) int {
	sub := "status"
	rest := []string{}
	if len(args) > 0 {
		sub = strings.ToLower(args[0])
		rest = args[1:]
	}

	switch sub {
	case "status", "info":
		status, err := r.Comp.GetStatus()
		if err != nil {
			fmt.Fprintf(r.Stderr, "Error checking Composer: %v\n", err)
			return 1
		}
		fmt.Fprintln(r.Stdout, "\nComposer Status:")
		if !status.DependencySatisfied {
			fmt.Fprintf(r.Stdout, "  PHP Dependency:  [!] %s\n", status.DependencyMessage)
		}
		if status.Installed {
			fmt.Fprintf(r.Stdout, "  Status:          Installed\n")
			fmt.Fprintf(r.Stdout, "  Version:         %s (%s)\n", status.Version, status.ReleaseDate)
			if status.IsUpToDate {
				fmt.Fprintf(r.Stdout, "  Up to Date:      Yes (latest: %s)\n", status.LatestVersion)
			} else if status.LatestVersion != "" {
				fmt.Fprintf(r.Stdout, "  Up to Date:      Update available: %s (run 'yawps composer update')\n", status.LatestVersion)
			}
			fmt.Fprintf(r.Stdout, "  Executable:      %s\n", status.Location)
			fmt.Fprintf(r.Stdout, "  Active PHP:      %s\n", status.ActivePhp)
			fmt.Fprintf(r.Stdout, "  Global Packages: %d installed\n", status.PackagesCount)
			fmt.Fprintf(r.Stdout, "  Global Bin:      %s\n", status.GlobalBinDir)
		} else {
			fmt.Fprintln(r.Stdout, "  Status: Not Installed")
			if status.LatestVersion != "" {
				fmt.Fprintf(r.Stdout, "  Latest Release:  %s\n", status.LatestVersion)
			}
			fmt.Fprintln(r.Stdout, "\nRun 'yawps composer install' to download and set up Composer.")
		}
		fmt.Fprintln(r.Stdout, "")
		return 0

	case "install":
		fmt.Fprintln(r.Stdout, "\nDownloading and installing Composer...")
		res, err := r.Comp.Install(func(p platform.ProgressInfo) {
			if p.Percent > 0 {
				fmt.Fprintf(r.Stdout, "\r[%3d%%] %s", p.Percent, p.Message)
			}
		})
		fmt.Fprintln(r.Stdout, "")
		if err != nil || !res.Success {
			errMsg := ""
			if err != nil {
				errMsg = err.Error()
			} else if res != nil {
				errMsg = res.Error
			}
			fmt.Fprintf(r.Stderr, "[ERROR] Failed to install Composer: %s\n", errMsg)
			return 1
		}
		fmt.Fprintln(r.Stdout, "[OK] Composer installed successfully!")
		if res.Output != "" {
			fmt.Fprintln(r.Stdout, res.Output)
		}
		fmt.Fprintln(r.Stdout, "")
		return 0

	case "update":
		fmt.Fprintln(r.Stdout, "\nUpdating Composer...")
		res, err := r.Comp.Update(func(p platform.ProgressInfo) {
			if p.Percent > 0 {
				fmt.Fprintf(r.Stdout, "\r[%3d%%] %s", p.Percent, p.Message)
			}
		})
		fmt.Fprintln(r.Stdout, "")
		if err != nil || !res.Success {
			errMsg := ""
			if err != nil {
				errMsg = err.Error()
			} else if res != nil {
				errMsg = res.Error
			}
			fmt.Fprintf(r.Stderr, "[ERROR] Failed to update Composer: %s\n", errMsg)
			return 1
		}
		fmt.Fprintln(r.Stdout, "[OK] Composer updated successfully!")
		if res.Output != "" {
			fmt.Fprintln(r.Stdout, res.Output)
		}
		fmt.Fprintln(r.Stdout, "")
		return 0

	case "packages", "list", "pkgs":
		packages, err := r.Comp.GetGlobalPackages()
		if err != nil {
			fmt.Fprintf(r.Stderr, "Error fetching packages: %v\n", err)
			return 1
		}
		if len(packages) == 0 {
			fmt.Fprintln(r.Stdout, "\nNo global Composer packages installed.")
			fmt.Fprintln(r.Stdout, "Install one using: yawps composer require <vendor/package>")
			return 0
		}
		fmt.Fprintf(r.Stdout, "\nGlobally Installed Composer Packages (%d):\n", len(packages))
		for _, p := range packages {
			constraint := ""
			if p.Constraint != "" {
				constraint = fmt.Sprintf(" [%s]", p.Constraint)
			}
			bins := ""
			if len(p.Binaries) > 0 {
				bins = fmt.Sprintf(" (CLI: %s)", strings.Join(p.Binaries, ", "))
			}
			fmt.Fprintf(r.Stdout, "  - %-28s %-14s%s%s %s\n", p.Name, p.Version, constraint, bins, p.Description)
		}
		fmt.Fprintln(r.Stdout, "")
		return 0

	case "require", "add":
		pkg := ""
		pkgVer := ""
		for i := 0; i < len(rest); i++ {
			a := rest[i]
			switch {
			case (a == "-v" || a == "--pkg-version") && i+1 < len(rest):
				pkgVer = rest[i+1]
				i++
			case strings.HasPrefix(a, "--pkg-version="):
				pkgVer = strings.TrimPrefix(a, "--pkg-version=")
			case strings.HasPrefix(a, "-v="):
				pkgVer = strings.TrimPrefix(a, "-v=")
			case strings.HasPrefix(a, "-"):
				fmt.Fprintf(r.Stderr, "Unknown flag: %s\nUsage: yawps composer require <package-name> [-v <version>]\n", a)
				return 1
			default:
				if pkg == "" {
					pkg = a
				}
			}
		}
		if pkg == "" {
			fmt.Fprintln(r.Stderr, "Usage: yawps composer require <package-name> [-v <version>]")
			return 1
		}
		fmt.Fprintf(r.Stdout, "\nInstalling global package %s...\n", pkg)
		res, err := r.Comp.InstallGlobalPackage(pkg, pkgVer, func(line string) {
			fmt.Fprintln(r.Stdout, "  "+line)
		})
		if err != nil || !res.Success {
			errMsg := ""
			if err != nil {
				errMsg = err.Error()
			} else if res != nil {
				errMsg = res.Error
			}
			fmt.Fprintf(r.Stderr, "[ERROR] Failed: %s\n", errMsg)
			return 1
		}
		fmt.Fprintf(r.Stdout, "[OK] Package %s installed globally!\n\n", pkg)
		return 0

	case "remove":
		if len(rest) == 0 {
			fmt.Fprintln(r.Stderr, "Usage: yawps composer remove <package-name...>")
			return 1
		}
		fmt.Fprintf(r.Stdout, "\nRemoving global package(s): %s...\n", strings.Join(rest, ", "))
		res, err := r.Comp.RemoveGlobalPackages(rest, func(line string) {
			fmt.Fprintln(r.Stdout, "  "+line)
		})
		if err != nil || !res.Success {
			errMsg := ""
			if err != nil {
				errMsg = err.Error()
			} else if res != nil {
				errMsg = res.Error
			}
			fmt.Fprintf(r.Stderr, "[ERROR] Failed: %s\n", errMsg)
			return 1
		}
		fmt.Fprint(r.Stdout, "[OK] Package(s) removed globally!\n\n")
		return 0

	case "uninstall", "clean-uninstall":
		opts := composer.ComposerUninstallOptions{
			RemoveBin:               true,
			RemoveFromPath:          true,
			CleanCache:              true,
			PurgePackages:           false,
			RemoveGlobalBinFromPath: false,
		}
		for _, a := range rest {
			switch a {
			case "--purge-packages", "--all":
				opts.PurgePackages = true
			case "--keep-path":
				opts.RemoveFromPath = false
			case "--keep-cache":
				opts.CleanCache = false
			case "--remove-global-bin":
				opts.RemoveGlobalBinFromPath = true
			}
		}
		res, err := r.Comp.Uninstall(opts)
		if err != nil {
			fmt.Fprintf(r.Stderr, "[ERROR] Error removing Composer: %v\n", err)
			return 1
		}
		fmt.Fprintf(r.Stdout, "\n[OK] %s\n\n", res.Message)
		return 0

	default:
		fmt.Fprintf(r.Stderr, "Unknown composer command: %s\nAvailable: status, install, update, packages, require, remove, uninstall\n", sub)
		return 1
	}
}

func (r *Runner) printHelp() {
	fmt.Fprintf(r.Stdout, `
%s

Usage: yawps [command] [options]

Workspace Commands:
  status                                    Show status across all engines & tools
  cleanup [--purge] [-y]                    Decouple PATH/junctions (and optionally purge data)
  gui, ui                                   Launch the Desktop Window GUI
  version, --version                        Show version information
  help, --help                              Show this help message

PHP Engine Commands:
  php list, ls                              List installed PHP versions
  php list-remote [--ts] [--x86] [--limit N] List official releases from windows.php.net
  php install <version> [--ts] [--x86] [--no-use]  Install and configure a PHP version
  php use <version>                         Switch active PHP version
  php current                               Show active PHP version and run php -v
  php update [version]                      Check or install branch patch updates
  php enable | disable                      Enable or disable PHP on workstation PATH/junction
  php ext [list|enable|disable] <ext> [ver] Manage PHP extensions in php.ini
  php env [check|fix|remove]                Inspect or mutate PHP User PATH & junction
  php cache clean [version]                 Clean cached PHP zip archives
  php uninstall <version> [--clean-cache] [--no-switch] [-y]  Uninstall a PHP version

Composer Tool Commands:
  composer status                           Inspect Composer and active PHP dependency
  composer install                          Download & configure Composer (requires active PHP)
  composer update                           Update Composer to latest release
  composer packages                         List globally installed PHP packages
  composer require <pkg> [-v <ver>]         Install a global PHP package
  composer remove <pkg...>                  Remove globally installed PHP package(s)
  composer uninstall [--purge-packages]     Cleanly uninstall Composer
`, AppBanner)
}
