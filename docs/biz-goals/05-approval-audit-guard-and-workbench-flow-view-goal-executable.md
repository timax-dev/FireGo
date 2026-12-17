# FireGo 审批中心 2.2（防误删审计守卫、停用流保真与工作台流程图/固定操作栏）可执行 Goal（BIZ-GOV4）

- **Goal ID**：`FG-BIZ-GOV4-2026Q4`
- **业务目标**：面向政务与企业级审批的审计防篡改与高频审批体验升级，彻底落地三大核心能力：
  1. **流程与实例防误删 + 审计留痕铁律**：
     - 凡已产生过审批单（任意状态）的流程定义**严禁删除，只能停用**；流程设计页按 **「启用中 / 已停用」Tab** 分离日常视图；
     - 在流程模块提供 **「在途流程」快捷清理抽屉**，可受控删除在途实例（必填原因），每次删除强制落库 **删除留痕审计表 `hg_approval_instance_delete_log`**；
     - 已完结审批实例（已通过/已驳回/已取消/已终止）**前端彻底不提供删除按钮，后端同步强拦截**（真要清理只能直接操作数据库）。
  2. **停用流程在审批工作台 100% 正常查看与办理**：
     - 流程停用仅阻止新发起；存量在途单据与历史已完结单据在 `/approval/task` 仍可完整查看表单、快照 Diff、流程图与审批记录，且在途任务可正常审批完结。
  3. **审批工作台右侧详情体验升级（底部固定操作栏 + 「流程图」Tab 强高亮当前节点）**：
     - 右侧详情重构为全高 Flex 布局，**操作按钮栏永久固定在最底部**（不用下滑滚动条即可一键审批）；
     - 新增 **「流程图」Tab**，**直接复用流程设计器 `TreeCanvas` / `TreeCanvasNode`（新增只读运行态模式）**，对**当前进行中节点做超明显高亮（呼吸脉冲光晕 + 醒目动态徽标 + 当前待办人 + 停留时长 + 自动滚动居中聚焦）**，让审批人一眼看清单据卡在哪个节点上。

---

## 0. 硬约束与红线（执行前必读）

1. **先读规范与实时基线**：
   - 必读 `AGENTS.md` 与 5 份 `.agents/skills/firego-*/SKILL.md`；
   - 开工前执行：`cd server && go run main.go inspect --json`、`cd server && go run main.go doctor --json`。
2. **零新增第三方依赖**：
   - `server/go.mod`、`server/go.sum`、`web/package.json`、`web/pnpm-lock.yaml` 零变更。
3. **架构与迁移红线（`ARCH-01` ～ `ARCH-08`）**：
   - 严禁修改 `server/internal/library/`、严禁修改已发布迁移（`p1`～`p29`、`biz_approval_001`～`005`）、严禁跨插件 import；
   - 本次增量表与权限统一落入 **`biz_approval_006_audit_guard_{pgsql,mysql}.sql`** 并同步追加至 `server/storage/data/hotgo-pg.sql` 末尾；
   - **菜单 `permissions` 字段 512 字符红线（实测约束）**：
     - 当前 `approval_task` 已 509 字符、**严禁追加**（流程图所需 `treeJson`/`flowStatus`/`nodeRuntimeStates` 直接扩展在现有 `/approval/instance/detail` 响应体中）；
     - 当前 `approval_flow` 已 460 字符、**无需追加**（「在途流程」抽屉直接复用现有 `/approval/monitor/instances` 与 `/approval/monitor/instance/delete`）；
     - 当前 `approval_monitor` 已 477 字符，仅追加 `,` + `/approval/monitor/deleteLogs`（总长 **506 ≤ 512**），并在迁移单测中强制校验全部审批菜单 `CHAR_LENGTH(permissions) <= 512`。
