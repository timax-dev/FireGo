<template>
  <n-drawer v-model:show="showDrawer" :width="drawerWidth" placement="right">
    <n-drawer-content :title="formValue.id > 0 ? '编辑流程分类' : '新增流程分类'" closable :native-scrollbar="false">
      <n-form ref="formRef" :model="formValue" :rules="rules" label-placement="top">
        <n-form-item label="上级分类" path="pid">
          <n-tree-select
            v-model:value="parentPid"
            key-field="id"
            label-field="name"
            children-field="children"
            default-expand-all
            filterable
            clearable
            :options="parentOptions"
            placeholder="不选择则为一级分类"
            class="category-form-full"
          />
        </n-form-item>
        <n-form-item label="分类名称" path="name">
          <n-input v-model:value="formValue.name" maxlength="100" placeholder="例如 财务审批、费用报销" />
        </n-form-item>
        <n-form-item label="分类编码" path="code">
          <n-input
            v-model:value="formValue.code"
            :disabled="formValue.id > 0"
            maxlength="64"
            placeholder="例如 finance_pay（字母/数字/下划线/短横线）"
          />
        </n-form-item>
        <div class="category-form-hint">
          {{ formValue.id > 0 ? '分类编码创建后不可修改，流程通过编码归属分类。' : '流程通过分类编码归属到该分类，创建后编码不可修改。' }}
        </div>
        <n-form-item label="排序" path="sort">
          <n-input-number v-model:value="formValue.sort" :min="0" :max="9999" class="category-form-full" />
        </n-form-item>
        <n-form-item label="外部业务分类" path="isExternal">
          <n-switch v-model:value="formValue.isExternal" />
        </n-form-item>
        <div class="category-form-hint">
          开启后，该分类及其子分类下的流程仅由外部业务模块触发，分类树将标注「外部」标签，且自动在「发起申请」页隐藏。
        </div>
      </n-form>
      <template #footer>
        <n-space justify="end">
          <n-button @click="showDrawer = false">取消</n-button>
          <n-button type="primary" :loading="saving" @click="submit">保存</n-button>
        </n-space>
      </template>
    </n-drawer-content>
  </n-drawer>
</template>

<script lang="ts" setup>
  import { computed, reactive, ref } from 'vue';
  import { useMessage } from 'naive-ui';
  import { FlowCategoryEdit } from '@/api/addons/approval';
  import { adaModalWidth } from '@/utils/hotgo';
  import { excludeCategorySubtree, type ApprovalCategoryNode } from '../policy';

  const props = withDefaults(defineProps<{ tree?: ApprovalCategoryNode[] }>(), {
    tree: () => [],
  });
  const emit = defineEmits<{ (e: 'saved'): void }>();
  const message = useMessage();

  const showDrawer = ref(false);
  const saving = ref(false);
  const formRef = ref<any>(null);
  const drawerWidth = computed(() => adaModalWidth(460));

  const formValue = reactive({
    id: 0,
    pid: 0,
    name: '',
    code: '',
    sort: 10,
    isExternal: false,
  });

  const rules = {
    name: {
      required: true,
      trigger: ['blur', 'input'],
      message: '请输入分类名称',
    },
    code: [
      {
        required: true,
        trigger: ['blur', 'input'],
        message: '请输入分类编码',
      },
      {
        pattern: /^[A-Za-z0-9_-]+$/,
        trigger: ['blur', 'input'],
        message: '分类编码仅支持字母、数字、下划线、短横线',
      },
    ],
  };

  const parentPid = computed<number | null>({
    get: () => formValue.pid || 0,
    set: (val) => {
      formValue.pid = val ? Number(val) : 0;
    },
  });

  const parentOptions = computed(() => {
    const roots = excludeCategorySubtree(props.tree || [], formValue.id);
    return [{ id: 0, pid: 0, name: '顶级分类（无上级）', code: '', children: roots }];
  });

  function resetForm(record?: Record<string, any> | null, parentId = 0) {
    formRef.value?.restoreValidation?.();
    Object.assign(formValue, {
      id: Number(record?.id || 0),
      pid: Number(record?.pid ?? parentId ?? 0),
      name: String(record?.name || ''),
      code: String(record?.code || ''),
      sort: Number(record?.sort ?? 10),
      isExternal: Boolean(record?.isExternal),
    });
  }

  function openCreate(parentId = 0) {
    resetForm(null, parentId);
    showDrawer.value = true;
  }

  function openEdit(record: Record<string, any>) {
    resetForm(record, Number(record?.pid || 0));
    showDrawer.value = true;
  }

  function submit() {
    formRef.value?.validate((errors: any) => {
      if (errors) return;
      saving.value = true;
      FlowCategoryEdit({
        id: formValue.id,
        pid: formValue.pid || 0,
        name: String(formValue.name).trim(),
        code: String(formValue.code).trim(),
        sort: Number(formValue.sort || 0),
        isExternal: Boolean(formValue.isExternal),
      })
        .then(() => {
          message.success(formValue.id > 0 ? '分类更新成功' : '分类创建成功');
          showDrawer.value = false;
          emit('saved');
        })
        .finally(() => {
          saving.value = false;
        });
    });
  }

  defineExpose({ openCreate, openEdit });
</script>

<style lang="less" scoped>
  .category-form-full {
    width: 100%;
  }

  .category-form-hint {
    margin: -10px 0 14px;
    font-size: 12px;
    line-height: 1.5;
    color: #8c8c8c;
  }
</style>
