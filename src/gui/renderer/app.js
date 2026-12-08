// Frontend Application Logic for YAWPS (YAWPS Ain't a Windows PHP-only Switcher)

let appState = {
  workspace: null,
  phpEngineState: null,
  phpEnabled: true,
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
  updates: [],
  composer: null
};

let currentFlavor = 'nts';
let currentArch = 'x64';
let selectedBranch = 'all';
let selectedCategory = 'all';
let pendingUninstallItem = null;
let toastTimer = null;
let progressHideTimer = null;
let activeConfirmResolver = null;
const selectedComposerPackages = new Set();

// DOM Element references (resolved lazily on DOMContentLoaded / test init)
let workspaceHealthDotEl = null;
let workspaceHealthTextEl = null;
let migrationAlertBannerEl = null;
let migrationAlertMsgEl = null;
let migrationAlertPathEl = null;
let sidebarEnginesListEl = null;
let sidebarToolsListEl = null;

let phpActiveVersionNameEl = null;
let phpActiveStatusDotEl = null;
let phpPathStatusPillEl = null;
let phpPathStatusTextEl = null;
let phpQuickSwitchSelectEl = null;
let phpEnableToggleEl = null;
let phpEnableLabelEl = null;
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

  phpActiveVersionNameEl = document.getElementById('php-active-version-name');
  phpActiveStatusDotEl = document.getElementById('php-active-status-dot');
  phpPathStatusPillEl = document.getElementById('php-path-status-pill');
  phpPathStatusTextEl = document.getElementById('php-path-status-text');
  phpQuickSwitchSelectEl = document.getElementById('php-quick-switch-select');
  phpEnableToggleEl = document.getElementById('php-enable-toggle');
  phpEnableLabelEl = document.getElementById('php-enable-label');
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

// WORKSPACE VIEW & PHP SUB-TAB NAVIGATION
async function switchWorkspaceView(viewId) {
  if (!viewId) return;
  appState.activeView = viewId;

  if (typeof document === 'undefined') return;

  const navItems = document.querySelectorAll('.nav-item[data-view]');
  navItems.forEach((btn) => {
    const isMatch = btn.dataset && btn.dataset.view === viewId;
    btn.classList.toggle('active', Boolean(isMatch));
  });

  const viewMap = {
    'engine:php': 'view-engine-php',
    'tool:composer': 'view-tool-composer'
  };
  const targetDomId = viewMap[viewId] || 'view-engine-php';
  document.querySelectorAll('.workspace-view').forEach((pane) => {
    pane.classList.toggle('active', pane.id === targetDomId);
  });

  if (viewId === 'tool:composer') {
    await loadComposerTab();
  } else if (viewId === 'engine:php') {
    await switchPhpSubTab(appState.activePhpSubTab || 'tab-installed', false);
  }
}

