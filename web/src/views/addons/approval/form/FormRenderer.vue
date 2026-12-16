<template>
  <div class="form-renderer">
    <n-empty v-if="visibleFields.length === 0" description="暂无可填写字段" />
    <template v-else>
      <div v-for="field in visibleFields" :key="field.name" class="form-field-item">
        <label class="form-field-label">
          <span v-if="field.required && !isReadonly" class="form-field-required">*</span>
          {{ field.label || field.name }}
        </label>
        <div class="form-field-control">
          <n-input
            v-if="field.type === 'input'"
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
          <n-input-number
            v-else-if="field.type === 'number'"
            :value="modelValue[field.name]"
            :placeholder="field.placeholder || `请输入${field.label || field.name}`"
            :disabled="isReadonly || field.permission === 'r'"
            class="form-field-full"
            @update:value="updateField(field.name, $event)"
          />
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
          <n-switch
            v-else-if="field.type === 'switch'"
            :value="!!modelValue[field.name]"
            :disabled="isReadonly || field.permission === 'r'"
            @update:value="updateField(field.name, $event)"
          />
          <template v-else-if="field.type === 'file'">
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
                  附件 {{ uIdx + 1 }}
                </a>
              </template>
              <span v-else class="form-file-empty">无附件</span>
            </div>
            <FileChooser
              v-else
              :value="modelValue[field.name] || ''"
              file-type="default"
              :max-number="1"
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
          <n-input
            v-else
            :value="modelValue[field.name] ?? ''"
            :disabled="isReadonly"
            @update:value="updateField(field.name, $event)"
          />
          <div v-if="field.permission === 'r' && mode === 'edit'" class="form-field-tip">只读字段</div>
        </div>
      </div>
    </template>
  </div>
</template>

<script lang="ts" setup>
  import { computed, watch } from 'vue';
  import FileChooser from '@/components/FileChooser/index.vue';
  import { useDictStore } from '@/store/modules/dict';
  import { filterFormFieldsByPermissions, type FormFieldSchema } from '../policy';
  import { parseFormSchema } from './model';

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
  const visibleFields = computed(() => {
    if (props.mode !== 'preview' && props.formPermissions && Object.keys(props.formPermissions).length > 0) {
      return filterFormFieldsByPermissions(fields.value, props.formPermissions);
    }
    return fields.value.map((f) => ({ ...f, permission: 'w' as const }));
  });
  watch(
    fields,
    (list) => {
      const dictTypes = Array.from(
        new Set(list.map((f) => String(f.dictType || '').trim()).filter(Boolean))
      );
      if (dictTypes.length > 0) {
        dict.loadOptions(dictTypes);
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

  function resolveOptions(field: FormFieldSchema) {
    if (field.options && field.options.length > 0) {
      return field.options.map((o: any) => ({ label: o.label, value: o.value }));
    }
    if (field.dictType) {
      return dict.getOptionUnRef(field.dictType) || [];
    }
    return [];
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

  function updateField(name: string, value: any) {
    if (isReadonly.value) return;
    const field = visibleFields.value.find((f) => f.name === name);
    if (field && field.permission === 'r') return;
    emit('update:modelValue', { ...(props.modelValue || {}), [name]: value });
  }
</script>

<style lang="less" scoped>
  .form-renderer {
    display: flex;
    flex-direction: column;
    gap: 14px;
  }

  .form-field-item {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .form-field-label {
    font-size: 13px;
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
</style>
