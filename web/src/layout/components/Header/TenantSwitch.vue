<template>
  <div class="layout-header-trigger layout-header-trigger-min" v-if="visible">
    <n-popover trigger="click" placement="bottom" :width="330" @update:show="onShow">
      <template #trigger>
        <n-tooltip placement="bottom">
          <template #trigger>
            <div class="tenant-switch" :class="{ 'is-impersonating': userStore.isImpersonating }">
              <n-icon size="18">
                <SwapOutlined />
              </n-icon>
              <span class="tenant-switch-label">{{ triggerLabel }}</span>
            </div>
          </template>
          <span>{{
            userStore.isImpersonating ? '正在代管租户，点击可切换或退出' : '以平台身份代管某个租户'
          }}</span>
        </n-tooltip>
      </template>

      <div class="tenant-switch-panel">
        <div class="tenant-switch-title">代管租户</div>
        <n-select
          clearable
          filterable
          :loading="loading"
          :options="options"
          :placeholder="placeholder"
          @search="onSearch"
          @update:value="onSelect"
        />
        <div class="tenant-switch-tip">
          代管期间所有查询与导出限定为该租户数据，操作会被审计。仅可选择启用且未到期的租户。
          <template v-if="truncated">租户较多，当前仅列出前 200 个；输入关键字可搜索全部租户。</template>
        </div>
        <n-button
          v-if="userStore.isImpersonating"
          size="small"
          block
          type="warning"
          ghost
          @click="handleExit"
        >
          退出代管
        </n-button>
      </div>
    </n-popover>
  </div>
</template>

<script lang="ts" setup>
  /**
   * 顶部租户代管切换器（G-07，前端实施方案 §4.1）。
   *
   * 仅平台身份可见（平台视图或代管态）。租户用户看不到入口，且后端 ApplyViewTenant
   * 只认平台超管，前端可见性只是双保险。
   * 代管态下入口常驻并高亮，与业务页顶部的警示条互为提示，避免用户忘记自己正在代管。
   */
  import { computed, onMounted, ref } from 'vue';
  import { SwapOutlined } from '@vicons/antd';
  import { useUserStore } from '@/store/modules/user';
  import { List } from '@/api/system/tenant';
  import { TenantStatusEnum } from '@/enums/tenantEnum';
  import {
    confirmExitViewTenant,
    confirmSwitchViewTenant,
    ensureViewTenantName,
    viewTenantLabel,
  } from '@/utils/tenant/viewTenant';

  const userStore = useUserStore();

  const loading = ref(false);
  const options = ref<any[]>([]);
  // 后端 pageSize 上限 200；超出时明确提示，不静默截断。
  const truncated = ref(false);

  const visible = computed(() => userStore.isPlatformView || userStore.isImpersonating);

  const selected = computed(() =>
    userStore.isImpersonating ? userStore.getViewTenantId : null
  );

  const triggerLabel = computed(() =>
    userStore.isImpersonating ? `代管：${viewTenantLabel(userStore.getViewTenantId)}` : '代管租户'
  );

  // 到期租户不可代管（后端 checkTenantUsable 同样拒绝），此处先行过滤避免无谓失败。
  function isUsable(t: any): boolean {
    if (t.status !== TenantStatusEnum.Enabled) return false;
    if (!t.expireAt) return true;
    return new Date(t.expireAt).getTime() > Date.now();
  }

  // 打开面板即列出启用租户（不用 remote：naive-ui 远程模式在输入前不展开菜单，
  // 运维人员打开后看不到任何租户，必须先猜名字）。
  // 后端 pageSize 上限 200；超限时本地过滤会漏掉未加载的租户，
  // 故 truncated 时把关键字交给后端过滤，保证任意租户都可达。
  async function loadOptions(query?: string) {
    loading.value = true;
    try {
      const res: any = await List({
        page: 1,
        pageSize: 200,
        status: TenantStatusEnum.Enabled,
        ...(query ? { name: query } : {}),
      });
      // 仅在拉全量时重算超限标志：搜索结果的 totalCount 是过滤后的数量，
      // 用它重算会把 truncated 错误清掉，导致后续搜索不再走后端而漏租户。
      if (!query) truncated.value = (res?.totalCount || 0) > 200;
      const list = (res?.list || []).filter(isUsable);
      const opts = list.map((t: any) => ({
        label: `${t.name}（${t.code}）`,
        value: t.id,
        name: t.name,
      }));
      // 当前代管目标可能不在前 200 条内，补回以免选择框显示成裸 ID。
      const current = userStore.getViewTenantId;
      if (current > 0 && !opts.some((o) => o.value === current)) {
        opts.unshift({ label: viewTenantLabel(current), value: current, name: '' });
      }
      options.value = opts;
    } catch (e) {
      options.value = [];
    } finally {
      loading.value = false;
    }
  }

  function onShow(show: boolean) {
    if (show) loadOptions();
  }

  function onSearch(query: string) {
    // 未超限：已加载全量，交给 naive-ui 本地过滤，避免无谓请求。
    if (!truncated.value) return;
    loadOptions(query || undefined);
  }

  function onSelect(value: number | null) {
    if (value === null || value === undefined) {
      if (userStore.isImpersonating) confirmExitViewTenant();
      return;
    }
    const hit = options.value.find((o) => o.value === value);
    confirmSwitchViewTenant({ id: value, name: hit?.name });
  }

  function handleExit() {
    confirmExitViewTenant();
  }

  onMounted(() => {
    if (userStore.isImpersonating) ensureViewTenantName(userStore.getViewTenantId);
  });
</script>

<style lang="less" scoped>
  .tenant-switch {
    display: flex;
    align-items: center;
    gap: 6px;
    height: 64px;

    &.is-impersonating {
      color: #d03050;
      font-weight: 600;
    }

    &-label {
      max-width: 160px;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
      font-size: 13px;
    }
  }

  .tenant-switch-panel {
    padding: 4px 2px;
  }

  .tenant-switch-title {
    font-weight: 600;
    margin-bottom: 8px;
  }

  .tenant-switch-tip {
    margin: 8px 0;
    font-size: 12px;
    line-height: 1.6;
    opacity: 0.7;
  }
</style>