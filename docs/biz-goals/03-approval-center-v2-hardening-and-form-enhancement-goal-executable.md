# FireGo 审批中心 2.1（闭环加固、追溯与表单增强）可执行 Goal（BIZ-GOV3）

- **Goal ID**：`FG-BIZ-GOV3-2026Q4`
- **参考蓝本**：`docs/GFlow/GFlow-User-Manual.md`（p09–p19、p28、p33–p37、p42–p45）× `github.com/rulego/gflow-engine@v1.4.1` 真实 API × FireGo 多租户双面底座
- **目标定位（假开关清零 + 政务/企业刚需补强，不做过度膨胀）**：
  - **第一优先级（假开关清零与全链路闭环）**：把已暴露在设计器但尚未打通的 `uploadAttachment`（审批意见附件）与 `timeout`（超时提醒/自动通过/自动驳回）100% 闭环；补齐「待审/通过/驳回/转办/超时」全生命周期结构化站内通知；实现按表单 Schema 自动生成审批卡片动态摘要；补齐监控台改派/指派必填原因与空审批人兜底留痕条；
  - **第二优先级（追溯体验与高频表单组件）**：补齐单据退回/驳回重填的历史表单快照与字段修改前后 Diff；升级发起页条件分支页签切换预览；补齐表单字段名防呆校验、表单列表快捷预览、「明细子表（含合计行）」、「部门选择器」，以及符合 FireGo 零耦合与多租户安全红线的**受控数据源注册中心（`RegisterFormDataSource`）**；
  - **明确不在本 Goal 范围内（留待后续独立 Goal）**：单流程「表单数据统计 MVP」（留作 `BIZ-GOV4`）、“存为组合”模板库、通用 BI 透视平台、浏览器直连任意外部 URL 数据源、IM 三平台 / SSO / AI 智能体 / 自动化规则链画布。

---

## 0. 硬约束与红线（执行前必读）

1. **先读规范与实时基线**：
   - 必读 `AGENTS.md` 及 5 份 `.agents/skills/firego-*/SKILL.md`；
   - 开工前执行：`cd server && go run main.go inspect --json`、`cd server && go run main.go doctor --json`。
2. **零新增第三方依赖**：
   - 后端禁止新增任何 Go 依赖（仅使用现有 GoFrame v2 与 `github.com/rulego/gflow-engine@v1.4.1`）；
   - 前端禁止新增任何 npm 依赖（附件上传直接复用 `@/components/FileChooser/index.vue`）。
3. **架构隔离与多租户安全铁律（`ARCH-01` ～ `ARCH-08`）**：
   - 插件间严禁互相 import（`ARCH-02`）；`internal/` 非测试代码严禁 import `addons/`；
   - 全部审批 HTTP 接口挂在 `/tenant/approval/*`，严禁进入 `/platform`（`ARCH-08`）；所有 Service 入口首行调用 `requireApprovalModule(ctx)` + `requireTenantIdentity(ctx)`；
   - 插件定时任务（`server/addons/approval/crons/`）执行入口**首行必须熔断**（`ARCH-04`）：
     `if !addons.IsModuleEnabled(ctx, global.GetSkeleton().Name) { return nil }`；
   - **禁止修改 `server/internal/library/`**，**禁止修改 `p1`～`p29` 与已发布的 `biz_approval_001`～`biz_approval_003`** —— 本次所有表与权限增量统一落入 **`biz_approval_004_hardening_{pgsql,mysql}.sql`** 并同步追加至 `server/storage/data/hotgo-pg.sql` 末尾！
   - **菜单 `permissions` 字段 512 字符红线**：`hg_admin_menu.permissions` 为 `VARCHAR(512)`，`approval_task` 目前已接近上限（约 509 字符）；**严禁向 `approval_task.permissions` 继续追加路由**！本次新增接口权限按归属分散追加到 `approval_apply`（发起/重提相关）与 `approval_form`（受控数据源相关），并在迁移前后核对每条菜单 `LENGTH(permissions) <= 512`。
