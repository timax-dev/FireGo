import { defineStore } from 'pinia';
import { store } from '@/store';
import projectSetting from '@/settings/projectSetting';
import { planeStorage } from '@/utils/plane';
import { storage as legacyStorage } from '@/utils/Storage';
import { PROJECT_THEME_SETTING } from '@/store/mutation-types';
import { useDesignSettingStore } from '@/store/modules/designSetting';
import {
  clearPersonalThemePatch,
  hasPersonalThemeOverride,
  loadPersonalThemePatch,
  mergePersonalThemePatch,
  mergeThemePreference,
  savePersonalThemePatch,
} from '@/utils/themePreference';
import type { ServerThemeConfig, ThemePatch } from '@/utils/themePreference';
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

/**
 * 用户可调的项目外观配置（ProjectSetting 面板里的全部开关）。
 * 持久化改为字段级个人覆盖（themePreference.ts），只记录用户显式操作过的字段；
 * 未操作的字段继续跟随服务端全局/租户默认，启动时绝不把代码基线写入个人覆盖键。
 */
interface PersistedProjectSetting {
  navMode?: string;
  navTheme?: string;
  showFooter?: boolean;
  isPageAnimate?: boolean;
  pageAnimateType?: string;
  headerSetting?: { fixed?: boolean; isReload?: boolean };
  multiTabsSetting?: { show?: boolean; fixed?: boolean };
  crumbsSetting?: { show?: boolean; showIcon?: boolean };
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
  // 服务端下发的全局/租户默认配置（member/info.defaultTheme），未下发时为 null
  serverThemeDefaults: ServerThemeConfig | null;
  // 当前平面用户的字段级个人覆盖 patch
  personalThemePatch: ThemePatch;
}

function buildInitialState(): ProjectSettingState {
  // 读取当前平面的个人覆盖（若为历史无标记缓存会被自动忽略/清理）
  const personalThemePatch = loadPersonalThemePatch(planeStorage);
  // 初始只合并「代码基线 + 个人覆盖」，服务端默认在 GetInfo 后经 applyServerThemeDefaults 注入
  const resolved = mergeThemePreference(null, personalThemePatch);
  return {
    navMode: resolved.navMode,
    navTheme: resolved.navTheme,
    isMobile,
    headerSetting: {
      ...headerSetting,
      fixed: resolved.headerFixed,
      isReload: resolved.headerReload,
    },
    showFooter,
    // mixMenu 不是独立配置，而是由 navMode 派生：只有「顶部菜单混合模式」需要分割菜单，
    // 其余模式一律关闭。若允许它独立持久化，用户把它关掉后混合模式会退化成单栏，
    // 看起来与「左侧菜单模式」完全一样。
    menuSetting: { ...menuSetting, mixMenu: resolved.navMode === 'horizontal-mix' },
    multiTabsSetting: {
      ...multiTabsSetting,
      show: resolved.multiTabsShow,
      fixed: resolved.multiTabsFixed,
    },
    crumbsSetting: { ...crumbsSetting, show: resolved.crumbsShow, showIcon: resolved.crumbsShowIcon },
    permissionMode,
    isPageAnimate: resolved.isPageAnimate,
    pageAnimateType: resolved.pageAnimateType,
    serverThemeDefaults: null,
    personalThemePatch,
  };
}

