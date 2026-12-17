<template>
  <div>
    <n-grid cols="1 s:1 m:4 l:4 xl:4 2xl:4" responsive="screen" :x-gap="12">
      <n-gi span="1">
        <n-card :segmented="{ content: true }" :bordered="false" size="small" class="proCard category-card">
          <template #header>
            <n-space justify="space-between" align="center" class="category-card-head">
              <n-space :size="6" align="center">
                <n-icon size="16" class="category-card-icon">
                  <FolderOutlined />
                </n-icon>
                <span class="category-card-title">流程分类</span>
              </n-space>
              <n-button size="tiny" quaternary @click="toggleCategoryExpand">
                {{ categoryExpandedKeys.length ? '收起' : '展开' }}
              </n-button>
            </n-space>
          </template>
          <n-input
            v-model:value="categoryKeyword"
            size="small"
            clearable
            placeholder="搜索分类名称/编码"
            class="category-search"
          >
            <template #prefix>
              <n-icon><SearchOutlined /></n-icon>
            </template>
          </n-input>
          <div class="category-tree-wrap">
            <n-spin :show="categoryLoading" description="加载分类...">
              <n-tree
                v-if="categoryTreeData.length > 0"
                block-line
                :data="categoryTreeData"
                :expanded-keys="categoryExpandedKeys"
                :selected-keys="categorySelectedKeys"
                :render-suffix="renderCategorySuffix"
                key-field="id"
                label-field="name"
                children-field="children"
                class="category-tree"
                @update:selected-keys="onCategorySelect"
                @update:expanded-keys="onCategoryExpanded"
              />
              <n-empty
                v-else-if="!categoryLoading"
                description="暂无流程分类"
                class="category-empty"
              />
            </n-spin>
          </div>
          <div class="category-tip">选择左侧分类筛选右侧流程；点击节点右侧 ··· 可新增子类、编辑、上移、下移或删除。</div>
        </n-card>
      </n-gi>

      <n-gi span="1 m:3 l:3 xl:3 2xl:3">
        <n-card :bordered="false" class="proCard">
          <n-tabs
            v-model:value="statusTab"
            type="line"
            class="flow-status-tabs"
            @update:value="handleStatusTabChange"
          >
            <n-tab-pane name="enabled">
              <template #tab>启用中</template>
            </n-tab-pane>
            <n-tab-pane name="disabled">
              <template #tab>已停用</template>
            </n-tab-pane>
          </n-tabs>
          <BasicForm
            ref="searchFormRef"
            @register="register"
            @submit="reloadTable"
            @reset="reloadTable"
            @keyup.enter="reloadTable"
          />
          <BasicTable
            ref="actionRef"
            :columns="flowColumns"
            :request="loadDataTable"
            :row-key="(row) => row.id"
            :actionColumn="actionColumn"
            :scroll-x="scrollX"
            :resizeHeightOffset="-10000"
          >
            <template #tableTitle>
              <n-space align="center">
                <n-button
                  v-if="hasPermission(['/approval/flow/edit'])"
                  type="primary"
                  class="min-left-space"
                  @click="addFlow"
                >
                  <template #icon>
                    <n-icon><PlusOutlined /></n-icon>
                  </template>
                  添加流程
                </n-button>
                <n-button
                  v-if="hasPermission(['/approval/flow/import'])"
                  type="info"
                  @click="openImport"
                >
                  导入 JSON
                </n-button>
                <n-tag v-if="selectedCategoryCode" size="small" type="info" :bordered="false">
                  当前分类：{{ selectedCategoryName }}
                </n-tag>
              </n-space>
            </template>
          </BasicTable>
        </n-card>
      </n-gi>
    </n-grid>

    <Wizard ref="wizardRef" @reloadTable="handleFlowChanged" />
    <VersionsDrawer v-model:show="versionsVisible" :flow-key="versionsFlowKey" />
    <ActiveInstancesDrawer
      v-model:show="activeInstancesVisible"
      :flow-key="activeInstancesFlowKey"
      :flow-name="activeInstancesFlowName"
      @changed="handleFlowChanged"
    />
    <CategoryDrawer ref="categoryDrawerRef" :tree="categoryTree" @saved="handleCategorySaved" />
    <n-drawer v-model:show="importVisible" :width="importWidth" placement="right">
      <n-drawer-content title="导入流程 JSON" closable :native-scrollbar="false">
        <n-form label-placement="top">
          <n-form-item label="JSON 数据">
            <n-input
              v-model:value="importData"
              type="textarea"
              :autosize="{ minRows: 12, maxRows: 24 }"
              placeholder="粘贴导出的流程 JSON"
            />
          </n-form-item>
        </n-form>
        <template #footer>
          <n-space>
            <n-button @click="importVisible = false">取消</n-button>
            <n-button type="primary" :loading="importing" @click="submitImport">导入</n-button>
          </n-space>
        </template>
      </n-drawer-content>
    </n-drawer>
  </div>
