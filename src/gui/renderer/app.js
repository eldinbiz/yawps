// Frontend Application Logic for YAWPS (Yet Another Windows PHP Switcher)

let appState = {
  current: null,
  installed: [],
  pathStatus: null,
  osInfo: null,
  remoteReleases: [],
  selectedExtVersion: null,
  selectedDirectivesVersion: null,
  extensions: [],
  directives: {},
  updates: []
};

let currentFlavor = 'nts'; // default NTS
let selectedBranch = 'all';
let selectedCategory = 'all';
let pendingUninstallItem = null;
let toastTimer = null;
let activeConfirmResolver = null;
const selectedComposerPackages = new Set();

// DOM Element references (resolved lazily on DOMContentLoaded / test init)
let activeVersionNameEl = null;
let activeStatusDotEl = null;
let pathStatusPillEl = null;
let pathStatusTextEl = null;
let quickSwitchSelectEl = null;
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
  activeVersionNameEl = document.getElementById('active-version-name');
  activeStatusDotEl = document.getElementById('active-status-dot');
  pathStatusPillEl = document.getElementById('path-status-pill');
  pathStatusTextEl = document.getElementById('path-status-text');
  quickSwitchSelectEl = document.getElementById('quick-switch-select');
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

    await refreshAppState();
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
      listEl.innerHTML = items.map(item => `<li>${escapeHtml(item)}</li>`).join('');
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

// NAVIGATION
function setupNavigation() {
  const navItems = document.querySelectorAll('.nav-item');
  const panes = document.querySelectorAll('.tab-pane');

  navItems.forEach(item => {
    item.addEventListener('click', async () => {
      const targetTabId = item.dataset.tab;

      navItems.forEach(n => n.classList.remove('active'));
      panes.forEach(p => p.classList.remove('active'));

      item.classList.add('active');
      const targetPane = document.getElementById(targetTabId);
      if (targetPane) targetPane.classList.add('active');

      if (targetTabId === 'tab-installed') {
        await refreshAppState();
      } else if (targetTabId === 'tab-download') {
        renderRemoteList();
      } else if (targetTabId === 'tab-extensions') {
        loadExtensions();
      } else if (targetTabId === 'tab-directives') {
        loadDirectives();
      } else if (targetTabId === 'tab-composer') {
        loadComposerTab();
      } else if (targetTabId === 'tab-env') {
        renderEnvironmentTab();
      }
    });
  });
}

