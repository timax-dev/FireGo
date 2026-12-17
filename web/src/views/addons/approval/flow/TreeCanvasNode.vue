<template>
  <!-- 情况 A：条件分支组（钉钉式水平分叉 + 底部汇合） -->
  <div v-if="node.type === 'conditionGroup'" class="flow-branch-wrap">
    <div class="branch-box-inner">
      <button v-if="!readonly" type="button" class="add-branch-btn" @click.stop="emit('addBranch', node.id)">
        添加条件
      </button>

      <div class="branch-cols">
        <div
          v-for="(branch, bIdx) in node.branches || []"
          :key="branch.key"
          class="branch-col"
          :class="{ 'branch-col-matched': isBranchMatched(branch) }"
        >
          <!-- 顶部横线遮罩（最左/最右分支隐藏外侧横线） -->
          <div class="top-left-cover-line"></div>
          <div class="top-right-cover-line"></div>

          <!-- 顶部下箭头连线 -->
          <div class="branch-top-line"></div>

          <!-- 条件卡片（编辑态点击滑出 BranchConfigDrawer；只读态仅标示已走分支） -->
          <div
            class="cond-card"
            :class="{
              'cond-card-readonly': readonly,
              'cond-card-active': !readonly && selectedBranchKey === `${node.id}::${branch.key}`,
              'cond-card-matched': isBranchMatched(branch),
            }"
            @click.stop="!readonly && emit('selectBranch', node.id, branch)"
          >
            <div class="cond-card-head">
              <span class="cond-card-title" :class="{ 'cond-card-default': branch.isDefault }">
                {{ branch.name || (branch.isDefault ? '默认分支' : `条件 ${bIdx + 1}`) }}
              </span>
              <div class="cond-card-meta">
                <span class="cond-priority">优先级{{ bIdx + 1 }}</span>
                <button
                  v-if="!readonly && !branch.isDefault && nonDefaultBranchCount > 1"
                  type="button"
                  class="card-close-btn"
                  title="删除条件分支"
                  @click.stop="emit('removeBranch', node.id, branch.key)"
                >
                  <n-icon><CloseOutlined /></n-icon>
                </button>
              </div>
            </div>
            <div class="cond-card-body">
              <span class="cond-card-text" :class="{ 'cond-card-placeholder': !branch.isDefault && !branch.expression }">
                {{ formatBranchExpr(branch) }}
              </span>
              <n-icon v-if="!readonly" class="card-chevron"><RightOutlined /></n-icon>
            </div>
          </div>

          <!-- 条件卡片下方：竖向连线 + 蓝色 + 按钮（只读态保留连线，仅隐藏 + 按钮） -->
          <div class="connector-slot" :class="{ 'connector-readonly': readonly }">
            <n-popover v-if="!readonly" trigger="click" placement="right" :show-arrow="true">
              <template #trigger>
                <button type="button" class="add-node-btn" title="添加节点" @click.stop>
                  <n-icon><PlusOutlined /></n-icon>
                </button>
              </template>
              <div class="add-popover-menu">
                <button type="button" class="add-menu-item" @click="emit('addBranchNode', node.id, branch.key, 'approver')">
                  <span class="add-menu-dot dot-approver"><n-icon><UserOutlined /></n-icon></span>
                  <span>审批人</span>
                </button>
                <button type="button" class="add-menu-item" @click="emit('addBranchNode', node.id, branch.key, 'cc')">
                  <span class="add-menu-dot dot-cc"><n-icon><SendOutlined /></n-icon></span>
                  <span>抄送人</span>
                </button>
                <button type="button" class="add-menu-item" @click="emit('addBranchNode', node.id, branch.key, 'conditionGroup')">
                  <span class="add-menu-dot dot-branch"><n-icon><BranchesOutlined /></n-icon></span>
                  <span>条件分支</span>
                </button>
              </div>
            </n-popover>
          </div>

          <!-- 分支内递归子节点 -->
          <div v-if="branch.nodes && branch.nodes.length > 0" class="branch-children">
            <TreeCanvasNode
              v-for="child in branch.nodes"
              :key="child.id"
              :node="child"
              :selected-id="selectedId"
              :selected-branch-key="selectedBranchKey"
              :users="users"
              :roles="roles"
              :depts="depts"
              :readonly="readonly"
              :node-states="nodeStates"
              :matched-branch-keys="matchedBranchKeys"
              @select="(n) => emit('select', n)"
              @remove="(id) => emit('remove', id)"
              @add-after="(id, type) => emit('addAfter', id, type)"
              @add-branch="(id) => emit('addBranch', id)"
              @remove-branch="(gid, bkey) => emit('removeBranch', gid, bkey)"
              @select-branch="(gid, br) => emit('selectBranch', gid, br)"
              @add-branch-node="(gid, bkey, type) => emit('addBranchNode', gid, bkey, type)"
            />
          </div>

          <!-- 分支底部向下延伸线 + 汇合遮罩 -->
          <div class="branch-bottom-fill"></div>
          <div class="bottom-left-cover-line"></div>
          <div class="bottom-right-cover-line"></div>
        </div>
      </div>
    </div>

    <!-- 条件分支组汇合后的连线 + 蓝色 + 按钮（只读态保留连线，仅隐藏 + 按钮） -->
    <div class="connector-slot connector-after-branch" :class="{ 'connector-readonly': readonly }">
      <n-popover v-if="!readonly" trigger="click" placement="right" :show-arrow="true">
        <template #trigger>
          <button type="button" class="add-node-btn" title="在条件汇合后添加节点" @click.stop>
            <n-icon><PlusOutlined /></n-icon>
          </button>
        </template>
        <div class="add-popover-menu">
          <button type="button" class="add-menu-item" @click="emit('addAfter', node.id, 'approver')">
            <span class="add-menu-dot dot-approver"><n-icon><UserOutlined /></n-icon></span>
            <span>审批人</span>
          </button>
          <button type="button" class="add-menu-item" @click="emit('addAfter', node.id, 'cc')">
            <span class="add-menu-dot dot-cc"><n-icon><SendOutlined /></n-icon></span>
            <span>抄送人</span>
          </button>
          <button type="button" class="add-menu-item" @click="emit('addAfter', node.id, 'conditionGroup')">
            <span class="add-menu-dot dot-branch"><n-icon><BranchesOutlined /></n-icon></span>
            <span>条件分支</span>
          </button>
          <div class="add-menu-divider"></div>
          <button type="button" class="add-menu-item add-menu-danger" @click="emit('remove', node.id)">
            <span class="add-menu-dot dot-danger"><n-icon><DeleteOutlined /></n-icon></span>
            <span>删除此条件组</span>
          </button>
        </div>
      </n-popover>
    </div>

    <!-- 汇合后串行节点 -->
    <template v-if="node.nodes && node.nodes.length > 0">
      <TreeCanvasNode
        v-for="child in node.nodes"
        :key="child.id"
        :node="child"
        :selected-id="selectedId"
        :selected-branch-key="selectedBranchKey"
        :users="users"
        :roles="roles"
        :depts="depts"
        :readonly="readonly"
        :node-states="nodeStates"
        :matched-branch-keys="matchedBranchKeys"
        @select="(n) => emit('select', n)"
        @remove="(id) => emit('remove', id)"
        @add-after="(id, type) => emit('addAfter', id, type)"
        @add-branch="(id) => emit('addBranch', id)"
        @remove-branch="(gid, bkey) => emit('removeBranch', gid, bkey)"
        @select-branch="(gid, br) => emit('selectBranch', gid, br)"
        @add-branch-node="(gid, bkey, type) => emit('addBranchNode', gid, bkey, type)"
      />
    </template>
  </div>

  <!-- 情况 B：普通审批 / 抄送卡片节点 -->
  <div v-else class="flow-node-wrap">
    <div class="node-arrow-tip"></div>
    <div
      class="flow-card"
      :class="[
        {
          'flow-card-readonly': readonly,
          'flow-card-active': !readonly && selectedId === node.id,
          'flow-card-empty': isNodeUnconfigured && !readonly,
        },
        readonly ? runtimeBadge.className : '',
      ]"
      :data-runtime-status="readonly ? runtimeBadge.status : undefined"
      @click.stop="!readonly && emit('select', node)"
    >
      <div
        class="flow-card-head"
        :class="{
          'head-approver': node.type === 'approver',
          'head-cc': node.type === 'cc',
          'head-start': node.type === 'start',
        }"
      >
        <div class="flow-card-head-left">
          <n-icon class="flow-card-icon">
            <SendOutlined v-if="node.type === 'cc'" />
            <UserOutlined v-else />
          </n-icon>
          <span class="flow-card-title">{{ node.name || node.id }}</span>
        </div>
        <div v-if="readonly" class="rt-badge" :class="`rt-badge-${runtimeBadge.status}`">
          <span class="rt-badge-mark">{{ runtimeBadge.mark }}</span>
          <span class="rt-badge-text">{{ runtimeBadge.label }}</span>
        </div>
        <button
          v-else-if="node.type !== 'start'"
          type="button"
          class="card-close-btn card-close-light"
          title="删除节点"
          @click.stop="emit('remove', node.id)"
        >
          <n-icon><CloseOutlined /></n-icon>
        </button>
      </div>
      <div class="flow-card-body" :class="{ 'flow-card-body-runtime': readonly }">
        <div class="flow-card-body-main">
          <span class="flow-card-summary" :class="{ 'flow-card-placeholder': isNodeUnconfigured && !readonly }">
            {{ readableSummary }}
          </span>
          <template v-if="readonly">
            <div v-if="runtimeBadge.status === 'current'" class="rt-meta rt-meta-current">
              <span class="rt-meta-line rt-meta-assignees">待办：{{ currentAssigneeText }}</span>
              <span class="rt-meta-line rt-meta-stay">已停留 {{ formatStayDuration(runtimeState.stayMinutes) }}</span>
            </div>
            <div v-else-if="runtimeBadge.status === 'completed'" class="rt-meta rt-meta-completed">
              <span class="rt-meta-line">{{ completedRecordText }}</span>
            </div>
            <div v-else-if="runtimeBadge.status === 'rejected'" class="rt-meta rt-meta-rejected">
              <span class="rt-meta-line">{{ rejectedRecordText }}</span>
            </div>
          </template>
        </div>
        <n-icon v-if="!readonly" class="card-chevron"><RightOutlined /></n-icon>
      </div>
    </div>

    <!-- 节点下方垂直连线 + 蓝色 + 按钮（只读态保留连线，仅隐藏 + 按钮） -->
    <div class="connector-slot" :class="{ 'connector-readonly': readonly }">
      <n-popover v-if="!readonly" trigger="click" placement="right" :show-arrow="true">
        <template #trigger>
          <button type="button" class="add-node-btn" title="添加后续节点" @click.stop>
            <n-icon><PlusOutlined /></n-icon>
          </button>
        </template>
        <div class="add-popover-menu">
          <button type="button" class="add-menu-item" @click="emit('addAfter', node.id, 'approver')">
            <span class="add-menu-dot dot-approver"><n-icon><UserOutlined /></n-icon></span>
            <span>审批人</span>
          </button>
          <button type="button" class="add-menu-item" @click="emit('addAfter', node.id, 'cc')">
            <span class="add-menu-dot dot-cc"><n-icon><SendOutlined /></n-icon></span>
            <span>抄送人</span>
          </button>
          <button type="button" class="add-menu-item" @click="emit('addAfter', node.id, 'conditionGroup')">
            <span class="add-menu-dot dot-branch"><n-icon><BranchesOutlined /></n-icon></span>
            <span>条件分支</span>
          </button>
        </div>
      </n-popover>
    </div>

    <!-- 下游串行子节点 -->
    <template v-if="node.nodes && node.nodes.length > 0">
      <TreeCanvasNode
        v-for="child in node.nodes"
        :key="child.id"
        :node="child"
        :selected-id="selectedId"
        :selected-branch-key="selectedBranchKey"
        :users="users"
        :roles="roles"
        :depts="depts"
        :readonly="readonly"
        :node-states="nodeStates"
        :matched-branch-keys="matchedBranchKeys"
        @select="(n) => emit('select', n)"
        @remove="(id) => emit('remove', id)"
        @add-after="(id, type) => emit('addAfter', id, type)"
        @add-branch="(id) => emit('addBranch', id)"
        @remove-branch="(gid, bkey) => emit('removeBranch', gid, bkey)"
        @select-branch="(gid, br) => emit('selectBranch', gid, br)"
        @add-branch-node="(gid, bkey, type) => emit('addBranchNode', gid, bkey, type)"
      />
    </template>
  </div>
