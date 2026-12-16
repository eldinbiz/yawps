package cli

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	goruntime "runtime"
	"strconv"
	"strings"

	"yawps/pkg/engines/golang"
	"yawps/pkg/engines/nodejs"
	"yawps/pkg/engines/php"
	"yawps/pkg/platform"
	rt "yawps/pkg/runtime"
	"yawps/pkg/tools/composer"
	"yawps/pkg/tools/pkgman"
)

const AppBanner = "YAWPS v0.2.0 (YAWPS Ain't a Windows PHP-only Switcher)"

type Runner struct {
	Reg    *rt.Registry
	Php    *php.Engine
	Go     rt.Engine
	GoEng  *golang.Engine
	Node   *nodejs.Engine
	Comp   *composer.Tool
	Pkgman *pkgman.Tool
	Stdout io.Writer
	Stderr io.Writer
	Stdin  io.Reader
	IsTTY  func() bool
}

func NewRunner(reg *rt.Registry, phpEng *php.Engine, goEng *golang.Engine, nodeEng *nodejs.Engine, comp *composer.Tool, pkgmanTool *pkgman.Tool) *Runner {
	var goRuntime rt.Engine
	if goEng != nil {
		goRuntime = goEng
	} else if reg != nil {
		if eng, err := reg.GetEngine("go"); err == nil {
			goRuntime = eng
			if typed, ok := eng.(*golang.Engine); ok {
				goEng = typed
			}
		}
	}
	return &Runner{
		Reg:    reg,
		Php:    phpEng,
		Go:     goRuntime,
		GoEng:  goEng,
		Node:   nodeEng,
		Comp:   comp,
		Pkgman: pkgmanTool,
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

func Run(reg *rt.Registry, phpEng *php.Engine, goEng *golang.Engine, nodeEng *nodejs.Engine, comp *composer.Tool, pkgmanTool *pkgman.Tool, args []string) (bool, int) {
	return NewRunner(reg, phpEng, goEng, nodeEng, comp, pkgmanTool).Run(args)
}

func (r *Runner) resolveEngine(id string) rt.Engine {
	if id == "php" && r.Php != nil {
		return r.Php
	}
	if id == "go" {
		if r.GoEng != nil {
			return r.GoEng
		}
		if r.Go != nil {
			return r.Go
		}
	}
	if id == "node" && r.Node != nil {
		return r.Node
	}
	if r.Reg != nil {
		if eng, err := r.Reg.GetEngine(id); err == nil {
			return eng
		}
	}
	return nil
}

func (r *Runner) resolveGoEngine() *golang.Engine {
	if r.GoEng != nil {
		return r.GoEng
	}
	if typed, ok := r.Go.(*golang.Engine); ok {
		return typed
	}
	if r.Reg != nil {
		if eng, err := r.Reg.GetEngine("go"); err == nil {
			if typed, ok := eng.(*golang.Engine); ok {
				return typed
			}
		}
	}
	return nil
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

	case "go":
		return true, r.handleGo(args[1:])

	case "node":
		return true, r.handleNode(args[1:])

	case "dart":
		return true, r.handleDart(args[1:])

	case "flutter":
		return true, r.handleFlutter(args[1:])

	case "npm", "pnpm", "yarn":
		return true, r.handlePackageManager(cmd, args[1:])

	case "corepack":
		return true, r.handleCorepack(args[1:])

	case "pkgman":
		return true, r.handlePkgman(args[1:])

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
		fmt.Fprintf(r.Stdout, "  - %-10s %-22s [%s] (dependency: %s)\n", tool.ID, tool.DisplayName, instLabel, depLabel)
	}
	fmt.Fprintln(r.Stdout, "")
	return 0
}

type engineCLIConfig struct {
	engineID          string
	displayName       string
	exeName           string
	versionArgs       []string
	exampleVersion    string
	defaultType       string
	defaultArch       string
	usageSubcommands  string
	remoteUsage       string
	installUsage      string
	remoteSource      string
	remoteHint        string
	envFixMsg         string
	envRemoveMsg      string
	allowFlavorFlags  bool
	allowChannelFlags bool
}

var phpCLIConfig = engineCLIConfig{
	engineID:         "php",
	displayName:      "PHP",
	exeName:          "php.exe",
	versionArgs:      []string{"-v"},
	exampleVersion:   "8.3",
	defaultType:      "nts",
	defaultArch:      "x64",
	usageSubcommands: "<list|list-remote|install|use|current|update|uninstall|enable|disable|ext|env|cache>",
	remoteUsage:      "Usage: yawps php list-remote [--ts] [--x86] [--limit N]",
	installUsage:     "Usage: yawps php install <version> [--ts] [--x86] [--no-use]",
	remoteSource:     "windows.php.net",
	remoteHint:       "Use --ts for Thread Safe and --x86 for 32-bit.",
	envFixMsg:        "\n[OK] Added PHP current junction to User PATH.",
	envRemoveMsg:     "\n[OK] Removed PHP current junction from User PATH and unlinked junction.",
	allowFlavorFlags: true,
}

var goCLIConfig = engineCLIConfig{
	engineID:          "go",
	displayName:       "Go",
	exeName:           "go.exe",
	versionArgs:       []string{"version"},
	exampleVersion:    "1.24",
	defaultType:       "stable",
	defaultArch:       "amd64",
	usageSubcommands:  "<list|list-remote|install|use|current|update|uninstall|enable|disable|env|config|tools|cache>",
	remoteUsage:       "Usage: yawps go list-remote [--arch amd64|386|arm64] [--x86|--386|--arm64] [--unstable|--all] [--limit N]",
	installUsage:      "Usage: yawps go install <version> [--arch amd64|386|arm64] [--x86|--386|--arm64] [--unstable|--all] [--no-use]",
	remoteSource:      "go.dev/dl/",
	remoteHint:        "Use --unstable/--all for RC/Beta pre-releases and --arch <amd64|386|arm64>.",
	envFixMsg:         "\n[OK] Added Go bin directory to User PATH and configured GOROOT.",
	envRemoveMsg:      "\n[OK] Removed Go bin directory from User PATH, unlinked junction, and cleaned managed GOROOT.",
	allowChannelFlags: true,
}

func (r *Runner) handlePhp(args []string) int {
	eng := r.resolveEngine("php")
	if eng == nil {
		fmt.Fprintln(r.Stderr, "Error: PHP engine is not registered.")
		return 1
	}
	if len(args) > 0 && strings.EqualFold(strings.TrimSpace(args[0]), "ext") {
		return r.handlePhpExt(args[1:])
	}
	return r.handleEngine(phpCLIConfig, eng, args)
}

func (r *Runner) handleGo(args []string) int {
	eng := r.resolveEngine("go")
	if eng == nil {
		fmt.Fprintln(r.Stderr, "Error: Go engine is not registered.")
		return 1
	}
	if len(args) > 0 {
		sub := strings.TrimSpace(args[0])
		if strings.EqualFold(sub, "config") {
			return r.handleGoConfig(args[1:])
		}
		if strings.EqualFold(sub, "tools") {
			return r.handleGoTools(args[1:])
		}
	}
	return r.handleEngine(goCLIConfig, eng, args)
}

func normalizeGoCLIArch(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "amd64", "x64":
		return "amd64", true
	case "386", "x86":
		return "386", true
	case "arm64":
		return "arm64", true
	default:
		return "", false
	}
}

