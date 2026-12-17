<template>
  <div class="form-renderer">
    <n-empty v-if="visibleFields.length === 0" class="form-empty" description="暂无可填写字段" />
    <template v-else>
      <template v-for="field in visibleFields" :key="field.name">
        <n-divider
          v-if="field.type === 'divider'"
          title-placement="left"
          :class="['form-divider', fieldSpanClass(field)]"
        >
          {{ field.label || '分割线' }}
        </n-divider>
        <n-alert
          v-else-if="field.type === 'alert'"
          type="info"
          :bordered="false"
          :class="['form-alert', fieldSpanClass(field)]"
        >
          <template v-if="field.label" #header>{{ field.label }}</template>
          {{ field.description || field.placeholder || '' }}
        </n-alert>
        <div v-else class="form-field-item" :class="fieldSpanClass(field)">
          <label class="form-field-label">
            <span v-if="field.required && !isReadonly" class="form-field-required">*</span>
            {{ field.label || field.name }}
          </label>
          <div class="form-field-control">
            <n-input
              v-if="field.type === 'input' || field.type === 'phone'"
              :value="modelValue[field.name] ?? ''"
              :placeholder="field.placeholder || `请输入${field.label || field.name}`"
              :disabled="isReadonly"
              :readonly="field.permission === 'r'"
              @update:value="updateField(field.name, $event)"
            />
            <n-input
              v-else-if="field.type === 'textarea'"
              type="textarea"
              :value="modelValue[field.name] ?? ''"
              :placeholder="field.placeholder || `请输入${field.label || field.name}`"
              :autosize="{ minRows: 3, maxRows: 8 }"
              :disabled="isReadonly"
              :readonly="field.permission === 'r'"
              @update:value="updateField(field.name, $event)"
            />
            <template v-else-if="field.type === 'number' || field.type === 'money'">
              <n-input-number
                :value="modelValue[field.name]"
                :placeholder="field.placeholder || `请输入${field.label || field.name}`"
                :precision="field.precision !== undefined ? Number(field.precision) : undefined"
                :step="field.step !== undefined ? Number(field.step) : undefined"
                :min="field.min !== undefined && field.min !== null ? Number(field.min) : undefined"
                :max="field.max !== undefined && field.max !== null ? Number(field.max) : undefined"
                :disabled="isReadonly || field.permission === 'r'"
                class="form-field-full"
                @update:value="updateField(field.name, $event)"
              >
                <template v-if="field.type === 'money'" #prefix>¥</template>
              </n-input-number>
              <div
                v-if="field.type === 'money' && field.showChinese !== false && modelValue[field.name] !== undefined && modelValue[field.name] !== null && modelValue[field.name] !== ''"
                class="form-money-chinese"
              >
                大写：{{ amountToChinese(modelValue[field.name]) }}
              </div>
            </template>
            <n-select
              v-else-if="field.type === 'select'"
              :value="modelValue[field.name]"
              :options="resolveOptions(field)"
              :placeholder="field.placeholder || `请选择${field.label || field.name}`"
              :disabled="isReadonly || field.permission === 'r'"
              clearable
              filterable
              @update:value="updateField(field.name, $event)"
            />
            <n-radio-group
              v-else-if="field.type === 'radio'"
              :value="modelValue[field.name]"
              :disabled="isReadonly || field.permission === 'r'"
              @update:value="updateField(field.name, $event)"
            >
              <n-space>
                <n-radio
                  v-for="opt in resolveOptions(field)"
                  :key="String(opt.value)"
                  :value="opt.value"
                >
                  {{ opt.label }}
                </n-radio>
              </n-space>
            </n-radio-group>
            <n-checkbox-group
              v-else-if="field.type === 'checkbox'"
              :value="Array.isArray(modelValue[field.name]) ? modelValue[field.name] : []"
              :disabled="isReadonly || field.permission === 'r'"
              @update:value="updateField(field.name, $event)"
            >
              <n-space>
                <n-checkbox
                  v-for="opt in resolveOptions(field)"
                  :key="String(opt.value)"
                  :value="opt.value"
                  :label="opt.label"
                />
              </n-space>
            </n-checkbox-group>
            <n-date-picker
              v-else-if="field.type === 'date'"
              type="date"
              value-format="yyyy-MM-dd"
              :formatted-value="normalizeDateValue(modelValue[field.name])"
              :placeholder="field.placeholder || `请选择${field.label || field.name}`"
              :disabled="isReadonly || field.permission === 'r'"
              class="form-field-full"
              @update:formatted-value="updateField(field.name, $event)"
            />
            <n-date-picker
              v-else-if="field.type === 'daterange'"
              type="daterange"
              value-format="yyyy-MM-dd"
              :formatted-value="normalizeDateRangeValue(modelValue[field.name])"
              :disabled="isReadonly || field.permission === 'r'"
              class="form-field-full"
              @update:formatted-value="updateField(field.name, $event)"
            />
            <n-switch
              v-else-if="field.type === 'switch'"
              :value="!!modelValue[field.name]"
              :disabled="isReadonly || field.permission === 'r'"
              @update:value="updateField(field.name, $event)"
            />
            <template v-else-if="field.type === 'file' || field.type === 'image'">
              <div v-if="isReadonly || field.permission === 'r'" class="form-file-readonly">
                <template v-if="formatFileUrls(modelValue[field.name]).length > 0">
                  <a
                    v-for="(url, uIdx) in formatFileUrls(modelValue[field.name])"
                    :key="uIdx"
                    :href="url"
                    target="_blank"
                    rel="noopener noreferrer"
                    class="form-file-link"
                  >
                    {{ field.type === 'image' ? '图片' : '附件' }} {{ uIdx + 1 }}
                  </a>
                </template>
                <span v-else class="form-file-empty">无附件</span>
              </div>
              <FileChooser
                v-else
                :value="modelValue[field.name] || ''"
                :file-type="field.type === 'image' ? 'image' : 'default'"
                :max-number="Number(field.maxNumber || 1)"
                @update:value="updateField(field.name, $event)"
              />
            </template>
            <n-select
              v-else-if="field.type === 'user'"
              :value="modelValue[field.name]"
              :options="userSelectOptions"
              :placeholder="field.placeholder || `请选择${field.label || field.name}`"
              :disabled="isReadonly || field.permission === 'r'"
              :multiple="field.multiple === true"
              clearable
              filterable
              @update:value="updateField(field.name, $event)"
            />
            <template v-else-if="field.type === 'dept'">
              <div v-if="isReadonly || field.permission === 'r'" class="form-dept-readonly">
                <template v-if="deptLabels(field).length > 0">
                  <n-tag
                    v-for="(label, dIdx) in deptLabels(field)"
                    :key="dIdx"
                    size="small"
                    :bordered="false"
                    type="info"
                  >
                    {{ label }}
                  </n-tag>
                </template>
                <span v-else class="form-file-empty">未选择部门</span>
              </div>
              <n-tree-select
                v-else
                :value="modelValue[field.name]"
                :options="deptTreeOptionsOf(field)"
                :multiple="field.multiple === true"
                :checkable="field.multiple === true"
                :placeholder="field.placeholder || `请选择${field.label || field.name}`"
                :disabled="isReadonly"
                clearable
                filterable
                key-field="key"
                label-field="label"
                children-field="children"
                @update:value="updateField(field.name, $event)"
              />
            </template>
            <template v-else-if="field.type === 'subtable'">
              <div class="form-subtable-wrap">
                <table class="form-subtable">
                  <thead>
                    <tr>
                      <th v-for="col in subtableColumns(field)" :key="col.key">
                        {{ col.label || col.key }}
                        <span v-if="col.required" class="form-field-required">*</span>
                      </th>
                      <th v-if="!isReadonly && field.permission !== 'r'" class="form-subtable-op-col">操作</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-if="subtableRows(field).length === 0">
                      <td :colspan="subtableColspan(field)" class="form-subtable-empty">暂无明细</td>
                    </tr>
                    <tr v-for="(row, rowIdx) in subtableRows(field)" :key="rowIdx">
                      <td v-for="col in subtableColumns(field)" :key="col.key">
                        <template v-if="isReadonly || field.permission === 'r'">
                          <span>{{ subtableCellText(col, row[col.key]) }}</span>
                        </template>
                        <template v-else>
                          <n-input
                            v-if="col.type === 'input'"
                            :value="row[col.key] ?? ''"
                            size="small"
                            @update:value="updateSubtableCell(field, rowIdx, col.key, $event)"
                          />
                          <n-input-number
                            v-else-if="col.type === 'number' || col.type === 'money'"
                            :value="row[col.key]"
                            size="small"
                            :precision="col.type === 'money' ? 2 : undefined"
                            class="form-field-full"
                            @update:value="updateSubtableCell(field, rowIdx, col.key, $event)"
                          >
                            <template v-if="col.type === 'money'" #prefix>¥</template>
                          </n-input-number>
                          <n-select
                            v-else-if="col.type === 'select'"
                            :value="row[col.key]"
                            size="small"
                            :options="columnOptions(col)"
                            clearable
                            @update:value="updateSubtableCell(field, rowIdx, col.key, $event)"
                          />
                          <n-input
                            v-else
                            :value="row[col.key] ?? ''"
                            size="small"
                            @update:value="updateSubtableCell(field, rowIdx, col.key, $event)"
                          />
                        </template>
                      </td>
                      <td v-if="!isReadonly && field.permission !== 'r'" class="form-subtable-op-col">
                        <n-button size="tiny" type="error" quaternary @click="removeSubtableRow(field, rowIdx)">
                          删除
                        </n-button>
                      </td>
                    </tr>
                  </tbody>
                  <tfoot v-if="field.showSummary">
                    <tr>
                      <td v-for="(col, idx) in subtableColumns(field)" :key="col.key">
                        <template v-if="col.key === field.sumColumn">
                          合计：{{ formatSubtableTotal(field) }}
                        </template>
                        <template v-else-if="idx === 0">合计</template>
                      </td>
                      <td v-if="!isReadonly && field.permission !== 'r'" class="form-subtable-op-col"></td>
                    </tr>
                  </tfoot>
                </table>
                <n-button
                  v-if="!isReadonly && field.permission !== 'r'"
                  size="small"
                  dashed
                  class="form-subtable-add"
                  @click="addSubtableRow(field)"
                >
                  添加一行
                </n-button>
                <div v-if="field.bindTotalField" class="form-subtable-bind-hint">
                  合计自动回写字段：{{ field.bindTotalField }}
                </div>
              </div>
            </template>
            <n-input
              v-else
              :value="modelValue[field.name] ?? ''"
              :disabled="isReadonly"
              @update:value="updateField(field.name, $event)"
            />
            <div v-if="field.description" class="form-field-desc">{{ field.description }}</div>
            <div v-if="field.permission === 'r' && mode === 'edit'" class="form-field-tip">只读字段</div>
          </div>
        </div>
      </template>
    </template>
  </div>
