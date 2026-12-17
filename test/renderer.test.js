'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');

class MockClassList {
  constructor(el) {
    this.el = el;
    this.set = new Set();
  }
  syncFromAttr(val) {
    this.set = new Set(String(val || '').split(/\s+/).filter(Boolean));
  }
  add(...tokens) {
    tokens.forEach(t => this.set.add(t));
    this.el._className = Array.from(this.set).join(' ');
  }
  remove(...tokens) {
    tokens.forEach(t => this.set.delete(t));
    this.el._className = Array.from(this.set).join(' ');
  }
  toggle(token, force) {
    if (force === undefined) {
      if (this.set.has(token)) this.set.delete(token);
      else this.set.add(token);
    } else if (force) {
      this.set.add(token);
    } else {
      this.set.delete(token);
    }
    this.el._className = Array.from(this.set).join(' ');
  }
  contains(token) {
    return this.set.has(token);
  }
}

class MockElement {
  constructor(tagName = 'div', id = '') {
    this.tagName = tagName.toUpperCase();
    this.id = id;
    this.children = [];
    this.listeners = {};
    this.style = {};
    this._innerHTML = '';
    this._textContent = '';
    this._className = '';
    this.classList = new MockClassList(this);
    this.value = '';
    this.checked = false;
    this.selected = false;
    this.disabled = false;
    this.onclick = null;
    this.scrollTop = 0;
    this.scrollHeight = 100;
    this.attributes = {};
    this.dataset = {};
  }
  get options() {
    return this.children;
  }
  setAttribute(k, v) {
    this.attributes[k] = String(v);
  }
  getAttribute(k) {
    return Object.prototype.hasOwnProperty.call(this.attributes, k) ? this.attributes[k] : null;
  }
  set className(val) {
    this._className = String(val || '');
    this.classList.syncFromAttr(this._className);
  }
  get className() {
    return this._className;
  }
  set innerHTML(val) {
    this._innerHTML = String(val || '');
    this._queried = {};
    if (this._innerHTML === '') this.children = [];
  }
  get innerHTML() {
    if (this.children.length > 0 && !this._innerHTML) {
      return this.children.map(c => c._innerHTML || c.textContent).join('\n');
    }
    return this._innerHTML;
  }
  set textContent(val) {
    this._textContent = String(val ?? '');
  }
  get textContent() {
    return this._textContent;
  }
  appendChild(child) {
    this.children.push(child);
    return child;
  }
  remove() {
    this.removed = true;
  }
  focus() {
    this.focused = true;
  }
  addEventListener(type, fn) {
    this.listeners[type] = this.listeners[type] || [];
    this.listeners[type].push(fn);
  }
  querySelector(selector) {
    this._queried = this._queried || {};
    if (!this._queried[selector]) {
      if (selector === 'h3' || selector === 'p') {
        this._queried[selector] = new MockElement(selector);
      } else if (selector === 'input[type="checkbox"]') {
        this._queried[selector] = new MockElement('input');
      } else {
        this._queried[selector] = new MockElement('button');
      }
    }
    return this._queried[selector];
  }
  closest() {
    return null;
  }
}

function createMockEnvironment(options = {}) {
  const elements = new Map();
  const ids = [
    'workspace-health-dot', 'workspace-health-text',
    'migration-alert-banner', 'migration-alert-message', 'migration-alert-path',
    'sidebar-engines-list', 'sidebar-tools-list',
    'view-engine', 'view-tool-composer', 'view-tool-pkgman',
    'engine-header-label', 'engine-active-version-name', 'engine-active-status-dot',
    'engine-path-status-pill', 'engine-path-status-text',
    'engine-quick-switch-select', 'engine-enable-toggle', 'engine-enable-label', 'installed-count-badge',
    'installed-pane-title', 'installed-pane-subtitle', 'installed-empty-title', 'installed-empty-desc',
    'installed-list', 'installed-empty', 'updates-alert-box', 'updates-alert-desc',
    'download-pane-title', 'download-pane-subtitle',
    'php-download-filters', 'branch-chips',
    'go-download-filters', 'go-compact-filter-bar', 'go-release-search', 'go-branch-select',
    'node-download-filters', 'node-release-search', 'node-release-limit', 'node-prerelease-toggle',
    'btn-node-channel-lts', 'btn-node-channel-current', 'btn-node-channel-all',
    'btn-node-arch-x64', 'btn-node-arch-arm64', 'btn-node-arch-x86',
    'dart-download-filters', 'dart-release-search', 'dart-release-limit',
    'btn-dart-channel-stable', 'btn-dart-channel-beta', 'btn-dart-channel-all',
    'btn-dart-arch-x64', 'btn-dart-arch-arm64', 'btn-dart-arch-ia32',
    'flutter-download-filters', 'flutter-release-search', 'flutter-release-limit',
    'btn-flutter-channel-stable', 'btn-flutter-channel-beta', 'btn-flutter-channel-all',
    'remote-list', 'extensions-list', 'ext-search-input', 'ext-version-select', 'ext-category-chips',
    'directives-version-select', 'input-memory-limit', 'input-upload-max-filesize',
    'input-post-max-size', 'input-max-execution-time', 'switch-display-errors', 'display-errors-label',
    'switch-opcache-enable', 'opcache-enable-label', 'select-timezone',
    'go-env-meta-bar', 'go-env-file-path', 'go-settings-active-version',
    'go-settings-dependency-alert', 'go-settings-dependency-desc',
    'btn-go-open-env-folder', 'btn-go-save-settings',
    'input-go-GOPATH', 'badge-go-GOPATH', 'override-go-GOPATH', 'btn-go-open-GOPATH', 'btn-go-reset-GOPATH', 'btn-go-migrate-GOPATH',
    'input-go-GOBIN', 'badge-go-GOBIN', 'override-go-GOBIN', 'btn-go-reset-GOBIN', 'btn-go-migrate-GOBIN',
    'input-go-GOMODCACHE', 'badge-go-GOMODCACHE', 'override-go-GOMODCACHE', 'btn-go-open-GOMODCACHE', 'btn-go-reset-GOMODCACHE', 'btn-go-migrate-GOMODCACHE',
    'input-go-GOPROXY', 'badge-go-GOPROXY', 'override-go-GOPROXY', 'btn-go-reset-GOPROXY', 'btn-go-migrate-GOPROXY',
    'input-go-GOPRIVATE', 'badge-go-GOPRIVATE', 'override-go-GOPRIVATE', 'btn-go-reset-GOPRIVATE', 'btn-go-migrate-GOPRIVATE',
    'go-cgo-group', 'btn-go-cgo-auto', 'btn-go-cgo-on', 'btn-go-cgo-off', 'badge-go-CGO_ENABLED', 'override-go-CGO_ENABLED', 'btn-go-reset-CGO_ENABLED', 'btn-go-migrate-CGO_ENABLED',
    'input-go-GOTOOLCHAIN', 'badge-go-GOTOOLCHAIN', 'override-go-GOTOOLCHAIN', 'btn-go-reset-GOTOOLCHAIN', 'btn-go-migrate-GOTOOLCHAIN',
    'btn-toggle-go-all-env', 'go-all-env-count', 'go-all-env-panel', 'go-env-search', 'go-env-changed-only', 'go-all-env-list',
    'go-tools-dependency-alert', 'go-tools-dependency-desc',
    'go-tools-bin-dir', 'go-tools-bin-path-badge', 'btn-go-tools-toggle-path',
    'go-tools-active-go', 'go-tools-count-total', 'go-tools-count-stale', 'go-tools-count-outdated',
    'btn-go-tools-check-updates', 'btn-go-tools-open-bin',
    'input-go-tool-pkg', 'btn-go-tool-install',
    'go-tools-search', 'btn-go-tools-rebuild-stale', 'btn-go-tools-update-all',
    'go-tools-list', 'go-tools-empty',
    'go-tools-console-drawer', 'go-tools-console-spinner', 'go-tools-console-title', 'go-tools-console-output',
    'btn-go-tools-console-clear', 'btn-go-tools-console-close',
    'progress-banner', 'progress-stage-text', 'progress-percent-text', 'progress-fill', 'progress-sub-text',
    'toast', 'btn-theme-toggle', 'theme-toggle-icon', 'theme-toggle-label',
    'modal-confirm', 'modal-confirm-title', 'modal-confirm-desc', 'modal-confirm-list',
    'btn-modal-confirm-ok', 'btn-modal-confirm-cancel',
    'env-pane-subtitle', 'env-how-desc', 'env-os-name', 'env-os-badge',
    'env-junction-path', 'env-target-path', 'env-path-entry-item', 'env-path-entry',
    'env-vars-card', 'env-vars-list', 'env-detected-title', 'env-detected-desc',
    'detected-paths-list', 'cli-cheat-sheet',
    'composer-php-dependency-alert', 'composer-php-dependency-desc',
    'input-pkg-name', 'input-pkg-version',
    'btn-composer-install', 'btn-composer-update', 'btn-composer-uninstall-modal',
    'btn-composer-update-all', 'btn-pkg-require', 'composer-not-installed-alert',
    'package-install-card', 'packages-toolbar', 'composer-packages-list', 'composer-packages-empty',
    'packages-list-header', 'composer-status-badge', 'composer-status-sub',
    'comp-val-version', 'comp-val-latest', 'comp-val-php', 'comp-val-type', 'comp-val-location', 'comp-val-home',
    'comp-val-bin-path-badge', 'btn-toggle-global-bin-path', 'composer-packages-count',
    'composer-console-drawer', 'composer-console-title', 'composer-console-spinner', 'composer-console-output',
    'pkgman-subtitle', 'pkgman-status-card', 'pkgman-status-title', 'pkgman-status-sub',
    'pkgman-node-dependency-badge', 'pkgman-active-manager', 'pkgman-manager-version',
    'pkgman-manager-source', 'pkgman-manager-prefix', 'pkgman-manager-bin', 'pkgman-global-bin-state',
    'pkgman-manager-prefix-label', 'pkgman-manager-bin-label',
    'pkgman-manager-selector', 'pkgman-manager-btn-npm', 'pkgman-manager-btn-pnpm', 'pkgman-manager-btn-yarn',
    'pkgman-manager-badge-npm', 'pkgman-manager-badge-pnpm', 'pkgman-manager-badge-yarn',
    'pkgman-sub-tabs-bar', 'pkgman-subtab-packages', 'pkgman-subtab-settings', 'pkgman-subtab-environment',
    'pkgman-tab-packages', 'pkgman-tab-settings', 'pkgman-tab-environment',
    'pkgman-drift-banner', 'pkgman-drift-text', 'btn-pkgman-drift-repair', 'btn-pkgman-drift-update', 'btn-pkgman-drift-dismiss',
    'pkgman-conflict-banner', 'pkgman-conflict-text',
    'pkgman-packages-guidance', 'pkgman-packages-guidance-text', 'pkgman-package-install-card',
    'pkgman-package-input', 'pkgman-package-version-input', 'btn-pkgman-install', 'pkgman-preset-chips',
    'pkgman-packages-toolbar', 'pkgman-packages-list-header', 'pkgman-select-all', 'pkgman-visible-count',
    'pkgman-selected-badge', 'pkgman-selected-count', 'btn-pkgman-check-updates', 'btn-pkgman-update-all',
    'btn-pkgman-repair-all', 'btn-pkgman-remove-selected', 'btn-pkgman-clear-selection',
    'pkgman-outdated-guidance', 'pkgman-outdated-text', 'pkgman-operation-result',
    'pkgman-package-list', 'pkgman-packages-empty', 'pkgman-packages-empty-title', 'pkgman-packages-empty-desc',
    'pkgman-packages-count',
    'pkgman-settings-guidance', 'pkgman-settings-guidance-text', 'pkgman-settings-actions',
    'btn-pkgman-settings-save', 'btn-pkgman-settings-reset', 'pkgman-settings-content',
    'pkgman-yarn-modern-notice', 'pkgman-yarn-modern-text',
    'pkgman-env-prefix-label', 'pkgman-env-prefix', 'pkgman-env-bin-label', 'pkgman-env-bin',
    'pkgman-env-path-state', 'pkgman-env-store-label', 'pkgman-env-store', 'pkgman-env-config',
    'btn-pkgman-toggle-bin', 'btn-pkgman-cache-status', 'btn-pkgman-cache-clean',
    'btn-pkgman-cache-verify', 'btn-pkgman-cache-prune',
    'pkgman-stale-path-warning', 'pkgman-stale-path-text', 'pkgman-pnpm-guidance', 'pkgman-pnpm-guidance-text',
    'pkgman-corepack-card', 'pkgman-corepack-badge', 'pkgman-corepack-enabled', 'pkgman-corepack-enable-prompt',
    'pkgman-corepack-home', 'pkgman-corepack-shims', 'pkgman-corepack-shims-path',
    'pkgman-corepack-managers', 'pkgman-corepack-conflict',
    'btn-pkgman-corepack-install', 'btn-pkgman-corepack-enable', 'btn-pkgman-corepack-disable',
    'btn-pkgman-corepack-cache-clean', 'pkgman-corepack-manager-select', 'pkgman-corepack-version-input',
    'btn-pkgman-corepack-provision', 'pkgman-corepack-result',
    'btn-pkgman-cleanup-open', 'pkgman-cleanup-result',
    'pkgman-console-drawer', 'pkgman-console-title', 'pkgman-console-spinner', 'pkgman-console-output',
    'btn-pkgman-console-clear', 'btn-pkgman-console-close',
    'modal-pkgman-cleanup', 'pkgman-cleanup-desc', 'pkgman-cleanup-guidance', 'pkgman-cleanup-options',
    'chk-pkgman-keep-path', 'chk-pkgman-keep-shims', 'chk-pkgman-clean-cache', 'chk-pkgman-purge-packages',
    'pkgman-cleanup-modal-result', 'btn-pkgman-cleanup-cancel', 'btn-pkgman-cleanup-confirm',
    'btn-pkgman-refresh'
  ];
  ids.forEach((id) => {
    const tag = (id.includes('select') || id === 'node-release-limit' || id === 'dart-release-limit' || id === 'flutter-release-limit') ? 'select' : ((id.includes('input') || id.includes('switch') || id.includes('toggle') || id.includes('search') || id === 'go-env-changed-only' || id === 'pkgman-select-all' || id.startsWith('chk-')) ? 'input' : 'div');
    elements.set(id, new MockElement(tag, id));
  });
  elements.get('modal-confirm').classList.add('hidden');
  elements.get('toast').classList.add('hidden');
  elements.get('migration-alert-banner').classList.add('hidden');
  elements.get('composer-php-dependency-alert').classList.add('hidden');
  elements.get('go-download-filters').classList.add('hidden');
  elements.get('go-compact-filter-bar').classList.add('hidden');
  elements.get('node-download-filters').classList.add('hidden');
  elements.get('dart-download-filters').classList.add('hidden');
  elements.get('flutter-download-filters').classList.add('hidden');
  elements.get('go-settings-dependency-alert').classList.add('hidden');
  elements.get('go-all-env-panel').classList.add('hidden');
  elements.get('go-tools-dependency-alert').classList.add('hidden');
  elements.get('go-tools-empty').classList.add('hidden');
  elements.get('go-tools-console-drawer').classList.add('hidden');
  elements.get('env-path-entry-item').classList.add('hidden');
  elements.get('env-vars-card').classList.add('hidden');
  elements.get('pkgman-drift-banner').classList.add('hidden');
  elements.get('pkgman-conflict-banner').classList.add('hidden');
  elements.get('pkgman-yarn-modern-notice').classList.add('hidden');
  elements.get('pkgman-packages-guidance').classList.add('hidden');
  elements.get('pkgman-outdated-guidance').classList.add('hidden');
  elements.get('pkgman-operation-result').classList.add('hidden');
  elements.get('pkgman-packages-empty').classList.add('hidden');
  elements.get('pkgman-settings-guidance').classList.add('hidden');
  elements.get('pkgman-stale-path-warning').classList.add('hidden');
  elements.get('pkgman-pnpm-guidance').classList.add('hidden');
  elements.get('pkgman-corepack-enable-prompt').classList.add('hidden');
  elements.get('pkgman-corepack-conflict').classList.add('hidden');
  elements.get('pkgman-corepack-result').classList.add('hidden');
  elements.get('pkgman-cleanup-result').classList.add('hidden');
  elements.get('pkgman-console-drawer').classList.add('hidden');
  elements.get('modal-pkgman-cleanup').classList.add('hidden');
  elements.get('pkgman-cleanup-guidance').classList.add('hidden');
  elements.get('pkgman-cleanup-modal-result').classList.add('hidden');
  elements.get('pkgman-settings-actions').classList.add('hidden');
  elements.get('pkgman-selected-badge').classList.add('hidden');
  elements.get('btn-pkgman-remove-selected').classList.add('hidden');
  elements.get('btn-pkgman-clear-selection').classList.add('hidden');
  elements.get('pkgman-console-spinner').classList.add('hidden');

  elements.get('btn-go-cgo-auto').dataset.cgo = '';
  elements.get('btn-go-cgo-on').dataset.cgo = '1';
  elements.get('btn-go-cgo-off').dataset.cgo = '0';

  const goToolChips = [
    'golang.org/x/tools/gopls@latest',
    'github.com/go-delve/delve/cmd/dlv@latest',
    'honnef.co/go/tools/cmd/staticcheck@latest',
    'golang.org/x/vuln/cmd/govulncheck@latest',
    'github.com/air-verse/air@latest',
    'mvdan.cc/gofumpt@latest',
    'golang.org/x/tools/cmd/goimports@latest',
    'github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest'
  ].map((pkg) => {
    const chip = new MockElement('button');
    chip.className = 'go-tool-chip';
    chip.dataset.goPkg = pkg;
    return chip;
  });

  const composerToolChips = ['laravel/installer'].map((pkg) => {
    const chip = new MockElement('button');
    chip.className = 'tool-chip';
    chip.dataset.pkg = pkg;
    return chip;
  });

  const subTabButtons = [
    { tab: 'tab-installed', cap: 'installed' },
    { tab: 'tab-download', cap: 'download' },
    { tab: 'tab-extensions', cap: 'extensions' },
    { tab: 'tab-directives', cap: 'directives' },
    { tab: 'tab-go-settings', cap: 'go-settings' },
    { tab: 'tab-go-tools', cap: 'go-tools' },
    { tab: 'tab-env', cap: 'env' }
  ].map(({ tab, cap }) => {
    const btn = new MockElement('button');
    btn.dataset.tab = tab;
    btn.dataset.cap = cap;
    if (tab === 'tab-installed') btn.classList.add('active');
    if (cap === 'go-settings' || cap === 'go-tools') btn.classList.add('hidden');
    return btn;
  });

  const subTabPanes = ['tab-installed', 'tab-download', 'tab-extensions', 'tab-directives', 'tab-go-settings', 'tab-go-tools', 'tab-env'].map((tab) => {
    const pane = new MockElement('section', tab);
    pane.classList.add('sub-tab-pane');
    if (tab === 'tab-installed') pane.classList.add('active');
    elements.set(tab, pane);
    return pane;
  });

  const tzSelect = elements.get('select-timezone');
  ['UTC', 'Asia/Tokyo', 'America/New_York'].forEach((tz) => {
    const opt = new MockElement('option');
    opt.value = tz;
    opt.textContent = tz;
    tzSelect.appendChild(opt);
  });

  const documentElement = { dataset: {} };
  global.document = {
    documentElement,
    getElementById: (id) => elements.get(id) || null,
    createElement: (tag) => new MockElement(tag),
    querySelector: (sel) => {
      if (sel && sel.includes('.sub-tab-btn')) {
        return subTabButtons[0];
      }
      return new MockElement('button');
    },
    querySelectorAll: (sel) => {
      if (sel === '.sub-tab-btn[data-cap]' || sel === '.sub-tab-btn') {
        return subTabButtons;
      }
      if (sel === '.sub-tab-pane') {
        return subTabPanes;
      }
      if (sel === '.workspace-view') {
        return [elements.get('view-engine'), elements.get('view-tool-composer'), elements.get('view-tool-pkgman')];
      }
      if (sel === '.go-tool-chip') {
        return goToolChips;
      }
      if (sel === '.tool-chip') {
        return composerToolChips;
      }
      return [];
    },
    addEventListener: () => {}
  };

  let confirmCalled = false;
  let removeCalls = [];
  let fixPathCalls = 0;
  let retryMigrationCalls = 0;
  let setEnabledCalls = [];
  let updateDirectivesPayloads = [];
  let openExternalCalls = [];
  let engineUpdateCalls = [];
  let checkUpdateCalls = 0;
  let prefersDark = Boolean(options.prefersDark);
  const storage = Object.assign({}, options.initialStorage || {});
  const mediaListeners = [];

  const mockMediaQueryList = {
    get matches() {
      return prefersDark;
    },
    addEventListener: (type, fn) => {
      if (type === 'change') mediaListeners.push(fn);
    },
    removeEventListener: (type, fn) => {
      const idx = mediaListeners.indexOf(fn);
      if (idx !== -1) mediaListeners.splice(idx, 1);
    }
  };

  let workspaceState = options.workspaceState || {
    osInfo: { osName: 'Windows 11', kernel: '10.0.22631', isSupported: true },
    migrationStatus: { status: 'ok', migratedFromLegacy: false, lockedPath: '', message: '' },
    health: { totalEngines: 1, enabledEngines: 1, activeEngines: 1, totalTools: 1, installedTools: 1, pathWarnings: 0, migrationBlocked: false },
    engines: [{
      id: 'php',
      displayName: 'PHP',
      category: 'engine',
      capabilities: ['installed', 'download', 'extensions', 'directives', 'env'],
      enabled: true,
      current: { id: 'php-8.4.5-nts-x64', engineId: 'php', version: '8.4.5', type: 'nts', arch: 'x64', isActive: true, path: 'C:\\yawps\\engines\\php\\versions\\php-8.4.5-nts-x64', configPath: 'C:\\yawps\\engines\\php\\versions\\php-8.4.5-nts-x64\\php.ini' },
      installedCount: 1,
      pathStatus: { currentLink: 'C:\\yawps\\engines\\php\\current', pathEntry: 'C:\\yawps\\engines\\php\\current', isInUserPath: true, activeLocations: [] }
    }],
    tools: [{
      id: 'composer',
      displayName: 'Composer',
      installed: true,
      version: '2.8.5',
      enabled: true,
      dependsOnEngine: 'php',
      dependencySatisfied: true,
      dependencyMessage: ''
    }],
    baseDir: 'C:\\yawps'
  };

  let phpEngineState = options.phpEngineState || {
    summary: workspaceState.engines[0],
    installed: [workspaceState.engines[0].current],
    currentLink: 'C:\\yawps\\engines\\php\\current'
  };

  let openFolderCalls = [];
  let toolLogListener = null;
  let goEngineState = options.goEngineState || {
    summary: {
      id: 'go',
      displayName: 'Go',
      category: 'engine',
      capabilities: ['installed', 'download', 'go-settings', 'go-tools', 'env'],
      enabled: true,
      current: { id: 'go-1.24.2-amd64', engineId: 'go', version: '1.24.2', type: 'stable', arch: 'amd64', isActive: true, path: 'C:\\yawps\\engines\\go\\versions\\go-1.24.2-amd64' },
      installedCount: 1,
      pathStatus: {
        currentLink: 'C:\\yawps\\engines\\go\\current',
        pathEntry: 'C:\\yawps\\engines\\go\\current\\bin',
        isInUserPath: true,
        activeLocations: ['C:\\yawps\\engines\\go\\current\\bin\\go.exe', 'C:\\Program Files\\Go\\bin\\go.exe'],
        isPrimary: true,
        envVars: [
          { name: 'GOROOT', value: 'C:\\yawps\\engines\\go\\current', isConfigured: true },
          { name: 'GOPATH', value: 'C:\\Users\\dev\\go', isConfigured: true }
        ]
      }
    },
    installed: [
      { id: 'go-1.24.2-amd64', engineId: 'go', version: '1.24.2', type: 'stable', arch: 'amd64', isActive: true, path: 'C:\\yawps\\engines\\go\\versions\\go-1.24.2-amd64' }
    ],
    currentLink: 'C:\\yawps\\engines\\go\\current'
  };

  global.window = {
    confirm: () => {
      confirmCalled = true;
      return true;
    },
    open: () => {},
    matchMedia: () => mockMediaQueryList,
    localStorage: {
      getItem: (k) => (Object.prototype.hasOwnProperty.call(storage, k) ? storage[k] : null),
      setItem: (k, v) => { storage[k] = String(v); },
      removeItem: (k) => { delete storage[k]; }
    },
    api: Object.assign({
      getWorkspaceState: async () => workspaceState,
      engineGetState: async (engineId = 'php') => (String(engineId).toLowerCase() === 'go' ? goEngineState : phpEngineState),
      retryLegacyMigration: async () => {
        retryMigrationCalls++;
        workspaceState = Object.assign({}, workspaceState, {
          migrationStatus: { status: 'migrated', migratedFromLegacy: true, lockedPath: '', message: 'Migrated' },
          health: Object.assign({}, workspaceState.health, { migrationBlocked: false })
        });
        return workspaceState.migrationStatus;
      },
      openFolder: async (targetPath = '') => {
        openFolderCalls.push(targetPath);
        return true;
      },
      openExternalUrl: async (url) => {
        openExternalCalls.push(url);
        return true;
      },
      engineSetEnabled: async (engineId, enabled) => {
        setEnabledCalls.push({ engineId, enabled });
        if (String(engineId).toLowerCase() === 'go') {
          goEngineState = Object.assign({}, goEngineState, {
            summary: Object.assign({}, goEngineState.summary, { enabled, current: enabled ? goEngineState.summary.current : null })
          });
          return goEngineState;
        }
        phpEngineState = Object.assign({}, phpEngineState, {
          summary: Object.assign({}, phpEngineState.summary, { enabled, current: enabled ? phpEngineState.summary.current : null })
        });
        workspaceState = Object.assign({}, workspaceState, {
          engines: [phpEngineState.summary]
        });
        return phpEngineState;
      },
      engineFixPath: async (engineId = 'php') => {
        fixPathCalls++;
        if (String(engineId).toLowerCase() === 'go') {
          return goEngineState.summary.pathStatus;
        }
        return { currentLink: 'C:\\yawps\\engines\\php\\current', pathEntry: 'C:\\yawps\\engines\\php\\current', isInUserPath: true, activeLocations: [] };
      },
      engineCheckUpdates: async () => {
        checkUpdateCalls++;
        return [];
      },
      engineUpdate: async (engineId, versionId) => {
        engineUpdateCalls.push({ engineId, versionId });
        return { updated: true, oldVersion: '8.3.10', newVersion: '8.3.20', switched: true, message: 'Updated', currentVersion: '8.3.20' };
      },
      engineGetRemoteReleases: async () => [],
      phpGetDirectives: async () => ({
        'memory_limit': '512M',
        'upload_max_filesize': '64M',
        'post_max_size': '64M',
        'max_execution_time': '120',
        'display_errors': 'On',
        'opcache.enable': '1',
        'date.timezone': 'UTC'
      }),
      phpUpdateDirectives: async (payload) => {
        updateDirectivesPayloads.push(payload);
        return payload.updates;
      },
      goGetSettings: async () => ({
        dependencySatisfied: true,
        engineEnabled: true,
        activeVersion: goEngineState.summary.current,
        goEnvPath: 'C:\\Users\\dev\\AppData\\Roaming\\go\\env',
        curated: [],
        entries: []
      }),
      goSetSettings: async () => ({ dependencySatisfied: true, engineEnabled: true, curated: [], entries: [] }),
      goUnsetSettings: async () => ({ dependencySatisfied: true, engineEnabled: true, curated: [], entries: [] }),
      goMigrateUserEnvOverride: async () => ({ dependencySatisfied: true, engineEnabled: true, curated: [], entries: [] }),
      goGetTools: async () => ({
        dependencySatisfied: true,
        engineEnabled: true,
        activeVersion: goEngineState.summary.current,
        goBinDir: 'C:\\Users\\dev\\go\\bin',
        isBinInPath: true,
        toolsCount: 0,
        staleCount: 0,
        outdatedCount: 0,
        tools: []
      }),
      goCheckToolUpdates: async () => ({
        dependencySatisfied: true,
        engineEnabled: true,
        activeVersion: goEngineState.summary.current,
        goBinDir: 'C:\\Users\\dev\\go\\bin',
        isBinInPath: true,
        toolsCount: 0,
        staleCount: 0,
        outdatedCount: 0,
        tools: []
      }),
      goInstallTool: async () => ({ success: true, action: 'install', succeeded: [], failed: [], skipped: [] }),
      goUpdateTools: async () => ({ success: true, action: 'update', succeeded: [], failed: [], skipped: [] }),
      goRebuildTools: async () => ({ success: true, action: 'rebuild', succeeded: [], failed: [], skipped: [] }),
      goRemoveTool: async () => ({ success: true, action: 'remove', succeeded: [], failed: [], skipped: [] }),
      goToggleBinPath: async (payload) => Boolean(payload && payload.enable),
      composerGetStatus: async () => ({ installed: true, version: '2.8.5', isUpToDate: true, dependencySatisfied: true }),
      composerGetGlobalPackages: async () => [],
      composerRemoveGlobalPackage: async (payload) => {
        removeCalls.push(payload);
        return { success: true, output: 'removed' };
      },
      onToolLog: (cb) => {
        toolLogListener = cb;
        return () => { toolLogListener = null; };
      }
    }, options.apiOverrides || {})
  };

  delete require.cache[require.resolve('../src/gui/renderer/app.js')];
  const app = require('../src/gui/renderer/app.js');
  app.initDomRefs();

  return {
    app,
    elements,
    subTabButtons,
    subTabPanes,
    goToolChips,
    composerToolChips,
    documentElement,
    storage,
    setSystemDark: (nextDark) => {
      prefersDark = Boolean(nextDark);
      mediaListeners.slice().forEach(fn => fn({ matches: prefersDark }));
    },
    emitToolLog: (payload) => {
      if (toolLogListener) toolLogListener(payload);
    },
    getConfirmCalled: () => confirmCalled,
    getRemoveCalls: () => removeCalls,
    getFixPathCalls: () => fixPathCalls,
    getRetryMigrationCalls: () => retryMigrationCalls,
    getSetEnabledCalls: () => setEnabledCalls,
    getUpdateDirectivesPayloads: () => updateDirectivesPayloads,
    getOpenExternalCalls: () => openExternalCalls,
    getOpenFolderCalls: () => openFolderCalls,
    getEngineUpdateCalls: () => engineUpdateCalls,
    getCheckUpdateCalls: () => checkUpdateCalls
  };
}

