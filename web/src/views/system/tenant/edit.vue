<template>
  <n-drawer v-model:show="showModal" :width="dialogWidth" placement="right">
    <n-drawer-content
      :title="formValue.id > 0 ? '编辑租户 #' + formValue.id : '添加租户'"
      closable
      :native-scrollbar="false"
    >
      <n-spin :show="loading" description="请稍候...">
        <n-alert type="info" :bordered="false" class="mb-2">
          此处只维护租户主数据。新建可登录的租户请用「开通租户」；模块与菜单权限请通过租户列表的「功能授权」配置。
        </n-alert>
        <n-form
          ref="formRef"
          :model="formValue"
          :rules="rules"
          :label-placement="settingStore.isMobile ? 'top' : 'left'"
          :label-width="100"
          class="py-4"
        >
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
              <n-form-item label="状态" path="status">
                <n-select
                  v-model:value="formValue.status"
                  :options="dict.getOptionUnRef(TENANT_STATUS_DICT)"
                />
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
              <n-form-item label="到期时间" path="expireAt">
                <DatePicker v-model:formValue="formValue.expireAt" type="datetime" />
              </n-form-item>
            </n-gi>
            <n-gi span="1">
              <n-form-item label="独立域名" path="domain">
                <n-input
                  placeholder="域名路由待产品口径，当前仅存储"
                  v-model:value="formValue.domain"
                />
              </n-form-item>
            </n-gi>
            <n-gi span="2">
              <n-form-item label="到期说明">
                <n-text depth="3">留空表示不限期（长期有效）。清空后保存即改为不限期。</n-text>
              </n-form-item>
            </n-gi>
            <n-gi span="2">
              <n-form-item label="功能授权">
                <n-text depth="3">
                  模块与菜单权限请在租户列表点击「功能授权」统一配置（成员上限也可在那里调整）。
                </n-text>
              </n-form-item>
            </n-gi>
            <n-gi span="2">
              <n-form-item label="备注" path="remark">
                <n-input type="textarea" placeholder="备注" v-model:value="formValue.remark" />
              </n-form-item>
            </n-gi>
          </n-grid>
        </n-form>
      </n-spin>
      <template #footer>
        <n-space>
          <n-button @click="closeForm">取消</n-button>
          <n-button
            type="info"
            :loading="formBtnLoading"
            :disabled="loading"
            @click="confirmForm"
          >
            确定
          </n-button>
        </n-space>
      </template>
    </n-drawer-content>
  </n-drawer>
</template>

<script lang="ts" setup>
  import { ref, computed } from 'vue';
  import { useMessage } from 'naive-ui';
  import { useDictStore } from '@/store/modules/dict';
  import { useProjectSettingStore } from '@/store/modules/projectSetting';
  import { Edit, View } from '@/api/system/tenant';
  import { State, newState, rules } from './model';
  import { TENANT_STATUS_DICT } from '@/enums/tenantEnum';
  import { adaModalWidth } from '@/utils/hotgo';
  import DatePicker from '@/components/DatePicker/datePicker.vue';

  const emit = defineEmits(['reloadTable']);
  const message = useMessage();
  const settingStore = useProjectSettingStore();
  const dict = useDictStore();
  const loading = ref(false);
  const showModal = ref(false);
  const formValue = ref<State>(newState(null));
  const formRef = ref<any>({});
  const formBtnLoading = ref(false);
  const dialogWidth = computed(() => adaModalWidth(840));
  let loadSeq = 0;

  // 提交表单。
  // 隔离红线：提交体不含 tenantId；config 原样回传，避免编辑把后端内部扩展配置清空。
  function confirmForm(e: Event) {
    e.preventDefault();
    if (loading.value || formBtnLoading.value) return;
    formRef.value.validate((errors) => {
      if (!errors) {
        formBtnLoading.value = true;
        Edit({
          ...formValue.value,
          memberLimit: Number(formValue.value.memberLimit ?? 0),
        })
          .then((_res) => {
            message.success('操作成功');
            closeForm();
            emit('reloadTable');
          })
          .catch(() => {
            // 错误由全局拦截器提示
          })
          .finally(() => {
            formBtnLoading.value = false;
          });
      } else {
        message.error('请填写完整信息');
      }
    });
  }

  function closeForm() {
    loadSeq++;
    showModal.value = false;
    loading.value = false;
  }

  // 打开抽屉：编辑时经 View 拉取完整行（含 config / memberLimit），保证回传不丢字段
  function openModal(state: State) {
    const seq = ++loadSeq;
    formValue.value = newState(state);
    formRef.value?.restoreValidation?.();
    showModal.value = true;
    if (!state || state.id < 1) {
      loading.value = false;
      return;
    }

    loading.value = true;
    View({ id: state.id })
      .then((res) => {
        if (seq !== loadSeq) return;
        formValue.value = newState(res);
      })
      .catch(() => {
        // 错误由全局拦截器提示
      })
      .finally(() => {
        if (seq === loadSeq) {
          loading.value = false;
        }
      });
  }

  defineExpose({
    openModal,
  });
</script>

<style lang="less" scoped>
  .full-width {
    width: 100%;
  }
</style>
