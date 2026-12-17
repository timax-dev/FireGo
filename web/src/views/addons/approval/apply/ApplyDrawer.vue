<template>
  <div>
    <n-drawer v-model:show="showDrawer" :width="dialogWidth" placement="right">
      <n-drawer-content :title="template?.name || '发起申请'" closable :native-scrollbar="false">
        <n-spin :show="loading" description="请稍候...">
          <div v-if="template" class="apply-body">
            <n-alert type="info" :bordered="false" class="apply-intro">
              {{ template.description || '请填写表单后提交审批申请' }}
            </n-alert>
            <n-card size="small" title="申请表单" :bordered="false" class="apply-section">
              <FormRenderer
                :schema="template.formSchemaJson"
                :model-value="formModel"
                :user-options="users"
                mode="edit"
                @update:model-value="handleFormUpdate"
              />
            </n-card>
            <n-card size="small" title="审批流程实时预览" :bordered="false" class="apply-section">
              <n-spin :show="previewLoading">
                <n-empty v-if="previewNodes.length === 0" description="填写表单后自动预览审批路径" />
                <n-timeline v-else>
                  <n-timeline-item
                    v-for="(node, idx) in previewNodes"
                    :key="`${node.nodeId}-${idx}`"
                    :type="previewTimelineType(node)"
                    :title="nodeTitle(node)"
                  >
                    <div class="preview-node-desc">
                      <template v-if="node.nodeType === 'conditionGroup'">
                        {{ node.branchName || '条件分支' }}
                        <span v-if="node.expression" class="preview-node-expr">条件：{{ node.expression }}</span>
                      </template>
                      <template v-else>
                        {{ node.summary || node.approverType || '' }}
                        <span v-if="node.approvers && node.approvers.length" class="preview-node-approvers">
                          审批人：{{ node.approvers.join('、') }}
                        </span>
                      </template>
                    </div>
                  </n-timeline-item>
                </n-timeline>
              </n-spin>
            </n-card>
          </div>
        </n-spin>
        <template #footer>
          <n-space>
            <n-button @click="showDrawer = false">取消</n-button>
            <n-button type="info" :loading="saving" @click="saveDraft">暂存草稿</n-button>
            <n-button type="primary" :loading="submitting" @click="submit">提交申请</n-button>
          </n-space>
        </template>
      </n-drawer-content>
    </n-drawer>
  </div>
</template>

<script lang="ts" setup>
  import { computed, onBeforeUnmount, ref } from 'vue';
  import { useMessage } from 'naive-ui';
  import { adaModalWidth } from '@/utils/hotgo';
  import { ApplyPreview, ApplySaveDraft, ApplySubmit, FlowApproverOptions } from '@/api/addons/approval';
  import { isLayoutField, parseFormSchema } from '../form/model';
  import FormRenderer from '../form/FormRenderer.vue';

  const emit = defineEmits(['submitted']);
  const message = useMessage();
  const showDrawer = ref(false);
  const loading = ref(false);
  const saving = ref(false);
  const submitting = ref(false);
  const previewLoading = ref(false);
  const template = ref<Record<string, any> | null>(null);
  const instanceId = ref('');
  const formModel = ref<Record<string, any>>({});
  const previewNodes = ref<any[]>([]);
  const users = ref<Array<Record<string, any>>>([]);
  let previewTimer: any = null;

  const dialogWidth = computed(() => adaModalWidth(860));

  function nodeTitle(node: any) {
    if (node.nodeType === 'conditionGroup') return `条件分支：${node.nodeName}`;
    if (node.nodeType === 'cc') return `抄送：${node.nodeName}`;
    return `审批：${node.nodeName}`;
  }

  function previewTimelineType(node: any) {
    if (node.nodeType === 'cc') return 'info';
    if (node.nodeType === 'conditionGroup') return node.matched ? 'success' : 'default';
    return 'primary';
  }

  function refreshPreview() {
    if (!template.value?.flowKey) return;
    const flowKey = template.value.flowKey;
    if (previewTimer) clearTimeout(previewTimer);
    previewTimer = setTimeout(() => {
      previewLoading.value = true;
      ApplyPreview({ flowKey, variables: { ...(formModel.value || {}) } })
        .then((res) => {
          previewNodes.value = Array.isArray(res?.nodes) ? res.nodes : [];
        })
        .catch(() => {
          previewNodes.value = [];
        })
        .finally(() => {
          previewLoading.value = false;
        });
    }, 250);
  }

  function handleFormUpdate(value: Record<string, any>) {
    formModel.value = value;
    refreshPreview();
  }

  function openModal(tpl: Record<string, any>) {
    template.value = tpl;
    instanceId.value = '';
    formModel.value = {};
    previewNodes.value = [];
    showDrawer.value = true;
    FlowApproverOptions()
      .then((res: any) => {
        users.value = res?.users || [];
      })
      .catch(() => {
        users.value = [];
      });
    refreshPreview();
  }

  function buildPayload() {
    const data: Record<string, any> = {
      flowKey: template.value?.flowKey,
      variables: { ...(formModel.value || {}) },
    };
    if (instanceId.value) data.instanceId = instanceId.value;
    return data;
  }

  function saveDraft() {
    saving.value = true;
    ApplySaveDraft(buildPayload())
      .then((res) => {
        if (res?.instanceId) instanceId.value = res.instanceId;
        message.success('已暂存草稿');
      })
      .finally(() => {
        saving.value = false;
      });
  }

  function submit() {
    const schemaFields = parseFormSchema(template.value?.formSchemaJson);
    for (const f of schemaFields) {
      if (!f.required || isLayoutField(f.type)) continue;
      const val = formModel.value?.[f.name];
      const empty =
        val === undefined ||
        val === null ||
        (typeof val === 'string' && val.trim() === '') ||
        (Array.isArray(val) && val.length === 0);
      if (empty) {
        message.warning(`请填写必填项：${f.label || f.name}`);
        return;
      }
    }
    submitting.value = true;
    ApplySubmit(buildPayload())
      .then((res) => {
        message.success('提交申请成功');
        showDrawer.value = false;
        emit('submitted', res);
      })
      .finally(() => {
        submitting.value = false;
      });
  }

  onBeforeUnmount(() => {
    if (previewTimer) {
      clearTimeout(previewTimer);
      previewTimer = null;
    }
  });

  defineExpose({ openModal });
</script>

<style lang="less" scoped>
  .apply-body {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .apply-intro {
    margin-bottom: 0;
  }

  .apply-section {
    width: 100%;
  }

  .preview-node-desc {
    color: #595959;
    font-size: 13px;
    line-height: 1.6;
  }

  .preview-node-expr {
    display: block;
    color: #8c8c8c;
  }

  .preview-node-approvers {
    display: block;
    color: #8c8c8c;
  }
</style>
