// Frontend Application Logic for YAWPS (YAWPS Ain't a Windows PHP-only Switcher)

const ENGINE_METADATA = {
  php: {
    id: 'php',
    displayName: 'PHP',
    exeName: 'php.exe',
    exeCmd: 'php',
    source: 'windows.php.net',
    defaultCapabilities: ['installed', 'download', 'extensions', 'directives', 'env']
  },
  go: {
    id: 'go',
    displayName: 'Go',
    exeName: 'go.exe',
    exeCmd: 'go',
    source: 'go.dev/dl/',
    defaultCapabilities: ['installed', 'download', 'go-settings', 'go-tools', 'env']
  },
  node: {
    id: 'node',
    displayName: 'Node.js',
    exeName: 'node.exe',
    exeCmd: 'node',
    source: 'nodejs.org/dist/',
    defaultCapabilities: ['installed', 'download', 'env']
  },
  dart: {
    id: 'dart',
    displayName: 'Dart',
    exeName: 'dart.exe',
    exeCmd: 'dart',
    source: 'storage.googleapis.com/dart-archive',
    defaultCapabilities: ['installed', 'download', 'env']
  },
  flutter: {
    id: 'flutter',
    displayName: 'Flutter',
    exeName: 'flutter.bat',
    exeCmd: 'flutter',
    source: 'storage.googleapis.com/flutter_infra_release',
    defaultCapabilities: ['installed', 'download', 'env']
  }
};

function getEngineMeta(engineId) {
  const key = String(engineId || 'php').toLowerCase();
  return ENGINE_METADATA[key] || {
    id: key,
    displayName: key.toUpperCase(),
    exeName: `${key}.exe`,
    exeCmd: key,
    source: 'official releases',
    defaultCapabilities: ['installed', 'download', 'env']
  };
}

let appState = {
  workspace: null,
  activeEngineId: 'php',
  engineStates: {},
  remoteReleasesByEngine: {},
  updatesByEngine: {},
  activeSubTabByEngine: {
    php: 'tab-installed',
    go: 'tab-installed',
    node: 'tab-installed',
    dart: 'tab-installed',
    flutter: 'tab-installed'
  },
  engineFilters: {
    php: { type: 'nts', arch: 'x64', branch: 'all' },
    go: { channel: 'stable', arch: 'amd64', branch: 'all', search: '' },
    node: { channel: 'lts', arch: 'x64', search: '', prerelease: false, limit: 30 },
    dart: { channel: 'stable', arch: 'x64', search: '', limit: 30 },
    flutter: { channel: 'stable', arch: 'x64', search: '', limit: 30 }
  },
  phpEngineState: null,
  phpEnabled: true,
  engineEnabled: true,
  activeView: 'engine:php',
  activePhpSubTab: 'tab-installed',
  activePkgmanManager: 'npm',
  activePkgmanSubTab: 'pkgman-tab-packages',
  pkgmanStatus: null,
  pkgmanSettings: null,
  pkgmanPackages: [],
  pkgmanSelection: new Set(),
  pkgmanStatusByManager: {},
  pkgmanSettingsByManager: {},
  pkgmanPackagesByManager: {},
  pkgmanSelectionByManager: {},
  pkgmanConsoleLines: {},
  pkgmanError: null,
  current: null,
  installed: [],
  pathStatus: null,
  osInfo: null,
  remoteReleases: [],
  selectedExtVersion: null,
  selectedDirectivesVersion: null,
  extensions: [],
  directives: {},
  goSettings: null,
  goCgoSelected: '',
  goAllEnvExpanded: false,
  goTools: null,
  updates: [],
  composer: null
};

let currentFlavor = 'nts';
let currentArch = 'x64';
let selectedBranch = 'all';
let selectedCategory = 'all';
let pendingUninstallItem = null;
let pendingUninstallEngineId = 'php';
let toastTimer = null;
let progressHideTimer = null;
let activeConfirmResolver = null;
let workspaceRefreshPromise = null;
const selectedComposerPackages = new Set();

// DOM Element references (resolved lazily on DOMContentLoaded / test init)
let workspaceHealthDotEl = null;
let workspaceHealthTextEl = null;
let migrationAlertBannerEl = null;
let migrationAlertMsgEl = null;
let migrationAlertPathEl = null;
let sidebarEnginesListEl = null;
let sidebarToolsListEl = null;

let engineHeaderLabelEl = null;
let engineActiveVersionNameEl = null;
let engineActiveStatusDotEl = null;
let enginePathStatusPillEl = null;
let enginePathStatusTextEl = null;
let engineQuickSwitchSelectEl = null;
let engineEnableToggleEl = null;
let engineEnableLabelEl = null;
let installedCountBadgeEl = null;

let installedListEl = null;
let installedEmptyEl = null;
let remoteListEl = null;
let extensionsListEl = null;

let progressBannerEl = null;
let progressStageTextEl = null;
let progressPercentTextEl = null;
let progressFillEl = null;
let progressSubTextEl = null;

let toastEl = null;

function initDomRefs() {
  if (typeof document === 'undefined') return;
  workspaceHealthDotEl = document.getElementById('workspace-health-dot');
  workspaceHealthTextEl = document.getElementById('workspace-health-text');
  migrationAlertBannerEl = document.getElementById('migration-alert-banner');
  migrationAlertMsgEl = document.getElementById('migration-alert-message');
  migrationAlertPathEl = document.getElementById('migration-alert-path');
  sidebarEnginesListEl = document.getElementById('sidebar-engines-list');
  sidebarToolsListEl = document.getElementById('sidebar-tools-list');

  engineHeaderLabelEl = document.getElementById('engine-header-label');
  engineActiveVersionNameEl = document.getElementById('engine-active-version-name');
  engineActiveStatusDotEl = document.getElementById('engine-active-status-dot');
  enginePathStatusPillEl = document.getElementById('engine-path-status-pill');
  enginePathStatusTextEl = document.getElementById('engine-path-status-text');
  engineQuickSwitchSelectEl = document.getElementById('engine-quick-switch-select');
  engineEnableToggleEl = document.getElementById('engine-enable-toggle');
  engineEnableLabelEl = document.getElementById('engine-enable-label');
  installedCountBadgeEl = document.getElementById('installed-count-badge');

  installedListEl = document.getElementById('installed-list');
  installedEmptyEl = document.getElementById('installed-empty');
  remoteListEl = document.getElementById('remote-list');
  extensionsListEl = document.getElementById('extensions-list');

  progressBannerEl = document.getElementById('progress-banner');
  progressStageTextEl = document.getElementById('progress-stage-text');
  progressPercentTextEl = document.getElementById('progress-percent-text');
  progressFillEl = document.getElementById('progress-fill');
  progressSubTextEl = document.getElementById('progress-sub-text');

  toastEl = document.getElementById('toast');
}

// Inline SVG Icon Helper (zero external CDN / zero emoji dependencies)
function svgIcon(name, className = 'svg-icon') {
  const attrs = `class="${escapeHtml(className)}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="square" stroke-linejoin="miter" aria-hidden="true"`;
  switch (name) {
    case 'bolt':
      return `<svg ${attrs}><polygon points="13 2 3 14 12 14 11 22 21 10 12 10 13 2"></polygon></svg>`;
    case 'star':
      return `<svg ${attrs}><polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"></polygon></svg>`;
    case 'check':
      return `<svg ${attrs}><polyline points="20 6 9 17 4 12"></polyline></svg>`;
    case 'puzzle':
      return `<svg ${attrs}><rect x="3" y="3" width="7" height="7"></rect><rect x="14" y="3" width="7" height="7"></rect><rect x="14" y="14" width="7" height="7"></rect><rect x="3" y="14" width="7" height="7"></rect></svg>`;
    case 'cube':
      return `<svg ${attrs}><path d="M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z"></path><polyline points="3.27 6.96 12 12.01 20.73 6.96"></polyline><line x1="12" y1="22.08" x2="12" y2="12"></line></svg>`;
    case 'code':
      return `<svg ${attrs}><polyline points="16 18 22 12 16 6"></polyline><polyline points="8 6 2 12 8 18"></polyline></svg>`;
    case 'folder':
      return `<svg ${attrs}><path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"></path></svg>`;
    case 'trash':
      return `<svg ${attrs}><polyline points="3 6 5 6 21 6"></polyline><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path></svg>`;
    case 'download':
      return `<svg ${attrs}><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"></path><polyline points="7 10 12 15 17 10"></polyline><line x1="12" y1="15" x2="12" y2="3"></line></svg>`;
    case 'globe':
      return `<svg ${attrs}><circle cx="12" cy="12" r="10"></circle><line x1="2" y1="12" x2="22" y2="12"></line><path d="M12 2a15.3 15.3 0 0 1 4 10 15.3 15.3 0 0 1-4 10 15.3 15.3 0 0 1-4-10 15.3 15.3 0 0 1 4-10z"></path></svg>`;
    case 'refresh':
      return `<svg ${attrs}><polyline points="23 4 23 10 17 10"></polyline><polyline points="1 20 1 14 7 14"></polyline><path d="M3.51 9a9 9 0 0 1 14.85-3.36L23 10M1 14l4.64 4.36A9 9 0 0 0 20.49 15"></path></svg>`;
    case 'terminal':
      return `<svg ${attrs}><polyline points="4 17 10 11 4 5"></polyline><line x1="12" y1="19" x2="20" y2="19"></line></svg>`;
    case 'sun':
      return `<svg ${attrs}><circle cx="12" cy="12" r="5"></circle><line x1="12" y1="1" x2="12" y2="3"></line><line x1="12" y1="21" x2="12" y2="23"></line><line x1="4.22" y1="4.22" x2="5.64" y2="5.64"></line><line x1="18.36" y1="18.36" x2="19.78" y2="19.78"></line><line x1="1" y1="12" x2="3" y2="12"></line><line x1="21" y1="12" x2="23" y2="12"></line><line x1="4.22" y1="19.78" x2="5.64" y2="18.36"></line><line x1="18.36" y1="5.64" x2="19.78" y2="4.22"></line></svg>`;
    case 'moon':
      return `<svg ${attrs}><path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z"></path></svg>`;
    default:
      return '';
  }
}

function escapeHtml(str) {
  if (str === null || str === undefined) return '';
  return String(str)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;');
}

function buildPackagistUrl(packageName) {
  const segments = String(packageName || '')
    .trim()
    .split('/')
    .filter(Boolean)
    .map((segment) => encodeURIComponent(segment));
  if (segments.length === 0) return '';
  return `https://packagist.org/packages/${segments.join('/')}`;
}

// THEME CONTROLLER (Light / Dark 2-state switch initialized from OS setting)
const THEME_STORAGE_KEY = 'yawps-theme';
let themeMediaQueryList = null;
let themeMediaChangeHandler = null;

function getSystemTheme() {
  if (typeof window !== 'undefined' && typeof window.matchMedia === 'function') {
    return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
  }
  return 'light';
}

function getSavedTheme() {
  try {
    if (typeof window !== 'undefined' && window.localStorage) {
      const saved = window.localStorage.getItem(THEME_STORAGE_KEY);
      if (saved === 'light' || saved === 'dark') {
        return saved;
      }
    }
  } catch (_) {}
  return null;
}

function applyTheme(theme, persist = false) {
  const mode = theme === 'dark' ? 'dark' : 'light';
  if (typeof document !== 'undefined' && document.documentElement) {
    document.documentElement.dataset.theme = mode;
  }

  if (persist) {
    try {
      if (typeof window !== 'undefined' && window.localStorage) {
        window.localStorage.setItem(THEME_STORAGE_KEY, mode);
      }
    } catch (_) {}
  }

  if (typeof document !== 'undefined') {
    const btn = document.getElementById('btn-theme-toggle');
    const iconEl = document.getElementById('theme-toggle-icon');
    const labelEl = document.getElementById('theme-toggle-label');
    const isDark = mode === 'dark';

    if (btn) {
      btn.setAttribute('aria-checked', isDark ? 'true' : 'false');
      const nextHint = isDark ? 'Switch to Light Mode' : 'Switch to Dark Mode';
      btn.setAttribute('title', nextHint);
      btn.setAttribute('aria-label', nextHint);
    }
    if (iconEl) {
      iconEl.innerHTML = svgIcon(isDark ? 'moon' : 'sun');
    }
    if (labelEl) {
      labelEl.textContent = isDark ? 'Dark' : 'Light';
    }
  }

  return mode;
}

function toggleTheme() {
  const current = (typeof document !== 'undefined' && document.documentElement && document.documentElement.dataset.theme === 'dark')
    ? 'dark'
    : 'light';
  return applyTheme(current === 'dark' ? 'light' : 'dark', true);
}

function initTheme() {
  const initial = getSavedTheme() || getSystemTheme();
  applyTheme(initial, false);

  if (typeof document !== 'undefined') {
    const btn = document.getElementById('btn-theme-toggle');
    if (btn) {
      btn.onclick = () => toggleTheme();
    }
  }

  if (typeof window !== 'undefined' && typeof window.matchMedia === 'function') {
    const mql = window.matchMedia('(prefers-color-scheme: dark)');
    if (mql && typeof mql.addEventListener === 'function') {
      if (themeMediaQueryList && themeMediaChangeHandler && typeof themeMediaQueryList.removeEventListener === 'function') {
        themeMediaQueryList.removeEventListener('change', themeMediaChangeHandler);
      }
      themeMediaQueryList = mql;
      themeMediaChangeHandler = (e) => {
        if (!getSavedTheme()) {
          applyTheme(e && e.matches ? 'dark' : 'light', false);
        }
      };
      mql.addEventListener('change', themeMediaChangeHandler);
    }
  }

  return initial;
}

// INIT
if (typeof document !== 'undefined') {
  document.addEventListener('DOMContentLoaded', async () => {
    initDomRefs();
    initTheme();
    setupNavigation();
    setupEventListeners();
    setupProgressListeners();

    await refreshWorkspaceState();
    loadRemoteReleases();
  });
}

// Toast notification helper (cancels overlapping timers)
function showToast(message, isError = false) {
  if (!toastEl && typeof document !== 'undefined') {
    toastEl = document.getElementById('toast');
  }
  if (!toastEl) return;

  if (toastTimer) {
    clearTimeout(toastTimer);
    toastTimer = null;
  }

  toastEl.textContent = message;
  toastEl.classList.remove('hidden', 'toast-error', 'toast-success');
  toastEl.classList.add(isError ? 'toast-error' : 'toast-success');

  toastTimer = setTimeout(() => {
    toastEl.classList.add('hidden');
    toastTimer = null;
  }, 3200);
}

// Brutalist Async Confirmation Modal Helper (replaces native window.confirm)
function showConfirmModal({ title = 'Confirm Action', message = 'Are you sure?', items = [], confirmLabel = 'Confirm' } = {}) {
  const modal = document.getElementById('modal-confirm');
  const titleEl = document.getElementById('modal-confirm-title');
  const descEl = document.getElementById('modal-confirm-desc');
  const listEl = document.getElementById('modal-confirm-list');
  const btnOk = document.getElementById('btn-modal-confirm-ok');

  if (!modal || !titleEl || !descEl || !btnOk) {
    return Promise.resolve(false);
  }

  if (activeConfirmResolver) {
    activeConfirmResolver(false);
    activeConfirmResolver = null;
  }

  titleEl.textContent = title;
  descEl.textContent = message;
  btnOk.textContent = confirmLabel;

  if (listEl) {
    if (Array.isArray(items) && items.length > 0) {
      listEl.innerHTML = items.map((item) => `<li>${escapeHtml(item)}</li>`).join('');
      listEl.classList.remove('hidden');
    } else {
      listEl.innerHTML = '';
      listEl.classList.add('hidden');
    }
  }

  modal.classList.remove('hidden');

  return new Promise((resolve) => {
    activeConfirmResolver = resolve;
  });
}

function resolveConfirmModal(accepted) {
  const modal = document.getElementById('modal-confirm');
  if (modal) modal.classList.add('hidden');
  if (activeConfirmResolver) {
    const resolve = activeConfirmResolver;
    activeConfirmResolver = null;
    resolve(Boolean(accepted));
  }
}

// WORKSPACE VIEW & ENGINE SUB-TAB NAVIGATION
function getActiveEngineId() {
  return appState.activeEngineId || 'php';
}

function getActiveEngineSummary(engineId = getActiveEngineId()) {
  const es = appState.engineStates && appState.engineStates[engineId];
  if (es && es.summary) return es.summary;
  const ws = appState.workspace;
  if (ws && Array.isArray(ws.engines)) {
    const found = ws.engines.find((e) => e && e.id === engineId);
    if (found) return found;
  }
  return null;
}

function getEngineCapabilities(engineId = getActiveEngineId()) {
  const summary = getActiveEngineSummary(engineId);
  if (summary && Array.isArray(summary.capabilities) && summary.capabilities.length > 0) {
    return summary.capabilities;
  }
  return getEngineMeta(engineId).defaultCapabilities;
}

function getSubTabCapability(subTabId) {
  switch (subTabId) {
    case 'tab-installed':
      return 'installed';
    case 'tab-download':
      return 'download';
    case 'tab-extensions':
      return 'extensions';
    case 'tab-directives':
      return 'directives';
    case 'tab-go-settings':
      return 'go-settings';
    case 'tab-go-tools':
      return 'go-tools';
    case 'tab-env':
      return 'env';
    default:
      return '';
  }
}

function syncActiveEngineMirrors(engineId = getActiveEngineId()) {
  const id = String(engineId || 'php').toLowerCase();
  const es = (appState.engineStates && appState.engineStates[id]) || null;
  const summary = getActiveEngineSummary(id);

  const enabled = summary ? Boolean(summary.enabled) : (id === 'php' ? Boolean(appState.phpEnabled) : true);
  appState.engineEnabled = enabled;
  if (id === 'php') {
    appState.phpEngineState = es;
    appState.phpEnabled = enabled;
  }

  if (summary || es) {
    appState.current = summary ? (summary.current || null) : null;
    appState.installed = (es && Array.isArray(es.installed))
      ? es.installed
      : (summary && summary.current ? [summary.current] : []);
    appState.pathStatus = normalizePathStatus(summary ? summary.pathStatus : null);
  }

  if (appState.remoteReleasesByEngine && Object.prototype.hasOwnProperty.call(appState.remoteReleasesByEngine, id)) {
    appState.remoteReleases = appState.remoteReleasesByEngine[id] || [];
  }
  if (appState.updatesByEngine && Object.prototype.hasOwnProperty.call(appState.updatesByEngine, id)) {
    appState.updates = appState.updatesByEngine[id] || [];
  }
}

async function switchWorkspaceView(viewId) {
  if (!viewId) return;
  appState.activeView = viewId;

  const isEngineView = viewId.startsWith('engine:');
  const engineId = isEngineView ? (viewId.slice('engine:'.length) || 'php') : null;
  if (isEngineView && engineId) {
    appState.activeEngineId = engineId;
    syncActiveEngineMirrors(engineId);
  }

  if (typeof document !== 'undefined') {
    const navItems = document.querySelectorAll('.nav-item[data-view]');
    navItems.forEach((btn) => {
      const isMatch = btn.dataset && btn.dataset.view === viewId;
      btn.classList.toggle('active', Boolean(isMatch));
    });

    const targetDomId = viewId === 'tool:composer'
      ? 'view-tool-composer'
      : (viewId === 'tool:pkgman' ? 'view-tool-pkgman' : 'view-engine');
    document.querySelectorAll('.workspace-view').forEach((pane) => {
      pane.classList.toggle('active', pane.id === targetDomId);
    });
  }

  if (viewId === 'tool:composer') {
    await loadComposerTab();
  } else if (viewId === 'tool:pkgman') {
    await loadPkgmanTab();
  } else if (isEngineView && engineId) {
    syncEngineChrome(engineId);
    const caps = getEngineCapabilities(engineId);
    let targetSub = (appState.activeSubTabByEngine && appState.activeSubTabByEngine[engineId]) || 'tab-installed';
    const requiredCap = getSubTabCapability(targetSub);
    if (requiredCap && !caps.includes(requiredCap)) {
      targetSub = 'tab-installed';
    }
    await switchEngineSubTab(targetSub, false);

    if (!appState.remoteReleasesByEngine || !appState.remoteReleasesByEngine[engineId]) {
      loadRemoteReleases(engineId);
    }
  }
}

async function switchEngineSubTab(subTabId, ensureView = true, options = {}) {
  if (!subTabId) return;
  const engineId = getActiveEngineId();
  const caps = getEngineCapabilities(engineId);
  const reqCap = getSubTabCapability(subTabId);
  if (reqCap && !caps.includes(reqCap)) {
    subTabId = 'tab-installed';
  }

  if (!appState.activeSubTabByEngine) {
    appState.activeSubTabByEngine = {};
  }
  appState.activeSubTabByEngine[engineId] = subTabId;
  if (engineId === 'php') {
    appState.activePhpSubTab = subTabId;
  }

  if (typeof document === 'undefined') return;

  if (ensureView) {
    const expectedView = `engine:${engineId}`;
    if (appState.activeView !== expectedView) {
      appState.activeView = expectedView;
      document.querySelectorAll('.nav-item[data-view]').forEach((btn) => {
        btn.classList.toggle('active', Boolean(btn.dataset && btn.dataset.view === expectedView));
      });
      document.querySelectorAll('.workspace-view').forEach((pane) => {
        pane.classList.toggle('active', pane.id === 'view-engine');
      });
      syncEngineChrome(engineId);
    }
  }

  document.querySelectorAll('.sub-tab-btn[data-subtab]').forEach((btn) => {
    const active = Boolean(btn.dataset && btn.dataset.subtab === subTabId);
    btn.classList.toggle('active', active);
    btn.setAttribute('aria-selected', active ? 'true' : 'false');
  });

  document.querySelectorAll('.sub-tab-pane').forEach((pane) => {
    pane.classList.toggle('active', pane.id === subTabId);
  });

  if (subTabId === 'tab-installed') {
    if (!options || !options.skipRefresh) {
      await refreshEngineState(engineId);
    }
  } else if (subTabId === 'tab-download') {
    if (!appState.remoteReleasesByEngine || !appState.remoteReleasesByEngine[engineId]) {
      await loadRemoteReleases(engineId);
    } else {
      renderRemoteList();
    }
  } else if (subTabId === 'tab-extensions') {
    await loadExtensions();
  } else if (subTabId === 'tab-directives') {
    await loadDirectives();
  } else if (subTabId === 'tab-go-settings') {
    await loadGoSettings();
  } else if (subTabId === 'tab-go-tools') {
    await loadGoTools();
  } else if (subTabId === 'tab-env') {
    renderEnvironmentTab();
  }
}

async function switchPhpSubTab(subTabId, ensureView = true, options = {}) {
  return switchEngineSubTab(subTabId, ensureView, options);
}

function setupNavigation() {
  if (typeof document === 'undefined') return;

  const navMenu = document.querySelector('.nav-menu');
  if (navMenu) {
    navMenu.addEventListener('click', async (e) => {
      const item = e.target && typeof e.target.closest === 'function'
        ? e.target.closest('.nav-item[data-view]')
        : null;
      if (item && item.dataset && item.dataset.view) {
        await switchWorkspaceView(item.dataset.view);
      }
    });
  }

  document.querySelectorAll('.sub-tab-btn[data-subtab]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      const subTabId = btn.dataset && btn.dataset.subtab;
      if (subTabId) {
        await switchEngineSubTab(subTabId, false);
      }
    });
  });
}