function mockPkgmanCaps(overrides = {}) {
  return Object.assign({
    bundledWithNode: false,
    globalPackages: true,
    projectLocalOnly: false,
    settingsMode: 'editable',
    cacheKind: 'npm-cache',
    versionProvisioning: 'bundled',
    managesNode: false,
    outdatedCheck: true,
    cacheClean: true,
    cacheVerify: false,
    cachePrune: false,
    cacheStatus: true
  }, overrides);
}

function mockPkgmanManager(overrides = {}) {
  return Object.assign({
    id: 'npm',
    displayName: 'npm',
    variant: 'npm',
    available: true,
    version: '10.9.0',
    source: 'bundled',
    executablePath: '',
    shadowedPaths: [],
    conflictMessage: '',
    capabilities: mockPkgmanCaps(),
    prefix: '',
    prefixSource: '',
    home: '',
    configPaths: [],
    globalBinDir: '',
    isGlobalBinInPath: false,
    globalBinPathState: 'absent',
    cacheDir: '',
    packagesCount: 0,
    outdatedCount: 0,
    drift: null,
    notes: []
  }, overrides);
}

function mockPkgmanStatus(managers, overrides = {}) {
  return Object.assign({
    dependencySatisfied: true,
    dependencyMessage: '',
    nodeVersion: '24.11.1',
    nodeAbi: '137',
    nodeEnabled: true,
    nodeCurrentLink: 'C:\\yawps\\engines\\node\\current',
    managers,
    corepack: {
      available: true,
      version: '0.31.0',
      source: 'bundled',
      corepackHome: 'C:\\Users\\dev\\AppData\\Local\\node\\corepack',
      shimsDir: 'C:\\yawps\\tools\\pkgman\\shims',
      isShimsInPath: false,
      enabled: false,
      managedManagers: [],
      notes: []
    },
    conflicts: [],
    stalePathEntries: []
  }, overrides);
}

function mockPkgmanSettings(overrides = {}) {
  return Object.assign({
    dependencySatisfied: true,
    dependencyMessage: '',
    managerId: 'npm',
    variant: 'npm',
    settingsMode: 'editable',
    configPaths: [],
    curated: [],
    entries: [],
    hasSecrets: false,
    notes: []
  }, overrides);
}

