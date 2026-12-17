<template>
  <n-drawer v-model:show="visible" :width="drawerWidth" placement="right">
    <n-drawer-content title="租户功能授权" closable :native-scrollbar="false">
      <div class="auth-drawer">
        <div class="auth-drawer__tenant">
          <n-tag size="small" :bordered="false" type="info">租户：{{ tenant.name }}</n-tag>
          <n-tag size="small" :bordered="false">编码：{{ tenant.code }}</n-tag>
          <n-tag size="small" :bordered="false">ID：{{ tenant.id }}</n-tag>
          <n-tag size="small" :bordered="false">
            成员：{{ memberCount }} / {{ memberLimit > 0 ? memberLimit : '不限' }}
          </n-tag>
        </div>

        <n-grid cols="1 s:1 m:2" responsive="screen" :x-gap="12" :y-gap="12">
          <n-gi>
            <div class="auth-field">
              <span class="auth-field__label">成员数上限</span>
              <n-input-number
                v-model:value="memberLimit"
                :min="0"
                :precision="0"
                :disabled="loading || saving"
                placeholder="0 表示不限"
                class="full-width"
              >
                <template #suffix>人</template>
              </n-input-number>
              <span class="auth-field__hint">0 表示不限；达到上限后将拦截新增成员</span>
            </div>
          </n-gi>
          <n-gi>
            <div class="auth-field">
              <span class="auth-field__label">从已有租户复制授权</span>
              <n-select
                :value="copyFromTenantId"
                :options="copyTenantOptions"
                :loading="copyLoading"
                :disabled="loading || saving || copyLoading"
                clearable
                filterable
                placeholder="选择其他租户一键回填其已授权菜单"
                @update:value="handleCopyPick"
              />
              <span class="auth-field__hint">仅复制功能授权菜单范围，不会覆盖租户资料</span>
            </div>
          </n-gi>
        </n-grid>

        <n-spin :show="loading" description="请稍候...">
          <TenantFeaturePicker
            :checkedKeys="checkedKeys"
            :module-groups="moduleGroups"
            :base-menu-ids="baseMenuIds"
            :menu-tree="menuTree"
            :disabled="loading || saving || copyLoading"
            @update:checkedKeys="onCheckedKeysChange"
          />
        </n-spin>
      </div>

      <template #footer>
        <div class="auth-drawer__footer">
          <div class="auth-drawer__footer-left">
            <n-checkbox v-model:checked="syncRootRole" :disabled="loading || saving">
              将新增授权同步到租户管理员根角色（推荐，默认勾选）
            </n-checkbox>
            <span class="auth-drawer__warn">
              取消勾选的模块或菜单，保存后将<strong>立即从该租户全部角色回收</strong>并生效
            </span>
          </div>
          <n-space justify="end" class="auth-drawer__footer-actions">
            <n-button @click="visible = false">取消</n-button>
            <n-button
              type="primary"
              :loading="saving"
              :disabled="loading || copyLoading"
              @click="handleSave"
            >
              保存功能授权
            </n-button>
          </n-space>
        </div>
      </template>
    </n-drawer-content>
  </n-drawer>
</template>