4. **前端 Naive UI 硬红线（含 E2E1 沉淀的防坑守卫）**：
   - 禁止 `n-layout-page-header`、禁止裸 `axios`、禁止内联 `style`、禁止 `dict.getOptions()`、禁止 `<n-modal>` 表单；
   - **所有 `<n-tab-pane>` 必须使用 `<template #tab>标题</template>` 插槽**（禁止自闭合 `<n-tab-pane tab="..." />`）；
   - `<n-code>` 必须注入 `:hljs`；`TableAction` 的 `dropDownActions` 每项必须带 `key` 并绑定 `select`；
   - 严禁破坏流程设计器原有 `TreeCanvas` / `TreeCanvasNode` 编辑态功能及 `FormDesignerCore` 12 栅格能力。
5. **执行纪律**：
   - **禁止执行 `git commit` / `git push`**；每卡实测证据写入 `docs/biz-goals/evidence/gov4/2026-12-17_<TASK-ID>.log`，零 `SKIP`、零未勾选项。

---

## 1. 任务卡（APV4-01 ～ APV4-06）

### APV4-01：双端幂等迁移 `biz_approval_006`（在途删除审计留痕表 + 权限增量）

- **改动范围**：
  - 新增双端幂等迁移（PG 入 `biz` schema 并末尾恢复 `SET search_path TO public, biz;`；MySQL 兼容 MySQL 8）：
    - `server/storage/data/migrate/biz_approval_006_audit_guard_pgsql.sql`
    - `server/storage/data/migrate/biz_approval_006_audit_guard_mysql.sql`
    - 同步追加至 `server/storage/data/hotgo-pg.sql` 末尾
- **数据库结构设计**：
  1. 新建 **`hg_approval_instance_delete_log`**（在途流程删除留痕审计表，带 `tenant_id` 强隔离）：
     - `id`（自增主键）
     - `tenant_id BIGINT NOT NULL DEFAULT 0`
     - `instance_id VARCHAR(64) NOT NULL DEFAULT ''`
     - `flow_key VARCHAR(100) NOT NULL DEFAULT ''`
     - `flow_name VARCHAR(200) NOT NULL DEFAULT ''`
     - `biz_type VARCHAR(64) NOT NULL DEFAULT ''`
     - `biz_id BIGINT NOT NULL DEFAULT 0`
     - `biz_title VARCHAR(255) NOT NULL DEFAULT ''`
     - `submitter_id BIGINT NOT NULL DEFAULT 0`
     - `submitter_name VARCHAR(64) NOT NULL DEFAULT ''`
     - `status_before VARCHAR(32) NOT NULL DEFAULT ''`（删除前状态：`active`/`suspended`/`draft`）
     - `current_node VARCHAR(128) NOT NULL DEFAULT ''`（删除前所在节点）
     - `reason VARCHAR(500) NOT NULL DEFAULT ''`（删除原因，必填）
     - `operator_id BIGINT NOT NULL DEFAULT 0`
     - `operator_name VARCHAR(64) NOT NULL DEFAULT ''`
     - `snapshot_json TEXT NOT NULL`（删除前单据台账 + 变量快照 JSON）
     - `deleted_at TIMESTAMP / DATETIME(3) NOT NULL`
     - 索引：`idx_hg_approval_del_log_tenant_flow (tenant_id, flow_key, deleted_at)`、`idx_hg_approval_del_log_tenant_inst (tenant_id, instance_id)`
  2. **菜单权限增量**：
     - 幂等向 `approval_monitor.permissions` 追加 `/approval/monitor/deleteLogs`（总长 `<= 512`，不触碰 `approval_task` 与 `approval_flow`）。
- **验收**：`bash scripts/test-tenant.sh --fresh` 迁移与 `CHAR_LENGTH(permissions) <= 512` 校验 PASS。

---

### APV4-02：后端防误删守卫、停用流保真、删除留痕接口与节点运行态计算

- **改动范围**：
  - `server/addons/approval/consts/approval.go`（追加表名常量 `TableInstanceDeleteLog = "hg_approval_instance_delete_log"`）
  - `server/addons/approval/api/admin/monitor/monitor.go`、`controller/admin/sys/monitor.go`、`service/sys.go`、`model/input/sysin/v2.go`、`router/admin.go`
  - `server/addons/approval/logic/sys/flow.go`、`monitor.go`、`instance.go`
