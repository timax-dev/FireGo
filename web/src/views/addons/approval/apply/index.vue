<template>
  <div>
    <n-card :bordered="false" class="proCard">
      <div class="apply-toolbar">
        <n-input
          v-model:value="keyword"
          placeholder="搜索可发起模板名称/流程标识"
          clearable
          class="apply-search"
          @keyup.enter="loadTemplates"
          @clear="loadTemplates"
        />
        <n-button type="primary" :loading="loading" @click="loadTemplates">刷新模板</n-button>
      </div>
      <n-spin :show="loading" description="请稍候...">
        <n-empty v-if="templates.length === 0" description="暂无可发起的审批模板" />
        <div v-for="group in groups" :key="group.category" class="apply-group">
          <div class="apply-group-title">{{ group.label || group.category || '其他' }}</div>
          <n-grid cols="1 s:2 m:3 l:4 xl:4 2xl:4" responsive="screen" :x-gap="12" :y-gap="12">
            <n-gi v-for="tpl in group.templates" :key="tpl.flowKey">
              <n-card class="template-card" hoverable size="small" @click="openApply(tpl)">
                <div class="template-card-head">
                  <n-icon size="30" class="template-card-icon">
                    <component :is="resolveIcon(tpl.icon)" />
                  </n-icon>
                  <n-tag size="small" :bordered="false">
                    {{ tpl.categoryLabel || dict.getLabel('approvalCategory', tpl.category) || tpl.category }}
                  </n-tag>
                </div>
                <div class="template-card-name">{{ tpl.name }}</div>
                <div class="template-card-desc">{{ tpl.description || '点击填写表单并提交申请' }}</div>
                <div class="template-card-foot">
                  <span class="template-card-key">{{ tpl.flowKey }}</span>
                  <n-button size="tiny" type="primary">发起申请</n-button>
                </div>
              </n-card>
            </n-gi>
          </n-grid>
        </div>
      </n-spin>
    </n-card>
    <ApplyDrawer ref="drawerRef" @submitted="handleSubmitted" />
  </div>
</template>

<script lang="ts" setup>
  import { ref, onMounted } from 'vue';
  import { useRouter } from 'vue-router';
  import { useMessage } from 'naive-ui';
  import {
    AccountBookOutlined,
    AuditOutlined,
    SendOutlined,
    ProfileOutlined,
    FileTextOutlined,
    FormOutlined,
    DashboardOutlined,
  } from '@vicons/antd';
  import { ApplyTemplates } from '@/api/addons/approval';
  import { useDictStore } from '@/store/modules/dict';
  import { resolveApprovalRoutePath, buildApprovalJumpPath } from '../policy';
  import ApplyDrawer from './ApplyDrawer.vue';

  const router = useRouter();
  const message = useMessage();
  const dict = useDictStore();
  const loading = ref(false);
  const keyword = ref('');
  const groups = ref<any[]>([]);
  const templates = ref<any[]>([]);
  const drawerRef = ref();

  const iconMap: Record<string, any> = {
    AccountBookOutlined,
    AuditOutlined,
    SendOutlined,
    ProfileOutlined,
    FileTextOutlined,
    FormOutlined,
    DashboardOutlined,
  };

  function resolveIcon(name: string) {
    return iconMap[name] || AuditOutlined;
  }

  function loadTemplates() {
    loading.value = true;
    ApplyTemplates(keyword.value ? { keyword: keyword.value } : {})
      .then((res) => {
        groups.value = res?.groups || [];
        templates.value = res?.list || [];
      })
      .catch(() => {
        groups.value = [];
        templates.value = [];
      })
      .finally(() => {
        loading.value = false;
      });
  }

  function openApply(tpl: any) {
    drawerRef.value?.openModal(tpl);
  }

  function handleSubmitted(res: any) {
    const instanceId = res?.instanceId;
    if (!instanceId) {
      loadTemplates();
      return;
    }
    const routePath = resolveApprovalRoutePath(router.getRoutes());
    const path = buildApprovalJumpPath(routePath, instanceId);
    if (!path) {
      loadTemplates();
      return;
    }
    message.info('申请已提交，可在审批工作台查看进度');
    router.push(path);
  }

  onMounted(() => {
    dict.loadOptions(['approvalCategory', 'approvalFlowStatus']);
    loadTemplates();
  });
</script>

<style lang="less" scoped>
  .apply-toolbar {
    display: flex;
    align-items: center;
    gap: 10px;
    margin-bottom: 16px;
  }

  .apply-search {
    max-width: 360px;
  }

  .apply-group {
    margin-bottom: 18px;
  }

  .apply-group-title {
    font-size: 15px;
    font-weight: 600;
    margin-bottom: 10px;
    color: #333;
  }

  .template-card {
    cursor: pointer;
  }

  .template-card-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 10px;
  }

  .template-card-icon {
    color: #2d8cf0;
  }

  .template-card-name {
    font-size: 15px;
    font-weight: 600;
    margin-bottom: 6px;
  }

  .template-card-desc {
    font-size: 12px;
    color: #8c8c8c;
    min-height: 34px;
    line-height: 1.5;
  }

  .template-card-foot {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-top: 10px;
  }

  .template-card-key {
    font-size: 12px;
    color: #bfbfbf;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    max-width: 150px;
  }
</style>
