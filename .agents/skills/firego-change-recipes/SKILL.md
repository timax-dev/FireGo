---
name: firego-change-recipes
description: FireGo 高频任务配方（加字段、菜单权限、排障、WebSocket 事件、Excel 导入）的可复制步骤、涉及文件、验证命令与常见坑
---

# FireGo 变更配方（Recipes）

> 触发场景：给已有表加字段、新增菜单与角色/套餐授权、运行期/测试失败排障、新增 WebSocket 事件、实现 Excel 导入。
> 全局铁律先读 `AGENTS.md`；业务研发默认走 `tenant` 域与 `/tenant` 面。

## 通用验收门禁

```bash
bash scripts/verify.sh --fast --json   # 快速门禁（arch-doctor/go build/go vet/web build/typecheck/unit test）
bash scripts/verify.sh --full --json   # 完整门禁（含 test-tenant --fresh 与 git diff --check）
```

---

## 配方 1：给已有租户业务表加字段

- **触发场景**：已有 `tenant_id` 业务表需要新增列（如 `remark`/`audit_note`），并同步后端模型、DAO 与前端 CRUD 页面。
- **涉及文件**：
  - 迁移：`server/storage/data/migrate/biz_<domain>_<NNN>_<topic>_{pgsql,mysql}.sql`（双端成对，严禁改已有 `p1`～`p30`）
  - 种子：`server/storage/data/hotgo-pg.sql` 末尾追加同一幂等 SQL
  - 生成物：`server/internal/model/{entity,do}/<table>.go`、`server/internal/dao/<table>.go`、`server/internal/dao/internal/<table>.go`
  - 业务层：`server/internal/model/input/sysin/<module>.go`、`server/internal/logic/sys/<module>.go`、`server/internal/controller/admin/sys/<module>.go`、`server/api/admin/<module>/<module>.go`
  - 前端：`web/src/api/<module>/index.ts`、`web/src/views/<module>/{model.ts,index.vue,edit.vue}`（黄金样板参考 `web/src/views/curdDemo/`）
- **步骤命令**：
  1. `cd server && go run main.go inspect --json | jq '.migrations'` 取 `nextPrefix`（当前基线 p30 后为 `p31_`）。
  2. 新增 `biz_<domain>_<NNN>_add_<col>_{pgsql,mysql}.sql`，PG 用 `ADD COLUMN IF NOT EXISTS`，MySQL 用 `information_schema` 幂等守卫，并追加到 `server/storage/data/hotgo-pg.sql` 末尾。
  3. `cd server && go run main.go gen dao --dry-run --json` 审阅后去掉 `--dry-run` 刷新 entity/do/dao。
  4. 按 `firego-crud-codegen` 更新 input/logic/controller/api 与前端 `State`/`rules`/`schemas`/`columns`/编辑表单。
- **验证命令**：
  ```bash
  bash scripts/verify.sh --fast --json
  bash scripts/verify.sh --full --json
  ```
- **常见坑**：归属列 `tenant_id` 不得出现在前端 `State`/表单/列表；不要手改 `entity/`、`do/`、`dao/internal/`；不要只改 PG 不改 MySQL；不要原地修改已发布迁移文件。

---

## 配方 2：新增菜单 + 页面/按钮权限 + 租户功能授权与角色授权

- **触发场景**：新增页面/按钮权限并授权给租户功能天花板、角色或租户开通流程。
- **涉及文件**：
  - 菜单迁移：`server/storage/data/migrate/biz_<domain>_<NNN>_menu_{pgsql,mysql}.sql` 与 `server/storage/data/hotgo-pg.sql`
  - 平台专属登记：`server/internal/consts/tenant.go` 的 `PlatformOnlyModules`（`platform`/`account` 域菜单必须登记；逗号分隔权限判定统一用 `IsPlatformOnlyMenuPermissions`）
  - 路由：`server/internal/router/genrouter/<module>.go` 或 `server/internal/router/dual_plane.go`
  - 前端权限：`web/src/views/<module>/index.vue` 的 `usePermission()`/`hasPermission([...])`