test('static assets enforce multi-engine shell layout, strict CLI cheat sheet, Neo-Raw tokens, fonts, and zero emojis/CDNs', () => {
  const root = path.resolve(__dirname, '..');
  const html = fs.readFileSync(path.join(root, 'src/gui/renderer/index.html'), 'utf8');
  const css = fs.readFileSync(path.join(root, 'src/gui/renderer/styles.css'), 'utf8');
  const appJs = fs.readFileSync(path.join(root, 'src/gui/renderer/app.js'), 'utf8');

  const emojiRegex = /\p{Extended_Pictographic}|[⚡✔⚠❌🗑🔄🔍★📁⏳✖▲]/u;
  assert.equal(emojiRegex.test(html), false, 'index.html should contain zero emojis');
  assert.equal(emojiRegex.test(appJs), false, 'app.js should contain zero emojis');
  assert.equal(/cdn\.tailwindcss\.com|fonts\.googleapis\.com/.test(html + css), false, 'zero external CDN references');

  // Rebranded title and split sidebar ENGINES / TOOLS + v0.2 footer
  assert.match(html, /<title>YAWPS - YAWPS Ain't a Windows PHP-only Switcher<\/title>/);
  assert.match(html, />ENGINES</);
  assert.match(html, />TOOLS</);
  assert.match(html, /v0\.2 \(Windows x64\)/);
  assert.match(html, /id="migration-alert-banner"/);
  assert.match(html, /id="btn-retry-migration"/);

  // Strictly engine-agnostic global Top Bar
  const topBarMatch = html.match(/<header class="top-bar">([\s\S]*?)<\/header>/);
  assert.ok(topBarMatch, 'header.top-bar should exist');
  const topBarHtml = topBarMatch[1];
  assert.match(topBarHtml, /WORKSPACE HEALTH/);
  assert.match(topBarHtml, /id="btn-theme-toggle"/);
  assert.match(topBarHtml, /id="btn-refresh"/);
  assert.equal(/engine-quick-switch-select|engine-path-status-pill|engine-enable-toggle/.test(topBarHtml), false, 'global top bar must remain engine-agnostic');

  // Shared capability-driven Engine View & Go controls live inside #view-engine
  assert.match(html, /id="view-engine"/);
  assert.match(html, /id="engine-quick-switch-select"/);
  assert.match(html, /id="engine-path-status-pill"/);
  assert.match(html, /id="engine-enable-toggle"/);
  assert.match(html, /data-cap="extensions"/);
  assert.match(html, /data-cap="directives"/);
  assert.match(html, /data-cap="go-settings"/);
  assert.match(html, /id="tab-go-settings"/);
  assert.match(html, /data-cap="go-tools"/);
  assert.match(html, /id="tab-go-tools"/);
  assert.match(html, /class="go-tool-chip"/);
  assert.match(html, /id="go-tools-console-drawer"/);
  assert.match(html, /id="go-download-filters"/);
  assert.match(html, /id="node-download-filters"/);
  assert.match(html, /id="node-release-search"/);
  assert.match(html, /id="node-prerelease-toggle"/);
  assert.match(html, /id="env-path-entry-item"/);
  assert.match(html, /id="env-vars-card"/);
  assert.match(html, /id="view-tool-composer"/);
  assert.match(html, /id="view-tool-pkgman"/);
  assert.match(html, /id="pkgman-status-card"/);
  assert.match(html, /id="pkgman-manager-selector"/);
  assert.match(html, /id="pkgman-sub-tabs-bar"/);
  assert.match(html, /id="pkgman-drift-banner"/);
  assert.match(html, /id="pkgman-conflict-banner"/);
  assert.match(html, /id="pkgman-corepack-card"/);
  assert.match(html, /id="pkgman-console-drawer"/);
  assert.match(html, /id="modal-pkgman-cleanup"/);
  assert.match(html, /id="chk-pkgman-keep-shims"/);
  assert.match(html, /id="composer-php-dependency-alert"/);
  assert.match(html, /prefers-color-scheme:\s*dark/);

  // Strict multi-engine CLI cheat sheet (no legacy bare commands)
  assert.match(html, /<code>yawps status<\/code>/);
  assert.match(html, /<code>yawps php list<\/code>/);
  assert.match(html, /<code>yawps php install 8\.3<\/code>/);
  assert.match(html, /<code>yawps php enable<\/code>/);
  assert.match(html, /<code>yawps composer status<\/code>/);
  assert.equal(/<code>yawps (list|install|use|update|uninstall|ext|env)\b/.test(html), false, 'cheat sheet must not show legacy bare commands');

  // Stitch Light & Dark tokens + bundled offline fonts
  assert.match(css, /--bg-primary:\s*#f5f2eb/);
  assert.match(css, /--bg-card:\s*#faf8f3/);
  assert.match(css, /--ink:\s*#2a292b/);
  assert.match(css, /--accent-primary:\s*#e6cc5c/);
  assert.match(css, /--accent-secondary:\s*#6d56a6/);
  assert.match(css, /--accent-green:\s*#3b8c6e/);
  assert.match(css, /--accent-red:\s*#a63d3d/);
  assert.match(css, /\[data-theme="dark"\]/);
  assert.match(css, /--bg-primary:\s*#18171a/);
  assert.match(css, /--bg-card:\s*#252328/);
  assert.match(css, /--ink:\s*#e6e1d6/);
  assert.match(css, /\.console-output[\s\S]*user-select:\s*text;/);
  assert.match(css, /\.engine-header-card/);
  assert.match(css, /\.sub-tabs-bar/);
  assert.match(css, /\.go-filter-bar/);
  assert.match(css, /\.node-filter-row/);
  assert.match(css, /\.badge-lts/);
  assert.match(css, /\.pkgman-status-card/);
  assert.match(css, /\.pkgman-manager-selector/);
  assert.match(css, /\.pkgman-setting-row/);
  assert.match(css, /\.pkgman-corepack-card/);
  assert.match(css, /\.pkgman-result-output/);
  assert.match(css, /\.pkgman-banner-actions/);
  assert.match(css, /\.pkgman-cleanup-result/);
  assert.match(css, /\.env-var-row/);
  assert.match(css, /\.path-origin-tag\.warn/);
  assert.match(css, /\.go-override-banner/);
  assert.match(css, /\.go-cgo-segmented/);

  const fontRefs = [...css.matchAll(/url\(['"](\.\/fonts\/[^'"]+)['"]\)/g)].map(m => m[1]);
  assert.equal(fontRefs.length, 10);
  for (const ref of fontRefs) {
    assert.equal(fs.existsSync(path.join(root, 'src/gui/renderer', ref)), true, `missing font ${ref}`);
  }
  assert.equal(fs.existsSync(path.join(root, 'src/gui/renderer/fonts/LICENSES.txt')), true);
});

test('non-Composer renderers escape untrusted HTML payloads across cards, extensions, and PATH rows', () => {
  const { app, elements } = createMockEnvironment();

  const xss = '<img src=x onerror=alert(1)>';
  app.appState.phpEnabled = true;
  app.appState.installed = [{
    id: `php-${xss}`,
    version: `8.4.0${xss}`,
    type: 'nts',
    arch: 'x64',
    isActive: false,
    path: `C:\\php\\${xss}`,
    configPath: `C:\\php\\${xss}\\php.ini`
  }];
  app.appState.updates = [{
    installedId: `php-${xss}`,
    currentVersion: `8.4.0${xss}`,
    latestVersion: `8.4.1${xss}`
  }];
  app.renderInstalledList();
  const installedHtml = elements.get('installed-list').children[0].innerHTML;
  assert.equal(installedHtml.includes('<img'), false);
  assert.equal(installedHtml.includes('&lt;img src=x onerror=alert(1)&gt;'), true);

  app.appState.remoteReleases = [{
    id: `rel-${xss}`,
    branch: '8.4',
    version: `8.4.2${xss}`,
    type: 'nts',
    compiler: `vs17${xss}`,
    arch: 'x64',
    size: '30 MB',
    zipName: `php${xss}.zip`
  }];
  app.renderRemoteList();
  const remoteHtml = elements.get('remote-list').children[0].innerHTML;
  assert.equal(remoteHtml.includes('<img'), false);
  assert.equal(remoteHtml.includes('&lt;img src=x onerror=alert(1)&gt;'), true);

  app.appState.extensions = [{
    id: `ext-${xss}`,
    name: `curl${xss}`,
    category: `Network${xss}`,
    dll: `php_curl${xss}.dll`,
    description: `HTTP client ${xss}`,
    isZend: false,
    enabled: true
  }];
  app.renderExtensionsList();
  const extHtml = elements.get('extensions-list').children[0].innerHTML;
  assert.equal(extHtml.includes('<img'), false);
  assert.equal(extHtml.includes('&lt;img src=x onerror=alert(1)&gt;'), true);
  assert.equal(extHtml.includes('class="switch-input"'), true);

  app.appState.osInfo = { osName: 'Windows 11', kernel: '10.0.22631', isSupported: false };
  app.appState.pathStatus = {
    currentLink: 'C:\\Users\\dev\\.yawps\\engines\\php\\current',
    isInUserPath: false,
    activeLocations: [`C:\\bad\\${xss}\\php.exe`]
  };
  app.renderEnvironmentTab();
  const pathHtml = elements.get('detected-paths-list').children[0].innerHTML;
  assert.equal(pathHtml.includes('<img'), false);
  assert.equal(pathHtml.includes('&lt;img src=x onerror=alert(1)&gt;'), true);
  assert.equal(elements.get('env-os-badge').className, 'os-badge unsupported');
});

test('workspace state renders dynamic sidebar, blocked migration retry, and PHP enable/disable toggle', async () => {
  const blockedWs = {
    osInfo: { osName: 'Windows 11', kernel: '10.0.22631', isSupported: true },
    migrationStatus: { status: 'blocked', migratedFromLegacy: false, lockedPath: 'C:\\yawps\\versions\\php-8.3', message: 'Locked by running php.exe' },
    health: { totalEngines: 1, enabledEngines: 1, activeEngines: 1, totalTools: 1, installedTools: 1, pathWarnings: 0, migrationBlocked: true },
    engines: [{
      id: 'php',
      displayName: 'PHP',
      category: 'engine',
      enabled: true,
      current: { id: 'php-8.4.5-nts-x64', version: '8.4.5', type: 'nts', arch: 'x64', isActive: true, path: 'C:\\yawps\\engines\\php\\versions\\php-8.4.5-nts-x64' },
      installedCount: 1,
      pathStatus: { currentLink: 'C:\\yawps\\engines\\php\\current', isInUserPath: true, activeLocations: [] }
    }],
    tools: [{ id: 'composer', displayName: 'Composer', installed: true, version: '2.8.5', enabled: true, dependsOnEngine: 'php', dependencySatisfied: true }]
  };

  const env = createMockEnvironment({ workspaceState: blockedWs });
  const origSetTimeout = global.setTimeout;
  const origClearTimeout = global.clearTimeout;
  global.setTimeout = () => 1;
  global.clearTimeout = () => {};

  try {
    await env.app.refreshWorkspaceState();
    assert.equal(env.elements.get('migration-alert-banner').classList.contains('hidden'), false);
    assert.equal(env.elements.get('migration-alert-path').textContent, 'C:\\yawps\\versions\\php-8.3');
    assert.match(env.elements.get('sidebar-engines-list').innerHTML, /PHP/);
    assert.match(env.elements.get('sidebar-tools-list').innerHTML, /Composer/);

    await env.app.handleRetryMigration();
    assert.equal(env.getRetryMigrationCalls(), 1);
    assert.equal(env.elements.get('migration-alert-banner').classList.contains('hidden'), true);

    await env.app.handleTogglePhpEnabled(false);
    assert.deepEqual(env.getSetEnabledCalls(), [{ engineId: 'php', enabled: false }]);
    assert.equal(env.elements.get('engine-enable-toggle').checked, false);
    assert.equal(env.elements.get('engine-enable-label').textContent, 'Disabled');
    assert.equal(env.elements.get('engine-active-version-name').textContent, 'Disabled on Workstation');
  } finally {
    global.setTimeout = origSetTimeout;
    global.clearTimeout = origClearTimeout;
  }
});

test('directives use canonical dotted keys with custom timezone preservation and stale dropdowns resync on uninstall', async () => {
  const env = createMockEnvironment({
    apiOverrides: {
      phpGetDirectives: async () => ({
        'memory_limit': '256M',
        'upload_max_filesize': '32M',
        'post_max_size': '32M',
        'max_execution_time': '60',
        'display_errors': 'Off',
        'opcache.enable': '1',
        'date.timezone': 'Pacific/Auckland'
      })
    }
  });
  const origSetTimeout = global.setTimeout;
  const origClearTimeout = global.clearTimeout;
  global.setTimeout = () => 1;
  global.clearTimeout = () => {};

  try {
    env.app.appState.selectedDirectivesVersion = 'php-8.4.5-nts-x64';
    await env.app.loadDirectives();

    assert.equal(env.elements.get('switch-opcache-enable').checked, true);
    const tzSelect = env.elements.get('select-timezone');
    assert.equal(tzSelect.value, 'Pacific/Auckland', 'custom timezone must be added and selected rather than blanked');
    assert.equal(tzSelect.options.some(o => o.value === 'Pacific/Auckland'), true);

    await env.app.saveDirectives();
    assert.equal(env.getUpdateDirectivesPayloads().length, 1);
    assert.equal(env.getUpdateDirectivesPayloads()[0].updates['opcache.enable'], '1');
    assert.equal(env.getUpdateDirectivesPayloads()[0].updates['date.timezone'], 'Pacific/Auckland');

    // Simulate uninstalling previously selected version -> dropdown selection resyncs cleanly
    env.app.appState.selectedExtVersion = 'php-8.2.0-nts-x64';
    env.app.appState.selectedDirectivesVersion = 'php-8.2.0-nts-x64';
    env.app.appState.installed = [{ id: 'php-8.4.5-nts-x64', version: '8.4.5', type: 'nts', isActive: true }];
    env.app.populateVersionDropdowns();
    assert.equal(env.app.appState.selectedExtVersion, 'php-8.4.5-nts-x64');
    assert.equal(env.app.appState.selectedDirectivesVersion, 'php-8.4.5-nts-x64');
    assert.equal(env.elements.get('ext-version-select').value, 'php-8.4.5-nts-x64');
  } finally {
    global.setTimeout = origSetTimeout;
    global.clearTimeout = origClearTimeout;
  }
});

test('handleUpdateVersion processes canonical UpdateResult and refreshes state + updates', async () => {
  const env = createMockEnvironment();
  const origSetTimeout = global.setTimeout;
  const origClearTimeout = global.clearTimeout;
  global.setTimeout = () => 1;
  global.clearTimeout = () => {};

  try {
    const res = await env.app.handleUpdateVersion('php-8.3.10-nts-x64');
    assert.deepEqual(env.getEngineUpdateCalls(), [{ engineId: 'php', versionId: 'php-8.3.10-nts-x64' }]);
    assert.equal(res.updated, true);
    assert.equal(res.newVersion, '8.3.20');
    assert.equal(env.getCheckUpdateCalls(), 1);
    assert.match(env.elements.get('toast').textContent, /Updated to PHP 8\.3\.20!/);
  } finally {
    global.setTimeout = origSetTimeout;
    global.clearTimeout = origClearTimeout;
  }
});

test('Composer dependency block banner, Packagist segment URLs, and Brutalist confirmation modal', async () => {
  const env = createMockEnvironment({
    apiOverrides: {
      composerGetStatus: async () => ({
        installed: false,
        dependencySatisfied: false,
        dependencyMessage: 'PHP engine is disabled on this workstation.'
      }),
      composerGetGlobalPackages: async () => []
    }
  });
  const origSetTimeout = global.setTimeout;
  const origClearTimeout = global.clearTimeout;
  global.setTimeout = () => 1;
  global.clearTimeout = () => {};

  try {
    await env.app.loadComposerTab();
    assert.equal(env.elements.get('composer-php-dependency-alert').classList.contains('hidden'), false);
    assert.match(env.elements.get('composer-php-dependency-desc').textContent, /PHP engine is disabled/);
    assert.equal(env.elements.get('btn-composer-install').disabled, true);
    assert.equal(env.elements.get('btn-pkg-require').disabled, true);
    assert.equal(env.elements.get('btn-composer-uninstall-modal').disabled, false);

    // Packagist URL segment encoding preserves '/'
    assert.equal(env.app.buildPackagistUrl('laravel/installer'), 'https://packagist.org/packages/laravel/installer');
    assert.equal(env.app.buildPackagistUrl('vendor name/pkg@v2'), 'https://packagist.org/packages/vendor%20name/pkg%40v2');

    // Clear dependency block for package removal modal check
    env.app.appState.composer.status.dependencySatisfied = true;

    const pCancel = env.app.handleRemoveComposerPackages(['laravel/installer', 'pestphp/pest']);
    assert.equal(env.getConfirmCalled(), false, 'must never invoke window.confirm');
    assert.equal(env.elements.get('modal-confirm').classList.contains('hidden'), false);
    assert.match(env.elements.get('modal-confirm-list').innerHTML, /laravel\/installer/);
    env.app.resolveConfirmModal(false);
    await pCancel;
    assert.equal(env.getRemoveCalls().length, 0);

    const pConfirm = env.app.handleRemoveComposerPackages(['laravel/installer']);
    env.app.resolveConfirmModal(true);
    await pConfirm;
    assert.equal(env.getRemoveCalls().length, 1);
    assert.deepEqual(env.getRemoveCalls()[0], {
      packageName: 'laravel/installer',
      packageNames: ['laravel/installer']
    });
    assert.match(env.elements.get('composer-console-output').textContent, /\[OK\] Package\(s\) removed successfully!/);
  } finally {
    global.setTimeout = origSetTimeout;
    global.clearTimeout = origClearTimeout;
  }
});

test('showToast cancels overlapping timers and updatePathStatusUI clears sticky onclick handler', () => {
  const { app, elements } = createMockEnvironment();

  const origSetTimeout = global.setTimeout;
  const origClearTimeout = global.clearTimeout;
  const scheduled = [];
  const cleared = [];
  let nextId = 1;
  global.setTimeout = (fn, ms) => {
    const id = nextId++;
    scheduled.push({ id, fn, ms });
    return id;
  };
  global.clearTimeout = (id) => {
    cleared.push(id);
  };

  try {
    app.showToast('First notice');
    const priorCount = cleared.length;
    app.showToast('Second error', true);
    assert.equal(cleared.length, priorCount + 1);
    assert.equal(cleared[cleared.length - 1], 1);
    assert.equal(scheduled.length, 2);
    assert.equal(elements.get('toast').classList.contains('toast-error'), true);
    assert.equal(elements.get('toast').classList.contains('hidden'), false);
    scheduled[1].fn();
    assert.equal(elements.get('toast').classList.contains('hidden'), true);
  } finally {
    global.setTimeout = origSetTimeout;
    global.clearTimeout = origClearTimeout;
  }

  const pill = elements.get('engine-path-status-pill');
  app.appState.engineEnabled = true;
  app.appState.phpEnabled = true;
  app.appState.pathStatus = { isInUserPath: false, currentLink: 'C:\\yawps\\engines\\php\\current' };
  app.updatePathStatusUI();
  assert.equal(typeof pill.onclick, 'function');
  assert.equal(pill.style.cursor, 'pointer');

  app.appState.pathStatus = { isInUserPath: true, currentLink: 'C:\\yawps\\engines\\php\\current' };
  app.updatePathStatusUI();
  assert.equal(pill.onclick, null);
  assert.equal(pill.style.cursor, 'default');
  assert.equal(pill.className, 'path-status-pill success');
});

test('header 2-state theme switch initializes from OS prefers-color-scheme and persists manual toggles', () => {
  const env = createMockEnvironment({ prefersDark: true });

  const initial = env.app.initTheme();
  assert.equal(initial, 'dark');
  assert.equal(env.documentElement.dataset.theme, 'dark');
  assert.equal(env.storage['yawps-theme'], undefined, 'first-run OS default should not overwrite localStorage');

  const btn = env.elements.get('btn-theme-toggle');
  const label = env.elements.get('theme-toggle-label');
  const icon = env.elements.get('theme-toggle-icon');
  assert.equal(btn.getAttribute('aria-checked'), 'true');
  assert.equal(btn.getAttribute('title'), 'Switch to Light Mode');
  assert.equal(label.textContent, 'Dark');
  assert.match(icon.innerHTML, /<path d="M21 12\.79/);

  env.setSystemDark(false);
  assert.equal(env.documentElement.dataset.theme, 'light');
  assert.equal(btn.getAttribute('aria-checked'), 'false');
  assert.equal(label.textContent, 'Light');
  assert.match(icon.innerHTML, /<circle cx="12" cy="12" r="5"/);

  btn.onclick();
  assert.equal(env.documentElement.dataset.theme, 'dark');
  assert.equal(env.storage['yawps-theme'], 'dark');
  assert.equal(btn.getAttribute('aria-checked'), 'true');
  assert.equal(label.textContent, 'Dark');

  env.setSystemDark(false);
  assert.equal(env.documentElement.dataset.theme, 'dark');
  assert.equal(env.app.initTheme(), 'dark');

  btn.onclick();
  assert.equal(env.documentElement.dataset.theme, 'light');
  assert.equal(env.storage['yawps-theme'], 'light');
  assert.equal(btn.getAttribute('aria-checked'), 'false');
});

test('capability-driven engine shell gates PHP-only sub-tabs for Go while preserving Model A Composer under TOOLS', async () => {
  const multiWs = {
    osInfo: { osName: 'Windows 11', kernel: '10.0.22631', isSupported: true },
    migrationStatus: { status: 'ok', migratedFromLegacy: false, lockedPath: '', message: '' },
    health: { totalEngines: 2, enabledEngines: 2, activeEngines: 2, totalTools: 1, installedTools: 1, pathWarnings: 0, migrationBlocked: false },
    engines: [
      {
        id: 'php',
        displayName: 'PHP',
        category: 'engine',
        capabilities: ['installed', 'download', 'extensions', 'directives', 'env'],
        enabled: true,
        current: { id: 'php-8.4.5-nts-x64', engineId: 'php', version: '8.4.5', type: 'nts', arch: 'x64', isActive: true, path: 'C:\\yawps\\engines\\php\\versions\\php-8.4.5-nts-x64' },
        installedCount: 1,
        pathStatus: { currentLink: 'C:\\yawps\\engines\\php\\current', pathEntry: 'C:\\yawps\\engines\\php\\current', isInUserPath: true, activeLocations: [] }
      },
      {
        id: 'go',
        displayName: 'Go',
        category: 'engine',
        capabilities: ['installed', 'download', 'go-settings', 'go-tools', 'env'],
        enabled: true,
        current: { id: 'go-1.24.2-amd64', engineId: 'go', version: '1.24.2', type: 'stable', arch: 'amd64', isActive: true, path: 'C:\\yawps\\engines\\go\\versions\\go-1.24.2-amd64' },
        installedCount: 1,
        pathStatus: { currentLink: 'C:\\yawps\\engines\\go\\current', pathEntry: 'C:\\yawps\\engines\\go\\current\\bin', isInUserPath: true, activeLocations: [] }
      }
    ],
    tools: [
      { id: 'composer', displayName: 'Composer', installed: true, version: '2.8.5', enabled: true, dependsOnEngine: 'php', dependencySatisfied: true }
    ]
  };

  const env = createMockEnvironment({ workspaceState: multiWs });
  const { app, elements, subTabButtons } = env;

  await app.refreshWorkspaceState();

  // Model A sidebar: both engines under ENGINES, Composer preserved under TOOLS
  const enginesHtml = elements.get('sidebar-engines-list').innerHTML;
  const toolsHtml = elements.get('sidebar-tools-list').innerHTML;
  assert.match(enginesHtml, /data-view="engine:php"/);
  assert.match(enginesHtml, /data-view="engine:go"/);
  assert.match(toolsHtml, /data-view="tool:composer"/);
  assert.equal(/data-view="tool:composer"/.test(enginesHtml), false);

  // PHP active: PHP capability buttons visible, Go Settings & Go Tools hidden
  const phpCapHidden = Object.fromEntries(subTabButtons.map((b) => [b.dataset.cap, b.classList.contains('hidden')]));
  assert.deepEqual(phpCapHidden, {
    installed: false,
    download: false,
    extensions: false,
    directives: false,
    'go-settings': true,
    'go-tools': true,
    env: false
  });
  assert.equal(elements.get('php-download-filters').classList.contains('hidden'), false);
  assert.equal(elements.get('go-download-filters').classList.contains('hidden'), true);

  // Switch to Go engine (while on a PHP-only tab to test fallback to tab-installed)
  app.switchEngineSubTab('tab-extensions');
  await app.switchWorkspaceView('engine:go');

  assert.equal(app.getActiveEngineId(), 'go');
  assert.equal(app.appState.activeSubTabByEngine.go, 'tab-installed');
  assert.equal(elements.get('engine-header-label').textContent, 'GO ENGINE');
  assert.equal(elements.get('engine-active-version-name').textContent, 'go-1.24.2-amd64');

  const capHidden = Object.fromEntries(subTabButtons.map((b) => [b.dataset.cap, b.classList.contains('hidden')]));
  assert.deepEqual(capHidden, {
    installed: false,
    download: false,
    extensions: true,
    directives: true,
    'go-settings': false,
    'go-tools': false,
    env: false
  });
  assert.equal(elements.get('php-download-filters').classList.contains('hidden'), true);
  assert.equal(elements.get('go-download-filters').classList.contains('hidden'), false);
  assert.equal(elements.get('go-compact-filter-bar').classList.contains('hidden'), false);
});

test('Go Download filters filter by channel (stable/all), architecture, branch, and search query', async () => {
  const goReleases = [
    { id: 'go-1.24.2-amd64', engineId: 'go', version: '1.24.2', branch: '1.24', type: 'stable', arch: 'amd64', compiler: 'go.dev', zipName: 'go1.24.2.windows-amd64.zip', sizeFormatted: '78 MB' },
    { id: 'go-1.24.2-arm64', engineId: 'go', version: '1.24.2', branch: '1.24', type: 'stable', arch: 'arm64', compiler: 'go.dev', zipName: 'go1.24.2.windows-arm64.zip', sizeFormatted: '72 MB' },
    { id: 'go-1.23.8-amd64', engineId: 'go', version: '1.23.8', branch: '1.23', type: 'stable', arch: 'amd64', compiler: 'go.dev', zipName: 'go1.23.8.windows-amd64.zip', sizeFormatted: '74 MB' },
    { id: 'go-1.25rc1-amd64', engineId: 'go', version: '1.25rc1', branch: '1.25', type: 'unstable', arch: 'amd64', compiler: 'go.dev', zipName: 'go1.25rc1.windows-amd64.zip', sizeFormatted: '80 MB' }
  ];

  const env = createMockEnvironment({
    apiOverrides: {
      engineFetchReleases: async (engineId) => (engineId === 'go' ? goReleases : [])
    }
  });
  const { app, elements } = env;

  app.appState.activeEngineId = 'go';
  app.appState.activeView = 'engine:go';
  app.appState.installed = [{ id: 'go-1.24.2-amd64' }];

  await app.loadRemoteReleases('go');
  const remoteHtmlDefault = elements.get('remote-list').innerHTML;
  assert.match(remoteHtmlDefault, /1\.24\.2/);
  assert.match(remoteHtmlDefault, /1\.23\.8/);
  assert.equal(/1\.25rc1/.test(remoteHtmlDefault), false, 'stable channel hides pre-releases by default');
  assert.equal(/arm64/.test(remoteHtmlDefault), false, 'amd64 filter hides arm64 by default');
  assert.match(remoteHtmlDefault, /Installed/);

  // Include RC/Beta + filter by branch 1.25
  app.appState.engineFilters.go.channel = 'all';
  app.syncGoBranchSelect(goReleases);
  app.appState.engineFilters.go.branch = '1.25';
  app.renderRemoteList();
  assert.match(elements.get('remote-list').innerHTML, /1\.25rc1/);
  assert.equal(/1\.24\.2/.test(elements.get('remote-list').innerHTML), false);

  // Switch to arm64 & all branches + search
  app.appState.engineFilters.go.arch = 'arm64';
  app.appState.engineFilters.go.branch = 'all';
  app.appState.engineFilters.go.search = 'arm64';
  app.renderRemoteList();
  assert.match(elements.get('remote-list').innerHTML, /1\.24\.2/);
  assert.match(elements.get('remote-list').innerHTML, /arm64/);
});

test('Go Environment tab renders PathEntry, GOROOT/GOPATH EnvVars, exact PATH parent matching, and Go CLI cheat sheet', () => {
  const env = createMockEnvironment();
  const { app, elements } = env;

  app.appState.activeEngineId = 'go';
  app.appState.activeView = 'engine:go';
  app.appState.engineEnabled = true;
  app.appState.osInfo = { osName: 'Windows 11', kernel: '10.0.22631', isSupported: true };
  app.appState.current = { id: 'go-1.24.2-amd64', version: '1.24.2', path: 'C:\\yawps\\engines\\go\\versions\\go-1.24.2-amd64' };
  app.appState.pathStatus = {
    currentLink: 'C:\\yawps\\engines\\go\\current',
    pathEntry: 'C:\\yawps\\engines\\go\\current\\bin',
    isInUserPath: true,
    isPrimary: true,
    activeLocations: [
      'C:\\yawps\\engines\\go\\current\\bin\\go.exe',
      'C:\\yawps\\engines\\go\\current\\bin-shadow\\go.exe',
      'C:\\Program Files\\Go\\bin\\go.exe'
    ],
    envVars: [
      { name: 'GOROOT', value: 'C:\\yawps\\engines\\go\\current', isConfigured: true },
      { name: 'GOPATH', value: 'C:\\Users\\dev\\go', isConfigured: true }
    ]
  };

  app.renderEnvironmentTab();

  // PathEntry shown because current\bin != currentLink
  assert.equal(elements.get('env-path-entry-item').classList.contains('hidden'), false);
  assert.equal(elements.get('env-path-entry').textContent, 'C:\\yawps\\engines\\go\\current\\bin');

  // EnvVars card renders GOROOT & GOPATH
  assert.equal(elements.get('env-vars-card').classList.contains('hidden'), false);
  const envVarsHtml = elements.get('env-vars-list').innerHTML;
  assert.match(envVarsHtml, /GOROOT/);
  assert.match(envVarsHtml, /Configured/);
  assert.match(envVarsHtml, /GOPATH/);
  assert.match(envVarsHtml, /Detected/);

  // Exact parent directory match (must NOT misclassify current\bin-shadow as Managed by YAWPS)
  const rows = elements.get('detected-paths-list').children;
  assert.equal(rows.length, 3);
  assert.match(rows[0].innerHTML, /Managed by YAWPS/);
  assert.match(rows[1].innerHTML, /External Go/);
  assert.match(rows[2].innerHTML, /External Go/);

  // Dynamic CLI cheat sheet switches to Go commands
  const cheatHtml = elements.get('cli-cheat-sheet').innerHTML;
  assert.match(cheatHtml, /yawps go list/);
  assert.match(cheatHtml, /yawps go install 1\.24/);
  assert.match(cheatHtml, /yawps go config/);
  assert.match(cheatHtml, /yawps go tools/);
  assert.match(cheatHtml, /yawps go env fix/);
  assert.equal(/yawps php list/.test(cheatHtml), false);

  // PHP hides EnvVars & duplicate PathEntry
  app.appState.activeEngineId = 'php';
  app.appState.pathStatus = {
    currentLink: 'C:\\yawps\\engines\\php\\current',
    pathEntry: 'C:\\yawps\\engines\\php\\current',
    isInUserPath: true,
    activeLocations: []
  };
  app.renderEnvironmentTab();
  assert.equal(elements.get('env-path-entry-item').classList.contains('hidden'), true);
  assert.equal(elements.get('env-vars-card').classList.contains('hidden'), true);
  assert.match(elements.get('cli-cheat-sheet').innerHTML, /yawps php list/);
});

test('Go Settings shows Brutalist dependency gate when inactive or disabled', async () => {
  const env = createMockEnvironment({
    apiOverrides: {
      goGetSettings: async () => ({
        dependencySatisfied: false,
        dependencyMessage: 'Go engine is disabled on workstation.',
        engineEnabled: false,
        activeVersion: null,
        goEnvPath: '',
        curated: [],
        entries: []
      })
    }
  });
  const { app, elements } = env;

  await app.loadGoSettings();
  assert.equal(elements.get('go-settings-dependency-alert').classList.contains('hidden'), false);
  assert.equal(elements.get('go-settings-dependency-desc').textContent, 'Go engine is disabled on workstation.');
  assert.equal(elements.get('btn-go-save-settings').disabled, true);
  assert.equal(elements.get('input-go-GOPROXY').disabled, true);
  assert.equal(elements.get('btn-go-cgo-auto').disabled, true);
});

test('Go Settings renders 7 curated cards, saves non-overridden diffs with 3-state CGO, resets keys, and opens GOENV parent folder', async () => {
  const setCalls = [];
  const unsetCalls = [];
  const snapshot = {
    dependencySatisfied: true,
    engineEnabled: true,
    activeVersion: { id: 'go-1.24.2-amd64', version: '1.24.2' },
    goEnvPath: 'C:\\Users\\dev\\AppData\\Roaming\\go\\env',
    curated: [
      { key: 'GOPATH', value: 'C:\\Users\\dev\\go', changed: false, overrideScope: '' },
      { key: 'GOBIN', value: '', changed: false, overrideScope: '' },
      { key: 'GOMODCACHE', value: 'C:\\Users\\dev\\go\\pkg\\mod', changed: false, overrideScope: '' },
      { key: 'GOPROXY', value: 'https://proxy.golang.org,direct', changed: false, overrideScope: '' },
      { key: 'GOPRIVATE', value: '', changed: false, overrideScope: '' },
      { key: 'CGO_ENABLED', value: '1', changed: false, overrideScope: '' },
      { key: 'GOTOOLCHAIN', value: 'auto', changed: true, overrideScope: '' }
    ],
    entries: [
      { key: 'GOPATH', value: 'C:\\Users\\dev\\go', changed: false },
      { key: 'GOTOOLCHAIN', value: 'auto', changed: true }
    ]
  };

  const env = createMockEnvironment({
    apiOverrides: {
      goGetSettings: async () => snapshot,
      goSetSettings: async (updates) => {
        setCalls.push(updates);
        return Object.assign({}, snapshot, {
          curated: snapshot.curated.map((c) => Object.prototype.hasOwnProperty.call(updates, c.key)
            ? Object.assign({}, c, { value: updates[c.key], changed: updates[c.key] !== '' })
            : c)
        });
      },
      goUnsetSettings: async (keys) => {
        unsetCalls.push(keys);
        return snapshot;
      }
    }
  });
  const { app, elements } = env;

  await app.loadGoSettings();
  assert.equal(elements.get('go-env-file-path').textContent, 'C:\\Users\\dev\\AppData\\Roaming\\go\\env');
  assert.equal(elements.get('go-settings-active-version').textContent, 'Go 1.24.2');
  assert.equal(elements.get('go-settings-dependency-alert').classList.contains('hidden'), true);
  assert.equal(elements.get('input-go-GOPATH').value, 'C:\\Users\\dev\\go');
  assert.equal(elements.get('badge-go-GOTOOLCHAIN').textContent, 'Custom');
  assert.equal(elements.get('badge-go-GOPROXY').textContent, 'Default');
  // Unchanged CGO_ENABLED selects Auto (Default) rather than forcing '1'
  assert.equal(elements.get('btn-go-cgo-auto').classList.contains('active'), true);

  // Edit GOTOOLCHAIN -> local and CGO_ENABLED -> 0
  elements.get('input-go-GOTOOLCHAIN').value = 'local';
  app.setGoCgoSelection('0', false);
  await app.saveGoSettings();

  assert.deepEqual(setCalls, [{ GOTOOLCHAIN: 'local', CGO_ENABLED: '0' }]);
  assert.equal(elements.get('input-go-GOTOOLCHAIN').value, 'local');

  await app.resetGoSetting('GOTOOLCHAIN');
  assert.deepEqual(unsetCalls, [['GOTOOLCHAIN']]);

  app.openGoEnvFolder();
  assert.deepEqual(env.getOpenFolderCalls(), ['C:\\Users\\dev\\AppData\\Roaming\\go']);
});

test('Go Settings classifies HKCU/HKLM/Session overrides and gates HKCU migration behind #modal-confirm', async () => {
  const migrateCalls = [];
  const snap = {
    dependencySatisfied: true,
    engineEnabled: true,
    activeVersion: { id: 'go-1.24.2-amd64', version: '1.24.2' },
    goEnvPath: 'C:\\Users\\dev\\AppData\\Roaming\\go\\env',
    curated: [
      { key: 'GOPATH', value: 'D:\\work\\go', changed: true, overrideScope: 'user', overrideValue: 'D:\\work\\go', hasUserOverride: true, hasSystemOverride: false },
      { key: 'GOBIN', value: '', changed: false, overrideScope: '' },
      { key: 'GOMODCACHE', value: 'D:\\SysMod', changed: true, overrideScope: 'system', overrideValue: 'D:\\SysMod', hasUserOverride: false, hasSystemOverride: true },
      { key: 'GOPROXY', value: 'https://dual.example,direct', changed: true, overrideScope: 'user', overrideValue: 'https://dual.example,direct', hasUserOverride: true, hasSystemOverride: true },
      { key: 'GOPRIVATE', value: 'github.com/org/*', changed: true, overrideScope: 'session', overrideValue: 'github.com/org/*', hasUserOverride: false, hasSystemOverride: false },
      { key: 'CGO_ENABLED', value: '1', changed: false, overrideScope: '' },
      { key: 'GOTOOLCHAIN', value: 'auto', changed: false, overrideScope: '' }
    ],
    entries: []
  };

  const env = createMockEnvironment({
    apiOverrides: {
      goGetSettings: async () => snap,
      goMigrateUserEnvOverride: async (payload) => {
        migrateCalls.push(payload);
        return Object.assign({}, snap, {
          curated: snap.curated.map((c) => c.key === payload.key
            ? Object.assign({}, c, { overrideScope: '', overrideValue: '', hasUserOverride: false })
            : c)
        });
      }
    }
  });
  const { app, elements } = env;

  await app.loadGoSettings();

  // Only HKCU-only GOPATH shows Migrate button; dual HKCU+HKLM GOPROXY and HKLM GOMODCACHE hide it
  assert.equal(elements.get('input-go-GOPATH').disabled, true);
  assert.equal(elements.get('btn-go-migrate-GOPATH').classList.contains('hidden'), false);
  assert.equal(elements.get('btn-go-migrate-GOPROXY').classList.contains('hidden'), true);
  assert.equal(elements.get('btn-go-migrate-GOMODCACHE').classList.contains('hidden'), true);
  assert.match(elements.get('override-go-GOPROXY').innerHTML, /System \(HKLM\)/);
  assert.match(elements.get('override-go-GOPRIVATE').innerHTML, /Overridden in Session/);

  // Cancel modal does not call RPC
  const cancelP = app.handleMigrateGoOverride('GOPATH');
  assert.equal(elements.get('modal-confirm').classList.contains('hidden'), false);
  app.resolveConfirmModal(false);
  await cancelP;
  assert.equal(migrateCalls.length, 0);

  // Confirm modal invokes goMigrateUserEnvOverride and clears override UI
  const confirmP = app.handleMigrateGoOverride('GOPATH');
  app.resolveConfirmModal(true);
  await confirmP;
  assert.deepEqual(migrateCalls, [{ key: 'GOPATH', value: 'D:\\work\\go' }]);
  assert.equal(elements.get('btn-go-migrate-GOPATH').classList.contains('hidden'), true);
  assert.equal(elements.get('input-go-GOPATH').disabled, false);
});

test('Go Settings All go env inspector filters search/changed-only and escapes untrusted payloads', () => {
  const env = createMockEnvironment();
  const { app, elements } = env;
  const xss = '<img src=x onerror=alert(1)>';

  app.appState.goSettings = {
    dependencySatisfied: true,
    engineEnabled: true,
    activeVersion: { id: 'go-1.24.2-amd64', version: '1.24.2' },
    goEnvPath: `C:\\Users\\${xss}\\go\\env`,
    curated: [],
    entries: [
      { key: 'GOCACHE', value: 'C:\\cache\\go-build', changed: false, readOnly: false },
      { key: 'GOTOOLCHAIN', value: 'local', changed: true, readOnly: false },
      { key: `CUSTOM_${xss}`, value: xss, changed: true, readOnly: false, overrideScope: 'session', overrideValue: xss }
    ]
  };
  app.appState.goAllEnvExpanded = true;

  app.renderGoAllEnvInspector();
  assert.equal(elements.get('go-all-env-panel').classList.contains('hidden'), false);
  assert.equal(elements.get('go-all-env-count').textContent, '3');
  const htmlAll = elements.get('go-all-env-list').children.map((c) => c.innerHTML).join('\n');
  assert.equal(htmlAll.includes('<img'), false, 'inspector must escape keys and values');
  assert.match(htmlAll, /&lt;img src=x onerror=alert\(1\)&gt;/);

  // Changed-only + search filter
  elements.get('go-env-changed-only').checked = true;
  elements.get('go-env-search').value = 'toolchain';
  app.renderGoAllEnvInspector();
  assert.equal(elements.get('go-all-env-list').children.length, 1);
  assert.match(elements.get('go-all-env-list').children[0].innerHTML, /GOTOOLCHAIN/);
});

test('Go Tools supports degraded offline mode: shows alert, disables online actions/chips, preserves PATH toggle, Open Folder, and Remove', async () => {
  const toggleCalls = [];
  const removeCalls = [];
  const degradedSnap = {
    dependencySatisfied: false,
    dependencyMessage: 'Go engine is disabled on workstation.',
    engineEnabled: false,
    activeVersion: null,
    goBinDir: 'C:\\Users\\dev\\fallback\\bin',
    isBinInPath: false,
    toolsCount: 1,
    staleCount: 0,
    outdatedCount: 0,
    tools: [
      {
        name: 'dlv',
        binaryName: 'dlv.exe',
        path: 'C:\\Users\\dev\\fallback\\bin\\dlv.exe',
        packagePath: 'github.com/go-delve/delve/cmd/dlv',
        version: 'v1.24.0',
        goVersion: 'go1.23.6',
        isGoBinary: true,
        isLocalBuild: false,
        isStaleToolchain: false,
        canUpdate: true,
        canRebuild: true,
        sizeBytes: 12 * 1024 * 1024,
        modTime: '2026-12-10 10:00'
      }
    ]
  };

  const env = createMockEnvironment({
    apiOverrides: {
      goGetTools: async () => degradedSnap,
      goToggleBinPath: async (payload) => {
        toggleCalls.push(payload);
        return Boolean(payload && payload.enable);
      },
      goRemoveTool: async (payload) => {
        removeCalls.push(payload);
        return {
          success: true,
          action: 'remove',
          succeeded: [payload.name],
          failed: [],
          skipped: [],
          snapshot: Object.assign({}, degradedSnap, { toolsCount: 0, tools: [] })
        };
      }
    }
  });
  const { app, elements, goToolChips } = env;

  await app.loadGoTools();

  assert.equal(elements.get('go-tools-dependency-alert').classList.contains('hidden'), false);
  assert.equal(elements.get('go-tools-dependency-desc').textContent, 'Go engine is disabled on workstation.');
  assert.equal(elements.get('go-tools-bin-dir').textContent, 'C:\\Users\\dev\\fallback\\bin');
  assert.equal(elements.get('go-tools-active-go').textContent, 'Inactive / Disabled');
  assert.equal(elements.get('btn-go-tools-check-updates').disabled, true);
  assert.equal(elements.get('input-go-tool-pkg').disabled, true);
  assert.equal(elements.get('btn-go-tool-install').disabled, true);
  assert.equal(elements.get('btn-go-tools-update-all').disabled, true);
  assert.equal(elements.get('btn-go-tools-rebuild-stale').disabled, true);
  assert.equal(goToolChips.every((c) => c.disabled === true), true);

  // Offline capabilities remain enabled
  assert.equal(elements.get('btn-go-tools-open-bin').disabled, false);
  assert.equal(elements.get('btn-go-tools-toggle-path').disabled, false);
  app.openGoToolsBinFolder();
  assert.deepEqual(env.getOpenFolderCalls(), ['C:\\Users\\dev\\fallback\\bin']);

  await app.handleGoToggleBinPath();
  assert.deepEqual(toggleCalls, [{ enable: true }]);
  assert.equal(elements.get('go-tools-bin-path-badge').textContent, 'In User PATH');
  assert.equal(elements.get('btn-go-tools-toggle-path').textContent, 'Remove from PATH');

  // Offline Remove goes through #modal-confirm and deletes cleanly
  const rmPromise = app.handleGoRemoveTool('dlv.exe');
  assert.equal(elements.get('modal-confirm').classList.contains('hidden'), false);
  assert.match(elements.get('modal-confirm-list').innerHTML, /dlv\.exe/);
  app.resolveConfirmModal(true);
  await rmPromise;
  assert.deepEqual(removeCalls, [{ name: 'dlv.exe' }]);
  assert.equal(elements.get('go-tools-count-total').textContent, '0');
});

test('Go Tools 8 scoped .go-tool-chip buttons fill #input-go-tool-pkg without colliding with Composer #input-pkg-name', () => {
  const env = createMockEnvironment();
  const { app, elements, goToolChips, composerToolChips } = env;

  app.setupEventListeners();
  assert.equal(goToolChips.length, 8);

  const goInput = elements.get('input-go-tool-pkg');
  const compInput = elements.get('input-pkg-name');
  compInput.value = 'phpstan/phpstan';

  // Click each of the 8 Go chips and verify Composer input stays isolated
  goToolChips.forEach((chip) => {
    (chip.listeners.click || []).forEach((fn) => fn());
    assert.equal(goInput.value, chip.dataset.goPkg);
    assert.equal(compInput.value, 'phpstan/phpstan');
  });

  // Verify Composer chip click updates #input-pkg-name without touching #input-go-tool-pkg
  goInput.value = 'mvdan.cc/gofumpt@latest';
  (composerToolChips[0].listeners.click || []).forEach((fn) => fn());
  assert.equal(compInput.value, 'laravel/installer');
  assert.equal(goInput.value, 'mvdan.cc/gofumpt@latest');
});

test('Go Tools renders drift/outdated/local/non-Go cards, filters search, executes Check Updates, Update All, Rebuild Stale, and escapes XSS', async () => {
  const xss = '<img src=x onerror=alert(1)>';
  const rebuildCalls = [];
  const updateCalls = [];
  let checkCalled = 0;

  const initialSnap = {
    dependencySatisfied: true,
    engineEnabled: true,
    activeVersion: { id: 'go-1.24.2-amd64', version: '1.24.2' },
    goBinDir: 'C:\\Users\\dev\\go\\bin',
    isBinInPath: true,
    toolsCount: 4,
    staleCount: 1,
    outdatedCount: 0,
    tools: [
      {
        name: 'dlv',
        binaryName: 'dlv.exe',
        path: 'C:\\Users\\dev\\go\\bin\\dlv.exe',
        packagePath: 'github.com/go-delve/delve/cmd/dlv',
        version: 'v1.23.1',
        goVersion: 'go1.23.6',
        isGoBinary: true,
        isLocalBuild: false,
        isStaleToolchain: true,
        canUpdate: true,
        canRebuild: true,
        sizeBytes: 18 * 1024 * 1024,
        modTime: '2026-12-01 08:00'
      },
      {
        name: 'mycli',
        binaryName: `mycli_${xss}.exe`,
        path: 'C:\\Users\\dev\\go\\bin\\mycli.exe',
        packagePath: xss,
        version: '(devel)',
        goVersion: 'go1.24.2',
        isGoBinary: true,
        isLocalBuild: true,
        isStaleToolchain: false,
        canUpdate: false,
        canRebuild: false,
        sizeBytes: 5 * 1024 * 1024
      },
      {
        name: 'helper',
        binaryName: 'helper.exe',
        path: 'C:\\Users\\dev\\go\\bin\\helper.exe',
        isGoBinary: false,
        isLocalBuild: false,
        isStaleToolchain: false,
        canUpdate: false,
        canRebuild: false,
        sizeBytes: 1024 * 1024
      }
    ]
  };

  const checkedSnap = Object.assign({}, initialSnap, {
    outdatedCount: 1,
    tools: [
      Object.assign({}, initialSnap.tools[0], { isOutdated: true, latestVersion: 'v1.24.2' }),
      initialSnap.tools[1],
      initialSnap.tools[2]
    ]
  });

  const env = createMockEnvironment({
    apiOverrides: {
      goGetTools: async () => initialSnap,
      goCheckToolUpdates: async () => {
        checkCalled++;
        return checkedSnap;
      },
      goRebuildTools: async (payload) => {
        rebuildCalls.push(payload);
        return { success: true, action: 'rebuild', succeeded: ['dlv.exe'], failed: [], skipped: [], snapshot: initialSnap };
      },
      goUpdateTools: async (payload) => {
        updateCalls.push(payload);
        return { success: true, action: 'update', succeeded: ['dlv.exe'], failed: [], skipped: ['mycli.exe', 'helper.exe'], snapshot: initialSnap };
      }
    }
  });
  const { app, elements } = env;

  await app.loadGoTools();
  assert.equal(elements.get('btn-go-tools-rebuild-stale').textContent, 'Rebuild All Stale (1)');
  assert.equal(elements.get('btn-go-tools-rebuild-stale').disabled, false);
  assert.equal(elements.get('btn-go-tools-update-all').disabled, false);

  const listChildren = elements.get('go-tools-list').children;
  assert.equal(listChildren.length, 3);
  assert.match(listChildren[0].innerHTML, /Stale/);
  assert.match(listChildren[0].innerHTML, /btn-go-tool-rebuild/);
  assert.match(listChildren[0].innerHTML, /btn-go-tool-update/);

  // XSS escaped cleanly & Local/Non-Go lack Update/Rebuild
  const mycliHtml = listChildren[1].innerHTML;
  assert.equal(mycliHtml.includes('<img'), false, 'tool row must escape XSS');
  assert.match(mycliHtml, /&lt;img src=x onerror=alert\(1\)&gt;/);
  assert.match(mycliHtml, /Local Build/);
  assert.equal(/btn-go-tool-update|btn-go-tool-rebuild/.test(mycliHtml), false);

  assert.match(listChildren[2].innerHTML, /Non-Go Binary/);
  assert.equal(/btn-go-tool-update|btn-go-tool-rebuild/.test(listChildren[2].innerHTML), false);

  // On-demand Check Updates adds Update: v1.24.2 badge
  await app.handleGoToolsCheckUpdates();
  assert.equal(checkCalled, 1);
  assert.equal(elements.get('go-tools-count-outdated').textContent, '1');
  assert.match(elements.get('go-tools-list').children[0].innerHTML, /Update: v1\.24\.2/);

  // Search filters list
  elements.get('go-tools-search').value = 'delve';
  app.renderGoTools();
  assert.equal(elements.get('go-tools-list').children.length, 1);
  assert.match(elements.get('go-tools-list').children[0].innerHTML, /dlv\.exe/);
  elements.get('go-tools-search').value = '';

  // Batch Rebuild Stale & Update All
  await app.handleGoRebuildTools([], true);
  assert.deepEqual(rebuildCalls, [{ names: [], staleOnly: true }]);

  await app.handleGoUpdateTools([]);
  assert.deepEqual(updateCalls, [{ names: [] }]);
});

test('Go Tools console drawer receives toolId === go-tools logs without leaking into Composer console drawer', () => {
  const env = createMockEnvironment();
  const { app, elements, emitToolLog } = env;

  app.setupProgressListeners();
  app.clearGoToolsConsoleLog();
  elements.get('composer-console-output').textContent = '';

  emitToolLog({ toolId: 'go-tools', text: 'go: downloading mvdan.cc/gofumpt v0.7.0' });
  assert.match(elements.get('go-tools-console-output').textContent, /mvdan\.cc\/gofumpt/);
  assert.equal(elements.get('composer-console-output').textContent, '');

  emitToolLog({ toolId: 'composer', text: '- Installing laravel/installer' });
  assert.match(elements.get('composer-console-output').textContent, /laravel\/installer/);
  assert.equal(elements.get('go-tools-console-output').textContent.includes('laravel/installer'), false);
});

test('INSTALLED sub-tab click and PHP <-> Go sidebar switches use engineGetState without polling getWorkspaceState', async () => {
  let wsCalls = 0;
  const engineGetCalls = [];
  let composerStatusCalls = 0;

  let phpSummary = {
    id: 'php',
    displayName: 'PHP',
    category: 'language',
    capabilities: ['installed', 'download', 'extensions', 'directives', 'env'],
    enabled: true,
    current: { id: 'php-8.3.10-nts-x64', engineId: 'php', version: '8.3.10', type: 'nts', arch: 'x64', isActive: true, path: 'C:\\yawps\\engines\\php\\versions\\php-8.3.10-nts-x64' },
    installedCount: 1,
    pathStatus: { currentLink: 'C:\\yawps\\engines\\php\\current', pathEntry: 'C:\\yawps\\engines\\php\\current', isInUserPath: true, isPrimary: true, activeLocations: [] }
  };
  let goSummary = {
    id: 'go',
    displayName: 'Go',
    category: 'language',
    capabilities: ['installed', 'download', 'go-settings', 'go-tools', 'env'],
    enabled: true,
    current: { id: 'go-1.24.2-amd64', engineId: 'go', version: '1.24.2', type: 'stable', arch: 'amd64', isActive: true, path: 'C:\\yawps\\engines\\go\\versions\\go-1.24.2-amd64' },
    installedCount: 1,
    pathStatus: { currentLink: 'C:\\yawps\\engines\\go\\current', pathEntry: 'C:\\yawps\\engines\\go\\current\\bin', isInUserPath: true, isPrimary: true, activeLocations: [] }
  };

  const multiWs = {
    osInfo: { isSupported: true, osName: 'Windows 11' },
    migrationStatus: { status: 'ok' },
    health: { totalEngines: 2, enabledEngines: 2, activeEngines: 2, totalTools: 1, installedTools: 1, pathWarnings: 0, migrationBlocked: false },
    engines: [phpSummary, goSummary],
    tools: [{ id: 'composer', displayName: 'Composer', installed: true, version: '2.8.5', enabled: true, dependsOnEngine: 'php', dependencySatisfied: true }]
  };

  const env = createMockEnvironment({
    workspaceState: multiWs,
    apiOverrides: {
      getWorkspaceState: async () => {
        wsCalls++;
        return JSON.parse(JSON.stringify(multiWs));
      },
      engineGetState: async (engineId) => {
        engineGetCalls.push(engineId);
        if (engineId === 'go') {
          return {
            summary: Object.assign({}, goSummary),
            installed: goSummary.current ? [goSummary.current] : [],
            currentLink: 'C:\\yawps\\engines\\go\\current'
          };
        }
        return {
          summary: Object.assign({}, phpSummary),
          installed: phpSummary.current ? [phpSummary.current] : [],
          currentLink: 'C:\\yawps\\engines\\php\\current'
        };
      },
      composerGetStatus: async () => {
        composerStatusCalls++;
        return { installed: true, version: '2.8.5', isUpToDate: true, dependencySatisfied: true };
      }
    }
  });
  const { app, elements } = env;

  await app.refreshWorkspaceState();
  assert.equal(wsCalls, 1);
  wsCalls = 0;
  engineGetCalls.length = 0;

  // Clicking INSTALLED on PHP refreshes only PHP without calling getWorkspaceState
  await app.switchEngineSubTab('tab-installed', false);
  assert.equal(wsCalls, 0);
  assert.deepEqual(engineGetCalls, ['php']);

  // Simulate Go becoming disabled/missing PATH and switch sidebar to Go
  goSummary = Object.assign({}, goSummary, {
    enabled: true,
    current: null,
    pathStatus: { currentLink: 'C:\\yawps\\engines\\go\\current', pathEntry: 'C:\\yawps\\engines\\go\\current\\bin', isInUserPath: false, isPrimary: false, activeLocations: [] }
  });
  await app.switchWorkspaceView('engine:go');
  assert.equal(wsCalls, 0, 'switching sidebar to Go must not invoke getWorkspaceState');
  assert.deepEqual(engineGetCalls, ['php', 'go']);
  assert.equal(app.appState.workspace.health.activeEngines, 1);
  assert.equal(app.appState.workspace.health.pathWarnings, 1);
  assert.equal(app.appState.workspace.health.installedTools, 1, 'tool counters preserved during engine refresh');
  assert.equal(app.appState.workspace.health.totalTools, 1);
  assert.match(elements.get('workspace-health-text').textContent, /1\/2 Active Engine.*1\/1 Tool Installed.*1 PATH Warning/);

  // Clicking INSTALLED on Go and switching back to PHP never polls getWorkspaceState or Composer
  await app.switchEngineSubTab('tab-installed', false);
  await app.switchWorkspaceView('engine:php');
  assert.equal(wsCalls, 0);
  assert.equal(composerStatusCalls, 0);
  assert.deepEqual(engineGetCalls, ['php', 'go', 'go', 'php']);
});

test('refreshEngineState falls back to refreshWorkspaceState when workspace is not yet initialized', async () => {
  let wsCalls = 0;
  let engineCalls = 0;
  const env = createMockEnvironment({
    apiOverrides: {
      getWorkspaceState: async () => {
        wsCalls++;
        return {
          osInfo: { isSupported: true, osName: 'Windows 11' },
          migrationStatus: { status: 'ok' },
          health: { totalEngines: 1, enabledEngines: 1, activeEngines: 1, totalTools: 0, installedTools: 0, pathWarnings: 0 },
          engines: [{ id: 'php', displayName: 'PHP', enabled: true, capabilities: ['installed'], current: null, installedCount: 0, pathStatus: { isInUserPath: true, activeLocations: [] } }],
          tools: []
        };
      },
      engineGetState: async () => {
        engineCalls++;
        return { summary: { id: 'php', enabled: true, pathStatus: { isInUserPath: true, activeLocations: [] } }, installed: [] };
      }
    }
  });
  const { app } = env;

  assert.equal(app.appState.workspace, null);
  await app.refreshEngineState('php');
  assert.equal(wsCalls, 1);
  assert.equal(engineCalls, 1);
  assert.ok(app.appState.workspace);
});

test('concurrent refreshWorkspaceState calls coalesce onto a single getWorkspaceState request', async () => {
  let wsCalls = 0;
  let resolveWs;
  const env = createMockEnvironment({
    apiOverrides: {
      getWorkspaceState: () => {
        wsCalls++;
        return new Promise((resolve) => {
          resolveWs = resolve;
        });
      }
    }
  });
  const { app } = env;

  const p1 = app.refreshWorkspaceState();
  const p2 = app.refreshWorkspaceState();
  assert.equal(wsCalls, 1, 'second concurrent call should join in-flight request');

  resolveWs({
    osInfo: { isSupported: true, osName: 'Windows 11' },
    migrationStatus: { status: 'ok' },
    health: { totalEngines: 1, enabledEngines: 1, activeEngines: 1, totalTools: 0, installedTools: 0, pathWarnings: 0 },
    engines: [{ id: 'php', displayName: 'PHP', enabled: true, capabilities: ['installed'], current: null, installedCount: 0, pathStatus: { isInUserPath: true, activeLocations: [] } }],
    tools: []
  });
  await Promise.all([p1, p2]);
  assert.equal(wsCalls, 1);

  // Subsequent call after settlement starts a new fetch cleanly
  const p3 = app.refreshWorkspaceState();
  assert.equal(wsCalls, 2);
  resolveWs({
    osInfo: { isSupported: true, osName: 'Windows 11' },
    migrationStatus: { status: 'ok' },
    health: { totalEngines: 1, enabledEngines: 1, activeEngines: 1, totalTools: 0, installedTools: 0, pathWarnings: 0 },
    engines: [{ id: 'php', displayName: 'PHP', enabled: true, capabilities: ['installed'], current: null, installedCount: 0, pathStatus: { isInUserPath: true, activeLocations: [] } }],
    tools: []
  });
  await p3;
  assert.equal(wsCalls, 2);
});

test('install completion coalesces progress and post-install refreshes without redundant INSTALLED tab reload', async () => {
  let installProgressCb = null;
  let wsCalls = 0;
  const engineStateCalls = [];

  const wsPayload = {
    osInfo: { isSupported: true, osName: 'Windows 11' },
    migrationStatus: { status: 'ok' },
    health: { totalEngines: 1, enabledEngines: 1, activeEngines: 1, totalTools: 1, installedTools: 1, pathWarnings: 0 },
    engines: [{
      id: 'php',
      displayName: 'PHP',
      enabled: true,
      capabilities: ['installed', 'download', 'extensions', 'directives', 'env'],
      current: { id: 'php-8.4.5-nts-x64', engineId: 'php', version: '8.4.5', type: 'nts', arch: 'x64', isActive: true, path: 'C:\\yawps\\engines\\php\\versions\\php-8.4.5-nts-x64' },
      installedCount: 1,
      pathStatus: { currentLink: 'C:\\yawps\\engines\\php\\current', pathEntry: 'C:\\yawps\\engines\\php\\current', isInUserPath: true, isPrimary: true, activeLocations: [] }
    }],
    tools: [{ id: 'composer', displayName: 'Composer', installed: true, version: '2.8.5', enabled: true, dependsOnEngine: 'php', dependencySatisfied: true }]
  };

  const env = createMockEnvironment({
    workspaceState: wsPayload,
    apiOverrides: {
      onInstallProgress: (cb) => {
        installProgressCb = cb;
        return () => { installProgressCb = null; };
      },
      getWorkspaceState: async () => {
        wsCalls++;
        await new Promise((resolve) => setTimeout(resolve, 15));
        return JSON.parse(JSON.stringify(wsPayload));
      },
      engineGetState: async (engineId) => {
        engineStateCalls.push(engineId);
        return {
          summary: wsPayload.engines[0],
          installed: [wsPayload.engines[0].current],
          currentLink: 'C:\\yawps\\engines\\php\\current'
        };
      },
      engineInstall: async () => {
        if (installProgressCb) {
          installProgressCb({ engineId: 'php', stage: 'completed', percent: 100, message: 'Installed' });
        }
        return { targetDir: 'C:\\yawps\\engines\\php\\versions\\php-8.4.5-nts-x64', alreadyInstalled: false };
      }
    }
  });
  const { app, elements } = env;

  app.setupProgressListeners();
  await app.refreshWorkspaceState();
  wsCalls = 0;
  engineStateCalls.length = 0;

  app.appState.activeEngineId = 'php';
  app.appState.remoteReleases = [
    { id: 'php-8.4.5-nts-x64', branch: '8.4', version: '8.4.5', type: 'nts', arch: 'x64', compiler: 'vs17', size: '30 MB', zipName: 'php-8.4.5-nts-Win32-vs17-x64.zip' }
  ];
  app.appState.installed = [];
  app.renderRemoteList();

  const remoteListEl = elements.get('remote-list');
  assert.equal(remoteListEl.children.length, 1);
  const btnInstall = remoteListEl.children[0].querySelector('.btn-install');
  assert.equal(typeof btnInstall.listeners.click?.[0], 'function');

  await btnInstall.listeners.click[0]();

  assert.equal(wsCalls, 1, 'install completion and install-progress should coalesce to 1 getWorkspaceState call');
  assert.deepEqual(engineStateCalls, ['php'], 'skipRefresh transition to tab-installed must not trigger an extra engineGetState call');
  assert.equal(app.appState.activeSubTabByEngine.php, 'tab-installed');
});

test('Node and pkgman workspace views activate with Node sidebar entries and an engine-agnostic top bar', async () => {
  const phpSummary = {
    id: 'php', displayName: 'PHP', category: 'engine', capabilities: ['installed', 'download', 'extensions', 'directives', 'env'],
    enabled: true, current: null, installedCount: 0,
    pathStatus: { currentLink: 'C:\\yawps\\engines\\php\\current', pathEntry: 'C:\\yawps\\engines\\php\\current', isInUserPath: true, activeLocations: [] }
  };
  const nodeSummary = {
    id: 'node', displayName: 'Node.js', category: 'engine', capabilities: ['installed', 'download', 'env'],
    enabled: true,
    current: { id: 'node-v24.11.1-win-x64', engineId: 'node', version: '24.11.1', type: 'lts', arch: 'x64', isActive: true, path: 'C:\\yawps\\engines\\node\\versions\\node-v24.11.1-win-x64' },
    installedCount: 1,
    pathStatus: { currentLink: 'C:\\yawps\\engines\\node\\current', pathEntry: 'C:\\yawps\\engines\\node\\current', isInUserPath: true, activeLocations: [] }
  };
  const ws = {
    osInfo: { osName: 'Windows 11', kernel: '10.0.22631', isSupported: true },
    migrationStatus: { status: 'ok', migratedFromLegacy: false, lockedPath: '', message: '' },
    health: { totalEngines: 2, enabledEngines: 2, activeEngines: 2, totalTools: 2, installedTools: 2, pathWarnings: 0, migrationBlocked: false },
    engines: [phpSummary, nodeSummary],
    tools: [
      { id: 'composer', displayName: 'Composer', installed: true, version: '2.8.5', enabled: true, dependsOnEngine: 'php', dependencySatisfied: true },
      { id: 'pkgman', displayName: 'Node Package Managers', installed: true, version: '10.9.0', enabled: true, dependsOnEngine: 'node', dependencySatisfied: true }
    ]
  };
  const nodeState = { summary: nodeSummary, installed: [nodeSummary.current], currentLink: 'C:\\yawps\\engines\\node\\current' };
  const phpState = { summary: phpSummary, installed: [], currentLink: 'C:\\yawps\\engines\\php\\current' };

  const env = createMockEnvironment({
    workspaceState: ws,
    apiOverrides: {
      engineGetState: async (engineId) => (String(engineId).toLowerCase() === 'node' ? nodeState : phpState),
      engineFetchReleases: async () => [],
      pkgmanGetStatus: async () => ({ dependencySatisfied: true, nodeVersion: '24.11.1', nodeAbi: '137', managers: [] })
    }
  });
  const { app, elements } = env;

  await app.refreshWorkspaceState();

  assert.match(elements.get('sidebar-engines-list').innerHTML, /data-view="engine:node"/);
  assert.match(elements.get('sidebar-tools-list').innerHTML, /data-view="tool:pkgman"/);
  assert.match(elements.get('sidebar-tools-list').innerHTML, /Node Package Managers/);

  await app.switchWorkspaceView('engine:node');
  assert.equal(app.appState.activeView, 'engine:node');
  assert.equal(elements.get('view-engine').classList.contains('active'), true);
  assert.equal(elements.get('view-tool-pkgman').classList.contains('active'), false);

  await app.switchWorkspaceView('tool:pkgman');
  assert.equal(app.appState.activeView, 'tool:pkgman');
  assert.equal(elements.get('view-tool-pkgman').classList.contains('active'), true);
  assert.equal(elements.get('view-engine').classList.contains('active'), false);

  // The global top bar stays engine-agnostic while switching engines/tools.
  assert.equal(elements.get('engine-header-label').textContent, 'NODE.JS ENGINE');
  const root = path.resolve(__dirname, '..');
  const html = fs.readFileSync(path.join(root, 'src/gui/renderer/index.html'), 'utf8');
  const topBarMatch = html.match(/<header class="top-bar">([\s\S]*?)<\/header>/);
  assert.ok(topBarMatch, 'header.top-bar should exist');
  assert.match(topBarMatch[1], /WORKSPACE HEALTH/);
  assert.equal(/engine-quick-switch-select|engine-path-status-pill|engine-enable-toggle/.test(topBarMatch[1]), false);
});

test('Node download filters gate LTS/Current/All, pre-releases, architectures, search, limit, and hide PHP/Go controls', async () => {
  const nodeReleases = [
    { id: 'node-v26.2.0-win-x64', version: '26.2.0', type: 'current', arch: 'x64', branch: '26', zipName: 'node-v26.2.0-win-x64.zip', meta: { lts: '', npm: '11.0.0', modules: '140', date: '2025-06-01', security: 'false' } },
    { id: 'node-v26.3.0-rc.1-win-x64', version: '26.3.0-rc.1', type: 'prerelease', arch: 'x64', branch: '26', zipName: 'node-v26.3.0-rc.1-win-x64.zip', meta: { lts: '', npm: '11.0.0', modules: '140', date: '2025-06-02', security: 'false' } },
    { id: 'node-v24.11.0-win-arm64', version: '24.11.0', type: 'lts', arch: 'arm64', branch: '24', zipName: 'node-v24.11.0-win-arm64.zip', meta: { lts: 'Krypton', npm: '10.9.0', modules: '137', date: '2025-01-01', security: 'false' } }
  ];
  for (let i = 0; i < 35; i++) {
    const version = `24.${i}.0`;
    nodeReleases.push({
      id: `node-v${version}-win-x64`,
      version,
      type: 'lts',
      arch: 'x64',
      branch: '24',
      zipName: `node-v${version}-win-x64.zip`,
      meta: { lts: 'Krypton', npm: '10.9.0', modules: '137', date: '2025-01-01', security: 'false' }
    });
  }

  const nodeSummary = {
    id: 'node', displayName: 'Node.js', category: 'engine', capabilities: ['installed', 'download', 'env'],
    enabled: true, current: null, installedCount: 0,
    pathStatus: { currentLink: 'C:\\yawps\\engines\\node\\current', pathEntry: 'C:\\yawps\\engines\\node\\current', isInUserPath: true, activeLocations: [] }
  };
  const env = createMockEnvironment({
    apiOverrides: {
      engineFetchReleases: async (engineId) => (engineId === 'node' ? nodeReleases : [])
    }
  });
  const { app, elements, subTabButtons } = env;
  app.appState.engineStates.node = { summary: nodeSummary, installed: [], currentLink: 'C:\\yawps\\engines\\node\\current' };
  app.appState.activeEngineId = 'node';
  app.appState.activeView = 'engine:node';
  app.setupEventListeners();

  await app.loadRemoteReleases('node');

  // Defaults: LTS x64, no pre-releases, 30 results.
  assert.equal(elements.get('remote-list').children.length, 30);
  assert.equal(/26\.2\.0/.test(elements.get('remote-list').innerHTML), false, 'Current releases hidden by default');
  assert.equal(/rc\.1/.test(elements.get('remote-list').innerHTML), false, 'pre-releases hidden by default');
  assert.equal(/arm64/.test(elements.get('remote-list').innerHTML), false, 'arm64 hidden while x64 selected');
  assert.equal(elements.get('btn-node-channel-lts').classList.contains('active'), true);
  assert.equal(elements.get('btn-node-channel-current').classList.contains('active'), false);
  assert.equal(elements.get('node-prerelease-toggle').checked, false);
  assert.equal(elements.get('btn-node-arch-x86').classList.contains('hidden'), true, 'x86 hidden when the catalog has no x86 build');
  assert.equal(elements.get('btn-node-arch-arm64').classList.contains('hidden'), false);

  // Current channel -> only non-LTS stable releases.
  elements.get('btn-node-channel-current').listeners.click[0]();
  assert.equal(elements.get('btn-node-channel-current').classList.contains('active'), true);
  assert.match(elements.get('remote-list').innerHTML, /26\.2\.0/);
  assert.equal(/24\.0\.0/.test(elements.get('remote-list').innerHTML), false);

  // All + pre-release -> Current and RC are included.
  elements.get('btn-node-channel-all').listeners.click[0]();
  elements.get('node-prerelease-toggle').checked = true;
  elements.get('node-prerelease-toggle').listeners.change[0]({ target: { checked: true } });
  assert.equal(app.appState.engineFilters.node.prerelease, true);
  assert.match(elements.get('remote-list').innerHTML, /26\.3\.0-rc\.1/);

  // Architecture toggle filters to arm64 where catalog lists it.
  elements.get('btn-node-arch-arm64').listeners.click[0]();
  assert.equal(app.appState.engineFilters.node.arch, 'arm64');
  assert.match(elements.get('remote-list').innerHTML, /24\.11\.0/);
  assert.equal(/26\.2\.0/.test(elements.get('remote-list').innerHTML), false);

  // Search and limit.
  elements.get('btn-node-arch-x64').listeners.click[0]();
  elements.get('node-release-search').value = 'rc';
  elements.get('node-release-search').listeners.input[0]({ target: { value: 'rc' } });
  assert.deepEqual(elements.get('remote-list').children.map((c) => c.innerHTML).filter((html) => /rc\.1/.test(html)).length, 1);

  elements.get('node-release-search').value = '';
  elements.get('node-release-search').listeners.input[0]({ target: { value: '' } });
  elements.get('node-release-limit').listeners.change[0]({ target: { value: '10' } });
  assert.equal(elements.get('remote-list').children.length, 10);

  // Capability gating hides PHP/Go-only panels and filters for Node.
  app.syncEngineChrome('node');
  const capHidden = Object.fromEntries(subTabButtons.map((b) => [b.dataset.cap, b.classList.contains('hidden')]));
  assert.deepEqual(capHidden, {
    installed: false,
    download: false,
    extensions: true,
    directives: true,
    'go-settings': true,
    'go-tools': true,
    env: false
  });
  assert.equal(elements.get('php-download-filters').classList.contains('hidden'), true);
  assert.equal(elements.get('branch-chips').classList.contains('hidden'), true);
  assert.equal(elements.get('go-download-filters').classList.contains('hidden'), true);
  assert.equal(elements.get('node-download-filters').classList.contains('hidden'), false);
});

test('Node Meta badges render escaped LTS/Current/npm/ABI/date/security on installed and remote cards', () => {
  const xss = '<img src=x onerror=alert(1)>';
  const env = createMockEnvironment();
  const { app, elements } = env;

  app.appState.activeEngineId = 'node';
  app.appState.activeView = 'engine:node';
  app.appState.engineEnabled = true;
  app.appState.installed = [
    {
      id: 'node-v24.11.1-win-x64',
      engineId: 'node',
      version: '24.11.1',
      type: 'lts',
      arch: 'x64',
      isActive: true,
      path: 'C:\\yawps\\engines\\node\\versions\\node-v24.11.1-win-x64',
      executablePath: 'C:\\yawps\\engines\\node\\versions\\node-v24.11.1-win-x64\\node.exe',
      meta: { lts: 'Krypton', npm: '10.9.0', modules: '137', date: '2025-01-01', security: 'true' }
    },
    {
      id: 'node-v26.2.0-win-x64',
      engineId: 'node',
      version: '26.2.0',
      type: 'current',
      arch: 'x64',
      isActive: false,
      path: 'C:\\yawps\\engines\\node\\versions\\node-v26.2.0-win-x64',
      meta: { lts: xss, npm: { bad: true }, modules: 140, date: xss, security: true }
    }
  ];

  app.renderInstalledList();
  const installed = elements.get('installed-list').children;
  assert.equal(installed.length, 2);
  const ltsHtml = installed[0].innerHTML;
  assert.match(ltsHtml, /LTS Krypton/);
  assert.match(ltsHtml, /npm 10\.9\.0/);
  assert.match(ltsHtml, /ABI 137/);
  assert.match(ltsHtml, /2025-01-01/);
  assert.match(ltsHtml, /Security/);
  assert.match(ltsHtml, /Executable: <code>.*node\.exe/);
  assert.equal(/php\.ini/.test(ltsHtml), false);
  assert.equal(/Extensions/.test(ltsHtml), false);

  const malformedHtml = installed[1].innerHTML;
  assert.equal(malformedHtml.includes('<img'), false);
  assert.match(malformedHtml, /&lt;img src=x onerror=alert\(1\)&gt;/);
  assert.match(malformedHtml, /ABI 140/);
  assert.match(malformedHtml, /Security/);

  app.appState.engineFilters.node = { channel: 'all', arch: 'x64', search: '', prerelease: true, limit: 0 };
  app.appState.remoteReleases = [
    {
      id: 'node-v24.11.1-win-x64',
      version: '24.11.1',
      type: 'lts',
      arch: 'x64',
      branch: '24',
      zipName: 'node-v24.11.1-win-x64.zip',
      meta: { lts: 'Krypton', npm: '10.9.0', modules: '137', date: '2025-01-01', security: 'false' }
    },
    {
      id: 'node-v26.3.0-rc.1-win-x64',
      version: '26.3.0-rc.1',
      type: 'prerelease',
      arch: 'x64',
      branch: '26',
      zipName: 'node-v26.3.0-rc.1-win-x64.zip',
      meta: { lts: xss, npm: xss, modules: xss, date: xss, security: 'true' }
    }
  ];
  app.renderRemoteList();
  const remote = elements.get('remote-list').children;
  assert.equal(remote.length, 2);
  assert.match(remote[0].innerHTML, /LTS Krypton/);
  assert.equal(remote[1].innerHTML.includes('<img'), false);
  assert.match(remote[1].innerHTML, /&lt;img src=x onerror=alert\(1\)&gt;/);
  assert.match(remote[1].innerHTML, /Pre-release/);
  assert.match(remote[1].innerHTML, /Security/);

  assert.equal(app.typeBadgeClass('lts'), 'badge-lts');
  assert.equal(app.typeBadgeClass('current'), 'badge-nts');
  assert.equal(app.typeBadgeClass('prerelease'), 'badge-prerelease');
});

test('Node Environment tab and CLI cheat sheet show root PATH wiring, node.exe precedence, read-only variables, and manager commands', () => {
  const env = createMockEnvironment();
  const { app, elements } = env;

  app.appState.activeEngineId = 'node';
  app.appState.activeView = 'engine:node';
  app.appState.engineEnabled = true;
  app.appState.osInfo = { osName: 'Windows 11', kernel: '10.0.22631', isSupported: true };
  app.appState.current = {
    id: 'node-v24.11.1-win-x64',
    engineId: 'node',
    version: '24.11.1',
    path: 'C:\\yawps\\engines\\node\\versions\\node-v24.11.1-win-x64'
  };
  app.appState.pathStatus = {
    currentLink: 'C:\\yawps\\engines\\node\\current',
    pathEntry: 'C:\\yawps\\engines\\node\\current',
    isInUserPath: true,
    isPrimary: true,
    activeLocations: [
      'C:\\yawps\\engines\\node\\current\\node.exe',
      'C:\\Program Files\\nodejs\\node.exe'
    ],
    envVars: [
      { name: 'NODE_OPTIONS', value: '--max-old-space-size=4096', isConfigured: true },
      { name: 'NPM_CONFIG_PREFIX', value: 'C:\\npm-global', isConfigured: true }
    ]
  };

  app.syncEngineChrome('node');
  app.renderEnvironmentTab();

  assert.match(elements.get('env-how-desc').innerHTML, /engines\\node\\current/);
  assert.match(elements.get('env-how-desc').innerHTML, /node\.exe/);
  assert.equal(elements.get('env-junction-path').textContent, 'C:\\yawps\\engines\\node\\current');
  assert.equal(elements.get('env-path-entry-item').classList.contains('hidden'), false);
  assert.equal(elements.get('env-path-entry').textContent, 'C:\\yawps\\engines\\node\\current');
  assert.match(elements.get('env-detected-desc').innerHTML, /node\.exe/);

  const pathRows = elements.get('detected-paths-list').children;
  assert.equal(pathRows.length, 2);
  assert.match(pathRows[0].innerHTML, /Managed by YAWPS/);
  assert.match(pathRows[1].innerHTML, /External Node\.js/);

  assert.equal(elements.get('env-vars-card').classList.contains('hidden'), false);
  const envVarsHtml = elements.get('env-vars-list').innerHTML;
  assert.match(envVarsHtml, /NODE_OPTIONS/);
  assert.match(envVarsHtml, /NPM_CONFIG_PREFIX/);
  assert.match(envVarsHtml, /Read-only/);

  const cheatHtml = elements.get('cli-cheat-sheet').innerHTML;
  assert.match(cheatHtml, /yawps node list/);
  assert.match(cheatHtml, /yawps node env fix/);
  assert.match(cheatHtml, /yawps npm status/);
  assert.match(cheatHtml, /yawps pnpm status/);
  assert.match(cheatHtml, /yawps yarn status/);
  assert.match(cheatHtml, /yawps corepack status/);
  assert.match(cheatHtml, /yawps pkgman status/);
  assert.equal(/yawps php list/.test(cheatHtml), false);
});

test('pkgman shell renders status/manager selector/sub-tabs, persists sub-tab across managers, and guards a missing bridge', async () => {
  const status = {
    dependencySatisfied: true,
    dependencyMessage: '',
    nodeVersion: '24.11.1',
    nodeAbi: '137',
    nodeEnabled: true,
    nodeCurrentLink: 'C:\\yawps\\engines\\node\\current',
    managers: [
      {
        id: 'npm', displayName: 'npm', variant: 'npm', available: true, version: '10.9.0', source: 'bundled',
        executablePath: 'C:\\yawps\\engines\\node\\current\\npm.cmd', prefix: 'C:\\Users\\dev\\AppData\\Roaming\\npm',
        globalBinDir: 'C:\\Users\\dev\\AppData\\Roaming\\npm', isGlobalBinInPath: true,
        globalBinPathState: 'yawps-owned', packagesCount: 3, outdatedCount: 0,
        capabilities: { bundledWithNode: true, globalPackages: true, outdatedCheck: true }, notes: []
      },
      {
        id: 'pnpm', displayName: 'pnpm', variant: 'pnpm', available: true, version: '9.12.0', source: 'corepack',
        home: 'C:\\Users\\dev\\pnpm', globalBinDir: 'C:\\Users\\dev\\pnpm\\bin', isGlobalBinInPath: false,
        globalBinPathState: 'absent', packagesCount: 1, outdatedCount: 0,
        capabilities: { bundledWithNode: false, globalPackages: true, outdatedCheck: true }, notes: []
      },
      {
        id: 'yarn', displayName: 'Yarn', variant: 'yarn-modern', available: true, version: '4.5.0', source: 'corepack',
        home: 'C:\\Users\\dev\\yarn', globalBinDir: 'C:\\Users\\dev\\yarn\\bin', isGlobalBinInPath: false,
        globalBinPathState: 'absent', packagesCount: 0, outdatedCount: 0,
        capabilities: { bundledWithNode: false, globalPackages: false, outdatedCheck: false }, notes: []
      }
    ],
    corepack: { available: true, source: 'bundled', version: '0.31.0', managedManagers: [] },
    conflicts: [],
    stalePathEntries: []
  };

  const env = createMockEnvironment({
    apiOverrides: {
      pkgmanGetStatus: async () => status
    }
  });
  const { app, elements } = env;
  app.setupEventListeners();

  await app.switchWorkspaceView('tool:pkgman');

  assert.equal(app.appState.activeView, 'tool:pkgman');
  assert.equal(elements.get('view-tool-pkgman').classList.contains('active'), true);
  assert.equal(elements.get('pkgman-status-title').textContent, 'Node Package Managers');
  assert.match(elements.get('pkgman-node-dependency-badge').textContent, /Node 24\.11\.1.*ABI 137/);
  assert.equal(elements.get('pkgman-active-manager').textContent, 'npm');
  assert.equal(elements.get('pkgman-manager-version').textContent, '10.9.0');
  assert.equal(elements.get('pkgman-manager-source').textContent, 'bundled');
  assert.equal(elements.get('pkgman-manager-prefix').textContent, 'C:\\Users\\dev\\AppData\\Roaming\\npm');
  assert.equal(elements.get('pkgman-manager-bin').textContent, 'C:\\Users\\dev\\AppData\\Roaming\\npm');
  assert.equal(elements.get('pkgman-global-bin-state').textContent, 'In User PATH');
  assert.equal(elements.get('pkgman-manager-btn-npm').classList.contains('active'), true);
  assert.match(elements.get('pkgman-manager-badge-pnpm').textContent, /corepack/);

  // Switch manager -> details update, active badge moves, sub-tab stays Packages.
  await app.setActivePkgmanManager('pnpm');
  assert.equal(app.appState.activePkgmanManager, 'pnpm');
  assert.equal(elements.get('pkgman-manager-version').textContent, '9.12.0');
  assert.equal(elements.get('pkgman-manager-prefix').textContent, 'C:\\Users\\dev\\pnpm');
  assert.equal(elements.get('pkgman-manager-btn-pnpm').classList.contains('active'), true);
  assert.equal(elements.get('pkgman-manager-btn-npm').classList.contains('active'), false);
  assert.equal(elements.get('pkgman-tab-packages').classList.contains('active'), true);
  assert.match(elements.get('pkgman-packages-empty-desc').textContent, /pnpm/);

  // Sub-tab switch persists when switching manager.
  elements.get('pkgman-subtab-settings').listeners.click[0]();
  assert.equal(app.appState.activePkgmanSubTab, 'pkgman-tab-settings');
  assert.equal(elements.get('pkgman-tab-settings').classList.contains('active'), true);

  await app.setActivePkgmanManager('yarn');
  assert.equal(app.appState.activePkgmanManager, 'yarn');
  assert.equal(elements.get('pkgman-manager-version').textContent, '4.5.0');
  assert.equal(app.appState.activePkgmanSubTab, 'pkgman-tab-settings');
  assert.equal(elements.get('pkgman-tab-settings').classList.contains('active'), true);
  assert.equal(elements.get('pkgman-active-manager').textContent, 'Yarn');

  // Missing phase-6 bridge must not crash and renders a pending badge.
  const noBridge = createMockEnvironment();
  noBridge.app.appState.pkgmanStatus = null;
  await noBridge.app.loadPkgmanTab();
  assert.equal(noBridge.elements.get('pkgman-node-dependency-badge').textContent, 'Bridge pending');
  assert.equal(noBridge.elements.get('pkgman-tab-packages').classList.contains('active'), true);
});

test('pkgman npm and pnpm panes separate prefix vs PNPM_HOME/bin/store and surface pnpm guidance', async () => {
  const npmPackages = [
    { name: 'typescript', version: '5.4.0', removable: true, reserved: false, isPreset: true, description: 'TypeScript compiler' }
  ];
  const pnpmPackages = [
    { name: 'eslint', version: '9.0.0', removable: true, reserved: false, isPreset: true, description: 'Linter' }
  ];
  const npmSettings = mockPkgmanSettings({
    managerId: 'npm',
    settingsMode: 'editable',
    curated: [{ key: 'registry', value: 'https://registry.npmjs.org/', scope: 'user', isCurated: true, presets: [] }]
  });
  const pnpmSettings = mockPkgmanSettings({
    managerId: 'pnpm',
    variant: 'pnpm',
    settingsMode: 'shared',
    configPaths: ['C:\\Users\\dev\\AppData\\Local\\pnpm\\config\\rc'],
    curated: [{ key: 'registry', value: 'https://registry.npmjs.org/', scope: 'user', isCurated: true, presets: [] }],
    entries: [{ key: 'store-dir', value: 'C:\\Users\\dev\\pnpm\\store', scope: 'manager', isCurated: false, readOnly: true, presets: [] }]
  });
  const npmManager = mockPkgmanManager({
    id: 'npm',
    displayName: 'npm',
    prefix: 'C:\\Users\\dev\\AppData\\Roaming\\npm',
    globalBinDir: 'C:\\Users\\dev\\AppData\\Roaming\\npm',
    isGlobalBinInPath: true,
    globalBinPathState: 'yawps-owned',
    cacheDir: 'C:\\Users\\dev\\AppData\\Local\\npm-cache',
    packagesCount: 1
  });
  const pnpmManager = mockPkgmanManager({
    id: 'pnpm',
    displayName: 'pnpm',
    variant: 'pnpm',
    version: '9.12.0',
    source: 'corepack',
    home: 'C:\\Users\\dev\\AppData\\Local\\pnpm',
    globalBinDir: 'C:\\Users\\dev\\AppData\\Local\\pnpm\\bin',
    cacheDir: 'C:\\Users\\dev\\AppData\\Local\\pnpm\\store',
    configPaths: ['C:\\Users\\dev\\AppData\\Local\\pnpm\\config\\rc'],
    capabilities: mockPkgmanCaps({
      versionProvisioning: 'corepack',
      cacheKind: 'pnpm-store',
      outdatedCheck: true,
      cacheClean: false,
      cachePrune: true,
      cacheStatus: true
    }),
    packagesCount: 1,
    notes: ['pnpm runtime can manage Node outside YAWPS']
  });
  const status = mockPkgmanStatus([npmManager, pnpmManager]);

  const env = createMockEnvironment({
    apiOverrides: {
      pkgmanGetStatus: async () => status,
      pkgmanGetGlobalPackages: async (managerId) => (managerId === 'pnpm' ? pnpmPackages : npmPackages),
      pkgmanGetSettings: async (managerId) => (managerId === 'pnpm' ? pnpmSettings : npmSettings)
    }
  });
  const { app, elements } = env;

  await app.switchWorkspaceView('tool:pkgman');

  assert.equal(elements.get('pkgman-manager-prefix-label').textContent, 'Prefix:');
  assert.equal(elements.get('pkgman-manager-prefix').textContent, 'C:\\Users\\dev\\AppData\\Roaming\\npm');
  assert.match(elements.get('pkgman-status-sub').textContent, /npm/);
  assert.match(elements.get('pkgman-status-sub').textContent, /Node 24\.11\.1/);
  assert.match(elements.get('pkgman-package-list').innerHTML, /typescript/);
  assert.match(elements.get('pkgman-settings-content').innerHTML, /data-pkgman-setting-key="registry"/);
  assert.equal(elements.get('btn-pkgman-settings-save').classList.contains('hidden'), false);

  await app.setActivePkgmanManager('pnpm');

  assert.equal(elements.get('pkgman-manager-prefix-label').textContent, 'PNPM_HOME:');
  assert.equal(elements.get('pkgman-manager-prefix').textContent, 'C:\\Users\\dev\\AppData\\Local\\pnpm');
  assert.equal(elements.get('pkgman-manager-bin-label').textContent, 'pnpm bin -g:');
  assert.equal(elements.get('pkgman-env-prefix-label').textContent, 'PNPM_HOME:');
  assert.equal(elements.get('pkgman-env-bin-label').textContent, 'pnpm bin -g:');
  assert.equal(elements.get('pkgman-env-bin').textContent, 'C:\\Users\\dev\\AppData\\Local\\pnpm\\bin');
  assert.equal(elements.get('pkgman-env-store-label').textContent, 'pnpm Store:');
  assert.equal(elements.get('pkgman-env-store').textContent, 'C:\\Users\\dev\\AppData\\Local\\pnpm\\store');
  assert.equal(elements.get('pkgman-pnpm-guidance').classList.contains('hidden'), false);
  assert.match(elements.get('pkgman-pnpm-guidance-text').textContent, /build scripts.*blocked/i);
  assert.match(elements.get('pkgman-pnpm-guidance-text').textContent, /pnpm runtime/i);
  assert.equal(elements.get('btn-pkgman-cache-clean').classList.contains('hidden'), true);
  assert.equal(elements.get('btn-pkgman-cache-prune').classList.contains('hidden'), false);
  assert.match(elements.get('pkgman-package-list').innerHTML, /eslint/);
  assert.match(elements.get('pkgman-settings-content').innerHTML, /is-readonly/);
  assert.match(elements.get('pkgman-settings-content').innerHTML, /store-dir/);
});

test('pkgman status RPC failures surface an error badge and toast instead of being swallowed', async () => {
  const origSetTimeout = global.setTimeout;
  const origClearTimeout = global.clearTimeout;
  global.setTimeout = () => 1;
  global.clearTimeout = () => {};

  try {
    const env = createMockEnvironment({
      apiOverrides: {
        pkgmanGetStatus: async () => {
          throw new Error('status exploded');
        }
      }
    });
    await env.app.loadPkgmanTab();
    assert.match(env.elements.get('pkgman-node-dependency-badge').textContent, /Error: status exploded/);
    assert.match(env.elements.get('toast').textContent, /Node Package Managers status failed: status exploded/);
  } finally {
    global.setTimeout = origSetTimeout;
    global.clearTimeout = origClearTimeout;
  }
});

test('pkgman cache actions send status|clean|verify|prune payloads exactly', async () => {
  const origSetTimeout = global.setTimeout;
  const origClearTimeout = global.clearTimeout;
  global.setTimeout = () => 1;
  global.clearTimeout = () => {};

  try {
    const cacheCalls = [];
    const manager = mockPkgmanManager({
      id: 'npm',
      displayName: 'npm',
      capabilities: mockPkgmanCaps({
        cacheClean: true,
        cacheVerify: true,
        cachePrune: true,
        cacheStatus: true
      })
    });
    const status = mockPkgmanStatus([manager]);
    const env = createMockEnvironment({
      apiOverrides: {
        pkgmanGetStatus: async () => status,
        pkgmanGetGlobalPackages: async () => [],
        pkgmanGetSettings: async () => mockPkgmanSettings(),
        pkgmanCleanCache: async (payload) => {
          cacheCalls.push(payload);
          return { managerId: 'npm', action: payload.action, success: true, output: '', succeeded: [], failed: [], skipped: [] };
        }
      }
    });
    const { app } = env;
    await app.switchWorkspaceView('tool:pkgman');

    await app.handlePkgmanCacheAction('clean');
    await app.handlePkgmanCacheAction('verify');
    await app.handlePkgmanCacheAction('prune');
    await app.handlePkgmanCacheAction('status');

    assert.deepEqual(cacheCalls, [
      { managerId: 'npm', action: 'clean' },
      { managerId: 'npm', action: 'verify' },
      { managerId: 'npm', action: 'prune' },
      { managerId: 'npm', action: 'status' }
    ]);
  } finally {
    global.setTimeout = origSetTimeout;
    global.clearTimeout = origClearTimeout;
  }
});

test('pkgman YAWPS-owned PATH toggle disables without a confirmation modal and passes force:false', async () => {
  const origSetTimeout = global.setTimeout;
  const origClearTimeout = global.clearTimeout;
  global.setTimeout = () => 1;
  global.clearTimeout = () => {};

  try {
    const toggleCalls = [];
    const manager = mockPkgmanManager({
      id: 'npm',
      displayName: 'npm',
      globalBinDir: 'C:\\Users\\dev\\AppData\\Roaming\\npm',
      isGlobalBinInPath: true,
      globalBinPathState: 'yawps-owned'
    });
    const status = mockPkgmanStatus([manager]);
    const env = createMockEnvironment({
      apiOverrides: {
        pkgmanGetStatus: async () => status,
        pkgmanGetGlobalPackages: async () => [],
        pkgmanGetSettings: async () => mockPkgmanSettings(),
        pkgmanToggleGlobalBinPath: async (payload) => {
          toggleCalls.push(payload);
          return true;
        }
      }
    });
    const { app, elements } = env;
    await app.switchWorkspaceView('tool:pkgman');
    assert.equal(elements.get('modal-confirm').classList.contains('hidden'), true);

    await app.handlePkgmanToggleGlobalBinPath();
    assert.deepEqual(toggleCalls, [{ managerId: 'npm', enable: false, force: false }]);
    assert.equal(elements.get('modal-confirm').classList.contains('hidden'), true);
  } finally {
    global.setTimeout = origSetTimeout;
    global.clearTimeout = origClearTimeout;
  }
});

test('pkgman Yarn Classic and Modern panes expose correct globals, read-only configs, and project-local guidance', async () => {
  const classicManager = mockPkgmanManager({
    id: 'yarn',
    displayName: 'Yarn',
    variant: 'yarn-classic',
    version: '1.22.22',
    source: 'path',
    home: 'C:\\Users\\dev\\AppData\\Local\\Yarn',
    globalBinDir: 'C:\\Users\\dev\\AppData\\Local\\Yarn\\bin',
    capabilities: mockPkgmanCaps({
      versionProvisioning: 'external',
      cacheKind: 'yarn-classic',
      outdatedCheck: false,
      cacheClean: true,
      cacheStatus: true
    })
  });
  const classicStatus = mockPkgmanStatus([classicManager]);
  const classicSettings = mockPkgmanSettings({
    managerId: 'yarn',
    variant: 'yarn-classic',
    settingsMode: 'readonly',
    configPaths: ['C:\\Users\\dev\\.yarnrc'],
    entries: [{ key: 'registry', value: 'https://registry.yarnpkg.com', scope: 'user', isCurated: false, readOnly: true, presets: [] }]
  });
  let classicInstallCalls = 0;
  const classicEnv = createMockEnvironment({
    apiOverrides: {
      pkgmanGetStatus: async () => classicStatus,
      pkgmanGetGlobalPackages: async () => ([
        { name: 'yarn', version: '1.22.22', reserved: true, removable: false },
        { name: 'typescript', version: '5.4.0', reserved: false, removable: true }
      ]),
      pkgmanGetSettings: async () => classicSettings,
      pkgmanInstallGlobalPackage: async () => {
        classicInstallCalls++;
        return { success: true, managerId: 'yarn', action: 'install', succeeded: [], failed: [], skipped: [] };
      }
    }
  });
  const classicApp = classicEnv.app;
  classicApp.appState.activePkgmanManager = 'yarn';
  await classicApp.loadPkgmanTab(true);

  assert.equal(classicEnv.elements.get('btn-pkgman-repair-all').textContent, 'Reinstall All');
  assert.equal(classicEnv.elements.get('btn-pkgman-check-updates').classList.contains('hidden'), true);
  assert.equal(classicEnv.elements.get('pkgman-outdated-guidance').classList.contains('hidden'), false);
  assert.match(classicEnv.elements.get('pkgman-outdated-text').textContent, /yarn global upgrade/);
  assert.match(classicEnv.elements.get('pkgman-package-list').innerHTML, /Provisioned by Node\/Corepack/);
  assert.equal(classicEnv.elements.get('btn-pkgman-settings-save').classList.contains('hidden'), true);
  assert.match(classicEnv.elements.get('pkgman-settings-content').innerHTML, /Read-only/);

  const modernManager = mockPkgmanManager({
    id: 'yarn',
    displayName: 'Yarn',
    variant: 'yarn-modern',
    version: '4.5.0',
    source: 'corepack',
    home: 'C:\\Users\\dev\\AppData\\Local\\Yarn',
    capabilities: mockPkgmanCaps({
      globalPackages: false,
      projectLocalOnly: true,
      versionProvisioning: 'corepack',
      cacheKind: 'yarn-modern',
      outdatedCheck: false,
      cacheClean: true,
      cacheStatus: true
    })
  });
  const modernStatus = mockPkgmanStatus([modernManager]);
  let modernCleanupCalls = 0;
  const modernSettings = mockPkgmanSettings({
    managerId: 'yarn',
    variant: 'yarn-modern',
    settingsMode: 'readonly',
    configPaths: ['C:\\work\\project\\.yarnrc.yml'],
    entries: [{ key: 'nodeLinker', value: 'node-modules', scope: 'project', isCurated: false, readOnly: true, presets: [] }]
  });
  const modernEnv = createMockEnvironment({
    apiOverrides: {
      pkgmanGetStatus: async () => modernStatus,
      pkgmanGetGlobalPackages: async () => [],
      pkgmanGetSettings: async () => modernSettings,
      pkgmanInstallGlobalPackage: async () => {
        classicInstallCalls++;
        return { success: true, managerId: 'yarn', action: 'install', succeeded: [], failed: [], skipped: [] };
      },
      pkgmanCleanup: async () => {
        modernCleanupCalls++;
        return { managerId: 'yarn', success: true, skipped: [], deletedPaths: [], preservedPathEntries: [] };
      }
    }
  });
  const modernApp = modernEnv.app;
  modernApp.appState.activePkgmanManager = 'yarn';
  await modernApp.loadPkgmanTab(true);

  assert.match(modernEnv.elements.get('pkgman-packages-guidance-text').textContent, /project/i);
  assert.match(modernEnv.elements.get('pkgman-packages-guidance-text').textContent, /yarn dlx/);
  assert.equal(modernEnv.elements.get('pkgman-package-install-card').classList.contains('hidden'), true);
  assert.equal(modernEnv.elements.get('pkgman-packages-toolbar').classList.contains('hidden'), true);
  assert.equal(modernEnv.elements.get('btn-pkgman-repair-all').classList.contains('hidden'), true);
  assert.equal(modernEnv.elements.get('pkgman-yarn-modern-notice').classList.contains('hidden'), false);
  assert.match(modernEnv.elements.get('pkgman-yarn-modern-text').textContent, /packageManager pins affect user shells/);
  assert.match(modernEnv.elements.get('pkgman-yarn-modern-text').textContent, /yarn dlx/);

  modernApp.openPkgmanCleanupModal();
  assert.equal(modernEnv.elements.get('modal-pkgman-cleanup').classList.contains('hidden'), false);
  assert.equal(modernEnv.elements.get('pkgman-cleanup-options').classList.contains('hidden'), true);
  assert.equal(modernEnv.elements.get('btn-pkgman-cleanup-confirm').classList.contains('hidden'), true);
  assert.equal(modernEnv.elements.get('pkgman-cleanup-guidance').classList.contains('hidden'), false);
  await modernApp.confirmPkgmanCleanup();
  assert.equal(modernCleanupCalls, 0, 'Yarn Modern cleanup must be guidance-only');
  assert.equal(modernEnv.elements.get('modal-pkgman-cleanup').classList.contains('hidden'), true);

  modernEnv.elements.get('pkgman-package-input').value = 'typescript';
  await modernApp.handlePkgmanInstall();
  assert.equal(classicInstallCalls, 0, 'Yarn Modern must not call global install');
});

test('pkgman Packages UI supports presets, reserved guards, bulk selection, updates, repair, and multi-select removal', async () => {
  const origSetTimeout = global.setTimeout;
  const origClearTimeout = global.clearTimeout;
  global.setTimeout = () => 1;
  global.clearTimeout = () => {};

  try {
    const basePackages = [
      { name: 'typescript', version: '5.4.0', removable: true, reserved: false, isPreset: true, description: 'TypeScript compiler' },
      { name: 'eslint', version: '9.0.0', removable: true, reserved: false, isPreset: true, description: 'Linter' },
      { name: 'npm', version: '10.9.0', removable: false, reserved: true, description: 'npm manager' }
    ];
    let currentPackages = basePackages;
    const installPayloads = [];
    const updatePayloads = [];
    const rebuildPayloads = [];
    const removePayloads = [];
    let checkCalls = 0;
    const settings = mockPkgmanSettings({ managerId: 'npm' });
    const manager = mockPkgmanManager({
      id: 'npm',
      displayName: 'npm',
      prefix: 'C:\\Users\\dev\\AppData\\Roaming\\npm',
      globalBinDir: 'C:\\Users\\dev\\AppData\\Roaming\\npm',
      capabilities: mockPkgmanCaps({ outdatedCheck: true, cacheClean: true, cacheStatus: true })
    });
    const status = mockPkgmanStatus([manager]);

    const operationResult = (action, succeeded = ['typescript'], skipped = []) => ({
      managerId: 'npm', action, success: true, output: '', succeeded, failed: [], skipped
    });

    const env = createMockEnvironment({
      apiOverrides: {
        pkgmanGetStatus: async () => status,
        pkgmanGetGlobalPackages: async () => currentPackages,
        pkgmanGetSettings: async () => settings,
        pkgmanInstallGlobalPackage: async (payload) => {
          installPayloads.push(payload);
          return operationResult('install', [payload.packageName]);
        },
        pkgmanCheckGlobalPackageUpdates: async () => {
          checkCalls++;
          currentPackages = basePackages.map((pkg) => pkg.name === 'eslint'
            ? Object.assign({}, pkg, { isOutdated: true, latest: '9.1.0' })
            : pkg);
          return currentPackages;
        },
        pkgmanUpdateGlobalPackages: async (payload) => {
          updatePayloads.push(payload);
          return operationResult('update', payload.names.length > 0 ? payload.names : ['typescript']);
        },
        pkgmanRebuildGlobalPackages: async (payload) => {
          rebuildPayloads.push(payload);
          return operationResult('rebuild', payload.names.length > 0 ? payload.names : ['typescript']);
        },
        pkgmanRemoveGlobalPackages: async (payload) => {
          removePayloads.push(payload);
          return operationResult('remove', payload.packageNames, [{ name: 'npm', code: 'reserved-package' }]);
        }
      }
    });
    const { app, elements } = env;
    app.setupEventListeners();
    await app.switchWorkspaceView('tool:pkgman');

    const presetHtml = elements.get('pkgman-preset-chips').innerHTML;
    ['typescript', 'ts-node', 'eslint', 'prettier', 'nodemon', 'serve', 'tsx', 'vitest'].forEach((preset) => {
      assert.match(presetHtml, new RegExp(preset.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')));
    });

    const listHtml = elements.get('pkgman-package-list').innerHTML;
    assert.match(listHtml, /typescript/);
    assert.match(listHtml, /Provisioned by Node\/Corepack/);
    assert.match(listHtml, /data-package="npm"[^>]*disabled/);
    assert.equal(elements.get('btn-pkgman-repair-all').textContent, 'Rebuild All');
    assert.equal(elements.get('btn-pkgman-check-updates').classList.contains('hidden'), false);

    app.selectAllPkgmanPackages(true);
    const selection = app.getPkgmanSelection('npm');
    assert.equal(selection.has('typescript'), true);
    assert.equal(selection.has('eslint'), true);
    assert.equal(selection.has('npm'), false, 'bulk selection must exclude reserved packages');

    elements.get('pkgman-package-input').value = 'eslint';
    await app.handlePkgmanInstall();
    assert.deepEqual(installPayloads[0], { managerId: 'npm', packageName: 'eslint', version: '' });

    const installCountBeforeReserved = installPayloads.length;
    elements.get('pkgman-package-input').value = 'npm@11';
    await app.handlePkgmanInstall();
    assert.equal(installPayloads.length, installCountBeforeReserved, 'reserved names must be rejected');

    await app.handlePkgmanCheckUpdates();
    assert.equal(checkCalls, 1);
    assert.match(elements.get('pkgman-package-list').innerHTML, /Update: 9\.1\.0/);

    await app.handlePkgmanUpdateAll();
    assert.deepEqual(updatePayloads[0], { managerId: 'npm', names: [], all: true });
    await app.handlePkgmanRepairAll();
    assert.deepEqual(rebuildPayloads[0], { managerId: 'npm', names: [] });

    selection.add('npm');
    const removePromise = app.handlePkgmanRemoveSelected();
    assert.equal(elements.get('modal-confirm').classList.contains('hidden'), false);
    app.resolveConfirmModal(true);
    await removePromise;
    assert.deepEqual(removePayloads[0].packageNames.sort(), ['eslint', 'typescript']);
    assert.match(elements.get('pkgman-operation-result').innerHTML, /npm<\/code> - reserved package/);
  } finally {
    global.setTimeout = origSetTimeout;
    global.clearTimeout = origClearTimeout;
  }
});

test('pkgman Settings UI edits npm/shared npmrc, reads manager configs, masks secrets, and never round-trips secrets', async () => {
  const npmSettings = mockPkgmanSettings({
    managerId: 'npm',
    settingsMode: 'editable',
    hasSecrets: true,
    curated: [
      { key: 'registry', value: 'https://registry.npmjs.org/', scope: 'user', isCurated: true, description: 'Registry URL', presets: [] },
      { key: '//registry.npmjs.org/:_authToken', value: 'supersecret-token', maskedValue: '••••', scope: 'user', isCurated: true, isSecret: true, presets: [] }
    ],
    entries: [{ key: 'prefix', value: 'C:\\Users\\dev\\AppData\\Roaming\\npm', scope: 'default', isCurated: false, readOnly: true, presets: [] }]
  });
  const pnpmSettings = mockPkgmanSettings({
    managerId: 'pnpm',
    variant: 'pnpm',
    settingsMode: 'shared',
    configPaths: ['C:\\Users\\dev\\AppData\\Local\\pnpm\\config\\rc'],
    curated: [{ key: 'registry', value: 'https://registry.npmjs.org/', scope: 'user', isCurated: true, hasOverride: true, overrideScope: 'env', presets: [] }],
    entries: [{ key: 'store-dir', value: 'C:\\Users\\dev\\pnpm\\store', scope: 'manager', isCurated: false, readOnly: true, presets: [] }]
  });
  const yarnSettings = mockPkgmanSettings({
    managerId: 'yarn',
    variant: 'yarn-modern',
    settingsMode: 'readonly',
    configPaths: ['C:\\work\\project\\.yarnrc.yml'],
    entries: [{ key: 'nodeLinker', value: 'node-modules', scope: 'project', isCurated: false, readOnly: true, presets: [] }]
  });
  const npmManager = mockPkgmanManager({ id: 'npm', displayName: 'npm' });
  const pnpmManager = mockPkgmanManager({ id: 'pnpm', displayName: 'pnpm', variant: 'pnpm', source: 'corepack' });
  const yarnManager = mockPkgmanManager({
    id: 'yarn', displayName: 'Yarn', variant: 'yarn-modern', source: 'corepack',
    capabilities: mockPkgmanCaps({ globalPackages: false, projectLocalOnly: true, outdatedCheck: false })
  });
  const status = mockPkgmanStatus([npmManager, pnpmManager, yarnManager]);
  const setCalls = [];
  const unsetCalls = [];
  const settingsByManager = { npm: npmSettings, pnpm: pnpmSettings, yarn: yarnSettings };

  const env = createMockEnvironment({
    apiOverrides: {
      pkgmanGetStatus: async () => status,
      pkgmanGetGlobalPackages: async () => [],
      pkgmanGetSettings: async (managerId) => settingsByManager[managerId],
      pkgmanSetSettings: async (payload) => {
        setCalls.push(payload);
        return Object.assign({}, settingsByManager[payload.managerId], {
          curated: (settingsByManager[payload.managerId].curated || []).map((entry) => (
            Object.prototype.hasOwnProperty.call(payload.updates, entry.key)
              ? Object.assign({}, entry, { value: payload.updates[entry.key] })
              : entry
          ))
        });
      },
      pkgmanUnsetSettings: async (payload) => {
        unsetCalls.push(payload);
        return settingsByManager[payload.managerId];
      }
    }
  });
  const { app, elements } = env;
  await app.switchWorkspaceView('tool:pkgman');

  let html = elements.get('pkgman-settings-content').innerHTML;
  assert.match(html, /data-pkgman-setting-key="registry"/);
  assert.match(html, /value="https:\/\/registry\.npmjs\.org\/"/);
  assert.match(html, /data-pkgman-setting-secret="true"/);
  assert.match(html, /••••/);
  assert.equal(html.includes('supersecret-token'), false, 'secret values must not be rendered');
  assert.match(html, /is-readonly/);
  assert.match(html, /Read-only/);
  assert.equal(elements.get('btn-pkgman-settings-save').classList.contains('hidden'), false);

  await app.handlePkgmanSaveSettings({ '//registry.npmjs.org/:_authToken': '••••' });
  assert.equal(setCalls.length, 0, 'masked placeholders must not be sent as real writes');
  assert.match(elements.get('toast').textContent, /Masked secret placeholders cannot be saved/);

  await app.handlePkgmanSaveSettings({ registry: 'https://example.test/' });
  assert.deepEqual(setCalls[0], { managerId: 'npm', updates: { registry: 'https://example.test/' } });

  await app.handlePkgmanResetSettings(['registry']);
  assert.deepEqual(unsetCalls[0], { managerId: 'npm', keys: ['registry'] });

  await app.setActivePkgmanManager('pnpm');
  html = elements.get('pkgman-settings-content').innerHTML;
  assert.match(html, /Override: env/);
  assert.match(html, /store-dir/);
  assert.match(html, /is-readonly/);
  assert.equal(elements.get('btn-pkgman-settings-save').classList.contains('hidden'), false);

  // A stale shared snapshot must not override the active manager's own cached settings.
  app.appState.pkgmanSettings = npmSettings;
  app.renderPkgmanSettings();
  html = elements.get('pkgman-settings-content').innerHTML;
  assert.match(html, /store-dir/);

  await app.setActivePkgmanManager('yarn');
  html = elements.get('pkgman-settings-content').innerHTML;
  assert.match(html, /nodeLinker/);
  assert.match(html, /Read-only/);
  assert.equal(elements.get('btn-pkgman-settings-save').classList.contains('hidden'), true);
});

test('pkgman Corepack card shows provisioned/unavailable states and runs install/enable/disable/set-version actions', async () => {
  const corepackCalls = [];
  const corepackState = {
    available: true,
    version: '0.31.0',
    source: 'bundled',
    corepackHome: 'C:\\Users\\dev\\AppData\\Local\\node\\corepack',
    shimsDir: 'C:\\yawps\\tools\\pkgman\\shims',
    isShimsInPath: false,
    enabled: true,
    managedManagers: [
      { id: 'pnpm', version: '', provisioned: false, available: false, source: 'missing', reason: 'not installed' },
      { id: 'yarn', version: '4.5.0', provisioned: false, available: true, source: 'corepack-disabled', reason: 'YAWPS shims disabled' }
    ],
    notes: []
  };
  const manager = mockPkgmanManager({ id: 'npm', displayName: 'npm' });
  const status = mockPkgmanStatus([manager], { corepack: corepackState });
  let currentStatus = status;
  let statusCalls = 0;
  const env = createMockEnvironment({
    apiOverrides: {
      pkgmanGetStatus: async () => {
        statusCalls++;
        return currentStatus;
      },
      pkgmanGetGlobalPackages: async () => [],
      pkgmanGetSettings: async () => mockPkgmanSettings(),
      pkgmanCorepackAction: async (payload) => {
        corepackCalls.push(payload);
        if (payload.action === 'enable') {
          currentStatus = mockPkgmanStatus([
            mockPkgmanManager({ id: 'npm', displayName: 'npm', source: 'corepack', version: '10.9.0' })
          ], { corepack: corepackState });
        }
        return corepackState;
      }
    }
  });
  const { app, elements } = env;
  await app.switchWorkspaceView('tool:pkgman');
  assert.equal(statusCalls, 1);

  assert.match(elements.get('pkgman-corepack-badge').textContent, /bundled 0\.31\.0/);
  assert.equal(elements.get('pkgman-corepack-home').textContent, 'C:\\Users\\dev\\AppData\\Local\\node\\corepack');
  assert.equal(elements.get('pkgman-corepack-shims').textContent, 'C:\\yawps\\tools\\pkgman\\shims');
  assert.equal(elements.get('pkgman-corepack-shims-path').textContent, 'Not in User PATH');
  const managersHtml = elements.get('pkgman-corepack-managers').innerHTML;
  assert.match(managersHtml, /Unavailable/);
  assert.match(managersHtml, /Not provisioned/);
  assert.match(managersHtml, /corepack-disabled/);
  assert.equal(elements.get('pkgman-corepack-enable-prompt').classList.contains('hidden'), false);

  await app.handlePkgmanCorepackAction('install');
  assert.deepEqual(corepackCalls[0], { action: 'install' });
  assert.equal(elements.get('pkgman-corepack-result').classList.contains('hidden'), false);
  assert.match(elements.get('pkgman-corepack-result').textContent, /Corepack install - completed/);
  assert.equal(statusCalls, 1, 'install should not trigger a status refresh');

  elements.get('pkgman-corepack-manager-select').value = 'pnpm';
  elements.get('pkgman-corepack-version-input').value = '9.12.0';
  await app.handlePkgmanCorepackProvision();
  assert.deepEqual(corepackCalls[1], { action: 'set-version', manager: 'pnpm', version: '9.12.0' });
  assert.deepEqual(corepackCalls[2], { action: 'enable' });
  assert.equal(statusCalls, 3, 'set-version and enable must refresh pkgman status');
  assert.match(elements.get('pkgman-manager-badge-npm').textContent, /corepack/, 'manager source must refresh after Corepack action');

  await app.handlePkgmanCorepackAction('disable');
  assert.deepEqual(corepackCalls[3], { action: 'disable' });
  assert.equal(statusCalls, 4, 'disable must refresh pkgman status');
  await app.handlePkgmanCorepackAction('cache-clean');
  assert.deepEqual(corepackCalls[4], { action: 'cache-clean' });
  assert.equal(statusCalls, 4, 'cache-clean should not trigger a status refresh');
});

test('pkgman drift/conflict banners, ownership-aware PATH toggle, and cleanup modal warnings are wired', async () => {
  const origSetTimeout = global.setTimeout;
  const origClearTimeout = global.clearTimeout;
  global.setTimeout = () => 1;
  global.clearTimeout = () => {};

  try {
    const drift = {
      managerId: 'npm',
      hasDrift: true,
      dismissed: false,
      lastNodeAbi: '127',
      currentNodeAbi: '137',
      lastNodeVersion: '20.10.0',
      currentNodeVersion: '24.11.1',
      affectedPackages: 2,
      message: 'Reinstall native packages for the current Node ABI.'
    };
    const manager = mockPkgmanManager({
      id: 'npm',
      displayName: 'npm',
      globalBinDir: 'C:\\Users\\dev\\AppData\\Roaming\\npm',
      isGlobalBinInPath: true,
      globalBinPathState: 'pre-existing',
      executablePath: 'C:\\Users\\dev\\AppData\\Roaming\\npm\\pnpm.cmd',
      conflictMessage: 'Corepack shim shadows npm-global pnpm.',
      shadowedPaths: ['C:\\Users\\dev\\AppData\\Roaming\\npm\\pnpm.cmd'],
      drift,
      capabilities: mockPkgmanCaps({ outdatedCheck: true })
    });
    const status = mockPkgmanStatus([manager], {
      conflicts: ['Corepack shim shadows npm-global pnpm.'],
      stalePathEntries: ['C:\\old\\npm']
    });
    const toggleCalls = [];
    const cleanupCalls = [];
    const dismissCalls = [];
    let dismissSnapshot = Object.assign({}, manager, { drift: Object.assign({}, drift, { dismissed: true }) });

    const env = createMockEnvironment({
      apiOverrides: {
        pkgmanGetStatus: async () => status,
        pkgmanGetGlobalPackages: async () => [],
        pkgmanGetSettings: async () => mockPkgmanSettings(),
        pkgmanToggleGlobalBinPath: async (payload) => {
          toggleCalls.push(payload);
          return true;
        },
        pkgmanDismissDrift: async (managerId) => {
          dismissCalls.push(managerId);
          return dismissSnapshot;
        },
        pkgmanCleanup: async (payload) => {
          cleanupCalls.push(payload);
          return {
            managerId: payload.managerId,
            success: true,
            pathRemoved: true,
            stalePathRemoved: false,
            preservedPathEntries: ['C:\\Program Files\\nodejs'],
            cacheCleaned: payload.cleanCache,
            packagesPurged: payload.purgePackages,
            corepackShimsRemoved: !payload.keepCorepackShims,
            skipped: [{ name: 'npm', code: 'reserved-package' }],
            deletedPaths: [],
            message: 'Cleanup complete with preserved entries.'
          };
        }
      }
    });
    const { app, elements } = env;
    await app.switchWorkspaceView('tool:pkgman');

    assert.equal(elements.get('pkgman-drift-banner').classList.contains('hidden'), false);
    assert.match(elements.get('pkgman-drift-text').textContent, /ABI drift/);
    assert.match(elements.get('pkgman-drift-text').textContent, /20\.10\.0.*24\.11\.1/);
    assert.equal(elements.get('btn-pkgman-drift-repair').textContent, 'Rebuild All');
    assert.equal(elements.get('btn-pkgman-drift-update').classList.contains('hidden'), false);
    assert.equal(elements.get('pkgman-conflict-banner').classList.contains('hidden'), false);
    assert.match(elements.get('pkgman-conflict-text').textContent, /Resolved executable:/);
    assert.match(elements.get('pkgman-conflict-text').textContent, /Shadowed paths:/);
    assert.match(elements.get('pkgman-conflict-text').textContent, /will not remove either installation/);
    assert.equal(elements.get('pkgman-stale-path-warning').classList.contains('hidden'), false);
    assert.match(elements.get('pkgman-stale-path-text').textContent, /C:\\old\\npm/);

    const togglePromise = app.handlePkgmanToggleGlobalBinPath();
    assert.equal(elements.get('modal-confirm').classList.contains('hidden'), false);
    app.resolveConfirmModal(true);
    await togglePromise;
    assert.deepEqual(toggleCalls[0], { managerId: 'npm', enable: false, force: true });

    app.openPkgmanCleanupModal();
    assert.equal(elements.get('modal-pkgman-cleanup').classList.contains('hidden'), false);
    assert.equal(elements.get('pkgman-cleanup-options').classList.contains('hidden'), false);
    assert.equal(elements.get('btn-pkgman-cleanup-confirm').classList.contains('hidden'), false);
    assert.equal(elements.get('chk-pkgman-keep-path').checked, false);
    assert.equal(elements.get('chk-pkgman-keep-shims').checked, false);
    elements.get('chk-pkgman-keep-shims').checked = true;
    elements.get('chk-pkgman-clean-cache').checked = true;

    await app.confirmPkgmanCleanup();
    assert.deepEqual(cleanupCalls[0], {
      managerId: 'npm',
      keepPath: false,
      cleanCache: true,
      purgePackages: false,
      keepCorepackShims: true
    });
    const cleanupHtml = elements.get('pkgman-cleanup-result').innerHTML;
    assert.match(cleanupHtml, /preserved pre-existing PATH entry: C:\\Program Files\\nodejs/);
    assert.match(cleanupHtml, /reserved package/);

    await app.handlePkgmanDismissDrift();
    assert.deepEqual(dismissCalls, ['npm']);
    assert.equal(elements.get('pkgman-drift-banner').classList.contains('hidden'), true);
  } finally {
    global.setTimeout = origSetTimeout;
    global.clearTimeout = origClearTimeout;
  }
});

test('pkgman console isolates npm/pnpm/yarn/corepack tool logs from Composer and Go Tools consoles', async () => {
  const env = createMockEnvironment();
  const { app, elements, emitToolLog } = env;
  app.setupProgressListeners();
  app.appState.activePkgmanManager = 'npm';
  elements.get('pkgman-console-output').textContent = '';
  elements.get('composer-console-output').textContent = '';
  elements.get('go-tools-console-output').textContent = '';

  emitToolLog({ toolId: 'npm', text: 'npm npm install -g typescript' });
  emitToolLog({ toolId: 'pnpm', text: 'pnpm add -g eslint' });
  emitToolLog({ toolId: 'yarn', text: 'yarn global add prettier' });
  emitToolLog({ toolId: 'corepack', text: 'corepack enable' });
  emitToolLog({ toolId: 'composer', text: 'composer global require laravel/installer' });
  emitToolLog({ toolId: 'go-tools', text: 'go install golang.org/x/tools/gopls' });

  let pkgmanOutput = elements.get('pkgman-console-output').textContent;
  assert.match(pkgmanOutput, /npm install -g typescript/);
  assert.match(pkgmanOutput, /corepack enable/);
  assert.equal(/pnpm add -g eslint/.test(pkgmanOutput), false, 'inactive manager logs must not leak');
  assert.equal(/yarn global add prettier/.test(pkgmanOutput), false, 'inactive Yarn logs must not leak');
  assert.equal(/composer global require/.test(pkgmanOutput), false);
  assert.match(elements.get('composer-console-output').textContent, /composer global require/);
  assert.match(elements.get('go-tools-console-output').textContent, /gopls/);

  await app.setActivePkgmanManager('pnpm');
  pkgmanOutput = elements.get('pkgman-console-output').textContent;
  assert.match(pkgmanOutput, /pnpm add -g eslint/);
  assert.match(pkgmanOutput, /corepack enable/);
  assert.equal(/npm install -g typescript/.test(pkgmanOutput), false, 'previous manager logs must not leak after switching');
  assert.equal(/yarn global add prettier/.test(pkgmanOutput), false, 'inactive Yarn logs must not leak');

  await app.setActivePkgmanManager('yarn');
  pkgmanOutput = elements.get('pkgman-console-output').textContent;
  assert.match(pkgmanOutput, /yarn global add prettier/);
  assert.match(pkgmanOutput, /corepack enable/);
  assert.equal(/npm install -g typescript/.test(pkgmanOutput), false);
  assert.equal(/pnpm add -g eslint/.test(pkgmanOutput), false);
});

test('bridge exposes all 15 pkgman methods mapped to exact Go RPC names and argument shapes', async () => {
  const bridgeSource = fs.readFileSync(path.join(__dirname, '..', 'src/gui/renderer/bridge.js'), 'utf8');
  const appMethods = {};
  const calls = [];
  const fakeWindow = { go: { main: { App: appMethods } } };
  new Function('window', bridgeSource)(fakeWindow);
  const api = fakeWindow.api;

  const cases = [
    ['pkgmanGetStatus', [], 'PkgmanGetStatus', []],
    ['pkgmanGetSettings', ['npm'], 'PkgmanGetSettings', ['npm']],
    ['pkgmanSetSettings', [{ managerId: 'npm', updates: { registry: 'x' } }], 'PkgmanSetSettings', [{ managerId: 'npm', updates: { registry: 'x' } }]],
    ['pkgmanUnsetSettings', [{ managerId: 'npm', keys: ['registry'] }], 'PkgmanUnsetSettings', [{ managerId: 'npm', keys: ['registry'] }]],
    ['pkgmanGetGlobalPackages', ['npm'], 'PkgmanGetGlobalPackages', ['npm']],
    ['pkgmanCheckGlobalPackageUpdates', ['npm'], 'PkgmanCheckGlobalPackageUpdates', ['npm']],
    ['pkgmanInstallGlobalPackage', [{ managerId: 'npm', packageName: 'typescript' }], 'PkgmanInstallGlobalPackage', [{ managerId: 'npm', packageName: 'typescript' }]],
    ['pkgmanUpdateGlobalPackages', [{ managerId: 'npm', names: [], all: true }], 'PkgmanUpdateGlobalPackages', [{ managerId: 'npm', names: [], all: true }]],
    ['pkgmanRebuildGlobalPackages', [{ managerId: 'npm', names: [] }], 'PkgmanRebuildGlobalPackages', [{ managerId: 'npm', names: [] }]],
    ['pkgmanRemoveGlobalPackages', [{ managerId: 'npm', packageNames: ['typescript'] }], 'PkgmanRemoveGlobalPackages', [{ managerId: 'npm', packageNames: ['typescript'] }]],
    ['pkgmanToggleGlobalBinPath', [{ managerId: 'npm', enable: true, force: false }], 'PkgmanToggleGlobalBinPath', [{ managerId: 'npm', enable: true, force: false }]],
    ['pkgmanCleanCache', [{ managerId: 'npm', action: 'clean' }], 'PkgmanCleanCache', [{ managerId: 'npm', action: 'clean' }]],
    ['pkgmanDismissDrift', ['npm'], 'PkgmanDismissDrift', ['npm']],
    ['pkgmanCleanup', [{ managerId: 'npm', keepPath: false }], 'PkgmanCleanup', [{ managerId: 'npm', keepPath: false }]],
    ['pkgmanCorepackAction', [{ action: 'enable' }], 'PkgmanCorepackAction', [{ action: 'enable' }]]
  ];

  for (const [bridgeMethod, args, rpcName] of cases) {
    assert.equal(typeof api[bridgeMethod], 'function', `${bridgeMethod} should be exposed`);
    appMethods[rpcName] = async (...received) => {
      calls.push({ rpcName, received });
      return rpcName;
    };
  }

  for (const [bridgeMethod, args, rpcName, expectedArgs] of cases) {
    const result = await api[bridgeMethod](...args);
    assert.equal(result, rpcName);
    const call = calls.find((entry) => entry.rpcName === rpcName);
    assert.ok(call, `${rpcName} should be called`);
    assert.deepEqual(call.received, expectedArgs);
  }
});

test('pkgman skip codes render standard code labels', () => {
  const { app } = createMockEnvironment();
  const expected = {
    'reserved-package': 'reserved package',
    'manager-not-installed': 'manager not installed',
    'unsupported-by-manager': 'unsupported by manager',
    'dependency-unsatisfied': 'Node dependency unsatisfied',
    'not-removable': 'not removable',
    unknown: 'unknown'
  };
  for (const [code, label] of Object.entries(expected)) {
    assert.equal(app.pkgmanSkipLabel(code), label);
  }
  assert.equal(app.pkgmanSkipLabel('future-code'), 'future-code');
});

test('wails binding drift guard keeps pkgman RPCs, bridge mappings, and generated models in sync', () => {
  const root = path.resolve(__dirname, '..');
  const appJs = fs.readFileSync(path.join(root, 'src/gui/renderer/wailsjs/go/main/App.js'), 'utf8');
  const appDts = fs.readFileSync(path.join(root, 'src/gui/renderer/wailsjs/go/main/App.d.ts'), 'utf8');
  const modelsTs = fs.readFileSync(path.join(root, 'src/gui/renderer/wailsjs/go/models.ts'), 'utf8');
  const bridgeJs = fs.readFileSync(path.join(root, 'src/gui/renderer/bridge.js'), 'utf8');
  const appGo = fs.readdirSync(root)
    .filter((name) => /^app.*\.go$/.test(name) && !name.endsWith('_test.go'))
    .map((name) => fs.readFileSync(path.join(root, name), 'utf8'))
    .join('\n');

  const rpcNames = Array.from(appGo.matchAll(/func \(a \*App\) (Pkgman[A-Za-z0-9_]+)\(/g))
    .map((match) => match[1])
    .sort();
  assert.equal(rpcNames.length, 15, `expected 15 App Pkgman RPCs, found ${rpcNames.length}`);
  const expectedBridgeMethods = rpcNames.map((name) => `${name.charAt(0).toLowerCase()}${name.slice(1)}`).sort();
  const bridgeMethods = Array.from(bridgeJs.matchAll(/^\s*(pkgman[A-Za-z0-9]+):/gm))
    .map((match) => match[1])
    .sort();
  assert.deepEqual(bridgeMethods, expectedBridgeMethods, 'bridge pkgman methods must match App RPCs exactly');

  const exportedNames = (source) => Array.from(source.matchAll(/export function ([A-Za-z0-9_]+)\(/g)).map((match) => match[1]).sort();
  const dtsPkgman = exportedNames(appDts).filter((name) => name.startsWith('Pkgman'));
  const jsPkgman = exportedNames(appJs).filter((name) => name.startsWith('Pkgman'));
  assert.deepEqual(dtsPkgman, rpcNames, 'App.d.ts Pkgman methods must match App RPCs exactly');
  assert.deepEqual(jsPkgman, rpcNames, 'App.js Pkgman methods must match App RPCs exactly');
  assert.deepEqual(exportedNames(appDts), exportedNames(appJs), 'App.d.ts and App.js exported functions must match');
  assert.equal(/\bNpm[A-Z][A-Za-z]*/.test(appDts + appJs + modelsTs), false, 'no npm-only generated declarations expected');

  assert.match(modelsTs, /export class ReleaseInfo\s*\{[^}]*meta\?: Record<string, string>;/, 'runtime.ReleaseInfo.meta should be generated');
  assert.match(modelsTs, /export class VersionInfo\s*\{[^}]*meta\?: Record<string, string>;/, 'runtime.VersionInfo.meta should be generated');
  assert.match(modelsTs, /globalBinPathState: string;/, 'globalBinPathState should be generated');
  assert.match(modelsTs, /warnings: string\[\];/, 'CleanupResult warnings should be generated');
  assert.match(modelsTs, /provisioned: boolean;/, 'CorepackManagedManager.provisioned should be generated');
  assert.match(modelsTs, /drift\?: PackageManagerDriftInfo;/, 'nullable manager drift should be generated');
  assert.match(modelsTs, /snapshot\?: PackageManagerStatus;/, 'nullable operation snapshot should be generated');
  assert.match(modelsTs, /export class PackageManagerSkip/, 'PackageManagerSkip should be generated');

  const packageJSON = JSON.parse(fs.readFileSync(path.join(root, 'package.json'), 'utf8'));
  const allDeps = Object.assign(
    {},
    packageJSON.dependencies,
    packageJSON.devDependencies,
    packageJSON.peerDependencies,
    packageJSON.optionalDependencies
  );
  assert.equal(Object.prototype.hasOwnProperty.call(allDeps, 'typescript'), false, 'no TypeScript dependency should be added');
});

test('dart and flutter sidebar, capability-gated tabs, installed cards, and cheat sheets render cleanly', async () => {
  const dartSummary = {
    id: 'dart',
    displayName: 'Dart',
    category: 'language',
    enabled: true,
    capabilities: ['installed', 'download', 'env'],
    installedCount: 1,
    current: { id: 'dart-3.11.2-x64', engineId: 'dart', version: '3.11.2', type: 'stable', arch: 'x64', isActive: true, path: 'C:\\Users\\dev\\.yawps\\engines\\dart\\versions\\dart-3.11.2-x64', executablePath: 'C:\\Users\\dev\\.yawps\\engines\\dart\\versions\\dart-3.11.2-x64\\bin\\dart.exe' },
    pathStatus: {
      currentLink: 'C:\\Users\\dev\\.yawps\\engines\\dart\\current',
      pathEntry: 'C:\\Users\\dev\\.yawps\\engines\\dart\\current\\bin',
      isInUserPath: true,
      isPrimary: false,
      activeLocations: [
        'C:\\Users\\dev\\.yawps\\engines\\flutter\\current\\bin\\dart.bat',
        'C:\\Users\\dev\\.yawps\\engines\\dart\\current\\bin\\dart.exe'
      ],
      envVars: [{ name: 'PUB_CACHE', value: 'C:\\Users\\dev\\AppData\\Local\\Pub\\Cache', isConfigured: false }]
    }
  };
  const flutterSummary = {
    id: 'flutter',
    displayName: 'Flutter',
    category: 'language',
    enabled: true,
    capabilities: ['installed', 'download', 'env'],
    installedCount: 1,
    current: {
      id: 'flutter-3.50.0-stable',
      engineId: 'flutter',
      version: '3.50.0',
      type: 'stable',
      arch: 'x64',
      isActive: true,
      path: 'C:\\Users\\dev\\.yawps\\engines\\flutter\\versions\\flutter-3.50.0-stable',
      executablePath: 'C:\\Users\\dev\\.yawps\\engines\\flutter\\versions\\flutter-3.50.0-stable\\bin\\flutter.bat',
      meta: { channel: 'stable', dart_sdk_version: '3.11.2', release_date: '2026-06-01T00:00:00Z' }
    },
    pathStatus: {
      currentLink: 'C:\\Users\\dev\\.yawps\\engines\\flutter\\current',
      pathEntry: 'C:\\Users\\dev\\.yawps\\engines\\flutter\\current\\bin',
      isInUserPath: true,
      isPrimary: true,
      activeLocations: ['C:\\Users\\dev\\.yawps\\engines\\flutter\\current\\bin\\flutter.bat'],
      envVars: [
        { name: 'FLUTTER_ROOT', value: 'C:\\src\\flutter', isConfigured: true },
        { name: 'PUB_CACHE', value: 'D:\\PubCache', isConfigured: true },
        { name: 'GIT_PATH', value: 'Not found in PATH', isConfigured: false }
      ]
    }
  };
  const customWorkspace = {
    baseDir: 'C:\\Users\\dev\\.yawps',
    osInfo: { isWindows: true, isSupported: true, osName: 'Windows 11', kernel: '10.0.22631' },
    migrationStatus: { status: 'ok' },
    health: { totalEngines: 5, enabledEngines: 5, activeEngines: 2, totalTools: 2, installedTools: 0, pathWarnings: 1 },
    engines: [
      { id: 'php', displayName: 'PHP', category: 'language', enabled: true, capabilities: ['installed', 'download', 'extensions', 'directives', 'env'], installedCount: 0, pathStatus: { isInUserPath: true, activeLocations: [] } },
      { id: 'go', displayName: 'Go', category: 'language', enabled: true, capabilities: ['installed', 'download', 'go-settings', 'go-tools', 'env'], installedCount: 0, pathStatus: { isInUserPath: true, activeLocations: [] } },
      { id: 'node', displayName: 'Node.js', category: 'language', enabled: true, capabilities: ['installed', 'download', 'env'], installedCount: 0, pathStatus: { isInUserPath: true, activeLocations: [] } },
      dartSummary,
      flutterSummary
    ],
    tools: []
  };

  const { app, elements } = createMockEnvironment({
    workspaceState: customWorkspace,
    apiOverrides: {
      getWorkspaceState: async () => JSON.parse(JSON.stringify(customWorkspace)),
      engineGetState: async (engineId = 'php') => {
        if (engineId === 'dart') {
          return {
            summary: dartSummary,
            installed: [dartSummary.current],
            currentLink: dartSummary.pathStatus.currentLink
          };
        }
        if (engineId === 'flutter') {
          return {
            summary: flutterSummary,
            installed: [{
              id: 'flutter-3.50.0-stable', engineId: 'flutter', version: '3.50.0', type: 'stable', arch: 'x64', isActive: true,
              path: 'C:\\flutter', executablePath: 'C:\\flutter\\bin\\flutter.bat',
              meta: { channel: 'stable', dart_sdk_version: '<script>3.11.2</script>', release_date: '2026-06-01T00:00:00Z' }
            }],
            currentLink: flutterSummary.pathStatus.currentLink
          };
        }
        return {
          summary: customWorkspace.engines.find((e) => e.id === engineId) || customWorkspace.engines[0],
          installed: [],
          currentLink: ''
        };
      },
      engineFetchReleases: async (engineId = 'php') => {
        if (engineId === 'dart') {
          return [
            { id: 'dart-3.11.2-x64', branch: '3.11', version: '3.11.2', type: 'stable', arch: 'x64', zipName: 'dartsdk-windows-x64-release.zip' },
            { id: 'dart-3.12.0-113.1.beta-arm64', branch: '3.12', version: '3.12.0-113.1.beta', type: 'beta', arch: 'arm64', zipName: 'dartsdk-windows-arm64-release.zip' }
          ];
        }
        if (engineId === 'flutter') {
          return [
            { id: 'flutter-3.50.0-stable', branch: '3.50', version: '3.50.0', type: 'stable', arch: 'x64', zipName: 'flutter_windows_3.50.0-stable.zip', meta: { channel: 'stable', dart_sdk_version: '3.11.2', release_date: '2026-06-01T00:00:00Z' } },
            { id: 'flutter-3.51.0-0.1.pre-beta', branch: '3.51', version: '3.51.0-0.1.pre', type: 'beta', arch: 'x64', zipName: 'flutter_windows_3.51.0-0.1.pre-beta.zip', meta: { channel: 'beta', dart_sdk_version: '3.12.0-113.1.beta', release_date: '2026-06-05T00:00:00Z' } }
          ];
        }
        return [];
      }
    }
  });

  await app.refreshWorkspaceState();
  const sidebarHtml = elements.get('sidebar-engines-list').innerHTML;
  assert.match(sidebarHtml, /data-view="engine:dart"/);
  assert.match(sidebarHtml, /data-view="engine:flutter"/);

  // Switch to Dart view & Environment tab: verify Dart filter visibility, PUB_CACHE, and dart.bat shadowing
  await app.switchWorkspaceView('engine:dart');
  assert.equal(elements.get('dart-download-filters').classList.contains('hidden'), false);
  assert.equal(elements.get('flutter-download-filters').classList.contains('hidden'), true);
  assert.match(elements.get('installed-list').innerHTML, /dart\.exe/);
  assert.doesNotMatch(elements.get('installed-list').innerHTML, /php\.ini/);

  await app.switchEngineSubTab('tab-download', true);
  assert.match(elements.get('remote-list').innerHTML, /Dart 3\.11\.2/);
  assert.doesNotMatch(elements.get('remote-list').innerHTML, /beta/);

  await app.switchEngineSubTab('tab-env', true);
  assert.match(elements.get('env-vars-list').innerHTML, /PUB_CACHE/);
  assert.match(elements.get('env-vars-list').innerHTML, /Read-only \(Default\)/);
  assert.match(elements.get('detected-paths-list').innerHTML, /External Dart \(Flutter dart\.bat\)/);
  assert.match(elements.get('cli-cheat-sheet').innerHTML, /yawps dart install 3\.11/);

  // Switch to Flutter view: verify bundled Dart escaping, FLUTTER_ROOT warning, GIT_PATH notice, and Beta filter
  await app.switchWorkspaceView('engine:flutter');
  assert.equal(elements.get('flutter-download-filters').classList.contains('hidden'), false);
  const flInstalledHtml = elements.get('installed-list').innerHTML;
  assert.match(flInstalledHtml, /flutter\.bat/);
  assert.match(flInstalledHtml, /&lt;script&gt;3\.11\.2&lt;\/script&gt;/);
  assert.doesNotMatch(flInstalledHtml, /<script>3\.11\.2<\/script>/);

  await app.switchEngineSubTab('tab-download', true);
  assert.match(elements.get('remote-list').innerHTML, /Dart 3\.11\.2/);
  app.appState.engineFilters.flutter.channel = 'all';
  app.renderRemoteList();
  assert.match(elements.get('remote-list').innerHTML, /3\.51\.0-0\.1\.pre/);

  await app.switchEngineSubTab('tab-env', true);
  const flEnvHtml = elements.get('env-vars-list').innerHTML;
  assert.match(flEnvHtml, /FLUTTER_ROOT/);
  assert.match(flEnvHtml, /External Override \(Read-only\)/);
  assert.match(flEnvHtml, /GIT_PATH/);
  assert.match(flEnvHtml, /Missing \(Required by Flutter\)/);
  assert.match(elements.get('cli-cheat-sheet').innerHTML, /yawps flutter install 3\.50/);
});



