import { h, ref } from 'vue';
import { NTag } from 'naive-ui';
import type { FormSchema } from '@/components/Form';
import { useDictStore } from '@/store/modules/dict';

const dict = useDictStore();

export const schemas = ref<FormSchema[]>([
  {
    field: 'keyword',
    component: 'NInput',
    label: '关键字',
    componentProps: {
      placeholder: '单据标题/流程名称/实例ID',
    },
  },
]);

function statusTag(type: string, value: any) {
  const tagType = dict.getType(type, value) as any;
  return h(
    NTag as any,
    { type: tagType, bordered: false, size: 'small' },
    { default: () => dict.getLabel(type, value) || String(value ?? '-') }
  );
}

export const taskColumns = [
  { title: '任务节点', key: 'nodeName', align: 'left', width: 160 },
  { title: '单据标题', key: 'bizTitle', align: 'left', width: 240 },
  { title: '业务类型', key: 'bizType', align: 'left', width: 130, render(row) { return statusTag('approvalBizType', row.bizType); } },
  { title: '流程名称', key: 'flowName', align: 'left', width: 180 },
  { title: '办理人', key: 'assigneeName', align: 'left', width: 110 },
  {
    title: '任务状态',
    key: 'taskStatus',
    align: 'left',
    width: 120,
    render(row) {
      return row.taskStatus ? statusTag('approvalTaskStatus', row.taskStatus) : '-';
    },
  },
  {
    title: '实例状态',
    key: 'instanceStatus',
    align: 'left',
    width: 110,
    render(row) {
      return row.instanceStatus ? statusTag('approvalInstanceStatus', row.instanceStatus) : '-';
    },
  },
  { title: '创建时间', key: 'createdAt', align: 'left', width: 180 },
];

export const instanceColumns = [
  { title: '单据标题', key: 'bizTitle', align: 'left', width: 240 },
  { title: '流程名称', key: 'flowName', align: 'left', width: 180 },
  { title: '业务类型', key: 'bizType', align: 'left', width: 130, render(row) { return statusTag('approvalBizType', row.bizType); } },
  { title: '发起人', key: 'submitterName', align: 'left', width: 110 },
  { title: '当前节点', key: 'currentNode', align: 'left', width: 150 },
  {
    title: '实例状态',
    key: 'status',
    align: 'left',
    width: 110,
    render(row) {
      return statusTag('approvalInstanceStatus', row.status);
    },
  },
  { title: '发起时间', key: 'createdAt', align: 'left', width: 180 },
  { title: '完成时间', key: 'finishedAt', align: 'left', width: 180 },
];

export function loadOptions() {
  dict.loadOptions([
    'approvalFlowStatus',
    'approvalInstanceStatus',
    'approvalSignMode',
    'approvalBizType',
    'approvalApproverType',
    'approvalTaskStatus',
    'approvalNodeStatus',
    'sys_normal_disable',
  ]);
}
