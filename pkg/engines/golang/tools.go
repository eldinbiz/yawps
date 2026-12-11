package golang

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"yawps/pkg/runtime"
)

type GoToolInfo struct {
	Name             string `json:"name"`
	BinaryName       string `json:"binaryName"`
	Path             string `json:"path"`
	PackagePath      string `json:"packagePath"`
	ModulePath       string `json:"modulePath"`
	Version          string `json:"version"`
	GoVersion        string `json:"goVersion"`
	LatestVersion    string `json:"latestVersion,omitempty"`
	IsOutdated       bool   `json:"isOutdated"`
	UpdateCheckError string `json:"updateCheckError,omitempty"`
	IsGoBinary       bool   `json:"isGoBinary"`
	IsLocalBuild     bool   `json:"isLocalBuild"`
	IsStaleToolchain bool   `json:"isStaleToolchain"`
	CanUpdate        bool   `json:"canUpdate"`
	CanRebuild       bool   `json:"canRebuild"`
	SizeBytes        int64  `json:"sizeBytes"`
	ModTime          string `json:"modTime"`
}

type GoToolsSnapshot struct {
	DependencySatisfied bool                 `json:"dependencySatisfied"`
	DependencyMessage   string               `json:"dependencyMessage,omitempty"`
	EngineEnabled       bool                 `json:"engineEnabled"`
	ActiveVersion       *runtime.VersionInfo `json:"activeVersion"`
	GoBinDir            string               `json:"goBinDir"`
	IsBinInPath         bool                 `json:"isBinInPath"`
	ToolsCount          int                  `json:"toolsCount"`
	StaleCount          int                  `json:"staleCount"`
	OutdatedCount       int                  `json:"outdatedCount"`
	CheckedAt           string               `json:"checkedAt,omitempty"`
	Tools               []GoToolInfo         `json:"tools"`
}

type GoToolOpFailure struct {
	Name  string `json:"name"`
	Error string `json:"error"`
}

type GoToolsOperationResult struct {
	Success   bool              `json:"success"`
	Action    string            `json:"action"` // "install" | "update" | "rebuild" | "remove"
	Output    string            `json:"output"`
	Error     string            `json:"error,omitempty"`
	Succeeded []string          `json:"succeeded"`
	Failed    []GoToolOpFailure `json:"failed"`
	Skipped   []string          `json:"skipped"`
	Snapshot  *GoToolsSnapshot  `json:"snapshot"`
}

func firstGoPathEntry(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	var parts []string
	if strings.Contains(trimmed, ";") {
		parts = strings.Split(trimmed, ";")
	} else if len(trimmed) >= 2 && trimmed[1] == ':' && ((trimmed[0] >= 'A' && trimmed[0] <= 'Z') || (trimmed[0] >= 'a' && trimmed[0] <= 'z')) {
		// Single Windows drive path on Linux hosts where os.PathListSeparator is ':'
		parts = []string{trimmed}
	} else {
		parts = strings.Split(trimmed, string(os.PathListSeparator))
	}
	for _, p := range parts {
		clean := strings.TrimSpace(p)
		if clean != "" {
			return filepath.Clean(clean)
		}
	}
	return ""
}

func (e *Engine) lookupUserOrProcessEnv(key string) string {
	if e.env != nil {
		if val, ok, err := e.env.GetUserEnvVar(key); err == nil && ok && strings.TrimSpace(val) != "" {
			return strings.TrimSpace(val)
		}
	}
	if e.lookupEnv != nil {
		if val, ok := e.lookupEnv(key); ok && strings.TrimSpace(val) != "" {
			return strings.TrimSpace(val)
		}
	}
	return ""
}

func (e *Engine) fallbackGoEnvPath() string {
	if e.resolveFallbackGoEnv != nil {
		return strings.TrimSpace(e.resolveFallbackGoEnv())
	}
	if val := e.lookupUserOrProcessEnv("GOENV"); val != "" {
		return val
	}
	if cfgDir, err := os.UserConfigDir(); err == nil && strings.TrimSpace(cfgDir) != "" {
		return filepath.Join(cfgDir, "go", "env")
	}
	return ""
}

