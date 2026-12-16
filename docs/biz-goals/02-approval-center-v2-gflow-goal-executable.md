# FireGo 审批中心 2.0（深度释放 GFlow Engine 全能力）可执行 Goal（BIZ-GOV2）

- **Goal ID**：`FG-BIZ-GOV2-2026Q4`
- **参考蓝本**：`docs/GFlow/GFlow-User-Manual.md`（第 2、3、4.2、5、6、7 章）× `github.com/rulego/gflow-engine@v1.4.1` 真实源码能力 × FireGo 多租户双面底座
- **定位（Absorb & Adapt，不做重复建设）**：
  - 将 `addons/approval` 从 1.0 基础审批升级为**企业/政务级审批中心 2.0**，充分释放已引入的 `gflow-engine@v1.4.1` 全部原生能力（收件箱双栏工作台、全套中国式审批动作、树形流程设计器 + 条件分支/抄送、轻量动态表单设计器、审批统计看板、离岗代审、流程实例与任务监控）；
  - **坚决不重复造轮子**：组织架构、角色、菜单、字典、岗位、租户、审计日志直接复用 FireGo 底座（不照搬 GFlow 第 8 章）；RuleGo 独立自动化平台与 AI 智能体不塞入审批插件（不照搬 GFlow 第 9 章）；
  - **100% 向下兼容**：保留主模块 `IBizApproval` / `IBizApprovalCallback` 协同契约，现有 `addons/cms` 政务文章发布审批（S1～S11）零改动无缝升级，可直接享受新工作台的收件箱、加签/委派/回退/收回/抄送/统计/代审能力！

---

## 0. 硬约束与红线（执行前必读）

1. **先读规范与实时基线**：
   - 必读 `AGENTS.md` 及 5 份 `.agents/skills/firego-*/SKILL.md`；
   - 开工前执行：`cd server && go run main.go inspect --json`、`cd server && go run main.go doctor --json`。
2. **零新增第三方依赖**：
   - 后端**禁止**新增任何 Go 依赖（仅使用已引入的 `github.com/rulego/gflow-engine@v1.4.1` 与 GoFrame v2）；
   - 前端**禁止**新增任何 npm 依赖（图表直接复用已安装的 `echarts`，表单拖拽设计器复用已安装的 `vuedraggable`，打印复用 `print-js`，JSON DSL 预览复用 `vue3-json-viewer`，头像复用 `<UserAvatar />`，附件复用 `<FileChooser />`）。
3. **架构隔离与双面铁律（`ARCH-01` ～ `ARCH-08`）**：
   - `addons/approval` 与 `addons/cms` **零互相 import**；`internal/` 非测试文件零 import `addons/`；
   - 全部新增接口挂载在 `/tenant/approval/*`（严禁注册到 `/platform`），所有 Service 入口首行调用 `requireApprovalModule(ctx)` 与 `requireTenantIdentity(ctx)`；
   - **禁止修改 `server/internal/library/`**，**禁止修改 `p1`～`p29`**，**禁止修改已发布的 `biz_approval_001`** —— 本次所有数据库结构与菜单增量统一落入 **`biz_approval_002_v2_{pgsql,mysql}.sql`** 并同步追加至 `server/storage/data/hotgo-pg.sql` 末尾！
4. **前端 UI 与菜单图标铁律（`ARCH-06` + `ICON01`～`ICON06`）**：
   - **严禁出现 `n-layout-page-header`**（已被 `ARCH-06` 强制阻断）；
   - **全部列表页**必须使用 `BasicForm` + `BasicTable` + `TableAction`（`style: 'button'`）；**凡使用 `dropDownActions`，必须为每项提供 `key` 并在 `TableAction` 上绑定 `select` 回调**（严禁仅写 `onClick` 导致 Naive UI 下拉静默失效！）；
   - **全部表单/配置/选人/审批动作面板**必须使用右侧 `<n-drawer :width="adaModalWidth(...)">` + `<n-drawer-content closable>`，严禁 `<n-modal>` 表单；
   - 零内联 `style`、零裸 `axios`、字典全部经 `approval/consts` 注册 + 前端 `useDictStore` 渲染；
   - 全部新增 `type=1/2` 菜单必须显式配置下方指定的 `@vicons/antd` `*Outlined` 图标，零留空、零 `AppstoreOutlined`、同级零重复；
   - 新增前端页面全部纳入 `web/tsconfig.typecheck.json` 范围（`src/views/addons/**` 已纳入，`pnpm typecheck` 必须 0 报错）。
