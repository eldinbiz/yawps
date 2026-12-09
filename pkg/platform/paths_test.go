package platform

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveBaseDirPrecedence(t *testing.T) {
	home := filepath.Join(string(filepath.Separator), "home", "dev")
	yawpsDir := filepath.Join(home, ".yawps")
	winPhpDir := filepath.Join(home, ".win-php")

	// 1. YAWPS_HOME wins over WIN_PHP_HOME and existing directories
	got := ResolveBaseDir(func(k string) string {
		switch k {
		case "YAWPS_HOME":
			return filepath.Join(home, "custom-yawps") + string(filepath.Separator)
		case "WIN_PHP_HOME":
			return filepath.Join(home, "custom-winphp")
		}
		return ""
	}, home, func(string) bool { return true })
	if want := filepath.Join(home, "custom-yawps"); got != want {
		t.Fatalf("YAWPS_HOME precedence: got %q, want %q", got, want)
	}

	// 2. WIN_PHP_HOME wins when YAWPS_HOME is unset
	got = ResolveBaseDir(func(k string) string {
		if k == "WIN_PHP_HOME" {
			return filepath.Join(home, "custom-winphp")
		}
		return ""
	}, home, func(string) bool { return true })
	if want := filepath.Join(home, "custom-winphp"); got != want {
		t.Fatalf("WIN_PHP_HOME precedence: got %q, want %q", got, want)
	}

	// 3. Legacy .win-php fallback when .win-php exists and .yawps does not
	got = ResolveBaseDir(func(string) string { return "" }, home, func(p string) bool {
		return p == winPhpDir
	})
	if got != winPhpDir {
		t.Fatalf("legacy .win-php fallback: got %q, want %q", got, winPhpDir)
	}

	// 4. Default .yawps wins when both exist or neither exists
	got = ResolveBaseDir(func(string) string { return "" }, home, func(p string) bool {
		return p == winPhpDir || p == yawpsDir
	})
	if got != yawpsDir {
		t.Fatalf("default .yawps with both existing: got %q, want %q", got, yawpsDir)
	}

	got = ResolveBaseDir(func(string) string { return "" }, home, func(string) bool { return false })
	if got != yawpsDir {
		t.Fatalf("default .yawps when neither exists: got %q, want %q", got, yawpsDir)
	}
}

func TestPathsHelpersAndEnsureDirs(t *testing.T) {
	tmp := t.TempDir()
	p := NewPaths(tmp)

	if err := p.EnsureEngineDirs("php"); err != nil {
		t.Fatalf("EnsureEngineDirs failed: %v", err)
	}
	if err := p.EnsureToolDirs("composer"); err != nil {
		t.Fatalf("EnsureToolDirs failed: %v", err)
	}

	for _, dir := range []string{
		p.EngineVersionsDir("php"),
		p.EngineDownloadsDir("php"),
		p.ToolBinDir("composer"),
	} {
		fi, err := os.Stat(dir)
		if err != nil || !fi.IsDir() {
			t.Fatalf("expected directory %q to exist, err=%v", dir, err)
		}
	}

	// Engine current link must NOT be pre-created as a real directory
	if _, err := os.Lstat(p.EngineCurrentLink("php")); !os.IsNotExist(err) {
		t.Fatalf("expected EngineCurrentLink to not exist before switch, err=%v", err)
	}
}

func TestClassifyWindowsVersion(t *testing.T) {
	cases := []struct {
		major, minor, build uint32
		wantSupported       bool
		wantOS              string
	}{
		{10, 0, 19045, true, "Windows 10"},
		{10, 0, 22000, true, "Windows 11"},
		{10, 0, 22631, true, "Windows 11"},
		{6, 3, 9600, false, "Windows 8.1"},
		{6, 1, 7601, false, "Windows 7"},
		{5, 1, 2600, false, "Windows XP or older"},
	}

	for _, tc := range cases {
		info := ClassifyWindowsVersion(tc.major, tc.minor, tc.build)
		if info.IsSupported != tc.wantSupported || info.OSName != tc.wantOS || !info.IsWindows {
			t.Fatalf("ClassifyWindowsVersion(%d,%d,%d) = %+v, want supported=%v os=%q", tc.major, tc.minor, tc.build, info, tc.wantSupported, tc.wantOS)
		}
	}
}