func (e *Engine) resolveGoBinDir(cur *runtime.VersionInfo, enabled bool) (string, error) {
	if enabled && cur != nil {
		envOverrides := map[string]string{
			"GOROOT": e.CurrentLink(),
			"GOWORK": "off",
		}
		stdout, stderr, err := e.runGoCmd(cur.ExecutablePath, envOverrides, nil, "env", "-json")
		if err != nil {
			return "", formatCmdErr("failed to resolve Go bin directory via go env", err, stderr)
		}
		var rawMap map[string]string
		if err := json.Unmarshal(stdout, &rawMap); err != nil {
			return "", fmt.Errorf("failed to parse go env JSON output: %w", err)
		}
		envMap := make(map[string]string, len(rawMap))
		for k, v := range rawMap {
			envMap[strings.ToUpper(strings.TrimSpace(k))] = v
		}
		if gobin := strings.TrimSpace(envMap["GOBIN"]); gobin != "" {
			return filepath.Clean(gobin), nil
		}
		if first := firstGoPathEntry(envMap["GOPATH"]); first != "" {
			return filepath.Join(first, "bin"), nil
		}
	}

	// Degraded offline fallback when Go is disabled or inactive (never invoke external PATH go.exe)
	if gobin := e.lookupUserOrProcessEnv("GOBIN"); gobin != "" {
		return filepath.Clean(gobin), nil
	}
	goEnvMap := parseGoEnvFile(e.fallbackGoEnvPath())
	if gobin := strings.TrimSpace(goEnvMap["GOBIN"]); gobin != "" {
		return filepath.Clean(gobin), nil
	}
	if gopath := e.lookupUserOrProcessEnv("GOPATH"); gopath != "" {
		if first := firstGoPathEntry(gopath); first != "" {
			return filepath.Join(first, "bin"), nil
		}
	}
	if gopath := strings.TrimSpace(goEnvMap["GOPATH"]); gopath != "" {
		if first := firstGoPathEntry(gopath); first != "" {
			return filepath.Join(first, "bin"), nil
		}
	}

	homeDir := ""
	if e.userHomeDir != nil {
		if h, err := e.userHomeDir(); err == nil {
			homeDir = strings.TrimSpace(h)
		}
	}
	if homeDir == "" {
		homeDir = e.lookupUserOrProcessEnv("USERPROFILE")
	}
	if homeDir == "" {
		return "", fmt.Errorf("unable to resolve default Go bin directory without home directory")
	}
	return filepath.Join(filepath.Clean(homeDir), "go", "bin"), nil
}

