package pkgman

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var npmrcKeyRegex = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)

var npmCuratedKeys = []string{
	"registry", "prefix", "cache", "fund", "audit", "save-exact",
	"engine-strict", "legacy-peer-deps", "strict-peer-dependencies",
	"package-lock", "prefer-offline", "fetch-timeout", "proxy", "https-proxy", "cafile",
}

var pnpmCuratedKeys = []string{
	"registry", "store-dir", "global-bin-dir", "strict-peer-dependencies",
	"auto-install-peers", "enable-pre-post-scripts", "shell-emulator",
	"package-manager-strict", "fetch-timeout", "proxy", "https-proxy", "cafile",
}

func isSecretConfigKey(key string) bool {
	lower := strings.ToLower(strings.TrimSpace(key))
	if lower == "" {
		return false
	}
	return strings.Contains(lower, "_auth") ||
		strings.Contains(lower, "_authtoken") ||
		strings.Contains(lower, "authtoken") ||
		strings.Contains(lower, "authident") ||
		strings.Contains(lower, "password") ||
		strings.HasSuffix(lower, "token")
}

func isCredentialValue(value string) bool {
	if !strings.Contains(value, "://") {
		return false
	}
	parsed, err := url.Parse(strings.TrimSpace(value))
	return err == nil && parsed.User != nil
}

func secretMask() string { return "********" }

func isMaskedPlaceholder(value string) bool {
	trimmed := strings.TrimSpace(strings.ToLower(value))
	return strings.Contains(trimmed, "****") ||
		trimmed == "<masked>" ||
		trimmed == "[masked]" ||
		trimmed == "masked"
}

func maskConfigValue(value string) string {
	if strings.TrimSpace(value) == "" {
		return ""
	}
	return secretMask()
}

type npmrcLine struct {
	raw     string
	key     string
	value   string
	isEntry bool
}

func parseNPMRCLines(content string) []npmrcLine {
	rawLines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	lines := make([]npmrcLine, 0, len(rawLines))
	for _, raw := range rawLines {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, ";") {
			lines = append(lines, npmrcLine{raw: raw})
			continue
		}
		parts := strings.SplitN(raw, "=", 2)
		if len(parts) != 2 {
			lines = append(lines, npmrcLine{raw: raw})
			continue
		}
		lines = append(lines, npmrcLine{
			raw:     raw,
			key:     strings.TrimSpace(parts[0]),
			value:   strings.TrimSpace(parts[1]),
			isEntry: true,
		})
	}
	return lines
}

func readConfigFile(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	return string(raw), nil
}

func writeLinesAtomic(path string, lines []string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	content := strings.Join(lines, "\n")
	if !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	tmpPath := path + ".tmp"
	if err := os.WriteFile(tmpPath, []byte(content), 0644); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return nil
}

func setNPMRCValues(path string, updates map[string]string) error {
	content, err := readConfigFile(path)
	if err != nil {
		return err
	}
	lines := parseNPMRCLines(content)
	keys := make([]string, 0, len(updates))
	for key := range updates {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		trimmedKey := strings.TrimSpace(key)
		if strings.ContainsAny(key, "\r\n") || strings.ContainsAny(trimmedKey, "\r\n") {
			return fmt.Errorf("invalid npmrc key '%s': newlines are not allowed", key)
		}
		if !npmrcKeyRegex.MatchString(trimmedKey) {
			return fmt.Errorf("invalid npmrc key '%s'", key)
		}
		value := updates[key]
		if strings.ContainsAny(value, "\r\n") {
			return fmt.Errorf("invalid npmrc value for key '%s': newlines are not allowed", key)
		}
		if isMaskedPlaceholder(value) {
			return fmt.Errorf("masked placeholder cannot be written for key '%s'", key)
		}
		out := make([]npmrcLine, 0, len(lines)+1)
		for _, line := range lines {
			if line.isEntry && strings.EqualFold(line.key, trimmedKey) {
				continue
			}
			out = append(out, line)
		}
		out = append(out, npmrcLine{raw: trimmedKey + "=" + value, key: trimmedKey, value: value, isEntry: true})
		lines = out
	}
	raw := make([]string, 0, len(lines))
	for _, line := range lines {
		raw = append(raw, line.raw)
	}
	return writeLinesAtomic(path, raw)
}

func unsetNPMRCValues(path string, keys []string) error {
	content, err := readConfigFile(path)
	if err != nil {
		return err
	}
	lines := parseNPMRCLines(content)
	keySet := map[string]struct{}{}
	for _, key := range keys {
		keySet[strings.ToLower(strings.TrimSpace(key))] = struct{}{}
	}
	raw := make([]string, 0, len(lines))
	for _, line := range lines {
		if line.isEntry {
			if _, remove := keySet[strings.ToLower(line.key)]; remove {
				continue
			}
		}
		raw = append(raw, line.raw)
	}
	return writeLinesAtomic(path, raw)
}