</template>

<script lang="ts" setup>
  import { computed, reactive, watch } from 'vue';
  import FileChooser from '@/components/FileChooser/index.vue';
  import { FormDataSourceQuery } from '@/api/addons/approval';
  import { useDictStore } from '@/store/modules/dict';
  import {
    fieldSpanClass,
    filterFormFieldsByPermissions,
    flattenTreeOptions,
    sumSubtableColumn,
    type FormFieldSchema,
  } from '../policy';
  import { amountToChinese, parseFormSchema } from './model';

  const props = withDefaults(
    defineProps<{
      schema?: FormFieldSchema[] | string | Record<string, any>;
      modelValue: Record<string, any>;
      formPermissions?: Record<string, string>;
      mode?: 'edit' | 'readonly' | 'preview';
      userOptions?: Array<Record<string, any>>;
    }>(),
    {
      schema: () => [],
      formPermissions: () => ({}),
      mode: 'edit',
      userOptions: () => [],
    }
  );

  const emit = defineEmits<{ (e: 'update:modelValue', value: Record<string, any>): void }>();
  const dict = useDictStore();

  const fields = computed<FormFieldSchema[]>(() => parseFormSchema(props.schema));
  const isReadonly = computed(() => props.mode === 'readonly' || props.mode === 'preview');
  const visibleFields = computed<Array<FormFieldSchema & { permission: string }>>(() => {
    if (props.mode !== 'preview' && props.formPermissions && Object.keys(props.formPermissions).length > 0) {
      return filterFormFieldsByPermissions(fields.value, props.formPermissions) as Array<
        FormFieldSchema & { permission: string }
      >;
    }
    return fields.value.map((f) => ({ ...f, permission: 'w' as const }));
  });
  const dataSourceOptions = reactive<Record<string, any[]>>({});
  const dataSourceLoading = reactive<Record<string, boolean>>({});
  watch(
    fields,
    (list) => {
      const dictTypes = Array.from(
        new Set(list.map((f) => String(f.dictType || '').trim()).filter(Boolean))
      );
      if (dictTypes.length > 0) {
        dict.loadOptions(dictTypes);
      }
      for (const f of list) {
        if (f.type === 'dept') {
          ensureDataSourceLoaded(String(f.dataSourceKey || 'tenant_depts'));
        } else if (f.dataSourceKey) {
          ensureDataSourceLoaded(String(f.dataSourceKey));
        }
        if (f.type === 'subtable' && Array.isArray(f.columns)) {
          for (const col of f.columns) {
            if (col && col.dataSourceKey) ensureDataSourceLoaded(String(col.dataSourceKey));
          }
        }
      }
    },
    { immediate: true }
  );
  const userSelectOptions = computed(() =>
    (props.userOptions || []).map((u: any) => ({
      label: u.name || u.username || String(u.id),
      value: String(u.id),
    }))
  );

  function normalizeDataSourceItems(items: any[]): any[] {
    return (items || []).map((item: any) => {
      const children = Array.isArray(item?.children) && item.children.length > 0
        ? normalizeDataSourceItems(item.children)
        : undefined;
      return {
        label: item?.label ?? String(item?.value ?? ''),
        value: item?.value,
        key: item?.value,
        extra: item?.extra || {},
        ...(children ? { children } : {}),
      };
    });
  }

  function ensureDataSourceLoaded(key: string) {
    if (!key || dataSourceOptions[key] !== undefined || dataSourceLoading[key]) return;
    dataSourceLoading[key] = true;
    FormDataSourceQuery({ key })
      .then((res: any) => {
        dataSourceOptions[key] = normalizeDataSourceItems(res?.list || []);
      })
      .catch(() => {
        dataSourceOptions[key] = [];
      })
      .finally(() => {
        dataSourceLoading[key] = false;
      });
  }

  function deptTreeOptionsOf(field: FormFieldSchema) {
    const key = String(field.dataSourceKey || 'tenant_depts');
    return dataSourceOptions[key] || [];
  }

  function deptLabels(field: FormFieldSchema): string[] {
    const key = String(field.dataSourceKey || 'tenant_depts');
    const options = flattenTreeOptions(dataSourceOptions[key] || []);
    const raw = props.modelValue?.[field.name];
    const values = Array.isArray(raw) ? raw : raw === null || raw === undefined || raw === '' ? [] : [raw];
    return values.map((value) => {
      const found = options.find((opt) => String(opt.value) === String(value));
      return found?.rawLabel || found?.label || String(value);
    });
  }

  function resolveOptions(field: FormFieldSchema) {
    if (field.dataSourceKey) {
      const ds = dataSourceOptions[String(field.dataSourceKey)];
      if (ds && ds.length > 0) return flattenTreeOptions(ds);
      return [];
    }
    if (field.dictType) {
      const dictOpts = dict.getOptionUnRef(field.dictType) || [];
      if (dictOpts.length > 0) return dictOpts;
    }
    if (field.options && field.options.length > 0) {
      return field.options.map((o: any) => ({ label: o.label, value: o.value }));
    }
    return [];
  }

  function subtableColumns(field: FormFieldSchema): Array<Record<string, any>> {
    return Array.isArray(field.columns) ? field.columns : [];
  }

  function subtableRows(field: FormFieldSchema): Array<Record<string, any>> {
    const raw = props.modelValue?.[field.name];
    if (Array.isArray(raw)) return raw as Array<Record<string, any>>;
    if (typeof raw === 'string' && raw.trim()) {
      try {
        const parsed = JSON.parse(raw);
        if (Array.isArray(parsed)) return parsed;
      } catch {
        return [];
      }
    }
    return [];
  }

  function subtableColspan(field: FormFieldSchema): number {
    const base = Math.max(1, subtableColumns(field).length);
    return isReadonly.value || field.permission === 'r' ? base : base + 1;
  }

  function columnOptions(col: Record<string, any>) {
    if (col?.dataSourceKey) {
      const ds = dataSourceOptions[String(col.dataSourceKey)];
      if (ds && ds.length > 0) return flattenTreeOptions(ds);
    }
    if (col?.dictType) {
      const opts = dict.getOptionUnRef(String(col.dictType)) || [];
      if (opts.length > 0) return opts;
    }
    return (col?.options || []).map((o: any) => ({ label: o.label, value: o.value }));
  }

  function subtableCellText(col: Record<string, any>, value: any): string {
    if (value === null || value === undefined || value === '') return '-';
    if (col?.type === 'select') {
      const opts = columnOptions(col);
      const found = opts.find((o: any) => String(o.value) === String(value));
      return found?.label || String(value);
    }
    if (col?.type === 'money') {
      const n = Number(value);
      return Number.isFinite(n) ? `¥${n.toFixed(2)}` : String(value);
    }
    return String(value);
  }

  function formatSubtableTotal(field: FormFieldSchema): string {
    const total = sumSubtableColumn(subtableRows(field), String(field.sumColumn || ''));
    const col = subtableColumns(field).find((c: any) => c.key === field.sumColumn);
    if (col?.type === 'money') return `¥${total.toFixed(2)}`;
    return String(total);
  }

  function updateSubtableRows(field: FormFieldSchema, rows: Array<Record<string, any>>) {
    if (isReadonly.value || field.permission === 'r') return;
    const patch: Record<string, any> = { [field.name]: rows };
    const bindKey = String(field.bindTotalField || '').trim();
    if (bindKey && field.sumColumn) {
      patch[bindKey] = sumSubtableColumn(rows, String(field.sumColumn));
    }
    emitModel(patch);
  }

  function updateSubtableCell(field: FormFieldSchema, rowIndex: number, colKey: string, value: any) {
    const rows = subtableRows(field).map((row) => ({ ...row }));
    if (!rows[rowIndex]) return;
    rows[rowIndex][colKey] = value;
    updateSubtableRows(field, rows);
  }

  function addSubtableRow(field: FormFieldSchema) {
    const rows = subtableRows(field).map((row) => ({ ...row }));
    const newRow: Record<string, any> = {};
    for (const col of subtableColumns(field)) {
      if (col?.key) newRow[col.key] = col.type === 'money' || col.type === 'number' ? null : '';
    }
    rows.push(newRow);
    updateSubtableRows(field, rows);
  }

  function removeSubtableRow(field: FormFieldSchema, rowIndex: number) {
    const rows = subtableRows(field)
      .filter((_, idx) => idx !== rowIndex)
      .map((row) => ({ ...row }));
    updateSubtableRows(field, rows);
  }

  function normalizeDateValue(val: any): string | null {
    if (val === null || val === undefined || val === '') return null;
    if (typeof val === 'string') return val;
    if (typeof val === 'number' && !Number.isNaN(val)) {
      const d = new Date(val);
      const y = d.getFullYear();
      const m = String(d.getMonth() + 1).padStart(2, '0');
      const day = String(d.getDate()).padStart(2, '0');
      return `${y}-${m}-${day}`;
    }
    return String(val);
  }

  function normalizeDateRangeValue(val: any): [string, string] | null {
    if (!Array.isArray(val) || val.length !== 2) return null;
    const s = normalizeDateValue(val[0]);
    const e = normalizeDateValue(val[1]);
    return s && e ? [s, e] : null;
  }

  function formatFileUrls(val: any): string[] {
    if (!val) return [];
    if (Array.isArray(val)) return val.map((v) => String(v || '').trim()).filter(Boolean);
    const s = String(val).trim();
    if (!s || s === '[]') return [];
    if (s.startsWith('[')) {
      try {
        const parsed = JSON.parse(s);
        if (Array.isArray(parsed)) return parsed.map((v) => String(v || '').trim()).filter(Boolean);
      } catch {
        return [];
      }
    }
    return s.split(',').map((v) => v.trim()).filter(Boolean);
  }

  function emitModel(patch: Record<string, any>) {
    emit('update:modelValue', { ...(props.modelValue || {}), ...patch });
  }

  function updateField(name: string, value: any) {
    if (isReadonly.value) return;
    const field = visibleFields.value.find((f) => f.name === name);
    if (field && field.permission === 'r') return;
    emitModel({ [name]: value });
  }
