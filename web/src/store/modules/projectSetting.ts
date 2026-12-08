import { defineStore } from 'pinia';
import { store } from '@/store';
import projectSetting from '@/settings/projectSetting';
import { animates } from '@/settings/animateSetting';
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

// 面板可选值白名单。本地存储可能被手改或写入残缺数据，
// 只接受这些值，避免非法值导致布局塌陷（例如 navMode 未知 → 三个分支都不渲染）。
const NAV_MODES = ['vertical', 'horizontal', 'horizontal-mix', 'double-column'];
const NAV_THEMES = ['dark', 'light', 'header-dark'];
const ANIMATE_TYPES = animates.map((i) => i.value);

/**
 * 用户可调的项目外观配置（ProjectSetting 面板里的全部开关）。
 *
 * 只持久化这些「用户改过就应记住」的项：
 *   - isMobile 是运行时探测结果，持久化会让错误的移动端判定一直生效；
 *   - permissionMode 由构建配置决定，不允许前端覆盖；
 *   - 各种宽度/背景色属于设计默认值，改它们应走代码而非运行时。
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

const isBool = (v: unknown): v is boolean => typeof v === 'boolean';

function readPersisted(): PersistedProjectSetting {
  const raw = Storage.get(PROJECT_THEME_SETTING, null) as PersistedProjectSetting | null;
  if (!raw || typeof raw !== 'object') {
    return {};
  }
  const out: PersistedProjectSetting = {};

  if (typeof raw.navMode === 'string' && NAV_MODES.includes(raw.navMode)) out.navMode = raw.navMode;
  if (typeof raw.navTheme === 'string' && NAV_THEMES.includes(raw.navTheme))
    out.navTheme = raw.navTheme;
  if (isBool(raw.showFooter)) out.showFooter = raw.showFooter;
  if (isBool(raw.isPageAnimate)) out.isPageAnimate = raw.isPageAnimate;
  if (typeof raw.pageAnimateType === 'string' && ANIMATE_TYPES.includes(raw.pageAnimateType)) {
    out.pageAnimateType = raw.pageAnimateType;
  }

  const h = raw.headerSetting;
  if (h && typeof h === 'object') {
    const v: PersistedProjectSetting['headerSetting'] = {};
    if (isBool(h.fixed)) v.fixed = h.fixed;
    if (isBool(h.isReload)) v.isReload = h.isReload;
    if (Object.keys(v).length) out.headerSetting = v;
  }
  const t = raw.multiTabsSetting;
  if (t && typeof t === 'object') {
    const v: PersistedProjectSetting['multiTabsSetting'] = {};
    if (isBool(t.show)) v.show = t.show;
    if (isBool(t.fixed)) v.fixed = t.fixed;
    if (Object.keys(v).length) out.multiTabsSetting = v;
  }
  const c = raw.crumbsSetting;
  if (c && typeof c === 'object') {
    const v: PersistedProjectSetting['crumbsSetting'] = {};
    if (isBool(c.show)) v.show = c.show;
    if (isBool(c.showIcon)) v.showIcon = c.showIcon;
    if (Object.keys(v).length) out.crumbsSetting = v;
  }
  return out;
}

const persisted = readPersisted();

// buildInitialState 以 settings/projectSetting.ts 为基线，用已保存的偏好覆盖。
// 只做浅层字段合并：嵌套对象按「默认值 + 已存偏好」逐项展开，避免缺字段变成 undefined。
function buildInitialState(): ProjectSettingState {
  const mode = persisted.navMode ?? navMode;
  return {
    navMode: mode,
    navTheme: persisted.navTheme ?? navTheme,
    isMobile,
    headerSetting: { ...headerSetting, ...(persisted.headerSetting ?? {}) },
    showFooter: persisted.showFooter ?? showFooter,
    // mixMenu 不是独立配置，而是由 navMode 派生：只有「顶部菜单混合模式」需要分割菜单，
    // 其余模式一律关闭。若允许它独立持久化，用户把它关掉后混合模式会退化成单栏，
    // 看起来与「左侧菜单模式」完全一样（这正是本次要修的 bug）。
    menuSetting: { ...menuSetting, mixMenu: mode === 'horizontal-mix' },
    multiTabsSetting: { ...multiTabsSetting, ...(persisted.multiTabsSetting ?? {}) },
    crumbsSetting: { ...crumbsSetting, ...(persisted.crumbsSetting ?? {}) },
    permissionMode,
    isPageAnimate: persisted.isPageAnimate ?? isPageAnimate,
    pageAnimateType: persisted.pageAnimateType ?? pageAnimateType,
  };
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
  },
  actions: {
    setNavTheme(value: string): void {
      this.navTheme = value;
    },
    setIsMobile(value: boolean): void {
      this.isMobile = value;
    },
    // 切换导航模式。
    //
    // 只有「离开 horizontal-mix」时才需要关掉 mixMenu：mixMenu 只对混合模式有意义，
    // 留着会让其他模式的分支判断带上无关状态。而进入 horizontal-mix 时必须主动打开它——
    // 混合模式的「顶栏一级 + 左侧二级」整套渲染都挂在 mixMenu=true 上，
    // 若在这里无条件置 false，混合模式会退化成和左侧菜单模式完全一样的单栏布局。
    // 不改 headerSetting.fixed：双栏的「固定顶栏=false」由 getHeaderSetting getter 派生，
    // 写真实配置会让切回顶部菜单模式后顶栏永久不固定。
    setNavMode(mode: string): void {
      this.navMode = mode;
      this.menuSetting.mixMenu = mode === 'horizontal-mix';
    },
    // 回填已保存的项目配置
    setAllSettings(ps: ProjectSettingState): void {
      this.navMode = ps.navMode;
      this.navTheme = ps.navTheme;
      this.isMobile = ps.isMobile;
      this.headerSetting = ps.headerSetting;
      this.showFooter = ps.showFooter;
      this.menuSetting = ps.menuSetting;
      this.menuSetting.mixMenu = this.navMode === 'horizontal-mix';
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
 * 绑定项目外观配置的本地持久化（main.ts 在 setupStore 之后调用一次）。
 *
 * 必须持久化 navMode 等全部面板开关，而不是只存 navTheme：
 * 用户把导航改成「顶部菜单模式」后刷新会回到默认的双栏模式，原因就是 navMode 从未落盘。
 * 用 $subscribe 集中订阅，覆盖面板里 navMode / navTheme / 各 n-switch 的所有写入点。
 */
export function bindProjectThemePersistence() {
  if (persistenceBound) {
    return;
  }
  persistenceBound = true;
  const s = useProjectSettingStore(store);
  const persist = () => {
    const snapshot: PersistedProjectSetting = {
      navMode: s.navMode,
      navTheme: s.navTheme,
      showFooter: s.showFooter,
      isPageAnimate: s.isPageAnimate,
      pageAnimateType: s.pageAnimateType,
      headerSetting: { fixed: s.headerSetting.fixed, isReload: s.headerSetting.isReload },
      multiTabsSetting: { show: s.multiTabsSetting.show, fixed: s.multiTabsSetting.fixed },
      crumbsSetting: { show: s.crumbsSetting.show, showIcon: s.crumbsSetting.showIcon },
    };
    Storage.set(PROJECT_THEME_SETTING, snapshot);
  };
  persist();
  s.$subscribe(persist);
}
