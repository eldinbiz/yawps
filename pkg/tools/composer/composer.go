package composer

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"yawps/pkg/platform"
	"yawps/pkg/runtime"
)

type ComposerStatus struct {
	Installed           bool   `json:"installed"`
	Version             string `json:"version"`
	ReleaseDate         string `json:"releaseDate"`
	Location            string `json:"location"`
	PharPath            string `json:"pharPath"`
	IsYawpsManaged      bool   `json:"isYawpsManaged"`
	LatestVersion       string `json:"latestVersion"`
	IsUpToDate          bool   `json:"isUpToDate"`
	ActivePhp           string `json:"activePhp"`
	ActivePhpPath       string `json:"activePhpPath"`
	DependencySatisfied bool   `json:"dependencySatisfied"`
	DependencyMessage   string `json:"dependencyMessage"`
	ComposerHome        string `json:"composerHome"`
	GlobalBinDir        string `json:"globalBinDir"`
	IsBinInPath         bool   `json:"isBinInPath"`
	IsGlobalBinInPath   bool   `json:"isGlobalBinInPath"`
	PackagesCount       int    `json:"packagesCount"`
}

type ComposerGlobalPackage struct {
	Name        string   `json:"name"`
	Version     string   `json:"version"`
	Constraint  string   `json:"constraint"`
	Description string   `json:"description"`
	Homepage    string   `json:"homepage"`
	License     []string `json:"license"`
	Binaries    []string `json:"binaries"`
	Time        string   `json:"time"`
	IsOutdated  bool     `json:"isOutdated"`
	Latest      string   `json:"latest"`
}

type ComposerOperationResult struct {
	Success bool   `json:"success"`
	Output  string `json:"output"`
	Error   string `json:"error,omitempty"`
}

type ComposerUninstallOptions struct {
	RemoveBin               bool `json:"removeBin"`
	RemoveFromPath          bool `json:"removeFromPath"`
	CleanCache              bool `json:"cleanCache"`
	PurgePackages           bool `json:"purgePackages"`
	RemoveGlobalBinFromPath bool `json:"removeGlobalBinFromPath"`
}

type ComposerUninstallResult struct {
	Success              bool     `json:"success"`
	ExecutablesDeleted   bool     `json:"executablesDeleted"`
	PathCleaned          bool     `json:"pathCleaned"`
	CacheDeleted         bool     `json:"cacheDeleted"`
	PackagesPurged       bool     `json:"packagesPurged"`
	GlobalBinPathRemoved bool     `json:"globalBinPathRemoved"`
	DeletedPaths         []string `json:"deletedPaths"`
	Message              string   `json:"message"`
}

var (
	ansiRegex            = regexp.MustCompile("\x1b\\[[0-9;]*[a-zA-Z]")
	composerVersionRegex = regexp.MustCompile(`(?i)Composer (?:version )?([0-9]+\.[0-9]+(?:\.[0-9]+)?(?:-[a-zA-Z0-9.]+)?)(?: \(([^\)]+)\))?(?: ([0-9]{4}-[0-9]{2}-[0-9]{2}))?`)
)

type composerVersionCache struct {
	valid           bool
	pharPath        string
	size            int64
	modTimeUnixNano int64
	phpExe          string
	version         string
	releaseDate     string
}

// Tool implements runtime.Tool for Composer under <baseDir>/tools/composer/bin/.
type Tool struct {
	registry        *runtime.Registry
	paths           *platform.Paths
	env             *platform.EnvManager
	versionsURL     string
	downloadBaseURL string
	metaClient      *http.Client
	downloadClient  *http.Client
	getenv          func(string) string
	lookPath        func(string) (string, error)
	makeCmd         func(name string, args ...string) *exec.Cmd
	versionCacheMu  sync.Mutex
	versionCache    composerVersionCache
}

var _ runtime.Tool = (*Tool)(nil)