- **实现要求**：
  1. **流程定义防误删与统计（`flow.go`）**：
     - `FlowListModel` 增加 `InstanceCount int`（历史总审批单数）与 `ActiveCount int`（在途单数：`active`/`suspended`/`draft`）；`SysFlow.List` 单次按 `tenant_id` 分组聚合填充（避免 N+1），并支持按 `status`（`1` 启用 / `2` 停用）精确筛选；
     - `SysFlow.Delete` **强校验**：统计 `hg_approval_biz_record` 中 `tenant_id` + `flow_key` 的总记录数（涵盖全部状态），只要 `count > 0` 直接返回错误：`该流程已产生 %d 条审批记录，为保障审计追溯不可删除，请改为「停用」`；仅当 `count == 0` 时允许删除；
     - 核查 `SysFlow.Status`（停用 `status=2`）绝不删除/终止已有在途实例或任务，仅阻止发起新单据。
  2. **在途实例删除留痕 & 禁删已完结实例（`monitor.go`）**：
     - `SysMonitor.Delete` **强校验**：加载 `hg_approval_biz_record` 与引擎实例状态——**仅允许删除在途态（`active`/`suspended`/`draft`）**；若当前为已完结态（`approved`/`rejected`/`canceled`/`terminated`），直接拒绝并返回：`已完结审批单不可在系统界面删除，如需清理请联系数据库管理员`；
     - 删除前采集完整单据信息与实例变量序列化为 `snapshot_json`，引擎删除成功后通过 `handler.Model` + `hook.SaveTenant` 写入 `hg_approval_instance_delete_log`（含 `reason`、`operator_id`、`operator_name`、`status_before`、`current_node`、`snapshot_json`、`deleted_at`）；
     - 新增 `SysMonitor.DeleteLogs`（路由 `GET /tenant/approval/monitor/deleteLogs`），支持按 `flowKey`、`keyword`（匹配标题/原因/操作人）分页查询本租户删除留痕记录（按 `deleted_at DESC` 排序，强制租户隔离）。
  3. **停用流保真 + 工作台流程图运行态数据（`instance.go`）**：
     - `InstanceDetailModel` 扩展 3 个只读字段（向下兼容，不新增路由）：
       - `FlowStatus int`（`1` 启用 / `2` 已停用，供工作台展示“流程已停用”提示标，绝不阻断查看与在途办理）；
       - `TreeJson string`（来自 `hg_approval_flow_def.tree_json`，即使流程已停用也可正常读取；若历史流程 `tree_json` 为空，兜底由 `nodes_json` 转换兼容树）；
       - `NodeRuntimeStates map[string]*InstanceNodeRuntimeState`：聚合 `tasks`、`history`、`executions`、`upcoming` 计算每个节点的实时状态：
         - `Status string`：`current`（有在办 `active`/`pending`/`assigned`/`created` 任务）、`completed`（已通过）、`rejected`（已驳回/退回）、`pending`（未到达/未命中）；
         - `Assignees []string`（当前待办人姓名列表，翻译自成员表）；
         - `StayMinutes int64`（当前进行中节点自任务创建至今的停留分钟数）；
         - `Records []*InstanceNodeRuntimeRecord`（该节点办理人、动作、时间、意见摘要，供卡片直出）；
         - 同时返回 `MatchedBranchKeys []string`（已实际走过/命中的条件分支 key，便于流程图直观标示已走路径）。
- **验收**：后端单测验证有实例流程禁删、已完结实例禁删、在途删除留痕落库、停用流程存量单据正常查看与审批完结、`NodeRuntimeStates` 精准标注当前节点。

---

### APV4-03：流程设计「启用中 / 已停用」Tab、禁删提示、「在途流程」快捷清理抽屉 & 监控台改造（前端）

