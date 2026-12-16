// Package pkgman implements the unified Node Package Managers companion tool,
// including capability-aware npm/pnpm/Yarn adapters, Corepack provisioning,
// manager state/status, packages, settings, and safe cleanup.
package pkgman

// Canonical PackageManagerSkip.Code values.
const (
	PackageManagerSkipReservedPackage       string = "reserved-package"
	PackageManagerSkipManagerNotInstalled   string = "manager-not-installed"
	PackageManagerSkipUnsupportedByManager  string = "unsupported-by-manager"
	PackageManagerSkipDependencyUnsatisfied string = "dependency-unsatisfied"
	PackageManagerSkipNotRemovable          string = "not-removable"
	PackageManagerSkipUnknown               string = "unknown"
)

// Canonical PackageManagerStatus.GlobalBinPathState values.
const (
	GlobalBinPathAbsent      string = "absent"
	GlobalBinPathYawpsOwned  string = "yawps-owned"
	GlobalBinPathPreExisting string = "pre-existing"
)

type PackageManagerCapabilities struct {
	BundledWithNode     bool   `json:"bundledWithNode"`
	GlobalPackages      bool   `json:"globalPackages"`
	ProjectLocalOnly    bool   `json:"projectLocalOnly"`
	SettingsMode        string `json:"settingsMode"`        // editable|shared|readonly|none
	CacheKind           string `json:"cacheKind"`           // npm-cache|pnpm-store|yarn-classic|yarn-modern|corepack-cache|none
	VersionProvisioning string `json:"versionProvisioning"` // bundled|corepack|external|none
	ManagesNode         bool   `json:"managesNode"`
	OutdatedCheck       bool   `json:"outdatedCheck"`
	CacheClean          bool   `json:"cacheClean"`
	CacheVerify         bool   `json:"cacheVerify"`
	CachePrune          bool   `json:"cachePrune"`
	CacheStatus         bool   `json:"cacheStatus"`
}

type PackageManagerDriftInfo struct {
	ManagerID          string `json:"managerId"`
	HasDrift           bool   `json:"hasDrift"`
	Dismissed          bool   `json:"dismissed"`
	LastNodeAbi        string `json:"lastNodeAbi"`
	CurrentNodeAbi     string `json:"currentNodeAbi"`
	LastNodeVersion    string `json:"lastNodeVersion"`
	CurrentNodeVersion string `json:"currentNodeVersion"`
	AffectedPackages   int    `json:"affectedPackages"`
	Message            string `json:"message"`
}

type PackageManagerStatus struct {
	ID                 string                     `json:"id"` // npm|pnpm|yarn
	DisplayName        string                     `json:"displayName"`
	Variant            string                     `json:"variant"` // npm|pnpm|yarn-classic|yarn-modern|missing
	Available          bool                       `json:"available"`
	Version            string                     `json:"version"`
	Source             string                     `json:"source"` // bundled|path|corepack|corepack-disabled|missing
	ExecutablePath     string                     `json:"executablePath"`
	ShadowedPaths      []string                   `json:"shadowedPaths"`
	ConflictMessage    string                     `json:"conflictMessage,omitempty"`
	Capabilities       PackageManagerCapabilities `json:"capabilities"`
	Prefix             string                     `json:"prefix,omitempty"`
	PrefixSource       string                     `json:"prefixSource,omitempty"` // env|user|default
	Home               string                     `json:"home,omitempty"`
	ConfigPaths        []string                   `json:"configPaths"`
	GlobalBinDir       string                     `json:"globalBinDir"`
	IsGlobalBinInPath  bool                       `json:"isGlobalBinInPath"`
	GlobalBinPathState string                     `json:"globalBinPathState"` // absent|yawps-owned|pre-existing
	CacheDir           string                     `json:"cacheDir"`
	PackagesCount      int                        `json:"packagesCount"`
	OutdatedCount      int                        `json:"outdatedCount"`
	OutdatedError      string                     `json:"outdatedError,omitempty"`
	Drift              *PackageManagerDriftInfo   `json:"drift"` // null when none
	Notes              []string                   `json:"notes"`
}

type CorepackManagedManager struct {
	ID          string `json:"id"` // yarn|pnpm
	Version     string `json:"version"`
	Provisioned bool   `json:"provisioned"` // Corepack can resolve the version offline
	Available   bool   `json:"available"`   // YAWPS shims/executable are active
	Source      string `json:"source"`      // corepack|corepack-disabled|missing
	Reason      string `json:"reason,omitempty"`
}

