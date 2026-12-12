package main

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"yawps/pkg/engines/golang"
	"yawps/pkg/engines/nodejs"
	"yawps/pkg/engines/php"
	"yawps/pkg/platform"
	rt "yawps/pkg/runtime"
	"yawps/pkg/tools/composer"
	"yawps/pkg/tools/pkgman"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App exposes YAWPS multi-engine and tool RPC bindings to the embedded Wails frontend.
type App struct {
	ctx        context.Context
	reg        *rt.Registry
	phpEng     *php.Engine
	goEng      *golang.Engine
	nodeEng    *nodejs.Engine
	compTool   *composer.Tool
	pkgmanTool *pkgman.Tool
}

func NewApp(reg *rt.Registry, phpEng *php.Engine, goEng *golang.Engine, nodeEng *nodejs.Engine, compTool *composer.Tool, pkgmanTool *pkgman.Tool) *App {
	return &App{
		reg:        reg,
		phpEng:     phpEng,
		goEng:      goEng,
		nodeEng:    nodeEng,
		compTool:   compTool,
		pkgmanTool: pkgmanTool,
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) emitProgress(channel, entityKey, entityID string, p platform.ProgressInfo) {
	if a.ctx == nil {
		return
	}
	payload := map[string]interface{}{
		entityKey:       entityID,
		"stage":         p.Stage,
		"percent":       p.Percent,
		"message":       p.Message,
		"receivedBytes": p.ReceivedBytes,
		"totalBytes":    p.TotalBytes,
	}
	runtime.EventsEmit(a.ctx, channel, payload)
}

func (a *App) emitToolLog(toolID, line string) {
	if a.ctx == nil {
		return
	}
	normalized := normalizeToolLogID(toolID)
	if normalized == "" {
		return
	}
	runtime.EventsEmit(a.ctx, "tool-log", map[string]interface{}{
		"toolId": normalized,
		"text":   line,
	})
}

func normalizeToolLogID(toolID string) string {
	return strings.ToLower(strings.TrimSpace(toolID))
}

// Workspace & Generic RPCs

func (a *App) GetWorkspaceState() rt.WorkspaceState {
	return a.reg.GetWorkspaceState()
}

func (a *App) RetryLegacyMigration() (platform.MigrationStatus, error) {
	status := a.reg.RetryMigration()
	return status, nil
}

func (a *App) OpenFolder(targetPath string) (bool, error) {
	if strings.TrimSpace(targetPath) == "" {
		targetPath = a.reg.Paths().BaseDir
	}
	if err := openFolderNative(targetPath); err != nil {
		return false, err
	}
	return true, nil
}

func (a *App) OpenExternalURL(rawURL string) (bool, error) {
	trimmed := strings.TrimSpace(rawURL)
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return false, fmt.Errorf("invalid URL: %w", err)
	}
	scheme := strings.ToLower(parsed.Scheme)
	if (scheme != "http" && scheme != "https") || parsed.Host == "" {
		return false, fmt.Errorf("unsupported URL scheme: only http and https links are allowed")
	}
	if a.ctx != nil {
		runtime.BrowserOpenURL(a.ctx, parsed.String())
	}
	return true, nil
}

func (a *App) FullCleanup(payload map[string]interface{}) (rt.CleanupResult, error) {
	purgeAll := getBool(payload, "purgeAll", false)
	return a.reg.FullCleanup(purgeAll)
}

// Generic Engine RPCs

func (a *App) EngineGetState(engineID string) (*rt.EngineState, error) {
	return a.reg.GetEngineState(engineID)
}

func (a *App) EngineFetchReleases(engineID string) ([]rt.ReleaseInfo, error) {
	eng, err := a.reg.GetEngine(engineID)
	if err != nil {
		return []rt.ReleaseInfo{}, err
	}
	releases, err := eng.FetchRemote()
	if err != nil {
		return []rt.ReleaseInfo{}, err
	}
	if releases == nil {
		return []rt.ReleaseInfo{}, nil
	}
	return releases, nil
}

