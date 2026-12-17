<template>
  <div>
    <n-card :bordered="false" class="proCard">
      <BasicForm
        ref="searchFormRef"
        @register="register"
        @submit="reloadTable"
        @reset="reloadTable"
        @keyup.enter="reloadTable"
      />

      <BasicTable
        v-if="viewMode === 'list'"
        ref="actionRef"
        openChecked
        :columns="columns"
        :request="loadDataTable"
        :row-key="(row) => row.id"
        :actionColumn="actionColumn"
        :scroll-x="scrollX"
        :resizeHeightOffset="-10000"
        :checked-row-keys="checkedIds"
        @update:checked-row-keys="handleOnCheckedRow"
      >
        <template #tableTitle>
          <n-button
            type="primary"
            @click="handleOpen"
            class="min-left-space"
            v-if="hasPermission(['/tenant/open'])"
          >
            <template #icon>
              <n-icon>
                <PlusOutlined />
              </n-icon>
            </template>
            开通租户
          </n-button>
          <n-button
            type="info"
            ghost
            @click="handleExport"
            class="min-left-space"
            v-if="hasPermission(['/tenant/export'])"
          >
            <template #icon>
              <n-icon>
                <ExportOutlined />
              </n-icon>
            </template>
            导出
          </n-button>
          <n-button
            type="error"
            @click="handleBatchDelete"
            class="min-left-space"
            v-if="hasPermission(['/tenant/delete'])"
          >
            <template #icon>
              <n-icon>
                <DeleteOutlined />
              </n-icon>
            </template>
            批量删除
          </n-button>
        </template>
        <template #toolbar>
          <div class="tenant-view-switch">
            <n-radio-group v-model:value="viewMode" size="small">
              <n-radio-button value="list">列表</n-radio-button>
              <n-radio-button value="card">卡片</n-radio-button>
            </n-radio-group>
          </div>
          <n-divider vertical />
        </template>
      </BasicTable>

      <template v-if="viewMode === 'card'">
        <div class="tenant-card-toolbar">
          <div class="tenant-card-toolbar__left">
            <n-button
              type="primary"
              @click="handleOpen"
              class="min-left-space"
              v-if="hasPermission(['/tenant/open'])"
            >
              <template #icon>
                <n-icon>
                  <PlusOutlined />
                </n-icon>
              </template>
              开通租户
            </n-button>
            <n-button
              type="info"
              ghost
              @click="handleExport"
              class="min-left-space"
              v-if="hasPermission(['/tenant/export'])"
            >
              <template #icon>
                <n-icon>
                  <ExportOutlined />
                </n-icon>
              </template>
              导出
            </n-button>
          </div>
          <div class="tenant-card-toolbar__right">
            <n-radio-group v-model:value="viewMode" size="small">
              <n-radio-button value="list">列表</n-radio-button>
              <n-radio-button value="card">卡片</n-radio-button>
            </n-radio-group>
            <n-divider vertical />
            <n-tooltip trigger="hover">
              <template #trigger>
                <div class="tenant-card-toolbar__icon" @click="loadCardData()">
                  <n-icon size="18">
                    <ReloadOutlined />
                  </n-icon>
                </div>
              </template>
              <span>刷新</span>
            </n-tooltip>
          </div>
        </div>
        <n-spin :show="cardLoading">
          <TenantCardGrid
            :data="cardList"
            @enter="handleHandoff"
            @auth="handleAuth"
            @members="handleMembers"
            @roles="handleRoles"
            @edit="handleEdit"
            @renew="handleRenew"
            @toggle-status="handleToggleStatusFromCard"
            @delete="handleDelete"
          />
          <div v-if="cardTotal > 0" class="tenant-card-pager">
            <n-pagination
              v-model:page="cardPage"
              v-model:page-size="cardPageSize"
              :item-count="cardTotal"
              :page-sizes="[12, 24, 48]"
              show-size-picker
              @update:page="loadCardData()"
              @update:page-size="loadCardData(1)"
            />
          </div>
        </n-spin>
      </template>
    </n-card>

    <Edit ref="editRef" @reloadTable="reloadTable" />
    <Open ref="openRef" @reloadTable="reloadTable" />
    <Renew ref="renewRef" @reloadTable="reloadTable" />
    <TenantMemberDrawer ref="memberDrawerRef" @changed="reloadTable" />
    <TenantRoleDrawer ref="roleDrawerRef" @changed="reloadTable" />
    <TenantAuthDrawer ref="authDrawerRef" @changed="reloadTable" />

    <n-drawer v-model:show="handoffVisible" :width="handoffDrawerWidth" placement="right">
      <n-drawer-content title="进入租户" closable :native-scrollbar="false">
        <n-space vertical :size="16">
          <span>
            目标租户：<strong>{{ handoffTarget.name }}</strong>
          </span>
          <n-radio-group v-model:value="handoffMode">
            <n-space vertical>
              <n-radio value="super"> 租户超管模式（可代操作，全量审计） </n-radio>
              <n-radio value="readonly"> 只读排查模式（禁止写入） </n-radio>
            </n-space>
          </n-radio-group>
          <n-alert type="info" :bordered="false">
            将在新标签页使用独立代理会话，不改变当前平台窗口，也不顶掉客户登录。
          </n-alert>
        </n-space>
        <template #footer>
          <n-space justify="end">
            <n-button @click="handoffVisible = false">取消</n-button>
            <n-button type="primary" :loading="handoffLoading" @click="confirmHandoff">
              进入租户
            </n-button>
          </n-space>
        </template>
      </n-drawer-content>
    </n-drawer>
  </div>
