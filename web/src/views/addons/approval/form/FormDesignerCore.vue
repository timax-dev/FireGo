<template>
  <div class="fd-root">
    <!-- 顶部设计器工具栏 -->
    <div v-if="showToolbar" class="fd-toolbar">
      <div class="fd-toolbar-left">
        <slot name="toolbar-left">
          <span class="fd-toolbar-title">{{ title || '未命名表单' }}</span>
        </slot>
      </div>
      <div class="fd-toolbar-center">
        <n-tooltip trigger="hover">
          <template #trigger>
            <n-button size="small" quaternary :disabled="!canUndo" @click="undo">
              <template #icon><n-icon><UndoOutlined /></n-icon></template>
            </n-button>
          </template>
          撤销
        </n-tooltip>
        <n-tooltip trigger="hover">
          <template #trigger>
            <n-button size="small" quaternary :disabled="!canRedo" @click="redo">
              <template #icon><n-icon><RedoOutlined /></n-icon></template>
            </n-button>
          </template>
          重做
        </n-tooltip>
        <n-divider vertical />
        <n-button size="small" quaternary :disabled="innerFields.length === 0" @click="clearCanvas">
          <template #icon><n-icon><ClearOutlined /></n-icon></template>
          清空
        </n-button>
        <n-button size="small" quaternary @click="openPreview">
          <template #icon><n-icon><EyeOutlined /></n-icon></template>
          预览试填
        </n-button>
        <n-button size="small" quaternary @click="openJsonModal">
          <template #icon><n-icon><DownloadOutlined /></n-icon></template>
          导入/导出
        </n-button>
      </div>
      <div class="fd-toolbar-right">
        <slot name="toolbar-right" />
      </div>
    </div>

    <!-- 三栏主体：左字段库 + 中所见即所得画布 + 右属性面板 -->
    <div class="fd-body">
      <!-- 左栏：分组字段库 -->
      <aside class="fd-left">
        <div class="fd-search-box">
          <n-input v-model:value="paletteKeyword" size="small" clearable placeholder="搜索字段">
            <template #prefix>
              <n-icon><SearchOutlined /></n-icon>
            </template>
          </n-input>
        </div>
        <div class="fd-palette-scroll">
          <div v-for="grp in filteredGroups" :key="grp.key" class="fd-group">
            <div class="fd-group-title">{{ grp.label }}</div>
            <div class="fd-group-grid">
              <button
                v-for="item in grp.items"
                :key="item.type"
                type="button"
                class="fd-palette-tile"
                @click="addField(item.type)"
              >
                <n-icon class="fd-tile-icon" :component="resolveFieldIcon(item.icon)" />
                <span class="fd-tile-label">{{ item.label }}</span>
              </button>
            </div>
          </div>
        </div>
      </aside>

      <!-- 中栏：所见即所得表单纸张画布 -->
      <main class="fd-center" @click="clearSelect">
        <div class="fd-paper" @click.stop>
          <div class="fd-paper-header">
            <div class="fd-paper-title">{{ title || '表单画布' }}</div>
            <div v-if="description" class="fd-paper-desc">{{ description }}</div>
          </div>

          <div v-if="innerFields.length === 0" class="fd-empty">
            <n-empty description="点击左侧字段添加到画布，支持拖拽排序与实时所见即所得编辑" />
          </div>

          <Draggable
            v-else
            v-model="innerFields"
            item-key="_uid"
            class="fd-canvas-list"
            :animation="180"
            ghost-class="fd-drag-ghost"
            @end="recordHistoryAndEmit"
          >
            <template #item="{ element, index }">
              <div
                class="fd-field-card"
                :class="{ 'fd-field-card-active': selectedUid === element._uid }"
                @click.stop="selectField(element._uid)"
              >
                <!-- 选中悬浮快捷操作条（对齐 GFlow p37-01） -->
                <div v-if="selectedUid === element._uid" class="fd-float-bar" @click.stop>
                  <span class="fd-float-badge">{{ element.type }}</span>
                  <span class="fd-float-key">{{ element.name }}</span>
                  <button
                    type="button"
                    class="fd-float-btn"
                    title="上移"
                    :disabled="index === 0"
                    @click="moveField(index, -1)"
                  >
                    <n-icon><ArrowUpOutlined /></n-icon>
                  </button>
                  <button
                    type="button"
                    class="fd-float-btn"
                    title="下移"
                    :disabled="index === innerFields.length - 1"
                    @click="moveField(index, 1)"
                  >
                    <n-icon><ArrowDownOutlined /></n-icon>
                  </button>
                  <button type="button" class="fd-float-btn" title="复制" @click="duplicateField(index)">
                    <n-icon><CopyOutlined /></n-icon>
                  </button>
                  <button
                    type="button"
                    class="fd-float-btn fd-float-btn-danger"
                    title="删除"
                    @click="removeField(element._uid)"
                  >
                    <n-icon><DeleteOutlined /></n-icon>
                  </button>
                </div>

                <!-- 实际 WYSIWYG 控件预览 -->
                <div class="fd-wysiwyg-body">
                  <n-divider v-if="element.type === 'divider'" title-placement="left" class="fd-wysiwyg-divider">
                    {{ element.label || '分割线' }}
                  </n-divider>
                  <n-alert v-else-if="element.type === 'alert'" type="info" :bordered="false">
                    <template v-if="element.label" #header>{{ element.label }}</template>
                    {{ element.description || '提示说明内容' }}
                  </n-alert>
                  <div v-else class="fd-wysiwyg-row">
                    <div class="fd-wysiwyg-label">
                      <span v-if="element.required" class="fd-req-star">*</span>
                      <span>{{ element.label || element.name }}</span>
                    </div>
                    <div class="fd-wysiwyg-control">
                      <n-input
                        v-if="element.type === 'input' || element.type === 'phone'"
                        :value="''"
                        :placeholder="element.placeholder || `请输入${element.label || ''}`"
                        readonly
                      />
                      <n-input
                        v-else-if="element.type === 'textarea'"
                        type="textarea"
                        :value="''"
                        :rows="2"
                        :placeholder="element.placeholder || `请输入${element.label || ''}`"
                        readonly
                      />
                      <n-input-number
                        v-else-if="element.type === 'number' || element.type === 'money'"
                        :value="null"
                        :placeholder="element.placeholder || `请输入${element.label || ''}`"
                        class="fd-full"
                        readonly
                      >
                        <template v-if="element.type === 'money'" #prefix>¥</template>
                      </n-input-number>
                      <n-select
                        v-else-if="element.type === 'select' || element.type === 'user'"
                        :value="null"
                        :options="previewSelectOptions(element)"
                        :placeholder="element.placeholder || '请选择'"
                        disabled
                      />
                      <n-radio-group v-else-if="element.type === 'radio'" :value="null" disabled>
                        <n-space>
                          <n-radio
                            v-for="opt in previewSelectOptions(element)"
                            :key="String(opt.value)"
                            :value="opt.value"
                          >
                            {{ opt.label }}
                          </n-radio>
                        </n-space>
                      </n-radio-group>
                      <n-checkbox-group v-else-if="element.type === 'checkbox'" :value="[]" disabled>
                        <n-space>
                          <n-checkbox
                            v-for="opt in previewSelectOptions(element)"
                            :key="String(opt.value)"
                            :value="opt.value"
                            :label="opt.label"
                          />
                        </n-space>
                      </n-checkbox-group>
                      <n-date-picker
                        v-else-if="element.type === 'date'"
                        type="date"
                        :placeholder="element.placeholder || '请选择日期'"
                        class="fd-full"
                        disabled
                      />
                      <n-date-picker
                        v-else-if="element.type === 'daterange'"
                        type="daterange"
                        class="fd-full"
                        disabled
                      />
                      <n-switch v-else-if="element.type === 'switch'" :value="false" disabled />
                      <div v-else-if="element.type === 'file' || element.type === 'image'" class="fd-upload-mock">
                        <n-icon><UploadOutlined /></n-icon>
                        <span>点击上传{{ element.type === 'image' ? '图片' : '附件' }}（最多 {{ element.maxNumber || 3 }} 个）</span>
                      </div>
                      <div v-if="element.description" class="fd-wysiwyg-desc">{{ element.description }}</div>
                    </div>
                  </div>
                </div>
              </div>
            </template>
          </Draggable>
        </div>
      </main>

      <!-- 右栏：属性配置面板 -->
      <aside class="fd-right">
        <template v-if="selectedField">
          <div class="fd-prop-header">
            <n-tag size="small" type="info" :bordered="false">{{ selectedField.type }}</n-tag>
            <span class="fd-prop-key">{{ selectedField.name }}</span>
          </div>
          <div class="fd-prop-scroll">
            <div class="fd-prop-section-title">基础属性</div>
            <n-form label-placement="top" size="small" :model="selectedField">
              <n-form-item label="标签名称">
                <n-input v-model:value="selectedField.label" @update:value="emitChange" />
              </n-form-item>
              <n-form-item v-if="!isLayoutField(selectedField.type)" label="字段名（流程变量名）">
                <n-input v-model:value="selectedField.name" @update:value="emitChange" />
              </n-form-item>
              <n-form-item label="字段描述">
                <n-input
                  v-model:value="selectedField.description"
                  placeholder="补充填写说明（可选）"
                  @update:value="emitChange"
                />
              </n-form-item>
              <n-form-item v-if="!isLayoutField(selectedField.type)" label="占位提示">
                <n-input
                  v-model:value="selectedField.placeholder"
                  placeholder="输入框提示文字"
                  @update:value="emitChange"
                />
              </n-form-item>
              <n-form-item v-if="!isLayoutField(selectedField.type)" label="是否必填">
                <n-switch v-model:value="selectedField.required" @update:value="emitChange" />
              </n-form-item>
            </n-form>

            <!-- 专属配置 -->
            <template v-if="hasOptionsConfig">
              <div class="fd-prop-section-title">数据源配置</div>
              <n-radio-group
                :value="optionSourceMode"
                size="small"
                class="fd-source-switch"
                @update:value="handleOptionSourceChange"
              >
                <n-radio-button value="static">静态选项</n-radio-button>
                <n-radio-button value="dict">系统字典</n-radio-button>
              </n-radio-group>

              <template v-if="optionSourceMode === 'dict'">
                <n-select
                  v-model:value="selectedField.dictType"
                  size="small"
                  :options="dictSelectOptions"
                  clearable
                  filterable
                  placeholder="选择系统字典数据源"
                  @update:value="emitChange"
                />
              </template>
              <template v-else>
                <div class="fd-option-list">
                  <div
                    v-for="(opt, idx) in selectedField.options || []"
                    :key="idx"
                    class="fd-option-row"
                  >
                    <n-input v-model:value="opt.label" size="small" placeholder="选项名" @update:value="emitChange" />
                    <n-input v-model:value="opt.value" size="small" placeholder="存储值" @update:value="emitChange" />
                    <n-button size="tiny" quaternary type="error" @click="removeOption(idx)">
                      <template #icon><n-icon><DeleteOutlined /></n-icon></template>
                    </n-button>
                  </div>
                  <n-button size="small" dashed block @click="addOption">
                    <template #icon><n-icon><PlusOutlined /></n-icon></template>
                    添加选项
                  </n-button>
                </div>
              </template>
            </template>

            <template v-if="selectedField.type === 'number' || selectedField.type === 'money'">
              <div class="fd-prop-section-title">数值配置</div>
              <n-form label-placement="top" size="small">
                <n-form-item label="小数位数">
                  <n-input-number v-model:value="selectedField.precision" :min="0" :max="6" class="fd-full" @update:value="emitChange" />
                </n-form-item>
                <n-form-item label="步进">
                  <n-input-number v-model:value="selectedField.step" :min="0.01" class="fd-full" @update:value="emitChange" />
                </n-form-item>
                <n-form-item label="最小值">
                  <n-input-number v-model:value="selectedField.min" placeholder="不限" class="fd-full" @update:value="emitChange" />
                </n-form-item>
                <n-form-item label="最大值">
                  <n-input-number v-model:value="selectedField.max" placeholder="不限" class="fd-full" @update:value="emitChange" />
                </n-form-item>
                <n-form-item v-if="selectedField.type === 'money'" label="自动显示中文大写金额">
                  <n-switch v-model:value="selectedField.showChinese" @update:value="emitChange" />
                </n-form-item>
              </n-form>
            </template>

            <template v-if="selectedField.type === 'user'">
              <div class="fd-prop-section-title">成员配置</div>
              <n-form label-placement="top" size="small">
                <n-form-item label="允许多选">
                  <n-switch v-model:value="selectedField.multiple" @update:value="emitChange" />
                </n-form-item>
              </n-form>
            </template>

            <template v-if="selectedField.type === 'file' || selectedField.type === 'image'">
              <div class="fd-prop-section-title">上传配置</div>
              <n-form label-placement="top" size="small">
                <n-form-item label="最多上传数量">
                  <n-input-number v-model:value="selectedField.maxNumber" :min="1" :max="20" class="fd-full" @update:value="emitChange" />
                </n-form-item>
              </n-form>
            </template>
          </div>
          <div class="fd-prop-footer">
            <n-button size="small" type="error" ghost @click="removeField(selectedField._uid || '')">
              删除字段
            </n-button>
            <n-button size="small" @click="duplicateSelected">复制字段</n-button>
          </div>
        </template>
        <div v-else class="fd-prop-empty">
          <n-empty description="点击画布中的字段以编辑属性" />
        </div>
      </aside>
    </div>

    <!-- 试填预览抽屉 -->
    <n-drawer v-model:show="previewVisible" :width="previewWidth" placement="right">
      <n-drawer-content :title="`试填预览：${title || '当前表单'}`" closable :native-scrollbar="false">
        <FormRenderer
          :schema="cleanFields"
          :model-value="previewFormModel"
          :user-options="users"
          mode="edit"
          @update:model-value="(v) => (previewFormModel = v)"
        />
        <n-divider>实时表单数据 JSON</n-divider>
        <n-code :code="JSON.stringify(previewFormModel, null, 2)" language="json" word-wrap />
        <template #footer>
          <n-space justify="end">
            <n-button @click="previewFormModel = {}">重置填写</n-button>
            <n-button type="primary" @click="previewVisible = false">关闭</n-button>
          </n-space>
        </template>
      </n-drawer-content>
    </n-drawer>

    <!-- 导入/导出 Schema 抽屉 -->
    <n-drawer v-model:show="jsonVisible" :width="previewWidth" placement="right">
      <n-drawer-content title="表单字段 Schema JSON（导入 / 导出）" closable :native-scrollbar="false">
        <n-input
          v-model:value="jsonText"
          type="textarea"
          :autosize="{ minRows: 16, maxRows: 28 }"
          placeholder="粘贴标准字段数组 JSON"
        />
        <template #footer>
          <n-space>
            <n-button @click="copyJson">复制 JSON</n-button>
            <n-button type="primary" @click="applyJsonImport">应用导入</n-button>
          </n-space>
        </template>
      </n-drawer-content>
    </n-drawer>
  </div>
