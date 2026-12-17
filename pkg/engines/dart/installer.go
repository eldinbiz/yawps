package dart

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"yawps/pkg/platform"
	"yawps/pkg/runtime"
)

type dartSidecar struct {
	Channel string `json:"channel"`
	Arch    string `json:"arch"`
}

func (e *Engine) normalizeRelease(rel *runtime.ReleaseInfo) error {
	if rel == nil {
		return fmt.Errorf("release is nil")
	}
	version, embeddedArch, hadID := stripDartIDQuery(rel.Version)
	if rel.Version == "" && rel.ID != "" {
		version, embeddedArch, hadID = stripDartIDQuery(rel.ID)
	}
	if rel.Version != "" {
		version = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(rel.Version)), "v")
	}
	if !parseDartVersion(version).valid {
		return fmt.Errorf("invalid Dart release version '%s'", rel.Version)
	}

	archInput := rel.Arch
	if strings.TrimSpace(archInput) == "" && hadID {
		archInput = embeddedArch
	}
	arch, ok := NormalizeDartArch(archInput)
	if !ok {
		return fmt.Errorf("unsupported Dart architecture '%s'", archInput)
	}

	channel := strings.ToLower(strings.TrimSpace(rel.Type))
	if channel == "" && rel.Meta != nil {
		channel = strings.ToLower(strings.TrimSpace(rel.Meta["channel"]))
	}
	if channel == "" {
		switch {
		case strings.Contains(version, ".dev") || strings.Contains(version, "-dev"):
			channel = "dev"
		case strings.Contains(version, ".beta") || strings.Contains(version, "-beta"):
			channel = "beta"
		default:
			channel = "stable"
		}
	}

	rel.Version = version
	rel.Arch = arch
	rel.Type = channel
	rel.Branch = dartBranch(version)
	rel.ID = fmt.Sprintf("dart-%s-%s", version, arch)
	if strings.TrimSpace(rel.ZipName) == "" {
		rel.ZipName = fmt.Sprintf("dartsdk-windows-%s-release.zip", arch)
	}
	if strings.TrimSpace(rel.URL) == "" {
		baseURL := strings.TrimRight(e.baseDownloadURL, "/")
		rel.URL = fmt.Sprintf("%s/channels/%s/release/%s/sdk/%s", baseURL, channel, version, rel.ZipName)
	}
	if rel.Meta == nil {
		rel.Meta = map[string]string{}
	}
	rel.Meta["channel"] = channel
	return nil
}

func parseSHA256SumBody(body []byte) (string, error) {
	for _, line := range strings.Split(string(body), "\n") {
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) == 0 {
			continue
		}
		digest := strings.TrimSpace(fields[0])
		if len(digest) == 64 {
			return strings.ToLower(digest), nil
		}
	}
	return "", fmt.Errorf("sha256sum payload does not contain a valid 64-hex digest")
}

func (e *Engine) resolveChecksum(rel *runtime.ReleaseInfo) (string, error) {
	if digest := strings.TrimSpace(rel.SHA256); digest != "" {
		if len(digest) != 64 {
			return "", fmt.Errorf("invalid inline SHA-256 digest for Dart %s", rel.Version)
		}
		return strings.ToLower(digest), nil
	}

	sumURL := strings.TrimSpace(rel.URL) + ".sha256sum"
	req, err := http.NewRequest("GET", sumURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", UserAgent)

	resp, err := e.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to fetch Dart checksum from %s: %w", sumURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to fetch Dart checksum from %s: HTTP %d", sumURL, resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read Dart checksum response: %w", err)
	}
	return parseSHA256SumBody(body)
}

func writeDartSidecar(targetDir string, rel *runtime.ReleaseInfo) error {
	channel := rel.Type
	if rel.Meta != nil && strings.TrimSpace(rel.Meta["channel"]) != "" {
		channel = rel.Meta["channel"]
	}
	sidecar := dartSidecar{
		Channel: channel,
		Arch:    rel.Arch,
	}
	raw, err := json.MarshalIndent(sidecar, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	sidecarPath := filepath.Join(targetDir, ".yawps-dart.json")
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

func cachedZipFilename(rel *runtime.ReleaseInfo) string {
	return rel.ID + ".zip"
}

func (e *Engine) Install(opts runtime.InstallOptions, onProgress platform.ProgressCallback) (*runtime.InstallResult, error) {
	if err := e.paths.EnsureEngineDirs("dart"); err != nil {
		return nil, err
	}

	rel := opts.Release
	if rel == nil {
		if onProgress != nil {
			onProgress(platform.ProgressInfo{
				Stage:   "resolving",
				Percent: 5,
				Message: fmt.Sprintf("Resolving Dart release '%s'...", opts.Query),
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

	targetDir := filepath.Join(e.paths.EngineVersionsDir("dart"), rel.ID)
	zipPath := filepath.Join(e.paths.EngineDownloadsDir("dart"), cachedZipFilename(rel))
	dartExe := filepath.Join(targetDir, "bin", "dart.exe")

	if fileExists(dartExe) {
		if opts.AutoSwitch {
			if _, err := e.Switch(rel.ID); err != nil {
				return nil, err
			}
		}
		if onProgress != nil {
			onProgress(platform.ProgressInfo{
				Stage:   "completed",
				Percent: 100,
				Message: fmt.Sprintf("Dart %s is already installed.", rel.Version),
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
			return nil, fmt.Errorf("failed to clean incomplete Dart installation: %w", err)
		}
	}

	if _, err := os.Stat(zipPath); os.IsNotExist(err) {
		if onProgress != nil {
			onProgress(platform.ProgressInfo{
				Stage:   "downloading",
				Percent: 0,
				Message: fmt.Sprintf("Downloading %s (%s)...", rel.ZipName, rel.Version),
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
	digest, err := e.resolveChecksum(rel)
	if err != nil {
		_ = os.Remove(zipPath)
		return nil, err
	}
	if err := platform.VerifySHA256(zipPath, digest); err != nil {
		_ = os.Remove(zipPath)
		return nil, err
	}

	if onProgress != nil {
		onProgress(platform.ProgressInfo{
			Stage:   "extracting",
			Percent: 95,
			Message: fmt.Sprintf("Extracting %s...", rel.ID),
		})
	}
	if err := platform.ExtractZip(zipPath, targetDir, platform.ExtractZipOptions{StripPrefix: "dart-sdk/"}); err != nil {
		_ = e.removeAll(targetDir)
		return nil, fmt.Errorf("extraction failed: %w", err)
	}
	if !fileExists(dartExe) {
		_ = e.removeAll(targetDir)
		return nil, fmt.Errorf("extraction failed: extracted archive is missing bin/dart.exe")
	}

	if onProgress != nil {
		onProgress(platform.ProgressInfo{
			Stage:   "configuring",
			Percent: 98,
			Message: "Writing Dart metadata...",
		})
	}
	if err := writeDartSidecar(targetDir, rel); err != nil {
		_ = e.removeAll(targetDir)
		return nil, fmt.Errorf("failed to write .yawps-dart.json: %w", err)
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
			Message: fmt.Sprintf("Dart %s (%s) installed successfully!", rel.Version, rel.Arch),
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
	if err := e.paths.EnsureEngineDirs("dart"); err != nil {
		return nil, err
	}
	downloadsDir := e.paths.EngineDownloadsDir("dart")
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
