package flutter

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"yawps/pkg/platform"
	"yawps/pkg/runtime"
)

type flutterSidecar struct {
	Channel        string `json:"channel"`
	DartSDKVersion string `json:"dart_sdk_version,omitempty"`
	DartSDKArch    string `json:"dart_sdk_arch,omitempty"`
	ReleaseDate    string `json:"release_date,omitempty"`
	Hash           string `json:"hash,omitempty"`
}

func (e *Engine) normalizeRelease(rel *runtime.ReleaseInfo) error {
	if rel == nil {
		return fmt.Errorf("release is nil")
	}
	if _, ok := NormalizeFlutterArch(rel.Arch); !ok {
		return fmt.Errorf("unsupported Flutter architecture '%s': official Windows Flutter SDK bundles are distributed for x64 only", rel.Arch)
	}
	version := normalizeFlutterVersionString(rel.Version)
	if version == "" && rel.ID != "" {
		if matches := flutterIDRegex.FindStringSubmatch(strings.TrimSpace(rel.ID)); len(matches) == 3 {
			version = matches[1]
			if rel.Type == "" {
				rel.Type = strings.ToLower(matches[2])
			}
		}
	}
	if !parseFlutterVersion(version).valid {
		return fmt.Errorf("invalid Flutter release version '%s'", rel.Version)
	}

	channel := strings.ToLower(strings.TrimSpace(rel.Type))
	if channel == "" && rel.Meta != nil {
		channel = strings.ToLower(strings.TrimSpace(rel.Meta["channel"]))
	}
	if channel == "" {
		if strings.Contains(strings.ToLower(version), ".pre") {
			channel = "beta"
		} else {
			channel = "stable"
		}
	}

	rel.Version = version
	rel.Arch = "x64"
	rel.Type = channel
	rel.Branch = flutterBranch(version)
	rel.ID = fmt.Sprintf("flutter-%s-%s", strings.ToLower(version), channel)
	if strings.TrimSpace(rel.ZipName) == "" {
		rel.ZipName = fmt.Sprintf("flutter_windows_%s-%s.zip", version, channel)
	}
	if rel.Meta == nil {
		rel.Meta = map[string]string{}
	}
	rel.Meta["channel"] = channel
	if strings.TrimSpace(rel.Meta["dart_sdk_arch"]) == "" {
		rel.Meta["dart_sdk_arch"] = "x64"
	}
	return nil
}

func writeFlutterSidecar(targetDir string, rel *runtime.ReleaseInfo) error {
	channel := rel.Type
	if rel.Meta != nil && strings.TrimSpace(rel.Meta["channel"]) != "" {
		channel = rel.Meta["channel"]
	}
	sidecar := flutterSidecar{
		Channel:        channel,
		DartSDKVersion: rel.Meta["dart_sdk_version"],
		DartSDKArch:    rel.Meta["dart_sdk_arch"],
		ReleaseDate:    rel.Meta["release_date"],
		Hash:           rel.Meta["hash"],
	}
	raw, err := json.MarshalIndent(sidecar, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	sidecarPath := filepath.Join(targetDir, ".yawps-flutter.json")
	tmpPath := sidecarPath + ".tmp"
	if err := os.WriteFile(tmpPath, raw, 0644); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, sidecarPath); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return nil
}

