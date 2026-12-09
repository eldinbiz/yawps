package runtime

import "yawps/pkg/platform"

// Engine defines the lifecycle contract for a versioned programming runtime.
type Engine interface {
	ID() string
	DisplayName() string
	Category() string
	Capabilities() []string
	CurrentLink() string
	PathEntry() string

	ListInstalled() []VersionInfo
	GetCurrent() *VersionInfo
	FetchRemote() ([]ReleaseInfo, error)
	Install(opts InstallOptions, onProgress platform.ProgressCallback) (*InstallResult, error)
	Switch(query string) (*VersionInfo, error)
	CheckUpdates() ([]UpdateItem, error)
	Update(versionId string, onProgress platform.ProgressCallback) (*UpdateResult, error)
	Uninstall(opts UninstallOptions) (*UninstallResult, error)

	Enable() error
	Disable() error
	FixPath() error
	RemovePath() error
	GetPathStatus() PathStatus
	CleanCache(versionFilter string) ([]string, error)
}
