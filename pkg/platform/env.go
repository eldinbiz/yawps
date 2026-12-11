package platform

import (
	"os"
	"path/filepath"
	"strings"
)

// EnvStore abstracts user/system environment storage for testability across OSes.
type EnvStore interface {
	ReadUserPath() (value string, isExpandSZ bool, err error)
	WriteUserPath(value string, asExpandSZ bool) error
	ReadUserEnvVar(name string) (value string, exists bool, err error)
	WriteUserEnvVar(name, value string) error
	DeleteUserEnvVar(name string) error
	ReadSystemEnvVar(name string) (value string, exists bool, err error)
	GetEffectivePathDirs() []string
	BroadcastSettingChange()
}

// EnvManager handles zero-UAC User PATH, named environment variables, and executable precedence scans.
type EnvManager struct {
	Store EnvStore
}

func NewEnvManager(store EnvStore) *EnvManager {
	if store == nil {
		store = NewDefaultEnvStore()
	}
	return &EnvManager{Store: store}
}

func DefaultEnvManager() *EnvManager {
	return NewEnvManager(nil)
}

func cleanPathList(raw string) []string {
	parts := strings.Split(raw, ";")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func normalizeDir(dir string) string {
	trimmed := strings.TrimSpace(dir)
	if trimmed == "" {
		return ""
	}
	return strings.ToLower(filepath.Clean(trimmed))
}

// IsDirectoryInUserPath checks whether targetDir exists in HKCU\Environment\Path.
func (m *EnvManager) IsDirectoryInUserPath(targetDir string) bool {
	normTarget := normalizeDir(targetDir)
	if normTarget == "" {
		return false
	}
	raw, _, err := m.Store.ReadUserPath()
	if err != nil {
		return false
	}
	for _, p := range cleanPathList(raw) {
		if normalizeDir(p) == normTarget {
			return true
		}
	}
	return false
}

// AddDirectoryToUserPath deduplicates and prepends targetDir to HKCU\Environment\Path, preserving REG_EXPAND_SZ.
func (m *EnvManager) AddDirectoryToUserPath(targetDir string) error {
	trimmedTarget := strings.TrimSpace(targetDir)
	normTarget := normalizeDir(trimmedTarget)
	if normTarget == "" {
		return nil
	}

	raw, isExpandSZ, err := m.Store.ReadUserPath()
	if err != nil {
		return err
	}

	cleaned := make([]string, 0)
	for _, p := range cleanPathList(raw) {
		if normalizeDir(p) != normTarget {
			cleaned = append(cleaned, p)
		}
	}

	newParts := append([]string{filepath.Clean(trimmedTarget)}, cleaned...)
	if err := m.Store.WriteUserPath(strings.Join(newParts, ";"), isExpandSZ); err != nil {
		return err
	}
	m.Store.BroadcastSettingChange()
	return nil
}

// RemoveDirectoryFromUserPath removes targetDir from HKCU\Environment\Path without losing other entries or REG_EXPAND_SZ.
func (m *EnvManager) RemoveDirectoryFromUserPath(targetDir string) error {
	normTarget := normalizeDir(targetDir)
	if normTarget == "" {
		return nil
	}

	raw, isExpandSZ, err := m.Store.ReadUserPath()
	if err != nil {
		return err
	}

	parts := cleanPathList(raw)
	cleaned := make([]string, 0, len(parts))
	removed := false
	for _, p := range parts {
		if normalizeDir(p) == normTarget {
			removed = true
			continue
		}
		cleaned = append(cleaned, p)
	}
	if !removed {
		return nil
	}

	if err := m.Store.WriteUserPath(strings.Join(cleaned, ";"), isExpandSZ); err != nil {
		return err
	}
	m.Store.BroadcastSettingChange()
	return nil
}

// ReplaceDirectoryInUserPath swaps oldDir with newDir in place if present (deduplicating newDir).
func (m *EnvManager) ReplaceDirectoryInUserPath(oldDir, newDir string) error {
	normOld := normalizeDir(oldDir)
	cleanNew := filepath.Clean(strings.TrimSpace(newDir))
	normNew := normalizeDir(cleanNew)
	if normOld == "" || normNew == "" {
		return nil
	}

	raw, isExpandSZ, err := m.Store.ReadUserPath()
	if err != nil {
		return err
	}

	parts := cleanPathList(raw)
	out := make([]string, 0, len(parts))
	replaced := false
	seenNew := false

	for _, p := range parts {
		normP := normalizeDir(p)
		if normP == normOld {
			if !seenNew {
				out = append(out, cleanNew)
				seenNew = true
			}
			replaced = true
			continue
		}
		if normP == normNew {
			if !seenNew {
				out = append(out, cleanNew)
				seenNew = true
			}
			continue
		}
		out = append(out, p)
	}

	if !replaced {
		return nil
	}

	if err := m.Store.WriteUserPath(strings.Join(out, ";"), isExpandSZ); err != nil {
		return err
	}
	m.Store.BroadcastSettingChange()
	return nil
}

// SetUserEnvVar sets a named HKCU\Environment variable and broadcasts WM_SETTINGCHANGE.
func (m *EnvManager) SetUserEnvVar(name, value string) error {
	if err := m.Store.WriteUserEnvVar(name, value); err != nil {
		return err
	}
	m.Store.BroadcastSettingChange()
	return nil
}

// DeleteUserEnvVar removes a named HKCU\Environment variable (ignoring missing) and broadcasts WM_SETTINGCHANGE.
func (m *EnvManager) DeleteUserEnvVar(name string) error {
	if err := m.Store.DeleteUserEnvVar(name); err != nil {
		return err
	}
	m.Store.BroadcastSettingChange()
	return nil
}

// GetUserEnvVar reads a named HKCU\Environment variable.
func (m *EnvManager) GetUserEnvVar(name string) (string, bool, error) {
	return m.Store.ReadUserEnvVar(name)
}

// GetSystemEnvVar reads a named HKLM System environment variable strictly read-only.
func (m *EnvManager) GetSystemEnvVar(name string) (string, bool, error) {
	return m.Store.ReadSystemEnvVar(name)
}

// ScanExecutableLocations scans effective PATH directories in precedence order for matching executable files.
func (m *EnvManager) ScanExecutableLocations(exeNames ...string) []string {
	locations := make([]string, 0)
	if len(exeNames) == 0 {
		return locations
	}

	seen := make(map[string]struct{})
	for _, dir := range m.Store.GetEffectivePathDirs() {
		trimmed := strings.TrimSpace(dir)
		if trimmed == "" {
			continue
		}
		for _, exe := range exeNames {
			candidate := filepath.Join(trimmed, exe)
			fi, err := os.Stat(candidate)
			if err != nil || fi.IsDir() {
				continue
			}
			key := strings.ToLower(filepath.Clean(candidate))
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			locations = append(locations, filepath.Clean(candidate))
		}
	}
	return locations
}

// IsPathManagedByDir checks exact directory equality between an executable path and a managed directory.
func IsPathManagedByDir(exePath, managedDir string) bool {
	if strings.TrimSpace(exePath) == "" || strings.TrimSpace(managedDir) == "" {
		return false
	}
	return strings.EqualFold(filepath.Clean(filepath.Dir(exePath)), filepath.Clean(managedDir))
}

// MemoryEnvStore provides an in-memory EnvStore for cross-platform unit tests.
type MemoryEnvStore struct {
	UserPath          string
	ExpandSZ          bool
	ReadErr           error
	WriteErr          error
	SystemReadErr     error
	Vars              map[string]string
	SystemVars        map[string]string
	EffectivePathDirs []string
	BroadcastCount    int
}

func NewMemoryEnvStore() *MemoryEnvStore {
	return &MemoryEnvStore{
		Vars:       make(map[string]string),
		SystemVars: make(map[string]string),
	}
}

func lookupMapCaseInsensitive(m map[string]string, name string) (string, bool) {
	if m == nil {
		return "", false
	}
	if v, ok := m[name]; ok {
		return v, true
	}
	for k, v := range m {
		if strings.EqualFold(k, name) {
			return v, true
		}
	}
	return "", false
}

func (s *MemoryEnvStore) ReadUserPath() (string, bool, error) {
	if s.ReadErr != nil {
		return "", false, s.ReadErr
	}
	return s.UserPath, s.ExpandSZ, nil
}

func (s *MemoryEnvStore) WriteUserPath(value string, asExpandSZ bool) error {
	if s.WriteErr != nil {
		return s.WriteErr
	}
	s.UserPath = value
	s.ExpandSZ = asExpandSZ
	return nil
}

func (s *MemoryEnvStore) ReadUserEnvVar(name string) (string, bool, error) {
	v, ok := lookupMapCaseInsensitive(s.Vars, name)
	return v, ok, nil
}

func (s *MemoryEnvStore) WriteUserEnvVar(name, value string) error {
	if s.Vars == nil {
		s.Vars = make(map[string]string)
	}
	for k := range s.Vars {
		if strings.EqualFold(k, name) && k != name {
			delete(s.Vars, k)
		}
	}
	s.Vars[name] = value
	return nil
}

func (s *MemoryEnvStore) DeleteUserEnvVar(name string) error {
	if s.Vars != nil {
		for k := range s.Vars {
			if strings.EqualFold(k, name) {
				delete(s.Vars, k)
			}
		}
	}
	return nil
}

func (s *MemoryEnvStore) ReadSystemEnvVar(name string) (string, bool, error) {
	if s.SystemReadErr != nil {
		return "", false, s.SystemReadErr
	}
	v, ok := lookupMapCaseInsensitive(s.SystemVars, name)
	return v, ok, nil
}

func (s *MemoryEnvStore) GetEffectivePathDirs() []string {
	if len(s.EffectivePathDirs) > 0 {
		return append([]string(nil), s.EffectivePathDirs...)
	}
	return cleanPathList(s.UserPath)
}

func (s *MemoryEnvStore) BroadcastSettingChange() {
	s.BroadcastCount++
}
