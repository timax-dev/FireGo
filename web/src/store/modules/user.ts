import { defineStore } from 'pinia';
import { clearHandoffStorage, planeStorage } from '@/utils/plane';
import { useTabsViewStore } from '@/store/modules/tabsView';
import { clearLegacyTabsLocalStorage, clearTabsCache } from '@/utils/tabsCache';
import { store } from '@/store';
import {
  ACCESS_TOKEN,
  CURRENT_CONFIG,
  CURRENT_DICT,
  CURRENT_LOGIN_CONFIG,
  CURRENT_USER,
  IS_LOCKSCREEN,
  VIEW_TENANT_ID,
} from '@/store/mutation-types';
import { ResultEnum } from '@/enums/httpEnum';
import {
  getConfig,
  getLoginConfig,
  getUserInfo,
  handoffLogin,
  login,
  logout,
  mobileLogin,
  selectTenant,
  switchTenant,
} from '@/api/system/user';
import { isWechatBrowser } from '@/utils/is';
import { DeptTypeEnum } from '@/enums/deptEnum';
import { PLATFORM_TENANT_ID } from '@/enums/tenantEnum';
import { applyServerThemeDefaults } from '@/store/modules/projectSetting';
const initialUser = planeStorage.get(CURRENT_USER, null);

// 清理当前标签页的标签缓存并重置内存标签状态（登录/登出/切租户/Handoff 统一入口）
function resetTabsSession() {
  try {
    useTabsViewStore(store).resetTabs();
  } catch {
    // store 未初始化时忽略
  }
  try {
    clearTabsCache(window.sessionStorage);
  } catch {
    // 非浏览器环境忽略
  }
  clearLegacyTabsLocalStorage();
}

export interface UserInfoState {
  id: number;
  deptName: string;
  deptType: string;
  roleName: string;
  isSuper?: boolean;
  cityLabel: string;
  permissions: string[];
  username: string;
  realName: string;
  avatar: string;
  balance: number;
  integral: number;
  sex: number;
  qq: string;
  email: string;
  mobile: string;
  birthday: string;
  cityId: number;
  address: string;
  cash: {
    name: string;
    account: string;
    payeeCode: string;
  };
  createdAt: string;
  loginCount: number;
  lastLoginAt: string;
  lastLoginIp: string;
  openId: string;
  inviteCode: string;
  // 租户ID，0 为平台。由后端 /member/info 按登录上下文从数据库解析后下发，
  // 前端不得自行推断或改写（隔离一律以后端上下文为准）。
  tenantId: number;
  // 租户编码，平台身份为空串
  tenantCode: string;
  // 租户名称：/member/info 不下发，需要时经 /tenant/info 获取（租户端只读）
  tenantName?: string;
  // 全局/租户默认菜单与外观配置（个人配置优先，此值仅作兜底）
  defaultTheme?: Record<string, any>;
}

export interface ConfigState {
  domain: string;
  version: string;
  wsAddr: string;
  mode: string;
}

export interface LoginConfigState {
  loginRegisterSwitch: number;
  loginCaptchaSwitch: number;
  loginAutoOpenId: number;
  loginProtocol: string;
  loginPolicy: string;
  i18nSwitch: boolean;
  defaultLanguage: string;
  projectName: string;
}

export interface IUserState {
  token: string;
  username: string;
  realName: string;
  avatar: string;
  permissions: any[];
  info: UserInfoState | null;
  config: ConfigState | null;
  loginConfig: LoginConfigState | null;
  // 平台超管显式切换的目标租户ID，0 表示未切换。
  // G-07 已接入：请求层仅在 isImpersonating 时注入 X-Tenant-Id；
  // UI 经 applyViewTenant / confirmSwitchViewTenant 在顶部切换器、租户列表行操作与警示条退出中调用 setViewTenantId。
  viewTenantId: number;
  // 新窗口代理身份：来自票据兑换响应，不属于旧 X-Tenant-Id 代管模式。
  impersonatorName: string;
  impersonateMode: string;
  tenantName: string;
}

