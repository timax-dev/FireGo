// UPG-UX1 主题偏好合并引擎单测（UX1-02）
import assert from 'node:assert/strict';

const {
  mergeThemePreference,
  parseStoredThemePreference,
  savePersonalThemePatch,
  loadPersonalThemePatch,
  clearPersonalThemePatch,
  mergePersonalThemePatch,
  serverThemeToPatch,
  baselineToThemeForm,
  hasPersonalThemeOverride,
  THEME_PREFERENCE_KEY,
} = await import('../src/utils/themePreference');

function mockStorage() {
  const map = new Map<string, any>();
  return {
    map,
    get(key: string, def: any = null) {
      return map.has(key) ? map.get(key) : def;
    },
    set(key: string, value: any) {
      map.set(key, value);
    },
    remove(key: string) {
      map.delete(key);
    },
  };
}

const serverAll = {
  themeDarkTheme: 'dark',
  themeAppTheme: '#ff5c93',
  themeNavTheme: 'dark',
  themeNavMode: 'double-column',
  themeHeaderFixed: false,
  themeHeaderReload: false,
  themeMultiTabsShow: false,
  themeMultiTabsFixed: false,
  themeCrumbsShow: false,
  themeCrumbsShowIcon: true,
  themeIsPageAnimate: false,
  themePageAnimateType: 'fade',
};

// T1 无个人覆盖时，服务端全局默认完全覆盖代码基线
{
  const resolved = mergeThemePreference(serverAll, {});
  assert.equal(resolved.darkTheme, true, 'darkTheme 应继承服务端');
  assert.equal(resolved.appTheme, '#ff5c93');
  assert.equal(resolved.navMode, 'double-column');
  assert.equal(resolved.navTheme, 'dark');
  assert.equal(resolved.headerFixed, false);
  assert.equal(resolved.headerReload, false);
  assert.equal(resolved.multiTabsShow, false);
  assert.equal(resolved.multiTabsFixed, false);
  assert.equal(resolved.crumbsShow, false);
  assert.equal(resolved.crumbsShowIcon, true);
  assert.equal(resolved.isPageAnimate, false);
  assert.equal(resolved.pageAnimateType, 'fade');
}

// T2 个人仅自定义 navMode='horizontal'：个人优先，其余字段继承服务端默认
{
  const server = { themeNavMode: 'vertical', themeNavTheme: 'dark', themeDarkTheme: 'dark' };
  const resolved = mergeThemePreference(server, { navMode: 'horizontal' });
  assert.equal(resolved.navMode, 'horizontal', '个人 navMode 优先');
  assert.equal(resolved.navTheme, 'dark', '未自定义的 navTheme 继承服务端');
  assert.equal(resolved.darkTheme, true, '未自定义的 darkTheme 继承服务端');
}

// T3 清除个人覆盖后立即回落到服务端全局默认
{
  const st = mockStorage();
  const patch = mergePersonalThemePatch({}, { navMode: 'horizontal', darkTheme: false });
  savePersonalThemePatch(st, patch);
  assert.ok(hasPersonalThemeOverride(loadPersonalThemePatch(st)));
  let resolved = mergeThemePreference(serverAll, loadPersonalThemePatch(st));
  assert.equal(resolved.navMode, 'horizontal');
  assert.equal(resolved.darkTheme, false);
  clearPersonalThemePatch(st);
  assert.deepEqual(loadPersonalThemePatch(st), {});
  resolved = mergeThemePreference(serverAll, loadPersonalThemePatch(st));
  assert.equal(resolved.navMode, 'double-column', '清除后回落服务端 navMode');
  assert.equal(resolved.darkTheme, true, '清除后回落服务端 darkTheme');
}

// T4 horizontal + light 自动纠正为 dark；非法值安全回落；不产生 undefined
{
  const resolved = mergeThemePreference(
    { themeNavMode: 'horizontal', themeNavTheme: 'light' },
    { appTheme: 'not-a-color', pageAnimateType: 'bogus', navMode: 'invalid' },
  );
  assert.equal(resolved.navTheme, 'dark', 'horizontal + light 应纠正为 dark');
  assert.equal(resolved.appTheme, '#2d8cf0', '非法色值回落基线');
  assert.equal(resolved.pageAnimateType, 'zoom-fade', '非法动画回落基线');
  assert.equal(resolved.navMode, 'horizontal', '个人非法 navMode 被丢弃，继承服务端合法值');
  for (const key of Object.keys(resolved)) {
    assert.notEqual((resolved as any)[key], undefined, `${key} 不得为 undefined`);
  }
  const personalOnly = mergeThemePreference(serverAll, { navMode: 'horizontal', navTheme: 'light' });
  assert.equal(personalOnly.navTheme, 'dark', '个人 horizontal + light 同样纠正');
  const invalidServer = mergeThemePreference({ themeNavMode: 'bad-mode', themeNavTheme: 'bad-theme' }, {});
  assert.equal(invalidServer.navMode, 'double-column', '服务端非法 navMode 回落基线');
  assert.equal(invalidServer.navTheme, 'light', '服务端非法 navTheme 回落代码基线');
}

