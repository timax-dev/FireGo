<template>
  <div>
    <n-drawer :show="show" :width="dialogWidth" placement="right" @update:show="handleShowChange">
      <n-drawer-content closable :native-scrollbar="false">
        <template #header>
          <div v-if="localNode" class="drawer-title-row">
            <template v-if="editingTitle">
              <n-input
                v-model:value="localNode.name"
                size="small"
                placeholder="请输入节点名称"
                class="drawer-title-input"
                @blur="editingTitle = false"
                @keyup.enter="editingTitle = false"
              />
            </template>
            <template v-else>
              <span class="drawer-title-text">{{ localNode.name || '节点配置' }}</span>
              <button type="button" class="drawer-title-edit" title="修改节点名称" @click="editingTitle = true">
                <n-icon><EditOutlined /></n-icon>
              </button>
            </template>
          </div>
          <span v-else>节点配置</span>
        </template>

        <template v-if="localNode">
          <!-- 抄送节点专属配置 -->
          <template v-if="localNode.type === 'cc'">
            <div class="section-block">
              <div class="section-title">抄送成员（至少选择 1 人）</div>
              <n-select
                v-model:value="ccUserIds"
                :options="userOptions"
                multiple
                filterable
                placeholder="搜索并选择抄送成员"
              />
              <div v-if="ccUserIds.length > 0" class="selected-chips">
                <n-tag
                  v-for="uid in ccUserIds"
                  :key="uid"
                  size="small"
                  type="info"
                  closable
                  :bordered="false"
                  @close="removeCcUser(uid)"
                >
                  {{ resolveLabel(uid, userOptions) }}
                </n-tag>
              </div>
              <div class="section-hint">
                节点到达时将自动向上述成员发送抄送记录与站内通知，抄送节点无需审批即可继续流转。
              </div>
            </div>
            <div class="section-block">
              <div class="section-title">节点说明</div>
              <n-input v-model:value="localNode.description" placeholder="补充说明该抄送节点的用途（可选）" />
            </div>
          </template>

          <!-- 审批节点三段式配置（对齐 GFlow p33-01 / p34-01） -->
          <template v-else>
            <n-tabs v-model:value="activeTab" type="segment" animated class="node-tabs">
              <n-tab-pane name="approver">
                <template #tab>审批人设置</template>
                <!-- 审批人员类型（Radio 卡片区） -->
                <div class="type-box">
                  <div class="section-title">审批人员类型</div>
                  <n-radio-group v-model:value="approver.type">
                    <div class="radio-grid">
                      <n-radio
                        v-for="opt in approverTypeOptions"
                        :key="String(opt.value)"
                        :value="opt.value"
                      >
                        {{ opt.label }}
                      </n-radio>
                    </div>
                  </n-radio-group>
                </div>

                <!-- 按类型动态展开配置 -->
                <div v-if="approver.type === 'user'" class="section-block">
                  <div class="section-title">选择成员</div>
                  <n-select
                    v-model:value="approver.userIds"
                    :options="userOptions"
                    multiple
                    filterable
                    placeholder="搜索并选择审批成员"
                  />
                  <div v-if="(approver.userIds || []).length > 0" class="selected-chips">
                    <n-tag
                      v-for="uid in approver.userIds"
                      :key="uid"
                      size="small"
                      type="info"
                      closable
                      :bordered="false"
                      @close="removeFromList('userIds', uid)"
                    >
                      {{ resolveLabel(uid, userOptions) }}
                    </n-tag>
                  </div>
                </div>

                <div v-else-if="approver.type === 'role'" class="section-block">
                  <div class="section-title">选择角色</div>
                  <n-select
                    v-model:value="approver.roleIds"
                    :options="roleOptions"
                    multiple
                    filterable
                    placeholder="请选择审批角色"
                  />
                  <div v-if="(approver.roleIds || []).length > 0" class="selected-chips">
                    <n-tag
                      v-for="rid in approver.roleIds"
                      :key="rid"
                      size="small"
                      type="info"
                      closable
                      :bordered="false"
                      @close="removeFromList('roleIds', rid)"
                    >
                      {{ resolveLabel(rid, roleOptions) }}
                    </n-tag>
                  </div>
                </div>

                <div v-else-if="approver.type === 'dept'" class="section-block">
                  <div class="section-title">选择部门</div>
                  <n-select
                    v-model:value="approver.deptIds"
                    :options="deptOptions"
                    multiple
                    filterable
                    placeholder="请选择审批部门"
                  />
                </div>

                <div v-else-if="approver.type === 'manager' || approver.type === 'multiLevelManager'" class="section-block">
                  <div class="section-title">
                    {{ approver.type === 'manager' ? '发起人的第几级主管' : '连续审批的主管层级' }}
                  </div>
                  <n-input-number v-model:value="approver.levels" :min="-1" :max="20" />
                  <div class="section-hint">1 表示直接主管，2 表示二级主管，-1 表示直至顶级部门负责人。</div>
                </div>

                <div v-else-if="approver.type === 'initiatorSelect'" class="section-block">
                  <div class="section-title">审批人表达式（必填）</div>
                  <n-input v-model:value="approver.expression" placeholder="如 ${msg.approverId}" />
                  <n-select
                    v-if="initiatorExpressionOptions.length > 0"
                    :value="null"
                    size="small"
                    clearable
                    :options="initiatorExpressionOptions"
                    placeholder="从表单字段快速选择（成员选择字段）"
                    class="initiator-expr-select"
                    @update:value="applyInitiatorExpression"
                  />
                  <div class="section-hint">
                    引擎按表达式从表单变量解析审批人 ID 列表（数组、逗号分隔或单个 ID），
                    请填写如 ${msg.approverId}，并确保表单中存在对应字段（成员选择字段建议开启多选）。
                  </div>
                </div>

                <n-divider />

                <!-- 多人审批方式（竖排 Radio + 说明） -->
                <div class="section-block">
                  <div class="section-title">多人审批时审批方式</div>
                  <n-radio-group v-model:value="approver.approveMode">
                    <div class="radio-stack">
                      <n-radio
                        v-for="opt in approveModeRadioItems"
                        :key="opt.value"
                        :value="opt.value"
                      >
                        {{ opt.label }}
                      </n-radio>
                    </div>
                  </n-radio-group>
                  <div v-if="approver.approveMode === 'vote'" class="vote-box">
                    <n-select
                      v-model:value="approver.voteRule.type"
                      size="small"
                      :options="voteTypeOptions"
                    />
                    <n-input-number
                      v-if="approver.voteRule.type !== 'majority'"
                      v-model:value="approver.voteRule.value"
                      size="small"
                      :min="1"
                      placeholder="票签阈值"
                    />
                  </div>
                </div>

                <n-divider />

                <!-- 审批人与提交人为同一人时 -->
                <div class="section-block">
                  <div class="section-title">审批人与提交人为同一人时</div>
                  <n-radio-group v-model:value="approver.selfApproval">
                    <div class="radio-stack">
                      <n-radio
                        v-for="opt in selfApprovalRadioItems"
                        :key="opt.value"
                        :value="opt.value"
                      >
                        {{ opt.label }}
                      </n-radio>
                    </div>
                  </n-radio-group>
                  <div class="section-hint">
                    「自动跳过」适用于节点除发起人外还有其他审批人的情况；「自动通过」由系统直接按通过办结并记入审批记录。
                  </div>
                </div>

                <n-divider />

                <!-- 审批人为空时 -->
                <div class="section-block">
                  <div class="section-title">审批人为空时</div>
                  <n-select v-model:value="approver.emptyApproverPolicy" :options="emptyPolicyOptions" />
                  <div class="section-hint">
                    本节点解析不到审批人（如角色下暂无成员）时：转交租户管理员（默认，发起人是唯一管理员时自动通过）；自动通过由系统按通过办结；挂起待指派保留任务等待管理员在任务监控中直接指派。
                  </div>
                </div>

                <n-divider />

                <!-- 驳回策略 -->
                <div class="section-block">
                  <div class="section-title">驳回策略</div>
                  <n-select v-model:value="approver.rejectStrategy" :options="rejectStrategyOptions" />
                  <div v-if="approver.rejectStrategy === 'toNode'" class="reject-target-row">
                    <n-select
                      v-model:value="approver.rejectTarget"
                      :options="nodeOptions"
                      placeholder="请选择驳回目标审批节点"
                    />
                  </div>
                </div>

                <n-divider />

                <!-- 超时处理 -->
                <div class="section-block">
                  <div class="section-row-between">
                    <span class="section-title-inline">超时处理</span>
                    <n-switch v-model:value="timeoutEnabled" />
                  </div>
                  <div v-if="timeoutEnabled" class="timeout-row">
                    <n-input-number v-model:value="timeoutDue" :min="1" placeholder="超时分钟数">
                      <template #suffix>分钟</template>
                    </n-input-number>
                    <n-select v-model:value="timeoutAction" :options="timeoutActionOptions" />
                  </div>
                </div>
              </n-tab-pane>

              <n-tab-pane name="form">
                <template #tab>表单权限</template>
                <n-empty v-if="dataFormFields.length === 0" description="当前流程未绑定表单字段" />
                <div v-else class="form-perm-list">
                  <div class="form-perm-head">
                    <span>字段名称</span>
                    <span>节点可见/编辑权限</span>
                  </div>
                  <div v-for="f in dataFormFields" :key="f.name" class="form-perm-row">
                    <div class="form-perm-meta">
                      <span class="form-perm-label">{{ f.label || f.name }}</span>
                      <span class="form-perm-key">{{ f.name }}</span>
                    </div>
                    <n-radio-group v-model:value="formPermissions[f.name]" size="small">
                      <n-radio-button value="w">可写</n-radio-button>
                      <n-radio-button value="r">只读</n-radio-button>
                      <n-radio-button value="h">隐藏</n-radio-button>
                    </n-radio-group>
                  </div>
                </div>
              </n-tab-pane>

              <n-tab-pane name="actions">
                <template #tab>操作权限</template>
                <div class="action-perm-list">
                  <div v-for="item in actionPermissionItems" :key="item.key" class="action-perm-row">
                    <div class="action-perm-info">
                      <div class="action-perm-label">{{ item.label }}</div>
                      <div class="action-perm-desc">{{ item.desc }}</div>
                    </div>
                    <n-switch v-model:value="actionPermissions[item.key]" />
                  </div>
                </div>
              </n-tab-pane>
            </n-tabs>
          </template>
        </template>

        <template #footer>
          <n-space justify="end">
            <n-button @click="close">取消</n-button>
            <n-button type="primary" @click="saveNode">保存</n-button>
          </n-space>
        </template>
      </n-drawer-content>
    </n-drawer>
  </div>
