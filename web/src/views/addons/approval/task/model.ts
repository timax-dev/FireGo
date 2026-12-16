import { h, ref } from 'vue';
import { NTag } from 'naive-ui';
import { useDictStore } from '@/store/modules/dict';

const dict = useDictStore();

export type InboxTab = 'todo' | 'my' | 'done' | 'cc';

export interface InboxTabConfig {
  key: InboxTab;
  label: string;
  countKey: string;
}

export const inboxTabs: InboxTabConfig[] = [
  { key: 'todo', label: '待我审批', countKey: 'todoCount' },
  { key: 'my', label: '我的申请', countKey: 'myApplicationCount' },
  { key: 'done', label: '已审批', countKey: 'doneCount' },
  { key: 'cc', label: '抄送给我', countKey: 'ccCount' },
];

export interface BucketOption {
  key: string;
  label: string;
  bucket?: string;
  claimableOnly?: boolean;
  overdueOnly?: boolean;
}

export function bucketOptionsForTab(tab: InboxTab): BucketOption[] {
  if (tab === 'todo') {
    return [
      { key: 'all', label: '全部' },
      { key: 'claimable', label: '待签收', claimableOnly: true },
      { key: 'overdue', label: '超48h滞留', overdueOnly: true },
    ];
  }
  if (tab === 'my' || tab === 'done') {
    return [
      { key: 'all', label: '全部' },
      { key: 'active', label: '审批中', bucket: 'active' },
      { key: 'completed', label: '已通过', bucket: 'completed' },
      { key: 'rejected', label: '已驳回', bucket: 'rejected' },
      { key: 'withdrawn', label: '已撤回', bucket: 'withdrawn' },
    ];
  }
  return [{ key: 'all', label: '全部' }];
}

export const quickComments = [
  '同意',
  '情况属实，同意办理',
  '已核实，同意',
  '材料不全，请补充后重新提交',
  '不符合相关规定，予以驳回',
];

export function relativeTime(value: any): string {
  if (!value) return '-';
  const t = new Date(String(value).replace(' ', 'T')).getTime();
  if (!t || Number.isNaN(t)) return String(value);
  const diff = Date.now() - t;
  if (diff < 60 * 1000) return '刚刚';
  if (diff < 60 * 60 * 1000) return `${Math.floor(diff / 60000)} 分钟前`;
  if (diff < 24 * 60 * 60 * 1000) return `${Math.floor(diff / 3600000)} 小时前`;
  if (diff < 7 * 24 * 60 * 60 * 1000) return `${Math.floor(diff / 86400000)} 天前`;
  return String(value).slice(0, 16);
}

export function dictTag(type: string, value: any) {
  const tagType = dict.getType(type, value) as any;
  return h(
    NTag as any,
    { type: tagType, bordered: false, size: 'small' },
    { default: () => dict.getLabel(type, value) || String(value ?? '-') }
  );
}

export const transferUsers = ref<Array<Record<string, any>>>([]);

export function loadOptions() {
  dict.loadOptions([
    'approvalFlowStatus',
    'approvalInstanceStatus',
    'approvalSignMode',
    'approvalApproveMode',
    'approvalBizType',
    'approvalApproverType',
    'approvalTaskStatus',
    'approvalNodeStatus',
    'approvalSelfApproval',
    'approvalEmptyPolicy',
    'approvalRejectStrategy',
    'approvalCategory',
    'approvalDelegateStatus',
    'approvalFormStatus',
    'approvalPublishStatus',
    'sys_normal_disable',
  ]);
}
