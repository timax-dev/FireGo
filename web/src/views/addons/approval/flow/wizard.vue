<template>
  <div>
    <n-drawer v-model:show="showDrawer" width="100%" placement="right" :trap-focus="false">
      <n-drawer-content :body-content-style="{ padding: '0', height: '100%' }">
        <div class="wizard-studio">
          <!-- GFlow 顶栏：左返回+流程名 | 中 4 步胶囊切换 | 右 JSON/保存/发布 -->
          <header class="wizard-topbar">
            <div class="topbar-left">
              <button type="button" class="topbar-back" @click="showDrawer = false">
                <n-icon><LeftOutlined /></n-icon>
              </button>
              <span class="topbar-title">{{ formValue.name || (formValue.id > 0 ? '编辑流程' : '新建流程') }}</span>
              <n-tag v-if="formValue.flowKey" size="small" :bordered="false" class="topbar-key">
                {{ formValue.flowKey }}
              </n-tag>
            </div>

            <nav class="topbar-steps">
              <button
                v-for="(s, idx) in stepItems"
                :key="idx"
                type="button"
                class="step-pill"
                :class="{ 'step-pill-active': step === idx }"
                @click="goStep(idx)"
              >
                <span class="step-num">{{ idx + 1 }}</span>
                <span>{{ s.label }}</span>
              </button>
            </nav>

            <div class="topbar-right">
              <n-button size="small" @click="previewJson">查看 JSON</n-button>
              <n-button size="small" :loading="saving" @click="saveDraft">保存</n-button>
              <n-button size="small" type="primary" :loading="publishing" @click="publish">发布</n-button>
            </div>
          </header>

          <!-- 四步主体视口 -->
          <div class="wizard-main">
            <!-- 步骤 1：基础设置（居中白卡，对齐 GFlow p31-01） -->
            <div v-if="step === 0" class="step-basic-bg">
              <div class="step-basic-card">
                <n-form
                  ref="basicFormRef"
                  :model="formValue"
                  :rules="flowRules"
                  label-placement="left"
                  :label-width="110"
                >
                  <n-form-item label="唯一标识 Key" path="flowKey">
                    <n-input
                      v-model:value="formValue.flowKey"
                      :disabled="formValue.id > 0"
                      placeholder="如 gov_expense_reimburse（仅字母/数字/下划线）"
                    />
                  </n-form-item>
                  <n-form-item label="流程名称" path="name">
                    <n-input v-model:value="formValue.name" placeholder="如 费用报销申请" />
                  </n-form-item>
                  <n-form-item label="分类" path="category">
                    <n-select
                      v-model:value="formValue.category"
                      :options="categoryOptions"
                      placeholder="请选择分类"
                    />
                  </n-form-item>
                  <n-form-item label="模板图标" path="icon">
                    <div class="icon-picker-grid">
                      <button
                        v-for="ic in flowIconOptions"
                        :key="ic.value"
                        type="button"
                        class="icon-choice"
                        :class="{ 'icon-choice-active': formValue.icon === ic.value }"
                        @click="formValue.icon = ic.value"
                      >
                        <n-icon class="icon-choice-svg" :component="resolveFlowIcon(ic.value)" />
                        <span class="icon-choice-name">{{ ic.label }}</span>
                      </button>
                    </div>
                  </n-form-item>
                  <n-form-item label="排序" path="sort">
                    <n-input-number v-model:value="formValue.sort" :min="0" class="wizard-sort-input" />
                  </n-form-item>
                  <n-form-item label="描述" path="description">
                    <n-input
                      v-model:value="formValue.description"
                      type="textarea"
                      maxlength="200"
                      show-count
                      :autosize="{ minRows: 3, maxRows: 5 }"
                      placeholder="向发起人展示的流程说明与适用场景"
                    />
                  </n-form-item>
                  <n-form-item label=" ">
                    <n-button type="primary" @click="nextStep">下一步：表单设计</n-button>
                  </n-form-item>
                </n-form>
              </div>
            </div>

            <!-- 步骤 2：表单设计（复用统一所见即所得 FormDesignerCore） -->
            <div v-else-if="step === 1" class="step-form-wrap">
              <div class="step-form-modebar">
                <n-radio-group v-model:value="formMode" size="small">
                  <n-radio-button value="embedded">在线设计表单（内嵌）</n-radio-button>
                  <n-radio-button value="existing">引用已有表单模板</n-radio-button>
                  <n-radio-button value="external">外部业务免表单（如 CMS）</n-radio-button>
                </n-radio-group>
                <n-button size="small" type="primary" @click="step = 2">下一步：流程设计</n-button>
              </div>

              <div v-if="formMode === 'embedded'" class="step-form-core-box">
                <FormDesignerCore
                  ref="embeddedFormCoreRef"
                  v-model="embeddedFields"
                  :title="formValue.name || '流程内嵌表单'"
                  :description="formValue.description"
                  :dicts="approverOptions.dicts"
                  :users="approverOptions.users"
                  class="embedded-core"
                />
              </div>

              <div v-else-if="formMode === 'existing'" class="step-existing-wrap">
                <div class="step-existing-card">
                  <n-form label-placement="left" :label-width="110">
                    <n-form-item label="选择表单模板">
                      <n-select
                        v-model:value="formIdSelected"
                        :options="formSelectOptions"
                        filterable
                        clearable
                        placeholder="请选择已启用的表单模板"
                      />
                    </n-form-item>
                  </n-form>
                  <n-divider>模板预览</n-divider>
                  <FormRenderer
                    v-if="selectedFormSchemaFields.length > 0"
                    :schema="selectedFormSchemaFields"
                    :model-value="{}"
                    mode="preview"
                  />
                  <n-empty v-else description="请选择上方表单模板查看字段效果" />
                </div>
              </div>

              <div v-else class="step-existing-wrap">
                <div class="step-existing-card">
                  <n-alert type="info" :bordered="false" title="外部业务免表单模式" class="biz-alert">
                    业务单据表单由外部业务插件提供，流程通过主模块标准注册契约（<code>RegisterBizApprovalModule</code>）与业务模块解耦协同：发起时透传业务变量、审批流转后自动回调驱动业务状态。
                  </n-alert>

                  <n-form label-placement="left" :label-width="116" class="biz-select-form">
                    <n-form-item label="绑定业务模块">
                      <n-select
                        v-model:value="selectedBizType"
                        :options="bizModuleSelectOptions"
                        clearable
                        filterable
                        placeholder="选择已注册的业务模块（留空表示通用免表单流程）"
                      />
                    </n-form-item>
                  </n-form>

                  <template v-if="selectedBizModule">
                    <div class="biz-contract-box">
                      <div class="biz-contract-head">
                        <div class="biz-contract-title">
                          <span>{{ selectedBizModule.moduleLabel }}</span>
                          <n-tag size="small" :bordered="false" type="info">{{ selectedBizModule.bizType }}</n-tag>
                          <n-tag v-if="selectedBizModule.addonName" size="small" :bordered="false">
                            插件：{{ selectedBizModule.addonName }}
                          </n-tag>
                        </div>
                        <n-tag
                          size="small"
                          :type="selectedBizModule.hasCallback ? 'success' : 'warning'"
                          :bordered="false"
                        >
                          {{ selectedBizModule.hasCallback ? '已注册标准回调出口' : '未注册事件回调' }}
                        </n-tag>
                      </div>

                      <div v-if="selectedBizModule.description" class="biz-contract-desc">
                        {{ selectedBizModule.description }}
                      </div>

                      <div class="biz-meta-row">
                        <span class="biz-meta-label">详情跳链：</span>
                        <code>{{ selectedBizModule.jumpPath || '-' }}</code>
                        <span class="biz-meta-sep">·</span>
                        <span class="biz-meta-label">回调事件：</span>
                        <n-space size="small">
                          <n-tag
                            v-for="ev in selectedBizModule.events || []"
                            :key="ev"
                            size="tiny"
                            :bordered="false"
                            type="success"
                          >
                            {{ bizEventLabel(ev) }}
                          </n-tag>
                        </n-space>
                      </div>

                      <n-divider title-placement="left" class="biz-vars-divider">
                        模块声明的流程变量（已自动同步到「③ 流程设计 → 条件分支构造器」）
                      </n-divider>

                      <n-empty
                        v-if="(selectedBizModule.fields || []).length === 0"
                        size="small"
                        description="该业务模块暂未声明结构化变量"
                      />
                      <div v-else class="biz-vars-grid">
                        <div
                          v-for="field in selectedBizModule.fields"
                          :key="field.name"
                          class="biz-var-item"
                        >
                          <div class="biz-var-top">
                            <span class="biz-var-label">{{ field.label || field.name }}</span>
                            <n-tag size="tiny" :bordered="false">{{ field.type || 'input' }}</n-tag>
                          </div>
                          <div class="biz-var-expr"><code>msg.{{ field.name }}</code></div>
                          <div v-if="field.description" class="biz-var-desc">{{ field.description }}</div>
                        </div>
                      </div>
                    </div>
                  </template>

                  <n-empty
                    v-else-if="approverOptions.bizModules.length === 0"
                    size="small"
                    description="当前暂无已注册的外部业务模块（业务插件调用 RegisterBizApprovalModule 后自动出现）"
                  />
                </div>
              </div>
            </div>

            <!-- 步骤 3：树形流程设计器（钉钉式居中画布，对齐 GFlow p32-01） -->
            <div v-else-if="step === 2" class="step-canvas-wrap">
              <TreeCanvas
                v-model="treeNodes"
                :selected-id="selectedNode?.id || ''"
                :selected-branch-key="selectedBranchKey"
                :starter-summary="starterSummary"
                :users="approverOptions.users"
                :roles="approverOptions.roles"
                :depts="approverOptions.depts"
                @click-starter="jumpToStarterSettings"
                @select="handleSelectNode"
                @remove="handleRemoveNode"
                @add-root="handleAddRoot"
                @add-after="handleAddAfter"
                @add-branch="handleAddBranch"
                @remove-branch="handleRemoveBranch"
                @select-branch="handleSelectBranch"
                @add-branch-node="handleAddBranchNode"
              />
            </div>

            <!-- 步骤 4：高级设置（左右分栏，对齐 GFlow p35-01） -->
            <div v-else class="step-adv-wrap">
              <aside class="adv-sidebar">
                <button
                  type="button"
                  class="adv-nav-item"
                  :class="{ 'adv-nav-active': advTab === 'starter' }"
                  @click="advTab = 'starter'"
                >
                  <n-icon><UserOutlined /></n-icon>
                  <span>发起人设置</span>
                </button>
                <button
                  type="button"
                  class="adv-nav-item"
                  :class="{ 'adv-nav-active': advTab === 'approver' }"
                  @click="advTab = 'approver'"
                >
                  <n-icon><TeamOutlined /></n-icon>
                  <span>审批人设置</span>
                </button>
              </aside>

              <main class="adv-content">
                <template v-if="advTab === 'starter'">
                  <div class="adv-section-title">发起范围与权限</div>
                  <div class="adv-group">
                    <div class="adv-field-label">谁可以发起此流程</div>
                    <n-radio-group v-model:value="advanced.starterScope.type">
                      <n-space>
                        <n-radio value="all">所有人可发起</n-radio>
                        <n-radio value="user">指定成员</n-radio>
                        <n-radio value="role">指定角色</n-radio>
                      </n-space>
                    </n-radio-group>
                    <div v-if="advanced.starterScope.type === 'user'" class="adv-picker">
                      <n-select
                        v-model:value="advanced.starterScope.userIds"
                        :options="userOptions"
                        multiple
                        filterable
                        placeholder="请选择允许发起的成员"
                      />
                    </div>
                    <div v-if="advanced.starterScope.type === 'role'" class="adv-picker">
                      <n-select
                        v-model:value="advanced.starterScope.roleIds"
                        :options="roleOptions"
                        multiple
                        filterable
                        placeholder="请选择允许发起的角色"
                      />
                    </div>
                  </div>

                  <n-divider />

                  <div class="adv-section-title">发起人操作权限</div>
                  <div class="adv-check-list">
                    <div v-for="item in starterActionItems" :key="item.key" class="adv-check-item">
                      <n-checkbox v-model:checked="advanced.actionPermissions[item.key]">
                        <span class="adv-check-title">{{ item.label }}</span>
                      </n-checkbox>
                      <div class="adv-check-desc">{{ item.desc }}</div>
                    </div>
                  </div>
                </template>

                <template v-else>
                  <div class="adv-section-title">审批人操作权限</div>
                  <div class="adv-check-list">
                    <div class="adv-check-item">
                      <div class="adv-recall-row">
                        <n-checkbox v-model:checked="advanced.actionPermissions.recall">
                          <span class="adv-check-title">收回审批</span>
                        </n-checkbox>
                        <n-input-number
                          v-if="advanced.actionPermissions.recall"
                          v-model:value="advanced.actionPermissions.recallWindowDays"
                          size="small"
                          :min="1"
                          :max="365"
                          class="adv-recall-input"
                        >
                          <template #suffix>天</template>
                        </n-input-number>
                      </div>
                      <div class="adv-check-desc">
                        审批人可收回自己最近投出的审批重新办理（需后续节点尚未办理）；已完结实例在收回窗口期内（默认 7 天）可由末节点审批人整单收回重审。
                      </div>
                    </div>

                    <div class="adv-check-item">
                      <n-checkbox v-model:checked="advanced.actionPermissions.proxyAudit">
                        <span class="adv-check-title">管理员代审</span>
                      </n-checkbox>
                      <div class="adv-check-desc">
                        默认开启：租户管理员可代替当前审批人通过/驳回在途审批，用于兜底处理卡单；代审记录标注实际操作人，被代审的票不可再被审批人收回。
                      </div>
                    </div>
                  </div>
                </template>
              </main>
            </div>
          </div>
        </div>
      </n-drawer-content>
    </n-drawer>

    <!-- 审批 / 抄送节点配置抽屉 -->
    <NodeConfigDrawer
      v-model:show="nodeDrawerShow"
      v-model="selectedNodeModel"
      :users="approverOptions.users"
      :roles="approverOptions.roles"
      :depts="approverOptions.depts"
      :all-node-ids="allNodeIds"
      :approver-nodes="approverNodeOptions"
      :form-fields="formFieldsForNode"
      @update:model-value="handleUpdateNode"
    />

    <!-- 条件分支配置抽屉 -->
    <BranchConfigDrawer
      v-model:show="branchDrawerShow"
      :group-id="editingBranchGroupId"
      :branch="editingBranch"
      :form-fields="formFieldsForNode"
      @save="handleSaveBranch"
    />

    <!-- JSON DSL 预览抽屉 -->
    <n-drawer v-model:show="jsonVisible" :width="jsonWidth" placement="right">
      <n-drawer-content title="流程 JSON DSL 预览" closable :native-scrollbar="false">
        <JsonViewer :value="jsonContent" />
      </n-drawer-content>
    </n-drawer>
  </div>
