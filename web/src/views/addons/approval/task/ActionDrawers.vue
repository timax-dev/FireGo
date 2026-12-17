<template>
  <div>
    <n-drawer v-model:show="visible" :width="dialogWidth" placement="right">
      <n-drawer-content :title="drawerTitle" closable :native-scrollbar="false">
        <n-spin :show="loading" description="请稍候...">
          <n-form label-placement="top" :model="form">
            <template v-if="mode === 'approve' || mode === 'reject' || mode === 'comment' || mode === 'recall' || mode === 'withdraw' || mode === 'urge'">
              <n-form-item :label="fieldLabel">
                <n-input
                  v-model:value="form.comment"
                  type="textarea"
                  :autosize="{ minRows: 3, maxRows: 6 }"
                  :placeholder="commentPlaceholder"
                />
              </n-form-item>
              <n-form-item v-if="mode === 'approve' || mode === 'reject'" label="常用语快选">
                <n-space>
                  <n-tag
                    v-for="phrase in quickComments"
                    :key="phrase"
                    checkable
                    :checked="form.comment === phrase"
                    @update:checked="form.comment = phrase"
                  >
                    {{ phrase }}
                  </n-tag>
                </n-space>
              </n-form-item>
            </template>
            <template v-if="mode === 'transfer' || mode === 'delegate'">
              <n-form-item label="目标成员">
                <n-select
                  v-model:value="form.toUserId"
                  :options="userOptions"
                  placeholder="请选择目标成员"
                  filterable
                  clearable
                />
              </n-form-item>
              <n-form-item label="说明">
                <n-input v-model:value="form.reason" placeholder="请输入说明（可选）" />
              </n-form-item>
            </template>
            <template v-if="mode === 'return'">
              <n-form-item label="回退目标节点">
                <n-select
                  v-model:value="form.targetActivityId"
                  :options="returnOptions"
                  placeholder="请选择回退节点"
                />
              </n-form-item>
              <n-form-item label="退回原因">
                <n-input v-model:value="form.reason" placeholder="请输入退回原因" />
              </n-form-item>
            </template>
            <template v-if="mode === 'addSign' || mode === 'reduceSign'">
              <n-form-item :label="mode === 'addSign' ? '加签成员（可多选）' : '减签成员（可多选）'">
                <n-select
                  v-model:value="form.userIds"
                  :options="userOptions"
                  multiple
                  filterable
                  placeholder="请选择成员"
                />
              </n-form-item>
              <n-form-item label="说明">
                <n-input v-model:value="form.reason" placeholder="请输入说明（可选）" />
              </n-form-item>
            </template>
            <n-form-item v-if="showAttachmentUpload" label="审批意见附件">
              <div class="attachment-upload">
                <FileChooser
                  :value="form.attachmentUrls"
                  file-type="default"
                  :max-number="10"
                  :width="88"
                  :height="88"
                  @update:value="handleAttachmentChange"
                />
                <div class="attachment-hint">最多上传 10 个审批意见附件，支持上传与删除。</div>
              </div>
            </n-form-item>
          </n-form>
        </n-spin>
        <template #footer>
          <n-space>
            <n-button @click="visible = false">取消</n-button>
            <n-button type="primary" :loading="submitting" @click="confirm">确定</n-button>
          </n-space>
        </template>
      </n-drawer-content>
    </n-drawer>
  </div>
</template>