</template>

<script lang="ts" setup>
  import { computed, ref, watch } from 'vue';
  import { useMessage } from 'naive-ui';
  import Draggable from 'vuedraggable';
  import {
    AlignLeftOutlined,
    ArrowDownOutlined,
    ArrowUpOutlined,
    CalendarOutlined,
    CheckCircleOutlined,
    CheckSquareOutlined,
    ClearOutlined,
    CopyOutlined,
    DeleteOutlined,
    DownloadOutlined,
    DownSquareOutlined,
    EditOutlined,
    EyeOutlined,
    InfoCircleOutlined,
    MinusOutlined,
    MoneyCollectOutlined,
    NumberOutlined,
    PaperClipOutlined,
    PhoneOutlined,
    PictureOutlined,
    PlusOutlined,
    RedoOutlined,
    SearchOutlined,
    SwapOutlined,
    UndoOutlined,
    UploadOutlined,
    UserOutlined,
  } from '@vicons/antd';
  import { adaModalWidth } from '@/utils/hotgo';
  import { useDictStore } from '@/store/modules/dict';
  import type { FormFieldSchema } from '../policy';
  import { fieldGroups, isLayoutField, newField } from './model';
  import FormRenderer from './FormRenderer.vue';

  type DesignerField = FormFieldSchema & { _uid?: string };

  const props = withDefaults(
    defineProps<{
      modelValue: FormFieldSchema[];
      title?: string;
      description?: string;
      dicts?: Array<Record<string, any>>;
      users?: Array<Record<string, any>>;
      showToolbar?: boolean;
    }>(),
    {
      modelValue: () => [],
      title: '',
      description: '',
      dicts: () => [],
      users: () => [],
      showToolbar: true,
    }
  );

  const emit = defineEmits<{ (e: 'update:modelValue', value: FormFieldSchema[]): void }>();

  const message = useMessage();
  const dict = useDictStore();

  const iconRegistry: Record<string, any> = {
    EditOutlined,
    AlignLeftOutlined,
    NumberOutlined,
    MoneyCollectOutlined,
    DownSquareOutlined,
    CheckCircleOutlined,
    CheckSquareOutlined,
    CalendarOutlined,
    SwapOutlined,
    PhoneOutlined,
    PaperClipOutlined,
    PictureOutlined,
    UserOutlined,
    MinusOutlined,
    InfoCircleOutlined,
  };

  function resolveFieldIcon(name: string) {
    return iconRegistry[name] || EditOutlined;
  }

  let uidSeq = 0;
  function ensureUid(f: FormFieldSchema): DesignerField {
    const existing = (f as DesignerField)._uid;
    return { ...f, _uid: existing || `fd_${++uidSeq}_${Date.now()}` };
  }

  function stripUid(list: DesignerField[]): FormFieldSchema[] {
    return list.map(({ _uid, ...rest }) => ({ ...rest }));
  }

  const innerFields = ref<DesignerField[]>([]);
  const selectedUid = ref('');
  const paletteKeyword = ref('');
  const previewVisible = ref(false);
  const previewFormModel = ref<Record<string, any>>({});
  const jsonVisible = ref(false);
  const jsonText = ref('[]');
  const previewWidth = computed(() => adaModalWidth(680));

  // 撤销/重做栈
  const history = ref<string[]>([]);
  const historyIdx = ref(-1);
  let syncingFromParent = false;

  const canUndo = computed(() => historyIdx.value > 0);
  const canRedo = computed(() => historyIdx.value >= 0 && historyIdx.value < history.value.length - 1);

  function pushSnapshot() {
    const snap = JSON.stringify(stripUid(innerFields.value));
    if (historyIdx.value >= 0 && history.value[historyIdx.value] === snap) return;
    history.value = history.value.slice(0, historyIdx.value + 1);
    history.value.push(snap);
    if (history.value.length > 30) {
      history.value.shift();
    }
    historyIdx.value = history.value.length - 1;
  }

  watch(
    () => props.modelValue,
    (val) => {
      const incoming = JSON.stringify(val || []);
      const current = JSON.stringify(stripUid(innerFields.value));
      if (incoming === current) return;
      syncingFromParent = true;
      innerFields.value = (val || []).map((f) => ensureUid(f));
      if (innerFields.value.length > 0 && !innerFields.value.some((f) => f._uid === selectedUid.value)) {
        selectedUid.value = innerFields.value[0]._uid || '';
      } else if (innerFields.value.length === 0) {
        selectedUid.value = '';
      }
      history.value = [incoming];
      historyIdx.value = 0;
      syncingFromParent = false;
    },
    { immediate: true, deep: true }
  );

  const cleanFields = computed<FormFieldSchema[]>(() => stripUid(innerFields.value));

  const filteredGroups = computed(() => {
    const kw = paletteKeyword.value.trim().toLowerCase();
    if (!kw) return fieldGroups;
    return fieldGroups
      .map((g) => ({
        ...g,
        items: g.items.filter(
          (i) => i.label.toLowerCase().includes(kw) || i.type.toLowerCase().includes(kw)
        ),
      }))
      .filter((g) => g.items.length > 0);
  });

  const dictSelectOptions = computed(() =>
    (props.dicts || []).map((d: any) => ({
      label: `${d.label || d.key}（${d.key}）`,
      value: d.key,
    }))
  );

  const selectedField = computed<DesignerField | undefined>(() => {
    if (!selectedUid.value) return undefined;
    return innerFields.value.find((f) => f._uid === selectedUid.value);
  });

  const hasOptionsConfig = computed(() => {
    const t = selectedField.value?.type || '';
    return t === 'select' || t === 'radio' || t === 'checkbox';
  });

  const optionSourceMode = computed<'static' | 'dict'>(() =>
    selectedField.value?.dictType ? 'dict' : 'static'
  );

  function previewSelectOptions(field: DesignerField) {
    if (field.dictType) {
      const opts = dict.getOptionUnRef(field.dictType) || [];
      if (opts.length > 0) return opts;
    }
    return (field.options || []).map((o: any) => ({ label: o.label, value: o.value }));
  }

  function emitChange() {
    if (syncingFromParent) return;
    emit('update:modelValue', stripUid(innerFields.value));
  }

  function recordHistoryAndEmit() {
    pushSnapshot();
    emitChange();
  }

  function selectField(uid?: string) {
    selectedUid.value = uid || '';
  }

  function clearSelect() {
    selectedUid.value = '';
  }

  function addField(type: string) {
    const field = ensureUid(newField(type));
    const idx = innerFields.value.findIndex((f) => f._uid === selectedUid.value);
    if (idx >= 0) {
      innerFields.value.splice(idx + 1, 0, field);
    } else {
      innerFields.value.push(field);
    }
    selectedUid.value = field._uid || '';
    recordHistoryAndEmit();
  }

  function removeField(uid: string) {
    const idx = innerFields.value.findIndex((f) => f._uid === uid);
    if (idx < 0) return;
    innerFields.value.splice(idx, 1);
    if (selectedUid.value === uid) {
      selectedUid.value = innerFields.value[Math.min(idx, innerFields.value.length - 1)]?._uid || '';
    }
    recordHistoryAndEmit();
  }

  function moveField(idx: number, delta: number) {
    const target = idx + delta;
    if (target < 0 || target >= innerFields.value.length) return;
    const [item] = innerFields.value.splice(idx, 1);
    innerFields.value.splice(target, 0, item);
    recordHistoryAndEmit();
  }

  function duplicateField(idx: number) {
    const src = innerFields.value[idx];
    if (!src) return;
    const copy: DesignerField = JSON.parse(JSON.stringify(src));
    copy._uid = `fd_${++uidSeq}_${Date.now()}`;
    copy.name = `${src.name}_copy_${Date.now().toString(36).slice(-3)}`;
    copy.label = `${src.label || src.name} 副本`;
    innerFields.value.splice(idx + 1, 0, copy);
    selectedUid.value = copy._uid || '';
    recordHistoryAndEmit();
  }

  function duplicateSelected() {
    const idx = innerFields.value.findIndex((f) => f._uid === selectedUid.value);
    if (idx >= 0) duplicateField(idx);
  }

  function handleOptionSourceChange(mode: 'static' | 'dict') {
    if (!selectedField.value) return;
    if (mode === 'static') {
      selectedField.value.dictType = '';
      if (!selectedField.value.options || selectedField.value.options.length === 0) {
        selectedField.value.options = [
          { label: '选项1', value: 'option_1' },
          { label: '选项2', value: 'option_2' },
        ];
      }
    } else if (!selectedField.value.dictType && dictSelectOptions.value.length > 0) {
      selectedField.value.dictType = dictSelectOptions.value[0].value;
      dict.loadOptions([selectedField.value.dictType]);
    }
    recordHistoryAndEmit();
  }

  function addOption() {
    if (!selectedField.value) return;
    if (!selectedField.value.options) selectedField.value.options = [];
    const idx = selectedField.value.options.length + 1;
    selectedField.value.options.push({ label: `选项${idx}`, value: `option_${idx}` });
    recordHistoryAndEmit();
  }

  function removeOption(idx: number) {
    selectedField.value?.options?.splice(idx, 1);
    recordHistoryAndEmit();
  }

  function undo() {
    if (!canUndo.value) return;
    historyIdx.value -= 1;
    const parsed = JSON.parse(history.value[historyIdx.value] || '[]');
    innerFields.value = parsed.map((f: FormFieldSchema) => ensureUid(f));
    selectedUid.value = innerFields.value[0]?._uid || '';
    emitChange();
  }

  function redo() {
    if (!canRedo.value) return;
    historyIdx.value += 1;
    const parsed = JSON.parse(history.value[historyIdx.value] || '[]');
    innerFields.value = parsed.map((f: FormFieldSchema) => ensureUid(f));
    selectedUid.value = innerFields.value[0]?._uid || '';
    emitChange();
  }

  function clearCanvas() {
    innerFields.value = [];
    selectedUid.value = '';
    recordHistoryAndEmit();
  }

  function openPreview() {
    previewFormModel.value = {};
    previewVisible.value = true;
  }

  function openJsonModal() {
    jsonText.value = JSON.stringify(cleanFields.value, null, 2);
    jsonVisible.value = true;
  }

  function copyJson() {
    navigator.clipboard?.writeText(jsonText.value);
    message.success('已复制字段 JSON');
  }

  function applyJsonImport() {
    try {
      const parsed = JSON.parse(jsonText.value || '[]');
      if (!Array.isArray(parsed)) {
        message.error('JSON 必须是字段数组');
        return;
      }
      innerFields.value = parsed.map((f: FormFieldSchema) => ensureUid(f));
      selectedUid.value = innerFields.value[0]?._uid || '';
      recordHistoryAndEmit();
      jsonVisible.value = false;
      message.success('已导入表单字段');
    } catch {
      message.error('JSON 格式无效，请检查语法');
    }
  }

  defineExpose({ openPreview, openJsonModal });