// SETUP EVENT LISTENERS
function setupEventListeners() {
  if (typeof document === 'undefined') return;

  const btnRefresh = document.getElementById('btn-refresh');
  if (btnRefresh) {
    btnRefresh.addEventListener('click', async () => {
      await refreshWorkspaceState();
      if (appState.activeView === 'tool:composer') {
        await loadComposerTab(true);
      } else if (appState.activeView === 'tool:pkgman') {
        await loadPkgmanTab(true);
      } else {
        await loadRemoteReleases(getActiveEngineId());
      }
      showToast('Refreshed workspace status');
    });
  }

  const btnOpenRoot = document.getElementById('btn-open-root-folder');
  if (btnOpenRoot) {
    btnOpenRoot.addEventListener('click', () => {
      window.api.openFolder('');
    });
  }

  const btnRetryMigration = document.getElementById('btn-retry-migration');
  if (btnRetryMigration) {
    btnRetryMigration.addEventListener('click', async () => {
      await handleRetryMigration();
    });
  }

  if (engineQuickSwitchSelectEl) {
    engineQuickSwitchSelectEl.addEventListener('change', async (e) => {
      if (e.target.value) {
        await handleSwitchVersion(e.target.value);
      }
    });
  }

  if (engineEnableToggleEl) {
    engineEnableToggleEl.addEventListener('change', async (e) => {
      await handleToggleEngineEnabled(Boolean(e.target.checked));
    });
  }

  const btnCheckUpdates = document.getElementById('btn-check-updates-main');
  if (btnCheckUpdates) {
    btnCheckUpdates.addEventListener('click', async () => {
      await checkForUpdates(true);
    });
  }

  const btnGoDownload = document.getElementById('btn-go-download');
  if (btnGoDownload) {
    btnGoDownload.addEventListener('click', () => {
      switchEngineSubTab('tab-download');
    });
  }

  const btnEmptyBrowse = document.getElementById('btn-empty-browse-releases');
  if (btnEmptyBrowse) {
    btnEmptyBrowse.addEventListener('click', () => {
      switchEngineSubTab('tab-download');
    });
  }

  // PHP Flavor toggle
  const btnNts = document.getElementById('btn-flavor-nts');
  const btnTs = document.getElementById('btn-flavor-ts');
  if (btnNts && btnTs) {
    btnNts.addEventListener('click', () => {
      currentFlavor = 'nts';
      appState.engineFilters.php.type = 'nts';
      btnNts.classList.add('active');
      btnTs.classList.remove('active');
      renderRemoteList();
    });

    btnTs.addEventListener('click', () => {
      currentFlavor = 'ts';
      appState.engineFilters.php.type = 'ts';
      btnTs.classList.add('active');
      btnNts.classList.remove('active');
      renderRemoteList();
    });
  }

  // PHP Architecture toggle (x64 / x86)
  const btnArchX64 = document.getElementById('btn-arch-x64');
  const btnArchX86 = document.getElementById('btn-arch-x86');
  if (btnArchX64 && btnArchX86) {
    btnArchX64.addEventListener('click', () => {
      currentArch = 'x64';
      appState.engineFilters.php.arch = 'x64';
      btnArchX64.classList.add('active');
      btnArchX86.classList.remove('active');
      renderRemoteList();
    });

    btnArchX86.addEventListener('click', () => {
      currentArch = 'x86';
      appState.engineFilters.php.arch = 'x86';
      btnArchX86.classList.add('active');
      btnArchX64.classList.remove('active');
      renderRemoteList();
    });
  }

  // PHP Branch chips (delegated so dynamically generated chips stay active)
  const branchChipsEl = document.getElementById('branch-chips');
  if (branchChipsEl) {
    branchChipsEl.addEventListener('click', (e) => {
      const chip = e.target && typeof e.target.closest === 'function' ? e.target.closest('.chip') : null;
      if (!chip) return;
      branchChipsEl.querySelectorAll('.chip').forEach((c) => c.classList.remove('active'));
      chip.classList.add('active');
      selectedBranch = chip.dataset.branch || 'all';
      appState.engineFilters.php.branch = selectedBranch;
      renderRemoteList();
    });
  }

  // Go Channel toggle (Stable Only vs All incl. RC & Beta)
  const btnGoStable = document.getElementById('btn-go-channel-stable');
  const btnGoAll = document.getElementById('btn-go-channel-all');
  if (btnGoStable && btnGoAll) {
    btnGoStable.addEventListener('click', () => {
      appState.engineFilters.go.channel = 'stable';
      btnGoStable.classList.add('active');
      btnGoAll.classList.remove('active');
      syncGoBranchSelect(appState.remoteReleasesByEngine.go || []);
      renderRemoteList();
    });
    btnGoAll.addEventListener('click', () => {
      appState.engineFilters.go.channel = 'all';
      btnGoAll.classList.add('active');
      btnGoStable.classList.remove('active');
      syncGoBranchSelect(appState.remoteReleasesByEngine.go || []);
      renderRemoteList();
    });
  }

  // Go Architecture toggle (amd64 / 386 / arm64)
  const goArchBtns = [
    { id: 'btn-go-arch-amd64', arch: 'amd64' },
    { id: 'btn-go-arch-386', arch: '386' },
    { id: 'btn-go-arch-arm64', arch: 'arm64' }
  ];
  goArchBtns.forEach(({ id, arch }) => {
    const btn = document.getElementById(id);
    if (btn) {
      btn.addEventListener('click', () => {
        appState.engineFilters.go.arch = arch;
        goArchBtns.forEach((entry) => {
          const el = document.getElementById(entry.id);
          if (el) el.classList.toggle('active', entry.arch === arch);
        });
        renderRemoteList();
      });
    }
  });

  // Go compact branch selector and search
  const goSearchInput = document.getElementById('go-release-search');
  if (goSearchInput) {
    goSearchInput.addEventListener('input', (e) => {
      appState.engineFilters.go.search = e.target.value || '';
      renderRemoteList();
    });
  }
  const goBranchSelect = document.getElementById('go-branch-select');
  if (goBranchSelect) {
    goBranchSelect.addEventListener('change', (e) => {
      appState.engineFilters.go.branch = e.target.value || 'all';
      renderRemoteList();
    });
  }

  // Node channel, pre-release, architecture, search and limit filters
  const nodeChannelButtons = [
    { channel: 'lts', id: 'btn-node-channel-lts' },
    { channel: 'current', id: 'btn-node-channel-current' },
    { channel: 'all', id: 'btn-node-channel-all' }
  ];
  nodeChannelButtons.forEach(({ channel, id }) => {
    const btn = document.getElementById(id);
    if (!btn) return;
    btn.addEventListener('click', () => {
      appState.engineFilters.node.channel = channel;
      nodeChannelButtons.forEach((entry) => {
        const el = document.getElementById(entry.id);
        if (el) {
          el.classList.toggle('active', entry.channel === channel);
          el.setAttribute('aria-pressed', entry.channel === channel ? 'true' : 'false');
        }
      });
      renderRemoteList();
    });
  });

  const nodePrereleaseToggle = document.getElementById('node-prerelease-toggle');
  if (nodePrereleaseToggle) {
    nodePrereleaseToggle.addEventListener('change', (e) => {
      appState.engineFilters.node.prerelease = Boolean(e.target.checked);
      renderRemoteList();
    });
  }

  ['x64', 'arm64', 'x86'].forEach((arch) => {
    const btn = document.getElementById(`btn-node-arch-${arch}`);
    if (!btn) return;
    btn.addEventListener('click', () => {
      appState.engineFilters.node.arch = arch;
      ['x64', 'arm64', 'x86'].forEach((entry) => {
        const el = document.getElementById(`btn-node-arch-${entry}`);
        if (el) {
          el.classList.toggle('active', entry === arch);
          el.setAttribute('aria-pressed', entry === arch ? 'true' : 'false');
        }
      });
      renderRemoteList();
    });
  });

  const nodeSearchInput = document.getElementById('node-release-search');
  if (nodeSearchInput) {
    nodeSearchInput.addEventListener('input', (e) => {
      appState.engineFilters.node.search = e.target.value || '';
      renderRemoteList();
    });
  }

  const nodeLimitSelect = document.getElementById('node-release-limit');
  if (nodeLimitSelect) {
    nodeLimitSelect.addEventListener('change', (e) => {
      const value = Number(e.target.value);
      appState.engineFilters.node.limit = Number.isFinite(value) ? value : 30;
      renderRemoteList();
    });
  }

  // Dart channel, architecture, search, and limit filters
  [
    { channel: 'stable', id: 'btn-dart-channel-stable' },
    { channel: 'beta', id: 'btn-dart-channel-beta' },
    { channel: 'all', id: 'btn-dart-channel-all' }
  ].forEach(({ channel, id }) => {
    const btn = document.getElementById(id);
    if (!btn) return;
    btn.addEventListener('click', () => {
      if (!appState.engineFilters.dart) appState.engineFilters.dart = { channel: 'stable', arch: 'x64', search: '', limit: 30 };
      appState.engineFilters.dart.channel = channel;
      syncDartFilterControls();
      renderRemoteList();
    });
  });

  ['x64', 'arm64', 'ia32'].forEach((arch) => {
    const btn = document.getElementById(`btn-dart-arch-${arch}`);
    if (!btn) return;
    btn.addEventListener('click', () => {
      if (!appState.engineFilters.dart) appState.engineFilters.dart = { channel: 'stable', arch: 'x64', search: '', limit: 30 };
      appState.engineFilters.dart.arch = arch;
      syncDartFilterControls();
      renderRemoteList();
    });
  });

  const dartSearchInput = document.getElementById('dart-release-search');
  if (dartSearchInput) {
    dartSearchInput.addEventListener('input', (e) => {
      if (!appState.engineFilters.dart) appState.engineFilters.dart = { channel: 'stable', arch: 'x64', search: '', limit: 30 };
      appState.engineFilters.dart.search = e.target.value || '';
      renderRemoteList();
    });
  }

  const dartLimitSelect = document.getElementById('dart-release-limit');
  if (dartLimitSelect) {
    dartLimitSelect.addEventListener('change', (e) => {
      if (!appState.engineFilters.dart) appState.engineFilters.dart = { channel: 'stable', arch: 'x64', search: '', limit: 30 };
      const value = Number(e.target.value);
      appState.engineFilters.dart.limit = Number.isFinite(value) ? value : 30;
      renderRemoteList();
    });
  }

  // Flutter channel, search, and limit filters
  [
    { channel: 'stable', id: 'btn-flutter-channel-stable' },
    { channel: 'beta', id: 'btn-flutter-channel-beta' },
    { channel: 'all', id: 'btn-flutter-channel-all' }
  ].forEach(({ channel, id }) => {
    const btn = document.getElementById(id);
    if (!btn) return;
    btn.addEventListener('click', () => {
      if (!appState.engineFilters.flutter) appState.engineFilters.flutter = { channel: 'stable', arch: 'x64', search: '', limit: 30 };
      appState.engineFilters.flutter.channel = channel;
      syncFlutterFilterControls();
      renderRemoteList();
    });
  });

  const flutterSearchInput = document.getElementById('flutter-release-search');
  if (flutterSearchInput) {
    flutterSearchInput.addEventListener('input', (e) => {
      if (!appState.engineFilters.flutter) appState.engineFilters.flutter = { channel: 'stable', arch: 'x64', search: '', limit: 30 };
      appState.engineFilters.flutter.search = e.target.value || '';
      renderRemoteList();
    });
  }

  const flutterLimitSelect = document.getElementById('flutter-release-limit');
  if (flutterLimitSelect) {
    flutterLimitSelect.addEventListener('change', (e) => {
      if (!appState.engineFilters.flutter) appState.engineFilters.flutter = { channel: 'stable', arch: 'x64', search: '', limit: 30 };
      const value = Number(e.target.value);
      appState.engineFilters.flutter.limit = Number.isFinite(value) ? value : 30;
      renderRemoteList();
    });
  }

  // Extensions filter & search (delegated category chips)
  const extSearchInput = document.getElementById('ext-search-input');
  if (extSearchInput) {
    extSearchInput.addEventListener('input', () => {
      renderExtensionsList();
    });
  }

  const extCategoryChipsEl = document.getElementById('ext-category-chips');
  if (extCategoryChipsEl) {
    extCategoryChipsEl.addEventListener('click', (e) => {
      const chip = e.target && typeof e.target.closest === 'function' ? e.target.closest('.chip') : null;
      if (!chip) return;
      extCategoryChipsEl.querySelectorAll('.chip').forEach((c) => c.classList.remove('active'));
      chip.classList.add('active');
      selectedCategory = chip.dataset.cat || 'all';
      renderExtensionsList();
    });
  }

  const extVersionSelect = document.getElementById('ext-version-select');
  if (extVersionSelect) {
    extVersionSelect.addEventListener('change', (e) => {
      appState.selectedExtVersion = e.target.value;
      loadExtensions();
    });
  }

  const btnEnableCommonExts = document.getElementById('btn-enable-common-exts');
  if (btnEnableCommonExts) {
    btnEnableCommonExts.addEventListener('click', async () => {
      await enableCommonWebExtensions();
    });
  }

  // Directives version select & presets
  const directivesVersionSelect = document.getElementById('directives-version-select');
  if (directivesVersionSelect) {
    directivesVersionSelect.addEventListener('change', (e) => {
      appState.selectedDirectivesVersion = e.target.value;
      loadDirectives();
    });
  }

  document.querySelectorAll('.preset-buttons button').forEach((btn) => {
    btn.addEventListener('click', () => {
      const targetId = btn.parentElement.dataset.target;
      const input = document.getElementById(targetId);
      if (input && !input.disabled) {
        input.value = btn.dataset.val;
      }
    });
  });

  const switchDisplayErrors = document.getElementById('switch-display-errors');
  if (switchDisplayErrors) {
    switchDisplayErrors.addEventListener('change', (e) => {
      const lbl = document.getElementById('display-errors-label');
      if (lbl) lbl.textContent = e.target.checked ? 'On' : 'Off';
    });
  }

  const switchOpcacheEnable = document.getElementById('switch-opcache-enable');
  if (switchOpcacheEnable) {
    switchOpcacheEnable.addEventListener('change', (e) => {
      const lbl = document.getElementById('opcache-enable-label');
      if (lbl) lbl.textContent = e.target.checked ? 'On' : 'Off';
    });
  }

  const btnSaveDirectives = document.getElementById('btn-save-directives');
  if (btnSaveDirectives) {
    btnSaveDirectives.addEventListener('click', async () => {
      await saveDirectives();
    });
  }

  // Go Settings event listeners
  const btnGoOpenEnvFolder = document.getElementById('btn-go-open-env-folder');
  if (btnGoOpenEnvFolder) {
    btnGoOpenEnvFolder.addEventListener('click', () => {
      openGoEnvFolder();
    });
  }

  const btnGoSaveSettings = document.getElementById('btn-go-save-settings');
  if (btnGoSaveSettings) {
    btnGoSaveSettings.addEventListener('click', async () => {
      await saveGoSettings();
    });
  }

  ['GOPATH', 'GOMODCACHE'].forEach((key) => {
    const btn = document.getElementById(`btn-go-open-${key}`);
    if (btn) {
      btn.addEventListener('click', () => {
        const inp = document.getElementById(`input-go-${key}`);
        const target = inp ? inp.value.trim() : '';
        if (target) {
          window.api.openFolder(target);
        }
      });
    }
  });

  document.querySelectorAll('#go-cgo-group button[data-cgo]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (btn.disabled) return;
      setGoCgoSelection(btn.dataset.cgo || '', false);
    });
  });

  document.querySelectorAll('[data-go-reset]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      if (btn.disabled) return;
      const key = btn.dataset.goReset;
      if (key) await resetGoSetting(key);
    });
  });

  document.querySelectorAll('[data-go-migrate]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      if (btn.disabled) return;
      const key = btn.dataset.goMigrate;
      if (key) await handleMigrateGoOverride(key);
    });
  });

  const btnToggleGoAllEnv = document.getElementById('btn-toggle-go-all-env');
  if (btnToggleGoAllEnv) {
    btnToggleGoAllEnv.addEventListener('click', () => {
      appState.goAllEnvExpanded = !appState.goAllEnvExpanded;
      renderGoAllEnvInspector();
    });
  }

  const goEnvSearchEl = document.getElementById('go-env-search');
  if (goEnvSearchEl) {
    goEnvSearchEl.addEventListener('input', () => {
      renderGoAllEnvInspector();
    });
  }

  const goEnvChangedOnlyEl = document.getElementById('go-env-changed-only');
  if (goEnvChangedOnlyEl) {
    goEnvChangedOnlyEl.addEventListener('change', () => {
      renderGoAllEnvInspector();
    });
  }

  // Go Global Tools handlers
  const btnGoToolsCheckUpdates = document.getElementById('btn-go-tools-check-updates');
  if (btnGoToolsCheckUpdates) {
    btnGoToolsCheckUpdates.addEventListener('click', async () => {
      await handleGoToolsCheckUpdates();
    });
  }

  const btnGoToolsOpenBin = document.getElementById('btn-go-tools-open-bin');
  if (btnGoToolsOpenBin) {
    btnGoToolsOpenBin.addEventListener('click', () => {
      openGoToolsBinFolder();
    });
  }

  const btnGoToolsTogglePath = document.getElementById('btn-go-tools-toggle-path');
  if (btnGoToolsTogglePath) {
    btnGoToolsTogglePath.addEventListener('click', async () => {
      await handleGoToggleBinPath();
    });
  }

  const btnGoToolInstall = document.getElementById('btn-go-tool-install');
  if (btnGoToolInstall) {
    btnGoToolInstall.addEventListener('click', async () => {
      await handleGoInstallTool();
    });
  }

  const inputGoToolPkg = document.getElementById('input-go-tool-pkg');
  if (inputGoToolPkg) {
    inputGoToolPkg.addEventListener('keydown', async (e) => {
      if (e.key === 'Enter') {
        await handleGoInstallTool();
      }
    });
  }

  document.querySelectorAll('.go-tool-chip').forEach((chip) => {
    chip.addEventListener('click', () => {
      const targetPkg = chip.dataset && chip.dataset.goPkg;
      const input = document.getElementById('input-go-tool-pkg');
      if (input && targetPkg) {
        input.value = targetPkg;
        if (typeof input.focus === 'function') input.focus();
      }
    });
  });

  const goToolsSearchEl = document.getElementById('go-tools-search');
  if (goToolsSearchEl) {
    goToolsSearchEl.addEventListener('input', () => {
      renderGoTools();
    });
  }

  const btnGoToolsRebuildStale = document.getElementById('btn-go-tools-rebuild-stale');
  if (btnGoToolsRebuildStale) {
    btnGoToolsRebuildStale.addEventListener('click', async () => {
      await handleGoRebuildTools([], true);
    });
  }

  const btnGoToolsUpdateAll = document.getElementById('btn-go-tools-update-all');
  if (btnGoToolsUpdateAll) {
    btnGoToolsUpdateAll.addEventListener('click', async () => {
      await handleGoUpdateTools([]);
    });
  }

  const btnGoToolsConsoleClear = document.getElementById('btn-go-tools-console-clear');
  if (btnGoToolsConsoleClear) {
    btnGoToolsConsoleClear.addEventListener('click', () => {
      clearGoToolsConsoleLog();
    });
  }

  const btnGoToolsConsoleClose = document.getElementById('btn-go-tools-console-close');
  if (btnGoToolsConsoleClose) {
    btnGoToolsConsoleClose.addEventListener('click', () => {
      closeGoToolsConsoleDrawer();
    });
  }

  // Fix path for active engine
  const btnFixPath = document.getElementById('btn-fix-path');
  if (btnFixPath) {
    btnFixPath.addEventListener('click', async () => {
      const engineId = getActiveEngineId();
      const meta = getEngineMeta(engineId);
      try {
        const newStatus = await window.api.engineFixPath(engineId);
        appState.pathStatus = normalizePathStatus(newStatus);
        updatePathStatusUI();
        renderEnvironmentTab();
        await refreshWorkspaceState();
        showToast(`Added YAWPS ${meta.displayName} directory to User PATH!`);
      } catch (err) {
        showToast(`Error: ${err.message}`, true);
      }
    });
  }

  // Remove path for active engine
  const btnRemovePath = document.getElementById('btn-remove-path');
  if (btnRemovePath) {
    btnRemovePath.addEventListener('click', async () => {
      const engineId = getActiveEngineId();
      const meta = getEngineMeta(engineId);
      try {
        const newStatus = await window.api.engineRemovePath(engineId);
        appState.pathStatus = normalizePathStatus(newStatus);
        updatePathStatusUI();
        renderEnvironmentTab();
        await refreshWorkspaceState();
        showToast(`Removed ${meta.displayName} from User PATH and unlinked junction.`);
      } catch (err) {
        showToast(`Error: ${err.message}`, true);
      }
    });
  }

  // Uninstall modal events
  const modalUninstall = document.getElementById('modal-uninstall');
  const btnModalCancel = document.getElementById('btn-modal-cancel');
  const btnModalConfirm = document.getElementById('btn-modal-confirm-uninstall');

  if (btnModalCancel) {
    btnModalCancel.addEventListener('click', () => {
      modalUninstall.classList.add('hidden');
      pendingUninstallItem = null;
    });
  }

  if (modalUninstall) {
    modalUninstall.addEventListener('click', (e) => {
      if (e.target === modalUninstall) {
        modalUninstall.classList.add('hidden');
        pendingUninstallItem = null;
      }
    });
  }

  if (btnModalConfirm) {
    btnModalConfirm.addEventListener('click', async () => {
      if (!pendingUninstallItem) return;
      const cleanCache = document.getElementById('modal-uninstall-clean-cache').checked;
      const targetItem = pendingUninstallItem;
      const targetEngineId = pendingUninstallEngineId || getActiveEngineId();
      const meta = getEngineMeta(targetEngineId);
      modalUninstall.classList.add('hidden');
      pendingUninstallItem = null;

      try {
        showToast(`Uninstalling ${meta.displayName} ${targetItem.version}...`);
        const res = await window.api.engineUninstall(targetEngineId, {
          versionId: targetItem.id,
          cleanCache
        });

        await refreshWorkspaceState();
        renderRemoteList();

        const ver = (res && res.target && res.target.version) || targetItem.version || targetItem.id;
        let msg = `Uninstalled ${meta.displayName} ${ver}`;
        if (res && res.switchedTo && res.switchedTo.version) {
          msg += ` (Switched active to ${res.switchedTo.version})`;
        }
        showToast(msg);
      } catch (err) {
        showToast(`Uninstall failed: ${err.message}`, true);
      }
    });
  }

  // Generic confirmation modal events
  const modalConfirm = document.getElementById('modal-confirm');
  const btnModalConfirmCancel = document.getElementById('btn-modal-confirm-cancel');
  const btnModalConfirmOk = document.getElementById('btn-modal-confirm-ok');

  if (btnModalConfirmCancel) {
    btnModalConfirmCancel.addEventListener('click', () => resolveConfirmModal(false));
  }
  if (btnModalConfirmOk) {
    btnModalConfirmOk.addEventListener('click', () => resolveConfirmModal(true));
  }
  if (modalConfirm) {
    modalConfirm.addEventListener('click', (e) => {
      if (e.target === modalConfirm) {
        resolveConfirmModal(false);
      }
    });
  }

  // ==========================================
  // COMPOSER TOOL EVENT LISTENERS
  // ==========================================
  const btnCompRefresh = document.getElementById('btn-composer-refresh');
  if (btnCompRefresh) {
    btnCompRefresh.addEventListener('click', async () => {
      await loadComposerTab(true);
      showToast('Refreshed Composer status');
    });
  }

  const btnCompInstall = document.getElementById('btn-composer-install');
  if (btnCompInstall) {
    btnCompInstall.addEventListener('click', async () => {
      if (isComposerDependencyBlocked()) {
        showToast('Composer requires an active enabled PHP engine.', true);
        return;
      }
      try {
        showToast('Downloading and installing official Composer...');
        const res = await window.api.composerInstall();
        if (res && res.success) {
          showToast('Composer installed successfully!');
          await refreshWorkspaceState();
          await loadComposerTab(true);
        } else {
          showToast(`Installation error: ${res ? res.error : 'Unknown'}`, true);
        }
      } catch (err) {
        showToast(`Error installing Composer: ${err.message}`, true);
      }
    });
  }

  const btnCompUpdate = document.getElementById('btn-composer-update');
  if (btnCompUpdate) {
    btnCompUpdate.addEventListener('click', async () => {
      if (isComposerDependencyBlocked()) {
        showToast('Composer requires an active enabled PHP engine.', true);
        return;
      }
      try {
        showToast('Updating Composer...');
        const res = await window.api.composerUpdate();
        if (res && res.success) {
          showToast('Composer updated successfully!');
          await refreshWorkspaceState();
          await loadComposerTab(true);
        } else {
          showToast(`Update error: ${res ? res.error : 'Unknown'}`, true);
        }
      } catch (err) {
        showToast(`Error updating Composer: ${err.message}`, true);
      }
    });
  }

  const modalComposerUninstall = document.getElementById('modal-composer-uninstall');
  const btnModalComposerCancel = document.getElementById('btn-modal-composer-cancel');
  const btnModalComposerConfirm = document.getElementById('btn-modal-composer-confirm');
  const btnComposerUninstallModal = document.getElementById('btn-composer-uninstall-modal');

  if (btnComposerUninstallModal && modalComposerUninstall) {
    btnComposerUninstallModal.addEventListener('click', () => {
      modalComposerUninstall.classList.remove('hidden');
    });
  }

  if (btnModalComposerCancel && modalComposerUninstall) {
    btnModalComposerCancel.addEventListener('click', () => {
      modalComposerUninstall.classList.add('hidden');
    });
  }

  if (modalComposerUninstall) {
    modalComposerUninstall.addEventListener('click', (e) => {
      if (e.target === modalComposerUninstall) {
        modalComposerUninstall.classList.add('hidden');
      }
    });
  }

  // Close open modals on Escape
  document.addEventListener('keydown', (e) => {
    if (e.key !== 'Escape') return;
    if (modalConfirm && !modalConfirm.classList.contains('hidden')) {
      resolveConfirmModal(false);
    } else if (modalUninstall && !modalUninstall.classList.contains('hidden')) {
      modalUninstall.classList.add('hidden');
      pendingUninstallItem = null;
    } else if (modalComposerUninstall && !modalComposerUninstall.classList.contains('hidden')) {
      modalComposerUninstall.classList.add('hidden');
    } else if (modalPkgmanCleanup && !modalPkgmanCleanup.classList.contains('hidden')) {
      closePkgmanCleanupModal();
    }
  });

  if (btnModalComposerConfirm && modalComposerUninstall) {
    btnModalComposerConfirm.addEventListener('click', async () => {
      const removeBin = document.getElementById('chk-composer-rem-bin').checked;
      const removeFromPath = document.getElementById('chk-composer-rem-path').checked;
      const cleanCache = document.getElementById('chk-composer-clean-cache').checked;
      const purgePackages = document.getElementById('chk-composer-purge-packages').checked;
      const removeGlobalBinFromPath = document.getElementById('chk-composer-rem-global-bin').checked;

      modalComposerUninstall.classList.add('hidden');

      try {
        showToast('Removing Composer cleanly...');
        const res = await window.api.composerUninstall({
          removeBin,
          removeFromPath,
          cleanCache,
          purgePackages,
          removeGlobalBinFromPath
        });
        showToast(res && res.message ? res.message : 'Composer removed cleanly!');
        await refreshWorkspaceState();
        await loadComposerTab(true);
      } catch (err) {
        showToast(`Uninstall failed: ${err.message}`, true);
      }
    });
  }

  const btnComposerOpenFolder = document.getElementById('btn-composer-open-folder');
  if (btnComposerOpenFolder) {
    btnComposerOpenFolder.addEventListener('click', () => {
      if (appState.composer && appState.composer.status && appState.composer.status.composerHome) {
        window.api.openFolder(appState.composer.status.composerHome);
      } else {
        window.api.openFolder('');
      }
    });
  }

  const btnToggleGlobalBin = document.getElementById('btn-toggle-global-bin-path');
  if (btnToggleGlobalBin) {
    btnToggleGlobalBin.addEventListener('click', async () => {
      try {
        const isCurrentlyIn = appState.composer && appState.composer.status && appState.composer.status.isGlobalBinInPath;
        await window.api.composerToggleGlobalBinPath({ enable: !isCurrentlyIn });
        showToast(!isCurrentlyIn ? 'Added Composer Global Bin to User PATH!' : 'Removed Global Bin from User PATH');
        await loadComposerTab(true);
      } catch (err) {
        showToast(`Error: ${err.message}`, true);
      }
    });
  }

  const btnPkgRequire = document.getElementById('btn-pkg-require');
  if (btnPkgRequire) {
    btnPkgRequire.addEventListener('click', async () => {
      const pkgName = document.getElementById('input-pkg-name').value;
      const pkgVersion = document.getElementById('input-pkg-version').value;
      await handleInstallComposerPackage(pkgName, pkgVersion);
    });
  }

  const inputPkgName = document.getElementById('input-pkg-name');
  if (inputPkgName) {
    inputPkgName.addEventListener('keydown', async (e) => {
      if (e.key === 'Enter') {
        const pkgName = document.getElementById('input-pkg-name').value;
        const pkgVersion = document.getElementById('input-pkg-version').value;
        await handleInstallComposerPackage(pkgName, pkgVersion);
      }
    });
  }

  document.querySelectorAll('.tool-chip').forEach((chip) => {
    chip.addEventListener('click', () => {
      const pkg = chip.dataset.pkg;
      const input = document.getElementById('input-pkg-name');
      if (input) {
        input.value = pkg;
        const verInput = document.getElementById('input-pkg-version');
        if (verInput) verInput.value = '';
        input.focus();
      }
    });
  });

  const inputPkgSearch = document.getElementById('input-pkg-search');
  if (inputPkgSearch) {
    inputPkgSearch.addEventListener('input', (e) => {
      renderComposerPackages(e.target.value);
    });
  }

  const selectAllCb = document.getElementById('composer-select-all');
  if (selectAllCb) {
    selectAllCb.addEventListener('change', (e) => {
      const isChecked = e.target.checked;
      const inputSearch = document.getElementById('input-pkg-search');
      const filter = inputSearch ? inputSearch.value : '';
      const packages = (appState.composer && appState.composer.packages) ? appState.composer.packages : [];
      const normalizedFilter = filter.toLowerCase().trim();
      const visiblePackages = packages.filter((p) => {
        if (!normalizedFilter) return true;
        return (p.name || '').toLowerCase().includes(normalizedFilter) ||
               (p.description || '').toLowerCase().includes(normalizedFilter);
      });

      if (isChecked) {
        visiblePackages.forEach((p) => selectedComposerPackages.add(p.name));
      } else {
        visiblePackages.forEach((p) => selectedComposerPackages.delete(p.name));
      }
      renderComposerPackages(filter);
    });
  }

  const btnUpdateSelected = document.getElementById('btn-composer-update-selected');
  if (btnUpdateSelected) {
    btnUpdateSelected.addEventListener('click', async () => {
      const selected = Array.from(selectedComposerPackages);
      if (selected.length === 0) return;
      await handleUpdateComposerPackages(selected);
    });
  }

  const btnRemoveSelected = document.getElementById('btn-composer-remove-selected');
  if (btnRemoveSelected) {
    btnRemoveSelected.addEventListener('click', async () => {
      const selected = Array.from(selectedComposerPackages);
      if (selected.length === 0) return;
      await handleRemoveComposerPackages(selected);
    });
  }

  const btnClearSelection = document.getElementById('btn-composer-clear-selection');
  if (btnClearSelection) {
    btnClearSelection.addEventListener('click', () => {
      selectedComposerPackages.clear();
      const inputSearch = document.getElementById('input-pkg-search');
      renderComposerPackages(inputSearch ? inputSearch.value : '');
    });
  }

  const btnUpdateAll = document.getElementById('btn-composer-update-all');
  if (btnUpdateAll) {
    btnUpdateAll.addEventListener('click', async () => {
      await handleUpdateComposerPackage('');
    });
  }

  const btnConsoleClear = document.getElementById('btn-console-clear');
  if (btnConsoleClear) {
    btnConsoleClear.addEventListener('click', () => {
      clearConsoleLog();
    });
  }

  const btnConsoleClose = document.getElementById('btn-console-close');
  if (btnConsoleClose) {
    btnConsoleClose.addEventListener('click', () => {
      closeConsoleDrawer();
    });
  }

  // ==========================================
  // NODE PACKAGE MANAGERS TOOL EVENT LISTENERS
  // ==========================================
  const btnPkgmanRefresh = document.getElementById('btn-pkgman-refresh');
  if (btnPkgmanRefresh) {
    btnPkgmanRefresh.addEventListener('click', async () => {
      await loadPkgmanTab(true);
      showToast('Refreshed Node Package Managers status');
    });
  }

  ['npm', 'pnpm', 'yarn'].forEach((manager) => {
    const btn = document.getElementById(`pkgman-manager-btn-${manager}`);
    if (btn) {
      btn.addEventListener('click', () => setActivePkgmanManager(manager));
    }
  });

  const pkgmanSubTabs = [
    { tab: 'pkgman-tab-packages', id: 'pkgman-subtab-packages' },
    { tab: 'pkgman-tab-settings', id: 'pkgman-subtab-settings' },
    { tab: 'pkgman-tab-environment', id: 'pkgman-subtab-environment' }
  ];
  pkgmanSubTabs.forEach(({ tab, id }) => {
    const btn = document.getElementById(id);
    if (btn) {
      btn.addEventListener('click', () => switchPkgmanSubTab(tab));
    }
  });

  const pkgmanPresetChips = document.getElementById('pkgman-preset-chips');
  if (pkgmanPresetChips) {
    pkgmanPresetChips.addEventListener('click', (e) => {
      const chip = e.target && typeof e.target.closest === 'function' ? e.target.closest('.pkgman-preset-chip') : null;
      if (chip && chip.dataset && chip.dataset.package) applyPkgmanPreset(chip.dataset.package);
    });
  }

  const pkgmanPackageInput = document.getElementById('pkgman-package-input');
  if (pkgmanPackageInput) {
    pkgmanPackageInput.addEventListener('keydown', async (e) => {
      if (e.key === 'Enter') await handlePkgmanInstall();
    });
  }
  const btnPkgmanInstall = document.getElementById('btn-pkgman-install');
  if (btnPkgmanInstall) {
    btnPkgmanInstall.addEventListener('click', async () => handlePkgmanInstall());
  }
  const pkgmanSelectAll = document.getElementById('pkgman-select-all');
  if (pkgmanSelectAll) {
    pkgmanSelectAll.addEventListener('change', (e) => selectAllPkgmanPackages(Boolean(e.target.checked)));
  }
  const btnPkgmanCheckUpdates = document.getElementById('btn-pkgman-check-updates');
  if (btnPkgmanCheckUpdates) {
    btnPkgmanCheckUpdates.addEventListener('click', async () => handlePkgmanCheckUpdates());
  }
  const btnPkgmanUpdateAll = document.getElementById('btn-pkgman-update-all');
  if (btnPkgmanUpdateAll) {
    btnPkgmanUpdateAll.addEventListener('click', async () => handlePkgmanUpdateAll());
  }
  const btnPkgmanRepairAll = document.getElementById('btn-pkgman-repair-all');
  if (btnPkgmanRepairAll) {
    btnPkgmanRepairAll.addEventListener('click', async () => handlePkgmanRepairAll());
  }
  const btnPkgmanRemoveSelected = document.getElementById('btn-pkgman-remove-selected');
  if (btnPkgmanRemoveSelected) {
    btnPkgmanRemoveSelected.addEventListener('click', async () => handlePkgmanRemoveSelected());
  }
  const btnPkgmanClearSelection = document.getElementById('btn-pkgman-clear-selection');
  if (btnPkgmanClearSelection) {
    btnPkgmanClearSelection.addEventListener('click', () => {
      getPkgmanSelection(appState.activePkgmanManager).clear();
      renderPkgmanPackages();
    });
  }

  const pkgmanPackageList = document.getElementById('pkgman-package-list');
  if (pkgmanPackageList) {
    pkgmanPackageList.addEventListener('change', (e) => {
      const target = e.target;
      if (!target || !target.classList || !target.classList.contains('pkgman-pkg-checkbox')) return;
      togglePkgmanPackageSelection(target.dataset ? target.dataset.package : '', Boolean(target.checked));
    });
    pkgmanPackageList.addEventListener('click', async (e) => {
      const updateBtn = e.target && typeof e.target.closest === 'function' ? e.target.closest('.pkgman-pkg-update') : null;
      const removeBtn = e.target && typeof e.target.closest === 'function' ? e.target.closest('.pkgman-pkg-remove') : null;
      if (updateBtn && updateBtn.dataset && updateBtn.dataset.package) {
        await handlePkgmanUpdatePackage(updateBtn.dataset.package);
      } else if (removeBtn && removeBtn.dataset && removeBtn.dataset.package) {
        await handlePkgmanRemovePackage(removeBtn.dataset.package);
      }
    });
  }

  const btnPkgmanSettingsSave = document.getElementById('btn-pkgman-settings-save');
  if (btnPkgmanSettingsSave) {
    btnPkgmanSettingsSave.addEventListener('click', async () => handlePkgmanSaveSettings());
  }
  const btnPkgmanSettingsReset = document.getElementById('btn-pkgman-settings-reset');
  if (btnPkgmanSettingsReset) {
    btnPkgmanSettingsReset.addEventListener('click', async () => handlePkgmanResetSettings());
  }

  const btnPkgmanToggleBin = document.getElementById('btn-pkgman-toggle-bin');
  if (btnPkgmanToggleBin) {
    btnPkgmanToggleBin.addEventListener('click', async () => handlePkgmanToggleGlobalBinPath());
  }
  const pkgmanCacheButtons = [
    { id: 'btn-pkgman-cache-status', action: 'status' },
    { id: 'btn-pkgman-cache-clean', action: 'clean' },
    { id: 'btn-pkgman-cache-verify', action: 'verify' },
    { id: 'btn-pkgman-cache-prune', action: 'prune' }
  ];
  pkgmanCacheButtons.forEach(({ id, action }) => {
    const btn = document.getElementById(id);
    if (btn) btn.addEventListener('click', async () => handlePkgmanCacheAction(action));
  });

  const btnPkgmanCorepackInstall = document.getElementById('btn-pkgman-corepack-install');
  if (btnPkgmanCorepackInstall) {
    btnPkgmanCorepackInstall.addEventListener('click', async () => handlePkgmanCorepackAction('install'));
  }
  const btnPkgmanCorepackEnable = document.getElementById('btn-pkgman-corepack-enable');
  if (btnPkgmanCorepackEnable) {
    btnPkgmanCorepackEnable.addEventListener('click', async () => handlePkgmanCorepackAction('enable'));
  }
  const btnPkgmanCorepackDisable = document.getElementById('btn-pkgman-corepack-disable');
  if (btnPkgmanCorepackDisable) {
    btnPkgmanCorepackDisable.addEventListener('click', async () => handlePkgmanCorepackAction('disable'));
  }
  const btnPkgmanCorepackCache = document.getElementById('btn-pkgman-corepack-cache-clean');
  if (btnPkgmanCorepackCache) {
    btnPkgmanCorepackCache.addEventListener('click', async () => handlePkgmanCorepackAction('cache-clean'));
  }
  const btnPkgmanCorepackProvision = document.getElementById('btn-pkgman-corepack-provision');
  if (btnPkgmanCorepackProvision) {
    btnPkgmanCorepackProvision.addEventListener('click', async () => handlePkgmanCorepackProvision());
  }
  const pkgmanCorepackVersion = document.getElementById('pkgman-corepack-version-input');
  if (pkgmanCorepackVersion) {
    pkgmanCorepackVersion.addEventListener('input', () => renderPkgmanCorepack());
  }

  const btnPkgmanDriftRepair = document.getElementById('btn-pkgman-drift-repair');
  if (btnPkgmanDriftRepair) {
    btnPkgmanDriftRepair.addEventListener('click', async () => handlePkgmanDriftRepair());
  }
  const btnPkgmanDriftUpdate = document.getElementById('btn-pkgman-drift-update');
  if (btnPkgmanDriftUpdate) {
    btnPkgmanDriftUpdate.addEventListener('click', async () => handlePkgmanDriftUpdate());
  }
  const btnPkgmanDriftDismiss = document.getElementById('btn-pkgman-drift-dismiss');
  if (btnPkgmanDriftDismiss) {
    btnPkgmanDriftDismiss.addEventListener('click', async () => handlePkgmanDismissDrift());
  }

  const btnPkgmanCleanupOpen = document.getElementById('btn-pkgman-cleanup-open');
  if (btnPkgmanCleanupOpen) {
    btnPkgmanCleanupOpen.addEventListener('click', () => openPkgmanCleanupModal());
  }
  const btnPkgmanCleanupCancel = document.getElementById('btn-pkgman-cleanup-cancel');
  if (btnPkgmanCleanupCancel) {
    btnPkgmanCleanupCancel.addEventListener('click', () => closePkgmanCleanupModal());
  }
  const btnPkgmanCleanupConfirm = document.getElementById('btn-pkgman-cleanup-confirm');
  if (btnPkgmanCleanupConfirm) {
    btnPkgmanCleanupConfirm.addEventListener('click', async () => confirmPkgmanCleanup());
  }
  const modalPkgmanCleanup = document.getElementById('modal-pkgman-cleanup');
  if (modalPkgmanCleanup) {
    modalPkgmanCleanup.addEventListener('click', (e) => {
      if (e.target === modalPkgmanCleanup) closePkgmanCleanupModal();
    });
  }

  const btnPkgmanConsoleClear = document.getElementById('btn-pkgman-console-clear');
  if (btnPkgmanConsoleClear) btnPkgmanConsoleClear.addEventListener('click', () => clearPkgmanConsoleLog());
  const btnPkgmanConsoleClose = document.getElementById('btn-pkgman-console-close');
  if (btnPkgmanConsoleClose) btnPkgmanConsoleClose.addEventListener('click', () => closePkgmanConsoleDrawer());
}

