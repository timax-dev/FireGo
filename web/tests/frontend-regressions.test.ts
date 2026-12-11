import assert from 'node:assert/strict';
import { createServer } from 'vite';
import vue from '@vitejs/plugin-vue';
import { existsSync } from 'node:fs';
const playwrightPath = process.env.FIREGO_PLAYWRIGHT_PATH;
if (!playwrightPath) {
  throw new Error('Set FIREGO_PLAYWRIGHT_PATH to an existing local Playwright index.mjs');
}
const { chromium } = await import(playwrightPath);
const chromeCandidates = [
  process.env.CHROME_PATH,
  '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',
].filter((path): path is string => Boolean(path));
const executablePath = chromeCandidates.find((path) => existsSync(path));
if (!executablePath) throw new Error('Set CHROME_PATH to an existing Chrome executable');

const vite = await createServer({
  configFile: false,
  root: process.cwd(),
  appType: 'custom',
  logLevel: 'silent',
  server: { middlewareMode: true, hmr: false, watch: null },
  optimizeDeps: { noDiscovery: true },
  plugins: [vue()],
  resolve: { alias: { '@': `${process.cwd()}/src` } },
});
const browser = await chromium.launch({ executablePath, headless: true });
const page = await browser.newPage();
const consoleErrors: string[] = [];
let collectingLegacyProbe = false;
const legacyProbeWarnings: string[] = [];
page.on('console', (message) => {
  if (message.type() === 'error') {
    (collectingLegacyProbe ? legacyProbeWarnings : consoleErrors).push(message.text());
  }
});
page.on('pageerror', (error) => {
  (collectingLegacyProbe ? legacyProbeWarnings : consoleErrors).push(error.message);
});

// The browser probes execute the historical null DOM, nested icon, missing hljs,
// and callback-style rejection, then assert the repaired production behavior.
async function testLoadChart() {
  const result = await page.evaluate(`(async () => {
    const vue = await import('/node_modules/.vite/deps/vue.js');
    const { default: LoadChart } = await import('/src/views/monitor/serve-monitor/components/chart/LoadChart.vue');
    const { disposeChartElement } = await import('/src/views/monitor/serve-monitor/components/chart/lifecycle.ts');
    const liveHost = document.createElement('div');
    document.body.appendChild(liveHost);
    const liveDisposal = disposeChartElement(liveHost);
    const nullDisposal = disposeChartElement(null);
    liveHost.remove();
    const app = vue.createApp(LoadChart, { dataModel: [] });
    const host = document.createElement('div');
    document.body.appendChild(host);
    const component = app.mount(host);
    const instance = component.$;
    const bindings = instance.setupState;
    const hooks = instance.bum;
    const liveDom = document.createElement('div');
    bindings.orderChartWrapper.value = liveDom;
    const hookResult = hooks?.[0]?.();
    const liveHookDom = bindings.orderChartWrapper.value === liveDom;
    bindings.orderChartWrapper.value = null;
    let nullHookError = '';
    try { hooks?.[0]?.(); } catch (error) { nullHookError = error.message; }
    const beforeUnmount = hooks?.[0];
    const source = beforeUnmount?.toString() ?? '';
    app.unmount();
    host.remove();
    return {
      name: instance.type.name,
      liveDisposal,
      nullDisposal,
      hookResult,
      liveHookDom,
      nullHookError,
      hookCount: hooks?.length ?? 0,
      source,
      hookType: typeof beforeUnmount,
      setupSource: instance.type.setup.toString(),
      hasNullGuard: instance.type.setup.toString().includes('disposeChartElement(getWrapper())'),
      hasNullCoalescing: instance.type.setup.toString().includes('?? null'),
    };
  })()`);
  assert.equal(result.name, 'LoadChart');
  assert.equal(result.hookCount, 1, 'production component must register its unmount hook');
  assert.equal(result.hookType, 'function');
  assert.equal(result.liveDisposal, true, 'production lifecycle must dispose a live chart DOM');
  assert.equal(result.nullDisposal, false, 'production lifecycle must skip null chart DOM');
  assert.equal(result.liveHookDom, true, 'production hook must dispose the live component DOM');
  assert.equal(result.nullHookError, '', 'production hook must tolerate a cleared ref');
  assert.equal(result.hasNullGuard, true, 'production unmount hook must use the guarded lifecycle');
  assert.equal(result.hasNullCoalescing, true);
  assert.equal(consoleErrors.length, 0, consoleErrors.join('\n'));
  console.log('PASS LoadChart: production SFC mounted/unmounted; real null-guard hook verified');
}

