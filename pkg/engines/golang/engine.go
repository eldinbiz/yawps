package golang

import (
	"bufio"
	"bytes"
	"debug/buildinfo"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"sort"
	"strings"
	"sync"
	"time"

	"yawps/pkg/platform"
	"yawps/pkg/runtime"
)

var _ runtime.Engine = (*Engine)(nil)

const (
	DefaultReleasesJSONURL     = "https://go.dev/dl/?mode=json&include=all"
	DefaultBaseDownloadURL     = "https://go.dev/dl/"
	DefaultFallbackDownloadURL = "https://dl.google.com/go/"
)

type goCmdRunner func(exePath string, envOverrides map[string]string, unsetKeys []string, args ...string) ([]byte, []byte, error)
type goStreamCmdRunner func(exePath, workDir string, envOverrides map[string]string, unsetKeys []string, onLine func(string), args ...string) (string, error)

// Engine implements runtime.Engine for Go (Golang) under <baseDir>/engines/go/.
type Engine struct {
	paths                *platform.Paths
	env                  *platform.EnvManager
	junctions            platform.JunctionOps
	httpClient           *http.Client
	downloadClient       *http.Client
	releasesURL          string
	baseDownloadURL      string
	fallbackDownloadURL  string
	runGoCmd             goCmdRunner
	streamGoCmd          goStreamCmdRunner
	readBuildInfo        func(string) (*debug.BuildInfo, error)
	resolveFallbackGoEnv func() string
	userHomeDir          func() (string, error)
	lookupEnv            func(string) (string, bool)
	unsetEnv             func(string) error
}

func NewEngine(paths *platform.Paths, env *platform.EnvManager, junctions platform.JunctionOps) *Engine {
	if paths == nil {
		paths = platform.DefaultPaths()
	}
	if env == nil {
		env = platform.DefaultEnvManager()
	}
	if junctions == nil {
		junctions = platform.NewDefaultJunctionOps()
	}
	return &Engine{
		paths:               paths,
		env:                 env,
		junctions:           junctions,
		httpClient:          &http.Client{Timeout: 15 * time.Second},
		downloadClient:      nil,
		releasesURL:         DefaultReleasesJSONURL,
		baseDownloadURL:     DefaultBaseDownloadURL,
		fallbackDownloadURL: DefaultFallbackDownloadURL,
		runGoCmd:            defaultRunGoCmd,
		streamGoCmd:         defaultStreamGoCmd,
		readBuildInfo:       buildinfo.ReadFile,
		userHomeDir:         os.UserHomeDir,
		lookupEnv:           os.LookupEnv,
		unsetEnv:            os.Unsetenv,
	}
}

func mergeCommandEnv(envOverrides map[string]string, unsetKeys []string) []string {
	unsetSet := make(map[string]struct{}, len(unsetKeys)+len(envOverrides))
	for _, k := range unsetKeys {
		trimmed := strings.ToUpper(strings.TrimSpace(k))
		if trimmed != "" {
			unsetSet[trimmed] = struct{}{}
		}
	}
	for k := range envOverrides {
		trimmed := strings.ToUpper(strings.TrimSpace(k))
		if trimmed != "" {
			unsetSet[trimmed] = struct{}{}
		}
	}

	baseEnv := os.Environ()
	merged := make([]string, 0, len(baseEnv)+len(envOverrides))
	for _, entry := range baseEnv {
		eqIdx := strings.IndexByte(entry, '=')
		key := entry
		if eqIdx >= 0 {
			key = entry[:eqIdx]
		}
		if _, skip := unsetSet[strings.ToUpper(strings.TrimSpace(key))]; skip {
			continue
		}
		merged = append(merged, entry)
	}

	overrideKeys := make([]string, 0, len(envOverrides))
	for k := range envOverrides {
		overrideKeys = append(overrideKeys, k)
	}
	sort.Strings(overrideKeys)
	for _, k := range overrideKeys {
		merged = append(merged, k+"="+envOverrides[k])
	}
	return merged
}

