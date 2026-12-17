<template>
  <n-drawer :show="show" :width="drawerWidth" placement="right" @update:show="handleShowChange">
    <n-drawer-content :title="drawerTitle" closable :native-scrollbar="false">
      <n-tabs v-model:value="activeTab" type="line" @update:value="handleTabChange">
        <n-tab-pane name="active">
          <template #tab>在途审批单</template>
        </n-tab-pane>
        <n-tab-pane v-if="canViewDeleteLogs" name="logs">
          <template #tab>删除留痕</template>
        </n-tab-pane>
      </n-tabs>

      <template v-if="activeTab === 'active'">
        <BasicTable
          ref="activeTableRef"
          :columns="activeColumns"
          :request="loadActive"
          :row-key="(row) => row.instanceId"
          :actionColumn="activeActionColumn"
          :scroll-x="activeScrollX"
          :resizeHeightOffset="-10000"
        >
          <template #tableTitle>
            <n-space align="center">
              <n-tag size="small" type="info" :bordered="false">流程：{{ flowName || flowKey }}</n-tag>
              <n-button size="small" @click="reloadActive">刷新</n-button>
            </n-space>
          </template>
        </BasicTable>
      </template>

      <template v-else>
        <BasicTable
          ref="logTableRef"
          :columns="logColumns"
          :request="loadLogs"
          :row-key="(row) => row.id"
          :scroll-x="logScrollX"
          :resizeHeightOffset="-10000"
        >
          <template #tableTitle>
            <n-space align="center">
              <n-tag size="small" type="info" :bordered="false">流程：{{ flowName || flowKey }}</n-tag>
              <n-button size="small" @click="reloadLogs">刷新</n-button>
            </n-space>
          </template>
        </BasicTable>
      </template>
    </n-drawer-content>
  </n-drawer>

  <n-drawer v-model:show="reasonVisible" :width="reasonWidth" placement="right">
    <n-drawer-content title="删除在途流程" closable :native-scrollbar="false">
      <n-alert type="warning" :bordered="false" class="delete-tip">
        删除后将归档该在途实例并强制写入删除留痕审计（不可撤销）。
      </n-alert>
      <n-form label-placement="top">
        <n-form-item label="在途审批单">
          <n-input :value="deleteTargetTitle" disabled placeholder="请选择在途审批单" />
        </n-form-item>
        <n-form-item label="删除原因（必填）">
          <n-input
            v-model:value="deleteReason"
            type="textarea"
            :autosize="{ minRows: 3, maxRows: 6 }"
            placeholder="请输入删除原因"
          />
        </n-form-item>
      </n-form>
      <template #footer>
        <n-space>
          <n-button @click="reasonVisible = false">取消</n-button>
          <n-button type="error" :loading="deleting" @click="confirmDelete">确认删除</n-button>
        </n-space>
      </template>
    </n-drawer-content>
  </n-drawer>
</template>

