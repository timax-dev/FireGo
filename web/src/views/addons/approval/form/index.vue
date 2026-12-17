<template>
  <div>
    <n-card :bordered="false" class="proCard">
      <BasicForm
        ref="searchFormRef"
        @register="register"
        @submit="reloadTable"
        @reset="reloadTable"
        @keyup.enter="reloadTable"
      />
      <BasicTable
        ref="actionRef"
        :columns="formColumns"
        :request="loadDataTable"
        :row-key="(row) => row.id"
        :actionColumn="actionColumn"
        :scroll-x="scrollX"
        :resizeHeightOffset="-10000"
      >
        <template #tableTitle>
          <n-space>
            <n-button
              v-if="hasPermission(['/approval/form/edit'])"
              type="primary"
              class="min-left-space"
              @click="addForm"
            >
              <template #icon>
                <n-icon><PlusOutlined /></n-icon>
              </template>
              新增表单
            </n-button>
            <n-button
              v-if="hasPermission(['/approval/form/import'])"
              type="info"
              @click="openImport"
            >
              导入 JSON
            </n-button>
          </n-space>
        </template>
      </BasicTable>
    </n-card>
    <Designer ref="designerRef" @reloadTable="reloadTable" />
    <n-drawer v-model:show="importVisible" :width="importWidth" placement="right">
      <n-drawer-content title="导入表单模板 JSON" closable :native-scrollbar="false">
        <n-form label-placement="top">
          <n-form-item label="JSON 数据">
            <n-input
              v-model:value="importData"
              type="textarea"
              :autosize="{ minRows: 12, maxRows: 24 }"
              placeholder="粘贴导出的表单模板 JSON"
            />
          </n-form-item>
        </n-form>
        <template #footer>
          <n-space>
            <n-button @click="importVisible = false">取消</n-button>
            <n-button type="primary" :loading="importing" @click="submitImport">导入</n-button>
          </n-space>
        </template>
      </n-drawer-content>
    </n-drawer>
    <n-drawer v-model:show="previewVisible" :width="previewWidth" placement="right">
      <n-drawer-content
        :title="`表单预览：${previewRecord?.name || ''}`"
        closable
        :native-scrollbar="false"
      >
        <n-alert type="info" :bordered="false" class="preview-tip">
          {{ previewRecord?.description || '只读预览试填效果，实际发起以流程绑定表单为准。' }}
        </n-alert>
        <FormRenderer
          v-if="previewRecord"
          :schema="previewRecord.schemaJson"
          :model-value="previewModel"
          mode="preview"
        />
      </n-drawer-content>
    </n-drawer>
  </div>
</template>

<script lang="ts" setup>
  import { h, reactive, ref, computed, onMounted } from 'vue';
  import { useDialog, useMessage } from 'naive-ui';
  import { BasicTable, TableAction } from '@/components/Table';
  import { BasicForm, useForm } from '@/components/Form/index';
  import { usePermission } from '@/hooks/web/usePermission';
  import { PlusOutlined } from '@vicons/antd';
  import { FormList, FormDelete, FormStatus, FormCopy, FormExport, FormImport } from '@/api/addons/approval';
  import { adaModalWidth, adaTableScrollX } from '@/utils/hotgo';
  import {
    formColumns,
    formSearchSchemas,
    loadFormOptions,
    type FormState,
  } from './model';
  import Designer from './designer.vue';
  import FormRenderer from './FormRenderer.vue';

  const dialog = useDialog();
  const message = useMessage();
  const { hasPermission } = usePermission();
  const actionRef = ref();
  const searchFormRef = ref<any>({});
  const designerRef = ref();
  const importVisible = ref(false);
  const importing = ref(false);
  const importData = ref('');
  const importWidth = computed(() => adaModalWidth(760));
  const previewVisible = ref(false);
  const previewRecord = ref<FormState | null>(null);
  const previewModel = ref<Record<string, any>>({});
  const previewWidth = computed(() => adaModalWidth(720));

  function openPreview(record: FormState) {
    previewRecord.value = { ...record };
    previewModel.value = {};
    previewVisible.value = true;
  }

  const actionColumn = reactive({
    width: 230,
    title: '操作',
    key: 'action',
    fixed: 'right',
    render(record: FormState) {
      return h(TableAction as any, {
        style: 'button',
        actions: [
          {
            label: '设计',
            onClick: handleEdit.bind(null, record),
            auth: ['/approval/form/edit'],
          },
          {
            label: '预览',
            onClick: openPreview.bind(null, record),
            auth: ['/approval/form/view'],
          },
        ],
        dropDownActions: [
          {
            label: '复制',
            key: 'copy',
            auth: ['/approval/form/copy'],
          },
          {
            label: record.status === 1 ? '停用' : '启用',
            key: 'toggle',
            auth: ['/approval/form/status'],
          },
          {
            label: '导出 JSON',
            key: 'export',
            auth: ['/approval/form/export'],
          },
          {
            label: '删除',
            key: 'delete',
            auth: ['/approval/form/delete'],
          },
        ],
        select: (key: string) => handleDropdownSelect(key, record),
      });
    },
  });

  const scrollX = computed(() => adaTableScrollX(formColumns, actionColumn.width));

  const [register] = useForm({
    gridProps: { cols: '1 s:1 m:2 l:3 xl:4 2xl:4' },
    labelWidth: 80,
    schemas: formSearchSchemas,
  });

  const loadDataTable = async (res: any) => {
    return await FormList({ ...(searchFormRef.value?.formModel ?? {}), ...res });
  };

  function reloadTable() {
    actionRef.value?.reload();
  }

  function addForm() {
    designerRef.value?.openModal(null);
  }

  function handleEdit(record: FormState) {
    designerRef.value?.openModal({ ...record });
  }

  function handleDropdownSelect(key: string, record: FormState) {
    if (key === 'copy') {
      FormCopy({ id: record.id }).then(() => {
        message.success('复制成功');
        reloadTable();
      });
    } else if (key === 'toggle') {
      const nextStatus = record.status === 1 ? 2 : 1;
      FormStatus({ id: record.id, status: nextStatus }).then(() => {
        message.success('操作成功');
        reloadTable();
      });
    } else if (key === 'export') {
      FormExport({ id: record.id }).then((data) => {
        downloadJson(`${record.formKey || 'form'}.json`, data);
        message.success('已导出 JSON');
      });
    } else if (key === 'delete') {
      dialog.warning({
        title: '警告',
        content: `确定删除表单模板「${record.name}」吗？`,
        positiveText: '确定',
        negativeText: '取消',
        onPositiveClick: () => {
          FormDelete({ id: record.id }).then(() => {
            message.success('删除成功');
            reloadTable();
          });
        },
      });
    }
  }

  function downloadJson(filename: string, data: any) {
    const blob = new Blob([JSON.stringify(data, null, 2)], { type: 'application/json;charset=utf-8' });
    const url = URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url;
    link.download = filename;
    document.body.appendChild(link);
    link.click();
    document.body.removeChild(link);
    URL.revokeObjectURL(url);
  }

  function openImport() {
    importData.value = '';
    importVisible.value = true;
  }

  function submitImport() {
    if (!importData.value.trim()) {
      message.error('请粘贴 JSON 数据');
      return;
    }
    importing.value = true;
    FormImport({ data: importData.value })
      .then(() => {
        message.success('导入成功');
        importVisible.value = false;
        reloadTable();
      })
      .finally(() => {
        importing.value = false;
      });
  }

  onMounted(() => {
    loadFormOptions();
  });
</script>

<style lang="less" scoped>
  .preview-tip {
    margin-bottom: 12px;
  }
</style>