// SETUP PROGRESS LISTENERS
function setupProgressListeners() {
  if (!window.api) return;

  if (typeof window.api.onInstallProgress === 'function') {
    window.api.onInstallProgress((p) => showProgress(p));
  }
  if (typeof window.api.onUpdateProgress === 'function') {
    window.api.onUpdateProgress((p) => showProgress(p));
  }
  if (typeof window.api.onToolProgress === 'function') {
    window.api.onToolProgress((p) => showProgress(p));
  }
  if (typeof window.api.onToolLog === 'function') {
    window.api.onToolLog((data) => {
      if (!data || !data.text) return;
      const toolId = String(data.toolId || '').toLowerCase();
      if (toolId === 'go-tools') {
        appendGoToolsConsoleLog(data.text);
      } else if (['npm', 'pnpm', 'yarn', 'corepack'].includes(toolId)) {
        appendPkgmanConsoleLog(toolId, data.text);
      } else if (!data.toolId || data.toolId === 'composer') {
        appendConsoleLog(data.text);
      }
    });
  }
}

function showProgress(p) {
  if (!p || !progressBannerEl) return;

  if (progressHideTimer) {
    clearTimeout(progressHideTimer);
    progressHideTimer = null;
  }

  progressBannerEl.classList.remove('hidden');
  if (progressPercentTextEl) progressPercentTextEl.textContent = `${p.percent || 0}%`;
  if (progressFillEl) progressFillEl.style.width = `${p.percent || 0}%`;

  const subject = p.toolId
    ? String(p.toolId).toUpperCase()
    : (p.engineId ? String(p.engineId).toUpperCase() : 'PHP');

  if (p.stage === 'downloading') {
    if (progressStageTextEl) progressStageTextEl.textContent = `Downloading ${subject}...`;
    if (typeof p.receivedBytes === 'number' && typeof p.totalBytes === 'number' && p.totalBytes > 0) {
      const mbDownloaded = (p.receivedBytes / 1024 / 1024).toFixed(1);
      const mbTotal = (p.totalBytes / 1024 / 1024).toFixed(1);
      if (progressSubTextEl) progressSubTextEl.textContent = `${mbDownloaded} MB / ${mbTotal} MB (${p.percent}%)`;
    } else if (progressSubTextEl) {
      progressSubTextEl.textContent = p.message || `Downloading... (${p.percent || 0}%)`;
    }
  } else {
    if (progressStageTextEl) progressStageTextEl.textContent = `${subject}: ${(p.stage || 'PROGRESS').toUpperCase()}`;
    if (progressSubTextEl) progressSubTextEl.textContent = p.message || '';
  }

  if (p.stage === 'completed' || p.percent >= 100) {
    refreshWorkspaceState();
    renderRemoteList();
    progressHideTimer = setTimeout(() => {
      progressBannerEl.classList.add('hidden');
      progressHideTimer = null;
    }, 2500);
  }
}

function normalizePathStatus(ps) {
  if (!ps) return null;
  const copy = Object.assign({}, ps);
  if (!Array.isArray(copy.activeLocations)) {
    copy.activeLocations = Array.isArray(copy.activePhpLocations) ? copy.activePhpLocations.slice() : [];
  }
  if (!Array.isArray(copy.envVars)) {
    copy.envVars = [];
  }
  return copy;
}

// REFRESH WORKSPACE & ENGINE STATE
async function refreshWorkspaceState() {
  if (workspaceRefreshPromise) {
    return workspaceRefreshPromise;
  }

  workspaceRefreshPromise = (async () => {
    try {
      const ws = await window.api.getWorkspaceState();
      appState.workspace = ws || null;
      appState.osInfo = ws ? ws.osInfo : null;

      const engines = (ws && Array.isArray(ws.engines) && ws.engines.length > 0)
        ? ws.engines
        : [{ id: getActiveEngineId() }];

      const fetchedStates = await Promise.all(
        engines.map(async (eng) => {
          try {
            const st = await window.api.engineGetState(eng.id);
            return [eng.id, st];
          } catch (_) {
            return [eng.id, null];
          }
        })
      );

      if (!appState.engineStates) appState.engineStates = {};
      fetchedStates.forEach(([id, st]) => {
        if (st) {
          appState.engineStates[id] = st;
        }
      });

      const activeId = getActiveEngineId();
      if (!engines.some((e) => e.id === activeId) && engines[0] && engines[0].id) {
        appState.activeEngineId = engines[0].id;
        appState.activeView = `engine:${appState.activeEngineId}`;
      }

      syncActiveEngineMirrors(getActiveEngineId());

      updateWorkspaceHealthUI();
      renderMigrationBanner();
      renderSidebar();
      syncEngineChrome(getActiveEngineId());
      renderInstalledList();
      populateVersionDropdowns();

      const activeSub = (appState.activeSubTabByEngine && appState.activeSubTabByEngine[getActiveEngineId()]) || 'tab-installed';
      if (activeSub === 'tab-env') {
        renderEnvironmentTab();
      }
    } catch (err) {
      console.error('Failed to get workspace state:', err);
    } finally {
      workspaceRefreshPromise = null;
    }
  })();

  return workspaceRefreshPromise;
}

async function refreshEngineState(targetEngineId = getActiveEngineId()) {
  if (!appState.workspace) {
    return refreshWorkspaceState();
  }

  const engineId = String(targetEngineId || getActiveEngineId() || 'php').toLowerCase();
  try {
    const st = await window.api.engineGetState(engineId);
    if (!st) return;

    if (!appState.engineStates) appState.engineStates = {};
    appState.engineStates[engineId] = st;

    if (st.summary && appState.workspace) {
      const engines = Array.isArray(appState.workspace.engines)
        ? appState.workspace.engines.slice()
        : [];
      const idx = engines.findIndex((e) => e && String(e.id || '').toLowerCase() === engineId);
      if (idx >= 0) {
        engines[idx] = st.summary;
      } else {
        engines.push(st.summary);
      }
      appState.workspace.engines = engines;

      const existingHealth = appState.workspace.health || {};
      let enabledEngines = 0;
      let activeEngines = 0;
      let pathWarnings = 0;
      engines.forEach((sum) => {
        if (!sum) return;
        if (sum.enabled) {
          enabledEngines++;
          if (sum.current) {
            activeEngines++;
          }
          if (Number(sum.installedCount || 0) > 0) {
            const ps = sum.pathStatus || {};
            const locs = Array.isArray(ps.activeLocations)
              ? ps.activeLocations
              : (Array.isArray(ps.activePhpLocations) ? ps.activePhpLocations : []);
            if (!ps.isInUserPath || (locs.length > 0 && !ps.isPrimary)) {
              pathWarnings++;
            }
          }
        }
      });
      appState.workspace.health = Object.assign({}, existingHealth, {
        totalEngines: engines.length,
        enabledEngines,
        activeEngines,
        pathWarnings
      });
    }

    const activeId = getActiveEngineId();
    syncActiveEngineMirrors(activeId);

    updateWorkspaceHealthUI();
    renderSidebar();
    syncEngineChrome(activeId);
    renderInstalledList();
    populateVersionDropdowns();

    const activeSub = (appState.activeSubTabByEngine && appState.activeSubTabByEngine[activeId]) || 'tab-installed';
    if (activeSub === 'tab-env') {
      renderEnvironmentTab();
    }
  } catch (err) {
    console.error(`Failed to refresh engine state (${engineId}):`, err);
  }
}

async function refreshAppState() {
  return refreshWorkspaceState();
}

function updateWorkspaceHealthUI() {
  if (!workspaceHealthTextEl || !workspaceHealthDotEl) return;

  const ws = appState.workspace;
  if (!ws) {
    workspaceHealthDotEl.className = 'status-indicator-dot';
    workspaceHealthTextEl.textContent = 'Workspace Ready';
    return;
  }

  const health = ws.health || {};
  const blocked = Boolean(
    health.migrationBlocked ||
    (ws.migrationStatus && ws.migrationStatus.status === 'blocked')
  );

  if (blocked) {
    workspaceHealthDotEl.className = 'status-indicator-dot danger';
    workspaceHealthTextEl.textContent = 'Migration Blocked - Retry Required';
    return;
  }

  const totalEngines = Number(health.totalEngines || 0);
  const activeEngines = Number(health.activeEngines || 0);
  const totalTools = Number(health.totalTools || 0);
  const installedTools = Number(health.installedTools || 0);
  const pathWarnings = Number(health.pathWarnings || 0);

  let text = `${activeEngines}/${totalEngines} Active Engine • ${installedTools}/${totalTools} Tool Installed`;
  if (pathWarnings > 0) {
    text += ` • ${pathWarnings} PATH Warning`;
    workspaceHealthDotEl.className = 'status-indicator-dot warning';
  } else if (activeEngines > 0) {
    workspaceHealthDotEl.className = 'status-indicator-dot active';
  } else {
    workspaceHealthDotEl.className = 'status-indicator-dot';
  }

  workspaceHealthTextEl.textContent = text;
}

function renderMigrationBanner() {
  if (!migrationAlertBannerEl) return;

  const mig = appState.workspace && appState.workspace.migrationStatus;
  if (!mig || mig.status !== 'blocked') {
    migrationAlertBannerEl.classList.add('hidden');
    return;
  }

  if (migrationAlertMsgEl) {
    migrationAlertMsgEl.textContent = mig.message || 'Close active processes using legacy PHP/Composer directories and click Retry Migration.';
  }
  if (migrationAlertPathEl) {
    if (mig.lockedPath) {
      migrationAlertPathEl.textContent = mig.lockedPath;
      migrationAlertPathEl.classList.remove('hidden');
    } else {
      migrationAlertPathEl.textContent = '';
      migrationAlertPathEl.classList.add('hidden');
    }
  }
  migrationAlertBannerEl.classList.remove('hidden');
}

async function handleRetryMigration() {
  try {
    const res = await window.api.retryLegacyMigration();
    await refreshWorkspaceState();
    if (res && res.status === 'blocked') {
      showToast(`Migration still blocked: ${res.message || res.lockedPath || 'Locked path'}`, true);
    } else if (res && res.status === 'migrated') {
      showToast('Legacy workspace migrated successfully!');
    } else {
      showToast('Workspace storage is up to date.');
    }
  } catch (err) {
    showToast(`Retry migration failed: ${err.message}`, true);
  }
}

function renderSidebar() {
  const ws = appState.workspace;
  const engines = (ws && Array.isArray(ws.engines)) ? ws.engines : [{
    id: 'php',
    displayName: 'PHP',
    enabled: appState.phpEnabled,
    current: appState.current,
    installedCount: Array.isArray(appState.installed) ? appState.installed.length : 0
  }];

  const tools = (ws && Array.isArray(ws.tools)) ? ws.tools : [{
    id: 'composer',
    displayName: 'Composer',
    installed: Boolean(appState.composer && appState.composer.status && appState.composer.status.installed),
    version: appState.composer && appState.composer.status ? appState.composer.status.version : ''
  }];

  if (sidebarEnginesListEl) {
    sidebarEnginesListEl.innerHTML = engines.map((eng) => {
      const viewKey = `engine:${eng.id}`;
      const isActive = appState.activeView === viewKey;
      let statusBadge = `<span class="badge">${escapeHtml(String(eng.installedCount || 0))}</span>`;
      if (!eng.enabled) {
        statusBadge = '<span class="nav-item-status is-disabled">Off</span>';
      } else if (eng.current && eng.current.version) {
        statusBadge = `<span class="nav-item-status">${escapeHtml(eng.current.version)}</span>`;
      }

      return `
        <button class="nav-item${isActive ? ' active' : ''}" data-view="${escapeHtml(viewKey)}" type="button">
          <span class="icon" aria-hidden="true">${svgIcon('cube')}</span>
          <span class="nav-item-label">${escapeHtml(eng.displayName || eng.id)}</span>
          ${statusBadge}
        </button>
      `;
    }).join('');
  }

  if (sidebarToolsListEl) {
    sidebarToolsListEl.innerHTML = tools.map((tool) => {
      const viewKey = `tool:${tool.id}`;
      const isActive = appState.activeView === viewKey;
      const badgeId = tool.id === 'composer' ? ' id="composer-nav-badge"' : '';
      let statusBadge = '';
      if (tool.installed && tool.version) {
        statusBadge = `<span class="nav-item-status"${badgeId}>${escapeHtml(tool.version)}</span>`;
      } else if (tool.installed) {
        statusBadge = `<span class="nav-item-status"${badgeId}>Ready</span>`;
      } else {
        statusBadge = `<span class="nav-item-status is-disabled"${badgeId}>Off</span>`;
      }

      return `
        <button class="nav-item${isActive ? ' active' : ''}" data-view="${escapeHtml(viewKey)}" type="button">
          <span class="icon" aria-hidden="true">${svgIcon('code')}</span>
          <span class="nav-item-label">${escapeHtml(tool.displayName || tool.id)}</span>
          ${statusBadge}
        </button>
      `;
    }).join('');
  }
}

function syncEngineChrome(engineId = getActiveEngineId()) {
  const id = String(engineId || 'php').toLowerCase();
  const meta = getEngineMeta(id);
  const caps = getEngineCapabilities(id);

  updateEngineHeaderUI();

  if (typeof document === 'undefined') return;

  // Capability-gated sub-tabs
  document.querySelectorAll('.sub-tab-btn[data-cap]').forEach((btn) => {
    const cap = btn.dataset && btn.dataset.cap;
    if (!cap) return;
    btn.classList.toggle('hidden', !caps.includes(cap));
  });

  // Installed pane copy
  const instTitle = document.getElementById('installed-pane-title');
  const instSub = document.getElementById('installed-pane-subtitle');
  const instEmptyTitle = document.getElementById('installed-empty-title');
  const instEmptyDesc = document.getElementById('installed-empty-desc');
  if (instTitle) instTitle.textContent = `Installed ${meta.displayName} Versions`;
  if (instSub) instSub.innerHTML = `Switch versions instantly or manage installed instances under <code>engines/${escapeHtml(id)}</code>.`;
  if (instEmptyTitle) instEmptyTitle.textContent = `No ${meta.displayName} Versions Installed`;
  if (instEmptyDesc) instEmptyDesc.textContent = `You haven't installed any ${meta.displayName} versions yet. Head over to the Download sub-tab to get started with 1 click!`;

  // Download pane copy & engine-specific filter bars
  const dlTitle = document.getElementById('download-pane-title');
  const dlSub = document.getElementById('download-pane-subtitle');
  const phpFilters = document.getElementById('php-download-filters');
  const phpBranchChips = document.getElementById('branch-chips');
  const goFilters = document.getElementById('go-download-filters');
  const goCompactBar = document.getElementById('go-compact-filter-bar');
  const nodeFilters = document.getElementById('node-download-filters');
  const dartFilters = document.getElementById('dart-download-filters');
  const flutterFilters = document.getElementById('flutter-download-filters');

  if (dlTitle) dlTitle.textContent = `Download Official ${meta.displayName} Releases`;
  if (dlSub) {
    if (id === 'go') {
      dlSub.textContent = 'Official Windows toolchain archives directly from go.dev/dl/.';
    } else if (id === 'node') {
      dlSub.textContent = 'Official Node.js Windows binaries directly from nodejs.org/dist/.';
    } else if (id === 'dart') {
      dlSub.textContent = 'Official standalone Dart SDK archives directly from dart-archive.';
    } else if (id === 'flutter') {
      dlSub.textContent = 'Official Windows x64 Flutter SDK bundles from flutter_infra_release.';
    } else {
      dlSub.textContent = 'Official Windows precompiled builds directly from windows.php.net.';
    }
  }

  const isPhp = id === 'php';
  const isGo = id === 'go';
  const isNode = id === 'node';
  const isDart = id === 'dart';
  const isFlutter = id === 'flutter';
  if (phpFilters) phpFilters.classList.toggle('hidden', !isPhp);
  if (phpBranchChips) phpBranchChips.classList.toggle('hidden', !isPhp);
  if (goFilters) goFilters.classList.toggle('hidden', !isGo);
  if (goCompactBar) goCompactBar.classList.toggle('hidden', !isGo);
  if (nodeFilters) nodeFilters.classList.toggle('hidden', !isNode);
  if (dartFilters) dartFilters.classList.toggle('hidden', !isDart);
  if (flutterFilters) flutterFilters.classList.toggle('hidden', !isFlutter);
  if (isNode) syncNodeFilterControls();
  if (isDart) syncDartFilterControls();
  if (isFlutter) syncFlutterFilterControls();

  // Updates alert banner for active engine
  const updates = Array.isArray(appState.updates) ? appState.updates : [];
  const alertBox = document.getElementById('updates-alert-box');
  const alertDesc = document.getElementById('updates-alert-desc');
  if (alertBox) {
    alertBox.classList.toggle('hidden', updates.length === 0);
  }
  if (alertDesc && updates.length > 0) {
    alertDesc.textContent = `${updates.length} update(s) available: ${updates.map((u) => `${u.currentVersion} -> ${u.latestVersion}`).join(', ')}`;
  }

  // Environment tab copy
  const envSub = document.getElementById('env-pane-subtitle');
  const envHowDesc = document.getElementById('env-how-desc');
  const envDetTitle = document.getElementById('env-detected-title');
  const envDetDesc = document.getElementById('env-detected-desc');
  if (envSub) envSub.textContent = `Automatic Windows PATH linking and junction management for ${meta.displayName}.`;
  if (envHowDesc) {
    if (isGo) {
      envHowDesc.innerHTML = `YAWPS uses an NTFS Directory Junction at <code>%USERPROFILE%\\.yawps\\engines\\go\\current</code>, configures User <code>GOROOT</code>, and adds <code>current\\bin</code> to your User PATH so switching Go versions works instantaneously across terminals.`;
    } else if (isNode) {
      envHowDesc.innerHTML = `YAWPS uses an NTFS Directory Junction at <code>%USERPROFILE%\\.yawps\\engines\\node\\current</code>. Adding this root directory to your User PATH exposes <code>node.exe</code> (and the bundled npm) so switching Node.js versions works instantaneously across terminals.`;
    } else if (isDart) {
      envHowDesc.innerHTML = `YAWPS uses an NTFS Directory Junction at <code>%USERPROFILE%\\.yawps\\engines\\dart\\current</code> and adds <code>current\\bin</code> to your User PATH without writing Dart registry variables. <code>PUB_CACHE</code> is shown read-only below.`;
    } else if (isFlutter) {
      envHowDesc.innerHTML = `YAWPS uses an NTFS Directory Junction at <code>%USERPROFILE%\\.yawps\\engines\\flutter\\current</code> and adds <code>current\\bin</code> to your User PATH without writing <code>FLUTTER_ROOT</code>. Prefer <code>yawps flutter update</code> or the UI over running in-place <code>flutter upgrade</code>.`;
    } else {
      envHowDesc.innerHTML = `YAWPS uses an NTFS Directory Junction at <code>%USERPROFILE%\\.yawps\\engines\\php\\current</code>. When this directory is added to your User PATH, you can switch PHP versions instantaneously without restarting your IDEs or terminals!`;
    }
  }
  if (envDetTitle) envDetTitle.textContent = `Detected ${meta.displayName} Executables in System`;
  if (envDetDesc) {
    envDetDesc.innerHTML = `The order below represents which <code>${escapeHtml(meta.exeName)}</code> Windows executes first when you run <code>${escapeHtml(meta.exeCmd)}</code> in PowerShell/CMD:`;
  }
}

// UPDATE ENGINE HEADER
function updateEngineHeaderUI() {
  const engineId = getActiveEngineId();
  const meta = getEngineMeta(engineId);
  const enabled = Boolean(appState.engineEnabled);

  if (engineHeaderLabelEl) {
    engineHeaderLabelEl.textContent = `${meta.displayName.toUpperCase()} ENGINE`;
  }

  if (engineActiveVersionNameEl && engineActiveStatusDotEl) {
    if (!enabled) {
      engineActiveVersionNameEl.textContent = 'Disabled on Workstation';
      engineActiveStatusDotEl.className = 'status-indicator-dot warning';
    } else if (appState.current) {
      engineActiveVersionNameEl.textContent = `${appState.current.id}`;
      engineActiveStatusDotEl.className = 'status-indicator-dot active';
    } else {
      engineActiveVersionNameEl.textContent = 'None Active';
      engineActiveStatusDotEl.className = 'status-indicator-dot';
    }
  }

  if (engineEnableToggleEl) {
    engineEnableToggleEl.checked = enabled;
  }
  if (engineEnableLabelEl) {
    engineEnableLabelEl.textContent = enabled ? 'Enabled' : 'Disabled';
  }

  const installed = Array.isArray(appState.installed) ? appState.installed : [];
  if (installedCountBadgeEl) {
    installedCountBadgeEl.textContent = installed.length;
  }

  updatePathStatusUI();

  if (engineQuickSwitchSelectEl) {
    engineQuickSwitchSelectEl.innerHTML = '<option value="">(Switch Version)</option>';
    installed.forEach((item) => {
      const opt = document.createElement('option');
      opt.value = item.id;
      const qualifier = item.engineId === 'go'
        ? `${item.arch || 'amd64'}`
        : (item.engineId === 'node' || item.engineId === 'dart'
            ? `${item.arch || 'x64'}`
            : `${(item.type || '').toUpperCase()}`);
      opt.textContent = `${item.version} (${qualifier})${item.isActive && enabled ? ' [Active]' : ''}`;
      if (item.isActive && enabled) opt.selected = true;
      engineQuickSwitchSelectEl.appendChild(opt);
    });
  }
}

function updatePhpEngineHeaderUI() {
  return updateEngineHeaderUI();
}

function updatePathStatusUI() {
  const pillEl = enginePathStatusPillEl || (typeof document !== 'undefined' && document.getElementById('engine-path-status-pill'));
  const textEl = enginePathStatusTextEl || (typeof document !== 'undefined' && document.getElementById('engine-path-status-text'));
  if (!pillEl || !textEl) return;

  const engineId = getActiveEngineId();
  const meta = getEngineMeta(engineId);

  if (!appState.engineEnabled) {
    pillEl.className = 'path-status-pill';
    textEl.textContent = 'Disabled on Workstation';
    pillEl.style.cursor = 'default';
    pillEl.onclick = null;
    return;
  }

  if (!appState.pathStatus) return;

  if (appState.pathStatus.isInUserPath) {
    pillEl.className = 'path-status-pill success';
    textEl.textContent = 'In User PATH';
    pillEl.style.cursor = 'default';
    pillEl.onclick = null;
  } else {
    pillEl.className = 'path-status-pill warning';
    textEl.textContent = 'Not in PATH (Click to Fix)';
    pillEl.style.cursor = 'pointer';
    pillEl.onclick = async () => {
      try {
        await window.api.engineFixPath(engineId);
        await refreshWorkspaceState();
        showToast(`Added ${meta.displayName} directory to User PATH!`);
      } catch (err) {
        showToast(`Failed to update PATH: ${err.message}`, true);
      }
    };
  }
}

async function handleToggleEngineEnabled(enabled) {
  const engineId = getActiveEngineId();
  const meta = getEngineMeta(engineId);
  try {
    await window.api.engineSetEnabled(engineId, Boolean(enabled));
    await refreshWorkspaceState();
    if (appState.activeView === 'tool:composer' || appState.composer) {
      await loadComposerTab();
    }
    showToast(enabled
      ? `${meta.displayName} enabled on workstation!`
      : `${meta.displayName} disabled on workstation (installed versions kept).`);
  } catch (err) {
    if (engineEnableToggleEl) engineEnableToggleEl.checked = !enabled;
    if (engineEnableLabelEl) engineEnableLabelEl.textContent = !enabled ? 'Enabled' : 'Disabled';
    showToast(`Failed to toggle ${meta.displayName} state: ${err.message}`, true);
  }
}

async function handleTogglePhpEnabled(enabled) {
  return handleToggleEngineEnabled(enabled);
}

// RENDER INSTALLED LIST

function typeBadgeClass(type) {
  const value = String(type || '').toLowerCase();
  if (value === 'lts') return 'badge-lts';
  if (value === 'current' || value === 'stable' || value === 'nts' || value === '') return 'badge-nts';
  if (value === 'prerelease' || value === 'beta' || value === 'dev') return 'badge-prerelease';
  return 'badge-ts';
}

function nodeMetaValue(meta, key) {
  if (!meta || typeof meta !== 'object') return '';
  const value = meta[key];
  if (typeof value === 'string') {
    const trimmed = value.trim();
    return (key === 'lts' && (trimmed === 'true' || trimmed === 'false')) ? '' : trimmed;
  }
  if (typeof value === 'number' || typeof value === 'boolean') {
    if (key === 'lts') return '';
    return String(value);
  }
  return '';
}

function renderNodeMetaBadges(meta, type) {
  const relType = String(type || '').toLowerCase();
  const lts = nodeMetaValue(meta, 'lts');
  const npm = nodeMetaValue(meta, 'npm');
  const modules = nodeMetaValue(meta, 'modules');
  const date = nodeMetaValue(meta, 'date');
  const security = nodeMetaValue(meta, 'security') === 'true';

  const channelLabel = relType === 'prerelease'
    ? 'Pre-release'
    : ((relType === 'lts' || lts) ? (lts ? `LTS ${lts}` : 'LTS') : 'Current');
  const channelClass = relType === 'prerelease'
    ? 'badge-prerelease'
    : ((relType === 'lts' || lts) ? 'badge-lts' : 'badge-nts');

  const badges = [`<span class="badge-tag ${channelClass}">${escapeHtml(channelLabel)}</span>`];
  if (npm) badges.push(`<span class="badge-tag badge-meta">Bundled npm ${escapeHtml(npm)}</span>`);
  if (modules) badges.push(`<span class="badge-tag badge-meta">Node ABI ${escapeHtml(modules)}</span>`);
  if (date) badges.push(`<span class="badge-tag badge-meta">${escapeHtml(date)}</span>`);
  if (security) badges.push('<span class="badge-tag badge-security">Security</span>');
  return badges.join('');
}

function renderFlutterMetaBadges(meta, type) {
  const m = (meta && typeof meta === 'object') ? meta : {};
  const dartVer = String(m.dart_sdk_version || '').trim();
  const rawDate = String(m.release_date || '').trim();
  const dateLabel = rawDate.length >= 10 && rawDate.includes('T') ? rawDate.slice(0, 10) : rawDate;
  const badges = [];
  if (dartVer) {
    badges.push(`<span class="badge-tag badge-meta">Dart ${escapeHtml(dartVer)}</span>`);
  }
  if (dateLabel) {
    badges.push(`<span class="badge-tag badge-meta">${escapeHtml(dateLabel)}</span>`);
  }
  if (String(type || '').toLowerCase() === 'beta' && !badges.length) {
    badges.push('<span class="badge-tag badge-prerelease">Beta Channel</span>');
  }
  return badges.join('');
}

function renderInstalledList() {
  if (!installedListEl) return;
  installedListEl.innerHTML = '';

  const installed = Array.isArray(appState.installed) ? appState.installed : [];
  if (installed.length === 0) {
    if (installedEmptyEl) installedEmptyEl.classList.remove('hidden');
    return;
  }
  if (installedEmptyEl) installedEmptyEl.classList.add('hidden');

  const engineId = getActiveEngineId();
  const meta = getEngineMeta(engineId);
  const caps = getEngineCapabilities(engineId);
  const supportsExt = caps.includes('extensions');
  const supportsDirectives = caps.includes('directives');
  const enabled = Boolean(appState.engineEnabled);
  const updatesList = Array.isArray(appState.updates) ? appState.updates : [];

  installed.forEach((item) => {
    const card = document.createElement('div');
    card.className = `php-card ${item.isActive && enabled ? 'active-version-card' : ''}`;

    const updateInfo = updatesList.find((u) => u && (u.installedId === item.id || u.currentVersion === item.id));
    const safeId = escapeHtml(item.id);
    const safeVer = escapeHtml(item.version);
    const safeType = escapeHtml(item.type);
    const safeArch = escapeHtml(item.arch);
    const safeIni = escapeHtml(item.configPath || item.phpIni || '');
    const safeExe = escapeHtml(item.executablePath || meta.exeName);
    const safePath = escapeHtml(item.path);

    const badgeClass = typeBadgeClass(item.type);

    card.innerHTML = `
      <div class="card-top">
        <div class="card-title-group">
          <h3>${escapeHtml(meta.displayName)} ${safeVer}</h3>
          <span class="badge-tag ${badgeClass}">${safeType}</span>
          <span class="badge-tag badge-nts">${safeArch}</span>
          ${engineId === 'node' ? renderNodeMetaBadges(item.meta, item.type) : ''}
          ${engineId === 'flutter' ? renderFlutterMetaBadges(item.meta, item.type) : ''}
          ${item.isActive && enabled ? '<span class="badge-tag badge-active">Active</span>' : ''}
        </div>
      </div>

      <div class="card-meta">
        <div>Folder: <code>${safeId}</code></div>
        ${supportsDirectives
          ? `<div>Config: <code>${safeIni}</code></div>`
          : `<div>Executable: <code>${safeExe}</code></div>`
        }
      </div>

      ${updateInfo ? `
        <div class="card-update-strip">
          ${svgIcon('bolt', 'svg-icon svg-icon-sm')}
          <div style="flex: 1;">
            Update available: <strong>${escapeHtml(meta.displayName)} ${escapeHtml(updateInfo.latestVersion)}</strong>
          </div>
          <button class="btn btn-xs btn-outline-green btn-update" data-id="${safeId}" type="button">Update</button>
        </div>
      ` : ''}

      <div class="card-actions">
        ${!(item.isActive && enabled) ? `
          <button class="btn btn-sm btn-outline-green btn-switch" data-id="${safeId}" type="button">${svgIcon('star', 'svg-icon svg-icon-sm')}<span>Set as Active</span></button>
        ` : `
          <span class="active-inline-label">${svgIcon('check', 'svg-icon svg-icon-sm')}<span>Active</span></span>
        `}
        ${supportsExt ? `<button class="btn btn-sm btn-secondary btn-exts" data-id="${safeId}" type="button">${svgIcon('puzzle', 'svg-icon svg-icon-sm')}<span>Extensions</span></button>` : ''}
        <button class="btn btn-sm btn-secondary btn-folder" data-path="${safePath}" type="button">${svgIcon('folder', 'svg-icon svg-icon-sm')}<span>Folder</span></button>
        <button class="btn btn-sm btn-danger btn-uninstall" data-id="${safeId}" title="Uninstall this version" type="button">${svgIcon('trash', 'svg-icon svg-icon-sm')}<span>Uninstall</span></button>
      </div>
    `;

    const btnSwitch = card.querySelector('.btn-switch');
    if (btnSwitch) {
      btnSwitch.addEventListener('click', () => handleSwitchVersion(item.id));
    }

    const btnExts = card.querySelector('.btn-exts');
    if (btnExts) {
      btnExts.addEventListener('click', () => {
        appState.selectedExtVersion = item.id;
        switchEngineSubTab('tab-extensions');
      });
    }

    const btnFolder = card.querySelector('.btn-folder');
    if (btnFolder) {
      btnFolder.addEventListener('click', () => window.api.openFolder(item.path));
    }

    const btnUpdate = card.querySelector('.btn-update');
    if (btnUpdate) {
      btnUpdate.addEventListener('click', () => handleUpdateVersion(item.id));
    }

    const btnUninstall = card.querySelector('.btn-uninstall');
    if (btnUninstall) {
      btnUninstall.addEventListener('click', () => {
        pendingUninstallItem = item;
        pendingUninstallEngineId = engineId;
        document.getElementById('modal-uninstall-title').textContent = `Uninstall ${meta.displayName} ${item.version}?`;
        document.getElementById('modal-uninstall-desc').textContent = supportsDirectives
          ? `Are you sure you want to uninstall ${item.id}? This will permanently remove its directory and any custom php.ini configurations.`
          : `Are you sure you want to uninstall ${item.id}? This will permanently remove its toolchain directory.`;

        const activeWarning = document.getElementById('modal-uninstall-active-warning');
        if (activeWarning) {
          activeWarning.classList.toggle('hidden', !item.isActive);
        }

        document.getElementById('modal-uninstall-clean-cache').checked = false;
        document.getElementById('modal-uninstall').classList.remove('hidden');
      });
    }

    installedListEl.appendChild(card);
  });
}