</template>

<script lang="ts" setup>
  import { h, reactive, ref, computed, onMounted } from 'vue';
  import { NButton, NDropdown, NIcon, NTag, useDialog, useMessage } from 'naive-ui';
  import { BasicTable, TableAction } from '@/components/Table';
  import { BasicForm, useForm } from '@/components/Form/index';
  import { usePermission } from '@/hooks/web/usePermission';
  import {
    ArrowDownOutlined,
    ArrowUpOutlined,
    DeleteOutlined,
    EditOutlined,
    EllipsisOutlined,
    FolderOutlined,
    PlusOutlined,
    SearchOutlined,
  } from '@vicons/antd';
  import {
    FlowCategoryDelete,
    FlowCategoryEdit,
    FlowCategoryList,
    FlowCopy,
    FlowDelete,
    FlowExport,
    FlowImport,
    FlowList,
    FlowStatus,
  } from '@/api/addons/approval';
  import { adaModalWidth, adaTableScrollX } from '@/utils/hotgo';
  import {
    ensureCategoryParentExpanded,
    filterCategoryTree,
    type ApprovalCategoryNode,
  } from '../policy';
  import {
    flowColumns,
    flowSchemas,
    loadFlowOptions,
    type FlowState,
  } from './model';
  import Wizard from './wizard.vue';
  import VersionsDrawer from './VersionsDrawer.vue';
  import CategoryDrawer from './CategoryDrawer.vue';
  import ActiveInstancesDrawer from './ActiveInstancesDrawer.vue';

  const dialog = useDialog();
  const message = useMessage();
  const { hasPermission } = usePermission();
  const actionRef = ref();
  const searchFormRef = ref<any>({});
  const wizardRef = ref();
  const categoryDrawerRef = ref();
  const versionsVisible = ref(false);
  const versionsFlowKey = ref('');
  const activeInstancesVisible = ref(false);
  const activeInstancesFlowKey = ref('');
  const activeInstancesFlowName = ref('');
  const statusTab = ref<'enabled' | 'disabled'>('enabled');
  const importVisible = ref(false);
  const importing = ref(false);
  const importData = ref('');
  const importWidth = computed(() => adaModalWidth(760));

  const canManageCategory = computed(() => hasPermission(['/approval/flow/categoryEdit']));
  const canDeleteCategory = computed(() => hasPermission(['/approval/flow/categoryDelete']));

  // ==================== 流程分类树 ====================
  const categories = ref<ApprovalCategoryNode[]>([]);
  const categoryTree = ref<ApprovalCategoryNode[]>([]);
  const categoryLoading = ref(false);
  const categoryKeyword = ref('');
  const categoryExpandedKeys = ref<any[]>([]);
  const categorySelectedId = ref(0);
  const categorySorting = ref(false);
  const lastCreateParentId = ref(0);
  let categoryExpandInitialized = false;

  const categoryIdMap = computed(() => {
    const map = new Map<number, ApprovalCategoryNode>();
    for (const item of categories.value || []) {
      if (item) map.set(Number(item.id), item);
    }
    return map;
  });

  // 记录每个分类在同级中的位置，用于上移/下移排序与边界禁用判断。
  const categorySiblingIndex = computed(() => {
    const map = new Map<number, { siblings: ApprovalCategoryNode[]; index: number }>();
    const walk = (list: ApprovalCategoryNode[]) => {
      (list || []).forEach((node, index) => {
        if (!node) return;
        map.set(Number(node.id), { siblings: list, index });
        if (node.children?.length) walk(node.children);
      });
    };
    walk(categoryTree.value);
    return map;
  });

  const allCategoryTotal = computed(() =>
    (categoryTree.value || []).reduce((sum, node) => sum + Number(node?.totalFlowCount || 0), 0)
  );

  const fullCategoryTree = computed<ApprovalCategoryNode[]>(() => [
    {
      id: 0,
      pid: 0,
      name: '全部流程',
      code: '',
      sort: -1,
      flowCount: allCategoryTotal.value,
      totalFlowCount: allCategoryTotal.value,
      children: categoryTree.value,
    },
  ]);

  const categoryTreeData = computed(() =>
    filterCategoryTree(fullCategoryTree.value, categoryKeyword.value)
  );
  const categorySelectedKeys = computed(() => [categorySelectedId.value]);
  const selectedCategory = computed(
    () => categoryIdMap.value.get(Number(categorySelectedId.value)) || null
  );
  const selectedCategoryCode = computed(() => selectedCategory.value?.code || '');
  const selectedCategoryName = computed(() =>
    categorySelectedId.value ? selectedCategory.value?.name || '' : '全部流程'
  );

  function collectExpandableIds(nodes: ApprovalCategoryNode[]): number[] {
    const out: number[] = [];
    const walk = (list: ApprovalCategoryNode[]) => {
      for (const node of list || []) {
        if (!node) continue;
        if (Array.isArray(node.children) && node.children.length > 0) {
          out.push(Number(node.id));
          walk(node.children);
        }
      }
    };
    walk(nodes || []);
    return out;
  }

  function loadCategories() {
    categoryLoading.value = true;
    return FlowCategoryList()
      .then((res) => {
        const list = (res?.list || []) as ApprovalCategoryNode[];
        const tree = (res?.tree || []) as ApprovalCategoryNode[];
        categories.value = list;
        categoryTree.value = tree;
        const expandable = [0, ...collectExpandableIds(tree)];
        if (!categoryExpandInitialized) {
          categoryExpandedKeys.value = expandable;
          categoryExpandInitialized = true;
        } else {
          const valid = new Set(expandable);
          const preserved = categoryExpandedKeys.value
            .map((key) => Number(key))
            .filter((key) => valid.has(key));
          categoryExpandedKeys.value = Array.from(new Set([0, ...preserved]));
        }
        if (
          categorySelectedId.value &&
          !list.some((item) => Number(item.id) === Number(categorySelectedId.value))
        ) {
          categorySelectedId.value = 0;
        }
      })
      .catch(() => {
        categories.value = [];
        categoryTree.value = [];
      })
      .finally(() => {
        categoryLoading.value = false;
      });
  }

  function toggleCategoryExpand() {
    if (categoryExpandedKeys.value.length > 0) {
      categoryExpandedKeys.value = [];
    } else {
      categoryExpandedKeys.value = [0, ...collectExpandableIds(categoryTree.value)];
    }
  }

  function onCategoryExpanded(keys: any[]) {
    categoryExpandedKeys.value = keys || [];
  }

  function onCategorySelect(keys: any[]) {
    // 再次点击当前节点时 n-tree 可能回传空数组，保持当前筛选而不是退回全部流程。
    if (!keys || keys.length === 0) return;
    const id = Number(keys[0]);
    if (id === categorySelectedId.value) return;
    categorySelectedId.value = id;
    reloadTable();
  }

  function menuIcon(icon: any) {
    return () => h(NIcon, null, { default: () => h(icon) });
  }

  function buildCategoryMenu(option: any) {
    const id = Number(option?.id || 0);
    if (id === 0) {
      if (!canManageCategory.value) return [];
      return [{ label: '新增一级分类', key: 'add-root', icon: menuIcon(PlusOutlined) }];
    }
    if (!canManageCategory.value && !canDeleteCategory.value) return [];
    const pos = categorySiblingIndex.value.get(id);
    const canUp = !!pos && pos.index > 0;
    const canDown = !!pos && pos.index < pos.siblings.length - 1;
    const options: any[] = [];
    if (canManageCategory.value) {
      options.push(
        { label: '新增子分类', key: 'add-child', icon: menuIcon(PlusOutlined) },
        { label: '编辑分类', key: 'edit', icon: menuIcon(EditOutlined) },
        { type: 'divider', key: 'sort-divider' },
        {
          label: '上移',
          key: 'move-up',
          icon: menuIcon(ArrowUpOutlined),
          disabled: !canUp || categorySorting.value,
        },
        {
          label: '下移',
          key: 'move-down',
          icon: menuIcon(ArrowDownOutlined),
          disabled: !canDown || categorySorting.value,
        }
      );
    }
    if (canDeleteCategory.value) {
      if (options.length > 0) options.push({ type: 'divider', key: 'delete-divider' });
      options.push({ label: '删除分类', key: 'delete', icon: menuIcon(DeleteOutlined) });
    }
    return options;
  }

  function renderCategorySuffix({ option }: { option: any }) {
    const items: any[] = [];
    if (Number(option?.id) > 0 && (option?.isExternal || option?.effectiveExternal)) {
      items.push(
        h(
          NTag as any,
          {
            size: 'tiny',
            bordered: false,
            type: 'warning',
            title: '外部业务分类：该分类及子分类下流程不出现在「发起申请」页',
          },
          { default: () => '外部' }
        )
      );
    }
    const count = Number(option?.totalFlowCount ?? 0);
    if (Number.isFinite(count) && (count > 0 || Number(option?.id) === 0)) {
      items.push(
        h(
          NTag as any,
          { size: 'tiny', bordered: false, type: count > 0 ? 'info' : 'default' },
          { default: () => String(count) }
        )
      );
    }
    const menuOptions = buildCategoryMenu(option);
    if (menuOptions.length > 0) {
      items.push(
        h(
          'span',
          {
            class: 'category-action-wrap',
            // 阻止点击操作按钮冒泡到树节点，避免误触选中/展开。
            onClick: (event: Event) => event.stopPropagation(),
          },
          [
            h(
              NDropdown as any,
              {
                trigger: 'click',
                placement: 'bottom-end',
                options: menuOptions,
                disabled: categorySorting.value,
                onSelect: (key: string) => handleCategoryAction(key, option),
              },
              {
                default: () =>
                  h(
                    NButton as any,
                    {
                      size: 'tiny',
                      quaternary: true,
                      class: 'category-node-more',
                      title: Number(option?.id) === 0 ? '新增一级分类' : '分类操作：编辑 / 排序 / 删除',
                    },
                    {
                      icon: () => h(NIcon, null, { default: () => h(EllipsisOutlined) }),
                    }
                  ),
              }
            ),
          ]
        )
      );
    }
    if (items.length === 0) return null;
    return h('span', { class: 'category-node-suffix' }, items);
  }

  function handleCategoryAction(key: string, option: any) {
    const id = Number(option?.id || 0);
    if (key === 'add-root') {
      categoryDrawerRef.value?.openCreate(0);
    } else if (key === 'add-child') {
      if (id > 0) {
        // 父分类当前可能还是叶子节点，此时提前写入展开键会被 n-tree 动画状态机丢弃并卡住渲染；
        // 等子分类保存成功、父节点有 children 后再由 handleCategorySaved 展开。
        lastCreateParentId.value = id;
        categoryDrawerRef.value?.openCreate(id);
      }
    } else if (key === 'edit') {
      if (id > 0) categoryDrawerRef.value?.openEdit(option);
    } else if (key === 'move-up') {
      moveCategory(option, -1);
    } else if (key === 'move-down') {
      moveCategory(option, 1);
    } else if (key === 'delete') {
      confirmDeleteCategory(option);
    }
  }

  async function moveCategory(option: ApprovalCategoryNode, delta: -1 | 1) {
    if (!canManageCategory.value || categorySorting.value) return;
    const id = Number(option?.id || 0);
    const pos = categorySiblingIndex.value.get(id);
    if (!pos) return;
    const targetIdx = pos.index + delta;
    if (targetIdx < 0 || targetIdx >= pos.siblings.length) return;
    const reordered = [...pos.siblings];
    const [moved] = reordered.splice(pos.index, 1);
    reordered.splice(targetIdx, 0, moved);
    const updates = reordered
      .map((node, idx) => ({ node, sort: (idx + 1) * 10 }))
      .filter((item) => Number(item.node.sort ?? 0) !== item.sort);
    if (updates.length === 0) return;
    categorySorting.value = true;
    try {
      for (const item of updates) {
        await FlowCategoryEdit({
          id: item.node.id,
          pid: item.node.pid,
          name: item.node.name,
          code: item.node.code,
          sort: item.sort,
          isExternal: Boolean(item.node.isExternal),
        });
      }
      message.success('分类排序已更新');
      await loadCategories();
    } catch {
      // 请求拦截器已提示错误，重新加载保证与服务端一致。
      await loadCategories();
    } finally {
      categorySorting.value = false;
    }
  }

  function confirmDeleteCategory(target?: ApprovalCategoryNode) {
    const node = target || selectedCategory.value;
    if (!node || Number(node.id) <= 0) {
      message.warning('请选择要删除的分类');
      return;
    }
    dialog.warning({
      title: '删除流程分类',
      content: `确定删除分类「${node.name}」吗？存在子分类或已绑定流程的分类无法删除。`,
      positiveText: '确定',
      negativeText: '取消',
      onPositiveClick: () => {
        FlowCategoryDelete({ id: node.id }).then(() => {
          message.success('分类删除成功');
          if (Number(categorySelectedId.value) === Number(node.id)) {
            categorySelectedId.value = 0;
          }
          loadCategories();
          reloadTable();
        });
      },
    });
  }

  async function handleCategorySaved() {
    await loadCategories();
    if (lastCreateParentId.value) {
      categoryExpandedKeys.value = ensureCategoryParentExpanded(
        categoryTree.value,
        categoryExpandedKeys.value,
        lastCreateParentId.value
      );
      lastCreateParentId.value = 0;
    }
    reloadTable();
  }

  function handleFlowChanged() {
    loadCategories();
    reloadTable();
  }

  // ==================== 流程列表 ====================
  const actionColumn = reactive({
    width: 280,
    title: '操作',
    key: 'action',
    fixed: 'right',
    render(record: FlowState) {
      const activeCount = Number(record.activeCount || 0);
      const instanceCount = Number(record.instanceCount || 0);
      const dropDownActions: any[] = [
        {
          label: record.status === 1 ? '停用' : '启用',
          key: 'toggle',
          auth: ['/approval/flow/status'],
        },
        {
          label: '复制',
          key: 'copy',
          auth: ['/approval/flow/copy'],
        },
        {
          label: '版本历史',
          key: 'versions',
          auth: ['/approval/flow/versions'],
        },
        {
          label: '导出 JSON',
          key: 'export',
          auth: ['/approval/flow/export'],
        },
      ];
      // 凡已产生过审批单（任意状态）的流程严禁删除，只能停用；仅空流程展示删除项。
      if (instanceCount <= 0) {
        dropDownActions.push({
          label: '删除',
          key: 'delete',
          auth: ['/approval/flow/delete'],
        });
      }
      return h(TableAction as any, {
        style: 'button',
        actions: [
          {
            label: '设计',
            onClick: handleEdit.bind(null, record),
            auth: ['/approval/flow/edit'],
          },
          {
            label: activeCount > 0 ? `在途(${activeCount})` : '在途流程',
            type: activeCount > 0 ? 'warning' : 'default',
            onClick: openActiveInstances.bind(null, record),
            auth: ['/approval/monitor/instances'],
          },
        ],
        dropDownActions,
        select: (key: string) => handleDropdownSelect(key, record),
      });
    },
  });

  const scrollX = computed(() => adaTableScrollX(flowColumns, actionColumn.width));

  const [register] = useForm({
    gridProps: { cols: '1 s:1 m:2 l:3 xl:4 2xl:4' },
    labelWidth: 80,
    schemas: flowSchemas,
  });

  const loadDataTable = async (res: any) => {
    const params: Record<string, any> = {
      ...(searchFormRef.value?.formModel ?? {}),
      ...res,
    };
    params.status = statusTab.value === 'disabled' ? 2 : 1;
    if (selectedCategoryCode.value) {
      params.category = selectedCategoryCode.value;
    } else {
      delete params.category;
    }
    return await FlowList(params);
  };

  function reloadTable() {
    actionRef.value?.reload();
  }

  function handleStatusTabChange() {
    reloadTable();
  }

  function openActiveInstances(record: FlowState) {
    activeInstancesFlowKey.value = record.flowKey || '';
    activeInstancesFlowName.value = record.name || record.flowKey || '';
    activeInstancesVisible.value = true;
  }

  function addFlow() {
    wizardRef.value?.openModal(null, selectedCategoryCode.value || '');
  }

  function handleEdit(record: FlowState) {
    wizardRef.value?.openModal({ ...record });
  }

  function handleDropdownSelect(key: string, record: FlowState) {
    if (key === 'toggle') {
      const nextStatus = record.status === 1 ? 2 : 1;
      FlowStatus({ id: record.id, status: nextStatus }).then(() => {
        message.success('操作成功');
        handleFlowChanged();
      });
    } else if (key === 'copy') {
      FlowCopy({ id: record.id }).then(() => {
        message.success('复制成功，已生成新草稿');
        handleFlowChanged();
      });
    } else if (key === 'versions') {
      versionsFlowKey.value = record.flowKey;
      versionsVisible.value = true;
    } else if (key === 'export') {
      FlowExport({ id: record.id }).then((data) => {
        downloadJson(`${record.flowKey || 'flow'}.json`, data);
        message.success('已导出 JSON');
      });
    } else if (key === 'delete') {
      dialog.warning({
        title: '警告',
        content: `确定删除流程「${record.name}」吗？`,
        positiveText: '确定',
        negativeText: '取消',
        onPositiveClick: () => {
          FlowDelete({ id: record.id }).then(() => {
            message.success('删除成功');
            handleFlowChanged();
          });
        },
      });
    }
  }

  function downloadJson(filename: string, data: any) {
    const blob = new Blob([JSON.stringify(data, null, 2)], { type: 'application/json;charset=utf-8' });
    const url = URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url;
    link.download = filename;
    document.body.appendChild(link);
    link.click();
    document.body.removeChild(link);
    URL.revokeObjectURL(url);
  }

  function openImport() {
    importData.value = '';
    importVisible.value = true;
  }

  function submitImport() {
    if (!importData.value.trim()) {
      message.error('请粘贴 JSON 数据');
      return;
    }
    importing.value = true;
    FlowImport({ data: importData.value })
      .then(() => {
        message.success('导入成功，已保存为草稿');
        importVisible.value = false;
        handleFlowChanged();
      })
      .finally(() => {
        importing.value = false;
      });
  }

  onMounted(() => {
    loadFlowOptions();
    loadCategories();
  });
