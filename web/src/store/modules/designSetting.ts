import { defineStore } from 'pinia';
import { store } from '@/store';
import designSetting from '@/settings/designSetting';
import { createStorage } from '@/utils/Storage';
import { DESIGN_SETTING } from '@/store/mutation-types';

const { darkTheme, appTheme, appThemeList } = designSetting;

const Storage = createStorage({ storage: localStorage });

interface DesignSettingState {
  //深色主题
  darkTheme: boolean;
  //系统风格
  appTheme: string;
  //系统内置风格
  appThemeList: string[];
}

// PersistedDesignSetting 本地存储中的主题偏好（只存用户可改的两项）。
interface PersistedDesignSetting {
  darkTheme?: boolean;
  appTheme?: string;
}

/**
 * 读取上次保存的主题设置。
 *
 * 主题是纯前端偏好（后端没有对应字段），必须落本地存储，否则刷新即回默认值。
 * 这里逐项做类型与取值范围校验：本地存储可能被手改或写入残缺数据，
 * 直接信任会让整站主题异常（例如 appTheme 传入非法颜色）。
 */
function readPersistedDesignSetting(): PersistedDesignSetting {
  const saved = Storage.get(DESIGN_SETTING, null) as PersistedDesignSetting | null;
  if (!saved || typeof saved !== 'object') {
    return {};
  }
  const out: PersistedDesignSetting = {};
  if (typeof saved.darkTheme === 'boolean') {
    out.darkTheme = saved.darkTheme;
  }
  if (typeof saved.appTheme === 'string' && appThemeList.includes(saved.appTheme)) {
    out.appTheme = saved.appTheme;
  }
  return out;
}

const persisted = readPersistedDesignSetting();

export const useDesignSettingStore = defineStore({
  id: 'app-design-setting',
  state: (): DesignSettingState => ({
    darkTheme: persisted.darkTheme ?? darkTheme,
    appTheme: persisted.appTheme ?? appTheme,
    appThemeList,
  }),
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
 * 绑定主题本地持久化（main.ts 在 setupStore 之后调用一次）。
 *
 * 用 $subscribe 而不是在组件里逐处 set：主题有三个写入点（深色开关 v-model、
 * 系统主题色点击、导航风格联动），集中订阅可避免漏写；同时不在组件卸载后失效。
 */
export function bindDesignSettingPersistence() {
  if (persistenceBound) {
    return;
  }
  persistenceBound = true;
  const s = useDesignSettingStore(store);
  const apply = () => {
    Storage.set(DESIGN_SETTING, { darkTheme: s.darkTheme, appTheme: s.appTheme });
    // 同步 <html data-theme>：index.html 的首屏预置脚本靠它判断，
    // 否则页内切换后该标记会停留在初始值，与真实主题不一致。
    document.documentElement.setAttribute('data-theme', s.darkTheme ? 'dark' : 'light');
    document.documentElement.style.colorScheme = s.darkTheme ? 'dark' : 'light';
  };
  apply();
  s.$subscribe(apply);
}
