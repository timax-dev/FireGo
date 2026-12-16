<template>
  <div>
    <n-drawer :show="show" :width="dialogWidth" placement="right" @update:show="handleShowChange">
      <n-drawer-content title="节点配置" closable :native-scrollbar="false">
        <template v-if="localNode">
          <n-form label-placement="top" :model="localNode">
            <n-form-item label="节点名称">
              <n-input v-model:value="localNode.name" placeholder="请输入节点名称" />
            </n-form-item>
            <n-form-item label="节点说明">
              <n-input v-model:value="localNode.description" placeholder="请输入节点说明" />
            </n-form-item>
          </n-form>
          <n-tabs v-model:value="activeTab" type="line">
            <n-tab-pane v-if="localNode.type === 'cc'" name="cc" tab="抄送人设置">
              <n-form label-placement="top">
                <n-form-item label="抄送成员">
                  <n-select
                    v-model:value="ccUserIds"
                    :options="userOptions"
                    multiple
                    filterable
                    placeholder="请选择抄送成员（至少 1 人）"
                  />
                </n-form-item>
              </n-form>
            </n-tab-pane>

            <n-tab-pane v-if="localNode.type === 'approver'" name="approver" tab="审批人设置">
              <n-form label-placement="top" :model="approver">
                <n-form-item label="审批人类型">
                  <n-select v-model:value="approver.type" :options="approverTypeOptions" />
                </n-form-item>
                <n-form-item v-if="approver.type === 'user'" label="指定成员">
                  <n-select
                    v-model:value="approver.userIds"
                    :options="userOptions"
                    multiple
                    filterable
                    placeholder="请选择审批成员"
                  />
                </n-form-item>
                <n-form-item v-if="approver.type === 'role'" label="指定角色">
                  <n-select
                    v-model:value="approver.roleIds"
                    :options="roleOptions"
                    multiple
                    filterable
                    placeholder="请选择审批角色"
                  />
                </n-form-item>
                <n-form-item v-if="approver.type === 'dept'" label="指定部门">
                  <n-select
                    v-model:value="approver.deptIds"
                    :options="deptOptions"
                    multiple
                    filterable
                    placeholder="请选择审批部门"
                  />
                </n-form-item>
                <n-form-item v-if="approver.type === 'manager' || approver.type === 'multiLevelManager'" label="主管层级">
                  <n-input-number v-model:value="approver.levels" :min="-1" :max="20" />
                </n-form-item>
                <n-form-item v-if="approver.type === 'initiatorSelect'" label="审批人表达式（可选）">
                  <n-input v-model:value="approver.expression" placeholder="如 ${msg.approverId}" />
                </n-form-item>
                <n-form-item label="审批方式">
                  <n-select v-model:value="approver.approveMode" :options="approveModeOptions" />
                </n-form-item>
                <template v-if="approver.approveMode === 'vote'">
                  <n-form-item label="票签阈值类型">
                    <n-select v-model:value="approver.voteRule.type" :options="voteTypeOptions" />
                  </n-form-item>
                  <n-form-item v-if="approver.voteRule.type !== 'majority'" label="票签阈值">
                    <n-input-number v-model:value="approver.voteRule.value" :min="0" />
                  </n-form-item>
                </template>
                <n-form-item label="自审策略">
                  <n-select v-model:value="approver.selfApproval" :options="selfApprovalOptions" />
                </n-form-item>
                <n-form-item label="审批人为空策略">
                  <n-select v-model:value="approver.emptyApproverPolicy" :options="emptyPolicyOptions" />
                </n-form-item>
                <n-form-item label="驳回策略">
                  <n-select v-model:value="approver.rejectStrategy" :options="rejectStrategyOptions" />
                </n-form-item>
                <n-form-item v-if="approver.rejectStrategy === 'toNode'" label="驳回目标节点">
                  <n-select v-model:value="approver.rejectTarget" :options="nodeOptions" placeholder="请选择目标节点" />
                </n-form-item>
                <n-form-item label="超时策略">
                  <n-space align="center">
                    <n-switch v-model:value="timeoutEnabled" />
                    <template v-if="timeoutEnabled">
                      <n-input-number v-model:value="timeoutDue" :min="1" placeholder="分钟" />
                      <n-select v-model:value="timeoutAction" :options="timeoutActionOptions" class="node-inline-select" />
                    </template>
                  </n-space>
                </n-form-item>
              </n-form>
            </n-tab-pane>

            <n-tab-pane v-if="localNode.type === 'approver'" name="actions" tab="操作权限">
              <n-form label-placement="left" label-width="120">
                <n-form-item v-for="item in actionPermissionItems" :key="item.key" :label="item.label">
                  <n-switch v-model:value="actionPermissions[item.key]" />
                </n-form-item>
              </n-form>
            </n-tab-pane>

            <n-tab-pane v-if="localNode.type === 'approver'" name="form" tab="表单字段权限">
              <n-empty v-if="formFields.length === 0" description="当前流程未绑定表单字段" />
              <div v-else class="form-perm-list">
                <div v-for="f in formFields" :key="f.name" class="form-perm-row">
                  <span class="form-perm-label">{{ f.label || f.name }}</span>
                  <n-select
                    v-model:value="formPermissions[f.name]"
                    :options="formPermOptions"
                    class="form-perm-select"
                  />
                </div>
              </div>
            </n-tab-pane>
          </n-tabs>
        </template>
        <template #footer>
          <n-space>
            <n-button @click="close">取消</n-button>
            <n-button type="primary" @click="saveNode">确定</n-button>
          </n-space>
        </template>
      </n-drawer-content>
    </n-drawer>
  </div>