5. **防 API 幻觉与执行纪律**：
   - 调用 `gflow-engine@v1.4.1` 任何方法前须以 `$(go env GOMODCACHE)/github.com/rulego/gflow-engine@v1.4.1` 真实签名为准；
   - **禁止执行 `git commit` / `git push`**；每卡实测输出写入 `docs/biz-goals/evidence/gov2/2026-12-17_<TASK-ID>.log`（已 `.gitignore`），零 `SKIP`、零未勾选项。

---

## 1. 审批中心 2.0 菜单规划与信息架构

挂在已有租户域根菜单 `addon_approval`（`审批中心`，`AuditOutlined`）下，共 7 个语义清晰、图标零重复的子菜单：

| 菜单 name | 标题 | path | Icon（`@vicons/antd`，均已验证存在） | 前端组件 | 目标角色 |
|---|---|---|---|---|---|
| `approval_apply` | 发起申请 | `apply` | `SendOutlined` | `/addons/approval/apply/index` | 全体成员 |
| `approval_task` | 审批工作台 | `task` | `CarryOutOutlined` | `/addons/approval/task/index` | 全体成员 |
| `approval_stats` | 审批统计 | `stats` | `BarChartOutlined` | `/addons/approval/stats/index` | 全体成员 |
| `approval_delegate` | 离岗代审 | `delegate` | `SwapOutlined` | `/addons/approval/delegate/index` | 全体成员 |
| `approval_flow` | 流程设计 | `flow` | `NodeIndexOutlined` | `/addons/approval/flow/index` | 租户管理员 |
| `approval_form` | 表单管理 | `form` | `ProfileOutlined` | `/addons/approval/form/index` | 租户管理员 |
| `approval_monitor` | 流程监控 | `monitor` | `MonitorOutlined` | `/addons/approval/monitor/index` | 租户管理员 |

> **种子授权**：租户 8 的 `tenant` 根角色授予全部 7 个子菜单；`merchant` / `user` 角色授予 `approval_apply`、`approval_task`、`approval_stats`、`approval_delegate`（普通成员不可见流程设计/表单管理/流程监控）。

---

## 2. 任务卡（APV2-01 ～ APV2-08）

### APV2-01：双端增量迁移 `biz_approval_002` + 扩展字典 + 开箱示例模板

- **改动范围**：
  - 新增双端幂等迁移（PG 表放入 `biz` schema 并末尾恢复 `SET search_path TO public, biz`；MySQL 所有保留字如 `key`/`group` 须用反引号）：
    - `server/storage/data/migrate/biz_approval_002_v2_pgsql.sql`
    - `server/storage/data/migrate/biz_approval_002_v2_mysql.sql`
    - 同步追加至 `server/storage/data/hotgo-pg.sql` 末尾
  - 更新 `server/addons/approval/consts/approval.go` 补充字典枚举并 `dict.RegisterEnums`：
    - `approvalApproverType` 扩展完整 7 种：`user`（指定成员）、`role`（指定角色）、`dept`（指定部门）、`manager`（直接主管）、`multiLevelManager`（多级主管）、`initiatorSelect`（发起人自选）、`initiatorSelf`（发起人自己）
    - `approvalSignMode` / `approvalApproveMode` 完整 5 种：`single`（单人审批）、`any`（或签）、`all`（会签）、`sequential`（顺序审批）、`vote`（票签）
    - `approvalSelfApproval`：`none` / `skip` / `autoApprove` / `delegateToManager` / `delegateToDeptManager`
    - `approvalEmptyPolicy`：`tenant_admin` / `auto_approve` / `park`
    - `approvalRejectStrategy`：`terminate` / `toStarter` / `toPrev` / `toNode`
    - `approvalCategory`：`gov`（政务审批）、`admin`（行政审批）、`hr`（人事审批）、`finance`（财务审批）、`other`（其他）
    - `approvalDelegateStatus`：`1`（启用中）、`2`（已结束）