</script>

<style lang="less" scoped>
  .form-renderer {
    display: grid;
    grid-template-columns: repeat(12, minmax(0, 1fr));
    gap: 14px 16px;
    align-items: start;
  }

  .form-empty {
    grid-column: 1 / -1;
  }

  .fd-span-12 {
    grid-column: span 12;
  }

  .fd-span-6 {
    grid-column: span 6;
  }

  .fd-span-4 {
    grid-column: span 4;
  }

  .fd-span-3 {
    grid-column: span 3;
  }

  .form-divider {
    margin: 6px 0;
  }

  .form-alert {
    margin: 2px 0;
  }

  .form-field-item {
    display: flex;
    flex-direction: column;
    gap: 6px;
    min-width: 0;
  }

  .form-field-label {
    font-size: 13px;
    font-weight: 500;
    color: #333;
  }

  .form-field-required {
    color: #d03050;
    margin-right: 2px;
  }

  .form-field-control {
    width: 100%;
  }

  .form-field-full {
    width: 100%;
  }

  .form-money-chinese {
    margin-top: 4px;
    font-size: 12px;
    color: #2080f0;
  }

  .form-field-desc {
    margin-top: 4px;
    font-size: 12px;
    color: #8c8c8c;
  }

  .form-field-tip {
    margin-top: 4px;
    font-size: 12px;
    color: #999;
  }

  .form-file-readonly {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    padding: 6px 10px;
    border-radius: 4px;
    background: #fafafa;
    border: 1px solid #efeff5;
  }

  .form-file-link {
    color: #2080f0;
    text-decoration: none;
    font-size: 13px;
  }

  .form-file-empty {
    font-size: 12px;
    color: #999;
  }

  .form-dept-readonly {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    padding: 6px 10px;
    border-radius: 4px;
    background: #fafafa;
    border: 1px solid #efeff5;
  }

  .form-subtable-wrap {
    width: 100%;
    overflow-x: auto;
  }

  .form-subtable {
    width: 100%;
    border-collapse: collapse;
    font-size: 13px;
  }

  .form-subtable th,
  .form-subtable td {
    border: 1px solid #efeff5;
    padding: 6px 8px;
    text-align: left;
    vertical-align: middle;
  }

  .form-subtable th {
    background: #fafafa;
    font-weight: 500;
    color: #333;
    white-space: nowrap;
  }

  .form-subtable tfoot td {
    background: #fafafa;
    font-weight: 500;
  }

  .form-subtable-op-col {
    width: 64px;
    text-align: center;
  }

  .form-subtable-empty {
    text-align: center;
    color: #999;
  }

  .form-subtable-add {
    margin-top: 8px;
  }

  .form-subtable-bind-hint {
    margin-top: 4px;
    font-size: 12px;
    color: #8c8c8c;
  }
</style>
