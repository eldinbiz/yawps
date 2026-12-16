// bridge.js - Go/Wails Universal IPC & Event Bridge for YAWPS
(function () {
  const callGo = async (method, ...args) => {
    let attempts = 0;
    while ((!window.go || !window.go.main || !window.go.main.App) && attempts < 20) {
      await new Promise((resolve) => setTimeout(resolve, 50));
      attempts++;
    }

    if (window.go && window.go.main && window.go.main.App && typeof window.go.main.App[method] === 'function') {
      return await window.go.main.App[method](...args);
    }
    throw new Error(`Go backend method App.${method} not found`);
  };

  const subscribeEvent = (eventName, callback) => {
    if (typeof callback !== 'function') {
      return () => {};
    }
    if (window.runtime && typeof window.runtime.EventsOn === 'function') {
      return window.runtime.EventsOn(eventName, callback);
    }

    let cancelled = false;
    let unsub = null;
    let attempts = 0;

    const timer = setInterval(() => {
      if (cancelled) {
        clearInterval(timer);
        return;
      }
      attempts++;
      if (window.runtime && typeof window.runtime.EventsOn === 'function') {
        clearInterval(timer);
        unsub = window.runtime.EventsOn(eventName, callback);
      } else if (attempts >= 20) {
        clearInterval(timer);
      }
    }, 50);

    return () => {
      cancelled = true;
      clearInterval(timer);
      if (typeof unsub === 'function') {
        unsub();
      }
    };
  };

  window.api = {
    // Workspace & Generic
    getWorkspaceState: () => callGo('GetWorkspaceState'),
    retryLegacyMigration: () => callGo('RetryLegacyMigration'),
    openFolder: (targetPath = '') => callGo('OpenFolder', targetPath),
    openExternalUrl: (rawUrl) => callGo('OpenExternalURL', rawUrl),
    fullCleanup: (options = {}) => callGo('FullCleanup', options),

    // Generic Engine
    engineGetState: (engineId) => callGo('EngineGetState', engineId),
    engineFetchReleases: (engineId) => callGo('EngineFetchReleases', engineId),
    engineInstall: (engineId, options = {}) => callGo('EngineInstall', engineId, options),
    engineSwitch: (engineId, versionId) => callGo('EngineSwitch', engineId, versionId),
    engineCheckUpdates: (engineId) => callGo('EngineCheckUpdates', engineId),
    engineUpdate: (engineId, versionId) => callGo('EngineUpdate', engineId, versionId),
    engineUninstall: (engineId, options = {}) => callGo('EngineUninstall', engineId, options),
    engineSetEnabled: (engineId, enabled) => callGo('EngineSetEnabled', engineId, Boolean(enabled)),
    engineFixPath: (engineId) => callGo('EngineFixPath', engineId),
    engineRemovePath: (engineId) => callGo('EngineRemovePath', engineId),

    // PHP-Specific
    phpGetExtensions: (versionId = '') => callGo('PhpGetExtensions', versionId),
    phpSetExtensionStatus: (payload) => callGo('PhpSetExtensionStatus', payload),
    phpGetDirectives: (versionId = '') => callGo('PhpGetDirectives', versionId),
    phpUpdateDirectives: (payload) => callGo('PhpUpdateDirectives', payload),

    // Go-Specific
    goGetSettings: () => callGo('GoGetSettings'),
    goSetSettings: (updates = {}) => callGo('GoSetSettings', updates),
    goUnsetSettings: (keys = []) => callGo('GoUnsetSettings', keys),
    goMigrateUserEnvOverride: (payload) => callGo('GoMigrateUserEnvOverride', payload),
    goGetTools: () => callGo('GoGetTools'),
    goCheckToolUpdates: () => callGo('GoCheckToolUpdates'),
    goInstallTool: (payload) => callGo('GoInstallTool', payload),
    goUpdateTools: (payload = {}) => callGo('GoUpdateTools', payload),
    goRebuildTools: (payload = {}) => callGo('GoRebuildTools', payload),
    goRemoveTool: (payload) => callGo('GoRemoveTool', payload),
    goToggleBinPath: (payload) => callGo('GoToggleBinPath', payload),

    // Node Package Managers Tool
    pkgmanGetStatus: () => callGo('PkgmanGetStatus'),
    pkgmanGetSettings: (managerId) => callGo('PkgmanGetSettings', managerId),
    pkgmanSetSettings: (payload = {}) => callGo('PkgmanSetSettings', payload),
    pkgmanUnsetSettings: (payload = {}) => callGo('PkgmanUnsetSettings', payload),
    pkgmanGetGlobalPackages: (managerId) => callGo('PkgmanGetGlobalPackages', managerId),
    pkgmanCheckGlobalPackageUpdates: (managerId) => callGo('PkgmanCheckGlobalPackageUpdates', managerId),
    pkgmanInstallGlobalPackage: (payload = {}) => callGo('PkgmanInstallGlobalPackage', payload),
    pkgmanUpdateGlobalPackages: (payload = {}) => callGo('PkgmanUpdateGlobalPackages', payload),
    pkgmanRebuildGlobalPackages: (payload = {}) => callGo('PkgmanRebuildGlobalPackages', payload),
    pkgmanRemoveGlobalPackages: (payload = {}) => callGo('PkgmanRemoveGlobalPackages', payload),
    pkgmanToggleGlobalBinPath: (payload = {}) => callGo('PkgmanToggleGlobalBinPath', payload),
    pkgmanCleanCache: (payload = {}) => callGo('PkgmanCleanCache', payload),
    pkgmanDismissDrift: (managerId) => callGo('PkgmanDismissDrift', managerId),
    pkgmanCleanup: (payload = {}) => callGo('PkgmanCleanup', payload),
    pkgmanCorepackAction: (payload = {}) => callGo('PkgmanCorepackAction', payload),

    // Composer Tool
    composerGetStatus: () => callGo('ComposerGetStatus'),
    composerInstall: () => callGo('ComposerInstall'),
    composerUpdate: () => callGo('ComposerUpdate'),
    composerUninstall: (options = {}) => callGo('ComposerUninstall', options),
    composerGetGlobalPackages: () => callGo('ComposerGetGlobalPackages'),
    composerInstallGlobalPackage: (payload) => callGo('ComposerInstallGlobalPackage', payload),
    composerRemoveGlobalPackage: (payload) => callGo('ComposerRemoveGlobalPackage', payload),
    composerUpdateGlobalPackage: (payload) => callGo('ComposerUpdateGlobalPackage', payload),
    composerToggleGlobalBinPath: (payload) => callGo('ComposerToggleGlobalBinPath', payload),

    // Resilient Event Streams
    onInstallProgress: (callback) => subscribeEvent('install-progress', callback),
    onUpdateProgress: (callback) => subscribeEvent('update-progress', callback),
    onToolProgress: (callback) => subscribeEvent('tool-progress', callback),
    onToolLog: (callback) => subscribeEvent('tool-log', callback)
  };
})();