- **数据库结构设计**：
  1. 幂等扩展 `hg_approval_flow_def`（`ADD COLUMN IF NOT EXISTS`；MySQL 用 `information_schema.COLUMNS` 幂等判断或安全补列）：
     - `icon VARCHAR(64) NOT NULL DEFAULT 'AuditOutlined'`（模板卡片图标）
     - `form_id BIGINT NOT NULL DEFAULT 0`（关联表单模板 ID，0 为内嵌或外部业务）
     - `form_schema_json TEXT NOT NULL DEFAULT '{}'`（表单 Schema JSON）
     - `tree_json TEXT NOT NULL DEFAULT '{}'`（树形流程设计器源 JSON，支持审批/抄送/条件分支无损回显）
     - `advanced_json TEXT NOT NULL DEFAULT '{}'`（流程级 `starterScope` + `actionPermissions` 配置）
     - `publish_status VARCHAR(20) NOT NULL DEFAULT 'published'`（`draft` / `published`）
  2. 新建 `hg_approval_form_def`（租户可复用表单模板表）：
     - `id`、`tenant_id`、`form_key`、`name`、`category`、`description`、`schema_json`、`status`、`sort`、`created_by`、`updated_by`、`created_at`、`updated_at`、`deleted_at`；唯一约束 `(tenant_id, form_key)`（未删除）。
  3. 新建 `hg_approval_delegate_rule`（离岗代审规则表）：
     - `id`、`tenant_id`、`delegator_id`（委托人）、`delegatee_id`（代理人）、`start_time`、`end_time`（NULL 表示长期）、`transfer_existing`（是否同时转交存量）、`source`（`self`/`disable_handover`）、`status`（`1`启用/`2`已结束）、`remark`、`created_at`、`updated_at`、`deleted_at`；索引 `(tenant_id, delegator_id, status)`。
  4. 新建 `hg_approval_urge_log`（催办记录与防刷频控表）：
     - `id`、`tenant_id`、`instance_id`、`urged_by`、`target_user_ids`、`message`、`created_at`。
  5. **菜单与种子**：
     - 幂等写入 5 个新增子菜单（`approval_apply`、`approval_stats`、`approval_delegate`、`approval_form`、`approval_monitor`），更新 `approval_flow` 标题为 `流程设计`，同步补齐 `approval_task` 新增接口权限；
     - 为租户 `tenant_id=8` 预置 1 套经典开箱模板：**「费用报销申请」**（`gov_expense_reimburse`，`category='finance'`）：关联预置表单模板 `form_expense_reimburse`（报销类型字典下拉、金额数字、发生日期、费用事由、发票附件），并配条件分支（`amount < 1000` 走单级主管审核 + 抄送；`amount >= 1000` 走初审 → 复审 + 抄送）！
- **验收**：`bash scripts/test-tenant.sh --fresh` 迁移与 `ICON01`～`ICON06` 全部 PASS。

---

### APV2-02：引擎深度适配（树形 DSL 编译 + 抄送/条件分支 + 离岗代审监听 + 站内通知）

