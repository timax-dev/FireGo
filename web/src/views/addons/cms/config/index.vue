<template>
  <div>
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
                  <div class="flow-bind-box">
                    <template v-if="!meta.approvalEnabled">
                      <n-alert type="warning" :bordered="false" class="flow-bind-alert">
                        {{ meta.message || '审批中心模块未启用，无法配置发布审批流' }}
                      </n-alert>
                    </template>
                    <template v-else-if="flowOptions.length === 0">
                      <n-alert type="warning" :bordered="false" class="flow-bind-alert">
                        <div class="flow-bind-row">
                          <span>尚未在审批中心创建绑定「CMS 文章发布」的审批流（需在流程设计步骤 2 选择「外部业务免表单 → 政务CMS · 文章发布」）。</span>
                          <n-button size="small" type="primary" @click="goApprovalFlow">
                            前往审批中心创建
                          </n-button>
                        </div>
                      </n-alert>
                    </template>
                    <template v-else-if="flowOptions.length === 1">
                      <div class="flow-single-card">
                        <div class="flow-bind-row">
                          <n-space align="center" :size="8">
                            <n-tag type="success" size="small" :bordered="false">已自动关联</n-tag>
                            <span class="flow-single-name">{{ flowOptions[0].label }}</span>
                          </n-space>
                          <n-button size="tiny" secondary type="primary" @click="goApprovalFlow">
                            去审批中心管理
                          </n-button>
                        </div>
                        <div class="flow-bind-tip">
                          审批中心仅存在唯一适用于 CMS 的审批流，系统已自动生效，无需在两处重复配置；如需按栏目区分多套流程，可前往审批中心新增。
                        </div>
                      </div>
                    </template>
                    <template v-else>
                      <div class="flow-multi-row">
                        <n-select
                          v-model:value="publishForm.cmsPublishFlowKey"
                          :options="flowOptions"
                          clearable
                          filterable
                          placeholder="请选择默认审批流（仅展示绑定 CMS 的流程）"
                        />
                        <n-button secondary type="primary" @click="goApprovalFlow">
                          去审批中心管理
                        </n-button>
                      </div>
                      <div class="flow-bind-tip">
                        仅展示审批中心已绑定「CMS 文章发布」的免表单流程；此处指定全站默认流，特殊栏目可在「栏目管理」按需覆盖。
                      </div>
                    </template>
                  </div>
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
  import { useRouter } from 'vue-router';
  import { useMessage } from 'naive-ui';
  import FileChooser from '@/components/FileChooser/index.vue';
  import { usePermission } from '@/hooks/web/usePermission';
  import { ConfigGet, ConfigUpdate, ConfigMeta } from '@/api/addons/cms';

  const router = useRouter();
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
  const meta = ref<{ approvalEnabled: boolean; approvalFlowPath: string; flows: any[]; message: string }>({
    approvalEnabled: false,
    approvalFlowPath: '',
    flows: [],
    message: '',
  });
  const flowOptions = computed(() =>
    (meta.value.flows || []).map((flow: any) => ({
      label: `${flow.name}（${flow.flowKey}）`,
      value: flow.flowKey,
    }))
  );

  function goApprovalFlow() {
    if (!meta.value.approvalFlowPath) {
      message.warning('未获取到审批中心流程设计入口，请确认已分配相应菜单权限');
      return;
    }
    router.push(meta.value.approvalFlowPath);
  }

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
      const flows = res?.flows ?? [];
      meta.value = {
        approvalEnabled: !!res?.approvalEnabled,
        approvalFlowPath: String(res?.approvalFlowPath ?? ''),
        flows,
        message: res?.message ?? '',
      };
      // 审批中心仅存在唯一适用于 CMS 的审批流时，自动同步默认绑定，避免两头手工配置。
      if (flows.length === 1 && flows[0]?.flowKey) {
        publishForm.value.cmsPublishFlowKey = String(flows[0].flowKey);
      }
    });
  }

  function loadAll() {
    loading.value = true;
    Promise.all([loadSite().catch(() => {}), loadPublish().catch(() => {}), loadMeta().catch(() => {})])
      .then(() => {
        if (meta.value.flows.length === 1 && meta.value.flows[0]?.flowKey) {
          publishForm.value.cmsPublishFlowKey = String(meta.value.flows[0].flowKey);
        }
      })
      .finally(() => {
        loading.value = false;
      });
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
    const effectiveFlowKey =
      flowOptions.value.length === 1
        ? String(flowOptions.value[0].value || '')
        : publishForm.value.cmsPublishFlowKey || '';
    ConfigUpdate({
      group: 'publish',
      list: {
        cmsPublishNeedApproval: publishForm.value.cmsPublishNeedApproval,
        cmsPublishFlowKey: effectiveFlowKey,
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

  .flow-bind-box {
    width: 100%;
  }

  .flow-bind-alert {
    width: 100%;
  }

  .flow-bind-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    flex-wrap: wrap;
  }

  .flow-single-card {
    width: 100%;
    padding: 10px 12px;
    border: 1px solid #e5e7eb;
    border-radius: 6px;
    background: #fafafa;
  }

  .flow-single-name {
    font-weight: 500;
    color: #262626;
  }

  .flow-multi-row {
    display: flex;
    align-items: center;
    gap: 8px;
    width: 100%;
  }

  .flow-bind-tip {
    margin-top: 6px;
    font-size: 12px;
    color: #8c8c8c;
    line-height: 1.5;
  }
</style>