func (e *Engine) scanGoToolsSnapshot() (*GoToolsSnapshot, error) {
	enabled := e.IsEnabled()
	cur := e.GetCurrent()

	snap := &GoToolsSnapshot{
		EngineEnabled: enabled,
		ActiveVersion: cur,
		Tools:         make([]GoToolInfo, 0),
	}

	if !enabled {
		snap.DependencySatisfied = false
		snap.DependencyMessage = "Go engine is disabled on workstation. Enable Go to install, check updates, or rebuild tools."
	} else if cur == nil {
		snap.DependencySatisfied = false
		snap.DependencyMessage = "No active Go version installed or selected. Install a Go version first to install, check updates, or rebuild tools."
	} else {
		snap.DependencySatisfied = true
	}

	goBinDir, err := e.resolveGoBinDir(cur, enabled)
	if err != nil {
		return nil, err
	}
	snap.GoBinDir = goBinDir
	if e.env != nil && goBinDir != "" {
		snap.IsBinInPath = e.env.IsDirectoryInUserPath(goBinDir)
	}

	entries, err := os.ReadDir(goBinDir)
	if err != nil {
		if os.IsNotExist(err) {
			return snap, nil
		}
		return nil, fmt.Errorf("failed to read Go bin directory %s: %w", goBinDir, err)
	}

	expectedGoVer := ""
	if snap.DependencySatisfied && cur != nil {
		verTrim := strings.TrimPrefix(strings.TrimSpace(cur.Version), "go")
		if verTrim != "" {
			expectedGoVer = "go" + verTrim
		}
	}

	tools := make([]GoToolInfo, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		fileName := entry.Name()
		if !strings.EqualFold(filepath.Ext(fileName), ".exe") {
			continue
		}

		fullPath := filepath.Join(goBinDir, fileName)
		var sizeBytes int64
		var modTime string
		if fi, statErr := entry.Info(); statErr == nil {
			sizeBytes = fi.Size()
			modTime = fi.ModTime().Format("2006-01-02 15:04")
		}

		baseName := strings.TrimSuffix(fileName, filepath.Ext(fileName))
		item := GoToolInfo{
			Name:       baseName,
			BinaryName: fileName,
			Path:       fullPath,
			SizeBytes:  sizeBytes,
			ModTime:    modTime,
		}

		bi, biErr := e.readBuildInfo(fullPath)
		if biErr == nil && bi != nil {
			pkgPath := strings.TrimSpace(bi.Path)
			modPath := strings.TrimSpace(bi.Main.Path)
			ver := strings.TrimSpace(bi.Main.Version)
			goVer := strings.TrimSpace(bi.GoVersion)

			isLocal := ver == "" ||
				ver == "(devel)" ||
				strings.Contains(ver, "+dirty") ||
				pkgPath == "" ||
				pkgPath == "command-line-arguments"

			canUpdate := !isLocal && pkgPath != ""
			canRebuild := canUpdate && ver != ""
			isStale := snap.DependencySatisfied && expectedGoVer != "" && goVer != "" && goVer != expectedGoVer

			item.IsGoBinary = true
			item.PackagePath = pkgPath
			item.ModulePath = modPath
			item.Version = ver
			item.GoVersion = goVer
			item.IsLocalBuild = isLocal
			item.CanUpdate = canUpdate
			item.CanRebuild = canRebuild
			item.IsStaleToolchain = isStale
		}

		if item.IsStaleToolchain {
			snap.StaleCount++
		}
		tools = append(tools, item)
	}

	// Deterministic lowercase sort by BinaryName
	for i := 1; i < len(tools); i++ {
		for j := i; j > 0 && strings.ToLower(tools[j].BinaryName) < strings.ToLower(tools[j-1].BinaryName); j-- {
			tools[j], tools[j-1] = tools[j-1], tools[j]
		}
	}

	snap.Tools = tools
	snap.ToolsCount = len(tools)
	return snap, nil
}

func (e *Engine) GetTools() (*GoToolsSnapshot, error) {
	return e.scanGoToolsSnapshot()
}

type parsedSemver struct {
	valid bool
	major int
	minor int
	patch int
	pre   string
}

func parseSemverString(raw string) parsedSemver {
	s := strings.TrimSpace(raw)
	if !strings.HasPrefix(s, "v") {
		return parsedSemver{}
	}
	s = s[1:]
	if idx := strings.IndexByte(s, '+'); idx >= 0 {
		s = s[:idx]
	}
	pre := ""
	if idx := strings.IndexByte(s, '-'); idx >= 0 {
		pre = s[idx+1:]
		s = s[:idx]
	}
	parts := strings.Split(s, ".")
	if len(parts) == 0 || len(parts) > 3 {
		return parsedSemver{}
	}
	nums := [3]int{}
	for i, part := range parts {
		if part == "" {
			return parsedSemver{}
		}
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 {
			return parsedSemver{}
		}
		nums[i] = n
	}
	return parsedSemver{
		valid: true,
		major: nums[0],
		minor: nums[1],
		patch: nums[2],
		pre:   pre,
	}
}

func comparePrerelease(a, b string) int {
	if a == b {
		return 0
	}
	if a == "" {
		return 1
	}
	if b == "" {
		return -1
	}
	pa := strings.Split(a, ".")
	pb := strings.Split(b, ".")
	minLen := len(pa)
	if len(pb) < minLen {
		minLen = len(pb)
	}
	for i := 0; i < minLen; i++ {
		if pa[i] == pb[i] {
			continue
		}
		na, errA := strconv.Atoi(pa[i])
		nb, errB := strconv.Atoi(pb[i])
		switch {
		case errA == nil && errB == nil:
			if na < nb {
				return -1
			}
			return 1
		case errA == nil && errB != nil:
			return -1
		case errA != nil && errB == nil:
			return 1
		default:
			if pa[i] < pb[i] {
				return -1
			}
			return 1
		}
	}
	if len(pa) < len(pb) {
		return -1
	}
	if len(pa) > len(pb) {
		return 1
	}
	return 0
}