func NewTool(reg *runtime.Registry) *Tool {
	var paths *platform.Paths
	var env *platform.EnvManager
	if reg != nil {
		paths = reg.Paths()
		env = reg.Env()
	} else {
		paths = platform.DefaultPaths()
		env = platform.DefaultEnvManager()
	}

	dialer := &net.Dialer{
		Timeout:   3 * time.Second,
		KeepAlive: 30 * time.Second,
	}
	ipv4Transport := &http.Transport{
		DialContext: func(ctx context.Context, _, addr string) (net.Conn, error) {
			return dialer.DialContext(ctx, "tcp4", addr)
		},
		TLSNextProto:          make(map[string]func(authority string, c *tls.Conn) http.RoundTripper),
		ResponseHeaderTimeout: 3 * time.Second,
	}

	return &Tool{
		registry:        reg,
		paths:           paths,
		env:             env,
		versionsURL:     "https://getcomposer.org/versions",
		downloadBaseURL: "https://getcomposer.org",
		metaClient:      &http.Client{Transport: ipv4Transport, Timeout: 4 * time.Second},
		downloadClient:  &http.Client{Timeout: 3 * time.Minute},
		getenv:          os.Getenv,
		lookPath:        exec.LookPath,
		makeCmd:         exec.Command,
	}
}

// SetTestSeams overrides URLs, HTTP clients, env lookup, PATH lookup, and exec factory for unit tests.
func (t *Tool) SetTestSeams(
	versionsURL string,
	downloadBaseURL string,
	client *http.Client,
	getenv func(string) string,
	lookPath func(string) (string, error),
	makeCmd func(name string, args ...string) *exec.Cmd,
) {
	if versionsURL != "" {
		t.versionsURL = versionsURL
	}
	if downloadBaseURL != "" {
		t.downloadBaseURL = downloadBaseURL
	}
	if client != nil {
		t.metaClient = client
		t.downloadClient = client
	}
	if getenv != nil {
		t.getenv = getenv
	}
	if lookPath != nil {
		t.lookPath = lookPath
	}
	if makeCmd != nil {
		t.makeCmd = makeCmd
	}
}

func (t *Tool) ID() string              { return "composer" }
func (t *Tool) DisplayName() string     { return "Composer" }
func (t *Tool) DependsOnEngine() string { return "php" }

func (t *Tool) BinDir() string {
	return t.paths.ToolBinDir("composer")
}

func (t *Tool) GetComposerHome() string {
	if custom := strings.TrimSpace(t.getenv("COMPOSER_HOME")); custom != "" {
		return filepath.Clean(custom)
	}

	userProfile := strings.TrimSpace(t.getenv("USERPROFILE"))
	if userProfile == "" {
		userProfile, _ = os.UserHomeDir()
	}

	dotComposer := filepath.Join(userProfile, ".composer")
	if fi, err := os.Stat(dotComposer); err == nil && fi.IsDir() {
		return dotComposer
	}

	appData := strings.TrimSpace(t.getenv("APPDATA"))
	if appData != "" {
		appdataComposer := filepath.Join(appData, "Composer")
		if fi, err := os.Stat(appdataComposer); err == nil && fi.IsDir() {
			return appdataComposer
		}
	}

	return dotComposer
}

func (t *Tool) GetGlobalBinDir() string {
	return filepath.Join(t.GetComposerHome(), "vendor", "bin")
}

func (t *Tool) FindExecutable() (composerBat string, composerPhar string, isYawpsManaged bool) {
	yawpsBin := t.BinDir()
	yawpsPhar := filepath.Join(yawpsBin, "composer.phar")
	yawpsBat := filepath.Join(yawpsBin, "composer.bat")

	if _, err := os.Stat(yawpsPhar); err == nil {
		composerPhar = yawpsPhar
		if _, err := os.Stat(yawpsBat); err == nil {
			composerBat = yawpsBat
		}
		return composerBat, composerPhar, true
	}

	if path, err := t.lookPath("composer.bat"); err == nil {
		composerBat = path
		pharCand := filepath.Join(filepath.Dir(path), "composer.phar")
		if _, err := os.Stat(pharCand); err == nil {
			composerPhar = pharCand
		}
		return composerBat, composerPhar, false
	}

	if path, err := t.lookPath("composer"); err == nil {
		composerBat = path
		pharCand := filepath.Join(filepath.Dir(path), "composer.phar")
		if _, err := os.Stat(pharCand); err == nil {
			composerPhar = pharCand
		}
		return composerBat, composerPhar, false
	}

	candidates := []string{
		`C:\ProgramData\ComposerSetup\bin\composer.bat`,
		filepath.Join(t.getenv("APPDATA"), "Composer", "vendor", "bin", "composer.bat"),
		filepath.Join(t.getenv("USERPROFILE"), "scoop", "shims", "composer.exe"),
		`C:\ProgramData\chocolatey\bin\composer.bat`,
	}
	for _, cand := range candidates {
		if strings.TrimSpace(cand) == "" {
			continue
		}
		if fi, err := os.Stat(cand); err == nil && !fi.IsDir() {
			composerBat = cand
			pharCand := filepath.Join(filepath.Dir(cand), "composer.phar")
			if _, err := os.Stat(pharCand); err == nil {
				composerPhar = pharCand
			}
			return composerBat, composerPhar, false
		}
	}

	return "", "", false
}