// SETUP EVENT LISTENERS
function setupEventListeners() {
  document.getElementById('btn-refresh').addEventListener('click', async () => {
    await refreshAppState();
    showToast('Refreshed status');
  });

  document.getElementById('btn-open-root-folder').addEventListener('click', () => {
    window.api.openFolder();
  });

  quickSwitchSelectEl.addEventListener('change', async (e) => {
    if (e.target.value) {
      await handleSwitchVersion(e.target.value);
    }
  });

  document.getElementById('btn-check-updates-main').addEventListener('click', async () => {
    await checkForUpdates(true);
  });

  document.getElementById('btn-go-download').addEventListener('click', () => {
    document.querySelector('[data-tab="tab-download"]').click();
  });

  const btnEmptyBrowse = document.getElementById('btn-empty-browse-releases');
  if (btnEmptyBrowse) {
    btnEmptyBrowse.addEventListener('click', () => {
      document.querySelector('[data-tab="tab-download"]').click();
    });
  }

  // Flavor toggle
  const btnNts = document.getElementById('btn-flavor-nts');
  const btnTs = document.getElementById('btn-flavor-ts');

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

  // Branch chips
  document.querySelectorAll('#branch-chips .chip').forEach(chip => {
    chip.addEventListener('click', () => {
      document.querySelectorAll('#branch-chips .chip').forEach(c => c.classList.remove('active'));
      chip.classList.add('active');
      selectedBranch = chip.dataset.branch;
      renderRemoteList();
    });
  });

  // Extensions filter & search
  document.getElementById('ext-search-input').addEventListener('input', () => {
    renderExtensionsList();
  });

  document.querySelectorAll('#ext-category-chips .chip').forEach(chip => {
    chip.addEventListener('click', () => {
      document.querySelectorAll('#ext-category-chips .chip').forEach(c => c.classList.remove('active'));
      chip.classList.add('active');
      selectedCategory = chip.dataset.cat;
      renderExtensionsList();
    });
  });

  document.getElementById('ext-version-select').addEventListener('change', (e) => {
    appState.selectedExtVersion = e.target.value;
    loadExtensions();
  });

  document.getElementById('btn-enable-common-exts').addEventListener('click', async () => {
    await enableCommonWebExtensions();
  });

  // Directives version select & presets
  document.getElementById('directives-version-select').addEventListener('change', (e) => {
    appState.selectedDirectivesVersion = e.target.value;
    loadDirectives();
  });

  document.querySelectorAll('.preset-buttons button').forEach(btn => {
    btn.addEventListener('click', () => {
      const targetId = btn.parentElement.dataset.target;
      const input = document.getElementById(targetId);
      if (input) {
        input.value = btn.dataset.val;
      }
    });
  });

  document.getElementById('switch-display-errors').addEventListener('change', (e) => {
    document.getElementById('display-errors-label').textContent = e.target.checked ? 'On' : 'Off';
  });

  document.getElementById('switch-opcache-enable').addEventListener('change', (e) => {
    document.getElementById('opcache-enable-label').textContent = e.target.checked ? 'On' : 'Off';
  });

  document.getElementById('btn-save-directives').addEventListener('click', async () => {
    await saveDirectives();
  });

  // Fix path
  document.getElementById('btn-fix-path').addEventListener('click', async () => {
    try {
      const newStatus = await window.api.fixPath();
      appState.pathStatus = newStatus;
      updatePathStatusUI();
      renderEnvironmentTab();
      showToast('Added YAWPS current directory to User PATH!');
    } catch (err) {
      showToast(`Error: ${err.message}`, true);
    }
  });

  // Remove path
  const btnRemovePath = document.getElementById('btn-remove-path');
  if (btnRemovePath) {
    btnRemovePath.addEventListener('click', async () => {
      try {
        const newStatus = await window.api.removePath();
        appState.pathStatus = newStatus;
        updatePathStatusUI();
        renderEnvironmentTab();
        showToast('Removed YAWPS from User PATH and unlinked junction.');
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
        const res = await window.api.uninstallVersion({
          versionId: targetItem.id,
          cleanCache
        });

        await refreshAppState();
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
  // COMPOSER MODULE EVENT LISTENERS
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
      try {
        showToast('Downloading and installing official Composer...');
        const res = await window.api.installComposer();
        if (res && res.success) {
          showToast('Composer installed successfully!');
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
      try {
        showToast('Updating Composer...');
        const res = await window.api.updateComposer();
        if (res && res.success) {
          showToast('Composer updated successfully!');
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
        const res = await window.api.uninstallComposer({
          removeBin,
          removeFromPath,
          cleanCache,
          purgePackages,
          removeGlobalBinFromPath
        });
        showToast(res && res.message ? res.message : 'Composer removed cleanly!');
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
        window.api.openFolder();
      }
    });
  }

  const btnToggleGlobalBin = document.getElementById('btn-toggle-global-bin-path');
  if (btnToggleGlobalBin) {
    btnToggleGlobalBin.addEventListener('click', async () => {
      try {
        const isCurrentlyIn = appState.composer && appState.composer.status && appState.composer.status.isGlobalBinInPath;
        await window.api.toggleComposerGlobalBinPath({ enable: !isCurrentlyIn });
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

  document.querySelectorAll('.tool-chip').forEach(chip => {
    chip.addEventListener('click', () => {
      const pkg = chip.dataset.pkg;
      const input = document.getElementById('input-pkg-name');
      if (input) {
        input.value = pkg;
        document.getElementById('input-pkg-version').value = '';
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
      const visiblePackages = packages.filter(p => {
        if (!normalizedFilter) return true;
        return (p.name || '').toLowerCase().includes(normalizedFilter) ||
               (p.description || '').toLowerCase().includes(normalizedFilter);
      });

      if (isChecked) {
        visiblePackages.forEach(p => selectedComposerPackages.add(p.name));
      } else {
        visiblePackages.forEach(p => selectedComposerPackages.delete(p.name));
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
  window.api.onInstallProgress((p) => {
    showProgress(p);
  });

  window.api.onUpdateProgress((p) => {
    showProgress(p);
  });

  if (window.api.onComposerProgress) {
    window.api.onComposerProgress((p) => {
      showProgress(p);
    });
  }

  if (window.api.onComposerLog) {
    window.api.onComposerLog((data) => {
      if (data && data.text) {
        appendConsoleLog(data.text);
      }
    });
  }
}

function showProgress(p) {
  progressBannerEl.classList.remove('hidden');
  progressPercentTextEl.textContent = `${p.percent || 0}%`;
  progressFillEl.style.width = `${p.percent || 0}%`;

  if (p.stage === 'downloading') {
    if (typeof p.receivedBytes === 'number' && typeof p.totalBytes === 'number' && p.totalBytes > 0) {
      const mbDownloaded = (p.receivedBytes / 1024 / 1024).toFixed(1);
      const mbTotal = (p.totalBytes / 1024 / 1024).toFixed(1);
      progressStageTextEl.textContent = 'Downloading PHP release...';
      progressSubTextEl.textContent = `${mbDownloaded} MB / ${mbTotal} MB (${p.percent}%)`;
    } else {
      progressStageTextEl.textContent = 'Downloading PHP release...';
      progressSubTextEl.textContent = p.message || `Downloading... (${p.percent || 0}%)`;
    }
  } else {
    progressStageTextEl.textContent = (p.stage || 'PROGRESS').toUpperCase();
    progressSubTextEl.textContent = p.message || '';
  }

  if (p.stage === 'completed' || p.percent >= 100) {
    refreshAppState();
    renderRemoteList();
    setTimeout(() => {
      progressBannerEl.classList.add('hidden');
    }, 2500);
  }
}

// REFRESH APP STATE
async function refreshAppState() {
  try {
    const state = await window.api.getState();
    appState.current = state ? state.current : null;
    appState.installed = (state && Array.isArray(state.installed)) ? state.installed : [];
    appState.pathStatus = state ? state.pathStatus : null;
    if (appState.pathStatus && !Array.isArray(appState.pathStatus.activePhpLocations)) {
      appState.pathStatus.activePhpLocations = [];
    }
    appState.osInfo = state ? state.osInfo : null;

    updateTopBarUI();
    renderInstalledList();
    populateVersionDropdowns();
  } catch (err) {
    console.error('Failed to get app state:', err);
  }
}

// UPDATE TOP BAR
function updateTopBarUI() {
  if (appState.current) {
    activeVersionNameEl.textContent = `${appState.current.id}`;
    activeStatusDotEl.classList.add('active');
  } else {
    activeVersionNameEl.textContent = 'None Active';
    activeStatusDotEl.classList.remove('active');
  }

  const installed = Array.isArray(appState.installed) ? appState.installed : [];
  installedCountBadgeEl.textContent = installed.length;

  updatePathStatusUI();

  // Populate quick switcher
  quickSwitchSelectEl.innerHTML = '<option value="">(Switch Version)</option>';
  installed.forEach(item => {
    const opt = document.createElement('option');
    opt.value = item.id;
    opt.textContent = `${item.version} (${(item.type || '').toUpperCase()})${item.isActive ? ' [Active]' : ''}`;
    if (item.isActive) opt.selected = true;
    quickSwitchSelectEl.appendChild(opt);
  });
}

function updatePathStatusUI() {
  if (!appState.pathStatus || !pathStatusPillEl || !pathStatusTextEl) return;

  if (appState.pathStatus.isInUserPath) {
    pathStatusPillEl.className = 'path-status-pill success';
    pathStatusTextEl.textContent = 'In User PATH';
    pathStatusPillEl.style.cursor = 'default';
    pathStatusPillEl.onclick = null;
  } else {
    pathStatusPillEl.className = 'path-status-pill warning';
    pathStatusTextEl.textContent = 'Not in PATH (Click to Fix)';
    pathStatusPillEl.style.cursor = 'pointer';
    pathStatusPillEl.onclick = async () => {
      try {
        await window.api.fixPath();
        await refreshAppState();
        showToast('Added to User PATH!');
      } catch (err) {
        showToast(`Failed to update PATH: ${err.message}`, true);
      }
    };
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

  installed.forEach(item => {
    const card = document.createElement('div');
    card.className = `php-card ${item.isActive ? 'active-version-card' : ''}`;

    const updateInfo = updatesList.find(u => u && (u.installedId === item.id || u.currentVersion === item.id));
    const safeId = escapeHtml(item.id);
    const safeVer = escapeHtml(item.version);
    const safeType = escapeHtml(item.type);
    const safeArch = escapeHtml(item.arch);
    const safeIni = escapeHtml(item.phpIni);
    const safePath = escapeHtml(item.path);

    card.innerHTML = `
      <div class="card-top">
        <div class="card-title-group">
          <h3>PHP ${safeVer}</h3>
          <span class="badge-tag ${item.type === 'nts' ? 'badge-nts' : 'badge-ts'}">${safeType}</span>
          <span class="badge-tag badge-nts">${safeArch}</span>
          ${item.isActive ? '<span class="badge-tag badge-active">Active</span>' : ''}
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
        ${!item.isActive ? `
          <button class="btn btn-sm btn-outline-green btn-switch" data-id="${safeId}" type="button">${svgIcon('star', 'svg-icon svg-icon-sm')}<span>Set as Active</span></button>
        ` : `
          <span class="active-inline-label">${svgIcon('check', 'svg-icon svg-icon-sm')}<span>Active</span></span>
        `}
        <button class="btn btn-sm btn-secondary btn-exts" data-id="${safeId}" type="button">${svgIcon('puzzle', 'svg-icon svg-icon-sm')}<span>Extensions</span></button>
        <button class="btn btn-sm btn-secondary btn-folder" data-path="${safePath}" type="button">${svgIcon('folder', 'svg-icon svg-icon-sm')}<span>Folder</span></button>
        <button class="btn btn-sm btn-danger btn-uninstall" data-id="${safeId}" title="Uninstall this version" type="button">${svgIcon('trash', 'svg-icon svg-icon-sm')}<span>Uninstall</span></button>
      </div>
    `;

    // Bind card buttons
    const btnSwitch = card.querySelector('.btn-switch');
    if (btnSwitch) {
      btnSwitch.addEventListener('click', () => handleSwitchVersion(item.id));
    }

    const btnExts = card.querySelector('.btn-exts');
    if (btnExts) {
      btnExts.addEventListener('click', () => {
        appState.selectedExtVersion = item.id;
        document.querySelector('[data-tab="tab-extensions"]').click();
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
        if (item.isActive) {
          activeWarning.classList.remove('hidden');
        } else {
          activeWarning.classList.add('hidden');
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
    await window.api.switchVersion(versionId);
    await refreshAppState();
    showToast(`Switched active PHP to ${versionId}!`);
  } catch (err) {
    showToast(`Failed to switch: ${err.message}`, true);
  }
}

// CHECK UPDATES
async function checkForUpdates(notifyIfClean = false) {
  try {
    const updates = await window.api.checkUpdates();
    appState.updates = Array.isArray(updates) ? updates : [];

    const alertBox = document.getElementById('updates-alert-box');
    const alertDesc = document.getElementById('updates-alert-desc');

    if (appState.updates.length > 0) {
      alertBox.classList.remove('hidden');
      alertDesc.textContent = `${appState.updates.length} update(s) available: ${appState.updates.map(u => `${u.currentVersion} -> ${u.latestVersion}`).join(', ')}`;
      renderInstalledList();
      showToast(`${appState.updates.length} PHP update(s) available!`);
    } else {
      alertBox.classList.add('hidden');
      if (notifyIfClean) {
        showToast('All installed PHP versions are up to date!');
      }
    }
  } catch (err) {
    console.error('Check updates error:', err);
    appState.updates = [];
  }
}

// UPDATE VERSION
async function handleUpdateVersion(versionId) {
  try {
    showToast(`Updating PHP ${versionId}...`);
    const res = await window.api.updateVersion(versionId);
    if (res.updated) {
      showToast(`Updated to PHP ${res.newVersion}!`);
      await refreshAppState();
      await checkForUpdates();
    }
  } catch (err) {
    showToast(`Update failed: ${err.message}`, true);
  }
}

// LOAD REMOTE RELEASES
async function loadRemoteReleases() {
  try {
    const releases = await window.api.fetchRemoteReleases();
    appState.remoteReleases = releases;
    renderRemoteList();
    await checkForUpdates();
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

  const filtered = appState.remoteReleases.filter(r => {
    const matchFlavor = r.type === currentFlavor;
    const matchArch = r.arch === 'x64';
    const matchBranch = selectedBranch === 'all' || r.branch === selectedBranch;
    return matchFlavor && matchArch && matchBranch;
  });

  if (filtered.length === 0) {
    remoteListEl.innerHTML = '<div class="loading-state">No releases found matching current filters.</div>';
    return;
  }

  const installedMap = new Set(appState.installed.map(v => v.id.toLowerCase()));

  filtered.forEach(rel => {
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
          await window.api.installVersion({ release: rel });
          showToast(`PHP ${rel.version} installed!`);
          await refreshAppState();
          renderRemoteList();

          // Auto-switch to installed versions tab so user immediately sees it
          const tabInstalledBtn = document.querySelector('[data-tab="tab-installed"]');
          if (tabInstalledBtn) {
            tabInstalledBtn.click();
          }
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
  const extSelect = document.getElementById('ext-version-select');
  const dirSelect = document.getElementById('directives-version-select');
  if (!extSelect || !dirSelect) return;

  extSelect.innerHTML = '';
  dirSelect.innerHTML = '';

  if (appState.installed.length === 0) {
    const emptyOpt = document.createElement('option');
    emptyOpt.value = '';
    emptyOpt.textContent = 'No installed versions';
    extSelect.appendChild(emptyOpt);
    dirSelect.appendChild(emptyOpt.cloneNode(true));
    return;
  }

  appState.installed.forEach(item => {
    const opt = document.createElement('option');
    opt.value = item.id;
    opt.textContent = `${item.version} (${(item.type || '').toUpperCase()})${item.isActive ? ' [Active]' : ''}`;
    if (item.isActive && !appState.selectedExtVersion) {
      opt.selected = true;
      appState.selectedExtVersion = item.id;
    }
    extSelect.appendChild(opt);

    const optDir = opt.cloneNode(true);
    if (item.isActive && !appState.selectedDirectivesVersion) {
      optDir.selected = true;
      appState.selectedDirectivesVersion = item.id;
    }
    dirSelect.appendChild(optDir);
  });
}

// EXTENSIONS
async function loadExtensions() {
  const versionId = appState.selectedExtVersion || (appState.current ? appState.current.id : null);
  if (!versionId) {
    if (extensionsListEl) extensionsListEl.innerHTML = '<div class="loading-state">No PHP version available.</div>';
    return;
  }

  try {
    const exts = await window.api.getExtensions(versionId);
    appState.extensions = exts;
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

  const searchInput = document.getElementById('ext-search-input');
  const searchQuery = searchInput ? searchInput.value.toLowerCase().trim() : '';

  const filtered = appState.extensions.filter(ext => {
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

  filtered.forEach(ext => {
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
    checkbox.addEventListener('change', async (e) => {
      const enabled = e.target.checked;
      try {
        const versionId = appState.selectedExtVersion || appState.current.id;
        await window.api.setExtensionStatus({
          versionId,
          extensionId: ext.id,
          enabled
        });
        ext.enabled = enabled;
        showToast(`${ext.name} ${enabled ? 'enabled' : 'disabled'} in php.ini!`);
      } catch (err) {
        e.target.checked = !enabled; // Revert switch
        showToast(`Failed to update extension: ${err.message}`, true);
      }
    });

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
      await window.api.setExtensionStatus({ versionId, extensionId: extId, enabled: true });
    }
    showToast('Standard Web Stack extensions enabled!');
    await loadExtensions();
  } catch (err) {
    showToast(`Error: ${err.message}`, true);
  }
}

// DIRECTIVES / SETTINGS
async function loadDirectives() {
  const versionId = appState.selectedDirectivesVersion || (appState.current ? appState.current.id : null);
  if (!versionId) return;

  try {
    const directives = await window.api.getDirectives(versionId);
    appState.directives = directives;

    document.getElementById('input-memory-limit').value = directives.memory_limit || '';
    document.getElementById('input-upload-max-filesize').value = directives.upload_max_filesize || '';
    document.getElementById('input-post-max-size').value = directives.post_max_size || '';
    document.getElementById('input-max-execution-time').value = directives.max_execution_time || '';

    const isDisplayErrorsOn = (directives.display_errors || '').toLowerCase() === 'on';
    document.getElementById('switch-display-errors').checked = isDisplayErrorsOn;
    document.getElementById('display-errors-label').textContent = isDisplayErrorsOn ? 'On' : 'Off';

    const isOpcacheOn = directives.opcache_enable === '1' || (directives.opcache_enable || '').toLowerCase() === 'on';
    document.getElementById('switch-opcache-enable').checked = isOpcacheOn;
    document.getElementById('opcache-enable-label').textContent = isOpcacheOn ? 'On' : 'Off';

    document.getElementById('select-timezone').value = directives.date_timezone || 'UTC';
  } catch (err) {
    showToast(`Failed to load settings: ${err.message}`, true);
  }
}

async function saveDirectives() {
  const versionId = appState.selectedDirectivesVersion || (appState.current ? appState.current.id : null);
  if (!versionId) return;

  const updates = {
    memory_limit: document.getElementById('input-memory-limit').value.trim(),
    upload_max_filesize: document.getElementById('input-upload-max-filesize').value.trim(),
    post_max_size: document.getElementById('input-post-max-size').value.trim(),
    max_execution_time: document.getElementById('input-max-execution-time').value.trim(),
    display_errors: document.getElementById('switch-display-errors').checked ? 'On' : 'Off',
    opcache_enable: document.getElementById('switch-opcache-enable').checked ? '1' : '0',
    date_timezone: document.getElementById('select-timezone').value
  };

  try {
    await window.api.updateDirectives({ versionId, updates });
    showToast('PHP settings saved to php.ini!');
  } catch (err) {
    showToast(`Failed to save settings: ${err.message}`, true);
  }
}

// ENVIRONMENT TAB
function renderEnvironmentTab() {
  if (!appState.pathStatus) return;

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

  const junctionEl = document.getElementById('env-junction-path');
  const targetEl = document.getElementById('env-target-path');
  if (junctionEl) junctionEl.textContent = appState.pathStatus.currentLink;
  if (targetEl) targetEl.textContent = appState.current ? appState.current.path : 'None (No active version)';

  const detectedListEl = document.getElementById('detected-paths-list');
  if (!detectedListEl) return;
  detectedListEl.innerHTML = '';

  const locations = Array.isArray(appState.pathStatus.activePhpLocations) ? appState.pathStatus.activePhpLocations : [];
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
// COMPOSER MODULE IMPLEMENTATION
// ==========================================

async function loadComposerTab(force = false) {
  const statusBadgeEl = document.getElementById('composer-status-badge');
  const statusSubEl = document.getElementById('composer-status-sub');
  const btnInstall = document.getElementById('btn-composer-install');
  const btnUpdate = document.getElementById('btn-composer-update');
  const btnUninstallModal = document.getElementById('btn-composer-uninstall-modal');

  if (statusBadgeEl) {
    statusBadgeEl.className = 'badge-status checking';
    statusBadgeEl.textContent = 'Checking...';
  }

  try {
    const [status, packages] = await Promise.all([
      window.api.getComposerStatus(),
      window.api.getComposerGlobalPackages()
    ]);

    appState.composer = {
      status,
      packages: packages || []
    };

    const notInstalledAlert = document.getElementById('composer-not-installed-alert');
    const pkgInstallCard = document.getElementById('package-install-card');
    const pkgToolbar = document.getElementById('packages-toolbar');
    const btnUpdateAll = document.getElementById('btn-composer-update-all');

    if (statusBadgeEl && statusSubEl) {
      if (status.installed) {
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
          }
        } else {
          statusBadgeEl.className = 'badge-status installed';
          statusBadgeEl.textContent = `Installed (v${status.version})`;
          statusSubEl.textContent = `Composer v${status.version} is installed.`;
          if (btnUpdate) btnUpdate.classList.add('hidden');
        }

        if (btnInstall) btnInstall.classList.add('hidden');
        if (btnUninstallModal) btnUninstallModal.classList.remove('hidden');
        if (notInstalledAlert) notInstalledAlert.classList.add('hidden');
        if (pkgInstallCard) pkgInstallCard.classList.remove('hidden');
        if (pkgToolbar) pkgToolbar.classList.remove('hidden');
        if (btnUpdateAll) btnUpdateAll.classList.remove('hidden');
      } else {
        statusBadgeEl.className = 'badge-status not-installed';
        statusBadgeEl.textContent = 'Not Installed';
        statusSubEl.textContent = status.latestVersion
          ? `Composer is not installed on this system. Click the "Install Composer" button above to download and set up official Composer v${status.latestVersion}.`
          : 'Composer is not installed on this system.';
        if (btnInstall) btnInstall.classList.remove('hidden');
        if (btnUpdate) btnUpdate.classList.add('hidden');
        if (btnUninstallModal) btnUninstallModal.classList.add('hidden');
        if (notInstalledAlert) notInstalledAlert.classList.remove('hidden');
        if (pkgInstallCard) pkgInstallCard.classList.add('hidden');
        if (pkgToolbar) pkgToolbar.classList.add('hidden');
        if (btnUpdateAll) btnUpdateAll.classList.add('hidden');
      }
    }

    // Grid details
    const elVersion = document.getElementById('comp-val-version');
    if (elVersion) elVersion.textContent = status.version ? `v${status.version} (${status.releaseDate || 'official'})` : 'Not installed';

    const elLatest = document.getElementById('comp-val-latest');
    if (elLatest) {
      elLatest.textContent = status.latestVersion
        ? `v${status.latestVersion} (stable)`
        : (status.installed ? 'Unavailable (offline)' : '--');
    }

    const elPhp = document.getElementById('comp-val-php');
    if (elPhp) elPhp.textContent = status.activePhp || 'None (Select a PHP version)';

    const elType = document.getElementById('comp-val-type');
    if (elType) elType.textContent = status.installed ? (status.isYawpsManaged ? 'YAWPS Native Integration' : 'System / External Binary') : 'Not Installed';

    const elLoc = document.getElementById('comp-val-location');
    if (elLoc) elLoc.textContent = status.installed ? (status.location || status.pharPath || 'Detected on PATH') : 'None';

    const elHome = document.getElementById('comp-val-home');
    if (elHome) elHome.textContent = status.composerHome || 'None';

    // Global Bin in PATH
    const binBadge = document.getElementById('comp-val-bin-path-badge');
    const btnToggleBin = document.getElementById('btn-toggle-global-bin-path');
    if (binBadge && btnToggleBin) {
      if (!status.installed) {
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

    // Package count badge
    const pkgCount = status.installed ? appState.composer.packages.length : 0;
    const pkgCountEl = document.getElementById('composer-packages-count');
    if (pkgCountEl) pkgCountEl.textContent = pkgCount;

    const navBadge = document.getElementById('composer-nav-badge');
    if (navBadge) {
      navBadge.textContent = pkgCount;
      navBadge.classList.toggle('hidden', pkgCount === 0);
    }

    // Reconcile selected packages with current package list
    if (appState.composer && appState.composer.packages) {
      const existingNames = new Set(appState.composer.packages.map(p => p.name));
      for (const name of selectedComposerPackages) {
        if (!existingNames.has(name)) {
          selectedComposerPackages.delete(name);
        }
      }
    }

    // Render packages
    renderComposerPackages();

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

  const filtered = packages.filter(p => {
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

  // Sync Select All checkbox state
  const visibleCount = filtered.length;
  const visibleSelectedCount = filtered.filter(p => selectedComposerPackages.has(p.name)).length;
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

  // Update selection status badges and bulk action buttons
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

  document.querySelectorAll('.selected-count-num').forEach(el => {
    el.textContent = totalSelected;
  });

  if (btnUpdateSelected) {
    btnUpdateSelected.classList.toggle('hidden', totalSelected === 0);
  }
  if (btnRemoveSelected) {
    btnRemoveSelected.classList.toggle('hidden', totalSelected === 0);
  }
  if (btnClearSelection) {
    btnClearSelection.classList.toggle('hidden', totalSelected === 0);
  }

  // Render condensed list rows
  filtered.forEach(pkg => {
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
        <button class="btn btn-xs btn-secondary btn-pkg-update" title="Update ${escapeHtml(pkg.name)}" type="button">${svgIcon('refresh', 'svg-icon svg-icon-sm')}<span>Update</span></button>
        <button class="btn btn-xs btn-danger btn-pkg-remove" title="Remove ${escapeHtml(pkg.name)}" type="button">${svgIcon('trash', 'svg-icon svg-icon-sm')}<span>Remove</span></button>
      </div>
    `;

    const cb = row.querySelector('.pkg-checkbox');
    cb.addEventListener('change', (e) => {
      e.stopPropagation();
      if (cb.checked) {
        selectedComposerPackages.add(pkg.name);
      } else {
        selectedComposerPackages.delete(pkg.name);
      }
      renderComposerPackages(filter);
    });

    row.addEventListener('click', (e) => {
      if (e.target.closest('.pkg-row-actions') || e.target.closest('.pkg-select-col')) return;
      if (selectedComposerPackages.has(pkg.name)) {
        selectedComposerPackages.delete(pkg.name);
      } else {
        selectedComposerPackages.add(pkg.name);
      }
      renderComposerPackages(filter);
    });

    row.querySelector('.btn-pkg-packagist').addEventListener('click', (e) => {
      e.stopPropagation();
      const url = `https://packagist.org/packages/${encodeURIComponent(pkg.name)}`;
      window.open(url, '_blank');
    });

    row.querySelector('.btn-pkg-update').addEventListener('click', async (e) => {
      e.stopPropagation();
      await handleUpdateComposerPackage(pkg.name);
    });

    row.querySelector('.btn-pkg-remove').addEventListener('click', async (e) => {
      e.stopPropagation();
      await handleRemoveComposerPackage(pkg.name);
    });

    listEl.appendChild(row);
  });
}

function openConsoleDrawer(title = 'Composer Command') {
  const drawer = document.getElementById('composer-console-drawer');
  if (!drawer) return;
  document.getElementById('composer-console-title').textContent = title;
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
  if (!name || !name.trim()) {
    showToast('Please enter a package name (e.g. laravel/installer)', true);
    return;
  }

  clearConsoleLog();
  openConsoleDrawer(`Installing global package: ${name}`);
  appendConsoleLog(`> composer global require ${name}${version ? ':' + version : ''} --no-interaction\n`);

  try {
    const res = await window.api.installComposerGlobalPackage({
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
    const res = await window.api.removeComposerGlobalPackage({
      packageName: names[0],
      packageNames: names
    });
    const spinner = document.getElementById('composer-console-spinner');
    if (spinner) spinner.classList.add('hidden');

    if (res && res.success) {
      appendConsoleLog('\n[OK] Package(s) removed successfully!');
      showToast(count === 1 ? `Successfully removed ${names[0]}!` : `Successfully removed ${count} packages!`);
      names.forEach(n => selectedComposerPackages.delete(n));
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
    const res = await window.api.updateComposerGlobalPackage({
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
    getSystemTheme,
    getSavedTheme,
    applyTheme,
    toggleTheme,
    initTheme,
    showToast,
    showConfirmModal,
    resolveConfirmModal,
    updatePathStatusUI,
    renderInstalledList,
    renderRemoteList,
    renderExtensionsList,
    renderEnvironmentTab,
    handleRemoveComposerPackages
  };
}
