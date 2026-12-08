import { ref } from 'vue';
import { cloneDeep } from 'lodash-es';
import { FormSchema } from '@/components/Form';
import { defRangeShortcuts } from '@/utils/dateUtil';
import { useDictStore } from '@/store/modules/dict';
import { usePermission } from '@/hooks/web/usePermission';

const dict = useDictStore();
const { hasPermission } = usePermission();

export class State {
  public id = 0; // 套餐ID
  public name = ''; // 套餐名称
  public code = ''; // 套餐编码
  public price = 0; // 月价
  public durationDays = 0; // 默认开通天数
  public memberLimit = 0; // 成员数上限
  public sort = 0; // 排序
  public status = 1; // 状态
  public remark = ''; // 备注
  public createdBy = 0;
  public updatedBy = 0;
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

// 表单验证规则
export const rules = {
  name: { required: true, trigger: ['blur', 'input'], type: 'string', message: '请输入套餐名称' },
  code: { required: true, trigger: ['blur', 'input'], type: 'string', message: '请输入套餐编码' },
};

// 表格搜索表单
export const schemas = ref<FormSchema[]>([
  {
    field: 'name',
    component: 'NInput',
    label: '套餐名称',
    componentProps: { placeholder: '请输入套餐名称' },
  },
  {
    field: 'code',
    component: 'NInput',
    label: '套餐编码',
    componentProps: { placeholder: '请输入套餐编码' },
  },
  {
    field: 'status',
    component: 'NSelect',
    label: '状态',
    componentProps: {
      options: [
        { label: '启用', value: 1 },
        { label: '停用', value: 2 },
      ],
      placeholder: '请选择状态',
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
]);

// 表格列
export const columns = [
  { title: 'ID', key: 'id', align: 'left', width: 60 },
  { title: '套餐名称', key: 'name', align: 'left', width: 140 },
  { title: '套餐编码', key: 'code', align: 'left', width: 140 },
  {
    title: '月价(元)',
    key: 'price',
    align: 'left',
    width: 100,
    render(row: State) {
      return Number(row.price || 0).toFixed(2);
    },
  },
  {
    title: '默认时长(天)',
    key: 'durationDays',
    align: 'left',
    width: 120,
    render(row: State) {
      return row.durationDays > 0 ? row.durationDays : '不限期';
    },
  },
  {
    title: '成员上限',
    key: 'memberLimit',
    align: 'left',
    width: 100,
    render(row: State) {
      return row.memberLimit > 0 ? row.memberLimit : '不限';
    },
  },
  { title: '排序', key: 'sort', align: 'left', width: 80 },
  {
    title: '状态',
    key: 'status',
    align: 'left',
    width: 90,
    render(row: State) {
      return dict.getLabel('sys_normal_disable', row.status);
    },
  },
  { title: '备注', key: 'remark', align: 'left', width: 180 },
  { title: '创建时间', key: 'createdAt', align: 'left', width: 180 },
];

// 加载字典数据选项
export function loadOptions() {
  dict.loadOptions(['sys_normal_disable']);
}

export { hasPermission };
