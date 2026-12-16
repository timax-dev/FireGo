import { h, ref } from 'vue';
import { NTag } from 'naive-ui';
import type { FormRules } from 'naive-ui';
import { cloneDeep } from 'lodash-es';
import type { FormSchema } from '@/components/Form';
import { useDictStore } from '@/store/modules/dict';

const dict = useDictStore();

export interface FlowNodeState {
  nodeKey: string;
  name: string;
  signMode: number;
  approverType: string;
  userIds: number[];
  roleIds: number[];
}

export class State {
  public id = 0;
  public flowKey = '';
  public name = '';
  public category = '';
  public description = '';
  public nodes: FlowNodeState[] = [];
  public nodesJson = '';
  public dslJson = '';
  public version = 1;
  public status = 1;
  public sort = 0;
  public createdAt = '';
  public updatedAt = '';

  constructor(state?: Partial<State>) {
    if (state) {
      Object.assign(this, state);
    }
  }
}

export function newState(state: State | Record<string, any> | null): State {
  if (state !== null) {
    const cloned = state instanceof State ? cloneDeep(state) : new State(state);
    if ((!cloned.nodes || cloned.nodes.length === 0) && cloned.nodesJson) {
      try {
        cloned.nodes = JSON.parse(cloned.nodesJson);
      } catch {
        cloned.nodes = [];
      }
    }
    return cloned;
  }
  return new State();
}

export const rules: FormRules = {
  flowKey: {
    required: true,
    trigger: ['blur', 'input'],
    type: 'string',
    message: '请输入流程标识',
  },
  name: {
    required: true,
    trigger: ['blur', 'input'],
    type: 'string',
    message: '请输入流程名称',
  },
};

export const schemas = ref<FormSchema[]>([
  {
    field: 'keyword',
    component: 'NInput',
    label: '关键字',
    componentProps: {
      placeholder: '流程标识/名称',
    },
  },
  {
    field: 'category',
    component: 'NInput',
    label: '分类',
    componentProps: {
      placeholder: '请输入流程分类',
    },
  },
  {
    field: 'status',
    component: 'NSelect',
    label: '状态',
    componentProps: {
      placeholder: '请选择状态',
      clearable: true,
      options: dict.getOption('approvalFlowStatus'),
    },
  },
]);

function statusTag(value: number) {
  const type = dict.getType('approvalFlowStatus', value) as any;
  return h(
    NTag as any,
    { type, bordered: false, size: 'small' },
    { default: () => dict.getLabel('approvalFlowStatus', value) || String(value) }
  );
}

export const columns = [
  { title: 'ID', key: 'id', align: 'left', width: 70 },
  { title: '流程标识', key: 'flowKey', align: 'left', width: 180 },
  { title: '流程名称', key: 'name', align: 'left', width: 200 },
  { title: '分类', key: 'category', align: 'left', width: 100 },
  {
    title: '审批环节',
    key: 'nodesJson',
    align: 'left',
    width: 260,
    render(row: State) {
      try {
        const nodes = JSON.parse(row.nodesJson || '[]');
        return nodes.map((n: FlowNodeState) => n.name).join(' → ') || '-';
      } catch {
        return '-';
      }
    },
  },
  { title: '版本', key: 'version', align: 'left', width: 80 },
  {
    title: '状态',
    key: 'status',
    align: 'left',
    width: 100,
    render(row: State) {
      return statusTag(row.status);
    },
  },
  {
    title: '更新时间',
    key: 'updatedAt',
    align: 'left',
    width: 180,
  },
];

export function loadOptions() {
  dict.loadOptions([
    'approvalFlowStatus',
    'approvalInstanceStatus',
    'approvalSignMode',
    'approvalBizType',
    'approvalApproverType',
    'sys_normal_disable',
  ]);
}
