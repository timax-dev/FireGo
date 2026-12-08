<template>
  <div>
    <n-modal
      v-model:show="showModal"
      :mask-closable="false"
      :show-icon="false"
      preset="dialog"
      transform-origin="center"
      title="开通租户"
      :style="{ width: dialogWidth }"
    >
      <n-scrollbar style="max-height: 87vh" class="pr-5">
        <n-spin :show="loading" description="请稍候...">
          <n-alert type="info" :bordered="false" class="mb-3">
            单事务一次性交付：租户主数据 + 根部门 + 管理员角色 + 菜单授权 + 负责人账号。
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
            <n-grid cols="1 s:1 m:2 l:2 xl:2 2xl:2" responsive="screen">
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
                <n-form-item label="套餐" path="packageId">
                  <n-select
                    clearable
                    placeholder="请选择套餐（留空=不指定）"
                    :options="packageOptions"
                    :value="formValue.packageId || null"
                    @update:value="onPackageChange"
                    style="width: 100%"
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
            <n-grid cols="1 s:1 m:2 l:2 xl:2 2xl:2" responsive="screen">
              <n-gi span="1">
                <n-form-item label="用户名" path="username">
                  <n-input placeholder="全局唯一，登录按用户名跨租户定位" v-model:value="formValue.username" />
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
            <n-grid cols="1 s:1 m:2 l:2 xl:2 2xl:2" responsive="screen">
              <n-gi span="1">
                <n-form-item label="角色名称" path="roleName">
                  <n-input placeholder="留空为「租户管理员」" v-model:value="formValue.roleName" />
                </n-form-item>
              </n-gi>
              <n-gi span="1">
                <n-form-item label="角色编码" path="roleKey">
                  <n-input placeholder="留空为 tenant；super 为平台保留" v-model:value="formValue.roleKey" />
                </n-form-item>
              </n-gi>
            </n-grid>

            <n-divider title-placement="left">菜单授权</n-divider>
            <n-alert type="warning" :bordered="false" class="mb-2">
              授权来源优先级：<b>下方勾选</b> &gt; <b>模板角色</b> &gt; <b>所选套餐的功能授权</b>。
              三者都为空则该角色不获得任何菜单（最小权限），负责人登录后将看不到业务菜单。
              租户管理、定时任务等平台专属菜单由后端强制排除，不会授予租户。
            </n-alert>
            <n-form-item label="模板角色" path="templateRoleId">
              <n-tree-select
                placeholder="从已有角色复制菜单授权（选填）"
                :consistent-menu-width="false"
                clearable
                filterable
                default-expand-all
                :options="roleOptions"
                key-field="id"
                label-field="name"
                v-model:value="formValue.templateRoleId"
              />
            </n-form-item>
            <n-form-item label="勾选菜单" path="menuIds">
              <div style="width: 100%">
                <n-input v-model:value="pattern" placeholder="输入菜单名称或权限路径搜索" class="mb-2">
                  <template #suffix>
                    <n-icon size="18" class="cursor-pointer">
                      <SearchOutlined />
                    </n-icon>
                  </template>
                </n-input>
                <n-tree
                  block-line
                  checkable
                  check-on-click
                  default-expand-all
                  virtual-scroll
                  :data="menuTree"
                  :pattern="pattern"
                  :filter="filterTreeNode"
                  :checked-keys="formValue.menuIds"
                  style="max-height: 320px; overflow: auto"
                  @update:checked-keys="onCheckedMenu"
                />
              </div>
            </n-form-item>
          </n-form>
        </n-spin>
      </n-scrollbar>
      <template #action>
        <n-space>
          <n-button @click="closeForm">取消</n-button>
          <n-popconfirm @positive-click="confirmForm">
            <template #trigger>
              <n-button type="primary" :loading="formBtnLoading">确认开通</n-button>
            </template>
            将创建租户「{{ formValue.name || '未命名' }}」及其负责人账号，确定提交吗？
          </n-popconfirm>
        </n-space>
      </template>
    </n-modal>
  </div>
</template>

