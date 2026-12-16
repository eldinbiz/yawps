package runtime

import "yawps/pkg/platform"

type EnvVarEntry struct {
	Name         string `json:"name"`
	Value        string `json:"value"`
	IsConfigured bool   `json:"isConfigured"`
}

type PathStatus struct {
	CurrentLink     string        `json:"currentLink"`
	PathEntry       string        `json:"pathEntry"`
	IsInUserPath    bool          `json:"isInUserPath"`
	ActiveLocations []string      `json:"activeLocations"`
	IsPrimary       bool          `json:"isPrimary"`
	EnvVars         []EnvVarEntry `json:"envVars"`
}

type VersionInfo struct {
	ID             string            `json:"id"`
	EngineID       string            `json:"engineId"`
	Path           string            `json:"path"`
	Version        string            `json:"version"`
	Type           string            `json:"type"`
	Arch           string            `json:"arch"`
	IsActive       bool              `json:"isActive"`
	ExecutablePath string            `json:"executablePath"`
	ConfigPath     string            `json:"configPath"`
	Meta           map[string]string `json:"meta,omitempty"`
}

type EngineSummary struct {
	ID             string       `json:"id"`
	DisplayName    string       `json:"displayName"`
	Category       string       `json:"category"`
	Enabled        bool         `json:"enabled"`
	Capabilities   []string     `json:"capabilities"`
	Current        *VersionInfo `json:"current"`
	InstalledCount int          `json:"installedCount"`
	PathStatus     PathStatus   `json:"pathStatus"`
}

type EngineState struct {
	Summary     EngineSummary `json:"summary"`
	Installed   []VersionInfo `json:"installed"`
	CurrentLink string        `json:"currentLink"`
}

type ToolSummary struct {
	ID                  string `json:"id"`
	DisplayName         string `json:"displayName"`
	Installed           bool   `json:"installed"`
	Version             string `json:"version"`
	Enabled             bool   `json:"enabled"`
	DependsOnEngine     string `json:"dependsOnEngine"`
	DependencySatisfied bool   `json:"dependencySatisfied"`
	DependencyMessage   string `json:"dependencyMessage"`
}

type WorkspaceHealth struct {
	TotalEngines     int  `json:"totalEngines"`
	EnabledEngines   int  `json:"enabledEngines"`
	ActiveEngines    int  `json:"activeEngines"`
	TotalTools       int  `json:"totalTools"`
	InstalledTools   int  `json:"installedTools"`
	PathWarnings     int  `json:"pathWarnings"`
	MigrationBlocked bool `json:"migrationBlocked"`
}

type WorkspaceState struct {
	OsInfo          platform.WindowsVersionInfo `json:"osInfo"`
	MigrationStatus platform.MigrationStatus    `json:"migrationStatus"`
	Health          WorkspaceHealth             `json:"health"`
	Engines         []EngineSummary             `json:"engines"`
	Tools           []ToolSummary               `json:"tools"`
	BaseDir         string                      `json:"baseDir"`
}

type ReleaseInfo struct {
	ID         string            `json:"id"`
	Branch     string            `json:"branch"`
	Version    string            `json:"version"`
	Type       string            `json:"type"`
	Compiler   string            `json:"compiler"`
	Arch       string            `json:"arch"`
	ZipName    string            `json:"zipName"`
	URL        string            `json:"url"`
	ArchiveURL string            `json:"archiveUrl"`
	SHA256     string            `json:"sha256"`
	Size       string            `json:"size"`
	Meta       map[string]string `json:"meta,omitempty"`
}

type InstallOptions struct {
	Query      string       `json:"query"`
	Type       string       `json:"type"`
	Arch       string       `json:"arch"`
	Release    *ReleaseInfo `json:"release"`
	AutoSwitch bool         `json:"autoSwitch"`
}

type InstallResult struct {
	TargetDir        string       `json:"targetDir"`
	AlreadyInstalled bool         `json:"alreadyInstalled"`
	Release          *ReleaseInfo `json:"release"`
}

type SwitchResult struct {
	Success    bool         `json:"success"`
	Target     *VersionInfo `json:"target"`
	Current    *VersionInfo `json:"current"`
	PathStatus PathStatus   `json:"pathStatus"`
}

type UpdateItem struct {
	InstalledID    string       `json:"installedId"`
	CurrentVersion string       `json:"currentVersion"`
	LatestVersion  string       `json:"latestVersion"`
	Type           string       `json:"type"`
	Arch           string       `json:"arch"`
	IsActive       bool         `json:"isActive"`
	Release        *ReleaseInfo `json:"release"`
	HasUpdate      bool         `json:"hasUpdate"`
}

type UpdateResult struct {
	Updated        bool         `json:"updated"`
	OldVersion     string       `json:"oldVersion"`
	NewVersion     string       `json:"newVersion"`
	Switched       bool         `json:"switched"`
	Message        string       `json:"message"`
	CurrentVersion string       `json:"currentVersion"`
	TargetDir      string       `json:"targetDir"`
	Release        *ReleaseInfo `json:"release"`
}

type UninstallOptions struct {
	VersionID  string `json:"versionId"`
	CleanCache bool   `json:"cleanCache"`
	AutoSwitch bool   `json:"autoSwitch"`
}

type UninstallResult struct {
	Success           bool         `json:"success"`
	Target            *VersionInfo `json:"target"`
	WasActive         bool         `json:"wasActive"`
	SwitchedTo        *VersionInfo `json:"switchedTo"`
	DeletedCacheFiles []string     `json:"deletedCacheFiles"`
}

type CleanupResult struct {
	BaseDirDeleted  bool     `json:"baseDirDeleted"`
	PathRemoved     bool     `json:"pathRemoved"`
	JunctionRemoved bool     `json:"junctionRemoved"`
	EnvVarsRemoved  bool     `json:"envVarsRemoved"`
	Warnings        []string `json:"warnings"`
}

// CleanupWarner is optionally implemented by engines/tools that can report
// non-fatal cleanup warnings (for example preserved pre-existing PATH entries).
type CleanupWarner interface {
	CleanupWarnings() []string
}

func NormalizePathStatus(ps PathStatus) PathStatus {
	if ps.ActiveLocations == nil {
		ps.ActiveLocations = []string{}
	}
	if ps.EnvVars == nil {
		ps.EnvVars = []EnvVarEntry{}
	}
	return ps
}
