// 主题偏好合并引擎（UPG-UX1 / UX1-02）
//
// 优先级（严格）：
//   个人自定义覆盖（localStorage 按平面隔离） > 服务端全局/租户默认（member/info.defaultTheme） > 前端代码基线
//
// 约定：
//   - 个人覆盖按字段级 patch 保存，仅记录用户显式操作过的字段；
//   - 未携带 version:2 / userCustomized:true 的历史缓存一律视为无效（不阻塞服务端默认生效）；
//   - 所有输出均为完整 ThemeResolved，任何非法值回落到安全默认值，不产生 undefined。

import projectSetting from '../settings/projectSetting';
import designSetting from '../settings/designSetting';

export const THEME_PREFERENCE_VERSION = 2 as const;
export const THEME_PREFERENCE_KEY = 'THEME-PREFERENCE';

export const NAV_MODES = ['vertical', 'horizontal', 'horizontal-mix', 'double-column'] as const;
export const NAV_THEMES = ['dark', 'light', 'header-dark'] as const;
export const DARK_THEME_VALUES = ['light', 'dark'] as const;
export const PAGE_ANIMATE_TYPES = [
  'zoom-fade',
  'zoom-out',
  'fade-slide',
  'fade',
  'fade-bottom',
  'fade-scale',
] as const;

const APP_THEME_RE = /^#[0-9a-fA-F]{6}$/;

/** 可被用户/服务端覆盖的扁平化外观字段集合 */
export interface ThemePatch {
  darkTheme?: boolean;
  appTheme?: string;
  navMode?: string;
  navTheme?: string;
  headerFixed?: boolean;
  headerReload?: boolean;
  multiTabsShow?: boolean;
  multiTabsFixed?: boolean;
  crumbsShow?: boolean;
  crumbsShowIcon?: boolean;
  isPageAnimate?: boolean;
  pageAnimateType?: string;
}

/** 合并后的完整生效外观配置（绝无 undefined） */
export interface ThemeResolved {
  darkTheme: boolean;
  appTheme: string;
  navMode: string;
  navTheme: string;
  headerFixed: boolean;
  headerReload: boolean;
  multiTabsShow: boolean;
  multiTabsFixed: boolean;
  crumbsShow: boolean;
  crumbsShowIcon: boolean;
  isPageAnimate: boolean;
  pageAnimateType: string;
}

/** 服务端 /member/info 下发的 defaultTheme（theme* 键） */
export interface ServerThemeConfig {
  themeDarkTheme?: string;
  themeAppTheme?: string;
  themeNavTheme?: string;
  themeNavMode?: string;
  themeHeaderFixed?: boolean | string | number;
  themeHeaderReload?: boolean | string | number;
  themeMultiTabsShow?: boolean | string | number;
  themeMultiTabsFixed?: boolean | string | number;
  themeCrumbsShow?: boolean | string | number;
  themeCrumbsShowIcon?: boolean | string | number;
  themeIsPageAnimate?: boolean | string | number;
  themePageAnimateType?: string;
  [key: string]: unknown;
}

export interface StoredThemePreference {
  version: typeof THEME_PREFERENCE_VERSION;
  userCustomized: true;
  patch: ThemePatch;
}

/** 与项目 createStorage 实例兼容的最小读写接口 */
export interface ThemeStorageLike {
  get(key: string, def?: any): any;
  set(key: string, value: any, expire?: number | null): void;
  remove(key: string): void;
}

/** 前端代码基线（settings/projectSetting.ts & designSetting.ts） */
export function getThemeBaseline(): ThemeResolved {
  return {
    darkTheme: Boolean(designSetting.darkTheme),
    appTheme: APP_THEME_RE.test(designSetting.appTheme) ? designSetting.appTheme : '#2d8cf0',
    navMode: pickString(NAV_MODES, projectSetting.navMode, 'double-column'),
    navTheme: pickString(NAV_THEMES, projectSetting.navTheme, 'dark'),
    headerFixed: Boolean(projectSetting.headerSetting?.fixed),
    headerReload: Boolean(projectSetting.headerSetting?.isReload),
    multiTabsShow: Boolean(projectSetting.multiTabsSetting?.show),
    multiTabsFixed: Boolean(projectSetting.multiTabsSetting?.fixed),
    crumbsShow: Boolean(projectSetting.crumbsSetting?.show),
    crumbsShowIcon: Boolean(projectSetting.crumbsSetting?.showIcon),
    isPageAnimate: Boolean(projectSetting.isPageAnimate),
    pageAnimateType: pickString(PAGE_ANIMATE_TYPES, projectSetting.pageAnimateType, 'zoom-fade'),
  };
}

