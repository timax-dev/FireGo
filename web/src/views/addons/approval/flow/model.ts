import { h, ref } from 'vue';
import { NTag } from 'naive-ui';
import type { FormSchema } from '@/components/Form';
import { useDictStore } from '@/store/modules/dict';
import type { FlowTreeNode } from '../policy';

const dict = useDictStore();

export const flowIconOptions = [
  { label: '审批Audit', value: 'AuditOutlined' },
  { label: '账户AccountBook', value: 'AccountBookOutlined' },
  { label: '文件FileText', value: 'FileTextOutlined' },
  { label: '表单Form', value: 'FormOutlined' },
  { label: '文档Profile', value: 'ProfileOutlined' },
  { label: '发送Send', value: 'SendOutlined' },
  { label: '仪表盘Dashboard', value: 'DashboardOutlined' },
];

export class FlowState {
  public id = 0;
  public flowKey = '';
  public name = '';
  public category = 'gov';
  public categoryName = '';
  public description = '';
  public icon = 'AuditOutlined';
  public formId: number | null = null;
  public formSchemaJson = '[]';
  public treeJson = '';
  public advancedJson = '';
  public nodesJson = '';
  public dslJson = '';
  public publishStatus = 'draft';
  public version = 1;
  public status = 1;
  public sort = 0;
  public instanceCount = 0;
  public activeCount = 0;
  public createdAt = '';
  public updatedAt = '';

  constructor(state?: Partial<FlowState>) {
    if (state) Object.assign(this, state);
  }
}

export function newFlowState(record?: Record<string, any> | null): FlowState {
  return new FlowState(record || {});
}

export function parseTreeJson(treeJson: any): FlowTreeNode[] {
  let list: FlowTreeNode[] = [];
  if (!treeJson) return [];
  if (Array.isArray(treeJson)) {
    list = treeJson;
  } else if (typeof treeJson === 'string') {
    const t = treeJson.trim();
    if (!t || t === '{}') return [];
    try {
      const parsed = JSON.parse(t);
      if (Array.isArray(parsed?.nodes)) list = parsed.nodes;
    } catch {
      return [];
    }
  } else if (typeof treeJson === 'object' && Array.isArray((treeJson as any).nodes)) {
    list = (treeJson as any).nodes;
  }
  // 画布顶部已有固定「发起人 | 流程起点」卡片，剥离冗余 start 占位节点，避免被渲染为可编辑审批卡片。
  return list.filter((n) => n && n.type !== 'start');
}

export function parseAdvancedJson(advancedJson: any): Record<string, any> {
  if (!advancedJson) return {};
  if (typeof advancedJson === 'object') return advancedJson;
  try {
    const parsed = JSON.parse(String(advancedJson));
    return parsed && typeof parsed === 'object' ? parsed : {};
  } catch {
    return {};
  }
}

export const flowRules = {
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

export const flowSchemas = ref<FormSchema[]>([
  {
    field: 'keyword',
    component: 'NInput',
    label: '关键字',
    componentProps: { placeholder: '流程标识/名称' },
  },
]);

function tagOf(type: string, value: any) {
  const tagType = dict.getType(type, value) as any;
  return h(
    NTag as any,
    { type: tagType && tagType !== 'default' ? tagType : 'default', bordered: false, size: 'small' },
    { default: () => dict.getLabel(type, value) || String(value ?? '-') }
  );
}

export const flowColumns = [
  { title: 'ID', key: 'id', align: 'left', width: 70 },
  { title: '流程标识', key: 'flowKey', align: 'left', width: 190 },
  { title: '流程名称', key: 'name', align: 'left', width: 200 },
  {
    title: '分类',
    key: 'categoryName',
    align: 'left',
    width: 130,
    render(row: FlowState) {
      const label = row.categoryName || dict.getLabel('approvalCategory', row.category) || row.category || '-';
      const tagType = dict.getType('approvalCategory', row.category) as any;
      return h(
        NTag as any,
        { type: tagType && tagType !== 'default' ? tagType : 'default', bordered: false, size: 'small' },
        { default: () => label }
      );
    },
  },
  {
    title: '发布状态',
    key: 'publishStatus',
    align: 'left',
    width: 100,
    render(row: FlowState) {
      return tagOf('approvalPublishStatus', row.publishStatus || 'published');
    },
  },
  { title: '版本', key: 'version', align: 'left', width: 80 },
  {
    title: '审批单（总 / 在途）',
    key: 'instanceCount',
    align: 'left',
    width: 160,
    render(row: FlowState) {
      const total = Number(row.instanceCount || 0);
      const active = Number(row.activeCount || 0);
      return h(
        'span',
        { class: active > 0 ? 'flow-instance-count-active' : '' },
        `${total} / ${active}`
      );
    },
  },
  {
    title: '状态',
    key: 'status',
    align: 'left',
    width: 100,
    render(row: FlowState) {
      return tagOf('approvalFlowStatus', row.status);
    },
  },
  { title: '更新时间', key: 'updatedAt', align: 'left', width: 180 },
];

export function loadFlowOptions() {
  dict.loadOptions([
    'approvalFlowStatus',
    'approvalInstanceStatus',
    'approvalSignMode',
    'approvalApproveMode',
    'approvalBizType',
    'approvalApproverType',
    'approvalCategory',
    'approvalPublishStatus',
    'approvalSelfApproval',
    'approvalEmptyPolicy',
    'approvalRejectStrategy',
    'approvalTaskStatus',
    'sys_normal_disable',
  ]);
}