func compareSemver(a, b string) int {
	pa := parseSemverString(a)
	pb := parseSemverString(b)
	if !pa.valid || !pb.valid {
		return strings.Compare(strings.TrimSpace(a), strings.TrimSpace(b))
	}
	if pa.major != pb.major {
		if pa.major < pb.major {
			return -1
		}
		return 1
	}
	if pa.minor != pb.minor {
		if pa.minor < pb.minor {
			return -1
		}
		return 1
	}
	if pa.patch != pb.patch {
		if pa.patch < pb.patch {
			return -1
		}
		return 1
	}
	return comparePrerelease(pa.pre, pb.pre)
}

func (e *Engine) CheckToolUpdates() (*GoToolsSnapshot, error) {
	cur, err := e.requireActiveGo()
	if err != nil {
		return nil, err
	}

	snap, err := e.scanGoToolsSnapshot()
	if err != nil {
		return nil, err
	}

	uniqueMods := make([]string, 0)
	seen := make(map[string]struct{})
	for _, t := range snap.Tools {
		if !t.CanUpdate {
			continue
		}
		mod := strings.TrimSpace(t.ModulePath)
		if mod == "" {
			continue
		}
		if _, ok := seen[mod]; !ok {
			seen[mod] = struct{}{}
			uniqueMods = append(uniqueMods, mod)
		}
	}

	type modCheckResult struct {
		latest string
		errMsg string
	}
	results := make(map[string]modCheckResult, len(uniqueMods))
	var mu sync.Mutex

	if len(uniqueMods) > 0 {
		jobs := make(chan string, len(uniqueMods))
		for _, m := range uniqueMods {
			jobs <- m
		}
		close(jobs)

		workers := 4
		if len(uniqueMods) < workers {
			workers = len(uniqueMods)
		}
		var wg sync.WaitGroup
		envOverrides := map[string]string{
			"GOROOT": e.CurrentLink(),
			"GOWORK": "off",
		}

		for i := 0; i < workers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for mod := range jobs {
					stdout, stderr, cmdErr := e.runGoCmd(cur.ExecutablePath, envOverrides, nil, "list", "-m", "-json", mod+"@latest")
					var parsed struct {
						Path    string `json:"Path"`
						Version string `json:"Version"`
						Error   *struct {
							Err string `json:"Err"`
						} `json:"Error"`
					}
					res := modCheckResult{}
					if jsonErr := json.Unmarshal(stdout, &parsed); jsonErr == nil {
						if parsed.Error != nil && strings.TrimSpace(parsed.Error.Err) != "" {
							res.errMsg = strings.TrimSpace(parsed.Error.Err)
						} else if cmdErr != nil {
							msg := strings.TrimSpace(string(stderr))
							if msg == "" {
								msg = cmdErr.Error()
							}
							res.errMsg = msg
						} else {
							res.latest = strings.TrimSpace(parsed.Version)
						}
					} else if cmdErr != nil {
						msg := strings.TrimSpace(string(stderr))
						if msg == "" {
							msg = cmdErr.Error()
						}
						res.errMsg = msg
					} else {
						res.errMsg = fmt.Sprintf("failed to parse go list JSON: %v", jsonErr)
					}

					mu.Lock()
					results[mod] = res
					mu.Unlock()
				}
			}()
		}
		wg.Wait()
	}

	outdated := 0
	for i := range snap.Tools {
		t := &snap.Tools[i]
		if !t.CanUpdate || t.ModulePath == "" {
			continue
		}
		res, ok := results[t.ModulePath]
		if !ok {
			continue
		}
		if res.errMsg != "" {
			t.UpdateCheckError = res.errMsg
			t.LatestVersion = ""
			t.IsOutdated = false
			continue
		}
		t.UpdateCheckError = ""
		t.LatestVersion = res.latest
		if res.latest != "" && compareSemver(res.latest, t.Version) > 0 {
			t.IsOutdated = true
			outdated++
		} else {
			t.IsOutdated = false
		}
	}

	snap.OutdatedCount = outdated
	snap.CheckedAt = time.Now().Format(time.RFC3339)
	return snap, nil
}

