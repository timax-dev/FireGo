<template>
  <div class="perm-tree" :class="{ 'perm-tree--fill': fillHeight }">
    <div class="perm-tree__toolbar">
      <n-input
        v-model:value="keyword"
        clearable
        size="small"
        placeholder="搜索菜单标题、路由地址、按钮标题或权限路径"
        class="perm-tree__search"
      >
        <template #suffix>
          <n-icon size="16">
            <Search />
          </n-icon>
        </template>
      </n-input>
      <n-space :size="8" align="center" class="perm-tree__actions">
        <n-button size="small" secondary @click="expandAll">全部展开</n-button>
        <n-button size="small" secondary @click="collapseAll">全部收起</n-button>
        <n-button size="small" secondary :disabled="disabled" @click="selectAll">全选</n-button>
        <n-button size="small" secondary :disabled="disabled" @click="clearAll">清空</n-button>
        <n-tag size="small" :bordered="false" type="info">
          已选 {{ stats.menus }} 个菜单 / {{ stats.actions }} 项操作权限
        </n-tag>
      </n-space>
    </div>

    <div class="perm-tree__body">
      <n-empty v-if="!visibleRows.length" description="没有匹配的菜单" class="perm-tree__empty" />
      <div
        v-for="row in visibleRows"
        :key="row.node.id"
        class="menu-row"
        :class="'menu-row--depth-' + Math.min(row.depth, 8)"
      >
        <div class="menu-row__main">
          <span
            class="menu-row__arrow"
            :class="{
              'menu-row__arrow--open': row.expanded,
              'menu-row__arrow--hidden': !row.hasChildren,
            }"
            @click="toggleExpand(row.node.id, row.hasChildren)"
          >
            <n-icon size="14">
              <ChevronForward />
            </n-icon>
          </span>
          <n-checkbox
            :checked="row.check.checked"
            :indeterminate="row.check.indeterminate"
            :disabled="disabled"
            @update:checked="(checked) => onToggleNode(row.node.id, checked)"
          >
            <span class="menu-row__title">{{ row.node.title }}</span>
            <span v-if="row.node.type === 1" class="menu-row__kind">目录</span>
          </n-checkbox>
        </div>

        <div v-if="row.node.actions.length" class="menu-row__actions">
          <n-tooltip
            v-for="action in row.node.actions"
            :key="action.id"
            placement="top"
            :disabled="!action.permissions"
          >
            <template #trigger>
              <n-checkbox
                :checked="selectedSet.has(action.id)"
                :disabled="disabled"
                @update:checked="(checked) => onToggleAction(action.id, checked)"
              >
                {{ action.title }}
              </n-checkbox>
            </template>
            <span>{{ action.permissions }}</span>
          </n-tooltip>
        </div>
      </div>
    </div>
  </div>
</template>

