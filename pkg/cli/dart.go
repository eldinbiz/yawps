package cli

import (
	"fmt"
	"strconv"
	"strings"

	"yawps/pkg/engines/dart"
	"yawps/pkg/platform"
	rt "yawps/pkg/runtime"
)

var dartCLIConfig = engineCLIConfig{
	engineID:         "dart",
	displayName:      "Dart",
	exeName:          "dart.exe",
	versionArgs:      []string{"--version"},
	exampleVersion:   "3.11",
	defaultType:      "stable",
	defaultArch:      "x64",
	usageSubcommands: "<list|list-remote|install|use|current|update|uninstall|enable|disable|env|cache>",
	remoteUsage:      "Usage: yawps dart list-remote [--channel stable|beta|all] [--arch x64|arm64|ia32|x86] [--limit N]",
	installUsage:     "Usage: yawps dart install <version|latest|dev> [--channel stable|beta|dev|all] [--arch x64|arm64|ia32|x86] [--no-use]",
	remoteSource:     "storage.googleapis.com/dart-archive",
	remoteHint:       "Default channel is stable. Use 'yawps dart install dev' or an exact dev build for dev snapshots.",
	envFixMsg:        "\n[OK] Added Dart bin directory to User PATH.",
	envRemoveMsg:     "\n[OK] Removed Dart bin directory from User PATH and unlinked junction.",
}

func normalizeDartCLIArch(raw string) (string, bool) {
	return dart.NormalizeDartArch(raw)
}

func normalizeDartCLIChannel(raw string, allowDev bool) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "stable":
		return "stable", true
	case "beta":
		return "beta", true
	case "all":
		return "all", true
	case "dev":
		if allowDev {
			return "dev", true
		}
		return "", false
	default:
		return "", false
	}
}

func (r *Runner) handleDart(args []string) int {
	eng := r.resolveEngine("dart")
	if eng == nil {
		fmt.Fprintln(r.Stderr, "Error: Dart engine is not registered.")
		return 1
	}
	if len(args) > 0 {
		sub := strings.ToLower(strings.TrimSpace(args[0]))
		switch sub {
		case "list-remote", "available":
			return r.handleDartListRemote(eng, args[1:])
		case "install":
			if dartEng, ok := eng.(*dart.Engine); ok {
				return r.handleDartInstall(dartEng, args[1:])
			}
		}
	}
	return r.handleEngine(dartCLIConfig, eng, args)
}

func (r *Runner) handleDartListRemote(eng rt.Engine, args []string) int {
	channel := "stable"
	arch := "x64"
	limit := 0

	fail := func(message string) int {
		fmt.Fprintln(r.Stderr, message)
		fmt.Fprintln(r.Stderr, dartCLIConfig.remoteUsage)
		return 1
	}

	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--channel":
			if i+1 >= len(args) {
				return fail("Missing value for --channel.")
			}
			norm, ok := normalizeDartCLIChannel(args[i+1], false)
			if !ok {
				return fail("Unsupported Dart list-remote channel: " + args[i+1] + " (expected stable, beta, or all)")
			}
			channel = norm
			i++
		case strings.HasPrefix(a, "--channel="):
			val := strings.TrimPrefix(a, "--channel=")
			norm, ok := normalizeDartCLIChannel(val, false)
			if !ok {
				return fail("Unsupported Dart list-remote channel: " + val + " (expected stable, beta, or all)")
			}
			channel = norm
		case a == "--stable":
			channel = "stable"
		case a == "--beta":
			channel = "beta"
		case a == "--all":
			channel = "all"
		case a == "--x64" || a == "--amd64":
			arch = "x64"
		case a == "--arm64":
			arch = "arm64"
		case a == "--ia32" || a == "--x86" || a == "--386":
			arch = "ia32"
		case a == "--arch":
			if i+1 >= len(args) {
				return fail("Missing value for --arch.")
			}
			norm, ok := normalizeDartCLIArch(args[i+1])
			if !ok {
				return fail("Unsupported Dart arch: " + args[i+1] + " (expected x64, arm64, or ia32)")
			}
			arch = norm
			i++
		case strings.HasPrefix(a, "--arch="):
			val := strings.TrimPrefix(a, "--arch=")
			norm, ok := normalizeDartCLIArch(val)
			if !ok {
				return fail("Unsupported Dart arch: " + val + " (expected x64, arm64, or ia32)")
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
			val := strings.TrimPrefix(a, "--limit=")
			n, err := strconv.Atoi(val)
			if err != nil || n <= 0 {
				return fail("Invalid --limit value: " + val)
			}
			limit = n
		default:
			if strings.HasPrefix(a, "-") {
				return fail("Unknown flag for list-remote: " + a)
			}
			return fail("Unexpected argument: " + a)
		}
	}

	fmt.Fprintf(r.Stdout, "\nFetching official Dart releases from %s...\n", dartCLIConfig.remoteSource)
	releases, err := eng.FetchRemote()
	if err != nil {
		fmt.Fprintf(r.Stderr, "Error fetching Dart releases: %v\n", err)
		return 1
	}
	installed := map[string]bool{}
	for _, v := range eng.ListInstalled() {
		installed[strings.ToLower(v.ID)] = true
	}

	fmt.Fprintf(r.Stdout, "\nAvailable Dart Releases (%s %s):\n", strings.ToUpper(channel), arch)
	count := 0
	for _, rel := range releases {
		if !strings.EqualFold(rel.Arch, arch) {
			continue
		}
		if channel != "all" && !strings.EqualFold(rel.Type, channel) {
			continue
		}
		mark := ""
		if installed[strings.ToLower(rel.ID)] {
			mark = " [installed]"
		}
		fmt.Fprintf(r.Stdout, "  - %-28s (Dart %s, %s, %s)%s\n", rel.ID, rel.Version, rel.Type, rel.Arch, mark)
		count++
		if limit > 0 && count >= limit {
			break
		}
	}
	fmt.Fprintf(r.Stdout, "\nShowing %d Dart %s %s release(s). %s\n\n", count, strings.ToUpper(channel), arch, dartCLIConfig.remoteHint)
	return 0
}

