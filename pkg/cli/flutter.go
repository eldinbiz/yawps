package cli

import (
	"fmt"
	"strconv"
	"strings"

	"yawps/pkg/engines/flutter"
	"yawps/pkg/platform"
	rt "yawps/pkg/runtime"
)

var flutterCLIConfig = engineCLIConfig{
	engineID:         "flutter",
	displayName:      "Flutter",
	exeName:          "flutter.bat",
	versionArgs:      []string{"--version"},
	exampleVersion:   "3.50",
	defaultType:      "stable",
	defaultArch:      "x64",
	usageSubcommands: "<list|list-remote|install|use|current|update|uninstall|enable|disable|env|cache>",
	remoteUsage:      "Usage: yawps flutter list-remote [--channel stable|beta|all] [--limit N]",
	installUsage:     "Usage: yawps flutter install <version|latest|beta> [--channel stable|beta|all] [--no-use]",
	remoteSource:     "storage.googleapis.com/flutter_infra_release",
	remoteHint:       "Official Windows Flutter SDK bundles are x64 only. Manage updates with 'yawps flutter update' instead of in-place 'flutter upgrade'.",
	envFixMsg:        "\n[OK] Added Flutter bin directory to User PATH (without setting FLUTTER_ROOT).",
	envRemoveMsg:     "\n[OK] Removed Flutter bin directory from User PATH and unlinked junction.",
}

func normalizeFlutterCLIChannel(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "stable":
		return "stable", true
	case "beta":
		return "beta", true
	case "all":
		return "all", true
	default:
		return "", false
	}
}

func (r *Runner) handleFlutter(args []string) int {
	eng := r.resolveEngine("flutter")
	if eng == nil {
		fmt.Fprintln(r.Stderr, "Error: Flutter engine is not registered.")
		return 1
	}
	if len(args) > 0 {
		sub := strings.ToLower(strings.TrimSpace(args[0]))
		switch sub {
		case "list-remote", "available":
			return r.handleFlutterListRemote(eng, args[1:])
		case "install":
			if flEng, ok := eng.(*flutter.Engine); ok {
				return r.handleFlutterInstall(flEng, args[1:])
			}
		}
	}
	return r.handleEngine(flutterCLIConfig, eng, args)
}

func (r *Runner) handleFlutterListRemote(eng rt.Engine, args []string) int {
	channel := "stable"
	limit := 0

	fail := func(message string) int {
		fmt.Fprintln(r.Stderr, message)
		fmt.Fprintln(r.Stderr, flutterCLIConfig.remoteUsage)
		return 1
	}

	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--channel":
			if i+1 >= len(args) {
				return fail("Missing value for --channel.")
			}
			norm, ok := normalizeFlutterCLIChannel(args[i+1])
			if !ok {
				return fail("Unsupported Flutter channel: " + args[i+1] + " (expected stable, beta, or all)")
			}
			channel = norm
			i++
		case strings.HasPrefix(a, "--channel="):
			val := strings.TrimPrefix(a, "--channel=")
			norm, ok := normalizeFlutterCLIChannel(val)
			if !ok {
				return fail("Unsupported Flutter channel: " + val + " (expected stable, beta, or all)")
			}
			channel = norm
		case a == "--stable":
			channel = "stable"
		case a == "--beta":
			channel = "beta"
		case a == "--all":
			channel = "all"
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

	fmt.Fprintf(r.Stdout, "\nFetching official Flutter releases from %s...\n", flutterCLIConfig.remoteSource)
	releases, err := eng.FetchRemote()
	if err != nil {
		fmt.Fprintf(r.Stderr, "Error fetching Flutter releases: %v\n", err)
		return 1
	}
	installed := map[string]bool{}
	for _, v := range eng.ListInstalled() {
		installed[strings.ToLower(v.ID)] = true
	}

	fmt.Fprintf(r.Stdout, "\nAvailable Flutter Releases (%s x64):\n", strings.ToUpper(channel))
	count := 0
	for _, rel := range releases {
		if channel != "all" && !strings.EqualFold(rel.Type, channel) {
			continue
		}
		mark := ""
		if installed[strings.ToLower(rel.ID)] {
			mark = " [installed]"
		}
		dartMeta := "-"
		if dv := strings.TrimSpace(rel.Meta["dart_sdk_version"]); dv != "" {
			dartMeta = "Dart " + dv
		}
		dateMeta := "-"
		if rd := strings.TrimSpace(rel.Meta["release_date"]); rd != "" {
			if len(rd) >= 10 {
				dateMeta = rd[:10]
			} else {
				dateMeta = rd
			}
		}
		fmt.Fprintf(r.Stdout, "  - %-28s %-8s %-16s %s%s\n", rel.ID, rel.Type, dartMeta, dateMeta, mark)
		count++
		if limit > 0 && count >= limit {
			break
		}
	}
	fmt.Fprintf(r.Stdout, "\nShowing %d Flutter %s x64 release(s). %s\n\n", count, strings.ToUpper(channel), flutterCLIConfig.remoteHint)
	return 0
}

