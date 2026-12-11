package golang

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"

	"yawps/pkg/runtime"
)

type GoEnvEntry struct {
	Key               string   `json:"key"`
	Value             string   `json:"value"`
	Changed           bool     `json:"changed"`
	ReadOnly          bool     `json:"readOnly"`
	ProtectedReason   string   `json:"protectedReason,omitempty"`
	OverrideScope     string   `json:"overrideScope,omitempty"` // "", "user", "system", "session"
	OverrideValue     string   `json:"overrideValue,omitempty"`
	HasUserOverride   bool     `json:"hasUserOverride"`
	HasSystemOverride bool     `json:"hasSystemOverride"`
	Description       string   `json:"description,omitempty"`
	Presets           []string `json:"presets,omitempty"`
}

type GoSettingsSnapshot struct {
	DependencySatisfied bool                 `json:"dependencySatisfied"`
	DependencyMessage   string               `json:"dependencyMessage,omitempty"`
	EngineEnabled       bool                 `json:"engineEnabled"`
	ActiveVersion       *runtime.VersionInfo `json:"activeVersion"`
	GoEnvPath           string               `json:"goEnvPath"`
	Curated             []GoEnvEntry         `json:"curated"`
	Entries             []GoEnvEntry         `json:"entries"`
}

type curatedMeta struct {
	Key         string
	Description string
	Presets     []string
}

var curatedGoEnvSpec = []curatedMeta{
	{
		Key:         "GOPATH",
		Description: "Workspace directory for Go source, packages, and default bin folder.",
	},
	{
		Key:         "GOBIN",
		Description: "Target directory for 'go install' binaries (empty uses GOPATH\\bin).",
		Presets:     []string{""},
	},
	{
		Key:         "GOMODCACHE",
		Description: "Directory where downloaded Go module dependencies are cached.",
	},
	{
		Key:         "GOPROXY",
		Description: "Module mirror proxy URL list for downloading dependencies.",
		Presets:     []string{"https://proxy.golang.org,direct", "https://goproxy.cn,direct", "direct", "off"},
	},
	{
		Key:         "GOPRIVATE",
		Description: "Comma-separated module path globs that bypass proxy and checksum DB.",
	},
	{
		Key:         "CGO_ENABLED",
		Description: "Enable or disable cgo C-interop compilation (Auto lets Go detect toolchain).",
		Presets:     []string{"", "1", "0"},
	},
	{
		Key:         "GOTOOLCHAIN",
		Description: "Controls Go toolchain auto-switching ('local' keeps the active YAWPS Go version).",
		Presets:     []string{"local", "auto"},
	},
}

var curatedMetaByKey = func() map[string]curatedMeta {
	m := make(map[string]curatedMeta, len(curatedGoEnvSpec))
	for _, spec := range curatedGoEnvSpec {
		m[spec.Key] = spec
	}
	return m
}()

var validEnvKeyRegex = regexp.MustCompile(`^[A-Z][A-Z0-9_]*$`)

func validateGoEnvKey(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || strings.ContainsAny(trimmed, "= \t\r\n") {
		return "", fmt.Errorf("invalid Go environment key %q", raw)
	}
	upper := strings.ToUpper(trimmed)
	if !validEnvKeyRegex.MatchString(upper) {
		return "", fmt.Errorf("invalid Go environment key %q", raw)
	}
	if upper == "GOROOT" {
		return "", fmt.Errorf("GOROOT is managed automatically by YAWPS Environment & PATH and cannot be edited in Go Settings")
	}
	if upper == "GOENV" {
		return "", fmt.Errorf("GOENV is read-only in Go Settings")
	}
	return upper, nil
}

func protectedReasonForKey(upperKey string) string {
	switch upperKey {
	case "GOROOT":
		return "Managed automatically by YAWPS (engines/go/current)"
	case "GOENV":
		return "Read-only Go configuration file location"
	default:
		return ""
	}
}

