<template>
  <!-- 我的租户切换器（P5-03）：账号拥有多个成员关系时可见，与平台代管分开 -->
  <div class="layout-header-trigger layout-header-trigger-min" v-if="visible">
    <n-popover trigger="click" placement="bottom" :width="330" @update:show="onShow">
      <template #trigger>
        <n-tooltip placement="bottom">
          <template #trigger>
            <div class="tenant-switch">
              <n-icon size="18">
                <SwapOutlined />
              </n-icon>
              <span class="tenant-switch-label">{{ currentLabel }}</span>
            </div>
          </template>
          <span>切换我的租户（真实身份切换，重新签发登录凭证）</span>
        </n-tooltip>
      </template>

      <div class="tenant-switch-panel">
        <div class="tenant-switch-title">我的租户</div>
        <n-list hoverable clickable v-if="list.length">
          <n-list-item
            v-for="t in list"
            :key="t.memberId"
            @click="handleSwitch(t)"
            :class="{ 'is-current': t.memberId === currentMemberId }"
          >
            <n-thing :title="t.tenantName || '平台'">
              <template #description>
                <n-space size="small">
                  <n-tag size="small" :type="t.isPlatform ? 'warning' : 'primary'">
                    {{ t.isPlatform ? '平台' : t.tenantCode }}
                  </n-tag>
                  <span>{{ t.deptName }} / {{ t.roleName }}</span>
                </n-space>
              </template>
            </n-thing>
          </n-list-item>
        </n-list>
        <div class="tenant-switch-tip">
          切换会重新签发登录凭证并整页刷新；旧凭证立即失效。与「代管租户」不同，切换后你以该租户的真实身份操作。
        </div>
      </div>
    </n-popover>
  </div>
</template>

<script lang="ts" setup>
  /**
   * 我的租户切换器（P5-03）。
   *
   * 与平台代管（TenantSwitch）区分：此组件切换的是账号「自己的成员关系」，
   * 会重新签发 Token 并整页刷新，真实身份变为目标租户；仅当账号拥有多个成员关系时显示。
   */
  import { computed, onMounted, ref } from 'vue';
  import { SwapOutlined } from '@vicons/antd';
  import { useMessage } from 'naive-ui';
  import { useUserStore } from '@/store/modules/user';
  import { myTenants } from '@/api/system/user';

  const userStore = useUserStore();
  const message = useMessage();
  const list = ref<any[]>([]);
  const loaded = ref(false);

  const currentMemberId = computed(() => (userStore.userInfo as any)?.id || 0);
  const visible = computed(() => list.value.length > 1);
  const currentLabel = computed(() => {
    const cur = list.value.find((t) => t.memberId === currentMemberId.value);
    return cur ? cur.tenantName || '平台' : '我的租户';
  });

  async function load() {
    if (loaded.value) return;
    try {
      const res: any = await myTenants();
      list.value = res || [];
      loaded.value = true;
    } catch (e) {
      // 静默：无账号维度或多成员时接口返回空
    }
  }

  function onShow(show: boolean) {
    if (show) load();
  }

  async function handleSwitch(t: any) {
    if (t.memberId === currentMemberId.value) return;
    try {
      const res: any = await userStore.switchTenant(t.memberId);
      if (res && res.switchStatus === 'switched' && res.token) {
        message.success('已切换租户，正在刷新...');
        // 换 Token 后整页刷新，清空字典/配置/标签页缓存
        setTimeout(() => window.location.reload(), 300);
      } else {
        message.error('切换失败，请重新登录');
        setTimeout(() => window.location.reload(), 500);
      }
    } catch (e) {
      message.error('切换失败，请重新登录');
    }
  }

  onMounted(load);
</script>

<style scoped>
  .tenant-switch {
    display: flex;
    align-items: center;
    gap: 6px;
    cursor: pointer;
    padding: 0 8px;
  }
  .tenant-switch-label {
    max-width: 120px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .tenant-switch-panel {
    padding: 4px 0;
  }
  .tenant-switch-title {
    font-weight: 600;
    margin-bottom: 8px;
  }
  .tenant-switch-tip {
    margin-top: 8px;
    font-size: 12px;
    color: #999;
  }
  .is-current {
    background: rgba(24, 144, 255, 0.08);
  }
</style>
