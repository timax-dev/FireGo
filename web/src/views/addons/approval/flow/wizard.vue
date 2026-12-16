<template>
  <div>
    <n-drawer v-model:show="showDrawer" :width="dialogWidth" placement="right">
      <n-drawer-content :title="formValue.id > 0 ? `流程设计：${formValue.name}` : '新增流程'" closable :native-scrollbar="false">
        <n-spin :show="loading" description="请稍候...">
          <n-steps :current="step + 1" size="small" class="wizard-steps">
            <n-step title="基础设置" description="名称/标识/分类/图标" />
            <n-step title="表单设置" description="模板/内嵌/外部业务" />
            <n-step title="流程设计" description="审批/抄送/条件分支" />
            <n-step title="高级设置" description="发起范围与流程开关" />
          </n-steps>

          <div class="wizard-body">
            <!-- 步骤 1 基础设置 -->
            <template v-if="step === 0">
              <n-form ref="basicFormRef" :model="formValue" :rules="flowRules" label-placement="left" :label-width="90">
                <n-grid cols="1 s:1 m:2 l:2 xl:2 2xl:2" :x-gap="16">
                  <n-gi>
                    <n-form-item label="流程名称" path="name">
                      <n-input v-model:value="formValue.name" placeholder="请输入流程名称" />
                    </n-form-item>
                  </n-gi>
                  <n-gi>
                    <n-form-item label="流程标识" path="flowKey">
                      <n-input v-model:value="formValue.flowKey" placeholder="如 gov_expense_reimburse" />
                    </n-form-item>
                  </n-gi>
                  <n-gi>
                    <n-form-item label="流程分类">
                      <n-select v-model:value="formValue.category" :options="categoryOptions" filterable />
                    </n-form-item>
                  </n-gi>
                  <n-gi>
                    <n-form-item label="模板图标">
                      <n-select v-model:value="formValue.icon" :options="flowIconOptions" filterable />
                    </n-form-item>
                  </n-gi>
                  <n-gi>
                    <n-form-item label="状态">
                      <n-switch
                        v-model:value="formValue.status"
                        :checked-value="1"
                        :unchecked-value="2"
                      />
                    </n-form-item>
                  </n-gi>
                  <n-gi>
                    <n-form-item label="排序">
                      <n-input-number v-model:value="formValue.sort" class="wizard-full" />
                    </n-form-item>
                  </n-gi>
                  <n-gi span="2">
                    <n-form-item label="流程描述">
                      <n-input v-model:value="formValue.description" type="textarea" :autosize="{ minRows: 2, maxRows: 4 }" placeholder="请输入流程说明" />
                    </n-form-item>
                  </n-gi>
                </n-grid>
              </n-form>
            </template>

            <!-- 步骤 2 表单设置 -->
            <template v-else-if="step === 1">
              <n-radio-group v-model:value="formMode" class="wizard-form-mode">
                <n-space>
                  <n-radio value="existing">选择已有表单模板</n-radio>
                  <n-radio value="embedded">内嵌拖拽设计表单</n-radio>
                  <n-radio value="external">外部业务免表单模式（如 CMS 专用流程）</n-radio>
                </n-space>
              </n-radio-group>

              <template v-if="formMode === 'existing'">
                <n-card size="small" :bordered="false" class="wizard-section">
                  <n-form label-placement="left" :label-width="100">
                    <n-form-item label="表单模板">
                      <n-select
                        v-model:value="formIdSelected"
                        :options="formSelectOptions"
                        filterable
                        placeholder="请选择表单模板"
                      />
                    </n-form-item>
                  </n-form>
                  <FormRenderer
                    v-if="selectedFormSchemaFields.length > 0"
                    :schema="selectedFormSchemaFields"
                    :model-value="{}"
                    mode="preview"
                  />
                  <n-empty v-else description="请选择表单模板查看字段预览" />
                </n-card>
              </template>

              <template v-else-if="formMode === 'embedded'">
                <div class="embedded-designer">
                  <n-card title="字段库" size="small" :bordered="false" class="embedded-library">
                    <n-button
                      v-for="item in fieldLibrary"
                      :key="item.type"
                      size="small"
                      dashed
                      class="embedded-lib-btn"
                      @click="addEmbeddedField(item.type)"
                    >
                      {{ item.label }}
                    </n-button>
                  </n-card>
                  <n-card title="表单字段（拖拽排序）" size="small" :bordered="false" class="embedded-canvas">
                    <n-empty v-if="embeddedFields.length === 0" description="从左侧添加字段" />
                    <Draggable v-else v-model="embeddedFields" item-key="_uid" :animation="150" class="embedded-list">
                      <template #item="{ element, index }">
                        <div
                          class="embedded-item"
                          :class="{ 'embedded-item-active': embeddedSelectedUid === element._uid }"
                          @click="embeddedSelectedUid = element._uid"
                        >
                          <span class="embedded-item-order">{{ index + 1 }}</span>
                          <span class="embedded-item-name">{{ element.label || element.name }}</span>
                          <n-button size="tiny" quaternary type="error" @click.stop="removeEmbeddedField(element._uid)">
                            删除
                          </n-button>
                        </div>
                      </template>
                    </Draggable>
                  </n-card>
                  <n-card title="字段属性与预览" size="small" :bordered="false" class="embedded-props">
                    <template v-if="embeddedSelectedField">
                      <n-form label-placement="top" :model="embeddedSelectedField">
                        <n-form-item label="字段标题">
                          <n-input v-model:value="embeddedSelectedField.label" />
                        </n-form-item>
                        <n-form-item label="字段名（变量名）">
                          <n-input v-model:value="embeddedSelectedField.name" />
                        </n-form-item>
                        <n-form-item label="字段类型">
                          <n-select
                            v-model:value="embeddedSelectedField.type"
                            :options="fieldTypeOptions"
                          />
                        </n-form-item>
                        <n-form-item label="是否必填">
                          <n-switch v-model:value="embeddedSelectedField.required" />
                        </n-form-item>
                        <n-form-item label="占位提示">
                          <n-input v-model:value="embeddedSelectedField.placeholder" />
                        </n-form-item>
                        <template v-if="embeddedHasOptions">
                          <n-form-item label="字典绑定（可选）">
                            <n-select
                              v-model:value="embeddedSelectedField.dictType"
                              :options="dictSelectOptions"
                              clearable
                              filterable
                              placeholder="绑定系统字典数据源"
                            />
                          </n-form-item>
                          <n-form-item label="静态选项">
                            <div class="embedded-option-list">
                              <div
                                v-for="(opt, idx) in embeddedSelectedField.options || []"
                                :key="idx"
                                class="embedded-option-row"
                              >
                                <n-input v-model:value="opt.label" placeholder="选项名" size="small" />
                                <n-input v-model:value="opt.value" placeholder="值" size="small" />
                                <n-button size="tiny" quaternary type="error" @click="removeEmbeddedOption(idx)">
                                  移除
                                </n-button>
                              </div>
                              <n-button size="small" dashed @click="addEmbeddedOption">添加选项</n-button>
                            </div>
                          </n-form-item>
                        </template>
                      </n-form>
                    </template>
                    <n-empty v-else description="点击字段编辑属性" />
                    <n-divider>实时预览</n-divider>
                    <FormRenderer :schema="embeddedFields" :model-value="{}" mode="preview" />
                  </n-card>
                </div>
              </template>

              <template v-else>
                <n-alert type="info" :bordered="false">
                  外部业务免表单模式：流程不绑定动态表单，适用于 CMS 文章发布等已有业务表单的流程，发起与详情由业务插件提供表单数据。
                </n-alert>
              </template>
            </template>

            <!-- 步骤 3 树形流程设计器 -->
            <template v-else-if="step === 2">
              <TreeCanvas
                v-model="treeNodes"
                :selected-id="selectedNode?.id || ''"
                @select="handleSelectNode"
                @remove="handleRemoveNode"
                @add-root="handleAddRoot"
                @add-after="handleAddAfter"
                @add-branch="handleAddBranch"
                @remove-branch="handleRemoveBranch"
                @add-branch-node="handleAddBranchNode"
              />
            </template>

            <!-- 步骤 4 高级设置 -->
            <template v-else>
              <n-card size="small" :bordered="false" class="wizard-section">
                <n-form label-placement="left" :label-width="140">
                  <n-form-item label="发起人范围">
                    <n-select v-model:value="advanced.starterScope.type" :options="starterScopeOptions" />
                  </n-form-item>
                  <n-form-item v-if="advanced.starterScope.type === 'user'" label="指定发起成员">
                    <n-select
                      v-model:value="advanced.starterScope.userIds"
                      :options="userOptions"
                      multiple
                      filterable
                      placeholder="请选择可发起的成员"
                    />
                  </n-form-item>
                  <n-form-item v-if="advanced.starterScope.type === 'role'" label="指定发起角色">
                    <n-select
                      v-model:value="advanced.starterScope.roleIds"
                      :options="roleOptions"
                      multiple
                      filterable
                      placeholder="请选择可发起的角色"
                    />
                  </n-form-item>
                  <n-divider>流程级动作开关</n-divider>
                  <n-grid cols="1 s:2 m:2 l:2 xl:2 2xl:2" :x-gap="12">
                    <n-gi v-for="item in advancedSwitchItems" :key="item.key">
                      <n-form-item :label="item.label" :show-feedback="false">
                        <n-switch v-model:value="advanced.actionPermissions[item.key]" />
                      </n-form-item>
                    </n-gi>
                  </n-grid>
                  <n-form-item label="允许终态收回天数" class="wizard-recall-days">
                    <n-input-number v-model:value="advanced.actionPermissions.recallWindowDays" :min="1" :max="365" />
                  </n-form-item>
                </n-form>
              </n-card>
            </template>
          </div>
        </n-spin>

        <template #footer>
          <div class="wizard-footer">
            <n-space>
              <n-button :disabled="step === 0" @click="step -= 1">上一步</n-button>
              <n-button v-if="step < 3" type="primary" @click="nextStep">下一步</n-button>
            </n-space>
            <n-space>
              <n-button @click="previewJson">查看 JSON DSL</n-button>
              <n-button type="info" :loading="saving" @click="saveDraft">保存草稿</n-button>
              <n-button type="primary" :loading="publishing" @click="publish">发布上线</n-button>
            </n-space>
          </div>
        </template>
      </n-drawer-content>
    </n-drawer>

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

    <n-drawer v-model:show="jsonVisible" :width="jsonWidth" placement="right">
      <n-drawer-content title="流程 JSON DSL 预览" closable :native-scrollbar="false">
        <JsonViewer :value="jsonContent" />
      </n-drawer-content>
    </n-drawer>
  </div>