function pickString<T extends readonly string[]>(allowed: T, value: unknown, fallback: T[number]): T[number] {
  return typeof value === 'string' && (allowed as readonly string[]).includes(value)
    ? (value as T[number])
    : fallback;
}

function toBool(value: unknown): boolean | undefined {
  if (typeof value === 'boolean') return value;
  if (typeof value === 'number') {
    if (value === 1) return true;
    if (value === 0) return false;
    return undefined;
  }
  if (typeof value === 'string') {
    const v = value.trim().toLowerCase();
    if (v === 'true' || v === '1') return true;
    if (v === 'false' || v === '0') return false;
  }
  return undefined;
}

function asRecord(raw: unknown): Record<string, unknown> {
  return raw && typeof raw === 'object' ? (raw as Record<string, unknown>) : {};
}

/** 校验并清洗任意来源的字段级 patch（非法字段丢弃，不产生 undefined） */
export function normalizeThemePatch(raw: unknown): ThemePatch {
  const src = asRecord(raw);
  const out: ThemePatch = {};
  if ('darkTheme' in src) {
    const v = toBool(src.darkTheme);
    if (v !== undefined) out.darkTheme = v;
  }
  if ('appTheme' in src) {
    const v = src.appTheme;
    if (typeof v === 'string' && APP_THEME_RE.test(v)) out.appTheme = v;
  }
  if ('navMode' in src) {
    const v = src.navMode;
    if (typeof v === 'string' && (NAV_MODES as readonly string[]).includes(v)) out.navMode = v;
  }
  if ('navTheme' in src) {
    const v = src.navTheme;
    if (typeof v === 'string' && (NAV_THEMES as readonly string[]).includes(v)) out.navTheme = v;
  }
  const boolFields: Array<keyof ThemePatch> = [
    'headerFixed',
    'headerReload',
    'multiTabsShow',
    'multiTabsFixed',
    'crumbsShow',
    'crumbsShowIcon',
    'isPageAnimate',
  ];
  for (const field of boolFields) {
    if (field in src) {
      const v = toBool(src[field]);
      if (v !== undefined) (out as Record<string, unknown>)[field] = v;
    }
  }
  if ('pageAnimateType' in src) {
    const v = src.pageAnimateType;
    if (typeof v === 'string' && (PAGE_ANIMATE_TYPES as readonly string[]).includes(v)) {
      out.pageAnimateType = v;
    }
  }
  return out;
}

/** 服务端 theme* 配置 → 扁平 ThemePatch（仅采纳合法字段） */
export function serverThemeToPatch(server: unknown): ThemePatch {
  if (!server || typeof server !== 'object') return {};
  const src = server as ServerThemeConfig;
  const out: ThemePatch = {};
  if (typeof src.themeDarkTheme === 'string') {
    const v = src.themeDarkTheme === 'dark' ? true : src.themeDarkTheme === 'light' ? false : undefined;
    if (v !== undefined) out.darkTheme = v;
  }
  if (typeof src.themeAppTheme === 'string' && APP_THEME_RE.test(src.themeAppTheme)) {
    out.appTheme = src.themeAppTheme;
  }
  if (typeof src.themeNavTheme === 'string' && (NAV_THEMES as readonly string[]).includes(src.themeNavTheme)) {
    out.navTheme = src.themeNavTheme;
  }
  if (typeof src.themeNavMode === 'string' && (NAV_MODES as readonly string[]).includes(src.themeNavMode)) {
    out.navMode = src.themeNavMode;
  }
  const boolMap: Array<[keyof ThemePatch, keyof ServerThemeConfig]> = [
    ['headerFixed', 'themeHeaderFixed'],
    ['headerReload', 'themeHeaderReload'],
    ['multiTabsShow', 'themeMultiTabsShow'],
    ['multiTabsFixed', 'themeMultiTabsFixed'],
    ['crumbsShow', 'themeCrumbsShow'],
    ['crumbsShowIcon', 'themeCrumbsShowIcon'],
    ['isPageAnimate', 'themeIsPageAnimate'],
  ];
  for (const [field, key] of boolMap) {
    if (key in src) {
      const v = toBool(src[key]);
      if (v !== undefined) (out as Record<string, unknown>)[field] = v;
    }
  }
  if (typeof src.themePageAnimateType === 'string') {
    const v = src.themePageAnimateType;
    if ((PAGE_ANIMATE_TYPES as readonly string[]).includes(v)) out.pageAnimateType = v;
  }
  return out;
}

