<template>
  <div>
    <n-spin :show="loading" description="加载中...">
      <n-alert type="info" :bordered="false" style="margin-bottom: 12px">
        所属租户由登录身份在服务端确定，此处仅供查看。如需变更所属租户或套餐，请联系平台管理员。
      </n-alert>

      <n-empty v-if="loaded && info.isPlatform" description="当前为平台身份，无所属租户">
        <template #extra>
          <n-text depth="3" style="font-size: 12px">
            平台用户不属于任何租户，可跨租户管理数据。
          </n-text>
        </template>
      </n-empty>

      <n-descriptions
        v-else-if="loaded"
        label-placement="left"
        bordered
        :column="isMobile ? 1 : 2"
        size="small"
      >
        <n-descriptions-item label="租户名称">{{ info.name || '-' }}</n-descriptions-item>
        <n-descriptions-item label="租户编码">
          <n-text code>{{ info.code || '-' }}</n-text>
        </n-descriptions-item>
        <n-descriptions-item label="租户状态">
          <n-tag size="small" :type="isEnabled ? 'success' : 'error'">
            {{ dict.getLabel(TENANT_STATUS_DICT, info.status) || '未知' }}
          </n-tag>
        </n-descriptions-item>
        <n-descriptions-item label="到期时间">
          <n-tag size="small" :type="isExpired ? 'error' : 'default'">
            {{ expireText }}
          </n-tag>
        </n-descriptions-item>
        <n-descriptions-item label="套餐 ID">{{ info.packageId || '-' }}</n-descriptions-item>
        <n-descriptions-item label="绑定域名">{{ info.domain || '-' }}</n-descriptions-item>
        <n-descriptions-item label="开通时间">{{ info.createdAt || '-' }}</n-descriptions-item>
        <n-descriptions-item label="租户 ID">{{ info.id }}</n-descriptions-item>
      </n-descriptions>

      <n-alert v-if="isExpired" type="warning" :bordered="false" style="margin-top: 12px">
        租户已到期，部分功能可能不可用，请联系平台管理员续期。
      </n-alert>
    </n-spin>
  </div>
</template>

<script lang="ts" setup>
  /**
   * 个人中心 · 所属租户（只读）
   *
   * 对应后端 /tenant/info：无入参，租户身份一律由 contexts.GetTenantId 在服务端解析，
   * 因此不存在越权查询他人租户的可能。该接口已在 exceptAuth 白名单中，登录即可用。
   *
   * 刻意并入个人中心而非独立菜单页：菜单由后端下发，独立页需要新增菜单 SQL
   * 并给各租户角色授权，而本信息面向全体登录用户，并入个人中心可直接复用其可达性。
   */
  import { computed, onMounted, ref } from 'vue';
  import { useMessage } from 'naive-ui';
  import { Info } from '@/api/system/tenant';
  import { TENANT_STATUS_DICT, TenantStatusEnum } from '@/enums/tenantEnum';
  import { useProjectSettingStore } from '@/store/modules/projectSetting';
  import { useDictStore } from '@/store/modules/dict';

  const message = useMessage();
  const dict = useDictStore();
  const settingStore = useProjectSettingStore();

  const isMobile = computed(() => settingStore.isMobile);
  const loading = ref(false);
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

  async function loadInfo() {
    loading.value = true;
    try {
      info.value = (await Info()) || { isPlatform: false };
      loaded.value = true;
    } catch (err: any) {
      message.error(err?.message || '加载租户信息失败');
    } finally {
      loading.value = false;
    }
  }

  onMounted(() => {
    dict.loadOptions([TENANT_STATUS_DICT]);
    loadInfo();
  });
</script>