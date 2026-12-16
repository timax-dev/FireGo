<template>
  <div class="tree-canvas">
    <div class="tree-canvas-toolbar">
      <n-space>
        <n-button size="small" type="primary" @click="emit('addRoot', 'approver')">
          <template #icon><n-icon><PlusOutlined /></n-icon></template>
          添加审批节点
        </n-button>
        <n-button size="small" type="info" @click="emit('addRoot', 'cc')">添加抄送节点</n-button>
        <n-button size="small" type="warning" @click="emit('addRoot', 'conditionGroup')">添加条件分支</n-button>
      </n-space>
      <span class="tree-canvas-count">
        审批 {{ counts.approver }} · 抄送 {{ counts.cc }} · 分支 {{ counts.condition }}
      </span>
    </div>

    <div class="tree-start-card">
      <n-tag type="success" :bordered="false" size="small">发起人</n-tag>
      <span class="tree-start-label">流程起点</span>
    </div>

    <n-empty v-if="modelValue.length === 0" description="点击上方按钮添加审批节点/抄送节点/条件分支" />
    <div v-else class="tree-canvas-list">
      <TreeCanvasNode
        v-for="node in modelValue"
        :key="node.id"
        :node="node"
        :depth="1"
        :selected-id="selectedId"
        @select="(n) => emit('select', n)"
        @remove="(id) => emit('remove', id)"
        @add-after="(id, type) => emit('addAfter', id, type)"
        @add-branch="(id) => emit('addBranch', id)"
        @remove-branch="(gid, bkey) => emit('removeBranch', gid, bkey)"
        @add-branch-node="(gid, bkey, type) => emit('addBranchNode', gid, bkey, type)"
      />
    </div>
  </div>
</template>

<script lang="ts" setup>
  import { computed } from 'vue';
  import { PlusOutlined } from '@vicons/antd';
  import { countTreeNodes, type FlowTreeNode } from '../policy';
  import TreeCanvasNode from './TreeCanvasNode.vue';

  const props = defineProps<{
    modelValue: FlowTreeNode[];
    selectedId?: string;
  }>();

  const emit = defineEmits<{
    (e: 'update:modelValue', value: FlowTreeNode[]): void;
    (e: 'select', node: FlowTreeNode): void;
    (e: 'remove', id: string): void;
    (e: 'addRoot', type: string): void;
    (e: 'addAfter', id: string, type: string): void;
    (e: 'addBranch', id: string): void;
    (e: 'removeBranch', groupId: string, branchKey: string): void;
    (e: 'addBranchNode', groupId: string, branchKey: string, type: string): void;
  }>();

  const counts = computed(() => countTreeNodes(props.modelValue || []));
</script>

<style lang="less" scoped>
  .tree-canvas {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .tree-canvas-toolbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: 8px;
  }

  .tree-canvas-count {
    font-size: 12px;
    color: #8c8c8c;
  }

  .tree-start-card {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 8px 10px;
    border-radius: 6px;
    background: #f6ffed;
    border: 1px solid #b7eb8f;
  }

  .tree-start-label {
    font-size: 13px;
    color: #595959;
  }

  .tree-canvas-list {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
</style>