</template>

<script lang="ts" setup>
  import { computed } from 'vue';
  import {
    BranchesOutlined,
    CloseOutlined,
    DeleteOutlined,
    PlusOutlined,
    RightOutlined,
    SendOutlined,
    UserOutlined,
  } from '@vicons/antd';
  import { useDictStore } from '@/store/modules/dict';
  import {
    formatStayDuration,
    resolveNodeRuntimeBadge,
    type ConditionBranch,
    type FlowTreeNode,
    type RuntimeNodeState,
  } from '../policy';

  defineOptions({ name: 'TreeCanvasNode' });

  const props = defineProps<{
    node: FlowTreeNode;
    selectedId?: string;
    selectedBranchKey?: string;
    users?: Array<Record<string, any>>;
    roles?: Array<Record<string, any>>;
    depts?: Array<Record<string, any>>;
    readonly?: boolean;
    nodeStates?: Record<string, RuntimeNodeState>;
    matchedBranchKeys?: string[];
  }>();

  const emit = defineEmits<{
    (e: 'select', node: FlowTreeNode): void;
    (e: 'remove', id: string): void;
    (e: 'addAfter', id: string, type: string): void;
    (e: 'addBranch', id: string): void;
    (e: 'removeBranch', groupId: string, branchKey: string): void;
    (e: 'selectBranch', groupId: string, branch: ConditionBranch): void;
    (e: 'addBranchNode', groupId: string, branchKey: string, type: string): void;
  }>();

  const dict = useDictStore();

  const nonDefaultBranchCount = computed(
    () => (props.node.branches || []).filter((b) => !b.isDefault).length
  );

  const runtimeState = computed<RuntimeNodeState>(() => {
    const found = props.nodeStates?.[props.node.id];
    return found || { status: 'pending', assignees: [], stayMinutes: 0, records: [] };
  });
  const runtimeBadge = computed(() => resolveNodeRuntimeBadge(runtimeState.value));
  const currentAssigneeText = computed(() => {
    const names = (runtimeState.value.assignees || []).filter(Boolean);
    return names.length > 0 ? names.join('、') : '待认领';
  });
  const completedRecordText = computed(() => {
    const records = runtimeState.value.records || [];
    const rec =
      [...records].reverse().find((r) => r && (r.action === 'approved' || r.action === 'completed')) ||
      [...records].reverse()[0];
    if (!rec) return '已通过';
    const name = rec.userName || rec.userId || '-';
    return `办理：${name}${rec.time ? ` · ${rec.time}` : ''}`;
  });
  const rejectedRecordText = computed(() => {
    const records = runtimeState.value.records || [];
    const rec = [...records].reverse().find((r) => r && r.action === 'rejected') || [...records].reverse()[0];
    if (!rec) return '已驳回';
    const name = rec.userName || rec.userId || '-';
    const comment = rec.comment ? ` · ${rec.comment}` : '';
    return `驳回：${name}${comment}`;
  });
  function isBranchMatched(branch: ConditionBranch): boolean {
    if (!props.readonly) return false;
    const keys = props.matchedBranchKeys || [];
    return keys.includes(branch.key) || keys.includes(`${props.node.id}::${branch.key}`);
  }

  function mapIds(ids: string[] | undefined, list: Array<Record<string, any>> | undefined): string[] {
    if (!ids || ids.length === 0) return [];
    const lookup = new Map<string, string>();
    for (const item of list || []) {
      lookup.set(String(item.id), item.name || item.username || String(item.id));
    }
    return ids.map((id) => lookup.get(String(id)) || String(id));
  }

  function modeSuffix(mode?: string): string {
    if (!mode || mode === 'single') return '';
    const label = dict.getLabel('approvalSignMode', mode);
    if (label) return `（${label}）`;
    const fallback: Record<string, string> = {
      any: '或签',
      all: '会签',
      sequential: '顺序审批',
      vote: '票签',
    };
    return fallback[mode] ? `（${fallback[mode]}）` : '';
  }

  const isNodeUnconfigured = computed(() => {
    if (props.node.type === 'approver') {
      const a = props.node.approver;
      if (!a) return true;
      if (a.type === 'user') return !(a.userIds && a.userIds.length > 0);
      if (a.type === 'role') return !(a.roleIds && a.roleIds.length > 0);
      if (a.type === 'dept') return !(a.deptIds && a.deptIds.length > 0);
      return false;
    }
    if (props.node.type === 'cc') {
      return !(props.node.cc?.userIds && props.node.cc.userIds.length > 0);
    }
    return false;
  });

  const readableSummary = computed(() => {
    if (props.node.type === 'approver') {
      const a = props.node.approver || { type: 'user' };
      const suffix = modeSuffix(a.approveMode);
      if (a.type === 'user') {
        const names = mapIds(a.userIds, props.users);
        return names.length > 0 ? `${names.join('、')}${suffix}` : '请选择审批人';
      }
      if (a.type === 'role') {
        const names = mapIds(a.roleIds, props.roles);
        return names.length > 0 ? `角色：${names.join('、')}${suffix}` : '请选择审批角色';
      }
      if (a.type === 'dept') {
        const names = mapIds(a.deptIds, props.depts);
        return names.length > 0 ? `部门：${names.join('、')}${suffix}` : '请选择审批部门';
      }
      if (a.type === 'manager') return `直接主管（第 ${a.levels || 1} 级）${suffix}`;
      if (a.type === 'multiLevelManager') return `连续多级主管（${a.levels || 1} 级）${suffix}`;
      if (a.type === 'initiatorSelect') return `发起人自选${suffix}`;
      if (a.type === 'initiatorSelf') return '发起人自己';
      return `${a.type}${suffix}`;
    }
    if (props.node.type === 'cc') {
      const names = mapIds(props.node.cc?.userIds, props.users);
      return names.length > 0 ? names.join('、') : '请选择抄送人';
    }
    return '';
  });

  function formatBranchExpr(branch: ConditionBranch): string {
    if (branch.isDefault) return '其他情况进入此分支';
    const expr = String(branch.expression || '').trim();
    if (!expr) return '点击设置条件';
    return expr
      .replace(/\bmsg\./g, '')
      .replace(/<=/g, ' 小于等于 ')
      .replace(/>=/g, ' 大于等于 ')
      .replace(/</g, ' 小于 ')
      .replace(/>/g, ' 大于 ')
      .replace(/==/g, ' 等于 ')
      .replace(/!=/g, ' 不等于 ')
      .replace(/&&/g, ' 且 ')
      .replace(/\|\|/g, ' 或 ');
  }
