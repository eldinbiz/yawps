package pkgman

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type Manager interface {
	ID() string
	DisplayName() string
	Detect() (PackageManagerStatus, error)
	Capabilities() PackageManagerCapabilities
	GetStatus() (*PackageManagerStatus, error)
	GetSettings() (*PackageManagerSettingsSnapshot, error)
	SetSettings(map[string]string) (*PackageManagerSettingsSnapshot, error)
	UnsetSettings([]string) (*PackageManagerSettingsSnapshot, error)
	GetGlobalPackages() ([]GlobalPackage, error)
	CheckGlobalPackageUpdates() ([]GlobalPackage, error)
	InstallGlobalPackage(name, version string, onLine func(string)) (*PackageManagerOperationResult, error)
	UpdateGlobalPackages(names []string, all bool, onLine func(string)) (*PackageManagerOperationResult, error)
	RebuildGlobalPackages(names []string, onLine func(string)) (*PackageManagerOperationResult, error)
	RemoveGlobalPackages(names []string, onLine func(string)) (*PackageManagerOperationResult, error)
	ToggleGlobalBinPath(enable bool, force bool) (bool, error)
	CleanCache(action string, onLine func(string)) (*PackageManagerOperationResult, error)
	Cleanup(opts PackageManagerCleanupOptions, onLine func(string)) (*PackageManagerCleanupResult, error)
	DriftState() PackageManagerDriftInfo
}

var managerVersionRegex = regexp.MustCompile(`(?i)(\d+\.\d+\.\d+(?:-[0-9a-z.-]+)?)`)

type managerCandidate struct {
	Path   string
	Source string // path|corepack|corepack-disabled
	InPath bool
}

func isUnderDir(path, dir string) bool {
	normalizedPath := normalizePath(path)
	normalizedDir := normalizePath(dir)
	if normalizedPath == "" || normalizedDir == "" {
		return false
	}
	if normalizedPath == normalizedDir {
		return true
	}
	return strings.HasPrefix(normalizedPath, normalizedDir+string(os.PathSeparator))
}

func uniqueCandidates(candidates []managerCandidate) []managerCandidate {
	seen := map[string]struct{}{}
	out := make([]managerCandidate, 0, len(candidates))
	for _, candidate := range candidates {
		key := normalizePath(candidate.Path)
		if key == "" {
			continue
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, candidate)
	}
	return out
}

func (t *Tool) managerCandidates(name string) []managerCandidate {
	extensions := []string{".cmd", ".exe", ".bat", ".ps1"}
	shimsDir := t.ShimsDir()
	candidates := make([]managerCandidate, 0)
	listedDirs := make(map[string]struct{})

	for _, dir := range t.env.Store.GetEffectivePathDirs() {
		// Corepack/npm create .cmd/.ps1 pairs in one directory. Treat the
		// directory as a single installation, preferring the launcher order.
		for _, ext := range extensions {
			candidatePath := filepath.Join(dir, name+ext)
			if !fileExists(candidatePath) {
				continue
			}
			source := "path"
			if isUnderDir(candidatePath, shimsDir) {
				source = "corepack"
			}
			candidates = append(candidates, managerCandidate{Path: candidatePath, Source: source, InPath: true})
			if key := normalizePath(dir); key != "" {
				listedDirs[key] = struct{}{}
			}
			break
		}
	}

	if path, err := t.lookupPath(name); err == nil && strings.TrimSpace(path) != "" {
		dirKey := normalizePath(filepath.Dir(path))
		if _, listed := listedDirs[dirKey]; !listed {
			source := "path"
			if isUnderDir(path, shimsDir) {
				source = "corepack"
			}
			candidates = append(candidates, managerCandidate{Path: path, Source: source, InPath: true})
			if dirKey != "" {
				listedDirs[dirKey] = struct{}{}
			}
		}
	}

	// Corepack shims are detected even when their directory is not on PATH.
	shimsKey := normalizePath(shimsDir)
	if _, listed := listedDirs[shimsKey]; !listed {
		for _, ext := range extensions {
			candidatePath := filepath.Join(shimsDir, name+ext)
			if fileExists(candidatePath) {
				candidates = append(candidates, managerCandidate{Path: candidatePath, Source: "corepack-disabled", InPath: false})
				break
			}
		}
	}

	return uniqueCandidates(candidates)
}

func parseManagerVersion(output string) string {
	if matches := managerVersionRegex.FindStringSubmatch(output); len(matches) > 1 {
		return matches[1]
	}
	return strings.TrimSpace(strings.SplitN(output, "\n", 2)[0])
}

func (t *Tool) candidateVersion(candidate managerCandidate) string {
	result := t.execManager(CommandSpec{Name: candidate.Path, Args: []string{"--version"}})
	if result.Err != nil {
		return ""
	}
	return parseManagerVersion(result.Stdout + "\n" + result.Stderr)
}

func (t *Tool) managerCandidatesWithVersion(name string) (managerCandidate, []string, string) {
	candidates := t.managerCandidates(name)
	if len(candidates) == 0 {
		return managerCandidate{}, []string{}, ""
	}
	winner := candidates[0]
	for _, candidate := range candidates {
		if candidate.InPath {
			winner = candidate
			break
		}
	}
	shadowed := make([]string, 0, len(candidates)-1)
	for _, candidate := range candidates {
		if normalizePath(candidate.Path) == normalizePath(winner.Path) {
			continue
		}
		shadowed = append(shadowed, candidate.Path)
	}
	version := t.candidateVersion(winner)
	return winner, shadowed, version
}

func conflictMessageFor(name string, winner managerCandidate, shadowed []string) string {
	if len(shadowed) == 0 {
		return ""
	}
	return fmt.Sprintf("multiple %s executables resolved; using %s; shadowed: %s", name, winner.Path, strings.Join(shadowed, ", "))
}

func managerStatusBase(id, display, variant string) PackageManagerStatus {
	status := NewPackageManagerStatus()
	status.ID = id
	status.DisplayName = display
	status.Variant = variant
	return status
}
