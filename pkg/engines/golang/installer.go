package golang

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"yawps/pkg/platform"
	"yawps/pkg/runtime"
)

func (e *Engine) Install(opts runtime.InstallOptions, onProgress platform.ProgressCallback) (*runtime.InstallResult, error) {
	if err := e.paths.EnsureEngineDirs("go"); err != nil {
		return nil, err
	}

	rel := opts.Release
	if rel == nil {
		if onProgress != nil {
			onProgress(platform.ProgressInfo{
				Stage:   "resolving",
				Percent: 5,
				Message: fmt.Sprintf("Resolving Go release '%s'...", opts.Query),
			})
		}
		found, err := e.FindRelease(opts.Query, opts.Type, opts.Arch)
		if err != nil {
			return nil, err
		}
		rel = found
	}

	targetDir := filepath.Join(e.paths.EngineVersionsDir("go"), rel.ID)
	zipPath := filepath.Join(e.paths.EngineDownloadsDir("go"), rel.ZipName)
	goExe := filepath.Join(targetDir, "bin", "go.exe")

	if _, err := os.Stat(goExe); err == nil {
		if onProgress != nil {
			onProgress(platform.ProgressInfo{
				Stage:   "completed",
				Percent: 100,
				Message: fmt.Sprintf("Go %s is already installed.", rel.Version),
			})
		}
		return &runtime.InstallResult{
			TargetDir:        targetDir,
			AlreadyInstalled: true,
			Release:          rel,
		}, nil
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
			UserAgent:   "YAWPS/0.2.0",
			Client:      e.downloadClient,
			OnProgress:  onProgress,
		}); err != nil {
			return nil, err
		}
	}

	if rel.SHA256 != "" {
		if onProgress != nil {
			onProgress(platform.ProgressInfo{
				Stage:   "verifying",
				Percent: 92,
				Message: "Verifying checksum...",
			})
		}
		if err := platform.VerifySHA256(zipPath, rel.SHA256); err != nil {
			return nil, err
		}
	}

	if onProgress != nil {
		onProgress(platform.ProgressInfo{
			Stage:   "extracting",
			Percent: 95,
			Message: fmt.Sprintf("Extracting to %s...", rel.ID),
		})
	}
	if err := platform.ExtractZip(zipPath, targetDir, platform.ExtractZipOptions{StripPrefix: "go/"}); err != nil {
		_ = os.RemoveAll(targetDir)
		return nil, fmt.Errorf("extraction failed: %w", err)
	}
	if _, err := os.Stat(goExe); err != nil {
		_ = os.RemoveAll(targetDir)
		return nil, fmt.Errorf("extraction failed: extracted archive missing bin/go.exe")
	}

	if opts.AutoSwitch {
		if onProgress != nil {
			onProgress(platform.ProgressInfo{
				Stage:   "configuring",
				Percent: 98,
				Message: "Wiring Go junction, PATH, and GOROOT...",
			})
		}
		if _, err := e.Switch(rel.ID); err != nil {
			return nil, err
		}
	}

	if onProgress != nil {
		onProgress(platform.ProgressInfo{
			Stage:   "completed",
			Percent: 100,
			Message: fmt.Sprintf("Go %s (%s) installed successfully!", rel.Version, rel.Arch),
		})
	}

	return &runtime.InstallResult{
		TargetDir:        targetDir,
		AlreadyInstalled: false,
		Release:          rel,
	}, nil
}

func (e *Engine) CleanCache(versionFilter string) ([]string, error) {
	if err := e.paths.EnsureEngineDirs("go"); err != nil {
		return nil, err
	}
	dDir := e.paths.EngineDownloadsDir("go")
	entries, err := os.ReadDir(dDir)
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
		if filter != "" && !strings.Contains(strings.ToLower(name), filter) {
			continue
		}
		fullPath := filepath.Join(dDir, name)
		if err := os.Remove(fullPath); err == nil {
			deleted = append(deleted, fullPath)
		}
	}
	return deleted, nil
}
