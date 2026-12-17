---
name: firego-frontend-naive
description: FireGo 前端 Naive UI 编码规范（BasicTable/BasicForm/Modal、model.ts、字典 store、usePermission、scoped CSS 与 :deep、HTTP 封装、Vue3 Composition API）
---

# FireGo 前端（Vue 3 + Naive UI）

> 触发场景：新增/修改前端页面、API 封装、model.ts、表格/表单/弹窗、字典渲染、权限按钮、样式。
> 全局铁律见仓库根 `AGENTS.md`。

## 1. 四条硬红线

1. HTTP 只走 `@/utils/http/axios` 的 `http.request`，**禁止直接使用 axios**（`ARCH-06`）
2. UI 只用 Naive UI（及项目在其上封装的 `BasicTable` / `BasicForm` / `BasicModal`），**禁止引入 Element Plus / Ant Design Vue 等其他 UI 库**
3. 字典值一律 `useDictStore` 动态渲染，**禁止硬编码枚举文本**
4. **禁止内联 style**；**禁止在源码里硬编码菜单路由路径**
5. **禁止在任何页面或生成模板中使用 `n-layout-page-header` 顶部菜单标题+说明卡片**（`ARCH-06` 强制检查）；常规 CRUD 列表/树表/配置页直接以 `<n-card :bordered="false" class="proCard">` 承接筛选表单与表格；确有运行态重要提醒时使用轻量 `<n-alert>` 或紧凑状态条

## 2. 目录结构

```
web/src/
├── api/<module>/index.ts         # HTTP 封装
├── views/<module>/
│   ├── index.vue                 # 列表页
│   ├── edit.vue                  # 新增/编辑弹窗
│   └── model.ts                  # State、rules、schemas、columns、loadOptions
├── components/                   # BasicTable / BasicForm / BasicModal 等
├── store/modules/dict.ts         # loadOptions / getLabel / getOption / getOptionUnRef（无 getOptions）
└── utils/
    ├── http/axios.ts             # http.request / jumpExport
    └── dateUtil.ts               # defRangeShortcuts 等
```

## 3. API 封装 `api/<module>/index.ts`

```ts
import { http, jumpExport } from '@/utils/http/axios';

export interface ListParams extends Record<string, unknown> { page?: number; pageSize?: number; }
export interface EditParams extends Record<string, unknown> { id?: number; }
export function List(params: ListParams): Promise<PageResult> {
  return http.request({ url: '/xxxModule/list', method: 'get', params });
}
export function Edit(params: EditParams): Promise<unknown> {
  return http.request({ url: '/xxxModule/edit', method: 'POST', params });
}
export function Export(params?: ListParams): void {
  jumpExport('/xxxModule/export', params);
}
```

函数名与语义一致：`List`、`Edit`、`Delete`、`View`、`Status`、`Switch`、`Export`、`MaxSort`。

## 4. model.ts 结构

- `class State`：与后端 entity 字段及 join 展示字段对应，初始值按字段类型显式声明（字符串 `''`、数值 `0/null`、开关 `2` 等），与生成模板保持一致
- `newState()`：工厂函数，用 `cloneDeep` 深拷贝
- `rules`：Naive UI 表单校验规则
- `schemas`：搜索栏 `FormSchema[]`（`ref` 包装）
- `columns`：表格列；含权限守卫的操作使用 `hasPermission(['/xxx/edit'])`
- `loadOptions()`：`dict.loadOptions([...])` 预加载字典

```ts
export function loadOptions() {
  dict.loadOptions(['XxxStatusOptions', 'sys_normal_disable']);
}

// columns 中渲染字典
{
  title: '状态',
  key: 'status',
  render(row) {
    return dict.getLabel('XxxStatusOptions', row.status);
  },
}

// schemas 中字典下拉（保持响应式）
{
  field: 'status',
  component: 'NSelect',
  label: '状态',
  componentProps: {
    options: dict.getOption('XxxStatusOptions'),
    placeholder: '请选择状态',
  },
}
```

## 5. 组件矩阵（必须优先 Naive UI）

