import { defineStore } from 'pinia';
import { RouteLocationNormalized } from 'vue-router';

/**
 * 是否是短暂中转/系统路由，不应该出现在多标签页中。
 * 刷新会先跳到 /redirect/:path，此时实际 name 是 RedirectSon；
 * 登录页和错误页同样不应固化为标签。
 */
export function isTransientTabsRoute(route: any): boolean {
  const name = typeof route?.name === 'string' ? route.name : '';
  const path = typeof route?.path === 'string' ? route.path : '';
  return (
    name.startsWith('Redirect') ||
    name.toLowerCase() === 'login' ||
    name.startsWith('ErrorPage') ||
    path === '/redirect' ||
    path.startsWith('/redirect/')
  );
}

export type RouteItem = Partial<RouteLocationNormalized> & {
  fullPath: string;
  path: string;
  name: string;
  hash: string;
  meta: object;
  params: object;
  query: object;
};

export type ITabsViewState = {
  tabsList: RouteItem[]; // 标签页
  signal: string; // 关闭信号
};

//保留固定路由
function retainAffixRoute(list: any[]) {
  return list.filter((item) => item?.meta?.affix ?? false);
}

export const useTabsViewStore = defineStore({
  id: 'app-tabs-view',
  state: (): ITabsViewState => ({
    tabsList: [],
    signal: '',
  }),
  getters: {},
  actions: {
    initTabs(routes) {
      // 初始化标签页，过滤历史遗留的中转路由标签
      this.tabsList = routes.filter((item) => !isTransientTabsRoute(item));
    },
    addTabs(route): boolean {
      // 添加标签页；刷新中转、登录、错误页不进入标签栏
      if (isTransientTabsRoute(route)) return false;
      const isExists = this.tabsList.some((item) => item.fullPath == route.fullPath);
      if (!isExists) {
        this.tabsList.push(route);
      }
      return true;
    },
    closeLeftTabs(route) {
      // 关闭左侧
      const index = this.tabsList.findIndex((item) => item.fullPath == route.fullPath);
      this.tabsList = this.tabsList.filter((item, i) => i >= index || (item?.meta?.affix ?? false));
    },
    closeRightTabs(route) {
      // 关闭右侧
      const index = this.tabsList.findIndex((item) => item.fullPath == route.fullPath);
      this.tabsList = this.tabsList.filter((item, i) => i <= index || (item?.meta?.affix ?? false));
    },
    closeOtherTabs(route) {
      // 关闭其他
      this.tabsList = this.tabsList.filter(
        (item) => item.fullPath == route.fullPath || (item?.meta?.affix ?? false)
      );
    },
    closeCurrentTab(route) {
      // 关闭当前页
      const index = this.tabsList.findIndex((item) => item.fullPath == route.fullPath);
      this.tabsList.splice(index, 1);
    },
    closeAllTabs() {
      // 关闭全部
      this.tabsList = retainAffixRoute(this.tabsList);
    },
    resetTabs() {
      // 重置标签页状态（登录/登出/切换租户/Handoff 时调用）
      this.tabsList = [];
      this.signal = '';
    },
    closeSignal(signal: string) {
      // 设置tab关闭信号， 1刷新 2关闭当前 3关闭其他 4关闭全部
      this.signal = signal;
    },
  },
});
