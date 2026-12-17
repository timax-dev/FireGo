<template>
  <div class="approval-workbench-page">
    <n-card :bordered="false" class="proCard workbench-card">
      <div class="wb-body">
        <div class="wb-nav">
          <button
            v-for="tab in inboxTabs"
            :key="tab.key"
            type="button"
            class="wb-nav-item"
            :class="{ 'wb-nav-item-active': activeTab === tab.key }"
            @click="switchTab(tab.key)"
          >
            <span class="wb-nav-label">{{ tab.label }}</span>
            <n-badge
              :value="tabCount(tab)"
              :max="999"
              :show="tabCount(tab) > 0"
              type="info"
            />
          </button>
        </div>

        <div class="wb-left">
          <div class="bucket-row">
            <n-tag
              v-for="b in currentBuckets"
              :key="b.key"
              size="small"
              checkable
              :bordered="false"
              :checked="bucketKey === b.key"
              @update:checked="setBucket(b)"
            >
              {{ bucketLabel(b) }}
            </n-tag>
          </div>
          <div class="left-search">
            <n-input
              v-model:value="keyword"
              placeholder="搜索标题/流程/编号"
              clearable
              size="small"
              @keyup.enter="reloadInbox"
              @clear="reloadInbox"
            />
          </div>
          <div v-if="activeTab === 'todo'" class="left-batch">
            <n-checkbox
              :checked="allChecked"
              :indeterminate="someChecked && !allChecked"
              :disabled="selectableItems.length === 0"
              @update:checked="toggleSelectAll"
            >
              全选
            </n-checkbox>
            <span class="batch-count">已选 {{ selectedTaskIds.length }}</span>
            <n-button
              size="tiny"
              type="primary"
              :disabled="selectedTaskIds.length === 0"
              @click="openBatchApprove"
            >
              批量通过
            </n-button>
            <n-button
              size="tiny"
              type="error"
              :disabled="selectedTaskIds.length === 0"
              @click="openBatchReject"
            >
              批量拒绝
            </n-button>
          </div>
          <div
            ref="listRef"
            class="card-list"
            tabindex="0"
            @keydown.up.prevent="moveSelection(-1)"
            @keydown.down.prevent="moveSelection(1)"
          >
            <n-spin :show="loading" description="请稍候...">
              <n-empty v-if="items.length === 0" description="暂无审批单" />
              <div
                v-for="(item, idx) in items"
                :id="`inbox-card-${idx}`"
                :key="item.instanceId"
                class="inbox-card"
                :class="{ 'inbox-card-active': selectedInstanceId === item.instanceId }"
                @click="selectItem(item)"
              >
                <div class="inbox-card-head">
                  <n-checkbox
                    v-if="activeTab === 'todo' && item.taskId"
                    :checked="!!selectedMap[item.instanceId]"
                    @click.stop
                    @update:checked="toggleSelect(item)"
                  />
                  <span class="inbox-card-title">{{ item.bizTitle || item.title || '未命名审批单' }}</span>
                  <n-tag :type="statusTagType(item.status)" :bordered="false" size="small">
                    {{ statusLabel(item.status) }}
                  </n-tag>
                </div>
                <div class="inbox-card-summary">{{ item.summary || item.flowName || '-' }}</div>
                <div class="inbox-card-meta">
                  <span>{{ item.submitterName || '-' }}</span>
                  <span>{{ item.currentNode || item.taskName || '-' }}</span>
                  <span>{{ relativeTime(item.createdAt) }}</span>
                </div>
                <div v-if="item.needsClaim || item.overdue" class="inbox-card-badges">
                  <n-tag v-if="item.needsClaim" size="tiny" type="warning" :bordered="false">待签收</n-tag>
                  <n-tag v-if="item.overdue" size="tiny" type="error" :bordered="false">超48h</n-tag>
                </div>
              </div>
            </n-spin>
          </div>
          <div class="left-pager">
            <n-pagination
              v-model:page="page"
              v-model:page-size="pageSize"
              :item-count="totalCount"
              :page-sizes="[10, 20, 50]"
              :page-slot="5"
              size="small"
              @update:page="handlePageChange"
              @update:page-size="handlePageSizeChange"
            />
          </div>
        </div>
        <div class="wb-right">
          <ApprovalDetailPane
            ref="detailRef"
            :instance-id="selectedInstanceId"
            :members="memberMap"
            @action="handleDetailAction"
            @loaded="handleDetailLoaded"
            @resubmitted="handleResubmitted"
          />
        </div>
      </div>
    </n-card>
    <ActionDrawers
      ref="actionDrawersRef"
      :allow-upload-attachment="allowUploadAttachment"
      @done="handleActionDone"
    />
  </div>