4. **保护已有改动与前端规范（`ARCH-06` + Naive UI 防坑）**：
   - 严禁覆盖或回退表单设计器已有的 **12 栅格宽度（`colSpan`: 100%/1/2/1/3/1/4）** 功能与对应单测（`FormDesignerCore.vue`、`FormRenderer.vue`、`policy.ts`、`approval-v2-tree.test.ts`）；
   - 严禁使用 `n-layout-page-header`、严禁裸 `axios`、严禁内联 `style`、严禁调用不存在的 `dict.getOptions()`（必须用 `dict.getOption()` / `dict.getOptionUnRef()`）；
   - 全部新增/编辑/预览/动作抽屉统一使用 `<n-drawer :width="adaModalWidth(...)">` + `<n-drawer-content closable>`；`TableAction` 的 `dropDownActions` 每项必须带 `key` 且绑定 `select` 回调。
5. **防 API 幻觉与执行纪律**：
   - 调用 `gflow-engine@v1.4.1` 任何方法前以本地源码为准（已核实 `TaskServiceImpl.ScanOverdueTasks(ctx, limit)` 位于 `service/task_service_extensions.go`，`TaskService.SetDueDate` / `ProxyAudit` / `AddTaskComment` 位于 `service/task_service.go`）；
   - **禁止执行 `git commit` / `git push`**；每卡实测输出写入 `docs/biz-goals/evidence/gov3/2026-12-17_<TASK-ID>.log`，零 `SKIP`、零未勾选项。

---

## 1. 任务卡（APV3-01 ～ APV3-07）

### APV3-01：双端幂等迁移 `biz_approval_004` 与权限增量

- **改动范围**：
  - 新增双端幂等迁移（PG 放入 `biz` schema 并末尾恢复 `SET search_path TO public, biz`；MySQL 保留字使用反引号）：
    - `server/storage/data/migrate/biz_approval_004_hardening_pgsql.sql`
    - `server/storage/data/migrate/biz_approval_004_hardening_mysql.sql`
    - 同步追加至 `server/storage/data/hotgo-pg.sql` 末尾
- **数据库结构设计（均须含 `tenant_id BIGINT NOT NULL` 与租户前缀索引）**：
  1. `hg_approval_task_attachment`（审批意见附件表，不改动引擎内部表 `wf_task_comment`）：
     - `id`、`tenant_id`、`instance_id VARCHAR(64)`、`task_id VARCHAR(64)`、`node_id VARCHAR(64)`、`node_name VARCHAR(128)`、`action VARCHAR(32)`（`approve`/`reject`/`transfer`/`delegate`/`rollback`）、`uploader_id BIGINT`、`uploader_name VARCHAR(64)`、`file_name VARCHAR(255)`、`file_url VARCHAR(512)`、`file_size BIGINT NOT NULL DEFAULT 0`、`mime_type VARCHAR(128) NOT NULL DEFAULT ''`、`created_at`
     - 索引：`idx_hg_approval_task_att_inst (tenant_id, instance_id, created_at)`、`idx_hg_approval_task_att_task (tenant_id, task_id)`
  2. `hg_approval_form_snapshot`（单据表单历史快照与字段修改 Diff 表）：
     - `id`、`tenant_id`、`instance_id VARCHAR(64)`、`version_no INT NOT NULL DEFAULT 1`、`submit_type VARCHAR(32) NOT NULL DEFAULT 'initial'`（`initial`/`draft_activate`/`resubmit`）、`submitter_id BIGINT`、`submitter_name VARCHAR(64)`、`form_schema_json TEXT NOT NULL`、`form_data_json TEXT NOT NULL`、`diff_json TEXT NOT NULL`、`comment VARCHAR(500) NOT NULL DEFAULT ''`、`created_at`
     - 唯一索引：`uk_hg_approval_form_snap_ver (tenant_id, instance_id, version_no)`
  3. `hg_approval_timeout_log`（任务超时处理幂等与防刷记录表）：
     - `id`、`tenant_id`、`instance_id VARCHAR(64)`、`task_id VARCHAR(64)`、`node_id VARCHAR(64)`、`action VARCHAR(32)`（`remind`/`autoPass`/`autoReject`）、`status VARCHAR(20) NOT NULL DEFAULT 'success'`、`detail VARCHAR(500) NOT NULL DEFAULT ''`、`triggered_at`
     - 索引：`idx_hg_approval_timeout_task_act (tenant_id, task_id, action, triggered_at)`
  4. **菜单权限增量（严守 `<= 512` 字符上限）**：
     - `approval_apply.permissions` 幂等追加 `/approval/apply/resubmit,/approval/form/dataSourceQuery`；
     - `approval_form.permissions` 幂等追加 `/approval/form/dataSources,/approval/form/dataSourceQuery`；
     - `approval_flow.permissions` 幂等追加 `/approval/form/dataSources,/approval/form/dataSourceQuery`（流程向导步骤 2 复用表单设计器）；
     - 严禁向 `approval_task.permissions` 追加超长字符串（`approval_task` 所需详情/审批接口复用现有权限，重提权限由 `approval_apply` 承载，发起人天然同时拥有 `approval_apply` 与 `approval_task`）。