func (r *Runner) handleEngine(cfg engineCLIConfig, eng rt.Engine, args []string) int {
	if len(args) == 0 {
		fmt.Fprintf(r.Stderr, "Usage: yawps %s %s\n", cfg.engineID, cfg.usageSubcommands)
		return 1
	}

	sub := strings.ToLower(strings.TrimSpace(args[0]))
	rest := args[1:]

	switch sub {
	case "list", "ls":
		return r.handleEngineList(cfg, eng)
	case "list-remote", "available":
		return r.handleEngineListRemote(cfg, eng, rest)
	case "install":
		return r.handleEngineInstall(cfg, eng, rest)
	case "use":
		return r.handleEngineUse(cfg, eng, rest)
	case "current":
		return r.handleEngineCurrent(cfg, eng)
	case "update":
		return r.handleEngineUpdate(cfg, eng, rest)
	case "enable":
		if _, err := r.Reg.SetEngineEnabled(cfg.engineID, true); err != nil {
			fmt.Fprintf(r.Stderr, "Error enabling %s: %v\n", cfg.displayName, err)
			return 1
		}
		fmt.Fprintf(r.Stdout, "\n[OK] %s enabled on workstation (junction & PATH restored).\n\n", cfg.displayName)
		return 0
	case "disable":
		if _, err := r.Reg.SetEngineEnabled(cfg.engineID, false); err != nil {
			fmt.Fprintf(r.Stderr, "Error disabling %s: %v\n", cfg.displayName, err)
			return 1
		}
		fmt.Fprintf(r.Stdout, "\n[OK] %s disabled on workstation (PATH removed & junction unlinked; installed versions kept).\n\n", cfg.displayName)
		return 0
	case "env":
		return r.handleEngineEnv(cfg, eng, rest)
	case "cache":
		return r.handleEngineCache(cfg, eng, rest)
	case "uninstall", "remove", "rm":
		return r.handleEngineUninstall(cfg, eng, rest)
	default:
		fmt.Fprintf(r.Stderr, "Unknown %s subcommand: %s\nRun 'yawps --help' for available commands.\n", cfg.engineID, args[0])
		return 1
	}
}

func (r *Runner) handleEngineList(cfg engineCLIConfig, eng rt.Engine) int {
	installed := eng.ListInstalled()
	if len(installed) == 0 {
		fmt.Fprintf(r.Stdout, "\nNo %s versions installed yet.\n", cfg.displayName)
		fmt.Fprintf(r.Stdout, "Run 'yawps %s install <version>' to install one (e.g. yawps %s install %s).\n", cfg.engineID, cfg.engineID, cfg.exampleVersion)
		return 0
	}

	fmt.Fprintf(r.Stdout, "\nInstalled %s Versions:\n", cfg.displayName)
	for _, v := range installed {
		activeMarker := "  "
		tag := ""
		if v.IsActive {
			activeMarker = "* "
			tag = " (active)"
		}
		typeLabel := v.Type
		if cfg.allowFlavorFlags {
			typeLabel = strings.ToUpper(typeLabel)
		}
		fmt.Fprintf(r.Stdout, " %s%-20s %-8s %-6s %s%s\n", activeMarker, v.ID, typeLabel, v.Arch, v.Path, tag)
	}
	fmt.Fprintln(r.Stdout, "")
	return 0
}

func (r *Runner) handleEngineListRemote(cfg engineCLIConfig, eng rt.Engine, args []string) int {
	relType := cfg.defaultType
	arch := cfg.defaultArch
	limit := 0

	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case cfg.allowFlavorFlags && a == "--ts":
			relType = "ts"
		case cfg.allowFlavorFlags && a == "--nts":
			relType = "nts"
		case cfg.allowFlavorFlags && a == "--x86":
			arch = "x86"
		case cfg.allowFlavorFlags && a == "--x64":
			arch = "x64"
		case cfg.allowChannelFlags && a == "--unstable":
			relType = "unstable"
		case cfg.allowChannelFlags && a == "--all":
			relType = "all"
		case cfg.allowChannelFlags && a == "--stable":
			relType = "stable"
		case cfg.allowChannelFlags && (a == "--x86" || a == "--386"):
			arch = "386"
		case cfg.allowChannelFlags && (a == "--x64" || a == "--amd64"):
			arch = "amd64"
		case cfg.allowChannelFlags && a == "--arm64":
			arch = "arm64"
		case cfg.allowChannelFlags && a == "--arch":
			if i+1 >= len(args) {
				fmt.Fprintln(r.Stderr, cfg.remoteUsage)
				return 1
			}
			norm, ok := normalizeGoCLIArch(args[i+1])
			if !ok {
				fmt.Fprintf(r.Stderr, "Unsupported Go arch: %s (expected amd64, 386, or arm64)\n", args[i+1])
				return 1
			}
			arch = norm
			i++
		case cfg.allowChannelFlags && strings.HasPrefix(a, "--arch="):
			norm, ok := normalizeGoCLIArch(strings.TrimPrefix(a, "--arch="))
			if !ok {
				fmt.Fprintf(r.Stderr, "Unsupported Go arch: %s (expected amd64, 386, or arm64)\n", strings.TrimPrefix(a, "--arch="))
				return 1
			}
			arch = norm
		case a == "--limit":
			if i+1 >= len(args) {
				fmt.Fprintln(r.Stderr, cfg.remoteUsage)
				return 1
			}
			n, err := strconv.Atoi(args[i+1])
			if err != nil || n <= 0 {
				fmt.Fprintf(r.Stderr, "Invalid --limit value: %s\n", args[i+1])
				return 1
			}
			limit = n
			i++
		case strings.HasPrefix(a, "--limit="):
			val := strings.TrimPrefix(a, "--limit=")
			n, err := strconv.Atoi(val)
			if err != nil || n <= 0 {
				fmt.Fprintf(r.Stderr, "Invalid --limit value: %s\n", val)
				return 1
			}
			limit = n
		case strings.HasPrefix(a, "-"):
			fmt.Fprintf(r.Stderr, "Unknown flag for list-remote: %s\n%s\n", a, cfg.remoteUsage)
			return 1
		}
	}

	fmt.Fprintf(r.Stdout, "\nFetching official %s releases from %s...\n", cfg.displayName, cfg.remoteSource)
	releases, err := eng.FetchRemote()
	if err != nil {
		fmt.Fprintf(r.Stderr, "Error fetching releases: %v\n", err)
		return 1
	}

	installedSet := make(map[string]bool)
	for _, v := range eng.ListInstalled() {
		installedSet[strings.ToLower(v.ID)] = true
	}

	headerType := relType
	if cfg.allowFlavorFlags {
		headerType = strings.ToUpper(relType)
	}
	fmt.Fprintf(r.Stdout, "\nAvailable Official Releases (%s %s):\n", headerType, arch)
	count := 0
	for _, rel := range releases {
		matchType := strings.EqualFold(rel.Type, relType) || (cfg.allowChannelFlags && relType == "all")
		if matchType && strings.EqualFold(rel.Arch, arch) {
			mark := ""
			if installedSet[strings.ToLower(rel.ID)] {
				mark = " [installed]"
			}
			detail := rel.Compiler
			if cfg.allowChannelFlags {
				detail = rel.Type + ", " + rel.Arch
			}
			fmt.Fprintf(r.Stdout, "  - %-22s (%s %s, %s)%s\n", rel.ID, cfg.displayName, rel.Version, detail, mark)
			count++
			if limit > 0 && count >= limit {
				break
			}
		}
	}
	fmt.Fprintf(r.Stdout, "\nShowing %d %s %s release(s). %s\n\n", count, headerType, arch, cfg.remoteHint)
	return 0
}