- **改动范围**：
  - `web/src/api/addons/approval/index.ts`（新增 `MonitorDeleteLogs`）
  - `web/src/views/addons/approval/flow/index.vue`、`flow/model.ts`
  - 新增 `web/src/views/addons/approval/flow/ActiveInstancesDrawer.vue`（流程模块内置「在途流程」快捷清理与删除留痕抽屉）
  - `web/src/views/addons/approval/monitor/index.vue`
- **实现要求**：
  1. **流程设计页（`/approval/flow`）**：
     - 右侧列表顶部新增状态 `<n-tabs>`（必须使用 `<template #tab>` 插槽）：**`启用中`**（默认，`status=1`）与 **`已停用`**（`status=2`），平时完全看不到已停用流程，切到「已停用」Tab 可随时查看、重新启用或查看版本历史；
     - 流程列表新增「审批单（总 / 在途）」列：
       - 行操作新增 **「在途流程」** 按钮（当 `activeCount > 0` 显示高亮徽标如 `在途(3)`），点击打开右侧 `ActiveInstancesDrawer.vue`；
       - 下拉菜单中，凡 `Number(record.instanceCount || 0) > 0` 的流程**不渲染「删除」项**（只留「停用/启用」「复制」「版本历史」「导出 JSON」），仅无任何历史审批单的空流程显示「删除」。
  2. **流程模块「在途流程」快捷抽屉（`ActiveInstancesDrawer.vue`）**：
     - 顶部双 Tab（`<template #tab>`）：**`在途审批单`** 与 **`删除留痕`**；
     - 「在途审批单」列出该 `flowKey` 当前所有在途实例（`active`/`suspended`/`draft`），提供「查看详情」与 **「删除在途流程」**（弹出必填原因确认框，调用 `MonitorDelete`，强制落库审计并刷新列表与父表格 `activeCount`）；
     - 「删除留痕」列出该 `flowKey` 的删除审计记录（单据标题、删除前状态、当时节点、删除原因、操作人、删除时间）。
  3. **流程监控页（`/approval/monitor`）**：
     - 实例列表操作列：对已完结实例（`approved`/`rejected`/`canceled`/`terminated`）**彻底移除「删除」按钮**，仅对在途实例（`active`/`suspended`/`draft`）展示「删除在途」；
     - 顶部 `<n-tabs>` 新增第 3 个页签 `<template #tab>删除留痕</template>`，以 `BasicTable` 展示全租户在途流程删除审计日志（支持按关键词/流程筛选，支持查看删除前单据快照 JSON）。
- **验收**：流程页默认只显示启用中流程；已产生审批单的流程无删除按钮；「在途流程」抽屉可删在途单并实时在「删除留痕」查到；监控台已完成实例彻底无删除按钮。

---

### APV4-04：复用 `TreeCanvas` / `TreeCanvasNode` 实现只读运行态流程图 + 超明显当前节点高亮

- **改动范围**：
  - `web/src/views/addons/approval/policy.ts`（定义 `RuntimeNodeState` 类型及纯函数 `resolveNodeRuntimeBadge` / `formatStayDuration`）
  - `web/src/views/addons/approval/flow/TreeCanvas.vue`
  - `web/src/views/addons/approval/flow/TreeCanvasNode.vue`