// T5 旧版无 version:2 / userCustomized 标记缓存不得生效，仅显式保存后生效
{
  const legacy = { navMode: 'horizontal', navTheme: 'dark' };
  assert.deepEqual(parseStoredThemePreference(legacy), {}, '旧版无标记缓存应被忽略');
  assert.deepEqual(parseStoredThemePreference({ version: 2, patch: { navMode: 'horizontal' } }), {}, '缺 userCustomized 应被忽略');
  const parsed = parseStoredThemePreference({
    version: 2,
    userCustomized: true,
    patch: { navMode: 'horizontal' },
  });
  assert.deepEqual(parsed, { navMode: 'horizontal' });
  const st = mockStorage();
  st.set(THEME_PREFERENCE_KEY, legacy);
  assert.deepEqual(loadPersonalThemePatch(st), {});
  assert.equal(st.map.has(THEME_PREFERENCE_KEY), false, '加载时清理旧缓存');
}

// T6 服务端字段映射与表单基线转换
{
  const patch = serverThemeToPatch(serverAll);
  assert.equal(patch.darkTheme, true);
  assert.equal(patch.navMode, 'double-column');
  assert.equal(patch.pageAnimateType, 'fade');
  const form = baselineToThemeForm();
  assert.equal(form.themeNavMode, 'double-column');
  assert.equal(form.themeDarkTheme, 'light');
  assert.equal(form.themeCrumbsShowIcon, false);
}

// T7 多标签页缓存作用域 helper：相同作用域刷新恢复，任一维度变化/新会话忽略并仅返回当前页
{
  const tabsCache = await import('../src/utils/tabsCache');
  const makeSession = () => {
    const map = new Map<string, string>();
    return {
      map,
      getItem(key: string) {
        return map.has(key) ? map.get(key)! : null;
      },
      setItem(key: string, value: string) {
        map.set(key, value);
      },
      removeItem(key: string) {
        map.delete(key);
      },
    };
  };
  const currentTab = { fullPath: '/current', path: '/current', name: 'current', meta: {} };
  const tabs = [
    { fullPath: '/a', path: '/a', name: 'a', meta: {} },
    { fullPath: '/b', path: '/b', name: 'b', meta: {} },
  ];
  const session = makeSession();
  const scope = tabsCache.buildTabsScope('tenant', 8, 11);
  tabsCache.saveTabsCache(session, scope, tabs);

  // 相同 plane + tenantId + memberId：刷新恢复有效标签
  const same = tabsCache.resolveTabsForScope(session, scope, currentTab);
  assert.equal(same.restored, true, '同作用域应恢复缓存标签');
  assert.deepEqual(
    same.tabs.map((t: any) => t.fullPath),
    ['/a', '/b'],
  );

  // 换账号 / 换租户 / 换平面：忽略缓存，仅返回当前页
  for (const [label, nextScope] of [
    ['换账号', tabsCache.buildTabsScope('tenant', 8, 12)],
    ['换租户', tabsCache.buildTabsScope('tenant', 9, 11)],
    ['换平面', tabsCache.buildTabsScope('platform', 8, 11)],
  ] as const) {
    const res = tabsCache.resolveTabsForScope(session, nextScope, currentTab);
    assert.equal(res.restored, false, `${label}不应恢复旧标签`);
    assert.deepEqual(res.tabs, [currentTab], `${label}仅返回当前页`);
  }

  // 新会话（新的 sessionStorage）同样忽略旧缓存
  const freshSession = makeSession();
  const fresh = tabsCache.resolveTabsForScope(freshSession, scope, currentTab);
  assert.equal(fresh.restored, false, '新会话不应恢复旧标签');
  assert.deepEqual(fresh.tabs, [currentTab]);

  // 清理缓存后不再恢复
  tabsCache.clearTabsCache(session);
  const cleared = tabsCache.resolveTabsForScope(session, scope, currentTab);
  assert.equal(cleared.restored, false);
  assert.deepEqual(cleared.tabs, [currentTab]);
}

console.log('PASS theme-preference: baseline/server/personal priority + reset + normalize + legacy-cleanup + tabs-scope');
