<template>
  <div class="feature-picker">
    <div class="feature-picker__panel feature-picker__panel--modules">
      <div class="feature-picker__headline">
        <span class="feature-picker__heading">业务模块一键授权</span>
        <span class="feature-picker__hint">
          勾选模块将一键选中整棵模块菜单子树，可在右侧菜单树中继续微调
        </span>
      </div>
      <n-space :size="8" wrap class="feature-picker__shortcuts">
        <n-button size="small" secondary :disabled="disabled" @click="handleSelectAll">
          全选模块
        </n-button>
        <n-button size="small" secondary :disabled="disabled" @click="handleSelectBaseOnly">
          仅基础能力
        </n-button>
        <n-button size="small" secondary :disabled="disabled" @click="handleClearAll">
          清空全部
        </n-button>
      </n-space>
      <div class="feature-picker__cards">
        <n-card
          v-for="card in cards"
          :key="card.key"
          size="small"
          :bordered="true"
          class="feature-card"
          :class="{ 'feature-card--active': cardProgress(card).state !== 'none' }"
        >
          <div class="feature-card__head">
            <div class="feature-card__title-wrap">
              <span class="feature-card__title" :title="card.label">{{ card.label }}</span>
              <n-tag v-if="card.version" size="tiny" :bordered="false" type="info">
                {{ card.version }}
              </n-tag>
              <n-tag v-if="card.globalDisabled" size="tiny" :bordered="false" type="warning">
                全局已停用
              </n-tag>
            </div>
            <n-checkbox
              :checked="cardProgress(card).state === 'all'"
              :indeterminate="cardProgress(card).state === 'partial'"
              :disabled="disabled || cardProgress(card).total === 0"
              @update:checked="(checked) => handleToggleCard(card, checked)"
            />
          </div>
          <div class="feature-card__brief" :title="card.brief">{{ card.brief }}</div>
          <div class="feature-card__progress">
            <n-progress
              type="line"
              :percentage="cardPercent(card)"
              :show-indicator="false"
              :height="6"
            />
            <span class="feature-card__count">
              已选 {{ cardProgress(card).selected }} / {{ cardProgress(card).total }} 项
            </span>
          </div>
        </n-card>
      </div>
    </div>

    <div class="feature-picker__panel feature-picker__panel--tree">
      <div class="feature-picker__headline">
        <span class="feature-picker__heading">细粒度菜单权限树</span>
        <span class="feature-picker__hint">
          与左侧模块卡片实时双向联动，可精确调整页面与按钮权限
        </span>
      </div>
      <div class="feature-picker__tree">
        <PermissionMenuTree
          :data="menuTree || []"
          :checkedKeys="checkedKeys || []"
          :disabled="disabled"
          fill-height
          @update:checkedKeys="handleTreeUpdate"
        />
      </div>
    </div>
  </div>
</template>

