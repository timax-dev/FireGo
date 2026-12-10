<template>
  <div class="handoff-page">
    <n-card class="handoff-card" :bordered="false">
      <n-spin v-if="loading" size="large">
        <div class="handoff-loading">正在验证一次性票据并进入租户工作区…</div>
      </n-spin>
      <n-result v-else status="error" title="进入租户失败" :description="errorMessage">
        <template #footer>
          <n-button type="primary" @click="closeWindow">关闭窗口</n-button>
        </template>
      </n-result>
    </n-card>
  </div>
</template>

<script lang="ts" setup>
  import { onMounted, ref } from 'vue';
  import { useRoute, useRouter } from 'vue-router';
  import { useUserStore } from '@/store/modules/user';
  import { ResultEnum } from '@/enums/httpEnum';

  const route = useRoute();
  const router = useRouter();
  const userStore = useUserStore();
  const loading = ref(true);
  const errorMessage = ref('票据无效、已使用或已过期，请回到平台窗口重新进入。');
  const started = ref(false);

  onMounted(async () => {
    if (started.value) return;
    started.value = true;
    try {
      const rawTicket = route.query.ticket;
      const ticket = Array.isArray(rawTicket) ? rawTicket[0] : rawTicket;
      if (!ticket) throw new Error('缺少一次性跳转票据，请回到平台窗口重新进入。');
      const response = await userStore.HandoffLogin(ticket);
      if (response.code !== ResultEnum.SUCCESS) {
        throw new Error(response.message || '票据兑换失败，请重新进入。');
      }
      await userStore.GetInfo();
      await router.replace('/');
    } catch (error: any) {
      errorMessage.value = error?.message || error?.data?.message || errorMessage.value;
      loading.value = false;
    }
  });

  function closeWindow() {
    window.close();
  }
</script>

<style lang="less" scoped>
  .handoff-page {
    display: flex;
    align-items: center;
    justify-content: center;
    min-height: 100vh;
    padding: 24px;
    background: #f5f7f9;
  }

  .handoff-card {
    width: 100%;
    max-width: 560px;
  }

  .handoff-loading {
    padding: 48px 16px;
    text-align: center;
  }
</style>