// SWITCH VERSION
async function handleSwitchVersion(versionId) {
  const engineId = getActiveEngineId();
  const meta = getEngineMeta(engineId);
  try {
    await window.api.engineSwitch(engineId, versionId);
    await refreshWorkspaceState();
    showToast(`Switched active ${meta.displayName} to ${versionId}!`);
  } catch (err) {
    showToast(`Failed to switch: ${err.message}`, true);
  }
}

// CHECK UPDATES
async function checkForUpdates(notifyIfClean = false, targetEngineId = getActiveEngineId()) {
  const engineId = targetEngineId || getActiveEngineId();
  const meta = getEngineMeta(engineId);
  const isCurrent = engineId === getActiveEngineId();
  const alertBox = typeof document !== 'undefined' ? document.getElementById('updates-alert-box') : null;
  const alertDesc = typeof document !== 'undefined' ? document.getElementById('updates-alert-desc') : null;

  try {
    const updates = await window.api.engineCheckUpdates(engineId);
    const list = Array.isArray(updates) ? updates : [];
    if (!appState.updatesByEngine) appState.updatesByEngine = {};
    appState.updatesByEngine[engineId] = list;

    if (isCurrent) {
      appState.updates = list;
      if (list.length > 0) {
        if (alertBox) alertBox.classList.remove('hidden');
        if (alertDesc) {
          alertDesc.textContent = `${list.length} update(s) available: ${list.map((u) => `${u.currentVersion} -> ${u.latestVersion}`).join(', ')}`;
        }
        renderInstalledList();
        showToast(`${list.length} ${meta.displayName} update(s) available!`);
      } else {
        if (alertBox) alertBox.classList.add('hidden');
        renderInstalledList();
        if (notifyIfClean) {
          showToast(`All installed ${meta.displayName} versions are up to date!`);
        }
      }
    }
  } catch (err) {
    console.error('Check updates error:', err);
    if (!appState.updatesByEngine) appState.updatesByEngine = {};
    appState.updatesByEngine[engineId] = [];
    if (isCurrent) {
      appState.updates = [];
      if (alertBox) alertBox.classList.add('hidden');
      if (notifyIfClean) {
        showToast(`Failed to check updates: ${err.message}`, true);
      }
    }
  }
}

// UPDATE VERSION
async function handleUpdateVersion(versionId) {
  const engineId = getActiveEngineId();
  const meta = getEngineMeta(engineId);
  try {
    showToast(`Updating ${meta.displayName} ${versionId}...`);
    const res = await window.api.engineUpdate(engineId, versionId);
    if (res && res.updated) {
      showToast(`Updated to ${meta.displayName} ${res.newVersion}!`);
      await refreshWorkspaceState();
      await checkForUpdates(false, engineId);
      return res;
    }
    if (res && res.message) {
      showToast(res.message);
    }
    return res;
  } catch (err) {
    showToast(`Update failed: ${err.message}`, true);
    return null;
  }
}

function syncBranchChips(releases) {
  if (typeof document === 'undefined') return;
  const branchChipsEl = document.getElementById('branch-chips');
  if (!branchChipsEl || !Array.isArray(releases) || releases.length === 0) return;

  const branches = Array.from(new Set(releases.map((r) => r && r.branch).filter(Boolean)));
  branches.sort((a, b) => b.localeCompare(a, undefined, { numeric: true }));

  if (selectedBranch !== 'all' && !branches.includes(selectedBranch)) {
    selectedBranch = 'all';
    if (appState.engineFilters && appState.engineFilters.php) {
      appState.engineFilters.php.branch = 'all';
    }
  }

  branchChipsEl.innerHTML = [
    `<button class="chip${selectedBranch === 'all' ? ' active' : ''}" data-branch="all" type="button">All</button>`,
    ...branches.map((branch) => `<button class="chip${selectedBranch === branch ? ' active' : ''}" data-branch="${escapeHtml(branch)}" type="button">${escapeHtml(branch)}</button>`)
  ].join('');
}

function syncGoBranchSelect(releases) {
  if (typeof document === 'undefined') return;
  const selectEl = document.getElementById('go-branch-select');
  if (!selectEl) return;

  const filter = (appState.engineFilters && appState.engineFilters.go) || { channel: 'stable', branch: 'all' };
  const visible = (Array.isArray(releases) ? releases : []).filter((r) => filter.channel === 'all' || r.type === 'stable');
  const branches = Array.from(new Set(visible.map((r) => r && r.branch).filter(Boolean)));
  branches.sort((a, b) => b.localeCompare(a, undefined, { numeric: true }));

  if (filter.branch !== 'all' && !branches.includes(filter.branch)) {
    filter.branch = 'all';
  }

  selectEl.innerHTML = '';
  const allOpt = document.createElement('option');
  allOpt.value = 'all';
  allOpt.textContent = 'All Branches';
  selectEl.appendChild(allOpt);

  branches.forEach((b) => {
    const opt = document.createElement('option');
    opt.value = b;
    opt.textContent = `Go ${b}`;
    selectEl.appendChild(opt);
  });
  selectEl.value = filter.branch;
}

function syncNodeFilterControls() {
  if (typeof document === 'undefined') return;
  const filter = (appState.engineFilters && appState.engineFilters.node) || {
    channel: 'lts', arch: 'x64', search: '', prerelease: false, limit: 30
  };

  const channelButtons = [
    { channel: 'lts', id: 'btn-node-channel-lts' },
    { channel: 'current', id: 'btn-node-channel-current' },
    { channel: 'all', id: 'btn-node-channel-all' }
  ];
  channelButtons.forEach(({ channel, id }) => {
    const btn = document.getElementById(id);
    if (btn) {
      btn.classList.toggle('active', filter.channel === channel);
      btn.setAttribute('aria-pressed', filter.channel === channel ? 'true' : 'false');
    }
  });

  const prereleaseEl = document.getElementById('node-prerelease-toggle');
  if (prereleaseEl) prereleaseEl.checked = Boolean(filter.prerelease);

  const searchEl = document.getElementById('node-release-search');
  if (searchEl) searchEl.value = String(filter.search || '');

  const limitEl = document.getElementById('node-release-limit');
  if (limitEl) limitEl.value = String(filter.limit);

  const releases = (appState.remoteReleasesByEngine && appState.remoteReleasesByEngine.node) || [];
  const availableArchs = new Set((Array.isArray(releases) ? releases : []).map((r) => r && (r.arch || 'x64')).filter(Boolean));
  const archOrder = ['x64', 'arm64', 'x86'];
  if (releases.length > 0 && !availableArchs.has(filter.arch)) {
    const fallback = archOrder.find((arch) => availableArchs.has(arch));
    if (fallback) filter.arch = fallback;
  }
  archOrder.forEach((arch) => {
    const btn = document.getElementById(`btn-node-arch-${arch}`);
    if (!btn) return;
    btn.classList.toggle('active', filter.arch === arch);
    btn.classList.toggle('hidden', releases.length > 0 && !availableArchs.has(arch));
    btn.setAttribute('aria-pressed', filter.arch === arch ? 'true' : 'false');
  });
}

function syncDartFilterControls() {
  if (typeof document === 'undefined') return;
  const filter = (appState.engineFilters && appState.engineFilters.dart) || {
    channel: 'stable', arch: 'x64', search: '', limit: 30
  };

  [
    { channel: 'stable', id: 'btn-dart-channel-stable' },
    { channel: 'beta', id: 'btn-dart-channel-beta' },
    { channel: 'all', id: 'btn-dart-channel-all' }
  ].forEach(({ channel, id }) => {
    const btn = document.getElementById(id);
    if (btn) {
      btn.classList.toggle('active', filter.channel === channel);
      btn.setAttribute('aria-pressed', filter.channel === channel ? 'true' : 'false');
    }
  });

  ['x64', 'arm64', 'ia32'].forEach((arch) => {
    const btn = document.getElementById(`btn-dart-arch-${arch}`);
    if (btn) {
      btn.classList.toggle('active', filter.arch === arch);
      btn.setAttribute('aria-pressed', filter.arch === arch ? 'true' : 'false');
    }
  });

  const searchEl = document.getElementById('dart-release-search');
  if (searchEl) searchEl.value = String(filter.search || '');
  const limitEl = document.getElementById('dart-release-limit');
  if (limitEl) limitEl.value = String(filter.limit);
}

function syncFlutterFilterControls() {
  if (typeof document === 'undefined') return;
  const filter = (appState.engineFilters && appState.engineFilters.flutter) || {
    channel: 'stable', arch: 'x64', search: '', limit: 30
  };

  [
    { channel: 'stable', id: 'btn-flutter-channel-stable' },
    { channel: 'beta', id: 'btn-flutter-channel-beta' },
    { channel: 'all', id: 'btn-flutter-channel-all' }
  ].forEach(({ channel, id }) => {
    const btn = document.getElementById(id);
    if (btn) {
      btn.classList.toggle('active', filter.channel === channel);
      btn.setAttribute('aria-pressed', filter.channel === channel ? 'true' : 'false');
    }
  });

  const searchEl = document.getElementById('flutter-release-search');
  if (searchEl) searchEl.value = String(filter.search || '');
  const limitEl = document.getElementById('flutter-release-limit');
  if (limitEl) limitEl.value = String(filter.limit);
}

// LOAD REMOTE RELEASES
async function loadRemoteReleases(targetEngineId = getActiveEngineId()) {
  const engineId = targetEngineId || getActiveEngineId();
  try {
    const releases = await window.api.engineFetchReleases(engineId);
    const list = Array.isArray(releases) ? releases : [];
    if (!appState.remoteReleasesByEngine) appState.remoteReleasesByEngine = {};
    appState.remoteReleasesByEngine[engineId] = list;

    if (engineId === getActiveEngineId()) {
      appState.remoteReleases = list;
      if (engineId === 'go') {
        syncGoBranchSelect(list);
      } else if (engineId === 'node') {
        syncNodeFilterControls();
      } else if (engineId === 'dart') {
        syncDartFilterControls();
      } else if (engineId === 'flutter') {
        syncFlutterFilterControls();
      } else {
        syncBranchChips(list);
      }
      renderRemoteList();
    }
    await checkForUpdates(false, engineId);
  } catch (err) {
    if (engineId === getActiveEngineId() && remoteListEl) {
      remoteListEl.innerHTML = `<div class="loading-state is-error">Failed to load releases: ${escapeHtml(err.message)}</div>`;
    }
  }
}

// RENDER REMOTE RELEASES
function renderRemoteList() {
  if (!remoteListEl) return;
  remoteListEl.innerHTML = '';

  const engineId = getActiveEngineId();
  const meta = getEngineMeta(engineId);
  const remoteReleases = Array.isArray(appState.remoteReleases) ? appState.remoteReleases : [];

  let filtered = [];
  if (engineId === 'go') {
    const filter = (appState.engineFilters && appState.engineFilters.go) || { channel: 'stable', arch: 'amd64', branch: 'all', search: '' };
    const q = String(filter.search || '').toLowerCase().trim();
    filtered = remoteReleases.filter((r) => {
      const matchChannel = filter.channel === 'all' || r.type === 'stable';
      const matchArch = (r.arch || 'amd64') === filter.arch;
      const matchBranch = filter.branch === 'all' || r.branch === filter.branch;
      const matchSearch = !q ||
        (r.version || '').toLowerCase().includes(q) ||
        (r.id || '').toLowerCase().includes(q) ||
        (r.zipName || '').toLowerCase().includes(q);
      return matchChannel && matchArch && matchBranch && matchSearch;
    });
  } else if (engineId === 'node') {
    const filter = (appState.engineFilters && appState.engineFilters.node) || { channel: 'lts', arch: 'x64', search: '', prerelease: false, limit: 30 };
    const q = String(filter.search || '').toLowerCase().trim();
    filtered = remoteReleases.filter((r) => {
      const relType = String((r && r.type) || '').toLowerCase();
      const isPrerelease = relType === 'prerelease';
      if (isPrerelease && !filter.prerelease) return false;
      let matchChannel = true;
      if (filter.channel === 'lts') {
        matchChannel = relType === 'lts';
      } else if (filter.channel === 'current') {
        matchChannel = relType === 'current' || (isPrerelease && filter.prerelease);
      }
      const matchArch = (r.arch || 'x64') === filter.arch;
      const matchSearch = !q ||
        (r.version || '').toLowerCase().includes(q) ||
        (r.id || '').toLowerCase().includes(q) ||
        (r.zipName || '').toLowerCase().includes(q);
      return matchChannel && matchArch && matchSearch;
    });
    const limit = Number(filter.limit);
    if (Number.isFinite(limit) && limit > 0) {
      filtered = filtered.slice(0, limit);
    }
  } else if (engineId === 'dart') {
    const filter = (appState.engineFilters && appState.engineFilters.dart) || { channel: 'stable', arch: 'x64', search: '', limit: 30 };
    const q = String(filter.search || '').toLowerCase().trim();
    filtered = remoteReleases.filter((r) => {
      const relType = String((r && r.type) || '').toLowerCase();
      const matchChannel = filter.channel === 'all' || relType === filter.channel;
      const matchArch = (r.arch || 'x64') === filter.arch;
      const matchSearch = !q ||
        (r.version || '').toLowerCase().includes(q) ||
        (r.id || '').toLowerCase().includes(q) ||
        relType.includes(q);
      return matchChannel && matchArch && matchSearch;
    });
    const limit = Number(filter.limit);
    if (Number.isFinite(limit) && limit > 0) {
      filtered = filtered.slice(0, limit);
    }
  } else if (engineId === 'flutter') {
    const filter = (appState.engineFilters && appState.engineFilters.flutter) || { channel: 'stable', arch: 'x64', search: '', limit: 30 };
    const q = String(filter.search || '').toLowerCase().trim();
    filtered = remoteReleases.filter((r) => {
      const relType = String((r && r.type) || '').toLowerCase();
      const matchChannel = filter.channel === 'all' || relType === filter.channel;
      const dartSdkVer = String((r && r.meta && r.meta.dart_sdk_version) || '').toLowerCase();
      const matchSearch = !q ||
        (r.version || '').toLowerCase().includes(q) ||
        (r.id || '').toLowerCase().includes(q) ||
        dartSdkVer.includes(q) ||
        relType.includes(q);
      return matchChannel && matchSearch;
    });
    const limit = Number(filter.limit);
    if (Number.isFinite(limit) && limit > 0) {
      filtered = filtered.slice(0, limit);
    }
  } else {
    filtered = remoteReleases.filter((r) => {
      const matchFlavor = r.type === currentFlavor;
      const matchArch = (r.arch || 'x64') === currentArch;
      const matchBranch = selectedBranch === 'all' || r.branch === selectedBranch;
      return matchFlavor && matchArch && matchBranch;
    });
  }

  if (filtered.length === 0) {
    remoteListEl.innerHTML = '<div class="loading-state">No releases found matching current filters.</div>';
    return;
  }

  const installedMap = new Set((appState.installed || []).map((v) => String(v.id || '').toLowerCase()));

  filtered.forEach((rel) => {
    const card = document.createElement('div');
    card.className = 'php-card';

    const isInstalled = installedMap.has((rel.id || '').toLowerCase());
    const safeId = escapeHtml(rel.id);
    const safeVer = escapeHtml(rel.version);
    const safeType = escapeHtml(rel.type);
    const safeArch = escapeHtml(rel.arch);
    const safeCompiler = escapeHtml(rel.compiler);
    const safeSize = escapeHtml(rel.size || '');
    const safeZip = escapeHtml(rel.zipName);
    const badgeClass = typeBadgeClass(rel.type);

    card.innerHTML = `
      <div class="card-top">
        <div class="card-title-group">
          <h3>${escapeHtml(meta.displayName)} ${safeVer}</h3>
          <span class="badge-tag ${badgeClass}">${safeType}</span>
          <span class="badge-tag badge-nts">${safeArch}</span>
          ${engineId === 'node' ? renderNodeMetaBadges(rel.meta, rel.type) : ''}
          ${engineId === 'flutter' ? renderFlutterMetaBadges(rel.meta, rel.type) : ''}
          ${safeCompiler ? `<span class="badge-tag badge-compiler">${safeCompiler}</span>` : ''}
        </div>
      </div>

      <div class="card-meta">
        ${safeSize ? `<div>Release Size: <strong>${safeSize}</strong></div>` : ''}
        <div>Archive: <code>${safeZip}</code></div>
      </div>

      <div class="card-actions">
        ${isInstalled ? `
          <button class="btn btn-sm btn-secondary" disabled type="button">${svgIcon('check', 'svg-icon svg-icon-sm')}<span>Installed</span></button>
        ` : `
          <button class="btn btn-sm btn-primary btn-install" data-id="${safeId}" type="button">${svgIcon('download', 'svg-icon svg-icon-sm')}<span>Download &amp; Install</span></button>
        `}
      </div>
    `;

    const btnInstall = card.querySelector('.btn-install');
    if (btnInstall) {
      btnInstall.addEventListener('click', async () => {
        btnInstall.disabled = true;
        btnInstall.textContent = 'Installing...';
        try {
          await window.api.engineInstall(engineId, { release: rel });
          showToast(`${meta.displayName} ${rel.version} installed!`);
          await refreshWorkspaceState();
          renderRemoteList();
          await switchEngineSubTab('tab-installed', true, { skipRefresh: true });
        } catch (err) {
          showToast(`Install failed: ${err.message}`, true);
          btnInstall.disabled = false;
          btnInstall.innerHTML = `${svgIcon('download', 'svg-icon svg-icon-sm')}<span>Download &amp; Install</span>`;
        }
      });
    }

    remoteListEl.appendChild(card);
  });
}

// POPULATE VERSION DROPDOWNS
function populateVersionDropdowns() {
  if (typeof document === 'undefined') return;
  const extSelect = document.getElementById('ext-version-select');
  const dirSelect = document.getElementById('directives-version-select');
  if (!extSelect || !dirSelect) return;

  const installed = Array.isArray(appState.installed) ? appState.installed : [];
  const validIds = new Set(installed.map((item) => item.id));

  if (appState.selectedExtVersion && !validIds.has(appState.selectedExtVersion)) {
    appState.selectedExtVersion = null;
  }
  if (appState.selectedDirectivesVersion && !validIds.has(appState.selectedDirectivesVersion)) {
    appState.selectedDirectivesVersion = null;
  }

  extSelect.innerHTML = '';
  dirSelect.innerHTML = '';

  if (installed.length === 0) {
    const emptyOpt = document.createElement('option');
    emptyOpt.value = '';
    emptyOpt.textContent = 'No installed versions';
    extSelect.appendChild(emptyOpt);
    dirSelect.appendChild(typeof emptyOpt.cloneNode === 'function' ? emptyOpt.cloneNode(true) : document.createElement('option'));
    extSelect.value = '';
    dirSelect.value = '';
    return;
  }

  const defaultId = (installed.find((i) => i.isActive) || installed[0]).id;
  if (!appState.selectedExtVersion) appState.selectedExtVersion = defaultId;
  if (!appState.selectedDirectivesVersion) appState.selectedDirectivesVersion = defaultId;

  installed.forEach((item) => {
    const label = `${item.version} (${(item.type || '').toUpperCase()})${item.isActive ? ' [Active]' : ''}`;

    const optExt = document.createElement('option');
    optExt.value = item.id;
    optExt.textContent = label;
    if (item.id === appState.selectedExtVersion) optExt.selected = true;
    extSelect.appendChild(optExt);

    const optDir = document.createElement('option');
    optDir.value = item.id;
    optDir.textContent = label;
    if (item.id === appState.selectedDirectivesVersion) optDir.selected = true;
    dirSelect.appendChild(optDir);
  });

  extSelect.value = appState.selectedExtVersion;
  dirSelect.value = appState.selectedDirectivesVersion;
}

function syncExtCategoryChips(extensions) {
  if (typeof document === 'undefined') return;
  const container = document.getElementById('ext-category-chips');
  if (!container || !Array.isArray(extensions) || extensions.length === 0) return;

  const categories = Array.from(new Set(extensions.map((ext) => ext && ext.category).filter(Boolean))).sort((a, b) => a.localeCompare(b));
  if (selectedCategory !== 'all' && !categories.some((c) => c.toLowerCase() === selectedCategory.toLowerCase())) {
    selectedCategory = 'all';
  }

  container.innerHTML = [
    `<button class="chip${selectedCategory === 'all' ? ' active' : ''}" data-cat="all" type="button">All</button>`,
    ...categories.map((cat) => {
      const isSelected = selectedCategory.toLowerCase() === cat.toLowerCase();
      return `<button class="chip${isSelected ? ' active' : ''}" data-cat="${escapeHtml(cat)}" type="button">${escapeHtml(cat)}</button>`;
    })
  ].join('');
}

// EXTENSIONS
async function loadExtensions() {
  const versionId = appState.selectedExtVersion || (appState.current ? appState.current.id : null);
  if (!versionId) {
    if (extensionsListEl) extensionsListEl.innerHTML = '<div class="loading-state">No PHP version available.</div>';
    return;
  }

  try {
    const exts = await window.api.phpGetExtensions(versionId);
    appState.extensions = Array.isArray(exts) ? exts : [];
    syncExtCategoryChips(appState.extensions);
    renderExtensionsList();
  } catch (err) {
    if (extensionsListEl) {
      extensionsListEl.innerHTML = `<div class="loading-state is-error">Failed to load extensions: ${escapeHtml(err.message)}</div>`;
    }
  }
}

function renderExtensionsList() {
  if (!extensionsListEl) return;
  extensionsListEl.innerHTML = '';

  const searchInput = typeof document !== 'undefined' ? document.getElementById('ext-search-input') : null;
  const searchQuery = searchInput ? searchInput.value.toLowerCase().trim() : '';

  const filtered = (appState.extensions || []).filter((ext) => {
    const matchCat = selectedCategory === 'all' || (ext.category || '').toLowerCase() === selectedCategory.toLowerCase();
    const matchSearch = !searchQuery ||
      (ext.name || '').toLowerCase().includes(searchQuery) ||
      (ext.id || '').toLowerCase().includes(searchQuery) ||
      (ext.description || '').toLowerCase().includes(searchQuery) ||
      (ext.dll || '').toLowerCase().includes(searchQuery);

    return matchCat && matchSearch;
  });

  if (filtered.length === 0) {
    extensionsListEl.innerHTML = '<div class="loading-state">No extensions match your filter.</div>';
    return;
  }

  filtered.forEach((ext) => {
    const card = document.createElement('div');
    card.className = 'ext-row-card';

    card.innerHTML = `
      <div class="ext-info">
        <div class="ext-title-line">
          <h4>${escapeHtml(ext.name)}</h4>
          <span class="ext-category-badge">${escapeHtml(ext.category)}</span>
          ${ext.isZend ? '<span class="ext-category-badge ext-zend-badge">Zend</span>' : ''}
          <span class="ext-dll-code">(${escapeHtml(ext.dll)})</span>
        </div>
        <div class="ext-desc">${escapeHtml(ext.description)}</div>
      </div>

      <div class="ext-switch-box">
        <label class="switch">
          <input type="checkbox" class="switch-input" ${ext.enabled ? 'checked' : ''} data-id="${escapeHtml(ext.id)}">
          <span class="slider"></span>
        </label>
      </div>
    `;

    const checkbox = card.querySelector('input[type="checkbox"]');
    if (checkbox) {
      checkbox.addEventListener('change', async (e) => {
        const enabled = e.target.checked;
        try {
          const versionId = appState.selectedExtVersion || (appState.current && appState.current.id);
          await window.api.phpSetExtensionStatus({
            versionId,
            extensionId: ext.id,
            enabled
          });
          ext.enabled = enabled;
          showToast(`${ext.name} ${enabled ? 'enabled' : 'disabled'} in php.ini!`);
        } catch (err) {
          e.target.checked = !enabled;
          showToast(`Failed to update extension: ${err.message}`, true);
        }
      });
    }

    extensionsListEl.appendChild(card);
  });
}

// ENABLE COMMON EXTENSIONS
async function enableCommonWebExtensions() {
  const versionId = appState.selectedExtVersion || (appState.current ? appState.current.id : null);
  if (!versionId) return;

  const stack = ['curl', 'fileinfo', 'gd', 'intl', 'mbstring', 'openssl', 'pdo_mysql', 'pdo_sqlite', 'sqlite3', 'zip'];

  try {
    for (const extId of stack) {
      await window.api.phpSetExtensionStatus({ versionId, extensionId: extId, enabled: true });
    }
    showToast('Standard Web Stack extensions enabled!');
    await loadExtensions();
  } catch (err) {
    showToast(`Error: ${err.message}`, true);
  }
}

// DIRECTIVES / SETTINGS (Canonical Dotted Keys)
async function loadDirectives() {
  const versionId = appState.selectedDirectivesVersion || (appState.current ? appState.current.id : null);
  if (!versionId) return;

  try {
    const directives = (await window.api.phpGetDirectives(versionId)) || {};
    appState.directives = directives;

    const memInput = document.getElementById('input-memory-limit');
    const uploadInput = document.getElementById('input-upload-max-filesize');
    const postInput = document.getElementById('input-post-max-size');
    const execInput = document.getElementById('input-max-execution-time');
    if (memInput) memInput.value = directives['memory_limit'] || '';
    if (uploadInput) uploadInput.value = directives['upload_max_filesize'] || '';
    if (postInput) postInput.value = directives['post_max_size'] || '';
    if (execInput) execInput.value = directives['max_execution_time'] || '';

    const dispRaw = String(directives['display_errors'] || '').toLowerCase();
    const isDisplayErrorsOn = dispRaw === 'on' || dispRaw === '1';
    const swDisp = document.getElementById('switch-display-errors');
    const lblDisp = document.getElementById('display-errors-label');
    if (swDisp) swDisp.checked = isDisplayErrorsOn;
    if (lblDisp) lblDisp.textContent = isDisplayErrorsOn ? 'On' : 'Off';

    const opcacheRaw = String(directives['opcache.enable'] || '').toLowerCase();
    const isOpcacheOn = opcacheRaw === '1' || opcacheRaw === 'on';
    const swOpcache = document.getElementById('switch-opcache-enable');
    const lblOpcache = document.getElementById('opcache-enable-label');
    if (swOpcache) swOpcache.checked = isOpcacheOn;
    if (lblOpcache) lblOpcache.textContent = isOpcacheOn ? 'On' : 'Off';

    const tzVal = String(directives['date.timezone'] || '').trim() || 'UTC';
    const tzSelect = document.getElementById('select-timezone');
    if (tzSelect) {
      const optionList = Array.from(tzSelect.options || tzSelect.children || []);
      const hasOption = optionList.some((opt) => opt && opt.value === tzVal);
      if (!hasOption) {
        const customOpt = document.createElement('option');
        customOpt.value = tzVal;
        customOpt.textContent = `${tzVal} (Custom)`;
        if (typeof customOpt.setAttribute === 'function') {
          customOpt.setAttribute('data-custom-timezone', 'true');
        }
        tzSelect.appendChild(customOpt);
      }
      tzSelect.value = tzVal;
    }
  } catch (err) {
    showToast(`Failed to load settings: ${err.message}`, true);
  }
}

async function saveDirectives() {
  const versionId = appState.selectedDirectivesVersion || (appState.current ? appState.current.id : null);
  if (!versionId) return;

  const updates = {
    'memory_limit': document.getElementById('input-memory-limit').value.trim(),
    'upload_max_filesize': document.getElementById('input-upload-max-filesize').value.trim(),
    'post_max_size': document.getElementById('input-post-max-size').value.trim(),
    'max_execution_time': document.getElementById('input-max-execution-time').value.trim(),
    'display_errors': document.getElementById('switch-display-errors').checked ? 'On' : 'Off',
    'opcache.enable': document.getElementById('switch-opcache-enable').checked ? '1' : '0',
    'date.timezone': document.getElementById('select-timezone').value
  };

  try {
    const refreshed = await window.api.phpUpdateDirectives({ versionId, updates });
    if (refreshed && typeof refreshed === 'object') {
      appState.directives = refreshed;
    }
    showToast('PHP settings saved to php.ini!');
  } catch (err) {
    showToast(`Failed to save settings: ${err.message}`, true);
  }
}

// GO SETTINGS & ENVIRONMENT (go env -w / -u + HKCU Migration)
const GO_CURATED_KEYS = ['GOPATH', 'GOBIN', 'GOMODCACHE', 'GOPROXY', 'GOPRIVATE', 'CGO_ENABLED', 'GOTOOLCHAIN'];

function getGoSettingEntry(key) {
  const snap = appState.goSettings;
  if (!snap) return null;
  const upper = String(key || '').toUpperCase();
  const inCurated = Array.isArray(snap.curated) ? snap.curated.find((e) => e && String(e.key).toUpperCase() === upper) : null;
  if (inCurated) return inCurated;
  const inAll = Array.isArray(snap.entries) ? snap.entries.find((e) => e && String(e.key).toUpperCase() === upper) : null;
  return inAll || null;
}

function setGoCgoSelection(val, disabled = false) {
  const norm = val === '1' || val === '0' ? val : '';
  appState.goCgoSelected = norm;
  ['btn-go-cgo-auto', 'btn-go-cgo-on', 'btn-go-cgo-off'].forEach((id) => {
    const btn = document.getElementById(id);
    if (!btn) return;
    const btnVal = (btn.dataset && btn.dataset.cgo !== undefined) ? btn.dataset.cgo : '';
    btn.classList.toggle('active', btnVal === norm);
    btn.disabled = Boolean(disabled);
  });
}

function openGoEnvFolder() {
  const goEnvPath = appState.goSettings && appState.goSettings.goEnvPath ? String(appState.goSettings.goEnvPath).trim() : '';
  const dir = goEnvPath.replace(/[\\/]+[^\\/]+$/, '');
  window.api.openFolder(dir || '');
}

async function loadGoSettings() {
  try {
    const snap = await window.api.goGetSettings();
    appState.goSettings = snap || null;
    renderGoSettings();
    return snap;
  } catch (err) {
    appState.goSettings = {
      dependencySatisfied: false,
      dependencyMessage: err && err.message ? err.message : 'Failed to load Go settings.',
      curated: [],
      entries: []
    };
    renderGoSettings();
    return appState.goSettings;
  }
}

function renderGoAllEnvInspector() {
  const snap = appState.goSettings;
  const countEl = document.getElementById('go-all-env-count');
  const listEl = document.getElementById('go-all-env-list');
  const panelEl = document.getElementById('go-all-env-panel');
  const toggleBtnEl = document.getElementById('btn-toggle-go-all-env');

  if (panelEl) panelEl.classList.toggle('hidden', !appState.goAllEnvExpanded);
  if (toggleBtnEl) toggleBtnEl.textContent = appState.goAllEnvExpanded ? 'Hide All go env' : 'Show All go env';

  const entries = (snap && snap.dependencySatisfied && Array.isArray(snap.entries)) ? snap.entries : [];
  if (countEl) countEl.textContent = String(entries.length);
  if (!listEl) return;

  listEl.innerHTML = '';
  if (entries.length === 0) {
    listEl.innerHTML = '<div style="color: var(--text-muted); font-size: 12.5px;">No Go environment variables available.</div>';
    return;
  }

  const searchEl = document.getElementById('go-env-search');
  const changedEl = document.getElementById('go-env-changed-only');
  const query = searchEl ? String(searchEl.value || '').toLowerCase().trim() : '';
  const changedOnly = Boolean(changedEl && changedEl.checked);

  const filtered = entries.filter((entry) => {
    if (!entry) return false;
    if (changedOnly && !entry.changed) return false;
    if (!query) return true;
    return String(entry.key || '').toLowerCase().includes(query) ||
           String(entry.value || '').toLowerCase().includes(query);
  });

  if (filtered.length === 0) {
    listEl.innerHTML = '<div style="color: var(--text-muted); font-size: 12.5px;">No Go variables match the current filter.</div>';
    return;
  }

  filtered.forEach((entry) => {
    const row = document.createElement('div');
    row.className = `go-all-env-row${entry.changed ? ' is-changed' : ''}`;

    let tagsHtml = '';
    if (entry.changed) {
      tagsHtml += '<span class="path-origin-tag ours">Custom</span> ';
    }
    if (entry.readOnly) {
      tagsHtml += '<span class="path-origin-tag external">Protected</span> ';
    }
    if (entry.overrideScope === 'user') {
      tagsHtml += `<span class="path-origin-tag warn">${entry.hasSystemOverride ? 'HKCU + HKLM' : 'User Env'}</span>`;
    } else if (entry.overrideScope === 'system') {
      tagsHtml += '<span class="path-origin-tag external">System Env</span>';
    } else if (entry.overrideScope === 'session') {
      tagsHtml += '<span class="path-origin-tag warn">Session</span>';
    }

    row.innerHTML = `
      <div class="go-all-env-main">
        <span class="go-all-env-key">${escapeHtml(entry.key)}</span>
        <code class="go-all-env-val">${escapeHtml(entry.value || '(unset)')}</code>
      </div>
      <div>${tagsHtml}</div>
    `;
    listEl.appendChild(row);
  });
}

