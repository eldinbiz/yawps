package cli

import (
	"fmt"
	"strconv"
	"strings"

	"yawps/pkg/engines/nodejs"
	"yawps/pkg/platform"
	rt "yawps/pkg/runtime"
)

var nodeCLIConfig = engineCLIConfig{
	engineID:         "node",
	displayName:      "Node.js",
	exeName:          "node.exe",
	versionArgs:      []string{"--version"},
	exampleVersion:   "24",
	defaultType:      "lts",
	defaultArch:      "x64",
	usageSubcommands: "<list|list-remote|install|use|current|update|uninstall|enable|disable|env|cache>",
	remoteUsage:      "Usage: yawps node list-remote [--channel lts|current|all] [--prerelease] [--arch x64|arm64|x86] [--limit N]",
	installUsage:     "Usage: yawps node install <version> [--channel lts|current|all] [--prerelease] [--arch x64|arm64|x86] [--no-use]",
	remoteSource:     "nodejs.org/dist",
	remoteHint:       "Default channel is LTS. Use --prerelease to include pre-release builds.",
	envFixMsg:        "\n[OK] Added Node.js current junction to User PATH.",
	envRemoveMsg:     "\n[OK] Removed Node.js current junction from User PATH and unlinked junction.",
}

func normalizeNodeCLIArch(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "x64", "amd64":
		return "x64", true
	case "arm64", "aarch64":
		return "arm64", true
	case "x86", "386", "ia32":
		return "x86", true
	default:
		return "", false
	}
}

func normalizeNodeCLIChannel(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "lts":
		return "lts", true
	case "current":
		return "current", true
	case "all":
		return "all", true
	default:
		return "", false
	}
}

func releaseIsPrerelease(rel rt.ReleaseInfo) bool {
	return strings.EqualFold(rel.Type, "prerelease") || strings.Contains(strings.ToLower(rel.Version), "-")
}

func nodeReleaseMatchesChannel(rel rt.ReleaseInfo, channel string) bool {
	switch channel {
	case "current":
		return strings.TrimSpace(rel.Meta["lts"]) == ""
	case "all":
		return true
	default:
		return strings.TrimSpace(rel.Meta["lts"]) != ""
	}
}

func (r *Runner) handleNode(args []string) int {
	eng := r.resolveEngine("node")
	if eng == nil {
		fmt.Fprintln(r.Stderr, "Error: Node.js engine is not registered.")
		return 1
	}
	if len(args) > 0 {
		sub := strings.ToLower(strings.TrimSpace(args[0]))
		switch sub {
		case "list-remote", "available":
			return r.handleNodeListRemote(eng, args[1:])
		case "install":
			if nodeEng, ok := eng.(*nodejs.Engine); ok {
				return r.handleNodeInstall(nodeEng, args[1:])
			}
		}
	}
	return r.handleEngine(nodeCLIConfig, eng, args)
}

func (r *Runner) handleNodeListRemote(eng rt.Engine, args []string) int {
	channel := "lts"
	arch := "x64"
	limit := 0
	includePrerelease := false

	fail := func(message string) int {
		fmt.Fprintln(r.Stderr, message)
		fmt.Fprintln(r.Stderr, nodeCLIConfig.remoteUsage)
		return 1
	}

	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--channel":
			if i+1 >= len(args) {
				return fail("Missing value for --channel.")
			}
			norm, ok := normalizeNodeCLIChannel(args[i+1])
			if !ok {
				return fail("Unsupported Node channel: " + args[i+1])
			}
			channel = norm
			i++
		case strings.HasPrefix(a, "--channel="):
			norm, ok := normalizeNodeCLIChannel(strings.TrimPrefix(a, "--channel="))
			if !ok {
				return fail("Unsupported Node channel: " + strings.TrimPrefix(a, "--channel="))
			}
			channel = norm
		case a == "--lts":
			channel = "lts"
		case a == "--current":
			channel = "current"
		case a == "--prerelease":
			includePrerelease = true
		case a == "--arch":
			if i+1 >= len(args) {
				return fail("Missing value for --arch.")
			}
			norm, ok := normalizeNodeCLIArch(args[i+1])
			if !ok {
				return fail("Unsupported Node arch: " + args[i+1])
			}
			arch = norm
			i++
		case strings.HasPrefix(a, "--arch="):
			norm, ok := normalizeNodeCLIArch(strings.TrimPrefix(a, "--arch="))
			if !ok {
				return fail("Unsupported Node arch: " + strings.TrimPrefix(a, "--arch="))
			}
			arch = norm
		case a == "--limit":
			if i+1 >= len(args) {
				return fail("Missing value for --limit.")
			}
			n, err := strconv.Atoi(args[i+1])
			if err != nil || n <= 0 {
				return fail("Invalid --limit value: " + args[i+1])
			}
			limit = n
			i++
		case strings.HasPrefix(a, "--limit="):
			n, err := strconv.Atoi(strings.TrimPrefix(a, "--limit="))
			if err != nil || n <= 0 {
				return fail("Invalid --limit value: " + strings.TrimPrefix(a, "--limit="))
			}
			limit = n
		default:
			if strings.HasPrefix(a, "-") {
				return fail("Unknown flag for list-remote: " + a)
			}
			return fail("Unexpected argument: " + a)
		}
	}

	fmt.Fprintf(r.Stdout, "\nFetching official Node.js releases from %s...\n", nodeCLIConfig.remoteSource)
	releases, err := eng.FetchRemote()
	if err != nil {
		fmt.Fprintf(r.Stderr, "Error fetching Node.js releases: %v\n", err)
		return 1
	}
	installed := map[string]bool{}
	for _, v := range eng.ListInstalled() {
		installed[strings.ToLower(v.ID)] = true
	}

	fmt.Fprintf(r.Stdout, "\nAvailable Node.js Releases (%s %s):\n", strings.ToUpper(channel), arch)
	count := 0
	for _, rel := range releases {
		if !strings.EqualFold(rel.Arch, arch) || !nodeReleaseMatchesChannel(rel, channel) {
			continue
		}
		if releaseIsPrerelease(rel) && !includePrerelease {
			continue
		}
		label := "Current"
		if lts := strings.TrimSpace(rel.Meta["lts"]); lts != "" {
			label = "LTS " + lts
		}
		if releaseIsPrerelease(rel) {
			label = "Prerelease"
		}
		mark := ""
		if installed[strings.ToLower(rel.ID)] {
			mark = " [installed]"
		}
		fmt.Fprintf(r.Stdout, "  - %-24s %-14s npm %-8s ABI %-5s %s security=%s%s\n",
			rel.ID, label, emptyDash(rel.Meta["npm"]), emptyDash(rel.Meta["modules"]), emptyDash(rel.Meta["date"]), emptyDash(rel.Meta["security"]), mark)
		count++
		if limit > 0 && count >= limit {
			break
		}
	}
	fmt.Fprintf(r.Stdout, "\nShowing %d Node.js %s %s release(s). %s\n\n", count, strings.ToUpper(channel), arch, nodeCLIConfig.remoteHint)
	return 0
}