func validateGoToolInstallTarget(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", fmt.Errorf("Go tool package path cannot be empty")
	}
	if strings.HasPrefix(trimmed, "-") {
		return "", fmt.Errorf("invalid Go tool target %q: flags are not allowed", raw)
	}
	if strings.ContainsAny(trimmed, " \t\r\n\"'`|;&<>$\\\x00") || strings.Contains(trimmed, "..") {
		return "", fmt.Errorf("invalid Go tool target %q: contains unsupported characters or path traversal", raw)
	}
	if strings.Count(trimmed, "@") > 1 {
		return "", fmt.Errorf("invalid Go tool target %q: multiple '@' separators", raw)
	}
	if pkg, ver, hasAt := strings.Cut(trimmed, "@"); hasAt {
		if strings.TrimSpace(pkg) == "" || strings.TrimSpace(ver) == "" {
			return "", fmt.Errorf("invalid Go tool target %q: package path and version are required", raw)
		}
		if strings.HasPrefix(pkg, "-") || strings.HasPrefix(ver, "-") {
			return "", fmt.Errorf("invalid Go tool target %q", raw)
		}
		return trimmed, nil
	}
	return trimmed + "@latest", nil
}

func validateGoToolBinaryName(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "." || trimmed == ".." {
		return "", fmt.Errorf("invalid Go tool binary name %q", raw)
	}
	if strings.ContainsAny(trimmed, "/\\\x00") || strings.Contains(trimmed, "..") {
		return "", fmt.Errorf("invalid Go tool binary name %q: path separators and traversal are not allowed", raw)
	}
	return trimmed, nil
}

func annotateWindowsLockError(label string, err error, output string) string {
	baseMsg := ""
	if err != nil {
		baseMsg = strings.TrimSpace(err.Error())
	}
	combined := strings.ToLower(baseMsg + "\n" + output)
	if strings.Contains(combined, "being used by another process") ||
		strings.Contains(combined, "access is denied") ||
		strings.Contains(combined, "sharing violation") ||
		strings.Contains(combined, "text file busy") ||
		strings.Contains(combined, "cannot access the file") {
		hint := fmt.Sprintf("%s appears to be locked by a running process (such as gopls in an open IDE). Close the process using it and try again.", label)
		if baseMsg != "" {
			return hint + " (" + baseMsg + ")"
		}
		return hint
	}
	if baseMsg == "" {
		return strings.TrimSpace(output)
	}
	return baseMsg
}

func newGoToolsOpResult(action string) *GoToolsOperationResult {
	return &GoToolsOperationResult{
		Action:    action,
		Succeeded: make([]string, 0),
		Failed:    make([]GoToolOpFailure, 0),
		Skipped:   make([]string, 0),
	}
}

func (e *Engine) InstallTool(rawTarget string, onLine func(string)) (*GoToolsOperationResult, error) {
	target, err := validateGoToolInstallTarget(rawTarget)
	if err != nil {
		return nil, err
	}
	cur, err := e.requireActiveGo()
	if err != nil {
		return nil, err
	}

	preSnap, err := e.scanGoToolsSnapshot()
	if err != nil {
		return nil, err
	}
	if preSnap.GoBinDir != "" {
		if mkErr := os.MkdirAll(preSnap.GoBinDir, 0755); mkErr != nil {
			return nil, fmt.Errorf("failed to create Go bin directory %s: %w", preSnap.GoBinDir, mkErr)
		}
	}

	if onLine != nil {
		onLine("> go install " + target)
	}

	envOverrides := map[string]string{
		"GOROOT": e.CurrentLink(),
		"GOWORK": "off",
	}
	output, cmdErr := e.streamGoCmd(cur.ExecutablePath, os.TempDir(), envOverrides, nil, onLine, "install", target)

	res := newGoToolsOpResult("install")
	res.Output = output
	if cmdErr != nil {
		msg := annotateWindowsLockError(target, cmdErr, output)
		res.Success = false
		res.Error = msg
		res.Failed = append(res.Failed, GoToolOpFailure{Name: target, Error: msg})
	} else {
		res.Success = true
		res.Succeeded = append(res.Succeeded, target)
	}

	if postSnap, snapErr := e.scanGoToolsSnapshot(); snapErr == nil {
		res.Snapshot = postSnap
	} else {
		res.Snapshot = preSnap
	}
	return res, nil
}

func matchToolByQuery(tools []GoToolInfo, query string) *GoToolInfo {
	q := strings.TrimSpace(query)
	if q == "" {
		return nil
	}
	for i := range tools {
		t := &tools[i]
		if strings.EqualFold(t.BinaryName, q) ||
			strings.EqualFold(t.Name, q) ||
			strings.EqualFold(t.BinaryName, q+".exe") ||
			(t.PackagePath != "" && strings.EqualFold(t.PackagePath, q)) {
			return t
		}
	}
	return nil
}

