<template>
  <div>
    <div class="n-layout-page-header">
      <n-card :bordered="false" title="网站配置">
        配置政务门户基础信息与文章发布审批策略
      </n-card>
    </div>
    <n-grid cols="24 300:1 600:24" :x-gap="12">
      <n-grid-item span="6">
        <n-card :bordered="false" size="small" class="proCard">
          <n-thing
            v-for="item in tabs"
            :key="item.key"
            class="thing-cell"
            :class="{ 'thing-cell-on': activeTab === item.key }"
            @click="switchTab(item.key)"
          >
            <template #header>{{ item.name }}</template>
            <template #description>{{ item.desc }}</template>
          </n-thing>
        </n-card>
      </n-grid-item>
      <n-grid-item span="18">
        <n-card :bordered="false" size="small" :title="activeTitle" class="proCard">
          <n-spin :show="loading" description="请稍候...">
            <n-form
              v-if="activeTab === 'site'"
              ref="siteFormRef"
              :model="siteForm"
              :rules="siteRules"
              label-placement="left"
              :label-width="110"
            >
              <n-form-item label="网站名称" path="cmsSiteName">
                <n-input v-model:value="siteForm.cmsSiteName" placeholder="请输入网站名称" />
              </n-form-item>
              <n-form-item label="网站Logo" path="cmsSiteLogo">
                <FileChooser v-model:value="siteForm.cmsSiteLogo" file-type="image" :max-number="1" />
              </n-form-item>
              <n-form-item label="主办单位" path="cmsGovUnit">
                <n-input v-model:value="siteForm.cmsGovUnit" placeholder="请输入主办单位" />
              </n-form-item>
              <n-form-item label="政务编码" path="cmsGovCode">
                <n-input v-model:value="siteForm.cmsGovCode" placeholder="请输入政务编码" />
              </n-form-item>
              <n-form-item label="ICP备案号" path="cmsIcpNo">
                <n-input v-model:value="siteForm.cmsIcpNo" placeholder="请输入ICP备案号" />
              </n-form-item>
              <n-form-item label="联系电话" path="cmsContactPhone">
                <n-input v-model:value="siteForm.cmsContactPhone" placeholder="请输入联系电话" />
              </n-form-item>
              <n-form-item label="页脚文字" path="cmsFooterText">
                <n-input
                  v-model:value="siteForm.cmsFooterText"
                  type="textarea"
                  placeholder="请输入页脚文字"
                />
              </n-form-item>
              <n-form-item label="网站状态" path="cmsSiteStatus">
                <n-switch v-model:value="siteForm.cmsSiteStatus" />
                <template #feedback>关闭后门户站点可能不可访问</template>
              </n-form-item>
              <n-form-item v-if="hasPermission(['/cms/config/update'])">
                <n-button type="primary" :loading="saving" @click="saveSite">保存网站配置</n-button>
              </n-form-item>
            </n-form>

            <div v-else>
              <n-alert
                :type="meta.approvalEnabled ? 'success' : 'warning'"
                :bordered="false"
                class="meta-alert"
              >
                审批中心状态：
                <n-tag :type="meta.approvalEnabled ? 'success' : 'warning'" :bordered="false" size="small">
                  {{ meta.approvalEnabled ? '已启用' : '未启用' }}
                </n-tag>
                <span class="meta-message">{{ meta.message }}</span>
              </n-alert>
              <n-form
                ref="publishFormRef"
                :model="publishForm"
                label-placement="left"
                :label-width="180"
              >
                <n-form-item label="文章发布需要审批">
                  <n-switch v-model:value="publishForm.cmsPublishNeedApproval" />
                  <template #feedback>
                    开启后，未单独配置审批策略的栏目文章发布将自动提交审批中心审批
                  </template>
                </n-form-item>
                <n-form-item label="默认审批流">
                  <n-select
                    v-model:value="publishForm.cmsPublishFlowKey"
                    :options="flowOptions"
                    :disabled="!meta.approvalEnabled"
                    clearable
                    filterable
                    :placeholder="meta.approvalEnabled ? '请选择默认审批流' : meta.message || '审批模块未启用'"
                  />
                </n-form-item>
                <n-form-item label="审批模块停用时允许直接发布">
                  <n-switch v-model:value="publishForm.cmsAllowDirectPublishOnNoApproval" />
                  <template #feedback>
                    关闭时（推荐），审批模块停用将拦截发布提交；开启后允许直接发布
                  </template>
                </n-form-item>
                <n-form-item v-if="hasPermission(['/cms/config/update'])">
                  <n-button type="primary" :loading="saving" @click="savePublish">保存发布配置</n-button>
                </n-form-item>
              </n-form>
            </div>
          </n-spin>
        </n-card>
      </n-grid-item>
    </n-grid>
  </div>
</template>

