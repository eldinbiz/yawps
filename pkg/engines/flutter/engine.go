// Package flutter implements the lifecycle-only Flutter SDK engine.
package flutter

import (
	"net/http"
	"os"
	"path/filepath"
	"time"

	"yawps/pkg/platform"
	"yawps/pkg/runtime"
)

var _ runtime.Engine = (*Engine)(nil)

const (
	DefaultReleasesURL = "https://storage.googleapis.com/flutter_infra_release/releases/releases_windows.json"
	UserAgent          = "YAWPS/0.2.0"
)

// Engine implements runtime.Engine for Windows Flutter SDKs under <baseDir>/engines/flutter/.
type Engine struct {
	paths     *platform.Paths
	env       *platform.EnvManager
	junctions platform.JunctionOps

	httpClient     *http.Client
	downloadClient *http.Client
	releasesURL    string

	lookupEnv func(string) (string, bool)
	removeAll func(string) error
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
		paths:          paths,
		env:            env,
		junctions:      junctions,
		httpClient:     &http.Client{Timeout: 30 * time.Second},
		downloadClient: &http.Client{Timeout: 60 * time.Minute},
		releasesURL:    DefaultReleasesURL,
		lookupEnv:      os.LookupEnv,
		removeAll:      os.RemoveAll,
	}
}

func (e *Engine) ID() string          { return "flutter" }
func (e *Engine) DisplayName() string { return "Flutter" }
func (e *Engine) Category() string    { return "language" }

func (e *Engine) Capabilities() []string {
	return []string{"installed", "download", "env"}
}

func (e *Engine) CurrentLink() string { return e.paths.EngineCurrentLink("flutter") }
func (e *Engine) PathEntry() string   { return filepath.Join(e.paths.EngineCurrentLink("flutter"), "bin") }

// SetEndpointsForTesting overrides releases URL and HTTP clients in unit tests.
func (e *Engine) SetEndpointsForTesting(releasesURL string, client *http.Client) {
	if releasesURL != "" {
		e.releasesURL = releasesURL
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

// SetLookupEnvForTesting overrides environment lookup in unit tests.
func (e *Engine) SetLookupEnvForTesting(fn func(string) (string, bool)) {
	if fn != nil {
		e.lookupEnv = fn
	}
}

// SetRemoveAllForTesting overrides directory removal for failure-path tests.
func (e *Engine) SetRemoveAllForTesting(fn func(string) error) {
	if fn != nil {
		e.removeAll = fn
	}
}