export const useProjectSettingStore = defineStore({
  id: 'app-project-setting',
  state: (): ProjectSettingState => buildInitialState(),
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
      return this.crumbsSetting;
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
    // 当前是否处于「个人配置优先」状态
    getIsPersonalThemeActive(): boolean {
      return hasPersonalThemeOverride(this.personalThemePatch);
    },
    getThemePreferenceSourceText(): string {
      return hasPersonalThemeOverride(this.personalThemePatch)
        ? '个人配置优先生效中'
        : '当前跟随系统默认配置';
    },
  },
  actions: {
    setNavTheme(value: string): void {
      this.navTheme = value;
    },
    setIsMobile(value: boolean): void {
      this.isMobile = value;
    },
    // 切换导航模式（兼容旧调用；不写个人覆盖，仅改运行时状态）
    setNavMode(mode: string): void {
      this.navMode = mode;
      this.menuSetting.mixMenu = mode === 'horizontal-mix';
    },
    // 回填已保存的项目配置
    setAllSettings(ps: PersistedProjectSetting | any): void {
      this.navMode = ps.navMode;
      this.navTheme = ps.navTheme;
      if (typeof ps.isMobile === 'boolean') this.isMobile = ps.isMobile;
      if (ps.headerSetting) this.headerSetting = ps.headerSetting;
      if (typeof ps.showFooter === 'boolean') this.showFooter = ps.showFooter;
      if (ps.menuSetting) this.menuSetting = ps.menuSetting;
      this.menuSetting.mixMenu = this.navMode === 'horizontal-mix';
      if (ps.multiTabsSetting) this.multiTabsSetting = ps.multiTabsSetting;
      if (ps.crumbsSetting) this.crumbsSetting = ps.crumbsSetting;
      if (ps.permissionMode) this.permissionMode = ps.permissionMode;
      if (typeof ps.isPageAnimate === 'boolean') this.isPageAnimate = ps.isPageAnimate;
      if (ps.pageAnimateType) this.pageAnimateType = ps.pageAnimateType;
    },
    // 将合并后的生效配置同步到 project/design 两个 store 与 <html data-theme>
    applyResolvedTheme(): void {
      const resolved = mergeThemePreference(this.serverThemeDefaults, this.personalThemePatch);
      const designStore = useDesignSettingStore(store);
      designStore.darkTheme = resolved.darkTheme;
      designStore.appTheme = resolved.appTheme;

      this.navMode = resolved.navMode;
      this.navTheme = resolved.navTheme;
      this.headerSetting = {
        ...this.headerSetting,
        fixed: resolved.headerFixed,
        isReload: resolved.headerReload,
      };
      this.multiTabsSetting = {
        ...this.multiTabsSetting,
        show: resolved.multiTabsShow,
        fixed: resolved.multiTabsFixed,
      };
      this.crumbsSetting = {
        ...this.crumbsSetting,
        show: resolved.crumbsShow,
        showIcon: resolved.crumbsShowIcon,
      };
      this.menuSetting = { ...this.menuSetting, mixMenu: resolved.navMode === 'horizontal-mix' };
      this.isPageAnimate = resolved.isPageAnimate;
      this.pageAnimateType = resolved.pageAnimateType;

      if (typeof document !== 'undefined') {
        document.documentElement.setAttribute('data-theme', resolved.darkTheme ? 'dark' : 'light');
        document.documentElement.style.colorScheme = resolved.darkTheme ? 'dark' : 'light';
      }
    },
    // GetInfo 后注入服务端全局/租户默认配置；仅覆盖未存在于个人 patch 的字段
    applyServerThemeDefaults(serverTheme: ServerThemeConfig | null): void {
      this.serverThemeDefaults = serverTheme ? { ...serverTheme } : null;
      this.applyResolvedTheme();
    },
    // 用户显式操作：以字段级 patch 写入个人覆盖，并持久化到当前平面隔离键
    updatePersonalThemePatch(patch: ThemePatch): void {
      const merged = mergePersonalThemePatch(this.personalThemePatch, patch);
      // 导航联动：horizontal 不支持 light，落盘前同样规范化
      if (merged.navMode === 'horizontal' && merged.navTheme === 'light') {
        merged.navTheme = 'dark';
      }
      this.personalThemePatch = savePersonalThemePatch(planeStorage, merged);
      this.applyResolvedTheme();
    },
    // 「恢复系统默认配置」：清除当前平面个人覆盖，立即应用 serverDefault
    resetPersonalThemeOverride(): void {
      clearPersonalThemePatch(planeStorage);
      this.personalThemePatch = {};
      this.applyResolvedTheme();
    },
  },
});

// Need to be used outside the setup
export function useProjectSettingStoreWithOut() {
  return useProjectSettingStore(store);
}

// GetInfo 成功后调用：同步服务端默认外观（个人配置优先，仅填充未自定义字段）
export function applyServerThemeDefaults(serverTheme: ServerThemeConfig | null): void {
  if (!serverTheme) return;
  const settingStore = useProjectSettingStore(store);
  settingStore.applyServerThemeDefaults(serverTheme);
}

let persistenceBound = false;

/**
 * 绑定项目外观配置持久化（main.ts 在 setupStore 之后调用一次）。
 *
 * 关键红线（UPG-UX1）：启动时绝不将代码基线默认值写入个人覆盖键。
 * 个人覆盖仅由用户在右上角 ProjectSetting.vue 显式操作时经
 * updatePersonalThemePatch 以字段级 patch 写入；此处仅做历史遗留自动写入缓存清理。
 */
export function bindProjectThemePersistence() {
  if (persistenceBound) {
    return;
  }
  persistenceBound = true;
  // 清理历史版本自动写入的整包布局缓存，避免旧缓存永久屏蔽服务端全局默认
  try {
    legacyStorage.remove(PROJECT_THEME_SETTING);
  } catch {
    // ignore
  }
}
