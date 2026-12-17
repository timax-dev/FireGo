<template>
  <n-drawer v-model:show="visible" :width="drawerWidth" placement="right">
    <n-drawer-content title="租户角色管理" closable :native-scrollbar="false">
      <div class="tenant-role">
        <div class="tenant-role__context">
          <n-tag size="small" :bordered="false" type="info">租户：{{ tenant.name }}</n-tag>
          <n-tag size="small" :bordered="false">编码：{{ tenant.code }}</n-tag>
          <n-tag size="small" :bordered="false">ID：{{ tenant.id }}</n-tag>
          <n-text depth="3" class="tenant-role__tip">
            仅展示该租户已开通的功能范围；如需新增业务模块，请先在『功能授权』中开通
          </n-text>
        </div>

        <BasicTable
          v-if="visible && tenant.id > 0"
          :key="tenant.id"
          ref="tableRef"
          :columns="columns"
          :request="loadDataTable"
          :pagination="false"
          :row-key="(row) => row.id"
          :actionColumn="actionColumn"
          :scroll-x="scrollX"
          :resizeHeightOffset="-10000"
          default-expand-all
        >
          <template #tableTitle>
            <n-button
              v-if="hasPermission(['/tenant/role/edit'])"
              type="primary"
              class="min-left-space"
              @click="openEdit(null, 0)"
            >
              <template #icon>
                <n-icon>
                  <PlusOutlined />
                </n-icon>
              </template>
              添加角色
            </n-button>
          </template>
        </BasicTable>
      </div>

      <!-- 新增/编辑角色（右侧抽屉，与系统模板一致） -->
      <n-drawer v-model:show="editVisible" :width="editDrawerWidth" placement="right">
        <n-drawer-content
          :title="editForm.id > 0 ? `编辑角色 #${editForm.id}` : '添加角色'"
          closable
          :native-scrollbar="false"
        >
          <n-form
            ref="editFormRef"
            :model="editForm"
            :rules="editRules"
            :label-placement="settingStore.isMobile ? 'top' : 'left'"
            :label-width="88"
            class="py-2"
          >
            <n-grid cols="1 s:1 m:2" responsive="screen" :x-gap="16">
              <n-gi span="2">
                <n-form-item label="上级角色" path="pid">
                  <n-tree-select
                    v-model:value="editForm.pid"
                    key-field="id"
                    label-field="name"
                    clearable
                    filterable
                    default-expand-all
                    :options="roles"
                    placeholder="留空为租户根角色"
                  />
                </n-form-item>
              </n-gi>
              <n-gi>
                <n-form-item label="角色名称" path="name">
                  <n-input v-model:value="editForm.name" placeholder="请输入角色名称" />
                </n-form-item>
              </n-gi>
              <n-gi>
                <n-form-item label="角色编码" path="key">
                  <n-input v-model:value="editForm.key" placeholder="租户内唯一，如 manager" />
                </n-form-item>
              </n-gi>
              <n-gi>
                <n-form-item label="排序" path="sort">
                  <n-input-number v-model:value="editForm.sort" :min="0" class="full-width" />
                </n-form-item>
              </n-gi>
              <n-gi>
                <n-form-item label="状态" path="status">
                  <n-radio-group v-model:value="editForm.status">
                    <n-radio-button
                      v-for="opt in dict.getOptionUnRef('sys_normal_disable')"
                      :key="opt.value"
                      :value="Number(opt.value)"
                      :label="opt.label"
                    />
                  </n-radio-group>
                </n-form-item>
              </n-gi>
              <n-gi span="2">
                <n-form-item label="备注" path="remark">
                  <n-input v-model:value="editForm.remark" type="textarea" placeholder="选填" />
                </n-form-item>
              </n-gi>
            </n-grid>
          </n-form>
          <template #footer>
            <n-space>
              <n-button @click="editVisible = false">取消</n-button>
              <n-button type="info" :loading="saving" @click="submitEdit">确定</n-button>
            </n-space>
          </template>
        </n-drawer-content>
      </n-drawer>

      <!-- 数据权限 -->
      <n-drawer v-model:show="scopeVisible" :width="scopeDrawerWidth" placement="right">
        <n-drawer-content
          :title="`修改 ${scopeForm.name} 的数据权限`"
          closable
          :native-scrollbar="false"
        >
          <n-form label-placement="left" :label-width="90" class="py-2">
            <n-form-item label="数据范围">
              <n-select v-model:value="scopeForm.dataScope" :options="dataScopeOptions" />
            </n-form-item>
            <n-form-item v-if="scopeForm.dataScope === 4" label="自定义部门">
              <n-tree-select
                v-model:value="scopeForm.customDept"
                multiple
                key-field="id"
                label-field="name"
                default-expand-all
                clearable
                filterable
                :options="deptTree"
                placeholder="请选择自定义部门"
              />
            </n-form-item>
          </n-form>
          <template #footer>
            <n-space>
              <n-button @click="scopeVisible = false">取消</n-button>
              <n-button type="info" :loading="saving" @click="submitScope">确定</n-button>
            </n-space>
          </template>
        </n-drawer-content>
      </n-drawer>

      <!-- 菜单权限（复用统一权限菜单树，自适应撑满抽屉高度） -->
      <n-drawer v-model:show="menuAuthVisible" :width="menuAuthWidth" placement="right">
        <n-drawer-content
          :title="`分配 ${menuAuthRole.name} 的菜单权限`"
          closable
          native-scrollbar
          class="menu-auth-drawer"
        >
          <n-spin :show="menuAuthLoading" description="请稍候..." class="menu-auth-spin">
            <PermissionMenuTree
              v-model:checkedKeys="menuCheckedKeys"
              :data="grantableTree"
              fill-height
            />
          </n-spin>
          <template #footer>
            <n-space justify="end">
              <n-button @click="menuAuthVisible = false">取消</n-button>
              <n-button type="primary" :loading="menuAuthSaving" @click="saveMenuAuth">
                提交
              </n-button>
            </n-space>
          </template>
        </n-drawer-content>
      </n-drawer>
    </n-drawer-content>
  </n-drawer>