| 场景 | 组件 |
|------|------|
| 表格（含抽屉内列表） | **必须使用 `BasicTable`**（复用 `#tableTitle` 与 `#toolbar` 插槽，自动获得斑马纹、刷新、密度、列设置与分页；禁止手写裸 `n-data-table` + 手写分页替代标准列表） |
| 表格行操作列 | **必须统一使用 `TableAction`**（`style: 'button'`，`actions` + `dropDownActions` + `select`），与 `org/user/list.vue`、`curdDemo/index.vue` 保持同一套 `small` 按钮尺寸、语义配色与「更多 ∨」下拉；**禁止手写 `h(NButton, { size: 'tiny', secondary: true })` 拼操作列** |
| 搜索表单 | **必须使用 `BasicForm`**（配合 `useForm` + `schemas`），禁止手写一排 `n-space` + `n-input` 拼搜索栏 |
| 卡片模式操作区 | 参考 `system/tenant/TenantCardGrid.vue`：默认优先卡片视图时采用 2 列紧凑信息格（`grid-template-columns: repeat(2, minmax(0, 1fr))`），高频运维操作按主/次/弱三级（`primary` / `secondary` / `tertiary`、`size="small"`）在卡片底部直接平铺展示，日期字符串做 Safari 兼容解析并在窄格中用紧凑 `YYYY-MM-DD` + `:title` 完整悬停提示避免溢出；视图切换器在列表模式放 `#toolbar`、卡片模式与表头工具栏同排对齐 |
| 新增/编辑/详情 | **统一右侧抽屉 `n-drawer` + `n-drawer-content` + `:width="adaModalWidth(720~840)"`**（与 `web.edit.vue.template` 一致，不再使用旧 `n-modal` 弹窗；嵌套抽屉同样遵循本规则） |
| 按钮 | `n-button`（`primary`/`info`/`default`/`error` 等语义值） |
| 选择器 | `n-select`；树形 `n-tree-select` |
| 开关 | `n-switch`，配合 Switch 接口 |
| 输入 | `n-input` |
| 日期 | `n-date-picker`，范围配合 `defRangeShortcuts()` |
| 图片 | `renderImage(url)` |
| 文件 | `renderFile(url)` |
| 成员信息 | `renderPopoverMemberSumma(summa)` |

> **关键防坑（`<n-modal>` Teleport 宽度失效）**：Naive UI `<n-modal>` 会 Teleport 挂载到 `<body>` 外部，组件内 `<style scoped>` 的类选择器**无法命中**弹窗节点，写 `.my-modal { width: 760px }` 会彻底失效并退化成默认 446px 挤爆表单！因此表单一律优先用 `<n-drawer :width="dialogWidth">`；仅简单二次确认框才使用 `useDialog()` 或极简短弹窗。
> 全局注册清单见 `web/src/plugins/naive.ts`；未注册组件需在 `<script setup>` 中显式 `import` 后再用，禁止假设自动注册。菜单与路由由后端 `hg_admin_menu` 驱动，禁止在前端硬编码菜单路由路径；抽屉交互规范以 `server/resource/generate/default/curd/web.edit.vue.template` / `web.view.vue.template` 为准。

## 6. 权限控制

```ts
import { usePermission } from '@/hooks/web/usePermission';
const { hasPermission } = usePermission();
```

```vue
<n-button v-if="hasPermission(['/xxxModule/edit'])">编辑</n-button>
```

```ts
// columns 中
disabled: !hasPermission(['/xxxModule/switch'])
```

权限标识与后端路由路径一致；路由由后端菜单数据驱动，**禁止硬编码菜单/路由路径**。

## 7. Vue 3 代码规范

- `<script setup lang="ts">` + Composition API
- 响应式用 `ref` / `reactive`，派生用 `computed`
- 字典选项传组件用 `dict.getOption('XxxOptions')`（返回 `ComputedRef`）或 `computed(() => dict.getOptionUnRef('XxxOptions'))` 保持响应式（**`useDictStore` 不存在 `dict.getOptions()`，调用会导致运行期 `TypeError`**）
- 表格列操作按钮按权限计算，不要用后端未提供的字段臆造行为

## 8. 样式规范

- 一律 scoped less：`<style lang="less" scoped>`
- 需要穿透 Naive UI 内部类时用 `:deep(...)`，参考 `web/src/views/system/module/index.vue`
- **禁止**模板内联 `style="..."` / `:style="..."`；间距、颜色、布局用 class 或 Naive UI props
- 需要全局类（如挂到 body 的辅助节点）时应放在明确的全局样式文件并加前缀，避免污染

## 9. 常用工具

