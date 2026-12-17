import { h } from 'vue';
import { cloneDeep } from 'lodash-es';
import { NTag } from 'naive-ui';
import { FormSchema } from '@/components/Form';
import { defRangeShortcuts } from '@/utils/dateUtil';
import { renderOptionTag } from '@/utils';
import { useDictStore } from '@/store/modules/dict';
import { TENANT_STATUS_DICT, TenantStatusEnum } from '@/enums/tenantEnum';

const dict = useDictStore();

// 租户主数据状态。
// 注意：不含 tenantId —— 租户表自身的主键是 id，平台主数据无租户归属字段。
// config 为后端内部扩展配置，不在表单展示，但编辑时原样回传以免被清空。
export class State {
  public id = 0; // 租户ID
  public name = ''; // 租户名称
  public code = ''; // 租户编码
  public status = TenantStatusEnum.Enabled; // 状态：1启用 2停用
  public expireAt: string | null = null; // 到期时间，null 表示不限期
  public packageId = 0; // 套餐ID（兼容字段）
  public packageName = ''; // 套餐名称（兼容字段）
  public memberCount = 0; // 成员数（后端批量聚合）
  public memberLimit = 0; // 成员数上限，0 表示不限
  public roleCount = 0; // 角色数（后端批量聚合）
  public moduleCount = 0; // 已开通业务模块数
  public moduleNames: string[] = []; // 已开通业务模块名称列表
  public menuCount = 0; // 已开通菜单数
  public domain = ''; // 独立域名（域名路由待产品口径，当前仅存储）
  public config: any = null; // 租户扩展配置（内部字段，不展示）
  public remark = ''; // 备注
  public createdAt = ''; // 创建时间
  public updatedAt = ''; // 修改时间

  constructor(state?: Partial<State>) {
    if (state) {
      Object.assign(this, state);
    }
  }
}

export function newState(state: State | Record<string, any> | null): State {
  if (state !== null) {
    if (state instanceof State) {
      return cloneDeep(state);
    }
    return new State(state);
  }
  return new State();
}

// 表单验证规则。code 唯一性由后端校验，前端只做必填提示。
export const rules = {
  name: {
    required: true,
    trigger: ['blur', 'input'],
    type: 'string',
    message: '请输入租户名称',
  },
  code: {
    required: true,
    trigger: ['blur', 'input'],
    type: 'string',
    message: '请输入租户编码',
  },
  status: {
    required: true,
    trigger: ['blur', 'change'],
    type: 'number',
    message: '请选择状态',
  },
};

// 表格搜索表单。
// 隔离红线：不提供 tenantId 过滤项，平台端可见范围由后端上下文决定。
export const schemas: FormSchema[] = [
  {
    field: 'name',
    component: 'NInput',
    label: '租户名称',
    componentProps: {
      placeholder: '请输入租户名称',
    },
  },
  {
    field: 'code',
    component: 'NInput',
    label: '租户编码',
    componentProps: {
      placeholder: '请输入租户编码',
    },
  },
  {
    field: 'status',
    component: 'NSelect',
    label: '状态',
    defaultValue: null,
    componentProps: {
      placeholder: '请选择状态',
      options: dict.getOption(TENANT_STATUS_DICT),
    },
  },
  {
    field: 'createdAt',
    component: 'NDatePicker',
    label: '创建时间',
    componentProps: {
      type: 'datetimerange',
      clearable: true,
      shortcuts: defRangeShortcuts(),
    },
  },
  {
    // 到期区间：可选过去区间以筛出「已到期」租户。不限期租户不在任何区间内。
    field: 'expireAt',
    component: 'NDatePicker',
    label: '到期时间',
    componentProps: {
      type: 'datetimerange',
      clearable: true,
      shortcuts: defRangeShortcuts(),
    },
  },
];

// 到期时间渲染：null 为不限期；已过期给出醒目标记便于运维排查
export function renderExpireAt(row: State) {
  if (!row.expireAt) {
    return h(NTag, { size: 'small', type: 'success', bordered: false }, { default: () => '长期有效' });
  }
  const raw = String(row.expireAt).trim();
  const ts = new Date(raw.includes('T') ? raw : raw.replace(/-/g, '/')).getTime();
  const expired = Number.isFinite(ts) && ts < Date.now();
  if (expired) {
    return h(
      NTag,
      { size: 'small', type: 'error', bordered: false },
      { default: () => `${row.expireAt}（已到期）` }
    );
  }
  return row.expireAt;
}

// 表格列
export const columns = [
  {
    title: '租户ID',
    key: 'id',
    align: 'left',
    width: 90,
  },
  {
    title: '租户名称',
    key: 'name',
    align: 'left',
    width: 180,
  },
  {
    title: '租户编码',
    key: 'code',
    align: 'left',
    width: 150,
  },
  {
    title: '状态',
    key: 'status',
    align: 'left',
    width: 90,
    render(row: State) {
      return renderOptionTag(TENANT_STATUS_DICT, row.status);
    },
  },
  {
    title: '到期时间',
    key: 'expireAt',
    align: 'left',
    width: 220,
    render(row: State) {
      return renderExpireAt(row);
    },
  },
  {
    title: '已开通模块',
    key: 'moduleNames',
    align: 'left',
    width: 240,
    render(row: State) {
      const names = row.moduleNames ?? [];
      if (!names.length) return `0 个模块（${row.menuCount ?? 0} 项菜单）`;
      return `${names.join(' / ')}（${row.menuCount ?? 0} 项菜单）`;
    },
  },
  {
    title: '成员/上限',
    key: 'memberCount',
    align: 'left',
    width: 120,
    render(row: State) {
      const limit = row.memberLimit && row.memberLimit > 0 ? row.memberLimit : '不限';
      return `${row.memberCount ?? 0} / ${limit}`;
    },
  },
  {
    title: '角色数',
    key: 'roleCount',
    align: 'left',
    width: 90,
    render(row: State) {
      return row.roleCount ?? 0;
    },
  },
  {
    title: '独立域名',
    key: 'domain',
    align: 'left',
    width: 180,
    render(row: State) {
      return row.domain || '-';
    },
  },
  {
    title: '创建时间',
    key: 'createdAt',
    align: 'left',
    width: 180,
  },
];

// 加载字典数据选项
export function loadOptions() {
  dict.loadOptions([TENANT_STATUS_DICT]);
}