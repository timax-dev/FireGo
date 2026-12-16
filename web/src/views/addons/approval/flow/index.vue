<template>
  <div>
    <div class="n-layout-page-header">
      <n-card :bordered="false" title="流程定义">
        管理本租户的审批流程定义，审批环节将编译为 gflow-engine 规则链 DSL
      </n-card>
    </div>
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
        :columns="columns"
        :request="loadDataTable"
        :row-key="(row) => row.id"
        :actionColumn="actionColumn"
        :scroll-x="scrollX"
        :resizeHeightOffset="-10000"
      >
        <template #tableTitle>
          <n-button
            v-if="hasPermission(['/approval/flow/edit'])"
            type="primary"
            class="min-left-space"
            @click="addFlow"
          >
            <template #icon>
              <n-icon>
                <PlusOutlined />
              </n-icon>
            </template>
            添加流程
          </n-button>
        </template>
      </BasicTable>
    </n-card>
    <Edit ref="editRef" @reloadTable="reloadTable" />
  </div>
</template>

<script lang="ts" setup>
  import { h, reactive, ref, computed, onMounted } from 'vue';
  import { useDialog, useMessage } from 'naive-ui';
  import { BasicTable, TableAction } from '@/components/Table';
  import { BasicForm, useForm } from '@/components/Form/index';
  import { usePermission } from '@/hooks/web/usePermission';
  import { PlusOutlined } from '@vicons/antd';
  import { FlowList, FlowDelete, FlowStatus } from '@/api/addons/approval';
  import { columns, schemas, loadOptions, State } from './model';
  import { adaTableScrollX } from '@/utils/hotgo';
  import Edit from './edit.vue';

  const dialog = useDialog();
  const message = useMessage();
  const { hasPermission } = usePermission();
  const actionRef = ref();
  const searchFormRef = ref<any>({});
  const editRef = ref();

  const actionColumn = reactive({
    width: 210,
    title: '操作',
    key: 'action',
    fixed: 'right',
    render(record: State) {
      return h(TableAction as any, {
        style: 'button',
        actions: [
          {
            label: '编辑',
            onClick: handleEdit.bind(null, record),
            auth: ['/approval/flow/edit'],
          },
        ],
        dropDownActions: [
          {
            label: '启用',
            key: 'enable',
            ifShow: () => record.status !== 1,
            auth: ['/approval/flow/status'],
          },
          {
            label: '停用',
            key: 'disable',
            ifShow: () => record.status === 1,
            auth: ['/approval/flow/status'],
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

  function handleDropdownSelect(key: string, record: State) {
    if (key === 'enable') {
      handleStatus(record, 1);
    } else if (key === 'disable') {
      handleStatus(record, 2);
    } else if (key === 'delete') {
      handleDelete(record);
    }
  }

  const scrollX = computed(() => adaTableScrollX(columns, actionColumn.width));

  const [register] = useForm({
    gridProps: { cols: '1 s:1 m:2 l:3 xl:4 2xl:4' },
    labelWidth: 80,
    schemas,
  });

  const loadDataTable = async (res) => {
    return await FlowList({ ...(searchFormRef.value?.formModel ?? {}), ...res });
  };

  function reloadTable() {
    actionRef.value?.reload();
  }

  function addFlow() {
    editRef.value?.openModal(null);
  }

  function handleEdit(record: State) {
    editRef.value?.openModal(record);
  }

  function handleStatus(record: State, status: number) {
    FlowStatus({ id: record.id, status }).then(() => {
      message.success('操作成功');
      reloadTable();
    });
  }

  function handleDelete(record: State) {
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

  onMounted(() => {
    loadOptions();
  });
</script>

<style lang="less" scoped></style>
