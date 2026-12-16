import { h, ref } from 'vue';
import { NTag } from 'naive-ui';
import type { FormSchema } from '@/components/Form';
import { useDictStore } from '@/store/modules/dict';

const dict = useDictStore();

export class DelegateState {
  public id = 0;
  public delegatorId: number | null = null;
  public delegatorName = '';
  public delegateeId: number | null = null;
  public delegateeName = '';
  public startTime: string | null = null;
  public endTime: string | null = null;
  public transferExisting = false;
  public source = 'self';
  public status = 1;
  public remark = '';
  public createdAt = '';
  public updatedAt = '';

  constructor(state?: Partial<DelegateState>) {
    if (state) Object.assign(this, state);
  }
}

export function newDelegateState(record?: Record<string, any> | null): DelegateState {
  return new DelegateState(record || {});
}

export const delegateRules = {
  delegateeId: {
    required: true,
    trigger: ['blur', 'change'],
    type: 'number',
    message: '请选择代理人',
  },
};

export const delegateSchemas = ref<FormSchema[]>([
  {
    field: 'keyword',
    component: 'NInput',
    label: '备注关键字',
    componentProps: { placeholder: '请输入备注关键字' },
  },
  {
    field: 'status',
    component: 'NSelect',
    label: '状态',
    componentProps: {
      placeholder: '请选择状态',
      clearable: true,
      options: dict.getOption('approvalDelegateStatus'),
    },
  },
]);

function statusTag(value: number) {
  const type = dict.getType('approvalDelegateStatus', value) as any;
  return h(
    NTag as any,
    { type, bordered: false, size: 'small' },
    { default: () => dict.getLabel('approvalDelegateStatus', value) || String(value ?? '-') }
  );
}

export const delegateColumns = [
  { title: 'ID', key: 'id', align: 'left', width: 70 },
  { title: '委托人', key: 'delegatorName', align: 'left', width: 120 },
  { title: '代理人', key: 'delegateeName', align: 'left', width: 120 },
  { title: '开始时间', key: 'startTime', align: 'left', width: 180 },
  { title: '结束时间', key: 'endTime', align: 'left', width: 180, render(row: DelegateState) { return row.endTime || '长期'; } },
  {
    title: '存量转交',
    key: 'transferExisting',
    align: 'left',
    width: 100,
    render(row: DelegateState) {
      return row.transferExisting ? '是' : '否';
    },
  },
  {
    title: '状态',
    key: 'status',
    align: 'left',
    width: 100,
    render(row: DelegateState) {
      return statusTag(row.status);
    },
  },
  { title: '备注', key: 'remark', align: 'left', width: 200 },
  { title: '创建时间', key: 'createdAt', align: 'left', width: 180 },
];

export function loadDelegateOptions() {
  dict.loadOptions(['approvalDelegateStatus', 'sys_normal_disable']);
}
