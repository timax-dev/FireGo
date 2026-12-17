<template>
  <div>
    <n-card :bordered="false" class="proCard">
      <n-tabs v-model:value="activeTab" type="line" @update:value="handleTabChange">
        <n-tab-pane name="instance">
          <template #tab>流程实例</template>
        </n-tab-pane>
        <n-tab-pane name="task">
          <template #tab>任务监控</template>
        </n-tab-pane>
        <n-tab-pane name="deleteLog">
          <template #tab>删除留痕</template>
        </n-tab-pane>
      </n-tabs>

      <template v-if="activeTab === 'instance'">
        <div class="backlog-bar">
          <span class="backlog-title">待办积压 Top10：</span>
          <n-tag v-if="filterProcessId" type="primary" closable @close="clearBacklogFilter">
            当前筛选：{{ filterLabel }}
          </n-tag>
          <n-empty v-if="backlog.length === 0" size="small" description="暂无积压" />
          <n-tag
            v-for="item in backlog"
            :key="item.processDefId"
            size="small"
            :type="filterProcessId === item.processDefId ? 'primary' : 'default'"
            class="backlog-tag"
            @click="applyBacklogFilter(item)"
          >
            {{ item.processName || item.processDefId }}（{{ item.activeCount }}）
          </n-tag>
        </div>
        <BasicForm
          ref="instSearchRef"
          @register="registerInst"
          @submit="reloadInst"
          @reset="reloadInst"
          @keyup.enter="reloadInst"
        />
        <BasicTable
          ref="instActionRef"
          :columns="monitorInstanceColumns"
          :request="loadInstances"
          :row-key="(row) => row.instanceId"
          :actionColumn="instActionColumn"
          :scroll-x="instScrollX"
          :resizeHeightOffset="-10000"
        >
          <template #tableTitle>
            <n-space>
              <n-button size="small" @click="loadBacklog">刷新积压</n-button>
              <n-button size="small" type="warning" :loading="stuckLoading" @click="checkStuckInstances">
                卡单检测
              </n-button>
            </n-space>
          </template>
        </BasicTable>
      </template>

      <template v-else-if="activeTab === 'task'">
        <div class="task-tabs">
          <n-tag
            v-for="t in taskTabs"
            :key="t.value"
            checkable
            :checked="taskTab === t.value"
            :bordered="false"
            @update:checked="switchTaskTab(t.value)"
          >
            {{ t.label }}
          </n-tag>
        </div>
        <BasicForm
          ref="taskSearchRef"
          @register="registerTask"
          @submit="reloadTasks"
          @reset="reloadTasks"
          @keyup.enter="reloadTasks"
        />
        <BasicTable
          ref="taskActionRef"
          :columns="monitorTaskColumns"
          :request="loadTasks"
          :row-key="(row) => row.taskId"
          :actionColumn="taskActionColumn"
          :scroll-x="taskScrollX"
          :resizeHeightOffset="-10000"
        />
      </template>

      <template v-else>
        <BasicForm
          ref="deleteLogSearchRef"
          @register="registerDeleteLog"
          @submit="reloadDeleteLogs"
          @reset="reloadDeleteLogs"
          @keyup.enter="reloadDeleteLogs"
        />
        <BasicTable
          ref="deleteLogActionRef"
          :columns="monitorDeleteLogColumns"
          :request="loadDeleteLogs"
          :row-key="(row) => row.id"
          :actionColumn="deleteLogActionColumn"
          :scroll-x="deleteLogScrollX"
          :resizeHeightOffset="-10000"
        />
      </template>
    </n-card>

    <VariableDrawer ref="variableRef" @done="refreshCurrent" />
    <ProxyAuditDrawer ref="proxyAuditRef" @done="refreshCurrent" />

    <n-drawer v-model:show="reasonVisible" :width="reasonWidth" placement="right">
      <n-drawer-content :title="reasonTitle" closable :native-scrollbar="false">
        <n-form label-placement="top">
          <n-form-item :label="reasonMode === 'redrive' ? '重驱说明（可选）' : '原因（必填）'">
            <n-input
              v-model:value="reasonText"
              type="textarea"
              :autosize="{ minRows: 3, maxRows: 6 }"
              :placeholder="reasonMode === 'redrive' ? '请输入重驱说明' : '请输入操作原因'"
            />
          </n-form-item>
        </n-form>
        <template #footer>
          <n-space>
            <n-button @click="reasonVisible = false">取消</n-button>
            <n-button type="primary" :loading="reasonSaving" @click="confirmReasonAction">确定</n-button>
          </n-space>
        </template>
      </n-drawer-content>
    </n-drawer>

    <n-drawer v-model:show="assignVisible" :width="assignWidth" placement="right">
      <n-drawer-content :title="assignMode === 'reassign' ? '强制重分配任务' : '直接指派任务'" closable :native-scrollbar="false">
        <n-alert
          v-if="assignMode === 'assign'"
          type="info"
          :bordered="false"
          class="assign-tip"
        >
          指派后任务直接进入办理中，无需先认领
        </n-alert>
        <n-form label-placement="top">
          <n-form-item label="目标任务成员">
            <n-select
              v-model:value="assignUserId"
              :options="memberOptions"
              filterable
              placeholder="请选择本租户成员"
            />
          </n-form-item>
          <n-form-item :label="assignMode === 'reassign' ? '改派原因（必填）' : '指派原因（必填）'">
            <n-input
              v-model:value="assignReason"
              type="textarea"
              :autosize="{ minRows: 2, maxRows: 4 }"
              :placeholder="assignMode === 'reassign' ? '请输入改派原因' : '请输入指派原因'"
            />
          </n-form-item>
        </n-form>
        <template #footer>
          <n-space>
            <n-button @click="assignVisible = false">取消</n-button>
            <n-button type="primary" :loading="assignSaving" @click="confirmAssign">确定</n-button>
          </n-space>
        </template>
      </n-drawer-content>
    </n-drawer>

    <n-drawer v-model:show="stuckVisible" :width="stuckWidth" placement="right">
      <n-drawer-content title="卡单检测结果" closable :native-scrollbar="false">
        <n-spin :show="stuckLoading" description="检测中...">
          <n-empty v-if="stuckList.length === 0" description="当前未发现卡单实例" />
          <div v-else class="stuck-list">
            <div v-for="item in stuckList" :key="item.instanceId" class="stuck-item">
              <div class="stuck-head">
                <span class="stuck-title">{{ item.name || item.flowName || item.instanceId }}</span>
                <n-button size="tiny" type="warning" @click="redriveStuck(item.instanceId)">
                  立即重驱
                </n-button>
              </div>
              <div class="stuck-meta">
                实例：{{ item.instanceId }} · 流程：{{ item.flowKey || '-' }} · 当前节点：{{ item.currentActivity || '-' }}
              </div>
            </div>
          </div>
        </n-spin>
        <template #footer>
          <n-space justify="end">
            <n-button @click="stuckVisible = false">关闭</n-button>
          </n-space>
        </template>
      </n-drawer-content>
    </n-drawer>

    <n-drawer v-model:show="snapshotVisible" :width="snapshotWidth" placement="right">
      <n-drawer-content title="删除前单据快照 JSON" closable :native-scrollbar="false">
        <n-code :code="snapshotText" language="json" :hljs="hljs" word-wrap />
        <template #footer>
          <n-space justify="end">
            <n-button @click="snapshotVisible = false">关闭</n-button>
          </n-space>
        </template>
      </n-drawer-content>
    </n-drawer>
  </div>
