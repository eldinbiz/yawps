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
  activeSubTabByEngine: { php: 'tab-installed', go: 'tab-installed' },
  engineFilters: {
    php: { type: 'nts', arch: 'x64', branch: 'all' },
    go: { channel: 'stable', arch: 'amd64', branch: 'all', search: '' }
  },
  phpEngineState: null,
  phpEnabled: true,
  engineEnabled: true,
  activeView: 'engine:php',
  activePhpSubTab: 'tab-installed',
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

    const targetDomId = viewId === 'tool:composer' ? 'view-tool-composer' : 'view-engine';
    document.querySelectorAll('.workspace-view').forEach((pane) => {
      pane.classList.toggle('active', pane.id === targetDomId);
    });
  }

  if (viewId === 'tool:composer') {
    await loadComposerTab();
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
      if (data.toolId === 'go-tools') {
        appendGoToolsConsoleLog(data.text);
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

  if (dlTitle) dlTitle.textContent = `Download Official ${meta.displayName} Releases`;
  if (dlSub) {
    dlSub.textContent = id === 'go'
      ? 'Official Windows toolchain archives directly from go.dev/dl/.'
      : 'Official Windows precompiled builds directly from windows.php.net.';
  }

  const isGo = id === 'go';
  if (phpFilters) phpFilters.classList.toggle('hidden', isGo);
  if (phpBranchChips) phpBranchChips.classList.toggle('hidden', isGo);
  if (goFilters) goFilters.classList.toggle('hidden', !isGo);
  if (goCompactBar) goCompactBar.classList.toggle('hidden', !isGo);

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
    envHowDesc.innerHTML = isGo
      ? `YAWPS uses an NTFS Directory Junction at <code>%USERPROFILE%\\.yawps\\engines\\go\\current</code>, configures User <code>GOROOT</code>, and adds <code>current\\bin</code> to your User PATH so switching Go versions works instantaneously across terminals.`
      : `YAWPS uses an NTFS Directory Junction at <code>%USERPROFILE%\\.yawps\\engines\\php\\current</code>. When this directory is added to your User PATH, you can switch PHP versions instantaneously without restarting your IDEs or terminals!`;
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
        : `${(item.type || '').toUpperCase()}`;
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

    const typeBadgeClass = (item.type === 'nts' || item.type === 'stable') ? 'badge-nts' : 'badge-ts';

    card.innerHTML = `
      <div class="card-top">
        <div class="card-title-group">
          <h3>${escapeHtml(meta.displayName)} ${safeVer}</h3>
          <span class="badge-tag ${typeBadgeClass}">${safeType}</span>
          <span class="badge-tag badge-nts">${safeArch}</span>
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
    const safeSize = escapeHtml(rel.size);
    const safeZip = escapeHtml(rel.zipName);
    const typeBadgeClass = (rel.type === 'nts' || rel.type === 'stable') ? 'badge-nts' : 'badge-ts';

    card.innerHTML = `
      <div class="card-top">
        <div class="card-title-group">
          <h3>${escapeHtml(meta.displayName)} ${safeVer}</h3>
          <span class="badge-tag ${typeBadgeClass}">${safeType}</span>
          <span class="badge-tag badge-nts">${safeArch}</span>
          ${safeCompiler ? `<span class="badge-tag badge-compiler">${safeCompiler}</span>` : ''}
        </div>
      </div>

      <div class="card-meta">
        <div>Release Size: <strong>${safeSize}</strong></div>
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
  const rows = id === 'go'
    ? [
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
      ]
    : [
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
    pathEntryItemEl.classList.toggle('hidden', !normEntry || normEntry === normCurrent);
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
    const parentDirLower = String(loc || '')
      .trim()
      .replace(/[\\/]+[^\\/]+$/, '')
      .replace(/[\\/]+$/, '')
      .toLowerCase();
    const isOurs = Boolean(managedDirLower && parentDirLower === managedDirLower);
    const row = document.createElement('div');
    row.className = `path-item-row ${isOurs ? 'is-ours' : ''}`;
    row.innerHTML = `
      <div>
        <strong class="path-rank">#${idx + 1}</strong>
        <code>${escapeHtml(loc)}</code>
      </div>
      <div>
        ${isOurs ? '<span class="path-origin-tag ours">Managed by YAWPS</span>' : `<span class="path-origin-tag external">External ${escapeHtml(meta.displayName)}</span>`}
      </div>
    `;
    detectedListEl.appendChild(row);
  });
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
    loadRemoteReleases,
    renderRemoteList,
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
    loadComposerTab,
    renderComposerPackages,
    handleRemoveComposerPackages
  };
}