<script lang="ts" setup>
  import { ref, computed, onMounted } from 'vue';
  import { useMessage } from 'naive-ui';
  import FileChooser from '@/components/FileChooser/index.vue';
  import { usePermission } from '@/hooks/web/usePermission';
  import { ConfigGet, ConfigUpdate, ConfigMeta } from '@/api/addons/cms';

  const message = useMessage();
  const { hasPermission } = usePermission();
  const activeTab = ref<'site' | 'publish'>('site');
  const loading = ref(false);
  const saving = ref(false);
  const siteFormRef = ref<any>(null);
  const publishFormRef = ref<any>(null);

  const tabs: Array<{ key: 'site' | 'publish'; name: string; desc: string }> = [
    { key: 'site', name: '网站基础配置', desc: '站点名称、Logo、主办单位与备案信息' },
    { key: 'publish', name: '文章发布与审批配置', desc: '发布审批开关、默认审批流与降级策略' },
  ];
  const activeTitle = computed(() =>
    activeTab.value === 'site' ? '网站基础配置' : '文章发布与审批配置'
  );

  const siteForm = ref({
    cmsSiteName: '政务门户网站',
    cmsSiteLogo: '',
    cmsGovUnit: '',
    cmsGovCode: '',
    cmsIcpNo: '',
    cmsContactPhone: '',
    cmsFooterText: '',
    cmsSiteStatus: true,
  });
  const siteRules = {
    cmsSiteName: {
      required: true,
      trigger: ['blur', 'input'],
      message: '请输入网站名称',
    },
  };
  const publishForm = ref({
    cmsPublishNeedApproval: true,
    cmsPublishFlowKey: 'gov_single_publish',
    cmsAllowDirectPublishOnNoApproval: false,
  });
  const meta = ref<{ approvalEnabled: boolean; flows: any[]; message: string }>({
    approvalEnabled: false,
    flows: [],
    message: '',
  });
  const flowOptions = computed(() =>
    (meta.value.flows || []).map((flow: any) => ({
      label: `${flow.name}（${flow.flowKey}）`,
      value: flow.flowKey,
    }))
  );

  function toBool(value: any, fallback: boolean) {
    if (typeof value === 'boolean') return value;
    if (value === 'true' || value === 1 || value === '1') return true;
    if (value === 'false' || value === 0 || value === '0') return false;
    return fallback;
  }

  function switchTab(key: 'site' | 'publish') {
    activeTab.value = key;
  }

  function loadSite() {
    return ConfigGet({ group: 'site' }).then((res) => {
      const list = res?.list || {};
      siteForm.value = {
        cmsSiteName: String(list.cmsSiteName ?? ''),
        cmsSiteLogo: String(list.cmsSiteLogo ?? ''),
        cmsGovUnit: String(list.cmsGovUnit ?? ''),
        cmsGovCode: String(list.cmsGovCode ?? ''),
        cmsIcpNo: String(list.cmsIcpNo ?? ''),
        cmsContactPhone: String(list.cmsContactPhone ?? ''),
        cmsFooterText: String(list.cmsFooterText ?? ''),
        cmsSiteStatus: toBool(list.cmsSiteStatus, true),
      };
    });
  }

  function loadPublish() {
    return ConfigGet({ group: 'publish' }).then((res) => {
      const list = res?.list || {};
      publishForm.value = {
        cmsPublishNeedApproval: toBool(list.cmsPublishNeedApproval, true),
        cmsPublishFlowKey: String(list.cmsPublishFlowKey ?? 'gov_single_publish'),
        cmsAllowDirectPublishOnNoApproval: toBool(list.cmsAllowDirectPublishOnNoApproval, false),
      };
    });
  }

  function loadMeta() {
    return ConfigMeta().then((res) => {
      meta.value = {
        approvalEnabled: !!res?.approvalEnabled,
        flows: res?.flows ?? [],
        message: res?.message ?? '',
      };
    });
  }

  function loadAll() {
    loading.value = true;
    Promise.all([loadSite().catch(() => {}), loadPublish().catch(() => {}), loadMeta().catch(() => {})]).finally(
      () => {
        loading.value = false;
      }
    );
  }

  function saveSite() {
    siteFormRef.value?.validate((errors) => {
      if (errors) {
        message.error('请填写完整信息');
        return;
      }
      saving.value = true;
      ConfigUpdate({
        group: 'site',
        list: { ...siteForm.value },
      })
        .then(() => {
          message.success('保存成功');
        })
        .finally(() => {
          saving.value = false;
        });
    });
  }

  function savePublish() {
    saving.value = true;
    ConfigUpdate({
      group: 'publish',
      list: {
        cmsPublishNeedApproval: publishForm.value.cmsPublishNeedApproval,
        cmsPublishFlowKey: publishForm.value.cmsPublishFlowKey || '',
        cmsAllowDirectPublishOnNoApproval: publishForm.value.cmsAllowDirectPublishOnNoApproval,
      },
    })
      .then(() => {
        message.success('保存成功');
      })
      .finally(() => {
        saving.value = false;
      });
  }

  onMounted(() => {
    loadAll();
  });
</script>

<style lang="less" scoped>
  .thing-cell {
    margin: 0 -16px 10px;
    padding: 5px 16px;

    &:hover {
      background: #f3f3f3;
      cursor: pointer;
    }
  }

  .thing-cell-on {
    background: #f0faff;
    color: #2d8cf0;
  }

  .meta-alert {
    margin-bottom: 16px;
  }

  .meta-message {
    margin-left: 8px;
    color: #595959;
  }
</style>