function renderGoSettings() {
  const snap = appState.goSettings;
  const depSatisfied = Boolean(snap && snap.dependencySatisfied);

  const envFileEl = document.getElementById('go-env-file-path');
  const activeVerEl = document.getElementById('go-settings-active-version');
  const depAlertEl = document.getElementById('go-settings-dependency-alert');
  const depDescEl = document.getElementById('go-settings-dependency-desc');
  const saveBtnEl = document.getElementById('btn-go-save-settings');
  const openEnvBtnEl = document.getElementById('btn-go-open-env-folder');

  if (envFileEl) envFileEl.textContent = (depSatisfied && snap.goEnvPath) ? snap.goEnvPath : '—';
  if (activeVerEl) {
    activeVerEl.textContent = (depSatisfied && snap.activeVersion && snap.activeVersion.version)
      ? `Go ${snap.activeVersion.version}`
      : 'Inactive / Disabled';
  }
  if (depAlertEl) depAlertEl.classList.toggle('hidden', depSatisfied);
  if (depDescEl && !depSatisfied) {
    depDescEl.textContent = (snap && snap.dependencyMessage) || 'Go Settings require an active enabled Go version.';
  }
  if (saveBtnEl) saveBtnEl.disabled = !depSatisfied;
  if (openEnvBtnEl) openEnvBtnEl.disabled = !(depSatisfied && snap && snap.goEnvPath);

  GO_CURATED_KEYS.forEach((key) => {
    const entry = depSatisfied ? getGoSettingEntry(key) : null;
    const scope = (entry && entry.overrideScope) || '';
    const isOverridden = Boolean(scope);
    const hasSys = Boolean(entry && entry.hasSystemOverride);

    const badgeEl = document.getElementById(`badge-go-${key}`);
    if (badgeEl) {
      if (!depSatisfied || !entry) {
        badgeEl.className = 'go-state-badge hidden';
      } else if (entry.changed) {
        badgeEl.className = 'go-state-badge is-changed';
        badgeEl.textContent = 'Custom';
      } else {
        badgeEl.className = 'go-state-badge';
        badgeEl.textContent = 'Default';
      }
    }

    const overrideEl = document.getElementById(`override-go-${key}`);
    if (overrideEl) {
      if (!depSatisfied || !isOverridden) {
        overrideEl.className = 'go-override-banner hidden';
        overrideEl.innerHTML = '';
      } else {
        overrideEl.className = `go-override-banner${scope === 'system' || hasSys ? ' is-system' : ''}`;
        const safeVal = escapeHtml(entry.overrideValue || '');
        if (scope === 'user' && hasSys) {
          overrideEl.innerHTML = `<strong>Overridden by User Env (HKCU) + System Env (HKLM)</strong> System (HKLM) override blocks one-click HKCU migration; remove System variable first. (<code>${safeVal}</code>)`;
        } else if (scope === 'user') {
          overrideEl.innerHTML = `<strong>Overridden by User Env (HKCU)</strong> Windows User variable shadows <code>go env -w</code>. (<code>${safeVal}</code>)`;
        } else if (scope === 'system') {
          overrideEl.innerHTML = `<strong>Overridden by System Env (HKLM)</strong> Administrator-managed System variable cannot be modified with zero UAC. (<code>${safeVal}</code>)`;
        } else {
          overrideEl.innerHTML = `<strong>Overridden in Session</strong> Inherited from parent shell environment. (<code>${safeVal}</code>)`;
        }
      }
    }

    if (key === 'CGO_ENABLED') {
      let cgoVal = '';
      if (entry && (entry.changed || isOverridden)) {
        cgoVal = (entry.value === '1' || entry.value === '0') ? entry.value : '';
      }
      setGoCgoSelection(cgoVal, !depSatisfied || isOverridden);
    } else {
      const inputEl = document.getElementById(`input-go-${key}`);
      if (inputEl) {
        inputEl.value = entry ? (entry.value || '') : '';
        inputEl.disabled = !depSatisfied || isOverridden;
      }
    }

    const resetBtn = document.getElementById(`btn-go-reset-${key}`);
    if (resetBtn) resetBtn.disabled = !depSatisfied || isOverridden;

    const migrateBtn = document.getElementById(`btn-go-migrate-${key}`);
    if (migrateBtn) {
      const canMigrate = depSatisfied && scope === 'user' && !hasSys;
      migrateBtn.classList.toggle('hidden', !canMigrate);
      migrateBtn.disabled = !canMigrate;
    }

    if (key === 'GOPATH' || key === 'GOMODCACHE') {
      const openBtn = document.getElementById(`btn-go-open-${key}`);
      if (openBtn) {
        openBtn.disabled = !(depSatisfied && entry && String(entry.value || '').trim());
      }
    }
  });

  renderGoAllEnvInspector();
}

async function saveGoSettings() {
  const snap = appState.goSettings;
  if (!snap || !snap.dependencySatisfied) return;

  const updates = {};
  GO_CURATED_KEYS.forEach((key) => {
    const entry = getGoSettingEntry(key);
    if (entry && entry.overrideScope) return;

    if (key === 'CGO_ENABLED') {
      const baseCgo = entry && entry.changed ? (entry.value || '') : '';
      const curCgo = appState.goCgoSelected || '';
      if (curCgo !== baseCgo) {
        updates[key] = curCgo;
      }
      return;
    }

    const inputEl = document.getElementById(`input-go-${key}`);
    if (!inputEl || inputEl.disabled) return;
    const curVal = String(inputEl.value || '').trim();
    const baseVal = entry ? String(entry.value || '').trim() : '';
    if (curVal !== baseVal) {
      updates[key] = curVal;
    }
  });

  if (Object.keys(updates).length === 0) {
    showToast('No Go setting changes to save.');
    return;
  }

  try {
    const refreshed = await window.api.goSetSettings(updates);
    appState.goSettings = refreshed || snap;
    renderGoSettings();
    showToast('Go settings saved via go env -w!');
  } catch (err) {
    showToast(`Failed to save Go settings: ${err.message}`, true);
  }
}

async function resetGoSetting(key) {
  const snap = appState.goSettings;
  if (!snap || !snap.dependencySatisfied) return;

  try {
    const refreshed = await window.api.goUnsetSettings([key]);
    appState.goSettings = refreshed || snap;
    renderGoSettings();
    showToast(`Reset ${key} to Go default.`);
  } catch (err) {
    showToast(`Failed to reset ${key}: ${err.message}`, true);
  }
}

async function handleMigrateGoOverride(key) {
  const snap = appState.goSettings;
  if (!snap || !snap.dependencySatisfied) return;
  const entry = getGoSettingEntry(key);
  if (!entry || entry.overrideScope !== 'user' || entry.hasSystemOverride) return;

  const val = String(entry.overrideValue || '').trim();
  const confirmed = await showConfirmModal({
    title: `Migrate ${key} to go/env?`,
    message: `Remove Windows User (HKCU) variable "${key}" and save its value in Go's shared go/env file? Already-open terminals may need a restart to pick up the change.`,
    items: [`${key}=${val || '(empty)'}`],
    confirmLabel: 'Migrate to go/env'
  });
  if (!confirmed) return;

  try {
    const refreshed = await window.api.goMigrateUserEnvOverride({ key, value: val });
    appState.goSettings = refreshed || snap;
    renderGoSettings();
    showToast(`Migrated ${key} to go/env! Restart open terminals if needed.`);
  } catch (err) {
    showToast(`Failed to migrate ${key}: ${err.message}`, true);
  }
}

// ==========================================
// GO GLOBAL TOOLS LOGIC
// ==========================================

function openGoToolsConsoleDrawer(title = 'Go Tools Command') {
  const drawer = document.getElementById('go-tools-console-drawer');
  if (!drawer) return;
  const titleEl = document.getElementById('go-tools-console-title');
  if (titleEl) titleEl.textContent = title;
  const spinner = document.getElementById('go-tools-console-spinner');
  if (spinner) spinner.classList.remove('hidden');
  drawer.classList.remove('hidden');
}

function finishGoToolsConsoleDrawer() {
  const spinner = document.getElementById('go-tools-console-spinner');
  if (spinner) spinner.classList.add('hidden');
}

function closeGoToolsConsoleDrawer() {
  const drawer = document.getElementById('go-tools-console-drawer');
  if (drawer) drawer.classList.add('hidden');
}

function appendGoToolsConsoleLog(line) {
  const output = document.getElementById('go-tools-console-output');
  if (output) {
    output.textContent += line + '\n';
    output.scrollTop = output.scrollHeight;
  }
}

function clearGoToolsConsoleLog() {
  const output = document.getElementById('go-tools-console-output');
  if (output) output.textContent = '';
}

function openGoToolsBinFolder() {
  const snap = appState.goTools;
  const dir = snap && snap.goBinDir ? String(snap.goBinDir).trim() : '';
  if (window.api && typeof window.api.openFolder === 'function') {
    window.api.openFolder(dir);
  }
}

async function loadGoTools() {
  if (!window.api || typeof window.api.goGetTools !== 'function') return;
  try {
    appState.goTools = await window.api.goGetTools();
  } catch (err) {
    appState.goTools = null;
    showToast(`Failed to scan Go tools: ${err.message}`, true);
  }
  renderGoTools();
}

function renderGoTools() {
  const snap = appState.goTools;
  const depSatisfied = Boolean(snap && snap.dependencySatisfied);

  const depAlertEl = document.getElementById('go-tools-dependency-alert');
  const depDescEl = document.getElementById('go-tools-dependency-desc');
  if (depAlertEl) {
    depAlertEl.classList.toggle('hidden', !snap || depSatisfied);
  }
  if (depDescEl && snap && snap.dependencyMessage) {
    depDescEl.textContent = snap.dependencyMessage;
  }

  const binDirEl = document.getElementById('go-tools-bin-dir');
  if (binDirEl) binDirEl.textContent = (snap && snap.goBinDir) ? snap.goBinDir : '—';

  const activeGoEl = document.getElementById('go-tools-active-go');
  if (activeGoEl) {
    activeGoEl.textContent = (depSatisfied && snap && snap.activeVersion)
      ? `Go ${snap.activeVersion.version}`
      : 'Inactive / Disabled';
  }

  const tools = (snap && Array.isArray(snap.tools)) ? snap.tools : [];
  const totalCountEl = document.getElementById('go-tools-count-total');
  const staleCountEl = document.getElementById('go-tools-count-stale');
  const outdatedCountEl = document.getElementById('go-tools-count-outdated');
  if (totalCountEl) totalCountEl.textContent = String((snap && typeof snap.toolsCount === 'number') ? snap.toolsCount : tools.length);
  if (staleCountEl) staleCountEl.textContent = String((snap && typeof snap.staleCount === 'number') ? snap.staleCount : 0);
  if (outdatedCountEl) outdatedCountEl.textContent = String((snap && typeof snap.outdatedCount === 'number') ? snap.outdatedCount : 0);

  const pathBadgeEl = document.getElementById('go-tools-bin-path-badge');
  const togglePathBtn = document.getElementById('btn-go-tools-toggle-path');
  const inPath = Boolean(snap && snap.isBinInPath);
  if (pathBadgeEl) {
    pathBadgeEl.textContent = snap ? (inPath ? 'In User PATH' : 'Not in PATH') : 'Checking...';
    pathBadgeEl.className = snap ? (inPath ? 'badge-pill in-path' : 'badge-pill not-in-path') : 'badge-pill';
  }
  if (togglePathBtn) {
    togglePathBtn.textContent = inPath ? 'Remove from PATH' : 'Add Bin to PATH';
    togglePathBtn.disabled = !(snap && snap.goBinDir);
  }

  const openBinBtn = document.getElementById('btn-go-tools-open-bin');
  if (openBinBtn) openBinBtn.disabled = !(snap && snap.goBinDir);

  const checkBtn = document.getElementById('btn-go-tools-check-updates');
  if (checkBtn) checkBtn.disabled = !depSatisfied;

  const pkgInput = document.getElementById('input-go-tool-pkg');
  const installBtn = document.getElementById('btn-go-tool-install');
  if (pkgInput) pkgInput.disabled = !depSatisfied;
  if (installBtn) installBtn.disabled = !depSatisfied;
  if (typeof document !== 'undefined') {
    document.querySelectorAll('.go-tool-chip').forEach((chip) => {
      chip.disabled = !depSatisfied;
    });
  }

  const updatableCount = tools.filter((t) => t.canUpdate).length;
  const staleRebuildCount = tools.filter((t) => t.isStaleToolchain && t.canRebuild).length;
  const btnRebuildStale = document.getElementById('btn-go-tools-rebuild-stale');
  const btnUpdateAll = document.getElementById('btn-go-tools-update-all');
  if (btnRebuildStale) {
    btnRebuildStale.textContent = `Rebuild All Stale (${staleRebuildCount})`;
    btnRebuildStale.disabled = !depSatisfied || staleRebuildCount === 0;
  }
  if (btnUpdateAll) {
    btnUpdateAll.disabled = !depSatisfied || updatableCount === 0;
  }

  const listEl = document.getElementById('go-tools-list');
  const emptyEl = document.getElementById('go-tools-empty');
  if (!listEl) return;
  listEl.innerHTML = '';

  const searchInput = document.getElementById('go-tools-search');
  const filter = (searchInput && searchInput.value ? searchInput.value : '').toLowerCase().trim();
  const visible = tools.filter((t) => {
    if (!filter) return true;
    return [t.binaryName, t.name, t.packagePath, t.modulePath, t.version, t.goVersion]
      .some((f) => String(f || '').toLowerCase().includes(filter));
  });

  if (emptyEl) {
    emptyEl.classList.toggle('hidden', visible.length > 0);
  }

  visible.forEach((tool) => {
    const row = document.createElement('div');
    row.className = 'go-tool-row';

    const badges = [];
    if (tool.version) {
      badges.push(`<span class="go-tool-badge-ver">${escapeHtml(tool.version)}</span>`);
    }
    if (tool.goVersion) {
      badges.push(`<span class="go-tool-badge-go">Built w/ ${escapeHtml(tool.goVersion)}</span>`);
    }
    if (tool.isStaleToolchain) {
      badges.push(`<span class="go-tool-badge-stale">Stale</span>`);
    }
    if (tool.isOutdated && tool.latestVersion) {
      badges.push(`<span class="go-tool-badge-outdated">Update: ${escapeHtml(tool.latestVersion)}</span>`);
    }
    if (!tool.isGoBinary) {
      badges.push(`<span class="go-tool-badge-nongo">Non-Go Binary</span>`);
    } else if (tool.isLocalBuild) {
      badges.push(`<span class="go-tool-badge-local">Local Build</span>`);
    }
    if (tool.updateCheckError) {
      badges.push(`<span class="go-tool-badge-err" title="${escapeHtml(tool.updateCheckError)}">Check Error</span>`);
    }

    const metaParts = [];
    if (tool.packagePath) metaParts.push(escapeHtml(tool.packagePath));
    else if (tool.path) metaParts.push(escapeHtml(tool.path));
    if (tool.sizeBytes > 0) {
      const mb = (tool.sizeBytes / (1024 * 1024)).toFixed(1);
      metaParts.push(`${mb} MB`);
    }
    if (tool.modTime) metaParts.push(escapeHtml(tool.modTime));

    row.innerHTML = `
      <div class="go-tool-row-main">
        <div class="go-tool-row-top">
          <span class="go-tool-row-title">${escapeHtml(tool.binaryName || tool.name)}</span>
          ${badges.join('')}
        </div>
        <div class="go-tool-row-meta">${metaParts.join(' | ')}</div>
      </div>
      <div class="go-tool-row-actions">
        ${tool.canRebuild ? '<button class="btn btn-xs btn-secondary btn-go-tool-rebuild" type="button">Rebuild</button>' : ''}
        ${tool.canUpdate ? '<button class="btn btn-xs btn-primary btn-go-tool-update" type="button">Update</button>' : ''}
        <button class="btn btn-xs btn-danger btn-go-tool-remove" type="button">Remove</button>
      </div>
    `;

    const rebuildBtn = row.querySelector('.btn-go-tool-rebuild');
    if (rebuildBtn) {
      rebuildBtn.disabled = !depSatisfied;
      rebuildBtn.addEventListener('click', async () => {
        await handleGoRebuildTools([tool.binaryName || tool.name], false);
      });
    }

    const updateBtn = row.querySelector('.btn-go-tool-update');
    if (updateBtn) {
      updateBtn.disabled = !depSatisfied;
      updateBtn.addEventListener('click', async () => {
        await handleGoUpdateTools([tool.binaryName || tool.name]);
      });
    }

    const removeBtn = row.querySelector('.btn-go-tool-remove');
    if (removeBtn) {
      removeBtn.addEventListener('click', async () => {
        await handleGoRemoveTool(tool.binaryName || tool.name);
      });
    }

    listEl.appendChild(row);
  });
}

async function handleGoToggleBinPath() {
  const snap = appState.goTools;
  if (!snap || !snap.goBinDir) return;
  try {
    const enable = !Boolean(snap.isBinInPath);
    const updatedInPath = await window.api.goToggleBinPath({ enable });
    snap.isBinInPath = Boolean(updatedInPath);
    renderGoTools();
    showToast(updatedInPath ? 'Added Go bin directory to User PATH!' : 'Removed Go bin directory from User PATH.');
  } catch (err) {
    showToast(`Failed updating Go bin User PATH: ${err.message}`, true);
  }
}

async function handleGoToolsCheckUpdates() {
  const snap = appState.goTools;
  if (!snap || !snap.dependencySatisfied) {
    showToast('Checking updates requires an active enabled Go version.', true);
    return;
  }
  const btn = document.getElementById('btn-go-tools-check-updates');
  if (btn) btn.disabled = true;
  try {
    showToast('Checking remote Go tool versions...');
    appState.goTools = await window.api.goCheckToolUpdates();
    renderGoTools();
    const outdated = appState.goTools ? appState.goTools.outdatedCount : 0;
    showToast(outdated > 0 ? `${outdated} Go tool update(s) available.` : 'All updatable Go tools are up to date.');
  } catch (err) {
    showToast(`Failed checking Go tool updates: ${err.message}`, true);
  } finally {
    if (btn) btn.disabled = !(appState.goTools && appState.goTools.dependencySatisfied);
  }
}

async function handleGoInstallTool(rawTarget) {
  const snap = appState.goTools;
  if (snap && !snap.dependencySatisfied) {
    showToast('Installing Go tools requires an active enabled Go version.', true);
    return;
  }
  const input = document.getElementById('input-go-tool-pkg');
  const target = String(rawTarget !== undefined ? rawTarget : (input ? input.value : '')).trim();
  if (!target) {
    showToast('Please enter a Go package path (e.g. golang.org/x/tools/gopls@latest)', true);
    return;
  }

  clearGoToolsConsoleLog();
  openGoToolsConsoleDrawer(`Installing Go tool: ${target}`);
  try {
    const res = await window.api.goInstallTool({ target });
    if (res && res.snapshot) {
      appState.goTools = res.snapshot;
    } else {
      await loadGoTools();
    }
    renderGoTools();
    if (res && res.success) {
      if (input) input.value = '';
      showToast(`Installed ${target}!`);
    } else {
      showToast(`Install failed: ${res && res.error ? res.error : 'Unknown error'}`, true);
    }
  } catch (err) {
    appendGoToolsConsoleLog(`[ERROR] ${err.message}`);
    showToast(`Install error: ${err.message}`, true);
  } finally {
    finishGoToolsConsoleDrawer();
  }
}

async function handleGoUpdateTools(names = []) {
  const snap = appState.goTools;
  if (snap && !snap.dependencySatisfied) {
    showToast('Updating Go tools requires an active enabled Go version.', true);
    return;
  }
  const list = Array.isArray(names) ? names.filter(Boolean) : [];
  const label = list.length > 0 ? `Updating ${list.join(', ')}` : 'Updating All Global Go Tools (@latest)';

  clearGoToolsConsoleLog();
  openGoToolsConsoleDrawer(label);
  try {
    const res = await window.api.goUpdateTools({ names: list });
    if (res && res.snapshot) {
      appState.goTools = res.snapshot;
    } else {
      await loadGoTools();
    }
    renderGoTools();
    if (res && res.success) {
      const okCount = (res.succeeded || []).length;
      const skipCount = (res.skipped || []).length;
      showToast(skipCount > 0 ? `Updated ${okCount} tool(s) (${skipCount} local/non-Go skipped).` : `Updated ${okCount} Go tool(s)!`);
    } else {
      const failSummary = res && Array.isArray(res.failed) && res.failed.length > 0
        ? res.failed.map((f) => `${f.name}: ${f.error}`).join('; ')
        : (res && res.error) || 'Update failed';
      showToast(`Update completed with errors: ${failSummary}`, true);
    }
  } catch (err) {
    appendGoToolsConsoleLog(`[ERROR] ${err.message}`);
    showToast(`Update error: ${err.message}`, true);
  } finally {
    finishGoToolsConsoleDrawer();
  }
}

async function handleGoRebuildTools(names = [], staleOnly = true) {
  const snap = appState.goTools;
  if (snap && !snap.dependencySatisfied) {
    showToast('Rebuilding Go tools requires an active enabled Go version.', true);
    return;
  }
  const list = Array.isArray(names) ? names.filter(Boolean) : [];
  const label = list.length > 0
    ? `Pinned Rebuild: ${list.join(', ')}`
    : (staleOnly ? 'Rebuilding All Stale Go Tools (Pinned)' : 'Rebuilding All Go Tools (Pinned)');

  clearGoToolsConsoleLog();
  openGoToolsConsoleDrawer(label);
  try {
    const res = await window.api.goRebuildTools({ names: list, staleOnly: Boolean(staleOnly) });
    if (res && res.snapshot) {
      appState.goTools = res.snapshot;
    } else {
      await loadGoTools();
    }
    renderGoTools();
    if (res && res.success) {
      const okCount = (res.succeeded || []).length;
      const skipCount = (res.skipped || []).length;
      showToast(skipCount > 0 ? `Rebuilt ${okCount} tool(s) (${skipCount} skipped).` : `Rebuilt ${okCount} Go tool(s) with active toolchain!`);
    } else {
      const failSummary = res && Array.isArray(res.failed) && res.failed.length > 0
        ? res.failed.map((f) => `${f.name}: ${f.error}`).join('; ')
        : (res && res.error) || 'Rebuild failed';
      showToast(`Rebuild completed with errors: ${failSummary}`, true);
    }
  } catch (err) {
    appendGoToolsConsoleLog(`[ERROR] ${err.message}`);
    showToast(`Rebuild error: ${err.message}`, true);
  } finally {
    finishGoToolsConsoleDrawer();
  }
}

async function handleGoRemoveTool(binaryName) {
  const target = String(binaryName || '').trim();
  if (!target) return;

  const confirmed = await showConfirmModal({
    title: 'Remove Global Go Tool?',
    message: 'Delete this compiled binary from your Go bin directory? This works offline even when Go is disabled.',
    items: [target],
    confirmLabel: 'Remove Binary'
  });
  if (!confirmed) return;

  try {
    const res = await window.api.goRemoveTool({ name: target });
    if (res && res.snapshot) {
      appState.goTools = res.snapshot;
    } else {
      await loadGoTools();
    }
    renderGoTools();
    showToast(`Removed ${target}!`);
  } catch (err) {
    showToast(`Failed to remove ${target}: ${err.message}`, true);
  }
}

function renderCliCheatSheet(engineId = getActiveEngineId()) {
  const sheetEl = document.getElementById('cli-cheat-sheet');
  if (!sheetEl) return;

  const id = String(engineId || 'php').toLowerCase();
  let rows;
  if (id === 'go') {
    rows = [
      { cmd: 'yawps status', desc: 'Show status across all engines & tools' },
      { cmd: 'yawps go list', desc: 'List installed Go versions and active version' },
      { cmd: 'yawps go install 1.24', desc: 'Download and install Go 1.24 (amd64)' },
      { cmd: 'yawps go use 1.24', desc: 'Switch active version to Go 1.24' },
      { cmd: 'yawps go update', desc: 'Check or install latest Go patch updates' },
      { cmd: 'yawps go enable', desc: 'Restore Go workstation PATH, junction & GOROOT' },
      { cmd: 'yawps go disable', desc: 'Disable Go on workstation without deleting versions' },
      { cmd: 'yawps go config', desc: 'Inspect or update go env settings (GOPROXY, GOTOOLCHAIN, HKCU migration)' },
      { cmd: 'yawps go tools', desc: 'Inspect, install, update, or rebuild global Go CLI tools' },
      { cmd: 'yawps go env fix', desc: 'Wire Go junction, GOROOT, and User PATH' }
    ];
  } else if (id === 'node') {
    rows = [
      { cmd: 'yawps status', desc: 'Show status across all engines & tools' },
      { cmd: 'yawps node list', desc: 'List installed Node.js versions and active version' },
      { cmd: 'yawps node install 24', desc: 'Download and install Node.js 24 LTS (x64)' },
      { cmd: 'yawps node use 24', desc: 'Switch active version to Node.js 24' },
      { cmd: 'yawps node update', desc: 'Check or install latest same-major Node.js updates' },
      { cmd: 'yawps node enable', desc: 'Restore Node.js workstation PATH & junction' },
      { cmd: 'yawps node disable', desc: 'Disable Node.js on workstation without deleting versions' },
      { cmd: 'yawps node env fix', desc: 'Wire the Node.js root junction into User PATH' },
      { cmd: 'yawps npm status', desc: 'Inspect npm availability, prefix, and global bin' },
      { cmd: 'yawps pnpm status', desc: 'Inspect pnpm availability, PNPM_HOME, and store' },
      { cmd: 'yawps yarn status', desc: 'Inspect Yarn Classic/Modern availability and config' },
      { cmd: 'yawps corepack status', desc: 'Show Corepack source, shims, and managed managers' },
      { cmd: 'yawps pkgman status', desc: 'Unified Node manager, Corepack, and conflict summary' }
    ];
  } else if (id === 'dart') {
    rows = [
      { cmd: 'yawps status', desc: 'Show status across all engines & tools' },
      { cmd: 'yawps dart list', desc: 'List installed Dart SDK versions and active version' },
      { cmd: 'yawps dart install 3.11', desc: 'Download and install Dart 3.11 (stable x64)' },
      { cmd: 'yawps dart install dev', desc: 'Download and install latest Dart dev channel build' },
      { cmd: 'yawps dart use 3.11', desc: 'Switch active version to Dart 3.11' },
      { cmd: 'yawps dart update', desc: 'Check or install same-branch Dart patch updates' },
      { cmd: 'yawps dart enable', desc: 'Restore Dart workstation PATH & junction' },
      { cmd: 'yawps dart disable', desc: 'Disable Dart on workstation without deleting versions' },
      { cmd: 'yawps dart env fix', desc: 'Wire Dart bin directory into User PATH' },
      { cmd: 'yawps cleanup', desc: 'Decouple YAWPS PATH entries and junctions' },
      { cmd: 'yawps gui', desc: 'Launch the YAWPS Desktop Window GUI' }
    ];
  } else if (id === 'flutter') {
    rows = [
      { cmd: 'yawps status', desc: 'Show status across all engines & tools' },
      { cmd: 'yawps flutter list', desc: 'List installed Flutter SDK versions and active version' },
      { cmd: 'yawps flutter install 3.50', desc: 'Download and install Flutter 3.50 (stable x64)' },
      { cmd: 'yawps flutter install beta', desc: 'Download and install latest Flutter beta release' },
      { cmd: 'yawps flutter use 3.50', desc: 'Switch active version to Flutter 3.50' },
      { cmd: 'yawps flutter update', desc: 'Check or install same-branch Flutter hotfix updates' },
      { cmd: 'yawps flutter enable', desc: 'Restore Flutter workstation PATH & junction' },
      { cmd: 'yawps flutter disable', desc: 'Disable Flutter on workstation without deleting versions' },
      { cmd: 'yawps flutter env fix', desc: 'Wire Flutter bin directory into User PATH (no FLUTTER_ROOT)' },
      { cmd: 'yawps cleanup', desc: 'Decouple YAWPS PATH entries and junctions' },
      { cmd: 'yawps gui', desc: 'Launch the YAWPS Desktop Window GUI' }
    ];
  } else {
    rows = [
      { cmd: 'yawps status', desc: 'Show status across all engines & tools' },
      { cmd: 'yawps php list', desc: 'List installed PHP versions and active version' },
      { cmd: 'yawps php install 8.3', desc: 'Download and install PHP 8.3 (NTS x64)' },
      { cmd: 'yawps php use 8.3', desc: 'Switch active version to PHP 8.3' },
      { cmd: 'yawps php update', desc: 'Check or install latest branch patch updates' },
      { cmd: 'yawps php enable', desc: 'Restore PHP workstation PATH & junction' },
      { cmd: 'yawps php disable', desc: 'Disable PHP on workstation without deleting versions' },
      { cmd: 'yawps php ext list', desc: 'List extensions for active PHP' },
      { cmd: 'yawps php ext enable mbstring', desc: 'Enable extension in php.ini' },
      { cmd: 'yawps composer list', desc: 'List global Composer packages' }
    ];
  }

  sheetEl.innerHTML = rows.map((row) => `
    <div class="cli-row">
      <code>${escapeHtml(row.cmd)}</code>
      <span>${escapeHtml(row.desc)}</span>
    </div>
  `).join('');
}

