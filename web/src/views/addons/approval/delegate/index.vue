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
        :columns="delegateColumns"
        :request="loadDataTable"
        :row-key="(row) => row.id"
        :actionColumn="actionColumn"
        :scroll-x="scrollX"
        :resizeHeightOffset="-10000"
      >
        <template #tableTitle>
          <n-button
            v-if="hasPermission(['/approval/delegate/edit'])"
            type="primary"
            class="min-left-space"
            @click="addRule"
          >
            <template #icon>
              <n-icon><PlusOutlined /></n-icon>
            </template>
            新增规则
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
  import {
    DelegateList,
    DelegateFinish,
    DelegateDelete,
    DelegateTransferExisting,
  } from '@/api/addons/approval';
  import { adaTableScrollX } from '@/utils/hotgo';
  import {
    delegateColumns,
    delegateSchemas,
    loadDelegateOptions,
    type DelegateState,
  } from './model';
  import Edit from './edit.vue';

  const dialog = useDialog();
  const message = useMessage();
  const { hasPermission } = usePermission();
  const actionRef = ref();
  const searchFormRef = ref<any>({});
  const editRef = ref();

  const actionColumn = reactive({
    width: 200,
    title: '操作',
    key: 'action',
    fixed: 'right',
    render(record: DelegateState) {
      return h(TableAction as any, {
        style: 'button',
        actions: [
          {
            label: '编辑',
            onClick: handleEdit.bind(null, record),
            auth: ['/approval/delegate/edit'],
          },
        ],
        dropDownActions: [
          {
            label: '补转存量',
            key: 'transferExisting',
            ifShow: () => record.status === 1,
            auth: ['/approval/delegate/transferExisting'],
          },
          {
            label: '提前结束',
            key: 'finish',
            ifShow: () => record.status === 1,
            auth: ['/approval/delegate/finish'],
          },
          {
            label: '删除',
            key: 'delete',
            auth: ['/approval/delegate/delete'],
          },
        ],
        select: (key: string) => handleDropdownSelect(key, record),
      });
    },
  });

  const scrollX = computed(() => adaTableScrollX(delegateColumns, actionColumn.width));

  const [register] = useForm({
    gridProps: { cols: '1 s:1 m:2 l:3 xl:4 2xl:4' },
    labelWidth: 90,
    schemas: delegateSchemas,
  });

  const loadDataTable = async (res: any) => {
    return await DelegateList({ ...(searchFormRef.value?.formModel ?? {}), ...res });
  };

  function reloadTable() {
    actionRef.value?.reload();
  }

  function addRule() {
    editRef.value?.openModal(null);
  }

  function handleEdit(record: DelegateState) {
    editRef.value?.openModal({ ...record });
  }

  function handleDropdownSelect(key: string, record: DelegateState) {
    if (key === 'transferExisting') {
      DelegateTransferExisting({ id: record.id }).then((res: any) => {
        message.success(`已补转 ${res?.transferred || 0} 条存量待办`);
      });
    } else if (key === 'finish') {
      dialog.warning({
        title: '提前结束',
        content: `确定提前结束该离岗代审规则吗？`,
        positiveText: '确定',
        negativeText: '取消',
        onPositiveClick: () => {
          DelegateFinish({ id: record.id }).then(() => {
            message.success('已结束');
            reloadTable();
          });
        },
      });
    } else if (key === 'delete') {
      dialog.warning({
        title: '警告',
        content: '确定删除该离岗代审规则吗？',
        positiveText: '确定',
        negativeText: '取消',
        onPositiveClick: () => {
          DelegateDelete({ id: record.id }).then(() => {
            message.success('删除成功');
            reloadTable();
          });
        },
      });
    }
  }

  onMounted(() => {
    loadDelegateOptions();
  });
</script>

<style lang="less" scoped></style>