<script lang="ts" setup>
  import { computed, ref } from 'vue';
  import { useDialog, useMessage } from 'naive-ui';
  import { adaModalWidth } from '@/utils/hotgo';
  import { GetGrantableMenus } from '@/api/system/role';
  import {
    List,
    TenantAuthGet,
    TenantAuthModuleGroups,
    TenantAuthUpdate,
  } from '@/api/system/tenant';
  import type { TenantAuthModuleGroup } from '@/api/system/tenant';
  import { buildPermissionTree, normalizeCheckedKeys } from '@/utils/permissionTree';
  import TenantFeaturePicker from './TenantFeaturePicker.vue';

  const emit = defineEmits(['changed']);
  const dialog = useDialog();
  const message = useMessage();

  const visible = ref(false);
  const loading = ref(false);
  const saving = ref(false);
  const copyLoading = ref(false);
  const tenant = ref<Recordable>({ id: 0, name: '', code: '' });
  const memberLimit = ref<number>(0);
  const memberCount = ref<number>(0);
  const syncRootRole = ref(true);
  const moduleGroups = ref<TenantAuthModuleGroup[]>([]);
  const baseMenuIds = ref<number[]>([]);
  const menuTree = ref<any[]>([]);
  const checkedKeys = ref<number[]>([]);
  const originalMenuIds = ref<number[]>([]);
  const copyFromTenantId = ref<number | null>(null);
  const copyTenantOptions = ref<Array<{ label: string; value: number }>>([]);
  const drawerWidth = computed(() => adaModalWidth(1200));
  let loadSeq = 0;
  let copySeq = 0;

  function onCheckedKeysChange(keys: number[]) {
    checkedKeys.value = keys || [];
  }

  function normalizeWithTree(menuIds: number[] | undefined) {
    return normalizeCheckedKeys(buildPermissionTree(menuTree.value || []), menuIds || []);
  }

  async function loadSupportData(tenantId: number, seq: number) {
    loading.value = true;
    try {
      const [groupsRes, menusRes, authRes, tenantsRes] = await Promise.all([
        TenantAuthModuleGroups(),
        GetGrantableMenus({ scope: 'tenant' }),
        TenantAuthGet({ tenantId }),
        List({ page: 1, pageSize: 200 }).catch(() => ({ list: [] })),
      ]);
      if (seq !== loadSeq) return;
      moduleGroups.value = groupsRes?.list ?? [];
      baseMenuIds.value = groupsRes?.baseMenuIds ?? [];
      menuTree.value = menusRes?.list ?? [];
      memberLimit.value = Number(authRes?.memberLimit ?? 0);
      memberCount.value = Number(authRes?.memberCount ?? 0);
      const normalized = normalizeWithTree(authRes?.menuIds ?? []);
      checkedKeys.value = normalized;
      originalMenuIds.value = [...normalized];
      copyTenantOptions.value = (tenantsRes?.list ?? [])
        .filter((row: Recordable) => Number(row.id) !== Number(tenantId))
        .map((row: Recordable) => ({
          label: `${row.name}（${row.code}）`,
          value: Number(row.id),
        }));
    } catch {
      if (seq === loadSeq) {
        message.error('加载租户功能授权失败，请重试');
      }
    } finally {
      if (seq === loadSeq) {
        loading.value = false;
      }
    }
  }

  function handleCopyPick(target: number | null) {
    if (!target || loading.value || saving.value) {
      copyFromTenantId.value = null;
      return;
    }
    const source = copyTenantOptions.value.find((item) => item.value === Number(target));
    const targetTenantId = Number(tenant.value.id);
    dialog.warning({
      title: '复制功能授权',
      content: `确定使用租户「${source?.label ?? target}」已授权的菜单范围，覆盖当前勾选吗？`,
      positiveText: '确认覆盖',
      negativeText: '取消',
      onPositiveClick: async () => {
        const reqSeq = ++copySeq;
        copyLoading.value = true;
        try {
          const res = await TenantAuthGet({ tenantId: Number(target) });
          if (reqSeq !== copySeq || !visible.value || Number(tenant.value.id) !== targetTenantId) {
            return;
          }
          const normalized = normalizeWithTree(res?.menuIds ?? []);
          checkedKeys.value = normalized;
          message.success(
            `已从「${source?.label ?? target}」回填 ${normalized.length} 项菜单授权`,
          );
        } catch {
          // 错误由全局拦截器提示
        } finally {
          if (reqSeq === copySeq) {
            copyLoading.value = false;
            copyFromTenantId.value = null;
          }
        }
      },
      onNegativeClick: () => {
        copyFromTenantId.value = null;
      },
    });
  }

  async function doSave() {
    if (loading.value || saving.value || copyLoading.value) return;
    saving.value = true;
    try {
      const res = await TenantAuthUpdate({
        tenantId: Number(tenant.value.id),
        menuIds: checkedKeys.value || [],
        memberLimit: Number(memberLimit.value ?? 0),
        syncRootRole: syncRootRole.value,
      });
      message.success(
        `已保存：共 ${res?.menuCount ?? checkedKeys.value.length} 项菜单，同步收回 ${res?.prunedRoleCount ?? 0} 个角色的 ${res?.prunedMenuCount ?? 0} 项权限`,
      );
      visible.value = false;
      emit('changed');
    } catch {
      // 错误由全局拦截器提示
    } finally {
      saving.value = false;
    }
  }

  function handleSave() {
    if (loading.value || saving.value || copyLoading.value) return;
    const nextSet = new Set(checkedKeys.value || []);
    const removed = originalMenuIds.value.filter((id) => !nextSet.has(id));
    if (removed.length > 0) {
      dialog.warning({
        title: '确认回收权限',
        content: `已取消 ${removed.length} 项菜单/权限，保存后将立即从该租户全部角色回收并生效，是否继续？`,
        positiveText: '确认保存',
        negativeText: '取消',
        onPositiveClick: doSave,
      });
      return;
    }
    doSave();
  }

  async function openModal(record: Recordable) {
    const seq = ++loadSeq;
    copySeq++;
    tenant.value = { id: record.id, name: record.name, code: record.code };
    memberLimit.value = 0;
    memberCount.value = 0;
    checkedKeys.value = [];
    originalMenuIds.value = [];
    syncRootRole.value = true;
    copyLoading.value = false;
    copyFromTenantId.value = null;
    copyTenantOptions.value = [];
    visible.value = true;
    await loadSupportData(Number(record.id), seq);
  }

  defineExpose({ openModal });
</script>

<style lang="less" scoped>
  .auth-drawer {
    display: flex;
    flex-direction: column;
    gap: 14px;

    &__tenant {
      display: flex;
      align-items: center;
      flex-wrap: wrap;
      gap: 8px;
    }

    &__footer {
      display: flex;
      align-items: center;
      justify-content: space-between;
      flex-wrap: wrap;
      gap: 10px;
      width: 100%;
    }

    &__footer-left {
      display: flex;
      flex-direction: column;
      gap: 4px;
      flex: 1 1 320px;
      min-width: 0;
    }

    &__warn {
      font-size: 12px;
      color: #d03050;
      line-height: 18px;
    }

    &__footer-actions {
      flex: 0 0 auto;
    }
  }

  .auth-field {
    display: flex;
    flex-direction: column;
    gap: 4px;

    &__label {
      font-size: 13px;
      font-weight: 500;
    }

    &__hint {
      font-size: 12px;
      color: #8c8c8c;
    }
  }

  .full-width {
    width: 100%;
  }
</style>