- **步骤命令**：
  1. 在 `hg_admin_menu` 选择当前可用父级（如 `Org`/`System`/`Monitors`，不要使用已停用目录），插入页面菜单（`type=2`）与按钮（`type=3`，`permissions` 为接口路径且总长 `<= 512` 字符）；**所有 `type=1/2` 菜单必须显式配置 `@vicons/antd` 中贴合语义的 `*Outlined` 图标，严禁留空、`AppstoreOutlined` 占位或同级重复**（见 `firego-db-migration §3.1`）。
  2. 为 `platform`/`account` 域模块在 `consts.PlatformOnlyModules` 登记权限前缀与菜单名，避免进入租户功能授权与开通授权。
  3. **两层授权落盘**：若要给存量租户默认开通该菜单，迁移中需同时幂等写入 `hg_sys_tenant_menu`（第一层租户功能授权天花板）与 `hg_admin_role_menu`（第二层角色权限）；平台运维日常通过「租户管理 → 功能授权」按模块卡片（`Skeleton.MenuRoot` 自动聚合）或细粒度权限树动态开通/回收，回收时事务级联裁剪该租户全部角色并刷新 Casbin（原独立「套餐管理」左侧菜单已隐藏，仅保留后端兼容）。
- **验证命令**：
  ```bash
  cd server && go run main.go doctor --json
  bash scripts/verify.sh --fast --json
  ```
- **常见坑**：菜单父级不能用停用菜单；`permissions` 必须与双面 API 相对路径一致且 `<= 512` 字符；只写 `hg_admin_role_menu` 不写 `hg_sys_tenant_menu` 会被天花板拦截；平台菜单不得授予租户；写库测试只能用 verify/test 库。

---

## 配方 3：运行期/测试失败排障

- **触发场景**：接口 4xx/5xx、权限被拒、租户数据错乱或 `test-tenant.sh --fresh` 出现 FAIL/SKIP。
- **涉及文件**：`scripts/preflight.sh`、`scripts/dev.sh`、`scripts/smoke-tenant.sh`、`scripts/test-tenant.sh`、`server/internal/logic/middleware/dual_plane_auth.go`、`.temp/test-tenant-report.json`。
- **步骤命令**：
  1. 先复现并确认前置：`bash scripts/preflight.sh`；缺依赖按输出执行 `docker compose -f docker-compose.pgsql.yaml up -d`。
  2. 确认身份与面：平台治理走 `/platform/*`（`PlatformAuth`），租户业务走 `/tenant/*`（`TenantAuth`）；租户业务必须使用 `tenant_id > 0` 的真实租户账号，严禁用平台超管。
  3. 查看响应 `traceID` 与 `server/.temp` / 服务端日志定位请求链路；数据库作用域问题使用独立 verify/test 库复现（`bash scripts/test-tenant.sh --fresh --keep`），禁止对开发库 `firego` 写夹具。
  4. 使用 `bash scripts/smoke-tenant.sh` 验证平台面 + 租户面正/负向断言；需要回滚时按 `scripts/rollback-drill.sh` 与 `docs/multi-tenant/02-deployment.md` 执行。
- **验证命令**：
  ```bash
  bash scripts/test-tenant.sh --fresh
  bash scripts/verify.sh --full --json
  ```
- **常见坑**：不要跳过 preflight；不要把预期跨面拒绝（非 0 code）当产品 bug；不要 `t.Skip`；不要改安全守卫放宽断言；`--fresh` 结束后确认临时库已清理。

---

## 配方 4：新增 WebSocket 事件

- **触发场景**：业务需要服务端主动向前端推送或前端订阅实时消息。
- **涉及文件**：`server/internal/websocket/`、`server/internal/router/`、`server/internal/logic/`、`web/src/utils/websocket/`、前端页面 `onMounted`/`onUnmounted`。
- **步骤命令**：
  1. 事件名按模块固定格式：`admin/addons/<addonName>/<event>` 或 `addons/<addonName>/<event>`（便于运行期启停熔断识别）。
  2. 在对应 WebSocket 路由/处理器注册事件并复用 `token`/`contexts` 鉴权；插件内事件走插件 `router/websocket.go`。
  3. 前端复用 `web/src/utils/websocket/` 封装；未登录或无 `wsAddr` 时不得建连，组件卸载清理监听与重连定时器。