func (r *Runner) handleFlutterInstall(eng *flutter.Engine, args []string) int {
	query := ""
	channel := "stable"
	arch := "x64"
	noUse := false

	fail := func(message string) int {
		fmt.Fprintln(r.Stderr, message)
		fmt.Fprintln(r.Stderr, flutterCLIConfig.installUsage)
		return 1
	}

	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--channel":
			if i+1 >= len(args) {
				return fail("Missing value for --channel.")
			}
			norm, ok := normalizeFlutterCLIChannel(args[i+1])
			if !ok {
				return fail("Unsupported Flutter channel: " + args[i+1] + " (expected stable, beta, or all)")
			}
			channel = norm
			i++
		case strings.HasPrefix(a, "--channel="):
			val := strings.TrimPrefix(a, "--channel=")
			norm, ok := normalizeFlutterCLIChannel(val)
			if !ok {
				return fail("Unsupported Flutter channel: " + val + " (expected stable, beta, or all)")
			}
			channel = norm
		case a == "--stable":
			channel = "stable"
		case a == "--beta":
			channel = "beta"
		case a == "--all":
			channel = "all"
		case a == "--arch":
			if i+1 >= len(args) {
				return fail("Missing value for --arch.")
			}
			norm, ok := flutter.NormalizeFlutterArch(args[i+1])
			if !ok {
				return fail("Unsupported Flutter architecture: " + args[i+1] + " (official Windows Flutter bundles are x64 only)")
			}
			arch = norm
			i++
		case strings.HasPrefix(a, "--arch="):
			val := strings.TrimPrefix(a, "--arch=")
			norm, ok := flutter.NormalizeFlutterArch(val)
			if !ok {
				return fail("Unsupported Flutter architecture: " + val + " (official Windows Flutter bundles are x64 only)")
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
		return fail("Missing Flutter version to install.")
	}

	rel, err := eng.FindRelease(query, channel, arch)
	if err != nil {
		fmt.Fprintf(r.Stderr, "\n[ERROR] %v\n\n", err)
		return 1
	}
	existing := eng.ListInstalled()
	autoSwitch := !noUse || len(existing) == 0

	fmt.Fprintf(r.Stdout, "\nStarting installation for Flutter '%s' (%s %s)...\n", query, strings.ToUpper(rel.Type), rel.Arch)
	res, err := eng.Install(rt.InstallOptions{Release: rel, AutoSwitch: autoSwitch}, func(p platform.ProgressInfo) {
		fmt.Fprintf(r.Stdout, "\r[%3d%%] %-60s", p.Percent, p.Message)
	})
	fmt.Fprintln(r.Stdout, "")
	if err != nil {
		fmt.Fprintf(r.Stderr, "\n[ERROR] Installation failed: %v\n\n", err)
		return 1
	}
	if res.AlreadyInstalled {
		fmt.Fprintf(r.Stdout, "\nFlutter %s is already installed in %s\n", res.Release.Version, res.TargetDir)
	} else {
		fmt.Fprintf(r.Stdout, "\n[OK] Successfully installed Flutter %s in %s\n", res.Release.Version, res.TargetDir)
	}
	if autoSwitch && res.Release != nil {
		fmt.Fprintf(r.Stdout, "* Active Flutter set to: %s\n", res.Release.ID)
	}

	// Non-blocking prerequisite check for Git on PATH.
	ps := eng.GetPathStatus()
	for _, ev := range ps.EnvVars {
		if ev.Name == "GIT_PATH" && !ev.IsConfigured {
			fmt.Fprintln(r.Stdout, "[!] Note: git was not detected on PATH. flutter.bat requires Git for Windows.")
			break
		}
	}
	fmt.Fprintln(r.Stdout, "")
	return 0
}
