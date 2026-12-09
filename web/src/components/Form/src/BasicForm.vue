<template>
  <n-form v-bind="getBindValue" :model="formModel" ref="formElRef">
    <n-grid v-bind="getGrid">
      <n-gi v-bind="schema.giProps" v-for="schema in getSchema" :key="schema.field">
        <n-form-item :label="schema.label" :path="schema.field">
          <!--标签名右侧温馨提示-->
          <template #label v-if="schema.labelMessage">
            {{ schema.label }}
            <n-tooltip trigger="hover" :style="schema.labelMessageStyle">
              <template #trigger>
                <n-icon size="18" class="text-gray-400 cursor-pointer">
                  <QuestionCircleOutlined />
                </n-icon>
              </template>
              {{ schema.labelMessage }}
            </n-tooltip>
          </template>

          <!--判断插槽-->
          <template v-if="schema.slot">
            <slot
              :name="schema.slot"
              :model="formModel"
              :field="schema.field"
              :value="formModel[schema.field]"
            ></slot>
          </template>

          <!--NCheckbox-->
          <template v-else-if="schema.component === 'NCheckbox'">
            <n-checkbox-group v-model:value="formModel[schema.field]">
              <n-space>
                <n-checkbox
                  v-for="item in schema.componentProps.options"
                  :key="item.value"
                  :value="item.value"
                  :label="item.label"
                />
              </n-space>
            </n-checkbox-group>
          </template>

          <!--NRadioGroup-->
          <template v-else-if="schema.component === 'NRadioGroup'">
            <n-radio-group v-model:value="formModel[schema.field]">
              <n-radio-button
                v-for="item in schema.componentProps.options"
                :key="item.value"
                :value="item.value"
              >
                {{ item.label }}
              </n-radio-button>
            </n-radio-group>
          </template>
          <template v-else-if="schema.component === 'NTreeSelect'">
            <n-tree-select
              :class="{ isFull: schema.isFull !== false && getProps.isFull }"
              v-model:value="formModel[schema.field]"
              v-bind="getComponentProps(schema)"
            />
          </template>
          <template v-else-if="schema.component === 'NCascader'">
            <n-cascader
              :class="{ isFull: schema.isFull !== false && getProps.isFull }"
              v-model:value="formModel[schema.field]"
              v-bind="getComponentProps(schema)"
            />
          </template>
          <template v-else-if="schema.component === 'ComplexMemberPicker'">
            <ComplexMemberPicker
              :class="{ isFull: schema.isFull !== false && getProps.isFull }"
              v-model:value="formModel[schema.field]"
              v-bind="getComponentProps(schema)"
            />
          </template>
          <!--动态渲染表单组件-->
          <component
            v-else
            v-bind="getComponentProps(schema)"
            :is="schema.component"
            v-model:value="formModel[schema.field]"
            :class="{ isFull: schema.isFull !== false && getProps.isFull }"
          />
          <!--组件后面的内容-->
          <template v-if="schema.suffix">
            <slot
              :name="schema.suffix"
              :model="formModel"
              :field="schema.field"
              :value="formModel[schema.field]"
            ></slot>
          </template>
        </n-form-item>
      </n-gi>
      <!--提交 重置 展开 收起 按钮-->
      <n-gi
        :span="isInline ? 1 : 24"
        :suffix="!!isInline"
        #="{ overflow }"
        v-if="getProps.showActionButtonGroup"
      >
        <n-space
          align="center"
          :justify="isInline ? 'end' : 'start'"
          :style="{ 'margin-left': `${isInline ? 12 : getProps.labelWidth}px` }"
        >
          <n-button
            v-if="getProps.showSubmitButton"
            v-bind="getSubmitBtnOptions"
            @click="handleSubmit"
            :loading="loadingSub"
            >{{ getProps.submitButtonText }}</n-button
          >
          <n-button
            v-if="getProps.showResetButton"
            v-bind="getResetBtnOptions"
            @click="resetFields"
            >{{ getProps.resetButtonText }}</n-button
          >
          <n-button
            type="primary"
            text
            icon-placement="right"
            v-if="isInline && getProps.showAdvancedButton && needFold"
            @click="unfoldToggle"
          >
            <template #icon>
              <n-icon size="14" class="unfold-icon" v-if="gridCollapsed">
                <DownOutlined />
              </n-icon>
              <n-icon size="14" class="unfold-icon" v-else>
                <UpOutlined />
              </n-icon>
            </template>
            {{ gridCollapsed ? '展开' : '收起' }}
          </n-button>
        </n-space>
      </n-gi>
    </n-grid>
  </n-form>