type CorepackStatus struct {
	Available       bool                     `json:"available"`
	Version         string                   `json:"version"`
	Source          string                   `json:"source"` // bundled|npm|path|missing
	CorepackHome    string                   `json:"corepackHome"`
	ShimsDir        string                   `json:"shimsDir"`
	IsShimsInPath   bool                     `json:"isShimsInPath"`
	Enabled         bool                     `json:"enabled"`
	ManagedManagers []CorepackManagedManager `json:"managedManagers"`
	LastAction      string                   `json:"lastAction,omitempty"`
	ConflictMessage string                   `json:"conflictMessage,omitempty"`
	Notes           []string                 `json:"notes"`
}

type PackageManagerToolStatus struct {
	DependencySatisfied bool                   `json:"dependencySatisfied"`
	DependencyMessage   string                 `json:"dependencyMessage"`
	NodeVersion         string                 `json:"nodeVersion"`
	NodeAbi             string                 `json:"nodeAbi"`
	NodeEnabled         bool                   `json:"nodeEnabled"`
	NodeCurrentLink     string                 `json:"nodeCurrentLink"`
	Managers            []PackageManagerStatus `json:"managers"`
	Corepack            CorepackStatus         `json:"corepack"`
	Conflicts           []string               `json:"conflicts"`
	StalePathEntries    []string               `json:"stalePathEntries"`
}

type PackageManagerSettingEntry struct {
	Key           string   `json:"key"`
	Value         string   `json:"value"` // masked for secrets
	MaskedValue   string   `json:"maskedValue,omitempty"`
	Scope         string   `json:"scope"` // env|user|global|default|manager
	IsCurated     bool     `json:"isCurated"`
	ReadOnly      bool     `json:"readOnly"`
	IsSecret      bool     `json:"isSecret"`
	HasOverride   bool     `json:"hasOverride"`
	OverrideScope string   `json:"overrideScope,omitempty"`
	OverrideValue string   `json:"overrideValue,omitempty"`
	Description   string   `json:"description,omitempty"`
	Presets       []string `json:"presets"`
}

type PackageManagerSettingsSnapshot struct {
	DependencySatisfied bool                         `json:"dependencySatisfied"`
	DependencyMessage   string                       `json:"dependencyMessage"`
	ManagerID           string                       `json:"managerId"`
	Variant             string                       `json:"variant"`
	SettingsMode        string                       `json:"settingsMode"`
	ConfigPaths         []string                     `json:"configPaths"`
	Curated             []PackageManagerSettingEntry `json:"curated"`
	Entries             []PackageManagerSettingEntry `json:"entries"`
	HasSecrets          bool                         `json:"hasSecrets"`
	Notes               []string                     `json:"notes"`
}

type GlobalPackage struct {
	Name             string   `json:"name"`
	Version          string   `json:"version"`
	Latest           string   `json:"latest,omitempty"`
	Description      string   `json:"description,omitempty"`
	Homepage         string   `json:"homepage,omitempty"`
	License          string   `json:"license,omitempty"`
	Binaries         []string `json:"binaries"`
	EnginesNode      string   `json:"enginesNode,omitempty"`
	EngineCompatible bool     `json:"engineCompatible"`
	IsOutdated       bool     `json:"isOutdated"`
	IsPreset         bool     `json:"isPreset"`
	Reserved         bool     `json:"reserved"`
	Removable        bool     `json:"removable"`
	Path             string   `json:"path,omitempty"`
}

type PackageManagerOpFailure struct {
	Name  string `json:"name"`
	Error string `json:"error"`
}

type PackageManagerSkip struct {
	Name   string `json:"name"`
	Code   string `json:"code"` // reserved-package|manager-not-installed|unsupported-by-manager|dependency-unsatisfied|not-removable|unknown
	Detail string `json:"detail,omitempty"`
}

type PackageManagerOperationResult struct {
	ManagerID string                    `json:"managerId"`
	Action    string                    `json:"action"` // install|update|rebuild|reinstall|remove|cache-clean|cache-verify|cache-prune|cache-status|cleanup (cache-dir is a CLI alias for cache-status)
	Success   bool                      `json:"success"`
	Output    string                    `json:"output"`
	Error     string                    `json:"error,omitempty"`
	Succeeded []string                  `json:"succeeded"`
	Failed    []PackageManagerOpFailure `json:"failed"`
	Skipped   []PackageManagerSkip      `json:"skipped"`
	Snapshot  *PackageManagerStatus     `json:"snapshot"`
	Notes     []string                  `json:"notes"`
}

