<template>
  <div class="detail-pane">
    <n-spin :show="loading" description="请稍候...">
      <template v-if="detail && detail.instanceId">
        <div class="detail-layout">
          <div id="approval-print-area" class="detail-print">
          <div class="detail-header-zone">
            <div class="detail-header">
              <div class="detail-header-main">
                <div class="detail-title-row">
                  <h2 class="detail-title">{{ detail.bizTitle || detail.title || '审批单' }}</h2>
                  <n-space>
                    <n-tag :type="statusTagType" :bordered="false" size="small">
                      {{ statusLabel }}
                    </n-tag>
                    <n-tag :bordered="false" size="small">
                      {{ dict.getLabel('approvalBizType', detail.bizType) || sourceLabel }}
                    </n-tag>
                    <n-tag v-if="detail.currentNode" :bordered="false" size="small" type="info">
                      当前节点：{{ detail.currentNode }}
                    </n-tag>
                    <n-tag v-if="detail.flowStatus === 2" :bordered="false" size="small" type="default">
                      流程已停用
                    </n-tag>
                  </n-space>
                </div>
              <div class="detail-meta">
                <span>编号：{{ detail.instanceId }}</span>
                <span>流程：{{ detail.flowName || '-' }}</span>
                <span>发起人：{{ detail.submitterName || '-' }}</span>
                <span>发起时间：{{ detail.createdAt || '-' }}</span>
              </div>
            </div>
            <div class="detail-header-actions">
              <n-button size="small" @click="printDetail">打印</n-button>
              <n-button v-if="detail.jumpPath" size="small" type="primary" @click="jumpBusiness">
                查看业务单据
              </n-button>
            </div>
          </div>

          <n-alert v-if="detail.delegateSource" type="warning" :bordered="false" class="detail-delegate-tip">
            {{ detail.delegateSource }}
          </n-alert>
          <n-alert v-if="detail.fallbackNotice" type="warning" :bordered="false" class="detail-delegate-tip">
            {{ detail.fallbackNotice }}
          </n-alert>
          </div>

          <div class="detail-scroll-zone" :class="{ 'detail-scroll-zone-chart': activeTab === 'chart' }">
          <n-tabs v-model:value="activeTab" type="line" class="detail-tabs">
            <n-tab-pane name="info">
              <template #tab>审批信息</template>
              <n-descriptions bordered :column="2" label-placement="left" size="small" class="detail-info-desc">
                <n-descriptions-item label="摘要" :span="2">{{ detail.summary || '-' }}</n-descriptions-item>
                <n-descriptions-item label="流程名称">{{ detail.flowName || '-' }}</n-descriptions-item>
                <n-descriptions-item label="当前节点">{{ detail.currentNode || '-' }}</n-descriptions-item>
                <n-descriptions-item label="发起人">{{ detail.submitterName || '-' }}</n-descriptions-item>
                <n-descriptions-item label="发起时间">{{ detail.createdAt || '-' }}</n-descriptions-item>
                <n-descriptions-item v-if="detail.lastComment" label="最近审批意见" :span="2">
                  {{ detail.lastComment }}
                </n-descriptions-item>
              </n-descriptions>
              <template v-if="hasFormFields">
                <n-divider>表单数据</n-divider>
                <FormRenderer
                  :schema="detail.formSchemaJson"
                  :model-value="detail.variables || {}"
                  :form-permissions="formPermissions"
                  :user-options="memberOptions"
                  mode="readonly"
                />
              </template>
              <template v-else-if="variableEntries.length > 0">
                <n-divider>流程变量</n-divider>
                <div class="variable-list">
                  <div v-for="item in variableEntries" :key="item.key" class="variable-row">
                    <span class="variable-key">{{ item.key }}</span>
                    <span class="variable-value">{{ item.value }}</span>
                  </div>
                </div>
              </template>
              <template v-if="(detail.formSnapshots || []).length > 1">
                <n-divider>表单修改历史（共 {{ detail.formSnapshots.length }} 版）</n-divider>
                <n-collapse class="snapshot-collapse">
                  <n-collapse-item
                    :title="`表单修改历史（共 ${detail.formSnapshots.length} 版）`"
                    name="snapshots"
                  >
                    <div class="snapshot-list">
                      <div
                        v-for="snap in detail.formSnapshots"
                        :key="snap.versionNo"
                        class="snapshot-item"
                      >
                        <div class="snapshot-head">
                          <n-tag size="small" :bordered="false" type="info">
                            第 {{ snap.versionNo }} 版
                          </n-tag>
                          <span class="snapshot-meta">{{ submitTypeLabel(snap.submitType) }}</span>
                          <span class="snapshot-meta">{{ snap.submitterName || '-' }}</span>
                          <span class="snapshot-meta">{{ snap.createdAt || '-' }}</span>
                          <span v-if="snap.comment" class="snapshot-comment">{{ snap.comment }}</span>
                        </div>
                        <div v-if="(snap.diff || []).length" class="snapshot-diffs">
                          <div
                            v-for="d in snap.diff"
                            :key="d.field"
                            class="snapshot-diff-row"
                          >
                            <span class="snapshot-diff-label">{{ d.label || d.field }}：</span>
                            <span class="snapshot-diff-before">{{ formatDiff(d, 'before') }}</span>
                            <span class="snapshot-diff-arrow">→</span>
                            <span class="snapshot-diff-after">{{ formatDiff(d, 'after') }}</span>
                          </div>
                        </div>
                        <div v-else class="snapshot-no-diff">
                          {{ snap.versionNo === 1 || snap.submitType === 'initial' ? '初版提交' : '本版无字段变更' }}
                        </div>
                      </div>
                    </div>
                  </n-collapse-item>
                </n-collapse>
              </template>
            </n-tab-pane>

            <n-tab-pane name="chart">
              <template #tab>流程图</template>
              <div class="flow-chart-pane">
                <div v-if="hasFlowTree" ref="flowChartRef" class="flow-chart-canvas">
                  <TreeCanvas
                    :readonly="true"
                    :model-value="flowTreeNodes"
                    :node-states="detail.nodeRuntimeStates || {}"
                    :matched-branch-keys="detail.matchedBranchKeys || []"
                    :starter-name="detail.submitterName || ''"
                    :started-at="detail.createdAt || ''"
                    :instance-status="detail.status || ''"
                    :users="memberOptions"
                  />
                </div>
                <n-empty v-else description="该流程暂无流程图配置" />
              </div>
            </n-tab-pane>

            <n-tab-pane name="flow">
              <template #tab>审批记录</template>
              <div class="flow-record-panel">
                <!-- 顶部单行紧凑节点进度条（替代原先重复占位的「节点进度」区块） -->
                <div v-if="flowProgressSteps.length > 0" class="flow-step-strip">
                  <template v-for="(step, idx) in flowProgressSteps" :key="step.key">
                    <div class="flow-step-chip" :class="`flow-step-${step.state}`">
                      <span class="flow-step-dot">{{ step.mark }}</span>
                      <span class="flow-step-name">{{ step.name }}</span>
                      <span v-if="step.modeText" class="flow-step-mode">{{ step.modeText }}</span>
                    </div>
                    <span v-if="idx < flowProgressSteps.length - 1" class="flow-step-arrow">→</span>
                  </template>
                </div>

                <!-- 紧凑审批轨迹时间线（合并已办记录与后续待审） -->
                <div class="flow-timeline">
                  <n-empty
                    v-if="timelineItems.length === 0 && upcomingNodes.length === 0"
                    description="暂无审批轨迹"
                  />
                  <n-timeline v-else>
                    <n-timeline-item
                      v-for="item in timelineItems"
                      :key="item.key"
                      :type="item.timelineType"
                    >
                      <div class="tl-head">
                        <div class="tl-head-left">
                          <span class="tl-title">{{ item.title }}</span>
                          <n-tag :type="item.actionType" :bordered="false" size="tiny">
                            {{ item.actionLabel }}
                          </n-tag>
                        </div>
                        <span v-if="item.time" class="tl-time">{{ item.time }}</span>
                      </div>
                      <div class="tl-actor">
                        <UserAvatar
                          :src="memberOf(item.userId).avatar || ''"
                          :name="item.userName || memberOf(item.userId).name || ''"
                          :seed="item.userId || ''"
                          :size="20"
                        />
                        <span class="timeline-user">
                          {{ item.userName || memberOf(item.userId).name || item.userId || '待认领' }}
                        </span>
                        <span v-for="(t, idx) in item.trail || []" :key="idx" class="tl-trail-pill">
                          {{ t }}
                        </span>
                      </div>
                      <div v-if="item.comment" class="timeline-comment">{{ item.comment }}</div>
                      <div v-if="item.attachments && item.attachments.length" class="timeline-attachments">
                        <a
                          v-for="att in item.attachments"
                          :key="att.id || att.fileUrl"
                          :href="safeAttachmentUrl(att.fileUrl)"
                          target="_blank"
                          rel="noopener noreferrer"
                          class="timeline-attachment"
                        >
                          <n-tag size="tiny" :bordered="false" type="info">
                            {{ att.fileName || '附件' }}
                          </n-tag>
                          <span v-if="att.fileSize > 0" class="timeline-attachment-size">
                            {{ formatFileSize(att.fileSize) }}
                          </span>
                        </a>
                      </div>
                    </n-timeline-item>

                    <n-timeline-item
                      v-for="(node, idx) in upcomingNodes"
                      :key="`upcoming-${node.nodeId || idx}`"
                      type="default"
                    >
                      <div class="tl-head tl-head-upcoming">
                        <div class="tl-head-left">
                          <span class="tl-title">{{ node.nodeName || node.nodeId }}</span>
                          <n-tag size="tiny" :bordered="false">后续待审</n-tag>
                        </div>
                        <span class="tl-upcoming-who">
                          <template v-if="node.assignees && node.assignees.length">
                            {{ node.assignees.map((id: string) => memberOf(id).name || id).join('、') }}
                          </template>
                          <template v-else-if="node.unresolved">{{ node.unresolved }}</template>
                          <template v-else>{{ node.approverType || '待定' }}</template>
                        </span>
                      </div>
                    </n-timeline-item>
                  </n-timeline>
                </div>

                <!-- 评论交流：仅在存在评论时展示，避免空状态白白拉长页面 -->
                <div v-if="(detail.comments || []).length > 0" class="comment-section">
                  <div class="comment-section-title">
                    评论交流（{{ detail.comments.length }}）
                  </div>
                  <div class="comment-list">
                    <div v-for="item in detail.comments" :key="item.id || item.createdAt" class="comment-item">
                      <div class="comment-head">
                        <UserAvatar
                          :src="memberOf(item.userId).avatar || ''"
                          :name="item.userName || ''"
                          :seed="item.userId || ''"
                          :size="20"
                        />
                        <span class="comment-user">{{ item.userName || item.userId || '成员' }}</span>
                        <span class="comment-time">{{ item.createdAt || '' }}</span>
                      </div>
                      <div class="comment-content">{{ item.content }}</div>
                    </div>
                  </div>
                </div>
              </div>
            </n-tab-pane>
          </n-tabs>
          </div>
          </div>

          <div v-if="hasAnyAction" class="action-bar">
            <div class="action-bar-buttons">
            <n-button
              v-if="actionVisible('claim')"
              type="primary"
              :loading="actionLoading"
              @click="emit('action', 'claim')"
            >
              签收
            </n-button>
            <n-button
              v-if="actionVisible('unclaim')"
              :loading="actionLoading"
              @click="emit('action', 'unclaim')"
            >
              取消签收
            </n-button>
            <n-button
              v-if="actionVisible('approve')"
              type="primary"
              :loading="actionLoading"
              @click="emit('action', 'approve')"
            >
              通过
            </n-button>
            <n-button
              v-if="actionVisible('reject')"
              type="error"
              :loading="actionLoading"
              @click="emit('action', 'reject')"
            >
              拒绝
            </n-button>
            <n-button
              v-if="canResolveDelegated"
              type="info"
              :loading="actionLoading"
              @click="emit('action', 'resolve')"
            >
              委派归还
            </n-button>
            <n-button
              v-if="actionVisible('recall')"
              type="warning"
              :loading="actionLoading"
              @click="emit('action', 'recall')"
            >
              收回
            </n-button>
            <n-button
              v-if="actionVisible('withdraw')"
              type="warning"
              :loading="actionLoading"
              @click="emit('action', 'withdraw')"
            >
              撤回
            </n-button>
            <n-button
              v-if="actionVisible('urge')"
              :loading="actionLoading"
              @click="emit('action', 'urge')"
            >
              催办
            </n-button>
            <n-button
              v-if="actionVisible('addComment')"
              :loading="actionLoading"
              @click="emit('action', 'comment')"
            >
              评论
            </n-button>
            <n-button
              v-if="detail.canResubmit"
              type="primary"
              @click="openResubmitDrawer"
            >
              修改并重新提交
            </n-button>
            <n-dropdown
              v-if="moreActions.length > 0"
              trigger="click"
              :options="moreActions"
              @select="handleMoreSelect"
            >
              <n-button>更多</n-button>
            </n-dropdown>
            </div>
          </div>
        </div>
      </template>
      <n-result v-else status="info" title="请选择左侧审批单查看详情" />
    </n-spin>

    <n-drawer v-model:show="resubmitVisible" :width="resubmitWidth" placement="right">
      <n-drawer-content title="修改并重新提交" closable :native-scrollbar="false">
        <n-alert type="info" :bordered="false" class="resubmit-tip">
          请修改表单后重新提交，系统将保留历史表单快照并记录字段修改前后对比。
        </n-alert>
        <FormRenderer
          :schema="formSchema"
          :model-value="resubmitModel"
          :user-options="memberOptions"
          mode="edit"
          @update:model-value="handleResubmitModel"
        />
        <template #footer>
          <n-space>
            <n-button @click="resubmitVisible = false">取消</n-button>
            <n-button type="primary" :loading="resubmitLoading" @click="submitResubmit">
              提交修改
            </n-button>
          </n-space>
        </template>
      </n-drawer-content>
    </n-drawer>
  </div>