async function switchPhpSubTab(subTabId, ensureView = true) {
  if (!subTabId) return;
  appState.activePhpSubTab = subTabId;

  if (typeof document === 'undefined') return;

  if (ensureView && appState.activeView !== 'engine:php') {
    appState.activeView = 'engine:php';
    document.querySelectorAll('.nav-item[data-view]').forEach((btn) => {
      btn.classList.toggle('active', Boolean(btn.dataset && btn.dataset.view === 'engine:php'));
    });
    document.querySelectorAll('.workspace-view').forEach((pane) => {
      pane.classList.toggle('active', pane.id === 'view-engine-php');
    });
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
    await refreshWorkspaceState();
  } else if (subTabId === 'tab-download') {
    renderRemoteList();
  } else if (subTabId === 'tab-extensions') {
    await loadExtensions();
  } else if (subTabId === 'tab-directives') {
    await loadDirectives();
  } else if (subTabId === 'tab-env') {
    renderEnvironmentTab();
  }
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
        await switchPhpSubTab(subTabId, false);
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

  if (phpQuickSwitchSelectEl) {
    phpQuickSwitchSelectEl.addEventListener('change', async (e) => {
      if (e.target.value) {
        await handleSwitchVersion(e.target.value);
      }
    });
  }

  if (phpEnableToggleEl) {
    phpEnableToggleEl.addEventListener('change', async (e) => {
      await handleTogglePhpEnabled(Boolean(e.target.checked));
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
      switchPhpSubTab('tab-download');
    });
  }

  const btnEmptyBrowse = document.getElementById('btn-empty-browse-releases');
  if (btnEmptyBrowse) {
    btnEmptyBrowse.addEventListener('click', () => {
      switchPhpSubTab('tab-download');
    });
  }

  // Flavor toggle
  const btnNts = document.getElementById('btn-flavor-nts');
  const btnTs = document.getElementById('btn-flavor-ts');
  if (btnNts && btnTs) {
    btnNts.addEventListener('click', () => {
      currentFlavor = 'nts';
      btnNts.classList.add('active');
      btnTs.classList.remove('active');
      renderRemoteList();
    });

    btnTs.addEventListener('click', () => {
      currentFlavor = 'ts';
      btnTs.classList.add('active');
      btnNts.classList.remove('active');
      renderRemoteList();
    });
  }

  // Architecture toggle (x64 / x86)
  const btnArchX64 = document.getElementById('btn-arch-x64');
  const btnArchX86 = document.getElementById('btn-arch-x86');
  if (btnArchX64 && btnArchX86) {
    btnArchX64.addEventListener('click', () => {
      currentArch = 'x64';
      btnArchX64.classList.add('active');
      btnArchX86.classList.remove('active');
      renderRemoteList();
    });

    btnArchX86.addEventListener('click', () => {
      currentArch = 'x86';
      btnArchX86.classList.add('active');
      btnArchX64.classList.remove('active');
      renderRemoteList();
    });
  }

  // Branch chips (delegated so dynamically generated chips stay active)
  const branchChipsEl = document.getElementById('branch-chips');
  if (branchChipsEl) {
    branchChipsEl.addEventListener('click', (e) => {
      const chip = e.target && typeof e.target.closest === 'function' ? e.target.closest('.chip') : null;
      if (!chip) return;
      branchChipsEl.querySelectorAll('.chip').forEach((c) => c.classList.remove('active'));
      chip.classList.add('active');
      selectedBranch = chip.dataset.branch || 'all';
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
      if (input) {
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

  // Fix path
  const btnFixPath = document.getElementById('btn-fix-path');
  if (btnFixPath) {
    btnFixPath.addEventListener('click', async () => {
      try {
        const newStatus = await window.api.engineFixPath('php');
        appState.pathStatus = normalizePathStatus(newStatus);
        updatePathStatusUI();
        renderEnvironmentTab();
        await refreshWorkspaceState();
        showToast('Added YAWPS PHP directory to User PATH!');
      } catch (err) {
        showToast(`Error: ${err.message}`, true);
      }
    });
  }

  // Remove path
  const btnRemovePath = document.getElementById('btn-remove-path');
  if (btnRemovePath) {
    btnRemovePath.addEventListener('click', async () => {
      try {
        const newStatus = await window.api.engineRemovePath('php');
        appState.pathStatus = normalizePathStatus(newStatus);
        updatePathStatusUI();
        renderEnvironmentTab();
        await refreshWorkspaceState();
        showToast('Removed PHP from User PATH and unlinked junction.');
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
      modalUninstall.classList.add('hidden');
      pendingUninstallItem = null;

      try {
        showToast(`Uninstalling PHP ${targetItem.version}...`);
        const res = await window.api.engineUninstall('php', {
          versionId: targetItem.id,
          cleanCache
        });

        await refreshWorkspaceState();
        renderRemoteList();

        const ver = (res && res.target && res.target.version) || targetItem.version || targetItem.id;
        let msg = `Uninstalled PHP ${ver}`;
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
      if (!data.toolId || data.toolId === 'composer') {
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
  try {
    const [ws, phpEng] = await Promise.all([
      window.api.getWorkspaceState(),
      window.api.engineGetState('php')
    ]);

    appState.workspace = ws || null;
    appState.osInfo = ws ? ws.osInfo : null;
    appState.phpEngineState = phpEng || null;

    const phpSummary = (phpEng && phpEng.summary)
      || (ws && Array.isArray(ws.engines) ? ws.engines.find((e) => e.id === 'php') : null);

    appState.phpEnabled = phpSummary ? Boolean(phpSummary.enabled) : true;
    appState.current = phpSummary ? (phpSummary.current || null) : null;
    appState.installed = (phpEng && Array.isArray(phpEng.installed)) ? phpEng.installed : [];
    appState.pathStatus = normalizePathStatus(phpSummary ? phpSummary.pathStatus : null);

    updateWorkspaceHealthUI();
    renderMigrationBanner();
    renderSidebar();
    updatePhpEngineHeaderUI();
    renderInstalledList();
    populateVersionDropdowns();

    if (appState.activePhpSubTab === 'tab-env') {
      renderEnvironmentTab();
    }
  } catch (err) {
    console.error('Failed to get workspace state:', err);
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

// UPDATE PHP ENGINE HEADER
function updatePhpEngineHeaderUI() {
  if (phpActiveVersionNameEl && phpActiveStatusDotEl) {
    if (!appState.phpEnabled) {
      phpActiveVersionNameEl.textContent = 'Disabled on Workstation';
      phpActiveStatusDotEl.className = 'status-indicator-dot warning';
    } else if (appState.current) {
      phpActiveVersionNameEl.textContent = `${appState.current.id}`;
      phpActiveStatusDotEl.className = 'status-indicator-dot active';
    } else {
      phpActiveVersionNameEl.textContent = 'None Active';
      phpActiveStatusDotEl.className = 'status-indicator-dot';
    }
  }

  if (phpEnableToggleEl) {
    phpEnableToggleEl.checked = Boolean(appState.phpEnabled);
  }
  if (phpEnableLabelEl) {
    phpEnableLabelEl.textContent = appState.phpEnabled ? 'Enabled' : 'Disabled';
  }

  const installed = Array.isArray(appState.installed) ? appState.installed : [];
  if (installedCountBadgeEl) {
    installedCountBadgeEl.textContent = installed.length;
  }

  updatePathStatusUI();

  if (phpQuickSwitchSelectEl) {
    phpQuickSwitchSelectEl.innerHTML = '<option value="">(Switch Version)</option>';
    installed.forEach((item) => {
      const opt = document.createElement('option');
      opt.value = item.id;
      opt.textContent = `${item.version} (${(item.type || '').toUpperCase()})${item.isActive && appState.phpEnabled ? ' [Active]' : ''}`;
      if (item.isActive && appState.phpEnabled) opt.selected = true;
      phpQuickSwitchSelectEl.appendChild(opt);
    });
  }
}

function updatePathStatusUI() {
  const pillEl = phpPathStatusPillEl || (typeof document !== 'undefined' && document.getElementById('php-path-status-pill'));
  const textEl = phpPathStatusTextEl || (typeof document !== 'undefined' && document.getElementById('php-path-status-text'));
  if (!pillEl || !textEl) return;

  if (!appState.phpEnabled) {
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
        await window.api.engineFixPath('php');
        await refreshWorkspaceState();
        showToast('Added PHP current directory to User PATH!');
      } catch (err) {
        showToast(`Failed to update PATH: ${err.message}`, true);
      }
    };
  }
}

async function handleTogglePhpEnabled(enabled) {
  try {
    await window.api.engineSetEnabled('php', Boolean(enabled));
    await refreshWorkspaceState();
    if (appState.activeView === 'tool:composer' || appState.composer) {
      await loadComposerTab();
    }
    showToast(enabled
      ? 'PHP enabled on workstation!'
      : 'PHP disabled on workstation (installed versions kept).');
  } catch (err) {
    if (phpEnableToggleEl) phpEnableToggleEl.checked = !enabled;
    if (phpEnableLabelEl) phpEnableLabelEl.textContent = !enabled ? 'Enabled' : 'Disabled';
    showToast(`Failed to toggle PHP state: ${err.message}`, true);
  }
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

  const updatesList = Array.isArray(appState.updates) ? appState.updates : [];

  installed.forEach((item) => {
    const card = document.createElement('div');
    card.className = `php-card ${item.isActive && appState.phpEnabled ? 'active-version-card' : ''}`;

    const updateInfo = updatesList.find((u) => u && (u.installedId === item.id || u.currentVersion === item.id));
    const safeId = escapeHtml(item.id);
    const safeVer = escapeHtml(item.version);
    const safeType = escapeHtml(item.type);
    const safeArch = escapeHtml(item.arch);
    const safeIni = escapeHtml(item.configPath || item.phpIni || '');
    const safePath = escapeHtml(item.path);

    card.innerHTML = `
      <div class="card-top">
        <div class="card-title-group">
          <h3>PHP ${safeVer}</h3>
          <span class="badge-tag ${item.type === 'nts' ? 'badge-nts' : 'badge-ts'}">${safeType}</span>
          <span class="badge-tag badge-nts">${safeArch}</span>
          ${item.isActive && appState.phpEnabled ? '<span class="badge-tag badge-active">Active</span>' : ''}
        </div>
      </div>

      <div class="card-meta">
        <div>Folder: <code>${safeId}</code></div>
        <div>Config: <code>${safeIni}</code></div>
      </div>

      ${updateInfo ? `
        <div class="card-update-strip">
          ${svgIcon('bolt', 'svg-icon svg-icon-sm')}
          <div style="flex: 1;">
            Update available: <strong>PHP ${escapeHtml(updateInfo.latestVersion)}</strong>
          </div>
          <button class="btn btn-xs btn-outline-green btn-update" data-id="${safeId}" type="button">Update</button>
        </div>
      ` : ''}

      <div class="card-actions">
        ${!(item.isActive && appState.phpEnabled) ? `
          <button class="btn btn-sm btn-outline-green btn-switch" data-id="${safeId}" type="button">${svgIcon('star', 'svg-icon svg-icon-sm')}<span>Set as Active</span></button>
        ` : `
          <span class="active-inline-label">${svgIcon('check', 'svg-icon svg-icon-sm')}<span>Active</span></span>
        `}
        <button class="btn btn-sm btn-secondary btn-exts" data-id="${safeId}" type="button">${svgIcon('puzzle', 'svg-icon svg-icon-sm')}<span>Extensions</span></button>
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
        switchPhpSubTab('tab-extensions');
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
        document.getElementById('modal-uninstall-title').textContent = `Uninstall PHP ${item.version}?`;
        document.getElementById('modal-uninstall-desc').textContent = `Are you sure you want to uninstall ${item.id}? This will permanently remove its directory and any custom php.ini configurations.`;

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
  try {
    await window.api.engineSwitch('php', versionId);
    await refreshWorkspaceState();
    showToast(`Switched active PHP to ${versionId}!`);
  } catch (err) {
    showToast(`Failed to switch: ${err.message}`, true);
  }
}

// CHECK UPDATES
async function checkForUpdates(notifyIfClean = false) {
  const alertBox = typeof document !== 'undefined' ? document.getElementById('updates-alert-box') : null;
  const alertDesc = typeof document !== 'undefined' ? document.getElementById('updates-alert-desc') : null;

  try {
    const updates = await window.api.engineCheckUpdates('php');
    appState.updates = Array.isArray(updates) ? updates : [];

    if (appState.updates.length > 0) {
      if (alertBox) alertBox.classList.remove('hidden');
      if (alertDesc) {
        alertDesc.textContent = `${appState.updates.length} update(s) available: ${appState.updates.map((u) => `${u.currentVersion} -> ${u.latestVersion}`).join(', ')}`;
      }
      renderInstalledList();
      showToast(`${appState.updates.length} PHP update(s) available!`);
    } else {
      if (alertBox) alertBox.classList.add('hidden');
      renderInstalledList();
      if (notifyIfClean) {
        showToast('All installed PHP versions are up to date!');
      }
    }
  } catch (err) {
    console.error('Check updates error:', err);
    appState.updates = [];
    if (alertBox) alertBox.classList.add('hidden');
    if (notifyIfClean) {
      showToast(`Failed to check updates: ${err.message}`, true);
    }
  }
}

// UPDATE VERSION
async function handleUpdateVersion(versionId) {
  try {
    showToast(`Updating PHP ${versionId}...`);
    const res = await window.api.engineUpdate('php', versionId);
    if (res && res.updated) {
      showToast(`Updated to PHP ${res.newVersion}!`);
      await refreshWorkspaceState();
      await checkForUpdates(false);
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
  }

  branchChipsEl.innerHTML = [
    `<button class="chip${selectedBranch === 'all' ? ' active' : ''}" data-branch="all" type="button">All</button>`,
    ...branches.map((branch) => `<button class="chip${selectedBranch === branch ? ' active' : ''}" data-branch="${escapeHtml(branch)}" type="button">${escapeHtml(branch)}</button>`)
  ].join('');
}

// LOAD REMOTE RELEASES
async function loadRemoteReleases() {
  try {
    const releases = await window.api.engineFetchReleases('php');
    appState.remoteReleases = Array.isArray(releases) ? releases : [];
    syncBranchChips(appState.remoteReleases);
    renderRemoteList();
    await checkForUpdates(false);
  } catch (err) {
    if (remoteListEl) {
      remoteListEl.innerHTML = `<div class="loading-state is-error">Failed to load releases: ${escapeHtml(err.message)}</div>`;
    }
  }
}

// RENDER REMOTE RELEASES
function renderRemoteList() {
  if (!remoteListEl) return;
  remoteListEl.innerHTML = '';

  const remoteReleases = Array.isArray(appState.remoteReleases) ? appState.remoteReleases : [];
  const filtered = remoteReleases.filter((r) => {
    const matchFlavor = r.type === currentFlavor;
    const matchArch = (r.arch || 'x64') === currentArch;
    const matchBranch = selectedBranch === 'all' || r.branch === selectedBranch;
    return matchFlavor && matchArch && matchBranch;
  });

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

    card.innerHTML = `
      <div class="card-top">
        <div class="card-title-group">
          <h3>PHP ${safeVer}</h3>
          <span class="badge-tag ${rel.type === 'nts' ? 'badge-nts' : 'badge-ts'}">${safeType}</span>
          <span class="badge-tag badge-nts">${safeArch}</span>
          <span class="badge-tag badge-compiler">${safeCompiler}</span>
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
          await window.api.engineInstall('php', { release: rel });
          showToast(`PHP ${rel.version} installed!`);
          await refreshWorkspaceState();
          renderRemoteList();
          await switchPhpSubTab('tab-installed');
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

// ENVIRONMENT TAB
function renderEnvironmentTab() {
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

  if (!appState.pathStatus) return;

  const junctionEl = document.getElementById('env-junction-path');
  const targetEl = document.getElementById('env-target-path');
  if (junctionEl) junctionEl.textContent = appState.pathStatus.currentLink || '';
  if (targetEl) {
    targetEl.textContent = (appState.current && appState.phpEnabled)
      ? appState.current.path
      : (!appState.phpEnabled ? 'Disabled on Workstation' : 'None (No active version)');
  }

  const detectedListEl = document.getElementById('detected-paths-list');
  if (!detectedListEl) return;
  detectedListEl.innerHTML = '';

  const locations = Array.isArray(appState.pathStatus.activeLocations)
    ? appState.pathStatus.activeLocations
    : (Array.isArray(appState.pathStatus.activePhpLocations) ? appState.pathStatus.activePhpLocations : []);

  if (locations.length === 0) {
    detectedListEl.innerHTML = '<div style="color: var(--text-muted); font-size: 13px;">No php.exe detected in system PATH yet.</div>';
    return;
  }

  const currentLinkLower = (appState.pathStatus.currentLink || '').toLowerCase();
  locations.forEach((loc, idx) => {
    const isOurs = currentLinkLower && loc.toLowerCase().startsWith(currentLinkLower);
    const row = document.createElement('div');
    row.className = `path-item-row ${isOurs ? 'is-ours' : ''}`;
    row.innerHTML = `
      <div>
        <strong class="path-rank">#${idx + 1}</strong>
        <code>${escapeHtml(loc)}</code>
      </div>
      <div>
        ${isOurs ? '<span class="path-origin-tag ours">Managed by YAWPS</span>' : '<span class="path-origin-tag external">External PHP</span>'}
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
    switchWorkspaceView,
    switchPhpSubTab,
    refreshWorkspaceState,
    refreshAppState,
    updateWorkspaceHealthUI,
    renderMigrationBanner,
    handleRetryMigration,
    renderSidebar,
    updatePhpEngineHeaderUI,
    updatePathStatusUI,
    handleTogglePhpEnabled,
    renderInstalledList,
    handleUpdateVersion,
    renderRemoteList,
    populateVersionDropdowns,
    loadExtensions,
    renderExtensionsList,
    loadDirectives,
    saveDirectives,
    renderEnvironmentTab,
    loadComposerTab,
    renderComposerPackages,
    handleRemoveComposerPackages
  };
}
