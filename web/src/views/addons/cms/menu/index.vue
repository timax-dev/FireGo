<template>
  <div>
    <div class="n-layout-page-header">
      <n-card :bordered="false" title="栏目管理">
        管理政务门户栏目树、导航展示与栏目级发布审批策略
      </n-card>
    </div>

    <n-grid cols="1 s:1 m:1 l:3 xl:3 2xl:3" responsive="screen" :x-gap="12">
      <n-gi span="1">
        <n-card :segmented="{ content: true }" :bordered="false" size="small" class="proCard">
          <template #header>
            <n-space :size="8" wrap>
              <n-button
                v-if="hasPermission(['/cms/menu/edit'])"
                type="info"
                @click="startAdd(null)"
              >
                <template #icon>
                  <n-icon size="14">
                    <PlusOutlined />
                  </n-icon>
                </template>
                添加栏目
              </n-button>
              <n-button
                v-if="hasPermission(['/cms/menu/edit'])"
                type="info"
                :disabled="!selectedItem"
                @click="startAdd(selectedItem)"
              >
                <template #icon>
                  <n-icon size="14">
                    <PlusOutlined />
                  </n-icon>
                </template>
                添加子栏目
              </n-button>
              <n-button type="primary" @click="toggleExpandAll">
                <template #icon>
                  <n-icon size="14">
                    <AlignLeftOutlined />
                  </n-icon>
                </template>
                全部{{ isAllExpanded ? '收起' : '展开' }}
              </n-button>
            </n-space>
          </template>

          <div class="cms-menu-panel">
            <div class="cms-menu-panel__filters">
              <n-input
                v-model:value="query.keyword"
                size="small"
                clearable
                placeholder="搜索栏目名称或编码"
                class="cms-menu-panel__keyword"
                @keyup.enter="loadTree"
                @clear="loadTree"
              >
                <template #suffix>
                  <n-icon size="16" class="cms-menu-panel__search-icon" @click="loadTree">
                    <SearchOutlined />
                  </n-icon>
                </template>
              </n-input>
              <n-select
                v-model:value="query.status"
                size="small"
                clearable
                placeholder="状态"
                :options="statusOptions"
                class="cms-menu-panel__status"
                @update:value="loadTree"
              />
            </div>

            <div class="cms-menu-panel__tree">
              <n-spin :show="loading">
                <n-tree
                  block-line
                  :data="treeData"
                  :expanded-keys="expandedKeys"
                  :selected-keys="selectedKeys"
                  :render-suffix="renderSuffix"
                  key-field="id"
                  label-field="name"
                  children-field="children"
                  class="cms-menu-tree"
                  @update:selected-keys="onSelectTree"
                  @update:expanded-keys="onExpandedKeys"
                />
                <n-empty
                  v-if="!loading && !treeData.length"
                  description="暂无栏目"
                  class="cms-menu-panel__empty"
                />
              </n-spin>
            </div>
          </div>
        </n-card>
      </n-gi>

      <n-gi span="2">
        <n-card :segmented="{ content: true }" :bordered="false" size="small" class="proCard">
          <template #header>
            <n-space>
              <n-icon size="18">
                <FormOutlined />
              </n-icon>
              <span>{{ formTitle }}</span>
            </n-space>
          </template>

          <n-result
            v-if="!formVisible"
            status="info"
            title="提示"
            description="从左侧栏目树选择一项进行编辑，或点击「添加栏目」新建"
          />

          <n-spin v-else :show="formLoading" description="请稍候...">
            <n-form
              ref="formRef"
              :model="formValue"
              :rules="rules"
              label-placement="left"
              :label-width="100"
              class="cms-menu-form"
            >
              <n-grid cols="1 s:1 m:2 l:2 xl:2 2xl:2" responsive="screen" :x-gap="18">
                <n-gi span="2">
                  <n-form-item label="上级栏目" path="pid">
                    <n-tree-select
                      v-model:value="parentPid"
                      key-field="id"
                      label-field="name"
                      default-expand-all
                      filterable
                      clearable
                      :options="menuTreeOptions"
                      placeholder="不选择则为顶级栏目"
                    />
                  </n-form-item>
                </n-gi>
                <n-gi>
                  <n-form-item label="栏目名称" path="name">
                    <n-input v-model:value="formValue.name" placeholder="例如 通知公告" />
                  </n-form-item>
                </n-gi>
                <n-gi>
                  <n-form-item label="栏目编码" path="code">
                    <n-input v-model:value="formValue.code" placeholder="例如 gov_notice" />
                  </n-form-item>
                </n-gi>
                <n-gi>
                  <n-form-item label="栏目类型" path="menuType">
                    <n-select v-model:value="formValue.menuType" :options="menuTypeOptions" />
                  </n-form-item>
                </n-gi>
                <n-gi>
                  <n-form-item label="链接地址" path="linkUrl">
                    <n-input v-model:value="formValue.linkUrl" placeholder="外链栏目可填写链接" />
                  </n-form-item>
                </n-gi>
                <n-gi>
                  <n-form-item label="图标" path="icon">
                    <n-input v-model:value="formValue.icon" placeholder="可选图标名称" />
                  </n-form-item>
                </n-gi>
                <n-gi>
                  <n-form-item label="审批策略" path="needApproval">
                    <n-select
                      v-model:value="formValue.needApproval"
                      :options="needApprovalOptions"
                    />
                  </n-form-item>
                </n-gi>
                <n-gi>
                  <n-form-item label="覆盖审批流" path="approvalFlowKey">
                    <n-select
                      v-model:value="formValue.approvalFlowKey"
                      clearable
                      filterable
                      :options="flowOptions"
                      :placeholder="
                        approvalMeta.approvalEnabled ? '留空则跟随站点配置' : approvalMeta.message
                      "
                    />
                  </n-form-item>
                </n-gi>
                <n-gi>
                  <n-form-item label="导航显示" path="showInNav">
                    <n-switch
                      v-model:value="formValue.showInNav"
                      :checked-value="1"
                      :unchecked-value="0"
                    />
                  </n-form-item>
                </n-gi>
                <n-gi>
                  <n-form-item label="排序" path="sort">
                    <n-input-number
                      v-model:value="formValue.sort"
                      placeholder="请输入排序"
                      class="cms-menu-form__number"
                    />
                  </n-form-item>
                </n-gi>
                <n-gi>
                  <n-form-item label="状态" path="status">
                    <n-select v-model:value="formValue.status" :options="statusOptions" />
                  </n-form-item>
                </n-gi>
                <n-gi span="2">
                  <n-form-item label="备注" path="remark">
                    <n-input
                      v-model:value="formValue.remark"
                      type="textarea"
                      placeholder="请输入备注"
                    />
                  </n-form-item>
                </n-gi>
              </n-grid>

              <n-space class="cms-menu-form__actions">
                <n-button type="primary" :loading="saving" @click="submitForm">
                  {{ formValue.id > 0 ? '保存修改' : '保存' }}
                </n-button>
                <n-button @click="resetForm">{{ formValue.id > 0 ? '重置' : '取消' }}</n-button>
                <n-button
                  v-if="formValue.id > 0"
                  type="error"
                  secondary
                  @click="handleDelete"
                >
                  删除
                </n-button>
              </n-space>
            </n-form>
          </n-spin>
        </n-card>
      </n-gi>
    </n-grid>
  </div>
