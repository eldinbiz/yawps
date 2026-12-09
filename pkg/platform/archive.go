package platform

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type ProgressInfo struct {
	Stage         string `json:"stage"`
	Percent       int    `json:"percent"`
	Message       string `json:"message"`
	ReceivedBytes int64  `json:"receivedBytes"`
	TotalBytes    int64  `json:"totalBytes"`
}

type ProgressCallback func(p ProgressInfo)

type DownloadOptions struct {
	URL         string
	FallbackURL string
	TargetPath  string
	UserAgent   string
	Timeout     time.Duration
	Client      *http.Client
	OnProgress  ProgressCallback
}

type ExtractZipOptions struct {
	StripPrefix string
}

func doGetOK(client *http.Client, url, userAgent string) (*http.Response, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	if userAgent == "" {
		userAgent = "YAWPS/0.2.0"
	}
	req.Header.Set("User-Agent", userAgent)

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("HTTP %d from %s", resp.StatusCode, url)
	}
	return resp, nil
}

// DownloadFileWithProgress downloads opts.URL (with optional FallbackURL) atomically via a .part temp file.
func DownloadFileWithProgress(opts DownloadOptions) error {
	if strings.TrimSpace(opts.URL) == "" {
		return fmt.Errorf("download URL is empty")
	}
	if strings.TrimSpace(opts.TargetPath) == "" {
		return fmt.Errorf("target path is empty")
	}

	client := opts.Client
	if client == nil {
		timeout := opts.Timeout
		if timeout <= 0 {
			timeout = 30 * time.Minute
		}
		client = &http.Client{Timeout: timeout}
	}

	resp, primaryErr := doGetOK(client, opts.URL, opts.UserAgent)
	if primaryErr != nil {
		if strings.TrimSpace(opts.FallbackURL) == "" {
			return fmt.Errorf("download failed: %w", primaryErr)
		}
		fbResp, fbErr := doGetOK(client, opts.FallbackURL, opts.UserAgent)
		if fbErr != nil {
			return fmt.Errorf("download failed from primary (%v) and fallback (%v)", primaryErr, fbErr)
		}
		resp = fbResp
	}
	defer resp.Body.Close()

	if err := os.MkdirAll(filepath.Dir(opts.TargetPath), 0755); err != nil {
		return err
	}

	partPath := opts.TargetPath + ".part"
	_ = os.Remove(partPath)

	out, err := os.Create(partPath)
	if err != nil {
		return err
	}

	cleanupPart := true
	defer func() {
		if out != nil {
			_ = out.Close()
		}
		if cleanupPart {
			_ = os.Remove(partPath)
		}
	}()

	totalSize := resp.ContentLength
	buf := make([]byte, 64*1024)
	var downloaded int64
	lastUpdate := time.Now()

	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if _, wErr := out.Write(buf[:n]); wErr != nil {
				return wErr
			}
			downloaded += int64(n)

			if time.Since(lastUpdate) > 100*time.Millisecond || readErr != nil {
				percent := 0
				if totalSize > 0 {
					percent = int((downloaded * 90) / totalSize)
				}
				mbDownloaded := float64(downloaded) / (1024 * 1024)
				mbTotal := float64(totalSize) / (1024 * 1024)
				msg := fmt.Sprintf("Downloading... %.1f MB (%d%%)", mbDownloaded, percent)
				if totalSize > 0 {
					msg = fmt.Sprintf("Downloading... %.1f MB / %.1f MB (%d%%)", mbDownloaded, mbTotal, percent)
				}
				if opts.OnProgress != nil {
					opts.OnProgress(ProgressInfo{
						Stage:         "downloading",
						Percent:       percent,
						Message:       msg,
						ReceivedBytes: downloaded,
						TotalBytes:    totalSize,
					})
				}
				lastUpdate = time.Now()
			}
		}
		if readErr != nil {
			if readErr == io.EOF {
				break
			}
			return readErr
		}
	}

	if err := out.Close(); err != nil {
		out = nil
		return err
	}
	out = nil

	_ = os.Remove(opts.TargetPath)
	if err := os.Rename(partPath, opts.TargetPath); err != nil {
		return err
	}
	cleanupPart = false
	return nil
}

// ComputeSHA256 computes the lowercase hex SHA256 digest of filePath.
func ComputeSHA256(filePath string) (string, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(hasher.Sum(nil)), nil
}

// VerifySHA256 verifies filePath against expectedSHA256, propagating I/O errors and removing corrupt archives on mismatch.
func VerifySHA256(filePath, expectedSHA256 string) error {
	expected := strings.TrimSpace(expectedSHA256)
	if expected == "" {
		return nil
	}

	hash, err := ComputeSHA256(filePath)
	if err != nil {
		return fmt.Errorf("failed to compute SHA256 for %s: %w", filepath.Base(filePath), err)
	}
	if !strings.EqualFold(hash, expected) {
		_ = os.Remove(filePath)
		return fmt.Errorf("checksum mismatch for %s (got %s, want %s)", filepath.Base(filePath), hash, expected)
	}
	return nil
}

// ExtractZip extracts a .zip or .nupkg archive safely against zip-slip traversal with optional StripPrefix.
func ExtractZip(srcZip, destDir string, opts ExtractZipOptions) error {
	r, err := zip.OpenReader(srcZip)
	if err != nil {
		return err
	}
	defer r.Close()

	cleanDest := filepath.Clean(destDir)
	if err := os.MkdirAll(cleanDest, 0755); err != nil {
		return err
	}

	prefix := strings.TrimLeft(strings.ReplaceAll(strings.TrimSpace(opts.StripPrefix), "\\", "/"), "/")
	if prefix != "" && !strings.HasSuffix(prefix, "/") {
		prefix += "/"
	}

	for _, f := range r.File {
		entryName := strings.TrimLeft(strings.ReplaceAll(f.Name, "\\", "/"), "/")
		if prefix != "" {
			if !strings.HasPrefix(strings.ToLower(entryName), strings.ToLower(prefix)) {
				continue
			}
			entryName = entryName[len(prefix):]
		}
		if entryName == "" || entryName == "." {
			continue
		}

		fPath := filepath.Clean(filepath.Join(cleanDest, filepath.FromSlash(entryName)))
		if fPath != cleanDest && !strings.HasPrefix(fPath, cleanDest+string(os.PathSeparator)) {
			// Skip zip-slip traversal entries
			continue
		}

		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(fPath, 0755); err != nil {
				return err
			}
			continue
		}

		if err := os.MkdirAll(filepath.Dir(fPath), 0755); err != nil {
			return err
		}

		mode := f.Mode()
		if mode == 0 {
			mode = 0644
		} else {
			mode = mode | 0600
		}

		outFile, err := os.OpenFile(fPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, mode)
		if err != nil {
			return err
		}

		rc, err := f.Open()
		if err != nil {
			outFile.Close()
			return err
		}

		_, copyErr := io.Copy(outFile, rc)
		closeOutErr := outFile.Close()
		closeRcErr := rc.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeOutErr != nil {
			return closeOutErr
		}
		if closeRcErr != nil {
			return closeRcErr
		}
	}

	return nil
}
