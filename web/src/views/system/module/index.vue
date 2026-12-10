<template>
  <div>
    <div class="n-layout-page-header">
      <n-card :bordered="false" title="模块中心">
        盘点系统已编译模块，查看套餐覆盖与活跃租户数，并控制 HTTP、WebSocket
        与后台任务的运行期启停。
      </n-card>
    </div>

    <n-grid cols="1 s:2 m:4" responsive="screen" :x-gap="16" :y-gap="16" class="module-summary">
      <n-gi>
        <n-card :bordered="false">
          <n-statistic label="总模块数" :value="summary.total" />
        </n-card>
      </n-gi>
      <n-gi>
        <n-card :bordered="false">
          <n-statistic label="运行中" :value="summary.running" />
        </n-card>
      </n-gi>
      <n-gi>
        <n-card :bordered="false">
          <n-statistic label="租户业务模块" :value="summary.tenant" />
        </n-card>
      </n-gi>
      <n-gi>
        <n-card :bordered="false">
          <n-statistic label="平台扩展" :value="summary.platform" />
        </n-card>
      </n-gi>
    </n-grid>

    <n-card :bordered="false" class="proCard">
      <BasicForm
        ref="searchFormRef"
        @register="register"
        @submit="reloadTable"
        @reset="reloadTable"
        @keyup.enter="reloadTable"
      />
      <BasicTable
        ref="actionRef"
        :columns="columns"
        :request="loadDataTable"
        :row-key="(row) => row.name"
        :scroll-x="1490"
      />
    </n-card>
  </div>
</template>

<script lang="ts" setup>
  import { computed, onMounted, ref } from 'vue';
  import { useDialog, useMessage } from 'naive-ui';
  import { useRouter } from 'vue-router';
  import { BasicTable } from '@/components/Table';
  import { BasicForm, useForm } from '@/components/Form/index';
  import { usePermission } from '@/hooks/web/usePermission';
  import { List, Status } from '@/api/system/module';
  import { createColumns, loadOptions, ModuleItem, schemas } from './model';

  const dialog = useDialog();
  const message = useMessage();
  const router = useRouter();
  const { hasPermission } = usePermission();
  const actionRef = ref();
  const searchFormRef = ref<any>({});
  const summaryRows = ref<ModuleItem[]>([]);
  const summaryTotal = ref(0);

  const columns = createColumns({
    canStatus: () => hasPermission(['/addons/status']),
    onStatus: handleStatus,
    onPackage: () => router.push({ name: '/package' }),
  });

  const summary = computed(() => ({
    total: summaryTotal.value,
    running: summaryRows.value.filter((row) => row.enabled).length,
    tenant: summaryRows.value.filter((row) => row.scope === 'tenant').length,
    platform: summaryRows.value.filter((row) => row.scope === 'platform').length,
  }));

  const [register] = useForm({
    gridProps: { cols: '1 s:1 m:2 l:4 xl:4 2xl:4' },
    labelWidth: 72,
    schemas,
  });

  const loadDataTable = async (params) => {
    return await List({ ...searchFormRef.value?.formModel, ...params });
  };

  async function loadSummary() {
    const res = await List({ page: 1, pageSize: 200 });
    summaryRows.value = res?.list ?? [];
    summaryTotal.value = res?.totalCount ?? summaryRows.value.length;
  }

  function reloadTable() {
    actionRef.value?.reload();
    loadSummary();
  }

  function handleStatus(row: ModuleItem, enabled: boolean) {
    const action = enabled ? '启用' : '停用';
    dialog.warning({
      title: `${action}模块`,
      content: `确定要${action}模块「${row.label}」吗？运行状态将立即生效，无需重启。`,
      positiveText: `确定${action}`,
      negativeText: '取消',
      onPositiveClick: async () => {
        row.statusLoading = true;
        try {
          await Status({ name: row.name, status: enabled ? 1 : 3 });
          message.success(`模块已${action}`);
          reloadTable();
        } finally {
          row.statusLoading = false;
        }
      },
    });
  }

  onMounted(() => {
    loadOptions();
    loadSummary();
  });
</script>

<style lang="less" scoped>
  .module-summary {
    margin-bottom: 16px;
  }

  :deep(.module-name) {
    display: flex;
    flex-direction: column;
    gap: 4px;

    .module-name__label {
      font-weight: 600;
    }

    .module-name__code {
      font-size: 12px;
      opacity: 0.65;
    }
  }

  :deep(.module-tags) {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
  }

  :deep(.module-tag--clickable) {
    cursor: pointer;
  }
</style>
