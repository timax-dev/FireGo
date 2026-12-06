<template>
  <div>
    <n-modal
      v-model:show="showModal"
      :mask-closable="false"
      :show-icon="false"
      preset="dialog"
      transform-origin="center"
      :title="`租户续期 #${formValue.id}`"
      :style="{ width: dialogWidth }"
    >
      <n-spin :show="loading" description="请稍候...">
        <n-form
          ref="formRef"
          :model="formValue"
          :label-placement="settingStore.isMobile ? 'top' : 'left'"
          :label-width="110"
          class="py-4"
        >
          <n-form-item label="租户名称">
            <n-text>{{ formValue.name || '-' }}</n-text>
          </n-form-item>
          <n-form-item label="当前到期">
            <n-text>{{ formValue.currentExpireAt || '长期有效' }}</n-text>
          </n-form-item>
          <n-form-item label="新到期时间" path="expireAt">
            <DatePicker v-model:formValue="formValue.expireAt" type="datetime" />
          </n-form-item>
          <n-form-item label="说明">
            <n-text depth="3">
              留空并保存表示改为不限期。到期时间不能早于当前时间，由后端校验。
              租户到期后其用户将无法登录，续期即时生效。
            </n-text>
          </n-form-item>
        </n-form>
      </n-spin>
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
  import { useProjectSettingStore } from '@/store/modules/projectSetting';
  import { Renew } from '@/api/system/tenant';
  import { adaModalWidth } from '@/utils/hotgo';
  import DatePicker from '@/components/DatePicker/datePicker.vue';

  const emit = defineEmits(['reloadTable']);
  const message = useMessage();
  const settingStore = useProjectSettingStore();
  const loading = ref(false);
  const showModal = ref(false);
  const formBtnLoading = ref(false);
  const formRef = ref<any>({});

  const formValue = ref({
    id: 0,
    name: '',
    currentExpireAt: '' as string | null,
    expireAt: null as string | null,
  });

  const dialogWidth = computed(() => adaModalWidth(560));

  function confirmForm(e) {
    e.preventDefault();
    formBtnLoading.value = true;
    // expireAt 留空 → 后端写 NULL（不限期）；仅传 id 与 expireAt，不含其它字段
    Renew({ id: formValue.value.id, expireAt: formValue.value.expireAt })
      .then((res) => {
        message.success(res?.expireAt ? `续期成功，新到期时间 ${res.expireAt}` : '已改为不限期');
        closeForm();
        emit('reloadTable');
      })
      .finally(() => {
        formBtnLoading.value = false;
      });
  }

  function closeForm() {
    showModal.value = false;
    loading.value = false;
  }

  function openModal(record: Recordable) {
    formValue.value = {
      id: record.id,
      name: record.name ?? '',
      currentExpireAt: record.expireAt ?? '',
      expireAt: record.expireAt ?? null,
    };
    showModal.value = true;
  }

  defineExpose({
    openModal,
  });
</script>

<style lang="less" scoped></style>