</template>

<script lang="ts" setup>
  import { computed, ref, watch } from 'vue';
  import { useMessage } from 'naive-ui';
  import { EditOutlined } from '@vicons/antd';
  import { adaModalWidth } from '@/utils/hotgo';
  import { useDictStore } from '@/store/modules/dict';
  import type { FlowTreeNode, FormFieldSchema } from '../policy';
  import { isLayoutField } from '../form/model';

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
  const message = useMessage();
  const dialogWidth = computed(() => adaModalWidth(560));
  const activeTab = ref('approver');
  const editingTitle = ref(false);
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
      { label: '主管', value: 'manager' },
      { label: '角色', value: 'role' },
      { label: '指定部门', value: 'dept' },
      { label: '连续多级主管', value: 'multiLevelManager' },
      { label: '发起人自选', value: 'initiatorSelect' },
      { label: '发起人自己', value: 'initiatorSelf' },
    ])
  );

  const approveModeRadioItems = computed(() => {
    const labelOf = (val: string, fallback: string) => dict.getLabel('approvalSignMode', val) || fallback;
    return [
      { value: 'single', label: `${labelOf('single', '单人审批')}（单人办理即流转）` },
      { value: 'sequential', label: `${labelOf('sequential', '顺序审批')}（按顺序依次审批）` },
      { value: 'all', label: `${labelOf('all', '会签')}（可同时审批，每个人必须审批通过）` },
      { value: 'any', label: `${labelOf('any', '或签')}（有一人审批通过即可）` },
      { value: 'vote', label: `${labelOf('vote', '票签')}（按阈值比例/票数通过）` },
    ];
  });

  const voteTypeOptions = [
    { label: '过半通过', value: 'majority' },
    { label: '按百分比', value: 'percent' },
    { label: '固定票数', value: 'count' },
  ];

  const selfApprovalRadioItems = computed(() => {
    const labelOf = (val: string, fallback: string) => dict.getLabel('approvalSelfApproval', val) || fallback;
    return [
      { value: 'none', label: labelOf('none', '由发起人对自己审批') },
      { value: 'skip', label: labelOf('skip', '自动跳过') },
      { value: 'autoApprove', label: labelOf('autoApprove', '自动通过') },
      { value: 'delegateToManager', label: labelOf('delegateToManager', '转交给直接上级审批') },
      { value: 'delegateToDeptManager', label: labelOf('delegateToDeptManager', '转交给部门负责人审批') },
    ];
  });

  const emptyPolicyOptions = computed(() =>
    dictOrFallback('approvalEmptyPolicy', [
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
    { key: 'addComment', label: '允许评论', desc: '审批人可发表沟通评论并留在时间轴' },
    { key: 'transfer', label: '允许转办', desc: '将任务彻底移交给其他同事办理' },
    { key: 'delegate', label: '允许委派', desc: '请他人先审把关，审完后自动归还自己拍板' },
    { key: 'return', label: '允许回退', desc: '将单据退回任意已完成的审批节点重审' },
    { key: 'addSign', label: '允许加签', desc: '在当前环节前增加审批人共同把关' },
    { key: 'reduceSign', label: '允许减签', desc: '移除尚未办理的加签或会签成员' },
    { key: 'urge', label: '允许催办', desc: '允许向当前待办审批人发送催办提醒' },
    { key: 'uploadAttachment', label: '允许上传附件', desc: '通过/拒绝时可附带审批凭证附件' },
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
  const dataFormFields = computed(() => (props.formFields || []).filter((f) => !isLayoutField(f.type)));
  const initiatorExpressionOptions = computed(() =>
    dataFormFields.value.map((f) => ({
      label: `${f.label || f.name}（${f.name}）`,
      value: `\${msg.${f.name}}`,
    }))
  );

  function defaultInitiatorExpression(): string {
    const userField = dataFormFields.value.find((f) => f.type === 'user');
    return userField?.name ? `\${msg.${userField.name}}` : '${msg.approverId}';
  }

  function applyInitiatorExpression(value: string | null) {
    if (!approver.value) return;
    if (value) approver.value.expression = value;
  }

  watch(
    () => approver.value?.type,
    (type) => {
      if (type === 'initiatorSelect' && !String(approver.value?.expression || '').trim()) {
        approver.value.expression = defaultInitiatorExpression();
      }
    }
  );

  function resolveLabel(val: string, opts: Array<{ label: string; value: string }>) {
    return opts.find((o) => o.value === String(val))?.label || String(val);
  }

  function removeFromList(key: 'userIds' | 'roleIds', target: string) {
    approver.value[key] = (approver.value[key] || []).filter((id: string) => id !== target);
  }

  function removeCcUser(uid: string) {
    ccUserIds.value = ccUserIds.value.filter((id) => id !== uid);
  }

  function initFromNode(node: FlowTreeNode | null) {
    editingTitle.value = false;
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
      expression:
        a.type === 'initiatorSelect' && !String(a.expression || '').trim()
          ? defaultInitiatorExpression()
          : a.expression || '',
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
    const fp: Record<string, string> = {};
    for (const f of dataFormFields.value) {
      fp[f.name] = localNode.value?.formPermissions?.[f.name] || 'r';
    }
    formPermissions.value = fp;
  }

  watch(
    () => [props.show, props.modelValue] as const,
    ([visible]) => {
      if (visible) {
        dict.loadOptions([
          'approvalApproverType',
          'approvalSignMode',
          'approvalSelfApproval',
          'approvalEmptyPolicy',
          'approvalRejectStrategy',
        ]);
        activeTab.value = 'approver';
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
      if (a.type === 'initiatorSelect' && !String(a.expression || '').trim()) {
        message.error('审批人为发起人自选时必须填写审批人表达式，例如 ${msg.approverId}');
        return;
      }
      updated.approver = {
        type: a.type,
        userIds: a.type === 'user' ? [...(a.userIds || [])] : [],
        roleIds: a.type === 'role' ? [...(a.roleIds || [])] : [],
        deptIds: a.type === 'dept' ? [...(a.deptIds || [])] : [],
        levels: a.levels,
        expression: a.type === 'initiatorSelect' ? String(a.expression || '').trim() : a.expression || '',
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
  .drawer-title-row {
    display: flex;
    align-items: center;
    gap: 6px;
  }

  .drawer-title-text {
    font-size: 15px;
    font-weight: 600;
    color: #1f2329;
  }

  .drawer-title-edit {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 24px;
    height: 24px;
    border: none;
    background: transparent;
    color: #2080f0;
    border-radius: 4px;
    cursor: pointer;
  }

  .drawer-title-edit:hover {
    background: #eef5ff;
  }

  .drawer-title-input {
    width: 240px;
  }

  .node-tabs {
    margin-bottom: 14px;
  }

  .type-box {
    padding: 12px 14px;
    border: 1px solid #e8ecf2;
    border-radius: 8px;
    background: #fafbfc;
    margin-bottom: 14px;
  }

  .section-block {
    margin-bottom: 14px;
  }

  .section-title {
    font-size: 13px;
    font-weight: 600;
    color: #1f2329;
    margin-bottom: 10px;
  }

  .section-title-inline {
    font-size: 13px;
    font-weight: 600;
    color: #1f2329;
  }

  .section-row-between {
    display: flex;
    align-items: center;
    justify-content: space-between;
  }

  .section-hint {
    margin-top: 8px;
    font-size: 12px;
    color: #8c8c8c;
    line-height: 1.6;
  }

  .radio-grid {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 10px 8px;
  }

  .radio-stack {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .selected-chips {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    margin-top: 8px;
  }

  .vote-box {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 8px;
    margin-top: 10px;
  }

  .reject-target-row {
    margin-top: 8px;
  }

  .timeout-row {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 8px;
    margin-top: 10px;
  }

  .initiator-expr-select {
    margin-top: 8px;
  }

  .form-perm-list {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .form-perm-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 6px 10px;
    font-size: 12px;
    color: #8c8c8c;
    background: #f7f9fc;
    border-radius: 6px;
  }

  .form-perm-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    padding: 8px 10px;
    border: 1px solid #f0f2f5;
    border-radius: 6px;
  }

  .form-perm-meta {
    display: flex;
    flex-direction: column;
    min-width: 0;
  }

  .form-perm-label {
    font-size: 13px;
    color: #1f2329;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .form-perm-key {
    font-size: 11px;
    color: #8c8c8c;
  }

  .action-perm-list {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .action-perm-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding: 10px 12px;
    border: 1px solid #f0f2f5;
    border-radius: 6px;
  }

  .action-perm-info {
    min-width: 0;
  }

  .action-perm-label {
    font-size: 13px;
    font-weight: 500;
    color: #1f2329;
  }

  .action-perm-desc {
    margin-top: 2px;
    font-size: 12px;
    color: #8c8c8c;
  }
</style>