</template>

<script lang="ts" setup>
  import { computed, nextTick, reactive, ref } from 'vue';
  import { useMessage } from 'naive-ui';
  import {
    AccountBookOutlined,
    AuditOutlined,
    DashboardOutlined,
    FileTextOutlined,
    FormOutlined,
    LeftOutlined,
    ProfileOutlined,
    SendOutlined,
    TeamOutlined,
    UserOutlined,
  } from '@vicons/antd';
  import { JsonViewer } from 'vue3-json-viewer';
  import 'vue3-json-viewer/dist/vue3-json-viewer.css';
  import { adaModalWidth } from '@/utils/hotgo';
  import { useDictStore } from '@/store/modules/dict';
  import {
    FlowSaveDraft,
    FlowPublish,
    FormOptions,
    FlowApproverOptions,
    FlowCategoryList,
  } from '@/api/addons/approval';
  import {
    addConditionBranch,
    collectApproverNodes,
    collectNodeIds,
    insertNodeAfter,
    insertNodeAtRootStart,
    legacyNodesToTree,
    newApproverNode,
    newCCNode,
    newConditionGroup,
    nextNodeId,
    prependNodeToBranch,
    removeConditionBranch,
    removeTreeNode,
    updateConditionBranch,
    validateFieldName,
    type ConditionBranch,
    type FlowTreeNode,
    type FormFieldSchema,
  } from '../policy';
  import { parseFormSchema } from '../form/model';
  import FormRenderer from '../form/FormRenderer.vue';
  import FormDesignerCore from '../form/FormDesignerCore.vue';
  import TreeCanvas from './TreeCanvas.vue';
  import NodeConfigDrawer from './NodeConfigDrawer.vue';
  import BranchConfigDrawer from './BranchConfigDrawer.vue';
  import {
    flowIconOptions,
    flowRules,
    newFlowState,
    parseAdvancedJson,
    parseTreeJson,
    type FlowState,
  } from './model';

  const emit = defineEmits(['reloadTable']);
  const message = useMessage();
  const dict = useDictStore();

  const showDrawer = ref(false);
  const embeddedFormCoreRef = ref<any>(null);
  const saving = ref(false);
  const publishing = ref(false);
  const step = ref(0);
  const advTab = ref<'starter' | 'approver'>('starter');
  const basicFormRef = ref<any>(null);
  const formValue = ref<FlowState>(newFlowState(null));
  const categories = ref<Array<Record<string, any>>>([]);
  let currentIsNewFlow = false;

  const stepItems = [
    { label: '基础设置' },
    { label: '表单设计' },
    { label: '流程设计' },
    { label: '高级设置' },
  ];

  const flowIconMap: Record<string, any> = {
    AuditOutlined,
    AccountBookOutlined,
    FileTextOutlined,
    FormOutlined,
    ProfileOutlined,
    SendOutlined,
    DashboardOutlined,
  };

  function resolveFlowIcon(name: string) {
    return flowIconMap[name] || AuditOutlined;
  }

  const formMode = ref<'existing' | 'embedded' | 'external'>('external');
  const formIdSelected = ref<number | null>(null);
  const selectedBizType = ref<string | null>(null);
  const formOptions = ref<Array<Record<string, any>>>([]);
  const embeddedFields = ref<FormFieldSchema[]>([]);

  const treeNodes = ref<FlowTreeNode[]>([]);
  const selectedNode = ref<FlowTreeNode | null>(null);
  const selectedNodeModel = computed({
    get: () => selectedNode.value,
    set: (v: FlowTreeNode | null) => {
      selectedNode.value = v;
    },
  });
  const nodeDrawerShow = ref(false);

  const branchDrawerShow = ref(false);
  const editingBranchGroupId = ref('');
  const editingBranch = ref<ConditionBranch | null>(null);
  const selectedBranchKey = computed(() =>
    branchDrawerShow.value && editingBranchGroupId.value && editingBranch.value?.key
      ? `${editingBranchGroupId.value}::${editingBranch.value.key}`
      : ''
  );

  const approverOptions = reactive<{ users: any[]; roles: any[]; depts: any[]; dicts: any[]; bizModules: any[] }>({
    users: [],
    roles: [],
    depts: [],
    dicts: [],
    bizModules: [],
  });

  const advanced = reactive<Record<string, any>>({
    starterScope: { type: 'all', userIds: [], roleIds: [] },
    actionPermissions: {
      withdraw: true,
      suspend: true,
      urge: true,
      terminate: true,
      resubmit: true,
      recall: true,
      recallWindowDays: 7,
      proxyAudit: true,
    },
  });

  const starterActionItems = [
    { key: 'withdraw', label: '允许撤回申请', desc: '审批未办结前，发起人可主动撤回申请' },
    { key: 'urge', label: '允许催办', desc: '发起人可向当前审批节点发送站内催办提醒（10 分钟限流）' },
    { key: 'resubmit', label: '允许重新提交', desc: '被驳回或退回发起人后可修改表单再次提交' },
    { key: 'suspend', label: '允许挂起', desc: '允许在必要时暂停流程流转' },
    { key: 'terminate', label: '允许终止', desc: '允许主动终止在途审批单' },
  ];

  const jsonVisible = ref(false);
  const jsonContent = ref<any>({});
  const jsonWidth = computed(() => adaModalWidth(720));

  const categoryOptions = computed(() => {
    const opts = (categories.value || [])
      .filter((c: any) => c && c.code)
      .map((c: any) => ({ label: c.name || c.code, value: c.code }));
    if (opts.length > 0) return opts;
    const dictOpts = dict.getOptionUnRef('approvalCategory') || [];
    if (dictOpts.length > 0) return dictOpts;
    return [
      { label: '政务审批', value: 'gov' },
      { label: '行政审批', value: 'admin' },
      { label: '人事审批', value: 'hr' },
      { label: '财务审批', value: 'finance' },
      { label: '其他', value: 'other' },
    ];
  });

  function ensureNewFlowCategory() {
    if (!currentIsNewFlow) return;
    const opts = categoryOptions.value;
    if (opts.length > 0 && !opts.some((o: any) => o.value === formValue.value.category)) {
      formValue.value.category = opts[0].value;
    }
  }

  function loadCategories() {
    return FlowCategoryList()
      .then((res: any) => {
        categories.value = res?.list || [];
        ensureNewFlowCategory();
      })
      .catch(() => {
        categories.value = [];
      });
  }
  const userOptions = computed(() =>
    approverOptions.users.map((u: any) => ({ label: u.name || u.username || String(u.id), value: String(u.id) }))
  );
  const roleOptions = computed(() =>
    approverOptions.roles.map((r: any) => ({ label: r.name || String(r.id), value: String(r.id) }))
  );
  const formSelectOptions = computed(() =>
    formOptions.value.map((f: any) => ({ label: `${f.name}（${f.formKey}）`, value: Number(f.id) }))
  );
  const bizModuleSelectOptions = computed(() =>
    (approverOptions.bizModules || []).map((m: any) => ({
      label: `${m.moduleLabel || m.bizType}（${m.bizType}）`,
      value: String(m.bizType),
    }))
  );
  const selectedBizModule = computed(() => {
    if (!selectedBizType.value) return null;
    return (approverOptions.bizModules || []).find((m: any) => String(m.bizType) === String(selectedBizType.value)) || null;
  });

  function bizEventLabel(ev: string) {
    const map: Record<string, string> = {
      approved: '审批通过',
      rejected: '审批驳回',
      canceled: '申请撤回',
      node_passed: '节点推进',
    };
    return map[ev] || ev;
  }

  const starterSummary = computed(() => {
    const scope = advanced.starterScope || {};
    if (scope.type === 'user' && Array.isArray(scope.userIds) && scope.userIds.length > 0) {
      const names = scope.userIds.map(
        (id: string) => userOptions.value.find((u) => u.value === String(id))?.label || String(id)
      );
      return `指定成员：${names.join('、')}`;
    }
    if (scope.type === 'role' && Array.isArray(scope.roleIds) && scope.roleIds.length > 0) {
      const names = scope.roleIds.map(
        (id: string) => roleOptions.value.find((r) => r.value === String(id))?.label || String(id)
      );
      return `指定角色：${names.join('、')}`;
    }
    return '所有人可发起';
  });

  const selectedFormSchemaFields = computed(() => {
    const found = formOptions.value.find((f: any) => Number(f.id) === Number(formIdSelected.value || 0));
    return parseFormSchema(found?.schemaJson || '[]');
  });
  const allNodeIds = computed(() => collectNodeIds(treeNodes.value));
  const approverNodeOptions = computed(() => collectApproverNodes(treeNodes.value));
  const formFieldsForNode = computed<FormFieldSchema[]>(() => {
    if (formMode.value === 'existing') return selectedFormSchemaFields.value;
    if (formMode.value === 'embedded') return embeddedFields.value;
    if (formMode.value === 'external' && selectedBizModule.value && Array.isArray(selectedBizModule.value.fields)) {
      return selectedBizModule.value.fields.map((f: any) => ({
        name: String(f.name || ''),
        label: String(f.label || f.name || ''),
        type: String(f.type || 'input'),
        description: String(f.description || ''),
      }));
    }
    return [];
  });

  function findNodeById(list: FlowTreeNode[], id: string): FlowTreeNode | null {
    for (const n of list || []) {
      if (!n) continue;
      if (n.id === id) return n;
      if (n.nodes) {
        const found = findNodeById(n.nodes, id);
        if (found) return found;
      }
      if (n.branches) {
        for (const b of n.branches) {
          const found = findNodeById(b.nodes || [], id);
          if (found) return found;
        }
      }
    }
    return null;
  }

  function replaceNode(list: FlowTreeNode[], updated: FlowTreeNode): FlowTreeNode[] {
    return (list || []).map((n) => {
      if (!n) return n;
      if (n.id === updated.id) return JSON.parse(JSON.stringify(updated));
      const cp: FlowTreeNode = { ...n };
      if (cp.nodes) cp.nodes = replaceNode(cp.nodes, updated);
      if (cp.branches) {
        cp.branches = cp.branches.map((b) => ({
          ...b,
          nodes: replaceNode(b.nodes || [], updated),
        }));
      }
      return cp;
    });
  }

  function buildNewNode(type: string): FlowTreeNode {
    const id = nextNodeId(type === 'cc' ? 'cc' : type === 'conditionGroup' ? 'route' : 'node', allNodeIds.value);
    if (type === 'cc') return newCCNode(id, '抄送节点');
    if (type === 'conditionGroup') return newConditionGroup(id, '条件分支');
    return newApproverNode(id, '审批节点');
  }

  function handleAddRoot(type: string) {
    const node = buildNewNode(type);
    treeNodes.value = insertNodeAtRootStart(treeNodes.value, node);
    if (type !== 'conditionGroup') {
      selectedNode.value = JSON.parse(JSON.stringify(node));
      nodeDrawerShow.value = true;
    }
  }

  function handleAddAfter(targetId: string, type: string) {
    const node = buildNewNode(type);
    treeNodes.value = insertNodeAfter(treeNodes.value, targetId, node);
    if (type !== 'conditionGroup') {
      selectedNode.value = JSON.parse(JSON.stringify(node));
      nodeDrawerShow.value = true;
    }
  }

  function handleRemoveNode(id: string) {
    treeNodes.value = removeTreeNode(treeNodes.value, id);
    if (selectedNode.value?.id === id) {
      selectedNode.value = null;
      nodeDrawerShow.value = false;
    }
  }

  function handleAddBranch(groupId: string) {
    const group = findNodeById(treeNodes.value, groupId);
    if (!group || group.type !== 'conditionGroup') return;
    const updated = addConditionBranch(group);
    treeNodes.value = replaceNode(treeNodes.value, updated);
  }

  function handleRemoveBranch(groupId: string, branchKey: string) {
    const group = findNodeById(treeNodes.value, groupId);
    if (!group || group.type !== 'conditionGroup') return;
    const updated = removeConditionBranch(group, branchKey);
    treeNodes.value = replaceNode(treeNodes.value, updated);
    if (editingBranchGroupId.value === groupId && editingBranch.value?.key === branchKey) {
      branchDrawerShow.value = false;
    }
  }

  function handleSelectBranch(groupId: string, branch: ConditionBranch) {
    editingBranchGroupId.value = groupId;
    editingBranch.value = JSON.parse(JSON.stringify(branch));
    branchDrawerShow.value = true;
  }

  function handleSaveBranch(payload: { groupId: string; branchKey: string; name: string; expression: string }) {
    const group = findNodeById(treeNodes.value, payload.groupId);
    if (!group || group.type !== 'conditionGroup') return;
    const updated = updateConditionBranch(group, payload.branchKey, {
      name: payload.name,
      expression: payload.expression,
    });
    treeNodes.value = replaceNode(treeNodes.value, updated);
  }

  function handleAddBranchNode(groupId: string, branchKey: string, type: string) {
    const node = buildNewNode(type);
    treeNodes.value = prependNodeToBranch(treeNodes.value, groupId, branchKey, node);
    if (type !== 'conditionGroup') {
      selectedNode.value = JSON.parse(JSON.stringify(node));
      nodeDrawerShow.value = true;
    }
  }

  function handleSelectNode(node: FlowTreeNode) {
    if (node.type === 'start' || node.type === 'conditionGroup') return;
    selectedNode.value = JSON.parse(JSON.stringify(node));
    nodeDrawerShow.value = true;
  }

  function handleUpdateNode(updated: FlowTreeNode) {
    if (!updated?.id) return;
    treeNodes.value = replaceNode(treeNodes.value, updated);
    selectedNode.value = updated;
  }

  function jumpToStarterSettings() {
    step.value = 3;
    advTab.value = 'starter';
  }

  function goStep(target: number) {
    if (target === step.value) return;
    if (step.value === 0 && target > 0) {
      basicFormRef.value?.validate((errors: any) => {
        if (errors) {
          message.error('请先完善基础设置信息');
          return;
        }
        step.value = target;
      });
      return;
    }
    step.value = target;
  }

  function nextStep() {
    goStep(Math.min(3, step.value + 1));
  }

  function buildPayload() {
    const formId = formMode.value === 'existing' ? Number(formIdSelected.value || 0) : 0;
    const formSchemaJson =
      formMode.value === 'embedded'
        ? JSON.stringify(embeddedFields.value)
        : formMode.value === 'external'
          ? '[]'
          : '';
    return {
      id: formValue.value.id || 0,
      flowKey: formValue.value.flowKey,
      name: formValue.value.name,
      category: formValue.value.category,
      description: formValue.value.description,
      icon: formValue.value.icon,
      formId,
      formSchemaJson,
      treeJson: JSON.stringify({ nodes: treeNodes.value }),
      advancedJson: JSON.stringify({
        starterScope: {
          type: advanced.starterScope.type || 'all',
          userIds: advanced.starterScope.type === 'user' ? advanced.starterScope.userIds || [] : [],
          roleIds: advanced.starterScope.type === 'role' ? advanced.starterScope.roleIds || [] : [],
        },
        actionPermissions: { ...advanced.actionPermissions },
        ...(formMode.value === 'external' && selectedBizType.value
          ? {
              bizBinding: {
                bizType: selectedBizType.value,
                addonName: selectedBizModule.value?.addonName || '',
                moduleLabel: selectedBizModule.value?.moduleLabel || selectedBizType.value,
              },
            }
          : {}),
      }),
      status: formValue.value.status || 1,
      sort: formValue.value.sort || 0,
    };
  }

  function previewJson() {
    const payload = buildPayload();
    let dsl: any = {};
    if (formValue.value.dslJson) {
      try {
        dsl = JSON.parse(formValue.value.dslJson);
      } catch {
        dsl = { raw: formValue.value.dslJson };
      }
    }
    jsonContent.value = { saveDraftPublishPayload: payload, lastDsl: dsl };
    jsonVisible.value = true;
  }

  function saveOrPublish(isPublish: boolean) {
    if (!formValue.value.flowKey || !formValue.value.name) {
      message.error('请先填写流程标识与流程名称');
      step.value = 0;
      return;
    }
    if (formMode.value === 'embedded' && embeddedFields.value.length > 0) {
      if (embeddedFormCoreRef.value?.validateAllFieldNames) {
        if (!embeddedFormCoreRef.value.validateAllFieldNames()) {
          step.value = 1;
          return;
        }
      } else {
        for (let i = 0; i < embeddedFields.value.length; i++) {
          const f = embeddedFields.value[i];
          if (!f || f.type === 'divider' || f.type === 'alert') continue;
          const err = validateFieldName(f.name, embeddedFields.value, i);
          if (err) {
            step.value = 1;
            nextTick(() => embeddedFormCoreRef.value?.validateAllFieldNames?.());
            message.error(`表单字段「${f.label || f.name || i + 1}」：${err}`);
            return;
          }
        }
      }
    }
    if (treeNodes.value.length === 0) {
      message.warning('请至少配置一个审批节点');
      step.value = 2;
      return;
    }
    const payload = buildPayload();
    if (isPublish) publishing.value = true;
    else saving.value = true;
    const req = isPublish ? FlowPublish(payload) : FlowSaveDraft(payload);
    req
      .then(() => {
        message.success(isPublish ? '发布成功' : '草稿保存成功');
        showDrawer.value = false;
        emit('reloadTable');
      })
      .finally(() => {
        saving.value = false;
        publishing.value = false;
      });
  }

  function saveDraft() {
    saveOrPublish(false);
  }

  function publish() {
    saveOrPublish(true);
  }

  function loadOptions() {
    dict.loadOptions([
      'approvalCategory',
      'approvalApproverType',
      'approvalSignMode',
      'approvalSelfApproval',
      'approvalEmptyPolicy',
      'approvalRejectStrategy',
    ]);
    return Promise.all([
      FlowApproverOptions()
        .then((res: any) => {
          approverOptions.users = res?.users || [];
          approverOptions.roles = res?.roles || [];
          approverOptions.depts = res?.depts || [];
          approverOptions.dicts = res?.dicts || [];
          approverOptions.bizModules = res?.bizModules || [];
        })
        .catch(() => {}),
      FormOptions()
        .then((res: any) => {
          formOptions.value = res?.list || [];
        })
        .catch(() => {}),
      loadCategories(),
    ]);
  }

  function resetAdvanced(record?: Record<string, any> | null) {
    const parsed = record ? parseAdvancedJson(record.advancedJson) : {};
    const scope = parsed.starterScope || {};
    advanced.starterScope = {
      type: scope.type || 'all',
      userIds: Array.isArray(scope.userIds) ? [...scope.userIds] : [],
      roleIds: Array.isArray(scope.roleIds) ? [...scope.roleIds] : [],
    };
    const perms = parsed.actionPermissions || {};
    advanced.actionPermissions = {
      withdraw: perms.withdraw !== false,
      suspend: perms.suspend !== false,
      urge: perms.urge !== false,
      terminate: perms.terminate !== false,
      resubmit: perms.resubmit !== false,
      recall: perms.recall !== false,
      recallWindowDays: Number(perms.recallWindowDays || 7),
      proxyAudit: perms.proxyAudit !== false,
    };
    selectedBizType.value = parsed.bizBinding?.bizType ? String(parsed.bizBinding.bizType) : null;
  }

  function openModal(record: Record<string, any> | null, defaultCategory = '') {
    showDrawer.value = true;
    selectedNode.value = null;
    nodeDrawerShow.value = false;
    branchDrawerShow.value = false;
    advTab.value = 'starter';
    currentIsNewFlow = !record || !record.id;
    loadOptions();
    if (!record || !record.id) {
      step.value = 0;
      const initialCategory = defaultCategory || categoryOptions.value[0]?.value || '';
      formValue.value = newFlowState({
        flowKey: `flow_${Date.now().toString(36)}`,
        category: initialCategory,
      });
      formMode.value = 'embedded';
      formIdSelected.value = null;
      embeddedFields.value = [];
      treeNodes.value = [];
      resetAdvanced(null);
      return;
    }
    // 编辑已有流程时默认直达「③ 流程设计」画布，方便所见即改（也可随时点顶栏切回 ①②④）
    step.value = 2;
    formValue.value = newFlowState(record);
    const parsedTree = parseTreeJson(record.treeJson);
    treeNodes.value = parsedTree.length > 0 ? parsedTree : legacyNodesToTree(record.nodesJson);
    if (record.formId && Number(record.formId) > 0) {
      formMode.value = 'existing';
      formIdSelected.value = Number(record.formId);
      embeddedFields.value = [];
    } else if (parseFormSchema(record.formSchemaJson).length > 0) {
      formMode.value = 'embedded';
      formIdSelected.value = null;
      embeddedFields.value = parseFormSchema(record.formSchemaJson).map((f) => ({ ...f }));
    } else {
      formMode.value = 'external';
      formIdSelected.value = null;
      embeddedFields.value = [];
    }
    resetAdvanced(record);
  }

  defineExpose({ openModal });
