<template>
  <div>
    <n-drawer v-model:show="showModal" :width="dialogWidth" placement="right">
      <n-drawer-content title="审批详情" closable :native-scrollbar="false">
        <n-spin :show="loading" description="请稍候...">
          <div v-if="detail && detail.instanceId" class="detail-body">
            <n-descriptions bordered :column="2" label-placement="left" size="small">
              <n-descriptions-item label="业务类型">
                <n-tag :type="bizTypeTag(detail.bizType)" :bordered="false" size="small">
                  {{ dict.getLabel('approvalBizType', detail.bizType) || detail.bizType || '-' }}
                </n-tag>
              </n-descriptions-item>
              <n-descriptions-item label="实例状态">
                <n-tag :type="statusTagType(detail.status)" :bordered="false" size="small">
                  {{ dict.getLabel('approvalInstanceStatus', detail.status) || detail.status || '-' }}
                </n-tag>
              </n-descriptions-item>
              <n-descriptions-item label="单据标题" :span="2">
                {{ detail.bizTitle || '-' }}
              </n-descriptions-item>
              <n-descriptions-item label="摘要" :span="2">
                {{ detail.summary || '-' }}
              </n-descriptions-item>
              <n-descriptions-item label="流程名称">{{ detail.flowName || '-' }}</n-descriptions-item>
              <n-descriptions-item label="当前节点">{{ detail.currentNode || '-' }}</n-descriptions-item>
              <n-descriptions-item label="发起人">{{ detail.submitterName || '-' }}</n-descriptions-item>
              <n-descriptions-item label="发起时间">{{ detail.createdAt || '-' }}</n-descriptions-item>
              <n-descriptions-item v-if="detail.lastComment" label="最近意见" :span="2">
                {{ detail.lastComment }}
              </n-descriptions-item>
              <n-descriptions-item v-if="detail.jumpPath" label="业务跳转" :span="2">
                <n-button size="small" type="primary" @click="jumpBusiness">查看业务单据</n-button>
              </n-descriptions-item>
            </n-descriptions>

            <n-divider>节点进度</n-divider>
            <div class="node-list">
              <div v-for="(node, index) in detail.nodes || []" :key="node.nodeKey" class="node-item">
                <n-tag :type="nodeTagType(node.status)" :bordered="false" size="small">
                  {{ index + 1 }}. {{ node.nodeName }}
                </n-tag>
                <span class="node-mode">
                  {{ dict.getLabel('approvalSignMode', node.signMode) || '' }}
                  · {{ nodeStatusLabel(node.status) }}
                </span>
              </div>
            </div>

            <n-divider>审批记录</n-divider>
            <n-timeline>
              <n-timeline-item
                v-for="(item, index) in detail.history || []"
                :key="`${item.taskId || 'history'}-${index}`"
                :type="timelineType(item.action)"
                :title="item.nodeName || item.nodeKey || '审批节点'"
                :time="item.endedAt || item.createdAt || ''"
              >
                <div class="history-row">
                  <UserAvatar
                    :src="item.avatar || ''"
                    :name="item.assigneeName || ''"
                    :seed="item.assignee || ''"
                    :size="26"
                  />
                  <span class="history-name">{{ item.assigneeName || item.assignee || '待认领' }}</span>
                  <n-tag :type="actionTagType(item.action)" :bordered="false" size="small">
                    {{ actionLabel(item.action) }}
                  </n-tag>
                </div>
                <div v-if="item.comment" class="history-comment">{{ item.comment }}</div>
              </n-timeline-item>
            </n-timeline>
            <n-empty v-if="!detail.history || detail.history.length === 0" description="暂无审批记录" />

            <template v-if="isApprover">
              <n-divider>审批处理</n-divider>
              <n-form label-placement="top" :model="actionForm">
                <n-form-item label="审批意见">
                  <n-input
                    v-model:value="actionForm.comment"
                    type="textarea"
                    :autosize="{ minRows: 2, maxRows: 4 }"
                    placeholder="同意可不填；驳回时必须填写驳回意见"
                  />
                </n-form-item>
              </n-form>
              <n-space>
                <n-button
                  v-if="hasPermission(['/approval/task/approve'])"
                  type="primary"
                  :loading="actionLoading"
                  @click="handleApprove"
                >
                  同意
                </n-button>
                <n-button
                  v-if="hasPermission(['/approval/task/reject'])"
                  type="error"
                  :loading="actionLoading"
                  @click="handleReject"
                >
                  驳回
                </n-button>
                <n-button
                  v-if="hasPermission(['/approval/task/transfer'])"
                  type="info"
                  @click="openTransfer"
                >
                  转办
                </n-button>
              </n-space>
            </template>

            <template v-if="isSubmitter && detail.status === 'active'">
              <n-divider>发起人操作</n-divider>
              <n-space>
                <n-button
                  v-if="hasPermission(['/approval/instance/cancel'])"
                  type="warning"
                  :loading="actionLoading"
                  @click="handleCancel"
                >
                  撤回审批
                </n-button>
              </n-space>
            </template>
          </div>
          <n-result v-else status="info" title="暂无审批详情" description="请选择一条审批记录查看" />
        </n-spin>
      </n-drawer-content>
    </n-drawer>

    <n-drawer v-model:show="transferVisible" :width="transferWidth" placement="right">
      <n-drawer-content title="转办审批" closable :native-scrollbar="false">
        <n-form label-placement="top" :model="transferForm">
          <n-form-item label="目标成员" required>
            <n-select
              v-model:value="transferForm.toUserId"
              filterable
              placeholder="请选择本租户成员"
              :options="transferUserOptions"
            />
          </n-form-item>
          <n-form-item label="转办理由">
            <n-input
              v-model:value="transferForm.reason"
              type="textarea"
              placeholder="请输入转办理由"
            />
          </n-form-item>
        </n-form>
        <template #footer>
          <n-space>
            <n-button @click="transferVisible = false">取消</n-button>
            <n-button type="primary" :loading="transferLoading" @click="handleTransfer">
              确认转办
            </n-button>
          </n-space>
        </template>
      </n-drawer-content>
    </n-drawer>
  </div>
