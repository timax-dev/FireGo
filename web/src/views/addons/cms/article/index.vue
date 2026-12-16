<template>
  <div>
    <div class="n-layout-page-header">
      <n-card :bordered="false" title="文章管理">
        管理政务文章内容，按站点/栏目审批策略发布或提交审批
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
        :columns="columns"
        :request="loadDataTable"
        :row-key="(row) => row.id"
        :actionColumn="actionColumn"
        :scroll-x="scrollX"
        :resizeHeightOffset="-10000"
      >
        <template #tableTitle>
          <n-button
            v-if="hasPermission(['/cms/article/edit'])"
            type="primary"
            class="min-left-space"
            @click="addArticle"
          >
            <template #icon>
              <n-icon>
                <PlusOutlined />
              </n-icon>
            </template>
            新增文章
          </n-button>
        </template>
      </BasicTable>
    </n-card>
    <Edit ref="editRef" @reloadTable="reloadTable" />
    <Detail ref="detailRef" @reloadTable="reloadTable" />
  </div>
</template>

<script lang="ts" setup>
  import { h, reactive, ref, computed, onMounted, watch } from 'vue';
  import { useRoute, useRouter } from 'vue-router';
  import { useDialog, useMessage } from 'naive-ui';
  import { BasicTable, TableAction } from '@/components/Table';
  import { BasicForm, useForm } from '@/components/Form/index';
  import { usePermission } from '@/hooks/web/usePermission';
  import { PlusOutlined } from '@vicons/antd';
  import {
    ArticleList,
    ArticlePublish,
    ArticleDelete,
    ArticleOffline,
    ArticleCancelApproval,
    MenuOptions,
    ConfigGet,
    ConfigMeta,
  } from '@/api/addons/cms';
  import { columns, schemas, loadOptions, menuOptions, State } from './model';
  import {
    resolveArticleApprovalPolicy,
    getArticleActionVisibility,
    resolvePublishActionLabel,
    resolveApprovalRoutePath,
    buildApprovalJumpPath,
  } from '../policy';
  import { adaTableScrollX } from '@/utils/hotgo';
  import Edit from './edit.vue';
  import Detail from './detail.vue';

  const route = useRoute();
  const router = useRouter();
  const dialog = useDialog();
  const message = useMessage();
  const { hasPermission } = usePermission();
  const actionRef = ref();
  const searchFormRef = ref<any>({});
  const editRef = ref();
  const detailRef = ref();
  const menuMap = ref<Record<string, any>>({});
  const sitePolicy = ref<{ needApproval: boolean; flowKey: string }>({
    needApproval: true,
    flowKey: 'gov_single_publish',
  });
  const approvalMeta = ref<{ approvalEnabled: boolean; flows: any[]; message: string }>({
    approvalEnabled: true,
    flows: [],
    message: '',
  });

  function toBool(value: any, fallback: boolean) {
    if (typeof value === 'boolean') return value;
    if (value === 'true' || value === 1 || value === '1') return true;
    if (value === 'false' || value === 0 || value === '0') return false;
    return fallback;
  }

  function indexMenuMap(list: any[]) {
    const map: Record<string, any> = {};
    const walk = (nodes: any[]) => {
      for (const node of nodes || []) {
        map[String(node.id)] = node;
        if (node.children && node.children.length) {
          walk(node.children);
        }
      }
    };
    walk(list || []);
    return map;
  }

  function loadPolicyMeta() {
    MenuOptions()
      .then((res) => {
        menuOptions.value = res?.list ?? [];
        menuMap.value = indexMenuMap(menuOptions.value);
      })
      .catch(() => {
        menuMap.value = {};
      });
    ConfigGet({ group: 'publish' })
      .then((res) => {
        const list = res?.list || {};
        sitePolicy.value = {
          needApproval: toBool(list.cmsPublishNeedApproval, true),
          flowKey: String(list.cmsPublishFlowKey || 'gov_single_publish'),
        };
      })
      .catch(() => {
        // 保持默认策略
      });
    ConfigMeta()
      .then((res) => {
        approvalMeta.value = {
          approvalEnabled: !!res?.approvalEnabled,
          flows: res?.flows ?? [],
          message: res?.message ?? '',
        };
      })
      .catch(() => {
        approvalMeta.value = { approvalEnabled: true, flows: [], message: '' };
      });
  }

  function policyOf(record: State) {
    return resolveArticleApprovalPolicy(menuMap.value[String(record.menuId)], sitePolicy.value);
  }

  const actionColumn = reactive({
    width: 220,
    title: '操作',
    key: 'action',
    fixed: 'right',
    render(record: State) {
      const visibility = getArticleActionVisibility(record, {
        approvalEnabled: approvalMeta.value.approvalEnabled,
      });
      const policy = policyOf(record);
      return h(TableAction as any, {
        style: 'button',
        actions: [
          {
            label: '编辑',
            ifShow: () => visibility.edit,
            onClick: handleEdit.bind(null, record),
            auth: ['/cms/article/edit'],
          },
          {
            label: '详情',
            onClick: handleDetail.bind(null, record),
            auth: ['/cms/article/view'],
          },
        ],
        dropDownActions: [
          {
            label: resolvePublishActionLabel(policy),
            key: 'publish',
            ifShow: () => visibility.publish,
            auth: ['/cms/article/publish'],
          },
          {
            label: '审批进度',
            key: 'approvalDetail',
            ifShow: () => visibility.approvalDetail,
            auth: ['/cms/article/approvalDetail'],
          },
          {
            label: '撤回审批',
            key: 'cancelApproval',
            ifShow: () => visibility.cancelApproval,
            auth: ['/cms/article/cancelApproval'],
          },
          {
            label: '下线',
            key: 'offline',
            ifShow: () => visibility.offline,
            auth: ['/cms/article/offline'],
          },
          {
            label: '删除',
            key: 'delete',
            ifShow: () => visibility.delete,
            auth: ['/cms/article/delete'],
          },
        ],
        select: (key: string) => handleDropdownSelect(key, record),
      });
    },
  });

  function handleDropdownSelect(key: string, record: State) {
    if (key === 'publish') {
      handlePublish(record);
    } else if (key === 'approvalDetail') {
      handleDetail(record);
    } else if (key === 'cancelApproval') {
      handleCancelApproval(record);
    } else if (key === 'offline') {
      handleOffline(record);
    } else if (key === 'delete') {
      handleDelete(record);
    }
  }

  const scrollX = computed(() => adaTableScrollX(columns, actionColumn.width));

  const [register] = useForm({
    gridProps: { cols: '1 s:1 m:2 l:3 xl:4 2xl:4' },
    labelWidth: 80,
    schemas,
  });

  const loadDataTable = async (res) => {
    const params = { ...(searchFormRef.value?.formModel ?? {}), ...res };
    if (!params.keyword) delete params.keyword;
    if (!params.publishStatus) delete params.publishStatus;
    if (params.isTop === null || params.isTop === undefined) delete params.isTop;
    if (!params.menuId) delete params.menuId;
    return await ArticleList(params);
  };

  function reloadTable() {
    actionRef.value?.reload();
  }

  function addArticle() {
    editRef.value?.openModal(null);
  }

  function handleEdit(record: State) {
    editRef.value?.openModal(record);
  }

  function handleDetail(record: State) {
    detailRef.value?.openModal(record.id);
  }

  function gotoApproval(result: any) {
    const routePath = resolveApprovalRoutePath(router.getRoutes());
    const path = buildApprovalJumpPath(routePath, result?.instanceId || '');
    if (!path) {
      message.warning('未找到审批工作台菜单，请前往审批中心查看');
      return;
    }
    router.push(path);
  }

  function handlePublish(record: State) {
    ArticlePublish({ id: record.id }).then((res) => {
      if (res?.mode === 'approval') {
        dialog.info({
          title: '已提交审批',
          content: `文章已提交发布审批（流程：${res.approvalFlowKey || policyOf(record).flowKey}），可在审批中心查看审批进度。`,
          positiveText: '前往审批中心查看',
          negativeText: '留在当前页',
          onPositiveClick: () => {
            gotoApproval(res);
          },
        });
      } else {
        message.success('发布成功');
      }
      reloadTable();
    });
  }

  function handleCancelApproval(record: State) {
    dialog.warning({
      title: '撤回审批',
      content: `确定撤回文章「${record.title}」的发布审批吗？撤回后文章回到草稿状态。`,
      positiveText: '确定',
      negativeText: '取消',
      onPositiveClick: () => {
        ArticleCancelApproval({ id: record.id }).then(() => {
          message.success('已撤回审批');
          reloadTable();
        });
      },
    });
  }

  function handleOffline(record: State) {
    dialog.warning({
      title: '下线文章',
      content: `确定下线文章「${record.title}」吗？`,
      positiveText: '确定',
      negativeText: '取消',
      onPositiveClick: () => {
        ArticleOffline({ id: record.id }).then(() => {
          message.success('已下线');
          reloadTable();
        });
      },
    });
  }

  function handleDelete(record: State) {
    dialog.warning({
      title: '警告',
      content: `确定删除文章「${record.title}」吗？`,
      positiveText: '确定',
      negativeText: '取消',
      onPositiveClick: () => {
        ArticleDelete({ id: record.id }).then(() => {
          message.success('删除成功');
          reloadTable();
        });
      },
    });
  }

  function openFromQuery() {
    const articleId = Number(route.query.articleId || 0);
    if (articleId > 0 && detailRef.value) {
      detailRef.value.openModal(articleId);
    }
  }

  onMounted(() => {
    loadOptions();
    loadPolicyMeta();
    openFromQuery();
  });

  watch(
    () => route.query.articleId,
    (val) => {
      const articleId = Number(val || 0);
      if (articleId > 0) {
        detailRef.value?.openModal(articleId);
      }
    }
  );
</script>

<style lang="less" scoped></style>