</script>

<style lang="less" scoped>
  .category-card {
    min-height: 580px;
  }

  .flow-status-tabs {
    margin-bottom: 8px;
  }

  :deep(.flow-instance-count-active) {
    color: #d97706;
    font-weight: 600;
  }

  .category-card-head {
    width: 100%;
  }

  .category-card-icon {
    color: #2080f0;
  }

  .category-card-title {
    font-size: 14px;
    font-weight: 600;
    color: #1f2329;
  }

  .category-search {
    margin-bottom: 10px;
  }

  .category-tree-wrap {
    min-height: 260px;
    max-height: calc(100vh - 330px);
    overflow-y: auto;
    padding: 2px 0;
  }

  .category-tree :deep(.n-tree-node-content__text) {
    flex: 1 1 auto;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .category-tree :deep(.n-tree-node-content__suffix) {
    flex: 0 0 auto;
    margin-left: 6px;
  }

  .category-node-suffix {
    display: inline-flex;
    align-items: center;
    gap: 4px;
  }

  .category-action-wrap {
    display: inline-flex;
    align-items: center;
  }

  .category-node-more {
    width: 22px;
    padding: 0;
  }

  .category-empty {
    padding: 36px 0;
  }

  .category-tip {
    margin-top: 10px;
    font-size: 12px;
    line-height: 1.5;
    color: #8c8c8c;
  }
</style>