<script lang="ts" setup>
  import { computed, h, reactive, ref, watch } from 'vue';
  import { useRouter } from 'vue-router';
  import { NTag, useMessage } from 'naive-ui';
  import { BasicTable, TableAction } from '@/components/Table';
  import { usePermission } from '@/hooks/web/usePermission';
  import {
    MonitorDelete,
    MonitorDeleteLogs,
    MonitorInstances,
  } from '@/api/addons/approval';
  import { adaModalWidth, adaTableScrollX } from '@/utils/hotgo';
  import { buildApprovalJumpPath, resolveApprovalRoutePath } from '../policy';
  import { statusLabel } from '../monitor/model';

  const props = withDefaults(
    defineProps<{
      show: boolean;
      flowKey?: string;
      flowName?: string;
    }>(),
    { flowKey: '', flowName: '' }
  );

  const emit = defineEmits<{
    (e: 'update:show', value: boolean): void;
    (e: 'changed'): void;
  }>();

  const router = useRouter();
  const message = useMessage();
  const { hasPermission } = usePermission();
  const canViewDeleteLogs = computed(() => hasPermission(['/approval/monitor/deleteLogs']));

  const activeTab = ref('active');
  const activeTableRef = ref();
  const logTableRef = ref();
  const reasonVisible = ref(false);
  const deleting = ref(false);
  const deleteTarget = ref<Record<string, any> | null>(null);
  const deleteReason = ref('');

  const drawerWidth = computed(() => adaModalWidth(880));
  const reasonWidth = computed(() => adaModalWidth(520));
  const drawerTitle = computed(() => `在途流程 · ${props.flowName || props.flowKey || '-'}`);
  const deleteTargetTitle = computed(() => {
    const row = deleteTarget.value;
    if (!row) return '';
    return `${row.name || row.bizTitle || row.instanceId || ''}（${row.instanceId || ''}）`;
  });

  const activeColumns = [
    { title: '实例ID', key: 'instanceId', align: 'left', width: 220 },
    { title: '单据名称', key: 'name', align: 'left', width: 180 },
    { title: '发起人', key: 'startUserName', align: 'left', width: 100 },
    { title: '当前节点', key: 'currentActivity', align: 'left', width: 140 },
    {
      title: '状态',
      key: 'status',
      align: 'left',
      width: 100,
      render(row: any) {
        const type = row.status === 'suspended' ? 'warning' : row.status === 'draft' ? 'default' : 'primary';
        return h(
          NTag as any,
          { type, bordered: false, size: 'small' },
          { default: () => statusLabel(row.status) }
        );
      },
    },
    { title: '创建时间', key: 'createdAt', align: 'left', width: 180 },
  ];

  const logColumns = [
    { title: '单据标题', key: 'bizTitle', align: 'left', width: 180 },
    {
      title: '删除前状态',
      key: 'statusBefore',
      align: 'left',
      width: 110,
      render(row: any) {
        const st = String(row.statusBefore || '').toLowerCase();
        const type = st === 'suspended' ? 'warning' : st === 'draft' ? 'default' : 'primary';
        return h(
          NTag as any,
          { type, bordered: false, size: 'small' },
          { default: () => statusLabel(row.statusBefore) }
        );
      },
    },
    { title: '当时节点', key: 'currentNode', align: 'left', width: 140 },
    { title: '删除原因', key: 'reason', align: 'left', width: 200 },
    { title: '操作人', key: 'operatorName', align: 'left', width: 100 },
    { title: '删除时间', key: 'deletedAt', align: 'left', width: 180 },
  ];

  const activeActionColumn = reactive({
    width: 220,
    title: '操作',
    key: 'action',
    fixed: 'right',
    render(record: any) {
      return h(TableAction as any, {
        style: 'button',
        actions: [
          {
            label: '查看详情',
            onClick: () => jumpDetail(record.instanceId),
          },
          {
            label: '删除在途流程',
            type: 'error',
            auth: ['/approval/monitor/instance/delete'],
            onClick: () => openDelete(record),
          },
        ],
      });
    },
  });

  const activeScrollX = computed(() => adaTableScrollX(activeColumns, activeActionColumn.width));
  const logScrollX = computed(() => adaTableScrollX(logColumns, 0));

  async function loadActive(res: any) {
    const page = Number(res?.page || 1);
    const pageSize = Number(res?.pageSize || 10);
    const results = await Promise.all(
      ['active', 'suspended', 'draft'].map((status) =>
        MonitorInstances({
          flowKey: props.flowKey,
          status,
          page: 1,
          pageSize: 200,
        }).catch(() => ({ list: [] as Array<Record<string, any>> }))
      )
    );
    const seen = new Map<string, Record<string, any>>();
    for (const result of results) {
      for (const row of result?.list || []) {
        const id = String(row?.instanceId || '');
        if (!id) continue;
        const st = String(row?.status || '').toLowerCase();
        if (!['active', 'suspended', 'draft'].includes(st)) continue;
        seen.set(id, row);
      }
    }
    const all = Array.from(seen.values()).sort((a, b) =>
      String(b?.createdAt || '').localeCompare(String(a?.createdAt || ''))
    );
    const start = (page - 1) * pageSize;
    return {
      list: all.slice(start, start + pageSize),
      totalCount: all.length,
      pageCount: all.length > 0 ? Math.ceil(all.length / pageSize) : 0,
      page,
      pageSize,
    };
  }

  async function loadLogs(res: any) {
    return await MonitorDeleteLogs({
      ...res,
      flowKey: props.flowKey,
    });
  }

  function reloadActive() {
    activeTableRef.value?.reload({ page: 1 });
  }

  function reloadLogs() {
    logTableRef.value?.reload({ page: 1 });
  }

  function handleTabChange(value: string) {
    if (value === 'active') reloadActive();
    else reloadLogs();
  }

  function handleShowChange(value: boolean) {
    emit('update:show', value);
  }

  function jumpDetail(instanceId: string) {
    const routePath = resolveApprovalRoutePath(router.getRoutes());
    const path = buildApprovalJumpPath(routePath, instanceId);
    if (!path) {
      message.warning('未找到审批工作台菜单');
      return;
    }
    emit('update:show', false);
    router.push(path);
  }

  function openDelete(record: Record<string, any>) {
    deleteTarget.value = record;
    deleteReason.value = '';
    reasonVisible.value = true;
  }

  function confirmDelete() {
    const reason = deleteReason.value.trim();
    if (!reason) {
      message.error('请填写删除原因');
      return;
    }
    const instanceId = String(deleteTarget.value?.instanceId || '');
    if (!instanceId) return;
    deleting.value = true;
    MonitorDelete({ instanceId, reason })
      .then(() => {
        message.success('在途流程已删除并记录审计留痕');
        reasonVisible.value = false;
        reloadActive();
        reloadLogs();
        emit('changed');
      })
      .finally(() => {
        deleting.value = false;
      });
  }

  watch(
    () => [props.show, props.flowKey] as const,
    ([visible, flowKey], [prevVisible]) => {
      if (!visible || !flowKey) return;
      if (!prevVisible) {
        activeTab.value = 'active';
      }
      if (activeTab.value === 'active') {
        reloadActive();
      } else if (canViewDeleteLogs.value) {
        reloadLogs();
      }
    }
  );
</script>

<style lang="less" scoped>
  .delete-tip {
    margin-bottom: 12px;
  }
</style>