func (e *Engine) runBatchGoInstalls(action string, targets []GoToolInfo, skipped []string, explicitFailed []GoToolOpFailure, versionPin bool, onLine func(string)) (*GoToolsOperationResult, error) {
	cur, err := e.requireActiveGo()
	if err != nil {
		return nil, err
	}

	res := newGoToolsOpResult(action)
	if len(skipped) > 0 {
		res.Skipped = append(res.Skipped, skipped...)
	}
	if len(explicitFailed) > 0 {
		res.Failed = append(res.Failed, explicitFailed...)
	}

	var outBuf strings.Builder
	emit := func(line string) {
		outBuf.WriteString(line)
		outBuf.WriteByte('\n')
		if onLine != nil {
			onLine(line)
		}
	}

	envOverrides := map[string]string{
		"GOROOT": e.CurrentLink(),
		"GOWORK": "off",
	}

	for _, tool := range targets {
		spec := tool.PackagePath + "@latest"
		if versionPin {
			spec = tool.PackagePath + "@" + tool.Version
		}
		emit("> go install " + spec)

		cmdOut, cmdErr := e.streamGoCmd(cur.ExecutablePath, os.TempDir(), envOverrides, nil, onLine, "install", spec)
		if cmdOut != "" {
			outBuf.WriteString(cmdOut)
			if !strings.HasSuffix(cmdOut, "\n") {
				outBuf.WriteByte('\n')
			}
		}
		if cmdErr != nil {
			msg := annotateWindowsLockError(tool.BinaryName, cmdErr, cmdOut)
			res.Failed = append(res.Failed, GoToolOpFailure{Name: tool.BinaryName, Error: msg})
			emit("[FAIL] " + tool.BinaryName + ": " + msg)
		} else {
			res.Succeeded = append(res.Succeeded, tool.BinaryName)
			emit("[OK] " + tool.BinaryName)
		}
	}

	res.Output = outBuf.String()
	res.Success = len(res.Failed) == 0
	if !res.Success {
		res.Error = fmt.Sprintf("%d tool operation(s) failed", len(res.Failed))
	}
	if snap, snapErr := e.scanGoToolsSnapshot(); snapErr == nil {
		res.Snapshot = snap
	}
	return res, nil
}

func (e *Engine) UpdateTools(names []string, onLine func(string)) (*GoToolsOperationResult, error) {
	if _, err := e.requireActiveGo(); err != nil {
		return nil, err
	}
	snap, err := e.scanGoToolsSnapshot()
	if err != nil {
		return nil, err
	}

	targets := make([]GoToolInfo, 0)
	skipped := make([]string, 0)
	explicitFailed := make([]GoToolOpFailure, 0)

	if len(names) == 0 {
		for _, t := range snap.Tools {
			if !t.CanUpdate {
				skipped = append(skipped, t.BinaryName)
				continue
			}
			targets = append(targets, t)
		}
	} else {
		seen := make(map[string]struct{})
		for _, rawName := range names {
			trimmed := strings.TrimSpace(rawName)
			if trimmed == "" {
				continue
			}
			matched := matchToolByQuery(snap.Tools, trimmed)
			if matched == nil {
				explicitFailed = append(explicitFailed, GoToolOpFailure{
					Name:  trimmed,
					Error: fmt.Sprintf("Go tool %q was not found in %s", trimmed, snap.GoBinDir),
				})
				continue
			}
			if _, ok := seen[matched.BinaryName]; ok {
				continue
			}
			seen[matched.BinaryName] = struct{}{}
			if !matched.CanUpdate {
				reason := "binary cannot be updated automatically"
				if !matched.IsGoBinary {
					reason = "non-Go binary cannot be updated via go install"
				} else if matched.IsLocalBuild {
					reason = "local or (devel) build has no remote module version"
				}
				explicitFailed = append(explicitFailed, GoToolOpFailure{Name: matched.BinaryName, Error: reason})
				continue
			}
			targets = append(targets, *matched)
		}
	}

	return e.runBatchGoInstalls("update", targets, skipped, explicitFailed, false, onLine)
}

