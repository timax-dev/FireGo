<template>
  <div>
    <n-drawer v-model:show="showDrawer" :width="dialogWidth" placement="right">
      <n-drawer-content
        :title="formValue.id > 0 ? `设计表单 #${formValue.id}` : '新建动态表单'"
        closable
        :native-scrollbar="false"
      >
        <n-spin :show="loading" description="请稍候...">
          <n-form
            ref="formRef"
            :model="formValue"
            :rules="formRules"
            label-placement="left"
            :label-width="80"
            class="designer-basic"
          >
            <n-grid cols="1 s:1 m:2 l:2 xl:2 2xl:2" :x-gap="12">
              <n-gi>
                <n-form-item label="表单标识" path="formKey">
                  <n-input v-model:value="formValue.formKey" placeholder="如 form_expense_reimburse" />
                </n-form-item>
              </n-gi>
              <n-gi>
                <n-form-item label="表单名称" path="name">
                  <n-input v-model:value="formValue.name" placeholder="请输入表单名称" />
                </n-form-item>
              </n-gi>
              <n-gi>
                <n-form-item label="分类">
                  <n-select
                    v-model:value="formValue.category"
                    :options="categoryOptions"
                    filterable
                  />
                </n-form-item>
              </n-gi>
              <n-gi>
                <n-form-item label="排序">
                  <n-input-number v-model:value="formValue.sort" class="designer-full" />
                </n-form-item>
              </n-gi>
              <n-gi span="2">
                <n-form-item label="描述">
                  <n-input v-model:value="formValue.description" placeholder="请输入表单说明" />
                </n-form-item>
              </n-gi>
            </n-grid>
          </n-form>

          <div class="designer-columns">
            <n-card title="字段库" size="small" :bordered="false" class="designer-library">
              <div
                v-for="item in fieldLibrary"
                :key="item.type"
                class="library-item"
                @click="addField(item.type)"
              >
                <span class="library-item-label">{{ item.label }}</span>
                <span class="library-item-add">+</span>
              </div>
            </n-card>

            <n-card title="表单画布（拖拽排序）" size="small" :bordered="false" class="designer-canvas">
              <n-empty v-if="fields.length === 0" description="从左侧点击字段添加到画布" />
              <Draggable v-else v-model="fields" item-key="_uid" class="canvas-list" :animation="150">
                <template #item="{ element, index }">
                  <div
                    class="canvas-item"
                    :class="{ 'canvas-item-active': selectedUid === element._uid }"
                    @click="selectField(element._uid)"
                  >
                    <span class="canvas-item-order">{{ index + 1 }}</span>
                    <span class="canvas-item-name">{{ element.label || element.name }}</span>
                    <n-tag size="small" :bordered="false">{{ fieldTypeLabel(element.type) }}</n-tag>
                    <n-button size="tiny" quaternary type="error" @click.stop="removeField(element._uid)">
                      删除
                    </n-button>
                  </div>
                </template>
              </Draggable>
            </n-card>

            <n-card title="属性与实时预览" size="small" :bordered="false" class="designer-props">
              <template v-if="selectedField">
                <n-form label-placement="top" :model="selectedField">
                  <n-form-item label="字段标题">
                    <n-input v-model:value="selectedField.label" />
                  </n-form-item>
                  <n-form-item label="字段名（流程变量名）">
                    <n-input v-model:value="selectedField.name" />
                  </n-form-item>
                  <n-form-item label="字段类型">
                    <n-select v-model:value="selectedField.type" :options="fieldTypeOptions" />
                  </n-form-item>
                  <n-form-item label="是否必填">
                    <n-switch v-model:value="selectedField.required" />
                  </n-form-item>
                  <n-form-item label="占位提示">
                    <n-input v-model:value="selectedField.placeholder" />
                  </n-form-item>
                  <template v-if="hasStaticOptions">
                    <n-form-item label="字典绑定（可选）">
                      <n-select
                        v-model:value="selectedField.dictType"
                        :options="dictOptions"
                        clearable
                        filterable
                        placeholder="绑定系统字典数据源"
                      />
                    </n-form-item>
                    <n-form-item label="静态选项">
                      <div class="option-list">
                        <div
                          v-for="(opt, idx) in selectedField.options || []"
                          :key="idx"
                          class="option-row"
                        >
                          <n-input v-model:value="opt.label" placeholder="选项名" size="small" />
                          <n-input v-model:value="opt.value" placeholder="值" size="small" />
                          <n-button size="tiny" quaternary type="error" @click="removeOption(idx)">
                            移除
                          </n-button>
                        </div>
                        <n-button size="small" dashed @click="addOption">添加选项</n-button>
                      </div>
                    </n-form-item>
                  </template>
                </n-form>
              </template>
              <n-empty v-else description="点击画布中的字段编辑属性" />

              <n-divider>实时预览</n-divider>
              <FormRenderer
                :schema="fields"
                :model-value="previewModel"
                mode="preview"
              />
            </n-card>
          </div>
        </n-spin>
        <template #footer>
          <n-space>
            <n-button @click="closeDrawer">取消</n-button>
            <n-button type="primary" :loading="saving" @click="save">保存表单</n-button>
          </n-space>
        </template>
      </n-drawer-content>
    </n-drawer>
  </div>
