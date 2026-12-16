<template>
  <div>
    <n-drawer :show="show" :width="dialogWidth" placement="right" @update:show="(v) => emit('update:show', v)">
      <n-drawer-content :title="`流程版本历史${flowKey ? '：' + flowKey : ''}`" closable :native-scrollbar="false">
        <n-spin :show="loading" description="请稍候...">
          <n-empty v-if="versions.length === 0" description="暂无历史版本" />
          <div v-else class="version-list">
            <div v-for="item in versions" :key="item.id" class="version-item">
              <div class="version-head">
                <span class="version-no">v{{ item.version }}</span>
                <span class="version-name">{{ item.name || '-' }}</span>
                <n-tag
                  size="small"
                  :type="item.status === 'active' ? 'success' : item.status === 'draft' ? 'info' : 'default'"
                  :bordered="false"
                >
                  {{ item.status === 'active' ? '生效中' : item.status === 'draft' ? '草稿' : '已停用' }}
                </n-tag>
              </div>
              <div class="version-meta">定义 ID：{{ item.id }} · 创建时间：{{ item.createdAt || '-' }}</div>
            </div>
          </div>
        </n-spin>
        <template #footer>
          <n-space justify="end">
            <n-button @click="emit('update:show', false)">关闭</n-button>
          </n-space>
        </template>
      </n-drawer-content>
    </n-drawer>
  </div>
</template>

<script lang="ts" setup>
  import { computed, ref, watch } from 'vue';
  import { adaModalWidth } from '@/utils/hotgo';
  import { FlowVersions } from '@/api/addons/approval';

  const props = defineProps<{
    show: boolean;
    flowKey: string;
  }>();

  const emit = defineEmits<{ (e: 'update:show', value: boolean): void }>();
  const loading = ref(false);
  const versions = ref<Array<Record<string, any>>>([]);
  const dialogWidth = computed(() => adaModalWidth(680));

  function loadVersions() {
    if (!props.flowKey) return;
    loading.value = true;
    FlowVersions({ flowKey: props.flowKey, page: 1, perPage: 50 })
      .then((res: any) => {
        versions.value = res?.list || [];
      })
      .catch(() => {
        versions.value = [];
      })
      .finally(() => {
        loading.value = false;
      });
  }

  watch(
    () => [props.show, props.flowKey] as const,
    ([visible]) => {
      if (visible) loadVersions();
    }
  );
</script>

<style lang="less" scoped>
  .version-list {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .version-item {
    padding: 10px 12px;
    border: 1px solid #efeff5;
    border-radius: 6px;
    background: #fafafa;
  }

  .version-head {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 6px;
  }

  .version-no {
    font-size: 15px;
    font-weight: 600;
    color: #2d8cf0;
  }

  .version-name {
    flex: 1 1 auto;
    font-size: 14px;
    font-weight: 500;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .version-meta {
    font-size: 12px;
    color: #8c8c8c;
  }
</style>