func parseGoEnvFile(path string) map[string]string {
	result := make(map[string]string)
	trimmedPath := strings.TrimSpace(path)
	if trimmedPath == "" {
		return result
	}
	data, err := os.ReadFile(trimmedPath)
	if err != nil {
		return result
	}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	for _, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		eq := strings.IndexByte(line, '=')
		if eq <= 0 {
			continue
		}
		k := strings.ToUpper(strings.TrimSpace(line[:eq]))
		v := strings.TrimSpace(line[eq+1:])
		if len(v) >= 2 {
			if (v[0] == '"' && v[len(v)-1] == '"') || (v[0] == '\'' && v[len(v)-1] == '\'') {
				v = v[1 : len(v)-1]
			}
		}
		if k != "" {
			result[k] = v
		}
	}
	return result
}

func (e *Engine) inspectKeyOverride(key string) (scope, overrideVal string, hasUser, hasSys bool) {
	if e.env != nil {
		if uVal, uOk, err := e.env.GetUserEnvVar(key); err == nil && uOk {
			hasUser = true
			overrideVal = uVal
		}
		if sVal, sOk, err := e.env.GetSystemEnvVar(key); err == nil && sOk {
			hasSys = true
			if !hasUser {
				overrideVal = sVal
			}
		}
	}
	if hasUser {
		return "user", overrideVal, true, hasSys
	}
	if hasSys {
		return "system", overrideVal, false, true
	}
	if e.lookupEnv != nil && !strings.EqualFold(key, "GOROOT") {
		if pVal, pOk := e.lookupEnv(key); pOk {
			return "session", pVal, false, false
		}
	}
	return "", "", false, false
}

func (e *Engine) buildEntry(key, value string, changed bool) GoEnvEntry {
	upper := strings.ToUpper(strings.TrimSpace(key))
	reason := protectedReasonForKey(upper)
	scope, overrideVal, hasUser, hasSys := e.inspectKeyOverride(upper)
	meta := curatedMetaByKey[upper]

	var presets []string
	if len(meta.Presets) > 0 {
		presets = append([]string(nil), meta.Presets...)
	}

	return GoEnvEntry{
		Key:               upper,
		Value:             value,
		Changed:           changed,
		ReadOnly:          reason != "",
		ProtectedReason:   reason,
		OverrideScope:     scope,
		OverrideValue:     overrideVal,
		HasUserOverride:   hasUser,
		HasSystemOverride: hasSys,
		Description:       meta.Description,
		Presets:           presets,
	}
}

func formatCmdErr(prefix string, err error, stderr []byte) error {
	msg := strings.TrimSpace(string(stderr))
	if msg != "" {
		return fmt.Errorf("%s: %s (%w)", prefix, msg, err)
	}
	return fmt.Errorf("%s: %w", prefix, err)
}

func (e *Engine) requireActiveGo() (*runtime.VersionInfo, error) {
	if !e.IsEnabled() {
		return nil, fmt.Errorf("Go engine is disabled on workstation. Enable it first with: yawps go enable")
	}
	cur := e.GetCurrent()
	if cur == nil {
		return nil, fmt.Errorf("no active Go version selected. Install or switch to a Go version first")
	}
	return cur, nil
}

