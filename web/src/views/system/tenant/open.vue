<template>
  <n-drawer v-model:show="showModal" :width="dialogWidth" placement="right">
    <n-drawer-content title="开通租户" closable :native-scrollbar="false">
      <n-spin :show="loading" description="请稍候...">
        <n-alert type="info" :bordered="false" class="mb-3">
          单事务一次性交付：租户主数据 + 根部门 + 管理员角色 + 功能授权 + 负责人账号。
          任一环节失败整体回滚，不会留下半成品租户。仅平台超管可执行。
        </n-alert>
        <n-form
          ref="formRef"
          :model="formValue"
          :rules="openRules"
          :label-placement="settingStore.isMobile ? 'top' : 'left'"
          :label-width="110"
          class="py-2"
        >
          <n-divider title-placement="left">租户主数据</n-divider>
          <n-grid cols="1 s:1 m:2 l:2 xl:2 2xl:2" responsive="screen" :x-gap="12" :y-gap="4">
            <n-gi span="1">
              <n-form-item label="租户名称" path="name">
                <n-input placeholder="请输入租户名称" v-model:value="formValue.name" />
              </n-form-item>
            </n-gi>
            <n-gi span="1">
              <n-form-item label="租户编码" path="code">
                <n-input placeholder="全局唯一，由后端校验" v-model:value="formValue.code" />
              </n-form-item>
            </n-gi>
            <n-gi span="1">
              <n-form-item label="到期时间" path="expireAt">
                <DatePicker v-model:formValue="formValue.expireAt" type="datetime" />
              </n-form-item>
            </n-gi>
            <n-gi span="1">
              <n-form-item label="成员数上限" path="memberLimit">
                <n-input-number
                  v-model:value="formValue.memberLimit"
                  :min="0"
                  :precision="0"
                  placeholder="0 表示不限"
                  class="full-width"
                />
              </n-form-item>
            </n-gi>
            <n-gi span="1">
              <n-form-item label="独立域名" path="domain">
                <n-input placeholder="域名路由待产品口径" v-model:value="formValue.domain" />
              </n-form-item>
            </n-gi>
            <n-gi span="1">
              <n-form-item label="根部门名称" path="deptName">
                <n-input placeholder="留空取租户名称" v-model:value="formValue.deptName" />
              </n-form-item>
            </n-gi>
            <n-gi span="2">
              <n-form-item label="备注" path="remark">
                <n-input type="textarea" placeholder="备注" v-model:value="formValue.remark" />
              </n-form-item>
            </n-gi>
          </n-grid>

          <n-divider title-placement="left">负责人账号</n-divider>
          <n-grid cols="1 s:1 m:2 l:2 xl:2 2xl:2" responsive="screen" :x-gap="12" :y-gap="4">
            <n-gi span="1">
              <n-form-item label="用户名" path="username">
                <n-input
                  placeholder="全局唯一，登录按用户名跨租户定位"
                  v-model:value="formValue.username"
                />
              </n-form-item>
            </n-gi>
            <n-gi span="1">
              <n-form-item label="密码" path="password">
                <n-input
                  type="password"
                  show-password-on="click"
                  placeholder="请输入负责人密码"
                  v-model:value="formValue.password"
                />
              </n-form-item>
            </n-gi>
            <n-gi span="1">
              <n-form-item label="姓名" path="realName">
                <n-input placeholder="留空取用户名" v-model:value="formValue.realName" />
              </n-form-item>
            </n-gi>
            <n-gi span="1">
              <n-form-item label="手机号" path="mobile">
                <n-input placeholder="选填" v-model:value="formValue.mobile" />
              </n-form-item>
            </n-gi>
          </n-grid>

          <n-divider title-placement="left">租户管理员角色</n-divider>
          <n-grid cols="1 s:1 m:2 l:2 xl:2 2xl:2" responsive="screen" :x-gap="12" :y-gap="4">
            <n-gi span="1">
              <n-form-item label="角色名称" path="roleName">
                <n-input placeholder="留空为「租户管理员」" v-model:value="formValue.roleName" />
              </n-form-item>
            </n-gi>
            <n-gi span="1">
              <n-form-item label="角色编码" path="roleKey">
                <n-input
                  placeholder="留空为 tenant；super 为平台保留"
                  v-model:value="formValue.roleKey"
                />
              </n-form-item>
            </n-gi>
          </n-grid>

          <n-divider title-placement="left">功能授权</n-divider>
          <n-alert type="warning" :bordered="false" class="mb-2">
            左侧模块卡片可一键勾选整棵菜单子树，右侧权限树可微调；也可从已有租户复制功能授权。
            租户管理、定时任务等平台专属菜单由后端强制排除，不会授予租户。
          </n-alert>
          <n-form-item label="复制授权" path="copyFromTenantId">
            <n-select
              :value="formValue.copyFromTenantId"
              :options="copyTenantOptions"
              :loading="copyLoading"
              :disabled="loading || formBtnLoading || copyLoading"
              clearable
              filterable
              placeholder="从已有租户复制已授权菜单（选填）"
              @update:value="onCopyTenantPick"
            />
          </n-form-item>
          <n-form-item label="菜单授权" path="menuIds">
            <div class="tenant-open-picker">
              <TenantFeaturePicker
                v-model:checkedKeys="formValue.menuIds"
                :module-groups="moduleGroups"
                :base-menu-ids="baseMenuIds"
                :menu-tree="menuTree"
                :disabled="loading || formBtnLoading || copyLoading"
              />
            </div>
          </n-form-item>
        </n-form>
      </n-spin>
      <template #footer>
        <n-space>
          <n-button @click="closeForm">取消</n-button>
          <n-popconfirm @positive-click="confirmForm">
            <template #trigger>
              <n-button
                type="primary"
                :loading="formBtnLoading"
                :disabled="loading || copyLoading"
              >
                确认开通
              </n-button>
            </template>
            将创建租户「{{ formValue.name || '未命名' }}」及其负责人账号，确定提交吗？
          </n-popconfirm>
        </n-space>
      </template>
    </n-drawer-content>
  </n-drawer>