// ENVIRONMENT TAB
function renderEnvironmentTab() {
  const engineId = getActiveEngineId();
  const meta = getEngineMeta(engineId);

  if (appState.osInfo) {
    const osNameEl = document.getElementById('env-os-name');
    const osBadgeEl = document.getElementById('env-os-badge');
    if (osNameEl) osNameEl.textContent = `${appState.osInfo.osName} (NT ${appState.osInfo.kernel})`;
    if (osBadgeEl) {
      if (appState.osInfo.isSupported) {
        osBadgeEl.className = 'os-badge supported';
        osBadgeEl.textContent = 'Windows 10+ Compatible';
      } else {
        osBadgeEl.className = 'os-badge unsupported';
        osBadgeEl.textContent = 'Unsupported Windows Version';
      }
    }
  }

  renderCliCheatSheet(engineId);

  const ps = appState.pathStatus;
  if (!ps) return;

  const junctionEl = document.getElementById('env-junction-path');
  const targetEl = document.getElementById('env-target-path');
  if (junctionEl) junctionEl.textContent = ps.currentLink || '';
  if (targetEl) {
    targetEl.textContent = (appState.current && appState.engineEnabled)
      ? appState.current.path
      : (!appState.engineEnabled ? 'Disabled on Workstation' : 'None (No active version)');
  }

  // Show User PATH Entry when it differs from the junction path (e.g. Go uses current\bin)
  const pathEntryItemEl = document.getElementById('env-path-entry-item');
  const pathEntryEl = document.getElementById('env-path-entry');
  const normCurrent = String(ps.currentLink || '').trim().replace(/[\\/]+$/, '').toLowerCase();
  const normEntry = String(ps.pathEntry || '').trim().replace(/[\\/]+$/, '').toLowerCase();
  if (pathEntryEl) pathEntryEl.textContent = ps.pathEntry || '—';
  if (pathEntryItemEl) {
    const showPathEntry = engineId === 'node' || (normEntry && normEntry !== normCurrent);
    pathEntryItemEl.classList.toggle('hidden', !showPathEntry);
  }

  // Render engine environment variables card (e.g., GOROOT & GOPATH for Go)
  const envVarsCardEl = document.getElementById('env-vars-card');
  const envVarsListEl = document.getElementById('env-vars-list');
  const rawEnvVars = Array.isArray(ps.envVars)
    ? ps.envVars
    : (ps.envVars && typeof ps.envVars === 'object'
        ? Object.entries(ps.envVars).map(([name, value]) => ({
            name,
            value: String(value || ''),
            isConfigured: Boolean(value)
          }))
        : []);

  if (envVarsCardEl && envVarsListEl) {
    if (rawEnvVars.length === 0) {
      envVarsCardEl.classList.add('hidden');
      envVarsListEl.innerHTML = '';
    } else {
      envVarsCardEl.classList.remove('hidden');
      envVarsListEl.innerHTML = '';
      rawEnvVars.forEach((ev) => {
        const name = String(ev.name || '');
        const upperName = name.toUpperCase();
        const isConfigured = Boolean(ev.isConfigured);
        const value = String(ev.value || '');

        let statusText = isConfigured ? 'Configured' : 'Not Configured';
        let tagClass = isConfigured ? 'ours' : 'warn';
        if (upperName === 'GOPATH') {
          statusText = isConfigured ? 'Detected' : 'Not Set';
          tagClass = isConfigured ? 'ours' : 'external';
        } else if (upperName === 'NODE_OPTIONS' || upperName === 'NPM_CONFIG_PREFIX') {
          statusText = isConfigured ? 'Read-only' : 'Not Set';
          tagClass = 'external';
        } else if (upperName === 'PUB_CACHE') {
          statusText = isConfigured ? 'Read-only (Configured)' : 'Read-only (Default)';
          tagClass = 'external';
        } else if (upperName === 'FLUTTER_ROOT') {
          statusText = isConfigured ? 'External Override (Read-only)' : 'Not Set';
          tagClass = isConfigured ? 'warn' : 'external';
        } else if (upperName === 'GIT_PATH') {
          statusText = isConfigured ? 'Detected' : 'Missing (Required by Flutter)';
          tagClass = isConfigured ? 'ours' : 'warn';
        }

        const row = document.createElement('div');
        row.className = 'env-var-row';
        row.innerHTML = `
          <div>
            <span class="env-var-name">${escapeHtml(name)}</span>
            <code class="env-var-value">${escapeHtml(value || 'Not Set')}</code>
          </div>
          <div>
            <span class="path-origin-tag ${tagClass}">${escapeHtml(statusText)}</span>
          </div>
        `;
        envVarsListEl.appendChild(row);
      });
    }
  }

  const detectedListEl = document.getElementById('detected-paths-list');
  if (!detectedListEl) return;
  detectedListEl.innerHTML = '';

  const locations = Array.isArray(ps.activeLocations)
    ? ps.activeLocations
    : (Array.isArray(ps.activePhpLocations) ? ps.activePhpLocations : []);

  if (locations.length === 0) {
    detectedListEl.innerHTML = `<div style="color: var(--text-muted); font-size: 13px;">No ${escapeHtml(meta.exeName)} detected in system PATH yet.</div>`;
    return;
  }

  const managedDirLower = normEntry || normCurrent;
  locations.forEach((loc, idx) => {
    const locStr = String(loc || '');
    const parentDirLower = locStr
      .trim()
      .replace(/[\\/]+[^\\/]+$/, '')
      .replace(/[\\/]+$/, '')
      .toLowerCase();
    const isOurs = Boolean(managedDirLower && parentDirLower === managedDirLower);
    const isFlutterDartShadow = !isOurs && engineId === 'dart' && locStr.toLowerCase().includes('flutter');
    const row = document.createElement('div');
    row.className = `path-item-row ${isOurs ? 'is-ours' : ''}`;
    row.innerHTML = `
      <div>
        <strong class="path-rank">#${idx + 1}</strong>
        <code>${escapeHtml(loc)}</code>
      </div>
      <div>
        ${isOurs
          ? '<span class="path-origin-tag ours">Managed by YAWPS</span>'
          : (isFlutterDartShadow
              ? '<span class="path-origin-tag warn">External Dart (Flutter dart.bat)</span>'
              : `<span class="path-origin-tag external">External ${escapeHtml(meta.displayName)}</span>`)
        }
      </div>
    `;
    detectedListEl.appendChild(row);
  });
}

// ==========================================
// NODE PACKAGE MANAGERS TOOL IMPLEMENTATION
// ==========================================

const PKGMAN_MANAGER_IDS = ['npm', 'pnpm', 'yarn'];
const PKGMAN_SUB_TABS = [
  { tab: 'pkgman-tab-packages', button: 'pkgman-subtab-packages' },
  { tab: 'pkgman-tab-settings', button: 'pkgman-subtab-settings' },
  { tab: 'pkgman-tab-environment', button: 'pkgman-subtab-environment' }
];
const PKGMAN_PRESETS = ['typescript', 'ts-node', 'eslint', 'prettier', 'nodemon', 'serve', 'tsx', 'vitest'];
const PKGMAN_SKIP_LABELS = {
  'reserved-package': 'reserved package',
  'manager-not-installed': 'manager not installed',
  'unsupported-by-manager': 'unsupported by manager',
  'dependency-unsatisfied': 'Node dependency unsatisfied',
  'not-removable': 'not removable',
  'unknown': 'unknown'
};

function hasPkgmanApi() {
  return Boolean(
    typeof window !== 'undefined' &&
    window.api &&
    typeof window.api.pkgmanGetStatus === 'function'
  );
}

function canCallPkgman(method) {
  return Boolean(hasPkgmanApi() && typeof window.api[method] === 'function');
}

async function callPkgman(method, ...args) {
  if (!canCallPkgman(method)) {
    throw new Error('Node Package Managers bridge method is not available yet');
  }
  return window.api[method](...args);
}

function normalizePkgmanManagerId(managerId) {
  const id = String(managerId || '').toLowerCase().trim();
  return PKGMAN_MANAGER_IDS.includes(id) ? id : 'npm';
}

function normalizePkgmanSubTab(subTabId) {
  const id = String(subTabId || '').trim();
  return PKGMAN_SUB_TABS.some((entry) => entry.tab === id) ? id : 'pkgman-tab-packages';
}

function getPkgmanManagerStatus(managerId) {
  const id = normalizePkgmanManagerId(managerId);
  const status = appState.pkgmanStatus;
  const managers = status && Array.isArray(status.managers) ? status.managers : [];
  return managers.find((manager) => manager && String(manager.id || '').toLowerCase() === id) || null;
}

function getPkgmanCapabilities(manager) {
  return (manager && manager.capabilities && typeof manager.capabilities === 'object')
    ? manager.capabilities
    : {};
}

function getPkgmanVariant(manager) {
  return String((manager && manager.variant) || '').toLowerCase();
}

function pkgmanManagerLabel(managerId) {
  const manager = getPkgmanManagerStatus(managerId);
  return manager && manager.displayName ? manager.displayName : normalizePkgmanManagerId(managerId);
}

function getPkgmanSelection(managerId) {
  const id = normalizePkgmanManagerId(managerId);
  if (!appState.pkgmanSelectionByManager) appState.pkgmanSelectionByManager = {};
  if (!(appState.pkgmanSelectionByManager[id] instanceof Set)) {
    appState.pkgmanSelectionByManager[id] = new Set();
  }
  return appState.pkgmanSelectionByManager[id];
}

function getPkgmanPackagesCache(managerId) {
  const id = normalizePkgmanManagerId(managerId);
  if (!appState.pkgmanPackagesByManager) appState.pkgmanPackagesByManager = {};
  return Array.isArray(appState.pkgmanPackagesByManager[id]) ? appState.pkgmanPackagesByManager[id] : [];
}

function getPkgmanSettingsCache(managerId) {
  const id = normalizePkgmanManagerId(managerId);
  if (!appState.pkgmanSettingsByManager) appState.pkgmanSettingsByManager = {};
  return appState.pkgmanSettingsByManager[id] || null;
}

function syncActivePkgmanCaches(managerId = appState.activePkgmanManager) {
  const id = normalizePkgmanManagerId(managerId);
  appState.pkgmanPackages = getPkgmanPackagesCache(id);
  appState.pkgmanSettings = getPkgmanSettingsCache(id);
  appState.pkgmanSelection = getPkgmanSelection(id);
}

function isReservedPkgmanPackage(name) {
  const reserved = ['npm', 'pnpm', 'yarn', 'yarnpkg', 'corepack'];
  let base = String(name || '').trim().toLowerCase();
  if (base.startsWith('@')) {
    const slash = base.indexOf('/');
    if (slash >= 0) {
      base = base.slice(slash + 1);
      const at = base.indexOf('@');
      if (at >= 0) base = base.slice(0, at);
    }
  } else {
    const at = base.indexOf('@');
    if (at > 0) base = base.slice(0, at);
  }
  return reserved.includes(base);
}

function pkgmanSkipLabel(code) {
  return PKGMAN_SKIP_LABELS[String(code || '').toLowerCase()] || String(code || 'unknown');
}

function pkgmanIsMutable(manager) {
  const status = appState.pkgmanStatus;
  const caps = getPkgmanCapabilities(manager);
  return Boolean(
    status &&
    status.dependencySatisfied &&
    manager &&
    manager.available &&
    caps.globalPackages &&
    !caps.projectLocalOnly
  );
}

function pkgmanHomeLabel(manager) {
  const id = normalizePkgmanManagerId(manager && manager.id);
  if (id === 'pnpm') return 'PNPM_HOME';
  if (id === 'yarn') return 'Yarn Home';
  return 'Prefix';
}

function pkgmanHomeValue(manager) {
  if (!manager) return '';
  const id = normalizePkgmanManagerId(manager.id);
  if (id === 'npm') return manager.prefix || manager.home || '';
  return manager.home || manager.prefix || '';
}

function pkgmanOutdatedGuidance(manager) {
  const variant = getPkgmanVariant(manager);
  if (variant === 'yarn-modern') {
    return 'Outdated checks are not supported for Yarn Modern; use yarn dlx for one-off executables.';
  }
  if (variant === 'yarn-classic') {
    return 'Outdated checks are not supported for Yarn Classic; use yarn global upgrade.';
  }
  return '';
}

function pkgmanRepairLabel(manager) {
  const variant = getPkgmanVariant(manager);
  if (variant === 'yarn-modern') return '';
  if (variant === 'pnpm' || variant === 'yarn-classic') return 'Reinstall All';
  return 'Rebuild All';
}

function renderPkgmanStatusCard() {
  if (typeof document === 'undefined') return;
  const status = appState.pkgmanStatus;
  const activeId = normalizePkgmanManagerId(appState.activePkgmanManager);
  const manager = getPkgmanManagerStatus(activeId);

  const setText = (id, text) => {
    const el = document.getElementById(id);
    if (el) el.textContent = text;
  };

  setText('pkgman-status-title', 'Node Package Managers');
  setText('pkgman-subtitle', 'Manage global packages, settings, and PATH ownership for npm, pnpm, and Yarn.');

  const summaryParts = [];
  if (manager) {
    summaryParts.push(manager.displayName || activeId);
    if (manager.version) summaryParts.push(`v${manager.version}`);
    summaryParts.push(manager.available ? 'available' : 'unavailable');
    if (manager.source) summaryParts.push(manager.source);
  } else {
    summaryParts.push('Select a package manager');
  }
  if (status && status.dependencySatisfied) {
    if (status.nodeVersion) summaryParts.push(`Node ${status.nodeVersion}`);
    if (status.nodeAbi) summaryParts.push(`ABI ${status.nodeAbi}`);
  }
  setText('pkgman-status-sub', summaryParts.join(' • '));

  const depBadge = document.getElementById('pkgman-node-dependency-badge');
  if (depBadge) {
    if (appState.pkgmanError) {
      depBadge.className = 'pkgman-dependency-badge warning';
      depBadge.textContent = `Error: ${appState.pkgmanError}`;
    } else if (!status) {
      depBadge.className = 'pkgman-dependency-badge pending';
      depBadge.textContent = 'Bridge pending';
    } else if (status.dependencySatisfied) {
      const nodeVersion = status.nodeVersion ? ` ${status.nodeVersion}` : '';
      const abi = status.nodeAbi ? ` • ABI ${status.nodeAbi}` : '';
      depBadge.className = 'pkgman-dependency-badge success';
      depBadge.textContent = `Node${nodeVersion}${abi}`;
    } else {
      depBadge.className = 'pkgman-dependency-badge warning';
      depBadge.textContent = status.dependencyMessage || 'Node dependency unavailable';
    }
  }

  setText('pkgman-active-manager', manager && manager.displayName ? manager.displayName : activeId);
  setText('pkgman-manager-version', manager ? (manager.version || (manager.available ? 'Detected' : 'Unavailable')) : '—');
  setText('pkgman-manager-source', manager ? (manager.source || manager.variant || '—') : '—');
  setText('pkgman-manager-prefix-label', `${pkgmanHomeLabel(manager)}:`);
  setText('pkgman-manager-prefix', manager ? (pkgmanHomeValue(manager) || '—') : '—');
  setText('pkgman-manager-bin-label', manager ? `${getPkgmanVariant(manager) === 'pnpm' ? 'pnpm bin -g' : 'Global Bin'}:` : 'Global Bin:');
  setText('pkgman-manager-bin', manager ? (manager.globalBinDir || '—') : '—');
  setText('pkgman-global-bin-state', manager
    ? (manager.isGlobalBinInPath ? 'In User PATH' : (manager.globalBinPathState || 'Not in PATH'))
    : '—');
}

function renderPkgmanManagerSelector() {
  if (typeof document === 'undefined') return;
  const activeId = normalizePkgmanManagerId(appState.activePkgmanManager);

  PKGMAN_MANAGER_IDS.forEach((id) => {
    const manager = getPkgmanManagerStatus(id);
    const btn = document.getElementById(`pkgman-manager-btn-${id}`);
    if (btn) {
      btn.classList.toggle('active', id === activeId);
      btn.setAttribute('aria-selected', id === activeId ? 'true' : 'false');
    }
    const badge = document.getElementById(`pkgman-manager-badge-${id}`);
    if (badge) {
      let label = '—';
      if (manager) {
        if (manager.available) {
          const parts = [];
          if (manager.variant) parts.push(manager.variant);
          if (manager.source) parts.push(manager.source);
          label = parts.length > 0 ? parts.join(' / ') : 'available';
        } else {
          label = manager.source || 'missing';
        }
      }
      badge.textContent = label;
    }
  });
}

function syncPkgmanSubTabs() {
  if (typeof document === 'undefined') return;
  const active = normalizePkgmanSubTab(appState.activePkgmanSubTab);

  PKGMAN_SUB_TABS.forEach(({ tab, button }) => {
    const btn = document.getElementById(button);
    if (btn) {
      btn.classList.toggle('active', tab === active);
      btn.setAttribute('aria-selected', tab === active ? 'true' : 'false');
    }
    const pane = document.getElementById(tab);
    if (pane) pane.classList.toggle('active', tab === active);
  });
}

function renderPkgmanPresets() {
  const chipsEl = document.getElementById('pkgman-preset-chips');
  if (!chipsEl) return;
  chipsEl.innerHTML = PKGMAN_PRESETS.map((name) => `
    <button class="tool-chip pkgman-preset-chip" data-package="${escapeHtml(name)}" type="button">${escapeHtml(name)}</button>
  `).join('');
}

function renderPkgmanDriftBanner() {
  const banner = document.getElementById('pkgman-drift-banner');
  if (!banner) return;
  const manager = getPkgmanManagerStatus(appState.activePkgmanManager);
  const drift = manager && manager.drift;
  const visible = Boolean(drift && drift.hasDrift && !drift.dismissed);
  banner.classList.toggle('hidden', !visible);
  if (!visible) return;

  const textEl = document.getElementById('pkgman-drift-text');
  if (textEl) {
    const last = drift.lastNodeVersion || 'unknown';
    const current = drift.currentNodeVersion || 'unknown';
    const lastAbi = drift.lastNodeAbi || 'unknown';
    const currentAbi = drift.currentNodeAbi || 'unknown';
    textEl.textContent = `${manager.displayName} ABI drift: Node ${last} (ABI ${lastAbi}) -> Node ${current} (ABI ${currentAbi}); ${Number(drift.affectedPackages || 0)} package(s) affected. ${drift.message || ''}`.trim();
  }

  const repairBtn = document.getElementById('btn-pkgman-drift-repair');
  const repairLabel = pkgmanRepairLabel(manager);
  if (repairBtn) {
    repairBtn.textContent = repairLabel;
    repairBtn.classList.toggle('hidden', !repairLabel);
    repairBtn.disabled = !pkgmanIsMutable(manager);
  }
  const updateBtn = document.getElementById('btn-pkgman-drift-update');
  if (updateBtn) {
    const caps = getPkgmanCapabilities(manager);
    updateBtn.classList.toggle('hidden', !caps.outdatedCheck);
    updateBtn.disabled = !pkgmanIsMutable(manager);
  }
}

function renderPkgmanConflictBanner() {
  const banner = document.getElementById('pkgman-conflict-banner');
  if (!banner) return;
  const status = appState.pkgmanStatus;
  const manager = getPkgmanManagerStatus(appState.activePkgmanManager);
  const conflicts = (status && Array.isArray(status.conflicts)) ? status.conflicts.slice() : [];
  if (manager && manager.conflictMessage) conflicts.push(manager.conflictMessage);
  const shadowed = (manager && Array.isArray(manager.shadowedPaths)) ? manager.shadowedPaths : [];

  const visible = conflicts.length > 0 || shadowed.length > 0;
  banner.classList.toggle('hidden', !visible);
  if (!visible) return;

  const textEl = document.getElementById('pkgman-conflict-text');
  if (textEl) {
    const parts = [];
    if (conflicts.length > 0) parts.push(conflicts.join(' '));
    if (manager && manager.executablePath) parts.push(`Resolved executable: ${manager.executablePath}`);
    if (shadowed.length > 0) parts.push(`Shadowed paths: ${shadowed.join(', ')}`);
    parts.push('YAWPS will not remove either installation automatically.');
    textEl.textContent = parts.join(' ');
  }
}

function renderPkgmanYarnModernNotice() {
  const notice = document.getElementById('pkgman-yarn-modern-notice');
  if (!notice) return;
  const manager = getPkgmanManagerStatus(appState.activePkgmanManager);
  const isModern = getPkgmanVariant(manager) === 'yarn-modern';
  notice.classList.toggle('hidden', !isModern);
  if (!isModern) return;
  const textEl = document.getElementById('pkgman-yarn-modern-text');
  if (textEl) {
    textEl.textContent = 'Yarn 2+ installs dependencies inside each project. Project packageManager pins affect user shells through Corepack shims, but not YAWPS-invoked commands. YAWPS does not edit package.json, .yarnrc.yml, or lockfiles. Use yarn dlx for one-off executables.';
  }
}

function renderPkgmanPackages() {
  if (typeof document === 'undefined') return;
  const manager = getPkgmanManagerStatus(appState.activePkgmanManager);
  const managerId = normalizePkgmanManagerId(appState.activePkgmanManager);
  const caps = getPkgmanCapabilities(manager);
  const status = appState.pkgmanStatus;
  const packages = getPkgmanPackagesCache(managerId);
  const mutable = pkgmanIsMutable(manager);
  const projectLocalOnly = Boolean(caps.projectLocalOnly);
  const hasGlobalPackages = Boolean(caps.globalPackages) && !projectLocalOnly;

  const guidanceEl = document.getElementById('pkgman-packages-guidance');
  const guidanceText = document.getElementById('pkgman-packages-guidance-text');
  let guidance = '';
  if (!status) guidance = 'Node Package Managers bridge is pending; package actions will appear after phase 6.';
  else if (!status.dependencySatisfied) guidance = status.dependencyMessage || 'Activate and enable a Node.js version to manage global packages.';
  else if (!manager) guidance = 'Select a Node package manager.';
  else if (!manager.available) guidance = `${manager.displayName} is not available. Install it or enable Corepack shims to manage packages.`;
  else if (projectLocalOnly) guidance = 'Yarn Modern installs dependencies inside the project and has no global package surface. Use yarn dlx for one-off executables.';
  if (guidanceEl) guidanceEl.classList.toggle('hidden', !guidance);
  if (guidanceText) guidanceText.textContent = guidance;

  const installCard = document.getElementById('pkgman-package-install-card');
  if (installCard) installCard.classList.toggle('hidden', !hasGlobalPackages);
  const installBtn = document.getElementById('btn-pkgman-install');
  if (installBtn) installBtn.disabled = !hasGlobalPackages || !mutable;
  const packageInput = document.getElementById('pkgman-package-input');
  if (packageInput) packageInput.disabled = !hasGlobalPackages || !mutable;
  const packageVersionInput = document.getElementById('pkgman-package-version-input');
  if (packageVersionInput) packageVersionInput.disabled = !hasGlobalPackages || !mutable;
  const toolbar = document.getElementById('pkgman-packages-toolbar');
  if (toolbar) toolbar.classList.toggle('hidden', !hasGlobalPackages);
  renderPkgmanPresets();

  const selectAll = document.getElementById('pkgman-select-all');
  const checkBtn = document.getElementById('btn-pkgman-check-updates');
  const updateBtn = document.getElementById('btn-pkgman-update-all');
  const repairBtn = document.getElementById('btn-pkgman-repair-all');
  const removeBtn = document.getElementById('btn-pkgman-remove-selected');
  const clearBtn = document.getElementById('btn-pkgman-clear-selection');
  const outdatedGuidanceEl = document.getElementById('pkgman-outdated-guidance');
  const outdatedTextEl = document.getElementById('pkgman-outdated-text');

  const selection = getPkgmanSelection(managerId);
  const allVisible = packages.filter((pkg) => pkg && !(pkg.reserved || isReservedPkgmanPackage(pkg.name)));
  for (const name of Array.from(selection)) {
    if (!packages.some((pkg) => pkg && pkg.name === name)) selection.delete(name);
  }
  const selectedCount = selection.size;

  const selectableVisible = allVisible.filter((pkg) => mutable && pkg.removable !== false);
  if (selectAll) {
    selectAll.checked = selectableVisible.length > 0 && selectableVisible.every((pkg) => selection.has(pkg.name));
    selectAll.indeterminate = !selectAll.checked && selectableVisible.some((pkg) => selection.has(pkg.name));
    selectAll.disabled = !mutable || selectableVisible.length === 0;
  }
  const visibleCountEl = document.getElementById('pkgman-visible-count');
  if (visibleCountEl) visibleCountEl.textContent = String(packages.length);
  const countEl = document.getElementById('pkgman-packages-count');
  if (countEl) countEl.textContent = String(packages.length);
  const selectedBadge = document.getElementById('pkgman-selected-badge');
  if (selectedBadge) {
    selectedBadge.textContent = `${selectedCount} selected`;
    selectedBadge.classList.toggle('hidden', selectedCount === 0);
  }
  const selectedCountEl = document.getElementById('pkgman-selected-count');
  if (selectedCountEl) selectedCountEl.textContent = String(selectedCount);

  if (checkBtn) {
    checkBtn.classList.toggle('hidden', !hasGlobalPackages || !caps.outdatedCheck);
    checkBtn.disabled = !hasGlobalPackages || !caps.outdatedCheck;
  }
  if (updateBtn) updateBtn.disabled = !mutable;
  if (repairBtn) {
    const label = pkgmanRepairLabel(manager);
    repairBtn.textContent = label;
    repairBtn.classList.toggle('hidden', !label || !hasGlobalPackages);
    repairBtn.disabled = !mutable;
  }
  if (removeBtn) {
    removeBtn.classList.toggle('hidden', selectedCount === 0);
    removeBtn.disabled = !mutable;
  }
  if (clearBtn) clearBtn.classList.toggle('hidden', selectedCount === 0);
  const outdatedGuidance = pkgmanOutdatedGuidance(manager) || (manager && manager.outdatedError) || '';
  if (outdatedGuidanceEl) outdatedGuidanceEl.classList.toggle('hidden', !outdatedGuidance);
  if (outdatedTextEl) outdatedTextEl.textContent = outdatedGuidance;

  const listEl = document.getElementById('pkgman-package-list');
  const emptyEl = document.getElementById('pkgman-packages-empty');
  if (!listEl) return;
  listEl.innerHTML = '';
  if (!hasGlobalPackages || packages.length === 0) {
    if (emptyEl) {
      emptyEl.classList.remove('hidden');
      const titleEl = document.getElementById('pkgman-packages-empty-title');
      const descEl = document.getElementById('pkgman-packages-empty-desc');
      if (titleEl) titleEl.textContent = hasGlobalPackages ? 'No Global Packages Installed' : 'Global Packages Unavailable';
      if (descEl) descEl.textContent = hasGlobalPackages
        ? `No global ${manager ? manager.displayName : managerId} packages are installed yet.`
        : (guidance || 'Global package management is not available for this manager.');
    }
    return;
  }
  if (emptyEl) emptyEl.classList.add('hidden');

  listEl.innerHTML = packages.map((pkg) => {
    const reserved = Boolean(pkg.reserved || isReservedPkgmanPackage(pkg.name));
    const removable = pkg.removable !== false && !reserved;
    const selected = selection.has(pkg.name);
    const outdated = Boolean(pkg.isOutdated);
    return `
      <div class="composer-pkg-row pkgman-pkg-row${selected ? ' selected' : ''}">
        <div class="pkg-select-col">
          <input type="checkbox" class="pkg-checkbox pkgman-pkg-checkbox" data-package="${escapeHtml(pkg.name)}"${selected ? ' checked' : ''}${(!removable || !mutable) ? ' disabled' : ''} aria-label="Select ${escapeHtml(pkg.name)}">
        </div>
        <div class="pkg-row-main">
          <div class="pkg-row-top">
            <span class="pkg-row-title">${escapeHtml(pkg.name)}</span>
            <div class="pkg-row-badges">
              <span class="pkg-ver-badge">${escapeHtml(pkg.version || 'unknown')}</span>
              ${outdated && pkg.latest ? `<span class="pkg-constraint-badge">Update: ${escapeHtml(pkg.latest)}</span>` : ''}
              ${reserved ? '<span class="pkg-constraint-badge">Provisioned by Node/Corepack</span>' : ''}
              ${pkg.isPreset ? '<span class="pkg-license-tag">Preset</span>' : ''}
              ${pkg.engineCompatible === false ? `<span class="pkg-constraint-badge">Requires Node ${escapeHtml(pkg.enginesNode || 'newer')}</span>` : ''}
            </div>
          </div>
          <div class="pkg-row-desc">${escapeHtml(pkg.description || (reserved ? 'Reserved manager package; provision it through Node.js/Corepack.' : 'No description provided.'))}</div>
        </div>
        <div class="pkg-row-actions">
          <button class="btn btn-xs btn-secondary pkgman-pkg-update" data-package="${escapeHtml(pkg.name)}" type="button"${(reserved || !removable || !mutable) ? ' disabled' : ''}>Update</button>
          <button class="btn btn-xs btn-danger pkgman-pkg-remove" data-package="${escapeHtml(pkg.name)}" type="button"${(reserved || !removable || !mutable) ? ' disabled' : ''}>Remove</button>
        </div>
      </div>
    `;
  }).join('');
}

function renderPkgmanSettings() {
  if (typeof document === 'undefined') return;
  const manager = getPkgmanManagerStatus(appState.activePkgmanManager);
  const snapshot = getPkgmanSettingsCache(appState.activePkgmanManager) || appState.pkgmanSettings;
  const contentEl = document.getElementById('pkgman-settings-content');
  const guidanceEl = document.getElementById('pkgman-settings-guidance');
  const guidanceText = document.getElementById('pkgman-settings-guidance-text');
  const actionsEl = document.getElementById('pkgman-settings-actions');
  const saveBtn = document.getElementById('btn-pkgman-settings-save');
  const resetBtn = document.getElementById('btn-pkgman-settings-reset');
  if (!contentEl) return;

  let guidance = '';
  if (!snapshot) {
    guidance = hasPkgmanApi()
      ? 'Settings are loading or unavailable for this manager.'
      : 'Settings bridge is pending; values will appear after phase 6.';
  } else if (snapshot.dependencySatisfied === false) {
    guidance = snapshot.dependencyMessage || 'Activate and enable Node.js to edit manager settings.';
  }
  if (guidanceEl) guidanceEl.classList.toggle('hidden', !guidance);
  if (guidanceText) guidanceText.textContent = guidance;

  if (!snapshot) {
    contentEl.innerHTML = '';
    if (actionsEl) actionsEl.classList.add('hidden');
    return;
  }

  const editableMode = snapshot.settingsMode === 'editable' || snapshot.settingsMode === 'shared';
  if (actionsEl) actionsEl.classList.remove('hidden');
  if (saveBtn) {
    saveBtn.classList.toggle('hidden', !editableMode);
    saveBtn.disabled = !editableMode;
  }
  if (resetBtn) resetBtn.classList.toggle('hidden', !editableMode);

  const renderBadges = (entry) => {
    const badges = [];
    if (entry.scope) badges.push(`<span class="pkgman-scope-badge">${escapeHtml(entry.scope)}</span>`);
    if (entry.hasOverride || entry.overrideScope) {
      badges.push(`<span class="pkgman-override-badge">Override: ${escapeHtml(entry.overrideScope || 'yes')}</span>`);
    }
    if (entry.isSecret) badges.push('<span class="pkgman-secret-badge">Masked</span>');
    return badges.join('');
  };

  const renderEntry = (entry, forceReadOnly) => {
    const isReadOnly = forceReadOnly || entry.readOnly || !entry.isCurated || !editableMode;
    const key = escapeHtml(entry.key);
    if (isReadOnly) {
      const display = entry.isSecret ? (entry.maskedValue || '••••') : (entry.value || '');
      return `
        <div class="pkgman-setting-row is-readonly">
          <div class="pkgman-setting-main">
            <code class="pkgman-setting-key">${key}</code>
            <code class="pkgman-setting-value">${escapeHtml(display)}</code>
            ${entry.description ? `<span class="pkgman-setting-desc">${escapeHtml(entry.description)}</span>` : ''}
          </div>
          <div class="pkgman-setting-badges">${renderBadges(entry)}<span class="pkgman-scope-badge">Read-only</span></div>
        </div>
      `;
    }
    const value = entry.isSecret ? '' : escapeHtml(entry.value || '');
    const placeholder = entry.isSecret ? `placeholder="${escapeHtml(entry.maskedValue || '•••• (unchanged)')}"` : '';
    return `
      <div class="pkgman-setting-row">
        <div class="pkgman-setting-main">
          <label class="pkgman-setting-key" for="pkgman-setting-${key}">${key}</label>
          <input class="pkgman-setting-input" id="pkgman-setting-${key}" data-pkgman-setting-key="${key}"${entry.isSecret ? ' data-pkgman-setting-secret="true"' : ''} value="${value}" ${placeholder}>
          ${entry.description ? `<span class="pkgman-setting-desc">${escapeHtml(entry.description)}</span>` : ''}
        </div>
        <div class="pkgman-setting-badges">${renderBadges(entry)}</div>
      </div>
    `;
  };

  const curated = Array.isArray(snapshot.curated) ? snapshot.curated : [];
  const raw = Array.isArray(snapshot.entries) ? snapshot.entries : [];
  const configPaths = Array.isArray(snapshot.configPaths) ? snapshot.configPaths : [];
  contentEl.innerHTML = `
    <div class="info-card pkgman-settings-card">
      <h3>${escapeHtml(manager && manager.displayName ? manager.displayName : snapshot.managerId || 'Manager')} Settings</h3>
      <p class="pkgman-settings-meta">Mode: <strong>${escapeHtml(snapshot.settingsMode || 'readonly')}</strong>${configPaths.length > 0 ? ` • Config: ${configPaths.map((p) => `<code>${escapeHtml(p)}</code>`).join(', ')}` : ''}</p>
      ${snapshot.hasSecrets ? '<p class="pkgman-settings-note">Secrets are masked and are never prefilled into editable inputs.</p>' : ''}
      <div class="pkgman-settings-list">${curated.map((entry) => renderEntry(entry, false)).join('') || '<div class="pkgman-empty-inline">No curated settings.</div>'}</div>
      <h4 class="pkgman-settings-subtitle">Raw Entries (read-only)</h4>
      <div class="pkgman-settings-list">${raw.map((entry) => renderEntry(entry, true)).join('') || '<div class="pkgman-empty-inline">No raw entries reported.</div>'}</div>
    </div>
  `;
}

