package nodejs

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

type nodeSidecar struct {
	LTS      string `json:"lts"`
	NPM      string `json:"npm"`
	Modules  string `json:"modules"`
	Arch     string `json:"arch"`
	Date     string `json:"date"`
	Security bool   `json:"security"`
}

func (e *Engine) versionBaseURLs(version string) (string, string) {
	primary := strings.TrimRight(e.baseDownloadURL, "/") + "/v" + version + "/"
	fallback := strings.TrimRight(e.fallbackDownloadURL, "/") + "/v" + version + "/"
	return primary, fallback
}

func (e *Engine) normalizeNodeRelease(rel *runtime.ReleaseInfo) {
	if rel == nil {
		return
	}
	if rel.Version != "" {
		rel.Version = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(rel.Version)), "v")
	}
	if rel.Arch != "" {
		rel.Arch = normalizeNodeArch(rel.Arch)
	}
	if rel.Version == "" || rel.Arch == "" {
		id := strings.TrimSuffix(strings.TrimSpace(rel.ID), ".zip")
		if matches := nodeIDRegex.FindStringSubmatch(id); len(matches) > 1 {
			if rel.Version == "" {
				rel.Version = strings.ToLower(matches[1])
			}
			if rel.Arch == "" {
				rel.Arch = strings.ToLower(matches[2])
			}
		}
	}
	if rel.Arch == "" {
		rel.Arch = "x64"
	}
	if rel.ID == "" {
		rel.ID = fmt.Sprintf("node-v%s-win-%s", rel.Version, rel.Arch)
	}
	if rel.ZipName == "" {
		rel.ZipName = rel.ID + ".zip"
	}
	primary, fallback := e.versionBaseURLs(rel.Version)
	if rel.URL == "" {
		rel.URL = primary + rel.ZipName
	}
	if rel.ArchiveURL == "" {
		rel.ArchiveURL = fallback + rel.ZipName
	}
	if rel.Meta == nil {
		rel.Meta = map[string]string{}
	}
}

func (e *Engine) fetchText(primaryURL, fallbackURL string) ([]byte, error) {
	fetch := func(url string) ([]byte, error) {
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", UserAgent)
		resp, err := e.httpClient.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("HTTP %d from %s", resp.StatusCode, url)
		}
		return io.ReadAll(resp.Body)
	}

	body, primaryErr := fetch(primaryURL)
	if primaryErr == nil {
		return body, nil
	}
	if strings.TrimSpace(fallbackURL) == "" {
		return nil, primaryErr
	}
	fallbackBody, fallbackErr := fetch(fallbackURL)
	if fallbackErr != nil {
		return nil, fmt.Errorf("primary (%v) and fallback (%v) failed", primaryErr, fallbackErr)
	}
	return fallbackBody, nil
}

func parseSHASUMSForFile(body []byte, filename string) (string, error) {
	for _, line := range strings.Split(string(body), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		if strings.EqualFold(fields[1], filename) {
			digest := strings.TrimSpace(fields[0])
			if len(digest) != 64 {
				return "", fmt.Errorf("invalid SHA-256 entry for %s", filename)
			}
			return digest, nil
		}
	}
	return "", fmt.Errorf("SHASUMS256.txt does not contain an entry for %s", filename)
}

func (e *Engine) resolveChecksum(rel *runtime.ReleaseInfo) (string, error) {
	if digest := strings.TrimSpace(rel.SHA256); digest != "" {
		return digest, nil
	}
	primary, fallback := e.versionBaseURLs(rel.Version)
	body, err := e.fetchText(primary+"SHASUMS256.txt", fallback+"SHASUMS256.txt")
	if err != nil {
		return "", fmt.Errorf("failed to fetch SHASUMS256.txt for Node %s: %w", rel.Version, err)
	}
	return parseSHASUMSForFile(body, rel.ZipName)
}