<script lang="ts" setup>
  import { ref, computed } from 'vue';
  import { useMessage } from 'naive-ui';
  import { useProjectSettingStore } from '@/store/modules/projectSetting';
  import { Open } from '@/api/system/tenant';
  import { Option as PackageOption } from '@/api/package';
  import { getMenuList } from '@/api/system/menu';
  import { getRoleList } from '@/api/system/role';
  import { adaModalWidth } from '@/utils/hotgo';
  import { SearchOutlined } from '@vicons/antd';
  import DatePicker from '@/components/DatePicker/datePicker.vue';

  const emit = defineEmits(['reloadTable']);
  const message = useMessage();
  const settingStore = useProjectSettingStore();
  const loading = ref(false);
  const showModal = ref(false);
  const formBtnLoading = ref(false);
  const formRef = ref<any>({});
  const menuTree = ref<any[]>([]);
  const roleOptions = ref<any[]>([]);
  const pattern = ref('');
  const packageOptions = ref<any[]>([]);
  const packageMap = ref<Record<number, any>>({});

  // 选择套餐：自动带出到期时间（按套餐默认开通天数；0 表示不限期）
  function onPackageChange(id: number | null) {
    formValue.value.packageId = id || 0;
    const pkg = id ? packageMap.value[id] : null;
    if (pkg && pkg.durationDays > 0) {
      const d = new Date();
      d.setDate(d.getDate() + pkg.durationDays);
      formValue.value.expireAt = d as any;
    }
  }

  // 开通入参，字段与后端 sysin.TenantOpenInp 一一对应。
  // deptPid 不暴露：留空由后端取平台根公司部门，避免误挂到其它租户部门下。
  function defaultOpenState() {
    return {
      name: '',
      code: '',
      expireAt: null as string | null,
      packageId: 0,
      domain: '',
      remark: '',
      deptName: '',
      roleName: '',
      roleKey: '',
      menuIds: [] as number[],
      templateRoleId: null as number | null,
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
    username: { required: true, trigger: ['blur', 'input'], type: 'string', message: '请输入负责人用户名' },
    password: { required: true, trigger: ['blur', 'input'], type: 'string', message: '请输入负责人密码' },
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

  const dialogWidth = computed(() => adaModalWidth(900));

  function onCheckedMenu(keys: number[]) {
    formValue.value.menuIds = keys ?? [];
  }

  // 按名称和权限搜索（与角色菜单授权页同口径）
  function filterTreeNode(pat: string, node: any) {
    if (!pat) return true;
    const searchText = pat.toLowerCase();
    const label = (node.label || node.title || '').toLowerCase();
    if (label.includes(searchText)) return true;
    const permissions = node.permissions || '';
    return permissions ? permissions.toLowerCase().includes(searchText) : false;
  }

  function confirmForm() {
    formRef.value.validate((errors) => {
      if (errors) {
        message.error('请填写完整信息');
        return;
      }
      formBtnLoading.value = true;
      // 隔离红线：提交体不含 tenantId；菜单授权与模板角色二选一由后端裁决（menuIds 优先）
      Open({
        ...formValue.value,
        menuIds: formValue.value.menuIds ?? [],
        templateRoleId: formValue.value.templateRoleId ?? 0,
      })
        .then((res) => {
          message.success(`开通成功：租户ID ${res?.tenantId ?? '-'}，负责人账号ID ${res?.memberId ?? '-'}`);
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

  async function openModal() {
    formValue.value = defaultOpenState();
    pattern.value = '';
    showModal.value = true;
    loading.value = true;
    try {
      const [menus, roles, pkgs] = await Promise.all([
        getMenuList(),
        getRoleList({ page: 1, pageSize: 100 }),
        PackageOption(),
      ]);
      menuTree.value = menus?.list ?? [];
      roleOptions.value = roles?.list ?? [];
      const plist = pkgs?.list ?? [];
      packageOptions.value = plist.map((p: any) => ({
        label: `${p.name}${p.durationDays > 0 ? '（' + p.durationDays + '天）' : '（不限期）'}`,
        value: p.id,
      }));
      packageMap.value = plist.reduce((m: any, p: any) => ((m[p.id] = p), m), {});
    } finally {
      loading.value = false;
    }
  }

  defineExpose({
    openModal,
  });
</script>

<style lang="less" scoped></style>