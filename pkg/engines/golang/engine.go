package golang

import (
	"net/http"
	"path/filepath"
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

// Engine implements runtime.Engine for Go (Golang) under <baseDir>/engines/go/.
type Engine struct {
	paths               *platform.Paths
	env                 *platform.EnvManager
	junctions           platform.JunctionOps
	httpClient          *http.Client
	downloadClient      *http.Client
	releasesURL         string
	baseDownloadURL     string
	fallbackDownloadURL string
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
	}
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

func (e *Engine) ID() string          { return "go" }
func (e *Engine) DisplayName() string { return "Go" }
func (e *Engine) Category() string    { return "language" }
func (e *Engine) Capabilities() []string {
	return []string{"installed", "download", "env"}
}
func (e *Engine) CurrentLink() string { return e.paths.EngineCurrentLink("go") }
func (e *Engine) PathEntry() string   { return filepath.Join(e.paths.EngineCurrentLink("go"), "bin") }
