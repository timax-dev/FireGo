<template>
  <div>
    <n-drawer v-model:show="showDrawer" :width="dialogWidth" placement="right">
      <n-drawer-content :title="formValue.id > 0 ? `编辑离岗代审规则 #${formValue.id}` : '新增离岗代审规则'" closable :native-scrollbar="false">
        <n-form ref="formRef" :model="formValue" :rules="delegateRules" label-placement="top">
          <n-form-item label="委托人">
            <n-select
              v-model:value="formValue.delegatorId"
              :options="memberOptions"
              filterable
              placeholder="默认为当前用户，可指定其他成员"
            />
          </n-form-item>
          <n-form-item label="代理人" path="delegateeId">
            <n-select
              v-model:value="formValue.delegateeId"
              :options="delegateeOptions"
              filterable
              placeholder="请选择同租户启用成员"
            />
          </n-form-item>
          <n-form-item label="生效时段">
            <n-date-picker
              v-model:value="timeRange"
              type="datetimerange"
              clearable
              class="delegate-full"
              start-placeholder="开始时间"
              end-placeholder="结束时间（留空表示长期）"
            />
          </n-form-item>
          <n-form-item label="同时转交名下在途待办">
            <n-switch v-model:value="formValue.transferExisting" />
          </n-form-item>
          <n-form-item label="备注">
            <n-input v-model:value="formValue.remark" placeholder="请输入备注（如出差、休假）" />
          </n-form-item>
        </n-form>
        <template #footer>
          <n-space>
            <n-button @click="showDrawer = false">取消</n-button>
            <n-button type="primary" :loading="saving" @click="save">保存</n-button>
          </n-space>
        </template>
      </n-drawer-content>
    </n-drawer>
  </div>
</template>

<script lang="ts" setup>
  import { computed, ref } from 'vue';
  import { useMessage } from 'naive-ui';
  import { DelegateEdit, FlowApproverOptions } from '@/api/addons/approval';
  import { adaModalWidth } from '@/utils/hotgo';
  import { delegateRules, newDelegateState, type DelegateState } from './model';

  const emit = defineEmits(['reloadTable']);
  const message = useMessage();
  const showDrawer = ref(false);
  const saving = ref(false);
  const formRef = ref<any>(null);
  const formValue = ref<DelegateState>(newDelegateState(null));
  const members = ref<Array<Record<string, any>>>([]);
  const timeRange = ref<[number, number] | null>(null);

  const dialogWidth = computed(() => adaModalWidth(620));
  const memberOptions = computed(() =>
    members.value.map((m: any) => ({ label: m.name || m.username || String(m.id), value: Number(m.id) }))
  );
  const delegateeOptions = computed(() =>
    memberOptions.value.filter((o) => o.value !== Number(formValue.value.delegatorId || 0))
  );

  function toTimestamp(val: any): number | null {
    if (!val) return null;
    const t = new Date(String(val).replace(' ', 'T')).getTime();
    return Number.isNaN(t) ? null : t;
  }

  function formatDate(ts: number) {
    const d = new Date(ts);
    const pad = (n: number) => String(n).padStart(2, '0');
    return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`;
  }

  function loadMembers() {
    FlowApproverOptions()
      .then((res: any) => {
        members.value = res?.users || [];
      })
      .catch(() => {
        members.value = [];
      });
  }

  function openModal(record: Record<string, any> | null, currentUserId?: number) {
    showDrawer.value = true;
    loadMembers();
    if (!record || !record.id) {
      formValue.value = newDelegateState(null);
      if (currentUserId) formValue.value.delegatorId = currentUserId;
      timeRange.value = null;
      return;
    }
    formValue.value = newDelegateState(record);
    const st = toTimestamp(record.startTime);
    const et = toTimestamp(record.endTime);
    // 长期规则（endTime 为空）保持 timeRange = null，避免编辑备注时静默改为 24 小时。
    timeRange.value = st && et ? ([st, et] as [number, number]) : null;
  }

  function save() {
    formRef.value?.validate((errors: any) => {
      if (errors) {
        message.error('请填写完整信息');
        return;
      }
      saving.value = true;
      const payload: Record<string, any> = {
        id: formValue.value.id,
        delegatorId: formValue.value.delegatorId || 0,
        delegateeId: formValue.value.delegateeId,
        transferExisting: formValue.value.transferExisting,
        remark: formValue.value.remark,
      };
      if (timeRange.value && timeRange.value.length === 2) {
        payload.startTime = formatDate(timeRange.value[0]);
        payload.endTime = formatDate(timeRange.value[1]);
      }
      DelegateEdit(payload)
        .then(() => {
          message.success('保存成功');
          showDrawer.value = false;
          emit('reloadTable');
        })
        .finally(() => {
          saving.value = false;
        });
    });
  }

  defineExpose({ openModal });
</script>

<style lang="less" scoped>
  .delegate-full {
    width: 100%;
  }
</style>
