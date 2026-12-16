<template>
  <div>
    <n-drawer v-model:show="showDrawer" :width="dialogWidth" placement="right">
      <n-drawer-content title="管理员代审" closable :native-scrollbar="false">
        <n-form label-placement="top">
          <n-form-item label="代审结论">
            <n-radio-group v-model:value="approved">
              <n-space>
                <n-radio :value="true">代审通过</n-radio>
                <n-radio :value="false">代审驳回</n-radio>
              </n-space>
            </n-radio-group>
          </n-form-item>
          <n-form-item label="代审理由（必填）">
            <n-input
              v-model:value="reason"
              type="textarea"
              :autosize="{ minRows: 3, maxRows: 6 }"
              placeholder="请填写管理员代审理由"
            />
          </n-form-item>
        </n-form>
        <template #footer>
          <n-space>
            <n-button @click="showDrawer = false">取消</n-button>
            <n-button type="primary" :loading="saving" @click="confirm">确认代审</n-button>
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
  import { MonitorProxyAudit } from '@/api/addons/approval';

  const emit = defineEmits(['done']);
  const message = useMessage();
  const showDrawer = ref(false);
  const saving = ref(false);
  const dialogWidth = computed(() => adaModalWidth(520));
  const taskId = ref('');
  const approved = ref(true);
  const reason = ref('');

  function openModal(task: Record<string, any>) {
    taskId.value = task?.taskId || '';
    approved.value = true;
    reason.value = '';
    showDrawer.value = true;
  }

  function confirm() {
    if (!reason.value.trim()) {
      message.error('请填写代审理由');
      return;
    }
    saving.value = true;
    MonitorProxyAudit({
      taskId: taskId.value,
      approved: approved.value,
      reason: reason.value.trim(),
    })
      .then(() => {
        message.success('代审完成');
        showDrawer.value = false;
        emit('done');
      })
      .finally(() => {
        saving.value = false;
      });
  }

  defineExpose({ openModal });
</script>

<style lang="less" scoped></style>
