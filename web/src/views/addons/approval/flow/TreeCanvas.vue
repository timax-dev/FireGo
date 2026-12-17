<template>
  <div class="tree-canvas-shell" :class="{ 'tree-canvas-readonly': readonly }">
    <!-- 只读运行态图例 -->
    <div v-if="readonly" class="runtime-legend">
      <span class="legend-item legend-current">● 当前审批中</span>
      <span class="legend-item legend-completed">✓ 已通过</span>
      <span class="legend-item legend-rejected">✕ 已驳回</span>
      <span class="legend-item legend-pending">○ 未到达</span>
    </div>

    <!-- 右上角浮动缩放与统计工具条 -->
    <div class="canvas-float-bar">
      <span class="canvas-stat">
        审批 {{ counts.approver }} · 抄送 {{ counts.cc }} · 分支 {{ counts.condition }}
      </span>
      <n-divider vertical />
      <n-button size="tiny" quaternary :disabled="zoomIndex <= 0" @click="zoomIndex -= 1">
        <template #icon><n-icon><ZoomOutOutlined /></n-icon></template>
      </n-button>
      <span class="canvas-zoom-val">{{ zoomLevels[zoomIndex] }}%</span>
      <n-button size="tiny" quaternary :disabled="zoomIndex >= zoomLevels.length - 1" @click="zoomIndex += 1">
        <template #icon><n-icon><ZoomInOutlined /></n-icon></template>
      </n-button>
    </div>

    <!-- 居中树形流程图滚动视口 -->
    <div class="tree-canvas-viewport">
      <div class="tree-canvas-stage" :class="`zoom-${zoomLevels[zoomIndex]}`">
        <!-- 发起人起点卡片（对齐 GFlow p32-01） -->
        <div class="start-card" :class="{ 'start-card-readonly': readonly }" @click="!readonly && emit('clickStarter')">
          <div class="start-card-head">
            <n-icon class="start-icon"><UserOutlined /></n-icon>
            <span>发起人</span>
          </div>
          <div class="start-card-body">
            <span class="start-card-text">{{ starterText }}</span>
            <n-icon v-if="!readonly" class="start-chevron"><RightOutlined /></n-icon>
          </div>
        </div>

        <!-- 发起人下方连接线 + 蓝色 + 按钮（只读运行态保留连线，仅隐藏 + 按钮） -->
        <div class="root-connector" :class="{ 'connector-readonly': readonly }">
          <n-popover v-if="!readonly" trigger="click" placement="right" :show-arrow="true">
            <template #trigger>
              <button type="button" class="root-add-btn" title="添加审批/抄送/条件分支">
                <n-icon><PlusOutlined /></n-icon>
              </button>
            </template>
            <div class="add-popover-menu">
              <button type="button" class="add-menu-item" @click="emit('addRoot', 'approver')">
                <span class="add-menu-dot dot-approver"><n-icon><UserOutlined /></n-icon></span>
                <span>审批人</span>
              </button>
              <button type="button" class="add-menu-item" @click="emit('addRoot', 'cc')">
                <span class="add-menu-dot dot-cc"><n-icon><SendOutlined /></n-icon></span>
                <span>抄送人</span>
              </button>
              <button type="button" class="add-menu-item" @click="emit('addRoot', 'conditionGroup')">
                <span class="add-menu-dot dot-branch"><n-icon><BranchesOutlined /></n-icon></span>
                <span>条件分支</span>
              </button>
            </div>
          </n-popover>
        </div>

        <!-- 递归流程节点 -->
        <template v-if="modelValue.length > 0">
          <TreeCanvasNode
            v-for="node in modelValue"
            :key="node.id"
            :node="node"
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

        <!-- 终点结束卡片（对齐 GFlow p34-01） -->
        <div class="end-wrap">
          <div class="end-arrow"></div>
          <div class="end-card" :class="terminalState ? `end-card-${terminalState}` : ''">
            <div class="end-card-head">
              <span>结束</span>
              <span v-if="terminalBadgeText" class="end-card-badge">{{ terminalBadgeText }}</span>
            </div>
            <div class="end-card-body">{{ terminalBodyText }}</div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script lang="ts" setup>
  import { computed, ref } from 'vue';
  import {
    BranchesOutlined,
    PlusOutlined,
    RightOutlined,
    SendOutlined,
    UserOutlined,
    ZoomInOutlined,
    ZoomOutOutlined,
  } from '@vicons/antd';
  import {
    countTreeNodes,
    type ConditionBranch,
    type FlowTreeNode,
    type RuntimeNodeState,
  } from '../policy';
  import TreeCanvasNode from './TreeCanvasNode.vue';

  const props = defineProps<{
    modelValue: FlowTreeNode[];
    selectedId?: string;
    selectedBranchKey?: string;
    starterSummary?: string;
    users?: Array<Record<string, any>>;
    roles?: Array<Record<string, any>>;
    depts?: Array<Record<string, any>>;
    readonly?: boolean;
    nodeStates?: Record<string, RuntimeNodeState>;
    matchedBranchKeys?: string[];
    starterName?: string;
    startedAt?: string;
    instanceStatus?: string;
  }>();

  const emit = defineEmits<{
    (e: 'update:modelValue', value: FlowTreeNode[]): void;
    (e: 'clickStarter'): void;
    (e: 'select', node: FlowTreeNode): void;
    (e: 'remove', id: string): void;
    (e: 'addRoot', type: string): void;
    (e: 'addAfter', id: string, type: string): void;
    (e: 'addBranch', id: string): void;
    (e: 'removeBranch', groupId: string, branchKey: string): void;
    (e: 'selectBranch', groupId: string, branch: ConditionBranch): void;
    (e: 'addBranchNode', groupId: string, branchKey: string, type: string): void;
  }>();

  const zoomLevels = [75, 85, 100, 115, 125];
  const zoomIndex = ref(2);
  const counts = computed(() => countTreeNodes(props.modelValue || []));
  const starterText = computed(() => {
    if (props.readonly) {
      const name = props.starterName || '发起人';
      return props.startedAt ? `${name} · ${props.startedAt}` : name;
    }
    return props.starterSummary || '所有人可发起';
  });
  const terminalState = computed(() => {
    if (!props.readonly) return '';
    const instStatus = String(props.instanceStatus || '').trim().toLowerCase();
    if (instStatus) {
      if (instStatus === 'approved' || instStatus === 'completed') return 'completed';
      if (instStatus === 'rejected') return 'rejected';
      if (instStatus === 'canceled' || instStatus === 'cancelled' || instStatus === 'terminated') {
        return 'canceled';
      }
      if (instStatus === 'active' || instStatus === 'suspended' || instStatus === 'draft') {
        return '';
      }
    }
    const states = Object.values(props.nodeStates || {});
    if (states.some((s) => s && s.status === 'current')) return '';
    if (states.some((s) => s && s.status === 'rejected')) return 'rejected';
    if (states.some((s) => s && s.status === 'completed')) return 'completed';
    return '';
  });
  const terminalBadgeText = computed(() => {
    if (terminalState.value === 'completed') return '✓ 已通过';
    if (terminalState.value === 'rejected') return '✕ 已驳回';
    if (terminalState.value === 'canceled') return '⊘ 已终止';
    return '';
  });
  const terminalBodyText = computed(() => {
    if (terminalState.value === 'completed') return '流程已通过';
    if (terminalState.value === 'rejected') return '流程已驳回';
    if (terminalState.value === 'canceled') return '流程已终止/撤回';
    return '流程结束';
  });