<script lang="ts" setup>
  import { computed, ref, watch } from 'vue';
  import { ChevronForward, Search } from '@vicons/ionicons5';
  import {
    buildPermissionTree,
    filterPermissionMenuTree,
    getAllExpandableKeys,
    getNodeCheckState,
    getSearchExpandedKeys,
    getSelectionStats,
    normalizeCheckedKeys,
    selectAllKeys,
    toggleActionSelection,
    toggleNodeSelection,
  } from '@/utils/permissionTree';
  import type { PermissionMenuNode } from '@/utils/permissionTree';

  const props = defineProps<{
    // 后端菜单树（/role/grantableMenus 等返回的 list）
    data?: any[];
    // 已选菜单/权限 ID 集合（v-model:checkedKeys）
    checkedKeys?: number[];
    disabled?: boolean;
    // 在全高抽屉内自适应撑满剩余高度（工具栏吸顶、仅树体内部滚动）
    fillHeight?: boolean;
  }>();

  const emit = defineEmits<{
    (e: 'update:checkedKeys', value: number[]): void;
    (e: 'change', value: number[]): void;
  }>();

  interface FlatRow {
    node: PermissionMenuNode;
    depth: number;
    hasChildren: boolean;
    expanded: boolean;
    check: { checked: boolean; indeterminate: boolean };
  }

  const keyword = ref('');
  const expandedKeys = ref<number[]>([]);
  let expandedInitialized = false;

  const nodes = computed(() => buildPermissionTree(props.data || []));
  const normalizedKeys = computed(() => normalizeCheckedKeys(nodes.value, props.checkedKeys || []));
  const selectedSet = computed(() => new Set(normalizedKeys.value));
  const filteredNodes = computed(() => filterPermissionMenuTree(nodes.value, keyword.value));
  const stats = computed(() => getSelectionStats(nodes.value, normalizedKeys.value));

  watch(
    nodes,
    (value) => {
      if (!expandedInitialized && value.length) {
        expandedInitialized = true;
        expandedKeys.value = getAllExpandableKeys(value);
      }
    },
    { immediate: true },
  );

  watch(keyword, (value) => {
    if (value && value.trim()) {
      expandedKeys.value = getSearchExpandedKeys(nodes.value, value);
    }
  });

  const visibleRows = computed<FlatRow[]>(() => {
    const expanded = new Set(expandedKeys.value);
    const rows: FlatRow[] = [];
    const walk = (list: PermissionMenuNode[], depth: number) => {
      for (const node of list) {
        const hasChildren = node.children.length > 0;
        const isExpanded = hasChildren && expanded.has(node.id);
        rows.push({
          node,
          depth,
          hasChildren,
          expanded: isExpanded,
          check: getNodeCheckState(node, normalizedKeys.value),
        });
        if (isExpanded) {
          walk(node.children, depth + 1);
        }
      }
    };
    walk(filteredNodes.value, 0);
    return rows;
  });

  function emitKeys(keys: number[]) {
    emit('update:checkedKeys', keys);
    emit('change', keys);
  }

  function onToggleNode(id: number, checked: boolean) {
    if (props.disabled) return;
    emitKeys(toggleNodeSelection(nodes.value, normalizedKeys.value, id, checked));
  }

  function onToggleAction(id: number, checked: boolean) {
    if (props.disabled) return;
    emitKeys(toggleActionSelection(nodes.value, normalizedKeys.value, id, checked));
  }

  function expandAll() {
    expandedKeys.value = getAllExpandableKeys(nodes.value);
  }

  function collapseAll() {
    expandedKeys.value = [];
  }

  function selectAll() {
    if (props.disabled) return;
    emitKeys(selectAllKeys(nodes.value));
  }

  function clearAll() {
    if (props.disabled) return;
    emitKeys([]);
  }

  function toggleExpand(id: number, hasChildren: boolean) {
    if (!hasChildren) return;
    const set = new Set(expandedKeys.value);
    if (set.has(id)) {
      set.delete(id);
    } else {
      set.add(id);
    }
    expandedKeys.value = Array.from(set);
  }
</script>

<style lang="less" scoped>
  .perm-tree {
    display: flex;
    flex-direction: column;
    gap: 8px;

    &__toolbar {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      gap: 8px;
    }

    &__search {
      width: 280px;
      max-width: 100%;
    }

    &__actions {
      flex: 1 1 auto;
    }

    &--fill {
      height: 100%;
      min-height: 0;
      flex: 1 1 0;

      .perm-tree__toolbar {
        flex: 0 0 auto;
      }

      .perm-tree__body {
        flex: 1 1 0;
        min-height: 0;
        max-height: none;
      }
    }

    &__body {
      border: 1px solid var(--n-border-color, #efeff5);
      border-radius: 4px;
      padding: 4px 0;
      overflow: auto;
      max-height: 56vh;
    }

    &__empty {
      padding: 32px 0;
    }
  }

  .menu-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    min-height: 32px;
    padding: 2px 10px 2px 4px;
    border-bottom: 1px solid rgba(128, 128, 128, 0.12);

    &:last-child {
      border-bottom: none;
    }

    &--depth-0 { padding-left: 4px; }
    &--depth-1 { padding-left: 24px; }
    &--depth-2 { padding-left: 44px; }
    &--depth-3 { padding-left: 64px; }
    &--depth-4 { padding-left: 84px; }
    &--depth-5 { padding-left: 104px; }
    &--depth-6 { padding-left: 124px; }
    &--depth-7 { padding-left: 144px; }
    &--depth-8 { padding-left: 164px; }

    &__main {
      display: flex;
      align-items: center;
      flex: 0 0 auto;
      min-width: 0;
      gap: 4px;
    }

    &__arrow {
      display: inline-flex;
      align-items: center;
      justify-content: center;
      width: 18px;
      height: 18px;
      cursor: pointer;
      color: #888;
      transition: transform 0.15s ease;

      &--open {
        transform: rotate(90deg);
      }

      &--hidden {
        visibility: hidden;
        cursor: default;
      }
    }

    &__title {
      margin-left: 2px;
    }

    &__kind {
      margin-left: 6px;
      font-size: 12px;
      color: #999;
    }

    &__actions {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      justify-content: flex-end;
      gap: 4px 14px;
      flex: 1 1 auto;
    }
  }
</style>