type PackageManagerCleanupOptions struct {
	ManagerID         string `json:"managerId"`
	KeepPath          bool   `json:"keepPath"`
	CleanCache        bool   `json:"cleanCache"`
	PurgePackages     bool   `json:"purgePackages"`
	KeepCorepackShims bool   `json:"keepCorepackShims"`
}

type PackageManagerCleanupResult struct {
	ManagerID            string               `json:"managerId"`
	Success              bool                 `json:"success"`
	PathRemoved          bool                 `json:"pathRemoved"`
	StalePathRemoved     bool                 `json:"stalePathRemoved"`
	PreservedPathEntries []string             `json:"preservedPathEntries"`
	CacheCleaned         bool                 `json:"cacheCleaned"`
	PackagesPurged       bool                 `json:"packagesPurged"`
	CorepackShimsRemoved bool                 `json:"corepackShimsRemoved"`
	Skipped              []PackageManagerSkip `json:"skipped"`
	DeletedPaths         []string             `json:"deletedPaths"`
	Message              string               `json:"message"`
}

// PkgmanManagerState is the per-manager state persisted under PkgmanState.
type PkgmanManagerState struct {
	LastNodeAbi         string   `json:"lastNodeAbi,omitempty"`
	LastNodeVersion     string   `json:"lastNodeVersion,omitempty"`
	CurrentGlobalBinDir string   `json:"currentGlobalBinDir,omitempty"`
	OwnedPathEntries    []string `json:"ownedPathEntries"`
	DismissedAbi        string   `json:"dismissedAbi,omitempty"`
}

// PkgmanCorepackState is the Corepack section persisted under PkgmanState.
type PkgmanCorepackState struct {
	Enabled     bool              `json:"enabled"`
	ShimsDir    string            `json:"shimsDir,omitempty"`
	ShimsOwned  bool              `json:"shimsOwned"`
	LastAction  string            `json:"lastAction,omitempty"`
	LastVersion string            `json:"lastVersion,omitempty"`
	Provisioned map[string]string `json:"provisioned"`
}

// PkgmanState is the internal state stored at <baseDir>/tools/pkgman/state.json.
type PkgmanState struct {
	Managers map[string]*PkgmanManagerState `json:"managers"`
	Corepack PkgmanCorepackState            `json:"corepack"`
}

func NewPackageManagerStatus() PackageManagerStatus {
	return PackageManagerStatus{
		GlobalBinPathState: GlobalBinPathAbsent,
		ShadowedPaths:      []string{},
		ConfigPaths:        []string{},
		Notes:              []string{},
	}
}

func NewCorepackStatus() CorepackStatus {
	return CorepackStatus{
		ManagedManagers: []CorepackManagedManager{},
		Notes:           []string{},
	}
}

func NewPackageManagerToolStatus() *PackageManagerToolStatus {
	return &PackageManagerToolStatus{
		Managers:         []PackageManagerStatus{},
		Corepack:         NewCorepackStatus(),
		Conflicts:        []string{},
		StalePathEntries: []string{},
	}
}

func NewPackageManagerSettingEntry() PackageManagerSettingEntry {
	return PackageManagerSettingEntry{Presets: []string{}}
}

func NewPackageManagerSettingsSnapshot() *PackageManagerSettingsSnapshot {
	return &PackageManagerSettingsSnapshot{
		ConfigPaths: []string{},
		Curated:     []PackageManagerSettingEntry{},
		Entries:     []PackageManagerSettingEntry{},
		Notes:       []string{},
	}
}

func NewGlobalPackage() GlobalPackage {
	return GlobalPackage{Binaries: []string{}}
}

func NewPackageManagerOperationResult() *PackageManagerOperationResult {
	return &PackageManagerOperationResult{
		Succeeded: []string{},
		Failed:    []PackageManagerOpFailure{},
		Skipped:   []PackageManagerSkip{},
		Notes:     []string{},
	}
}

func NewPackageManagerCleanupResult() *PackageManagerCleanupResult {
	return &PackageManagerCleanupResult{
		PreservedPathEntries: []string{},
		Skipped:              []PackageManagerSkip{},
		DeletedPaths:         []string{},
	}
}

func NewPkgmanManagerState() *PkgmanManagerState {
	return &PkgmanManagerState{OwnedPathEntries: []string{}}
}

func NewPkgmanState() *PkgmanState {
	return &PkgmanState{
		Managers: make(map[string]*PkgmanManagerState),
		Corepack: PkgmanCorepackState{Provisioned: make(map[string]string)},
	}
}