</template>

<script lang="ts" setup>
  import { computed, ref } from 'vue';
  import { useMessage } from 'naive-ui';
  import Draggable from 'vuedraggable';
  import { FormEdit, FlowApproverOptions } from '@/api/addons/approval';
  import { adaModalWidth } from '@/utils/hotgo';
  import { useDictStore } from '@/store/modules/dict';
  import type { FormFieldSchema } from '../policy';
  import {
    fieldLibrary,
    formRules,
    newField,
    newFormState,
    parseFormSchema,
    type FormState,
  } from './model';
  import FormRenderer from './FormRenderer.vue';

  const emit = defineEmits(['reloadTable']);
  const message = useMessage();
  const dict = useDictStore();
  const showDrawer = ref(false);
  const loading = ref(false);
  const saving = ref(false);
  const formRef = ref<any>(null);
  type DesignerField = FormFieldSchema & { _uid?: string };
  let uidSeq = 0;
  function ensureUid(f: FormFieldSchema): DesignerField {
    const existing = (f as DesignerField)._uid;
    return { ...f, _uid: existing || `fld_${++uidSeq}_${Date.now()}` };
  }

  const formValue = ref<FormState>(newFormState(null));
  const fields = ref<DesignerField[]>([]);
  const selectedUid = ref('');
  const previewModel = ref<Record<string, any>>({});
  const dicts = ref<Array<Record<string, any>>>([]);

  const dialogWidth = computed(() => adaModalWidth(1200));
  const categoryOptions = computed(() => dict.getOptionUnRef('approvalCategory') || []);
  const fieldTypeOptions = computed(() => fieldLibrary.map((f) => ({ label: f.label, value: f.type })));
  const dictOptions = computed(() =>
    (dicts.value || []).map((d: any) => ({
      label: `${d.label || d.key}（${d.key}）`,
      value: d.key,
    }))
  );
  const selectedField = computed<DesignerField | undefined>(() => {
    if (!selectedUid.value) return undefined;
    return fields.value.find((f) => f._uid === selectedUid.value);
  });
  const hasStaticOptions = computed(() => {
    const t = selectedField.value?.type || '';
    return t === 'select' || t === 'radio' || t === 'checkbox';
  });

  function fieldTypeLabel(type: string) {
    return fieldLibrary.find((f) => f.type === type)?.label || type;
  }

  function selectField(uid: string) {
    selectedUid.value = uid;
  }

  function addField(type: string) {
    const field = ensureUid(newField(type));
    fields.value.push(field);
    selectedUid.value = field._uid || '';
  }

  function removeField(uid: string) {
    fields.value = fields.value.filter((f) => f._uid !== uid);
    if (selectedUid.value === uid) {
      selectedUid.value = fields.value[0]?._uid || '';
    }
  }

  function addOption() {
    if (!selectedField.value) return;
    if (!selectedField.value.options) selectedField.value.options = [];
    const idx = selectedField.value.options.length + 1;
    selectedField.value.options.push({ label: `选项${idx}`, value: `option_${idx}` });
  }

  function removeOption(idx: number) {
    selectedField.value?.options?.splice(idx, 1);
  }

  function loadDicts() {
    FlowApproverOptions()
      .then((res: any) => {
        dicts.value = res?.dicts || [];
      })
      .catch(() => {
        dicts.value = [];
      });
  }

  function openModal(record: Record<string, any> | null) {
    showDrawer.value = true;
    dict.loadOptions(['approvalCategory']);
    loadDicts();
    selectedUid.value = '';
    previewModel.value = {};
    if (!record || !record.id) {
      formValue.value = newFormState(null);
      fields.value = [];
      return;
    }
    loading.value = true;
    formValue.value = newFormState(record);
    fields.value = parseFormSchema(record.schemaJson).map((f) => ensureUid(f));
    if (fields.value.length > 0) selectedUid.value = fields.value[0]._uid || '';
    loading.value = false;
  }

  function closeDrawer() {
    showDrawer.value = false;
  }

  function save() {
    formRef.value?.validate((errors: any) => {
      if (errors) {
        message.error('请填写完整表单信息');
        return;
      }
      const names = fields.value.map((f) => String(f.name || '').trim());
      if (names.some((n) => !n)) {
        message.error('字段名不能为空');
        return;
      }
      if (new Set(names).size !== names.length) {
        message.error('字段名不能重复');
        return;
      }
      const cleanFields = fields.value.map(({ _uid, ...rest }) => ({ ...rest, name: String(rest.name || '').trim() }));
      saving.value = true;
      FormEdit({
        id: formValue.value.id,
        formKey: formValue.value.formKey,
        name: formValue.value.name,
        category: formValue.value.category,
        description: formValue.value.description,
        schemaJson: JSON.stringify(cleanFields),
        status: formValue.value.status,
        sort: formValue.value.sort,
      })
        .then(() => {
          message.success('保存成功');
          showDrawer.value = false;
          emit('reloadTable');
        })
        .finally(() => {
          saving.value = false;
        });
    });
  }

  defineExpose({ openModal });
