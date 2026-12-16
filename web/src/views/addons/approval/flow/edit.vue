<template>
  <div>
    <n-drawer v-model:show="showModal" :width="dialogWidth" placement="right">
      <n-drawer-content
        :title="formValue.id > 0 ? `编辑流程 #${formValue.id}` : '添加流程'"
        closable
        :native-scrollbar="false"
      >
        <n-spin :show="loading" description="请稍候...">
          <n-form
            ref="formRef"
            :model="formValue"
            :rules="rules"
            :label-placement="settingStore.isMobile ? 'top' : 'left'"
            :label-width="100"
            class="py-2"
          >
            <n-grid cols="1 s:1 m:2 l:2 xl:2 2xl:2" responsive="screen">
              <n-gi>
                <n-form-item label="流程标识" path="flowKey">
                  <n-input v-model:value="formValue.flowKey" placeholder="例如 gov_single_publish" />
                </n-form-item>
              </n-gi>
              <n-gi>
                <n-form-item label="流程名称" path="name">
                  <n-input v-model:value="formValue.name" placeholder="请输入流程名称" />
                </n-form-item>
              </n-gi>
              <n-gi>
                <n-form-item label="分类" path="category">
                  <n-input v-model:value="formValue.category" placeholder="例如 gov" />
                </n-form-item>
              </n-gi>
              <n-gi>
                <n-form-item label="状态" path="status">
                  <n-select
                    v-model:value="formValue.status"
                    :options="flowStatusOptions"
                    placeholder="请选择状态"
                  />
                </n-form-item>
              </n-gi>
              <n-gi>
                <n-form-item label="排序" path="sort">
                  <n-input-number v-model:value="formValue.sort" placeholder="请输入排序" />
                </n-form-item>
              </n-gi>
              <n-gi span="2">
                <n-form-item label="流程描述" path="description">
                  <n-input
                    v-model:value="formValue.description"
                    type="textarea"
                    placeholder="请输入流程描述"
                  />
                </n-form-item>
              </n-gi>
            </n-grid>
          </n-form>

          <n-divider>审批环节</n-divider>
          <n-space vertical>
            <n-empty v-if="formValue.nodes.length === 0" description="暂未配置审批环节" />
            <n-card
              v-for="(node, index) in formValue.nodes"
              :key="node.nodeKey"
              size="small"
              class="node-card"
              :title="`环节 ${index + 1}：${node.name || '未命名'}`"
            >
              <template #header-extra>
                <n-space size="small">
                  <n-button size="small" :disabled="index === 0" @click="moveNode(index, -1)">
                    <template #icon>
                      <n-icon><ArrowUpOutlined /></n-icon>
                    </template>
                    上移
                  </n-button>
                  <n-button
                    size="small"
                    :disabled="index === formValue.nodes.length - 1"
                    @click="moveNode(index, 1)"
                  >
                    <template #icon>
                      <n-icon><ArrowDownOutlined /></n-icon>
                    </template>
                    下移
                  </n-button>
                  <n-button size="small" type="error" @click="removeNode(index)">
                    <template #icon>
                      <n-icon><DeleteOutlined /></n-icon>
                    </template>
                    删除
                  </n-button>
                </n-space>
              </template>
              <n-grid cols="1 s:1 m:2 l:2 xl:2 2xl:2" responsive="screen" :x-gap="12">
                <n-gi>
                  <n-form-item label="节点名称">
                    <n-input v-model:value="node.name" placeholder="例如 初审" />
                  </n-form-item>
                </n-gi>
                <n-gi>
                  <n-form-item label="审批方式">
                    <n-select v-model:value="node.signMode" :options="signModeOptions" />
                  </n-form-item>
                </n-gi>
                <n-gi>
                  <n-form-item label="审批人类型">
                    <n-select v-model:value="node.approverType" :options="approverTypeOptions" />
                  </n-form-item>
                </n-gi>
                <n-gi>
                  <n-form-item v-if="node.approverType === 'role'" label="指定角色">
                    <n-select
                      v-model:value="node.roleIds"
                      multiple
                      filterable
                      :options="roleSelectOptions"
                      placeholder="请选择审批角色"
                    />
                  </n-form-item>
                  <n-form-item v-else label="指定成员">
                    <n-select
                      v-model:value="node.userIds"
                      multiple
                      filterable
                      :options="userSelectOptions"
                      placeholder="请选择审批成员"
                    />
                  </n-form-item>
                </n-gi>
              </n-grid>
            </n-card>
            <n-button type="primary" dashed @click="addNode">
              <template #icon>
                <n-icon><PlusOutlined /></n-icon>
              </template>
              添加审批环节
            </n-button>
          </n-space>

          <n-divider>流程 DSL</n-divider>
          <n-collapse>
            <n-collapse-item title="预览 gflow-engine JSON DSL" name="dsl">
              <pre v-if="formValue.dslJson" class="dsl-preview">{{ formValue.dslJson }}</pre>
              <n-text v-else depth="3">保存后由后端编译生成 gflow-engine JSON DSL</n-text>
            </n-collapse-item>
          </n-collapse>
        </n-spin>
        <template #footer>
          <n-space>
            <n-button @click="closeForm">取消</n-button>
            <n-button type="info" :loading="formBtnLoading" @click="confirmForm">保存</n-button>
          </n-space>
        </template>
      </n-drawer-content>
    </n-drawer>
  </div>
</template>