- **实现要求**：
  1. **零破坏双模式复用**：
     - `TreeCanvas.vue` 与 `TreeCanvasNode.vue` 新增可选 props：`readonly?: boolean`（默认 `false`）、`nodeStates?: Record<string, RuntimeNodeState>`、`matchedBranchKeys?: string[]`、`starterName?: string`、`startedAt?: string`；
     - 编辑态（`readonly === false`）保持 100% 原样，零回归；
     - 只读运行态（`readonly === true`）：
       - 隐藏全部 `+` 插入按钮、删除图标、点击打开编辑抽屉；
       - 保留顶部缩放栏，并在左侧展示清晰图例：**`● 当前审批中` / `✓ 已通过` / `✕ 已驳回` / `○ 未到达`**；
       - 起点卡片显示真实发起人姓名与发起时间；若整单已完结（通过/驳回），终点卡片同步呈现对应终态色标。
  2. **当前进行中节点超明显视觉标注（核心体验）**：
     - 对 `status === 'current'` 的节点卡片挂载 `data-runtime-status="current"` 与专属 CSS 类 `.rt-node-current`：
       - **醒目高对比双边框 + 呼吸脉冲光晕动画（`@keyframes rt-current-pulse`）**，一眼锁定所在节点；
       - 顶栏右侧显示醒目动态圆点徽标 **`● 当前审批中`**；
       - 卡片正文直接展示 **当前待办人姓名**（如 `待办：刘芳、李明`）与 **已停留时长**（如 `已停留 2小时15分`）；
     - `status === 'completed'`（`.rt-node-completed`）：绿色顶栏 + `✓ 已通过` 徽标 + 办理人 & 完成时间；
     - `status === 'rejected'`（`.rt-node-rejected`）：红色顶栏 + `✕ 已驳回` 徽标 + 驳回人 & 意见摘要；
     - `status === 'pending'`（`.rt-node-pending`）：柔和灰态半透明区分；条件分支卡片命中 `matchedBranchKeys` 时以清晰边框突出已走分支。
- **验收**：同一套树形画布在流程设计器中编辑正常，在只读运行态中清晰展示整棵流程树并强高亮当前节点，零内联 `style`。

---

### APV4-05：审批工作台右侧详情「底部固定操作栏」+ 新增「流程图」Tab（自动聚焦当前节点）

- **改动范围**：
  - `web/src/views/addons/approval/task/index.vue`
  - `web/src/views/addons/approval/task/ApprovalDetailPane.vue`
- **实现要求**：
  1. **右侧详情全高 Flex 布局 + 底部永久固定操作栏**：
     - 确保 `task/index.vue` 右侧详情容器固定在视口高度内（如 `height: calc(100vh - 124px)`，与左侧审批单列表同高齐平），内部不把操作栏挤出屏幕；
     - `ApprovalDetailPane.vue` 内部拆分为三段式 Flex 布局（全 scoped CSS，零内联 `style`）：
       - **顶部固定区（`flex-shrink: 0`）**：单据标题、状态标签、当前节点标签、**流程停用标识（`detail.flowStatus === 2` 时展示「流程已停用」灰标）**、打印/查看业务单据按钮、代理/兜底告警条；
       - **中部独立滚动区（`flex: 1; min-height: 0; overflow-y: auto;`）**：`<n-tabs>` 及三个页签内容；
       - **底部永久固定操作栏（`flex-shrink: 0`）**：将签收 / 取消签收 / 通过 / 拒绝 / 委派归还 / 收回 / 撤回 / 催办 / 评论 / 修改并重新提交 / 更多下拉按钮固定贴底显示（浅阴影顶边分割线），无论审批信息或时间线多长，无需下滑滚轮即可一键操作；`@media print` 打印时自动隐藏固定操作栏并展开滚动区。
  2. **新增「流程图」Tab + 自动滚动居中当前节点**：
     - `<n-tabs>` 全部规范采用 `<template #tab>` 插槽，共 3 个页签：
       1. **`审批信息`**（基础信息、表单数据、表单修改历史 Diff）
       2. **`流程图`**（新增！内嵌 `<TreeCanvas :readonly="true" :model-value="flowTreeNodes" :node-states="detail.nodeRuntimeStates" :matched-branch-keys="detail.matchedBranchKeys" :starter-name="detail.submitterName" :started-at="detail.createdAt" />`，且对无 `treeJson` 的极旧流程做好兜底空态提示）
       3. **`审批记录`**（原有时间线与附件芯片）
     - 监听 `activeTab` 切换至 `'chart'`（流程图）及切换单据加载完成时，在 `nextTick` 查找容器内 `[data-runtime-status="current"]` 并调用 `scrollIntoView({ behavior: 'smooth', block: 'center', inline: 'center' })`，打开瞬间自动定位到当前审批节点。
- **验收**：长表单审批单下操作栏永久贴底可见；停用流程单据正常打开、表单/流程图/在途审批全部正常；切换「流程图」Tab 自动聚焦当前脉冲高亮节点。