- **验收**：`bash scripts/test-tenant.sh --fresh` 迁移与 `CHAR_LENGTH(permissions) <= 512` 校验全部 PASS。

---

### APV3-02：`uploadAttachment` 意见附件全链路闭环 + 监控台原因必填 & 兜底留痕条

- **改动范围**：
  - 后端：`server/addons/approval/api/admin/task/`、`server/addons/approval/model/input/sysin/`、`server/addons/approval/logic/sys/task.go`、`task_v2.go`、`instance.go`、`monitor.go`
  - 前端：`web/src/api/addons/approval/index.ts`、`web/src/views/addons/approval/task/ActionDrawers.vue`、`ApprovalDetailPane.vue`、`index.vue`、`web/src/views/addons/approval/monitor/index.vue`
- **实现要求**：
  1. **意见附件后端闭环（含权限防绕过）**：
     - 审批动作入参（`Approve`/`Reject`/`Transfer`/`Delegate`/`Rollback`）新增可选字段 `Attachments []TaskAttachmentInp`（`fileName`, `fileUrl`, `fileSize`, `mimeType`）；单次最多 10 个附件，校验 `fileUrl` 仅允许本站相对路径或合法 `http(s)://`（禁止 `javascript:`/`data:` 等危险协议）；
     - **服务端强校验**：加载该流程当前节点的 `actionPermissions.uploadAttachment`；若 `uploadAttachment == false` 且入参 `len(Attachments) > 0`，直接返回业务错误“当前节点未开启审批意见附件上传”，防止绕过前端提交；
     - 动作执行成功后通过 `handler.Model` + `hook.SaveTenant` 写入 `hg_approval_task_attachment`；
     - `SysInstance.Detail` 按 `tenant_id + instance_id` 查询附件并聚合挂载到时间线 `Timeline[i].Attachments`（按 `task_id` 匹配，同时返回顶层 `attachments` 列表以兼容历史归档节点）。
  2. **意见附件前端闭环**：
     - `ActionDrawers.vue` 接收当前节点 `allowUploadAttachment` 属性：开启时在意见输入框下方展示附件上传区（直接复用 `<FileChooser />`），支持上传、删除与数量限制提示；关闭时不展示；
     - `ApprovalDetailPane.vue` 时间线每条审批记录下方展示凭证附件列表（文件名 + 大小芯片），点击可新窗口安全预览/下载。
  3. **监控台操作必填原因 & 空审批人兜底留痕条**：
     - `monitor.go` 的 `Reassign` 与 `Assign` 接口增加 `reason := strings.TrimSpace(in.Reason)` 非空强校验（与 `Terminate`/`Delete`/`ProxyAudit` 保持一致），前端 `monitor/index.vue` 改派/指派抽屉将「操作原因」设为必填并在“直接指派”抽屉顶部增加提示：“指派后任务直接进入办理中，无需先认领”；
     - 当审批人为空按 `tenant_admin` 策略自动兜底转交租户管理员时，记录原审批人配置（如 `role:finance`、`dept:12`）并在 `SysInstance.Detail` 返回 `fallbackNotice` 字段；`ApprovalDetailPane.vue` 顶部与 `delegateSource` 横幅并列展示清晰告警条（例如：“原审批人配置（角色：财务）解析为空，已自动兜底转交租户管理员处理”）。
- **验收**：`uploadAttachment=false` 传附件被后端 4xx/业务码拦截；`uploadAttachment=true` 提交后在详情时间线完整回显；监控改派/指派空原因被拒。

---

### APV3-03：`timeout` 超时策略定时巡检真闭环 + 全生命周期结构化通知

- **改动范围**：
  - 后端新增：`server/addons/approval/crons/overdue.go`、`server/addons/approval/crons/init.go`（或在插件 `main.go` 注册定时任务）
  - 后端修改：`server/addons/approval/engine/listener.go`、`server/addons/approval/engine/dsl.go`、`server/addons/approval/logic/sys/instance.go`、`delegate.go`、`task.go`、`task_v2.go`