func writeNodeSidecar(targetDir string, rel *runtime.ReleaseInfo) error {
	sidecar := nodeSidecar{
		LTS:      rel.Meta["lts"],
		NPM:      rel.Meta["npm"],
		Modules:  rel.Meta["modules"],
		Arch:     rel.Arch,
		Date:     rel.Meta["date"],
		Security: strings.EqualFold(strings.TrimSpace(rel.Meta["security"]), "true"),
	}
	raw, err := json.MarshalIndent(sidecar, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	sidecarPath := filepath.Join(targetDir, ".yawps-node.json")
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
	if err := e.paths.EnsureEngineDirs("node"); err != nil {
		return nil, err
	}

	rel := opts.Release
	if rel == nil {
		if onProgress != nil {
			onProgress(platform.ProgressInfo{
				Stage:   "resolving",
				Percent: 5,
				Message: fmt.Sprintf("Resolving Node.js release '%s'...", opts.Query),
			})
		}
		found, err := e.FindRelease(opts.Query, opts.Type, opts.Arch, queryIncludesPrerelease(opts.Query))
		if err != nil {
			return nil, err
		}
		rel = found
	}
	relCopy := *rel
	e.normalizeNodeRelease(&relCopy)
	rel = &relCopy

	targetDir := filepath.Join(e.paths.EngineVersionsDir("node"), rel.ID)
	zipPath := filepath.Join(e.paths.EngineDownloadsDir("node"), rel.ZipName)
	nodeExe := filepath.Join(targetDir, "node.exe")
	npmCLI := filepath.Join(targetDir, "node_modules", "npm", "bin", "npm-cli.js")

	nodeExists := fileExists(nodeExe)
	npmExists := fileExists(npmCLI)
	if nodeExists && npmExists {
		if opts.AutoSwitch {
			if _, err := e.Switch(rel.ID); err != nil {
				return nil, err
			}
		}
		if onProgress != nil {
			onProgress(platform.ProgressInfo{
				Stage:   "completed",
				Percent: 100,
				Message: fmt.Sprintf("Node.js %s is already installed.", rel.Version),
			})
		}
		return &runtime.InstallResult{
			TargetDir:        targetDir,
			AlreadyInstalled: true,
			Release:          rel,
		}, nil
	}

	// Remove a partial/incomplete version directory before extracting a fresh one.
	if _, err := os.Stat(targetDir); err == nil {
		if err := e.removeAll(targetDir); err != nil {
			return nil, fmt.Errorf("failed to clean incomplete Node installation: %w", err)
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
			URL:         rel.URL,
			FallbackURL: rel.ArchiveURL,
			TargetPath:  zipPath,
			UserAgent:   UserAgent,
			Client:      e.downloadClient,
			OnProgress:  onProgress,
		}); err != nil {
			return nil, err
		}
	}

	digest, err := e.resolveChecksum(rel)
	if err != nil {
		return nil, err
	}
	if onProgress != nil {
		onProgress(platform.ProgressInfo{
			Stage:   "verifying",
			Percent: 92,
			Message: "Verifying SHA-256 checksum...",
		})
	}
	if err := platform.VerifySHA256(zipPath, digest); err != nil {
		return nil, err
	}

	if onProgress != nil {
		onProgress(platform.ProgressInfo{
			Stage:   "extracting",
			Percent: 95,
			Message: fmt.Sprintf("Extracting %s...", rel.ID),
		})
	}
	if err := platform.ExtractZip(zipPath, targetDir, platform.ExtractZipOptions{StripPrefix: rel.ID + "/"}); err != nil {
		_ = e.removeAll(targetDir)
		return nil, fmt.Errorf("extraction failed: %w", err)
	}
	if !fileExists(nodeExe) || !fileExists(npmCLI) {
		_ = e.removeAll(targetDir)
		return nil, fmt.Errorf("extraction failed: extracted archive is missing node.exe or node_modules/npm/bin/npm-cli.js")
	}

	if onProgress != nil {
		onProgress(platform.ProgressInfo{
			Stage:   "configuring",
			Percent: 98,
			Message: "Writing Node.js metadata...",
		})
	}
	if err := writeNodeSidecar(targetDir, rel); err != nil {
		_ = e.removeAll(targetDir)
		return nil, fmt.Errorf("failed to write .yawps-node.json: %w", err)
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
			Message: fmt.Sprintf("Node.js %s (%s) installed successfully!", rel.Version, rel.Arch),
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
	if err := e.paths.EnsureEngineDirs("node"); err != nil {
		return nil, err
	}
	downloadsDir := e.paths.EngineDownloadsDir("node")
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
