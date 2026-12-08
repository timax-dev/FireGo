import { defineStore } from 'pinia';
import { store } from '@/store';
import projectSetting from '@/settings/projectSetting';
import { createStorage } from '@/utils/Storage';
import { PROJECT_THEME_SETTING } from '@/store/mutation-types';
import type { IheaderSetting, ImenuSetting, ImultiTabsSetting, IcrumbsSetting } from '/#/config';

const {
  navMode,
  navTheme,
  isMobile,
  headerSetting,
  showFooter,
  menuSetting,
  multiTabsSetting,
  crumbsSetting,
  permissionMode,
  isPageAnimate,
  pageAnimateType,
} = projectSetting;

const Storage = createStorage({ storage: localStorage });

// NAV_THEMES 合法导航风格（与 ProjectSetting 面板可选值一致）。
const NAV_THEMES = ['dark', 'light', 'header-dark'];

/**
 * 读取上次保存的导航风格。
 *
 * 深色主题开关会联动 navTheme（浅色内容配暗色顶栏），若只持久化 darkTheme 而不持久化
 * navTheme，刷新后会出现「深色内容 + 浅色侧边栏」的混搭。故两者一并保存。
 * 只接受白名单值，避免本地存储被手改后传入非法样式。
 */
function readPersistedNavTheme(): string {
  const saved = Storage.get(PROJECT_THEME_SETTING, null) as { navTheme?: string } | null;
  if (
    saved &&
    typeof saved === 'object' &&
    typeof saved.navTheme === 'string' &&
    NAV_THEMES.includes(saved.navTheme)
  ) {
    return saved.navTheme;
  }
  return navTheme;
}

interface ProjectSettingState {
  navMode: string; //导航模式
  navTheme: string; //导航风格
  headerSetting: IheaderSetting; //顶部设置
  showFooter: boolean; //页脚
  menuSetting: ImenuSetting; //多标签
  multiTabsSetting: ImultiTabsSetting; //多标签
  crumbsSetting: IcrumbsSetting; //面包屑
  permissionMode: string; //权限模式
  isPageAnimate: boolean; //是否开启路由动画
  pageAnimateType: string; //路由动画类型
  isMobile: boolean; // 是否处于移动端模式
}

export const useProjectSettingStore = defineStore({
  id: 'app-project-setting',
  state: (): ProjectSettingState => ({
    navMode: navMode,
    navTheme: readPersistedNavTheme(),
    isMobile,
    headerSetting,
    showFooter,
    menuSetting,
    multiTabsSetting,
    crumbsSetting,
    permissionMode,
    isPageAnimate,
    pageAnimateType,
  }),
  getters: {
    getNavMode(): string {
      return this.navMode;
    },
    getNavTheme(): string {
      return this.navTheme;
    },
    getIsMobile(): boolean {
      return this.isMobile;
    },
    getHeaderSetting(): object {
      if (this.navMode === 'double-column') {
        return { ...this.headerSetting, fixed: false };
      }
      return this.headerSetting;
    },
    getShowFooter(): boolean {
      return this.showFooter;
    },
    getMenuSetting(): object {
      if (this.navMode === 'double-column') {
        return { ...this.menuSetting, mixMenu: false };
      }
      return this.menuSetting;
    },
    getMultiTabsSetting(): object {
      return this.multiTabsSetting;
    },
    getCrumbsSetting(): object {
      return this.multiTabsSetting;
    },
    getPermissionMode(): string {
      return this.permissionMode;
    },
    getIsPageAnimate(): boolean {
      return this.isPageAnimate;
    },
    getPageAnimateType(): string {
      return this.pageAnimateType;
    },
  },
  actions: {
    setNavTheme(value: string): void {
      this.navTheme = value;
    },
    setIsMobile(value: boolean): void {
      this.isMobile = value;
    },
    // 切换导航模式；双栏同时关掉分割菜单和固定顶栏
    setNavMode(mode: string): void {
      this.navMode = mode;
      this.menuSetting.mixMenu = false;
      if (mode === 'double-column') {
        this.headerSetting.fixed = false;
      }
    },
    // 回填已保存的项目配置，双栏不保留分割菜单和固定顶栏
    setAllSettings(ps: ProjectSettingState): void {
      this.navMode = ps.navMode;
      this.navTheme = ps.navTheme;
      this.isMobile = ps.isMobile;
      this.headerSetting = ps.headerSetting;
      this.showFooter = ps.showFooter;
      this.menuSetting = ps.menuSetting;
      if (this.navMode === 'double-column') {
        this.menuSetting.mixMenu = false;
        this.headerSetting.fixed = false;
      }
      this.multiTabsSetting = ps.multiTabsSetting;
      this.crumbsSetting = ps.crumbsSetting;
      this.permissionMode = ps.permissionMode;
      this.isPageAnimate = ps.isPageAnimate;
      this.pageAnimateType = ps.pageAnimateType;
    },
  },
});

// Need to be used outside the setup
export function useProjectSettingStoreWithOut() {
  return useProjectSettingStore(store);
}

let persistenceBound = false;

/**
 * 绑定导航风格本地持久化（main.ts 在 setupStore 之后调用一次）。
 *
 * 面板里 navTheme 有多处赋值（深色开关联动、手动选择、横向模式兜底），
 * 集中订阅可避免漏写。
 */
export function bindProjectThemePersistence() {
  if (persistenceBound) {
    return;
  }
  persistenceBound = true;
  const s = useProjectSettingStore(store);
  s.$subscribe((_mutation, state) => {
    Storage.set(PROJECT_THEME_SETTING, { navTheme: state.navTheme });
  });
}
