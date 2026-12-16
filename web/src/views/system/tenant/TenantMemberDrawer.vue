<template>
  <n-drawer v-model:show="visible" :width="drawerWidth" placement="right">
    <n-drawer-content title="租户用户管理" closable :native-scrollbar="false">
      <div class="tenant-member">
        <div class="tenant-member__context">
          <n-tag size="small" :bordered="false" type="info">租户：{{ tenant.name }}</n-tag>
          <n-tag size="small" :bordered="false">编码：{{ tenant.code }}</n-tag>
          <n-tag size="small" :bordered="false">ID：{{ tenant.id }}</n-tag>
        </div>

        <BasicForm
          ref="searchFormRef"
          @register="register"
          @submit="reloadTable"
          @reset="reloadTable"
          @keyup.enter="reloadTable"
        />

        <BasicTable
          v-if="visible && tenant.id > 0"
          :key="tenant.id"
          ref="tableRef"
          :columns="columns"
          :request="loadDataTable"
          :row-key="(row) => row.id"
          :actionColumn="actionColumn"
          :scroll-x="scrollX"
          :resizeHeightOffset="-10000"
        >
          <template #tableTitle>
            <n-button
              v-if="hasPermission(['/tenant/member/edit'])"
              type="primary"
              class="min-left-space"
              @click="openEdit(null)"
            >
              <template #icon>
                <n-icon>
                  <PlusOutlined />
                </n-icon>
              </template>
              添加用户
            </n-button>
          </template>
        </BasicTable>
      </div>

      <!-- 新增/编辑用户（按模板规范使用右侧抽屉，避免 n-modal Teleport 导致宽度失效） -->
      <n-drawer v-model:show="editVisible" :width="editDrawerWidth" placement="right">
        <n-drawer-content
          :title="editForm.id > 0 ? `编辑用户 #${editForm.id}` : '添加用户'"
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
              <n-gi>
                <n-form-item label="用户名" path="username">
                  <n-input v-model:value="editForm.username" placeholder="全局唯一登录名" />
                </n-form-item>
              </n-gi>
              <n-gi>
                <n-form-item label="密码" path="password">
                  <n-input
                    v-model:value="editForm.password"
                    type="password"
                    show-password-on="click"
                    :placeholder="editForm.id > 0 ? '留空表示不修改' : '6~16位密码'"
                  />
                </n-form-item>
              </n-gi>
              <n-gi>
                <n-form-item label="姓名" path="realName">
                  <n-input v-model:value="editForm.realName" placeholder="请输入姓名" />
                </n-form-item>
              </n-gi>
              <n-gi>
                <n-form-item label="所属部门" path="deptId">
                  <n-tree-select
                    v-model:value="editForm.deptId"
                    key-field="id"
                    label-field="name"
                    default-expand-all
                    filterable
                    clearable
                    :options="options.deptTree"
                    placeholder="请选择部门"
                  />
                </n-form-item>
              </n-gi>
              <n-gi>
                <n-form-item label="绑定角色" path="roleId">
                  <n-tree-select
                    v-model:value="editForm.roleId"
                    key-field="id"
                    label-field="name"
                    default-expand-all
                    filterable
                    clearable
                    :options="options.roleTree"
                    placeholder="请选择角色"
                  />
                </n-form-item>
              </n-gi>
              <n-gi>
                <n-form-item label="绑定岗位" path="postIds">
                  <n-select
                    v-model:value="editForm.postIds"
                    multiple
                    clearable
                    filterable
                    :options="postOptions"
                    placeholder="请选择岗位"
                  />
                </n-form-item>
              </n-gi>
              <n-gi>
                <n-form-item label="手机号" path="mobile">
                  <n-input v-model:value="editForm.mobile" placeholder="选填" />
                </n-form-item>
              </n-gi>
              <n-gi>
                <n-form-item label="邮箱" path="email">
                  <n-input v-model:value="editForm.email" placeholder="选填" />
                </n-form-item>
              </n-gi>
              <n-gi>
                <n-form-item label="头像" path="avatar">
                  <n-input
                    v-model:value="editForm.avatar"
                    placeholder="留空自动使用确定性几何头像"
                  />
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

      <!-- 重置密码 -->
      <n-drawer v-model:show="pwdVisible" :width="pwdDrawerWidth" placement="right">
        <n-drawer-content :title="`重置 ${pwdForm.username} 的密码`" closable :native-scrollbar="false">
          <n-form
            ref="pwdFormRef"
            :model="pwdForm"
            :rules="pwdRules"
            label-placement="left"
            :label-width="76"
            class="py-2"
          >
            <n-form-item label="新密码" path="password">
              <n-input
                v-model:value="pwdForm.password"
                type="password"
                show-password-on="click"
                placeholder="6~16位新密码"
              />
            </n-form-item>
          </n-form>
          <template #footer>
            <n-space>
              <n-button @click="pwdVisible = false">取消</n-button>
              <n-button type="info" :loading="saving" @click="submitPwd">确定</n-button>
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
  import { BasicForm, FormSchema, useForm } from '@/components/Form/index';
  import { useDictStore } from '@/store/modules/dict';
  import { useProjectSettingStore } from '@/store/modules/projectSetting';
  import { usePermission } from '@/hooks/web/usePermission';
  import { adaModalWidth, adaTableScrollX } from '@/utils/hotgo';
  import { renderUserAvatar } from '@/components/UserAvatar/render';
  import {
    TenantMemberDelete,
    TenantMemberEdit,
    TenantMemberList,
    TenantMemberOptions,
    TenantMemberResetPwd,
    TenantMemberStatus,
  } from '@/api/system/tenant';

  const emit = defineEmits(['changed']);
  const dict = useDictStore();
  const settingStore = useProjectSettingStore();
  const message = useMessage();
  const dialog = useDialog();
  const { hasPermission } = usePermission();

  const visible = ref(false);
  const saving = ref(false);
  const tableRef = ref<any>(null);
  const searchFormRef = ref<any>({});
  const drawerWidth = computed(() => adaModalWidth(1120));
  const editDrawerWidth = computed(() => adaModalWidth(760));
  const pwdDrawerWidth = computed(() => adaModalWidth(460));
  const tenant = ref<Recordable>({ id: 0, name: '', code: '' });
  const options = reactive<Recordable>({
    deptTree: [] as any[],
    roleTree: [] as any[],
    postList: [] as any[],
  });

  const postOptions = computed(() =>
    (options.postList || []).map((p: any) => ({ label: p.name, value: p.id }))
  );

  const schemas: FormSchema[] = [
    {
      field: 'keyword',
      component: 'NInput',
      label: '关键词',
      componentProps: {
        placeholder: '用户名 / 姓名 / 手机号',
      },
    },
    {
      field: 'deptId',
      component: 'NTreeSelect',
      label: '部门',
      defaultValue: null,
      componentProps: {
        placeholder: '请选择部门',
        keyField: 'id',
        labelField: 'name',
        clearable: true,
        filterable: true,
        defaultExpandAll: true,
        options: computed(() => options.deptTree),
      },
    },
    {
      field: 'roleId',
      component: 'NTreeSelect',
      label: '角色',
      defaultValue: null,
      componentProps: {
        placeholder: '请选择角色',
        keyField: 'id',
        labelField: 'name',
        clearable: true,
        filterable: true,
        defaultExpandAll: true,
        options: computed(() => options.roleTree),
      },
    },
    {
      field: 'status',
      component: 'NSelect',
      label: '状态',
      defaultValue: null,
      componentProps: {
        placeholder: '请选择状态',
        clearable: true,
        options: computed(() => dict.getOption('sys_normal_disable')),
      },
    },
  ];

  const [register, { resetFields }] = useForm({
    gridProps: { cols: '1 s:1 m:2 l:2 xl:4 2xl:4' },
    labelWidth: 68,
    schemas,
  });

  const editVisible = ref(false);
  const editFormRef = ref<any>(null);
  const editForm = reactive<Recordable>({
    id: 0,
    username: '',
    password: '',
    realName: '',
    deptId: null,
    roleId: null,
    postIds: [] as number[],
    mobile: '',
    email: '',
    avatar: '',
    status: 1,
    remark: '',
  });

  const editRules = {
    username: { required: true, trigger: ['blur', 'input'], message: '请输入用户名' },
    deptId: {
      required: true,
      trigger: ['blur', 'change'],
      type: 'number',
      message: '请选择所属部门',
    },
    roleId: {
      required: true,
      trigger: ['blur', 'change'],
      type: 'number',
      message: '请选择角色',
    },
    password: {
      trigger: ['blur', 'input'],
      validator: (_rule: any, value: string) => {
        if (!editForm.id && !value) return new Error('请输入密码');
        if (value && (value.length < 6 || value.length > 16)) {
          return new Error('密码长度需在6~16之间');
        }
        return true;
      },
    },
  };

  const pwdVisible = ref(false);
  const pwdFormRef = ref<any>(null);
  const pwdForm = reactive<Recordable>({ id: 0, username: '', password: '' });
  const pwdRules = {
    password: {
      required: true,
      trigger: ['blur', 'input'],
      validator: (_rule: any, value: string) => {
        if (!value) return new Error('请输入新密码');
        if (value.length < 6 || value.length > 16) return new Error('密码长度需在6~16之间');
        return true;
      },
    },
  };

  function statusTag(row: Recordable) {
    const label = dict.getLabel('sys_normal_disable', row.status);
    return h(
      NTag,
      { size: 'small', bordered: false, type: row.status === 1 ? 'success' : 'error' },
      { default: () => label }
    );
  }

  const columns = [
    {
      title: '头像',
      key: 'avatar',
      width: 64,
      render: (row: Recordable) =>
        renderUserAvatar({
          src: row.avatar || row.accountAvatar,
          username: row.username,
          name: row.realName,
          seed: row.id,
          size: 'small',
        }),
    },
    { title: '用户名', key: 'username', width: 130 },
    {
      title: '姓名',
      key: 'realName',
      width: 110,
      render: (row: Recordable) => row.realName || '—',
    },
    {
      title: '部门',
      key: 'deptName',
      width: 130,
      render: (row: Recordable) =>
        h(NTag, { size: 'small', bordered: false, type: 'info' }, { default: () => row.deptName || '—' }),
    },
    {
      title: '角色',
      key: 'roleName',
      width: 140,
      render: (row: Recordable) =>
        h(NTag, { size: 'small', bordered: false, type: 'success' }, { default: () => row.roleName || '—' }),
    },
    { title: '手机号', key: 'mobile', width: 130, render: (row: Recordable) => row.mobile || '—' },
    { title: '状态', key: 'status', width: 84, render: statusTag },
    { title: '创建时间', key: 'createdAt', width: 168 },
  ];

  function getDropDownActions(row: Recordable): ActionItem[] {
    return [
      {
        label: row.status === 1 ? '停用' : '启用',
        key: 'status',
        auth: ['/tenant/member/status'],
      },
      {
        label: '重置密码',
        key: 'resetPwd',
        auth: ['/tenant/member/resetPwd'],
      },
    ];
  }

  const actionColumn = reactive({
    width: 220,
    title: '操作',
    key: 'action',
    fixed: 'right',
    render(row: Recordable) {
      return h(TableAction as any, {
        style: 'button',
        actions: [
          {
            label: '编辑',
            onClick: () => openEdit(row),
            auth: ['/tenant/member/edit'],
          },
          {
            label: '删除',
            onClick: () => removeRow(row),
            auth: ['/tenant/member/delete'],
          },
        ],
        dropDownActions: getDropDownActions(row),
        select: (key: string) => {
          if (key === 'status') return toggleStatus(row);
          if (key === 'resetPwd') return openPwd(row);
        },
      });
    },
  });

  const scrollX = computed(() => adaTableScrollX(columns, actionColumn.width));

  const loadDataTable = async (res: Recordable) => {
    if (!tenant.value.id) {
      return { list: [], page: 1, pageCount: 0, pageSize: 10, totalCount: 0 };
    }
    const form = searchFormRef.value?.formModel || {};
    return await TenantMemberList({
      tenantId: tenant.value.id,
      ...res,
      keyword: form.keyword || '',
      deptId: form.deptId || 0,
      roleId: form.roleId || 0,
      status: form.status || 0,
    });
  };

  function reloadTable() {
    tableRef.value?.reload();
  }

  async function loadOptions() {
    const res = await TenantMemberOptions({ tenantId: tenant.value.id });
    options.deptTree = res?.deptTree ?? [];
    options.roleTree = res?.roleTree ?? [];
    options.postList = res?.postList ?? [];
  }

  function openEdit(row: Recordable | null) {
    Object.assign(editForm, {
      id: row?.id ?? 0,
      username: row?.username ?? '',
      password: '',
      realName: row?.realName ?? '',
      deptId: row?.deptId ?? null,
      roleId: row?.roleId ?? null,
      postIds: row?.postIds ?? [],
      mobile: row?.mobile ?? '',
      email: row?.email ?? '',
      avatar: row?.avatar ?? '',
      status: row?.status ?? 1,
      remark: row?.remark ?? '',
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
        await TenantMemberEdit({
          tenantId: tenant.value.id,
          id: editForm.id,
          username: editForm.username,
          password: editForm.password,
          realName: editForm.realName,
          deptId: editForm.deptId,
          roleId: editForm.roleId,
          postIds: editForm.postIds || [],
          mobile: editForm.mobile,
          email: editForm.email,
          avatar: editForm.avatar,
          status: editForm.status,
          remark: editForm.remark,
        });
        message.success('操作成功');
        editVisible.value = false;
        reloadTable();
        emit('changed');
      } finally {
        saving.value = false;
      }
    });
  }

  function openPwd(row: Recordable) {
    Object.assign(pwdForm, { id: row.id, username: row.username, password: '' });
    pwdVisible.value = true;
  }

  function submitPwd() {
    pwdFormRef.value?.validate(async (errors: any) => {
      if (errors) return;
      saving.value = true;
      try {
        await TenantMemberResetPwd({
          tenantId: tenant.value.id,
          id: pwdForm.id,
          password: pwdForm.password,
        });
        message.success('密码重置成功');
        pwdVisible.value = false;
      } finally {
        saving.value = false;
      }
    });
  }

  function toggleStatus(row: Recordable) {
    const target = row.status === 1 ? 2 : 1;
    const doUpdate = async () => {
      await TenantMemberStatus({ tenantId: tenant.value.id, id: row.id, status: target });
      message.success('状态已更新');
      reloadTable();
      emit('changed');
    };
    if (target === 2) {
      dialog.warning({
        title: '停用用户',
        content: `确定停用用户「${row.username}」？停用后该用户将无法登录。`,
        positiveText: '确定',
        negativeText: '取消',
        onPositiveClick: doUpdate,
      });
    } else {
      doUpdate();
    }
  }

  function removeRow(row: Recordable) {
    dialog.warning({
      title: '删除用户',
      content: `确定删除用户「${row.username}」？删除后该成员将移出当前租户。`,
      positiveText: '确定',
      negativeText: '取消',
      onPositiveClick: async () => {
        await TenantMemberDelete({ tenantId: tenant.value.id, id: row.id });
        message.success('删除成功');
        reloadTable();
        emit('changed');
      },
    });
  }

  async function openModal(record: Recordable) {
    tenant.value = { id: record.id, name: record.name, code: record.code };
    visible.value = true;
    dict.loadOptions(['sys_normal_disable']);
    await loadOptions();
    await nextTick();
    try {
      await resetFields();
    } catch {
      // 首次打开尚未注册表单时忽略
    }
    tableRef.value?.reload();
  }

  defineExpose({ openModal });
</script>

<style lang="less" scoped>
  .tenant-member {
    display: flex;
    flex-direction: column;
    gap: 10px;

    &__context {
      display: flex;
      align-items: center;
      flex-wrap: wrap;
      gap: 8px;
    }
  }
</style>