</script>

<style lang="less" scoped>
  .designer-basic {
    margin-bottom: 12px;
  }

  .designer-full {
    width: 100%;
  }

  .designer-columns {
    display: flex;
    align-items: flex-start;
    gap: 12px;
  }

  .designer-library {
    flex: 0 0 170px;
    width: 170px;
  }

  .designer-canvas {
    flex: 1 1 auto;
    min-width: 0;
  }

  .designer-props {
    flex: 0 0 300px;
    width: 300px;
  }

  .library-item {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 7px 10px;
    margin-bottom: 6px;
    border: 1px solid #efeff5;
    border-radius: 4px;
    cursor: pointer;
    transition: all 0.15s;
  }

  .library-item:hover {
    border-color: #2d8cf0;
    color: #2d8cf0;
  }

  .library-item-add {
    font-weight: 600;
  }

  .canvas-list {
    display: flex;
    flex-direction: column;
    gap: 8px;
    min-height: 120px;
  }

  .canvas-item {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 8px 10px;
    border: 1px solid #efeff5;
    border-radius: 4px;
    cursor: pointer;
    background: #fff;
  }

  .canvas-item-active {
    border-color: #2d8cf0;
    background: #f0faff;
  }

  .canvas-item-order {
    color: #999;
    font-size: 12px;
  }

  .canvas-item-name {
    flex: 1 1 auto;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .option-list {
    display: flex;
    flex-direction: column;
    gap: 6px;
    width: 100%;
  }

  .option-row {
    display: flex;
    align-items: center;
    gap: 6px;
  }
</style>
