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
        :columns="flowColumns"
        :request="loadDataTable"
        :row-key="(row) => row.id"
        :actionColumn="actionColumn"
        :scroll-x="scrollX"
        :resizeHeightOffset="-10000"
      >
        <template #tableTitle>
          <n-space>
            <n-button
              v-if="hasPermission(['/approval/flow/edit'])"
              type="primary"
              class="min-left-space"
              @click="addFlow"
            >
              <template #icon>
                <n-icon><PlusOutlined /></n-icon>
              </template>
              添加流程
            </n-button>
            <n-button
              v-if="hasPermission(['/approval/flow/import'])"
              type="info"
              @click="openImport"
            >
              导入 JSON
            </n-button>
          </n-space>
        </template>
      </BasicTable>
    </n-card>
    <Wizard ref="wizardRef" @reloadTable="reloadTable" />
    <VersionsDrawer v-model:show="versionsVisible" :flow-key="versionsFlowKey" />
    <n-drawer v-model:show="importVisible" :width="importWidth" placement="right">
      <n-drawer-content title="导入流程 JSON" closable :native-scrollbar="false">
        <n-form label-placement="top">
          <n-form-item label="JSON 数据">
            <n-input
              v-model:value="importData"
              type="textarea"
              :autosize="{ minRows: 12, maxRows: 24 }"
              placeholder="粘贴导出的流程 JSON"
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
  </div>
</template>

<script lang="ts" setup>
  import { h, reactive, ref, computed, onMounted } from 'vue';
  import { useDialog, useMessage } from 'naive-ui';
  import { BasicTable, TableAction } from '@/components/Table';
  import { BasicForm, useForm } from '@/components/Form/index';
  import { usePermission } from '@/hooks/web/usePermission';
  import { PlusOutlined } from '@vicons/antd';
  import {
    FlowList,
    FlowDelete,
    FlowStatus,
    FlowCopy,
    FlowExport,
    FlowImport,
  } from '@/api/addons/approval';
  import { adaModalWidth, adaTableScrollX } from '@/utils/hotgo';
  import {
    flowColumns,
    flowSchemas,
    loadFlowOptions,
    type FlowState,
  } from './model';
  import Wizard from './wizard.vue';
  import VersionsDrawer from './VersionsDrawer.vue';

  const dialog = useDialog();
  const message = useMessage();
  const { hasPermission } = usePermission();
  const actionRef = ref();
  const searchFormRef = ref<any>({});
  const wizardRef = ref();
  const versionsVisible = ref(false);
  const versionsFlowKey = ref('');
  const importVisible = ref(false);
  const importing = ref(false);
  const importData = ref('');
  const importWidth = computed(() => adaModalWidth(760));

  const actionColumn = reactive({
    width: 220,
    title: '操作',
    key: 'action',
    fixed: 'right',
    render(record: FlowState) {
      return h(TableAction as any, {
        style: 'button',
        actions: [
          {
            label: '设计',
            onClick: handleEdit.bind(null, record),
            auth: ['/approval/flow/edit'],
          },
        ],
        dropDownActions: [
          {
            label: record.status === 1 ? '停用' : '启用',
            key: 'toggle',
            auth: ['/approval/flow/status'],
          },
          {
            label: '复制',
            key: 'copy',
            auth: ['/approval/flow/copy'],
          },
          {
            label: '版本历史',
            key: 'versions',
            auth: ['/approval/flow/versions'],
          },
          {
            label: '导出 JSON',
            key: 'export',
            auth: ['/approval/flow/export'],
          },
          {
            label: '删除',
            key: 'delete',
            auth: ['/approval/flow/delete'],
          },
        ],
        select: (key: string) => handleDropdownSelect(key, record),
      });
    },
  });

  const scrollX = computed(() => adaTableScrollX(flowColumns, actionColumn.width));

  const [register] = useForm({
    gridProps: { cols: '1 s:1 m:2 l:3 xl:4 2xl:4' },
    labelWidth: 80,
    schemas: flowSchemas,
  });

  const loadDataTable = async (res: any) => {
    return await FlowList({ ...(searchFormRef.value?.formModel ?? {}), ...res });
  };

  function reloadTable() {
    actionRef.value?.reload();
  }

  function addFlow() {
    wizardRef.value?.openModal(null);
  }

  function handleEdit(record: FlowState) {
    wizardRef.value?.openModal({ ...record });
  }

  function handleDropdownSelect(key: string, record: FlowState) {
    if (key === 'toggle') {
      const nextStatus = record.status === 1 ? 2 : 1;
      FlowStatus({ id: record.id, status: nextStatus }).then(() => {
        message.success('操作成功');
        reloadTable();
      });
    } else if (key === 'copy') {
      FlowCopy({ id: record.id }).then(() => {
        message.success('复制成功，已生成新草稿');
        reloadTable();
      });
    } else if (key === 'versions') {
      versionsFlowKey.value = record.flowKey;
      versionsVisible.value = true;
    } else if (key === 'export') {
      FlowExport({ id: record.id }).then((data) => {
        downloadJson(`${record.flowKey || 'flow'}.json`, data);
        message.success('已导出 JSON');
      });
    } else if (key === 'delete') {
      dialog.warning({
        title: '警告',
        content: `确定删除流程「${record.name}」吗？`,
        positiveText: '确定',
        negativeText: '取消',
        onPositiveClick: () => {
          FlowDelete({ id: record.id }).then(() => {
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
    FlowImport({ data: importData.value })
      .then(() => {
        message.success('导入成功，已保存为草稿');
        importVisible.value = false;
        reloadTable();
      })
      .finally(() => {
        importing.value = false;
      });
  }

  onMounted(() => {
    loadFlowOptions();
  });
</script>

<style lang="less" scoped></style>