func (e *Engine) GetSettings() (*GoSettingsSnapshot, error) {
	enabled := e.IsEnabled()
	cur := e.GetCurrent()

	snap := &GoSettingsSnapshot{
		EngineEnabled: enabled,
		ActiveVersion: cur,
		Curated:       make([]GoEnvEntry, 0, len(curatedGoEnvSpec)),
		Entries:       make([]GoEnvEntry, 0),
	}

	if !enabled {
		snap.DependencySatisfied = false
		snap.DependencyMessage = "Go engine is disabled on workstation. Enable Go to view or edit settings."
		return snap, nil
	}
	if cur == nil {
		snap.DependencySatisfied = false
		snap.DependencyMessage = "No active Go version installed or selected. Install a Go version first."
		return snap, nil
	}

	envOverrides := map[string]string{"GOROOT": e.CurrentLink()}
	stdout, stderr, err := e.runGoCmd(cur.ExecutablePath, envOverrides, nil, "env", "-json")
	if err != nil {
		return nil, formatCmdErr("failed to inspect go env", err, stderr)
	}

	var rawMap map[string]string
	if err := json.Unmarshal(stdout, &rawMap); err != nil {
		return nil, fmt.Errorf("failed to parse go env JSON output: %w", err)
	}

	envMap := make(map[string]string, len(rawMap))
	for k, v := range rawMap {
		envMap[strings.ToUpper(strings.TrimSpace(k))] = v
	}
	goEnvPath := envMap["GOENV"]

	changedKeys := make(map[string]bool)
	cOut, _, cErr := e.runGoCmd(cur.ExecutablePath, envOverrides, nil, "env", "-json", "-changed")
	if cErr == nil {
		var cMap map[string]string
		if json.Unmarshal(cOut, &cMap) == nil {
			for k := range cMap {
				changedKeys[strings.ToUpper(strings.TrimSpace(k))] = true
			}
		}
	} else {
		// Go <= 1.20 fallback: read GOENV file directly to identify explicitly set values
		for k := range parseGoEnvFile(goEnvPath) {
			changedKeys[k] = true
		}
	}

	allKeys := make([]string, 0, len(envMap))
	for k := range envMap {
		allKeys = append(allKeys, k)
	}
	sort.Strings(allKeys)

	entries := make([]GoEnvEntry, 0, len(allKeys))
	entryByKey := make(map[string]GoEnvEntry, len(allKeys))
	for _, k := range allKeys {
		entry := e.buildEntry(k, envMap[k], changedKeys[k])
		entries = append(entries, entry)
		entryByKey[k] = entry
	}

	curated := make([]GoEnvEntry, 0, len(curatedGoEnvSpec))
	for _, spec := range curatedGoEnvSpec {
		if existing, ok := entryByKey[spec.Key]; ok {
			curated = append(curated, existing)
			continue
		}
		curated = append(curated, e.buildEntry(spec.Key, "", changedKeys[spec.Key]))
	}

	snap.DependencySatisfied = true
	snap.GoEnvPath = goEnvPath
	snap.Curated = curated
	snap.Entries = entries
	return snap, nil
}

func formatOverrideBlockedError(key, scope string) error {
	switch scope {
	case "user":
		return fmt.Errorf("%s is overridden by Windows User environment variable (HKCU); migrate it to go/env first", key)
	case "system":
		return fmt.Errorf("%s is overridden by Windows System environment variable (HKLM) and cannot be changed with go env -w", key)
	case "session":
		return fmt.Errorf("%s is overridden in the current launching shell session environment", key)
	default:
		return fmt.Errorf("%s is overridden by an environment variable", key)
	}
}

func (e *Engine) SetSettings(updates map[string]string) (*GoSettingsSnapshot, error) {
	cur, err := e.requireActiveGo()
	if err != nil {
		return nil, err
	}
	if len(updates) == 0 {
		return e.GetSettings()
	}

	normalized := make(map[string]string, len(updates))
	keys := make([]string, 0, len(updates))
	for rawKey, rawVal := range updates {
		key, err := validateGoEnvKey(rawKey)
		if err != nil {
			return nil, err
		}
		if scope, _, _, hasSys := e.inspectKeyOverride(key); scope != "" {
			if hasSys && scope == "user" {
				return nil, fmt.Errorf("%s is overridden by both User (HKCU) and System (HKLM) Windows environment variables", key)
			}
			return nil, formatOverrideBlockedError(key, scope)
		}
		if _, seen := normalized[key]; !seen {
			keys = append(keys, key)
		}
		normalized[key] = rawVal
	}
	sort.Strings(keys)

	setArgs := []string{"env", "-w"}
	unsetArgs := []string{"env", "-u"}
	for _, key := range keys {
		val := strings.TrimSpace(normalized[key])
		if val == "" {
			unsetArgs = append(unsetArgs, key)
		} else {
			setArgs = append(setArgs, key+"="+val)
		}
	}

	envOverrides := map[string]string{"GOROOT": e.CurrentLink()}
	if len(setArgs) > 2 {
		if _, stderr, err := e.runGoCmd(cur.ExecutablePath, envOverrides, nil, setArgs...); err != nil {
			return nil, formatCmdErr("failed to write Go settings", err, stderr)
		}
	}
	if len(unsetArgs) > 2 {
		if _, stderr, err := e.runGoCmd(cur.ExecutablePath, envOverrides, nil, unsetArgs...); err != nil {
			return nil, formatCmdErr("failed to reset Go settings", err, stderr)
		}
	}

	return e.GetSettings()
}