</script>

<style lang="less" scoped>
  @line-color: #c4cbd5;
  @canvas-bg: #f4f6f9;

  .flow-node-wrap {
    display: flex;
    flex-direction: column;
    align-items: center;
  }

  .node-arrow-tip {
    width: 0;
    height: 0;
    border-left: 5px solid transparent;
    border-right: 5px solid transparent;
    border-top: 6px solid @line-color;
  }

  .flow-card {
    width: 240px;
    background: #ffffff;
    border-radius: 8px;
    border: 1px solid #e4e7ed;
    box-shadow: 0 2px 8px rgba(15, 23, 42, 0.06);
    cursor: pointer;
    overflow: hidden;
    transition: all 0.16s ease;
  }

  .flow-card:hover {
    box-shadow: 0 4px 14px rgba(15, 23, 42, 0.12);
    border-color: #91caff;
  }

  .flow-card-readonly {
    cursor: default;
  }

  .flow-card-readonly:hover {
    box-shadow: 0 2px 8px rgba(15, 23, 42, 0.06);
    border-color: #e4e7ed;
  }

  .flow-card-active {
    border-color: #2080f0;
    box-shadow: 0 0 0 3px rgba(32, 128, 240, 0.16);
  }

  .flow-card-empty {
    border-color: #f0a020;
  }

  .flow-card-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 7px 12px;
    color: #ffffff;
    font-size: 13px;
    font-weight: 600;
  }

  .head-approver {
    background: linear-gradient(90deg, #b85c00 0%, #d4710b 100%);
  }

  .head-cc {
    background: linear-gradient(90deg, #1d6fe2 0%, #3b8bff 100%);
  }

  .head-start {
    background: #576a95;
  }

  .flow-card-head-left {
    display: flex;
    align-items: center;
    gap: 6px;
    min-width: 0;
  }

  .flow-card-icon {
    font-size: 14px;
    flex: 0 0 auto;
  }

  .flow-card-title {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .flow-card-body {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    min-height: 46px;
    padding: 12px 14px;
    font-size: 13px;
    color: #1f2329;
  }

  .flow-card-body-runtime {
    align-items: flex-start;
  }

  .flow-card-body-main {
    display: flex;
    flex-direction: column;
    gap: 4px;
    flex: 1 1 auto;
    min-width: 0;
    width: 100%;
  }

  /* ==================== 只读运行态视觉标注 ==================== */
  .flow-card.rt-node-current {
    position: relative;
    z-index: 3;
    border: 2px solid #1668d9;
    outline: 3px solid rgba(32, 128, 240, 0.35);
    outline-offset: 2px;
    background: #f4f9ff;
    animation: rt-current-pulse 1.6s ease-in-out infinite;
  }

  .flow-card.rt-node-current:hover {
    border-color: #1668d9;
  }

  .flow-card.rt-node-completed {
    border-color: #18a058;
  }

  .flow-card.rt-node-completed .flow-card-head {
    background: linear-gradient(90deg, #0f8a4a 0%, #18a058 100%);
  }

  .flow-card.rt-node-rejected {
    border-color: #d03050;
  }

  .flow-card.rt-node-rejected .flow-card-head {
    background: linear-gradient(90deg, #c92a45 0%, #e8455f 100%);
  }

  .flow-card.rt-node-pending {
    opacity: 0.62;
    filter: grayscale(0.35);
  }

  @keyframes rt-current-pulse {
    0%,
    100% {
      box-shadow: 0 0 0 3px rgba(32, 128, 240, 0.25), 0 0 14px rgba(32, 128, 240, 0.35);
    }
    50% {
      box-shadow: 0 0 0 7px rgba(32, 128, 240, 0.12), 0 0 26px rgba(32, 128, 240, 0.75);
    }
  }

  .rt-badge {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    flex: 0 0 auto;
    padding: 1px 8px;
    border-radius: 10px;
    font-size: 11px;
    font-weight: 600;
    line-height: 18px;
    white-space: nowrap;
  }

  .rt-badge-current {
    background: #ffffff;
    color: #1668d9;
    box-shadow: 0 0 0 1px rgba(22, 104, 217, 0.35);
  }

  .rt-badge-current .rt-badge-mark {
    display: inline-block;
    animation: rt-badge-blink 1s ease-in-out infinite;
  }

  .rt-badge-completed {
    background: rgba(255, 255, 255, 0.92);
    color: #0f8a4a;
  }

  .rt-badge-rejected {
    background: rgba(255, 255, 255, 0.92);
    color: #c92a45;
  }

  .rt-badge-pending {
    background: rgba(255, 255, 255, 0.85);
    color: #8c8c8c;
  }

  @keyframes rt-badge-blink {
    0%,
    100% {
      opacity: 1;
      transform: scale(1);
    }
    50% {
      opacity: 0.35;
      transform: scale(1.35);
    }
  }

  .rt-meta {
    display: flex;
    flex-direction: column;
    gap: 2px;
    font-size: 12px;
    line-height: 1.5;
  }

  .rt-meta-line {
    white-space: normal;
    word-break: break-word;
  }

  .rt-meta-current {
    color: #1668d9;
  }

  .rt-meta-assignees {
    font-weight: 600;
  }

  .rt-meta-stay {
    color: #4e5969;
  }

  .rt-meta-completed {
    color: #0f8a4a;
  }

  .rt-meta-rejected {
    color: #c92a45;
  }

  .flow-card-summary {
    flex: 1 1 auto;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .flow-card-placeholder {
    color: #d97706;
  }

  .card-chevron {
    color: #a0a8b4;
    font-size: 12px;
    flex: 0 0 auto;
  }

  .card-close-btn {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 20px;
    height: 20px;
    border: none;
    border-radius: 50%;
    background: transparent;
    color: #8c8c8c;
    cursor: pointer;
    opacity: 0;
    transition: all 0.15s ease;
  }

  .card-close-light {
    color: rgba(255, 255, 255, 0.85);
  }

  .flow-card:hover .card-close-btn,
  .cond-card:hover .card-close-btn {
    opacity: 1;
  }

  .card-close-btn:hover {
    background: rgba(0, 0, 0, 0.14);
  }

  /* 居中竖向连接线 + 蓝色圆形 + 按钮 */
  .connector-slot {
    position: relative;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 240px;
    height: 62px;
  }

  .connector-slot.connector-readonly {
    height: 32px;
  }

  .connector-slot::before {
    content: '';
    position: absolute;
    top: 0;
    bottom: 0;
    left: 50%;
    width: 2px;
    transform: translateX(-50%);
    background: @line-color;
  }

  .add-node-btn {
    position: relative;
    z-index: 2;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 26px;
    height: 26px;
    border: none;
    border-radius: 6px;
    background: #2b7fff;
    color: #ffffff;
    font-size: 13px;
    cursor: pointer;
    box-shadow: 0 2px 6px rgba(43, 127, 255, 0.35);
    transition: transform 0.15s ease, background 0.15s ease;
  }

  .add-node-btn:hover {
    transform: scale(1.12);
    background: #1668e3;
  }

  /* 条件分支组：水平多列分叉 + 汇合（纯 CSS 钉钉树形连线） */
  .flow-branch-wrap {
    display: flex;
    flex-direction: column;
    align-items: center;
  }

  .branch-box-inner {
    position: relative;
    display: flex;
    flex-direction: column;
    align-items: center;
    padding-top: 14px;
  }

  .add-branch-btn {
    position: relative;
    z-index: 4;
    height: 28px;
    padding: 0 14px;
    margin-bottom: -14px;
    border: 1px solid #d0e4ff;
    border-radius: 14px;
    background: #ffffff;
    color: #2080f0;
    font-size: 12px;
    font-weight: 500;
    cursor: pointer;
    box-shadow: 0 2px 6px rgba(32, 128, 240, 0.12);
    transition: all 0.15s ease;
  }

  .add-branch-btn:hover {
    background: #2080f0;
    color: #ffffff;
    border-color: #2080f0;
  }

  .branch-cols {
    display: flex;
    flex-direction: row;
    align-items: stretch;
    justify-content: center;
    border-top: 2px solid @line-color;
    border-bottom: 2px solid @line-color;
    position: relative;
  }

  .branch-col {
    position: relative;
    display: flex;
    flex-direction: column;
    align-items: center;
    padding: 0 26px;
    min-width: 288px;
  }

  .branch-col::before {
    content: '';
    position: absolute;
    top: 0;
    bottom: 0;
    left: 50%;
    width: 2px;
    transform: translateX(-50%);
    background: @line-color;
    z-index: 0;
  }

  .top-left-cover-line,
  .top-right-cover-line,
  .bottom-left-cover-line,
  .bottom-right-cover-line {
    display: none;
    position: absolute;
    height: 6px;
    width: 50%;
    background: @canvas-bg;
    z-index: 1;
  }

  .branch-col:first-child > .top-left-cover-line {
    display: block;
    top: -4px;
    left: -1px;
  }

  .branch-col:first-child > .bottom-left-cover-line {
    display: block;
    bottom: -4px;
    left: -1px;
  }

  .branch-col:last-child > .top-right-cover-line {
    display: block;
    top: -4px;
    right: -1px;
  }

  .branch-col:last-child > .bottom-right-cover-line {
    display: block;
    bottom: -4px;
    right: -1px;
  }

  .branch-top-line {
    position: relative;
    z-index: 2;
    height: 28px;
    display: flex;
    align-items: flex-end;
    justify-content: center;
  }

  .branch-top-line::after {
    content: '';
    width: 0;
    height: 0;
    border-left: 5px solid transparent;
    border-right: 5px solid transparent;
    border-top: 6px solid @line-color;
  }

  .cond-card {
    position: relative;
    z-index: 2;
    width: 236px;
    background: #ffffff;
    border: 1px solid #e4e7ed;
    border-radius: 8px;
    padding: 10px 12px 12px;
    box-shadow: 0 2px 8px rgba(15, 23, 42, 0.06);
    cursor: pointer;
    transition: all 0.15s ease;
  }

  .cond-card:hover {
    border-color: #63e2b7;
    box-shadow: 0 4px 12px rgba(24, 160, 88, 0.14);
  }

  .cond-card-readonly {
    cursor: default;
  }

  .cond-card-readonly:hover {
    border-color: #e4e7ed;
    box-shadow: 0 2px 8px rgba(15, 23, 42, 0.06);
  }

  .cond-card-active {
    border-color: #18a058;
    box-shadow: 0 0 0 3px rgba(24, 160, 88, 0.16);
  }

  .cond-card-matched,
  .branch-col-matched .cond-card {
    border: 2px solid #18a058;
    box-shadow: 0 0 0 3px rgba(24, 160, 88, 0.18);
    background: #f2fbf6;
  }

  .cond-card-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 6px;
    margin-bottom: 8px;
  }

  .cond-card-title {
    font-size: 13px;
    font-weight: 600;
    color: #18a058;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .cond-card-default {
    color: #576a95;
  }

  .cond-card-meta {
    display: flex;
    align-items: center;
    gap: 2px;
    flex: 0 0 auto;
  }

  .cond-priority {
    font-size: 11px;
    color: #8c8c8c;
  }

  .cond-card-body {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 6px;
    font-size: 12px;
    color: #4e5969;
  }

  .cond-card-text {
    flex: 1 1 auto;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .cond-card-placeholder {
    color: #d97706;
  }

  .branch-children {
    position: relative;
    z-index: 2;
    display: flex;
    flex-direction: column;
    align-items: center;
  }

  .branch-bottom-fill {
    flex: 1 1 auto;
    min-height: 16px;
  }

  .connector-after-branch {
    height: 62px;
  }

  .connector-after-branch.connector-readonly {
    height: 32px;
  }

  /* 弹出插入菜单 */
  .add-popover-menu {
    display: flex;
    flex-direction: column;
    gap: 4px;
    min-width: 132px;
  }

  .add-menu-item {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 6px 8px;
    border: none;
    border-radius: 6px;
    background: transparent;
    font-size: 13px;
    color: #1f2329;
    cursor: pointer;
    text-align: left;
  }

  .add-menu-item:hover {
    background: #f2f5fa;
  }

  .add-menu-danger {
    color: #d03050;
  }

  .add-menu-divider {
    height: 1px;
    background: #f0f2f5;
    margin: 2px 0;
  }

  .add-menu-dot {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 24px;
    height: 24px;
    border-radius: 50%;
    color: #ffffff;
    font-size: 12px;
  }

  .dot-approver {
    background: #d4710b;
  }

  .dot-cc {
    background: #2b7fff;
  }

  .dot-branch {
    background: #18a058;
  }

  .dot-danger {
    background: #d03050;
  }
</style>