| 工具 | 用途 |
|------|------|
| `@/utils/http/axios`（`http.request`） | HTTP 唯一入口 |
| `@/utils/dateUtil`（`defRangeShortcuts`） | 日期范围快捷项 |
| `@/utils`（`renderImage`/`renderFile`/`renderPopoverMemberSumma`） | 表格渲染 |
| `@/store/modules/dict`（`useDictStore`） | 字典加载与渲染 |
| `@/hooks/web/usePermission`（`hasPermission`） | 权限判断 |

### 9.1 可复用企业级审批与设计器组件（禁止重复造轮子）

项目已内置完整的纯 Naive UI 零额外依赖设计器与渲染器组件，新业务需要动态表单、所见即所得设计或树形编排时直接复用：

| 组件路径 | 能力与适用场景 |
|----------|----------------|
| `web/src/views/addons/approval/form/FormDesignerCore.vue` | 三栏所见即所得表单设计器（16+ 种分组控件、拖拽排序、选中悬浮条、30 步撤销重做、静态/字典/受控数据源三选一、字段标识 `validateFieldName` 实时校验、12 栅格 `colSpan` 宽度 100%/1/2/1/3/1/4、`subtable` 子列/合计行/回写配置、金额小数/大写配置、试填预览、JSON 导入导出）；通过 `v-model` 绑定 `FormFieldSchema[]`，支持 `#toolbar-left` / `#toolbar-right` 插槽 |
| `web/src/views/addons/approval/form/FormRenderer.vue` | 动态表单渲染器（支持 `edit`/`readonly`/`preview` 三态、`formPermissions` 的 `w`/`r`/`h` 字段级读写隐藏过滤、12 栅格宽度、金额自动中文大写、自动按字段 `dictType` 加载字典、受控数据源 `dataSourceKey` 自动查询与只读翻译、`dept` 部门树选择器（`n-tree-select`，支持 `multiple`）、`subtable` 明细子表（增删行、合计行 `showSummary`、`sumColumn` + `bindTotalField` 自动回写顶层字段，参与条件表达式/摘要）、只读附件展示） |
| `web/src/views/addons/approval/flow/TreeCanvas.vue` + `TreeCanvasNode.vue` | GFlow / 钉钉风格居中树形流程图画布（编辑态：点阵底 + `75%`～`125%` 缩放 + 彩色顶条卡片 + 居中 `+` 气泡菜单 + 水平并排分叉/汇合条件分支树 + 终点卡片；只读运行态：传 `readonly` + `nodeStates` + `matchedBranchKeys` + `starterName` + `startedAt`，自动隐藏全部编辑按钮、左侧展示状态图例、当前节点呼吸脉冲双边框高亮并展示待办人与停留时长、已通过/已驳回终态色标与已走分支高亮，供审批工作台「流程图」Tab 复用） |
| `web/src/views/addons/approval/flow/NodeConfigDrawer.vue` + `BranchConfigDrawer.vue` | 节点配置抽屉（行内改名、三段式切页、Radio 策略说明）与条件分支快捷构造器（自动读取表单字段或外部业务模块声明的 `msg.<field>` 变量） |
| `web/src/components/PermissionMenuTree/index.vue` + `web/src/utils/permissionTree.ts` | 统一权限菜单树组件（菜单/动作左右分栏多选、父子节点双向级联、抽屉 `fillHeight` 自适应高度、关键字搜索与祖先链归一化） |
| `web/src/views/system/tenant/TenantFeaturePicker.vue` + `featureAuth.ts` | 模块卡片三态（`none`/`partial`/`all`）+ 细粒度权限菜单树双向联动组件（支持树感知共享祖先目录保护、空目录自动裁剪与孤立 ID 过滤），供租户功能授权与租户开通复用 |
| `web/src/components/UserAvatar/index.vue` + `web/src/utils/boringAvatar.ts` | 零依赖确定性 Boring Avatars 用户头像兜底组件（自定义头像优先，空值/破图自动回退专属几何头像） |

### 9.2 Naive UI 高频防坑铁律

