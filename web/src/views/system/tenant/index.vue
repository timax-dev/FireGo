<template>
  <div>
    <div class="n-layout-page-header">
      <n-card :bordered="false" title="租户管理">
        平台端租户主数据与开通编排。租户之间的数据隔离由后端登录上下文决定，本页不传租户过滤条件。
      </n-card>
    </div>
    <n-card :bordered="false" class="proCard">
      <BasicForm
        ref="searchFormRef"
        @register="register"
        @submit="reloadTable"
        @reset="reloadTable"
        @keyup.enter="reloadTable"
      />
      <BasicTable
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
      </BasicTable>
    </n-card>
    <Edit ref="editRef" @reloadTable="reloadTable" />
    <Open ref="openRef" @reloadTable="reloadTable" />
    <Renew ref="renewRef" @reloadTable="reloadTable" />
    <n-modal
      v-model:show="handoffVisible"
      preset="dialog"
      title="进入租户"
      class="tenant-handoff-modal"
      :mask-closable="false"
    >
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
        <n-space justify="end">
          <n-button @click="handoffVisible = false">取消</n-button>
          <n-button type="primary" :loading="handoffLoading" @click="confirmHandoff">
            进入租户
          </n-button>
        </n-space>
      </n-space>
    </n-modal>
  </div>
</template>

<script lang="ts" setup>
  import { h, reactive, ref, computed, onMounted } from 'vue';
  import { useDialog, useMessage } from 'naive-ui';
  import { BasicTable, TableAction } from '@/components/Table';
  import { BasicForm, useForm } from '@/components/Form/index';
  import { usePermission } from '@/hooks/web/usePermission';
  import { useDictStore } from '@/store/modules/dict';
  import { useUserStore } from '@/store/modules/user';
  import { buildTenantHandoffUrl } from '@/utils/plane';
  import { Handoff } from '@/api/tenant';
  import { List, Delete, Status, Export } from '@/api/system/tenant';
  import { PlusOutlined, DeleteOutlined, ExportOutlined } from '@vicons/antd';
  import { columns, schemas, loadOptions, State } from './model';
  import { adaTableScrollX } from '@/utils/hotgo';
  import { TENANT_STATUS_DICT, TenantStatusEnum } from '@/enums/tenantEnum';
  import Edit from './edit.vue';
  import Open from './open.vue';
  import Renew from './renew.vue';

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

  const checkedIds = ref([]);
  const handoffVisible = ref(false);
  const handoffLoading = ref(false);
  const handoffMode = ref<'super' | 'readonly'>('super');
  const handoffTarget = ref<Recordable>({ id: 0, name: '' });

  const actionColumn = reactive({
    width: 320,
    title: '操作',
    key: 'action',
    fixed: 'right',
    render(record: State) {
      return h(TableAction as any, {
        style: 'button',
        actions: [
          {
            label: '进入租户',
            onClick: handleHandoff.bind(null, record),
            auth: ['/tenant/handoff'],
            // 仅平台身份可签发；票据接口另强制平台超管、租户有效及一次性消费。
            ifShow: () =>
              (userStore.isPlatformView || userStore.isImpersonating) &&
              record.status === TenantStatusEnum.Enabled,
          },
          {
            label: '编辑',
            onClick: handleEdit.bind(null, record),
            auth: ['/tenant/edit'],
          },
          {
            label: '续期',
            onClick: handleRenew.bind(null, record),
            auth: ['/tenant/renew'],
          },
          {
            label: '停用',
            onClick: handleStatus.bind(null, record, TenantStatusEnum.Disabled),
            ifShow: () => record.status === TenantStatusEnum.Enabled,
            auth: ['/tenant/status'],
          },
          {
            label: '启用',
            onClick: handleStatus.bind(null, record, TenantStatusEnum.Enabled),
            ifShow: () => record.status === TenantStatusEnum.Disabled,
            auth: ['/tenant/status'],
          },
          {
            label: '删除',
            onClick: handleDelete.bind(null, record),
            auth: ['/tenant/delete'],
          },
        ],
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
  });
</script>

<style lang="less" scoped>
  .tenant-handoff-modal {
    width: 400px;
    max-width: calc(100vw - 32px);

    :deep(.n-dialog__icon) {
      display: none;
    }

    :deep(.n-dialog__title) {
      margin-bottom: 12px;
    }

    :deep(.n-alert__content) {
      font-size: 13px;
      line-height: 1.6;
    }
  }
</style>