func (e *Engine) RebuildTools(names []string, staleOnly bool, onLine func(string)) (*GoToolsOperationResult, error) {
	if _, err := e.requireActiveGo(); err != nil {
		return nil, err
	}
	snap, err := e.scanGoToolsSnapshot()
	if err != nil {
		return nil, err
	}

	targets := make([]GoToolInfo, 0)
	skipped := make([]string, 0)
	explicitFailed := make([]GoToolOpFailure, 0)

	if len(names) == 0 {
		for _, t := range snap.Tools {
			if staleOnly && !t.IsStaleToolchain {
				continue
			}
			if !t.CanRebuild {
				skipped = append(skipped, t.BinaryName)
				continue
			}
			targets = append(targets, t)
		}
	} else {
		seen := make(map[string]struct{})
		for _, rawName := range names {
			trimmed := strings.TrimSpace(rawName)
			if trimmed == "" {
				continue
			}
			matched := matchToolByQuery(snap.Tools, trimmed)
			if matched == nil {
				explicitFailed = append(explicitFailed, GoToolOpFailure{
					Name:  trimmed,
					Error: fmt.Sprintf("Go tool %q was not found in %s", trimmed, snap.GoBinDir),
				})
				continue
			}
			if _, ok := seen[matched.BinaryName]; ok {
				continue
			}
			seen[matched.BinaryName] = struct{}{}
			if !matched.CanRebuild {
				reason := "binary cannot be rebuilt via go install"
				if !matched.IsGoBinary {
					reason = "non-Go binary cannot be rebuilt via go install"
				} else if matched.IsLocalBuild {
					reason = "local or (devel) build has no pinned version to rebuild"
				}
				explicitFailed = append(explicitFailed, GoToolOpFailure{Name: matched.BinaryName, Error: reason})
				continue
			}
			targets = append(targets, *matched)
		}
	}

	return e.runBatchGoInstalls("rebuild", targets, skipped, explicitFailed, true, onLine)
}

func (e *Engine) RemoveTool(rawName string) (*GoToolsOperationResult, error) {
	validName, err := validateGoToolBinaryName(rawName)
	if err != nil {
		return nil, err
	}

	preSnap, err := e.scanGoToolsSnapshot()
	if err != nil {
		return nil, err
	}

	matched := matchToolByQuery(preSnap.Tools, validName)
	if matched == nil {
		return nil, fmt.Errorf("Go tool %q was not found in %s", validName, preSnap.GoBinDir)
	}

	cleanBinDir := filepath.Clean(preSnap.GoBinDir)
	targetPath := filepath.Clean(matched.Path)
	if filepath.Dir(targetPath) != cleanBinDir {
		return nil, fmt.Errorf("refusing to remove binary outside %s", cleanBinDir)
	}

	if err := os.Remove(targetPath); err != nil {
		msg := annotateWindowsLockError(matched.BinaryName, err, "")
		return nil, fmt.Errorf("failed to remove %s: %s", matched.BinaryName, msg)
	}

	res := newGoToolsOpResult("remove")
	res.Success = true
	res.Succeeded = append(res.Succeeded, matched.BinaryName)
	res.Output = fmt.Sprintf("Removed %s", targetPath)
	if postSnap, snapErr := e.scanGoToolsSnapshot(); snapErr == nil {
		res.Snapshot = postSnap
	} else {
		res.Snapshot = preSnap
	}
	return res, nil
}

func (e *Engine) ToggleBinPath(enable bool) (bool, error) {
	if e.env == nil {
		return false, fmt.Errorf("environment manager is not available")
	}
	snap, err := e.scanGoToolsSnapshot()
	if err != nil {
		return false, err
	}
	if snap.GoBinDir == "" {
		return false, fmt.Errorf("unable to resolve Go bin directory")
	}

	if enable {
		if mkErr := os.MkdirAll(snap.GoBinDir, 0755); mkErr != nil {
			return false, fmt.Errorf("failed to create Go bin directory %s: %w", snap.GoBinDir, mkErr)
		}
		err = e.env.AddDirectoryToUserPath(snap.GoBinDir)
		return e.env.IsDirectoryInUserPath(snap.GoBinDir), err
	}

	err = e.env.RemoveDirectoryFromUserPath(snap.GoBinDir)
	return e.env.IsDirectoryInUserPath(snap.GoBinDir), err
}
