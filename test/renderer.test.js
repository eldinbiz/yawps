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
    'php-active-version-name', 'php-active-status-dot', 'php-path-status-pill', 'php-path-status-text',
    'php-quick-switch-select', 'php-enable-toggle', 'php-enable-label', 'installed-count-badge',
    'installed-list', 'installed-empty', 'updates-alert-box', 'updates-alert-desc',
    'remote-list', 'extensions-list', 'ext-search-input', 'ext-version-select', 'ext-category-chips',
    'directives-version-select', 'input-memory-limit', 'input-upload-max-filesize',
    'input-post-max-size', 'input-max-execution-time', 'switch-display-errors', 'display-errors-label',
    'switch-opcache-enable', 'opcache-enable-label', 'select-timezone',
    'progress-banner', 'progress-stage-text', 'progress-percent-text', 'progress-fill', 'progress-sub-text',
    'toast', 'btn-theme-toggle', 'theme-toggle-icon', 'theme-toggle-label',
    'modal-confirm', 'modal-confirm-title', 'modal-confirm-desc', 'modal-confirm-list',
    'btn-modal-confirm-ok', 'btn-modal-confirm-cancel',
    'env-os-name', 'env-os-badge', 'env-junction-path', 'env-target-path', 'detected-paths-list',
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
    const tag = id.includes('select') ? 'select' : (id.includes('input') || id.includes('switch') || id.includes('toggle') ? 'input' : 'div');
    elements.set(id, new MockElement(tag, id));
  });
  elements.get('modal-confirm').classList.add('hidden');
  elements.get('toast').classList.add('hidden');
  elements.get('migration-alert-banner').classList.add('hidden');
  elements.get('composer-php-dependency-alert').classList.add('hidden');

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
    querySelector: () => new MockElement('button'),
    querySelectorAll: () => [],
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
      enabled: true,
      current: { id: 'php-8.4.5-nts-x64', engineId: 'php', version: '8.4.5', type: 'nts', arch: 'x64', isActive: true, path: 'C:\\yawps\\engines\\php\\versions\\php-8.4.5-nts-x64', configPath: 'C:\\yawps\\engines\\php\\versions\\php-8.4.5-nts-x64\\php.ini' },
      installedCount: 1,
      pathStatus: { currentLink: 'C:\\yawps\\engines\\php\\current', isInUserPath: true, activeLocations: [] }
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
      engineGetState: async () => phpEngineState,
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
        phpEngineState = Object.assign({}, phpEngineState, {
          summary: Object.assign({}, phpEngineState.summary, { enabled, current: enabled ? phpEngineState.summary.current : null })
        });
        workspaceState = Object.assign({}, workspaceState, {
          engines: [phpEngineState.summary]
        });
        return phpEngineState;
      },
      engineFixPath: async () => {
        fixPathCalls++;
        return { currentLink: 'C:\\yawps\\engines\\php\\current', isInUserPath: true, activeLocations: [] };
      },
      engineCheckUpdates: async () => {
        checkUpdateCalls++;
        return [];
      },
      engineUpdate: async (engineId, versionId) => {
        engineUpdateCalls.push({ engineId, versionId });
        return { updated: true, oldVersion: '8.3.10', newVersion: '8.3.20', switched: true, message: 'Updated', currentVersion: '8.3.20' };
      },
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
  assert.equal(/php-quick-switch-select|php-path-status-pill|php-enable-toggle/.test(topBarHtml), false, 'global top bar must remain engine-agnostic');

  // PHP Engine Header & 5 horizontal sub-tabs live inside #view-engine-php
  assert.match(html, /id="view-engine-php"/);
  assert.match(html, /id="php-quick-switch-select"/);
  assert.match(html, /id="php-path-status-pill"/);
  assert.match(html, /id="php-enable-toggle"/);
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
    assert.equal(env.elements.get('php-enable-toggle').checked, false);
    assert.equal(env.elements.get('php-enable-label').textContent, 'Disabled');
    assert.equal(env.elements.get('php-active-version-name').textContent, 'Disabled on Workstation');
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

  const pill = elements.get('php-path-status-pill');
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
