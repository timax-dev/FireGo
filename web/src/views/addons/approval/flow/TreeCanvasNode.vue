<template>
  <div class="tree-node">
    <div
      class="tree-node-card"
      :class="{ 'tree-node-active': selectedId === node.id }"
      @click="emit('select', node)"
    >
      <div class="tree-node-head">
        <n-tag size="small" :type="nodeTypeTag" :bordered="false">{{ nodeTypeLabel }}</n-tag>
        <span class="tree-node-name">{{ node.name || node.id }}</span>
        <n-space v-if="depth > 0 && node.type !== 'start'" size="small">
          <n-button v-if="node.type !== 'conditionGroup'" size="tiny" quaternary @click.stop="emit('addAfter', node.id, 'approver')">
            +审批
          </n-button>
          <n-button v-if="node.type !== 'conditionGroup'" size="tiny" quaternary @click.stop="emit('addAfter', node.id, 'cc')">
            +抄送
          </n-button>
          <n-button v-if="node.type !== 'conditionGroup'" size="tiny" quaternary @click.stop="emit('addAfter', node.id, 'conditionGroup')">
            +分支
          </n-button>
          <n-button v-if="node.type === 'conditionGroup'" size="tiny" quaternary @click.stop="emit('addBranch', node.id)">
            +分支项
          </n-button>
          <n-button size="tiny" quaternary type="error" @click.stop="emit('remove', node.id)">
            删除
          </n-button>
        </n-space>
      </div>
      <div class="tree-node-summary">{{ summary }}</div>
    </div>

    <div v-if="node.nodes && node.nodes.length > 0" class="tree-node-children">
      <TreeCanvasNode
        v-for="child in node.nodes"
        :key="child.id"
        :node="child"
        :depth="depth + 1"
        :selected-id="selectedId"
        @select="(n) => emit('select', n)"
        @remove="(id) => emit('remove', id)"
        @add-after="(id, type) => emit('addAfter', id, type)"
        @add-branch="(id) => emit('addBranch', id)"
        @remove-branch="(gid, bkey) => emit('removeBranch', gid, bkey)"
        @add-branch-node="(gid, bkey, type) => emit('addBranchNode', gid, bkey, type)"
      />
    </div>

    <div v-if="node.branches && node.branches.length > 0" class="tree-node-branches">
      <div v-for="branch in node.branches" :key="branch.key" class="tree-branch">
        <div class="tree-branch-head">
          <n-input
            v-model:value="branch.name"
            size="small"
            placeholder="分支名称"
            class="tree-branch-name"
            @click.stop
          />
          <n-tag v-if="branch.isDefault" size="small" type="info" :bordered="false">默认分支</n-tag>
          <n-input
            v-if="!branch.isDefault"
            v-model:value="branch.expression"
            size="small"
            placeholder="条件表达式，如 msg.amount < 1000"
            class="tree-branch-expr"
            @click.stop
          />
          <n-space size="small">
            <n-button size="tiny" quaternary @click.stop="emit('addBranchNode', node.id, branch.key, 'approver')">
              +审批
            </n-button>
            <n-button size="tiny" quaternary @click.stop="emit('addBranchNode', node.id, branch.key, 'cc')">
              +抄送
            </n-button>
            <n-button size="tiny" quaternary @click.stop="emit('addBranchNode', node.id, branch.key, 'conditionGroup')">
              +分支
            </n-button>
            <n-button
              v-if="!branch.isDefault && nonDefaultBranchCount > 1"
              size="tiny"
              quaternary
              type="error"
              @click.stop="emit('removeBranch', node.id, branch.key)"
            >
              删分支
            </n-button>
          </n-space>
        </div>
        <div v-if="branch.nodes && branch.nodes.length > 0" class="tree-node-children">
          <TreeCanvasNode
            v-for="child in branch.nodes"
            :key="child.id"
            :node="child"
            :depth="depth + 2"
            :selected-id="selectedId"
            @select="(n) => emit('select', n)"
            @remove="(id) => emit('remove', id)"
            @add-after="(id, type) => emit('addAfter', id, type)"
            @add-branch="(id) => emit('addBranch', id)"
            @remove-branch="(gid, bkey) => emit('removeBranch', gid, bkey)"
            @add-branch-node="(gid, bkey, type) => emit('addBranchNode', gid, bkey, type)"
          />
        </div>
        <n-empty v-else size="small" description="该分支暂无节点" />
      </div>
    </div>
  </div>
