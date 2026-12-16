import { h, ref } from 'vue';
import { NTag } from 'naive-ui';
import type { FormRules } from 'naive-ui';
import { cloneDeep } from 'lodash-es';
import type { FormSchema } from '@/components/Form';
import { useDictStore } from '@/store/modules/dict';

const dict = useDictStore();

export const menuOptions = ref<any[]>([]);

export class State {
  public id = 0;
  public menuId: number | null = null;
  public menuName = '';
  public title = '';
  public subtitle = '';
  public summary = '';
  public coverImage = '';
  public author = '';
  public source = '';
  public content = '';
  public attachments = '[]';
  public isTop = 0;
  public isRecommend = 0;
  public publishStatus = 'draft';
  public approvalInstanceId = '';
  public approvalFlowKey = '';
  public approvalComment = '';
  public publishedAt = '';
  public publishedBy = 0;
  public viewCount = 0;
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
    if (state instanceof State) {
      return cloneDeep(state);
    }
    return new State(state);
  }
  return new State();
}

export const rules: FormRules = {
  title: {
    required: true,
    trigger: ['blur', 'input'],
    type: 'string',
    message: '请输入文章标题',
  },
  menuId: {
    required: true,
    trigger: ['blur', 'change'],
    type: 'number',
    message: '请选择所属栏目',
  },
};

export const schemas = ref<FormSchema[]>([
  {
    field: 'keyword',
    component: 'NInput',
    label: '标题',
    componentProps: {
      placeholder: '请输入文章标题关键字',
    },
  },
  {
    field: 'menuId',
    component: 'NTreeSelect',
    label: '所属栏目',
    componentProps: {
      options: menuOptions,
      keyField: 'id',
      labelField: 'name',
      defaultExpandAll: true,
      clearable: true,
      filterable: true,
      placeholder: '请选择栏目',
    },
  },
  {
    field: 'publishStatus',
    component: 'NSelect',
    label: '发布状态',
    componentProps: {
      placeholder: '请选择发布状态',
      clearable: true,
      options: dict.getOption('cmsArticleStatus'),
    },
  },
  {
    field: 'isTop',
    component: 'NSelect',
    label: '是否置顶',
    componentProps: {
      placeholder: '请选择',
      clearable: true,
      options: [
        { label: '置顶', value: 1 },
        { label: '未置顶', value: 0 },
      ],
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
  { title: '标题', key: 'title', align: 'left', width: 280 },
  { title: '所属栏目', key: 'menuName', align: 'left', width: 140 },
  {
    title: '发布状态',
    key: 'publishStatus',
    align: 'left',
    width: 110,
    render(row: State) {
      return dictTag('cmsArticleStatus', row.publishStatus);
    },
  },
  {
    title: '置顶',
    key: 'isTop',
    align: 'left',
    width: 80,
    render(row: State) {
      return row.isTop === 1 ? '置顶' : '-';
    },
  },
  {
    title: '审批意见',
    key: 'approvalComment',
    align: 'left',
    width: 200,
    render(row: State) {
      return row.approvalComment || '-';
    },
  },
  { title: '发布时间', key: 'publishedAt', align: 'left', width: 180 },
  { title: '更新时间', key: 'updatedAt', align: 'left', width: 180 },
];

export function loadOptions() {
  dict.loadOptions([
    'cmsMenuType',
    'cmsNeedApproval',
    'cmsArticleStatus',
    'sys_normal_disable',
    'approvalInstanceStatus',
    'approvalTaskStatus',
    'approvalBizType',
    'approvalSignMode',
  ]);
}
