<template>
  <div>
    <n-drawer v-model:show="showModal" :width="dialogWidth" placement="right">
      <n-drawer-content
        closable
        native-scrollbar
        :title="`分配 ${formValue.name} 的菜单权限`"
        class="menu-auth-drawer"
      >
        <n-spin :show="loading" description="请稍候..." class="menu-auth-spin">
          <div class="menu-auth-tree">
            <PermissionMenuTree v-model:checkedKeys="checkedKeys" :data="treeData" fill-height />
          </div>
        </n-spin>
        <template #footer>
          <n-space v-if="showImportSelect">
            <n-input-group>
              <n-tree-select
                placeholder="请选择一个要导入的角色"
                :consistent-menu-width="false"
                clearable
                filterable
                default-expand-all
                :options="editRoleOption"
                key-field="id"
                label-field="name"
                :on-update:value="handleImportSelect"
                class="role-import-select"
              />
              <n-button ghost @click="showImportSelect = false"> 取消 </n-button>
            </n-input-group>
          </n-space>

          <n-space v-if="!showImportSelect">
            <n-button ghost @click="showImportSelect = true"> 导入权限 </n-button>

            <n-popconfirm @positive-click="confirmForm">
              <template #trigger>
                <n-button type="primary" :loading="formBtnLoading">提交</n-button>
              </template>
              你正在修改 {{ formValue.name }} 的菜单权限，确定要提交吗？
            </n-popconfirm>
          </n-space>
        </template>
      </n-drawer-content>
    </n-drawer>
  </div>
</template>

<script lang="ts" setup>
  import { computed, ref } from 'vue';
  import { useMessage } from 'naive-ui';
  import { GetGrantableMenus, GetPermissions, getRoleList, UpdatePermissions } from '@/api/system/role';
  import { adaModalWidth } from '@/utils/hotgo';
  import { getAppPlane } from '@/utils/plane';
  import { findTreeNode } from '@/utils';
  import { State, newState } from '@/views/permission/role/model';
  import PermissionMenuTree from '@/components/PermissionMenuTree/index.vue';
  import { buildPermissionTree, normalizeCheckedKeys } from '@/utils/permissionTree';

  const emit = defineEmits(['reloadTable']);
  const message = useMessage();
  const loading = ref(false);
  const showModal = ref(false);
  const formValue = ref<State>(newState(null));
  const formBtnLoading = ref(false);
  const rawRoleOption = ref<State[]>([]);
  const treeData = ref<any[]>([]);
  const checkedKeys = ref<number[]>([]);
  const showImportSelect = ref(false);
  const isPlatformPlane = getAppPlane() === 'platform';

  const editRoleOption = computed<State[]>(() => {
    if (!rawRoleOption.value) {
      return [];
    }
    const role = findTreeNode(rawRoleOption.value, formValue.value.id, 'id');
    if (role) {
      role.disabled = true;
    }
    return rawRoleOption.value;
  });

  const dialogWidth = computed(() => {
    return adaModalWidth(860);
  });

  function confirmForm(e) {
    e.preventDefault();
    formBtnLoading.value = true;
    const params = {
      id: formValue.value.id,
      menuIds: checkedKeys.value ?? [],
    };
    UpdatePermissions(params)
      .then((_res) => {
        message.success('操作成功');
        setTimeout(() => {
          showModal.value = false;
          emit('reloadTable');
        });
      })
      .finally(() => {
        formBtnLoading.value = false;
      });
  }

  function handleImportSelect(key: number) {
    showImportSelect.value = false;
    showModal.value = true;
    getPermissions(key);
    message.success('导入成功，提交后生效');
  }

  async function loadMenuList() {
    // 租户面强制 scope=tenant；平台面编辑平台角色 scope=platform、编辑租户角色 scope=tenant
    const scope =
      isPlatformPlane ? (Number(formValue.value.tenantId) > 0 ? 'tenant' : 'platform') : 'tenant';
    const res = await GetGrantableMenus({ scope });
    treeData.value = res?.list ?? [];
  }

  async function getPermissions(id: number) {
    checkedKeys.value = [];
    const res = await GetPermissions({ id: id });
    checkedKeys.value = normalizeCheckedKeys(buildPermissionTree(treeData.value), res.menuIds ?? []);
  }

  async function loadDataList() {
    const res = await getRoleList({ pageSize: 100, page: 1 });
    rawRoleOption.value = res.list;
  }

  async function openModal(record: Recordable) {
    loading.value = true;
    formValue.value = newState(record);
    showModal.value = true;
    await loadMenuList();
    await getPermissions(record.id);
    await loadDataList();
    loading.value = false;
  }

  defineExpose({
    openModal,
  });
</script>

<style lang="less" scoped>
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

  .menu-auth-tree {
    display: flex;
    flex-direction: column;
    flex: 1 1 0;
    min-height: 0;
    height: 100%;
  }

  .role-import-select {
    width: 300px;
  }
</style>
