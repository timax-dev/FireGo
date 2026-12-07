<script setup lang="ts">
  /**
   * 租户概览统计卡（G-09，平台控制台）
   *
   * 数据来自 /tenant/stats（平台守卫 assertPlatform，非平台身份后端拒绝）。
   * 可见性由父组件 hasPermission(['/tenant/stats']) 门控：
   * 超管自动拥有全部权限；非超管平台角色需在「角色管理」勾选「租户统计」按钮；
   * 租户角色无该权限天然隐藏，即使绕过前端调用也被后端拒绝（纵深防御）。
   *
   * 口径：成员数=现存成员行；订单数=充值订单；存储=附件字节合计；
   * 汇总仅租户行（不含平台自身行），平台行单列供参照。
   */
  import { onMounted, ref } from 'vue';
  import { Stats } from '@/api/system/tenant';
  import { ReloadOutlined } from '@vicons/antd';
  import { TENANT_STATUS_DICT, TenantStatusEnum, PLATFORM_TENANT_ID } from '@/enums/tenantEnum';
  import { useDictStore } from '@/store/modules/dict';

  const dict = useDictStore();
  const loading = ref(false);
  const loaded = ref(false);
  const loadError = ref(false);
  const list = ref<any[]>([]);
  const summary = ref<any>({});

  function formatBytes(n: number): string {
    if (!n || n <= 0) return '0 B';
    const units = ['B', 'KB', 'MB', 'GB', 'TB'];
    let i = 0;
    let v = Number(n);
    while (v >= 1024 && i < units.length - 1) {
      v /= 1024;
      i++;
    }
    return `${i === 0 ? v : v.toFixed(2)} ${units[i]}`;
  }

  function expireText(row: any): string {
    if (row.tenantId === PLATFORM_TENANT_ID) return '—';
    if (!row.expireAt) return '不限期';
    return new Date(row.expireAt).getTime() < Date.now() ? '已到期' : row.expireAt;
  }

  function isExpired(row: any): boolean {
    return !!row.expireAt && new Date(row.expireAt).getTime() < Date.now();
  }

  async function load() {
    loading.value = true;
    loadError.value = false;
    try {
      const res: any = await Stats();
      list.value = res?.list || [];
      summary.value = res?.summary || {};
      loaded.value = true;
    } catch {
      loadError.value = true;
    } finally {
      loading.value = false;
    }
  }

  onMounted(() => {
    dict.loadOptions([TENANT_STATUS_DICT]);
    load();
  });
</script>

<template>
  <n-card :bordered="false" title="租户概览" size="small" class="mt-4">
    <template #header-extra>
      <n-button quaternary circle size="small" :loading="loading" @click="load">
        <template #icon>
          <n-icon><ReloadOutlined /></n-icon>
        </template>
      </n-button>
    </template>

    <n-skeleton v-if="loading && !loaded" text :repeat="3" />
    <n-alert v-else-if="loadError" type="warning" :bordered="false">
      租户统计加载失败，请点击右上角刷新重试。
    </n-alert>
    <template v-else-if="loaded">
      <!-- 汇总（仅租户口径，不含平台自身） -->
      <n-grid cols="2 s:3 m:5 l:5 xl:5" responsive="screen" :x-gap="12" :y-gap="8">
        <n-grid-item>
          <n-statistic label="租户数" :value="summary.tenantCount || 0">
            <template #suffix>
              <n-text depth="3" style="font-size: 12px">启用 {{ summary.enabledCount || 0 }}</n-text>
            </template>
          </n-statistic>
        </n-grid-item>
        <n-grid-item>
          <n-statistic label="成员总数" :value="summary.memberCount || 0" />
        </n-grid-item>
        <n-grid-item>
          <n-statistic label="订单总数" :value="summary.orderCount || 0" />
        </n-grid-item>
        <n-grid-item>
          <n-statistic label="附件总数" :value="summary.attachmentCount || 0" />
        </n-grid-item>
        <n-grid-item>
          <n-statistic label="存储总量">
            <template #default>{{ formatBytes(summary.storageSize || 0) }}</template>
          </n-statistic>
        </n-grid-item>
      </n-grid>

      <!-- 分租户明细（含平台自身行） -->
      <n-table :bordered="false" :single-line="false" size="small" style="margin-top: 12px">
        <thead>
          <tr>
            <th>租户</th>
            <th>状态</th>
            <th>到期时间</th>
            <th style="text-align: right">成员数</th>
            <th style="text-align: right">订单数</th>
            <th style="text-align: right">附件数</th>
            <th style="text-align: right">存储占用</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="row in list" :key="row.tenantId">
            <td>
              {{ row.tenantName }}
              <n-text code depth="3" style="font-size: 12px">{{ row.tenantCode }}</n-text>
            </td>
            <td>
              <n-tag v-if="row.tenantId === PLATFORM_TENANT_ID" size="small" type="info">平台</n-tag>
              <n-tag
                v-else
                size="small"
                :type="Number(row.status) === TenantStatusEnum.Enabled ? 'success' : 'error'"
              >
                {{ dict.getLabel(TENANT_STATUS_DICT, row.status) || '未知' }}
              </n-tag>
            </td>
            <td>
              <n-tag v-if="isExpired(row)" size="small" type="error">{{ expireText(row) }}</n-tag>
              <template v-else>{{ expireText(row) }}</template>
            </td>
            <td style="text-align: right">{{ row.memberCount }}</td>
            <td style="text-align: right">{{ row.orderCount }}</td>
            <td style="text-align: right">{{ row.attachmentCount }}</td>
            <td style="text-align: right">{{ formatBytes(row.storageSize) }}</td>
          </tr>
        </tbody>
      </n-table>
      <n-text depth="3" style="font-size: 12px">
        汇总仅统计租户（不含平台自身行）；成员数为现存账号，存储为附件字节合计。
      </n-text>
    </template>
  </n-card>
</template>

<style scoped lang="less"></style>