- **改动范围**：
  - 升级 `server/addons/approval/engine/dsl.go`：
    - 保留对 1.0 `Nodes []*NodeSpec` 的 100% 向下兼容；
    - 新增树形设计器模型 `TreeNode`（支持 `start`、`approver`、`cc`、`conditionGroup` + `conditionBranch`）：
      - `approver` → 编译为 `userTask`：支持完整 7 种 `approver.type`（`user`/`role`/`dept`/`manager`/`multiLevelManager`/`initiatorSelect`/`initiatorSelf`）、5 种 `approveMode`（`single`/`any`/`all`/`sequential`/`vote` + `voteRule`）、5 种 `selfApproval`、3 种 `emptyApproverPolicy`、4 种 `reject.strategy`（含 `toNode` 目标校验）、`timeout`（`dueInMinutes`/`action`），以及 `additionalInfo.actionPermissions`（`transfer`/`delegate`/`return`/`addSign`/`reduceSign`/`urge`/`uploadAttachment`）与 `additionalInfo.formPermissions`；
      - `cc` → 编译为 `ccTask`（`CCUserIds`）；
      - `conditionGroup` → 编译为 RuleGo `switch` 网关（`cases: [{case: expr, then: branchKey}]`，默认分支走 `Default` 连线），编译后调用 `gflow-engine` 原生 `service.ValidateChainConfigurations` + `service.ValidateChainExpressions` 做严格校验！
    - 流程级 `ruleChain.additionalInfo` 写入 `starterScope`、`formKey`、`actionPermissions`（`withdraw`/`suspend`/`urge`/`terminate`/`resubmit`/`recall`/`recallWindowDays`/`proxyAudit`）；
    - 提供 `PreviewFlowPath(treeJson, variables)`：根据发起人当前填写的表单变量模拟评估条件分支，返回前端「审批流程实时预览」链路（标出命中分支与各节点审批人）。
  - 升级 `server/addons/approval/engine/bootstrap.go` & `listener.go`：
    - 注册 `SetCCTaskCreatedListener` 监听抄送事件 → 写入租户站内通知（复用 FireGo `hg_admin_notice` / `Notice` 服务或记录可查）；
    - `TaskEventListener` 完整处理 `TaskEventAssigned`、`TaskEventCandidateCreated`、`TaskEventApproved`、`TaskEventRejected`、`TaskEventCompleted`、`TaskEventWithdrawn`、`TaskEventTerminated`、`TaskEventRecalled`、`TaskEventReturned`、`TaskEventForwarded`、`TaskEventAddSign`、`TaskEventReduceSign`：
      - **离岗代审自动路由**：当 `TaskEventAssigned` 触发且存在生效的 `hg_approval_delegate_rule`（`delegator_id == assignee`, `status = 1`, `start_time <= now && (end_time IS NULL || end_time > now)`）时，自动调用 `TaskService.Transfer` 将任务转给 `delegatee_id` 并在原因中标记 `[离岗代审]`（防循环转交）；
      - **收回同步台账**：当 `TaskEventRecalled` 发生（含终态 7 天内收回重开）时，将 `hg_approval_biz_record.status` 恢复为 `active`、`finished_at = NULL`，并更新 `current_node`；
      - **业务回调**：严格保持对 `IBizApprovalCallback`（如 `cms_article`）的现有契约与幂等语义。
- **验收**：扩充 `server/addons/approval/engine/engine_test.go`，真库实测条件分支（`<1000` vs `>=1000`）、抄送节点 `ccTask`、票签 `vote`、自审策略、回退 `Return`、收回 `Recall`（含终态收回）全部 PASS！

---

### APV2-03：后端——表单模板管理 + 发起申请（含草稿）+ 流程设计/版本管理 API

- **改动范围**：
  - 新增 `api/admin/{form,apply}/*.go`、`controller/admin/sys/{form,apply}.go`、`logic/sys/{form,apply}.go`，扩充 `flow.go`、`service/sys.go`、`router/admin.go`。
- **核心接口（全部 `/tenant/approval/*`）**：
  - **表单管理（`/form/*`）**：
    - `GET /form/list`、`GET /form/view`、`POST /form/edit`、`POST /form/status`、`POST /form/delete`（删除前调 `ProcessService.IsFormReferenced` 防误删在用表单！）、`POST /form/copy`、`GET /form/options`、`GET /form/export`、`POST /form/import`
  - **流程设计增强（`/flow/*`）**：
    - `POST /flow/saveDraft`（调 `ProcessService.Create`/`Update` 存草稿不影响线上运行版本）
    - `POST /flow/publish`（校验树形 DSL 后调 `ProcessService.Deploy(..., true)` 生成新版本上线）
    - `GET /flow/versions`（调 `ProcessService.GetVersions` 查看历史版本列表）
    - `POST /flow/copy`（复制已有流程为新草稿）
    - `GET /flow/export` & `POST /flow/import`（JSON 跨环境导入导出）
    - `GET /flow/approverOptions` 扩展返回 `users`、`roles`、`depts`（本租户部门树）及常用系统字典列表（供表单设计器绑定字典数据源）
  - **发起申请（`/apply/*`）**：
    - `GET /apply/templates`（按分类分组返回本租户已发布且当前用户命中 `starterScope` 的可发起模板卡片，含表单 Schema）
    - `POST /apply/preview`（传入 `flowKey` + `variables` 返回命中条件分支的实时审批节点预览）
    - `POST /apply/saveDraft`（调 `RuntimeService.StartProcessInstanceByKey(..., WithDraft())` 暂存草稿，或更新已有草稿变量）
    - `POST /apply/submit`（校验表单必填项 → 新建或 `ActivateProcessInstance` 激活草稿正式发起，并写入 `hg_approval_biz_record`、`BizType = "approval_form"`）