func readNPMRCValues(path string) (map[string]string, error) {
	content, err := readConfigFile(path)
	if err != nil {
		return nil, err
	}
	values := map[string]string{}
	for _, line := range parseNPMRCLines(content) {
		if line.isEntry {
			values[strings.ToLower(line.key)] = line.value
		}
	}
	return values, nil
}

func isCuratedKey(keys []string, key string) bool {
	for _, candidate := range keys {
		if strings.EqualFold(candidate, key) {
			return true
		}
	}
	return false
}

func configEntry(key, value, scope string, curated, readOnly bool) PackageManagerSettingEntry {
	entry := NewPackageManagerSettingEntry()
	entry.Key = key
	entry.Scope = scope
	entry.IsCurated = curated
	entry.ReadOnly = readOnly
	if isSecretConfigKey(key) || isCredentialValue(value) {
		entry.IsSecret = true
		entry.Value = maskConfigValue(value)
		entry.MaskedValue = maskConfigValue(value)
	} else {
		entry.Value = value
	}
	return entry
}

func keyExists(entries []PackageManagerSettingEntry, key string) (PackageManagerSettingEntry, bool) {
	for _, entry := range entries {
		if strings.EqualFold(entry.Key, key) {
			return entry, true
		}
	}
	return PackageManagerSettingEntry{}, false
}

func (t *Tool) npmConfigPath() string {
	home, err := t.homeDir()
	if err != nil || strings.TrimSpace(home) == "" {
		home = strings.TrimSpace(t.lookupValue("USERPROFILE"))
	}
	return filepath.Join(home, ".npmrc")
}

func (t *Tool) lookupValue(name string) string {
	value, _ := t.lookup(name)
	return value
}

func (t *Tool) npmGlobalConfigPath(prefix string) string {
	return filepath.Join(prefix, "etc", "npmrc")
}

func (t *Tool) npmSettingsSnapshot() (*PackageManagerSettingsSnapshot, error) {
	_, _, _, globalConfig := t.npmPrefix()
	userConfig := t.npmConfigPath()
	snapshot := NewPackageManagerSettingsSnapshot()
	snapshot.ManagerID = "npm"
	snapshot.Variant = "npm"
	snapshot.SettingsMode = "editable"
	snapshot.ConfigPaths = []string{userConfig, globalConfig}

	userValues, err := readNPMRCValues(userConfig)
	if err != nil {
		return nil, err
	}
	globalValues, _ := readNPMRCValues(globalConfig)

	envEntries := t.npmEnvEntries()
	for _, key := range npmCuratedKeys {
		value, ok := userValues[key]
		if !ok {
			continue
		}
		entry := configEntry(key, value, "user", true, false)
		for _, override := range envEntries {
			if strings.EqualFold(override.Key, key) {
				entry.HasOverride = true
				entry.OverrideScope = override.Scope
				entry.OverrideValue = override.Value
				break
			}
		}
		if !entry.HasOverride {
			if value, ok := globalValues[key]; ok {
				override := configEntry(key, value, "global", false, true)
				entry.HasOverride = true
				entry.OverrideScope = override.Scope
				entry.OverrideValue = override.Value
			}
		}
		snapshot.Curated = append(snapshot.Curated, entry)
	}
	for _, key := range sortedKeys(userValues) {
		curated := isCuratedKey(npmCuratedKeys, key)
		snapshot.Entries = append(snapshot.Entries, configEntry(key, userValues[key], "user", curated, !curated))
	}
	for _, key := range sortedKeys(globalValues) {
		snapshot.Entries = append(snapshot.Entries, configEntry(key, globalValues[key], "global", false, true))
	}
	snapshot.Entries = append(snapshot.Entries, envEntries...)
	for _, entry := range snapshot.Entries {
		if entry.IsSecret {
			snapshot.HasSecrets = true
			break
		}
	}
	return snapshot, nil
}

func (t *Tool) npmEnvEntries() []PackageManagerSettingEntry {
	entries := make([]PackageManagerSettingEntry, 0)
	for _, name := range []string{
		"NPM_CONFIG_REGISTRY", "NPM_CONFIG_PREFIX", "NPM_CONFIG_CACHE",
		"NPM_CONFIG_PROXY", "NPM_CONFIG_HTTPS_PROXY", "NPM_CONFIG_CAFILE",
		"NPM_CONFIG_FETCH_TIMEOUT", "NPM_CONFIG_STRICT_PEER_DEPENDENCIES",
	} {
		value, ok := t.lookup(name)
		if !ok || strings.TrimSpace(value) == "" {
			continue
		}
		key := strings.ToLower(strings.TrimPrefix(name, "NPM_CONFIG_"))
		key = strings.ReplaceAll(key, "_", "-")
		entries = append(entries, configEntry(key, value, "env", false, true))
	}
	return entries
}

