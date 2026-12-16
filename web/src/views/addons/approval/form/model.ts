import { h, ref } from 'vue';
import { NTag } from 'naive-ui';
import type { FormSchema } from '@/components/Form';
import { useDictStore } from '@/store/modules/dict';
import type { FormFieldSchema } from '../policy';

const dict = useDictStore();

export const fieldLibrary: Array<{ type: string; label: string; icon: string }> = [
  { type: 'input', label: '单行文本', icon: 'TextOutlined' },
  { type: 'textarea', label: '多行文本', icon: 'AlignLeftOutlined' },
  { type: 'number', label: '数字/金额', icon: 'NumberOutlined' },
  { type: 'select', label: '下拉选择', icon: 'DownSquareOutlined' },
  { type: 'radio', label: '单选', icon: 'CheckCircleOutlined' },
  { type: 'checkbox', label: '多选', icon: 'CheckSquareOutlined' },
  { type: 'date', label: '日期', icon: 'CalendarOutlined' },
  { type: 'switch', label: '开关', icon: 'SwapOutlined' },
  { type: 'file', label: '附件', icon: 'PaperClipOutlined' },
  { type: 'user', label: '成员选择', icon: 'UserOutlined' },
];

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
  return {
    name: `${type}_${Date.now().toString(36)}`,
    label: fieldLibrary.find((f) => f.type === type)?.label || '新字段',
    type,
    required: false,
    placeholder: '',
    options: type === 'select' || type === 'radio' || type === 'checkbox' ? [] : undefined,
    dictType: '',
  };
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
