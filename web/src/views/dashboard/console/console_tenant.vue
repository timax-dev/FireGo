<script setup lang="ts">
  /**
   * 租户首页（deptType 四分流之一）
   *
   * 多租户：补充「本租户」只读卡片，让租户用户登录即可看到所属租户与到期状态。
   * 数据来自 /tenant/info（无入参，租户身份由后端上下文解析，不存在越权可能）。
   * 只读展示，不提供任何租户管理或切换入口。
   */
  import { computed, onMounted, ref } from 'vue';
  import { Info } from '@/api/system/tenant';
  import { TENANT_STATUS_DICT, TenantStatusEnum } from '@/enums/tenantEnum';
  import { useDictStore } from '@/store/modules/dict';

  const dict = useDictStore();
  const loaded = ref(false);
  const info = ref<any>({ isPlatform: false });

  const isEnabled = computed(() => Number(info.value.status) === TenantStatusEnum.Enabled);

  const isExpired = computed(() => {
    if (!info.value.expireAt) return false;
    return new Date(info.value.expireAt).getTime() < Date.now();
  });

  const expireText = computed(() => {
    if (!info.value.expireAt) return '长期有效';
    return isExpired.value ? `已到期（${info.value.expireAt}）` : info.value.expireAt;
  });

  onMounted(async () => {
    dict.loadOptions([TENANT_STATUS_DICT]);
    try {
      info.value = (await Info()) || { isPlatform: false };
      loaded.value = true;
    } catch {
      // 首页卡片属辅助信息，加载失败不打扰用户，保留原有欢迎内容即可
    }
  });
</script>

<template>
  <div>
    <div class="n-layout-page-header">
      <n-card :bordered="false" title="租户首页"> 这是租户的首页，如果需要，你可以定制TA </n-card>
    </div>

    <n-card
      v-if="loaded && !info.isPlatform"
      :bordered="false"
      title="本租户"
      size="small"
      style="margin-top: 12px"
    >
      <n-descriptions label-placement="left" :column="2" size="small">
        <n-descriptions-item label="租户名称">{{ info.name || '-' }}</n-descriptions-item>
        <n-descriptions-item label="租户编码">
          <n-text code>{{ info.code || '-' }}</n-text>
        </n-descriptions-item>
        <n-descriptions-item label="状态">
          <n-tag size="small" :type="isEnabled ? 'success' : 'error'">
            {{ dict.getLabel(TENANT_STATUS_DICT, info.status) || '未知' }}
          </n-tag>
        </n-descriptions-item>
        <n-descriptions-item label="到期时间">
          <n-tag size="small" :type="isExpired ? 'error' : 'default'">{{ expireText }}</n-tag>
        </n-descriptions-item>
      </n-descriptions>

      <n-alert v-if="isExpired" type="warning" :bordered="false" style="margin-top: 12px">
        租户已到期，部分功能可能不可用，请联系平台管理员续期。
      </n-alert>
      <n-text depth="3" style="font-size: 12px">
        更多信息见「个人中心 · 所属租户」。
      </n-text>
    </n-card>
  </div>
</template>

<style scoped lang="less"></style>