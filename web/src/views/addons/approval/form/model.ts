import { h, ref } from 'vue';
import { NTag } from 'naive-ui';
import type { FormSchema } from '@/components/Form';
import { useDictStore } from '@/store/modules/dict';
import type { FormFieldSchema } from '../policy';

const dict = useDictStore();

export interface FieldLibraryItem {
  type: string;
  label: string;
  icon: string;
  group: 'basic' | 'advanced' | 'layout';
}

export const fieldLibrary: FieldLibraryItem[] = [
  { type: 'input', label: '单行文本', icon: 'EditOutlined', group: 'basic' },
  { type: 'textarea', label: '多行文本', icon: 'AlignLeftOutlined', group: 'basic' },
  { type: 'number', label: '数字', icon: 'NumberOutlined', group: 'basic' },
  { type: 'money', label: '金额', icon: 'MoneyCollectOutlined', group: 'basic' },
  { type: 'select', label: '下拉选择', icon: 'DownSquareOutlined', group: 'basic' },
  { type: 'radio', label: '单选框', icon: 'CheckCircleOutlined', group: 'basic' },
  { type: 'checkbox', label: '多选框', icon: 'CheckSquareOutlined', group: 'basic' },
  { type: 'date', label: '日期', icon: 'CalendarOutlined', group: 'basic' },
  { type: 'daterange', label: '日期区间', icon: 'CalendarOutlined', group: 'basic' },
  { type: 'switch', label: '开关', icon: 'SwapOutlined', group: 'basic' },
  { type: 'phone', label: '电话', icon: 'PhoneOutlined', group: 'basic' },
  { type: 'file', label: '文件上传', icon: 'PaperClipOutlined', group: 'advanced' },
  { type: 'image', label: '图片上传', icon: 'PictureOutlined', group: 'advanced' },
  { type: 'user', label: '成员选择', icon: 'UserOutlined', group: 'advanced' },
  { type: 'dept', label: '部门选择', icon: 'ApartmentOutlined', group: 'advanced' },
  { type: 'subtable', label: '明细子表', icon: 'TableOutlined', group: 'advanced' },
  { type: 'divider', label: '分割线', icon: 'MinusOutlined', group: 'layout' },
  { type: 'alert', label: '提示说明', icon: 'InfoCircleOutlined', group: 'layout' },
];

export const fieldGroups: Array<{ key: 'basic' | 'advanced' | 'layout'; label: string; items: FieldLibraryItem[] }> = [
  { key: 'basic', label: '基础字段', items: fieldLibrary.filter((f) => f.group === 'basic') },
  { key: 'advanced', label: '高级字段', items: fieldLibrary.filter((f) => f.group === 'advanced') },
  { key: 'layout', label: '布局字段', items: fieldLibrary.filter((f) => f.group === 'layout') },
];

export function isLayoutField(type: string): boolean {
  return type === 'divider' || type === 'alert';
}

export function amountToChinese(num: number | string | null | undefined): string {
  const n = Number(num);
  if (num === null || num === undefined || num === '' || Number.isNaN(n) || !Number.isFinite(n)) return '';
  if (n === 0) return '零元整';
  const negative = n < 0;
  const abs = Math.abs(n);
  const fraction = ['角', '分'];
  const digit = ['零', '壹', '贰', '叁', '肆', '伍', '陆', '柒', '捌', '玖'];
  const unit = [
    ['元', '万', '亿'],
    ['', '拾', '佰', '仟'],
  ];
  let s = '';
  const cents = Math.round(abs * 100);
  const dec = cents % 100;
  const d1 = Math.floor(dec / 10);
  const d2 = dec % 10;
  if (d1 > 0) s += digit[d1] + fraction[0];
  if (d2 > 0) s += digit[d2] + fraction[1];
  s = s || '整';
  let integer = Math.floor(cents / 100);
  for (let i = 0; i < unit[0].length && integer > 0; i++) {
    let p = '';
    for (let j = 0; j < unit[1].length && integer > 0; j++) {
      p = digit[integer % 10] + unit[1][j] + p;
      integer = Math.floor(integer / 10);
    }
    s = p.replace(/(零.)*零$/, '').replace(/^$/, '零') + unit[0][i] + s;
  }
  const res = s
    .replace(/(零.)*零元/, '元')
    .replace(/(零.)+/g, '零')
    .replace(/^整$/, '零元整');
  return (negative ? '负' : '') + res;
}

