import { h, ref } from 'vue';
import { NTag } from 'naive-ui';
import type { FormSchema } from '@/components/Form';
import { useDictStore } from '@/store/modules/dict';

const dict = useDictStore();

export const monitorInstanceSchemas = ref<FormSchema[]>([
  {
    field: 'keyword',
    component: 'NInput',
    label: '关键字',
    componentProps: { placeholder: '实例名称/业务键' },
  },
  {
    field: 'instanceId',
    component: 'NInput',
    label: '实例ID',
    componentProps: { placeholder: '请输入实例ID' },
  },
  {
    field: 'flowKey',
    component: 'NInput',
    label: '流程标识',
    componentProps: { placeholder: '请输入流程标识' },
  },
  {
    field: 'status',
    component: 'NSelect',
    label: '实例状态',
    componentProps: {
      placeholder: '请选择状态',
      clearable: true,
      options: dict.getOption('approvalInstanceStatus'),
    },
  },
]);

export const monitorTaskSchemas = ref<FormSchema[]>([
  {
    field: 'keyword',
    component: 'NInput',
    label: '关键字',
    componentProps: { placeholder: '任务名称/办理人' },
  },
]);

export const monitorDeleteLogSchemas = ref<FormSchema[]>([
  {
    field: 'keyword',
    component: 'NInput',
    label: '关键字',
    componentProps: { placeholder: '单据标题/原因/操作人' },
  },
  {
    field: 'flowKey',
    component: 'NInput',
    label: '流程标识',
    componentProps: { placeholder: '请输入流程标识' },
  },
]);

function statusTag(value: string) {
  const type = dict.getType('approvalInstanceStatus', value) as any;
  return h(
    NTag as any,
    { type: type && type !== 'default' ? type : 'default', bordered: false, size: 'small' },
    { default: () => statusLabel(value) }
  );
}

export function statusLabel(status: string) {
  const map: Record<string, string> = {
    draft: '草稿',
    active: '运行中',
    suspended: '已挂起',
    completed: '已完成',
    terminated: '已终止',
    cancelled: '已取消',
    canceled: '已取消',
    approved: '已通过',
    rejected: '已驳回',
  };
  return dict.getLabel('approvalInstanceStatus', status) || map[status] || status || '-';
}

export const monitorInstanceColumns = [
  { title: '实例ID', key: 'instanceId', align: 'left', width: 260 },
  { title: '单据名称', key: 'name', align: 'left', width: 200 },
  { title: '流程标识', key: 'flowKey', align: 'left', width: 160 },
  { title: '流程名称', key: 'flowName', align: 'left', width: 170 },
  { title: '发起人', key: 'startUserName', align: 'left', width: 110 },
  { title: '当前节点', key: 'currentActivity', align: 'left', width: 140 },
  {
    title: '状态',
    key: 'status',
    align: 'left',
    width: 100,
    render(row: any) {
      return statusTag(row.status);
    },
  },
  { title: '终止/完成原因', key: 'endReason', align: 'left', width: 200 },
  { title: '创建时间', key: 'createdAt', align: 'left', width: 180 },
];

export const monitorTaskColumns = [
  { title: '任务ID', key: 'taskId', align: 'left', width: 260 },
  { title: '实例ID', key: 'instanceId', align: 'left', width: 260 },
  { title: '任务节点', key: 'nodeName', align: 'left', width: 160 },
  { title: '节点Key', key: 'nodeKey', align: 'left', width: 130 },
  { title: '办理人', key: 'assigneeName', align: 'left', width: 110 },
  {
    title: '任务状态',
    key: 'taskStatus',
    align: 'left',
    width: 110,
    render(row: any) {
      const type = dict.getType('approvalTaskStatus', row.taskStatus) as any;
      return h(
        NTag as any,
        { type: type && type !== 'default' ? type : 'default', bordered: false, size: 'small' },
        { default: () => dict.getLabel('approvalTaskStatus', row.taskStatus) || row.taskStatus || '-' }
      );
    },
  },
  { title: '到期时间', key: 'dueDate', align: 'left', width: 180 },
  { title: '创建时间', key: 'createdAt', align: 'left', width: 180 },
];

export const monitorDeleteLogColumns = [
  { title: '单据标题', key: 'bizTitle', align: 'left', width: 180 },
  { title: '流程标识', key: 'flowKey', align: 'left', width: 150 },
  {
    title: '删除前状态',
    key: 'statusBefore',
    align: 'left',
    width: 110,
    render(row: any) {
      return statusTag(row.statusBefore);
    },
  },
  { title: '当时节点', key: 'currentNode', align: 'left', width: 140 },
  { title: '删除原因', key: 'reason', align: 'left', width: 200 },
  { title: '操作人', key: 'operatorName', align: 'left', width: 100 },
  { title: '删除时间', key: 'deletedAt', align: 'left', width: 180 },
];

export function loadMonitorOptions() {
  dict.loadOptions(['approvalInstanceStatus', 'approvalTaskStatus', 'approvalBizType']);
}