</template>

<script lang="ts" setup>
  import { computed, h, onMounted, reactive, ref } from 'vue';
  import { NTag, useDialog, useMessage } from 'naive-ui';
  import {
    AlignLeftOutlined,
    FormOutlined,
    PlusOutlined,
    SearchOutlined,
  } from '@vicons/antd';
  import { usePermission } from '@/hooks/web/usePermission';
  import { useDictStore } from '@/store/modules/dict';
  import {
    MenuTree,
    MenuView,
    MenuEdit,
    MenuDelete,
    MenuOptions,
    ConfigMeta,
  } from '@/api/addons/cms';
  import { State, newState, rules, loadOptions } from './model';

  const dialog = useDialog();
  const message = useMessage();
  const { hasPermission } = usePermission();
  const dict = useDictStore();

  const loading = ref(false);
  const formLoading = ref(false);
  const saving = ref(false);
  const treeData = ref<any[]>([]);
  const expandedKeys = ref<any[]>([]);
  const selectedKeys = ref<any[]>([]);
  const selectedItem = ref<any>(null);
  const formVisible = ref(false);
  const formRef = ref<any>(null);
  const formValue = ref<State>(newState(null));
  const menuTreeOptions = ref<any[]>([]);
  const approvalMeta = ref<{ approvalEnabled: boolean; flows: any[]; message: string }>({
    approvalEnabled: false,
    flows: [],
    message: '',
  });
  const query = reactive<Recordable>({ keyword: '', status: null });

  const statusOptions = computed(() => dict.getOptionUnRef('sys_normal_disable') ?? []);
  const menuTypeOptions = computed(() => dict.getOptionUnRef('cmsMenuType') ?? []);
  const needApprovalOptions = computed(() => dict.getOptionUnRef('cmsNeedApproval') ?? []);
  const flowOptions = computed(() =>
    (approvalMeta.value.flows || []).map((flow) => ({
      label: `${flow.name}（${flow.flowKey}）`,
      value: flow.flowKey,
    }))
  );
  const parentPid = computed<number | null>({
    get: () => (formValue.value.pid && formValue.value.pid > 0 ? formValue.value.pid : null),
    set: (val) => {
      formValue.value.pid = val ? Number(val) : 0;
    },
  });

  const formTitle = computed(() => {
    if (!formVisible.value) return '编辑栏目';
    if (formValue.value.id > 0) {
      return `编辑栏目：${formValue.value.name || ''} #${formValue.value.id}`;
    }
    return formValue.value.pid > 0 ? '添加子栏目' : '添加栏目';
  });

  function walkNodes(nodes: any[], fn: (node: any) => void) {
    for (const node of nodes || []) {
      if (!node) continue;
      fn(node);
      if (Array.isArray(node.children) && node.children.length) {
        walkNodes(node.children, fn);
      }
    }
  }

  function collectExpandableKeys(nodes: any[]): any[] {
    const keys: any[] = [];
    walkNodes(nodes, (node) => {
      if (Array.isArray(node.children) && node.children.length > 0) {
        keys.push(node.id);
      }
    });
    return keys;
  }

  const expandableKeys = computed(() => collectExpandableKeys(treeData.value));
  const isAllExpanded = computed(() => {
    if (!expandableKeys.value.length) return false;
    const expanded = new Set(expandedKeys.value);
    return expandableKeys.value.every((key) => expanded.has(key));
  });

  function toggleExpandAll() {
    expandedKeys.value = isAllExpanded.value ? [] : [...expandableKeys.value];
  }

  function onExpandedKeys(keys: any[]) {
    expandedKeys.value = keys || [];
  }

  // 节点后缀状态/类型标签
  function renderSuffix({ option }: { option: any }) {
    const tags: any[] = [];
    if (option.menuType) {
      tags.push(
        h(
          NTag,
          { size: 'tiny', bordered: false, type: option.menuType === 2 ? 'info' : 'default' },
          () => dict.getLabel('cmsMenuType', option.menuType) || '-'
        )
      );
    }
    if (option.status !== undefined && option.status !== null) {
      tags.push(
        h(
          NTag,
          {
            size: 'tiny',
            bordered: false,
            type: option.status === 1 ? 'success' : 'default',
          },
          () => dict.getLabel('sys_normal_disable', option.status) || '-'
        )
      );
    }
    return tags;
  }

  async function loadTree() {
    loading.value = true;
    try {
      const params: Recordable = {};
      if (query.keyword && String(query.keyword).trim()) params.keyword = String(query.keyword).trim();
      if (query.status) params.status = query.status;
      const data = await MenuTree(params);
      treeData.value = data?.list || [];
      expandedKeys.value = collectExpandableKeys(treeData.value);
      if (selectedKeys.value.length) {
        const exists = findNodeById(treeData.value, selectedKeys.value[0]);
        if (!exists) {
          selectedKeys.value = [];
          selectedItem.value = null;
          formVisible.value = false;
        }
      }
    } finally {
      loading.value = false;
    }
  }

  function findNodeById(nodes: any[], id: number): any {
    for (const node of nodes || []) {
      if (node.id === id) return node;
      if (node.children?.length) {
        const found = findNodeById(node.children, id);
        if (found) return found;
      }
    }
    return null;
  }

  async function loadAuxiliary() {
    try {
      const res = await MenuOptions();
      menuTreeOptions.value = res?.list ?? [];
    } catch {
      menuTreeOptions.value = [];
    }
    try {
      const res = await ConfigMeta();
      approvalMeta.value = {
        approvalEnabled: !!res?.approvalEnabled,
        flows: res?.flows ?? [],
        message: res?.message ?? '',
      };
    } catch {
      approvalMeta.value = { approvalEnabled: false, flows: [], message: '' };
    }
  }

  function onSelectTree(keys: any[], options: any[]) {
    if (!keys || !keys.length) return;
    const option = options?.[0];
    selectedKeys.value = [keys[0]];
    selectedItem.value = option || findNodeById(treeData.value, Number(keys[0]));
    if (selectedItem.value?.id) {
      loadDetail(Number(selectedItem.value.id));
    }
  }

  function loadDetail(id: number) {
    formVisible.value = true;
    formLoading.value = true;
    MenuView({ id })
      .then((res) => {
        formValue.value = newState(res);
      })
      .catch(() => {
        // 错误由全局拦截器提示
      })
      .finally(() => {
        formLoading.value = false;
      });
  }

  function startAdd(parent: any | null) {
    formValue.value = newState(null);
    if (parent?.id) {
      formValue.value.pid = parent.id;
    }
    formVisible.value = true;
    formRef.value?.restoreValidation?.();
  }

  function resetForm() {
    if (formValue.value.id > 0 && selectedItem.value?.id) {
      loadDetail(Number(selectedItem.value.id));
    } else {
      formVisible.value = false;
      formValue.value = newState(null);
    }
  }

  function submitForm() {
    formRef.value?.validate(async (errors: any) => {
      if (errors) {
        message.error('请填写完整信息');
        return;
      }
      saving.value = true;
      try {
        await MenuEdit({
          id: formValue.value.id,
          pid: formValue.value.pid || 0,
          name: formValue.value.name,
          code: formValue.value.code,
          menuType: formValue.value.menuType,
          linkUrl: formValue.value.linkUrl,
          icon: formValue.value.icon,
          needApproval: formValue.value.needApproval,
          approvalFlowKey: formValue.value.approvalFlowKey || '',
          showInNav: formValue.value.showInNav,
          sort: formValue.value.sort,
          status: formValue.value.status,
          remark: formValue.value.remark,
        });
        message.success(formValue.value.id > 0 ? '保存成功' : '添加成功');
        const editingId = formValue.value.id;
        await loadTree();
        await loadAuxiliary();
        if (editingId > 0) {
          const node = findNodeById(treeData.value, editingId);
          if (node) {
            selectedKeys.value = [editingId];
            selectedItem.value = node;
            loadDetail(editingId);
          }
        } else {
          formVisible.value = false;
          selectedKeys.value = [];
          selectedItem.value = null;
          formValue.value = newState(null);
        }
      } catch {
        // 错误由全局拦截器提示
      } finally {
        saving.value = false;
      }
    });
  }

  function handleDelete() {
    const id = formValue.value.id;
    if (!id) return;
    dialog.warning({
      title: '警告',
      content: `确定删除栏目「${formValue.value.name}」吗？`,
      positiveText: '确定',
      negativeText: '取消',
      onPositiveClick: async () => {
        try {
          await MenuDelete({ id });
          message.success('删除成功');
          formVisible.value = false;
          selectedKeys.value = [];
          selectedItem.value = null;
          formValue.value = newState(null);
          await loadTree();
          await loadAuxiliary();
        } catch {
          // 错误由全局拦截器提示
        }
      },
    });
  }

  onMounted(() => {
    loadOptions();
    loadAuxiliary();
    loadTree();
  });
</script>

<style lang="less" scoped>
  .cms-menu-panel {
    display: flex;
    flex-direction: column;
    gap: 10px;

    &__filters {
      display: flex;
      align-items: center;
      flex-wrap: wrap;
      gap: 8px;
    }

    &__keyword {
      flex: 1 1 150px;
      min-width: 120px;
    }

    &__status {
      width: 110px;
      flex: 0 0 auto;
    }

    &__search-icon {
      cursor: pointer;
      color: #888;
    }

    &__tree {
      min-height: 200px;
    }

    &__empty {
      padding: 40px 0;
    }
  }

  .cms-menu-tree {
    max-height: 620px;
    overflow: auto;
  }

  .cms-menu-form {
    padding: 4px 0;

    &__number {
      width: 100%;
    }

    &__actions {
      margin-top: 8px;
    }
  }
</style>