export const useUserStore = defineStore({
  id: 'app-member',
  state: (): IUserState => ({
    token: planeStorage.get(ACCESS_TOKEN, ''),
    username: '',
    realName: '',
    avatar: '',
    permissions: [],
    info: planeStorage.get(CURRENT_USER, null),
    config: planeStorage.get(CURRENT_CONFIG, null),
    loginConfig: planeStorage.get(CURRENT_LOGIN_CONFIG, null),
    viewTenantId: Number(planeStorage.get(VIEW_TENANT_ID, 0)) || 0,
    impersonatorName: initialUser?.impersonatorName || '',
    impersonateMode: initialUser?.impersonateMode || '',
    tenantName: initialUser?.tenantName || '',
  }),
  getters: {
    getToken(): string {
      return this.token;
    },
    getAvatar(): string {
      return this.avatar;
    },
    getUsername(): string {
      return this.username;
    },
    getRealName(): string {
      return this.realName;
    },
    getPermissions(): [any][] {
      return this.permissions;
    },
    getUserInfo(): UserInfoState | null {
      return this.info;
    },
    getConfig(): ConfigState | null {
      return this.config;
    },
    getLoginConfig(): LoginConfigState | null {
      return this.loginConfig;
    },
    isCompanyDept(): boolean {
      return this.info?.deptType == DeptTypeEnum.Company;
    },
    isTenantDept(): boolean {
      return this.info?.deptType == DeptTypeEnum.Tenant;
    },
    isMerchantDept(): boolean {
      return this.info?.deptType == DeptTypeEnum.Merchant;
    },
    isUserDept(): boolean {
      return this.info?.deptType == DeptTypeEnum.User;
    },
    // 当前登录者所属租户ID（平台为 0）。取自后端下发值，非本地推断。
    // 注意：身份未加载时此 getter 返回 0 仅供展示兼容，
    // 安全判定一律走 isPlatformView / hasTenantIdentity，不得直接用本值等于 0 判平台。
    getTenantId(): number {
      return this.info?.tenantId ?? PLATFORM_TENANT_ID;
    },
    // 身份是否已由后端确认（tenantId 已下发）。
    // 多租户 fail-closed：身份未知时不得当作平台用户，否则守卫与代管设置会 fail-open。
    hasTenantIdentity(): boolean {
      return typeof this.info?.tenantId === 'number';
    },
    getTenantCode(): string {
      return this.info?.tenantCode ?? '';
    },
    getViewTenantId(): number {
      return this.viewTenantId;
    },
    // 平台视图：身份已确认 且 本身是平台用户(tenantId=0) 且 未切换到任何租户。
    // 身份未加载时返回 false（fail-closed），与后端元数据失败即拒绝的口径一致。
    isPlatformView(): boolean {
      return (
        this.hasTenantIdentity && this.getTenantId === PLATFORM_TENANT_ID && this.viewTenantId === 0
      );
    },
    // 是否处于「平台超管代管某租户」状态
    isImpersonating(): boolean {
      return (
        this.hasTenantIdentity && this.getTenantId === PLATFORM_TENANT_ID && this.viewTenantId > 0
      );
    },
  },
  actions: {
    setToken(token: string) {
      this.token = token;
    },
    setAvatar(avatar: string) {
      this.avatar = avatar;
    },
    setUsername(username: string) {
      this.username = username;
    },
    setRealName(realName: string) {
      this.realName = realName;
    },
    setPermissions(permissions: string[]) {
      this.permissions = permissions;
    },
    setUserInfo(info: UserInfoState | null) {
      this.info = info;
      // 身份确定后校正代管态：非平台身份（含身份未知）一律不得残留 viewTenantId。
      // 覆盖三种情形：不经 logout 直接换账号登录、本地存储被篡改、上一个平台账号的残留值。
      // 否则租户用户会带着旧代管态，待请求层接入 X-Tenant-Id 后即成越权隐患。
      const confirmedPlatform =
        typeof info?.tenantId === 'number' && info.tenantId === PLATFORM_TENANT_ID;
      if (!confirmedPlatform && this.viewTenantId !== 0) {
        this.viewTenantId = 0;
        planeStorage.remove(VIEW_TENANT_ID);
      }
    },
    setConfig(config: ConfigState | null) {
      this.config = config;
    },
    setLoginConfig(config: LoginConfigState | null) {
      this.loginConfig = config;
    },
    // 设置平台超管代管的目标租户。仅平台用户可设置；租户用户一律拒绝，
    // 防止本地存储被篡改后越权切换（后端亦一律忽略/拒绝非平台身份的切换）。
    // G-07 已接入请求层：仅平台代管态（isImpersonating）由拦截器注入 X-Tenant-Id。
    setViewTenantId(id: number) {
      if (!this.hasTenantIdentity || this.getTenantId !== PLATFORM_TENANT_ID) {
        return;
      }
      const target = Number(id) || 0;
      this.viewTenantId = target > 0 ? target : 0;
      planeStorage.set(VIEW_TENANT_ID, this.viewTenantId);
    },
    // 账号登录
    async login(userInfo) {
      return await this.handleLogin(login(userInfo));
    },
    // 手机号登录
    async mobileLogin(userInfo) {
      return await this.handleLogin(mobileLogin(userInfo));
    },
    // 登录阶段选择租户（P4-03）：签发 Token 并持久化
    async selectTenant(memberId: number, selectionToken: string) {
      return await this.handleLogin(selectTenant({ memberId, selectionToken }));
    },
    // 会话内切换租户：成功返回新 Token，需整页刷新（P4-03）
    async switchTenant(memberId: number) {
      const response = await switchTenant({ memberId });
      if ((response as any)?.code === ResultEnum.SUCCESS) {
        resetTabsSession();
      }
      return response;
    },
    // 一次性票据登录：仅在当前 Handoff 标签页保存 Token。
    async HandoffLogin(ticket: string) {
      return await this.handleLogin(handoffLogin(ticket));
    },
    async handleLogin(request: Promise<any>) {
      try {
        const response = await request;
        const { data, code } = response;
        if (code === ResultEnum.SUCCESS) {
          // 登录成功即清空标签页缓存与内存标签，默认只保留当前落地页
          resetTabsSession();
          const ex = 30 * 24 * 60 * 60 * 1000;
          planeStorage.set(ACCESS_TOKEN, data.token, ex);
          planeStorage.set(CURRENT_USER, data, ex);
          planeStorage.set(IS_LOCKSCREEN, false);
          this.setToken(data.token);
          this.setHandoffMeta(data);
          this.setUserInfo(data);
        }
        return Promise.resolve(response);
      } catch (e) {
        return Promise.reject(e);
      }
    },
    setHandoffMeta(data: any) {
      this.impersonatorName = data?.impersonatorName || '';
      this.impersonateMode = data?.impersonateMode || '';
      this.tenantName = data?.tenantName || '';
    },
    // 获取用户信息
    GetInfo() {
      const that: any = this;
      return new Promise((resolve, reject) => {
        getUserInfo()
          .then((res) => {
            const result = res as UserInfoState;
            if (result.permissions && result.permissions.length) {
              const permissionsList = result.permissions;
              that.setPermissions(permissionsList);
              that.setUserInfo(result);
              that.setAvatar(result.avatar);
              that.setUsername(result.username);
              that.setRealName(result.realName);
              if (result.defaultTheme) {
                applyServerThemeDefaults(result.defaultTheme);
              }
              planeStorage.set(CURRENT_USER, result);
            } else {
              reject(new Error('getInfo: permissionsList must be a non-null array !'));
            }
            resolve(result);
          })
          .catch((error) => {
            reject(error);
          });
      });
    },
    // 获取基础配置
    GetConfig() {
      const that = this;
      return new Promise((resolve, reject) => {
        getConfig()
          .then((res) => {
            const result = res;
            that.setConfig(result);
            planeStorage.set(CURRENT_CONFIG, result);
            resolve(res);
          })
          .catch((error) => {
            reject(error);
          });
      });
    },
    // 获取登录配置
    LoadLoginConfig: function () {
      const that = this;
      return new Promise((resolve, reject) => {
        getLoginConfig()
          .then((res) => {
            const result = res as unknown as LoginConfigState;
            that.setLoginConfig(result);
            planeStorage.set(CURRENT_LOGIN_CONFIG, result);
            resolve(res);
          })
          .catch((error) => {
            reject(error);
          });
      });
    },
    // 是否允许获取微信openid
    allowWxOpenId(): boolean {
      if (!isWechatBrowser()) {
        return false;
      }

      if (this.loginConfig !== null && this.loginConfig.loginAutoOpenId !== 1) {
        return false;
      }
      return this.info === null || this.info.openId === '';
    },
    clearLocalSession() {
      const wasImpersonating = !!this.impersonateMode;
      this.setToken('');
      this.setPermissions([]);
      this.setUserInfo(null);
      this.viewTenantId = 0;
      this.setHandoffMeta(null);
      [
        ACCESS_TOKEN,
        CURRENT_USER,
        CURRENT_CONFIG,
        CURRENT_LOGIN_CONFIG,
        CURRENT_DICT,
        VIEW_TENANT_ID,
        IS_LOCKSCREEN,
      ].forEach((key) => planeStorage.remove(key));
      resetTabsSession();
      if (wasImpersonating) {
        clearHandoffStorage();
      }
    },
    // 登出。只读代理的服务端 logout 可能被写守卫拒绝，也必须清理本标签页。
    async logout() {
      try {
        const response = await logout();
        const { code } = response;
        if (code === ResultEnum.SUCCESS || this.impersonateMode) {
          this.clearLocalSession();
        }
        return Promise.resolve(response);
      } catch (e) {
        if (this.impersonateMode) {
          this.clearLocalSession();
        }
        return Promise.reject(e);
      }
    },
  },
});

// Need to be used outside the setup
export function useUserStoreWidthOut() {
  return useUserStore(store);
}