---

### APV2-04：后端——收件箱工作台 + 全套中国式审批动作 + 审批统计 + 离岗代审 API

- **改动范围**：扩充 `task.go`、`instance.go`，新增 `stats.go`、`delegate.go` 及对应 `api/controller/service/router`。
- **核心接口（全部 `/tenant/approval/*`）**：
  - **个人收件箱与分桶统计（直接对接 `gflow-engine` 原生实例去重查询！）**：
    - `GET /task/inbox`（统一收件箱接口，参数 `tab=todo|done|my|cc` + `bucket` + `keyword` + `claimableOnly` + `overdueOnly`，内部调用 `GetTodoProcessInstanceList` / `GetDoneProcessInstanceList` / `GetMyApplicationsProcessInstanceList` / `GetCcProcessInstanceList` + `GetClaimableInstanceIDs` 批量标记待签收，并附带 `hg_approval_biz_record` 摘要/标题/表单关键字段）
    - `GET /task/buckets`（调用 `CountMyApplicationsByBuckets`、`CountDoneByBuckets` 与 `GetApprovalStatistics` 返回各视图状态桶计数）
    - `GET /instance/detail` **升级**：整合 `RuntimeService.GetProcessInstanceDetail(ctx, actor, instanceId)`，一步返回：
      - 完整 `executions`（含改派/转办/委派/加签/代审/收回轨迹与 `subExecutions`）、`upcoming`（后续待审预测）、`actionPermissions`（由引擎权威计算当前用户可点按钮集合！）、`returnableNodes`（可回退的已办节点列表）、`currentUserActivityTask`（含 `taskId` 与 `formPermissions`）、`formSchemaJson` + `variables`（表单只读回显）+ `comments`（任务评论列表）+ 离岗代审来源提示！
  - **全套审批动作（全部做租户成员校验 + 引擎权限校验）**：
    - `POST /task/claim`（`TaskService.Claim` 签收候选任务）
    - `POST /task/unclaim`（`TaskService.Unclaim` 取消签收放回候选池）
    - `POST /task/approve` / `POST /task/reject`（保留对旧调用兼容；支持批量 `POST /task/batchApprove`、`POST /task/batchReject`）
    - `POST /task/transfer`（转办）
    - `POST /task/delegate`（委派给同租户成员，审完自动归还 `Owner`）& `POST /task/resolve`（委派归还）
    - `POST /task/return`（回退到 `returnableNodes` 中的任意已办节点）
    - `POST /task/addSign`（加签，校验全部 `userIds` 归属本租户且启用）& `POST /task/reduceSign`（减签）
    - `POST /instance/recall`（收回自己最近投出的审批，支持终态窗口期内收回）
    - `POST /instance/urge`（催办：校验 `actionPermissions.urge` + 同实例 10 分钟限流，写入 `hg_approval_urge_log` 与站内通知）
    - `GET /task/comments` & `POST /task/comment`（`GetTaskComments` / `AddTaskComment` 实时沟通评论）
  - **审批统计（`/stats/*`）**：
    - `GET /stats/overview`（按 `range=today|week|month|quarter|year|custom` + `startDate`/`endDate` 调用 `TaskService.GetApprovalStatisticsDetail`，返回 KPI 卡、每日趋势 `trendData`、类型分布 `typeDistribution`、平均/最快/最慢耗时与超时数）
    - `GET /stats/export`（导出带 UTF-8 BOM 的 CSV 统计报告）
  - **离岗代审（`/delegate/*`）**：
    - `GET /delegate/list`、`POST /delegate/edit`（强制校验：代理人须同租户启用、不能选本人、同一时段仅一条生效、禁止串联代理即代理人同期不能再委托给他人；若勾选 `transferExisting` 则立即转交名下在途待办）、`POST /delegate/transferExisting`（补转存量）、`POST /delegate/finish`（提前结束）、`POST /delegate/delete`