func (r *Runner) handleEngineInstall(cfg engineCLIConfig, eng rt.Engine, args []string) int {
	query := ""
	relType := cfg.defaultType
	arch := cfg.defaultArch
	noUse := false

	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case cfg.allowFlavorFlags && a == "--ts":
			relType = "ts"
		case cfg.allowFlavorFlags && a == "--nts":
			relType = "nts"
		case cfg.allowFlavorFlags && a == "--x86":
			arch = "x86"
		case cfg.allowFlavorFlags && a == "--x64":
			arch = "x64"
		case cfg.allowChannelFlags && a == "--unstable":
			relType = "unstable"
		case cfg.allowChannelFlags && a == "--all":
			relType = "all"
		case cfg.allowChannelFlags && a == "--stable":
			relType = "stable"
		case cfg.allowChannelFlags && (a == "--x86" || a == "--386"):
			arch = "386"
		case cfg.allowChannelFlags && (a == "--x64" || a == "--amd64"):
			arch = "amd64"
		case cfg.allowChannelFlags && a == "--arm64":
			arch = "arm64"
		case cfg.allowChannelFlags && a == "--arch":
			if i+1 >= len(args) {
				fmt.Fprintln(r.Stderr, cfg.installUsage)
				return 1
			}
			norm, ok := normalizeGoCLIArch(args[i+1])
			if !ok {
				fmt.Fprintf(r.Stderr, "Unsupported Go arch: %s (expected amd64, 386, or arm64)\n", args[i+1])
				return 1
			}
			arch = norm
			i++
		case cfg.allowChannelFlags && strings.HasPrefix(a, "--arch="):
			norm, ok := normalizeGoCLIArch(strings.TrimPrefix(a, "--arch="))
			if !ok {
				fmt.Fprintf(r.Stderr, "Unsupported Go arch: %s (expected amd64, 386, or arm64)\n", strings.TrimPrefix(a, "--arch="))
				return 1
			}
			arch = norm
		case a == "--no-use":
			noUse = true
		default:
			if strings.HasPrefix(a, "-") {
				fmt.Fprintf(r.Stderr, "Unknown flag for install: %s\n%s\n", a, cfg.installUsage)
				return 1
			}
			if query == "" {
				query = a
			}
		}
	}

	if query == "" {
		fmt.Fprintln(r.Stderr, cfg.installUsage)
		return 1
	}

	existing := eng.ListInstalled()
	autoSwitch := !noUse || len(existing) == 0

	labelType := relType
	if cfg.allowFlavorFlags {
		labelType = strings.ToUpper(relType)
	}
	fmt.Fprintf(r.Stdout, "\nStarting installation for %s '%s' (%s %s)...\n", cfg.displayName, query, labelType, arch)
	res, err := eng.Install(rt.InstallOptions{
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
		fmt.Fprintf(r.Stdout, "\n%s %s is already installed in %s\n", cfg.displayName, res.Release.Version, res.TargetDir)
	} else {
		fmt.Fprintf(r.Stdout, "\n[OK] Successfully installed %s %s in %s\n", cfg.displayName, res.Release.Version, res.TargetDir)
	}

	if autoSwitch && res.Release != nil {
		fmt.Fprintf(r.Stdout, "* Active %s set to: %s\n\n", cfg.displayName, res.Release.ID)
	}
	return 0
}

func (r *Runner) handleEngineUse(cfg engineCLIConfig, eng rt.Engine, args []string) int {
	if len(args) == 0 || strings.TrimSpace(args[0]) == "" {
		fmt.Fprintf(r.Stderr, "Usage: yawps %s use <version>\n", cfg.engineID)
		return 1
	}
	target, err := eng.Switch(args[0])
	if err != nil {
		fmt.Fprintf(r.Stderr, "\n[ERROR] %v\n\n", err)
		return 1
	}
	fmt.Fprintf(r.Stdout, "\n[OK] Active %s switched to: %s (%s)\n\n", cfg.displayName, target.ID, target.Path)
	return 0
}

func buildEngineCurrentCmd(goos, executablePath string, versionArgs []string) *exec.Cmd {
	lower := strings.ToLower(strings.TrimSpace(executablePath))
	if goos == "windows" && (strings.HasSuffix(lower, ".bat") || strings.HasSuffix(lower, ".cmd")) {
		cmdArgs := make([]string, 0, 2+len(versionArgs))
		cmdArgs = append(cmdArgs, "/c", executablePath)
		cmdArgs = append(cmdArgs, versionArgs...)
		cmd := exec.Command("cmd.exe", cmdArgs...)
		platform.ConfigureHiddenCmd(cmd)
		return cmd
	}
	return exec.Command(executablePath, versionArgs...)
}

