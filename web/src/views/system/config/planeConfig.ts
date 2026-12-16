// 系统配置双面分流 helper（DP3-02，Goal FG-UPG-DP3-2026Q4）
//
// 规则：
//   - 平台面可见全部 Tab（基本设置 + 邮件/短信/登录/提现/存储/地理位置/支付/微信）；
//   - 租户面（含 Handoff super/readonly）仅可见「基本设置」（key=1）与「菜单与外观」（key=2）；
//   - 租户 URL 强跳 ?type=4..11 必须回落到 type=1（且不发起任何平台分组请求）；
//   - BasicSetting 提交 payload：平台面保留全部 basic 字段；租户面仅 5 个可覆盖白名单键。

/** 与后端 tenantconf.overridableKeys 保持一致；任何新增键必须先加白名单再放开租户面提交 */
export const TENANT_OVERRIDABLE_BASIC_KEYS = [
  'basicName',
  'basicLogo',
  'basicCloseText',
  'basicIcpCode',
  'basicCopyright',
] as const;

/** 历史死字段（hotgo-pg.sql basic 分组里不存在，留下会让平台面保存报「暂不支持从前台添加变量」） */
export const BASIC_DEAD_KEYS = [
  'basicLoginCode',
  'basicRegisterSwitch',
  'basicCaptchaSwitch',
] as const;

/** 平台运维项（租户面隐藏，后端写也拒绝） */
export const PLATFORM_ONLY_BASIC_KEYS = [
  'basicDomain',
  'basicWsAddr',
  'basicSystemOpen',
] as const;

export interface ConfigTab {
  key: number;
  name: string;
  desc: string;
}

export const ALL_CONFIG_TABS: ConfigTab[] = [
  { name: '基本设置', desc: '系统常规设置', key: 1 },
  { name: '菜单与外观', desc: '全局默认菜单与外观配置（个人配置优先）', key: 2 },
  { name: '邮件设置', desc: '系统邮件设置', key: 4 },
  { name: '短信配置', desc: '短信验证码平台', key: 5 },
  { name: '登录注册', desc: '登录注册配置', key: 6 },
  { name: '提现配置', desc: '管理员提现规则配置', key: 7 },
  { name: '云存储', desc: '配置上传文件驱动', key: 8 },
  { name: '地理位置', desc: '配置地理位置工具', key: 9 },
  { name: '支付配置', desc: '支付宝/微信/QQ支付配置等', key: 10 },
  { name: '微信配置', desc: '公众号/开放平台/小程序配置等', key: 11 },
];

export const TENANT_ONLY_CONFIG_TABS: ConfigTab[] = [
  { name: '基本设置', desc: '系统常规设置', key: 1 },
  { name: '菜单与外观', desc: '全局默认菜单与外观配置（个人配置优先）', key: 2 },
];

/** 租户面允许访问的 Tab key 集合（4..11 平台分组一律强制回落 1） */
export const TENANT_ALLOWED_CONFIG_TABS = [1, 2] as const;

/** 可见 Tab 列表：平台面全量，租户面仅基本设置 + 菜单与外观 */
export function visibleConfigTabs(isPlatform: boolean): ConfigTab[] {
  return isPlatform ? ALL_CONFIG_TABS : TENANT_ONLY_CONFIG_TABS;
}

/** 把 URL query.type 规范成合法的当前面 Tab key；租户面仅放行 [1, 2]，其余（含 4..11）一律回落 1 */
export function normalizeConfigTab(rawType: string | number | undefined, isPlatform: boolean): number {
  if (isPlatform) {
    const numeric = Number(rawType);
    return ALL_CONFIG_TABS.some((tab) => tab.key === numeric) ? numeric : 1;
  }
  const numeric = Number(rawType);
  return (TENANT_ALLOWED_CONFIG_TABS as readonly number[]).includes(numeric) ? numeric : 1;
}

export interface BasicConfigForm {
  basicName: string;
  basicLogo: string;
  basicDomain?: string;
  basicWsAddr?: string;
  basicIcpCode: string;
  basicCopyright: string;
  basicCloseText: string;
  basicSystemOpen?: boolean;
  [key: string]: unknown;
}

/** 构造 basic 分组提交 payload：平台面保留全部字段（剔除死字段），租户面仅 5 个白名单键 */
export function buildBasicConfigPayload(form: BasicConfigForm, isPlatform: boolean): Record<string, unknown> {
  if (isPlatform) {
    const payload: Record<string, unknown> = {};
    for (const key of Object.keys(form)) {
      if ((BASIC_DEAD_KEYS as readonly string[]).includes(key)) continue;
      payload[key] = form[key];
    }
    return payload;
  }
  const payload: Record<string, unknown> = {};
  for (const key of TENANT_OVERRIDABLE_BASIC_KEYS) {
    if (key in form) {
      payload[key] = form[key];
    }
  }
  return payload;
}

/** 租户面表单隐藏字段判定 */
export function isPlatformOnlyBasicKey(key: string): boolean {
  return (PLATFORM_ONLY_BASIC_KEYS as readonly string[]).includes(key);
}