</template>

<script lang="ts" setup>
  import { computed, ref, watch } from 'vue';
  import { adaModalWidth } from '@/utils/hotgo';
  import { useDictStore } from '@/store/modules/dict';
  import type { FlowTreeNode, FormFieldSchema } from '../policy';

  const props = defineProps<{
    show: boolean;
    modelValue: FlowTreeNode | null;
    users?: Array<Record<string, any>>;
    roles?: Array<Record<string, any>>;
    depts?: Array<Record<string, any>>;
    allNodeIds?: string[];
    approverNodes?: Array<{ id: string; name: string }>;
    formFields?: FormFieldSchema[];
  }>();

  const emit = defineEmits<{
    (e: 'update:show', value: boolean): void;
    (e: 'update:modelValue', value: FlowTreeNode): void;
  }>();

  const dict = useDictStore();
  const dialogWidth = computed(() => adaModalWidth(560));
  const activeTab = ref('approver');
  const localNode = ref<FlowTreeNode | null>(null);
  const approver = ref<Record<string, any>>({});
  const ccUserIds = ref<string[]>([]);
  const actionPermissions = ref<Record<string, boolean>>({});
  const formPermissions = ref<Record<string, string>>({});
  const timeoutEnabled = ref(false);
  const timeoutDue = ref<number | null>(30);
  const timeoutAction = ref('remind');

  function dictOrFallback(key: string, fallback: Array<{ label: string; value: string }>) {
    const opts = dict.getOptionUnRef(key) || [];
    return opts.length > 0 ? opts : fallback;
  }

  const approverTypeOptions = computed(() =>
    dictOrFallback('approvalApproverType', [
      { label: '指定成员', value: 'user' },
      { label: '指定角色', value: 'role' },
      { label: '指定部门', value: 'dept' },
      { label: '直接主管', value: 'manager' },
      { label: '多级主管', value: 'multiLevelManager' },
      { label: '发起人自选', value: 'initiatorSelect' },
      { label: '发起人自己', value: 'initiatorSelf' },
    ])
  );
  const approveModeOptions = computed(() =>
    dictOrFallback('approvalSignMode', [
      { label: '单人审批', value: 'single' },
      { label: '或签', value: 'any' },
      { label: '会签', value: 'all' },
      { label: '顺序审批', value: 'sequential' },
      { label: '票签', value: 'vote' },
    ])
  );
  const voteTypeOptions = [
    { label: '过半通过', value: 'majority' },
    { label: '按百分比', value: 'percent' },
    { label: '固定票数', value: 'count' },
  ];
  const selfApprovalOptions = computed(() =>
    dictOrFallback('approvalSelfApproval', [
      { label: '不做自审过滤', value: 'none' },
      { label: '跳过发起人', value: 'skip' },
      { label: '自动通过', value: 'autoApprove' },
      { label: '转交直接主管', value: 'delegateToManager' },
      { label: '转交部门负责人', value: 'delegateToDeptManager' },
    ])
  );
  const emptyPolicyOptions = computed(() =>
    dictOrFallback('approvalEmptyApprover', [
      { label: '转交租户管理员', value: 'tenant_admin' },
      { label: '自动通过', value: 'auto_approve' },
      { label: '挂起待指派', value: 'park' },
    ])
  );
  const rejectStrategyOptions = computed(() =>
    dictOrFallback('approvalRejectStrategy', [
      { label: '终止流程', value: 'terminate' },
      { label: '退回发起人', value: 'toStarter' },
      { label: '退回上一节点', value: 'toPrev' },
      { label: '退回指定节点', value: 'toNode' },
    ])
  );
  const timeoutActionOptions = [
    { label: '仅提醒', value: 'remind' },
    { label: '自动通过', value: 'autoApprove' },
    { label: '自动拒绝', value: 'autoReject' },
  ];
  const actionPermissionItems = [
    { key: 'addComment', label: '允许评论' },
    { key: 'transfer', label: '允许转办' },
    { key: 'delegate', label: '允许委派' },
    { key: 'return', label: '允许回退' },
    { key: 'addSign', label: '允许加签' },
    { key: 'reduceSign', label: '允许减签' },
    { key: 'urge', label: '允许催办' },
    { key: 'uploadAttachment', label: '允许上传附件' },
  ];
  const formPermOptions = [
    { label: '可写(w)', value: 'w' },
    { label: '只读(r)', value: 'r' },
    { label: '隐藏(h)', value: 'h' },
  ];

  const userOptions = computed(() =>
    (props.users || []).map((u: any) => ({ label: u.name || u.username || String(u.id), value: String(u.id) }))
  );
  const roleOptions = computed(() =>
    (props.roles || []).map((r: any) => ({ label: r.name || String(r.id), value: String(r.id) }))
  );
  const deptOptions = computed(() =>
    (props.depts || []).map((d: any) => ({ label: d.name || String(d.id), value: String(d.id) }))
  );
  const nodeOptions = computed(() => {
    const selfId = localNode.value?.id || '';
    if (props.approverNodes && props.approverNodes.length > 0) {
      return props.approverNodes
        .filter((n) => n.id && n.id !== selfId)
        .map((n) => ({ label: `${n.name}（${n.id}）`, value: n.id }));
    }
    return (props.allNodeIds || [])
      .filter((id) => id && id !== selfId)
      .map((id) => ({ label: id, value: id }));
  });
  const formFields = computed(() => props.formFields || []);

  function initFromNode(node: FlowTreeNode | null) {
    if (!node) {
      localNode.value = null;
      ccUserIds.value = [];
      return;
    }
    localNode.value = JSON.parse(JSON.stringify(node));
    ccUserIds.value = Array.isArray(localNode.value?.cc?.userIds)
      ? [...(localNode.value?.cc?.userIds || [])]
      : [];
    const a: Record<string, any> = localNode.value?.approver || {};
    approver.value = {
      type: a.type || 'user',
      userIds: Array.isArray(a.userIds) ? [...a.userIds] : [],
      roleIds: Array.isArray(a.roleIds) ? [...a.roleIds] : [],
      deptIds: Array.isArray(a.deptIds) ? [...a.deptIds] : [],
      levels: a.levels || 1,
      expression: a.expression || '',
      approveMode: a.approveMode || 'single',
      voteRule: {
        type: a.voteRule?.type || 'majority',
        value: a.voteRule?.value ?? 0,
      },
      selfApproval: a.selfApproval || 'none',
      emptyApproverPolicy: a.emptyApproverPolicy || 'tenant_admin',
      rejectStrategy: a.rejectStrategy || 'terminate',
      rejectTarget: a.rejectTarget || '',
      timeout: a.timeout || null,
    };
    timeoutEnabled.value = !!a.timeout;
    timeoutDue.value = a.timeout?.dueInMinutes || 30;
    timeoutAction.value = a.timeout?.action || 'remind';
    const perms: Record<string, boolean> = {};
    for (const item of actionPermissionItems) {
      perms[item.key] = localNode.value?.actionPermissions?.[item.key] !== false;
    }
    actionPermissions.value = perms;
    formPermissions.value = { ...(localNode.value?.formPermissions || {}) };
  }

  watch(
    () => [props.show, props.modelValue] as const,
    ([visible]) => {
      if (visible) {
        dict.loadOptions([
          'approvalApproverType',
          'approvalSignMode',
          'approvalSelfApproval',
          'approvalEmptyApprover',
          'approvalRejectStrategy',
        ]);
        const t = props.modelValue?.type;
        activeTab.value = t === 'cc' ? 'cc' : 'approver';
        initFromNode(props.modelValue || null);
      }
    },
    { immediate: true }
  );

  function close() {
    emit('update:show', false);
  }

  function handleShowChange(v: boolean) {
    emit('update:show', v);
  }

  function saveNode() {
    if (!localNode.value) return;
    const updated: FlowTreeNode = JSON.parse(JSON.stringify(localNode.value));
    if (updated.type === 'cc') {
      updated.cc = { userIds: [...(ccUserIds.value || [])] };
    }
    if (updated.type === 'approver') {
      const a = approver.value;
      updated.approver = {
        type: a.type,
        userIds: a.type === 'user' ? [...(a.userIds || [])] : [],
        roleIds: a.type === 'role' ? [...(a.roleIds || [])] : [],
        deptIds: a.type === 'dept' ? [...(a.deptIds || [])] : [],
        levels: a.levels,
        expression: a.expression,
        approveMode: a.approveMode,
        selfApproval: a.selfApproval,
        emptyApproverPolicy: a.emptyApproverPolicy,
        rejectStrategy: a.rejectStrategy,
        rejectTarget: a.rejectTarget,
        ...(a.approveMode === 'vote' ? { voteRule: { type: a.voteRule.type, value: a.voteRule.value } } : {}),
        ...(timeoutEnabled.value && timeoutDue.value
          ? { timeout: { dueInMinutes: Number(timeoutDue.value), action: timeoutAction.value } }
          : {}),
      };
      updated.actionPermissions = { ...actionPermissions.value };
      const fp: Record<string, string> = {};
      for (const key of Object.keys(formPermissions.value)) {
        if (formPermissions.value[key]) fp[key] = formPermissions.value[key];
      }
      updated.formPermissions = fp;
    }
    emit('update:modelValue', updated);
    emit('update:show', false);
  }
</script>

<style lang="less" scoped>
  .node-inline-select {
    min-width: 120px;
  }

  .form-perm-list {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .form-perm-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
  }

  .form-perm-label {
    flex: 1 1 auto;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .form-perm-select {
    flex: 0 0 130px;
    width: 130px;
  }
</style>
