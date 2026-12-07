<template>
  <n-alert v-if="userStore.isImpersonating" type="warning" :bordered="false" class="tenant-bar">
    <div class="tenant-bar-body">
      <span class="tenant-bar-text">
        正在代管租户「<strong>{{ tenantName }}</strong
        >」（ID: {{ userStore.getViewTenantId }}）。 当前所有查询与导出均限定为该租户数据，操作会被审计。
      </span>
      <n-button size="tiny" type="warning" ghost @click="handleExit">退出代管</n-button>
    </div>
  </n-alert>
</template>

<script lang="ts" setup>
  /**
   * 代管常驻警示条（G-07，前端实施方案 §4.3）。
   *
   * 只要处于代管态就在每个业务页面顶部呈现，刷新后由持久化的 viewTenantId 恢复，
   * 防止用户误以为已退出代管而把租户数据当成平台全量数据。
   * 租户名称经 /tenant/view 读取：该接口是平台主数据接口，认真实身份（平台超管），
   * 代管态下依然可用；读取失败时退化为「#ID」，不影响警示条本身的呈现。
   */
  import { computed, watch } from 'vue';
  import { useUserStore } from '@/store/modules/user';
  import {
    confirmExitViewTenant,
    ensureViewTenantName,
    viewTenantLabel,
  } from '@/utils/tenant/viewTenant';

  const userStore = useUserStore();

  const tenantName = computed(() => viewTenantLabel(userStore.getViewTenantId));

  watch(
    () => userStore.getViewTenantId,
    (id) => {
      ensureViewTenantName(id);
    },
    { immediate: true }
  );

  function handleExit() {
    confirmExitViewTenant();
  }
</script>

<style lang="less" scoped>
  .tenant-bar {
    margin-bottom: 10px;

    &-body {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 12px;
      flex-wrap: wrap;
    }

    &-text {
      line-height: 1.6;
    }
  }
</style>