func (r *Runner) handleDartInstall(eng *dart.Engine, args []string) int {
	query := ""
	channel := "stable"
	arch := "x64"
	noUse := false

	fail := func(message string) int {
		fmt.Fprintln(r.Stderr, message)
		fmt.Fprintln(r.Stderr, dartCLIConfig.installUsage)
		return 1
	}

	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--channel":
			if i+1 >= len(args) {
				return fail("Missing value for --channel.")
			}
			norm, ok := normalizeDartCLIChannel(args[i+1], true)
			if !ok {
				return fail("Unsupported Dart channel: " + args[i+1])
			}
			channel = norm
			i++
		case strings.HasPrefix(a, "--channel="):
			val := strings.TrimPrefix(a, "--channel=")
			norm, ok := normalizeDartCLIChannel(val, true)
			if !ok {
				return fail("Unsupported Dart channel: " + val)
			}
			channel = norm
		case a == "--stable":
			channel = "stable"
		case a == "--beta":
			channel = "beta"
		case a == "--dev":
			channel = "dev"
		case a == "--all":
			channel = "all"
		case a == "--x64" || a == "--amd64":
			arch = "x64"
		case a == "--arm64":
			arch = "arm64"
		case a == "--ia32" || a == "--x86" || a == "--386":
			arch = "ia32"
		case a == "--arch":
			if i+1 >= len(args) {
				return fail("Missing value for --arch.")
			}
			norm, ok := normalizeDartCLIArch(args[i+1])
			if !ok {
				return fail("Unsupported Dart arch: " + args[i+1] + " (expected x64, arm64, or ia32)")
			}
			arch = norm
			i++
		case strings.HasPrefix(a, "--arch="):
			val := strings.TrimPrefix(a, "--arch=")
			norm, ok := normalizeDartCLIArch(val)
			if !ok {
				return fail("Unsupported Dart arch: " + val + " (expected x64, arm64, or ia32)")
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
		return fail("Missing Dart version to install.")
	}

	rel, err := eng.FindRelease(query, channel, arch)
	if err != nil {
		fmt.Fprintf(r.Stderr, "\n[ERROR] %v\n\n", err)
		return 1
	}
	existing := eng.ListInstalled()
	autoSwitch := !noUse || len(existing) == 0

	fmt.Fprintf(r.Stdout, "\nStarting installation for Dart '%s' (%s %s)...\n", query, strings.ToUpper(rel.Type), rel.Arch)
	res, err := eng.Install(rt.InstallOptions{Release: rel, AutoSwitch: autoSwitch}, func(p platform.ProgressInfo) {
		fmt.Fprintf(r.Stdout, "\r[%3d%%] %-60s", p.Percent, p.Message)
	})
	fmt.Fprintln(r.Stdout, "")
	if err != nil {
		fmt.Fprintf(r.Stderr, "\n[ERROR] Installation failed: %v\n\n", err)
		return 1
	}
	if res.AlreadyInstalled {
		fmt.Fprintf(r.Stdout, "\nDart %s is already installed in %s\n", res.Release.Version, res.TargetDir)
	} else {
		fmt.Fprintf(r.Stdout, "\n[OK] Successfully installed Dart %s in %s\n", res.Release.Version, res.TargetDir)
	}
	if autoSwitch && res.Release != nil {
		fmt.Fprintf(r.Stdout, "* Active Dart set to: %s\n\n", res.Release.ID)
	}
	return 0
}