export function parseFormSchema(schema: any): FormFieldSchema[] {
  if (!schema) return [];
  if (Array.isArray(schema)) return schema as FormFieldSchema[];
  if (typeof schema === 'string') {
    const trimmed = schema.trim();
    if (!trimmed || trimmed === '[]') return [];
    try {
      const parsed = JSON.parse(trimmed);
      return Array.isArray(parsed) ? parsed : [];
    } catch {
      return [];
    }
  }
  if (typeof schema === 'object' && Array.isArray((schema as any).fields)) {
    return (schema as any).fields;
  }
  return [];
}

export function newField(type: string): FormFieldSchema {
  const meta = fieldLibrary.find((f) => f.type === type);
  const base: FormFieldSchema = {
    name: `${type}_${Date.now().toString(36)}`,
    label: meta?.label || '新字段',
    type,
    required: false,
    placeholder: '',
    description: '',
    dictType: '',
  };
  if (type === 'select' || type === 'radio' || type === 'checkbox') {
    base.options = [
      { label: '选项1', value: 'option_1' },
      { label: '选项2', value: 'option_2' },
    ];
    base.dataSourceKey = '';
    base.dataSourceMode = 'static';
  } else if (type === 'dept') {
    base.multiple = false;
    base.placeholder = '请选择部门';
  } else if (type === 'subtable') {
    base.columns = [
      { key: 'item', label: '项目', type: 'input', width: 180, required: false },
      { key: 'amount', label: '金额', type: 'money', width: 120, required: false },
    ];
    base.showSummary = true;
    base.sumColumn = 'amount';
    base.bindTotalField = '';
  } else if (type === 'money') {
    base.precision = 2;
    base.step = 0.01;
    base.min = 0;
    base.showChinese = true;
    base.placeholder = '请输入金额（元）';
  } else if (type === 'number') {
    base.precision = 0;
    base.step = 1;
  } else if (type === 'phone') {
    base.placeholder = '请输入联系电话';
  } else if (type === 'alert') {
    base.label = '填写说明';
    base.description = '请按实际业务情况如实填写';
  } else if (type === 'divider') {
    base.label = '分组分割线';
  } else if (type === 'file' || type === 'image') {
    base.maxNumber = 3;
  }
  return base;
}

export const formRules = {
  formKey: {
    required: true,
    trigger: ['blur', 'input'],
    type: 'string',
    message: '请输入表单标识',
  },
  name: {
    required: true,
    trigger: ['blur', 'input'],
    type: 'string',
    message: '请输入表单名称',
  },
};

export const formSearchSchemas = ref<FormSchema[]>([
  {
    field: 'keyword',
    component: 'NInput',
    label: '关键字',
    componentProps: { placeholder: '表单标识/名称' },
  },
  {
    field: 'category',
    component: 'NSelect',
    label: '分类',
    componentProps: {
      placeholder: '请选择分类',
      clearable: true,
      options: dict.getOption('approvalCategory'),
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

export interface FormState {
  id: number;
  formKey: string;
  name: string;
  category: string;
  description: string;
  schemaJson: string;
  status: number;
  sort: number;
  createdAt: string;
  updatedAt: string;
  [key: string]: any;
}

export function newFormState(record?: Record<string, any> | null): FormState {
  const base: FormState = {
    id: 0,
    formKey: '',
    name: '',
    category: 'finance',
    description: '',
    schemaJson: '[]',
    status: 1,
    sort: 0,
    createdAt: '',
    updatedAt: '',
  };
  if (record) Object.assign(base, record);
  return base;
}

function statusTag(value: number) {
  const type = dict.getType('approvalFlowStatus', value) as any;
  return h(
    NTag as any,
    { type, bordered: false, size: 'small' },
    { default: () => dict.getLabel('approvalFlowStatus', value) || String(value ?? '-') }
  );
}

export const formColumns = [
  { title: 'ID', key: 'id', align: 'left', width: 70 },
  { title: '表单标识', key: 'formKey', align: 'left', width: 180 },
  { title: '表单名称', key: 'name', align: 'left', width: 200 },
  {
    title: '分类',
    key: 'category',
    align: 'left',
    width: 110,
    render(row: FormState) {
      return dict.getLabel('approvalCategory', row.category) || row.category || '-';
    },
  },
  { title: '字段数', key: 'schemaJson', align: 'left', width: 90, render(row: FormState) { return parseFormSchema(row.schemaJson).length; } },
  { title: '描述', key: 'description', align: 'left', width: 220 },
  {
    title: '状态',
    key: 'status',
    align: 'left',
    width: 100,
    render(row: FormState) {
      return statusTag(row.status);
    },
  },
  { title: '排序', key: 'sort', align: 'left', width: 80 },
  { title: '更新时间', key: 'updatedAt', align: 'left', width: 180 },
];

export function loadFormOptions() {
  dict.loadOptions(['approvalCategory', 'approvalFlowStatus', 'sys_normal_disable']);
}