---

### APV4-06：自动化回归测试 + Skill 同步 + 全门禁交付验证

- **后端回归测试**（新建 `server/addons/approval/logic/sys/approval_v4_test.go`）：
  - `V4-01`：`biz_approval_006` 迁移、`hg_approval_instance_delete_log` 建表、全部审批菜单 `CHAR_LENGTH(permissions) <= 512` 断言；
  - `V4-02`：流程防误删——空流程允许删除；存在在途/已通过/已驳回任一审批单的流程调用 `SysFlow.Delete` 必报错拦截；`SysFlow.List` 精准返回 `instanceCount` / `activeCount` 并支持按 `status` 筛选启用/停用；
  - `V4-03`：停用流程保真——流程停用（`status=2`）后新发起被拒，但存量在途单据与已完结单据调 `SysInstance.Detail` 均正常返回表单/`treeJson`/`flowStatus=2`/`nodeRuntimeStates`，且审批人仍可正常审批通过完结在途单据；
  - `V4-04`：实例删除守卫与留痕——已通过/已驳回/已取消实例调用 `SysMonitor.Delete` 均被强拒绝；在途实例带原因删除成功并在 `hg_approval_instance_delete_log` 落库留痕（含原因/操作人/快照），`SysMonitor.DeleteLogs` 严格租户隔离；
  - `V4-05`：`nodeRuntimeStates` 状态准确性——多级审批中验证一审节点为 `completed`、二审节点为 `current`（带当前待办人姓名与 `stayMinutes >= 0`）、未到达节点为 `pending`、驳回节点为 `rejected`。
- **前端纯单测**（追加至 `web/tests/approval-v2-tree.test.ts`）：
  - `formatStayDuration` / `resolveNodeRuntimeBadge` 等运行态工具函数单测；
  - 静态防回归断言覆盖全部新增 Vue 文件（零 `n-layout-page-header`、零自闭合 `<n-tab-pane tab=.../>`、零 `dict.getOptions(`、零内联 `style`）。
- **Skill 同步**：
  - 在 `.agents/skills/firego-frontend-naive/SKILL.md` §9.1 更新 `TreeCanvas.vue` 说明，补充 `readonly` 只读运行态与 `nodeStates` 节点高亮能力。
- **全门禁验收（全绿零跳过）**：
  1. `cd server && CGO_ENABLED=0 go test ./addons/approval/... ./addons/cms/... -count=1`
  2. `cd web && pnpm typecheck && pnpm test:unit`
  3. `bash scripts/verify.sh --full --json`（8/8 PASS，含 `arch-doctor` 9/9、`test-tenant.sh --fresh` 含新迁移 `biz_approval_006`、`git diff --check`）

---

## 2. 交付验收清单（全勾选方可视为完成）

- [x] `APV4-01`：`biz_approval_006_audit_guard_{pgsql,mysql}.sql` + `hotgo-pg.sql` 同步，`--fresh` 通过，全部菜单 `permissions <= 512`
- [x] `APV4-02`：后端禁删有实例流程、禁删已完结实例、在途删除留痕落库与查询、停用流保真、`treeJson`/`flowStatus`/`nodeRuntimeStates` 返回
- [x] `APV4-03`：流程页「启用中 / 已停用」Tab、有单流程隐藏删除、「在途流程」快捷清理抽屉、监控台移除已完结删除按钮并增「删除留痕」Tab
- [x] `APV4-04`：`TreeCanvas`/`TreeCanvasNode` 只读运行态模式 + 当前审批中节点呼吸脉冲超明显高亮（待办人 + 停留时长）
- [x] `APV4-05`：审批工作台右侧详情全高 Flex **底部固定操作栏** + 新增 **「流程图」Tab** 自动居中定位当前节点 + 流程已停用标识
- [x] `APV4-06`：`V4-01`～`V4-05` 后端单测 + 前端单测 + Skill 同步 + `bash scripts/verify.sh --full --json` 8/8 全绿