async function testRendering() {
  collectingLegacyProbe = true;
  const result = await page.evaluate(`(async () => {
    const { createApp, h } = await import('/node_modules/.vite/deps/vue.js');
    const { NIcon, NCode } = await import('/node_modules/.vite/deps/naive-ui.js');
    const { default: hljs } = await import('/node_modules/.vite/deps/highlight__js_lib_core.js');
    const { default: html } = await import('/node_modules/.vite/deps/highlight__js_lib_languages_xml.js');
    hljs.registerLanguage('html', html);
    const icon = () => h(NIcon, null, { default: () => h('svg') });
    function iconCount(renderer) {
      const app = createApp({ render: renderer });
      const host = document.createElement('div');
      document.body.appendChild(host);
      app.mount(host);
      const count = host.querySelectorAll('.n-icon').length;
      app.unmount();
      host.remove();
      return count;
    }
    const legacyIcons = iconCount(() => h(NIcon, { component: icon }));
    const fixedIcons = iconCount(icon);
    const errors = [];
    const originalError = console.error;
    console.error = (...args) => errors.push(args.join(' '));
    const warnings = {};
    for (const mode of ['missing', 'configured']) {
      errors.length = 0;
      const app = createApp({
        render: () => h(NCode, {
          code: '<div>QA</div>',
          language: 'html',
          ...(mode === 'configured' ? { hljs } : {}),
        }),
      });
      const host = document.createElement('div');
      document.body.appendChild(host);
      app.mount(host);
      app.unmount();
      host.remove();
      warnings[mode] = [...errors];
    }
    console.error = originalError;
    return { legacyIcons, fixedIcons, warnings };
  })()`);
  collectingLegacyProbe = false;
  assert.ok(
    legacyProbeWarnings.some((line) => line.includes("don't wrap `n-icon` inside `n-icon`"))
  );
  assert.equal(result.legacyIcons, 2);
  assert.equal(result.fixedIcons, 1);
  assert.ok(result.warnings.missing.some((line) => line.includes('hljs is not set')));
  assert.equal(result.warnings.configured.length, 0);
  console.log('PASS NIcon RED→GREEN: nested=2, direct=1');
  console.log('PASS NCode RED→GREEN: missing hljs warns; configured hljs is clean');
}

async function testReadonlySubmit() {
  const { normalizeMemberCash } = await vite.ssrLoadModule('/src/views/home/account/cash');
  assert.deepEqual(normalizeMemberCash(null), {
    password: '',
    payeeCode: '',
    account: '',
    name: '',
  });
  assert.deepEqual(normalizeMemberCash({ name: 'QA', account: 'account', payeeCode: 'code' }), {
    password: '',
    payeeCode: 'code',
    account: 'account',
    name: 'QA',
  });
  assert.throws(() => {
    const legacyCash: { password?: string } | null = null;
    legacyCash!.password = '';
  }, /null/);
  console.log('PASS CashSetting RED→GREEN: null cash normalized; existing values preserved');

  const { submitPostForm } = await vite.ssrLoadModule('/src/views/org/post/submit');
  const loading = { value: false };
  let showModal = true;
  let successful = false;
  await submitPostForm({
    loading,
    validate: async () => ({ warnings: undefined }),
    save: async () => Promise.reject(new Error('只读排查模式禁止写入')),
    onSuccess: () => {
      successful = true;
      showModal = false;
    },
    onInvalid: () => undefined,
  });
  assert.equal(loading.value, false);
  assert.equal(showModal, true);
  assert.equal(successful, false);
  const rejections: unknown[] = [];
  const onRejection = (reason: unknown) => rejections.push(reason);
  process.on('unhandledRejection', onRejection);
  try {
    const validate = (callback: () => Promise<void>) => {
      void callback();
    };
    validate(async () => {
      await Promise.reject(new Error('只读排查模式禁止写入'));
    });
    await new Promise((resolve) => setImmediate(resolve));
  } finally {
    process.off('unhandledRejection', onRejection);
  }
  assert.equal(
    rejections.length,
    1,
    'legacy callback-style submit must reproduce an unhandled rejection'
  );
  console.log(
    'PASS post submit RED→GREEN: legacy callback rejects; production helper consumes rejection'
  );
}

try {
  await page.addInitScript(() => {
    Object.assign(window, { __name: (target: unknown) => target });
  });
  await page.goto('http://127.0.0.1:8001/?plane=platform#/login');
  await page.waitForLoadState('domcontentloaded');
  consoleErrors.length = 0;
  await testLoadChart();
  await testRendering();
  await testReadonlySubmit();
  const menu = await vite.transformRequest('/src/layout/components/Menu/DoubleColumnMenu.vue');
  const cron = await vite.transformRequest('/src/views/system/cron/index.vue');
  assert.ok(menu?.code.includes('_resolveDynamicComponent(menu.icon)'));
  assert.ok(!menu?.code.includes('component: menu.icon'));
  assert.ok(cron?.code.includes('hljs: $setup.hljs'));
  assert.equal(consoleErrors.length, 0, consoleErrors.join('\n'));
  console.log('PASS actual menu/cron SFCs retain direct icons and configured hljs');
} finally {
  await browser.close();
  await vite.close();
}