- **实现要求**：
  1. **超时定时巡检闭环（绝不空转）**：
     - 核查 `dsl.go` 生成的节点 `timeout` 配置是否在 `gflow-engine` 创建 `wf_task` 时正确写入 `due_date`；若 `userTask` 未自动写入 `due_date`，在 `TaskEventListener` 捕获任务创建事件时按节点 `timeout.dueInMinutes` 调 `e.WF.GetTaskService().SetDueDate(...)` 兜底补齐，保证每条带超时配置的任务必有准确 `due_date`；
     - 新增 `server/addons/approval/crons/overdue.go` 并注册每分钟巡检任务（`0 */1 * * * *`），入口**首行必须熔断** `if !addons.IsModuleEnabled(ctx, global.GetSkeleton().Name) { return nil }`；
     - 巡检核心逻辑封装为可导出函数 `RunOverdueSweep(ctx context.Context) (processed int, err error)`，通过 `gflow-engine` 原生 `ScanOverdueTasks(ctx, 200)` 获取已逾期任务（严禁裸查 `wf_task`）：
       - 按任务的 `TenantID` + `ProcessDefinitionKey` + `NodeID` 解析该节点 `timeout.action`；
       - `remind`：查询 `hg_approval_timeout_log` 检查最近 60 分钟内是否已对该 `task_id` 发过 `remind`（防每分钟刷屏），未发则写入结构化逾期提醒通知给当前办理人并落日志；
       - `autoPass` / `autoReject`：检查 `hg_approval_timeout_log` 该 `task_id` 是否已执行过终态动作（幂等防重），未执行则构造该租户系统管理员 Actor（`WorkflowAdmin: true`）调用 `e.WF.GetTaskService().ProxyAudit(sysCtx, adminActor, task.ID, action == "autoPass", "[超时自动处理] 任务已超过规定时限")` 并落日志。
  2. **全生命周期结构化通知模板**：
     - 在 `server/addons/approval/engine/listener.go` 统一提供 `BuildStructuredNotice(kind, bizTitle, nodeName, actorName, comment, instanceId string) (title, content, remark string)`：
       - `todo`（待审批到达）：标题 `待您审批：『{bizTitle}』— {nodeName}`
       - `approved`（流程终态通过）：标题 `审批已通过：『{bizTitle}』`，通知发起人
       - `rejected`（流程终态驳回）：标题 `审批已驳回：『{bizTitle}』`，正文摘录驳回节点与审批意见，通知发起人
       - `transfer` / `delegate`（转办/委派）：标题 `收到转办/委派审批：『{bizTitle}』— {nodeName}`，通知新办理人
       - `cc`（抄送）、`urge`（催办）、`timeout_remind`（超时提醒）：统一标题规范与意见摘录
     - 统一在 `content` 末尾附带可读路径或链接标记，并在 `remark` 存入结构化元数据 JSON（如 `{"kind":"approved","instanceId":"...","jumpPath":"/approval/task?instanceId=..."}`），便于现有消息中心展示与后续一键直达。
- **验收**：单测中创建一个配置 `timeout` 的任务，使用 `SetDueDate` 设为过去时间后调用 `RunOverdueSweep(ctx)`，验证 `remind` 写通知且二次调用不重复刷屏、`autoPass`/`autoReject` 自动推进流程；验证待审/通过/驳回均产出结构化站内通知。

---

### APV3-04：审批卡片动态摘要 + 单据历史表单快照与 Diff（退回重填追溯）

- **改动范围**：
  - 后端：`server/addons/approval/api/admin/apply/`、`server/addons/approval/model/input/sysin/`、`server/addons/approval/logic/sys/apply.go`、`instance.go`、`server/addons/approval/router/admin.go`
  - 前端：`web/src/api/addons/approval/index.ts`、`web/src/views/addons/approval/task/ApprovalDetailPane.vue`、`web/src/views/addons/approval/apply/ApplyDrawer.vue`