func resolveNeutralTempDir(workDir string) string {
	candidate := strings.TrimSpace(workDir)
	if candidate == "" {
		candidate = strings.TrimSpace(os.TempDir())
	}
	if candidate != "" {
		if fi, err := os.Stat(candidate); err == nil && fi.IsDir() {
			return candidate
		}
	}
	return ""
}

func defaultRunGoCmd(exePath string, envOverrides map[string]string, unsetKeys []string, args ...string) ([]byte, []byte, error) {
	cmd := exec.Command(exePath, args...)
	platform.ConfigureHiddenCmd(cmd)
	if dir := resolveNeutralTempDir(""); dir != "" {
		cmd.Dir = dir
	}
	cmd.Env = mergeCommandEnv(envOverrides, unsetKeys)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return stdout.Bytes(), stderr.Bytes(), err
}

func defaultStreamGoCmd(exePath, workDir string, envOverrides map[string]string, unsetKeys []string, onLine func(string), args ...string) (string, error) {
	cmd := exec.Command(exePath, args...)
	platform.ConfigureHiddenCmd(cmd)
	if dir := resolveNeutralTempDir(workDir); dir != "" {
		cmd.Dir = dir
	}
	cmd.Env = mergeCommandEnv(envOverrides, unsetKeys)

	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return "", err
	}
	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		return "", err
	}

	if err := cmd.Start(); err != nil {
		return "", err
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

	// Drain both pipes completely before calling cmd.Wait().
	wg.Wait()
	waitErr := cmd.Wait()

	mu.Lock()
	fullOutput := outputBuilder.String()
	mu.Unlock()

	return fullOutput, waitErr
}

// SetEndpointsForTesting overrides remote URLs and HTTP client in unit tests.
func (e *Engine) SetEndpointsForTesting(releasesURL, baseDownloadURL, fallbackDownloadURL string, client *http.Client) {
	if releasesURL != "" {
		e.releasesURL = releasesURL
	}
	if baseDownloadURL != "" {
		e.baseDownloadURL = baseDownloadURL
	}
	if fallbackDownloadURL != "" {
		e.fallbackDownloadURL = fallbackDownloadURL
	}
	if client != nil {
		e.httpClient = client
		e.downloadClient = client
	}
}

// SetSettingsHooksForTesting overrides command execution and process env hooks in unit tests.
func (e *Engine) SetSettingsHooksForTesting(runner goCmdRunner, lookup func(string) (string, bool), unset func(string) error) {
	if runner != nil {
		e.runGoCmd = runner
	}
	if lookup != nil {
		e.lookupEnv = lookup
	}
	if unset != nil {
		e.unsetEnv = unset
	}
}

// SetToolsHooksForTesting overrides buildinfo reading, streaming command runner, and fallback home/goenv resolvers in unit tests.
func (e *Engine) SetToolsHooksForTesting(
	readBI func(string) (*debug.BuildInfo, error),
	streamCmd goStreamCmdRunner,
	fallbackGoEnv func() string,
	homeDirFn func() (string, error),
) {
	if readBI != nil {
		e.readBuildInfo = readBI
	}
	if streamCmd != nil {
		e.streamGoCmd = streamCmd
	}
	if fallbackGoEnv != nil {
		e.resolveFallbackGoEnv = fallbackGoEnv
	}
	if homeDirFn != nil {
		e.userHomeDir = homeDirFn
	}
}

func (e *Engine) ID() string          { return "go" }
func (e *Engine) DisplayName() string { return "Go" }
func (e *Engine) Category() string    { return "language" }
func (e *Engine) Capabilities() []string {
	return []string{"installed", "download", "go-settings", "go-tools", "env"}
}
func (e *Engine) CurrentLink() string { return e.paths.EngineCurrentLink("go") }
func (e *Engine) PathEntry() string   { return filepath.Join(e.paths.EngineCurrentLink("go"), "bin") }

func (e *Engine) IsEnabled() bool {
	cfg, err := platform.LoadConfig(e.paths)
	if err != nil || cfg == nil {
		return true
	}
	return cfg.EngineSettings("go").Enabled
}
