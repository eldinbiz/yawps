package php

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"yawps/pkg/platform"
	"yawps/pkg/runtime"
)

var starterWebExtensions = []string{
	"curl",
	"fileinfo",
	"mbstring",
	"openssl",
	"pdo_mysql",
	"pdo_sqlite",
	"sqlite3",
	"zip",
}

// ConfigureDefaultPhpIni initializes php.ini from php.ini-development (or production) with web defaults.
func ConfigureDefaultPhpIni(versionDir string) error {
	iniPath := filepath.Join(versionDir, "php.ini")
	if _, err := os.Stat(iniPath); err == nil {
		return nil
	}

	sourcePath := filepath.Join(versionDir, "php.ini-development")
	if _, err := os.Stat(sourcePath); os.IsNotExist(err) {
		sourcePath = filepath.Join(versionDir, "php.ini-production")
	}
	if _, err := os.Stat(sourcePath); os.IsNotExist(err) {
		return nil
	}

	contentBytes, err := os.ReadFile(sourcePath)
	if err != nil {
		return err
	}
	content := string(contentBytes)

	extDirRegex := regexp.MustCompile(`(?mi)^;\s*extension_dir\s*=\s*"ext"`)
	if extDirRegex.MatchString(content) {
		content = extDirRegex.ReplaceAllString(content, `extension_dir = "ext"`)
	} else if !regexp.MustCompile(`(?mi)^\s*extension_dir\s*=`).MatchString(content) {
		content += "\r\nextension_dir = \"ext\"\r\n"
	}

	if err := os.WriteFile(iniPath, []byte(content), 0644); err != nil {
		return err
	}

	// Set default date.timezone = UTC and enable starter web stack extensions
	updated, err := updateDirectivesInFile(iniPath, map[string]string{
		"date.timezone": "UTC",
	})
	if err != nil {
		return err
	}
	_ = updated

	for _, extID := range starterWebExtensions {
		if err := setExtensionInFile(iniPath, extID, true); err != nil {
			return err
		}
	}

	return nil
}

func (e *Engine) Install(opts runtime.InstallOptions, onProgress platform.ProgressCallback) (*runtime.InstallResult, error) {
	if err := e.paths.EnsureEngineDirs("php"); err != nil {
		return nil, err
	}

	rel := opts.Release
	if rel == nil {
		if onProgress != nil {
			onProgress(platform.ProgressInfo{
				Stage:   "resolving",
				Percent: 5,
				Message: fmt.Sprintf("Resolving PHP release '%s'...", opts.Query),
			})
		}
		found, err := e.FindRelease(opts.Query, opts.Type, opts.Arch)
		if err != nil {
			return nil, err
		}
		rel = found
	}

	targetDir := filepath.Join(e.paths.EngineVersionsDir("php"), rel.ID)
	zipPath := filepath.Join(e.paths.EngineDownloadsDir("php"), rel.ZipName)
	phpExe := filepath.Join(targetDir, "php.exe")

	if _, err := os.Stat(phpExe); err == nil {
		if onProgress != nil {
			onProgress(platform.ProgressInfo{
				Stage:   "completed",
				Percent: 100,
				Message: fmt.Sprintf("PHP %s is already installed.", rel.Version),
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
			Client:      e.httpClient,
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
	if err := platform.ExtractZip(zipPath, targetDir, platform.ExtractZipOptions{}); err != nil {
		return nil, fmt.Errorf("extraction failed: %w", err)
	}

	if onProgress != nil {
		onProgress(platform.ProgressInfo{
			Stage:   "configuring",
			Percent: 98,
			Message: "Bootstrapping default php.ini configuration...",
		})
	}
	if err := ConfigureDefaultPhpIni(targetDir); err != nil {
		return nil, fmt.Errorf("failed to bootstrap php.ini: %w", err)
	}

	if opts.AutoSwitch {
		if _, err := e.Switch(rel.ID); err != nil {
			return nil, err
		}
	}

	if onProgress != nil {
		onProgress(platform.ProgressInfo{
			Stage:   "completed",
			Percent: 100,
			Message: fmt.Sprintf("PHP %s (%s) installed successfully!", rel.Version, strings.ToUpper(rel.Type)),
		})
	}

	return &runtime.InstallResult{
		TargetDir:        targetDir,
		AlreadyInstalled: false,
		Release:          rel,
	}, nil
}

func (e *Engine) CleanCache(versionFilter string) ([]string, error) {
	if err := e.paths.EnsureEngineDirs("php"); err != nil {
		return nil, err
	}
	dDir := e.paths.EngineDownloadsDir("php")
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