function renderPkgmanEnvironment() {
  if (typeof document === 'undefined') return;
  const status = appState.pkgmanStatus;
  const manager = getPkgmanManagerStatus(appState.activePkgmanManager);
  const caps = getPkgmanCapabilities(manager);
  const setText = (id, text) => {
    const el = document.getElementById(id);
    if (el) el.textContent = text;
  };

  setText('pkgman-env-prefix-label', `${pkgmanHomeLabel(manager)}:`);
  setText('pkgman-env-prefix', manager ? (pkgmanHomeValue(manager) || '—') : '—');
  setText('pkgman-env-bin-label', manager && getPkgmanVariant(manager) === 'pnpm' ? 'pnpm bin -g:' : 'Global Bin:');
  setText('pkgman-env-bin', manager ? (manager.globalBinDir || '—') : '—');
  setText('pkgman-env-path-state', manager
    ? (manager.isGlobalBinInPath ? 'In User PATH' : (manager.globalBinPathState || 'Not in PATH'))
    : '—');
  setText('pkgman-env-store-label', manager && getPkgmanVariant(manager) === 'pnpm' ? 'pnpm Store:' : 'Cache:');
  setText('pkgman-env-store', manager ? (manager.cacheDir || '—') : '—');
  const configPaths = manager && Array.isArray(manager.configPaths) ? manager.configPaths : [];
  setText('pkgman-env-config', configPaths.length > 0 ? configPaths.join(' • ') : '—');

  const binBtn = document.getElementById('btn-pkgman-toggle-bin');
  if (binBtn) {
    const canManage = Boolean(manager && manager.available && caps.globalPackages && !caps.projectLocalOnly && status && status.dependencySatisfied);
    binBtn.classList.toggle('hidden', !canManage);
    binBtn.disabled = !canManage;
    binBtn.textContent = manager && manager.isGlobalBinInPath ? 'Remove from PATH' : 'Add to PATH';
  }

  const cacheStates = [
    { id: 'btn-pkgman-cache-status', enabled: Boolean(caps.cacheStatus) },
    { id: 'btn-pkgman-cache-clean', enabled: Boolean(caps.cacheClean) },
    { id: 'btn-pkgman-cache-verify', enabled: Boolean(caps.cacheVerify) },
    { id: 'btn-pkgman-cache-prune', enabled: Boolean(caps.cachePrune) }
  ];
  cacheStates.forEach(({ id, enabled }) => {
    const btn = document.getElementById(id);
    if (!btn) return;
    btn.classList.toggle('hidden', !enabled);
    btn.disabled = !enabled || !manager || !manager.available;
  });

  const stale = (status && Array.isArray(status.stalePathEntries)) ? status.stalePathEntries : [];
  const staleWarning = document.getElementById('pkgman-stale-path-warning');
  if (staleWarning) staleWarning.classList.toggle('hidden', stale.length === 0);
  const staleText = document.getElementById('pkgman-stale-path-text');
  if (staleText) staleText.textContent = stale.join(' • ');

  const pnpmGuidance = document.getElementById('pkgman-pnpm-guidance');
  const pnpmText = document.getElementById('pkgman-pnpm-guidance-text');
  const isPnpm = getPkgmanVariant(manager) === 'pnpm';
  if (pnpmGuidance) pnpmGuidance.classList.toggle('hidden', !isPnpm);
  if (pnpmText && isPnpm) {
    const notes = manager && Array.isArray(manager.notes) ? manager.notes : [];
    pnpmText.textContent = 'pnpm build scripts are blocked until approved. Review build-approval guidance before installing packages with native build steps. The pnpm runtime command can manage Node outside YAWPS; YAWPS switch remains authoritative.' + (notes.length > 0 ? ` Notes: ${notes.join(' ')}` : '');
  }
}

function renderPkgmanCorepack() {
  if (typeof document === 'undefined') return;
  const status = appState.pkgmanStatus;
  const corepack = (status && status.corepack) || null;
  const setText = (id, text) => {
    const el = document.getElementById(id);
    if (el) el.textContent = text;
  };

  const badge = document.getElementById('pkgman-corepack-badge');
  if (badge) {
    if (!corepack) {
      badge.textContent = 'Unavailable';
      badge.className = 'badge-status not-installed';
    } else {
      badge.textContent = `${corepack.source || 'missing'}${corepack.version ? ` ${corepack.version}` : ''}`;
      badge.className = `badge-status ${corepack.available ? 'installed' : 'not-installed'}`;
    }
  }
  setText('pkgman-corepack-enabled', corepack ? (corepack.enabled ? 'Shims enabled' : 'Shims disabled') : 'Shims unavailable');
  setText('pkgman-corepack-home', (corepack && corepack.corepackHome) || '—');
  setText('pkgman-corepack-shims', (corepack && corepack.shimsDir) || '—');
  setText('pkgman-corepack-shims-path', corepack
    ? (corepack.isShimsInPath ? 'In User PATH' : 'Not in User PATH')
    : '—');

  const prompt = document.getElementById('pkgman-corepack-enable-prompt');
  if (prompt) {
    const managed = corepack && Array.isArray(corepack.managedManagers) ? corepack.managedManagers : [];
    const disabledManaged = managed.some((entry) => String((entry && entry.source) || '').toLowerCase() === 'corepack-disabled' || /disabled/i.test(String((entry && entry.reason) || '')));
    prompt.classList.toggle('hidden', !corepack || (corepack.enabled && !disabledManaged));
  }

  const managersEl = document.getElementById('pkgman-corepack-managers');
  if (managersEl) {
    const managed = corepack && Array.isArray(corepack.managedManagers) ? corepack.managedManagers : [];
    if (managed.length === 0) {
      managersEl.innerHTML = '<div class="pkgman-empty-inline">No Corepack-managed managers detected.</div>';
    } else {
      managersEl.innerHTML = managed.map((entry) => {
        let state = 'Unavailable';
        if (entry.available) state = entry.provisioned ? (entry.version || 'Provisioned') : 'Not provisioned';
        const reason = entry.reason ? ` — ${entry.reason}` : '';
        return `
          <div class="pkgman-corepack-manager-row">
            <strong>${escapeHtml(entry.id || '')}</strong>
            <span class="pkgman-corepack-state">${escapeHtml(state)}</span>
            <span class="pkgman-corepack-source">${escapeHtml(entry.source || '')}${escapeHtml(reason)}</span>
          </div>
        `;
      }).join('');
    }
  }

  const conflictEl = document.getElementById('pkgman-corepack-conflict');
  if (conflictEl) {
    const message = (corepack && corepack.conflictMessage) || '';
    conflictEl.textContent = message;
    conflictEl.classList.toggle('hidden', !message);
  }

  const installBtn = document.getElementById('btn-pkgman-corepack-install');
  const enableBtn = document.getElementById('btn-pkgman-corepack-enable');
  const disableBtn = document.getElementById('btn-pkgman-corepack-disable');
  const provisionBtn = document.getElementById('btn-pkgman-corepack-provision');
  const cacheBtn = document.getElementById('btn-pkgman-corepack-cache-clean');
  if (installBtn) installBtn.disabled = !corepack;
  if (enableBtn) enableBtn.disabled = !corepack || corepack.enabled;
  if (disableBtn) disableBtn.disabled = !corepack || !corepack.enabled;
  if (cacheBtn) cacheBtn.disabled = !corepack || !corepack.available;
  if (provisionBtn) {
    const versionInput = document.getElementById('pkgman-corepack-version-input');
    provisionBtn.disabled = !corepack || !corepack.available || !versionInput || !String(versionInput.value || '').trim();
  }
}

function renderPkgmanCleanupResult(result) {
  if (typeof document === 'undefined') return;
  if (!result) {
    const envEl = document.getElementById('pkgman-cleanup-result');
    if (envEl) {
      envEl.classList.add('hidden');
      envEl.innerHTML = '';
    }
    const modalEl = document.getElementById('pkgman-cleanup-modal-result');
    if (modalEl) {
      modalEl.classList.add('hidden');
      modalEl.innerHTML = '';
    }
    return;
  }

  const sections = [];
  if (result.message) sections.push(`<p>${escapeHtml(result.message)}</p>`);
  const warnings = Array.isArray(result.warnings) ? result.warnings.slice() : [];
  if (Array.isArray(result.preservedPathEntries)) {
    result.preservedPathEntries.forEach((entry) => warnings.push(`preserved pre-existing PATH entry: ${entry}`));
  }
  if (warnings.length > 0) {
    sections.push(`<div><strong>Warnings</strong><ul>${warnings.map((w) => `<li>${escapeHtml(w)}</li>`).join('')}</ul></div>`);
  }
  if (Array.isArray(result.deletedPaths) && result.deletedPaths.length > 0) {
    sections.push(`<div><strong>Removed paths</strong><ul>${result.deletedPaths.map((p) => `<li><code>${escapeHtml(p)}</code></li>`).join('')}</ul></div>`);
  }
  if (Array.isArray(result.skipped) && result.skipped.length > 0) {
    sections.push(`<div><strong>Skipped</strong><ul>${result.skipped.map((s) => `<li>${escapeHtml(s.name || '')} - ${escapeHtml(pkgmanSkipLabel(s.code))}</li>`).join('')}</ul></div>`);
  }
  const html = sections.join('') || '<p>Cleanup completed.</p>';
  const envEl = document.getElementById('pkgman-cleanup-result');
  if (envEl) {
    envEl.innerHTML = html;
    envEl.classList.remove('hidden');
  }
  const modalEl = document.getElementById('pkgman-cleanup-modal-result');
  if (modalEl) {
    modalEl.innerHTML = html;
    modalEl.classList.remove('hidden');
  }
}

function renderPkgmanOperationResult(result, actionLabel) {
  if (typeof document === 'undefined') return;
  const el = document.getElementById('pkgman-operation-result');
  if (!el) return;
  if (!result) {
    el.classList.add('hidden');
    el.innerHTML = '';
    return;
  }
  const failed = Array.isArray(result.failed) ? result.failed : [];
  const skipped = Array.isArray(result.skipped) ? result.skipped : [];
  const succeeded = Array.isArray(result.succeeded) ? result.succeeded : [];
  const parts = [`<div class="pkgman-result-title">${escapeHtml(actionLabel || result.action || 'Operation')}: ${result.success ? 'Succeeded' : 'Failed'}</div>`];
  if (succeeded.length > 0) {
    parts.push(`<div>Succeeded: ${succeeded.map((name) => `<code>${escapeHtml(name)}</code>`).join(', ')}</div>`);
  }
  if (failed.length > 0) {
    parts.push(`<div>Failed: ${failed.map((entry) => `<code>${escapeHtml(entry.name || '')}</code> (${escapeHtml(entry.error || 'error')})`).join(', ')}</div>`);
  }
  if (skipped.length > 0) {
    parts.push(`<div>Skipped: ${skipped.map((entry) => `<code>${escapeHtml(entry.name || '')}</code> - ${escapeHtml(pkgmanSkipLabel(entry.code))}`).join(', ')}</div>`);
  }
  if (result.error) parts.push(`<div class="pkgman-result-error">${escapeHtml(result.error)}</div>`);
  if (result.output) parts.push(`<pre class="pkgman-result-output">${escapeHtml(result.output)}</pre>`);
  el.innerHTML = parts.join('');
  el.classList.remove('hidden');
}

function renderPkgmanShell() {
  renderPkgmanStatusCard();
  renderPkgmanManagerSelector();
  syncPkgmanSubTabs();
  renderPkgmanDriftBanner();
  renderPkgmanConflictBanner();
  renderPkgmanYarnModernNotice();
  renderPkgmanPackages();
  renderPkgmanSettings();
  renderPkgmanEnvironment();
  renderPkgmanCorepack();
  renderPkgmanConsole();
}

function getPkgmanConsoleLines() {
  if (!appState.pkgmanConsoleLines) appState.pkgmanConsoleLines = {};
  return appState.pkgmanConsoleLines;
}

function renderPkgmanConsole() {
  const output = document.getElementById('pkgman-console-output');
  if (!output) return;
  const lines = getPkgmanConsoleLines();
  const active = normalizePkgmanManagerId(appState.activePkgmanManager);
  const combined = [].concat(lines[active] || [], lines.corepack || []);
  output.textContent = combined.join('\n') + (combined.length > 0 ? '\n' : '');
}

function openPkgmanConsoleDrawer(title = 'Node Package Manager Output') {
  const drawer = document.getElementById('pkgman-console-drawer');
  if (!drawer) return;
  const titleEl = document.getElementById('pkgman-console-title');
  if (titleEl) titleEl.textContent = title;
  const spinner = document.getElementById('pkgman-console-spinner');
  if (spinner) spinner.classList.remove('hidden');
  drawer.classList.remove('hidden');
}

function finishPkgmanConsoleDrawer() {
  const spinner = document.getElementById('pkgman-console-spinner');
  if (spinner) spinner.classList.add('hidden');
}

function closePkgmanConsoleDrawer() {
  const drawer = document.getElementById('pkgman-console-drawer');
  if (drawer) drawer.classList.add('hidden');
}

function appendPkgmanConsoleLog(toolId, line) {
  const id = String(toolId || '').toLowerCase();
  if (!['npm', 'pnpm', 'yarn', 'corepack'].includes(id)) return;
  const lines = getPkgmanConsoleLines();
  if (!Array.isArray(lines[id])) lines[id] = [];
  lines[id].push(String(line || ''));
  const active = normalizePkgmanManagerId(appState.activePkgmanManager);
  if (id === active || id === 'corepack') {
    openPkgmanConsoleDrawer(`${id === 'corepack' ? 'Corepack' : pkgmanManagerLabel(active)} Output Console`);
    renderPkgmanConsole();
  }
}

function clearPkgmanConsoleLog() {
  const active = normalizePkgmanManagerId(appState.activePkgmanManager);
  const lines = getPkgmanConsoleLines();
  lines[active] = [];
  lines.corepack = [];
  renderPkgmanConsole();
}

function showPkgmanReservedGuidance(name) {
  showToast(`${name} is provisioned through Node.js/Corepack and cannot be managed as a global package here.`, true);
}

async function refreshPkgmanStatus() {
  if (!canCallPkgman('pkgmanGetStatus')) return;
  const status = await callPkgman('pkgmanGetStatus');
  appState.pkgmanStatus = status || null;
  appState.pkgmanError = null;
}

function applyPkgmanSnapshot(snapshot) {
  if (!snapshot || !appState.pkgmanStatus) return;
  const managers = Array.isArray(appState.pkgmanStatus.managers) ? appState.pkgmanStatus.managers.slice() : [];
  const id = normalizePkgmanManagerId(snapshot.id);
  const idx = managers.findIndex((manager) => manager && normalizePkgmanManagerId(manager.id) === id);
  if (idx >= 0) managers[idx] = snapshot;
  else managers.push(snapshot);
  appState.pkgmanStatus.managers = managers;
}

async function loadPkgmanManagerData(managerId, force = false) {
  const id = normalizePkgmanManagerId(managerId);
  const manager = getPkgmanManagerStatus(id);
  if (!manager) {
    syncActivePkgmanCaches(appState.activePkgmanManager);
    return;
  }
  const caps = getPkgmanCapabilities(manager);
  if (!manager.available) {
    appState.pkgmanPackagesByManager[id] = [];
    syncActivePkgmanCaches(appState.activePkgmanManager);
    return;
  }

  const errors = [];
  const tasks = [];
  if (caps.globalPackages && canCallPkgman('pkgmanGetGlobalPackages') && (force || !Object.prototype.hasOwnProperty.call(appState.pkgmanPackagesByManager, id))) {
    tasks.push(callPkgman('pkgmanGetGlobalPackages', id).then((packages) => {
      appState.pkgmanPackagesByManager[id] = Array.isArray(packages) ? packages : [];
    }).catch((err) => {
      errors.push(err);
    }));
  }
  if (canCallPkgman('pkgmanGetSettings') && (force || !Object.prototype.hasOwnProperty.call(appState.pkgmanSettingsByManager, id))) {
    tasks.push(callPkgman('pkgmanGetSettings', id).then((snapshot) => {
      appState.pkgmanSettingsByManager[id] = snapshot || null;
    }).catch((err) => {
      errors.push(err);
    }));
  }
  if (tasks.length > 0) await Promise.all(tasks);
  syncActivePkgmanCaches(appState.activePkgmanManager);
  if (errors.length > 0) {
    appState.pkgmanError = errors[0].message || String(errors[0]);
    showToast(`Node Package Managers data error: ${appState.pkgmanError}`, true);
  }
}

async function setActivePkgmanManager(managerId) {
  appState.activePkgmanManager = normalizePkgmanManagerId(managerId);
  syncActivePkgmanCaches();
  renderPkgmanShell();
  if (hasPkgmanApi()) {
    await loadPkgmanManagerData(appState.activePkgmanManager, false);
    renderPkgmanShell();
  }
}

function switchPkgmanSubTab(subTabId) {
  appState.activePkgmanSubTab = normalizePkgmanSubTab(subTabId);
  syncPkgmanSubTabs();
  renderPkgmanShell();
}

async function loadPkgmanTab(force = false) {
  if (!hasPkgmanApi()) {
    appState.pkgmanStatus = null;
    appState.pkgmanError = null;
    syncActivePkgmanCaches();
    renderPkgmanShell();
    return;
  }

  try {
    const status = await callPkgman('pkgmanGetStatus');
    appState.pkgmanStatus = status || null;
    appState.pkgmanError = null;
  } catch (err) {
    appState.pkgmanError = err && err.message ? err.message : String(err);
    showToast(`Node Package Managers status failed: ${appState.pkgmanError}`, true);
  }

  syncActivePkgmanCaches();
  renderPkgmanShell();

  if (!appState.pkgmanError) {
    await loadPkgmanManagerData(appState.activePkgmanManager, force);
    renderPkgmanShell();
  }
}

async function reloadPkgmanManagerAndRender(managerId = appState.activePkgmanManager) {
  if (hasPkgmanApi()) {
    try {
      await refreshPkgmanStatus();
      await loadPkgmanManagerData(managerId, true);
    } catch (err) {
      appState.pkgmanError = err && err.message ? err.message : String(err);
      showToast(`Node Package Managers error: ${appState.pkgmanError}`, true);
    }
  }
  syncActivePkgmanCaches(appState.activePkgmanManager);
  renderPkgmanShell();
}

function pkgmanMutationBlocked(manager) {
  const status = appState.pkgmanStatus;
  if (!status || !status.dependencySatisfied) {
    showToast(status && status.dependencyMessage ? status.dependencyMessage : 'Activate and enable Node.js first.', true);
    return true;
  }
  if (!manager || !manager.available) {
    showToast(`${manager && manager.displayName ? manager.displayName : 'Manager'} is unavailable. Install it or enable Corepack shims.`, true);
    return true;
  }
  const caps = getPkgmanCapabilities(manager);
  if (caps.projectLocalOnly) {
    showToast('This manager is project-local only; use yarn dlx for one-off executables.', true);
    return true;
  }
  if (!caps.globalPackages) {
    showToast('Global package operations are not supported by this manager.', true);
    return true;
  }
  if (!hasPkgmanApi()) {
    showToast('Node Package Managers bridge is pending.', true);
    return true;
  }
  return false;
}

async function handlePkgmanInstall() {
  const managerId = normalizePkgmanManagerId(appState.activePkgmanManager);
  const manager = getPkgmanManagerStatus(managerId);
  const nameInput = document.getElementById('pkgman-package-input');
  const versionInput = document.getElementById('pkgman-package-version-input');
  const name = nameInput ? nameInput.value.trim() : '';
  const version = versionInput ? versionInput.value.trim() : '';
  if (!name) {
    showToast('Enter a package name.', true);
    return;
  }
  if (isReservedPkgmanPackage(name)) {
    showPkgmanReservedGuidance(name);
    return;
  }
  if (pkgmanMutationBlocked(manager)) return;

  openPkgmanConsoleDrawer(`${manager.displayName} install ${name}`);
  try {
    const result = await callPkgman('pkgmanInstallGlobalPackage', { managerId, packageName: name, version });
    renderPkgmanOperationResult(result, `Install ${name}`);
    showToast(result && result.success ? `Installed ${name}.` : `Install ${name} failed.`, !(result && result.success));
    if (nameInput) nameInput.value = '';
    if (versionInput) versionInput.value = '';
    await reloadPkgmanManagerAndRender(managerId);
  } catch (err) {
    showToast(`Install ${name} failed: ${err.message}`, true);
  } finally {
    finishPkgmanConsoleDrawer();
  }
}

async function handlePkgmanCheckUpdates() {
  const managerId = normalizePkgmanManagerId(appState.activePkgmanManager);
  const manager = getPkgmanManagerStatus(managerId);
  const caps = getPkgmanCapabilities(manager);
  if (!caps.outdatedCheck) {
    showToast(pkgmanOutdatedGuidance(manager) || 'Outdated checks are not supported for this manager.', true);
    return;
  }
  if (!hasPkgmanApi()) {
    showToast('Node Package Managers bridge is pending.', true);
    return;
  }
  try {
    const packages = await callPkgman('pkgmanCheckGlobalPackageUpdates', managerId);
    appState.pkgmanPackagesByManager[managerId] = Array.isArray(packages) ? packages : [];
    await reloadPkgmanManagerAndRender(managerId);
    showToast(`Checked ${pkgmanManagerLabel(managerId)} updates.`);
  } catch (err) {
    showToast(`Update check failed: ${err.message}`, true);
  }
}

async function handlePkgmanUpdateAll() {
  const managerId = normalizePkgmanManagerId(appState.activePkgmanManager);
  const manager = getPkgmanManagerStatus(managerId);
  if (pkgmanMutationBlocked(manager)) return;
  openPkgmanConsoleDrawer(`${manager.displayName} update all`);
  try {
    const result = await callPkgman('pkgmanUpdateGlobalPackages', { managerId, names: [], all: true });
    renderPkgmanOperationResult(result, 'Update All');
    showToast(result && result.success ? 'Updated global packages.' : 'Update All failed.', !(result && result.success));
    await reloadPkgmanManagerAndRender(managerId);
  } catch (err) {
    showToast(`Update All failed: ${err.message}`, true);
  } finally {
    finishPkgmanConsoleDrawer();
  }
}

async function handlePkgmanRepairAll() {
  const managerId = normalizePkgmanManagerId(appState.activePkgmanManager);
  const manager = getPkgmanManagerStatus(managerId);
  if (pkgmanMutationBlocked(manager)) return;
  const label = pkgmanRepairLabel(manager);
  if (!label) {
    showToast('Global repair is not supported for Yarn Modern; use yarn dlx.', true);
    return;
  }
  openPkgmanConsoleDrawer(`${manager.displayName} ${label.toLowerCase()}`);
  try {
    const result = await callPkgman('pkgmanRebuildGlobalPackages', { managerId, names: [] });
    renderPkgmanOperationResult(result, label);
    showToast(result && result.success ? `${label} completed.` : `${label} failed.`, !(result && result.success));
    await reloadPkgmanManagerAndRender(managerId);
  } catch (err) {
    showToast(`${label} failed: ${err.message}`, true);
  } finally {
    finishPkgmanConsoleDrawer();
  }
}

async function handlePkgmanUpdatePackage(name) {
  const managerId = normalizePkgmanManagerId(appState.activePkgmanManager);
  const manager = getPkgmanManagerStatus(managerId);
  if (isReservedPkgmanPackage(name)) {
    showPkgmanReservedGuidance(name);
    return;
  }
  if (pkgmanMutationBlocked(manager)) return;
  openPkgmanConsoleDrawer(`${manager.displayName} update ${name}`);
  try {
    const result = await callPkgman('pkgmanUpdateGlobalPackages', { managerId, names: [name], all: false });
    renderPkgmanOperationResult(result, `Update ${name}`);
    showToast(result && result.success ? `Updated ${name}.` : `Update ${name} failed.`, !(result && result.success));
    await reloadPkgmanManagerAndRender(managerId);
  } catch (err) {
    showToast(`Update ${name} failed: ${err.message}`, true);
  } finally {
    finishPkgmanConsoleDrawer();
  }
}

async function handlePkgmanRemovePackage(name) {
  return handlePkgmanRemovePackages([name]);
}

async function handlePkgmanRemovePackages(names) {
  const managerId = normalizePkgmanManagerId(appState.activePkgmanManager);
  const manager = getPkgmanManagerStatus(managerId);
  if (pkgmanMutationBlocked(manager)) return;
  const targets = [];
  const skippedReserved = [];
  (Array.isArray(names) ? names : []).forEach((name) => {
    if (isReservedPkgmanPackage(name)) skippedReserved.push(name);
    else targets.push(name);
  });
  if (targets.length === 0) {
    if (skippedReserved.length > 0) showPkgmanReservedGuidance(skippedReserved[0]);
    else showToast('Select at least one package to remove.', true);
    return;
  }
  const confirmed = await showConfirmModal({
    title: `Remove ${targets.length} Global Package${targets.length === 1 ? '' : 's'}?`,
    message: `Remove from ${manager.displayName}? Reserved manager packages are skipped.`,
    items: targets,
    confirmLabel: 'Remove Packages'
  });
  if (!confirmed) return;

  openPkgmanConsoleDrawer(`${manager.displayName} remove`);
  try {
    const result = await callPkgman('pkgmanRemoveGlobalPackages', { managerId, packageNames: targets });
    if (skippedReserved.length > 0 && result && Array.isArray(result.skipped)) {
      skippedReserved.forEach((name) => result.skipped.push({ name, code: 'reserved-package' }));
    }
    renderPkgmanOperationResult(result, 'Remove Packages');
    showToast(result && result.success ? 'Removed global packages.' : 'Remove failed.', !(result && result.success));
    const selection = getPkgmanSelection(managerId);
    targets.forEach((name) => selection.delete(name));
    await reloadPkgmanManagerAndRender(managerId);
  } catch (err) {
    showToast(`Remove failed: ${err.message}`, true);
  } finally {
    finishPkgmanConsoleDrawer();
  }
}

async function handlePkgmanRemoveSelected() {
  const managerId = normalizePkgmanManagerId(appState.activePkgmanManager);
  const selection = getPkgmanSelection(managerId);
  return handlePkgmanRemovePackages(Array.from(selection));
}

function applyPkgmanPreset(name) {
  const input = document.getElementById('pkgman-package-input');
  if (input) input.value = String(name || '');
}

function selectAllPkgmanPackages(checked) {
  const managerId = normalizePkgmanManagerId(appState.activePkgmanManager);
  const manager = getPkgmanManagerStatus(managerId);
  if (!pkgmanIsMutable(manager)) return;
  const selection = getPkgmanSelection(managerId);
  const packages = getPkgmanPackagesCache(managerId);
  packages.forEach((pkg) => {
    if (!pkg || pkg.reserved || isReservedPkgmanPackage(pkg.name) || pkg.removable === false) return;
    if (checked) selection.add(pkg.name);
    else selection.delete(pkg.name);
  });
  renderPkgmanPackages();
}

function togglePkgmanPackageSelection(name, selected) {
  if (isReservedPkgmanPackage(name)) return;
  const managerId = normalizePkgmanManagerId(appState.activePkgmanManager);
  const selection = getPkgmanSelection(managerId);
  if (selected) selection.add(name);
  else selection.delete(name);
  renderPkgmanPackages();
}

async function handlePkgmanSaveSettings(updatesOverride) {
  const managerId = normalizePkgmanManagerId(appState.activePkgmanManager);
  const manager = getPkgmanManagerStatus(managerId);
  if (!hasPkgmanApi() || !canCallPkgman('pkgmanSetSettings')) {
    showToast('Settings bridge is pending.', true);
    return;
  }
  let updates = updatesOverride;
  if (!updates || typeof updates !== 'object') {
    updates = {};
    if (typeof document !== 'undefined' && typeof document.querySelectorAll === 'function') {
      document.querySelectorAll('[data-pkgman-setting-key]').forEach((input) => {
        const key = input.getAttribute && input.getAttribute('data-pkgman-setting-key');
        const secret = input.getAttribute && input.getAttribute('data-pkgman-setting-secret') === 'true';
        const value = input.value == null ? '' : String(input.value);
        if (!key) return;
        if (secret && (value === '' || value.startsWith('••'))) return;
        updates[key] = value;
      });
    }
  }
  if (Object.keys(updates).length === 0) {
    showToast('No setting changes to save.', true);
    return;
  }
  const cleanedUpdates = {};
  Object.keys(updates).forEach((key) => {
    const value = String(updates[key] == null ? '' : updates[key]);
    if (value.startsWith('••')) return;
    cleanedUpdates[key] = value;
  });
  if (Object.keys(cleanedUpdates).length === 0) {
    showToast('Masked secret placeholders cannot be saved.', true);
    return;
  }
  try {
    const snapshot = await callPkgman('pkgmanSetSettings', { managerId, updates: cleanedUpdates });
    appState.pkgmanSettingsByManager[managerId] = snapshot || null;
    syncActivePkgmanCaches(managerId);
    renderPkgmanShell();
    showToast(`Saved ${pkgmanManagerLabel(managerId)} settings.`);
  } catch (err) {
    showToast(`Save settings failed: ${err.message}`, true);
  }
}

async function handlePkgmanResetSettings(keysOverride) {
  const managerId = normalizePkgmanManagerId(appState.activePkgmanManager);
  if (!hasPkgmanApi() || !canCallPkgman('pkgmanUnsetSettings')) {
    showToast('Settings bridge is pending.', true);
    return;
  }
  let keys = keysOverride;
  if (!Array.isArray(keys)) {
    const snapshot = appState.pkgmanSettings || getPkgmanSettingsCache(managerId);
    const curated = snapshot && Array.isArray(snapshot.curated) ? snapshot.curated : [];
    keys = curated.filter((entry) => entry && (entry.hasOverride || entry.overrideScope)).map((entry) => entry.key);
  }
  if (keys.length === 0) {
    showToast('No overrides to reset.', true);
    return;
  }
  try {
    const snapshot = await callPkgman('pkgmanUnsetSettings', { managerId, keys });
    appState.pkgmanSettingsByManager[managerId] = snapshot || null;
    syncActivePkgmanCaches(managerId);
    renderPkgmanShell();
    showToast(`Reset ${pkgmanManagerLabel(managerId)} overrides.`);
  } catch (err) {
    showToast(`Reset settings failed: ${err.message}`, true);
  }
}

async function handlePkgmanToggleGlobalBinPath() {
  const managerId = normalizePkgmanManagerId(appState.activePkgmanManager);
  const manager = getPkgmanManagerStatus(managerId);
  if (!manager || !manager.available || !hasPkgmanApi() || !canCallPkgman('pkgmanToggleGlobalBinPath')) {
    showToast('PATH toggling is unavailable for this manager.', true);
    return;
  }
  const currentlyInPath = Boolean(manager.isGlobalBinInPath);
  let force = false;
  if (currentlyInPath && manager.globalBinPathState === 'pre-existing') {
    const confirmed = await showConfirmModal({
      title: 'Remove Pre-existing PATH Entry?',
      message: 'This global bin entry was not added by YAWPS. Confirm removal only if you understand it may affect other tools.',
      items: [manager.globalBinDir],
      confirmLabel: 'Remove Entry'
    });
    if (!confirmed) return;
    force = true;
  }
  try {
    await callPkgman('pkgmanToggleGlobalBinPath', { managerId, enable: !currentlyInPath, force });
    await reloadPkgmanManagerAndRender(managerId);
    showToast(currentlyInPath ? 'Removed global bin from PATH.' : 'Added global bin to PATH.');
  } catch (err) {
    showToast(`PATH update failed: ${err.message}`, true);
  }
}

async function handlePkgmanCacheAction(action) {
  const managerId = normalizePkgmanManagerId(appState.activePkgmanManager);
  const manager = getPkgmanManagerStatus(managerId);
  if (!manager || !manager.available || !hasPkgmanApi() || !canCallPkgman('pkgmanCleanCache')) {
    showToast('Cache actions are unavailable for this manager.', true);
    return;
  }
  openPkgmanConsoleDrawer(`${manager.displayName} ${action}`);
  try {
    const result = await callPkgman('pkgmanCleanCache', { managerId, action });
    renderPkgmanOperationResult(result, action === 'status' ? 'Cache Info' : action);
    showToast(result && result.success ? 'Cache action completed.' : 'Cache action failed.', !(result && result.success));
    await reloadPkgmanManagerAndRender(managerId);
  } catch (err) {
    showToast(`Cache action failed: ${err.message}`, true);
  } finally {
    finishPkgmanConsoleDrawer();
  }
}

async function handlePkgmanDismissDrift() {
  const managerId = normalizePkgmanManagerId(appState.activePkgmanManager);
  if (!canCallPkgman('pkgmanDismissDrift')) {
    showToast('Drift bridge is pending.', true);
    return;
  }
  try {
    const snapshot = await callPkgman('pkgmanDismissDrift', managerId);
    applyPkgmanSnapshot(snapshot);
    renderPkgmanShell();
  } catch (err) {
    showToast(`Dismiss drift failed: ${err.message}`, true);
  }
}

async function handlePkgmanDriftRepair() {
  return handlePkgmanRepairAll();
}