- **验证命令**：
  ```bash
  bash scripts/verify.sh --fast --json
  bash scripts/test-tenant.sh --fresh
  ```
- **常见坑**：事件名不符合 `addons/<name>/` 前缀会绕过模块停用熔断；不要在组件外/卸载后重连；不要直接拼接裸 WebSocket 地址（按 `site/config` 返回的 `wsAddr` 与双面 Token 使用）。

---

## 配方 5：Excel 导入

- **触发场景**：为业务表新增批量 Excel 导入入口（对照现有导出实现）。
- **涉及文件**：`server/utility/excel/`、`server/api/admin/<module>/<module>.go`、`server/internal/controller/admin/sys/<module>.go`、`server/internal/logic/sys/<module>.go`、`server/internal/model/input/sysin/<module>.go`、`web/src/api/<module>/index.ts`、`web/src/views/<module>/index.vue`。
- **步骤命令**：
  1. 在 API 增加上传/导入契约（multipart 或上传后导入接口，遵循项目 `http.request` 封装）；前端使用现有上传组件，不引入新依赖。
  2. 解析（`utility/excel`）→ 表头/必填/字典/长度校验 → 按行收集错误；单次导入放入事务，失败时返回逐行错误报告并回滚，避免半成功。
  3. 写入必须走 `handler.Model`/`hook.SaveTenant` 维护 `tenant_id`；对照现有导出接口（`Export`）保持列顺序与字典标签一致。
- **验证命令**：
  ```bash
  bash scripts/verify.sh --fast --json
  bash scripts/verify.sh --full --json
  ```
- **常见坑**：不要绕过租户过滤直接 `g.DB()` 批量插入；不要在事务外写审计/附件；错误报告不要泄露其他租户数据；大文件需限制大小并流式读取。

---

## 配方 6：给业务模块接入审批中心（零耦合标准流程）

- **触发场景**：任意垂直业务插件（CMS、合同、采购、工单等）需要把单据提交审批中心审核，并在审批通过/驳回/撤回后自动驱动业务状态。
- **涉及文件**：
  - 业务插件：`server/addons/<name>/logic/sys/approval_callback.go`、`server/addons/<name>/logic/sys/<biz>.go`
  - 只读契约参考：`server/internal/model/input/sysin/approval_bridge.go`、`server/internal/service/sys.go`（`RegisterBizApprovalModule` / `IBizApproval`）
- **步骤**：
  1. 在 `approval_callback.go` 的 `init()` 调用 `isc.RegisterBizApprovalModule(meta, cb)`，声明唯一 `BizType`、`AddonName`、`ModuleLabel`、`JumpPath`、提交时必传的 `Fields`（供流程设计器条件分支构造器与工作台只读回显）以及 `Events`。
  2. 在 `OnApprovalEvent` 回调中先检查 `addons.IsModuleEnabled(ctx, "<name>")`，再按 `tenant_id + id + pending状态 + approval_instance_id` 幂等更新业务单据状态。
  3. 业务发起接口先 CAS 锁状态，再调 `isc.BizApproval().SubmitApproval` 透传与 `Fields` 一致的 `Variables`（失败立即回滚状态）。
  4. 前端无需改审批中心任何代码：重启后端后，在「流程设计 → 外部业务免表单 → 绑定业务模块」即可直接选择该模块并用 `msg.<field>` 配置条件分支。
- **验证命令**：
  ```bash
  cd server && go test ./internal/service -run TestBizApprovalBridge -count=1
  bash scripts/verify.sh --full --json
  ```
- **常见坑**：禁止跨插件 `import "hotgo/addons/approval/..."`（会触发 `ARCH-02`）；`Variables` 字段名与 `Fields.Name` 不一致会导致条件分支求值失败；忘记校验 `approval_instance_id` 可能导致重提后的旧实例回调串写新单据。