1. **字典读取**：`useDictStore` 仅提供 `getOption(type)`（返回 `ComputedRef`）与 `getOptionUnRef(type)`（返回数组），**禁止调用不存在的 `dict.getOptions()`**。
2. **日期选择器格式化**：`<n-date-picker value-format="yyyy-MM-dd">` 必须绑定 `v-model:formatted-value`（或 `:formatted-value` + `@update:formatted-value`），**禁止与 `v-model:value` 混用**（`value` 始终是毫秒时间戳）。
3. **表格下拉操作**：`TableAction` 的 `dropDownActions` 每项必须提供唯一 `key`，并在 `TableAction` props 传入 `select: (key) => ...`（Naive UI `NDropdown` 不会触发 `option.onClick`）。
4. **菜单权限字段长度**：`hg_admin_menu.permissions` 为 `VARCHAR(512)`，设计单菜单权限串须控制在 512 字符内，非管理员可访问的成员下拉优先复用轻量接口（如 `/approval/task/transferOptions`）。
5. **表单组件扩展字段**：`subtable` 字段使用 `columns`（`key`/`label`/`type`: `input|number|money|select`/`width`/`required`）描述明细列，`showSummary` 控制合计行，`sumColumn` + `bindTotalField` 将列合计自动回写到顶层表单变量（可无缝参与 `msg.total_amount >= 1000` 条件分支与动态摘要）；`dept` 字段支持 `multiple`，运行态自动绑定受控数据源 `tenant_depts`。受控数据源查询统一走 `FormDataSourceQuery`（`/approval/form/dataSourceQuery`），禁止在前端直连外部 URL。
6. **Naive UI 标签页与代码块组件**：
   - `<n-tab-pane>` 禁止自闭合写法 `<n-tab-pane name="..." tab="..." />`（无子节点时运行期标签标题会渲染为空、无法切换），必须使用 `<template #tab>标题</template>` 插槽；
   - `<n-code :code="..." language="json">` 必须按需注册 `highlight.js/lib/core` 对应语言并显式传入 `:hljs="hljs"`，否则运行期控制台报 `[naive/code]: hljs is not set.`；
   - 文件/图片上传组件的 API 前缀必须经 `getPlaneApiPrefix(globSetting.urlPrefix || '')` 解析，确保租户面走 `/tenant/upload/file`、平台面走 `/platform/upload/file`，严禁退回旧 `/admin/upload/file`。
7. **布局滚动与固定多页签**：
   - 固定多页签（`TabsView`）与局部固定 Tab 头/底部操作栏统一使用 CSS `position: sticky` 或独立内部 flex 滚动容器，**禁止**对 `html`/`body` 设置全局 `overflow: hidden` 或在双栏菜单布局中把 `100vh` 与顶部 `64px` 头部叠加导致幽灵滚动。
8. **复用抽屉的异步竞态防线**：
   - 多行/多租户复用同一个右侧抽屉（如 `TenantAuthDrawer.vue`）时，打开时必须递增单调 `loadSeq` 并立即重置旧状态，异步回包先校验 `seq === loadSeq` 再写入；加载/复制态必须禁用保存与表单控件，防止把上一行的旧数据误写到新目标。

## 10. 新增 CRUD 页面检查清单

- [ ] `web/src/api/<module>/index.ts` — HTTP 封装
- [ ] `web/src/views/<module>/model.ts` — State、schemas、columns、rules、loadOptions
- [ ] `web/src/views/<module>/index.vue` — 列表页
- [ ] `web/src/views/<module>/edit.vue` — 编辑页
- [ ] 字典已 `loadOptions` 且无硬编码文本
- [ ] 操作按钮/开关已加 `hasPermission` 守卫
- [ ] 无内联 style、无裸 axios、未引入其他 UI 库

## 11. 参考实现

| 文件 | 说明 |
|------|------|
| `web/src/api/curdDemo/index.ts` | API 封装 |
| `web/src/views/curdDemo/model.ts` | State / schemas / columns / 字典加载 |
| `web/src/views/curdDemo/index.vue` | 列表页 |
| `web/src/views/curdDemo/edit.vue` | 编辑页 |
| `web/src/views/normalTreeDemo/model.ts`、`index.vue`、`edit.vue` | 树表示例（普通树表） |
| `web/src/views/optionTreeDemo/model.ts`、`index.vue`、`edit.vue` | 选项树表示例 |
| `web/src/views/system/module/index.vue` | 最新干净风格（`:deep` 用法） |
| `web/src/views/develop/aiCode/` | 零漂移只读工作台（实时数据驱动、纯 Naive UI） |

## 12. 验收

```bash
bash scripts/verify.sh --fast --json   # 含 arch-doctor、go 构建/vet、web build、frontend-typecheck、frontend-unit-test
bash scripts/verify.sh --full --json   # 交付前完整门禁（含独立验证库全量回归与 git diff --check）
```
