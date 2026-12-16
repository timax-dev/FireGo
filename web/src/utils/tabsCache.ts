// 多标签页缓存作用域 helper（UPG-UX1 / UX1-02 需求 4）
//
// 目标：消除 TagsView 直接读写全局长期 localStorage（TABS_ROUTES）导致的历史标签残留。
//   - 缓存迁出 localStorage，统一使用当前浏览器标签页隔离的 sessionStorage；
//   - 缓存带归属作用域签名（plane + tenantId + memberId）；
//   - 仅同一标签页内刷新且签名完全一致时恢复；换账号/换租户/换平面/新会话均忽略并仅返回当前页；
//   - 提供旧版 localStorage 脏键清理 helper。

export const TABS_CACHE_KEY = 'FIREGO-TABS-CACHE';
export const TABS_CACHE_VERSION = 1;
export const LEGACY_TABS_STORAGE_KEY = 'TABS-ROUTES';

export interface TabsScope {
  plane: string;
  tenantId: number;
  memberId: number;
}

export interface TabsCacheStorage {
  getItem(key: string): string | null;
  setItem(key: string, value: string): void;
  removeItem(key: string): void;
}

export interface TabsCacheRecord {
  version: number;
  scope: TabsScope;
  tabs: any[];
}

export function buildTabsScope(
  plane: string | null | undefined,
  tenantId: number | string | null | undefined,
  memberId: number | string | null | undefined,
): TabsScope {
  const normalizedPlane = String(plane ?? 'legacy') || 'legacy';
  const normalizedTenant = Number(tenantId);
  const normalizedMember = Number(memberId);
  return {
    plane: normalizedPlane,
    tenantId: Number.isFinite(normalizedTenant) ? normalizedTenant : 0,
    memberId: Number.isFinite(normalizedMember) ? normalizedMember : 0,
  };
}

export function isSameTabsScope(a: unknown, b: unknown): boolean {
  if (!a || !b || typeof a !== 'object' || typeof b !== 'object') return false;
  const sa = a as TabsScope;
  const sb = b as TabsScope;
  return sa.plane === sb.plane && sa.tenantId === sb.tenantId && sa.memberId === sb.memberId;
}

export function serializeTabsCache(scope: TabsScope, tabs: any[]): string {
  const record: TabsCacheRecord = {
    version: TABS_CACHE_VERSION,
    scope: buildTabsScope(scope?.plane, scope?.tenantId, scope?.memberId),
    tabs: Array.isArray(tabs) ? tabs : [],
  };
  return JSON.stringify(record);
}

export function parseTabsCache(raw: string | null | undefined, scope: TabsScope): any[] {
  if (!raw) return [];
  try {
    const data = JSON.parse(raw);
    if (!data || typeof data !== 'object') return [];
    if (data.version !== TABS_CACHE_VERSION) return [];
    if (!isSameTabsScope(data.scope, scope)) return [];
    return Array.isArray(data.tabs) ? data.tabs : [];
  } catch {
    return [];
  }
}

export function readTabsCache(storage: TabsCacheStorage, scope: TabsScope): any[] {
  try {
    return parseTabsCache(storage.getItem(TABS_CACHE_KEY), scope);
  } catch {
    return [];
  }
}

export function saveTabsCache(storage: TabsCacheStorage, scope: TabsScope, tabs: any[]): void {
  try {
    storage.setItem(TABS_CACHE_KEY, serializeTabsCache(scope, tabs));
  } catch {
    // 隐私模式等存储不可用时静默忽略
  }
}

export function clearTabsCache(storage: TabsCacheStorage): void {
  try {
    storage.removeItem(TABS_CACHE_KEY);
  } catch {
    // ignore
  }
}

/** 清理旧版遗留在 localStorage 中的全局 TABS_ROUTES 脏键 */
export function clearLegacyTabsLocalStorage(): void {
  try {
    if (typeof localStorage !== 'undefined') {
      localStorage.removeItem(LEGACY_TABS_STORAGE_KEY);
    }
  } catch {
    // ignore
  }
}

/**
 * 解析当前标签页应恢复的标签列表。
 * 作用域任意维度不一致、缓存损坏或过滤后为空时，返回 [currentTab]（仅当前落地页）。
 */
export function resolveTabsForScope(
  storage: TabsCacheStorage,
  scope: TabsScope,
  currentTab: any,
  isValid?: (tab: any) => boolean,
): { restored: boolean; tabs: any[] } {
  const cached = readTabsCache(storage, scope);
  const valid = cached.filter((tab) => {
    if (!tab || typeof tab !== 'object') return false;
    if (isValid && !isValid(tab)) return false;
    return true;
  });
  if (valid.length === 0) {
    return { restored: false, tabs: [currentTab] };
  }
  return { restored: true, tabs: valid };
}