</script>

<style lang="less" scoped>
  @line-color: #c4cbd5;

  .tree-canvas-shell {
    position: relative;
    width: 100%;
    height: 100%;
    min-height: 560px;
    background-color: #f4f6f9;
    background-image: radial-gradient(#d6dce5 1px, transparent 1px);
    background-size: 18px 18px;
    overflow: hidden;
  }

  .tree-canvas-shell.tree-canvas-readonly {
    min-height: 0;
    height: 100%;
    border-radius: 6px;
  }

  .tree-canvas-readonly .tree-canvas-viewport {
    padding-top: 56px;
  }

  .runtime-legend {
    position: absolute;
    top: 14px;
    left: 20px;
    z-index: 10;
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 12px;
    padding: 6px 12px;
    background: rgba(255, 255, 255, 0.94);
    border: 1px solid #e4e7ed;
    border-radius: 8px;
    box-shadow: 0 2px 8px rgba(15, 23, 42, 0.06);
    font-size: 12px;
    color: #4e5969;
  }

  .legend-item {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    white-space: nowrap;
  }

  .legend-current {
    color: #1668d9;
    font-weight: 600;
  }

  .legend-completed {
    color: #18a058;
  }

  .legend-rejected {
    color: #d03050;
  }

  .legend-pending {
    color: #8c8c8c;
  }

  .start-card-readonly {
    cursor: default;
  }

  .start-card-readonly:hover {
    border-color: #e4e7ed;
    box-shadow: 0 2px 8px rgba(15, 23, 42, 0.06);
  }

  .canvas-float-bar {
    position: absolute;
    top: 14px;
    right: 20px;
    z-index: 10;
    display: flex;
    align-items: center;
    gap: 4px;
    padding: 4px 10px;
    background: rgba(255, 255, 255, 0.94);
    border: 1px solid #e4e7ed;
    border-radius: 8px;
    box-shadow: 0 2px 8px rgba(15, 23, 42, 0.06);
  }

  .canvas-stat {
    font-size: 12px;
    color: #646a73;
  }

  .canvas-zoom-val {
    min-width: 38px;
    text-align: center;
    font-size: 12px;
    color: #333639;
  }

  .tree-canvas-viewport {
    width: 100%;
    height: 100%;
    overflow: auto;
    padding: 36px 48px 96px;
  }

  .tree-canvas-stage {
    display: inline-flex;
    flex-direction: column;
    align-items: center;
    min-width: 100%;
    transform-origin: top center;
    transition: transform 0.15s ease;
  }

  .zoom-75 {
    transform: scale(0.75);
  }

  .zoom-85 {
    transform: scale(0.85);
  }

  .zoom-100 {
    transform: scale(1);
  }

  .zoom-115 {
    transform: scale(1.15);
  }

  .zoom-125 {
    transform: scale(1.25);
  }

  .start-card {
    width: 240px;
    background: #ffffff;
    border-radius: 8px;
    border: 1px solid #e4e7ed;
    box-shadow: 0 2px 8px rgba(15, 23, 42, 0.06);
    overflow: hidden;
    cursor: pointer;
    transition: all 0.15s ease;
  }

  .start-card:hover {
    border-color: #91caff;
    box-shadow: 0 4px 12px rgba(15, 23, 42, 0.1);
  }

  .start-card-head {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 7px 12px;
    background: #576a95;
    color: #ffffff;
    font-size: 13px;
    font-weight: 600;
  }

  .start-icon {
    font-size: 14px;
  }

  .start-card-body {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 12px 14px;
    min-height: 46px;
    font-size: 13px;
    color: #1f2329;
  }

  .start-card-text {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .start-chevron {
    color: #a0a8b4;
    font-size: 12px;
    flex: 0 0 auto;
  }

  .root-connector {
    position: relative;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 240px;
    height: 62px;
  }

  .root-connector.connector-readonly {
    height: 32px;
  }

  .root-connector::before {
    content: '';
    position: absolute;
    top: 0;
    bottom: 0;
    left: 50%;
    width: 2px;
    transform: translateX(-50%);
    background: @line-color;
  }

  .root-add-btn {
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

  .root-add-btn:hover {
    transform: scale(1.12);
    background: #1668e3;
  }

  .end-wrap {
    display: flex;
    flex-direction: column;
    align-items: center;
  }

  .end-arrow {
    width: 0;
    height: 0;
    border-left: 5px solid transparent;
    border-right: 5px solid transparent;
    border-top: 6px solid @line-color;
  }

  .end-card {
    width: 240px;
    background: #ffffff;
    border-radius: 8px;
    border: 1px solid #e4e7ed;
    box-shadow: 0 2px 8px rgba(15, 23, 42, 0.05);
    overflow: hidden;
  }

  .end-card-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    padding: 6px 12px;
    background: #576a95;
    color: #ffffff;
    font-size: 13px;
    font-weight: 600;
  }

  .end-card-badge {
    font-size: 12px;
    font-weight: 600;
  }

  .end-card-completed .end-card-head {
    background: linear-gradient(90deg, #0f8a4a 0%, #18a058 100%);
  }

  .end-card-rejected .end-card-head {
    background: linear-gradient(90deg, #c92a45 0%, #e8455f 100%);
  }

  .end-card-canceled .end-card-head {
    background: linear-gradient(90deg, #64748b 0%, #94a3b8 100%);
  }

  .end-card-body {
    padding: 12px 14px;
    font-size: 13px;
    color: #646a73;
  }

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
</style>