- **实现要求**：
  1. **审批卡片动态摘要自动生成**：
     - 在 `apply.go` 实现 `buildAutoSummary(schema []FormFieldMeta, vars map[string]interface{}) string`：
       - 若调用方已显式传入非空 `vars["summary"]`，保留原值（兼容外部业务插件自定义摘要）；
       - 否则按表单 Schema 顺序：提取第一个有效金额/数字字段（`money`/`number`，金额自动带 `¥` 前缀并格式化两位小数）+ 第一个有效短文本/下拉/单选字段（下拉/单选优先翻译为选项 `label`），用 ` · ` 拼接（例如 `¥860.00 · 差旅费 · 客户现场联调`），截断至 120 字符；
       - 在 `Apply.Submit`、草稿激活、以及 `Apply.Resubmit` 中统一写入 `hg_approval_biz_record.summary`。
  2. **表单历史快照与字段修改 Diff（含退回重填重提闭环）**：
     - 在 `apply.go` 新增 `Resubmit(ctx, in)` 接口（路由 `POST /tenant/approval/apply/resubmit`）：
       - 校验当前用户必须是原单据发起人（同租户）、单据处于被驳回/退回可重提状态、且流程高级设置 `actionPermissions.resubmit == true`；
       - 校验新表单必填项后，若是退回发起人待办节点则更新实例变量并推进任务，若是已驳回终态单据则基于原流程发起重提实例或回填关联（与 `gflow-engine` 的 `rejectStrategy=toStarter` 和 `terminate` 两种场景分别清晰兼容，并保留原单据快照链关联）；
     - 封装 `recordFormSnapshot(ctx, tenantId, instanceId, submitType, schemaJSON, vars, comment)`：
       - 自动递增 `version_no`；当 `version_no > 1` 时读取上一版 `form_data_json`，按表单 Schema 逐字段比对生成 `diff_json`（`[{field, label, before, after, beforeLabel, afterLabel}]`，排除内部系统字段 `bizType`/`bizTitle`/`flowName`/`summary` 等，仅保留实际变化项）；
       - `Apply.Submit`、草稿激活、`Apply.Resubmit` 均落库快照。
     - `SysInstance.Detail` 返回 `formSnapshots`（按 `version_no` 倒序）与 `canResubmit` 布尔标识；
     - `ApprovalDetailPane.vue`：
       - 当 `formSnapshots.length > 1` 时，在表单区域下方展示「表单修改历史（共 N 版）」可折叠 Diff 卡片，逐版显示提交时间、提交人、变更字段的「修改前（删除线灰标） → 修改后（绿色高亮）」；
       - 当 `canResubmit == true` 时，操作栏显示「修改并重新提交」按钮，点击拉起右侧抽屉预填上一版表单数据，修改后调用 `Resubmit` 提交并刷新详情与 Diff 历史。
- **验收**：提交报销单（金额 800、事由“初版”）→ 卡片自动生成 `¥800.00 · ...` 摘要 → 驳回/退回发起人 → 修改金额为 1200、事由“二版”后重提 → `Detail` 返回 2 版快照且 Diff 准确标出 `amount: 800 → 1200` 与 `reason: 初版 → 二版`。

---

### APV3-05：发起页条件分支页签切换预览 + 字段名规范防呆与表单快捷预览

- **改动范围**：
  - 后端：`server/addons/approval/engine/dsl.go`、`server/addons/approval/logic/sys/apply.go`、`server/addons/approval/model/input/sysin/`
  - 前端：`web/src/views/addons/approval/apply/ApplyDrawer.vue`、`web/src/views/addons/approval/form/FormDesignerCore.vue`、`web/src/views/addons/approval/form/index.vue`、`web/src/views/addons/approval/policy.ts`
- **实现要求**：
  1. **发起页条件分支切换预览**：
     - 扩展 `Apply.Preview` 响应体：在保留原有 `nodes`（当前命中的完整链路，100% 向下兼容）基础上，新增 `branches []PreviewBranchItem`（`key`, `name`, `expression`, `isDefault`, `matched`, `nodes`）；当流程包含条件分支网关时，计算每条分支对应的节点与审批人解析结果，并标注哪一条命中当前填写的表单值；
     - `ApplyDrawer.vue` 右侧/下方「审批流程实时预览」区域：当 `branches.length > 1` 时渲染紧凑分支页签条（默认选中 `matched=true` 分支并显示绿色「当前命中」徽标），允许发起人点击切换查看各分支的条件表达式与审批人链路，并明确标示「当前预览分支（未命中）」避免混淆。
  2. **字段名规范前端防呆**：
     - 在 `policy.ts` 新增纯函数 `validateFieldName(name, allFields, currentIndex)`：校验必填、正则 `^[a-z][a-z0-9_]{0,47}$`、不与系统保留键（`bizType`/`bizTitle`/`flowName`/`summary`）冲突、同表单唯一；
     - `FormDesignerCore.vue` 属性面板「字段标识（name）」实时显示规范提示与错误态，保存/应用前执行全量字段校验，不合法时精准定位并选中出错字段，阻断保存（**完整保留现有 `colSpan` 12 栅格宽度选择与样式**）。
  3. **表单列表快捷预览**：
     - `web/src/views/addons/approval/form/index.vue` 操作列新增「预览」按钮，点击直接打开右侧 `<n-drawer>` 用 `<FormRenderer mode="preview" />` 渲染试填，无需进入设计器。