</script>

<style lang="less" scoped>
  .wizard-studio {
    height: 100vh;
    width: 100%;
    display: flex;
    flex-direction: column;
    background: #f4f6f9;
  }

  .wizard-topbar {
    flex: 0 0 56px;
    height: 56px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0 20px;
    background: #ffffff;
    border-bottom: 1px solid #e8ecf2;
  }

  .topbar-left,
  .topbar-right {
    display: flex;
    align-items: center;
    gap: 8px;
    min-width: 220px;
  }

  .topbar-right {
    justify-content: flex-end;
  }

  .topbar-back {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 30px;
    height: 30px;
    border: none;
    border-radius: 6px;
    background: transparent;
    color: #333639;
    cursor: pointer;
  }

  .topbar-back:hover {
    background: #f2f3f5;
  }

  .topbar-title {
    font-size: 15px;
    font-weight: 600;
    color: #1f2329;
  }

  .topbar-key {
    font-family: monospace;
  }

  .topbar-steps {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    padding: 4px;
    background: #f2f4f7;
    border-radius: 8px;
  }

  .step-pill {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    height: 32px;
    padding: 0 14px;
    border: none;
    border-radius: 6px;
    background: transparent;
    font-size: 13px;
    color: #646a73;
    cursor: pointer;
    transition: all 0.15s ease;
  }

  .step-pill:hover {
    color: #1f2329;
  }

  .step-pill-active {
    background: #ffffff;
    color: #2080f0;
    font-weight: 600;
    box-shadow: 0 1px 4px rgba(15, 23, 42, 0.08);
  }

  .step-num {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 18px;
    height: 18px;
    border-radius: 50%;
    font-size: 11px;
    background: #c9cdd4;
    color: #ffffff;
  }

  .step-pill-active .step-num {
    background: #2080f0;
  }

  .wizard-main {
    flex: 1 1 auto;
    min-height: 0;
    overflow: hidden;
    display: flex;
    flex-direction: column;
  }

  /* Step 1 基础设置 */
  .step-basic-bg {
    flex: 1 1 auto;
    overflow-y: auto;
    padding: 28px 24px;
  }

  .step-basic-card {
    max-width: 720px;
    margin: 0 auto;
    padding: 32px 36px;
    background: #ffffff;
    border-radius: 10px;
    box-shadow: 0 2px 12px rgba(15, 23, 42, 0.05);
  }

  .icon-picker-grid {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 8px;
    width: 100%;
  }

  .icon-choice {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 7px 10px;
    border: 1px solid #e4e7ed;
    border-radius: 6px;
    background: #ffffff;
    font-size: 12px;
    color: #333639;
    cursor: pointer;
    transition: all 0.15s ease;
  }

  .icon-choice:hover {
    border-color: #91caff;
    color: #2080f0;
  }

  .icon-choice-active {
    border-color: #2080f0;
    background: #f0f7ff;
    color: #2080f0;
    font-weight: 500;
  }

  .icon-choice-svg {
    font-size: 15px;
  }

  .icon-choice-name {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .wizard-sort-input {
    width: 180px;
  }

  /* Step 2 表单设计 */
  .step-form-wrap {
    flex: 1 1 auto;
    min-height: 0;
    display: flex;
    flex-direction: column;
  }

  .step-form-modebar {
    flex: 0 0 48px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0 20px;
    background: #fafbfc;
    border-bottom: 1px solid #e8ecf2;
  }

  .step-form-core-box {
    flex: 1 1 auto;
    min-height: 0;
  }

  .embedded-core {
    height: 100%;
    border: none;
    border-radius: 0;
  }

  .step-existing-wrap {
    flex: 1 1 auto;
    overflow-y: auto;
    padding: 24px;
  }

  .step-existing-card {
    max-width: 720px;
    margin: 0 auto;
    padding: 24px 28px;
    background: #ffffff;
    border-radius: 10px;
    box-shadow: 0 2px 12px rgba(15, 23, 42, 0.05);
  }

  /* Step 3 画布 */
  .step-canvas-wrap {
    flex: 1 1 auto;
    min-height: 0;
  }

  /* Step 4 高级设置（对齐 GFlow p35-01 左右双栏） */
  .step-adv-wrap {
    flex: 1 1 auto;
    min-height: 0;
    display: flex;
    background: #ffffff;
  }

  .adv-sidebar {
    flex: 0 0 220px;
    width: 220px;
    padding: 16px 12px;
    border-right: 1px solid #e8ecf2;
    background: #fafbfc;
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .adv-nav-item {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 10px 14px;
    border: none;
    border-radius: 6px;
    background: transparent;
    font-size: 13px;
    color: #333639;
    cursor: pointer;
    text-align: left;
  }

  .adv-nav-item:hover {
    background: #eef2f8;
  }

  .adv-nav-active {
    background: #eaf3ff;
    color: #2080f0;
    font-weight: 600;
  }

  .adv-content {
    flex: 1 1 auto;
    overflow-y: auto;
    padding: 28px 36px;
    max-width: 780px;
  }

  .adv-section-title {
    font-size: 15px;
    font-weight: 600;
    color: #1f2329;
    margin-bottom: 16px;
  }

  .adv-group {
    margin-bottom: 18px;
  }

  .adv-field-label {
    font-size: 13px;
    color: #4e5969;
    margin-bottom: 10px;
  }

  .adv-picker {
    margin-top: 10px;
    max-width: 480px;
  }

  .adv-check-list {
    display: flex;
    flex-direction: column;
    gap: 18px;
  }

  .adv-check-item {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .adv-check-title {
    font-size: 14px;
    font-weight: 500;
    color: #1f2329;
  }

  .adv-check-desc {
    padding-left: 24px;
    font-size: 12px;
    color: #8c8c8c;
    line-height: 1.6;
  }

  .adv-recall-row {
    display: flex;
    align-items: center;
    gap: 12px;
  }

  .adv-recall-input {
    width: 120px;
  }

  .biz-alert {
    margin-bottom: 18px;
  }

  .biz-select-form {
    margin-bottom: 8px;
  }

  .biz-contract-box {
    padding: 16px 18px;
    border-radius: 8px;
    border: 1px solid #e4e7ed;
    background: #fafbfc;
  }

  .biz-contract-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: 8px;
    margin-bottom: 8px;
  }

  .biz-contract-title {
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: 14px;
    font-weight: 600;
    color: #1f2329;
  }

  .biz-contract-desc {
    font-size: 13px;
    color: #4e5969;
    line-height: 1.6;
    margin-bottom: 10px;
  }

  .biz-meta-row {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 6px;
    font-size: 12px;
    color: #646a73;
  }

  .biz-meta-label {
    font-weight: 500;
  }

  .biz-meta-sep {
    margin: 0 4px;
    color: #c9cdd4;
  }

  .biz-vars-divider {
    margin: 14px 0 12px;
  }

  .biz-vars-grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 10px;
  }

  .biz-var-item {
    padding: 10px 12px;
    background: #ffffff;
    border: 1px solid #ebedf0;
    border-radius: 6px;
  }

  .biz-var-top {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 6px;
    margin-bottom: 4px;
  }

  .biz-var-label {
    font-size: 13px;
    font-weight: 500;
    color: #1f2329;
  }

  .biz-var-expr {
    font-size: 12px;
    color: #2080f0;
    margin-bottom: 4px;
  }

  .biz-var-desc {
    font-size: 12px;
    color: #8c8c8c;
  }
</style>
