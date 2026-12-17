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
                <template v-if="previewBranches.length > 1">
                  <div class="preview-branch-tabs">
                    <n-tag
                      v-for="br in previewBranches"
                      :key="br.key"
                      checkable
                      size="small"
                      :bordered="false"
                      :type="br.matched ? 'success' : 'default'"
                      :checked="activeBranchKey === br.key"
                      @update:checked="(checked: boolean) => checked && (activeBranchKey = br.key)"
                    >
                      {{ br.name || br.key }}
                      <span v-if="br.matched" class="preview-branch-hit">当前命中</span>
                    </n-tag>
                  </div>
                  <n-alert
                    v-if="activeBranch && !activeBranch.matched"
                    type="warning"
                    :bordered="false"
                    class="preview-branch-alert"
                  >
                    当前预览分支（未命中）：{{ activeBranch.name || activeBranch.key }}，条件：{{
                      activeBranch.expression || '默认分支'
                    }}
                  </n-alert>
                  <div v-if="activeBranch" class="preview-branch-detail">
                    <div class="preview-branch-expr">
                      分支条件：{{ activeBranch.expression || '默认分支（未配置条件）' }}
                    </div>
                    <n-empty
                      v-if="activeBranchTimelineNodes.length === 0"
                      description="该分支暂未配置审批节点"
                    />
                    <n-timeline v-else>
                      <n-timeline-item
                        v-for="(node, idx) in activeBranchTimelineNodes"
                        :key="`${activeBranch.key}-${node.nodeId}-${idx}`"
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
                  </div>
                </template>
                <template v-else>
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
                </template>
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
  import { parseFormSchema } from '../form/model';
  import { validateFormValues } from '../policy';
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
  const previewBranches = ref<any[]>([]);
  const activeBranchKey = ref('');
  const users = ref<Array<Record<string, any>>>([]);
  let previewTimer: any = null;
  let previewReqSeq = 0;

  const dialogWidth = computed(() => adaModalWidth(860));
  const activeBranch = computed(() =>
    (previewBranches.value || []).find((br: any) => br.key === activeBranchKey.value)
  );
  // 完整展示含条件组前后主干节点的预览链路：命中分支直接展示完整 previewNodes，
  // 切换至未命中分支时保留前置主干 + 所选分支节点 + 后置主干，避免主干审批/抄送节点丢失。
  const activeBranchTimelineNodes = computed(() => {
    const br = activeBranch.value;
    if (!br) return previewNodes.value || [];
    if (br.matched && (previewNodes.value || []).length > 0) {
      return previewNodes.value;
    }
    const base = previewNodes.value || [];
    const cgIdx = base.findIndex((n: any) => n?.nodeType === 'conditionGroup');
    if (cgIdx < 0) return br.nodes || [];
    const matchedBr = (previewBranches.value || []).find((b: any) => b?.matched);
    const matchedCount = Array.isArray(matchedBr?.nodes) ? matchedBr.nodes.length : 0;
    const prefix = base.slice(0, cgIdx);
    const suffix = base.slice(cgIdx + 1 + matchedCount);
    const cgNode = {
      ...base[cgIdx],
      branchKey: br.key,
      branchName: br.name,
      expression: br.expression,
      matched: !!br.matched,
    };
    return [...prefix, cgNode, ...(br.nodes || []), ...suffix];
  });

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
      const seq = ++previewReqSeq;
      previewLoading.value = true;
      ApplyPreview({ flowKey, variables: { ...(formModel.value || {}) } })
        .then((res) => {
          if (seq !== previewReqSeq) return;
          previewNodes.value = Array.isArray(res?.nodes) ? res.nodes : [];
          const branches = Array.isArray(res?.branches) ? res.branches : [];
          previewBranches.value = branches;
          if (branches.length > 1) {
            const matched = branches.find((br: any) => br.matched);
            activeBranchKey.value = matched?.key || branches[0]?.key || '';
          } else {
            activeBranchKey.value = '';
          }
        })
        .catch(() => {
          if (seq !== previewReqSeq) return;
          previewNodes.value = [];
          previewBranches.value = [];
          activeBranchKey.value = '';
        })
        .finally(() => {
          if (seq === previewReqSeq) previewLoading.value = false;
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
    previewBranches.value = [];
    activeBranchKey.value = '';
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
    const errMsg = validateFormValues(schemaFields, formModel.value);
    if (errMsg) {
      message.warning(errMsg);
      return;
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

  .preview-branch-tabs {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
    margin-bottom: 10px;
  }

  .preview-branch-hit {
    margin-left: 4px;
    font-weight: 600;
  }

  .preview-branch-alert {
    margin-bottom: 10px;
  }

  .preview-branch-detail {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .preview-branch-expr {
    font-size: 12px;
    color: #8c8c8c;
  }
</style>