- **验收**：对预置「费用报销申请」（含 `< 1000` / `>= 1000` 两个分支）发起预览，页签同时列出两个分支且修改金额时命中徽标实时切换；非法字段名（如中文、`123abc`、重复 key）在设计器保存前被阻断。

---

### APV3-06：表单高价值字段（「明细子表含合计」+「部门选择器」）与受控数据源注册中心

- **改动范围**：
  - 主模块桥接（遵循零耦合扩展规范，不改 `internal/library/`）：
    - `server/internal/model/input/sysin/approval_bridge.go`（追加 `FormDataSourceMeta`、`FormDataSourceOption`、`FormDataSourceQueryInp`）
    - `server/internal/service/sys.go`（追加 `RegisterFormDataSource`、`ListFormDataSources`、`QueryFormDataSource`）
  - 审批插件后端：
    - `server/addons/approval/logic/sys/datasource.go`（新增：内置注册 `tenant_depts` 本租户部门树、`tenant_members` 本租户在职成员两个受控数据源，均强制当前租户隔离）
    - `server/addons/approval/api/admin/form/`、`controller/admin/form.go`、`router/admin.go`（新增 `GET /tenant/approval/form/dataSources` 与 `POST /tenant/approval/form/dataSourceQuery`）
  - 前端：`web/src/api/addons/approval/index.ts`、`web/src/views/addons/approval/policy.ts`、`web/src/views/addons/approval/form/FormDesignerCore.vue`、`FormRenderer.vue`、`model.ts`
- **实现要求**：
  1. **受控数据源注册中心（FireGo 安全方案，杜绝浏览器直连任意 URL 与 SSRF）**：
     - 任意业务插件可在 `init()` 调用 `isc.RegisterFormDataSource(meta, resolver)` 注册受控选项数据源（返回 `[]FormDataSourceOption{Label, Value, Children, Extra}`），`resolver(ctx, tenantId, keyword, params)` 强制接收服务端上下文提取的 `tenantId`（禁止客户端伪造）；
     - 审批插件默认注册 `tenant_depts`（本租户启用的部门树）与 `tenant_members`（本租户启用的成员列表，支持 `keyword` 模糊过滤，单次最多返回 100 条）；
     - 表单设计器中 `select` / `radio` / `checkbox` 数据源模式扩展为三选一：**静态选项 / 系统字典 / 受控数据源**（下拉选择已注册的 `dataSourceKey`），`FormRenderer.vue` 运行态自动按 `dataSourceKey` 请求 `/tenant/approval/form/dataSourceQuery` 并做好结果缓存与只读态 `value -> label` 翻译。
  2. **部门选择器字段（`type: 'dept'`）**：
     - 支持 `multiple`（单选/多选）、`required`、`colSpan`（12 栅格）；
     - 运行态使用 Naive UI `<n-tree-select>` 绑定 `tenant_depts` 本租户部门树；只读态自动将部门 ID 列表翻译为部门名称标签展示。
  3. **明细子表字段（`type: 'subtable'`）**：
     - 设计器支持配置子列（`columns`: 支持 `input` / `number` / `money` / `select` 四种常用子列，含列名、列 key、宽度、必填），并支持开启「显示合计行（`showSummary`）」与「自动回写顶层总计字段（`sumColumn` + `bindTotalField`，例如把明细行 `amount` 求和自动回写顶层 `total_amount`）」；
     - 运行态渲染可增删行的结构化子表（Naive UI 风格表格 + 「添加一行」按钮 + 底部合计行），当 `bindTotalField` 存在时自动同步顶层表单字段值，**无缝参与条件分支表达式（如 `msg.total_amount >= 1000`）与动态摘要计算**；
     - 只读态渲染整洁明细表与合计行，无任何输入控件泄露。
