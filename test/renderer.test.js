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
    this.disabled = false;
    this.onclick = null;
    this.scrollTop = 0;
    this.scrollHeight = 100;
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

function createMockEnvironment() {
  const elements = new Map();
  const ids = [
    'active-version-name', 'active-status-dot', 'path-status-pill', 'path-status-text',
    'quick-switch-select', 'installed-count-badge', 'installed-list', 'installed-empty',
    'remote-list', 'extensions-list', 'ext-search-input', 'ext-version-select',
    'directives-version-select', 'progress-banner', 'progress-stage-text',
    'progress-percent-text', 'progress-fill', 'progress-sub-text', 'toast',
    'modal-confirm', 'modal-confirm-title', 'modal-confirm-desc', 'modal-confirm-list',
    'btn-modal-confirm-ok', 'btn-modal-confirm-cancel',
    'env-os-name', 'env-os-badge', 'env-junction-path', 'env-target-path',
    'detected-paths-list', 'composer-console-drawer', 'composer-console-title',
    'composer-console-spinner', 'composer-console-output',
    'composer-packages-list', 'composer-packages-empty', 'packages-list-header',
    'composer-status-badge', 'composer-status-sub'
  ];
  ids.forEach(id => elements.set(id, new MockElement('div', id)));
  elements.get('modal-confirm').classList.add('hidden');
  elements.get('toast').classList.add('hidden');

  global.document = {
    getElementById: (id) => elements.get(id) || null,
    createElement: (tag) => new MockElement(tag),
    querySelector: () => new MockElement('button'),
    querySelectorAll: () => [],
    addEventListener: () => {}
  };

  let confirmCalled = false;
  let removeCalls = [];
  let fixPathCalls = 0;

  global.window = {
    confirm: () => {
      confirmCalled = true;
      return true;
    },
    open: () => {},
    api: {
      fixPath: async () => {
        fixPathCalls++;
        return { currentLink: 'C:\\yawps\\current', isInUserPath: true, activePhpLocations: [] };
      },
      removeComposerGlobalPackage: async (payload) => {
        removeCalls.push(payload);
        return { success: true, output: 'removed' };
      },
      getComposerStatus: async () => ({ installed: true, version: '2.8.5', isUpToDate: true }),
      getComposerGlobalPackages: async () => []
    }
  };

  return {
    elements,
    getConfirmCalled: () => confirmCalled,
    getRemoveCalls: () => removeCalls,
    getFixPathCalls: () => fixPathCalls
  };
}