</template>

<script lang="ts" setup>
  import { ref, computed } from 'vue';
  import { useMessage, useDialog } from 'naive-ui';
  import { useProjectSettingStore } from '@/store/modules/projectSetting';
  import { Open, List, TenantAuthGet, TenantAuthModuleGroups } from '@/api/system/tenant';
  import type { TenantAuthModuleGroup } from '@/api/system/tenant';
  import { GetGrantableMenus } from '@/api/system/role';
  import { buildPermissionTree, normalizeCheckedKeys } from '@/utils/permissionTree';
  import TenantFeaturePicker from './TenantFeaturePicker.vue';
  import { adaModalWidth } from '@/utils/hotgo';
  import DatePicker from '@/components/DatePicker/datePicker.vue';

  const emit = defineEmits(['reloadTable']);
  const message = useMessage();
  const dialog = useDialog();
  const settingStore = useProjectSettingStore();
  const loading = ref(false);
  const showModal = ref(false);
  const formBtnLoading = ref(false);
  const formRef = ref<any>({});
  const menuTree = ref<any[]>([]);
  const moduleGroups = ref<TenantAuthModuleGroup[]>([]);
  const baseMenuIds = ref<number[]>([]);
  const copyTenantOptions = ref<Array<{ label: string; value: number }>>([]);
  const copyLoading = ref(false);

  // 开通入参，字段与后端 sysin.TenantOpenInp 一一对应。
  // deptPid 不暴露：留空由后端取平台根公司部门，避免误挂到其它租户部门下。
  function defaultOpenState() {
    return {
      name: '',
      code: '',
      expireAt: null as string | null,
      memberLimit: 0,
      domain: '',
      remark: '',
      deptName: '',
      roleName: '',
      roleKey: '',
      menuIds: [] as number[],
      copyFromTenantId: null as number | null,
      username: '',
      password: '',
      realName: '',
      mobile: '',
    };
  }

  const formValue = ref(defaultOpenState());

  const openRules = {
    name: { required: true, trigger: ['blur', 'input'], type: 'string', message: '请输入租户名称' },
    code: { required: true, trigger: ['blur', 'input'], type: 'string', message: '请输入租户编码' },
    username: {
      required: true,
      trigger: ['blur', 'input'],
      type: 'string',
      message: '请输入负责人用户名',
    },
    password: {
      required: true,
      trigger: ['blur', 'input'],
      type: 'string',
      message: '请输入负责人密码',
    },
    roleKey: {
      trigger: ['blur', 'input'],
      validator: (_rule: any, value: string) => {
        if (value && value.trim().toLowerCase() === 'super') {
          return new Error('编码 super 为平台超管保留，请换一个');
        }
        return true;
      },
    },
  };

  const dialogWidth = computed(() => adaModalWidth(1200));
  let openSeq = 0;

  function onCopyTenantPick(target: number | null) {
    if (!target || loading.value || formBtnLoading.value) {
      formValue.value.copyFromTenantId = null;
      return;
    }
    const source = copyTenantOptions.value.find((item) => item.value === Number(target));
    const currentSeq = openSeq;
    dialog.warning({
      title: '复制功能授权',
      content: `确定使用租户「${source?.label ?? target}」已授权的菜单范围，覆盖当前勾选吗？`,
      positiveText: '确认覆盖',
      negativeText: '取消',
      onPositiveClick: async () => {
        copyLoading.value = true;
        try {
          const res = await TenantAuthGet({ tenantId: Number(target) });
          if (currentSeq !== openSeq || !showModal.value) return;
          formValue.value.menuIds = normalizeCheckedKeys(
            buildPermissionTree(menuTree.value),
            res?.menuIds ?? [],
          );
          message.success(`已回填 ${formValue.value.menuIds.length} 项菜单授权`);
        } catch {
          // 错误由全局拦截器提示
        } finally {
          copyLoading.value = false;
          formValue.value.copyFromTenantId = null;
        }
      },
      onNegativeClick: () => {
        formValue.value.copyFromTenantId = null;
      },
    });
  }

  function confirmForm() {
    if (loading.value || formBtnLoading.value || copyLoading.value) return;
    formRef.value.validate((errors) => {
      if (errors) {
        message.error('请填写完整信息');
        return;
      }
      formBtnLoading.value = true;
      // 隔离红线：提交体不含 tenantId；菜单范围已由 TenantFeaturePicker 写入 menuIds
      Open({
        ...formValue.value,
        memberLimit: Number(formValue.value.memberLimit ?? 0),
        menuIds: formValue.value.menuIds ?? [],
        copyFromTenantId: 0,
      })
        .then((res) => {
          message.success(
            `开通成功：租户ID ${res?.tenantId ?? '-'}，负责人账号ID ${res?.memberId ?? '-'}`,
          );
          closeForm();
          emit('reloadTable');
        })
        .catch(() => {
          // 错误由全局拦截器提示
        })
        .finally(() => {
          formBtnLoading.value = false;
        });
    });
  }

  function closeForm() {
    openSeq++;
    showModal.value = false;
    loading.value = false;
    copyLoading.value = false;
  }

  async function openModal() {
    const seq = ++openSeq;
    formValue.value = defaultOpenState();
    formRef.value?.restoreValidation?.();
    showModal.value = true;
    loading.value = true;
    try {
      const [groupsRes, menusRes, tenantsRes] = await Promise.all([
        TenantAuthModuleGroups(),
        GetGrantableMenus({ scope: 'tenant' }),
        List({ page: 1, pageSize: 200 }).catch(() => ({ list: [] })),
      ]);
      if (seq !== openSeq) return;
      moduleGroups.value = groupsRes?.list ?? [];
      baseMenuIds.value = groupsRes?.baseMenuIds ?? [];
      menuTree.value = menusRes?.list ?? [];
      copyTenantOptions.value = (tenantsRes?.list ?? []).map((row: Recordable) => ({
        label: `${row.name}（${row.code}）`,
        value: Number(row.id),
      }));
    } catch {
      if (seq === openSeq) {
        message.error('加载开通基础数据失败，请重试');
      }
    } finally {
      if (seq === openSeq) {
        loading.value = false;
      }
    }
  }

  defineExpose({
    openModal,
  });
</script>

<style lang="less" scoped>
  .tenant-open-picker {
    width: 100%;
  }

  .full-width {
    width: 100%;
  }
</style>
