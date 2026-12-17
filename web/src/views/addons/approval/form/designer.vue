<template>
  <div>
    <n-drawer v-model:show="showDrawer" width="100%" placement="right" :trap-focus="false">
      <n-drawer-content :body-content-style="{ padding: '0', height: '100%' }">
        <div class="form-studio">
          <n-spin :show="loading" description="加载表单模板..." class="form-studio-spin">
            <FormDesignerCore
              v-model="fields"
              :title="formValue.name || '新建表单模板'"
              :description="formValue.description"
              :dicts="dicts"
              :users="users"
              class="form-studio-core"
            >
              <template #toolbar-left>
                <n-button size="small" @click="closeDrawer">
                  <template #icon><n-icon><LeftOutlined /></n-icon></template>
                  返回列表
                </n-button>
                <span class="studio-form-name">{{ formValue.name || '新建表单模板' }}</span>
                <n-tag v-if="formValue.formKey" size="small" :bordered="false">
                  {{ formValue.formKey }}
                </n-tag>
                <n-button size="small" quaternary @click="metaDrawerVisible = true">
                  <template #icon><n-icon><SettingOutlined /></n-icon></template>
                  基础信息
                </n-button>
              </template>
              <template #toolbar-right>
                <n-button size="small" type="primary" :loading="saving" @click="save">
                  <template #icon><n-icon><CheckOutlined /></n-icon></template>
                  保存表单
                </n-button>
              </template>
            </FormDesignerCore>
          </n-spin>
        </div>
      </n-drawer-content>
    </n-drawer>

    <!-- 表单基础信息设置抽屉 -->
    <n-drawer v-model:show="metaDrawerVisible" :width="metaWidth" placement="right">
      <n-drawer-content title="表单基础信息" closable :native-scrollbar="false">
        <n-form ref="formRef" :model="formValue" :rules="formRules" label-placement="top">
          <n-form-item label="表单标识（唯一 Key）" path="formKey">
            <n-input
              v-model:value="formValue.formKey"
              :disabled="formValue.id > 0"
              placeholder="如 form_leave_request"
            />
          </n-form-item>
          <n-form-item label="表单名称" path="name">
            <n-input v-model:value="formValue.name" placeholder="如 请假申请表" />
          </n-form-item>
          <n-form-item label="所属分类" path="category">
            <n-select
              v-model:value="formValue.category"
              :options="categoryOptions"
              placeholder="请选择分类"
            />
          </n-form-item>
          <n-form-item label="表单说明" path="description">
            <n-input
              v-model:value="formValue.description"
              type="textarea"
              :autosize="{ minRows: 3, maxRows: 5 }"
              placeholder="显示在表单画布标题下方，向员工说明填写口径"
            />
          </n-form-item>
          <n-form-item label="排序" path="sort">
            <n-input-number v-model:value="formValue.sort" :min="0" class="meta-full" />
          </n-form-item>
        </n-form>
        <template #footer>
          <n-space justify="end">
            <n-button type="primary" @click="confirmMeta">确定</n-button>
          </n-space>
        </template>
      </n-drawer-content>
    </n-drawer>
  </div>
</template>

<script lang="ts" setup>
  import { computed, ref } from 'vue';
  import { useMessage } from 'naive-ui';
  import { CheckOutlined, LeftOutlined, SettingOutlined } from '@vicons/antd';
  import { FormEdit, FlowApproverOptions } from '@/api/addons/approval';
  import { adaModalWidth } from '@/utils/hotgo';
  import { useDictStore } from '@/store/modules/dict';
  import type { FormFieldSchema } from '../policy';
  import {
    formRules,
    isLayoutField,
    newFormState,
    parseFormSchema,
    type FormState,
  } from './model';
  import FormDesignerCore from './FormDesignerCore.vue';

  const emit = defineEmits(['reloadTable']);
  const message = useMessage();
  const dict = useDictStore();

  const showDrawer = ref(false);
  const metaDrawerVisible = ref(false);
  const loading = ref(false);
  const saving = ref(false);
  const formRef = ref<any>(null);
  const formValue = ref<FormState>(newFormState(null));
  const fields = ref<FormFieldSchema[]>([]);
  const dicts = ref<Array<Record<string, any>>>([]);
  const users = ref<Array<Record<string, any>>>([]);

  const metaWidth = computed(() => adaModalWidth(460));
  const categoryOptions = computed(() => dict.getOptionUnRef('approvalCategory') || []);

  function loadRefs() {
    dict.loadOptions(['approvalCategory']);
    FlowApproverOptions()
      .then((res: any) => {
        dicts.value = res?.dicts || [];
        users.value = res?.users || [];
      })
      .catch(() => {
        dicts.value = [];
        users.value = [];
      });
  }

  function openModal(record: Record<string, any> | null) {
    showDrawer.value = true;
    loadRefs();
    if (!record || !record.id) {
      formValue.value = newFormState({
        formKey: `form_${Date.now().toString(36)}`,
        name: '新建表单模板',
      });
      fields.value = [];
      metaDrawerVisible.value = true;
      return;
    }
    loading.value = true;
    metaDrawerVisible.value = false;
    formValue.value = newFormState(record);
    fields.value = parseFormSchema(record.schemaJson).map((f) => ({ ...f }));
    loading.value = false;
  }

  function closeDrawer() {
    showDrawer.value = false;
  }

  function confirmMeta() {
    formRef.value?.validate((errors: any) => {
      if (errors) {
        message.warning('请完善表单标识与名称');
        return;
      }
      metaDrawerVisible.value = false;
    });
  }

  function save() {
    if (!String(formValue.value.formKey || '').trim() || !String(formValue.value.name || '').trim()) {
      message.warning('请先填写表单标识与名称');
      metaDrawerVisible.value = true;
      return;
    }
    const dataFields = fields.value.filter((f) => !isLayoutField(f.type));
    const names = dataFields.map((f) => String(f.name || '').trim());
    if (names.some((n) => !n)) {
      message.error('存在未填写字段名的控件，请检查属性面板');
      return;
    }
    if (new Set(names).size !== names.length) {
      message.error('字段名（流程变量名）不能重复');
      return;
    }
    saving.value = true;
    FormEdit({
      id: formValue.value.id,
      formKey: String(formValue.value.formKey).trim(),
      name: String(formValue.value.name).trim(),
      category: formValue.value.category,
      description: formValue.value.description,
      schemaJson: JSON.stringify(fields.value),
      status: formValue.value.status,
      sort: formValue.value.sort,
    })
      .then(() => {
        message.success('表单保存成功');
        showDrawer.value = false;
        emit('reloadTable');
      })
      .finally(() => {
        saving.value = false;
      });
  }

  defineExpose({ openModal });
</script>

<style lang="less" scoped>
  .form-studio {
    height: 100vh;
    width: 100%;
    display: flex;
    flex-direction: column;
  }

  .form-studio-spin {
    flex: 1 1 auto;
    height: 100%;
  }

  .form-studio-spin :deep(.n-spin-content) {
    height: 100%;
  }

  .form-studio-core {
    height: 100%;
    border: none;
    border-radius: 0;
  }

  .studio-form-name {
    font-size: 15px;
    font-weight: 600;
    color: #1f2329;
    margin-left: 6px;
  }

  .meta-full {
    width: 100%;
  }
</style>