---

### APV2-05：后端——流程监控与管理员干预 API（租户管理员专属）

- **改动范围**：新增 `api/admin/monitor/monitor.go`、`controller/admin/sys/monitor.go`、`logic/sys/monitor.go`，全部入口强制 `isTenantAdmin(ctx)` 校验（非租户管理员直接 403 拒绝）+ 严格限定当前 `tenantId`（绝不跨租户！）。
- **核心接口（`/tenant/approval/monitor/*`）**：
  - **流程实例监控**：
    - `GET /monitor/backlog`（调用 `TaskService.GetBacklogByProcess` 返回本租户各流程待办积压 Top10）
    - `GET /monitor/instances`（调用 `RuntimeService.GetProcessInstanceUnionList` 合并运行+历史全量检索，支持按实例 ID/名称/流程/状态过滤）
    - `POST /monitor/instance/suspend`（`SuspendProcessInstance` 挂起）
    - `POST /monitor/instance/activate`（`ActivateProcessInstance` 恢复）
    - `POST /monitor/instance/terminate`（`TerminateProcessInstance` 强制终止，必填原因）
    - `POST /monitor/instance/delete`（`DeleteProcessInstance` 删除测试/误发实例，必填原因）
    - `GET /monitor/instance/variables` & `POST /monitor/instance/variables`（`GetProcessInstanceVariables` / `SetProcessInstanceVariables` 查看与修订流程变量）
    - `GET /monitor/instance/stuck` & `POST /monitor/instance/redrive`（`GetStuckProcessInstances` / `ReDriveProcessInstance` 卡单检测与重驱）
  - **任务监控与干预**：
    - `GET /monitor/tasks`（支持 `tab=all|overdue|unassigned`，调用 `TaskService.GetTaskList` / `GetOverdueTasks`）
    - `POST /monitor/task/reassign`（`TaskService.Reassign` 强制重分配，校验目标成员归属本租户）
    - `POST /monitor/task/assign`（`TaskService.SetAssignee` 直接指派「挂起待指派」任务）
    - `POST /monitor/task/proxyAudit`（`TaskService.ProxyAudit` 管理员代审通过/驳回，必填理由）

---

### APV2-06：前端——发起申请 + 收件箱式审批工作台 + 审批统计 + 离岗代审

- **改动范围**：
  - 扩充 `web/src/api/addons/approval/index.ts`（统一 `http.request`，零裸 axios）
  - 新增 `web/src/views/addons/approval/apply/{index.vue,ApplyDrawer.vue}`（发起申请平铺模板卡片页 + 右侧填写抽屉，内置动态表单渲染器、实时条件分支流程预览、「暂存草稿」「提交申请」）
  - 升级 `web/src/views/addons/approval/task/{index.vue,ApprovalDetailPane.vue,ActionDrawers.vue,model.ts}`：
    - **收件箱双栏布局**（对齐 GFlow 手册图 15-1 / 16-1，**零 `n-layout-page-header`**）：
      - 顶部视图切换：「待我审批」「我的申请」「已审批」「抄送给我」（带实时角标计数）；
      - 左侧栏（固定 360px 响应式）：状态桶胶囊筛选（含「待签收」「超48h滞留」）、搜索框、全选 + 「批量通过」「批量拒绝」、紧凑卡片列表（标题、状态 Tag、摘要/金额、发起人、当前节点、相对时间），支持键盘 **`↑`/`↓`** 快速切换选中项；
      - 右侧详情面板：单据头（标题、状态、编号、来源标识如「CMS 文章 / 独立表单 / 离岗代审提示条」、**打印按钮 `print-js`**、业务单据跳转按钮）+ 双 Tab（「审批信息」表单只读回显 / 「审批流程」完整时间线含 `<UserAvatar />` 与加签/转办/委派/代审/收回轨迹 + 后续待审节点预览 `upcoming` + 评论区）；
      - 底部固定操作条：**完全由后端 `detail.actionPermissions` 驱动显隐** —— 签收 / 取消签收 / 通过 / 拒绝（右侧抽屉含审批常用语快选）/ 收回 / 撤回 / 催办 / 评论 / 「更多」下拉（转办 / 委派 / 回退指定节点 / 加签 / 减签，每项均用右侧 `<n-drawer>` 完成交互）；
      - 完整保留 URL query `?instanceId=xxx` 自动定位打开对应审批单（兼容 CMS 一键跳转！）。
  - 新增 `web/src/views/addons/approval/stats/index.vue`（对齐 GFlow 手册图 24-1）：时间窗分段切换 + 4 项核心 KPI 卡片 + **ECharts** 趋势折线图与类型分布柱/饼图 + 效率指标（平均/最快/最慢耗时、超时数）+ 导出 CSV 报告。
  - 新增 `web/src/views/addons/approval/delegate/{index.vue,edit.vue,model.ts}`：`BasicForm` + `BasicTable` + `TableAction`（`key` + `select`）+ 右侧 `<n-drawer>` 规则配置。