</template>

<script lang="ts" setup>
  import { computed, h, onMounted, reactive, ref } from 'vue';
  import { useRouter } from 'vue-router';
  import hljs from 'highlight.js/lib/core';
  import jsonLang from 'highlight.js/lib/languages/json';
  import { useMessage } from 'naive-ui';
  import { BasicTable, TableAction } from '@/components/Table';
  import { BasicForm, useForm } from '@/components/Form/index';
  import {
    MonitorBacklog,
    MonitorInstances,
    MonitorTasks,
    MonitorSuspend,
    MonitorActivate,
    MonitorTerminate,
    MonitorDelete,
    MonitorDeleteLogs,
    MonitorStuck,
    MonitorRedrive,
    MonitorReassign,
    MonitorAssign,
    FlowApproverOptions,
  } from '@/api/addons/approval';
  import { adaModalWidth, adaTableScrollX } from '@/utils/hotgo';
  import {
    monitorInstanceColumns,
    monitorTaskColumns,
    monitorDeleteLogColumns,
    monitorInstanceSchemas,
    monitorTaskSchemas,
    monitorDeleteLogSchemas,
    loadMonitorOptions,
  } from './model';
  import { resolveApprovalRoutePath, buildApprovalJumpPath } from '../policy';
  import VariableDrawer from './VariableDrawer.vue';
  import ProxyAuditDrawer from './ProxyAuditDrawer.vue';

  hljs.registerLanguage('json', jsonLang);

  const router = useRouter();
  const message = useMessage();

  const activeTab = ref('instance');
  const taskTab = ref('all');
  const backlog = ref<Array<Record<string, any>>>([]);
  const filterProcessId = ref('');
  const filterLabel = ref('');
  const instSearchRef = ref<any>({});
  const taskSearchRef = ref<any>({});
  const deleteLogSearchRef = ref<any>({});
  const instActionRef = ref();
  const taskActionRef = ref();
  const deleteLogActionRef = ref();
  const variableRef = ref();
  const proxyAuditRef = ref();
  const snapshotVisible = ref(false);
  const snapshotText = ref('{}');
  const snapshotWidth = computed(() => adaModalWidth(720));

  const reasonVisible = ref(false);
  const reasonSaving = ref(false);
  const reasonMode = ref<'terminate' | 'delete' | 'redrive'>('terminate');
  const reasonText = ref('');
  const reasonTargetId = ref('');
  const reasonWidth = computed(() => adaModalWidth(520));

  const assignVisible = ref(false);
  const assignSaving = ref(false);
  const assignMode = ref<'reassign' | 'assign'>('reassign');
  const assignTaskId = ref('');
  const assignUserId = ref<number | null>(null);
  const assignReason = ref('');
  const assignWidth = computed(() => adaModalWidth(520));
  const stuckVisible = ref(false);
  const stuckLoading = ref(false);
  const stuckList = ref<Array<Record<string, any>>>([]);
  const stuckWidth = computed(() => adaModalWidth(640));
  const members = ref<Array<Record<string, any>>>([]);
  const memberOptions = computed(() =>
    members.value.map((m: any) => ({ label: m.name || m.username || String(m.id), value: Number(m.id) }))
  );

  const taskTabs = [
    { label: '全部任务', value: 'all' },
    { label: '超时任务', value: 'overdue' },
    { label: '待指派', value: 'unassigned' },
  ];

  const instActionColumn = reactive({
    width: 220,
    title: '操作',
    key: 'action',
    fixed: 'right',
    render(record: any) {
      return h(TableAction as any, {
        style: 'button',
        actions: [
          {
            label: '详情',
            onClick: handleJumpDetail.bind(null, record.instanceId),
            auth: ['/approval/monitor/instances', '/approval/instance/detail'],
          },
          {
            label: '变量',
            onClick: (() => variableRef.value?.openModal(record.instanceId)),
            auth: ['/approval/monitor/instance/variables'],
          },
        ],
        dropDownActions: [
          {
            label: record.status === 'suspended' ? '恢复' : '挂起',
            key: 'toggleSuspend',
            ifShow: () => record.status === 'active' || record.status === 'suspended',
            auth: record.status === 'suspended'
              ? ['/approval/monitor/instance/activate']
              : ['/approval/monitor/instance/suspend'],
          },
          {
            label: '强制终止',
            key: 'terminate',
            ifShow: () => record.status === 'active' || record.status === 'suspended',
            auth: ['/approval/monitor/instance/terminate'],
          },
          {
            label: '卡单重驱',
            key: 'redrive',
            ifShow: () => record.status === 'active' || record.status === 'suspended',
            auth: ['/approval/monitor/instance/redrive'],
          },
          {
            label: '删除在途',
            key: 'delete',
            ifShow: () => ['active', 'suspended', 'draft'].includes(String(record.status || '').toLowerCase()),
            auth: ['/approval/monitor/instance/delete'],
          },
        ],
        select: (key: string) => handleInstSelect(key, record),
      });
    },
  });

  const deleteLogActionColumn = reactive({
    width: 140,
    title: '操作',
    key: 'action',
    fixed: 'right',
    render(record: any) {
      return h(TableAction as any, {
        style: 'button',
        actions: [
          {
            label: '查看快照',
            onClick: () => openSnapshotDrawer(record),
          },
        ],
      });
    },
  });

  const taskActionColumn = reactive({
    width: 170,
    title: '操作',
    key: 'action',
    fixed: 'right',
    render(record: any) {
      return h(TableAction as any, {
        style: 'button',
        actions: [
          {
            label: '详情',
            onClick: handleJumpDetail.bind(null, record.instanceId),
            auth: ['/approval/monitor/tasks', '/approval/instance/detail'],
          },
        ],
        dropDownActions: [
          {
            label: '重分配',
            key: 'reassign',
            auth: ['/approval/monitor/task/reassign'],
          },
          {
            label: '直接指派',
            key: 'assign',
            auth: ['/approval/monitor/task/assign'],
          },
          {
            label: '管理员代审',
            key: 'proxyAudit',
            auth: ['/approval/monitor/task/proxyAudit'],
          },
        ],
        select: (key: string) => handleTaskSelect(key, record),
      });
    },
  });

  const instScrollX = computed(() => adaTableScrollX(monitorInstanceColumns, instActionColumn.width));
  const taskScrollX = computed(() => adaTableScrollX(monitorTaskColumns, taskActionColumn.width));
  const deleteLogScrollX = computed(() => adaTableScrollX(monitorDeleteLogColumns, deleteLogActionColumn.width));

  const [registerInst] = useForm({
    gridProps: { cols: '1 s:1 m:2 l:3 xl:4 2xl:4' },
    labelWidth: 80,
    schemas: monitorInstanceSchemas,
  });
  const [registerTask] = useForm({
    gridProps: { cols: '1 s:1 m:2 l:3 xl:4 2xl:4' },
    labelWidth: 80,
    schemas: monitorTaskSchemas,
  });
  const [registerDeleteLog] = useForm({
    gridProps: { cols: '1 s:1 m:2 l:3 xl:4 2xl:4' },
    labelWidth: 80,
    schemas: monitorDeleteLogSchemas,
  });

  const loadInstances = async (res: any) => {
    const params = {
      ...(instSearchRef.value?.formModel ?? {}),
      ...res,
    };
    if (filterProcessId.value) params.processId = filterProcessId.value;
    return await MonitorInstances(params);
  };

  const loadTasks = async (res: any) => {
    const params = {
      ...(taskSearchRef.value?.formModel ?? {}),
      ...res,
      tab: taskTab.value,
    };
    return await MonitorTasks(params);
  };

  function reloadInst() {
    instActionRef.value?.reload({ page: 1 });
  }

  function reloadTasks() {
    taskActionRef.value?.reload({ page: 1 });
  }

  const loadDeleteLogs = async (res: any) => {
    const params = {
      ...(deleteLogSearchRef.value?.formModel ?? {}),
      ...res,
    };
    return await MonitorDeleteLogs(params);
  };

  function reloadDeleteLogs() {
    deleteLogActionRef.value?.reload({ page: 1 });
  }

  function refreshCurrent() {
    if (activeTab.value === 'instance') reloadInst();
    else if (activeTab.value === 'task') reloadTasks();
    else reloadDeleteLogs();
  }

  function handleTabChange() {
    refreshCurrent();
  }

  function switchTaskTab(value: string) {
    taskTab.value = value;
    reloadTasks();
  }

  function loadBacklog() {
    MonitorBacklog()
      .then((res) => {
        backlog.value = res?.list || [];
      })
      .catch(() => {
        backlog.value = [];
      });
  }

  function applyBacklogFilter(item: Record<string, any>) {
    filterProcessId.value = item.processDefId || '';
    filterLabel.value = item.processName || item.processDefId || '';
    reloadInst();
  }

  function clearBacklogFilter() {
    filterProcessId.value = '';
    filterLabel.value = '';
    reloadInst();
  }

  function handleJumpDetail(instanceId: string) {
    const routePath = resolveApprovalRoutePath(router.getRoutes());
    const path = buildApprovalJumpPath(routePath, instanceId);
    if (!path) {
      message.warning('未找到审批工作台菜单');
      return;
    }
    router.push(path);
  }

  function handleInstSelect(key: string, record: Record<string, any>) {
    if (key === 'toggleSuspend') {
      const req =
        record.status === 'suspended'
          ? MonitorActivate({ instanceId: record.instanceId })
          : MonitorSuspend({ instanceId: record.instanceId });
      req.then(() => {
        message.success('操作成功');
        refreshCurrent();
      });
    } else if (key === 'terminate') {
      openReasonDrawer('terminate', record.instanceId);
    } else if (key === 'redrive') {
      openReasonDrawer('redrive', record.instanceId);
    } else if (key === 'delete') {
      openReasonDrawer('delete', record.instanceId);
    }
  }

  function openReasonDrawer(mode: 'terminate' | 'delete' | 'redrive', instanceId: string) {
    reasonMode.value = mode;
    reasonTargetId.value = instanceId;
    reasonText.value = '';
    reasonVisible.value = true;
  }

  const reasonTitle = computed(() => {
    if (reasonMode.value === 'terminate') return '强制终止流程实例';
    if (reasonMode.value === 'delete') return '删除流程实例';
    return '重驱卡单实例';
  });

  function confirmReasonAction() {
    const reason = reasonText.value.trim();
    if (reasonMode.value !== 'redrive' && !reason) {
      message.error('请填写操作原因');
      return;
    }
    reasonSaving.value = true;
    let req: Promise<any>;
    if (reasonMode.value === 'terminate') {
      req = MonitorTerminate({ instanceId: reasonTargetId.value, reason });
    } else if (reasonMode.value === 'delete') {
      req = MonitorDelete({ instanceId: reasonTargetId.value, reason });
    } else {
      req = MonitorRedrive({ instanceId: reasonTargetId.value });
    }
    req
      .then(() => {
        message.success('操作成功');
        reasonVisible.value = false;
        refreshCurrent();
        loadBacklog();
      })
      .finally(() => {
        reasonSaving.value = false;
      });
  }

  function handleTaskSelect(key: string, record: Record<string, any>) {
    if (key === 'reassign' || key === 'assign') {
      openAssignDrawer(key, record.taskId);
    } else if (key === 'proxyAudit') {
      proxyAuditRef.value?.openModal(record);
    }
  }

  function openAssignDrawer(mode: 'reassign' | 'assign', taskId: string) {
    assignMode.value = mode;
    assignTaskId.value = taskId;
    assignUserId.value = null;
    assignReason.value = '';
    assignVisible.value = true;
  }

  function confirmAssign() {
    if (!assignUserId.value) {
      message.error('请选择目标任务成员');
      return;
    }
    if (!assignReason.value.trim()) {
      message.error(assignMode.value === 'reassign' ? '请填写改派原因' : '请填写指派原因');
      return;
    }
    assignSaving.value = true;
    const req =
      assignMode.value === 'reassign'
        ? MonitorReassign({
            taskId: assignTaskId.value,
            newAssignee: Number(assignUserId.value),
            reason: assignReason.value.trim(),
          })
        : MonitorAssign({
            taskId: assignTaskId.value,
            assignee: Number(assignUserId.value),
            reason: assignReason.value.trim(),
          });
    req
      .then(() => {
        message.success('操作成功');
        assignVisible.value = false;
        refreshCurrent();
      })
      .finally(() => {
        assignSaving.value = false;
      });
  }

  function checkStuckInstances() {
    stuckLoading.value = true;
    stuckVisible.value = true;
    MonitorStuck()
      .then((res: any) => {
        stuckList.value = res?.list || [];
      })
      .catch(() => {
        stuckList.value = [];
      })
      .finally(() => {
        stuckLoading.value = false;
      });
  }

  function redriveStuck(instanceId: string) {
    MonitorRedrive({ instanceId })
      .then(() => {
        message.success('已触发卡单重驱');
        checkStuckInstances();
        refreshCurrent();
      })
      .catch(() => {});
  }

  function openSnapshotDrawer(record: Record<string, any>) {
    const raw = String(record?.snapshotJson || '').trim();
    if (!raw) {
      snapshotText.value = '{}';
    } else {
      try {
        snapshotText.value = JSON.stringify(JSON.parse(raw), null, 2);
      } catch {
        snapshotText.value = raw;
      }
    }
    snapshotVisible.value = true;
  }

  function loadMembers() {
    FlowApproverOptions()
      .then((res: any) => {
        members.value = res?.users || [];
      })
      .catch(() => {
        members.value = [];
      });
  }

  onMounted(() => {
    loadMonitorOptions();
    loadMembers();
    loadBacklog();
  });
</script>

<style lang="less" scoped>
  .assign-tip {
    margin-bottom: 12px;
  }

  .backlog-bar {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 8px;
    padding: 10px 0;
    border-bottom: 1px dashed #efeff5;
    margin-bottom: 8px;
  }

  .backlog-title {
    font-size: 13px;
    font-weight: 600;
    color: #333;
  }

  .backlog-tag {
    cursor: pointer;
  }

  .task-tabs {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 8px;
  }

  .stuck-list {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .stuck-item {
    padding: 10px 12px;
    border: 1px solid #efeff5;
    border-radius: 6px;
  }

  .stuck-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    margin-bottom: 4px;
  }

  .stuck-title {
    font-weight: 600;
    color: #333;
  }

  .stuck-meta {
    font-size: 12px;
    color: #666;
  }
</style>