</template>

<script lang="ts" setup>
  import { computed, nextTick, onActivated, onMounted, ref, watch } from 'vue';
  import { useRoute } from 'vue-router';
  import { useMessage } from 'naive-ui';
  import {
    TaskInbox,
    TaskBuckets,
    TaskClaim,
    TaskUnclaim,
    TaskResolve,
    FlowApproverOptions,
    TaskTransferOptions,
  } from '@/api/addons/approval';
  import { useDictStore } from '@/store/modules/dict';
  import {
    inboxTabs,
    bucketOptionsForTab,
    loadOptions,
    relativeTime,
    type InboxTab,
  } from './model';
  import ApprovalDetailPane from './ApprovalDetailPane.vue';
  import ActionDrawers from './ActionDrawers.vue';

  const route = useRoute();
  const message = useMessage();
  const dict = useDictStore();

  const activeTab = ref<InboxTab>('todo');
  const bucketKey = ref('all');
  const keyword = ref('');
  const page = ref(1);
  const pageSize = ref(20);
  const totalCount = ref(0);
  const items = ref<any[]>([]);
  const loading = ref(false);
  const buckets = ref<Record<string, any>>({});
  const selectedInstanceId = ref('');
  const pendingQueryInstanceId = ref('');
  const selectedMap = ref<Record<string, boolean>>({});
  const listRef = ref<any>(null);
  const detailRef = ref<any>(null);
  const actionDrawersRef = ref<any>(null);
  const members = ref<Record<string, Record<string, any>>>({});
  const currentDetail = ref<Record<string, any> | null>(null);

  const memberMap = computed(() => members.value);
  const allowUploadAttachment = computed(
    () => currentDetail.value?.actionPermissions?.uploadAttachment === true
  );

  const currentBuckets = computed(() => bucketOptionsForTab(activeTab.value));

  const selectableItems = computed(() =>
    activeTab.value === 'todo' ? items.value.filter((it) => it && it.taskId) : []
  );
  const selectedTaskIds = computed(() =>
    selectableItems.value.filter((it) => selectedMap.value[it.instanceId]).map((it) => it.taskId)
  );
  const allChecked = computed(
    () => selectableItems.value.length > 0 && selectableItems.value.every((it) => selectedMap.value[it.instanceId])
  );
  const someChecked = computed(() => selectableItems.value.some((it) => selectedMap.value[it.instanceId]));

  function statusTagType(status: string) {
    const type = dict.getType('approvalInstanceStatus', status) as any;
    if (type && type !== 'default') return type;
    const fallback: Record<string, string> = {
      active: 'primary',
      suspended: 'warning',
      approved: 'success',
      completed: 'success',
      rejected: 'error',
    };
    return (fallback[String(status || '').toLowerCase()] || 'default') as any;
  }

  function statusLabel(status: string) {
    const key = String(status || '').toLowerCase();
    const map: Record<string, string> = {
      draft: '草稿',
      active: '审批中',
      suspended: '已挂起',
      approved: '已通过',
      completed: '已完成',
      rejected: '已驳回',
      canceled: '已撤回',
      cancelled: '已撤回',
      terminated: '已终止',
    };
    return dict.getLabel('approvalInstanceStatus', status) || map[key] || status || '-';
  }

  function tabCount(tab: { countKey: string }) {
    return Number(buckets.value?.[tab.countKey] || 0);
  }

  function bucketLabel(b: any) {
    if (activeTab.value === 'todo' && b.key === 'claimable') {
      return `${b.label}(${buckets.value?.claimableCount || 0})`;
    }
    if (activeTab.value === 'todo' && b.key === 'overdue') {
      return `${b.label}(${buckets.value?.overdueCount || 0})`;
    }
    if ((activeTab.value === 'my' || activeTab.value === 'done') && b.bucket) {
      const map = activeTab.value === 'my' ? buckets.value?.myBuckets : buckets.value?.doneBuckets;
      return `${b.label}(${map?.[b.bucket] || 0})`;
    }
    return b.label;
  }

  function queryParams() {
    const params: Record<string, any> = {
      page: page.value,
      pageSize: pageSize.value,
      tab: activeTab.value,
      keyword: keyword.value || undefined,
    };
    const bucket = currentBuckets.value.find((b) => b.key === bucketKey.value);
    if (bucket?.bucket) params.bucket = bucket.bucket;
    if (bucket?.claimableOnly) params.claimableOnly = true;
    if (bucket?.overdueOnly) params.overdueOnly = true;
    return params;
  }

  function loadInbox() {
    loading.value = true;
    TaskInbox(queryParams())
      .then((res) => {
        items.value = res?.list || [];
        totalCount.value = Number(res?.totalCount || 0);
        if (items.value.length > 0) {
          const queryInstance = pendingQueryInstanceId.value;
          const hasSelected = items.value.some((it) => it.instanceId === selectedInstanceId.value);
          if (!selectedInstanceId.value || (!hasSelected && selectedInstanceId.value !== queryInstance)) {
            selectedInstanceId.value = items.value[0].instanceId;
          }
        } else if (!pendingQueryInstanceId.value) {
          selectedInstanceId.value = '';
        }
      })
      .finally(() => {
        loading.value = false;
      });
  }

  function loadBuckets() {
    TaskBuckets(keyword.value ? { keyword: keyword.value } : {})
      .then((res) => {
        buckets.value = res || {};
      })
      .catch(() => {
        buckets.value = {};
      });
  }

  function reloadInbox() {
    page.value = 1;
    selectedMap.value = {};
    loadInbox();
    loadBuckets();
  }

  function switchTab(tab: InboxTab) {
    if (activeTab.value === tab) return;
    activeTab.value = tab;
    bucketKey.value = 'all';
    page.value = 1;
    selectedMap.value = {};
    pendingQueryInstanceId.value = '';
    loadInbox();
    loadBuckets();
  }

  function setBucket(b: any) {
    bucketKey.value = b.key;
    page.value = 1;
    selectedMap.value = {};
    pendingQueryInstanceId.value = '';
    loadInbox();
  }

  function handlePageChange(p: number) {
    page.value = p;
    loadInbox();
  }

  function handlePageSizeChange(size: number) {
    pageSize.value = size;
    page.value = 1;
    loadInbox();
  }

  function selectItem(item: any) {
    selectedInstanceId.value = item.instanceId;
    listRef.value?.focus?.();
  }

  function toggleSelect(item: any) {
    selectedMap.value = {
      ...selectedMap.value,
      [item.instanceId]: !selectedMap.value[item.instanceId],
    };
  }

  function toggleSelectAll(checked: boolean) {
    const next: Record<string, boolean> = { ...selectedMap.value };
    for (const item of selectableItems.value) {
      next[item.instanceId] = checked;
    }
    selectedMap.value = next;
  }

  function moveSelection(delta: number) {
    if (items.value.length === 0) return;
    const currentIdx = items.value.findIndex((it) => it.instanceId === selectedInstanceId.value);
    let nextIdx = currentIdx < 0 ? 0 : currentIdx + delta;
    if (nextIdx < 0) nextIdx = 0;
    if (nextIdx >= items.value.length) nextIdx = items.value.length - 1;
    selectedInstanceId.value = items.value[nextIdx].instanceId;
    nextTick(() => {
      const listEl = listRef.value as HTMLElement | null;
      const el = document.getElementById(`inbox-card-${nextIdx}`);
      if (!listEl || !el) return;
      // 仅在左侧列表容器内滚动，避免外层窗口滚动把顶栏顶走。
      const listRect = listEl.getBoundingClientRect();
      const elRect = el.getBoundingClientRect();
      if (elRect.top < listRect.top) {
        listEl.scrollTop -= listRect.top - elRect.top;
      } else if (elRect.bottom > listRect.bottom) {
        listEl.scrollTop += elRect.bottom - listRect.bottom;
      }
    });
  }

  function openBatchApprove() {
    if (selectedTaskIds.value.length === 0) return;
    actionDrawersRef.value?.open('approve', {
      taskIds: selectedTaskIds.value,
      users: usersForDrawer(),
    });
  }

  function openBatchReject() {
    if (selectedTaskIds.value.length === 0) return;
    actionDrawersRef.value?.open('reject', {
      taskIds: selectedTaskIds.value,
      users: usersForDrawer(),
    });
  }

  function usersForDrawer() {
    return Object.keys(members.value).map((id) => ({
      id,
      name: members.value[id]?.name || id,
      username: members.value[id]?.username || '',
    }));
  }

  function currentTaskId() {
    return (
      currentDetail.value?.currentUserActivityTask?.currentUserTaskId ||
      currentDetail.value?.actionableTaskId ||
      ''
    );
  }

  function handleDetailLoaded(detail: Record<string, any>) {
    currentDetail.value = detail || null;
  }

  function handleDetailAction(action: string, payload: Record<string, any> = {}) {
    const taskId = payload.taskId || currentTaskId();
    const instanceId = selectedInstanceId.value;
    if (action === 'claim') {
      if (!taskId) return;
      detailRef.value?.setActionLoading(true);
      TaskClaim({ taskId })
        .then(() => {
          message.success('签收成功');
          handleActionDone();
        })
        .finally(() => detailRef.value?.setActionLoading(false));
      return;
    }
    if (action === 'unclaim') {
      if (!taskId) return;
      detailRef.value?.setActionLoading(true);
      TaskUnclaim({ taskId })
        .then(() => {
          message.success('已取消签收');
          handleActionDone();
        })
        .finally(() => detailRef.value?.setActionLoading(false));
      return;
    }
    if (action === 'resolve') {
      if (!taskId) return;
      detailRef.value?.setActionLoading(true);
      TaskResolve({ taskId })
        .then(() => {
          message.success('已归还给原委托人');
          handleActionDone();
        })
        .finally(() => detailRef.value?.setActionLoading(false));
      return;
    }
    if (action === 'approve' || action === 'reject' || action === 'comment') {
      if (!taskId) return;
      actionDrawersRef.value?.open(action, {
        taskId,
        users: usersForDrawer(),
        allowUploadAttachment: allowUploadAttachment.value,
      });
      return;
    }
    if (action === 'recall' || action === 'withdraw' || action === 'urge') {
      if (!instanceId) return;
      actionDrawersRef.value?.open(action, { instanceId });
      return;
    }
    if (['transfer', 'delegate'].includes(action)) {
      if (!taskId) return;
      actionDrawersRef.value?.open(action, {
        taskId,
        users: usersForDrawer(),
        allowUploadAttachment: allowUploadAttachment.value,
      });
      return;
    }
    if (action === 'return') {
      actionDrawersRef.value?.open('return', {
        taskId,
        returnableNodes: payload.returnableNodes || currentDetail.value?.returnableNodes || [],
        allowUploadAttachment: allowUploadAttachment.value,
      });
      return;
    }
    if (action === 'addSign' || action === 'reduceSign') {
      actionDrawersRef.value?.open(action, { taskId, users: usersForDrawer() });
    }
  }

  function handleResubmitted(newInstanceId: string) {
    if (newInstanceId && newInstanceId !== selectedInstanceId.value) {
      selectedInstanceId.value = newInstanceId;
    }
    refreshAll();
  }

  function handleActionDone() {
    detailRef.value?.reload();
    loadInbox();
    loadBuckets();
  }

  function refreshAll() {
    loadInbox();
    loadBuckets();
    detailRef.value?.reload();
  }

  function loadMembers() {
    TaskTransferOptions()
      .then((res: any) => {
        const map: Record<string, Record<string, any>> = {};
        for (const u of res?.users || []) {
          map[String(u.id)] = { name: u.name, avatar: u.avatar, username: u.username };
        }
        members.value = map;
      })
      .catch(() => {
        FlowApproverOptions()
          .then((res: any) => {
            const map: Record<string, Record<string, any>> = {};
            for (const u of res?.users || []) {
              map[String(u.id)] = { name: u.name, avatar: u.avatar, username: u.username };
            }
            members.value = map;
          })
          .catch(() => {
            members.value = {};
          });
      });
  }

  watch(
    () => route.query.instanceId,
    (val) => {
      const id = String(val || '').trim();
      pendingQueryInstanceId.value = id;
      if (id) {
        selectedInstanceId.value = id;
      }
    }
  );

  function resetOuterScroll() {
    window.scrollTo({ top: 0, left: 0 });
    document.querySelectorAll('.n-layout-scroll-container').forEach((node) => {
      if (node instanceof HTMLElement && node.scrollTop > 0) {
        node.scrollTop = 0;
      }
    });
  }

  onActivated(() => {
    resetOuterScroll();
  });

  onMounted(() => {
    resetOuterScroll();
    loadOptions();
    loadMembers();
    const qid = String(route.query.instanceId || '').trim();
    if (qid) {
      pendingQueryInstanceId.value = qid;
      selectedInstanceId.value = qid;
    }
    loadBuckets();
    loadInbox();
  });