---

### APV2-07：前端——动态表单设计器 + 树形流程设计器四步向导 + 流程监控台

- **改动范围**：
  - 新增 `web/src/views/addons/approval/form/{index.vue,designer.vue,FormRenderer.vue,model.ts}`：
    - 列表页严格 `BasicForm` + `BasicTable` + `TableAction`（`key` + `select`）；
    - 三栏动态表单设计器（右侧宽抽屉 `adaModalWidth(1200)` 或全屏抽屉）：左字段库（单行文本、多行文本、数字/金额、下拉选择、单选、多选、日期、开关、附件 `FileChooser`、成员选择）+ 中画布（`vuedraggable` 拖拽排序与所见即所得）+ 右属性面板（标题、字段名/流程变量名、必填、占位、静态选项或绑定系统字典编码、实时预览）；
    - 公共 `<FormRenderer />` 组件复用于「发起申请填写」「审批详情只读回显（遵从节点 `formPermissions` 的 `r`/`w`/`h`！）」「表单设计器预览」。
  - 升级 `web/src/views/addons/approval/flow/{index.vue,wizard.vue,TreeCanvas.vue,NodeConfigDrawer.vue,VersionsDrawer.vue,model.ts}`：
    - 列表页严格 `BasicForm` + `BasicTable` + `TableAction`（`key` + `select`：设计、停用/启用、复制、版本历史、导出 JSON、删除）+ 工具条「添加流程」「导入 JSON」；
    - **四步向导抽屉**（对齐 GFlow 手册图 31-1 / 32-1 / 33-1）：
      1. **基础设置**：名称、`flowKey`、分类、图标选择器、描述、状态；
      2. **表单设置**：选择已有表单模板 / 内嵌拖拽设计 / 外部业务免表单模式（如 CMS 专用流程）；
      3. **树形流程设计器（`TreeCanvas.vue`）**：垂直树形画布，`发起人` → ➕ 按钮（插入 **审批节点 / 抄送节点 / 条件分支**）→ 清晰连线与卡片摘要；点击任意节点滑出右侧 `NodeConfigDrawer.vue`（三 Tab：审批人设置全 7 种 + 5 种审批方式含票签阈值 + 自审/空审批人/驳回/超时策略；操作权限勾选转办/委派/回退/加签/减签/催办；表单字段读写/隐藏权限）；
      4. **高级设置**：发起人范围（`starterScope`）+ 流程级开关（允许审批人收回 + 终态收回天数 1～365、允许管理员代审、允许发起人撤回/催办/挂起/终止）；顶部支持「查看 JSON DSL（`vue3-json-viewer`）」「保存草稿」「发布上线」。
  - 新增 `web/src/views/addons/approval/monitor/{index.vue,VariableDrawer.vue,ProxyAuditDrawer.vue,model.ts}`：
    - 双 Tab（流程实例 / 任务监控），均采用 `BasicForm` + `BasicTable` + `TableAction`（`key` + `select`）；
    - 流程实例 Tab 顶部展示「待办积压条」（点击徽标按流程筛选）+ 行操作：详情、变量修订、挂起/恢复、强制终止、卡单重驱、删除；
    - 任务监控 Tab 支持切换「全部任务 / 超时任务 / 待指派」，行操作：查看详情、重分配、直接指派、管理员代审。

---

### APV2-08：V2 全链路集成测试 + CMS 回归 + 全量门禁验真

