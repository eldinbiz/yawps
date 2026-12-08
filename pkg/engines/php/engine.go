package php

import (
	"net/http"
	"time"

	"yawps/pkg/platform"
	"yawps/pkg/runtime"
)

var _ runtime.Engine = (*Engine)(nil)

const (
	DefaultBaseReleasesURL = "https://windows.php.net/downloads/releases/"
	DefaultReleasesJSONURL = "https://windows.php.net/downloads/releases/releases.json"
)

// Engine implements runtime.Engine for PHP under <baseDir>/engines/php/.
type Engine struct {
	paths           *platform.Paths
	env             *platform.EnvManager
	junctions       platform.JunctionOps
	httpClient      *http.Client
	releasesURL     string
	baseDownloadURL string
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
		releasesURL:     DefaultReleasesJSONURL,
		baseDownloadURL: DefaultBaseReleasesURL,
	}
}

// SetEndpointsForTesting overrides remote URLs and HTTP client in unit tests.
func (e *Engine) SetEndpointsForTesting(releasesURL, baseDownloadURL string, client *http.Client) {
	if releasesURL != "" {
		e.releasesURL = releasesURL
	}
	if baseDownloadURL != "" {
		e.baseDownloadURL = baseDownloadURL
	}
	if client != nil {
		e.httpClient = client
	}
}

func (e *Engine) ID() string          { return "php" }
func (e *Engine) DisplayName() string { return "PHP" }
func (e *Engine) Category() string    { return "language" }
func (e *Engine) Capabilities() []string {
	return []string{"installed", "download", "extensions", "directives", "env"}
}
func (e *Engine) CurrentLink() string { return e.paths.EngineCurrentLink("php") }
func (e *Engine) PathEntry() string   { return e.paths.EngineCurrentLink("php") }
