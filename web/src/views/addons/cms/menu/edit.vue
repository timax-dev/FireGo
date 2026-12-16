<template>
  <div>
    <n-drawer v-model:show="showModal" :width="dialogWidth" placement="right">
      <n-drawer-content
        :title="formValue.id > 0 ? `编辑栏目 #${formValue.id}` : '添加栏目'"
        closable
        :native-scrollbar="false"
      >
        <n-spin :show="loading" description="请稍候...">
          <n-form
            ref="formRef"
            :model="formValue"
            :rules="rules"
            :label-placement="settingStore.isMobile ? 'top' : 'left'"
            :label-width="110"
            class="py-2"
          >
            <n-grid cols="1 s:1 m:2 l:2 xl:2 2xl:2" responsive="screen">
              <n-gi span="2">
                <n-form-item label="上级栏目" path="pid">
                  <n-tree-select
                    v-model:value="parentPid"
                    key-field="id"
                    label-field="name"
                    default-expand-all
                    filterable
                    clearable
                    :options="menuTreeOptions"
                    placeholder="不选择则为顶级栏目"
                  />
                </n-form-item>
              </n-gi>
              <n-gi>
                <n-form-item label="栏目名称" path="name">
                  <n-input v-model:value="formValue.name" placeholder="例如 通知公告" />
                </n-form-item>
              </n-gi>
              <n-gi>
                <n-form-item label="栏目编码" path="code">
                  <n-input v-model:value="formValue.code" placeholder="例如 gov_notice" />
                </n-form-item>
              </n-gi>
              <n-gi>
                <n-form-item label="栏目类型" path="menuType">
                  <n-select v-model:value="formValue.menuType" :options="menuTypeOptions" />
                </n-form-item>
              </n-gi>
              <n-gi>
                <n-form-item label="链接地址" path="linkUrl">
                  <n-input v-model:value="formValue.linkUrl" placeholder="外链栏目可填写链接" />
                </n-form-item>
              </n-gi>
              <n-gi>
                <n-form-item label="图标" path="icon">
                  <n-input v-model:value="formValue.icon" placeholder="可选图标名称" />
                </n-form-item>
              </n-gi>
              <n-gi>
                <n-form-item label="审批策略" path="needApproval">
                  <n-select
                    v-model:value="formValue.needApproval"
                    :options="needApprovalOptions"
                  />
                </n-form-item>
              </n-gi>
              <n-gi>
                <n-form-item label="覆盖审批流" path="approvalFlowKey">
                  <n-select
                    v-model:value="formValue.approvalFlowKey"
                    clearable
                    filterable
                    :options="flowOptions"
                    :placeholder="approvalMeta.approvalEnabled ? '留空则跟随站点配置' : approvalMeta.message"
                  />
                </n-form-item>
              </n-gi>
              <n-gi>
                <n-form-item label="导航显示" path="showInNav">
                  <n-switch v-model:value="formValue.showInNav" :checked-value="1" :unchecked-value="0" />
                </n-form-item>
              </n-gi>
              <n-gi>
                <n-form-item label="排序" path="sort">
                  <n-input-number v-model:value="formValue.sort" placeholder="请输入排序" />
                </n-form-item>
              </n-gi>
              <n-gi>
                <n-form-item label="状态" path="status">
                  <n-select v-model:value="formValue.status" :options="statusOptions" />
                </n-form-item>
              </n-gi>
              <n-gi span="2">
                <n-form-item label="备注" path="remark">
                  <n-input v-model:value="formValue.remark" type="textarea" placeholder="请输入备注" />
                </n-form-item>
              </n-gi>
            </n-grid>
          </n-form>
        </n-spin>
        <template #footer>
          <n-space>
            <n-button @click="closeForm">取消</n-button>
            <n-button type="info" :loading="formBtnLoading" @click="confirmForm">保存</n-button>
          </n-space>
        </template>
      </n-drawer-content>
    </n-drawer>
  </div>
</template>

<script lang="ts" setup>
  import { ref, computed } from 'vue';
  import { useMessage } from 'naive-ui';
  import { MenuView, MenuEdit, MenuOptions, ConfigMeta } from '@/api/addons/cms';
  import { State, newState, rules } from './model';
  import { useDictStore } from '@/store/modules/dict';
  import { useProjectSettingStore } from '@/store/modules/projectSetting';
  import { adaModalWidth } from '@/utils/hotgo';

  const emit = defineEmits(['reloadTable']);
  const message = useMessage();
  const settingStore = useProjectSettingStore();
  const dict = useDictStore();
  const loading = ref(false);
  const showModal = ref(false);
  const formValue = ref<State>(newState(null));
  const formRef = ref<any>({});
  const formBtnLoading = ref(false);
  const menuTreeOptions = ref<any[]>([]);
  const approvalMeta = ref<{ approvalEnabled: boolean; flows: any[]; message: string }>({
    approvalEnabled: false,
    flows: [],
    message: '',
  });

  const dialogWidth = computed(() => adaModalWidth(780));
  const parentPid = computed<number | null>({
    get: () => (formValue.value.pid && formValue.value.pid > 0 ? formValue.value.pid : null),
    set: (val) => {
      formValue.value.pid = val ? Number(val) : 0;
    },
  });
  const menuTypeOptions = computed(() => dict.getOptionUnRef('cmsMenuType') ?? []);
  const needApprovalOptions = computed(() => dict.getOptionUnRef('cmsNeedApproval') ?? []);
  const statusOptions = computed(() => dict.getOptionUnRef('sys_normal_disable') ?? []);
  const flowOptions = computed(() =>
    (approvalMeta.value.flows || []).map((flow) => ({
      label: `${flow.name}（${flow.flowKey}）`,
      value: flow.flowKey,
    }))
  );

  function loadAuxiliary() {
    MenuOptions()
      .then((res) => {
        menuTreeOptions.value = res?.list ?? [];
      })
      .catch(() => {
        menuTreeOptions.value = [];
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
        approvalMeta.value = { approvalEnabled: false, flows: [], message: '' };
      });
  }

  function confirmForm(e) {
    e.preventDefault();
    formRef.value.validate((errors) => {
      if (errors) {
        message.error('请填写完整信息');
        return;
      }
      formBtnLoading.value = true;
      MenuEdit({
        id: formValue.value.id,
        pid: formValue.value.pid || 0,
        name: formValue.value.name,
        code: formValue.value.code,
        menuType: formValue.value.menuType,
        linkUrl: formValue.value.linkUrl,
        icon: formValue.value.icon,
        needApproval: formValue.value.needApproval,
        approvalFlowKey: formValue.value.approvalFlowKey || '',
        showInNav: formValue.value.showInNav,
        sort: formValue.value.sort,
        status: formValue.value.status,
        remark: formValue.value.remark,
      })
        .then(() => {
          message.success('保存成功');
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

  function openModal(state: State | null) {
    showModal.value = true;
    loadAuxiliary();
    if (!state || state.id < 1) {
      formValue.value = newState(state || null);
      return;
    }
    loading.value = true;
    MenuView({ id: state.id })
      .then((res) => {
        formValue.value = newState(res);
      })
      .finally(() => {
        loading.value = false;
      });
  }

  defineExpose({ openModal });
</script>

<style lang="less" scoped></style>
