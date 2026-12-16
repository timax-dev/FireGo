<template>
  <div>
    <div class="n-layout-page-header">
      <n-card :bordered="false" title="审批工作台">
        处理审批待办、查看已办记录、我发起的申请与全部审批台账
      </n-card>
    </div>
    <n-card :bordered="false" class="proCard">
      <n-tabs v-model:value="activeTab" type="line" @update:value="handleTabChange">
        <n-tab-pane name="todo" tab="我的待办" />
        <n-tab-pane name="done" tab="我的已办" />
        <n-tab-pane name="my" tab="我发起的" />
        <n-tab-pane name="all" tab="全部流程" />
      </n-tabs>
      <BasicForm
        ref="searchFormRef"
        @register="register"
        @submit="reloadTable"
        @reset="reloadTable"
        @keyup.enter="reloadTable"
      />
      <BasicTable
        ref="actionRef"
        :columns="displayColumns"
        :request="loadDataTable"
        :row-key="(row) => row.taskId || row.instanceId || row.id"
        :actionColumn="actionColumn"
        :scroll-x="scrollX"
        :resizeHeightOffset="-10000"
      >
        <template #tableTitle>
          <n-tag type="info" :bordered="false" class="tab-tip">{{ activeTabLabel }}</n-tag>
        </template>
        <template #toolbar>
          <n-button size="small" @click="reloadTable">刷新</n-button>
        </template>
      </BasicTable>
    </n-card>
    <Detail ref="detailRef" @reloadTable="reloadTable" />
  </div>
</template>

<script lang="ts" setup>
  import { h, reactive, ref, computed, onMounted, watch } from 'vue';
  import { useRoute } from 'vue-router';
  import { BasicTable, TableAction } from '@/components/Table';
  import { BasicForm, useForm } from '@/components/Form/index';
  import { usePermission } from '@/hooks/web/usePermission';
  import {
    TaskTodo,
    TaskDone,
    InstanceMy,
    InstanceList,
  } from '@/api/addons/approval';
  import { taskColumns, instanceColumns, schemas, loadOptions } from './model';
  import { adaTableScrollX } from '@/utils/hotgo';
  import Detail from './detail.vue';

  const route = useRoute();
  const { hasPermission } = usePermission();
  const actionRef = ref();
  const searchFormRef = ref<any>({});
  const detailRef = ref();
  const activeTab = ref('todo');

  const isTaskTab = computed(() => activeTab.value === 'todo' || activeTab.value === 'done');
  const activeTabLabel = computed(() => {
    const map: Record<string, string> = {
      todo: '我的待办',
      done: '我的已办',
      my: '我发起的',
      all: '全部流程',
    };
    return map[activeTab.value] || '';
  });
  const displayColumns = computed(() => (isTaskTab.value ? taskColumns : instanceColumns));

  const actionColumn = reactive({
    width: 130,
    title: '操作',
    key: 'action',
    fixed: 'right',
    render(record: any) {
      return h(TableAction as any, {
        style: 'button',
        actions: [
          {
            label: activeTab.value === 'todo' ? '处理' : '查看详情',
            onClick: handleDetail.bind(null, record),
            auth: ['/approval/task/todo', '/approval/instance/detail'],
          },
        ],
      });
    },
  });

  const scrollX = computed(() => adaTableScrollX(displayColumns.value, actionColumn.width));

  const [register] = useForm({
    gridProps: { cols: '1 s:1 m:2 l:3 xl:4 2xl:4' },
    labelWidth: 80,
    schemas,
  });

  const loadDataTable = async (res) => {
    const params = { ...(searchFormRef.value?.formModel ?? {}), ...res };
    if (!params.keyword) {
      delete params.keyword;
    }
    switch (activeTab.value) {
      case 'done':
        return await TaskDone(params);
      case 'my':
        return await InstanceMy(params);
      case 'all':
        return await InstanceList(params);
      default:
        return await TaskTodo(params);
    }
  };

  function reloadTable() {
    actionRef.value?.reload();
  }

  function handleTabChange() {
    reloadTable();
  }

  function handleDetail(record: any) {
    const instanceId = record.instanceId || record.instance_id || '';
    if (!instanceId) return;
    detailRef.value?.openModal(instanceId);
  }

  function openFromQuery() {
    const instanceId = route.query.instanceId;
    if (instanceId && detailRef.value) {
      detailRef.value.openModal(String(instanceId));
    }
  }

  onMounted(() => {
    loadOptions();
    openFromQuery();
  });

  watch(
    () => route.query.instanceId,
    (val) => {
      if (val) {
        detailRef.value?.openModal(String(val));
      }
    }
  );
</script>

<style lang="less" scoped>
  .tab-tip {
    margin-left: 8px;
  }
</style>
