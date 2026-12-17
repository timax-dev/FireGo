<template>
  <div>
    <n-drawer :show="show" :width="drawerWidth" placement="right" @update:show="(v) => emit('update:show', v)">
      <n-drawer-content title="条件分支配置" closable :native-scrollbar="false">
        <template v-if="localBranch">
          <n-form label-placement="top">
            <n-form-item label="分支名称">
              <n-input v-model:value="localBranch.name" placeholder="如：小额（<1000元）" />
            </n-form-item>

            <template v-if="localBranch.isDefault">
              <n-alert type="info" :bordered="false">
                默认分支（兜底分支）：当所有其他条件分支均未命中时，自动进入该分支执行，无需配置条件表达式。
              </n-alert>
            </template>

            <template v-else>
              <n-divider title-placement="left">快捷条件构造器</n-divider>
              <div class="builder-box">
                <div class="builder-row">
                  <n-select
                    v-model:value="builderField"
                    size="small"
                    :options="fieldOptions"
                    placeholder="选择表单字段"
                    filterable
                    clearable
                  />
                  <n-select
                    v-model:value="builderOp"
                    size="small"
                    :options="operatorOptions"
                    class="builder-op"
                  />
                  <n-input
                    v-model:value="builderVal"
                    size="small"
                    placeholder="比较值，如 1000 或 travel"
                  />
                </div>
                <n-space size="small" class="builder-actions">
                  <n-button size="tiny" type="primary" ghost @click="applyBuilder('replace')">
                    生成表达式
                  </n-button>
                  <n-button size="tiny" ghost @click="applyBuilder('and')">
                    + 且 (&&)
                  </n-button>
                  <n-button size="tiny" ghost @click="applyBuilder('or')">
                    + 或 (||)
                  </n-button>
                </n-space>
              </div>

              <n-form-item label="条件表达式（gflow expr 语法）" class="expr-item">
                <n-input
                  v-model:value="localBranch.expression"
                  type="textarea"
                  :autosize="{ minRows: 3, maxRows: 6 }"
                  placeholder="例如：msg.amount < 1000 或 msg.amount >= 1000 && msg.expenseType == 'travel'"
                />
              </n-form-item>

              <div class="expr-help">
                变量使用 <code>msg.字段名</code> 引用表单字段（数值直接写数字，文本用单引号如 <code>'travel'</code>）。
              </div>
            </template>
          </n-form>
        </template>

        <template #footer>
          <n-space justify="end">
            <n-button @click="emit('update:show', false)">取消</n-button>
            <n-button type="primary" @click="save">保存条件</n-button>
          </n-space>
        </template>
      </n-drawer-content>
    </n-drawer>
  </div>
</template>

<script lang="ts" setup>
  import { computed, ref, watch } from 'vue';
  import { useMessage } from 'naive-ui';
  import { adaModalWidth } from '@/utils/hotgo';
  import type { ConditionBranch, FormFieldSchema } from '../policy';
  import { isLayoutField } from '../form/model';

  const props = defineProps<{
    show: boolean;
    groupId: string;
    branch: ConditionBranch | null;
    formFields?: FormFieldSchema[];
  }>();

  const emit = defineEmits<{
    (e: 'update:show', value: boolean): void;
    (e: 'save', payload: { groupId: string; branchKey: string; name: string; expression: string }): void;
  }>();

  const message = useMessage();
  const drawerWidth = computed(() => adaModalWidth(520));
  const localBranch = ref<ConditionBranch | null>(null);
  const builderField = ref<string | null>(null);
  const builderOp = ref('<');
  const builderVal = ref('');

  const operatorOptions = [
    { label: '小于 (<)', value: '<' },
    { label: '小于等于 (<=)', value: '<=' },
    { label: '大于 (>)', value: '>' },
    { label: '大于等于 (>=)', value: '>=' },
    { label: '等于 (==)', value: '==' },
    { label: '不等于 (!=)', value: '!=' },
  ];

  const fieldOptions = computed(() =>
    (props.formFields || [])
      .filter((f) => !isLayoutField(f.type))
      .map((f) => ({
        label: `${f.label || f.name}（${f.name}）`,
        value: f.name,
        type: f.type,
      }))
  );

  watch(
    () => [props.show, props.branch] as const,
    ([visible, br]) => {
      if (visible && br) {
        localBranch.value = JSON.parse(JSON.stringify(br));
        builderField.value = fieldOptions.value[0]?.value || null;
        builderOp.value = '<';
        builderVal.value = '';
      }
    },
    { immediate: true }
  );

  function applyBuilder(mode: 'replace' | 'and' | 'or') {
    if (!localBranch.value) return;
    if (!builderField.value) {
      message.warning('请先选择表单字段');
      return;
    }
    const rawVal = builderVal.value.trim();
    if (!rawVal) {
      message.warning('请输入比较值');
      return;
    }
    const fieldMeta = fieldOptions.value.find((f) => f.value === builderField.value);
    const isNumeric = fieldMeta?.type === 'number' || fieldMeta?.type === 'money' || /^-?\d+(\.\d+)?$/.test(rawVal);
    const formattedVal = isNumeric ? rawVal : `'${rawVal.replace(/^['"]|['"]$/g, '')}'`;
    const clause = `msg.${builderField.value} ${builderOp.value} ${formattedVal}`;
    const cur = (localBranch.value.expression || '').trim();
    if (mode === 'replace' || !cur) {
      localBranch.value.expression = clause;
    } else {
      const joiner = mode === 'and' ? ' && ' : ' || ';
      localBranch.value.expression = `${cur}${joiner}${clause}`;
    }
  }

  function save() {
    if (!localBranch.value) return;
    const name = String(localBranch.value.name || '').trim() || '条件分支';
    const expression = localBranch.value.isDefault ? '' : String(localBranch.value.expression || '').trim();
    if (!localBranch.value.isDefault && !expression) {
      message.warning('非默认分支必须填写条件表达式');
      return;
    }
    emit('save', {
      groupId: props.groupId,
      branchKey: localBranch.value.key,
      name,
      expression,
    });
    emit('update:show', false);
  }
</script>

<style lang="less" scoped>
  .builder-box {
    padding: 12px;
    border-radius: 6px;
    background: #f7f9fc;
    border: 1px solid #e8ecf2;
    margin-bottom: 14px;
  }

  .builder-row {
    display: grid;
    grid-template-columns: 1.2fr 0.9fr 1fr;
    gap: 8px;
  }

  .builder-actions {
    margin-top: 10px;
  }

  .expr-item {
    margin-top: 8px;
  }

  .expr-help {
    font-size: 12px;
    color: #8c8c8c;
    line-height: 1.6;
  }
</style>
