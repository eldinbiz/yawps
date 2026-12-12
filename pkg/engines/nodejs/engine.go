// Package nodejs implements the lifecycle-only Node.js engine.
package nodejs

import (
	"net/http"
	"os"
	"os/exec"
	"time"

	"yawps/pkg/platform"
	"yawps/pkg/runtime"
)

var _ runtime.Engine = (*Engine)(nil)

const (
	DefaultReleasesURL         = "https://nodejs.org/dist/index.json"
	DefaultBaseDownloadURL     = "https://nodejs.org/dist/"
	DefaultFallbackDownloadURL = "https://nodejs.org/download/release/"
	UserAgent                  = "YAWPS/0.2.0"
)

// CommandRunner executes a hidden child process and returns captured stdout and
// stderr. It is a dependency seam so unit tests never spawn a real Node binary.
type CommandRunner func(name string, args ...string) (stdout string, stderr string, err error)

// Engine implements runtime.Engine for Node.js under <baseDir>/engines/node/.
type Engine struct {
	paths     *platform.Paths
	env       *platform.EnvManager
	junctions platform.JunctionOps

	httpClient          *http.Client
	downloadClient      *http.Client
	releasesURL         string
	baseDownloadURL     string
	fallbackDownloadURL string

	runCommand  CommandRunner
	lookupEnv   func(string) (string, bool)
	userHomeDir func() (string, error)
	removeAll   func(string) error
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
		downloadClient:      &http.Client{Timeout: 15 * time.Minute},
		releasesURL:         DefaultReleasesURL,
		baseDownloadURL:     DefaultBaseDownloadURL,
		fallbackDownloadURL: DefaultFallbackDownloadURL,
		runCommand:          defaultCommandRunner,
		lookupEnv:           os.LookupEnv,
		userHomeDir:         os.UserHomeDir,
		removeAll:           os.RemoveAll,
	}
}

func defaultCommandRunner(name string, args ...string) (string, string, error) {
	cmd := exec.Command(name, args...)
	platform.ConfigureCommand(cmd, "", nil, nil)
	stdout, stderr, err := platform.RunHiddenCommand(cmd)
	return string(stdout), string(stderr), err
}

func (e *Engine) ID() string          { return "node" }
func (e *Engine) DisplayName() string { return "Node.js" }
func (e *Engine) Category() string    { return "language" }

func (e *Engine) Capabilities() []string {
	return []string{"installed", "download", "env"}
}

func (e *Engine) CurrentLink() string { return e.paths.EngineCurrentLink("node") }
func (e *Engine) PathEntry() string   { return e.paths.EngineCurrentLink("node") }

// SetEndpointsForTesting overrides remote URLs and HTTP clients in unit tests.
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
	e.SetHTTPClientsForTesting(client, client)
}

// SetHTTPClientsForTesting overrides the catalog and download HTTP clients.
func (e *Engine) SetHTTPClientsForTesting(primary, download *http.Client) {
	if primary != nil {
		e.httpClient = primary
	}
	if download != nil {
		e.downloadClient = download
	}
}

// SetCommandRunnerForTesting overrides Node command execution.
func (e *Engine) SetCommandRunnerForTesting(runner CommandRunner) {
	if runner != nil {
		e.runCommand = runner
	}
}

// SetLookupEnvForTesting overrides environment lookup.
func (e *Engine) SetLookupEnvForTesting(fn func(string) (string, bool)) {
	if fn != nil {
		e.lookupEnv = fn
	}
}

// SetUserHomeDirForTesting overrides user home-directory resolution.
func (e *Engine) SetUserHomeDirForTesting(fn func() (string, error)) {
	if fn != nil {
		e.userHomeDir = fn
	}
}

// SetRemoveAllForTesting overrides directory removal for failure-path tests.
func (e *Engine) SetRemoveAllForTesting(fn func(string) error) {
	if fn != nil {
		e.removeAll = fn
	}
}