- **验收**：后端单测验证注册自定义数据源与跨租户隔离；前端单测与页面实测验证明细子表增删行合计回写顶层金额触发条件分支切换、部门选择器单/多选与只读回显、受控数据源下拉渲染。

---

### APV3-07：全量自动化回归测试 + Skill 同步 + 全门禁交付验证

- **后端回归测试**（追加至 `server/addons/approval/logic/sys/approval_v2_test.go` 或新建 `approval_v3_test.go`，以及 `server/internal/service/biz_approval_bridge_test.go`）：
  - `V3-01`：审批意见附件权限强拦截（`uploadAttachment=false` 拒绝、`true` 落库并在 `Detail` 时间线按 `task_id` 回显，危险 URL 协议拒绝）
  - `V3-02`：超时巡检 `RunOverdueSweep` 真闭环（`remind` 写结构化通知且 60 分钟内幂等不刷屏；`autoPass` / `autoReject` 自动推进流程并写 `hg_approval_timeout_log` 且二次执行幂等）
  - `V3-03`：全生命周期结构化通知校验（待审到达、终态通过、终态驳回均生成结构化 `hg_admin_notice` 且 `remark` 含 `jumpPath`）
  - `V3-04`：审批卡片动态摘要自动生成（未传 `summary` 时自动拼装金额+文本；显式传 `summary` 时保持原值）
  - `V3-05`：退回/驳回后表单快照与 Diff（首次提交 `v1`、重提 `v2`，`diff_json` 精准输出变更字段且忽略系统字段；跨租户读快照被隔离）
  - `V3-06`：发起页多条件分支预览（返回全部 `branches` 且按表单变量正确标记 `matched`）
  - `V3-07`：受控数据源注册中心（`RegisterFormDataSource` / `tenant_depts` / `tenant_members` 查询与严格租户隔离）
  - `V3-08`：监控台 `Reassign` / `Assign` 空原因被拒 + 空审批人转管理员返回 `fallbackNotice`
- **前端纯单测**（追加至 `web/tests/approval-v2-tree.test.ts`，保留全部原有与 `colSpan` 测试）：
  - `validateFieldName`（合法名、非法字符、保留键、重复名校验）
  - 明细子表合计计算函数（空行/小数精度/异常值归零）
  - 表单快照 Diff 展示格式化函数
- **规范与 Skill 同步**：
  - 在 `.agents/skills/firego-new-module/SKILL.md` 补充 `RegisterFormDataSource` 受控表单数据源注册用法；
  - 在 `.agents/skills/firego-frontend-naive/SKILL.md` 补充 `subtable` / `dept` 与受控数据源组件能力说明；
  - 确保 `AGENTS.md <= 290` 行且 `doctor --json` `DOC-01` PASS。
- **交付门禁（全绿，零跳过）**：
  1. `cd server && CGO_ENABLED=0 go test ./internal/service/... ./addons/approval/... ./addons/cms/... -count=1`
  2. `cd web && pnpm test:unit && pnpm typecheck`
  3. `bash scripts/verify.sh --full --json`（覆盖 `doctor` 9/9、Go build/vet、Web build/typecheck/unit、`test-tenant.sh --fresh` 含新迁移 `biz_approval_004` 与全量回归、`git diff --check`）

---

## 2. 交付验收清单（全勾选方可视为完成）

- [x] `APV3-01`：`biz_approval_004_hardening_{pgsql,mysql}.sql` + `hotgo-pg.sql` 同步，`--fresh` 通过，全部菜单 `permissions <= 512` 字符
- [x] `APV3-02`：`uploadAttachment` 意见附件前后端闭环 + 监控改派/指派原因必填 + 空审批人兜底留痕条
- [x] `APV3-03`：`timeout` 定时巡检（`crons/overdue.go` 首行熔断 + `ScanOverdueTasks`）真闭环 + 全生命周期结构化通知
- [x] `APV3-04`：审批卡片自动动态摘要 + 单据表单历史快照/Diff + 退回重提闭环
- [x] `APV3-05`：发起页条件分支页签切换预览 + 字段名防呆校验 + 表单列表快捷预览（保留 12 栅格能力）
- [x] `APV3-06`：受控数据源注册中心（`RegisterFormDataSource`）+ 部门选择器（`dept`）+ 明细子表含合计回写（`subtable`）
- [x] `APV3-07`：`V3-01`～`V3-08` 后端单测 + 前端单测 + Skill 同步 + `bash scripts/verify.sh --full --json` 全绿