async function handlePkgmanDriftUpdate() {
  return handlePkgmanUpdateAll();
}

function getPkgmanCorepackSelection() {
  const select = document.getElementById('pkgman-corepack-manager-select');
  const versionInput = document.getElementById('pkgman-corepack-version-input');
  return {
    manager: select ? normalizePkgmanManagerId(select.value || 'pnpm') === 'pnpm' ? 'pnpm' : 'yarn' : 'pnpm',
    version: versionInput ? String(versionInput.value || '').trim() : ''
  };
}

function renderPkgmanCorepackResult(action, result, errorMessage = '') {
  if (typeof document === 'undefined') return;
  const el = document.getElementById('pkgman-corepack-result');
  if (!el) return;
  const parts = [`Corepack ${action}`];
  if (errorMessage) {
    parts.push(`failed: ${errorMessage}`);
  } else {
    parts.push('completed');
    if (result && (result.source || result.version)) {
      parts.push(`${result.source || ''} ${result.version || ''}`.trim());
    }
    if (result && Array.isArray(result.managedManagers) && result.managedManagers.length > 0) {
      const available = result.managedManagers.filter((entry) => entry && entry.available).length;
      parts.push(`${available}/${result.managedManagers.length} managers available`);
    }
  }
  el.textContent = parts.filter(Boolean).join(' - ');
  el.classList.remove('hidden');
}

async function handlePkgmanCorepackAction(action) {
  if (!hasPkgmanApi() || !canCallPkgman('pkgmanCorepackAction')) {
    showToast('Corepack bridge is pending.', true);
    return null;
  }
  const payload = { action };
  if (action === 'set-version') {
    const sel = getPkgmanCorepackSelection();
    if (!sel.version) {
      showToast('Enter a Corepack manager version to provision.', true);
      return null;
    }
    payload.manager = sel.manager;
    payload.version = sel.version;
  }
  openPkgmanConsoleDrawer(`Corepack ${action}`);
  try {
    const result = await callPkgman('pkgmanCorepackAction', payload);
    renderPkgmanCorepackResult(action, result);
    if (appState.pkgmanStatus) appState.pkgmanStatus.corepack = result || appState.pkgmanStatus.corepack;
    if (['enable', 'disable', 'set-version'].includes(action) && canCallPkgman('pkgmanGetStatus')) {
      try {
        await refreshPkgmanStatus();
      } catch (err) {
        appState.pkgmanError = err && err.message ? err.message : String(err);
        showToast(`Corepack status refresh failed: ${appState.pkgmanError}`, true);
      }
    }
    renderPkgmanShell();
    showToast(`Corepack ${action} completed.`);
    return result;
  } catch (err) {
    renderPkgmanCorepackResult(action, null, err.message);
    showToast(`Corepack ${action} failed: ${err.message}`, true);
    return null;
  } finally {
    finishPkgmanConsoleDrawer();
  }
}

async function handlePkgmanCorepackProvision() {
  const corepack = appState.pkgmanStatus && appState.pkgmanStatus.corepack;
  const shouldEnable = Boolean(corepack && corepack.enabled);
  const result = await handlePkgmanCorepackAction('set-version');
  if (result && shouldEnable) {
    await handlePkgmanCorepackAction('enable');
  }
}

function openPkgmanCleanupModal() {
  const modal = document.getElementById('modal-pkgman-cleanup');
  if (!modal) return;
  const manager = getPkgmanManagerStatus(appState.activePkgmanManager);
  const modern = getPkgmanVariant(manager) === 'yarn-modern';
  const descEl = document.getElementById('pkgman-cleanup-desc');
  if (descEl) descEl.textContent = `Clean ${manager ? manager.displayName : 'this manager'} safely.`;
  const guidanceEl = document.getElementById('pkgman-cleanup-guidance');
  if (guidanceEl) {
    guidanceEl.textContent = 'Yarn Modern is project-local. Cleanup is guidance-only: use yarn dlx for one-off tools and disable Corepack shims if needed.';
    guidanceEl.classList.toggle('hidden', !modern);
  }
  const optionsEl = document.getElementById('pkgman-cleanup-options');
  if (optionsEl) optionsEl.classList.toggle('hidden', modern);
  const confirmBtn = document.getElementById('btn-pkgman-cleanup-confirm');
  if (confirmBtn) confirmBtn.classList.toggle('hidden', modern);
  const keepPath = document.getElementById('chk-pkgman-keep-path');
  const keepShims = document.getElementById('chk-pkgman-keep-shims');
  const cleanCache = document.getElementById('chk-pkgman-clean-cache');
  const purgePackages = document.getElementById('chk-pkgman-purge-packages');
  if (keepPath) keepPath.checked = false;
  if (keepShims) keepShims.checked = false;
  if (cleanCache) cleanCache.checked = false;
  if (purgePackages) purgePackages.checked = false;
  renderPkgmanCleanupResult(null);
  modal.classList.remove('hidden');
}

function closePkgmanCleanupModal() {
  const modal = document.getElementById('modal-pkgman-cleanup');
  if (modal) modal.classList.add('hidden');
}

async function confirmPkgmanCleanup() {
  const managerId = normalizePkgmanManagerId(appState.activePkgmanManager);
  const manager = getPkgmanManagerStatus(managerId);
  if (getPkgmanVariant(manager) === 'yarn-modern') {
    closePkgmanCleanupModal();
    return;
  }
  if (!hasPkgmanApi() || !canCallPkgman('pkgmanCleanup')) {
    showToast('Cleanup bridge is pending.', true);
    return;
  }
  const keepPath = Boolean(document.getElementById('chk-pkgman-keep-path') && document.getElementById('chk-pkgman-keep-path').checked);
  const keepCorepackShims = Boolean(document.getElementById('chk-pkgman-keep-shims') && document.getElementById('chk-pkgman-keep-shims').checked);
  const cleanCache = Boolean(document.getElementById('chk-pkgman-clean-cache') && document.getElementById('chk-pkgman-clean-cache').checked);
  const purgePackages = Boolean(document.getElementById('chk-pkgman-purge-packages') && document.getElementById('chk-pkgman-purge-packages').checked);
  openPkgmanConsoleDrawer(`${manager.displayName} cleanup`);
  try {
    const result = await callPkgman('pkgmanCleanup', {
      managerId,
      keepPath,
      cleanCache,
      purgePackages,
      keepCorepackShims
    });
    renderPkgmanCleanupResult(result);
    showToast(result && result.success ? 'Cleanup completed.' : 'Cleanup finished with warnings.', !(result && result.success));
    await reloadPkgmanManagerAndRender(managerId);
  } catch (err) {
    showToast(`Cleanup failed: ${err.message}`, true);
  } finally {
    finishPkgmanConsoleDrawer();
  }
}


// ==========================================
// COMPOSER TOOL IMPLEMENTATION
// ==========================================

function isComposerDependencyBlocked() {
  return Boolean(
    appState.composer &&
    appState.composer.status &&
    appState.composer.status.dependencySatisfied === false
  );
}

async function loadComposerTab(force = false) {
  const statusBadgeEl = document.getElementById('composer-status-badge');
  const statusSubEl = document.getElementById('composer-status-sub');
  const depAlertEl = document.getElementById('composer-php-dependency-alert');
  const depDescEl = document.getElementById('composer-php-dependency-desc');
  const btnInstall = document.getElementById('btn-composer-install');
  const btnUpdate = document.getElementById('btn-composer-update');
  const btnUninstallModal = document.getElementById('btn-composer-uninstall-modal');
  const btnPkgRequire = document.getElementById('btn-pkg-require');

  if (statusBadgeEl) {
    statusBadgeEl.className = 'badge-status checking';
    statusBadgeEl.textContent = 'Checking...';
  }

  try {
    const [status, packages] = await Promise.all([
      window.api.composerGetStatus(),
      window.api.composerGetGlobalPackages()
    ]);

    appState.composer = {
      status: status || {},
      packages: Array.isArray(packages) ? packages : []
    };

    const depSatisfied = status && status.dependencySatisfied !== undefined
      ? Boolean(status.dependencySatisfied)
      : Boolean(status && status.activePhp);

    if (depAlertEl) {
      depAlertEl.classList.toggle('hidden', depSatisfied);
    }
    if (!depSatisfied && depDescEl) {
      depDescEl.textContent = (status && status.dependencyMessage)
        || 'Composer requires an active enabled PHP engine. Enable PHP and select an installed version to run Composer actions.';
    }

    const notInstalledAlert = document.getElementById('composer-not-installed-alert');
    const pkgInstallCard = document.getElementById('package-install-card');
    const pkgToolbar = document.getElementById('packages-toolbar');
    const btnUpdateAll = document.getElementById('btn-composer-update-all');

    if (statusBadgeEl && statusSubEl) {
      if (status && status.installed) {
        if (status.isUpToDate) {
          statusBadgeEl.className = 'badge-status installed';
          statusBadgeEl.textContent = `Installed (v${status.version})`;
          statusSubEl.textContent = `Composer v${status.version} is installed and up to date with official stable release.`;
          if (btnUpdate) btnUpdate.classList.add('hidden');
        } else if (status.latestVersion) {
          statusBadgeEl.className = 'badge-status update-available';
          statusBadgeEl.textContent = `Update Available (v${status.latestVersion})`;
          statusSubEl.textContent = `Composer v${status.version} is installed. Newer release v${status.latestVersion} is available!`;
          if (btnUpdate) {
            btnUpdate.classList.remove('hidden');
            btnUpdate.textContent = `Update to v${status.latestVersion}`;
            btnUpdate.disabled = !depSatisfied;
          }
        } else {
          statusBadgeEl.className = 'badge-status installed';
          statusBadgeEl.textContent = `Installed (v${status.version})`;
          statusSubEl.textContent = `Composer v${status.version} is installed.`;
          if (btnUpdate) btnUpdate.classList.add('hidden');
        }

        if (btnInstall) btnInstall.classList.add('hidden');
        if (btnUninstallModal) {
          btnUninstallModal.classList.remove('hidden');
          btnUninstallModal.disabled = false;
        }
        if (notInstalledAlert) notInstalledAlert.classList.add('hidden');
        if (pkgInstallCard) pkgInstallCard.classList.remove('hidden');
        if (pkgToolbar) pkgToolbar.classList.remove('hidden');
        if (btnUpdateAll) {
          btnUpdateAll.classList.remove('hidden');
          btnUpdateAll.disabled = !depSatisfied;
        }
      } else {
        statusBadgeEl.className = 'badge-status not-installed';
        statusBadgeEl.textContent = 'Not Installed';
        statusSubEl.textContent = status && status.latestVersion
          ? `Composer is not installed on this system. Click the "Install Composer" button above to download and set up official Composer v${status.latestVersion}.`
          : 'Composer is not installed on this system.';
        if (btnInstall) {
          btnInstall.classList.remove('hidden');
          btnInstall.disabled = !depSatisfied;
        }
        if (btnUpdate) btnUpdate.classList.add('hidden');
        if (btnUninstallModal) btnUninstallModal.classList.add('hidden');
        if (notInstalledAlert) notInstalledAlert.classList.remove('hidden');
        if (pkgInstallCard) pkgInstallCard.classList.add('hidden');
        if (pkgToolbar) pkgToolbar.classList.add('hidden');
        if (btnUpdateAll) btnUpdateAll.classList.add('hidden');
      }
    }

    if (btnPkgRequire) {
      btnPkgRequire.disabled = !depSatisfied || !(status && status.installed);
    }

    const elVersion = document.getElementById('comp-val-version');
    if (elVersion) elVersion.textContent = (status && status.version) ? `v${status.version} (${status.releaseDate || 'official'})` : 'Not installed';

    const elLatest = document.getElementById('comp-val-latest');
    if (elLatest) {
      elLatest.textContent = (status && status.latestVersion)
        ? `v${status.latestVersion} (stable)`
        : (status && status.installed ? 'Unavailable (offline)' : '--');
    }

    const elPhp = document.getElementById('comp-val-php');
    if (elPhp) elPhp.textContent = (status && status.activePhp) || 'None (Select an active enabled PHP version)';

    const elType = document.getElementById('comp-val-type');
    if (elType) elType.textContent = (status && status.installed) ? (status.isYawpsManaged ? 'YAWPS Native Integration' : 'System / External Binary') : 'Not Installed';

    const elLoc = document.getElementById('comp-val-location');
    if (elLoc) elLoc.textContent = (status && status.installed) ? (status.location || status.pharPath || 'Detected on PATH') : 'None';

    const elHome = document.getElementById('comp-val-home');
    if (elHome) elHome.textContent = (status && status.composerHome) || 'None';

    const binBadge = document.getElementById('comp-val-bin-path-badge');
    const btnToggleBin = document.getElementById('btn-toggle-global-bin-path');
    if (binBadge && btnToggleBin) {
      if (!status || !status.installed) {
        binBadge.className = 'badge-pill';
        binBadge.textContent = 'Composer not installed';
        btnToggleBin.disabled = true;
        btnToggleBin.classList.add('hidden');
      } else if (status.isGlobalBinInPath) {
        binBadge.className = 'badge-pill success';
        binBadge.textContent = 'Added to User PATH';
        btnToggleBin.textContent = 'Remove from PATH';
        btnToggleBin.className = 'btn btn-xs btn-secondary';
        btnToggleBin.disabled = false;
        btnToggleBin.classList.remove('hidden');
      } else {
        binBadge.className = 'badge-pill warning';
        binBadge.textContent = 'Not in User PATH';
        btnToggleBin.textContent = 'Add to PATH';
        btnToggleBin.className = 'btn btn-xs btn-primary';
        btnToggleBin.disabled = false;
        btnToggleBin.classList.remove('hidden');
      }
    }

    const pkgCount = (status && status.installed) ? appState.composer.packages.length : 0;
    const pkgCountEl = document.getElementById('composer-packages-count');
    if (pkgCountEl) pkgCountEl.textContent = pkgCount;

    const existingNames = new Set(appState.composer.packages.map((p) => p.name));
    for (const name of selectedComposerPackages) {
      if (!existingNames.has(name)) {
        selectedComposerPackages.delete(name);
      }
    }

    renderComposerPackages();
    renderSidebar();
  } catch (err) {
    if (statusBadgeEl) {
      statusBadgeEl.className = 'badge-status not-installed';
      statusBadgeEl.textContent = 'Error';
    }
    if (statusSubEl) {
      statusSubEl.textContent = `Failed to query Composer status: ${err.message}`;
    }
    showToast(`Composer error: ${err.message}`, true);
  }
}

function renderComposerPackages(filter = '') {
  const listEl = document.getElementById('composer-packages-list') || document.getElementById('composer-packages-grid');
  const emptyEl = document.getElementById('composer-packages-empty');
  const headerEl = document.getElementById('packages-list-header');
  if (!listEl) return;

  listEl.innerHTML = '';

  if (appState.composer && appState.composer.status && !appState.composer.status.installed) {
    if (emptyEl) emptyEl.classList.add('hidden');
    if (headerEl) headerEl.classList.add('hidden');
    return;
  }

  const packages = (appState.composer && appState.composer.packages) ? appState.composer.packages : [];
  const normalizedFilter = filter.toLowerCase().trim();

  const filtered = packages.filter((p) => {
    if (!normalizedFilter) return true;
    return (p.name || '').toLowerCase().includes(normalizedFilter) ||
           (p.description || '').toLowerCase().includes(normalizedFilter);
  });

  if (filtered.length === 0) {
    if (headerEl) headerEl.classList.add('hidden');
    if (emptyEl) {
      emptyEl.classList.remove('hidden');
      if (normalizedFilter) {
        emptyEl.querySelector('h3').textContent = 'No Matching Packages';
        emptyEl.querySelector('p').textContent = `No global packages matched "${filter}".`;
      } else {
        emptyEl.querySelector('h3').textContent = 'No Global Packages Installed';
        emptyEl.querySelector('p').textContent = 'You haven\'t installed any global PHP packages yet. Use the form above to require one!';
      }
    }
    return;
  }

  if (emptyEl) emptyEl.classList.add('hidden');
  if (headerEl) headerEl.classList.remove('hidden');

  const visibleCount = filtered.length;
  const visibleSelectedCount = filtered.filter((p) => selectedComposerPackages.has(p.name)).length;
  const selectAllCb = document.getElementById('composer-select-all');
  const visibleCountEl = document.getElementById('composer-visible-count');
  if (visibleCountEl) visibleCountEl.textContent = visibleCount;

  if (selectAllCb) {
    if (visibleCount === 0) {
      selectAllCb.checked = false;
      selectAllCb.indeterminate = false;
    } else if (visibleSelectedCount === visibleCount) {
      selectAllCb.checked = true;
      selectAllCb.indeterminate = false;
    } else if (visibleSelectedCount > 0) {
      selectAllCb.checked = false;
      selectAllCb.indeterminate = true;
    } else {
      selectAllCb.checked = false;
      selectAllCb.indeterminate = false;
    }
  }

  const depBlocked = isComposerDependencyBlocked();
  const totalSelected = selectedComposerPackages.size;
  const badgeEl = document.getElementById('composer-selected-badge');
  const btnUpdateSelected = document.getElementById('btn-composer-update-selected');
  const btnRemoveSelected = document.getElementById('btn-composer-remove-selected');
  const btnClearSelection = document.getElementById('btn-composer-clear-selection');

  if (badgeEl) {
    if (totalSelected > 0) {
      badgeEl.textContent = `${totalSelected} selected`;
      badgeEl.classList.remove('hidden');
    } else {
      badgeEl.classList.add('hidden');
    }
  }

  if (typeof document !== 'undefined') {
    document.querySelectorAll('.selected-count-num').forEach((el) => {
      el.textContent = totalSelected;
    });
  }

  if (btnUpdateSelected) {
    btnUpdateSelected.classList.toggle('hidden', totalSelected === 0);
    btnUpdateSelected.disabled = depBlocked;
  }
  if (btnRemoveSelected) {
    btnRemoveSelected.classList.toggle('hidden', totalSelected === 0);
    btnRemoveSelected.disabled = depBlocked;
  }
  if (btnClearSelection) {
    btnClearSelection.classList.toggle('hidden', totalSelected === 0);
  }

  filtered.forEach((pkg) => {
    const row = document.createElement('div');
    const isSelected = selectedComposerPackages.has(pkg.name);
    row.className = `composer-pkg-row${isSelected ? ' selected' : ''}`;

    const binTagsHtml = (pkg.binaries && pkg.binaries.length > 0)
      ? `<span class="pkg-bin-tag" title="CLI command available in terminal">${svgIcon('terminal', 'svg-icon svg-icon-sm')} ${escapeHtml(pkg.binaries.join(', '))}</span>`
      : '';

    const licenseHtml = (pkg.license && pkg.license.length > 0)
      ? `<span class="pkg-license-tag" title="License">${escapeHtml(pkg.license.join(', '))}</span>`
      : '';

    const constraintHtml = pkg.constraint
      ? `<span class="pkg-constraint-badge" title="Required Constraint">${escapeHtml(pkg.constraint)}</span>`
      : '';

    row.innerHTML = `
      <div class="pkg-select-col">
        <input type="checkbox" class="pkg-checkbox" data-pkg="${escapeHtml(pkg.name)}"${isSelected ? ' checked' : ''} aria-label="Select ${escapeHtml(pkg.name)}">
      </div>
      <div class="pkg-row-main">
        <div class="pkg-row-top">
          <span class="pkg-row-title">${escapeHtml(pkg.name)}</span>
          <div class="pkg-row-badges">
            <span class="pkg-ver-badge">${escapeHtml(pkg.version)}</span>
            ${constraintHtml}
            ${binTagsHtml}
            ${licenseHtml}
          </div>
        </div>
        <div class="pkg-row-desc" title="${escapeHtml(pkg.description || '')}">${escapeHtml(pkg.description || 'No description provided.')}</div>
      </div>
      <div class="pkg-row-actions">
        <button class="btn btn-xs btn-secondary btn-pkg-packagist" title="View on Packagist.org" type="button">${svgIcon('globe', 'svg-icon svg-icon-sm')}<span>Packagist</span></button>
        <button class="btn btn-xs btn-secondary btn-pkg-update" title="Update ${escapeHtml(pkg.name)}" type="button"${depBlocked ? ' disabled' : ''}>${svgIcon('refresh', 'svg-icon svg-icon-sm')}<span>Update</span></button>
        <button class="btn btn-xs btn-danger btn-pkg-remove" title="Remove ${escapeHtml(pkg.name)}" type="button"${depBlocked ? ' disabled' : ''}>${svgIcon('trash', 'svg-icon svg-icon-sm')}<span>Remove</span></button>
      </div>
    `;

    const cb = row.querySelector('.pkg-checkbox');
    if (cb) {
      cb.addEventListener('change', (e) => {
        e.stopPropagation();
        if (cb.checked) {
          selectedComposerPackages.add(pkg.name);
        } else {
          selectedComposerPackages.delete(pkg.name);
        }
        renderComposerPackages(filter);
      });
    }

    row.addEventListener('click', (e) => {
      if (e.target.closest('.pkg-row-actions') || e.target.closest('.pkg-select-col')) return;
      if (selectedComposerPackages.has(pkg.name)) {
        selectedComposerPackages.delete(pkg.name);
      } else {
        selectedComposerPackages.add(pkg.name);
      }
      renderComposerPackages(filter);
    });

    const btnPackagist = row.querySelector('.btn-pkg-packagist');
    if (btnPackagist) {
      btnPackagist.addEventListener('click', async (e) => {
        e.stopPropagation();
        const url = buildPackagistUrl(pkg.name);
        if (url && window.api && typeof window.api.openExternalUrl === 'function') {
          try {
            await window.api.openExternalUrl(url);
          } catch (err) {
            showToast(`Failed to open browser: ${err.message}`, true);
          }
        }
      });
    }

    const btnPkgUpdate = row.querySelector('.btn-pkg-update');
    if (btnPkgUpdate) {
      btnPkgUpdate.addEventListener('click', async (e) => {
        e.stopPropagation();
        await handleUpdateComposerPackage(pkg.name);
      });
    }

    const btnPkgRemove = row.querySelector('.btn-pkg-remove');
    if (btnPkgRemove) {
      btnPkgRemove.addEventListener('click', async (e) => {
        e.stopPropagation();
        await handleRemoveComposerPackage(pkg.name);
      });
    }

    listEl.appendChild(row);
  });
}

function openConsoleDrawer(title = 'Composer Command') {
  const drawer = document.getElementById('composer-console-drawer');
  if (!drawer) return;
  const titleEl = document.getElementById('composer-console-title');
  if (titleEl) titleEl.textContent = title;
  const spinner = document.getElementById('composer-console-spinner');
  if (spinner) spinner.classList.remove('hidden');
  drawer.classList.remove('hidden');
}

function closeConsoleDrawer() {
  const drawer = document.getElementById('composer-console-drawer');
  if (drawer) drawer.classList.add('hidden');
}

function appendConsoleLog(line) {
  const output = document.getElementById('composer-console-output');
  if (output) {
    output.textContent += line + '\n';
    output.scrollTop = output.scrollHeight;
  }
}

function clearConsoleLog() {
  const output = document.getElementById('composer-console-output');
  if (output) output.textContent = '';
}

async function handleInstallComposerPackage(name, version = '') {
  if (isComposerDependencyBlocked()) {
    showToast('Composer requires an active enabled PHP engine.', true);
    return;
  }
  if (!name || !name.trim()) {
    showToast('Please enter a package name (e.g. laravel/installer)', true);
    return;
  }

  clearConsoleLog();
  openConsoleDrawer(`Installing global package: ${name}`);
  appendConsoleLog(`> composer global require ${name}${version ? ':' + version : ''} --no-interaction\n`);

  try {
    const res = await window.api.composerInstallGlobalPackage({
      packageName: name.trim(),
      version: version.trim()
    });

    const spinner = document.getElementById('composer-console-spinner');
    if (spinner) spinner.classList.add('hidden');

    if (res && res.success) {
      appendConsoleLog('\n[OK] Package installed successfully!');
      showToast(`Successfully installed ${name}!`);
      const inputName = document.getElementById('input-pkg-name');
      const inputVer = document.getElementById('input-pkg-version');
      if (inputName) inputName.value = '';
      if (inputVer) inputVer.value = '';
      await loadComposerTab(true);
    } else {
      appendConsoleLog(`\n[ERROR] Installation failed: ${res ? res.error : 'Unknown error'}`);
      showToast(`Failed to install ${name}`, true);
    }
  } catch (err) {
    const spinner = document.getElementById('composer-console-spinner');
    if (spinner) spinner.classList.add('hidden');
    appendConsoleLog(`\n[ERROR] ${err.message}`);
    showToast(`Error: ${err.message}`, true);
  }
}

async function handleRemoveComposerPackages(names) {
  if (!names || names.length === 0) return;
  if (isComposerDependencyBlocked()) {
    showToast('Composer requires an active enabled PHP engine.', true);
    return;
  }

  const count = names.length;
  const confirmed = await showConfirmModal({
    title: count === 1 ? 'Remove Global Package?' : `Remove ${count} Global Packages?`,
    message: count === 1
      ? `Are you sure you want to remove global package "${names[0]}"?`
      : `Are you sure you want to remove these ${count} global packages?`,
    items: count > 1 ? names : [],
    confirmLabel: count === 1 ? 'Confirm Removal' : `Remove (${count})`
  });

  if (!confirmed) {
    return;
  }

  clearConsoleLog();
  const label = count === 1 ? `Removing global package: ${names[0]}` : `Removing ${count} global packages`;
  openConsoleDrawer(label);
  appendConsoleLog(`> composer global remove ${names.join(' ')} --no-interaction\n`);

  try {
    const res = await window.api.composerRemoveGlobalPackage({
      packageName: names[0],
      packageNames: names
    });
    const spinner = document.getElementById('composer-console-spinner');
    if (spinner) spinner.classList.add('hidden');

    if (res && res.success) {
      appendConsoleLog('\n[OK] Package(s) removed successfully!');
      showToast(count === 1 ? `Successfully removed ${names[0]}!` : `Successfully removed ${count} packages!`);
      names.forEach((n) => selectedComposerPackages.delete(n));
      await loadComposerTab(true);
    } else {
      appendConsoleLog(`\n[ERROR] Removal failed: ${res ? res.error : 'Unknown error'}`);
      showToast(count === 1 ? `Failed to remove ${names[0]}` : 'Failed to remove selected packages', true);
    }
  } catch (err) {
    const spinner = document.getElementById('composer-console-spinner');
    if (spinner) spinner.classList.add('hidden');
    appendConsoleLog(`\n[ERROR] ${err.message}`);
    showToast(`Error: ${err.message}`, true);
  }
}

async function handleRemoveComposerPackage(name) {
  return handleRemoveComposerPackages([name]);
}

async function handleUpdateComposerPackages(names = []) {
  if (isComposerDependencyBlocked()) {
    showToast('Composer requires an active enabled PHP engine.', true);
    return;
  }

  clearConsoleLog();
  const count = names.length;
  let label = 'Updating all global packages';
  let cmdStr = 'composer global update --no-interaction';

  if (count === 1) {
    label = `Updating global package: ${names[0]}`;
    cmdStr = `composer global update ${names[0]} --no-interaction`;
  } else if (count > 1) {
    label = `Updating ${count} global packages`;
    cmdStr = `composer global update ${names.join(' ')} --no-interaction`;
  }

  openConsoleDrawer(label);
  appendConsoleLog(`> ${cmdStr}\n`);

  try {
    const res = await window.api.composerUpdateGlobalPackage({
      packageName: count === 1 ? names[0] : '',
      packageNames: count > 0 ? names : []
    });
    const spinner = document.getElementById('composer-console-spinner');
    if (spinner) spinner.classList.add('hidden');

    if (res && res.success) {
      appendConsoleLog('\n[OK] Update completed successfully!');
      if (count === 1) {
        showToast(`Successfully updated ${names[0]}!`);
      } else if (count > 1) {
        showToast(`Successfully updated ${count} packages!`);
      } else {
        showToast('All packages updated!');
      }
      await loadComposerTab(true);
    } else {
      appendConsoleLog(`\n[ERROR] Update failed: ${res ? res.error : 'Unknown error'}`);
      showToast('Update failed', true);
    }
  } catch (err) {
    const spinner = document.getElementById('composer-console-spinner');
    if (spinner) spinner.classList.add('hidden');
    appendConsoleLog(`\n[ERROR] ${err.message}`);
    showToast(`Error: ${err.message}`, true);
  }
}

async function handleUpdateComposerPackage(name = '') {
  return handleUpdateComposerPackages(name ? [name] : []);
}

if (typeof module !== 'undefined' && module.exports) {
  module.exports = {
    appState,
    initDomRefs,
    setupEventListeners,
    setupProgressListeners,
    svgIcon,
    escapeHtml,
    buildPackagistUrl,
    getSystemTheme,
    getSavedTheme,
    applyTheme,
    toggleTheme,
    initTheme,
    showToast,
    showConfirmModal,
    resolveConfirmModal,
    getActiveEngineId,
    getEngineMeta,
    getEngineCapabilities,
    switchWorkspaceView,
    switchEngineSubTab,
    switchPhpSubTab,
    refreshWorkspaceState,
    refreshEngineState,
    refreshAppState,
    syncEngineChrome,
    updateWorkspaceHealthUI,
    renderMigrationBanner,
    handleRetryMigration,
    renderSidebar,
    updateEngineHeaderUI,
    updatePhpEngineHeaderUI,
    updatePathStatusUI,
    handleToggleEngineEnabled,
    handleTogglePhpEnabled,
    renderInstalledList,
    handleSwitchVersion,
    handleUpdateVersion,
    syncGoBranchSelect,
    syncNodeFilterControls,
    loadRemoteReleases,
    renderRemoteList,
    typeBadgeClass,
    renderNodeMetaBadges,
    populateVersionDropdowns,
    loadExtensions,
    renderExtensionsList,
    loadDirectives,
    saveDirectives,
    loadGoSettings,
    renderGoSettings,
    renderGoAllEnvInspector,
    saveGoSettings,
    resetGoSetting,
    handleMigrateGoOverride,
    setGoCgoSelection,
    openGoEnvFolder,
    loadGoTools,
    renderGoTools,
    openGoToolsBinFolder,
    handleGoToggleBinPath,
    handleGoToolsCheckUpdates,
    handleGoInstallTool,
    handleGoUpdateTools,
    handleGoRebuildTools,
    handleGoRemoveTool,
    openGoToolsConsoleDrawer,
    finishGoToolsConsoleDrawer,
    closeGoToolsConsoleDrawer,
    appendGoToolsConsoleLog,
    clearGoToolsConsoleLog,
    renderCliCheatSheet,
    renderEnvironmentTab,
    loadPkgmanTab,
    renderPkgmanShell,
    renderPkgmanStatusCard,
    renderPkgmanManagerSelector,
    syncPkgmanSubTabs,
    setActivePkgmanManager,
    switchPkgmanSubTab,
    getPkgmanManagerStatus,
    hasPkgmanApi,
    isReservedPkgmanPackage,
    pkgmanSkipLabel,
    pkgmanIsMutable,
    pkgmanOutdatedGuidance,
    pkgmanRepairLabel,
    getPkgmanSelection,
    getPkgmanPackagesCache,
    renderPkgmanPackages,
    renderPkgmanSettings,
    renderPkgmanEnvironment,
    renderPkgmanCorepack,
    renderPkgmanCorepackResult,
    renderPkgmanDriftBanner,
    renderPkgmanConflictBanner,
    renderPkgmanYarnModernNotice,
    renderPkgmanOperationResult,
    renderPkgmanCleanupResult,
    applyPkgmanPreset,
    selectAllPkgmanPackages,
    togglePkgmanPackageSelection,
    handlePkgmanInstall,
    handlePkgmanCheckUpdates,
    handlePkgmanUpdateAll,
    handlePkgmanRepairAll,
    handlePkgmanUpdatePackage,
    handlePkgmanRemovePackage,
    handlePkgmanRemovePackages,
    handlePkgmanRemoveSelected,
    handlePkgmanSaveSettings,
    handlePkgmanResetSettings,
    handlePkgmanToggleGlobalBinPath,
    handlePkgmanCacheAction,
    handlePkgmanDismissDrift,
    handlePkgmanCorepackAction,
    handlePkgmanCorepackProvision,
    openPkgmanCleanupModal,
    closePkgmanCleanupModal,
    confirmPkgmanCleanup,
    appendPkgmanConsoleLog,
    clearPkgmanConsoleLog,
    renderPkgmanConsole,
    loadComposerTab,
    renderComposerPackages,
    handleRemoveComposerPackages
  };
}