<script lang="ts" setup>
  import { computed, reactive, ref } from 'vue';
  import { useMessage } from 'naive-ui';
  import { adaModalWidth } from '@/utils/hotgo';
  import FileChooser from '@/components/FileChooser/index.vue';
  import {
    TaskApprove,
    TaskReject,
    TaskBatchApprove,
    TaskBatchReject,
    TaskTransfer,
    TaskDelegate,
    TaskReturn,
    TaskAddSign,
    TaskReduceSign,
    TaskComment,
    InstanceRecall,
    InstanceCancel,
    InstanceUrge,
    type TaskAttachment,
  } from '@/api/addons/approval';
  import { quickComments } from './model';

  const props = withDefaults(
    defineProps<{
      allowUploadAttachment?: boolean;
    }>(),
    {
      allowUploadAttachment: false,
    }
  );
  const emit = defineEmits(['done']);
  const message = useMessage();
  const visible = ref(false);
  const loading = ref(false);
  const submitting = ref(false);
  const mode = ref<'approve' | 'reject' | 'comment' | 'transfer' | 'delegate' | 'return' | 'addSign' | 'reduceSign' | 'recall' | 'withdraw' | 'urge'>('approve');
  const taskId = ref('');
  const instanceId = ref('');
  const batchTaskIds = ref<string[]>([]);
  const returnableNodes = ref<Array<Record<string, any>>>([]);
  const userOptions = ref<Array<{ label: string; value: number }>>([]);
  const form = reactive<Record<string, any>>({
    comment: '',
    toUserId: null,
    reason: '',
    targetActivityId: null,
    userIds: [],
    attachmentUrls: [] as string[],
  });
  const payloadAllowAttachment = ref(false);

  const dialogWidth = computed(() => adaModalWidth(560));

  const attachmentModes = ['approve', 'reject', 'transfer', 'delegate', 'return'];
  const showAttachmentUpload = computed(
    () =>
      (props.allowUploadAttachment || payloadAllowAttachment.value) &&
      attachmentModes.includes(mode.value) &&
      batchTaskIds.value.length === 0
  );

  const drawerTitle = computed(() => {
    const map: Record<string, string> = {
      approve: batchTaskIds.value.length > 0 ? `批量通过（${batchTaskIds.value.length} 项）` : '审批通过',
      reject: batchTaskIds.value.length > 0 ? `批量拒绝（${batchTaskIds.value.length} 项）` : '审批驳回',
      comment: '发表评论',
      transfer: '转办任务',
      delegate: '委派任务',
      return: '回退到指定节点',
      addSign: '加签',
      reduceSign: '减签',
      recall: '收回审批',
      withdraw: '撤回申请',
      urge: '催办审批',
    };
    return map[mode.value] || '审批操作';
  });

  const fieldLabel = computed(() => {
    const map: Record<string, string> = {
      approve: '审批意见（可选）',
      reject: '驳回意见（必填）',
      comment: '评论内容',
      recall: '收回原因',
      withdraw: '撤回原因',
      urge: '催办留言',
    };
    return map[mode.value] || '说明';
  });

  const commentPlaceholder = computed(() => {
    if (mode.value === 'approve') return '同意可不填，也可以填写审批意见';
    if (mode.value === 'reject') return '请填写驳回意见（必填）';
    if (mode.value === 'recall') return '请填写收回原因';
    if (mode.value === 'withdraw') return '请填写撤回原因';
    if (mode.value === 'urge') return '请输入催办留言（可选）';
    return '请输入评论内容';
  });

  const returnOptions = computed(() =>
    (returnableNodes.value || []).map((n: any) => ({
      label: `${n.name || n.key}（${n.key}）`,
      value: n.key,
    }))
  );

  function resetForm() {
    form.comment = '';
    form.toUserId = null;
    form.reason = '';
    form.targetActivityId = null;
    form.userIds = [];
    form.attachmentUrls = [];
    payloadAllowAttachment.value = false;
  }

  function handleAttachmentChange(value: string | string[] | null) {
    if (Array.isArray(value)) {
      form.attachmentUrls = value.map((v) => String(v || '').trim()).filter(Boolean);
    } else {
      const single = String(value || '').trim();
      form.attachmentUrls = single ? [single] : [];
    }
  }

  function fileNameFromUrl(raw: string) {
    try {
      const clean = raw.split('?')[0].split('#')[0];
      const name = clean.slice(clean.lastIndexOf('/') + 1);
      return decodeURIComponent(name || '附件');
    } catch {
      return '附件';
    }
  }

  function buildAttachments(): TaskAttachment[] {
    if (!showAttachmentUpload.value) return [];
    return (form.attachmentUrls || []).map((url: string) => ({
      fileName: fileNameFromUrl(url),
      fileUrl: url,
      fileSize: 0,
      mimeType: '',
    }));
  }

  function setUserOptions(users: Array<Record<string, any>>) {
    userOptions.value = (users || []).map((u: any) => ({
      label: u.name || u.username || String(u.id),
      value: Number(u.id),
    }));
  }

  function open(m: typeof mode.value, payload: Record<string, any> = {}) {
    mode.value = m;
    taskId.value = payload.taskId || '';
    instanceId.value = payload.instanceId || '';
    batchTaskIds.value = payload.taskIds || [];
    returnableNodes.value = payload.returnableNodes || [];
    if (payload.users) setUserOptions(payload.users);
    resetForm();
    payloadAllowAttachment.value = payload.allowUploadAttachment === true;
    visible.value = true;
  }

  function confirm() {
    if (mode.value === 'reject' && !form.comment.trim()) {
      message.error('请填写驳回意见');
      return;
    }
    if ((mode.value === 'transfer' || mode.value === 'delegate') && !form.toUserId) {
      message.error('请选择目标成员');
      return;
    }
    if (mode.value === 'return' && !form.targetActivityId) {
      message.error('请选择回退节点');
      return;
    }
    if ((mode.value === 'addSign' || mode.value === 'reduceSign') && (!form.userIds || form.userIds.length === 0)) {
      message.error('请选择成员');
      return;
    }
    if (mode.value === 'comment' && !form.comment.trim()) {
      message.error('请输入评论内容');
      return;
    }
    submitting.value = true;
    const attachments = buildAttachments();
    let req: Promise<any>;
    if (mode.value === 'approve') {
      if (batchTaskIds.value.length > 0) {
        req = TaskBatchApprove({ taskIds: batchTaskIds.value, comment: form.comment });
      } else {
        req = TaskApprove({ taskId: taskId.value, comment: form.comment, attachments });
      }
    } else if (mode.value === 'reject') {
      if (batchTaskIds.value.length > 0) {
        req = TaskBatchReject({ taskIds: batchTaskIds.value, comment: form.comment });
      } else {
        req = TaskReject({ taskId: taskId.value, comment: form.comment, attachments });
      }
    } else if (mode.value === 'transfer') {
      req = TaskTransfer({
        taskId: taskId.value,
        toUserId: Number(form.toUserId),
        reason: form.reason,
        attachments,
      });
    } else if (mode.value === 'delegate') {
      req = TaskDelegate({
        taskId: taskId.value,
        toUserId: Number(form.toUserId),
        reason: form.reason,
        attachments,
      });
    } else if (mode.value === 'return') {
      req = TaskReturn({
        taskId: taskId.value,
        targetActivityId: String(form.targetActivityId),
        reason: form.reason,
        attachments,
      });
    } else if (mode.value === 'addSign') {
      req = TaskAddSign({ taskId: taskId.value, userIds: form.userIds.map((v: any) => Number(v)), reason: form.reason });
    } else if (mode.value === 'reduceSign') {
      req = TaskReduceSign({ taskId: taskId.value, userIds: form.userIds.map((v: any) => Number(v)), reason: form.reason });
    } else if (mode.value === 'recall') {
      req = InstanceRecall({ instanceId: instanceId.value, reason: form.comment });
    } else if (mode.value === 'withdraw') {
      req = InstanceCancel({ instanceId: instanceId.value, reason: form.comment });
    } else if (mode.value === 'urge') {
      req = InstanceUrge({ instanceId: instanceId.value, message: form.comment });
    } else {
      req = TaskComment({ taskId: taskId.value, content: form.comment });
    }
    req
      .then((res: any) => {
        if (res && typeof res.successCount === 'number') {
          if (res.failedCount > 0) {
            message.warning(`成功 ${res.successCount} 项，失败 ${res.failedCount} 项`);
          } else {
            message.success('操作成功');
          }
        } else {
          message.success('操作成功');
        }
        visible.value = false;
        emit('done');
      })
      .finally(() => {
        submitting.value = false;
      });
  }

  function setLoading(v: boolean) {
    loading.value = v;
  }

  defineExpose({ open, setLoading });
</script>

<style lang="less" scoped>
  .attachment-upload {
    width: 100%;
  }

  .attachment-hint {
    margin-top: 6px;
    font-size: 12px;
    color: #8c8c8c;
  }
</style>