<script lang="ts" setup>
  import { computed } from 'vue';
  import PermissionMenuTree from '@/components/PermissionMenuTree/index.vue';
  import { buildPermissionTree } from '@/utils/permissionTree';
  import {
    clearSelection,
    filterGroupIdsByTree,
    getGroupProgress,
    selectAllGroups,
    selectBaseOnly,
    toggleGroupSelection,
  } from './featureAuth';
  import type { FeatureGroupProgress, FeatureModuleLike } from './featureAuth';

  interface PickerCard extends FeatureModuleLike {
    key: string;
    brief: string;
    menuIds: number[];
    globalDisabled?: boolean;
  }

  const props = withDefaults(
    defineProps<{
      checkedKeys?: number[];
      moduleGroups?: FeatureModuleLike[];
      baseMenuIds?: number[];
      menuTree?: any[];
      disabled?: boolean;
    }>(),
    {
      checkedKeys: () => [],
      moduleGroups: () => [],
      baseMenuIds: () => [],
      menuTree: () => [],
      disabled: false,
    },
  );

  const emit = defineEmits<{
    (e: 'update:checkedKeys', value: number[]): void;
    (e: 'change', value: number[]): void;
  }>();

  const permissionTree = computed(() => buildPermissionTree(props.menuTree || []));

  const cards = computed<PickerCard[]>(() => {
    const tree = permissionTree.value;
    const list: PickerCard[] = (props.moduleGroups || []).map((group) => ({
      ...group,
      key: group.name,
      brief: group.brief || '业务模块菜单与操作权限',
      menuIds: filterGroupIdsByTree(group.menuIds || [], tree),
      globalDisabled: group.enabled === false,
    }));
    list.push({
      key: '__base__',
      name: '__base__',
      label: '基础系统能力',
      brief: '租户基础系统菜单与操作权限（工作台 / 组织权限 / 系统设置 / 日志等）',
      enabled: true,
      menuIds: filterGroupIdsByTree(props.baseMenuIds || [], tree),
    });
    return list;
  });

  function emitKeys(keys: number[]) {
    const next = [...keys];
    emit('update:checkedKeys', next);
    emit('change', next);
  }

  function cardProgress(card: PickerCard): FeatureGroupProgress {
    return getGroupProgress(card.menuIds, props.checkedKeys, permissionTree.value);
  }

  function cardPercent(card: PickerCard): number {
    const progress = cardProgress(card);
    if (!progress.total) return 0;
    return Math.round((progress.selected / progress.total) * 100);
  }

  function handleToggleCard(card: PickerCard, checked: boolean) {
    if (props.disabled || cardProgress(card).total === 0) return;
    emitKeys(toggleGroupSelection(props.checkedKeys, card.menuIds, checked, permissionTree.value));
  }

  function handleTreeUpdate(keys: number[]) {
    if (props.disabled) return;
    emitKeys(keys);
  }

  function handleSelectAll() {
    if (props.disabled) return;
    emitKeys(selectAllGroups(props.moduleGroups, props.baseMenuIds, permissionTree.value));
  }

  function handleSelectBaseOnly() {
    if (props.disabled) return;
    emitKeys(selectBaseOnly(props.baseMenuIds, permissionTree.value));
  }

  function handleClearAll() {
    if (props.disabled) return;
    emitKeys(clearSelection());
  }
</script>

<style lang="less" scoped>
  .feature-picker {
    display: grid;
    grid-template-columns: 340px minmax(0, 1fr);
    gap: 16px;
    height: clamp(420px, 62vh, 620px);
    min-height: 0;

    &__panel {
      display: flex;
      flex-direction: column;
      gap: 10px;
      min-height: 0;
      padding: 12px;
      overflow: hidden;
      border: 1px solid var(--n-border-color, #efeff5);
      border-radius: 6px;
    }

    &__headline {
      display: flex;
      align-items: baseline;
      flex-wrap: wrap;
      gap: 4px 8px;
      flex: 0 0 auto;
    }

    &__heading {
      font-size: 14px;
      font-weight: 600;
      color: var(--n-text-color, #333);
    }

    &__hint {
      font-size: 12px;
      line-height: 18px;
      color: #8c8c8c;
    }

    &__shortcuts {
      flex: 0 0 auto;
      flex-wrap: wrap;
    }

    &__cards {
      display: flex;
      flex-direction: column;
      gap: 10px;
      flex: 1 1 0;
      min-height: 0;
      overflow: auto;
      padding-right: 2px;
    }

    &__tree {
      display: flex;
      flex-direction: column;
      flex: 1 1 0;
      min-height: 0;
    }
  }

  @media (max-width: 960px) {
    .feature-picker {
      grid-template-columns: minmax(0, 1fr);
      height: auto;

      &__panel--modules {
        max-height: 380px;
      }

      &__panel--tree {
        height: 480px;
      }
    }
  }

  .feature-card {
    flex: 0 0 auto;
    transition: border-color 0.15s ease, box-shadow 0.15s ease;

    &--active {
      border-color: #18a058;
      box-shadow: 0 0 0 1px rgba(24, 160, 88, 0.18);
    }

    :deep(.n-card__content) {
      padding: 10px 12px;
    }

    &__head {
      display: flex;
      align-items: flex-start;
      justify-content: space-between;
      gap: 8px;
    }

    &__title-wrap {
      display: flex;
      align-items: center;
      flex-wrap: wrap;
      gap: 4px 6px;
      min-width: 0;
    }

    &__title {
      font-size: 14px;
      font-weight: 600;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }

    &__brief {
      margin-top: 4px;
      min-height: 34px;
      font-size: 12px;
      line-height: 17px;
      color: #8c8c8c;
      display: -webkit-box;
      -webkit-line-clamp: 2;
      -webkit-box-orient: vertical;
      overflow: hidden;
    }

    &__progress {
      margin-top: 8px;
      display: flex;
      flex-direction: column;
      gap: 4px;
    }

    &__count {
      font-size: 12px;
      color: #666;
      text-align: right;
    }
  }
</style>
