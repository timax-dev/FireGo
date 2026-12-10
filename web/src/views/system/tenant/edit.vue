<template>
  <div>
    <n-modal
      v-model:show="showModal"
      :mask-closable="false"
      :show-icon="false"
      preset="dialog"
      transform-origin="center"
      :title="formValue.id > 0 ? '编辑租户 #' + formValue.id : '添加租户'"
      :style="{
        width: dialogWidth,
      }"
    >
      <n-scrollbar style="max-height: 87vh" class="pr-5">
        <n-spin :show="loading" description="请稍候...">
          <n-alert type="info" :bordered="false" class="mb-2">
            此处只维护租户主数据。新建可登录的租户请用「开通租户」，它会一并交付根部门、管理员角色与负责人账号。
          </n-alert>
          <n-form
            ref="formRef"
            :model="formValue"
            :rules="rules"
            :label-placement="settingStore.isMobile ? 'top' : 'left'"
            :label-width="100"
            class="py-4"
          >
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
                <n-form-item label="状态" path="status">
                  <n-select
                    v-model:value="formValue.status"
                    :options="dict.getOptionUnRef(TENANT_STATUS_DICT)"
                  />
                </n-form-item>
              </n-gi>
              <n-gi span="1">
                <n-form-item label="到期时间" path="expireAt">
                  <DatePicker v-model:formValue="formValue.expireAt" type="datetime" />
                </n-form-item>
              </n-gi>
              <n-gi span="2">
                <n-form-item label="到期说明">
                  <n-text depth="3">留空表示不限期（长期有效）。清空后保存即改为不限期。</n-text>
                </n-form-item>
              </n-gi>
              <n-gi span="1">
                <n-form-item label="套餐" path="packageId">
                  <n-select
                    clearable
                    placeholder="请选择套餐（留空=不指定）"
                    :options="packageOptions"
                    :value="formValue.packageId || null"
                    @update:value="(v) => (formValue.packageId = v || 0)"
                    style="width: 100%"
                  />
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
                <n-form-item label="备注" path="remark">
                  <n-input type="textarea" placeholder="备注" v-model:value="formValue.remark" />
                </n-form-item>
              </n-gi>
            </n-grid>
          </n-form>
        </n-spin>
      </n-scrollbar>
      <template #action>
        <n-space>
          <n-button @click="closeForm">取消</n-button>
          <n-button type="info" :loading="formBtnLoading" @click="confirmForm">确定</n-button>
        </n-space>
      </template>
    </n-modal>
  </div>
</template>

<script lang="ts" setup>
  import { ref, computed } from 'vue';
  import { useMessage } from 'naive-ui';
  import { useDictStore } from '@/store/modules/dict';
  import { useProjectSettingStore } from '@/store/modules/projectSetting';
  import { Edit, View } from '@/api/system/tenant';
  import { Option as PackageOption } from '@/api/package';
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
  const packageOptions = ref<any[]>([]);
  const originalPackageId = ref(0);
  const formRef = ref<any>({});
  const formBtnLoading = ref(false);
  const dialogWidth = computed(() => {
    return adaModalWidth(840);
  });

  // 提交表单。
  // 隔离红线：提交体不含 tenantId；config 原样回传，避免编辑把后端内部扩展配置清空。
  function confirmForm(e) {
    e.preventDefault();
    formRef.value.validate((errors) => {
      if (!errors) {
        formBtnLoading.value = true;
        Edit(formValue.value)
          .then((_res) => {
            message.success('操作成功');
            if (formValue.value.id > 0 && formValue.value.packageId !== originalPackageId.value) {
              message.info(
                '套餐已更新；如需把新套餐功能同步至该租户，请前往「套餐管理 → 同步存量租户」'
              );
            }
            originalPackageId.value = formValue.value.packageId;
            closeForm();
            emit('reloadTable');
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
    showModal.value = false;
    loading.value = false;
  }

  // 打开模态框：编辑时经 View 拉取完整行（含 config），保证回传不丢字段
  function openModal(state: State) {
    showModal.value = true;
    // 加载套餐下拉选项（仅启用）
    PackageOption()
      .then((res: any) => {
        const plist = res?.list ?? [];
        packageOptions.value = plist.map((p: any) => ({
          label: `${p.name}${p.durationDays > 0 ? '（' + p.durationDays + '天）' : '（不限期）'}`,
          value: p.id,
        }));
      })
      .catch(() => {});

    if (!state || state.id < 1) {
      formValue.value = newState(state);
      originalPackageId.value = 0;
      return;
    }

    loading.value = true;
    View({ id: state.id })
      .then((res) => {
        formValue.value = newState(res);
        originalPackageId.value = res?.packageId ?? 0;
      })
      .finally(() => {
        loading.value = false;
      });
  }

  defineExpose({
    openModal,
  });
</script>

<style lang="less"></style>