</template>

<script lang="ts" setup>
  import { computed, reactive, ref } from 'vue';
  import { useMessage } from 'naive-ui';
  import Draggable from 'vuedraggable';
  import { JsonViewer } from 'vue3-json-viewer';
  import 'vue3-json-viewer/dist/vue3-json-viewer.css';
  import { adaModalWidth } from '@/utils/hotgo';
  import { useDictStore } from '@/store/modules/dict';
  import {
    FlowSaveDraft,
    FlowPublish,
    FormOptions,
    FlowApproverOptions,
  } from '@/api/addons/approval';
  import {
    addConditionBranch,
    appendNodeToBranch,
    collectApproverNodes,
    collectNodeIds,
    insertNodeAfter,
    legacyNodesToTree,
    newApproverNode,
    newCCNode,
    newConditionGroup,
    nextNodeId,
    removeConditionBranch,
    removeTreeNode,
    type FlowTreeNode,
    type FormFieldSchema,
  } from '../policy';
  import { fieldLibrary, newField, parseFormSchema } from '../form/model';
  import FormRenderer from '../form/FormRenderer.vue';
  import TreeCanvas from './TreeCanvas.vue';
  import NodeConfigDrawer from './NodeConfigDrawer.vue';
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
  const loading = ref(false);
  const saving = ref(false);
  const publishing = ref(false);
  const step = ref(0);
  const basicFormRef = ref<any>(null);
  const formValue = ref<FlowState>(newFlowState(null));
  const dialogWidth = computed(() => adaModalWidth(1200));

  type EmbeddedField = FormFieldSchema & { _uid?: string };
  let embeddedUidSeq = 0;
  function ensureEmbeddedUid(f: FormFieldSchema): EmbeddedField {
    return { ...f, _uid: (f as EmbeddedField)._uid || `emb_${++embeddedUidSeq}_${Date.now()}` };
  }

  const formMode = ref<'existing' | 'embedded' | 'external'>('external');
  const formIdSelected = ref<number | null>(null);
  const formOptions = ref<Array<Record<string, any>>>([]);
  const embeddedFields = ref<EmbeddedField[]>([]);
  const embeddedSelectedUid = ref('');

  const treeNodes = ref<FlowTreeNode[]>([]);
  const selectedNode = ref<FlowTreeNode | null>(null);
  const selectedNodeModel = computed({
    get: () => selectedNode.value,
    set: (v: FlowTreeNode | null) => {
      selectedNode.value = v;
    },
  });
  const nodeDrawerShow = ref(false);
  const approverOptions = reactive<{ users: any[]; roles: any[]; depts: any[]; dicts: any[] }>({
    users: [],
    roles: [],
    depts: [],
    dicts: [],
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

  const jsonVisible = ref(false);
  const jsonContent = ref<any>({});
  const jsonWidth = computed(() => adaModalWidth(720));

  const categoryOptions = computed(() => {
    const opts = dict.getOptionUnRef('approvalCategory') || [];
    if (opts.length > 0) return opts;
    return [
      { label: '政务审批', value: 'gov' },
      { label: '行政审批', value: 'admin' },
      { label: '人事审批', value: 'hr' },
      { label: '财务审批', value: 'finance' },
      { label: '其他', value: 'other' },
    ];
  });
  const dictSelectOptions = computed(() =>
    (approverOptions.dicts || []).map((d: any) => ({
      label: `${d.label || d.key}（${d.key}）`,
      value: d.key,
    }))
  );
  const userOptions = computed(() =>
    approverOptions.users.map((u: any) => ({ label: u.name || u.username || String(u.id), value: String(u.id) }))
  );
  const roleOptions = computed(() =>
    approverOptions.roles.map((r: any) => ({ label: r.name || String(r.id), value: String(r.id) }))
  );
  const formSelectOptions = computed(() =>
    formOptions.value.map((f: any) => ({ label: `${f.name}（${f.formKey}）`, value: Number(f.id) }))
  );
  const fieldTypeOptions = computed(() => fieldLibrary.map((f) => ({ label: f.label, value: f.type })));
  const starterScopeOptions = [
    { label: '全员可发起', value: 'all' },
    { label: '指定成员', value: 'user' },
    { label: '指定角色', value: 'role' },
  ];
  const advancedSwitchItems = [
    { key: 'withdraw', label: '允许发起人撤回' },
    { key: 'suspend', label: '允许发起人挂起' },
    { key: 'urge', label: '允许发起人催办' },
    { key: 'terminate', label: '允许发起人终止' },
    { key: 'resubmit', label: '允许发起人重新提交' },
    { key: 'recall', label: '允许审批人收回' },
    { key: 'proxyAudit', label: '允许管理员代审' },
  ];

  const selectedFormSchemaFields = computed(() => {
    const found = formOptions.value.find((f: any) => Number(f.id) === Number(formIdSelected.value || 0));
    return parseFormSchema(found?.schemaJson || '[]');
  });
  const embeddedSelectedField = computed(() => {
    if (!embeddedSelectedUid.value) return undefined;
    return embeddedFields.value.find((f) => f._uid === embeddedSelectedUid.value);
  });
  const embeddedHasOptions = computed(() => {
    const t = embeddedSelectedField.value?.type || '';
    return t === 'select' || t === 'radio' || t === 'checkbox';
  });
  const allNodeIds = computed(() => collectNodeIds(treeNodes.value));
  const approverNodeOptions = computed(() => collectApproverNodes(treeNodes.value));
  const formFieldsForNode = computed(() => {
    if (formMode.value === 'existing') return selectedFormSchemaFields.value;
    if (formMode.value === 'embedded') return embeddedFields.value;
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
    treeNodes.value = insertNodeAfter(treeNodes.value, '', node);
    selectedNode.value = node;
    if (type === 'conditionGroup') nodeDrawerShow.value = false;
  }

  function handleAddAfter(targetId: string, type: string) {
    const node = buildNewNode(type);
    treeNodes.value = insertNodeAfter(treeNodes.value, targetId, node);
    selectedNode.value = node;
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
    selectedNode.value = updated;
  }

  function handleRemoveBranch(groupId: string, branchKey: string) {
    const group = findNodeById(treeNodes.value, groupId);
    if (!group || group.type !== 'conditionGroup') return;
    const updated = removeConditionBranch(group, branchKey);
    treeNodes.value = replaceNode(treeNodes.value, updated);
    selectedNode.value = updated;
  }

  function handleAddBranchNode(groupId: string, branchKey: string, type: string) {
    const node = buildNewNode(type);
    treeNodes.value = appendNodeToBranch(treeNodes.value, groupId, branchKey, node);
    selectedNode.value = node;
  }

  function handleSelectNode(node: FlowTreeNode) {
    if (node.type === 'start') return;
    selectedNode.value = JSON.parse(JSON.stringify(node));
    nodeDrawerShow.value = true;
  }

  function handleUpdateNode(updated: FlowTreeNode) {
    if (!updated?.id) return;
    treeNodes.value = replaceNode(treeNodes.value, updated);
    selectedNode.value = updated;
  }

  function addEmbeddedField(type: string) {
    const f = ensureEmbeddedUid(newField(type));
    embeddedFields.value.push(f);
    embeddedSelectedUid.value = f._uid || '';
  }

  function removeEmbeddedField(uid: string) {
    embeddedFields.value = embeddedFields.value.filter((f) => f._uid !== uid);
    if (embeddedSelectedUid.value === uid) {
      embeddedSelectedUid.value = embeddedFields.value[0]?._uid || '';
    }
  }

  function addEmbeddedOption() {
    if (!embeddedSelectedField.value) return;
    if (!embeddedSelectedField.value.options) embeddedSelectedField.value.options = [];
    const idx = embeddedSelectedField.value.options.length + 1;
    embeddedSelectedField.value.options.push({ label: `选项${idx}`, value: `option_${idx}` });
  }

  function removeEmbeddedOption(idx: number) {
    embeddedSelectedField.value?.options?.splice(idx, 1);
  }

  function buildPayload() {
    const formId = formMode.value === 'existing' ? Number(formIdSelected.value || 0) : 0;
    const cleanEmbedded = embeddedFields.value.map(({ _uid, ...rest }) => rest);
    const formSchemaJson =
      formMode.value === 'embedded'
        ? JSON.stringify(cleanEmbedded)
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
      }),
      status: formValue.value.status || 1,
      sort: formValue.value.sort || 0,
    };
  }

  function nextStep() {
    if (step.value === 0) {
      basicFormRef.value?.validate((errors: any) => {
        if (errors) {
          message.error('请填写基础设置信息');
          return;
        }
        if (!formValue.value.treeJson && treeNodes.value.length === 0) {
          // 允许先去步骤 2
        }
        step.value = 1;
      });
      return;
    }
    if (step.value === 2) {
      if (treeNodes.value.length === 0) {
        message.warning('请至少配置一个审批节点');
        return;
      }
    }
    step.value = Math.min(3, step.value + 1);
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

  function saveOrPublish(publish: boolean) {
    if (!formValue.value.flowKey || !formValue.value.name) {
      message.error('请先填写流程标识与流程名称');
      step.value = 0;
      return;
    }
    if (treeNodes.value.length === 0) {
      message.warning('请至少配置一个审批节点');
      step.value = 2;
      return;
    }
    const payload = buildPayload();
    if (publish) publishing.value = true;
    else saving.value = true;
    const req = publish ? FlowPublish(payload) : FlowSaveDraft(payload);
    req
      .then(() => {
        message.success(publish ? '发布成功' : '草稿保存成功');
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
      'approvalEmptyApprover',
      'approvalRejectStrategy',
    ]);
    return Promise.all([
      FlowApproverOptions()
        .then((res: any) => {
          approverOptions.users = res?.users || [];
          approverOptions.roles = res?.roles || [];
          approverOptions.depts = res?.depts || [];
          approverOptions.dicts = res?.dicts || [];
        })
        .catch(() => {}),
      FormOptions()
        .then((res: any) => {
          formOptions.value = res?.list || [];
        })
        .catch(() => {}),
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
  }

  function openModal(record: Record<string, any> | null) {
    showDrawer.value = true;
    step.value = 0;
    selectedNode.value = null;
    nodeDrawerShow.value = false;
    embeddedSelectedUid.value = '';
    loadOptions();
    if (!record || !record.id) {
      formValue.value = newFlowState(null);
      formMode.value = 'external';
      formIdSelected.value = null;
      embeddedFields.value = [];
      treeNodes.value = [];
      resetAdvanced(null);
      return;
    }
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
      embeddedFields.value = parseFormSchema(record.formSchemaJson).map((f) => ensureEmbeddedUid(f));
      if (embeddedFields.value.length > 0) embeddedSelectedUid.value = embeddedFields.value[0]._uid || '';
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
  .wizard-steps {
    margin-bottom: 16px;
  }

  .wizard-body {
    min-height: 360px;
  }

  .wizard-full {
    width: 100%;
  }

  .wizard-section {
    margin-bottom: 12px;
  }

  .wizard-form-mode {
    margin-bottom: 12px;
  }

  .embedded-designer {
    display: flex;
    align-items: flex-start;
    gap: 10px;
  }

  .embedded-library {
    flex: 0 0 150px;
    width: 150px;
  }

  .embedded-lib-btn {
    margin-bottom: 6px;
    width: 100%;
  }

  .embedded-canvas {
    flex: 0 0 250px;
    width: 250px;
  }

  .embedded-props {
    flex: 1 1 auto;
    min-width: 0;
  }

  .embedded-list {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .embedded-item {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 6px 8px;
    border: 1px solid #efeff5;
    border-radius: 4px;
    cursor: pointer;
  }

  .embedded-item-active {
    border-color: #2d8cf0;
    background: #f0faff;
  }

  .embedded-item-order {
    font-size: 12px;
    color: #999;
  }

  .embedded-item-name {
    flex: 1 1 auto;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .wizard-recall-days {
    margin-top: 12px;
  }

  .wizard-footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: 8px;
  }

  .embedded-option-list {
    display: flex;
    flex-direction: column;
    gap: 6px;
    width: 100%;
  }

  .embedded-option-row {
    display: flex;
    align-items: center;
    gap: 6px;
  }
</style>