</template>

<script lang="ts" setup>
  import { computed, nextTick, ref, watch } from 'vue';
  import { useRouter } from 'vue-router';
  import { useMessage } from 'naive-ui';
  // @ts-ignore print-js 无官方类型声明
  import printJS from 'print-js';
  import { InstanceDetail, ApplyResubmit } from '@/api/addons/approval';
  import { adaModalWidth } from '@/utils/hotgo';
  import { useDictStore } from '@/store/modules/dict';
  import UserAvatar from '@/components/UserAvatar/index.vue';
  import FormRenderer from '../form/FormRenderer.vue';
  import { parseFormSchema } from '../form/model';
  import TreeCanvas from '../flow/TreeCanvas.vue';
  import { parseTreeJson } from '../flow/model';
  import {
    flattenExecutions,
    isActionVisible,
    formatSnapshotDiffValue,
    stripReservedVariables,
    validateFormValues,
    type ApprovalSnapshotDiff,
  } from '../policy';

  const props = defineProps<{
    instanceId: string;
    members?: Record<string, Record<string, any>>;
  }>();

  const emit = defineEmits<{
    (e: 'action', action: string, payload?: Record<string, any>): void;
    (e: 'loaded', detail: Record<string, any>): void;
    (e: 'resubmitted', instanceId: string): void;
  }>();

  const router = useRouter();
  const message = useMessage();
  const dict = useDictStore();
  const loading = ref(false);
  const actionLoading = ref(false);
  const detail = ref<Record<string, any> | null>(null);
  const activeTab = ref('info');
  const flowChartRef = ref<HTMLElement | null>(null);
  const resubmitVisible = ref(false);
  const resubmitLoading = ref(false);
  const resubmitModel = ref<Record<string, any>>({});
  const resubmitWidth = computed(() => adaModalWidth(720));

  function submitTypeLabel(type: string) {
    const map: Record<string, string> = {
      initial: '初版提交',
      draft_activate: '草稿激活提交',
      resubmit: '修改重提',
    };
    return map[type] || type || '-';
  }

  function formatDiff(d: ApprovalSnapshotDiff, side: 'before' | 'after') {
    return formatSnapshotDiffValue(d, side);
  }

  const memberOptions = computed(() =>
    Object.entries(props.members || {}).map(([id, m]) => ({
      id,
      name: m?.realName || m?.name || m?.username || id,
      username: m?.username || '',
    }))
  );

  function openResubmitDrawer() {
    const snapshots = detail.value?.formSnapshots || [];
    let data: Record<string, any> = {};
    if (snapshots.length > 0 && snapshots[0]?.formDataJson) {
      try {
        const parsed = JSON.parse(snapshots[0].formDataJson);
        if (parsed && typeof parsed === 'object') data = parsed;
      } catch {
        data = {};
      }
    }
    if (Object.keys(data).length === 0) {
      data = { ...(detail.value?.variables || {}) };
    }
    resubmitModel.value = stripReservedVariables(data);
    resubmitVisible.value = true;
  }

  function handleResubmitModel(value: Record<string, any>) {
    resubmitModel.value = value || {};
  }

  function submitResubmit() {
    const instanceId = detail.value?.instanceId;
    if (!instanceId) return;
    const schemaFields = parseFormSchema(detail.value?.formSchemaJson);
    const errMsg = validateFormValues(schemaFields, resubmitModel.value);
    if (errMsg) {
      message.warning(errMsg);
      return;
    }
    resubmitLoading.value = true;
    ApplyResubmit({
      instanceId,
      variables: stripReservedVariables(resubmitModel.value),
      comment: '修改并重新提交',
    })
      .then((res: any) => {
        message.success('重新提交成功');
        resubmitVisible.value = false;
        const newId = String(res?.instanceId || instanceId);
        emit('resubmitted', newId);
        if (newId === instanceId) loadDetail();
      })
      .finally(() => {
        resubmitLoading.value = false;
      });
  }

  const formSchema = computed(() => detail.value?.formSchemaJson || '[]');
  const hasFormFields = computed(() => parseFormSchema(formSchema.value).length > 0);
  const flowTreeNodes = computed(() => parseTreeJson(detail.value?.treeJson || ''));
  const hasFlowTree = computed(() => flowTreeNodes.value.length > 0);

  function focusCurrentNode() {
    nextTick(() => {
      const container = flowChartRef.value || document.querySelector('#approval-print-area');
      const el = container?.querySelector('[data-runtime-status="current"]') as HTMLElement | null;
      if (!el) return;
      // 仅滚动流程图内部视口，禁止使用冒泡到 window 的 scrollIntoView 把顶栏顶出视口。
      const viewport = el.closest('.tree-canvas-viewport') as HTMLElement | null;
      if (viewport) {
        const vpRect = viewport.getBoundingClientRect();
        const elRect = el.getBoundingClientRect();
        const targetTop = viewport.scrollTop + (elRect.top - vpRect.top) - (vpRect.height - elRect.height) / 2;
        const targetLeft = viewport.scrollLeft + (elRect.left - vpRect.left) - (vpRect.width - elRect.width) / 2;
        viewport.scrollTo({
          top: Math.max(0, targetTop),
          left: Math.max(0, targetLeft),
          behavior: 'smooth',
        });
      }
    });
  }
  const formPermissions = computed(
    () => detail.value?.currentUserActivityTask?.formPermissions || {}
  );
  const variableEntries = computed(() => {
    const vars = detail.value?.variables || {};
    return Object.keys(vars).map((key) => ({
      key,
      value:
        typeof vars[key] === 'object' ? JSON.stringify(vars[key]) : String(vars[key] ?? ''),
    }));
  });
  const attachmentsByTask = computed<Record<string, Array<Record<string, any>>>>(() => {
    const map: Record<string, Array<Record<string, any>>> = {};
    for (const att of detail.value?.attachments || []) {
      if (att && att.taskId) {
        if (!map[att.taskId]) map[att.taskId] = [];
        map[att.taskId].push(att);
      }
    }
    for (const item of detail.value?.history || []) {
      if (item && item.taskId && Array.isArray(item.attachments) && item.attachments.length && !map[item.taskId]) {
        map[item.taskId] = item.attachments;
      }
    }
    return map;
  });

  function safeAttachmentUrl(raw: any): string {
    const url = String(raw || '').trim();
    if (!url) return '#';
    const lower = url.toLowerCase();
    if (lower.startsWith('http://') || lower.startsWith('https://')) return url;
    if (url.startsWith('/') && !url.startsWith('//')) return url;
    return '#';
  }

  function formatFileSize(size: any): string {
    const n = Number(size || 0);
    if (!Number.isFinite(n) || n <= 0) return '';
    if (n < 1024) return `${n} B`;
    if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`;
    return `${(n / 1024 / 1024).toFixed(1)} MB`;
  }

  const statusTagType = computed(() => {
    const type = dict.getType('approvalInstanceStatus', detail.value?.status) as any;
    return type && type !== 'default' ? type : 'default';
  });
  const statusLabel = computed(() => {
    const map: Record<string, string> = {
      draft: '草稿',
      active: '审批中',
      approved: '已通过',
      rejected: '已驳回',
      canceled: '已撤回',
    };
    return dict.getLabel('approvalInstanceStatus', detail.value?.status) || map[detail.value?.status] || detail.value?.status || '-';
  });
  const sourceLabel = computed(() => {
    if (detail.value?.bizTypeLabel) return detail.value.bizTypeLabel;
    const code = detail.value?.bizType || '';
    return dict.getLabel('approvalBizType', code) || code || '-';
  });

  function signModeLabel(mode: any) {
    if (mode === 1 || mode === '1') return dict.getLabel('approvalSignMode', 'single') || '单人审批';
    if (mode === 2 || mode === '2') return dict.getLabel('approvalSignMode', 'all') || '会签';
    return dict.getLabel('approvalSignMode', String(mode || '')) || '';
  }

  const canResolveDelegated = computed(() => {
    const taskId = currentTaskId.value;
    if (!taskId) return false;
    const flat = flattenExecutions(detail.value?.engineDetail?.executions || []);
    return flat.some((ex: any) => ex && ex.taskId === taskId && ex.delegated === true);
  });

  function memberOf(id: string) {
    if (!id) return { name: '', avatar: '' };
    return props.members?.[String(id)] || { name: '', avatar: '' };
  }

  function statusToActionType(status: string, _endReason?: string) {
    const s = String(status || '').toLowerCase();
    if (s === 'completed') return 'success';
    if (s === 'returned' || s === 'rejected') return 'error';
    if (s === 'terminated' || s === 'withdrawn' || s === 'canceled') return 'default';
    return 'warning';
  }

  function actionLabelOf(status: string, endReason?: string) {
    const s = String(status || '').toLowerCase();
    const fromDict = dict.getLabel('approvalTaskStatus', s);
    if (fromDict) return fromDict;
    const fallback: Record<string, string> = {
      completed: '已通过',
      approved: '已通过',
      active: '审批中',
      pending: '待处理',
      returned: '已驳回',
      rejected: '已驳回',
      terminated: '已终止',
      withdrawn: '已撤回',
      canceled: '已撤回',
    };
    return fallback[s] || endReason || status || '-';
  }

  const timelineItems = computed(() => {
    const out: Array<Record<string, any>> = [];
    const execs = detail.value?.engineDetail?.executions || [];
    if (Array.isArray(execs) && execs.length > 0) {
      const flat = flattenExecutions(execs);
      flat.forEach((ex: any, idx: number) => {
        if (!ex || ex.taskType === 'startTask' || ex.taskType === 'end') return;
        const trail: string[] = [];
        if (ex.proxyBy) trail.push(`由 ${memberOf(ex.proxyBy).name || ex.proxyBy} 代审`);
        if (ex.signAddedBy) trail.push(`加签人：${memberOf(ex.signAddedBy).name || ex.signAddedBy}`);
        if (ex.transferredFrom) {
          trail.push(
            `由 ${memberOf(ex.transferredFrom).name || ex.transferredFrom} 转办${ex.transferredReason ? `：${ex.transferredReason}` : ''}`
          );
        }
        if (ex.delegated) trail.push('委派中');
        if (ex.isCandidate) trail.push('待认领');
        if (ex.forwardBy) trail.push(`转办操作人：${memberOf(ex.forwardBy).name || ex.forwardBy}`);
        if (ex.traceOperator) {
          trail.push(
            `操作人：${memberOf(ex.traceOperator).name || ex.traceOperator}${
              ex.traceTarget ? ` → ${memberOf(ex.traceTarget).name || ex.traceTarget}` : ''
            }`
          );
        }
        if (ex.taskType === 'forward') trail.push('转办轨迹');
        if (ex.taskType === 'delegate') trail.push('委派/归还轨迹');
        if (ex.taskType === 'reassign') trail.push('改派轨迹');
        if (ex.taskType === 'recall') trail.push('收回轨迹');
        out.push({
          key: `${ex.taskId || 'exec'}-${idx}`,
          title: ex.taskName || ex.nodeName || '审批节点',
          time: ex.endedAt || ex.claimedAt || '',
          userId: ex.assignee || ex.traceOperator || ex.forwardBy || '',
          userName: ex.assignee ? memberOf(ex.assignee).name || '' : '',
          timelineType: statusToActionType(ex.status, ex.endReason),
          actionType: statusToActionType(ex.status, ex.endReason),
          actionLabel: actionLabelOf(ex.status, ex.endReason),
          trail,
          comment: ex.comment || '',
          attachments: attachmentsByTask.value[ex.taskId] || [],
        });
      });
    }
    if (out.length === 0) {
      const history = detail.value?.history || [];
      history.forEach((item: any, idx: number) => {
        if (!item) return;
        const mapType =
          item.action === 'approved'
            ? 'completed'
            : item.action === 'rejected'
              ? 'rejected'
              : item.action === 'canceled'
                ? 'canceled'
                : 'pending';
        out.push({
          key: `${item.taskId || 'history'}-${idx}`,
          title: item.nodeName || item.nodeKey || '审批节点',
          time: item.endedAt || item.createdAt || '',
          userId: item.assignee || '',
          userName: item.assigneeName || '',
          timelineType: statusToActionType(mapType, ''),
          actionType: statusToActionType(mapType, ''),
          actionLabel: actionLabelOf(mapType, item.action),
          trail: [],
          comment: item.comment || '',
          attachments: item.attachments || attachmentsByTask.value[item.taskId] || [],
        });
      });
    }
    return out;
  });

  const upcomingNodes = computed(() => detail.value?.upcoming || []);

  const flowProgressSteps = computed(() => {
    const nodes = detail.value?.nodes || [];
    if (!Array.isArray(nodes) || nodes.length === 0) return [];
    return nodes.map((node: any, idx: number) => {
      const raw = String(node?.status || 'pending').toLowerCase();
      let state: 'done' | 'current' | 'rejected' | 'pending' = 'pending';
      let mark = String(idx + 1);
      if (raw === 'approved' || raw === 'completed') {
        state = 'done';
        mark = '✓';
      } else if (raw === 'current' || raw === 'active') {
        state = 'current';
        mark = '●';
      } else if (raw === 'rejected' || raw === 'returned') {
        state = 'rejected';
        mark = '✕';
      }
      const mode = signModeLabel(node?.signMode);
      const modeText = mode && mode !== '单人审批' ? mode : '';
      return {
        key: `${node?.nodeKey || idx}-${idx}`,
        name: node?.nodeName || node?.nodeKey || `节点 ${idx + 1}`,
        state,
        mark,
        modeText,
      };
    });
  });

  function actionVisible(key: string) {
    if (key === 'comment') return isActionVisible(detail.value?.actionPermissions, 'addComment');
    return isActionVisible(detail.value?.actionPermissions, key);
  }

  const moreActions = computed(() => {
    const all: Array<{ key: string; label: string; perm: string }> = [
      { key: 'transfer', label: '转办', perm: 'transfer' },
      { key: 'delegate', label: '委派', perm: 'delegate' },
      { key: 'return', label: '回退节点', perm: 'return' },
      { key: 'addSign', label: '加签', perm: 'addSign' },
      { key: 'reduceSign', label: '减签', perm: 'reduceSign' },
    ];
    return all
      .filter((item) => isActionVisible(detail.value?.actionPermissions, item.perm))
      .map((item) => ({ label: item.label, key: item.key }));
  });

  const hasAnyAction = computed(() => {
    if (!detail.value) return false;
    return (
      actionVisible('claim') ||
      actionVisible('unclaim') ||
      actionVisible('approve') ||
      actionVisible('reject') ||
      canResolveDelegated.value ||
      actionVisible('recall') ||
      actionVisible('withdraw') ||
      actionVisible('urge') ||
      actionVisible('addComment') ||
      Boolean(detail.value.canResubmit) ||
      moreActions.value.length > 0
    );
  });

  function handleMoreSelect(key: string) {
    emit('action', key, {
      taskId: currentTaskId.value,
      returnableNodes: detail.value?.returnableNodes || [],
    });
  }

  const currentTaskId = computed(
    () => detail.value?.currentUserActivityTask?.currentUserTaskId || detail.value?.actionableTaskId || ''
  );

  function loadDetail() {
    if (!props.instanceId) {
      detail.value = null;
      return;
    }
    loading.value = true;
    InstanceDetail({ instanceId: props.instanceId })
      .then((res: any) => {
        detail.value = res || null;
        if (detail.value) emit('loaded', detail.value);
        if (detail.value && activeTab.value === 'chart') {
          focusCurrentNode();
        }
      })
      .catch(() => {
        detail.value = null;
      })
      .finally(() => {
        loading.value = false;
      });
  }

  function printDetail() {
    try {
      printJS({
        printable: 'approval-print-area',
        type: 'html',
        scanStyles: false,
        documentTitle: detail.value?.bizTitle || '审批单',
      });
    } catch (e) {
      message.warning('打印失败，请稍后重试');
    }
  }

  function jumpBusiness() {
    const path = detail.value?.jumpPath;
    if (!path) return;
    if (String(path).startsWith('http')) {
      window.open(String(path), '_blank');
      return;
    }
    router.push(String(path));
  }

  function setActionLoading(v: boolean) {
    actionLoading.value = v;
  }

  function reload() {
    loadDetail();
  }

  watch(activeTab, (value) => {
    if (value === 'chart') {
      focusCurrentNode();
    }
  });

  watch(
    () => props.instanceId,
    () => {
      activeTab.value = 'info';
      loadDetail();
    },
    { immediate: true }
  );

  defineExpose({ reload, setActionLoading });
</script>

<style lang="less" scoped>
  .detail-pane {
    height: 100%;
    min-height: 0;
    background: #fff;
    border-radius: 4px;
    padding: 16px 16px 0;
    box-sizing: border-box;
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }

  .detail-pane :deep(.n-spin-container) {
    height: 100%;
    min-height: 0;
    display: flex;
    flex-direction: column;
    flex: 1 1 auto;
  }

  .detail-pane :deep(.n-spin-content) {
    height: 100%;
    min-height: 0;
    display: flex;
    flex-direction: column;
    flex: 1 1 auto;
  }

  .detail-layout {
    display: flex;
    flex-direction: column;
    height: 100%;
    min-height: 0;
    flex: 1 1 auto;
  }

  .detail-print {
    display: flex;
    flex-direction: column;
    flex: 1 1 auto;
    min-height: 0;
    overflow: hidden;
  }

  .detail-header-zone {
    flex-shrink: 0;
  }

  .detail-scroll-zone {
    flex: 1 1 auto;
    min-height: 0;
    overflow: hidden;
    display: flex;
    flex-direction: column;
  }

  .detail-scroll-zone .detail-tabs {
    flex: 1 1 auto;
    min-height: 0;
    height: 100%;
    display: flex;
    flex-direction: column;
  }

  .detail-scroll-zone .detail-tabs :deep(.n-tabs-nav) {
    flex-shrink: 0;
  }

  .detail-scroll-zone .detail-tabs :deep(.n-tabs-pane-wrapper) {
    flex: 1 1 auto;
    min-height: 0;
    display: flex;
    flex-direction: column;
  }

  .detail-scroll-zone .detail-tabs :deep(.n-tab-pane) {
    flex: 1 1 auto;
    min-height: 0;
    height: 100%;
    overflow-y: auto;
    padding-right: 4px;
    padding-bottom: 12px;
    box-sizing: border-box;
  }

  .detail-scroll-zone-chart .detail-tabs :deep(.n-tab-pane) {
    overflow: hidden;
    padding-right: 0;
    padding-bottom: 0;
    display: flex;
    flex-direction: column;
  }

  .flow-chart-pane {
    flex: 1 1 auto;
    height: 100%;
    min-height: 0;
    width: 100%;
    display: flex;
    flex-direction: column;
  }

  .flow-chart-canvas {
    flex: 1 1 auto;
    width: 100%;
    height: 100%;
    min-height: 0;
  }

  .detail-header {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 12px;
    margin-bottom: 12px;
  }

  .detail-header-main {
    flex: 1 1 auto;
    min-width: 0;
  }

  .detail-title-row {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 8px;
    margin-bottom: 6px;
  }

  .detail-title {
    margin: 0;
    font-size: 18px;
    font-weight: 600;
  }

  .detail-meta {
    display: flex;
    flex-wrap: wrap;
    gap: 12px;
    font-size: 12px;
    color: #8c8c8c;
  }

  .detail-header-actions {
    flex: 0 0 auto;
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .detail-delegate-tip {
    margin-bottom: 8px;
  }

  .resubmit-tip {
    margin-bottom: 12px;
  }

  .snapshot-collapse {
    margin-bottom: 8px;
  }

  .snapshot-list {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .snapshot-item {
    padding: 10px 12px;
    border: 1px solid #efeff5;
    border-radius: 6px;
    background: #fafafa;
  }

  .snapshot-head {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
    margin-bottom: 6px;
  }

  .snapshot-meta {
    font-size: 12px;
    color: #8c8c8c;
  }

  .snapshot-comment {
    font-size: 12px;
    color: #595959;
  }

  .snapshot-diffs {
    display: flex;
    flex-direction: column;
    gap: 4px;
  }

  .snapshot-diff-row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 6px;
    font-size: 13px;
  }

  .snapshot-diff-label {
    color: #333;
    font-weight: 500;
  }

  .snapshot-diff-before {
    color: #8c8c8c;
    text-decoration: line-through;
    background: #f5f5f5;
    padding: 1px 6px;
    border-radius: 3px;
  }

  .snapshot-diff-arrow {
    color: #bfbfbf;
  }

  .snapshot-diff-after {
    color: #18a058;
    background: #eefaf2;
    padding: 1px 6px;
    border-radius: 3px;
  }

  .snapshot-no-diff {
    font-size: 12px;
    color: #8c8c8c;
  }

  .detail-tabs {
    margin-top: 6px;
  }

  .detail-info-desc {
    margin-bottom: 12px;
  }

  .variable-list {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .variable-row {
    display: flex;
    gap: 10px;
    font-size: 13px;
  }

  .variable-key {
    flex: 0 0 160px;
    color: #8c8c8c;
    word-break: break-all;
  }

  .variable-value {
    flex: 1 1 auto;
    color: #333;
    word-break: break-all;
  }

  .flow-record-panel {
    display: flex;
    flex-direction: column;
    gap: 12px;
    padding-top: 2px;
  }

  .flow-step-strip {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 6px;
    padding: 8px 10px;
    border-radius: 6px;
    background: #f8fafc;
    border: 1px solid #eef1f6;
  }

  .flow-step-chip {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    padding: 2px 8px;
    border-radius: 12px;
    font-size: 12px;
    line-height: 20px;
    color: #64748b;
    background: #ffffff;
    border: 1px solid #e2e8f0;
  }

  .flow-step-dot {
    font-size: 11px;
    font-weight: 600;
  }

  .flow-step-name {
    font-weight: 500;
  }

  .flow-step-mode {
    font-size: 11px;
    opacity: 0.78;
  }

  .flow-step-done {
    color: #0f8a4a;
    background: #eefaf2;
    border-color: #b7ebcf;
  }

  .flow-step-current {
    color: #1668d9;
    background: #edf5ff;
    border-color: #91caff;
    font-weight: 600;
  }

  .flow-step-rejected {
    color: #c92a45;
    background: #fff1f3;
    border-color: #fda4af;
  }

  .flow-step-arrow {
    font-size: 12px;
    color: #cbd5e1;
  }

  .flow-timeline {
    padding-top: 2px;
  }

  .flow-timeline :deep(.n-timeline-item-content) {
    padding-bottom: 12px;
  }

  .tl-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    flex-wrap: wrap;
  }

  .tl-head-left {
    display: flex;
    align-items: center;
    gap: 6px;
    min-width: 0;
  }

  .tl-head-upcoming {
    opacity: 0.75;
  }

  .tl-title {
    font-size: 13px;
    font-weight: 600;
    color: #1f2329;
  }

  .tl-time,
  .tl-upcoming-who {
    font-size: 12px;
    color: #8c8c8c;
    flex-shrink: 0;
  }

  .tl-actor {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 6px;
    margin-top: 4px;
  }

  .timeline-user {
    font-size: 12px;
    color: #4e5969;
  }

  .tl-trail-pill {
    font-size: 11px;
    color: #64748b;
    background: #f2f4f8;
    padding: 0 6px;
    border-radius: 3px;
    line-height: 18px;
  }

  .timeline-comment {
    margin-top: 6px;
    font-size: 12px;
    color: #4e5969;
    padding: 5px 9px;
    background: #f8fafc;
    border-left: 2px solid #cbd5e1;
    border-radius: 3px;
    line-height: 1.5;
  }

  .timeline-attachments {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 6px;
    margin-top: 5px;
  }

  .timeline-attachment {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    text-decoration: none;
  }

  .timeline-attachment-size {
    font-size: 11px;
    color: #8c8c8c;
  }

  .comment-section {
    padding-top: 8px;
    border-top: 1px dashed #ebeef5;
  }

  .comment-section-title {
    font-size: 12px;
    font-weight: 600;
    color: #64748b;
    margin-bottom: 8px;
  }

  .comment-list {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .comment-item {
    padding: 6px 10px;
    background: #f8fafc;
    border-radius: 4px;
  }

  .comment-head {
    display: flex;
    align-items: center;
    gap: 6px;
    margin-bottom: 3px;
  }

  .comment-user {
    font-size: 12px;
    font-weight: 500;
    color: #1f2329;
  }

  .comment-time {
    font-size: 11px;
    color: #94a3b8;
    margin-left: auto;
  }

  .comment-content {
    font-size: 12px;
    color: #4e5969;
    white-space: pre-wrap;
    word-break: break-word;
  }

  .action-bar {
    flex-shrink: 0;
    padding: 12px 0;
    margin-top: 0;
    border-top: 1px solid #efeff5;
    box-shadow: 0 -4px 12px rgba(15, 23, 42, 0.04);
    background: #fff;
  }

  .action-bar-buttons {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px 12px;
  }

  @media print {
    .detail-pane,
    .detail-layout,
    .detail-print,
    .detail-pane :deep(.n-spin-container),
    .detail-pane :deep(.n-spin-content) {
      display: block !important;
      height: auto !important;
      min-height: 0 !important;
      overflow: visible !important;
    }

    .detail-scroll-zone,
    .detail-scroll-zone .detail-tabs,
    .detail-scroll-zone .detail-tabs :deep(.n-tabs-pane-wrapper),
    .detail-scroll-zone .detail-tabs :deep(.n-tab-pane) {
      overflow: visible !important;
      height: auto !important;
      max-height: none !important;
      display: block !important;
    }

    .action-bar {
      display: none !important;
    }
  }
</style>
