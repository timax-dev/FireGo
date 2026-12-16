import { h, ref } from 'vue';
import { NTag } from 'naive-ui';
import type { FormRules } from 'naive-ui';
import { cloneDeep } from 'lodash-es';
import type { FormSchema } from '@/components/Form';
import { useDictStore } from '@/store/modules/dict';

const dict = useDictStore();

export class State {
  public id = 0;
  public pid = 0;
  public level = 1;
  public tree = '';
  public name = '';
  public code = '';
  public menuType = 1;
  public linkUrl = '';
  public icon = '';
  public needApproval = 0;
  public approvalFlowKey = '';
  public showInNav = 1;
  public sort = 0;
  public status = 1;
  public remark = '';
  public createdAt = '';
  public updatedAt = '';
  public children: State[] = [];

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

export const rules: FormRules = {
  name: {
    required: true,
    trigger: ['blur', 'input'],
    type: 'string',
    message: '请输入栏目名称',
  },
  code: {
    required: true,
    trigger: ['blur', 'input'],
    type: 'string',
    message: '请输入栏目编码',
  },
};

export const schemas = ref<FormSchema[]>([
  {
    field: 'keyword',
    component: 'NInput',
    label: '关键字',
    componentProps: {
      placeholder: '栏目名称/编码',
    },
  },
  {
    field: 'status',
    component: 'NSelect',
    label: '状态',
    componentProps: {
      placeholder: '请选择状态',
      clearable: true,
      options: dict.getOption('sys_normal_disable'),
    },
  },
]);

function dictTag(type: string, value: any) {
  const tagType = dict.getType(type, value) as any;
  return h(
    NTag as any,
    { type: tagType, bordered: false, size: 'small' },
    { default: () => dict.getLabel(type, value) || String(value ?? '-') }
  );
}

export const columns = [
  { title: '栏目名称', key: 'name', align: 'left', width: 240 },
  { title: '栏目编码', key: 'code', align: 'left', width: 160 },
  {
    title: '栏目类型',
    key: 'menuType',
    align: 'left',
    width: 120,
    render(row: State) {
      return dictTag('cmsMenuType', row.menuType);
    },
  },
  {
    title: '审批策略',
    key: 'needApproval',
    align: 'left',
    width: 150,
    render(row: State) {
      return dictTag('cmsNeedApproval', row.needApproval);
    },
  },
  {
    title: '审批流',
    key: 'approvalFlowKey',
    align: 'left',
    width: 180,
    render(row: State) {
      return row.approvalFlowKey || '-';
    },
  },
  {
    title: '导航显示',
    key: 'showInNav',
    align: 'left',
    width: 100,
    render(row: State) {
      return row.showInNav === 1 ? '显示' : '隐藏';
    },
  },
  { title: '排序', key: 'sort', align: 'left', width: 80 },
  {
    title: '状态',
    key: 'status',
    align: 'left',
    width: 100,
    render(row: State) {
      return dictTag('sys_normal_disable', row.status);
    },
  },
  { title: '更新时间', key: 'updatedAt', align: 'left', width: 180 },
];

export function loadOptions() {
  dict.loadOptions([
    'cmsMenuType',
    'cmsNeedApproval',
    'cmsArticleStatus',
    'sys_normal_disable',
  ]);
}