</template>

<script lang="ts">
  import {
    defineComponent,
    reactive,
    ref,
    computed,
    unref,
    onMounted,
    nextTick,
    watch,
    defineExpose,
  } from 'vue';
  import { createPlaceholderMessage } from './helper';
  import { useFormEvents } from './hooks/useFormEvents';
  import { useFormValues } from './hooks/useFormValues';
  import ComplexMemberPicker from '../../ComplexMemberPicker/index.vue';
  import { basicProps } from './props';
  import { DownOutlined, UpOutlined, QuestionCircleOutlined } from '@vicons/antd';
  import type { Ref } from 'vue';
  import type { GridProps } from 'naive-ui/lib/grid';
  import type { FormSchema, FormProps, FormActionType } from './types/form';
  import { isArray, isBoolean, isFunction } from '@/utils/is';
  import { deepMerge } from '@/utils';
  import { usePermission } from '@/hooks/web/usePermission';
  import { ActionItem } from '@/components/Table';

  export default defineComponent({
    name: 'BasicForm',
    components: { DownOutlined, UpOutlined, QuestionCircleOutlined },
    props: {
      ...basicProps,
    },
    emits: ['reset', 'submit', 'register'],
    setup(props, { emit, attrs }) {
      const defaultFormModel = ref<Recordable>({});
      const formModel = reactive<Recordable>({});
      const propsRef = ref<Partial<FormProps>>({});
      const schemaRef = ref<Nullable<FormSchema[]>>(null);
      const formElRef = ref<Nullable<FormActionType>>(null);
      // 搜索区默认展开（false = 不折叠）。
      //
      // 原值为 true（默认收起成一行）。收起态下用户看不到被折叠的查询条件，
      // 容易误以为「展开/收起按钮点不动」或条件丢失。默认展开更符合直觉；
      // 条件较多时右上角仍可点「收起」恢复单行。
      const gridCollapsed = ref(false);
      const loadingSub = ref(false);
      const isUpdateDefaultRef = ref(false);
      const { hasPermission } = usePermission();

      const getSubmitBtnOptions = computed(() => {
        return Object.assign(
          {
            size: props.size,
            type: 'primary',
          },
          props.submitButtonOptions
        );
      });

      const getResetBtnOptions = computed(() => {
        return Object.assign(
          {
            size: props.size,
            type: 'default',
          },
          props.resetButtonOptions
        );
      });

      function getComponentProps(schema) {
        const compProps = schema.componentProps ?? {};
        const component = schema.component;
        return {
          clearable: true,
          placeholder: createPlaceholderMessage(unref(component)),
          ...compProps,
        };
      }

      const getProps = computed((): FormProps => {
        const formProps = { ...props, ...unref(propsRef) } as FormProps;
        const rulesObj: any = {
          rules: {},
        };
        const schemas: any = formProps.schemas || [];
        schemas.forEach((item) => {
          if (item.rules && isArray(item.rules)) {
            rulesObj.rules[item.field] = item.rules;
          }
        });
        return { ...formProps, ...unref(rulesObj) };
      });

      const isInline = computed(() => {
        const { layout } = unref(getProps);
        return layout === 'inline';
      });

      const getGrid = computed((): GridProps => {
        const { gridProps } = unref(getProps);
        return {
          ...gridProps,
          collapsed: isInline.value ? gridCollapsed.value : false,
          responsive: 'screen',
        };
      });

      const getBindValue = computed(
        () => ({ ...attrs, ...props, ...unref(getProps) }) as Recordable
      );

      const getSchema = computed((): FormSchema[] => {
        const rawSchemas: FormSchema[] = unref(schemaRef) || (unref(getProps).schemas as any);

        const schemas = rawSchemas.filter((schema) => {
          return hasPermission(schema.auth as string[]) && isIfShow(schema);
        });

        for (const schema of schemas) {
          const { defaultValue } = schema;
          // handle date type
          // dateItemType.includes(component as string)
          if (defaultValue) {
            schema.defaultValue = defaultValue;
          }
        }
        return schemas as FormSchema[];
      });

      const { handleFormValues, initDefault } = useFormValues({
        defaultFormModel,
        getSchema,
        formModel,
      });

      function isIfShow(action: ActionItem): boolean {
        const ifShow = action.ifShow;

        let isIfShow = true;

        if (isBoolean(ifShow)) {
          isIfShow = ifShow;
        }
        if (isFunction(ifShow)) {
          isIfShow = ifShow(action);
        }
        return isIfShow;
      }

      const { handleSubmit, validate, resetFields, getFieldsValue, clearValidate, setFieldsValue } =
        useFormEvents({
          emit,
          getProps,
          formModel,
          getSchema,
          formElRef: formElRef as Ref<FormActionType>,
          defaultFormModel,
          loadingSub,
          handleFormValues,
        });

      function unfoldToggle() {
        gridCollapsed.value = !gridCollapsed.value;
      }

      async function setProps(formProps: Partial<FormProps>): Promise<void> {
        propsRef.value = deepMerge(unref(propsRef) || {}, formProps);
      }

      const formActionType: Partial<FormActionType> = {
        getFieldsValue,
        setFieldsValue,
        resetFields,
        validate,
        clearValidate,
        setProps,
        submit: handleSubmit,
      };

      // 当showAdvancedButton为false时所有列表项应为全部显示
      watch(
        () => getProps.value.showAdvancedButton,
        (show) => {
          if (!show) gridCollapsed.value = false;
        },
        {
          immediate: true,
        }
      );

      watch(
        () => getSchema.value,
        (schema) => {
          if (unref(isUpdateDefaultRef)) {
            return;
          }
          if (schema?.length) {
            initDefault();
            isUpdateDefaultRef.value = true;
          }
        }
      );

      // needFold 是否真的需要「展开/收起」按钮。
      //
      // 判据：字段数按当前列数换行后，若超过 collapsedRows 行，折叠才有意义。
      // 不能用 n-grid 的 overflow 槽值——它在收起态会把操作按钮自身也算作
      // 一行，导致条件很少（一屏放得下）的页面也显示「收起」，点下去没有
      // 任何变化，使用者会认为按钮失效。
      //
      // cols 是响应式字符串（如 '1 s:1 m:2 l:3 xl:4 2xl:4'），取末尾最大列数
      // 作为上限估算；再与 DOM 实测的每行字段数取较小值，避免估算偏大。
      const needFold = ref(false);

      const calcNeedFold = () => {
        if (!isInline.value) {
          needFold.value = false;
          return;
        }
        const fieldCount = getSchema.value.length;
        const collapsedRows = getProps.value.collapsedRows ?? 1;
        // 从 grid-template-columns 读实际列数（最可靠）
        let cols = 1;
        const comp: any = formElRef.value;
        const el: HTMLElement | null = (comp && (comp.$el || comp)) || null;
        const gridEl = el && typeof el.querySelector === 'function' ? (el.querySelector('.n-grid') as HTMLElement | null) : null;
        if (gridEl) {
          const tpl = getComputedStyle(gridEl).gridTemplateColumns;
          const n = tpl ? tpl.split(' ').filter(Boolean).length : 1;
          if (n > 0) cols = n;
        }
        needFold.value = Math.ceil(fieldCount / cols) > collapsedRows;
      };

      onMounted(() => {
        initDefault();
        emit('register', formActionType);
        nextTick(() => calcNeedFold());
        window.addEventListener('resize', () => {
          setTimeout(() => calcNeedFold(), 200);
        });
      });

      return {
        formElRef,
        formModel,
        getGrid,
        getProps,
        getBindValue,
        getSchema,
        getSubmitBtnOptions,
        getResetBtnOptions,
        handleSubmit,
        resetFields,
        loadingSub,
        isInline,
        getComponentProps,
        unfoldToggle,
        needFold,
        setFieldsValue,
      };
    },
  });
</script>

<style lang="less" scoped>
  .isFull {
    width: 100%;
    justify-content: flex-start;
  }

  .unfold-icon {
    display: flex;
    align-items: center;
    height: 100%;
    margin-left: -3px;
  }
</style>