test('static assets contain Neo-Raw Hybrid tokens, offline fonts, inline SVGs, and no emojis/CDNs', () => {
  const root = path.resolve(__dirname, '..');
  const html = fs.readFileSync(path.join(root, 'src/gui/renderer/index.html'), 'utf8');
  const css = fs.readFileSync(path.join(root, 'src/gui/renderer/styles.css'), 'utf8');
  const appJs = fs.readFileSync(path.join(root, 'src/gui/renderer/app.js'), 'utf8');

  const emojiRegex = /\p{Extended_Pictographic}|[⚡✔⚠❌🗑🔄🔍★📁⏳✖▲]/u;
  assert.equal(emojiRegex.test(html), false, 'index.html should contain zero emojis');
  assert.equal(emojiRegex.test(appJs), false, 'app.js should contain zero emojis');

  assert.equal(/cdn\.tailwindcss\.com|fonts\.googleapis\.com/.test(html + css), false, 'zero external CDN references');
  assert.match(css, /--bg-primary:\s*#FCF8FB/);
  assert.match(css, /--accent-primary:\s*#FFE500/);
  assert.match(css, /--ink:\s*#1C1B1D/);
  assert.equal(css.includes('* {\n  box-sizing: border-box;\n  margin: 0;\n  padding: 0;\n  font-family: var(--font-body);\n  user-select: none;'), false);
  assert.match(css, /\.console-output[\s\S]*user-select:\s*text;/);

  const fontRefs = [...css.matchAll(/url\(['"](\.\/fonts\/[^'"]+)['"]\)/g)].map(m => m[1]);
  assert.equal(fontRefs.length, 10);
  for (const ref of fontRefs) {
    assert.equal(fs.existsSync(path.join(root, 'src/gui/renderer', ref)), true, `missing font ${ref}`);
  }
  assert.equal(fs.existsSync(path.join(root, 'src/gui/renderer/fonts/LICENSES.txt')), true);
});

test('non-Composer renderers escape untrusted HTML payloads across cards, extensions, and PATH rows', () => {
  const env = createMockEnvironment();
  const app = require('../src/gui/renderer/app.js');
  app.initDomRefs();

  const xss = '<img src=x onerror=alert(1)>';
  app.appState.installed = [{
    id: `php-${xss}`,
    version: `8.4.0${xss}`,
    type: 'nts',
    arch: 'x64',
    isActive: false,
    path: `C:\\php\\${xss}`,
    phpIni: `C:\\php\\${xss}\\php.ini`
  }];
  app.appState.updates = [{
    installedId: `php-${xss}`,
    currentVersion: `8.4.0${xss}`,
    latestVersion: `8.4.1${xss}`
  }];
  app.renderInstalledList();
  const installedHtml = env.elements.get('installed-list').children[0].innerHTML;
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
  const remoteHtml = env.elements.get('remote-list').children[0].innerHTML;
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
  const extHtml = env.elements.get('extensions-list').children[0].innerHTML;
  assert.equal(extHtml.includes('<img'), false);
  assert.equal(extHtml.includes('&lt;img src=x onerror=alert(1)&gt;'), true);
  assert.equal(extHtml.includes('class="switch-input"'), true);

  app.appState.osInfo = { osName: 'Windows 11', kernel: '10.0.22631', isSupported: false };
  app.appState.pathStatus = {
    currentLink: 'C:\\Users\\dev\\.yawps\\current',
    isInUserPath: false,
    activePhpLocations: [`C:\\bad\\${xss}\\php.exe`]
  };
  app.renderEnvironmentTab();
  const pathHtml = env.elements.get('detected-paths-list').children[0].innerHTML;
  assert.equal(pathHtml.includes('<img'), false);
  assert.equal(pathHtml.includes('&lt;img src=x onerror=alert(1)&gt;'), true);
  assert.equal(env.elements.get('env-os-badge').className, 'os-badge unsupported');
});

test('Composer package removal uses Brutalist #modal-confirm instead of window.confirm', async () => {
  const env = createMockEnvironment();
  const app = require('../src/gui/renderer/app.js');
  app.initDomRefs();

  // Cancel path
  const pCancel = app.handleRemoveComposerPackages(['laravel/installer', 'pestphp/pest']);
  assert.equal(env.getConfirmCalled(), false, 'must never invoke window.confirm');
  assert.equal(env.elements.get('modal-confirm').classList.contains('hidden'), false);
  assert.match(env.elements.get('modal-confirm-list').innerHTML, /laravel\/installer/);
  app.resolveConfirmModal(false);
  await pCancel;
  assert.equal(env.getRemoveCalls().length, 0);

  // Confirm path (stub setTimeout so no 3.2s real timer lingers)
  const origSetTimeout = global.setTimeout;
  global.setTimeout = () => 999;
  try {
    const pConfirm = app.handleRemoveComposerPackages(['laravel/installer']);
    app.resolveConfirmModal(true);
    await pConfirm;
  } finally {
    global.setTimeout = origSetTimeout;
  }
  assert.equal(env.getRemoveCalls().length, 1);
  assert.deepEqual(env.getRemoveCalls()[0], {
    packageName: 'laravel/installer',
    packageNames: ['laravel/installer']
  });
  assert.match(env.elements.get('composer-console-output').textContent, /\[OK\] Package\(s\) removed successfully!/);
});

test('showToast cancels overlapping timers and updatePathStatusUI clears sticky onclick handler', () => {
  const env = createMockEnvironment();
  const app = require('../src/gui/renderer/app.js');
  app.initDomRefs();

  // Timer deduplication check with mocked setTimeout/clearTimeout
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
    assert.equal(env.elements.get('toast').classList.contains('toast-error'), true);
    assert.equal(env.elements.get('toast').classList.contains('hidden'), false);
    scheduled[1].fn();
    assert.equal(env.elements.get('toast').classList.contains('hidden'), true);
  } finally {
    global.setTimeout = origSetTimeout;
    global.clearTimeout = origClearTimeout;
  }

  // Sticky PATH pill handler cleanup
  const pill = env.elements.get('path-status-pill');
  app.appState.pathStatus = { isInUserPath: false, currentLink: 'C:\\yawps\\current' };
  app.updatePathStatusUI();
  assert.equal(typeof pill.onclick, 'function');
  assert.equal(pill.style.cursor, 'pointer');

  app.appState.pathStatus = { isInUserPath: true, currentLink: 'C:\\yawps\\current' };
  app.updatePathStatusUI();
  assert.equal(pill.onclick, null);
  assert.equal(pill.style.cursor, 'default');
  assert.equal(pill.className, 'path-status-pill success');
});