func emptyDash(value string) string {
	if strings.TrimSpace(value) == "" {
		return "-"
	}
	return value
}

func (r *Runner) handleNodeInstall(eng *nodejs.Engine, args []string) int {
	query := ""
	channel := "lts"
	arch := "x64"
	includePrerelease := false
	noUse := false

	fail := func(message string) int {
		fmt.Fprintln(r.Stderr, message)
		fmt.Fprintln(r.Stderr, nodeCLIConfig.installUsage)
		return 1
	}

	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--channel":
			if i+1 >= len(args) {
				return fail("Missing value for --channel.")
			}
			norm, ok := normalizeNodeCLIChannel(args[i+1])
			if !ok {
				return fail("Unsupported Node channel: " + args[i+1])
			}
			channel = norm
			i++
		case strings.HasPrefix(a, "--channel="):
			norm, ok := normalizeNodeCLIChannel(strings.TrimPrefix(a, "--channel="))
			if !ok {
				return fail("Unsupported Node channel: " + strings.TrimPrefix(a, "--channel="))
			}
			channel = norm
		case a == "--lts":
			channel = "lts"
		case a == "--current":
			channel = "current"
		case a == "--prerelease":
			includePrerelease = true
		case a == "--arch":
			if i+1 >= len(args) {
				return fail("Missing value for --arch.")
			}
			norm, ok := normalizeNodeCLIArch(args[i+1])
			if !ok {
				return fail("Unsupported Node arch: " + args[i+1])
			}
			arch = norm
			i++
		case strings.HasPrefix(a, "--arch="):
			norm, ok := normalizeNodeCLIArch(strings.TrimPrefix(a, "--arch="))
			if !ok {
				return fail("Unsupported Node arch: " + strings.TrimPrefix(a, "--arch="))
			}
			arch = norm
		case a == "--no-use":
			noUse = true
		default:
			if strings.HasPrefix(a, "-") {
				return fail("Unknown flag for install: " + a)
			}
			if query == "" {
				query = a
			}
		}
	}
	if query == "" {
		return fail("Missing Node version to install.")
	}

	rel, err := eng.FindRelease(query, channel, arch, includePrerelease)
	if err != nil {
		fmt.Fprintf(r.Stderr, "\n[ERROR] %v\n\n", err)
		return 1
	}
	existing := eng.ListInstalled()
	autoSwitch := !noUse || len(existing) == 0

	fmt.Fprintf(r.Stdout, "\nStarting installation for Node.js '%s' (%s %s)...\n", query, strings.ToUpper(channel), arch)
	res, err := eng.Install(rt.InstallOptions{Release: rel, AutoSwitch: autoSwitch}, func(p platform.ProgressInfo) {
		fmt.Fprintf(r.Stdout, "\r[%3d%%] %-60s", p.Percent, p.Message)
	})
	fmt.Fprintln(r.Stdout, "")
	if err != nil {
		fmt.Fprintf(r.Stderr, "\n[ERROR] Installation failed: %v\n\n", err)
		return 1
	}
	if res.AlreadyInstalled {
		fmt.Fprintf(r.Stdout, "\nNode.js %s is already installed in %s\n", res.Release.Version, res.TargetDir)
	} else {
		fmt.Fprintf(r.Stdout, "\n[OK] Successfully installed Node.js %s in %s\n", res.Release.Version, res.TargetDir)
	}
	if autoSwitch && res.Release != nil {
		fmt.Fprintf(r.Stdout, "* Active Node.js set to: %s\n\n", res.Release.ID)
	}
	return 0
}