</template>

<script lang="ts" setup>
  import { h, reactive, ref, computed, onMounted, watch } from 'vue';
  import { useDialog, useMessage } from 'naive-ui';
  import { ActionItem, BasicTable, TableAction } from '@/components/Table';
  import { BasicForm, useForm } from '@/components/Form/index';
  import { usePermission } from '@/hooks/web/usePermission';
  import { useDictStore } from '@/store/modules/dict';
  import { useUserStore } from '@/store/modules/user';
  import { buildTenantHandoffUrl, planeStorage } from '@/utils/plane';
  import { Handoff } from '@/api/tenant';
  import { List, Delete, Status, Export } from '@/api/system/tenant';
  import { PlusOutlined, DeleteOutlined, ExportOutlined, ReloadOutlined } from '@vicons/antd';
  import { columns, schemas, loadOptions, State } from './model';
  import { adaModalWidth, adaTableScrollX } from '@/utils/hotgo';
  import { TENANT_STATUS_DICT, TenantStatusEnum } from '@/enums/tenantEnum';
  import Edit from './edit.vue';
  import Open from './open.vue';
  import Renew from './renew.vue';
  import TenantCardGrid from './TenantCardGrid.vue';
  import TenantMemberDrawer from './TenantMemberDrawer.vue';
  import TenantRoleDrawer from './TenantRoleDrawer.vue';
  import TenantAuthDrawer from './TenantAuthDrawer.vue';

  const VIEW_MODE_KEY = 'TENANT-VIEW-MODE';
  const dict = useDictStore();
  const userStore = useUserStore();
  const dialog = useDialog();
  const message = useMessage();
  const { hasPermission } = usePermission();
  const actionRef = ref();
  const searchFormRef = ref<any>({});
  const editRef = ref();
  const openRef = ref();
  const renewRef = ref();
  const memberDrawerRef = ref();
  const roleDrawerRef = ref();
  const authDrawerRef = ref();

  const checkedIds = ref([]);
  const handoffVisible = ref(false);
  const handoffLoading = ref(false);
  const handoffMode = ref<'super' | 'readonly'>('super');
  const handoffTarget = ref<Recordable>({ id: 0, name: '' });
  const handoffDrawerWidth = computed(() => adaModalWidth(460));

  // 视图模式：默认进入 Card 卡片模式，仍保留卡片 / 列表切换
  const viewMode = ref<'list' | 'card'>('card');

  // 卡片模式数据（复用 BasicForm 搜索条件与 /tenant/list 接口）
  const cardList = ref<State[]>([]);
  const cardTotal = ref(0);
  const cardPage = ref(1);
  const cardPageSize = ref(12);
  const cardLoading = ref(false);

  async function loadCardData(targetPage?: number) {
    if (typeof targetPage === 'number') cardPage.value = targetPage;
    cardLoading.value = true;
    try {
      const res = await List({
        ...searchFormRef.value?.formModel,
        page: cardPage.value,
        pageSize: cardPageSize.value,
      });
      cardList.value = res?.list ?? [];
      cardTotal.value = res?.totalCount ?? 0;
    } finally {
      cardLoading.value = false;
    }
  }

  watch(viewMode, (mode) => {
    planeStorage.set(VIEW_MODE_KEY, mode, null);
    if (mode === 'card') {
      loadCardData(1);
    } else {
      actionRef.value?.reload();
    }
  });

  function getDropDownActions(record: State): ActionItem[] {
    return [
      {
        label: '编辑',
        key: 'edit',
        auth: ['/tenant/edit'],
      },
      {
        label: '续期',
        key: 'renew',
        auth: ['/tenant/renew'],
      },
      {
        label: '停用',
        key: 'disable',
        ifShow: () => record.status === TenantStatusEnum.Enabled,
        auth: ['/tenant/status'],
      },
      {
        label: '启用',
        key: 'enable',
        ifShow: () => record.status === TenantStatusEnum.Disabled,
        auth: ['/tenant/status'],
      },
      {
        label: '删除',
        key: 'delete',
        auth: ['/tenant/delete'],
      },
    ];
  }

  const actionColumn = reactive({
    width: 420,
    title: '操作',
    key: 'action',
    fixed: 'right',
    render(record: State) {
      return h(TableAction as any, {
        style: 'button',
        actions: [
          {
            label: '进入租户',
            type: 'primary',
            onClick: handleHandoff.bind(null, record),
            auth: ['/tenant/handoff'],
            ifShow: () =>
              (userStore.isPlatformView || userStore.isImpersonating) &&
              record.status === TenantStatusEnum.Enabled,
          },
          {
            label: '功能授权',
            type: 'primary',
            onClick: handleAuth.bind(null, record),
            auth: ['/tenant/auth/get'],
          },
          {
            label: '用户管理',
            type: 'info',
            onClick: handleMembers.bind(null, record),
            auth: ['/tenant/member/list'],
          },
          {
            label: '角色管理',
            type: 'default',
            onClick: handleRoles.bind(null, record),
            auth: ['/tenant/role/list'],
          },
        ],
        dropDownActions: getDropDownActions(record),
        select: (key: string) => {
          if (key === 'edit') return handleEdit(record);
          if (key === 'renew') return handleRenew(record);
          if (key === 'disable') return handleStatus(record, TenantStatusEnum.Disabled);
          if (key === 'enable') return handleStatus(record, TenantStatusEnum.Enabled);
          if (key === 'delete') return handleDelete(record);
        },
      });
    },
  });

  const scrollX = computed(() => {
    return adaTableScrollX(columns, actionColumn.width);
  });

  const [register, {}] = useForm({
    gridProps: { cols: '1 s:1 m:2 l:3 xl:4 2xl:4' },
    labelWidth: 80,
    schemas,
  });

  // 加载表格数据。不拼接任何租户过滤条件。
  const loadDataTable = async (res) => {
    return await List({ ...searchFormRef.value?.formModel, ...res });
  };

  function handleOnCheckedRow(rowKeys) {
    checkedIds.value = rowKeys;
  }

  function reloadTable() {
    if (viewMode.value === 'card') {
      loadCardData(1);
      return;
    }
    actionRef.value?.reload();
  }

  // 开通租户：一次性交付可登录的租户（新建统一走此入口，避免产生无部门/无账号的孤儿租户行）
  function handleOpen() {
    openRef.value.openModal();
  }

  // 平台 → 租户新窗口：签发一次性票据，当前平台会话保持不变。
  function handleHandoff(record: Recordable) {
    handoffTarget.value = record;
    handoffMode.value = 'super';
    handoffVisible.value = true;
  }

  async function confirmHandoff() {
    if (!handoffTarget.value?.id) return;
    handoffLoading.value = true;
    try {
      const result = await Handoff({
        tenantId: handoffTarget.value.id,
        mode: handoffMode.value,
      });
      const child = window.open(buildTenantHandoffUrl(result.ticket), '_blank', 'noopener');
      if (!child) {
        message.warning('浏览器阻止了新窗口，请允许弹出窗口后重试');
        return;
      }
      handoffVisible.value = false;
      message.success('已在新窗口打开目标租户');
    } catch (error: any) {
      message.error(error?.message || error?.data?.message || '签发租户跳转票据失败');
    } finally {
      handoffLoading.value = false;
    }
  }

  function handleEdit(record: Recordable) {
    editRef.value.openModal(record);
  }

  function handleRenew(record: Recordable) {
    renewRef.value.openModal(record);
  }

  function handleMembers(record: Recordable) {
    memberDrawerRef.value.openModal(record);
  }

  function handleRoles(record: Recordable) {
    roleDrawerRef.value.openModal(record);
  }

  function handleAuth(record: Recordable) {
    authDrawerRef.value.openModal(record);
  }

  function handleToggleStatusFromCard(record: Recordable) {
    handleStatus(
      record,
      record.status === TenantStatusEnum.Enabled
        ? TenantStatusEnum.Disabled
        : TenantStatusEnum.Enabled
    );
  }

  function handleExport() {
    Export({ ...searchFormRef.value?.formModel });
  }

  function handleDelete(record: Recordable) {
    dialog.warning({
      title: '警告',
      content: `确定要删除租户「${record.name}」？删除后该租户立即停用，其全部用户无法登录、也不可被代管。数据不会物理清除（保留可恢复），但租户编码仍被占用、不可复用。`,
      positiveText: '确定',
      negativeText: '取消',
      onPositiveClick: () => {
        Delete(record).then((_res) => {
          message.success('删除成功');
          reloadTable();
        });
      },
    });
  }

  function handleBatchDelete() {
    if (checkedIds.value.length < 1) {
      message.error('请至少选择一项要删除的数据');
      return;
    }
    dialog.warning({
      title: '警告',
      content:
        '确定要批量删除？删除后这些租户立即停用，其全部用户无法登录、也不可被代管。数据不会物理清除（保留可恢复），但租户编码仍被占用、不可复用。',
      positiveText: '确定',
      negativeText: '取消',
      onPositiveClick: () => {
        Delete({ id: checkedIds.value }).then((_res) => {
          checkedIds.value = [];
          message.success('删除成功');
          reloadTable();
        });
      },
    });
  }

  // 修改状态。停用会导致该租户全部用户无法登录，故停用前二次确认。
  function handleStatus(record: Recordable, status: number) {
    const doUpdate = () => {
      Status({ id: record.id, status: status }).then((_res) => {
        message.success('设为' + dict.getLabel(TENANT_STATUS_DICT, status) + '成功');
        reloadTable();
      });
    };

    if (status === TenantStatusEnum.Disabled) {
      dialog.warning({
        title: '停用租户',
        content: `停用「${record.name}」后，该租户全部用户将无法登录与访问接口。确定停用吗？`,
        positiveText: '确定停用',
        negativeText: '取消',
        onPositiveClick: doUpdate,
      });
      return;
    }
    doUpdate();
  }

  onMounted(() => {
    loadOptions();
    loadCardData(1);
  });
</script>

<style lang="less" scoped>
  .tenant-view-switch {
    display: inline-flex;
    align-items: center;
  }

  .tenant-card-toolbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0 0 16px;

    &__left {
      display: flex;
      align-items: center;
    }

    &__right {
      display: flex;
      align-items: center;
      justify-content: flex-end;
    }

    &__icon {
      display: inline-flex;
      align-items: center;
      margin-left: 8px;
      cursor: pointer;

      &:hover {
        color: #1890ff;
      }
    }
  }

  .tenant-card-pager {
    display: flex;
    justify-content: flex-end;
    padding: 12px 0 4px;
  }
</style>