/** 合并引擎：个人 patch > 服务端默认 > 代码基线，并做联动规范化 */
export function mergeThemePreference(
  serverDefault: unknown,
  personalPatch: unknown,
  baseline?: ThemeResolved,
): ThemeResolved {
  const base = baseline ? { ...baseline } : getThemeBaseline();
  const serverPatch = normalizeThemePatch(serverThemeToPatch(serverDefault));
  const personal = normalizeThemePatch(personalPatch);
  const merged: ThemeResolved = {
    ...base,
    ...serverPatch,
    ...personal,
  } as ThemeResolved;

  // 兜底校验（即使调用方传入了非常规 baseline/patch 也不产生非法值/undefined）
  if (typeof merged.darkTheme !== 'boolean') merged.darkTheme = base.darkTheme;
  if (typeof merged.appTheme !== 'string' || !APP_THEME_RE.test(merged.appTheme)) merged.appTheme = base.appTheme;
  if (!(NAV_MODES as readonly string[]).includes(merged.navMode)) merged.navMode = base.navMode;
  if (!(NAV_THEMES as readonly string[]).includes(merged.navTheme)) merged.navTheme = base.navTheme;
  if (!(PAGE_ANIMATE_TYPES as readonly string[]).includes(merged.pageAnimateType)) {
    merged.pageAnimateType = base.pageAnimateType;
  }
  for (const f of [
    'headerFixed',
    'headerReload',
    'multiTabsShow',
    'multiTabsFixed',
    'crumbsShow',
    'crumbsShowIcon',
    'isPageAnimate',
  ] as const) {
    if (typeof merged[f] !== 'boolean') (merged as any)[f] = base[f];
  }

  // 顶部菜单模式（horizontal）不支持白色侧边栏：规范化为 dark
  if (merged.navMode === 'horizontal' && merged.navTheme === 'light') {
    merged.navTheme = 'dark';
  }
  return merged;
}

// ---------------- 个人覆盖本地存储读写 ----------------

/** 解析存储中的个人覆盖：仅接受 version:2 && userCustomized:true，旧版缓存一律忽略 */
export function parseStoredThemePreference(raw: unknown): ThemePatch {
  let data: any = raw;
  if (typeof raw === 'string') {
    try {
      data = JSON.parse(raw);
    } catch {
      return {};
    }
  }
  if (!data || typeof data !== 'object') return {};
  if (data.version !== THEME_PREFERENCE_VERSION || data.userCustomized !== true) {
    // 历史无标记缓存：不采纳，避免旧缓存永久屏蔽服务端全局默认
    return {};
  }
  return normalizeThemePatch(data.patch);
}

export function hasPersonalThemeOverride(patch: unknown): boolean {
  return Object.keys(normalizeThemePatch(patch)).length > 0;
}

export function loadPersonalThemePatch(storage: ThemeStorageLike): ThemePatch {
  try {
    const raw = storage.get(THEME_PREFERENCE_KEY, null);
    const parsed = parseStoredThemePreference(raw);
    if (raw && Object.keys(parsed).length === 0) {
      // 清理历史无标记缓存
      storage.remove(THEME_PREFERENCE_KEY);
    }
    return parsed;
  } catch {
    return {};
  }
}

export function savePersonalThemePatch(storage: ThemeStorageLike, patch: unknown): ThemePatch {
  const clean = normalizeThemePatch(patch);
  try {
    if (Object.keys(clean).length === 0) {
      storage.remove(THEME_PREFERENCE_KEY);
    } else {
      const stored: StoredThemePreference = {
        version: THEME_PREFERENCE_VERSION,
        userCustomized: true,
        patch: clean,
      };
      storage.set(THEME_PREFERENCE_KEY, stored, null);
    }
  } catch {
    // 存储不可用时仅内存生效
  }
  return clean;
}

