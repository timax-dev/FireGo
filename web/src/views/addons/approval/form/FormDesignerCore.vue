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
                :class="[
                  fieldSpanClass(element),
                  {
                    'fd-field-card-active': selectedUid === element._uid,
                    'fd-card-narrow': isNarrowField(element),
                    'fd-card-compact': isCompactField(element),
                  },
                ]"
                @click.stop="selectField(element._uid)"
              >
                <!-- 选中悬浮快捷操作条（对齐 GFlow p37-01） -->
                <div v-if="selectedUid === element._uid" class="fd-float-bar" @click.stop>
                  <span class="fd-float-badge">{{ element.type }}</span>
                  <span class="fd-float-key">{{ element.name }}</span>
                  <template v-if="!isLayoutField(element.type)">
                    <span class="fd-float-sep"></span>
                    <button
                      v-for="opt in FIELD_SPAN_OPTIONS"
                      :key="opt.span"
                      type="button"
                      class="fd-float-btn fd-width-btn"
                      :class="{ 'fd-width-btn-active': fieldSpan(element) === opt.span }"
                      :title="`字段宽度：${opt.title}`"
                      @click="setFieldSpan(element, opt.span)"
                    >
                      <span class="fd-width-glyph" :class="opt.glyphClass"></span>
                      <span class="fd-width-text">{{ opt.label }}</span>
                    </button>
                    <span class="fd-float-sep"></span>
                  </template>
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
                      <div v-else-if="element.type === 'dept'" class="fd-upload-mock">
                        <n-icon><ApartmentOutlined /></n-icon>
                        <span>部门选择器（{{ element.multiple ? '多选' : '单选' }}）</span>
                      </div>
                      <div v-else-if="element.type === 'subtable'" class="fd-subtable-mock">
                        <table class="fd-mock-table">
                          <thead>
                            <tr>
                              <th v-for="col in element.columns || []" :key="col.key">
                                {{ col.label || col.key }}
                              </th>
                            </tr>
                          </thead>
                          <tbody>
                            <tr>
                              <td v-for="col in element.columns || []" :key="col.key">-</td>
                            </tr>
                          </tbody>
                        </table>
                        <div class="fd-mock-hint">
                          明细子表 · {{ (element.columns || []).length }} 列
                          <span v-if="element.showSummary"> · 含合计行</span>
                          <span v-if="element.bindTotalField"> · 回写 {{ element.bindTotalField }}</span>
                        </div>
                      </div>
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
              <n-form-item
                v-if="!isLayoutField(selectedField.type)"
                label="字段名（流程变量名）"
                :validation-status="selectedFieldNameError ? 'error' : undefined"
                :feedback="selectedFieldNameError || '以字母开头，可包含大小写字母、数字、下划线，最多 48 位'"
              >
                <n-input
                  v-model:value="selectedField.name"
                  :status="selectedFieldNameError ? 'error' : undefined"
                  @update:value="emitChange"
                />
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
              <n-form-item v-if="!isLayoutField(selectedField.type)" label="字段宽度">
                <n-radio-group
                  :value="selectedFieldSpan"
                  size="small"
                  class="fd-width-prop-group"
                  @update:value="handlePropSpanChange"
                >
                  <n-radio-button v-for="opt in FIELD_SPAN_OPTIONS" :key="opt.span" :value="opt.span">
                    {{ opt.label }}
                  </n-radio-button>
                </n-radio-group>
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
                <n-radio-button value="dataSource">受控数据源</n-radio-button>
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
              <template v-else-if="optionSourceMode === 'dataSource'">
                <n-select
                  v-model:value="selectedField.dataSourceKey"
                  size="small"
                  :options="dataSourceSelectOptions"
                  clearable
                  filterable
                  placeholder="选择已注册的受控数据源"
                  @update:value="emitChange"
                />
                <div class="fd-source-hint">由服务端按当前租户安全解析，禁止浏览器直连外部 URL。</div>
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

            <template v-if="selectedField.type === 'dept'">
              <div class="fd-prop-section-title">部门配置</div>
              <n-form label-placement="top" size="small">
                <n-form-item label="允许多选">
                  <n-switch v-model:value="selectedField.multiple" @update:value="emitChange" />
                </n-form-item>
              </n-form>
            </template>

            <template v-if="selectedField.type === 'subtable'">
              <div class="fd-prop-section-title">明细子表配置</div>
              <n-form label-placement="top" size="small">
                <n-form-item label="显示合计行">
                  <n-switch v-model:value="selectedField.showSummary" @update:value="emitChange" />
                </n-form-item>
                <n-form-item label="合计列">
                  <n-select
                    v-model:value="selectedField.sumColumn"
                    size="small"
                    :options="subtableNumericColumnOptions"
                    clearable
                    placeholder="选择需要合计的数值列"
                    @update:value="emitChange"
                  />
                </n-form-item>
                <n-form-item label="自动回写顶层总计字段">
                  <n-input
                    v-model:value="selectedField.bindTotalField"
                    size="small"
                    placeholder="如 total_amount（可选）"
                    @update:value="emitChange"
                  />
                </n-form-item>
              </n-form>
              <div class="fd-prop-section-title">明细列配置</div>
              <div class="fd-subtable-cols">
                <div
                  v-for="(col, idx) in selectedField.columns || []"
                  :key="idx"
                  class="fd-subtable-col-item"
                >
                  <div class="fd-subtable-col-row">
                    <n-input
                      v-model:value="col.label"
                      size="small"
                      placeholder="列名"
                      @update:value="emitChange"
                    />
                    <n-input
                      v-model:value="col.key"
                      size="small"
                      placeholder="列 key"
                      @update:value="emitChange"
                    />
                  </div>
                  <div class="fd-subtable-col-row">
                    <n-select
                      v-model:value="col.type"
                      size="small"
                      :options="subtableColumnTypeOptions"
                      @update:value="(v: string) => handleSubtableColTypeChange(col, v)"
                    />
                    <n-input-number
                      v-model:value="col.width"
                      size="small"
                      :min="60"
                      :max="400"
                      class="fd-col-width"
                      @update:value="emitChange"
                    />
                    <span class="fd-col-req-label">必填</span>
                    <n-switch v-model:value="col.required" size="small" @update:value="emitChange" />
                    <n-button size="tiny" quaternary type="error" @click="removeSubtableColumn(idx)">
                      删除
                    </n-button>
                  </div>
                  <div v-if="col.type === 'select'" class="fd-subtable-col-opts">
                    <n-radio-group
                      :value="subtableColSourceMode(col)"
                      size="small"
                      class="fd-source-switch"
                      @update:value="(m: 'static' | 'dict' | 'dataSource') => handleSubtableColSourceChange(col, m)"
                    >
                      <n-radio-button value="static">静态</n-radio-button>
                      <n-radio-button value="dict">字典</n-radio-button>
                      <n-radio-button value="dataSource">数据源</n-radio-button>
                    </n-radio-group>
                    <n-select
                      v-if="subtableColSourceMode(col) === 'dict'"
                      v-model:value="col.dictType"
                      size="small"
                      :options="dictSelectOptions"
                      clearable
                      filterable
                      placeholder="选择系统字典"
                      @update:value="emitChange"
                    />
                    <n-select
                      v-else-if="subtableColSourceMode(col) === 'dataSource'"
                      v-model:value="col.dataSourceKey"
                      size="small"
                      :options="dataSourceSelectOptions"
                      clearable
                      filterable
                      placeholder="选择受控数据源"
                      @update:value="emitChange"
                    />
                    <div v-else class="fd-option-list">
                      <div
                        v-for="(opt, oIdx) in col.options || []"
                        :key="oIdx"
                        class="fd-option-row"
                      >
                        <n-input v-model:value="opt.label" size="small" placeholder="选项名" @update:value="emitChange" />
                        <n-input v-model:value="opt.value" size="small" placeholder="值" @update:value="emitChange" />
                        <n-button size="tiny" quaternary type="error" @click="removeSubtableColOption(col, oIdx)">
                          <template #icon><n-icon><DeleteOutlined /></n-icon></template>
                        </n-button>
                      </div>
                      <n-button size="tiny" dashed block @click="addSubtableColOption(col)">
                        + 添加下拉选项
                      </n-button>
                    </div>
                  </div>
                </div>
                <n-button size="small" dashed block @click="addSubtableColumn">
                  <template #icon><n-icon><PlusOutlined /></n-icon></template>
                  添加明细列
                </n-button>
              </div>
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
        <n-code :code="JSON.stringify(previewFormModel, null, 2)" language="json" :hljs="hljs" word-wrap />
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
  import { computed, onMounted, ref, watch } from 'vue';
  import hljs from 'highlight.js/lib/core';
  import jsonLang from 'highlight.js/lib/languages/json';
  import { useMessage } from 'naive-ui';
  import Draggable from 'vuedraggable';
  import {
    AlignLeftOutlined,
    ApartmentOutlined,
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
    TableOutlined,
    UndoOutlined,
    UploadOutlined,
    UserOutlined,
  } from '@vicons/antd';
  import { FormDataSources } from '@/api/addons/approval';
  import { adaModalWidth } from '@/utils/hotgo';
  import { useDictStore } from '@/store/modules/dict';
  import {
    FIELD_SPAN_OPTIONS,
    fieldSpanClass,
    normalizeFieldSpan,
    validateFieldName,
    type FormFieldSchema,
  } from '../policy';
  import { fieldGroups, isLayoutField, newField } from './model';
  import FormRenderer from './FormRenderer.vue';

  hljs.registerLanguage('json', jsonLang);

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
    ApartmentOutlined,
    TableOutlined,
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

  const selectedFieldNameError = computed(() => {
    const f = selectedField.value;
    if (!f || isLayoutField(f.type)) return '';
    const idx = innerFields.value.findIndex((item) => item._uid === f._uid);
    return validateFieldName(f.name, innerFields.value, idx);
  });

  function findFieldNameError(list: Array<{ name?: string; type?: string }>): { index: number; message: string } | null {
    for (let i = 0; i < list.length; i++) {
      const item = list[i];
      if (!item || isLayoutField(String(item.type || ''))) continue;
      const message = validateFieldName(item.name, list, i);
      if (message) return { index: i, message };
    }
    return null;
  }

  function validateAllFieldNames(): boolean {
    const err = findFieldNameError(innerFields.value);
    if (!err) return true;
    const field = innerFields.value[err.index];
    if (field?._uid) selectedUid.value = field._uid;
    message.error(`字段「${field?.label || field?.name || err.index + 1}」标识不合法：${err.message}`);
    return false;
  }

  function selectFieldByIndex(index: number) {
    const field = innerFields.value[index];
    if (field?._uid) selectedUid.value = field._uid;
  }

  const hasOptionsConfig = computed(() => {
    const t = selectedField.value?.type || '';
    return t === 'select' || t === 'radio' || t === 'checkbox';
  });

  const optionSourceMode = computed<'static' | 'dict' | 'dataSource'>(() => {
    const f = selectedField.value;
    if (!f) return 'static';
    if (f.dataSourceMode === 'static' || f.dataSourceMode === 'dict' || f.dataSourceMode === 'dataSource') {
      return f.dataSourceMode;
    }
    if (f.dataSourceKey) return 'dataSource';
    return f.dictType ? 'dict' : 'static';
  });

  const dataSources = ref<Array<Record<string, any>>>([]);
  const dataSourceSelectOptions = computed(() =>
    (dataSources.value || []).map((ds: any) => ({
      label: `${ds.label || ds.key}（${ds.key}）`,
      value: ds.key,
    }))
  );
  const subtableColumnTypeOptions = [
    { label: '文本', value: 'input' },
    { label: '数字', value: 'number' },
    { label: '金额', value: 'money' },
    { label: '下拉', value: 'select' },
  ];
  const subtableNumericColumnOptions = computed(() =>
    (selectedField.value?.columns || [])
      .filter((col: any) => col && (col.type === 'number' || col.type === 'money'))
      .map((col: any) => ({ label: col.label || col.key, value: col.key }))
  );

  function loadDataSources() {
    FormDataSources()
      .then((res: any) => {
        dataSources.value = res?.list || [];
      })
      .catch(() => {
        dataSources.value = [];
      });
  }

  onMounted(() => {
    loadDataSources();
  });

  function addSubtableColumn() {
    const field = selectedField.value;
    if (!field) return;
    if (!Array.isArray(field.columns)) field.columns = [];
    const idx = field.columns.length + 1;
    field.columns.push({
      key: `col_${idx}`,
      label: `列${idx}`,
      type: 'input',
      width: 140,
      required: false,
    });
    recordHistoryAndEmit();
  }

  function removeSubtableColumn(idx: number) {
    const field = selectedField.value;
    const cols = field?.columns;
    if (!Array.isArray(cols)) return;
    const removed = cols[idx];
    cols.splice(idx, 1);
    if (removed && field?.sumColumn && removed.key === field.sumColumn) {
      field.sumColumn = '';
    }
    recordHistoryAndEmit();
  }

  function subtableColSourceMode(col: Record<string, any>): 'static' | 'dict' | 'dataSource' {
    if (col?.dataSourceMode === 'static' || col?.dataSourceMode === 'dict' || col?.dataSourceMode === 'dataSource') {
      return col.dataSourceMode;
    }
    if (col?.dataSourceKey) return 'dataSource';
    return col?.dictType ? 'dict' : 'static';
  }

  function handleSubtableColTypeChange(col: Record<string, any>, type: string) {
    if (type === 'select') {
      if (!col.dataSourceMode) col.dataSourceMode = 'static';
      if (!Array.isArray(col.options) || col.options.length === 0) {
        col.options = [
          { label: '选项1', value: 'opt_1' },
          { label: '选项2', value: 'opt_2' },
        ];
      }
    }
    recordHistoryAndEmit();
  }

  function handleSubtableColSourceChange(col: Record<string, any>, mode: 'static' | 'dict' | 'dataSource') {
    col.dataSourceMode = mode;
    if (mode === 'static') {
      col.dictType = '';
      col.dataSourceKey = '';
      if (!Array.isArray(col.options) || col.options.length === 0) {
        col.options = [
          { label: '选项1', value: 'opt_1' },
          { label: '选项2', value: 'opt_2' },
        ];
      }
    } else if (mode === 'dict') {
      col.dataSourceKey = '';
      if (!col.dictType && dictSelectOptions.value.length > 0) {
        col.dictType = dictSelectOptions.value[0].value;
      }
    } else {
      col.dictType = '';
      if (!col.dataSourceKey && dataSourceSelectOptions.value.length > 0) {
        col.dataSourceKey = dataSourceSelectOptions.value[0].value;
      }
    }
    recordHistoryAndEmit();
  }

  function addSubtableColOption(col: Record<string, any>) {
    if (!Array.isArray(col.options)) col.options = [];
    const idx = col.options.length + 1;
    col.options.push({ label: `选项${idx}`, value: `opt_${idx}` });
    recordHistoryAndEmit();
  }

  function removeSubtableColOption(col: Record<string, any>, idx: number) {
    if (!Array.isArray(col.options)) return;
    col.options.splice(idx, 1);
    recordHistoryAndEmit();
  }

  const selectedFieldSpan = computed(() =>
    selectedField.value ? fieldSpan(selectedField.value) : 12
  );

  function fieldSpan(field: DesignerField): number {
    return normalizeFieldSpan(field.colSpan, field.type);
  }

  function isNarrowField(field: DesignerField): boolean {
    return !isLayoutField(field.type) && fieldSpan(field) <= 6;
  }

  function isCompactField(field: DesignerField): boolean {
    return !isLayoutField(field.type) && fieldSpan(field) <= 4;
  }

  function setFieldSpan(field: DesignerField, span: number) {
    if (isLayoutField(field.type)) return;
    field.colSpan = normalizeFieldSpan(span, field.type);
    recordHistoryAndEmit();
  }

  function handlePropSpanChange(value: number | string) {
    if (!selectedField.value) return;
    setFieldSpan(selectedField.value, Number(value));
  }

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
    const baseName = String(src.name || 'field').slice(0, 38);
    copy.name = `${baseName}_copy_${Date.now().toString(36).slice(-3)}`;
    copy.label = `${src.label || src.name} 副本`;
    innerFields.value.splice(idx + 1, 0, copy);
    selectedUid.value = copy._uid || '';
    recordHistoryAndEmit();
  }

  function duplicateSelected() {
    const idx = innerFields.value.findIndex((f) => f._uid === selectedUid.value);
    if (idx >= 0) duplicateField(idx);
  }

  function handleOptionSourceChange(mode: 'static' | 'dict' | 'dataSource') {
    if (!selectedField.value) return;
    selectedField.value.dataSourceMode = mode;
    if (mode === 'static') {
      selectedField.value.dictType = '';
      selectedField.value.dataSourceKey = '';
      if (!selectedField.value.options || selectedField.value.options.length === 0) {
        selectedField.value.options = [
          { label: '选项1', value: 'option_1' },
          { label: '选项2', value: 'option_2' },
        ];
      }
    } else if (mode === 'dict') {
      selectedField.value.dataSourceKey = '';
      if (!selectedField.value.dictType && dictSelectOptions.value.length > 0) {
        selectedField.value.dictType = dictSelectOptions.value[0].value;
        dict.loadOptions([selectedField.value.dictType]);
      }
    } else {
      selectedField.value.dictType = '';
      if (!selectedField.value.dataSourceKey && dataSourceSelectOptions.value.length > 0) {
        selectedField.value.dataSourceKey = dataSourceSelectOptions.value[0].value;
      }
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
      const err = findFieldNameError(parsed);
      if (err) {
        const bad = parsed[err.index];
        message.error(`第 ${err.index + 1} 个字段「${bad?.label || bad?.name || ''}」标识不合法：${err.message}`);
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

  defineExpose({ openPreview, openJsonModal, validateAllFieldNames, selectFieldByIndex });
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
    display: grid;
    grid-template-columns: repeat(12, minmax(0, 1fr));
    gap: 16px 10px;
    align-items: start;
  }

  .fd-span-12 {
    grid-column: span 12;
  }

  .fd-span-6 {
    grid-column: span 6;
  }

  .fd-span-4 {
    grid-column: span 4;
  }

  .fd-span-3 {
    grid-column: span 3;
  }

  .fd-field-card {
    position: relative;
    min-width: 0;
    padding: 14px 16px;
    border: 1px dashed transparent;
    border-radius: 6px;
    background: #ffffff;
    cursor: grab;
    transition: all 0.15s ease;
  }

  .fd-card-compact {
    padding: 10px 10px;
  }

  .fd-card-compact .fd-wysiwyg-row {
    flex-direction: column;
    gap: 6px;
  }

  .fd-card-compact .fd-wysiwyg-label {
    flex: 0 0 auto;
    width: 100%;
    padding-top: 0;
    text-align: left;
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
    right: 6px;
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

  .fd-float-sep {
    flex: 0 0 auto;
    width: 1px;
    height: 14px;
    margin: 0 2px;
    background: #e4e7ed;
  }

  .fd-width-btn {
    width: auto;
    min-width: 22px;
    padding: 0 4px;
    gap: 3px;
  }

  .fd-width-glyph {
    position: relative;
    display: inline-block;
    flex: 0 0 auto;
    width: 14px;
    height: 10px;
    border: 1px solid currentColor;
    border-radius: 2px;
    overflow: hidden;
  }

  .fd-width-glyph::before {
    content: '';
    position: absolute;
    left: 0;
    top: 50%;
    transform: translateY(-50%);
    height: 4px;
    background: currentColor;
  }

  .fd-width-glyph-full::before {
    width: 100%;
  }

  .fd-width-glyph-half::before {
    width: 50%;
  }

  .fd-width-glyph-third::before {
    width: 33.33%;
  }

  .fd-width-glyph-quarter::before {
    width: 25%;
  }

  .fd-width-text {
    font-size: 10px;
    line-height: 1;
    white-space: nowrap;
  }

  .fd-width-btn-active {
    background: #e8f3ff;
    color: #2080f0;
  }

  .fd-width-btn-active:hover:not(:disabled) {
    background: #d6ebff;
    color: #2080f0;
  }

  .fd-card-narrow .fd-float-badge,
  .fd-card-narrow .fd-float-key {
    display: none;
  }

  .fd-card-compact .fd-float-bar {
    right: 0;
    gap: 1px;
    padding: 2px 3px;
  }

  .fd-card-compact .fd-float-btn {
    width: 20px;
    height: 20px;
  }

  .fd-card-compact .fd-width-btn {
    width: auto;
    min-width: 20px;
    padding: 0 1px;
  }

  .fd-card-compact .fd-float-sep,
  .fd-card-compact .fd-width-glyph {
    display: none;
  }

  .fd-card-compact .fd-width-text {
    display: inline;
    font-size: 9px;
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

  .fd-width-prop-group {
    display: flex;
    width: 100%;
  }

  .fd-width-prop-group :deep(.n-radio-button) {
    flex: 1 1 0;
    min-width: 0;
    text-align: center;
  }

  .fd-width-prop-group :deep(.n-radio__label) {
    padding: 0 4px;
  }

  .fd-subtable-mock {
    width: 100%;
    overflow-x: auto;
  }

  .fd-mock-table {
    width: 100%;
    border-collapse: collapse;
    font-size: 12px;
  }

  .fd-mock-table th,
  .fd-mock-table td {
    border: 1px solid #efeff5;
    padding: 4px 6px;
    text-align: left;
    color: #8c8c8c;
  }

  .fd-mock-table th {
    background: #fafafa;
    color: #595959;
  }

  .fd-mock-hint {
    margin-top: 4px;
    font-size: 12px;
    color: #8c8c8c;
  }

  .fd-source-hint {
    margin-top: 6px;
    font-size: 12px;
    color: #8c8c8c;
    line-height: 1.5;
  }

  .fd-subtable-cols {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .fd-subtable-col-item {
    display: flex;
    flex-direction: column;
    gap: 6px;
    padding: 8px;
    border: 1px solid #efeff5;
    border-radius: 4px;
    background: #fafafa;
  }

  .fd-subtable-col-row {
    display: flex;
    align-items: center;
    gap: 6px;
  }

  .fd-col-width {
    width: 72px;
  }

  .fd-col-req-label {
    font-size: 12px;
    color: #595959;
    white-space: nowrap;
  }

  .fd-subtable-col-opts {
    margin-top: 4px;
    padding-top: 6px;
    border-top: 1px dashed #e5e7eb;
    display: flex;
    flex-direction: column;
    gap: 6px;
  }
</style>