func (r *Runner) handleEngineCurrent(cfg engineCLIConfig, eng rt.Engine) int {
	cur := eng.GetCurrent()
	if cur == nil {
		fmt.Fprintf(r.Stdout, "\nNo %s version currently active. Use 'yawps %s use <version>' to activate one.\n", cfg.displayName, cfg.engineID)
		return 0
	}

	fmt.Fprintf(r.Stdout, "\n* Active %s Version: %s\n", cfg.displayName, cur.ID)
	fmt.Fprintf(r.Stdout, "  Junction: %s -> %s\n\n", eng.CurrentLink(), cur.Path)

	cmd := buildEngineCurrentCmd(goruntime.GOOS, cur.ExecutablePath, cfg.versionArgs)
	cmd.Stdout = r.Stdout
	cmd.Stderr = r.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(r.Stderr, "Failed to invoke %s %s: %v\n", cfg.exeName, strings.Join(cfg.versionArgs, " "), err)
		return 1
	}
	fmt.Fprintln(r.Stdout, "")
	return 0
}

func (r *Runner) handleEngineUpdate(cfg engineCLIConfig, eng rt.Engine, args []string) int {
	if len(args) == 0 {
		fmt.Fprintf(r.Stdout, "\nChecking for official %s patch updates...\n", cfg.displayName)
		updates, err := eng.CheckUpdates()
		if err != nil {
			fmt.Fprintf(r.Stderr, "Error checking updates: %v\n", err)
			return 1
		}
		if len(updates) == 0 {
			fmt.Fprintf(r.Stdout, "[OK] All installed %s versions are up to date!\n", cfg.displayName)
			return 0
		}
		for _, u := range updates {
			fmt.Fprintf(r.Stdout, "  - %s -> %s available\n", u.InstalledID, u.LatestVersion)
		}
		fmt.Fprintln(r.Stdout, "")
		return 0
	}

	versionID := args[0]
	fmt.Fprintf(r.Stdout, "\nUpdating %s '%s'...\n", cfg.displayName, versionID)
	res, err := eng.Update(versionID, func(p platform.ProgressInfo) {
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
	fmt.Fprintf(r.Stdout, "[OK] Updated %s %s -> %s (switched=%v)\n\n", cfg.displayName, res.OldVersion, res.NewVersion, res.Switched)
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

func formatGoOverrideTag(entry golang.GoEnvEntry) string {
	switch entry.OverrideScope {
	case "user":
		if entry.HasSystemOverride {
			return "[OVERRIDE: User Env (HKCU) + System Env (HKLM)]"
		}
		return "[OVERRIDE: User Env (HKCU)]"
	case "system":
		return "[OVERRIDE: System Env (HKLM)]"
	case "session":
		return "[OVERRIDE: Session Env]"
	default:
		return ""
	}
}

func (r *Runner) handleGoConfig(args []string) int {
	goEng := r.resolveGoEngine()
	if goEng == nil {
		fmt.Fprintln(r.Stderr, "Error: Go engine is not available.")
		return 1
	}

	sub := "list"
	rest := args
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		sub = strings.ToLower(strings.TrimSpace(args[0]))
		rest = args[1:]
	}

	switch sub {
	case "list", "ls":
		showAll := false
		for _, a := range rest {
			if a == "--all" || a == "-a" {
				showAll = true
			} else {
				fmt.Fprintf(r.Stderr, "Error: unknown flag '%s' for 'yawps go config list'.\n", a)
				return 1
			}
		}
		snap, err := goEng.GetSettings()
		if err != nil {
			fmt.Fprintf(r.Stderr, "Error inspecting Go settings: %v\n", err)
			return 1
		}
		if !snap.DependencySatisfied {
			fmt.Fprintf(r.Stderr, "Error: %s\n", snap.DependencyMessage)
			return 1
		}
		ver := "(unknown)"
		if snap.ActiveVersion != nil {
			ver = snap.ActiveVersion.Version
		}
		items := snap.Curated
		heading := "Curated Go Settings"
		if showAll {
			items = snap.Entries
			heading = "All Go Environment Variables"
		}
		fmt.Fprintf(r.Stdout, "\n%s (Go %s)\nGOENV: %s\n\n", heading, ver, snap.GoEnvPath)
		for _, entry := range items {
			val := entry.Value
			if val == "" {
				val = "(unset)"
			}
			var tags []string
			if entry.Changed {
				tags = append(tags, "[changed]")
			}
			if entry.ReadOnly {
				tags = append(tags, "[read-only]")
			}
			if ov := formatGoOverrideTag(entry); ov != "" {
				tags = append(tags, ov)
			}
			if len(tags) > 0 {
				fmt.Fprintf(r.Stdout, "  %-16s = %-36s %s\n", entry.Key, val, strings.Join(tags, " "))
			} else {
				fmt.Fprintf(r.Stdout, "  %-16s = %s\n", entry.Key, val)
			}
		}
		fmt.Fprintln(r.Stdout, "")
		return 0

	case "get":
		if len(rest) != 1 || strings.TrimSpace(rest[0]) == "" {
			fmt.Fprintln(r.Stderr, "Usage: yawps go config get <KEY>")
			return 1
		}
		snap, err := goEng.GetSettings()
		if err != nil {
			fmt.Fprintf(r.Stderr, "Error inspecting Go settings: %v\n", err)
			return 1
		}
		if !snap.DependencySatisfied {
			fmt.Fprintf(r.Stderr, "Error: %s\n", snap.DependencyMessage)
			return 1
		}
		target := strings.ToUpper(strings.TrimSpace(rest[0]))
		for _, entry := range snap.Entries {
			if entry.Key == target {
				fmt.Fprintf(r.Stdout, "%s=%s\n", entry.Key, entry.Value)
				if ov := formatGoOverrideTag(entry); ov != "" {
					fmt.Fprintf(r.Stdout, "Override: %s (value=%s)\n", ov, entry.OverrideValue)
				}
				return 0
			}
		}
		fmt.Fprintf(r.Stderr, "Error: Go environment key '%s' was not found.\n", rest[0])
		return 1

	case "set":
		var key, val string
		if len(rest) == 1 {
			k, v, ok := strings.Cut(rest[0], "=")
			if !ok || strings.TrimSpace(k) == "" {
				fmt.Fprintln(r.Stderr, "Usage: yawps go config set <KEY> <VALUE> (or <KEY=VALUE>)")
				return 1
			}
			key, val = k, v
		} else if len(rest) == 2 {
			key, val = rest[0], rest[1]
		} else {
			fmt.Fprintln(r.Stderr, "Usage: yawps go config set <KEY> <VALUE> (or <KEY=VALUE>)")
			return 1
		}

		snap, err := goEng.SetSettings(map[string]string{key: val})
		if err != nil {
			fmt.Fprintf(r.Stderr, "Error updating Go setting: %v\n", err)
			return 1
		}
		_ = snap
		fmt.Fprintf(r.Stdout, "\n[OK] Updated Go setting %s.\n\n", strings.ToUpper(strings.TrimSpace(key)))
		return 0

	case "unset":
		if len(rest) == 0 {
			fmt.Fprintln(r.Stderr, "Usage: yawps go config unset <KEY...>")
			return 1
		}
		if _, err := goEng.UnsetSettings(rest); err != nil {
			fmt.Fprintf(r.Stderr, "Error resetting Go setting(s): %v\n", err)
			return 1
		}
		normalized := make([]string, 0, len(rest))
		for _, k := range rest {
			normalized = append(normalized, strings.ToUpper(strings.TrimSpace(k)))
		}
		fmt.Fprintf(r.Stdout, "\n[OK] Reset Go setting(s): %s\n\n", strings.Join(normalized, ", "))
		return 0

	case "migrate-override":
		skipConfirm := false
		var targetKey string
		for _, a := range rest {
			switch a {
			case "-y", "--yes", "--force":
				skipConfirm = true
			default:
				if strings.HasPrefix(a, "-") || targetKey != "" {
					fmt.Fprintln(r.Stderr, "Usage: yawps go config migrate-override <KEY> [-y|--yes]")
					return 1
				}
				targetKey = a
			}
		}
		if strings.TrimSpace(targetKey) == "" {
			fmt.Fprintln(r.Stderr, "Usage: yawps go config migrate-override <KEY> [-y|--yes]")
			return 1
		}

		snap, err := goEng.GetSettings()
		if err != nil {
			fmt.Fprintf(r.Stderr, "Error inspecting Go settings: %v\n", err)
			return 1
		}
		if !snap.DependencySatisfied {
			fmt.Fprintf(r.Stderr, "Error: %s\n", snap.DependencyMessage)
			return 1
		}

		upperKey := strings.ToUpper(strings.TrimSpace(targetKey))
		var matched *golang.GoEnvEntry
		for i := range snap.Entries {
			if snap.Entries[i].Key == upperKey {
				matched = &snap.Entries[i]
				break
			}
		}
		if matched != nil {
			if matched.ReadOnly {
				fmt.Fprintf(r.Stderr, "Error: %s is protected: %s\n", matched.Key, matched.ProtectedReason)
				return 1
			}
			if matched.HasSystemOverride {
				fmt.Fprintf(r.Stderr, "Error: cannot migrate %s cleanly because a Windows System (HKLM) override is also set.\n", matched.Key)
				return 1
			}
			if !matched.HasUserOverride {
				fmt.Fprintf(r.Stderr, "Error: no Windows User (HKCU) override found for %s.\n", matched.Key)
				return 1
			}
		}

		if !skipConfirm {
			curVal := ""
			if matched != nil {
				curVal = matched.OverrideValue
			}
			if !r.confirmPrompt(fmt.Sprintf("Move %s=%q from Windows User Environment (HKCU) into go/env?", upperKey, curVal)) {
				fmt.Fprintln(r.Stdout, "Cancelled.")
				return 0
			}
		}

		if _, err := goEng.MigrateUserEnvOverride(upperKey, ""); err != nil {
			fmt.Fprintf(r.Stderr, "Error migrating %s override: %v\n", upperKey, err)
			return 1
		}
		fmt.Fprintf(r.Stdout, "\n[OK] Migrated %s from Windows User Environment (HKCU) into go/env.\nNote: Already-open terminals may need a restart to drop the previous environment variable.\n\n", upperKey)
		return 0

	default:
		fmt.Fprintln(r.Stderr, "Usage: yawps go config [list [--all]|get <KEY>|set <KEY> <VAL>|unset <KEY...>|migrate-override <KEY> [-y]]")
		return 1
	}
}

func formatGoToolTags(t golang.GoToolInfo, includeCheckState bool) string {
	var tags []string
	if t.IsStaleToolchain {
		tags = append(tags, "[stale]")
	}
	if t.IsOutdated && t.LatestVersion != "" {
		tags = append(tags, "[outdated -> "+t.LatestVersion+"]")
	} else if t.UpdateCheckError != "" {
		tags = append(tags, "[check failed: "+t.UpdateCheckError+"]")
	} else if includeCheckState && t.CanUpdate && t.LatestVersion != "" {
		tags = append(tags, "[up-to-date]")
	}
	if !t.IsGoBinary {
		tags = append(tags, "[non-go]")
	} else if t.IsLocalBuild {
		tags = append(tags, "[local]")
	}
	return strings.Join(tags, " ")
}

func (r *Runner) printGoToolsSnapshot(snap *golang.GoToolsSnapshot, includeCheckState bool) {
	inPath := "No"
	if snap.IsBinInPath {
		inPath = "Yes"
	}
	activeStr := "(inactive/disabled - offline inspection)"
	if snap.DependencySatisfied && snap.ActiveVersion != nil {
		activeStr = "Go " + snap.ActiveVersion.Version
	}
	fmt.Fprintf(r.Stdout, "\nGo Tools Bin Dir: %s\nIn User PATH:     %s\nActive Go:        %s\n\n", snap.GoBinDir, inPath, activeStr)
	if len(snap.Tools) == 0 {
		fmt.Fprintf(r.Stdout, "No global Go binaries found in %s.\n\n", snap.GoBinDir)
		return
	}
	for _, t := range snap.Tools {
		ver := t.Version
		if ver == "" {
			ver = "-"
		}
		goVer := t.GoVersion
		if goVer == "" {
			goVer = "-"
		}
		pkg := t.PackagePath
		if pkg == "" {
			pkg = "-"
		}
		tags := formatGoToolTags(t, includeCheckState)
		if tags != "" {
			fmt.Fprintf(r.Stdout, "  %-20s %-18s %-10s %-38s %s\n", t.BinaryName, ver, goVer, pkg, tags)
		} else {
			fmt.Fprintf(r.Stdout, "  %-20s %-18s %-10s %s\n", t.BinaryName, ver, goVer, pkg)
		}
	}
	fmt.Fprintf(r.Stdout, "\nTotal: %d | Stale: %d", snap.ToolsCount, snap.StaleCount)
	if includeCheckState || snap.OutdatedCount > 0 {
		fmt.Fprintf(r.Stdout, " | Outdated: %d", snap.OutdatedCount)
	}
	fmt.Fprint(r.Stdout, "\n\n")
}

func (r *Runner) printGoToolsBatchResult(res *golang.GoToolsOperationResult) {
	if res == nil {
		return
	}
	fmt.Fprintf(r.Stdout, "\nSummary (%s): Succeeded: %d | Failed: %d | Skipped: %d\n",
		res.Action, len(res.Succeeded), len(res.Failed), len(res.Skipped))
	if len(res.Succeeded) > 0 {
		fmt.Fprintf(r.Stdout, "  Succeeded: %s\n", strings.Join(res.Succeeded, ", "))
	}
	if len(res.Skipped) > 0 {
		fmt.Fprintf(r.Stdout, "  Skipped:   %s\n", strings.Join(res.Skipped, ", "))
	}
	for _, f := range res.Failed {
		fmt.Fprintf(r.Stderr, "  [FAILED] %s: %s\n", f.Name, f.Error)
	}
	fmt.Fprintln(r.Stdout, "")
}

func (r *Runner) handleGoTools(args []string) int {
	goEng := r.resolveGoEngine()
	if goEng == nil {
		fmt.Fprintln(r.Stderr, "Error: Go engine is not available.")
		return 1
	}

	sub := "list"
	rest := args
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		sub = strings.ToLower(strings.TrimSpace(args[0]))
		rest = args[1:]
	}

	switch sub {
	case "list", "ls":
		if len(rest) > 0 {
			fmt.Fprintf(r.Stderr, "Error: unknown argument '%s' for 'yawps go tools list'.\n", rest[0])
			return 1
		}
		snap, err := goEng.GetTools()
		if err != nil {
			fmt.Fprintf(r.Stderr, "Error inspecting Go tools: %v\n", err)
			return 1
		}
		r.printGoToolsSnapshot(snap, false)
		return 0

	case "check":
		if len(rest) > 0 {
			fmt.Fprintf(r.Stderr, "Error: unknown argument '%s' for 'yawps go tools check'.\n", rest[0])
			return 1
		}
		snap, err := goEng.CheckToolUpdates()
		if err != nil {
			fmt.Fprintf(r.Stderr, "Error checking Go tool updates: %v\n", err)
			return 1
		}
		r.printGoToolsSnapshot(snap, true)
		return 0

	case "install", "add":
		if len(rest) != 1 || strings.TrimSpace(rest[0]) == "" {
			fmt.Fprintln(r.Stderr, "Usage: yawps go tools install <pkg[@ver]>")
			return 1
		}
		res, err := goEng.InstallTool(rest[0], func(line string) {
			fmt.Fprintln(r.Stdout, "  "+line)
		})
		if err != nil {
			fmt.Fprintf(r.Stderr, "Error installing Go tool: %v\n", err)
			return 1
		}
		if !res.Success {
			fmt.Fprintf(r.Stderr, "[ERROR] Failed installing Go tool: %s\n", res.Error)
			return 1
		}
		fmt.Fprintf(r.Stdout, "\n[OK] Installed %s.\n\n", strings.Join(res.Succeeded, ", "))
		return 0

	case "update", "upgrade":
		allFlag := false
		var names []string
		for _, a := range rest {
			if a == "--all" || a == "-a" {
				allFlag = true
			} else if strings.HasPrefix(a, "-") {
				fmt.Fprintf(r.Stderr, "Error: unknown flag '%s' for 'yawps go tools update'.\n", a)
				return 1
			} else {
				names = append(names, a)
			}
		}
		if (allFlag && len(names) > 0) || (!allFlag && len(names) == 0) {
			fmt.Fprintln(r.Stderr, "Usage: yawps go tools update <name...> | --all")
			return 1
		}
		if allFlag {
			names = nil
		}
		res, err := goEng.UpdateTools(names, func(line string) {
			fmt.Fprintln(r.Stdout, "  "+line)
		})
		if err != nil {
			fmt.Fprintf(r.Stderr, "Error updating Go tool(s): %v\n", err)
			return 1
		}
		r.printGoToolsBatchResult(res)
		if !res.Success {
			return 1
		}
		return 0

	case "rebuild":
		staleFlag := false
		allFlag := false
		var names []string
		for _, a := range rest {
			switch a {
			case "--stale":
				staleFlag = true
			case "--all", "-a":
				allFlag = true
			default:
				if strings.HasPrefix(a, "-") {
					fmt.Fprintf(r.Stderr, "Error: unknown flag '%s' for 'yawps go tools rebuild'.\n", a)
					return 1
				}
				names = append(names, a)
			}
		}
		if (staleFlag && (allFlag || len(names) > 0)) || (allFlag && len(names) > 0) || (!staleFlag && !allFlag && len(names) == 0) {
			fmt.Fprintln(r.Stderr, "Usage: yawps go tools rebuild <name...> | --stale | --all")
			return 1
		}
		staleOnly := staleFlag
		if staleFlag || allFlag {
			names = nil
		}
		res, err := goEng.RebuildTools(names, staleOnly, func(line string) {
			fmt.Fprintln(r.Stdout, "  "+line)
		})
		if err != nil {
			fmt.Fprintf(r.Stderr, "Error rebuilding Go tool(s): %v\n", err)
			return 1
		}
		r.printGoToolsBatchResult(res)
		if !res.Success {
			return 1
		}
		return 0

	case "remove", "rm", "uninstall":
		skipConfirm := false
		var targets []string
		for _, a := range rest {
			switch a {
			case "-y", "--yes", "--force":
				skipConfirm = true
			default:
				if strings.HasPrefix(a, "-") {
					fmt.Fprintf(r.Stderr, "Error: unknown flag '%s' for 'yawps go tools remove'.\n", a)
					return 1
				}
				targets = append(targets, a)
			}
		}
		if len(targets) == 0 {
			fmt.Fprintln(r.Stderr, "Usage: yawps go tools remove <name...> [-y|--yes]")
			return 1
		}
		if !skipConfirm {
			if !r.confirmPrompt(fmt.Sprintf("Delete %d global Go binary(s) (%s)?", len(targets), strings.Join(targets, ", "))) {
				fmt.Fprintln(r.Stdout, "Cancelled.")
				return 0
			}
		}
		var removed []string
		hadErr := false
		for _, target := range targets {
			res, err := goEng.RemoveTool(target)
			if err != nil {
				fmt.Fprintf(r.Stderr, "Error: %v\n", err)
				hadErr = true
				continue
			}
			if res != nil {
				removed = append(removed, res.Succeeded...)
			}
		}
		if len(removed) > 0 {
			fmt.Fprintf(r.Stdout, "\n[OK] Removed: %s\n\n", strings.Join(removed, ", "))
		}
		if hadErr {
			return 1
		}
		return 0

	case "path":
		if len(rest) > 1 {
			fmt.Fprintln(r.Stderr, "Usage: yawps go tools path [status|add|remove]")
			return 1
		}
		action := "status"
		if len(rest) == 1 {
			action = strings.ToLower(strings.TrimSpace(rest[0]))
		}
		switch action {
		case "status", "check":
			snap, err := goEng.GetTools()
			if err != nil {
				fmt.Fprintf(r.Stderr, "Error inspecting Go bin PATH status: %v\n", err)
				return 1
			}
			inPath := "No"
			if snap.IsBinInPath {
				inPath = "Yes"
			}
			fmt.Fprintf(r.Stdout, "\nGo Bin Directory: %s\nIn User PATH:     %s\n\n", snap.GoBinDir, inPath)
			return 0
		case "add", "fix", "enable":
			inPath, err := goEng.ToggleBinPath(true)
			if err != nil {
				fmt.Fprintf(r.Stderr, "Error adding Go bin directory to User PATH: %v\n", err)
				return 1
			}
			if inPath {
				fmt.Fprint(r.Stdout, "\n[OK] Added Go bin directory to Windows User PATH.\n\n")
			}
			return 0
		case "remove", "rm", "disable":
			inPath, err := goEng.ToggleBinPath(false)
			if err != nil {
				fmt.Fprintf(r.Stderr, "Error removing Go bin directory from User PATH: %v\n", err)
				return 1
			}
			if !inPath {
				fmt.Fprint(r.Stdout, "\n[OK] Removed Go bin directory from Windows User PATH.\n\n")
			}
			return 0
		default:
			fmt.Fprintln(r.Stderr, "Usage: yawps go tools path [status|add|remove]")
			return 1
		}

	default:
		fmt.Fprintln(r.Stderr, "Usage: yawps go tools [list|check|install <pkg[@ver]>|update <name|--all>|rebuild <name|--stale>|remove <name...> [-y]|path [status|add|remove]]")
		return 1
	}
}

func (r *Runner) handleEngineEnv(cfg engineCLIConfig, eng rt.Engine, args []string) int {
	sub := "check"
	if len(args) > 0 {
		sub = strings.ToLower(args[0])
	}

	switch sub {
	case "check", "status":
		status := eng.GetPathStatus()
		osInfo := platform.GetWindowsVersionInfo()
		fmt.Fprintf(r.Stdout, "\n%s Environment & PATH Status:\n", cfg.displayName)
		if osInfo.IsWindows {
			fmt.Fprintf(r.Stdout, "Operating System: %s (%s)\n", osInfo.OSName, osInfo.Kernel)
		}
		fmt.Fprintf(r.Stdout, "Current Junction: %s\n", status.CurrentLink)
		if status.PathEntry != "" && !strings.EqualFold(status.PathEntry, status.CurrentLink) {
			fmt.Fprintf(r.Stdout, "PATH Entry:       %s\n", status.PathEntry)
		}
		inPathStr := "No"
		if status.IsInUserPath {
			inPathStr = "Yes"
		}
		fmt.Fprintf(r.Stdout, "In User PATH:     %s\n", inPathStr)
		if len(status.EnvVars) > 0 {
			fmt.Fprintln(r.Stdout, "Environment Variables:")
			for _, ev := range status.EnvVars {
				state := "not configured"
				if ev.IsConfigured {
					state = "configured"
				}
				if cfg.engineID == "dart" || cfg.engineID == "flutter" {
					switch ev.Name {
					case "FLUTTER_ROOT":
						state = "external override, read-only"
					case "PUB_CACHE":
						if ev.IsConfigured {
							state = "configured, read-only"
						} else {
							state = "default, read-only"
						}
					case "GIT_PATH":
						if ev.IsConfigured {
							state = "detected"
						} else {
							state = "missing - non-blocking"
						}
					}
				}
				fmt.Fprintf(r.Stdout, "  - %-12s = %s [%s]\n", ev.Name, ev.Value, state)
			}
		}
		managedDir := status.PathEntry
		if managedDir == "" {
			managedDir = status.CurrentLink
		}
		fmt.Fprintf(r.Stdout, "Active '%s' precedence:\n", cfg.exeName)
		if len(status.ActiveLocations) > 0 {
			for _, loc := range status.ActiveLocations {
				note := "(external)"
				if platform.IsPathManagedByDir(loc, managedDir) {
					note = "(managed by YAWPS)"
				} else if cfg.engineID == "dart" && strings.Contains(strings.ToLower(loc), "flutter") {
					note = "(external - Flutter bundled dart.bat shadowing)"
				}
				fmt.Fprintf(r.Stdout, "  - %s %s\n", loc, note)
			}
		} else {
			fmt.Fprintf(r.Stdout, "  No %s detected in PATH.\n", cfg.exeName)
		}
		fmt.Fprintln(r.Stdout, "")
		return 0

	case "fix":
		if err := eng.FixPath(); err != nil {
			fmt.Fprintf(r.Stderr, "Error: %v\n", err)
			return 1
		}
		fmt.Fprintln(r.Stdout, cfg.envFixMsg)
		return 0

	case "remove", "unlink":
		if err := eng.RemovePath(); err != nil {
			fmt.Fprintf(r.Stderr, "Error: %v\n", err)
			return 1
		}
		fmt.Fprintln(r.Stdout, cfg.envRemoveMsg)
		return 0

	default:
		fmt.Fprintf(r.Stderr, "Usage: yawps %s env [check|fix|remove]\n", cfg.engineID)
		return 1
	}
}

func (r *Runner) handleEngineCache(cfg engineCLIConfig, eng rt.Engine, args []string) int {
	if len(args) == 0 || strings.ToLower(args[0]) != "clean" {
		fmt.Fprintf(r.Stderr, "Usage: yawps %s cache clean [version]\n", cfg.engineID)
		return 1
	}
	filter := ""
	if len(args) > 1 {
		filter = args[1]
	}
	deleted, err := eng.CleanCache(filter)
	if err != nil {
		fmt.Fprintf(r.Stderr, "Error: %v\n", err)
		return 1
	}
	fmt.Fprintf(r.Stdout, "\n[OK] Deleted %d cached zip archive(s).\n\n", len(deleted))
	return 0
}

func (r *Runner) handleEngineUninstall(cfg engineCLIConfig, eng rt.Engine, args []string) int {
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
				fmt.Fprintf(r.Stderr, "Unknown flag for uninstall: %s\nUsage: yawps %s uninstall <version> [--clean-cache] [--no-switch] [-y]\n", a, cfg.engineID)
				return 1
			}
			if versionID == "" {
				versionID = a
			}
		}
	}

	if versionID == "" {
		fmt.Fprintf(r.Stderr, "Usage: yawps %s uninstall <version> [--clean-cache] [--no-switch] [-y]\n", cfg.engineID)
		return 1
	}

	if !yes {
		if !r.confirmPrompt(fmt.Sprintf("Uninstall %s '%s'?", cfg.displayName, versionID)) {
			fmt.Fprintln(r.Stdout, "Cancelled.")
			return 0
		}
	}

	res, err := eng.Uninstall(rt.UninstallOptions{
		VersionID:  versionID,
		CleanCache: cleanCache,
		AutoSwitch: autoSwitch,
	})
	if err != nil {
		fmt.Fprintf(r.Stderr, "Error: %v\n", err)
		return 1
	}

	msg := fmt.Sprintf("\n[OK] Successfully uninstalled %s %s.", cfg.displayName, res.Target.Version)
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
	for _, warning := range res.Warnings {
		fmt.Fprintf(r.Stdout, "  - Warning: %s\n", warning)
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

Go Engine Commands:
  go list, ls                               List installed Go versions
  go list-remote [--arch amd64|386|arm64] [--unstable|--all] [--limit N]  List official releases from go.dev
  go install <version> [--arch amd64|386|arm64] [--unstable|--all] [--no-use]  Install and configure a Go version
  go use <version>                          Switch active Go version
  go current                                Show active Go version and run go version
  go update [version]                       Check or install branch patch updates
  go enable | disable                       Enable or disable Go on workstation PATH, junction & GOROOT
  go env [check|fix|remove]                 Inspect or mutate Go User PATH, junction & GOROOT
  go config [list|get|set|unset|migrate-override]  Manage go env settings and HKCU overrides
  go tools [list|check|install|update|rebuild|remove|path]  Manage global Go CLI tools
  go cache clean [version]                  Clean cached Go zip archives
  go uninstall <version> [--clean-cache] [--no-switch] [-y]  Uninstall a Go version

Node.js Engine Commands:
  node list, ls                             List installed Node.js versions
  node list-remote [--channel lts|current|all] [--prerelease] [--arch x64|arm64|x86] [--limit N]  List official Node.js releases
  node install <version> [--channel lts|current|all] [--prerelease] [--arch x64|arm64|x86] [--no-use]  Install Node.js
  node use <version>                        Switch active Node.js version
  node current                              Show active Node.js version and run node --version
  node update [version]                     Check or install same-major Node.js updates
  node enable | disable                     Enable or disable Node.js PATH/junction
  node env [check|fix|remove]               Inspect or mutate Node.js User PATH & junction
  node cache clean [version]                Clean cached Node.js zip archives
  node uninstall <version> [--clean-cache] [--no-switch] [-y]  Uninstall a Node.js version

Dart Engine Commands:
  dart list, ls                             List installed Dart versions
  dart list-remote [--channel stable|beta|all] [--arch x64|arm64|ia32|x86] [--limit N]  List official Dart releases
  dart install <version|latest|dev> [--channel stable|beta|dev|all] [--arch x64|arm64|ia32|x86] [--no-use]  Install Dart SDK
  dart use <version>                        Switch active Dart version
  dart current                              Show active Dart version and run dart --version
  dart update [version]                     Check or install same-branch Dart updates
  dart enable | disable                     Enable or disable Dart PATH/junction
  dart env [check|fix|remove]               Inspect or mutate Dart User PATH & junction
  dart cache clean [version]                Clean cached Dart zip archives
  dart uninstall <version> [--clean-cache] [--no-switch] [-y]  Uninstall a Dart version

Flutter Engine Commands:
  flutter list, ls                          List installed Flutter versions
  flutter list-remote [--channel stable|beta|all] [--limit N]  List official Flutter releases (x64)
  flutter install <version|latest|beta> [--channel stable|beta|all] [--no-use]  Install Flutter SDK
  flutter use <version>                     Switch active Flutter version
  flutter current                           Show active Flutter version and run flutter --version
  flutter update [version]                  Check or install same-branch Flutter hotfix updates
  flutter enable | disable                  Enable or disable Flutter PATH/junction
  flutter env [check|fix|remove]            Inspect or mutate Flutter User PATH & junction
  flutter cache clean [version]             Clean cached Flutter zip archives
  flutter uninstall <version> [--clean-cache] [--no-switch] [-y]  Uninstall a Flutter version

Package Manager Commands:
  npm|pnpm|yarn status                     Show manager status and capability summary
  npm|pnpm|yarn packages [--outdated]      List global packages (outdated where supported)
  npm|pnpm|yarn install <pkg>[@version]    Install a global package
  npm|pnpm|yarn update [pkg...|--all]      Update global packages
  npm rebuild [pkg...] | pnpm|yarn reinstall [pkg...]  Repair global packages
  npm|pnpm|yarn remove <pkg...>            Remove global packages
  npm|pnpm|yarn settings [list|get|set|unset]  Inspect or edit manager settings
  npm|pnpm|yarn path [status|enable|disable] [--force]  Manage manager global-bin PATH
  npm|pnpm|yarn cache [clean|verify|prune|status|dir]  Manager cache/store maintenance
  npm|pnpm|yarn cleanup [--keep-path] [--keep-corepack-shims] [--clean-cache] [--purge-packages] [-y]  Safe cleanup
  corepack [status|install|enable|disable|set-version <manager>@<version>|cache clean]  Manage Corepack and shims
  pkgman status                            Show the unified Node Package Managers matrix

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