func (a *App) EngineInstall(engineID string, options map[string]interface{}) (*rt.InstallResult, error) {
	eng, err := a.reg.GetEngine(engineID)
	if err != nil {
		return nil, err
	}

	opts := rt.InstallOptions{
		Query:      getString(options, "query"),
		Type:       getString(options, "type"),
		Arch:       getString(options, "arch"),
		AutoSwitch: getBool(options, "autoSwitch", false),
	}

	if relRaw, ok := options["release"].(map[string]interface{}); ok && relRaw != nil {
		opts.Release = &rt.ReleaseInfo{
			ID:         getString(relRaw, "id"),
			Branch:     getString(relRaw, "branch"),
			Version:    getString(relRaw, "version"),
			Type:       getString(relRaw, "type"),
			Compiler:   getString(relRaw, "compiler"),
			Arch:       getString(relRaw, "arch"),
			ZipName:    getString(relRaw, "zipName"),
			URL:        getString(relRaw, "url"),
			ArchiveURL: getString(relRaw, "archiveUrl"),
			SHA256:     getString(relRaw, "sha256"),
			Size:       getString(relRaw, "size"),
			Meta:       getStringMap(relRaw, "meta"),
		}
	}

	return eng.Install(opts, func(p platform.ProgressInfo) {
		a.emitProgress("install-progress", "engineId", eng.ID(), p)
	})
}

func (a *App) EngineSwitch(engineID, versionID string) (rt.SwitchResult, error) {
	eng, err := a.reg.GetEngine(engineID)
	if err != nil {
		return rt.SwitchResult{Success: false, PathStatus: rt.NormalizePathStatus(rt.PathStatus{})}, err
	}
	target, err := eng.Switch(versionID)
	if err != nil {
		return rt.SwitchResult{Success: false, PathStatus: rt.NormalizePathStatus(eng.GetPathStatus())}, err
	}
	return rt.SwitchResult{
		Success:    true,
		Target:     target,
		Current:    eng.GetCurrent(),
		PathStatus: rt.NormalizePathStatus(eng.GetPathStatus()),
	}, nil
}

func (a *App) EngineCheckUpdates(engineID string) ([]rt.UpdateItem, error) {
	eng, err := a.reg.GetEngine(engineID)
	if err != nil {
		return []rt.UpdateItem{}, err
	}
	updates, err := eng.CheckUpdates()
	if err != nil {
		return []rt.UpdateItem{}, err
	}
	if updates == nil {
		return []rt.UpdateItem{}, nil
	}
	return updates, nil
}

func (a *App) EngineUpdate(engineID, versionID string) (*rt.UpdateResult, error) {
	eng, err := a.reg.GetEngine(engineID)
	if err != nil {
		return nil, err
	}
	return eng.Update(versionID, func(p platform.ProgressInfo) {
		a.emitProgress("update-progress", "engineId", eng.ID(), p)
	})
}

func (a *App) EngineUninstall(engineID string, options map[string]interface{}) (*rt.UninstallResult, error) {
	eng, err := a.reg.GetEngine(engineID)
	if err != nil {
		return nil, err
	}
	return eng.Uninstall(rt.UninstallOptions{
		VersionID:  getString(options, "versionId"),
		CleanCache: getBool(options, "cleanCache", false),
		AutoSwitch: getBool(options, "autoSwitch", true),
	})
}

func (a *App) EngineSetEnabled(engineID string, enabled bool) (*rt.EngineState, error) {
	return a.reg.SetEngineEnabled(engineID, enabled)
}

func (a *App) EngineFixPath(engineID string) (rt.PathStatus, error) {
	eng, err := a.reg.GetEngine(engineID)
	if err != nil {
		return rt.NormalizePathStatus(rt.PathStatus{}), err
	}
	if err := eng.FixPath(); err != nil {
		return rt.NormalizePathStatus(eng.GetPathStatus()), err
	}
	return rt.NormalizePathStatus(eng.GetPathStatus()), nil
}

func (a *App) EngineRemovePath(engineID string) (rt.PathStatus, error) {
	eng, err := a.reg.GetEngine(engineID)
	if err != nil {
		return rt.NormalizePathStatus(rt.PathStatus{}), err
	}
	if err := eng.RemovePath(); err != nil {
		return rt.NormalizePathStatus(eng.GetPathStatus()), err
	}
	return rt.NormalizePathStatus(eng.GetPathStatus()), nil
}

// PHP-Specific RPCs

func (a *App) PhpGetExtensions(versionID string) ([]php.ExtensionInfo, error) {
	list, err := a.phpEng.GetExtensions(versionID)
	if err != nil {
		return []php.ExtensionInfo{}, err
	}
	if list == nil {
		return []php.ExtensionInfo{}, nil
	}
	return list, nil
}