</template>

<script lang="ts" setup>
  import { ref, computed } from 'vue';
  import { useRouter } from 'vue-router';
  import { useDialog, useMessage } from 'naive-ui';
  import {
    InstanceDetail,
    InstanceCancel,
    TaskApprove,
    TaskReject,
    TaskTransfer,
    TaskTransferOptions,
  } from '@/api/addons/approval';
  import { useDictStore } from '@/store/modules/dict';
  import { usePermission } from '@/hooks/web/usePermission';
  import { useUserStore } from '@/store/modules/user';
  import { adaModalWidth } from '@/utils/hotgo';
  import UserAvatar from '@/components/UserAvatar/index.vue';

  const emit = defineEmits(['reloadTable']);
  const router = useRouter();
  const dialog = useDialog();
  const message = useMessage();
  const dict = useDictStore();
  const userStore = useUserStore();
  const { hasPermission } = usePermission();

  const showModal = ref(false);
  const loading = ref(false);
  const detail = ref<any>({});
  const currentInstanceId = ref('');
  const preferredTaskId = ref('');
  const actionLoading = ref(false);
  const actionForm = ref({ comment: '' });

  const transferVisible = ref(false);
  const transferLoading = ref(false);
  const transferForm = ref<{ toUserId: number | null; reason: string }>({ toUserId: null, reason: '' });
  const transferUsers = ref<any[]>([]);

  const dialogWidth = computed(() => adaModalWidth(880));
  const transferWidth = computed(() => adaModalWidth(420));
  const transferUserOptions = computed(() =>
    transferUsers.value.map((u) => ({
      label: `${u.name || u.username}${u.username ? '(' + u.username + ')' : ''}`,
      value: u.id,
    }))
  );

  const currentUserId = computed(() => userStore.info?.id);
  const actionableTaskId = computed(() => {
    if (detail.value?.status !== 'active') return '';
    const history: any[] = detail.value?.history || [];
    if (preferredTaskId.value) {
      const preferred = history.find(
        (item: any) => item.taskId === preferredTaskId.value && item.action === 'pending'
      );
      if (preferred) {
        return preferred.taskId;
      }
    }
    if (detail.value?.actionableTaskId) {
      return String(detail.value.actionableTaskId);
    }
    if (!currentUserId.value) return '';
    const mine = history.find(
      (item: any) =>
        item.action === 'pending' &&
        item.taskId &&
        String(item.assignee) === String(currentUserId.value)
    );
    return mine?.taskId || '';
  });
  const isApprover = computed(() => Boolean(actionableTaskId.value));
  const isSubmitter = computed(() => {
    if (!detail.value?.submitterId || !currentUserId.value) return false;
    return String(detail.value.submitterId) === String(currentUserId.value);
  });

  function bizTypeTag(value: string) {
    const type = dict.getType('approvalBizType', value);
    return type && type !== 'default' ? type : 'info';
  }
  function statusTagType(value: string) {
    const type = dict.getType('approvalInstanceStatus', value);
    return type && type !== 'default' ? type : 'default';
  }
  function nodeTagType(status: string) {
    const type = dict.getType('approvalNodeStatus', status);
    return type && type !== 'default' ? type : 'default';
  }
  function nodeStatusLabel(status: string) {
    return dict.getLabel('approvalNodeStatus', status) || status || '-';
  }
  function actionLabel(action: string) {
    return dict.getLabel('approvalTaskStatus', action) || action || '-';
  }
  function actionTagType(action: string) {
    const type = dict.getType('approvalTaskStatus', action);
    return type && type !== 'default' ? type : 'default';
  }
  function timelineType(action: string) {
    switch (action) {
      case 'approved':
        return 'success';
      case 'rejected':
        return 'error';
      default:
        return 'info';
    }
  }

  function loadDetail(instanceId?: string) {
    const id = instanceId || currentInstanceId.value;
    if (!id) return;
    currentInstanceId.value = id;
    loading.value = true;
    InstanceDetail({ instanceId: id })
      .then((res) => {
        detail.value = res || {};
        actionForm.value.comment = '';
      })
      .finally(() => {
        loading.value = false;
      });
  }

  function refreshAfterAction() {
    loadDetail();
    emit('reloadTable');
  }

  function handleApprove() {
    if (!actionableTaskId.value) return;
    actionLoading.value = true;
    TaskApprove({ taskId: actionableTaskId.value, comment: actionForm.value.comment || '' })
      .then(() => {
        message.success('审批通过');
        preferredTaskId.value = '';
        refreshAfterAction();
      })
      .finally(() => {
        actionLoading.value = false;
      });
  }

  function handleReject() {
    if (!actionableTaskId.value) return;
    if (!actionForm.value.comment || !actionForm.value.comment.trim()) {
      message.error('驳回意见不能为空');
      return;
    }
    actionLoading.value = true;
    TaskReject({ taskId: actionableTaskId.value, comment: actionForm.value.comment.trim() })
      .then(() => {
        message.success('已驳回');
        preferredTaskId.value = '';
        refreshAfterAction();
      })
      .finally(() => {
        actionLoading.value = false;
      });
  }

  function openTransfer() {
    transferForm.value = { toUserId: null, reason: '' };
    transferVisible.value = true;
    TaskTransferOptions().then((res) => {
      transferUsers.value = res?.users ?? [];
    });
  }

  function handleTransfer() {
    if (!actionableTaskId.value) return;
    if (!transferForm.value.toUserId) {
      message.error('请选择目标成员');
      return;
    }
    transferLoading.value = true;
    TaskTransfer({
      taskId: actionableTaskId.value,
      toUserId: transferForm.value.toUserId,
      reason: transferForm.value.reason || '',
    })
      .then(() => {
        message.success('转办成功');
        transferVisible.value = false;
        preferredTaskId.value = '';
        refreshAfterAction();
      })
      .finally(() => {
        transferLoading.value = false;
      });
  }

  function handleCancel() {
    dialog.warning({
      title: '撤回审批',
      content: '确定撤回该审批申请吗？',
      positiveText: '确定',
      negativeText: '取消',
      onPositiveClick: () => {
        actionLoading.value = true;
        InstanceCancel({ instanceId: currentInstanceId.value, reason: '发起人撤回' })
          .then(() => {
            message.success('已撤回');
            refreshAfterAction();
          })
          .finally(() => {
            actionLoading.value = false;
          });
      },
    });
  }

  function jumpBusiness() {
    if (!detail.value?.jumpPath) return;
    router.push(detail.value.jumpPath);
  }

  function openModal(instanceId: string, taskId = '') {
    showModal.value = true;
    detail.value = {};
    preferredTaskId.value = taskId;
    loadDetail(instanceId);
  }

  defineExpose({ openModal });
</script>

<style lang="less" scoped>
  .detail-body {
    padding-bottom: 16px;
  }

  .node-list {
    display: flex;
    flex-wrap: wrap;
    gap: 10px;
  }

  .node-item {
    display: flex;
    align-items: center;
    gap: 6px;
  }

  .node-mode {
    color: #8c8c8c;
    font-size: 12px;
  }

  .history-row {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .history-name {
    font-weight: 500;
  }

  .history-comment {
    margin-top: 6px;
    color: #595959;
  }
</style>