</script>

<style lang="less" scoped>
  .approval-workbench-page .workbench-card {
    margin-top: 4px;
    padding: 0;
  }

  .approval-workbench-page .workbench-card :deep(.n-card-content),
  .approval-workbench-page .workbench-card :deep(.n-card-content:first-child) {
    padding: 0;
  }

  .wb-nav {
    flex: 0 0 72px;
    width: 72px;
    min-height: 0;
    display: flex;
    flex-direction: column;
    gap: 8px;
    padding: 12px 6px;
    box-sizing: border-box;
    border-right: 1px solid #efeff5;
    background: #fafafa;
    overflow-y: auto;
  }

  .wb-nav-item {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 4px;
    width: 100%;
    min-height: 58px;
    padding: 8px 2px;
    border: 1px solid transparent;
    border-radius: 8px;
    background: transparent;
    cursor: pointer;
    color: #595959;
    font-size: 14px;
    transition: all 0.15s ease;
  }

  .wb-nav-item:hover {
    background: #f0f6ff;
    color: #2d8cf0;
  }

  .wb-nav-item-active {
    background: #e8f3ff;
    border-color: #b7dcff;
    color: #2d8cf0;
    font-weight: 600;
  }

  .wb-nav-label {
    display: block;
    width: 2em;
    line-height: 1.35;
    text-align: center;
    word-break: break-all;
  }

  .wb-body {
    display: flex;
    align-items: stretch;
    // 顶部导航(64px) + 多页签(44px) + 卡片上间距(4px) + 内容区下边距(10px) = 122px，确保底栏完整露出不裁切。
    height: calc(100vh - 122px);
    min-height: 480px;
  }

  .wb-left {
    flex: 0 0 360px;
    width: 360px;
    min-height: 0;
    border-right: 1px solid #efeff5;
    padding: 12px;
    box-sizing: border-box;
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .wb-right {
    flex: 1 1 auto;
    min-width: 0;
    min-height: 0;
    height: 100%;
    padding: 0 0 0 4px;
    background: #fafafa;
    overflow: hidden;
    display: flex;
    flex-direction: column;
  }

  .bucket-row {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
  }

  .left-search {
    width: 100%;
  }

  .left-batch {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 8px;
    padding: 6px 0;
    border-top: 1px dashed #efeff5;
    border-bottom: 1px dashed #efeff5;
  }

  .batch-count {
    font-size: 12px;
    color: #8c8c8c;
    margin-right: auto;
  }

  .card-list {
    flex: 1 1 auto;
    min-height: 0;
    overflow-y: auto;
    outline: none;
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .inbox-card {
    padding: 10px;
    border: 1px solid #efeff5;
    border-radius: 6px;
    background: #fff;
    cursor: pointer;
    transition: all 0.15s;
  }

  .inbox-card:hover {
    border-color: #91d5ff;
  }

  .inbox-card-active {
    border-color: #2d8cf0;
    background: #f0faff;
  }

  .inbox-card-head {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 6px;
  }

  .inbox-card-title {
    flex: 1 1 auto;
    min-width: 0;
    font-size: 14px;
    font-weight: 600;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .inbox-card-summary {
    font-size: 12px;
    color: #8c8c8c;
    margin-bottom: 6px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .inbox-card-meta {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 6px;
    font-size: 12px;
    color: #bfbfbf;
  }

  .inbox-card-badges {
    display: flex;
    gap: 6px;
    margin-top: 6px;
  }

  .left-pager {
    display: flex;
    justify-content: center;
    padding-top: 4px;
  }

  @media screen and (max-width: 960px) {
    .wb-body {
      flex-direction: column;
      height: auto;
      min-height: 0;
    }

    .wb-right {
      height: auto;
      overflow: visible;
    }

    .wb-nav {
      flex: 0 0 auto;
      width: 100%;
      flex-direction: row;
      border-right: none;
      border-bottom: 1px solid #efeff5;
      padding: 8px;
    }

    .wb-nav-item {
      flex: 1 1 0;
      min-height: 52px;
    }

    .wb-left {
      flex: none;
      width: 100%;
      border-right: none;
      border-bottom: 1px solid #efeff5;
    }

    .card-list {
      max-height: 420px;
    }
  }

  @media print {
    .wb-body,
    .wb-right {
      height: auto !important;
      min-height: 0 !important;
      overflow: visible !important;
    }

    .wb-nav,
    .wb-left {
      display: none !important;
    }
  }
</style>