func (a *App) PhpSetExtensionStatus(payload map[string]interface{}) ([]php.ExtensionInfo, error) {
	versionID := getString(payload, "versionId")
	extensionID := getString(payload, "extensionId")
	enabled := getBool(payload, "enabled", false)

	if err := a.phpEng.SetExtensionStatus(versionID, extensionID, enabled); err != nil {
		return []php.ExtensionInfo{}, err
	}
	return a.PhpGetExtensions(versionID)
}

func (a *App) PhpGetDirectives(versionID string) (map[string]string, error) {
	dirs, err := a.phpEng.GetDirectives(versionID)
	if err != nil {
		return map[string]string{}, err
	}
	return dirs, nil
}

func (a *App) PhpUpdateDirectives(payload map[string]interface{}) (map[string]string, error) {
	versionID := getString(payload, "versionId")
	updatesRaw, _ := payload["updates"].(map[string]interface{})
	updates := make(map[string]string, len(updatesRaw))
	for k, v := range updatesRaw {
		if strVal, ok := v.(string); ok {
			updates[k] = strVal
		}
	}
	return a.phpEng.UpdateDirectives(versionID, updates)
}

// Go-Specific RPCs

func (a *App) GoGetSettings() (*golang.GoSettingsSnapshot, error) {
	if a.goEng == nil {
		return nil, fmt.Errorf("Go engine is not initialized")
	}
	return a.goEng.GetSettings()
}

func (a *App) GoSetSettings(updates map[string]string) (*golang.GoSettingsSnapshot, error) {
	if a.goEng == nil {
		return nil, fmt.Errorf("Go engine is not initialized")
	}
	return a.goEng.SetSettings(updates)
}

func (a *App) GoUnsetSettings(keys []string) (*golang.GoSettingsSnapshot, error) {
	if a.goEng == nil {
		return nil, fmt.Errorf("Go engine is not initialized")
	}
	return a.goEng.UnsetSettings(keys)
}

func (a *App) GoMigrateUserEnvOverride(payload map[string]interface{}) (*golang.GoSettingsSnapshot, error) {
	if a.goEng == nil {
		return nil, fmt.Errorf("Go engine is not initialized")
	}
	key := getString(payload, "key")
	value := getString(payload, "value")
	return a.goEng.MigrateUserEnvOverride(key, value)
}

func (a *App) GoGetTools() (*golang.GoToolsSnapshot, error) {
	if a.goEng == nil {
		return nil, fmt.Errorf("Go engine is not initialized")
	}
	return a.goEng.GetTools()
}

func (a *App) GoCheckToolUpdates() (*golang.GoToolsSnapshot, error) {
	if a.goEng == nil {
		return nil, fmt.Errorf("Go engine is not initialized")
	}
	return a.goEng.CheckToolUpdates()
}

func (a *App) GoInstallTool(payload map[string]interface{}) (*golang.GoToolsOperationResult, error) {
	if a.goEng == nil {
		return nil, fmt.Errorf("Go engine is not initialized")
	}
	target := getString(payload, "target")
	return a.goEng.InstallTool(target, func(line string) {
		a.emitToolLog("go-tools", line)
	})
}

func (a *App) GoUpdateTools(payload map[string]interface{}) (*golang.GoToolsOperationResult, error) {
	if a.goEng == nil {
		return nil, fmt.Errorf("Go engine is not initialized")
	}
	names := getStringSlice(payload, "names")
	if len(names) == 0 {
		if single := strings.TrimSpace(getString(payload, "name")); single != "" {
			names = []string{single}
		}
	}
	return a.goEng.UpdateTools(names, func(line string) {
		a.emitToolLog("go-tools", line)
	})
}

func (a *App) GoRebuildTools(payload map[string]interface{}) (*golang.GoToolsOperationResult, error) {
	if a.goEng == nil {
		return nil, fmt.Errorf("Go engine is not initialized")
	}
	names := getStringSlice(payload, "names")
	if len(names) == 0 {
		if single := strings.TrimSpace(getString(payload, "name")); single != "" {
			names = []string{single}
		}
	}
	staleOnly := getBool(payload, "staleOnly", true)
	return a.goEng.RebuildTools(names, staleOnly, func(line string) {
		a.emitToolLog("go-tools", line)
	})
}

func (a *App) GoRemoveTool(payload map[string]interface{}) (*golang.GoToolsOperationResult, error) {
	if a.goEng == nil {
		return nil, fmt.Errorf("Go engine is not initialized")
	}
	name := getString(payload, "name")
	return a.goEng.RemoveTool(name)
}

func (a *App) GoToggleBinPath(payload map[string]interface{}) (bool, error) {
	if a.goEng == nil {
		return false, fmt.Errorf("Go engine is not initialized")
	}
	enable := getBool(payload, "enable", true)
	return a.goEng.ToggleBinPath(enable)
}