export function clearPersonalThemePatch(storage: ThemeStorageLike): void {
  try {
    storage.remove(THEME_PREFERENCE_KEY);
  } catch {
    // ignore
  }
}

/** 字段级合并个人 patch（仅追加用户显式修改过的字段） */
export function mergePersonalThemePatch(current: unknown, patch: unknown): ThemePatch {
  return normalizeThemePatch({ ...normalizeThemePatch(current), ...normalizeThemePatch(patch) });
}

/** 代码基线 → 服务端 theme* 配置形态（供 ThemeSetting「恢复出厂默认」回填表单） */
export function baselineToThemeForm(): ServerThemeConfig {
  const base = getThemeBaseline();
  return {
    themeDarkTheme: base.darkTheme ? 'dark' : 'light',
    themeAppTheme: base.appTheme,
    themeNavTheme: base.navTheme,
    themeNavMode: base.navMode,
    themeHeaderFixed: base.headerFixed,
    themeHeaderReload: base.headerReload,
    themeMultiTabsShow: base.multiTabsShow,
    themeMultiTabsFixed: base.multiTabsFixed,
    themeCrumbsShow: base.crumbsShow,
    themeCrumbsShowIcon: base.crumbsShowIcon,
    themeIsPageAnimate: base.isPageAnimate,
    themePageAnimateType: base.pageAnimateType,
  };
}

/** 主题表单 → 服务端提交 payload（仅 theme* 键，保证类型正确） */
export function themeFormToServerConfig(form: Record<string, any>): ServerThemeConfig {
  const safePatch = normalizeThemePatch({
    darkTheme: form.themeDarkTheme === 'dark',
    appTheme: form.themeAppTheme,
    navTheme: form.themeNavTheme,
    navMode: form.themeNavMode,
    headerFixed: form.themeHeaderFixed,
    headerReload: form.themeHeaderReload,
    multiTabsShow: form.themeMultiTabsShow,
    multiTabsFixed: form.themeMultiTabsFixed,
    crumbsShow: form.themeCrumbsShow,
    crumbsShowIcon: form.themeCrumbsShowIcon,
    isPageAnimate: form.themeIsPageAnimate,
    pageAnimateType: form.themePageAnimateType,
  });
  const base = getThemeBaseline();
  const res = {
    darkTheme: safePatch.darkTheme ?? base.darkTheme,
    appTheme: safePatch.appTheme ?? base.appTheme,
    navTheme: safePatch.navTheme ?? base.navTheme,
    navMode: safePatch.navMode ?? base.navMode,
    headerFixed: safePatch.headerFixed ?? base.headerFixed,
    headerReload: safePatch.headerReload ?? base.headerReload,
    multiTabsShow: safePatch.multiTabsShow ?? base.multiTabsShow,
    multiTabsFixed: safePatch.multiTabsFixed ?? base.multiTabsFixed,
    crumbsShow: safePatch.crumbsShow ?? base.crumbsShow,
    crumbsShowIcon: safePatch.crumbsShowIcon ?? base.crumbsShowIcon,
    isPageAnimate: safePatch.isPageAnimate ?? base.isPageAnimate,
    pageAnimateType: safePatch.pageAnimateType ?? base.pageAnimateType,
  };
  if (res.navMode === 'horizontal' && res.navTheme === 'light') res.navTheme = 'dark';
  return {
    themeDarkTheme: res.darkTheme ? 'dark' : 'light',
    themeAppTheme: res.appTheme,
    themeNavTheme: res.navTheme,
    themeNavMode: res.navMode,
    themeHeaderFixed: res.headerFixed,
    themeHeaderReload: res.headerReload,
    themeMultiTabsShow: res.multiTabsShow,
    themeMultiTabsFixed: res.multiTabsFixed,
    themeCrumbsShow: res.crumbsShow,
    themeCrumbsShowIcon: res.crumbsShowIcon,
    themeIsPageAnimate: res.isPageAnimate,
    themePageAnimateType: res.pageAnimateType,
  };
}
