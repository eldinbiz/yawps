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
  addEventListener(type, fn) {
    this.listeners[type] = this.listeners[type] || [];
    this.listeners[type].push(fn);
  }
  querySelector(selector) {
    if (selector === 'h3' || selector === 'p') {
      return new MockElement(selector);
    }
    if (selector === 'input[type="checkbox"]') {
      return new MockElement('input');
    }
    return new MockElement('button');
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
    'view-engine', 'view-tool-composer',
    'engine-header-label', 'engine-active-version-name', 'engine-active-status-dot',
    'engine-path-status-pill', 'engine-path-status-text',
    'engine-quick-switch-select', 'engine-enable-toggle', 'engine-enable-label', 'installed-count-badge',
    'installed-pane-title', 'installed-pane-subtitle', 'installed-empty-title', 'installed-empty-desc',
    'installed-list', 'installed-empty', 'updates-alert-box', 'updates-alert-desc',
    'download-pane-title', 'download-pane-subtitle',
    'php-download-filters', 'branch-chips',
    'go-download-filters', 'go-compact-filter-bar', 'go-release-search', 'go-branch-select',
    'remote-list', 'extensions-list', 'ext-search-input', 'ext-version-select', 'ext-category-chips',
    'directives-version-select', 'input-memory-limit', 'input-upload-max-filesize',
    'input-post-max-size', 'input-max-execution-time', 'switch-display-errors', 'display-errors-label',
    'switch-opcache-enable', 'opcache-enable-label', 'select-timezone',
    'progress-banner', 'progress-stage-text', 'progress-percent-text', 'progress-fill', 'progress-sub-text',
    'toast', 'btn-theme-toggle', 'theme-toggle-icon', 'theme-toggle-label',
    'modal-confirm', 'modal-confirm-title', 'modal-confirm-desc', 'modal-confirm-list',
    'btn-modal-confirm-ok', 'btn-modal-confirm-cancel',
    'env-pane-subtitle', 'env-how-desc', 'env-os-name', 'env-os-badge',
    'env-junction-path', 'env-target-path', 'env-path-entry-item', 'env-path-entry',
    'env-vars-card', 'env-vars-list', 'env-detected-title', 'env-detected-desc',
    'detected-paths-list', 'cli-cheat-sheet',
    'composer-php-dependency-alert', 'composer-php-dependency-desc',
    'btn-composer-install', 'btn-composer-update', 'btn-composer-uninstall-modal',
    'btn-composer-update-all', 'btn-pkg-require', 'composer-not-installed-alert',
    'package-install-card', 'packages-toolbar', 'composer-packages-list', 'composer-packages-empty',
    'packages-list-header', 'composer-status-badge', 'composer-status-sub',
    'comp-val-version', 'comp-val-latest', 'comp-val-php', 'comp-val-type', 'comp-val-location', 'comp-val-home',
    'comp-val-bin-path-badge', 'btn-toggle-global-bin-path', 'composer-packages-count',
    'composer-console-drawer', 'composer-console-title', 'composer-console-spinner', 'composer-console-output'
  ];
  ids.forEach((id) => {
    const tag = id.includes('select') ? 'select' : (id.includes('input') || id.includes('switch') || id.includes('toggle') || id.includes('search') ? 'input' : 'div');
    elements.set(id, new MockElement(tag, id));
  });
  elements.get('modal-confirm').classList.add('hidden');
  elements.get('toast').classList.add('hidden');
  elements.get('migration-alert-banner').classList.add('hidden');
  elements.get('composer-php-dependency-alert').classList.add('hidden');
  elements.get('go-download-filters').classList.add('hidden');
  elements.get('go-compact-filter-bar').classList.add('hidden');
  elements.get('env-path-entry-item').classList.add('hidden');
  elements.get('env-vars-card').classList.add('hidden');

  const subTabButtons = [
    { tab: 'tab-installed', cap: 'installed' },
    { tab: 'tab-download', cap: 'download' },
    { tab: 'tab-extensions', cap: 'extensions' },
    { tab: 'tab-directives', cap: 'directives' },
    { tab: 'tab-env', cap: 'env' }
  ].map(({ tab, cap }) => {
    const btn = new MockElement('button');
    btn.dataset.tab = tab;
    btn.dataset.cap = cap;
    if (tab === 'tab-installed') btn.classList.add('active');
    return btn;
  });

  const subTabPanes = ['tab-installed', 'tab-download', 'tab-extensions', 'tab-directives', 'tab-env'].map((tab) => {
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
        return [elements.get('view-engine'), elements.get('view-tool-composer')];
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

  let goEngineState = options.goEngineState || {
    summary: {
      id: 'go',
      displayName: 'Go',
      category: 'engine',
      capabilities: ['installed', 'download', 'env'],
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
      composerGetStatus: async () => ({ installed: true, version: '2.8.5', isUpToDate: true, dependencySatisfied: true }),
      composerGetGlobalPackages: async () => [],
      composerRemoveGlobalPackage: async (payload) => {
        removeCalls.push(payload);
        return { success: true, output: 'removed' };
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
    documentElement,
    storage,
    setSystemDark: (nextDark) => {
      prefersDark = Boolean(nextDark);
      mediaListeners.slice().forEach(fn => fn({ matches: prefersDark }));
    },
    getConfirmCalled: () => confirmCalled,
    getRemoveCalls: () => removeCalls,
    getFixPathCalls: () => fixPathCalls,
    getRetryMigrationCalls: () => retryMigrationCalls,
    getSetEnabledCalls: () => setEnabledCalls,
    getUpdateDirectivesPayloads: () => updateDirectivesPayloads,
    getOpenExternalCalls: () => openExternalCalls,
    getEngineUpdateCalls: () => engineUpdateCalls,
    getCheckUpdateCalls: () => checkUpdateCalls
  };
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
  assert.match(html, /id="go-download-filters"/);
  assert.match(html, /id="env-path-entry-item"/);
  assert.match(html, /id="env-vars-card"/);
  assert.match(html, /id="view-tool-composer"/);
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
  assert.match(css, /\.env-var-row/);
  assert.match(css, /\.path-origin-tag\.warn/);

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
        capabilities: ['installed', 'download', 'env'],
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

  // PHP active: all 5 capability buttons visible
  subTabButtons.forEach((btn) => {
    assert.equal(btn.classList.contains('hidden'), false, `PHP should show ${btn.dataset.cap}`);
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
  assert.match(cheatHtml, /yawps go path fix/);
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

