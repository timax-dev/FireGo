# FireGo 政务代表业务：CMS 内容发布 + GFlow 审批引擎多模块协同可执行 Goal（BIZ-GOV1）

- **Goal ID**：`FG-BIZ-GOV1-2026Q4`
- **定位**：首个**典型政务多模块协同业务样板**，落地两个完全独立、可单独运行期启停、可按套餐售卖的租户域业务插件：
  1. **审批中心模块（`addons/approval`）**：集成 Go 嵌入式审批流引擎 [`github.com/rulego/gflow-engine`](https://github.com/rulego/gflow-engine)，提供流程定义管理、审批工作台（待办/已办/我发起的/全部台账），并向主模块注册标准化的 **`IBizApproval` 对外审批协同契约**，供系统内任意其他业务模块零耦合调用；
  2. **政务 CMS 模块（`addons/cms`）**：提供政务栏目/菜单树管理、富文本文章管理、租户级网站配置与发布审批策略配置；文章发布时根据配置自动决定「直接发布」或「调用审批模块发起审批流」，审批结果通过回调自动驱动文章状态流转（发布 / 驳回 / 撤回），前端联动跳转审批中心。
- **重点验收目标**：**多模块松耦合协同（`ARCH-02` 零跨插件 import） + `gflow-engine` 真引擎流转 + 多租户严格隔离 + 运行期启停熔断 + 100% 遵循前端 UI 规范**。

---

## 0. 硬约束、架构边界与专项授权（执行前必读）

1. **先读规范与实时基线**：
   - 必读根目录 `AGENTS.md` 及 4 份核心 Skill：
     - `.agents/skills/firego-new-module/SKILL.md`
     - `.agents/skills/firego-db-migration/SKILL.md`
     - `.agents/skills/firego-crud-codegen/SKILL.md`
     - `.agents/skills/firego-frontend-naive/SKILL.md`（**特别注意 §5 已补强的 `BasicTable` / `TableAction` / 右侧 `n-drawer` 硬约束！**）
   - 开工首条命令：`cd server && go run main.go inspect --json`
2. **第三方依赖专项 Goal 授权**：
   - 依据 `AGENTS.md §0`，本 Goal **显式授权**在 `server/go.mod` 引入 **`github.com/rulego/gflow-engine`** 及其必要传递依赖（`rulego`、`gorm` 等）；
   - **禁止**引入除 `gflow-engine` 依赖树以外的其他第三方 Go 依赖；
   - **前端 `web/package.json` 严禁新增任何 npm 依赖**（富文本编辑器复用 `web/src/components/Editor`，图片/附件选择复用 `web/src/components/FileChooser`）。
3. **防 API 幻觉铁律（`gflow-engine` 源码核实）**：
   - 执行 `cd server && go get github.com/rulego/gflow-engine@latest` 后，**必须**用 `go doc` 与直接阅读 `$(go env GOMODCACHE)/github.com/rulego/gflow-engine@...` 中的真实源码、SQL 初始化脚本（PG/MySQL）及示例，**严禁凭记忆猜写包名、结构体或方法签名**。
4. **插件隔离与双面铁律（`ARCH-01` / `ARCH-02` / `ARCH-05` / `ARCH-08`）**：
   - `server/addons/cms/**` **严禁** import `hotgo/addons/approval/...`；
   - `server/addons/approval/**` **严禁** import `hotgo/addons/cms/...`；
   - `server/internal/**`（非测试）**严禁** import `hotgo/addons/...`；
   - 两插件均声明 `Scope: consts.ModuleScopeTenant`，后台路由**仅注册到 `/tenant/<addon>/*`**（含按 `legacyCompat` 条件的旧 `/admin` 兼容），禁止注册 `/platform`；
   - 两插件协作**只允许**经主模块 `server/internal/service/sys.go` 的 `IBizApproval` 与 `IBizApprovalCallback` 桥接契约完成。
5. **业务迁移分轨铁律（`ARCH-07`）**：
   - **严禁修改 `p1`～`p29` 等任何底座迁移，严禁占用 `p<N>` 底座编号！**
   - 业务迁移严格采用 `biz_<domain>_<NNN>_<topic>_{pgsql,mysql}.sql` 双端成对幂等文件：
     - `biz_approval_001_init_pgsql.sql` / `biz_approval_001_init_mysql.sql`
     - `biz_cms_001_init_pgsql.sql` / `biz_cms_001_init_mysql.sql`
   - 同步追加到 `server/storage/data/hotgo-pg.sql` 末尾。
6. **前端 UI 强制铁律（防止手写失真）**：
   - 全部列表页（含 Tab 内列表与抽屉内列表）**必须使用 `BasicForm` + `BasicTable`（`#tableTitle` / `#toolbar`）+ `TableAction`（`style: 'button'`）**，禁止手写裸 `<n-data-table>` + 手写分页 + 手写 `size: 'tiny', secondary: true` 拼按钮；
   - 全部新增/编辑/详情/审批处理表单**必须使用右侧 `<n-drawer :width="adaModalWidth(...)">` + `<n-drawer-content closable>`**，禁止用 `<n-modal>` + scoped class 设宽；
   - 零内联 `style`、零裸 `axios`、字典全部走 `useDictStore`、零硬编码菜单路由路径（跨模块跳转通过后端返回的菜单路径或路由 `name` 动态定位）。
7. **执行与留证纪律**：
   - **禁止执行 `git commit` / `git push`**，禁止修改 `server/internal/library/`；
   - 每卡实测输出写入 `docs/biz-goals/evidence/gov1/2026-12-16_<TASK-ID>.log`（该目录已 `.gitignore`），零 `SKIP`、零未勾选项。

---

## 1. 跨模块协同架构总览

```text
┌─────────────────────────────────────────────────────────────────────────┐
│                       主模块极薄协同契约（internal/）                      │
│  internal/model/input/sysin/approval_bridge.go   (纯 DTO / 事件结构体)    │
│  internal/service/sys.go                         (追加接口与注册中心)      │
│    • IBizApproval (Submit / Cancel / GetStatus / ListEnabledFlows)      │
│    • IBizApprovalCallback (OnApprovalEvent) + 按 bizType 并发安全注册表    │
│                 ▲                                       ▲               │
│                 │ init()/Start() 注册实现                │ init()/Start() 注册回调
│                 │ & 触发业务回调                         │ & 发起/撤回/查进度
├─────────────────┴───────────────────┬───────────────────┴───────────────┤
│   插件 A：addons/approval            │   插件 B：addons/cms               │
│   Scope: tenant / MenuRoot:         │   Scope: tenant / MenuRoot:       │
│   addon_approval                    │   addon_cms                       │
│                                     │                                   │
│   • 封装 rulego/gflow-engine        │   • 栏目/菜单树管理 (hg_cms_menu)   │
│   • FireGoIdentityService (多租户)  │   • 文章管理 (hg_cms_article)      │
│   • TaskEventListener → 回调分发     │   • 网站与审批策略配置              │
│   • 流程定义 + 待办/已办/台账        │     (hg_sys_addons_config)        │
│   • 路由: /tenant/approval/*        │   • 路由: /tenant/cms/*           │
│                                     │   • 只读门户: /api/cms/*           │
└─────────────────────────────────────┴───────────────────────────────────┘
  ※ ARCH-01: internal/ 零 import addons/
  ※ ARCH-02: addons/cms 与 addons/approval 零互相 import
```

---

## 2. 任务卡（GOV1-01 ～ GOV1-08）

### GOV1-01：主模块预留审批协同契约 + 两个插件骨架生成

- **改动范围**：
  - 新增 `server/internal/model/input/sysin/approval_bridge.go`
  - 更新 `server/internal/service/sys.go`（**仅追加** `IBizApproval`、`IBizApprovalCallback` 与并发安全注册函数，禁止新建 service 文件）
  - 使用 CLI 生成两套插件骨架（先 `--dry-run --json` 审阅再落盘）：
    - `cd server && go run main.go gen addon --name approval --label 审批中心 --scope tenant --group 2 --menu-root addon_approval`
    - `cd server && go run main.go gen addon --name cms --label 政务CMS --scope tenant --group 1 --menu-root addon_cms`
  - 更新 `server/addons/approval/main.go`（补充 `Repo: "https://github.com/rulego/gflow-engine"`）与 `server/addons/cms/main.go` 简介
  - 新增契约单测：`server/internal/service/biz_approval_bridge_test.go`
- **契约接口设计（预留供未来 N 个业务模块调用）**：
  1. `IBizApproval`（必须支持至少 5 个核心方法）：
     - `IsAvailable(ctx context.Context) bool`（判断审批模块已注册且 `addons.IsModuleEnabled(ctx, "approval")`）
     - `ListEnabledFlows(ctx context.Context, category string) ([]*sysin.BizApprovalFlowOption, error)`（查询当前租户启用的审批流列表，供业务配置页下拉选择）
     - `SubmitApproval(ctx context.Context, in *sysin.BizApprovalSubmitInp) (*sysin.BizApprovalSubmitModel, error)`（发起审批实例：传入 `BizType`、`BizId`、`BizTitle`、`FlowKey`、`Summary`、`JumpPath`、`Variables`；返回 `InstanceId`、`CurrentNode`、`Status`）
     - `CancelApproval(ctx context.Context, in *sysin.BizApprovalCancelInp) error`（发起人或同租户管理员撤回审批实例）
     - `GetBizApprovalStatus(ctx context.Context, in *sysin.BizApprovalStatusInp) (*sysin.BizApprovalStatusModel, error)`（按 `BizType + BizId` 或 `InstanceId` 查询审批状态、当前节点、历史审批记录）
  2. `IBizApprovalCallback`：
     - `OnApprovalEvent(ctx context.Context, evt *sysin.BizApprovalEvent) error`
     - `EventType` 常量：`BizApprovalEventApproved = "approved"`、`BizApprovalEventRejected = "rejected"`、`BizApprovalEventCanceled = "canceled"`、`BizApprovalEventNodePassed = "node_passed"`
     - 主模块提供 `RegisterBizApprovalCallback(bizType string, cb IBizApprovalCallback)`、`GetBizApprovalCallback(bizType string)`、`ListBizApprovalCallbackTypes() []string`（内部用 `sync.RWMutex` 保护；`BizApproval()` 提供安全判空函数 `HasBizApproval() bool`，未注册时不 panic）。
- **验收**：`go test ./internal/service/... -run TestBizApprovalBridge -count=1` PASS；`go run main.go doctor --json` 9/9 PASS。

---

### GOV1-02：集成 `github.com/rulego/gflow-engine` + 审批模块双端迁移与引擎适配层

- **改动范围**：
  - `cd server && go get github.com/rulego/gflow-engine@latest`（更新 `server/go.mod`、`server/go.sum`）
  - 新增双端幂等业务迁移：
    - `server/storage/data/migrate/biz_approval_001_init_pgsql.sql`
    - `server/storage/data/migrate/biz_approval_001_init_mysql.sql`
    - 同步追加到 `server/storage/data/hotgo-pg.sql` 末尾
  - 新增 `server/addons/approval/engine/`（引擎封装子包，完全隔离在 `addons/approval` 内部）：
    - `bootstrap.go`：解析 FireGo `database.default.link`（支持 PostgreSQL & MySQL，自动适配 `--fresh` 副本库 DSN！）初始化 GORM + `gflow-engine`（支持延迟/幂等 `EnsureEngine(ctx)`，方便测试进程与 HTTP 进程复用）
    - `identity.go`：`FireGoIdentityService`（实现 `gflow-engine` 身份接口：按 `tenantID` 查询 `hg_admin_member`、`hg_admin_role`、`hg_admin_dept`，使用 `contexts.WithSystemScope(ctx, contexts.TenantScope(tid, "gflow-identity"))`，绝不跨租户越权）
    - `listener.go`：`TaskEventListener` 监听审批完成/驳回/撤回/节点推进事件 → 同步更新 `hg_approval_biz_record` 台账 → 查 `service.GetBizApprovalCallback(record.BizType)` 派发业务回调（带 `TenantId` 上下文与幂等防重）
    - `dsl.go`：基于 `gflow-engine` 真实 JSON DSL 规范，提供**单级审核流**与**双级复审流**的 DSL 构建器与校验器（将前端友好的「审批环节数组：节点名 + 审批方式(或签/会签) + 指定审批人IDs/角色IDs」确定性编译为合法 `gflow-engine` 规则链 JSON DSL）
- **数据库设计（`biz_approval_001_init_{pgsql,mysql}.sql`）**：
  1. `gflow-engine` 引擎表（参照实际拉取的 `gflow-engine` 官方 PG/MySQL 脚本，改为 `CREATE TABLE IF NOT EXISTS` / `CREATE INDEX IF NOT EXISTS` 幂等写法，确保 PG 与 MySQL 均可重复执行不报错）；
  2. `hg_approval_flow_def`（租户审批流配置表，含 `tenant_id`、`flow_key`、`name`、`category`、`description`、`nodes_json`、`dsl_json`、`version`、`status`、`sort`、`created_by`、`updated_by`、`created_at`、`updated_at`、`deleted_at`；唯一索引 `(tenant_id, flow_key)` WHERE `deleted_at IS NULL`）；
  3. `hg_approval_biz_record`（业务审批台账与回调映射表，含 `tenant_id`、`instance_id`、`flow_key`、`flow_name`、`biz_type`、`biz_id`、`biz_title`、`summary`、`jump_path`、`submitter_id`、`submitter_name`、`current_node`、`status`、`last_comment`、`finished_at`、`created_at`、`updated_at`；索引 `(tenant_id, biz_type, biz_id)`、唯一索引 `(tenant_id, instance_id)`）；
  4. **菜单与种子（幂等）**：
     - 顶级菜单 `addon_approval`（标题 `审批中心`，Icon `AuditOutlined`，`type=1`）+ 子菜单：
       - `approval_task`（标题 `审批工作台`，组件 `/addons/approval/task/index`，按钮权限：`/approval/task/*`, `/approval/instance/*`）
       - `approval_flow`（标题 `流程定义`，组件 `/addons/approval/flow/index`，按钮权限：`/approval/flow/*`）
     - 幂等授权给种子租户管理员角色（`ameng` 所属租户 `tenant_id=8` 的根角色，以及种子测试成员角色所需的待办/已办权限），**不把租户业务菜单塞进平台超管菜单树**（符合双面分离，`addon_approval` 自动出现在套餐按模块快捷授权中！）；
     - 为种子租户 `tenant_id=8` 幂等预置 2 条开箱可用的政务流程定义：`gov_single_publish`（政务信息发布单级审批）与 `gov_two_level_publish`（政务信息发布双级复审）。
- **验收**：写 `server/addons/approval/engine/engine_test.go`，验证在 `--fresh` PG 验证库上：`gflow-engine` 真实初始化、部署单级/双级 JSON DSL、发起实例、完成/驳回/撤回任务、`TaskEventListener` 准确触发、跨租户 `Actor.TenantID` 隔离（fail-closed）全部 PASS！

---

### GOV1-03：审批模块完整后端分层与 `IBizApproval` 桥接实现

- **改动范围**：
  - `server/addons/approval/consts/`（状态枚举与 `dict.RegisterEnums`：`approvalFlowStatus`、`approvalInstanceStatus`、`approvalSignMode`、`approvalBizType`）
  - `server/addons/approval/model/input/sysin/`（流程定义、待办/已办任务、审批实例、审批历史入参出参）
  - `server/addons/approval/api/admin/`（HTTP 契约：`/flow/*`、`/task/*`、`/instance/*`）
  - `server/addons/approval/controller/admin/sys/`（薄控制器，禁止 import dao，禁止写业务逻辑）
  - `server/addons/approval/service/`（插件内接口）
  - `server/addons/approval/logic/sys/`（业务逻辑 + `bridge.go` 实现 `isc.IBizApproval` 并在 `init()` 注册到主模块 `isc.RegisterBizApproval(...)`）
  - `server/addons/approval/router/admin.go` & `router/genrouter/`（严格双面路由 `PlaneRouterPrefix` + `TenantAuth`，零硬编码前缀）
- **核心接口清单（全部挂在 `/tenant/approval/*`）**：
  - 流程定义：`GET /flow/list`、`GET /flow/view`、`POST /flow/edit`（自动编译 `nodesJson` → `dslJson` 并向 `gflow-engine` 部署/更新流程定义）、`POST /flow/status`、`POST /flow/delete`、`GET /flow/options`、`GET /flow/approverOptions`（返回本租户可选审批人与角色列表，供可视化节点配置使用）
  - 审批任务：`GET /task/todo`（我的待办）、`GET /task/done`（我的已办）、`POST /task/approve`（同意 + 审批意见）、`POST /task/reject`（驳回 + 必填驳回意见）、`POST /task/transfer`（转办给本租户其他成员，校验目标成员归属本租户！）
  - 审批实例：`GET /instance/my`（我发起的）、`GET /instance/list`（本租户全部审批台账）、`GET /instance/detail`（返回实例详情 + 节点列表 + 完整审批记录时间线 + 业务跳转路径）、`POST /instance/cancel`（发起人撤回）
- **安全与健壮性要求**：
  - 所有表查询/写入必须走 `handler.Model` + `tenant_id` 隔离，所有 `gflow-engine` 调用必须从 `contexts.GetTenantId(ctx)` / `contexts.GetUserId(ctx)` 构造 `Actor`；
  - `IBizApproval` 所有方法首行校验 `addons.IsModuleEnabled(ctx, "approval")`，模块停用时返回明确业务错误；
  - 审批通过/驳回/撤回时若业务回调执行失败，记录清晰日志并保证状态一致性（或事务边界明确、支持可观察错误提示）。

---

### GOV1-04：政务 CMS 模块双端迁移 + 后端分层 + 与审批模块解耦协同

- **改动范围**：
  - 新增双端幂等业务迁移：
    - `server/storage/data/migrate/biz_cms_001_init_pgsql.sql`
    - `server/storage/data/migrate/biz_cms_001_init_mysql.sql`
    - 同步追加到 `server/storage/data/hotgo-pg.sql` 末尾
  - `server/addons/cms/consts/`（字典枚举注册：`cmsMenuType`、`cmsNeedApproval`、`cmsArticleStatus`）
  - `server/addons/cms/model/input/sysin/`（栏目、文章、网站与发布配置、门户只读模型）
  - `server/addons/cms/api/admin/` & `server/addons/cms/api/api/`（后台 `/tenant/cms/*` 与门户只读 `/api/cms/*` 契约）
  - `server/addons/cms/controller/admin/sys/` & `server/addons/cms/controller/api/`（薄控制器）
  - `server/addons/cms/service/` & `server/addons/cms/logic/sys/`（栏目树、文章 CRUD、发布审批编排、配置管理、`approval_callback.go` 回调实现）
  - `server/addons/cms/router/`（`admin.go` + `api.go` + `genrouter/`）
- **数据库与配置设计（`biz_cms_001_init_{pgsql,mysql}.sql`）**：
  1. `hg_cms_menu`（含 `tenant_id`、`pid`、`level`、`tree`、`name`、`code`、`menu_type`、`link_url`、`icon`、`need_approval` [`0`跟随站点/`1`强制审批/`2`免审批]、`approval_flow_key`、`show_in_nav`、`sort`、`status`、`remark`、审计与软删列；同租户 `code` 唯一）；
  2. `hg_cms_article`（含 `tenant_id`、`menu_id`、`title`、`subtitle`、`summary`、`cover_image`、`author`、`source`、`content`、`attachments`、`is_top`、`is_recommend`、`publish_status` [`draft`/`pending`/`published`/`rejected`/`offline`]、`approval_instance_id`、`approval_flow_key`、`approval_comment`、`published_at`、`published_by`、`view_count`、`sort`、审计与软删列）；
  3. **网站与发布配置（`hg_sys_addons_config`，`tenant_id=0` 平台模板，租户通过 `service.SysAddonsConfig()` 覆盖）**：
     - `group='site'`：`cmsSiteName`、`cmsSiteLogo`、`cmsGovUnit`、`cmsGovCode`、`cmsIcpNo`、`cmsContactPhone`、`cmsFooterText`、`cmsSiteStatus`
     - `group='publish'`：`cmsPublishNeedApproval`（默认 `true`）、`cmsPublishFlowKey`（默认 `gov_single_publish`）、`cmsAllowDirectPublishOnNoApproval`（默认 `false`，审批模块停用时 fail-closed 不允许绕过审批直发）
  4. **菜单与种子（幂等）**：
     - 顶级菜单 `addon_cms`（标题 `政务CMS`，Icon `FileTextOutlined`，`type=1`）+ 3 个子菜单：
       - `cms_menu`（`栏目管理`，组件 `/addons/cms/menu/index`，按钮权限 `/cms/menu/*`）
       - `cms_article`（`文章管理`，组件 `/addons/cms/article/index`，按钮权限 `/cms/article/*`）
       - `cms_config`（`网站配置`，组件 `/addons/cms/config/index`，按钮权限 `/cms/config/*`）
     - 幂等授权给种子租户 `tenant_id=8` 管理员角色；为种子租户 `tenant_id=8` 幂等预置 3 个典型政务栏目（`政务公开`、`通知公告`、`政策法规`）及 1 篇示例草稿文章。
- **文章发布审批协同规则（零 import `addons/approval`！）**：
  - 判定逻辑 `resolveArticleApprovalPolicy(ctx, menu)`：
    - 栏目 `need_approval == 1` → 必走审批（优先用栏目 `approval_flow_key`，否则取站点 `cmsPublishFlowKey`）；
    - 栏目 `need_approval == 2` → 免审批直发；
    - 栏目 `need_approval == 0` → 跟随站点配置 `cmsPublishNeedApproval` + `cmsPublishFlowKey`。
  - `POST /cms/article/publish`（发布/提交审批统一入口）：
    - 若不需审批 → 直接设为 `published`、写入 `published_at`、`published_by`，返回 `{ mode: "direct", publishStatus: "published" }`；
    - 若需审批 → 检查 `isc.HasBizApproval() && isc.BizApproval().IsAvailable(ctx)`：
      - 不可用时：若 `cmsAllowDirectPublishOnNoApproval == false`（默认），明确报错「审批模块未启用，请先开启审批中心模块后再提交发布」；
      - 可用时：调用 `isc.BizApproval().SubmitApproval(...)`（`BizType: "cms_article"`, `BizId: article.Id`, `BizTitle: article.Title`, `FlowKey`, `Summary`, `JumpPath`），将文章更新为 `pending` 并保存 `approval_instance_id`、`approval_flow_key`，返回 `{ mode: "approval", publishStatus: "pending", instanceId, approvalPath }`（前端据此提示并可一键跳转审批中心！）。
  - `POST /cms/article/edit`：当文章处于 `pending`（审批中）时**禁止编辑正文/标题**，提示「文章正在审批中，请先撤回后再编辑」；`rejected` / `draft` / `offline` 允许编辑后重新发布/提审。
  - `POST /cms/article/cancelApproval`：调用 `isc.BizApproval().CancelApproval(...)` 撤回审批，文章回到 `draft`。
  - `GET /cms/article/approvalDetail`：透传调用 `isc.BizApproval().GetBizApprovalStatus(...)` 返回文章的审批节点与历史时间线。
  - `POST /cms/article/offline`：将已发布文章下线（`offline`）。
  - **业务回调注册（`approval_callback.go`）**：`init()` 调用 `isc.RegisterBizApprovalCallback("cms_article", ...)`，在收到 `approved` / `rejected` / `canceled` 事件时校验 `addons.IsModuleEnabled(ctx, "cms")` 并按 `evt.TenantId` 作用域精准更新 `hg_cms_article` 状态与审批意见。
  - **配置页联动接口**：`GET /cms/config/meta` 返回审批模块是否启用（`approvalEnabled`）及 `isc.BizApproval().ListEnabledFlows(ctx, "")` 流程选项列表（审批模块停用时优雅降级返回空列表 + 提示，不报错）。

---

### GOV1-05：审批中心前端页面（严格遵循 `firego-frontend-naive` 标准 UI 规范）

- **改动范围**：
  - `web/src/api/addons/approval/index.ts`（统一 `http.request`，零裸 axios）
  - `web/src/views/addons/approval/flow/{model.ts,index.vue,edit.vue}`（流程定义管理）
  - `web/src/views/addons/approval/task/{model.ts,index.vue,detail.vue}`（审批工作台 + 审批详情处理抽屉）
- **UI 强制规范检查点（每项必守）**：
  1. 列表页**必须**使用 `BasicForm` + `BasicTable`（`#tableTitle` 放主操作按钮，自带斑马纹/刷新/密度/列设置/分页）+ `TableAction`（`style: 'button'`，`actions` + `dropDownActions`）；
  2. 新增/编辑流程、查看审批详情与审批处理**必须**使用右侧 `<n-drawer :width="adaModalWidth(760~920)">` + `<n-drawer-content closable>`，**严禁**用 `<n-modal>` 塞表单；
  3. 流程定义编辑抽屉（`flow/edit.vue`）：提供清晰的可视化多级审批节点配置器（添加/删除/上移/下移审批环节、节点名称、审批方式「或签/会签」、按本租户成员或角色选审批人），并可折叠预览后端生成的 `gflow-engine` JSON DSL；
  4. 审批工作台（`task/index.vue`）：支持顶部 Tab 切换「我的待办」「我的已办」「我发起的」「全部流程」，**支持 URL query `?instanceId=xxx` 自动打开对应审批详情抽屉**（供 CMS 文章一键跳转直达审批！）；
  5. 审批详情抽屉（`task/detail.vue`）：展示业务类型 Tag、单据标题与摘要、审批节点进度与完整历史时间线（集成 `<UserAvatar />` 展示审批人头像）；待办人可直接「同意」「驳回（必填意见）」「转办」，发起人可「撤回」；
  6. 零内联 `style`、字典全走 `useDictStore`、所有按钮带 `hasPermission` 守卫。

---

### GOV1-06：政务 CMS 前端页面（严格遵循 `firego-frontend-naive` 标准 UI 规范）

- **改动范围**：
  - `web/src/api/addons/cms/index.ts`（统一 `http.request`，零裸 axios）
  - `web/src/views/addons/cms/menu/{model.ts,index.vue,edit.vue}`（栏目/菜单树管理）
  - `web/src/views/addons/cms/article/{model.ts,index.vue,edit.vue,detail.vue}`（文章管理 + 富文本编辑 + 审批进度/跳转协同）
  - `web/src/views/addons/cms/config/index.vue`（网站基础配置 + 发布审批策略配置）
- **UI 强制规范检查点**：
  1. **栏目管理（`menu/index.vue`）**：树形 `BasicTable`（`pagination: false`、`default-expand-all`、`#tableTitle` 放「添加栏目」）+ `TableAction`（`style: 'button'`：添加子栏目、编辑、删除）+ 右侧 `n-drawer` 编辑抽屉（可配置上级栏目、栏目类型、编码、排序、状态、栏目级审批策略及覆盖流程）；
  2. **文章管理（`article/index.vue`）**：`BasicForm`（按标题、所属栏目树、发布状态、是否置顶筛选）+ `BasicTable`（`#tableTitle` 放「新增文章」）+ `TableAction`（`style: 'button'`：根据文章状态与站点审批策略动态展示「发布 / 提交审批」「审批进度」「撤回」「下线」「编辑」「删除」）；
  3. **文章编辑抽屉（`article/edit.vue`）**：宽右侧抽屉 `adaModalWidth(960)`，集成项目已有 `FileChooser`（封面图）与 `Editor`（富文本正文），底部支持「保存草稿」与「保存并发布 / 提交审批」；当提交进入审批后，弹出带 **「前往审批中心查看」** 快捷跳转按钮的明确反馈（通过动态路由查找审批工作台路由并带 `?instanceId=...`，零硬编码菜单路径）；
  4. **文章详情与审批进度抽屉（`article/detail.vue`）**：展示文章预览 + 若关联了 `approvalInstanceId` 则直接展示来自 `approvalDetail` 的审批进度时间线，并提供「前往审批中心处理」「撤回审批」入口；
  5. **网站配置页（`config/index.vue`）**：参考 `system/config/system.vue` 左侧双 Tab（「网站基础配置」「文章发布与审批配置」）；在「文章发布与审批配置」中展示审批模块当前启用状态 Tag、开启审批开关、从审批中心实时拉取的默认审批流下拉框，以及「审批模块停用时禁止绕过发布」开关；
  6. 零内联 `style`、零裸 `axios`、字典全走 `useDictStore`。

---

### GOV1-07：多模块协同与多租户安全专项集成测试（重点卡！）

- **改动范围**：
  - 新增 `server/addons/cms/logic/sys/cms_approval_collab_test.go`（核心多模块协同回归套件，随 `test-tenant.sh --fresh` 自动发现执行！）
  - 新增 `server/addons/approval/logic/sys/approval_tenant_test.go`（审批模块自身租户隔离、转办越权、停用熔断测试）
  - 新增前端纯单测 `web/tests/cms-approval-policy.test.ts`（覆盖文章发布策略判定、按钮可见态矩阵与审批跳转参数构造，并加入 `web/package.json` `test:unit`）
- **必测的 10 个核心场景（全部真库 + 真 `gflow-engine` 执行，零 mock 跳过）**：
  1. **S1 免审批直发**：租户 A 关闭 `cmsPublishNeedApproval` → 创建文章 → `Publish` → 直接变为 `published`、`published_at` 非空、无审批实例；
  2. **S2 单级审批通过闭环**：租户 A 开启审批 + `gov_single_publish` → 提交审批 → 文章变为 `pending` 且生成真实 `gflow-engine` 实例 → 校验审批中 `Edit` 被拒绝 → 审批人待办列表命中 → 审批人 `Approve` → 触发回调 → 文章自动变为 `published`；
  3. **S3 双级复审闭环（政务初审→终审）**：使用 `gov_two_level_publish` → 初审人同意后文章仍为 `pending` 且当前节点进入终审 → 终审人同意后文章自动变为 `published`；
  4. **S4 驳回与重提闭环**：审批人 `Reject` 并填意见 → 文章自动变为 `rejected` 且 `approval_comment` 落库 → 拟稿人修改内容并重新 `Publish` → 新审批实例通过 → 文章 `published`；
  5. **S5 发起人撤回闭环**：提交审批后调用 `CancelApproval` → 引擎实例取消 → 回调使文章退回 `draft`，可再次编辑；
  6. **S6 栏目级覆盖站点级策略**：站点关闭审批，但某栏目设 `need_approval=1` → 该栏目文章必须走审批；站点开启审批，但某栏目设 `need_approval=2`（免审）→ 该栏目文章可直接发布；
  7. **S7 多租户强隔离**：创建租户 B（或不同租户上下文）→ 租户 B 看不到租户 A 的 CMS 栏目/文章/配置与审批待办；租户 B 成员尝试强行审批/驳回/查看租户 A 的任务与实例一律被拒；租户 A 修改站点配置不污染平台模板或租户 B；
  8. **S8 运行期模块启停协同（`addons.IsModuleEnabled`）**：停用 `approval` 模块后，CMS 提交审批被优雅拦截（不 panic、不绕过审批偷偷发布）；恢复启用后提交成功；
  9. **S9 套餐按模块自动发现**：调用 `SysPackage.ModuleGroups()` 可识别 `approval` 与 `cms` 两个租户域模块且各自菜单子树不含任何平台专属菜单；
  10. **S10 门户只读接口安全过滤**：公开 `/api/cms/articles` 仅返回目标租户 `publish_status='published'` 的文章，`draft`/`pending`/`rejected`/`offline` 一律不可见。

---

### GOV1-08：全量门禁验证、UI 规范复检与证据归档

- **必跑门禁（全部退出码 0，结果写入 `docs/biz-goals/evidence/gov1/2026-12-16_GOV1-08.log`）**：
  1. **架构体检**：`cd server && go run main.go doctor --json` — **9/9 规则全绿**（重点确认 `ARCH-01`、`ARCH-02`、`ARCH-07`、`ARCH-08` 零违规）；
  2. **前端 UI 规范自检**：grep 核查 `web/src/views/addons/{approval,cms}/` 全部 `.vue` 文件：
     - 零内联 `style=` / `:style=`；
     - 零裸 `axios`、零 `console.log`；
     - 零手写 `<n-data-table`（全部走 `BasicTable`）、零 `<n-modal` 塞表单（全部走 `n-drawer`）、全部列表操作列使用 `TableAction`；
  3. **前端验证**：`cd web && pnpm test:unit` + `pnpm typecheck` + `pnpm build` 全绿；
  4. **全量统一门禁**：`bash scripts/verify.sh --fast --json` → `bash scripts/verify.sh --full --json`（**8/8 PASS**，含独立验证库 `--fresh` 完整重放 `p1`～`p29` + `biz_approval_001` + `biz_cms_001` 双端迁移与全部协同集成测试）；
  5. **边界核对**：`git diff --check` 零输出、`p1`～`p29` 零修改、`server/internal/library/` 零修改、`web/package.json` 零新增 npm 依赖。

---

## 3. 完成判据（Definition of Done）

- [x] **主模块桥接契约就绪**：`IBizApproval` 与 `IBizApprovalCallback` 追加于 `server/internal/service/sys.go`，支持未来其他业务模块零耦合接入，且 `ARCH-01` / `ARCH-02` 零违规。
- [x] **`gflow-engine` 真引擎嵌入落地**：审批中心模块成功集成 `github.com/rulego/gflow-engine`，支持单级与双级政务审批流定义、待办/已办/我发起的/全部台账、同意/驳回/转办/撤回，全链路租户隔离。
- [x] **政务 CMS 模块完整落地**：栏目树管理、富文本文章管理、网站与发布审批策略配置（`hg_sys_addons_config` 多租户覆盖）及门户只读接口全部可用。
- [x] **跨模块发布审批闭环打通**：CMS 按站点/栏目策略自动分流「直接发布」与「跳转审批模块」，审批通过/驳回/撤回自动回调更新文章状态，前端支持一键跳转定位审批实例。
- [x] **10 项多模块协同与隔离测试全部通过**：覆盖免审、单级审、双级审、驳回重提、撤回、栏目覆盖、多租户隔离、模块启停熔断、套餐按模块识别、门户只读过滤。
- [x] **前端 100% 遵循统一 UI 规范**：全部使用 `BasicForm` + `BasicTable` + `TableAction` + 右侧 `n-drawer`，零内联 `style`，零 `<n-modal>` 表单。
- [x] **全量门禁全绿**：`bash scripts/verify.sh --full --json` **8/8 PASS**，所有任务卡证据留存于 `docs/biz-goals/evidence/gov1/`。