func (t *Tool) FetchLatestVersion() (string, string, error) {
	req, err := http.NewRequest("GET", t.versionsURL, nil)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("User-Agent", "YAWPS/0.2.0")

	resp, err := t.metaClient.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("HTTP error %d", resp.StatusCode)
	}

	var data struct {
		Stable []struct {
			Version string `json:"version"`
			Path    string `json:"path"`
		} `json:"stable"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return "", "", err
	}
	if len(data.Stable) > 0 {
		return data.Stable[0].Version, data.Stable[0].Path, nil
	}
	return "", "", fmt.Errorf("no stable releases found")
}

func compareSemver(v1, v2 string) int {
	clean := func(v string) []int {
		v = strings.TrimPrefix(strings.TrimSpace(v), "v")
		parts := strings.Split(v, "-")[0]
		nums := []int{}
		for _, seg := range strings.Split(parts, ".") {
			n, _ := strconv.Atoi(seg)
			nums = append(nums, n)
		}
		for len(nums) < 3 {
			nums = append(nums, 0)
		}
		return nums
	}

	nums1 := clean(v1)
	nums2 := clean(v2)
	for i := 0; i < len(nums1) && i < len(nums2); i++ {
		if nums1[i] > nums2[i] {
			return 1
		}
		if nums1[i] < nums2[i] {
			return -1
		}
	}
	return 0
}

func (t *Tool) phpDependency() (bool, *runtime.VersionInfo, string) {
	if t.registry == nil {
		return false, nil, "Workspace registry not configured."
	}
	return t.registry.CheckDependency("php")
}

func (t *Tool) newCmd(name string, args ...string) *exec.Cmd {
	cmd := t.makeCmd(name, args...)
	platform.ConfigureHiddenCmd(cmd)
	return cmd
}

func (t *Tool) buildVersionCmd(cur *runtime.VersionInfo, composerBat, composerPhar string) *exec.Cmd {
	if cur != nil && cur.ExecutablePath != "" && composerPhar != "" {
		return t.newCmd(cur.ExecutablePath, composerPhar, "--version", "--no-ansi")
	}
	if composerBat != "" {
		return t.newCmd("cmd.exe", "/c", composerBat, "--version", "--no-ansi")
	}
	return nil
}

func (t *Tool) invalidateVersionCache() {
	t.versionCacheMu.Lock()
	t.versionCache = composerVersionCache{}
	t.versionCacheMu.Unlock()
}

func (t *Tool) detectInstalledVersion(cur *runtime.VersionInfo, composerBat, composerPhar string) (string, string) {
	activePhpExe := ""
	if cur != nil && strings.TrimSpace(cur.ExecutablePath) != "" {
		activePhpExe = filepath.Clean(cur.ExecutablePath)
	}

	cacheable := false
	cleanPhar := ""
	var pharSize int64
	var pharMtime int64

	if composerPhar != "" {
		if fi, err := os.Stat(composerPhar); err == nil && !fi.IsDir() {
			cacheable = true
			cleanPhar = filepath.Clean(composerPhar)
			pharSize = fi.Size()
			pharMtime = fi.ModTime().UnixNano()
		}
	}

	if cacheable {
		t.versionCacheMu.Lock()
		c := t.versionCache
		if c.valid &&
			c.pharPath == cleanPhar &&
			c.size == pharSize &&
			c.modTimeUnixNano == pharMtime &&
			c.phpExe == activePhpExe &&
			c.version != "" {
			t.versionCacheMu.Unlock()
			return c.version, c.releaseDate
		}
		t.versionCacheMu.Unlock()
	}

	cmd := t.buildVersionCmd(cur, composerBat, composerPhar)
	if cmd == nil {
		return "", ""
	}

	phpLink := t.paths.EngineCurrentLink("php")
	cmd.Env = append(os.Environ(), "PATH="+phpLink+";"+t.BinDir()+";"+t.getenv("PATH"))

	out, err := cmd.Output()
	if err != nil {
		return "", ""
	}

	cleanOut := ansiRegex.ReplaceAllString(string(out), "")
	matches := composerVersionRegex.FindStringSubmatch(cleanOut)
	var version string
	var releaseDate string
	if len(matches) > 1 {
		version = matches[1]
	}
	if len(matches) > 3 && matches[3] != "" {
		releaseDate = matches[3]
	}

	if cacheable && version != "" {
		t.versionCacheMu.Lock()
		t.versionCache = composerVersionCache{
			valid:           true,
			pharPath:        cleanPhar,
			size:            pharSize,
			modTimeUnixNano: pharMtime,
			phpExe:          activePhpExe,
			version:         version,
			releaseDate:     releaseDate,
		}
		t.versionCacheMu.Unlock()
	}

	return version, releaseDate
}

func (t *Tool) Summary(reg *runtime.Registry) runtime.ToolSummary {
	depOK, cur, depMsg := false, (*runtime.VersionInfo)(nil), ""
	if reg != nil {
		depOK, cur, depMsg = reg.CheckDependency("php")
	} else {
		depOK, cur, depMsg = t.phpDependency()
	}

	composerBat, composerPhar, _ := t.FindExecutable()
	installed := composerBat != "" || composerPhar != ""
	ver := ""
	if installed {
		ver, _ = t.detectInstalledVersion(cur, composerBat, composerPhar)
	}

	cfg, _ := platform.LoadConfig(t.paths)
	return runtime.ToolSummary{
		ID:                  t.ID(),
		DisplayName:         t.DisplayName(),
		Installed:           installed,
		Version:             ver,
		Enabled:             cfg.ToolSettings(t.ID()).Enabled,
		DependsOnEngine:     t.DependsOnEngine(),
		DependencySatisfied: depOK,
		DependencyMessage:   depMsg,
	}
}

func (t *Tool) GetStatus() (*ComposerStatus, error) {
	_ = t.paths.EnsureToolDirs("composer")

	composerBat, composerPhar, isYawpsManaged := t.FindExecutable()
	isInstalled := composerBat != "" || composerPhar != ""

	composerHome := t.GetComposerHome()
	globalBinDir := t.GetGlobalBinDir()
	isBinInPath := t.env.IsDirectoryInUserPath(t.BinDir())
	isGlobalBinInPath := t.env.IsDirectoryInUserPath(globalBinDir)

	depOK, cur, depMsg := t.phpDependency()
	activePhp := ""
	activePhpPath := ""
	if cur != nil {
		activePhp = fmt.Sprintf("PHP %s (%s %s)", cur.Version, strings.ToUpper(cur.Type), cur.Arch)
		activePhpPath = cur.ExecutablePath
	}

	var version string
	var releaseDate string
	var latestVersion string

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		if lv, _, err := t.FetchLatestVersion(); err == nil {
			latestVersion = lv
		}
	}()

	if isInstalled {
		wg.Add(1)
		go func() {
			defer wg.Done()
			version, releaseDate = t.detectInstalledVersion(cur, composerBat, composerPhar)
		}()
	}

	wg.Wait()

	isUpToDate := false
	if isInstalled && version != "" && latestVersion != "" {
		isUpToDate = compareSemver(version, latestVersion) >= 0
	}

	packages, _ := t.GetGlobalPackages()

	return &ComposerStatus{
		Installed:           isInstalled,
		Version:             version,
		ReleaseDate:         releaseDate,
		Location:            composerBat,
		PharPath:            composerPhar,
		IsYawpsManaged:      isYawpsManaged,
		LatestVersion:       latestVersion,
		IsUpToDate:          isUpToDate,
		ActivePhp:           activePhp,
		ActivePhpPath:       activePhpPath,
		DependencySatisfied: depOK,
		DependencyMessage:   depMsg,
		ComposerHome:        composerHome,
		GlobalBinDir:        globalBinDir,
		IsBinInPath:         isBinInPath,
		IsGlobalBinInPath:   isGlobalBinInPath,
		PackagesCount:       len(packages),
	}, nil
}

func (t *Tool) Install(onProgress platform.ProgressCallback) (*ComposerOperationResult, error) {
	depOK, cur, depMsg := t.phpDependency()
	if !depOK || cur == nil || cur.ExecutablePath == "" {
		return nil, fmt.Errorf("%s", depMsg)
	}
	t.invalidateVersionCache()
	defer t.invalidateVersionCache()

	binDir := t.BinDir()
	if err := os.MkdirAll(binDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create Composer bin directory: %w", err)
	}

	if onProgress != nil {
		onProgress(platform.ProgressInfo{Stage: "Fetching Composer metadata", Percent: 5, Message: "Checking latest official Composer release..."})
	}

	latestVer, relPath, _ := t.FetchLatestVersion()
	baseURL := strings.TrimRight(t.downloadBaseURL, "/")
	downloadURL := baseURL + "/download/latest-stable/composer.phar"
	if relPath != "" {
		if strings.HasPrefix(relPath, "http://") || strings.HasPrefix(relPath, "https://") {
			downloadURL = relPath
		} else {
			downloadURL = baseURL + "/" + strings.TrimLeft(relPath, "/")
		}
	}

	if onProgress != nil {
		msg := "Downloading composer.phar..."
		if latestVer != "" {
			msg = fmt.Sprintf("Downloading Composer v%s...", latestVer)
		}
		onProgress(platform.ProgressInfo{Stage: "Downloading Composer", Percent: 15, Message: msg})
	}

	req, err := http.NewRequest("GET", downloadURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "YAWPS/0.2.0")

	resp, err := t.downloadClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to download composer.phar: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download failed with HTTP %d", resp.StatusCode)
	}

	pharPath := filepath.Join(binDir, "composer.phar")
	tmpPath := pharPath + ".tmp"
	_ = os.Remove(tmpPath)

	out, err := os.Create(tmpPath)
	if err != nil {
		return nil, fmt.Errorf("failed to create file %s: %w", tmpPath, err)
	}

	totalBytes := resp.ContentLength
	var receivedBytes int64
	buf := make([]byte, 32*1024)

	for {
		nr, er := resp.Body.Read(buf)
		if nr > 0 {
			nw, ew := out.Write(buf[:nr])
			if ew != nil {
				out.Close()
				_ = os.Remove(tmpPath)
				return nil, ew
			}
			receivedBytes += int64(nw)
			if totalBytes > 0 && onProgress != nil {
				pct := int(float64(receivedBytes) / float64(totalBytes) * 70.0)
				onProgress(platform.ProgressInfo{
					Stage:         "Downloading Composer",
					Percent:       15 + pct,
					ReceivedBytes: receivedBytes,
					TotalBytes:    totalBytes,
					Message:       fmt.Sprintf("Downloaded %.1f MB of %.1f MB", float64(receivedBytes)/(1024*1024), float64(totalBytes)/(1024*1024)),
				})
			}
		}
		if er != nil {
			if er != io.EOF {
				out.Close()
				_ = os.Remove(tmpPath)
				return nil, er
			}
			break
		}
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return nil, err
	}

	_ = os.Remove(pharPath)
	if err := os.Rename(tmpPath, pharPath); err != nil {
		_ = os.Remove(tmpPath)
		return nil, fmt.Errorf("failed to finalize composer.phar: %w", err)
	}

	if onProgress != nil {
		onProgress(platform.ProgressInfo{Stage: "Setting up wrappers", Percent: 90, Message: "Generating composer.bat and shell wrapper..."})
	}

	batPath := filepath.Join(binDir, "composer.bat")
	batContent := "@echo off\r\nphp \"%~dp0composer.phar\" %*\r\n"
	if err := os.WriteFile(batPath, []byte(batContent), 0755); err != nil {
		return nil, fmt.Errorf("failed to create composer.bat: %w", err)
	}

	// Fixed POSIX shim invoking php explicitly
	shPath := filepath.Join(binDir, "composer")
	shContent := "#!/usr/bin/env sh\nphp \"$(dirname -- \"$0\")/composer.phar\" \"$@\"\n"
	if err := os.WriteFile(shPath, []byte(shContent), 0755); err != nil {
		return nil, fmt.Errorf("failed to create composer shell shim: %w", err)
	}

	if !t.env.IsDirectoryInUserPath(binDir) {
		_ = t.env.AddDirectoryToUserPath(binDir)
	}

	globalBin := t.GetGlobalBinDir()
	_ = os.MkdirAll(globalBin, 0755)
	if !t.env.IsDirectoryInUserPath(globalBin) {
		_ = t.env.AddDirectoryToUserPath(globalBin)
	}

	cmd := t.newCmd(cur.ExecutablePath, pharPath, "--version")
	cmd.Env = append(os.Environ(), "PATH="+t.paths.EngineCurrentLink("php")+";"+binDir+";"+t.getenv("PATH"))
	cmdOut, err := cmd.CombinedOutput()
	outputStr := strings.TrimSpace(string(cmdOut))
	if err != nil {
		return &ComposerOperationResult{
			Success: false,
			Output:  outputStr,
			Error:   err.Error(),
		}, nil
	}

	if onProgress != nil {
		onProgress(platform.ProgressInfo{Stage: "completed", Percent: 100, Message: outputStr})
	}

	return &ComposerOperationResult{
		Success: true,
		Output:  outputStr,
	}, nil
}

func (t *Tool) Update(onProgress platform.ProgressCallback) (*ComposerOperationResult, error) {
	depOK, _, depMsg := t.phpDependency()
	if !depOK {
		return nil, fmt.Errorf("%s", depMsg)
	}
	t.invalidateVersionCache()
	defer t.invalidateVersionCache()

	_, composerPhar, isYawpsManaged := t.FindExecutable()
	if isYawpsManaged || composerPhar != "" {
		return t.Install(onProgress)
	}

	cmd := t.newCmd("cmd.exe", "/c", "composer", "self-update")
	cmd.Env = append(os.Environ(), "PATH="+t.paths.EngineCurrentLink("php")+";"+t.BinDir()+";"+t.getenv("PATH"))
	out, err := cmd.CombinedOutput()
	outStr := strings.TrimSpace(string(out))
	if err != nil {
		return &ComposerOperationResult{
			Success: false,
			Output:  outStr,
			Error:   err.Error(),
		}, nil
	}

	return &ComposerOperationResult{
		Success: true,
		Output:  outStr,
	}, nil
}

func (t *Tool) Uninstall(opts ComposerUninstallOptions) (*ComposerUninstallResult, error) {
	t.invalidateVersionCache()
	defer t.invalidateVersionCache()

	result := &ComposerUninstallResult{
		Success:      true,
		DeletedPaths: []string{},
	}

	binDir := t.BinDir()
	legacyBinDir := t.paths.LegacyBinDir()
	composerBat, composerPhar, _ := t.FindExecutable()
	composerHome := t.GetComposerHome()
	globalBinDir := t.GetGlobalBinDir()

	if opts.RemoveBin {
		targets := []string{
			filepath.Join(binDir, "composer.phar"),
			filepath.Join(binDir, "composer.bat"),
			filepath.Join(binDir, "composer"),
			filepath.Join(legacyBinDir, "composer.phar"),
			filepath.Join(legacyBinDir, "composer.bat"),
			filepath.Join(legacyBinDir, "composer"),
		}
		if composerPhar != "" && !strings.HasPrefix(strings.ToLower(composerPhar), strings.ToLower(binDir)) {
			targets = append(targets, composerPhar)
		}
		if composerBat != "" && !strings.HasPrefix(strings.ToLower(composerBat), strings.ToLower(binDir)) {
			if !strings.Contains(strings.ToLower(composerBat), "programdata") {
				targets = append(targets, composerBat)
			}
		}

		for _, target := range targets {
			if _, err := os.Stat(target); err == nil {
				if err := os.Remove(target); err == nil {
					result.DeletedPaths = append(result.DeletedPaths, target)
				}
			}
		}

		if entries, err := os.ReadDir(binDir); err == nil && len(entries) == 0 {
			_ = os.Remove(binDir)
		}
		if entries, err := os.ReadDir(legacyBinDir); err == nil && len(entries) == 0 {
			_ = os.Remove(legacyBinDir)
		}
		result.ExecutablesDeleted = true
	}

	if opts.RemoveFromPath {
		if err := t.env.RemoveDirectoryFromUserPath(binDir); err == nil {
			_ = t.env.RemoveDirectoryFromUserPath(legacyBinDir)
			result.PathCleaned = true
		}
	}

	if opts.CleanCache {
		var cachePaths []string
		if localAppData := strings.TrimSpace(t.getenv("LOCALAPPDATA")); localAppData != "" {
			cachePaths = append(cachePaths, filepath.Join(localAppData, "Composer", "cache"))
		}
		cachePaths = append(cachePaths, filepath.Join(composerHome, "cache"))

		deletedAny := false
		for _, cp := range cachePaths {
			if _, err := os.Stat(cp); err == nil {
				if err := os.RemoveAll(cp); err == nil {
					result.DeletedPaths = append(result.DeletedPaths, cp)
					deletedAny = true
				}
			}
		}
		result.CacheDeleted = deletedAny
	}

	if opts.PurgePackages {
		vendorDir := filepath.Join(composerHome, "vendor")
		lockFile := filepath.Join(composerHome, "composer.lock")
		jsonFile := filepath.Join(composerHome, "composer.json")

		if _, err := os.Stat(vendorDir); err == nil {
			if err := os.RemoveAll(vendorDir); err == nil {
				result.DeletedPaths = append(result.DeletedPaths, vendorDir)
			}
		}
		if _, err := os.Stat(lockFile); err == nil {
			if err := os.Remove(lockFile); err == nil {
				result.DeletedPaths = append(result.DeletedPaths, lockFile)
			}
		}
		if _, err := os.Stat(jsonFile); err == nil {
			_ = os.WriteFile(jsonFile, []byte("{}\n"), 0644)
			result.DeletedPaths = append(result.DeletedPaths, jsonFile+" (reset to empty)")
		}
		result.PackagesPurged = true
	}

	if opts.RemoveGlobalBinFromPath {
		if err := t.env.RemoveDirectoryFromUserPath(globalBinDir); err == nil {
			result.GlobalBinPathRemoved = true
		}
	}

	result.Message = fmt.Sprintf("Composer uninstallation completed. %d items cleaned.", len(result.DeletedPaths))
	return result, nil
}

func (t *Tool) Cleanup() (bool, bool, error) {
	var firstErr error
	if err := t.env.RemoveDirectoryFromUserPath(t.BinDir()); err != nil {
		firstErr = err
	}
	if err := t.env.RemoveDirectoryFromUserPath(t.GetGlobalBinDir()); err != nil && firstErr == nil {
		firstErr = err
	}
	return firstErr == nil, true, firstErr
}

func parseStringOrSlice(raw json.RawMessage) []string {
	out := make([]string, 0)
	if len(raw) == 0 {
		return out
	}
	var arr []string
	if err := json.Unmarshal(raw, &arr); err == nil {
		for _, item := range arr {
			if strings.TrimSpace(item) != "" {
				out = append(out, strings.TrimSpace(item))
			}
		}
		return out
	}
	var single string
	if err := json.Unmarshal(raw, &single); err == nil && strings.TrimSpace(single) != "" {
		out = append(out, strings.TrimSpace(single))
	}
	return out
}

func (t *Tool) GetGlobalPackages() ([]ComposerGlobalPackage, error) {
	bat, phar, _ := t.FindExecutable()
	if bat == "" && phar == "" {
		return []ComposerGlobalPackage{}, nil
	}

	composerHome := t.GetComposerHome()
	lockPath := filepath.Join(composerHome, "composer.lock")
	jsonPath := filepath.Join(composerHome, "composer.json")
	packageMap := make(map[string]*ComposerGlobalPackage)

	if lockBytes, err := os.ReadFile(lockPath); err == nil {
		var lockData struct {
			Packages []struct {
				Name        string          `json:"name"`
				Version     string          `json:"version"`
				Description string          `json:"description"`
				Homepage    string          `json:"homepage"`
				License     json.RawMessage `json:"license"`
				Bin         json.RawMessage `json:"bin"`
				Time        string          `json:"time"`
			} `json:"packages"`
		}
		if err := json.Unmarshal(lockBytes, &lockData); err == nil {
			for _, p := range lockData.Packages {
				licList := parseStringOrSlice(p.License)
				rawBins := parseStringOrSlice(p.Bin)
				binList := make([]string, 0, len(rawBins))
				for _, b := range rawBins {
					binList = append(binList, filepath.Base(b))
				}

				packageMap[strings.ToLower(p.Name)] = &ComposerGlobalPackage{
					Name:        p.Name,
					Version:     p.Version,
					Description: p.Description,
					Homepage:    p.Homepage,
					License:     licList,
					Binaries:    binList,
					Time:        p.Time,
				}
			}
		}
	}

	if jsonBytes, err := os.ReadFile(jsonPath); err == nil {
		var jsonData struct {
			Require map[string]string `json:"require"`
		}
		if err := json.Unmarshal(jsonBytes, &jsonData); err == nil {
			for name, constraint := range jsonData.Require {
				lowerName := strings.ToLower(name)
				if existing, ok := packageMap[lowerName]; ok {
					existing.Constraint = constraint
				} else {
					packageMap[lowerName] = &ComposerGlobalPackage{
						Name:        name,
						Version:     "(Not installed)",
						Constraint:  constraint,
						Description: "Required in composer.json but not yet downloaded",
						License:     []string{},
						Binaries:    []string{},
					}
				}
			}
		}
	}

	list := make([]ComposerGlobalPackage, 0, len(packageMap))
	for _, p := range packageMap {
		list = append(list, *p)
	}

	sort.Slice(list, func(i, j int) bool {
		return strings.ToLower(list[i].Name) < strings.ToLower(list[j].Name)
	})
	return list, nil
}

func (t *Tool) RunCommand(args []string, onLine func(string)) (*ComposerOperationResult, error) {
	depOK, cur, depMsg := t.phpDependency()
	if !depOK || cur == nil || cur.ExecutablePath == "" {
		return nil, fmt.Errorf("%s", depMsg)
	}

	_, composerPhar, _ := t.FindExecutable()
	var cmd *exec.Cmd
	if composerPhar != "" {
		cmdArgs := append([]string{composerPhar}, args...)
		cmd = t.newCmd(cur.ExecutablePath, cmdArgs...)
	} else {
		cmd = t.newCmd("cmd.exe", append([]string{"/c", "composer"}, args...)...)
	}

	cmd.Env = append(os.Environ(),
		"PATH="+t.paths.EngineCurrentLink("php")+";"+t.BinDir()+";"+t.getenv("PATH"),
		"COMPOSER_HOME="+t.GetComposerHome(),
	)

	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		return nil, err
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("failed to start composer command: %w", err)
	}

	var mu sync.Mutex
	var outputBuilder strings.Builder
	var wg sync.WaitGroup

	readScanner := func(r io.Reader) {
		defer wg.Done()
		scanner := bufio.NewScanner(r)
		buf := make([]byte, 0, 64*1024)
		scanner.Buffer(buf, 1024*1024)
		for scanner.Scan() {
			text := scanner.Text()
			mu.Lock()
			outputBuilder.WriteString(text)
			outputBuilder.WriteByte('\n')
			mu.Unlock()
			if onLine != nil {
				onLine(text)
			}
		}
	}

	wg.Add(2)
	go readScanner(stdoutPipe)
	go readScanner(stderrPipe)

	// Drain both pipes completely before calling cmd.Wait()
	wg.Wait()
	waitErr := cmd.Wait()

	mu.Lock()
	fullOutput := outputBuilder.String()
	mu.Unlock()

	if waitErr != nil {
		return &ComposerOperationResult{
			Success: false,
			Output:  fullOutput,
			Error:   waitErr.Error(),
		}, nil
	}

	return &ComposerOperationResult{
		Success: true,
		Output:  fullOutput,
	}, nil
}

func (t *Tool) InstallGlobalPackage(pkgName, version string, onLine func(string)) (*ComposerOperationResult, error) {
	spec := strings.TrimSpace(pkgName)
	if spec == "" {
		return nil, fmt.Errorf("package name cannot be empty")
	}
	if strings.TrimSpace(version) != "" {
		spec = spec + ":" + strings.TrimSpace(version)
	}
	return t.RunCommand([]string{"global", "require", spec, "--no-interaction"}, onLine)
}

func (t *Tool) RemoveGlobalPackages(pkgNames []string, onLine func(string)) (*ComposerOperationResult, error) {
	var valid []string
	for _, p := range pkgNames {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			valid = append(valid, trimmed)
		}
	}
	if len(valid) == 0 {
		return nil, fmt.Errorf("no package names provided for removal")
	}
	args := append([]string{"global", "remove"}, valid...)
	args = append(args, "--no-interaction")
	return t.RunCommand(args, onLine)
}

func (t *Tool) UpdateGlobalPackages(pkgNames []string, onLine func(string)) (*ComposerOperationResult, error) {
	var valid []string
	for _, p := range pkgNames {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			valid = append(valid, trimmed)
		}
	}
	var args []string
	if len(valid) > 0 {
		args = append([]string{"global", "update"}, valid...)
		args = append(args, "--no-interaction")
	} else {
		args = []string{"global", "update", "--no-interaction"}
	}
	return t.RunCommand(args, onLine)
}

func (t *Tool) ToggleGlobalBinPath(enable bool) (bool, error) {
	binDir := t.GetGlobalBinDir()
	_ = os.MkdirAll(binDir, 0755)
	if enable {
		err := t.env.AddDirectoryToUserPath(binDir)
		return t.env.IsDirectoryInUserPath(binDir), err
	}
	err := t.env.RemoveDirectoryFromUserPath(binDir)
	return t.env.IsDirectoryInUserPath(binDir), err
}