// Composer Tool RPCs

func (a *App) ComposerGetStatus() (*composer.ComposerStatus, error) {
	return a.compTool.GetStatus()
}

func (a *App) ComposerInstall() (*composer.ComposerOperationResult, error) {
	return a.compTool.Install(func(p platform.ProgressInfo) {
		a.emitProgress("tool-progress", "toolId", "composer", p)
	})
}

func (a *App) ComposerUpdate() (*composer.ComposerOperationResult, error) {
	return a.compTool.Update(func(p platform.ProgressInfo) {
		a.emitProgress("tool-progress", "toolId", "composer", p)
	})
}

func (a *App) ComposerUninstall(payload map[string]interface{}) (*composer.ComposerUninstallResult, error) {
	opts := composer.ComposerUninstallOptions{
		RemoveBin:               getBool(payload, "removeBin", true),
		RemoveFromPath:          getBool(payload, "removeFromPath", true),
		CleanCache:              getBool(payload, "cleanCache", true),
		PurgePackages:           getBool(payload, "purgePackages", false),
		RemoveGlobalBinFromPath: getBool(payload, "removeGlobalBinFromPath", false),
	}
	return a.compTool.Uninstall(opts)
}

func (a *App) ComposerGetGlobalPackages() ([]composer.ComposerGlobalPackage, error) {
	list, err := a.compTool.GetGlobalPackages()
	if err != nil {
		return []composer.ComposerGlobalPackage{}, err
	}
	if list == nil {
		return []composer.ComposerGlobalPackage{}, nil
	}
	return list, nil
}

func (a *App) ComposerInstallGlobalPackage(payload map[string]interface{}) (*composer.ComposerOperationResult, error) {
	pkgName := getString(payload, "packageName")
	version := getString(payload, "version")
	return a.compTool.InstallGlobalPackage(pkgName, version, func(line string) {
		a.emitToolLog("composer", line)
	})
}

func (a *App) ComposerRemoveGlobalPackage(payload map[string]interface{}) (*composer.ComposerOperationResult, error) {
	pkgs := getStringSlice(payload, "packageNames")
	if len(pkgs) == 0 {
		if name := strings.TrimSpace(getString(payload, "packageName")); name != "" {
			pkgs = []string{name}
		}
	}
	return a.compTool.RemoveGlobalPackages(pkgs, func(line string) {
		a.emitToolLog("composer", line)
	})
}

func (a *App) ComposerUpdateGlobalPackage(payload map[string]interface{}) (*composer.ComposerOperationResult, error) {
	pkgs := getStringSlice(payload, "packageNames")
	if len(pkgs) == 0 {
		if name := strings.TrimSpace(getString(payload, "packageName")); name != "" {
			pkgs = []string{name}
		}
	}
	return a.compTool.UpdateGlobalPackages(pkgs, func(line string) {
		a.emitToolLog("composer", line)
	})
}

func (a *App) ComposerToggleGlobalBinPath(payload map[string]interface{}) (bool, error) {
	enable := getBool(payload, "enable", true)
	return a.compTool.ToggleGlobalBinPath(enable)
}

func getBool(m map[string]interface{}, key string, def bool) bool {
	if m == nil {
		return def
	}
	if val, ok := m[key].(bool); ok {
		return val
	}
	return def
}

func getString(m map[string]interface{}, key string) string {
	if m == nil {
		return ""
	}
	if val, ok := m[key].(string); ok {
		return val
	}
	return ""
}

func getStringMap(m map[string]interface{}, key string) map[string]string {
	if m == nil {
		return nil
	}
	raw, ok := m[key].(map[string]interface{})
	if !ok {
		return nil
	}
	out := make(map[string]string, len(raw))
	for k, v := range raw {
		if text, ok := v.(string); ok {
			out[k] = text
		}
	}
	return out
}

func getStringSlice(m map[string]interface{}, key string) []string {
	if m == nil {
		return nil
	}
	if val, ok := m[key]; ok {
		if slice, ok := val.([]interface{}); ok {
			var res []string
			for _, item := range slice {
				if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
					res = append(res, strings.TrimSpace(s))
				}
			}
			return res
		}
		if slice, ok := val.([]string); ok {
			var res []string
			for _, s := range slice {
				if strings.TrimSpace(s) != "" {
					res = append(res, strings.TrimSpace(s))
				}
			}
			return res
		}
	}
	return nil
}
