<template>
  <div>
    <div class="n-layout-page-header">
      <n-card :bordered="false" title="栏目管理">
        管理政务门户栏目树、导航展示与栏目级发布审批策略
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
        :pagination="false"
        default-expand-all
        :cascade="false"
        :request="loadDataTable"
        :row-key="(row) => row.id"
        :actionColumn="actionColumn"
        :expanded-row-keys="expandedKeys"
        @update:expanded-row-keys="updateExpandedKeys"
        :scroll-x="scrollX"
        :resizeHeightOffset="-10000"
      >
        <template #tableTitle>
          <n-button
            v-if="hasPermission(['/cms/menu/edit'])"
            type="primary"
            class="min-left-space"
            @click="addRoot"
          >
            <template #icon>
              <n-icon>
                <PlusOutlined />
              </n-icon>
            </template>
            添加栏目
          </n-button>
        </template>
        <template #toolbar>
          <n-button size="small" @click="reloadTable">刷新</n-button>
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
  import { MenuTree, MenuDelete, MenuStatus } from '@/api/addons/cms';
  import { columns, schemas, loadOptions, newState, State } from './model';
  import { adaTableScrollX } from '@/utils/hotgo';
  import Edit from './edit.vue';

  const dialog = useDialog();
  const message = useMessage();
  const { hasPermission } = usePermission();
  const actionRef = ref();
  const searchFormRef = ref<any>({});
  const editRef = ref();
  const expandedKeys = ref<any[]>([]);

  function collectKeys(nodes: any[], out: any[]) {
    for (const node of nodes || []) {
      out.push(node.id);
      if (node.children && node.children.length) {
        collectKeys(node.children, out);
      }
    }
  }

  const actionColumn = reactive({
    width: 250,
    title: '操作',
    key: 'action',
    fixed: 'right',
    render(record: State) {
      return h(TableAction as any, {
        style: 'button',
        actions: [
          {
            label: '添加子栏目',
            onClick: handleAdd.bind(null, record),
            auth: ['/cms/menu/edit'],
          },
          {
            label: '编辑',
            onClick: handleEdit.bind(null, record),
            auth: ['/cms/menu/edit'],
          },
        ],
        dropDownActions: [
          {
            label: '启用',
            ifShow: () => record.status !== 1,
            onClick: handleStatus.bind(null, record, 1),
            auth: ['/cms/menu/status'],
          },
          {
            label: '停用',
            ifShow: () => record.status === 1,
            onClick: handleStatus.bind(null, record, 2),
            auth: ['/cms/menu/status'],
          },
          {
            label: '删除',
            onClick: handleDelete.bind(null, record),
            auth: ['/cms/menu/delete'],
          },
        ],
      });
    },
  });

  const scrollX = computed(() => adaTableScrollX(columns, actionColumn.width));

  const [register] = useForm({
    gridProps: { cols: '1 s:1 m:2 l:3 xl:4 2xl:4' },
    labelWidth: 80,
    schemas,
  });

  const loadDataTable = async (res = {}) => {
    const params = { ...(searchFormRef.value?.formModel ?? {}), ...res };
    if (!params.keyword) delete params.keyword;
    if (!params.status) delete params.status;
    const data = await MenuTree(params);
    const keys: any[] = [];
    collectKeys(data?.list || [], keys);
    expandedKeys.value = keys;
    return { list: data?.list || [], totalCount: keys.length };
  };

  function updateExpandedKeys(keys: any[]) {
    expandedKeys.value = keys;
  }

  function reloadTable() {
    actionRef.value?.reload();
  }

  function addRoot() {
    editRef.value?.openModal(null);
  }

  function handleAdd(record: State) {
    const state = newState(null);
    state.pid = record.id;
    editRef.value?.openModal(state);
  }

  function handleEdit(record: State) {
    editRef.value?.openModal(record);
  }

  function handleStatus(record: State, status: number) {
    MenuStatus({ id: record.id, status }).then(() => {
      message.success('操作成功');
      reloadTable();
    });
  }

  function handleDelete(record: State) {
    dialog.warning({
      title: '警告',
      content: `确定删除栏目「${record.name}」吗？`,
      positiveText: '确定',
      negativeText: '取消',
      onPositiveClick: () => {
        MenuDelete({ id: record.id }).then(() => {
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