</script>

<style lang="less" scoped>
  .fd-root {
    display: flex;
    flex-direction: column;
    height: 100%;
    min-height: 560px;
    background: #f5f7fa;
    border: 1px solid #e8ecf2;
    border-radius: 6px;
    overflow: hidden;
  }

  .fd-toolbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    height: 48px;
    padding: 0 16px;
    background: #ffffff;
    border-bottom: 1px solid #e8ecf2;
    flex: 0 0 48px;
  }

  .fd-toolbar-left,
  .fd-toolbar-center,
  .fd-toolbar-right {
    display: flex;
    align-items: center;
    gap: 6px;
  }

  .fd-toolbar-title {
    font-size: 14px;
    font-weight: 600;
    color: #1f2329;
  }

  .fd-body {
    display: flex;
    flex: 1 1 auto;
    min-height: 0;
    overflow: hidden;
  }

  .fd-left {
    flex: 0 0 248px;
    width: 248px;
    background: #ffffff;
    border-right: 1px solid #e8ecf2;
    display: flex;
    flex-direction: column;
    min-height: 0;
  }

  .fd-search-box {
    padding: 12px 12px 8px;
  }

  .fd-palette-scroll {
    flex: 1 1 auto;
    overflow-y: auto;
    padding: 4px 12px 16px;
  }

  .fd-group {
    margin-bottom: 14px;
  }

  .fd-group-title {
    font-size: 12px;
    font-weight: 600;
    color: #646a73;
    margin-bottom: 8px;
  }

  .fd-group-grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 8px;
  }

  .fd-palette-tile {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 7px 8px;
    background: #ffffff;
    border: 1px solid #e4e7ed;
    border-radius: 6px;
    font-size: 12px;
    color: #1f2329;
    cursor: pointer;
    transition: all 0.15s ease;
    text-align: left;
  }

  .fd-palette-tile:hover {
    border-color: #2080f0;
    color: #2080f0;
    background: #f0f7ff;
  }

  .fd-tile-icon {
    font-size: 14px;
    color: #646a73;
    flex: 0 0 auto;
  }

  .fd-palette-tile:hover .fd-tile-icon {
    color: #2080f0;
  }

  .fd-tile-label {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .fd-center {
    flex: 1 1 auto;
    min-width: 0;
    overflow-y: auto;
    padding: 20px 24px 40px;
    background: #f4f6f9;
  }

  .fd-paper {
    max-width: 760px;
    min-height: 520px;
    margin: 0 auto;
    padding: 24px 28px;
    background: #ffffff;
    border-radius: 8px;
    box-shadow: 0 2px 12px rgba(15, 23, 42, 0.06);
  }

  .fd-paper-header {
    padding-bottom: 14px;
    margin-bottom: 18px;
    border-bottom: 1px solid #f0f2f5;
  }

  .fd-paper-title {
    font-size: 18px;
    font-weight: 600;
    color: #1f2329;
  }

  .fd-paper-desc {
    margin-top: 4px;
    font-size: 13px;
    color: #8c8c8c;
  }

  .fd-empty {
    padding: 64px 0;
  }

  .fd-canvas-list {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .fd-field-card {
    position: relative;
    padding: 14px 16px;
    border: 1px dashed transparent;
    border-radius: 6px;
    background: #ffffff;
    cursor: grab;
    transition: all 0.15s ease;
  }

  .fd-field-card:hover {
    background: #fafcff;
    border-color: #b7d8ff;
  }

  .fd-field-card-active {
    background: #f0f7ff;
    border: 1px solid #2080f0;
    box-shadow: 0 0 0 2px rgba(32, 128, 240, 0.12);
  }

  .fd-drag-ghost {
    opacity: 0.5;
    border: 1px dashed #2080f0;
    background: #e8f3ff;
  }

  .fd-float-bar {
    position: absolute;
    top: -13px;
    right: 10px;
    z-index: 5;
    display: flex;
    align-items: center;
    gap: 4px;
    padding: 2px 6px;
    background: #ffffff;
    border: 1px solid #d0e4ff;
    border-radius: 4px;
    box-shadow: 0 2px 8px rgba(15, 23, 42, 0.08);
  }

  .fd-float-badge {
    padding: 0 5px;
    font-size: 11px;
    color: #2080f0;
    background: #e8f3ff;
    border-radius: 3px;
  }

  .fd-float-key {
    font-size: 11px;
    color: #646a73;
    max-width: 110px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    margin-right: 4px;
  }

  .fd-float-btn {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 22px;
    height: 22px;
    border: none;
    background: transparent;
    color: #4e5969;
    border-radius: 3px;
    cursor: pointer;
  }

  .fd-float-btn:hover:not(:disabled) {
    background: #f2f3f5;
    color: #2080f0;
  }

  .fd-float-btn:disabled {
    opacity: 0.35;
    cursor: not-allowed;
  }

  .fd-float-btn-danger:hover {
    background: #fff1f0;
    color: #d03050;
  }

  .fd-wysiwyg-body {
    pointer-events: none;
  }

  .fd-wysiwyg-divider {
    margin: 4px 0;
  }

  .fd-wysiwyg-row {
    display: flex;
    align-items: flex-start;
    gap: 14px;
  }

  .fd-wysiwyg-label {
    flex: 0 0 112px;
    width: 112px;
    padding-top: 6px;
    text-align: right;
    font-size: 13px;
    color: #333639;
    line-height: 1.4;
    word-break: break-all;
  }

  .fd-req-star {
    color: #d03050;
    margin-right: 3px;
  }

  .fd-wysiwyg-control {
    flex: 1 1 auto;
    min-width: 0;
  }

  .fd-wysiwyg-desc {
    margin-top: 4px;
    font-size: 12px;
    color: #8c8c8c;
  }

  .fd-upload-mock {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 6px 12px;
    border: 1px dashed #d9d9d9;
    border-radius: 4px;
    font-size: 12px;
    color: #646a73;
    background: #fafafa;
  }

  .fd-right {
    flex: 0 0 308px;
    width: 308px;
    background: #ffffff;
    border-left: 1px solid #e8ecf2;
    display: flex;
    flex-direction: column;
    min-height: 0;
  }

  .fd-prop-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 12px 14px;
    border-bottom: 1px solid #f0f2f5;
  }

  .fd-prop-key {
    font-size: 12px;
    color: #8c8c8c;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    max-width: 190px;
  }

  .fd-prop-scroll {
    flex: 1 1 auto;
    overflow-y: auto;
    padding: 12px 14px 20px;
  }

  .fd-prop-section-title {
    font-size: 12px;
    font-weight: 600;
    color: #1f2329;
    margin: 6px 0 10px;
    padding-bottom: 6px;
    border-bottom: 1px solid #f0f2f5;
  }

  .fd-source-switch {
    margin-bottom: 10px;
  }

  .fd-option-list {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .fd-option-row {
    display: flex;
    align-items: center;
    gap: 6px;
  }

  .fd-prop-footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 10px 14px;
    border-top: 1px solid #f0f2f5;
    background: #fafbfc;
  }

  .fd-prop-empty {
    flex: 1 1 auto;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 24px;
  }

  .fd-full {
    width: 100%;
  }
</style>
