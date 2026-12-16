/**
 * 平台超管「代管租户」的切换与全局刷新（G-07，对应前端实施方案 §4）。
 *
 * 设计口径：
 *   - 代管只改变「读视图」，真实登录身份仍是平台超管。后端 ApplyViewTenant 会校验
 *     平台身份 + 超管 + 目标租户有效（存在/启用/未到期），前端守卫只是双保险。
 *   - 切换后必须全局刷新：平台态的标签页、字典、配置缓存若继续沿用，会让用户
 *     在代管态看到平台数据，误判隔离范围。
 *   - 刷新采用整页重载（与切换语言、注销登录同一既有范式）：viewTenantId 已持久化，
 *     重载后路由守卫会重新拉取 /member/info、配置并重建路由，WebSocket 亦随之重连，
 *     一次性满足 §4.3 的全部要求，避免手工逐项清理留下死角。
 */
import { computed, ref } from 'vue';
import { store } from '@/store';
import { storage } from '@/utils/Storage';
import { CURRENT_CONFIG, CURRENT_DICT } from '@/store/mutation-types';
import { clearLegacyTabsLocalStorage, clearTabsCache } from '@/utils/tabsCache';
import { useUserStoreWidthOut } from '@/store/modules/user';
import { useTabsViewStore } from '@/store/modules/tabsView';
import { View } from '@/api/system/tenant';

// 切换目标。name 仅用于确认文案与警示条展示，不参与任何鉴权判定。
export interface ViewTenantTarget {
  id: number;
  name?: string;
}

// 代管目标名称缓存：警示条与顶部切换器共用，避免同一租户重复请求 /tenant/view。
// 名称纯展示用途，读取失败退化为「#ID」，不影响代管态判定与隔离。
const nameState = ref({ id: 0, name: '' });
let nameLoading = false;

export const viewTenantName = computed(() => nameState.value.name);

// 展示用名称：缓存命中返回租户名，否则返回「#ID」。
export function viewTenantLabel(id: number): string {
  return nameState.value.id === id && nameState.value.name ? nameState.value.name : `#${id}`;
}

export async function ensureViewTenantName(id: number): Promise<void> {
  if (!id || id <= 0) {
    nameState.value = { id: 0, name: '' };
    return;
  }
  if (nameState.value.id === id || nameLoading) return;
  nameLoading = true;
  nameState.value = { id, name: '' };
  try {
    const res: any = await View({ id });
    nameState.value = { id, name: res?.name || '' };
  } catch (e) {
    nameState.value = { id, name: '' };
  } finally {
    nameLoading = false;
  }
}

/**
 * 清空业务标签页与身份相关缓存后整页重载。
 * 字典/配置缓存必须清除：它们按平台态加载，代管态需按目标租户重新下发。
 */
export function refreshViewTenantContext(): void {
  const tabsViewStore = useTabsViewStore(store);
  tabsViewStore.resetTabs();
  clearTabsCache(window.sessionStorage);
  clearLegacyTabsLocalStorage();
  storage.remove(CURRENT_DICT);
  storage.remove(CURRENT_CONFIG);
  location.reload();
}

/**
 * 落地代管态并刷新。id<=0 表示退出代管。
 * setViewTenantId 对非平台身份是静默拒绝，故此处回读实际生效值，
 * 避免出现「提示切换成功但视图未变」的 fail-open 错觉。
 */
export function applyViewTenant(id: number): boolean {
  const userStore = useUserStoreWidthOut();
  const expected = Number(id) > 0 ? Number(id) : 0;
  userStore.setViewTenantId(expected);
  if (userStore.getViewTenantId !== expected) {
    window['$message']?.error('切换失败：仅平台身份可代管租户');
    return false;
  }
  refreshViewTenantContext();
  return true;
}

/**
 * 进入代管前的强制二次确认（§4.2）。取消不改变任何状态。
 */
export function confirmSwitchViewTenant(target: ViewTenantTarget): void {
  const userStore = useUserStoreWidthOut();
  if (!userStore.isPlatformView && !userStore.isImpersonating) {
    window['$message']?.warning('该功能仅平台管理员可用');
    return;
  }

  const id = Number(target?.id) || 0;
  if (id <= 0) {
    confirmExitViewTenant();
    return;
  }
  if (userStore.getViewTenantId === id) {
    window['$message']?.info('当前已在代管该租户');
    return;
  }

  const name = target?.name || `#${id}`;
  window['$dialog']?.warning({
    title: '进入租户代管',
    content: `即将以平台身份代管租户「${name}」，期间所有查询/导出将限定为该租户数据，操作会被审计。确认进入？`,
    positiveText: '确认进入',
    negativeText: '取消',
    onPositiveClick: () => applyViewTenant(id),
  });
}

/**
 * 退出代管。同样二次确认，避免误点后用户以为仍在代管态。
 */
export function confirmExitViewTenant(): void {
  const userStore = useUserStoreWidthOut();
  if (!userStore.isImpersonating) {
    return;
  }
  window['$dialog']?.info({
    title: '退出代管',
    content: '退出后将恢复平台视图，可查看全部租户数据。确认退出代管？',
    positiveText: '确认退出',
    negativeText: '取消',
    onPositiveClick: () => applyViewTenant(0),
  });
}