func (e *Engine) Install(opts runtime.InstallOptions, onProgress platform.ProgressCallback) (*runtime.InstallResult, error) {
	if err := e.paths.EnsureEngineDirs("flutter"); err != nil {
		return nil, err
	}

	rel := opts.Release
	if rel == nil {
		if onProgress != nil {
			onProgress(platform.ProgressInfo{
				Stage:   "resolving",
				Percent: 5,
				Message: fmt.Sprintf("Resolving Flutter release '%s'...", opts.Query),
			})
		}
		found, err := e.FindRelease(opts.Query, opts.Type, opts.Arch)
		if err != nil {
			return nil, err
		}
		rel = found
	}

	relCopy := *rel
	if err := e.normalizeRelease(&relCopy); err != nil {
		return nil, err
	}
	rel = &relCopy

	targetDir := filepath.Join(e.paths.EngineVersionsDir("flutter"), rel.ID)
	zipPath := filepath.Join(e.paths.EngineDownloadsDir("flutter"), rel.ZipName)
	flutterBat := filepath.Join(targetDir, "bin", "flutter.bat")

	if fileExists(flutterBat) {
		if opts.AutoSwitch {
			if _, err := e.Switch(rel.ID); err != nil {
				return nil, err
			}
		}
		if onProgress != nil {
			onProgress(platform.ProgressInfo{
				Stage:   "completed",
				Percent: 100,
				Message: fmt.Sprintf("Flutter %s is already installed.", rel.Version),
			})
		}
		return &runtime.InstallResult{
			TargetDir:        targetDir,
			AlreadyInstalled: true,
			Release:          rel,
		}, nil
	}

	if _, err := os.Stat(targetDir); err == nil {
		if err := e.removeAll(targetDir); err != nil {
			return nil, fmt.Errorf("failed to clean incomplete Flutter installation: %w", err)
		}
	}

	if _, err := os.Stat(zipPath); os.IsNotExist(err) {
		if onProgress != nil {
			onProgress(platform.ProgressInfo{
				Stage:   "downloading",
				Percent: 0,
				Message: fmt.Sprintf("Downloading %s...", rel.ZipName),
			})
		}
		if err := platform.DownloadFileWithProgress(platform.DownloadOptions{
			URL:        rel.URL,
			TargetPath: zipPath,
			UserAgent:  UserAgent,
			Client:     e.downloadClient,
			OnProgress: onProgress,
		}); err != nil {
			_ = os.Remove(zipPath)
			_ = os.Remove(zipPath + ".part")
			return nil, err
		}
	}

	if onProgress != nil {
		onProgress(platform.ProgressInfo{
			Stage:   "verifying",
			Percent: 92,
			Message: "Verifying SHA-256 checksum...",
		})
	}
	if strings.TrimSpace(rel.SHA256) == "" {
		_ = os.Remove(zipPath)
		return nil, fmt.Errorf("missing SHA-256 checksum for Flutter %s", rel.Version)
	}
	if err := platform.VerifySHA256(zipPath, rel.SHA256); err != nil {
		return nil, err
	}

	if onProgress != nil {
		onProgress(platform.ProgressInfo{
			Stage:   "extracting",
			Percent: 95,
			Message: fmt.Sprintf("Extracting %s...", rel.ID),
		})
	}
	if err := platform.ExtractZip(zipPath, targetDir, platform.ExtractZipOptions{StripPrefix: "flutter/"}); err != nil {
		_ = e.removeAll(targetDir)
		return nil, fmt.Errorf("extraction failed: %w", err)
	}
	if !fileExists(flutterBat) {
		_ = e.removeAll(targetDir)
		return nil, fmt.Errorf("extraction failed: extracted archive is missing bin/flutter.bat")
	}

	if onProgress != nil {
		onProgress(platform.ProgressInfo{
			Stage:   "configuring",
			Percent: 98,
			Message: "Writing Flutter metadata...",
		})
	}
	if err := writeFlutterSidecar(targetDir, rel); err != nil {
		_ = e.removeAll(targetDir)
		return nil, fmt.Errorf("failed to write .yawps-flutter.json: %w", err)
	}

	if opts.AutoSwitch {
		if _, err := e.Switch(rel.ID); err != nil {
			return nil, err
		}
	} else if e.GetCurrent() == nil {
		if err := e.Enable(); err != nil {
			return nil, err
		}
	}

	if onProgress != nil {
		onProgress(platform.ProgressInfo{
			Stage:   "completed",
			Percent: 100,
			Message: fmt.Sprintf("Flutter %s (%s) installed successfully!", rel.Version, rel.Type),
		})
	}

	return &runtime.InstallResult{
		TargetDir:        targetDir,
		AlreadyInstalled: false,
		Release:          rel,
	}, nil
}

func fileExists(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && !fi.IsDir()
}

func isVersionTokenBoundary(name string, index int, filterLen int) bool {
	if index > 0 {
		prev := name[index-1]
		if prev == '.' || (prev >= '0' && prev <= '9') {
			return false
		}
	}
	after := index + filterLen
	if after < len(name) {
		next := name[after]
		if next >= '0' && next <= '9' {
			return false
		}
	}
	return true
}

func cacheFilterMatches(name, filter string) bool {
	filter = strings.ToLower(strings.TrimSpace(filter))
	if filter == "" {
		return true
	}
	name = strings.ToLower(name)
	for start := 0; start <= len(name)-len(filter); {
		idx := strings.Index(name[start:], filter)
		if idx < 0 {
			return false
		}
		idx += start
		if isVersionTokenBoundary(name, idx, len(filter)) {
			return true
		}
		start = idx + 1
	}
	return false
}

func (e *Engine) CleanCache(versionFilter string) ([]string, error) {
	if err := e.paths.EnsureEngineDirs("flutter"); err != nil {
		return nil, err
	}
	downloadsDir := e.paths.EngineDownloadsDir("flutter")
	entries, err := os.ReadDir(downloadsDir)
	if err != nil {
		return nil, err
	}

	deleted := make([]string, 0)
	filter := strings.ToLower(strings.TrimSpace(versionFilter))
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(name), ".zip") {
			continue
		}
		if !cacheFilterMatches(name, filter) {
			continue
		}
		fullPath := filepath.Join(downloadsDir, name)
		if err := os.Remove(fullPath); err == nil {
			deleted = append(deleted, fullPath)
		}
	}
	return deleted, nil
}
