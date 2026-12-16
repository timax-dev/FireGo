import { defineStore } from 'pinia';
import { store } from '@/store';
import designSetting from '@/settings/designSetting';
import { planeStorage } from '@/utils/plane';
import { storage as legacyStorage } from '@/utils/Storage';
import { DESIGN_SETTING } from '@/store/mutation-types';
import { loadPersonalThemePatch, mergeThemePreference } from '@/utils/themePreference';

const { appThemeList } = designSetting;

interface DesignSettingState {
  //深色主题
  darkTheme: boolean;
  //系统风格
  appTheme: string;
  //系统内置风格
  appThemeList: string[];
}

function buildInitialState(): DesignSettingState {
  // 初始仅「代码基线 + 当前平面个人覆盖」；服务端默认由 GetInfo 后的 applyServerThemeDefaults 注入
  const personalPatch = loadPersonalThemePatch(planeStorage);
  const resolved = mergeThemePreference(null, personalPatch);
  return {
    darkTheme: resolved.darkTheme,
    appTheme: resolved.appTheme,
    appThemeList,
  };
}

export const useDesignSettingStore = defineStore({
  id: 'app-design-setting',
  state: (): DesignSettingState => buildInitialState(),
  getters: {
    getDarkTheme(): boolean {
      return this.darkTheme;
    },
    getAppTheme(): string {
      return this.appTheme;
    },
    getAppThemeList(): string[] {
      return this.appThemeList;
    },
  },
  actions: {},
});

// Need to be used outside the setup
export function useDesignSettingWithOut() {
  return useDesignSettingStore(store);
}

let persistenceBound = false;

/**
 * 绑定主题同步（main.ts 在 setupStore 之后调用一次）。
 *
 * 关键红线（UPG-UX1）：启动/变更时绝不把默认基线写入个人覆盖键；
 * 此处仅同步 <html data-theme> 并清理历史遗留自动写入缓存。
 */
export function bindDesignSettingPersistence() {
  if (persistenceBound) {
    return;
  }
  persistenceBound = true;
  // 清理历史版本自动写入的整包主题缓存
  try {
    legacyStorage.remove(DESIGN_SETTING);
  } catch {
    // ignore
  }
  const s = useDesignSettingStore(store);
  const syncHtml = () => {
    // 同步 <html data-theme>：index.html 的首屏预置脚本靠它判断，
    // 否则页内切换后该标记会停留在初始值，与真实主题不一致。
    if (typeof document !== 'undefined') {
      document.documentElement.setAttribute('data-theme', s.darkTheme ? 'dark' : 'light');
      document.documentElement.style.colorScheme = s.darkTheme ? 'dark' : 'light';
    }
  };
  syncHtml();
  s.$subscribe(syncHtml);
}