<script lang="ts" setup>
  import { ref, computed } from 'vue';
  import { useMessage } from 'naive-ui';
  import { ArrowUpOutlined, ArrowDownOutlined, DeleteOutlined, PlusOutlined } from '@vicons/antd';
  import { FlowEdit, FlowView, FlowApproverOptions } from '@/api/addons/approval';
  import { State, newState, rules, FlowNodeState } from './model';
  import { useDictStore } from '@/store/modules/dict';
  import { useProjectSettingStore } from '@/store/modules/projectSetting';
  import { adaModalWidth } from '@/utils/hotgo';

  const emit = defineEmits(['reloadTable']);
  const message = useMessage();
  const settingStore = useProjectSettingStore();
  const dict = useDictStore();
  const loading = ref(false);
  const showModal = ref(false);
  const formValue = ref<State>(newState(null));
  const formRef = ref<any>({});
  const formBtnLoading = ref(false);
  const approverOptions = ref<{ users: any[]; roles: any[] }>({ users: [], roles: [] });

  const dialogWidth = computed(() => adaModalWidth(900));
  const flowStatusOptions = computed(() => dict.getOptionUnRef('approvalFlowStatus') ?? []);
  const signModeOptions = computed(() => dict.getOptionUnRef('approvalSignMode') ?? []);
  const approverTypeOptions = computed(() => dict.getOptionUnRef('approvalApproverType') ?? []);
  const userSelectOptions = computed(() =>
    (approverOptions.value.users || []).map((u) => ({
      label: `${u.name || u.username}${u.username ? '(' + u.username + ')' : ''}`,
      value: u.id,
    }))
  );
  const roleSelectOptions = computed(() =>
    (approverOptions.value.roles || []).map((r) => ({
      label: r.name,
      value: r.id,
    }))
  );

  function addNode() {
    formValue.value.nodes.push({
      nodeKey: `node_${Date.now()}_${formValue.value.nodes.length + 1}`,
      name: '',
      signMode: 1,
      approverType: 'user',
      userIds: [],
      roleIds: [],
    });
  }

  function removeNode(index: number) {
    formValue.value.nodes.splice(index, 1);
  }

  function moveNode(index: number, offset: number) {
    const target = index + offset;
    if (target < 0 || target >= formValue.value.nodes.length) return;
    const nodes = formValue.value.nodes;
    const temp = nodes[target];
    nodes[target] = nodes[index];
    nodes[index] = temp;
  }

  function validateFlow(): string {
    if (!formValue.value.flowKey.trim()) return '流程标识不能为空';
    if (!formValue.value.name.trim()) return '流程名称不能为空';
    if (!formValue.value.nodes.length) return '至少需要配置一个审批环节';
    for (let i = 0; i < formValue.value.nodes.length; i++) {
      const node: FlowNodeState = formValue.value.nodes[i];
      if (!node.name || !node.name.trim()) return `第 ${i + 1} 个审批环节名称不能为空`;
      if (node.approverType === 'role') {
        if (!node.roleIds || node.roleIds.length === 0) return `审批环节「${node.name}」请选择审批角色`;
      } else if (!node.userIds || node.userIds.length === 0) {
        return `审批环节「${node.name}」请选择审批成员`;
      }
    }
    return '';
  }

  function confirmForm(e) {
    e.preventDefault();
    formRef.value.validate((errors) => {
      if (errors) {
        message.error('请填写完整信息');
        return;
      }
      const validateError = validateFlow();
      if (validateError) {
        message.error(validateError);
        return;
      }
      formBtnLoading.value = true;
      FlowEdit({
        id: formValue.value.id,
        flowKey: formValue.value.flowKey,
        name: formValue.value.name,
        category: formValue.value.category,
        description: formValue.value.description,
        nodes: formValue.value.nodes.map((n) => ({
          nodeKey: n.nodeKey,
          name: n.name,
          signMode: n.signMode,
          approverType: n.approverType,
          userIds: n.approverType === 'user' ? n.userIds : [],
          roleIds: n.approverType === 'role' ? n.roleIds : [],
        })),
        status: formValue.value.status,
        sort: formValue.value.sort,
      })
        .then(() => {
          message.success('保存成功');
          closeForm();
          emit('reloadTable');
        })
        .finally(() => {
          formBtnLoading.value = false;
        });
    });
  }

  function closeForm() {
    showModal.value = false;
    loading.value = false;
  }

  function loadApproverOptions() {
    FlowApproverOptions()
      .then((res) => {
        approverOptions.value = {
          users: res?.users ?? [],
          roles: res?.roles ?? [],
        };
      })
      .catch(() => {
        approverOptions.value = { users: [], roles: [] };
      });
  }

  function openModal(state: State | null) {
    showModal.value = true;
    loadApproverOptions();
    if (!state || state.id < 1) {
      formValue.value = newState(null);
      return;
    }
    loading.value = true;
    FlowView({ id: state.id })
      .then((res) => {
        formValue.value = newState(res);
      })
      .finally(() => {
        loading.value = false;
      });
  }

  defineExpose({ openModal });
</script>

<style lang="less" scoped>
  .node-card {
    width: 100%;
  }

  .dsl-preview {
    margin: 0;
    padding: 12px;
    max-height: 320px;
    overflow: auto;
    border-radius: 6px;
    background-color: #f7f8fa;
    font-size: 12px;
    line-height: 1.5;
    white-space: pre-wrap;
    word-break: break-all;
  }
</style>
