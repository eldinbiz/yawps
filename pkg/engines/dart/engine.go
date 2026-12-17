// Package dart implements the lifecycle-only Dart SDK engine.
package dart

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
	DefaultGCSListURL      = "https://storage.googleapis.com/storage/v1/b/dart-archive/o"
	DefaultBaseDownloadURL = "https://storage.googleapis.com/dart-archive/"
	UserAgent              = "YAWPS/0.2.0"
)

// Engine implements runtime.Engine for standalone Dart SDKs under <baseDir>/engines/dart/.
type Engine struct {
	paths     *platform.Paths
	env       *platform.EnvManager
	junctions platform.JunctionOps

	httpClient      *http.Client
	downloadClient  *http.Client
	gcsListURL      string
	baseDownloadURL string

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
		paths:           paths,
		env:             env,
		junctions:       junctions,
		httpClient:      &http.Client{Timeout: 15 * time.Second},
		downloadClient:  &http.Client{Timeout: 15 * time.Minute},
		gcsListURL:      DefaultGCSListURL,
		baseDownloadURL: DefaultBaseDownloadURL,
		lookupEnv:       os.LookupEnv,
		removeAll:       os.RemoveAll,
	}
}

func (e *Engine) ID() string          { return "dart" }
func (e *Engine) DisplayName() string { return "Dart" }
func (e *Engine) Category() string    { return "language" }

func (e *Engine) Capabilities() []string {
	return []string{"installed", "download", "env"}
}

func (e *Engine) CurrentLink() string { return e.paths.EngineCurrentLink("dart") }
func (e *Engine) PathEntry() string   { return filepath.Join(e.paths.EngineCurrentLink("dart"), "bin") }

// SetEndpointsForTesting overrides remote URLs and HTTP clients in unit tests.
func (e *Engine) SetEndpointsForTesting(gcsListURL, baseDownloadURL string, client *http.Client) {
	if gcsListURL != "" {
		e.gcsListURL = gcsListURL
	}
	if baseDownloadURL != "" {
		e.baseDownloadURL = baseDownloadURL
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