func (e *Engine) UnsetSettings(keys []string) (*GoSettingsSnapshot, error) {
	cur, err := e.requireActiveGo()
	if err != nil {
		return nil, err
	}
	if len(keys) == 0 {
		return nil, fmt.Errorf("at least one Go environment key is required")
	}

	unique := make(map[string]struct{}, len(keys))
	ordered := make([]string, 0, len(keys))
	for _, rawKey := range keys {
		key, err := validateGoEnvKey(rawKey)
		if err != nil {
			return nil, err
		}
		if scope, _, _, _ := e.inspectKeyOverride(key); scope != "" {
			return nil, formatOverrideBlockedError(key, scope)
		}
		if _, ok := unique[key]; !ok {
			unique[key] = struct{}{}
			ordered = append(ordered, key)
		}
	}
	sort.Strings(ordered)

	args := append([]string{"env", "-u"}, ordered...)
	envOverrides := map[string]string{"GOROOT": e.CurrentLink()}
	if _, stderr, err := e.runGoCmd(cur.ExecutablePath, envOverrides, nil, args...); err != nil {
		return nil, formatCmdErr("failed to unset Go settings", err, stderr)
	}

	return e.GetSettings()
}

func (e *Engine) MigrateUserEnvOverride(rawKey, value string) (*GoSettingsSnapshot, error) {
	key, err := validateGoEnvKey(rawKey)
	if err != nil {
		return nil, err
	}
	cur, err := e.requireActiveGo()
	if err != nil {
		return nil, err
	}

	if e.env == nil {
		return nil, fmt.Errorf("environment manager is not available")
	}

	if _, hasSys, err := e.env.GetSystemEnvVar(key); err != nil {
		return nil, fmt.Errorf("failed to inspect System (HKLM) environment variable %s: %w", key, err)
	} else if hasSys {
		return nil, fmt.Errorf("cannot migrate %s because a System (HKLM) environment variable override is also set; remove the System variable with Administrator settings first", key)
	}

	userVal, hasUser, err := e.env.GetUserEnvVar(key)
	if err != nil {
		return nil, fmt.Errorf("failed to inspect User (HKCU) environment variable %s: %w", key, err)
	}
	if !hasUser {
		return nil, fmt.Errorf("no Windows User (HKCU) override found for %s", key)
	}

	targetVal := strings.TrimSpace(value)
	if targetVal == "" {
		targetVal = strings.TrimSpace(userVal)
	}

	if err := e.env.DeleteUserEnvVar(key); err != nil {
		return nil, fmt.Errorf("failed to delete Windows User variable %s: %w", key, err)
	}
	if e.unsetEnv != nil {
		_ = e.unsetEnv(key)
	}

	envOverrides := map[string]string{"GOROOT": e.CurrentLink()}
	unsetKeys := []string{key}
	var cmdErr error
	var stderr []byte
	if targetVal == "" {
		_, stderr, cmdErr = e.runGoCmd(cur.ExecutablePath, envOverrides, unsetKeys, "env", "-u", key)
	} else {
		_, stderr, cmdErr = e.runGoCmd(cur.ExecutablePath, envOverrides, unsetKeys, "env", "-w", key+"="+targetVal)
	}
	if cmdErr != nil {
		_ = e.env.SetUserEnvVar(key, userVal)
		return nil, formatCmdErr("failed to write migrated Go setting to go/env", cmdErr, stderr)
	}

	return e.GetSettings()
}
