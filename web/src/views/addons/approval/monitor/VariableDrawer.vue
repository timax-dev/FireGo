<template>
  <div>
    <n-drawer v-model:show="showDrawer" :width="dialogWidth" placement="right">
      <n-drawer-content title="流程变量修订" closable :native-scrollbar="false">
        <n-spin :show="loading" description="请稍候...">
          <n-alert type="info" :bordered="false" class="variable-tip">
            实例 ID：{{ instanceId }}
          </n-alert>
          <n-form label-placement="top">
            <n-form-item label="流程变量 JSON">
              <n-input
                v-model:value="variablesText"
                type="textarea"
                :autosize="{ minRows: 14, maxRows: 30 }"
                placeholder='{"key": "value"}'
              />
            </n-form-item>
          </n-form>
        </n-spin>
        <template #footer>
          <n-space>
            <n-button @click="showDrawer = false">取消</n-button>
            <n-button type="primary" :loading="saving" @click="save">保存变量</n-button>
          </n-space>
        </template>
      </n-drawer-content>
    </n-drawer>
  </div>
</template>

<script lang="ts" setup>
  import { computed, ref } from 'vue';
  import { useMessage } from 'naive-ui';
  import { adaModalWidth } from '@/utils/hotgo';
  import { MonitorVariables, MonitorSaveVariables } from '@/api/addons/approval';

  const emit = defineEmits(['done']);
  const message = useMessage();
  const showDrawer = ref(false);
  const loading = ref(false);
  const saving = ref(false);
  const dialogWidth = computed(() => adaModalWidth(720));
  const instanceId = ref('');
  const variablesText = ref('{}');

  function openModal(id: string) {
    instanceId.value = id;
    variablesText.value = '{}';
    showDrawer.value = true;
    loading.value = true;
    MonitorVariables({ instanceId: id })
      .then((res: any) => {
        variablesText.value = JSON.stringify(res?.variables || {}, null, 2);
      })
      .catch(() => {
        variablesText.value = '{}';
      })
      .finally(() => {
        loading.value = false;
      });
  }

  function save() {
    let parsed: Record<string, any>;
    try {
      parsed = JSON.parse(variablesText.value || '{}');
    } catch {
      message.error('变量必须是合法 JSON 对象');
      return;
    }
    if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
      message.error('变量必须是 JSON 对象');
      return;
    }
    saving.value = true;
    MonitorSaveVariables({ instanceId: instanceId.value, variables: parsed })
      .then(() => {
        message.success('变量修订成功');
        showDrawer.value = false;
        emit('done');
      })
      .finally(() => {
        saving.value = false;
      });
  }

  defineExpose({ openModal });
</script>

<style lang="less" scoped>
  .variable-tip {
    margin-bottom: 12px;
  }
</style>