func sortedKeys(values map[string]string) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func (t *Tool) setNPMConfig(updates map[string]string) (*PackageManagerSettingsSnapshot, error) {
	userConfig := t.npmConfigPath()
	for key, value := range updates {
		if !isCuratedKey(npmCuratedKeys, key) {
			return nil, fmt.Errorf("setting '%s' is not editable for npm", key)
		}
		if isSecretConfigKey(key) && isMaskedPlaceholder(value) {
			return nil, fmt.Errorf("masked placeholder cannot be written to secret key '%s'", key)
		}
	}
	if err := setNPMRCValues(userConfig, updates); err != nil {
		return nil, err
	}
	return t.npmSettingsSnapshot()
}

func (t *Tool) unsetNPMConfig(keys []string) (*PackageManagerSettingsSnapshot, error) {
	userConfig := t.npmConfigPath()
	if err := unsetNPMRCValues(userConfig, keys); err != nil {
		return nil, err
	}
	return t.npmSettingsSnapshot()
}

func (t *Tool) readPNPMConfigEntries() ([]PackageManagerSettingEntry, []string, []string) {
	entries := make([]PackageManagerSettingEntry, 0)
	notes := make([]string, 0)
	home := t.pnpmHome()
	configPath := filepath.Join(home, "config", "rc")
	candidates := t.managerCandidates("pnpm")
	if len(candidates) == 0 {
		notes = append(notes, "pnpm is not available; config.yaml is unavailable")
		return entries, []string{configPath}, notes
	}
	result := t.execManager(CommandSpec{Name: candidates[0].Path, Args: []string{"config", "list", "--json"}})
	if result.Err != nil {
		notes = append(notes, "pnpm config list --json failed; using default config path")
		if values, err := readNPMRCValues(configPath); err == nil {
			for _, key := range sortedKeys(values) {
				entries = append(entries, configEntry(key, values[key], "manager", false, true))
			}
		}
		return entries, []string{configPath}, notes
	}
	var values map[string]interface{}
	if err := json.Unmarshal([]byte(result.Stdout), &values); err != nil {
		notes = append(notes, "pnpm config list --json was not valid JSON; using default config path")
		if fileValues, err := readNPMRCValues(configPath); err == nil {
			for _, key := range sortedKeys(fileValues) {
				entries = append(entries, configEntry(key, fileValues[key], "manager", false, true))
			}
		}
		return entries, []string{configPath}, notes
	}
	for _, key := range sortedInterfaceKeys(values) {
		entry := configEntry(key, fmt.Sprint(values[key]), "manager", false, true)
		entries = append(entries, entry)
	}
	return entries, []string{configPath}, notes
}

func sortedInterfaceKeys(values map[string]interface{}) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func readYarnClassicEntries(path string) ([]PackageManagerSettingEntry, error) {
	content, err := readConfigFile(path)
	if err != nil {
		return nil, err
	}
	entries := make([]PackageManagerSettingEntry, 0)
	for _, raw := range strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n") {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, ";") {
			continue
		}
		parts := strings.Fields(trimmed)
		if len(parts) < 2 {
			continue
		}
		key := strings.Trim(parts[0], `"`)
		value := strings.Trim(strings.Join(parts[1:], " "), `"`)
		entries = append(entries, configEntry(key, value, "user", false, true))
	}
	return entries, nil
}

func readYarnModernEntries(path string) ([]PackageManagerSettingEntry, error) {
	content, err := readConfigFile(path)
	if err != nil {
		return nil, err
	}
	entries := make([]PackageManagerSettingEntry, 0)
	for _, raw := range strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n") {
		if len(raw) == 0 || raw[0] == ' ' || raw[0] == '\t' || strings.HasPrefix(strings.TrimSpace(raw), "#") {
			continue
		}
		idx := strings.Index(raw, ":")
		if idx <= 0 {
			continue
		}
		key := strings.TrimSpace(raw[:idx])
		value := strings.TrimSpace(raw[idx+1:])
		if key == "" {
			continue
		}
		entries = append(entries, configEntry(key, strings.Trim(value, `"'`), "user", false, true))
	}
	return entries, nil
}

func snapshotHasSecrets(entries []PackageManagerSettingEntry) bool {
	for _, entry := range entries {
		if entry.IsSecret {
			return true
		}
	}
	return false
}