</template>

<script lang="ts" setup>
  import { computed, h, nextTick, reactive, ref } from 'vue';
  import { NTag, useDialog, useMessage } from 'naive-ui';
  import { PlusOutlined } from '@vicons/antd';
  import { ActionItem, BasicTable, TableAction } from '@/components/Table';
  import { usePermission } from '@/hooks/web/usePermission';
  import { useDictStore } from '@/store/modules/dict';
  import { useProjectSettingStore } from '@/store/modules/projectSetting';
  import { adaModalWidth, adaTableScrollX } from '@/utils/hotgo';
  import { DataScopeSelect, GetGrantableMenus } from '@/api/system/role';
  import {
    TenantMemberOptions,
    TenantRoleDataScopeEdit,
    TenantRoleDelete,
    TenantRoleEdit,
    TenantRoleList,
    TenantRolePermissions,
    TenantRoleUpdatePermissions,
  } from '@/api/system/tenant';
  import PermissionMenuTree from '@/components/PermissionMenuTree/index.vue';
  import { buildPermissionTree, normalizeCheckedKeys } from '@/utils/permissionTree';

  const emit = defineEmits(['changed']);
  const dict = useDictStore();
  const settingStore = useProjectSettingStore();
  const message = useMessage();
  const dialog = useDialog();
  const { hasPermission } = usePermission();

  const visible = ref(false);
  const saving = ref(false);
  const tableRef = ref<any>(null);
  const drawerWidth = computed(() => adaModalWidth(1100));
  const editDrawerWidth = computed(() => adaModalWidth(680));
  const scopeDrawerWidth = computed(() => adaModalWidth(520));
  const menuAuthWidth = computed(() => adaModalWidth(960));
  const tenant = ref<Recordable>({ id: 0, name: '', code: '' });
  const roles = ref<Recordable[]>([]);
  const deptTree = ref<any[]>([]);
  const dataScopeOptions = ref<any[]>([]);
  const dataScopeMap = computed(() => {
    const map: Record<number, string> = {};
    for (const opt of dataScopeOptions.value) {
      map[Number(opt.value)] = String(opt.label);
    }
    return map;
  });

  const editVisible = ref(false);
  const editFormRef = ref<any>(null);
  const editForm = reactive<Recordable>({
    id: 0,
    pid: null,
    name: '',
    key: '',
    sort: 0,
    status: 1,
    remark: '',
    dataScope: 7,
  });
  const editRules = {
    name: { required: true, trigger: ['blur', 'input'], message: '请输入角色名称' },
    key: { required: true, trigger: ['blur', 'input'], message: '请输入角色编码' },
  };

  const scopeVisible = ref(false);
  const scopeForm = reactive<Recordable>({
    id: 0,
    name: '',
    dataScope: 7,
    customDept: [] as number[],
  });

  const menuAuthVisible = ref(false);
  const menuAuthLoading = ref(false);
  const menuAuthSaving = ref(false);
  const menuAuthRole = ref<Recordable>({ id: 0, name: '' });
  const menuCheckedKeys = ref<number[]>([]);
  const grantableTree = ref<any[]>([]);

  function statusTag(row: Recordable) {
    return h(
      NTag,
      { size: 'small', bordered: false, type: row.status === 1 ? 'success' : 'error' },
      { default: () => dict.getLabel('sys_normal_disable', row.status) }
    );
  }

  const columns = [
    { title: '角色名称', key: 'name', width: 180 },
    { title: '角色编码', key: 'key', width: 150 },
    {
      title: '数据范围',
      key: 'dataScope',
      width: 140,
      render: (row: Recordable) => dataScopeMap.value[Number(row.dataScope)] || '—',
    },
    { title: '排序', key: 'sort', width: 70 },
    { title: '状态', key: 'status', width: 84, render: statusTag },
    { title: '备注', key: 'remark', width: 160, render: (row: Recordable) => row.remark || '—' },
    { title: '创建时间', key: 'createdAt', width: 168 },
  ];

  function getDropDownActions(row: Recordable): ActionItem[] {
    return [
      {
        label: '添加子角色',
        key: 'addSub',
        auth: ['/tenant/role/edit'],
      },
      {
        label: '删除',
        key: 'delete',
        ifShow: () => row.key !== 'super',
        auth: ['/tenant/role/delete'],
      },
    ];
  }

  const actionColumn = reactive({
    width: 320,
    title: '操作',
    key: 'action',
    fixed: 'right',
    render(row: Recordable) {
      return h(TableAction as any, {
        style: 'button',
        actions: [
          {
            label: '菜单权限',
            type: 'primary',
            onClick: () => openMenuAuth(row),
            auth: ['/tenant/role/updatePermissions'],
          },
          {
            label: '数据权限',
            type: 'info',
            onClick: () => openScope(row),
            auth: ['/tenant/role/dataScopeEdit'],
          },
          {
            label: '编辑',
            type: 'default',
            onClick: () => openEdit(row, 0),
            auth: ['/tenant/role/edit'],
          },
        ],
        dropDownActions: getDropDownActions(row),
        select: (key: string) => {
          if (key === 'addSub') return openEdit(null, row.id);
          if (key === 'delete') return removeRole(row);
        },
      });
    },
  });

  const scrollX = computed(() => adaTableScrollX(columns, actionColumn.width));

  const loadDataTable = async () => {
    if (!tenant.value.id) {
      roles.value = [];
      return { list: [] };
    }
    const res = await TenantRoleList({ tenantId: tenant.value.id });
    roles.value = res?.list ?? [];
    return { list: roles.value };
  };

  function reloadTable() {
    tableRef.value?.reload();
  }

  async function loadSupportData() {
    const [scopes, options] = await Promise.all([
      DataScopeSelect(),
      TenantMemberOptions({ tenantId: tenant.value.id }),
    ]);
    dataScopeOptions.value = scopes?.list ?? [];
    deptTree.value = options?.deptTree ?? [];
  }

  function openEdit(row: Recordable | null, parentId: number) {
    Object.assign(editForm, {
      id: row?.id ?? 0,
      pid: row?.pid || parentId || null,
      name: row?.name ?? '',
      key: row?.key ?? '',
      sort: row?.sort ?? 0,
      status: row?.status ?? 1,
      remark: row?.remark ?? '',
      dataScope: row?.dataScope || 7,
    });
    editVisible.value = true;
  }

  function submitEdit() {
    editFormRef.value?.validate(async (errors: any) => {
      if (errors) {
        message.error('请填写完整信息');
        return;
      }
      saving.value = true;
      try {
        await TenantRoleEdit({
          tenantId: tenant.value.id,
          id: editForm.id,
          pid: editForm.pid || 0,
          name: editForm.name,
          key: editForm.key,
          sort: editForm.sort || 0,
          status: editForm.status,
          remark: editForm.remark,
          dataScope: editForm.dataScope || 7,
        });
        message.success('操作成功');
        editVisible.value = false;
        reloadTable();
        emit('changed');
      } catch {
        // 错误由全局拦截器提示
      } finally {
        saving.value = false;
      }
    });
  }

  function openScope(row: Recordable) {
    let customDept: number[] = [];
    if (Array.isArray(row.customDept)) customDept = row.customDept;
    else if (row.customDept && Array.isArray(row.customDept.value)) customDept = row.customDept.value;
    Object.assign(scopeForm, {
      id: row.id,
      name: row.name,
      dataScope: row.dataScope || 7,
      customDept,
    });
    scopeVisible.value = true;
  }

  function submitScope() {
    saving.value = true;
    TenantRoleDataScopeEdit({
      tenantId: tenant.value.id,
      id: scopeForm.id,
      dataScope: scopeForm.dataScope,
      customDept: scopeForm.dataScope === 4 ? scopeForm.customDept || [] : [],
    })
      .then(() => {
        message.success('数据权限已更新');
        scopeVisible.value = false;
        reloadTable();
      })
      .catch(() => {})
      .finally(() => {
        saving.value = false;
      });
  }

  async function openMenuAuth(row: Recordable) {
    menuAuthRole.value = { id: row.id, name: row.name };
    menuAuthVisible.value = true;
    menuAuthLoading.value = true;
    menuCheckedKeys.value = [];
    try {
      const [menus, perms] = await Promise.all([
        GetGrantableMenus({ scope: 'tenant', targetTenantId: tenant.value.id }),
        TenantRolePermissions({ tenantId: tenant.value.id, roleId: row.id }),
      ]);
      grantableTree.value = menus?.list ?? [];
      menuCheckedKeys.value = normalizeCheckedKeys(
        buildPermissionTree(grantableTree.value),
        perms?.menuIds ?? []
      );
    } finally {
      menuAuthLoading.value = false;
    }
  }

  async function saveMenuAuth() {
    menuAuthSaving.value = true;
    try {
      await TenantRoleUpdatePermissions({
        tenantId: tenant.value.id,
        roleId: menuAuthRole.value.id,
        menuIds: menuCheckedKeys.value || [],
      });
      message.success('菜单权限已保存');
      menuAuthVisible.value = false;
    } catch {
      // 错误由全局拦截器提示
    } finally {
      menuAuthSaving.value = false;
    }
  }

  function removeRole(row: Recordable) {
    dialog.warning({
      title: '删除角色',
      content: `确定删除角色「${row.name}」？`,
      positiveText: '确定',
      negativeText: '取消',
      onPositiveClick: async () => {
        try {
          await TenantRoleDelete({ tenantId: tenant.value.id, id: row.id });
          message.success('删除成功');
          reloadTable();
          emit('changed');
        } catch {
          // 错误由全局拦截器提示
        }
      },
    });
  }

  async function openModal(record: Recordable) {
    tenant.value = { id: record.id, name: record.name, code: record.code };
    visible.value = true;
    dict.loadOptions(['sys_normal_disable']);
    await loadSupportData();
    await nextTick();
    tableRef.value?.reload();
  }

  defineExpose({ openModal });
</script>

<style lang="less" scoped>
  .tenant-role {
    display: flex;
    flex-direction: column;
    gap: 10px;

    &__context {
      display: flex;
      align-items: center;
      flex-wrap: wrap;
      gap: 8px;
    }

    &__tip {
      font-size: 12px;
    }
  }

  .full-width {
    width: 100%;
  }

  .menu-auth-drawer {
    :deep(.n-drawer-body) {
      overflow: hidden;
    }

    :deep(.n-drawer-body-content-wrapper) {
      display: flex;
      flex-direction: column;
      height: 100%;
      overflow: hidden;
    }
  }

  .menu-auth-spin {
    flex: 1 1 0;
    min-height: 0;
    height: 100%;

    :deep(.n-spin-content) {
      display: flex;
      flex-direction: column;
      height: 100%;
    }
  }
</style>
