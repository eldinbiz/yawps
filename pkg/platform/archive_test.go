package platform

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func buildTestZip(t *testing.T, zipPath string, entries map[string]string) {
	t.Helper()
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	zw := zip.NewWriter(f)
	for name, content := range entries {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestDownloadFileWithProgressFallbackAndAtomicPart(t *testing.T) {
	payload := "php-archive-bytes"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/primary.zip":
			w.WriteHeader(http.StatusNotFound)
		case "/archives/primary.zip":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(payload))
		default:
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer srv.Close()

	tmp := t.TempDir()
	target := filepath.Join(tmp, "downloads", "php.zip")

	var events []ProgressInfo
	err := DownloadFileWithProgress(DownloadOptions{
		URL:         srv.URL + "/primary.zip",
		FallbackURL: srv.URL + "/archives/primary.zip",
		TargetPath:  target,
		Client:      srv.Client(),
		OnProgress: func(p ProgressInfo) {
			events = append(events, p)
		},
	})
	if err != nil {
		t.Fatalf("expected fallback download to succeed, got %v", err)
	}

	got, err := os.ReadFile(target)
	if err != nil || string(got) != payload {
		t.Fatalf("downloaded file mismatch: got=%q err=%v", string(got), err)
	}
	if _, err := os.Stat(target + ".part"); !os.IsNotExist(err) {
		t.Fatalf("expected .part temp file removed after atomic rename")
	}
	if len(events) == 0 {
		t.Fatal("expected at least one download progress event")
	}

	// Both primary and fallback failing must fail without creating target or leaving .part
	failTarget := filepath.Join(tmp, "downloads", "fail.zip")
	err = DownloadFileWithProgress(DownloadOptions{
		URL:         srv.URL + "/missing1.zip",
		FallbackURL: srv.URL + "/missing2.zip",
		TargetPath:  failTarget,
		Client:      srv.Client(),
	})
	if err == nil {
		t.Fatal("expected error when both primary and fallback return non-200")
	}
	if _, statErr := os.Stat(failTarget); !os.IsNotExist(statErr) {
		t.Fatal("expected failed download not to leave target file")
	}
	if _, statErr := os.Stat(failTarget + ".part"); !os.IsNotExist(statErr) {
		t.Fatal("expected failed download not to leave .part file")
	}
}

func TestVerifySHA256Cases(t *testing.T) {
	tmp := t.TempDir()
	filePath := filepath.Join(tmp, "sample.zip")
	content := []byte("hello yawps")
	if err := os.WriteFile(filePath, content, 0644); err != nil {
		t.Fatal(err)
	}

	sum := sha256.Sum256(content)
	goodHex := hex.EncodeToString(sum[:])

	if err := VerifySHA256(filePath, strings.ToUpper(goodHex)); err != nil {
		t.Fatalf("expected valid checksum to pass, got %v", err)
	}
	if err := VerifySHA256(filePath, ""); err != nil {
		t.Fatalf("expected empty checksum to skip cleanly, got %v", err)
	}

	// Missing file must return read error (not silently succeed)
	if err := VerifySHA256(filepath.Join(tmp, "missing.zip"), goodHex); err == nil {
		t.Fatal("expected read error when archive does not exist")
	}

	// Mismatch must delete file and fail
	if err := VerifySHA256(filePath, "0000000000000000000000000000000000000000000000000000000000000000"); err == nil {
		t.Fatal("expected checksum mismatch error")
	}
	if _, err := os.Stat(filePath); !os.IsNotExist(err) {
		t.Fatal("expected mismatched archive to be deleted")
	}
}

func TestExtractZipNuGetStripPrefixAndZipSlip(t *testing.T) {
	tmp := t.TempDir()
	nupkg := filepath.Join(tmp, "python.3.13.1.nupkg")

	buildTestZip(t, nupkg, map[string]string{
		"[Content_Types].xml":  "<xml/>",
		"_rels/.rels":          "<rels/>",
		"package/meta.nuspec":  "<package/>",
		"tools/python.exe":     "py-exe",
		"tools/Scripts/pip.exe": "pip-exe",
		"tools/../../evil.txt": "pwned",
		"../../outside.txt":    "pwned2",
	})

	dest := filepath.Join(tmp, "extracted")
	if err := ExtractZip(nupkg, dest, ExtractZipOptions{StripPrefix: "tools/"}); err != nil {
		t.Fatalf("ExtractZip failed: %v", err)
	}

	pyBytes, err := os.ReadFile(filepath.Join(dest, "python.exe"))
	if err != nil || string(pyBytes) != "py-exe" {
		t.Fatalf("expected stripped tools/python.exe, got %q err=%v", string(pyBytes), err)
	}
	pipBytes, err := os.ReadFile(filepath.Join(dest, "Scripts", "pip.exe"))
	if err != nil || string(pipBytes) != "pip-exe" {
		t.Fatalf("expected stripped tools/Scripts/pip.exe, got %q err=%v", string(pipBytes), err)
	}

	// Non-tools metadata and traversal paths must not be extracted
	for _, unexpected := range []string{
		filepath.Join(dest, "[Content_Types].xml"),
		filepath.Join(dest, "package", "meta.nuspec"),
		filepath.Join(tmp, "evil.txt"),
		filepath.Join(tmp, "outside.txt"),
	} {
		if _, err := os.Stat(unexpected); !os.IsNotExist(err) {
			t.Fatalf("unexpected file extracted at %q", unexpected)
		}
	}
}