- **新增测试**：
  - `server/addons/approval/logic/sys/approval_v2_test.go`（真验证库 + 真 `gflow-engine`，零 mock 跳过），覆盖 12 项核心场景：
    1. **V2-01 条件分支路由**：费用报销 `<1000` 与 `>=1000` 分别命中不同分支链路 + `Apply.Preview` 预测一致；
    2. **V2-02 抄送节点**：`ccTask` 执行后抄送人可在 `Cc` 收件箱查到该单；
    3. **V2-03 签收与取消签收**：角色候选任务 `Claim` 后其他人不可处理，`Unclaim` 后重新回到候选池；
    4. **V2-04 委派与归还**：A 委派给 B → B 同意后任务自动归还 A → A 同意后流程推进；
    5. **V2-05 回退任意已办节点**：双级审批到终审时 `Return` 回退至初审 → 初审重新生成待办；
    6. **V2-06 加签与减签**：A 加签 B → B 未审批前 A 审批被引擎拦截 → 减签或 B 审批后 A 通过；
    7. **V2-07 收回审批（含终态 7 天收回）**：A 审批通过后下一节点未办时 `Recall` 收回重审；单据办结后末节点在窗口期内 `Recall` 重开且台账恢复 `active`；
    8. **V2-08 离岗代审**：配置代审规则（含禁本人、禁串联校验）→ 新发起任务自动转给代理人 → 手动补转存量生效；
    9. **V2-09 发起申请草稿与激活**：`SaveDraft` 生成 `draft` 实例不产待办 → `Submit` 激活进入审批；
    10. **V2-10 审批统计与积压**：`Stats.Overview` 与 `Monitor.Backlog` 返回真实聚合数据；
    11. **V2-11 租户管理员监控干预与越权防护**：普通成员调 `/monitor/*` 全部 403；租户管理员挂起/恢复/改变量/重分配/代审全部生效且不跨租户；
    12. **V2-12 向下兼容 CMS 协同**：`TestCmsApprovalCollab`（S1～S11）与 `TestApprovalRoleCandidateAndCountersign` 100% PASS。
  - 前端纯单测 `web/tests/approval-v2-tree.test.ts`（覆盖树形流程节点增删/条件分支构建/前端表单权限过滤/`actionPermissions` 按钮可见态矩阵，并纳入 `web/package.json` `test:unit`）。
- **最终门禁**（留证写入 `docs/biz-goals/evidence/gov2/2026-12-17_APV2-08.log`）：
  - `bash scripts/verify.sh --full --json` **8/8 PASS**（含 `arch-doctor` 9/9、`frontend-typecheck` 覆盖全部 `addons/**`、`frontend-unit-test`、`tenant-regression --fresh` 含 `ICON01`～`ICON06` 与全部 V2+CMS 回归、0 FAIL / 0 SKIP）。

---

## 3. DoD 总验收清单

- [x] 零新增 Go / npm 依赖，零改动 `p1`～`p29`、`biz_approval_001` 与 `server/internal/library/`
- [x] `biz_approval_002_v2_{pgsql,mysql}.sql` 双端成对幂等且已同步 `hotgo-pg.sql`，7 个菜单图标全部符合 `@vicons/antd` 且零重复
- [x] 发起申请（模板卡片 + 动态表单 + 分支预览 + 暂存草稿）与收件箱式工作台（4 视角 + 批量审批 + 键盘切换 + 全部中国式动作 + 打印）完整可用
- [x] 树形流程设计器四步向导（审批/抄送/条件分支 + 7 种审批人 + 5 种审批方式 + 高级动作开关 + 版本历史/导入导出）与拖拽表单设计器完整可用
- [x] 审批统计 ECharts 看板、离岗代审、流程/任务监控台（含管理员代审/改派/变量修订/卡单重驱）完整可用且严格多租户隔离
- [x] 全前端页面零 `n-layout-page-header`、零 `<n-modal>` 表单、零内联 `style`、所有 `TableAction` 下拉均带 `key` + `select`
- [x] `approval_v2_test.go` 12 场景 + `cms_approval_collab_test.go` S1～S11 + `approval-v2-tree.test.ts` + `verify.sh --full --json` **8/8 PASS**
- [x] 每卡证据日志归档至 `docs/biz-goals/evidence/gov2/`，未执行 `git commit` / `git push`