</template>

<script lang="ts" setup>
  import { computed } from 'vue';
  import type { FlowTreeNode } from '../policy';

  defineOptions({ name: 'TreeCanvasNode' });

  const props = defineProps<{
    node: FlowTreeNode;
    selectedId?: string;
    depth: number;
  }>();

  const emit = defineEmits<{
    (e: 'select', node: FlowTreeNode): void;
    (e: 'remove', id: string): void;
    (e: 'addAfter', id: string, type: string): void;
    (e: 'addBranch', id: string): void;
    (e: 'removeBranch', groupId: string, branchKey: string): void;
    (e: 'addBranchNode', groupId: string, branchKey: string, type: string): void;
  }>();

  const nonDefaultBranchCount = computed(
    () => (props.node.branches || []).filter((b) => !b.isDefault).length
  );

  const nodeTypeTag = computed(() => {
    if (props.node.type === 'start') return 'success';
    if (props.node.type === 'cc') return 'info';
    if (props.node.type === 'conditionGroup') return 'warning';
    return 'primary';
  });
  const nodeTypeLabel = computed(() => {
    if (props.node.type === 'start') return '发起人';
    if (props.node.type === 'cc') return '抄送';
    if (props.node.type === 'conditionGroup') return '条件分支';
    return '审批';
  });
  const summary = computed(() => {
    if (props.node.type === 'approver') {
      const a = props.node.approver || { type: 'user' };
      const mode = a.approveMode || 'single';
      if (a.type === 'user') return `指定成员(${(a.userIds || []).join('、') || '-'}) · ${mode}`;
      if (a.type === 'role') return `指定角色(${(a.roleIds || []).join('、') || '-'}) · ${mode}`;
      if (a.type === 'dept') return `指定部门(${(a.deptIds || []).join('、') || '-'}) · ${mode}`;
      if (a.type === 'manager' || a.type === 'multiLevelManager') return `${a.type === 'manager' ? '直接主管' : '多级主管'}(${a.levels || 1}级) · ${mode}`;
      if (a.type === 'initiatorSelect') return `发起人自选 · ${mode}`;
      if (a.type === 'initiatorSelf') return `发起人自己 · ${mode}`;
      return `${a.type} · ${mode}`;
    }
    if (props.node.type === 'cc') {
      return `抄送成员：${(props.node.cc?.userIds || []).join('、') || '-'}`;
    }
    if (props.node.type === 'conditionGroup') {
      return `共 ${(props.node.branches || []).length} 个分支`;
    }
    return '';
  });
</script>

<style lang="less" scoped>
  .tree-node {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .tree-node-card {
    padding: 8px 10px;
    border: 1px solid #d9d9d9;
    border-radius: 6px;
    background: #fff;
    cursor: pointer;
    transition: border-color 0.15s;
  }

  .tree-node-card:hover {
    border-color: #91d5ff;
  }

  .tree-node-active {
    border-color: #2d8cf0;
    box-shadow: 0 0 0 2px rgba(45, 140, 240, 0.12);
  }

  .tree-node-head {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .tree-node-name {
    flex: 1 1 auto;
    min-width: 0;
    font-size: 14px;
    font-weight: 600;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .tree-node-summary {
    margin-top: 4px;
    font-size: 12px;
    color: #8c8c8c;
  }

  .tree-node-children {
    margin-left: 18px;
    padding-left: 14px;
    border-left: 2px solid #e6f7ff;
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .tree-node-branches {
    margin-left: 18px;
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .tree-branch {
    padding: 8px;
    border: 1px dashed #d9d9d9;
    border-radius: 6px;
    background: #fafafa;
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .tree-branch-head {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 6px;
  }

  .tree-branch-name {
    width: 130px;
  }

  .tree-branch-expr {
    flex: 1 1 180px;
    min-width: 160px;
  }
</style>
