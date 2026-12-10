# UPG-DP1 可执行 Goal：平台控制面与租户业务面双面分离（单仓单二进制）

> Goal ID：`FG-UPG-DP1-2026Q4`
> 状态：`DONE`（2026-12-10 DP1-01～DP1-07 与 Gate DP1-C 全部通过）
> 制定日期：2026-12-10
> 适用代码：FireGo `v3.2.0`（含 UPG-M1/D1/A1/IA1/GF1，分支 `main` / `release/v3.2.0`）
> 数据库口径：PostgreSQL 为验收库（必须通过 `scripts/test-tenant.sh --fresh` 独立验证库执行）；MySQL 迁移脚本同步维护；严禁修改已发布迁移 `p1`～`p21`（仅新增 `p22_dual_plane_handoff_{pgsql,mysql}.sql` 并追加至 `hotgo-pg.sql` 末尾）
> 回归基线：`bash scripts/test-tenant.sh --fresh` 断言数 **≥ 890** 且 0 FAIL，`bash scripts/check-arch.sh` 升级为 **8 条规则 0 ERROR**

---

## 0. 一页结论与核心架构动机

### 0.1 解决的核心矛盾

此前平台管理（开租户/配套餐/运维监控）与租户业务混在同一个 `/admin` 入口与菜单树下，研发和 AI 习惯直接用平台超管（`tenant_id = 0`）开发与测试业务，导致多租户隔离、套餐授权与租户角色长期成摆设，直到真实租户上线才集中暴雷。

本 Goal 采用 **「单仓单二进制 · 双面分离（Control Plane vs Tenant Plane）」** 架构（不拆微服务、不增第三方依赖），从物理路由入口、鉴权中间件、前端多窗口存储、以及 `ARCH-08` 架构门禁四层彻底劈开「平台控制面」与「租户业务面」：

1. **平台控制面（`/platform/*` + 前端 `?plane=platform` / `/ops`）**：入口中间件 `PlatformAuth` **强制仅放行平台身份（`tenant_id == 0 && company`）**，仅绑定平台治理与运维控制器，**物理不注册任何租户业务插件与 `tenant`/`account` 域 CRUD**。
2. **租户业务面（`/tenant/*` + 前端 `?plane=tenant` / `/app`）**：入口中间件 `TenantAuth` **强制要求真实租户身份（`tenant_id > 0` 且租户启用未到期）**，平台 `tenant_id == 0` 直接 403 拒进，逼着所有业务研发与 AI 从第一天起就在真实租户上下文下工作。
3. **跨面桥接：新浏览器窗口一次性跳转票据（Handoff Ticket）**：平台超管在租户列表点击 **「进入租户」**（支持 **超管操作 `super`** 与 **只读排查 `readonly`** 两种模式）→ 后端签发 30 秒一次性随机票据并写审计日志 → 打开新浏览器标签页 `/admin/?plane=tenant&handoff=1#/handoff?ticket=...` → 兑换为真实租户态 Token 并存入该标签页 `sessionStorage`（不覆盖原平台窗口，也不顶掉真实客户单端登录态；可同时开 3 个窗口分别操作平台、分公司 A、分公司 B，完全不串号！）。
4. **平滑兼容**：旧 `/admin/*` 路由默认受 `router.admin.legacyCompat: true` 保护以保持既有 882 条回归与过渡期零破坏，生产可一键置 `false` 彻底关停。

### 0.2 任务总览（7 个任务、3 道门禁）

| 任务 | 一句话目标 | 依赖 | 可独立验证 |
|---|---|---|---|
| DP1-01 | 双面模型与配置基础：新增 `AppPlatform`/`AppTenant`/代理模式常量、`Identity` 代理审计字段（`ImpersonatedBy`/`ImpersonatorName`/`ImpersonateMode`）、`token.LoginHandoff`（不破坏客户单端绑定键）与 `config.example.yaml` 路由配置 + 单测 | 无 | 是 |
| DP1-02 | 双面入口中间件：`PlatformAuth`（强制平台身份，拒绝一切 `tenant_id > 0`）与 `TenantAuth`（强制 `tenant_id > 0`、校验租户可用性、拦截 `PlatformOnlyPermission`、支持 `readonly` 写阻断与 `super` 代理放行）+ 单测 | DP1-01 | 是 |
| DP1-03 | 双面路由拆分：`/platform/*` 仅挂平台治理/运维控制器，`/tenant/*` 挂租户工作区与 `genrouter` 业务路由，`addons` 路由按 `Scope` 自动分流，`/admin/*` 受 `router.admin.legacyCompat` 开关控制，新增 `/ops` 与 `/app` 快捷跳转 + 路由边界单测 | DP1-01, DP1-02 | 是 |
| DP1-04 | 平台 → 租户一次性跳转票据（`POST /platform/tenant/handoff` + `POST /tenant/site/handoffLogin`）、双端幂等迁移 `p22_dual_plane_handoff_{pgsql,mysql}.sql`（加 `/tenant/handoff` 按钮权限并合并至 `hotgo-pg.sql`）、操作日志固化代理审计元数据 + 集成测试 `DP01`～`DP08` | DP1-01～DP1-03 | 是 |
| DP1-05 | 前端双平面上下文与多窗口防串号：`web/src/utils/plane.ts`（`PLATFORM__` / `TENANT__` localStorage 与 `TENANT_HANDOFF__` sessionStorage 隔离）、Axios 动态前缀、`handoff.vue` 落地页、租户列表「进入租户（新窗口）」支持选超管/只读模式、顶栏代理警示条与 `web/.env.development` 代理 | DP1-03, DP1-04 | 是 |
| DP1-06 | 架构体检升级为 8 条规则：新增 `ARCH-08`（双面边界隔离，禁止业务插件/CRUD 注册进 `/platform`，禁止平台控制器注册进 `/tenant`）+ 单测；同步 `AGENTS.md`（≤ 260 行）与 Skills 明确双面研发铁律 | DP1-03 | 是 |
| DP1-07 | 全量 Gate DP1-C 门禁验收（`check-arch.sh` 8/8 PASS + `test-tenant.sh --fresh` ≥ 890 且 0 FAIL + `go build` + `pnpm build` + `git diff --check`）、归档 `evidence/dp1/` 并更新本文件与 `README.md` | DP1-01～DP1-06 | 是 |

**执行铁律**：
1. 一次只推进 1 个任务：读前置文件 → 先写测试（TDD）→ 最小清晰实现 → 跑 Gate 门禁 → 写 evidence 到 `docs/framework-upgrade/evidence/dp1/<YYYY-MM-DD>_<task-id>.log` 并勾完 §5.2 清单 → 更新 §6 进度表再进下一任务。
2. **禁止新增任何第三方 Go / npm 依赖**；严禁修改 `p1`～`p21` 已发布迁移与 `server/resource/generate/default/**`；严禁直连开发库写数据、严禁 `t.Skip` 掩盖失败。
3. **关于 `internal/library/` 授权边界（遵守 `AGENTS.md` §8）**：本 Goal **仅授权**以下 2 处最小、向后兼容扩展：
   - `server/internal/library/token/token.go`：新增 `LoginHandoff`（`bind = false`）并在 `parseLoginUser`/`ParseLoginUser` 中对 `ImpersonatedBy > 0` 的代理会话跳过单端 `bindKey` 校验与覆写，避免平台进入租户时踢掉真实客户（+ 单测）；
   - `server/internal/library/addons/module.go`（或同包路由前缀函数）：支持按 `Scope` 为插件生成 `/platform/<addon>` 或 `/tenant/<addon>` 前缀（保持既有 `RouterPrefix` 签名 100% 向后兼容）。
   除此之外严禁修改 `internal/library/` 下其他文件。

---

## 1. 目标架构全景

### 1.1 双面路由与控制器归属清单

| 维度 | 平台控制面（`/platform/*`） | 租户业务面（`/tenant/*`） | 旧兼容面（`/admin/*`） |
|---|---|---|---|
| **入口中间件** | `PlatformAuth`（强制 `tenant_id == 0 && company`） | `TenantAuth`（强制 `tenant_id > 0` 且租户启用未到期） | 既有 `AdminAuth`（由 `router.admin.legacyCompat` 控制，缺省 `true`） |
| **公共无鉴权接口** | `common.Site`（登录、验证码、站点配置、Ping） | `common.Site`（租户登录、选租户、`handoffLogin` 票据兑换、配置、Ping） | 既有 `common.Site` |
| **治理与运维控制器** | `sys.Tenant`（含 `Handoff`）、`sys.Package`、`sys.Addons`、`sys.AiCode`、`sys.GenCodes`、`sys.Cron`、`sys.CronGroup`、`sys.Blacklist`、`sys.ServeLicense`、`sys.ServeLog`、`sys.SmsLog`、`admin.Monitor`、`admin.Menu` | **严禁注册**（物理不存在 + `TenantAuth` 二次拦 `IsPlatformOnlyPermission`） | 保持兼容 |
| **租户组织与基础服务** | 平台自身：`common.Console/Upload/Ems/Sms/Wechat`、`sys.Config/DictType/DictData/Attachment/Provinces/Log/LoginLog`、`admin.Member/Role/Dept/Notice/Post` | 租户自身：`common.SiteAuth/Console/Upload/Ems/Sms/Wechat`、`sys.Config/DictType/DictData/Attachment/Provinces/Log/LoginLog`、`admin.Member/Role/Dept/Notice/Post/Order/CreditsLog/Cash`、`pay.Refund` | 保持兼容 |
| **业务模块 & 代码生成路由** | 仅 `Scope == platform` 的插件与 `PlatformOnlyModules` 登记项（如 `sys.Package`、`sys.AiCode`） | **全部 `Scope == tenant | account` 业务插件 + 全部业务 `genrouter` 路由** | 保持兼容 |

### 1.2 浏览器多窗口 Storage 隔离矩阵

| 打开方式 | URL 特征 | 识别平面 | API 前缀 | Token 存储介质与前缀 | 是否与平台窗口串号 |
|---|---|---|---|---|---|
| 平台管理端 | `/ops` → `/admin/?plane=platform#/login`（开发 `8001/?plane=platform#/login`） | `platform` | `/platform` | `localStorage` + `PLATFORM__` | 独立 |
| 租户常规登录 | `/app` → `/admin/?plane=tenant#/login`（开发 `8001/?plane=tenant#/login`） | `tenant` | `/tenant` | `localStorage` + `TENANT__` | 与平台完全隔离 |
| 平台点「进入租户」新窗口 | `/admin/?plane=tenant&handoff=1#/handoff?ticket=...` | `tenant`（handoff） | `/tenant` | **`sessionStorage` + `TENANT_HANDOFF__`** | **每窗口独立，同时开平台 + 租户 A + 租户 B 零串号** |
| 历史旧链接 | `/admin/#/login`（无 `plane` 参数） | `legacy` | `/admin` | `localStorage`（原键） | 向后兼容 |

---

## 2. Definition of Done

全部勾选方可标记本 Goal `DONE`：

- [x] **DoD-1**：DP1-01～DP1-07 均为 `DONE`，每项均有 evidence 存于 `docs/framework-upgrade/evidence/dp1/<YYYY-MM-DD>_<task-id>.log`（含 §5.2 安全清单勾选）。
- [x] **DoD-2**：`PlatformAuth` 与 `TenantAuth` 已落地并有纯单测覆盖：租户调 `/platform/*` 必 403、平台调 `/tenant/*` 必 403、平台专属路径在 `/tenant/*` 必 403、`readonly` 代理写拦截、`super` 代理写放行。
- [x] **DoD-3**：`/platform/*` 与 `/tenant/*` 路由组拆分完成，路由单测验证业务路由不进 `/platform`、平台治理路由不进 `/tenant`；`router.admin.legacyCompat` 开关生效；`/ops`、`/app` 快捷跳转生效。
- [x] **DoD-4**：`p22_dual_plane_handoff_{pgsql,mysql}.sql` 双端幂等且已合并入 `hotgo-pg.sql`（`p1`～`p21` 零修改）；`POST /platform/tenant/handoff` 与 `POST /tenant/site/handoffLogin` 闭环落地（30s 一次性防重放、不踢掉真实客户单端会话、`super`/`readonly` 双模式、操作日志固化代理审计信息），`DP01`～`DP08` 集成测试全绿。
- [x] **DoD-5**：前端双平面上下文（`web/src/utils/plane.ts`）、三套 Storage 隔离、`/handoff` 落地页、租户列表「进入租户（新窗口）」弹窗（可选超管/只读）、顶栏代理警示条与 `web/.env.development` `/platform`+`/tenant` 代理全部完成，`cd web && pnpm build` 全绿。
- [x] **DoD-6**：`doctor.go` 新增 `ARCH-08`（双面边界隔离）并有单测，`bash scripts/check-arch.sh` 8/8 PASS 0 ERROR；`AGENTS.md`（≤ 260 行）与相关 Skills 已同步双面开发铁律。
- [x] **DoD-7**：Gate DP1-C 全绿：`bash scripts/check-arch.sh` 0 ERROR、`bash scripts/test-tenant.sh --fresh` 断言数 **≥ 890** 且 0 FAIL、`cd server && go build -o /dev/null .`、`cd web && pnpm build`、`git diff --check` 全绿；本文件 §6 与 `docs/framework-upgrade/README.md` 同步更新为 `DONE`。

---

## 3. 执行协议（适配 ZCode `/goal` 无人值守执行）

### 3.1 单任务循环（不得跳步）

```text
1. 完整阅读本任务「前置阅读」列出的全部文件
2. 先编写测试（TDD：先验证未实现前测试失败且失败原因准确）
3. 编写最小清晰实现（严禁顺手扩大改动面）
4. 运行本任务「验收断言」与对应 Gate 门禁命令
5. 逐项核对 §5.2 安全自查清单
6. 将输出与检查结论落盘至 docs/framework-upgrade/evidence/dp1/<YYYY-MM-DD>_<task-id>.log
7. 更新本文件 §6 进度表后再进入下一任务
```

### 3.2 门禁点（Gate Checkpoints）

| 门禁 | 触发时机 | 必跑命令 | 通过标准 |
|---|---|---|---|
| **Gate DP1-A** | DP1-01～DP1-04、DP1-06 每完成一项后 | `bash scripts/check-arch.sh` + 对应包 `cd server && go test -v <pkg> -count=1` + `cd server && go build -o /dev/null .` | 0 ERROR、对应单测全部 PASS、编译通过 |
| **Gate DP1-B** | DP1-05 完成后 | `cd web && pnpm build` + `bash scripts/check-arch.sh` | 前端零报错构建、ARCH-06 0 ERROR |
| **Gate DP1-C** | DP1-07 最终验收 | `bash scripts/check-arch.sh` + `bash scripts/test-tenant.sh --fresh` + `cd server && go build -o /dev/null .` + `cd web && pnpm build` + `git diff --check` | `check-arch` 8/8 PASS（0 ERROR）、`--fresh` PASS ≥ 890 且 FAIL=0、前后端构建全绿 |

---

## 4. 任务卡详规

### DP1-01：双面模型、常量、代理会话 Token 与配置基础

- **前置阅读**：
  - `server/internal/consts/app.go`
  - `server/internal/consts/tenant.go`
  - `server/internal/model/context.go`
  - `server/internal/library/token/token.go`（第 60～265 行）
  - `server/utility/simple/router.go`（或 `grep -rn "func RouterPrefix" server/utility/simple/`）
  - `server/manifest/config/config.example.yaml`（`router:` 段）
- **实现要求**：
  1. 在 `server/internal/consts/app.go` 新增 `AppPlatform = "platform"`、`AppTenant = "tenant"`；在 `server/internal/consts/tenant.go` 新增 `HandoffModeSuper = "super"`、`HandoffModeReadonly = "readonly"`、一次性票据缓存键前缀 `CacheTenantHandoffPrefix = "tenant:handoff:"` 与 TTL `TenantHandoffTTL = 30 * time.Second`。
  2. 在 `server/internal/model/context.go` 的 `Identity` 结构体追加 3 个可选字段（`omitempty`，零值 100% 兼容既有 Token）：
     - `ImpersonatedBy int64`（`json:"impersonatedBy,omitempty"`，发起代理进入的平台成员 ID，0 表示非代理）
     - `ImpersonatorName string`（`json:"impersonatorName,omitempty"`，发起代理的平台账号名）
     - `ImpersonateMode string`（`json:"impersonateMode,omitempty"`，`super` / `readonly`）
  3. 在 `server/internal/library/token/token.go`（本 Goal 显式授权最小扩展）：
     - 新增 `LoginHandoff(ctx context.Context, user *model.Identity) (string, int64, error)`：校验 `user.ImpersonatedBy > 0` 后调用 `issue(ctx, user, SessionActive, false)`（不写单端 `bindKey`，绝不踢掉真实租户管理员）；
     - 在 `parseLoginUser` 与 `ParseLoginUser` 自动续期中：当 `claims.Identity.ImpersonatedBy > 0` 时，跳过单端 `bindKey` 覆盖校验与 `bindKey` 续期写回（保留 `SessionActive`、`AuthVersion`/`MemberVersion` 与过期/登出校验）。
  4. 核对 `simple.RouterPrefix` 对 `AppPlatform`（默认 `/platform`）与 `AppTenant`（默认 `/tenant`）的回退逻辑，并在 `server/manifest/config/config.example.yaml` 的 `router:` 段补充 `platform`、`tenant` 与 `admin.legacyCompat: true` 配置示例及注释。
  5. 新增纯单元测试 `server/internal/library/token/handoff_token_test.go`：验证单端模式（`MultiLogin=false`）下，客户先登录 → 平台 `LoginHandoff` 签发代理 Token → 客户原 Token 仍有效、代理 Token 也有效、代理 Token 登出不影响客户原 Token。
- **禁止项**：
  - 禁止改动 `token.Login`/`token.Logout` 原有签名或破坏既有普通单端互踢语义；
  - 禁止修改本地私有 `server/manifest/config/config.yaml`。
- **验收断言**：
  - `cd server && go test -v ./internal/library/token/... ./internal/consts/... -count=1` 全绿；
  - Gate DP1-A 通过。

---

### DP1-02：后端双面入口中间件（`PlatformAuth` & `TenantAuth`）

- **前置阅读**：
  - `server/internal/logic/middleware/admin_auth.go`
  - `server/internal/logic/middleware/init.go`
  - `server/internal/service/middleware.go`
  - `server/internal/logic/admin/site.go`（检查租户状态校验 `EnsureTenantUsable` 或类似方法）
- **实现要求**：
  1. 在 `server/internal/logic/middleware/` 新增 `dual_plane_auth.go`，在 `server/internal/service/middleware.go` 注册 `PlatformAuth(r *ghttp.Request)` 与 `TenantAuth(r *ghttp.Request)`：
     - **`PlatformAuth(r)`**：
       - 剥离 `simple.RouterPrefix(ctx, consts.AppPlatform)` 前缀得 `path`；
       - 免登录白名单（复用 `IsExceptLogin` 规则，兼容 `AppPlatform` 与 `AppAdmin` 公共免登录路径如 `/site/ping`、`/site/config`、`/site/loginConfig`、`/site/accountLogin`、`/site/mobileLogin`、`/site/captcha` 等）；
       - 执行 `DeliverUserContext(r)` 并校验 `user != nil && user.App == consts.AppAdmin`；
       - **强制入口隔离**：若 `!contexts.IsPlatform(ctx) || user.DeptType != consts.DeptTypeCompany`，立即返回 `gcode.CodeSecurityReason`（`"该入口仅限平台管理员访问"`），任何租户身份无法进入 `/platform/*`；
       - 走 `IsExceptAuth` 与 `service.AdminRole().Verify(ctx, path, r.Method)` 权限校验。
     - **`TenantAuth(r)`**：
       - 剥离 `simple.RouterPrefix(ctx, consts.AppTenant)` 前缀得 `path`；
       - 免登录白名单（包含 `/site/handoffLogin` 及租户登录前必需路由）；
       - 执行 `DeliverUserContext(r)` 并校验 `user != nil && user.App == consts.AppAdmin`；
       - **强制入口隔离**：若 `user.TenantId <= 0`（含平台 `tenant_id == 0`），立即返回 `gcode.CodeSecurityReason`（`"租户业务入口仅允许真实租户身份访问，请使用租户账号或从平台「进入租户」打开"`）；
       - **纵深双保险**：若 `consts.IsPlatformOnlyPermission(path)`，立即返回 `gcode.CodeSecurityReason`；
       - **代理只读守卫**：若 `user.ImpersonateMode == consts.HandoffModeReadonly` 且为写方法（`POST`/`PUT`/`PATCH`/`DELETE`），拒绝写入；若 `user.ImpersonateMode == consts.HandoffModeSuper`，放行租户超管操作；
       - 走 `IsExceptAuth` 与 `service.AdminRole().Verify(ctx, path, r.Method)` 权限校验。
  2. 抽出可单测的纯策略判定函数（如 `validatePlatformPlaneUser` / `validateTenantPlaneRequest`），编写 `server/internal/logic/middleware/dual_plane_auth_test.go` 覆盖全部正反向用例。
- **禁止项**：
  - 禁止破坏既有 `AdminAuth` 中间件逻辑（保持 882 断言 100% 兼容）。
- **验收断言**：
  - `cd server && go test -v ./internal/logic/middleware/ -run "TestPlatformAuth|TestTenantAuth|TestDualPlane" -count=1` 全绿；
  - Gate DP1-A 通过。

---

### DP1-03：双面路由拆分、插件路由分流与入口快捷跳转

- **前置阅读**：
  - `server/internal/router/admin.go`
  - `server/internal/router/genrouter/init.go` 及 `server/internal/router/genrouter/*.go`
  - `server/internal/library/addons/module.go`（搜索 `RouterPrefix`）
  - `server/internal/controller/home/base/site.go`、`redirect.go`
  - `server/api/home/base/site.go`
- **实现要求**：
  1. 在 `server/internal/router/` 新增 `dual_plane.go`，并在 `Admin(ctx, group)` 中按顺序注册：
     - **`Platform(ctx, group)`**（前缀 `/platform`）：绑定 `common.Site` + `PlatformAuth` + 平台治理/运维/自身基础控制器（详见 §1.1 表格）+ 平台域 `genrouter` 项（如 `sys.Package`、`sys.AiCode`，可在 `genrouter` 拆出 `PlatformLoginRequiredRouter` 或按控制器列表明确绑定）；**绝对不绑定 `curd_demo`、`normal_tree_demo`、`option_tree_demo`、`test_category` 等业务路由**。
     - **`Tenant(ctx, group)`**（前缀 `/tenant`）：绑定 `common.Site` + `TenantAuth` + 租户工作区与组织基础控制器（详见 §1.1 表格，**严禁绑定** `sys.Tenant`/`sys.Package`/`sys.Addons`/`sys.AiCode`/`sys.GenCodes`/`sys.Cron`/`sys.CronGroup`/`sys.Blacklist`/`sys.ServeLicense`/`admin.Monitor`/`admin.Menu`）+ `genrouter` 全部租户/账号域业务路由。
     - **旧 `/admin/*` 兼容组**：读取 `g.Cfg().MustGet(ctx, "router.admin.legacyCompat", true).Bool()`，为 `true` 时保持既有 `/admin` 路由注册，为 `false` 时关闭旧 `/admin` API 路由。
  2. 在 `server/internal/library/addons/`（本 Goal 显式授权最小扩展）新增 `PlaneRouterPrefix(ctx context.Context, scope, name string) string`（`scope == platform` → `/platform/<name>`，`tenant`/`account` → `/tenant/<name>`），保留原有 `RouterPrefix` 签名完全不变。
  3. 在 `server/internal/controller/home/base/` 新增 `/ops`（302 跳转 `/admin/?plane=platform#/login`）与 `/app`（302 跳转 `/admin/?plane=tenant#/login`）两个便捷入口路由；保持 `/` 原行为不变（兼容既有冒烟）。
  4. 新增路由归属单测 `server/internal/router/dual_plane_router_test.go`：构造独立 `*ghttp.Server` 注册双面路由，断言 `/platform/tenant/*` 存在、`/tenant/tenant/*` 不存在、`/tenant/package/*` 不存在、`/tenant/member/*` 存在、`/platform/curdDemo/*` 不存在。
- **禁止项**：
  - 禁止修改 `server/resource/generate/default/**` 代码生成模板；
  - 禁止破坏 `genrouter.Register` 已有外部签名。
- **验收断言**：
  - `cd server && go test -v ./internal/router/... -count=1` 全绿；
  - Gate DP1-A 通过。

---

### DP1-04：一次性跳转票据（Handoff Ticket）、`p22` 双端迁移与代理审计日志

- **前置阅读**：
  - `server/api/admin/tenant/tenant.go`
  - `server/api/admin/common/site.go`
  - `server/internal/controller/admin/sys/tenant.go`
  - `server/internal/controller/admin/common/site.go`
  - `server/internal/logic/sys/tenant.go`
  - `server/internal/logic/admin/site.go`（登录签发逻辑）
  - `server/internal/logic/sys/log.go`（`AnalysisLog`）
  - `server/storage/data/migrate/p18_ai_code_menu_pgsql.sql`（参考幂等按钮迁移写法）
- **实现要求**：
  1. **双端幂等迁移 `p22_dual_plane_handoff_{pgsql,mysql}.sql`**：
     - 在 `system_tenant`（租户管理）下幂等新增按钮菜单 `title='进入租户(新窗口)'`、`name='system_tenant_handoff'`、`type=3`、`permissions='/tenant/handoff'`、`status=1`，并正确计算 `pid`/`level`/`tree`；
     - 同步追加到 `server/storage/data/hotgo-pg.sql` 末尾；严格不触碰 `p1`～`p21`。
  2. **签发票据 `POST /platform/tenant/handoff`**（同步遵循分层铁律 `api → controller → service → logic`）：
     - `api/admin/tenant/tenant.go` 新增 `HandoffReq`（`path:"/tenant/handoff" method:"post"`）与 `HandoffRes`；
     - Logic 校验：必须 `hgorm.RequirePlatformIdentity(ctx, "签发租户跳转票据")` 且 `service.AdminMember().VerifySuperId(ctx, contexts.GetUserId(ctx))`；校验目标 `TenantId > 0`、租户存在/启用/未到期；校验 `Mode` 仅允许 `super` / `readonly`（默认 `super`）；
     - 查询目标租户下启用的租户超管成员（`dept.type = 'tenant'` 且 `status = 1`，优先最早创建/角色排序靠前的成员），若不存在返回明确错误；
     - 使用 `crypto/rand` 生成 32 字节 hex 票据，以 `consts.TenantHandoffTTL`（30s）存入 `cache.Instance()`；写入审计日志 `g.Log().Infof`；返回 `{ ticket, targetTenantId, targetTenantName, mode, expiresIn: 30 }`。
  3. **兑换票据 `POST /tenant/site/handoffLogin`**（位于 `common.Site`，免登录白名单）：
     - `api/admin/common/site.go` 新增 `HandoffLoginReq`（`path:"/site/handoffLogin" method:"post"`）与 `HandoffLoginRes`（嵌入标准 `adminin.LoginModel` 并附 `ImpersonatedBy`/`ImpersonatorName`/`ImpersonateMode`/`TenantName`）；
     - 消费票据时先取后立刻 `cache.Instance().Remove`（保证一次性防重放；使用进程/分布式锁防并发重放）；无效/过期直接拒绝；
     - 二次校验目标租户启用未到期、目标成员启用；按该成员构造 `model.Identity` 并写入 `ImpersonatedBy`/`ImpersonatorName`/`ImpersonateMode`，调用 `token.LoginHandoff(ctx, identity)` 签发真实租户 Token！
  4. **代理操作审计固化**：
     - 在 `server/internal/logic/sys/log.go` 的 `AnalysisLog` 中：当 `user != nil && user.ImpersonatedBy > 0` 时，在 `headerData`（或日志 `Tags`/字段）中注入非敏感代理审计标识（如 `X-Impersonated-By`、`X-Impersonator-Name`、`X-Impersonate-Mode`），确保平台超管以 `super` 模式在租户内的每一笔操作均可溯源审计！
  5. **编写集成测试 `server/internal/logic/sys/tenant_handoff_test.go`（`DP01`～`DP08`）**：
     - 必须遵守 verify/test DB 守卫（禁止连开发库 `firego` 写数据）；
     - 覆盖：非平台拒签、非超管拒签、停用/过期租户拒签、正常签发并兑换成功获得目标租户 Token（`TenantId == targetTenantId` 且带代理字段）、票据二次重放被拒、过期票据被拒、单端模式下不踢掉真实客户会话、代理写操作日志固化审计标识。
- **禁止项**：
  - 禁止修改 `p1`～`p21` 迁移；
  - 禁止把 `ticket` 通过后端日志明文打印（日志只记 `targetTenantId`/`operatorMemberId`/`mode`）。
- **验收断言**：
  - `bash scripts/check-arch.sh` 0 ERROR；
  - `p22` PG/MySQL 双端成对且幂等；
  - Gate DP1-A 通过（集成测试随 `--fresh` 验证通过）。

---

### DP1-05：前端双平面上下文、多窗口防串号与新窗口「进入租户」UI

- **前置阅读**：
  - `web/src/utils/Storage.ts`
  - `web/src/store/mutation-types.ts`
  - `web/src/store/modules/user.ts`
  - `web/src/utils/http/axios/index.ts`
  - `web/src/router/index.ts`、`web/src/router/router-guards.ts`
  - `web/src/views/login/index.vue`、`web/src/views/login/login/form.vue`
  - `web/src/views/system/tenant/index.vue`、`web/src/api/tenant/index.ts`
  - `web/src/layout/index.vue`（检查现有代管警示条位置）
  - `web/.env.development`
- **实现要求**：
  1. **新增 `web/src/utils/plane.ts`**：
     - `getAppPlane(): 'platform' | 'tenant' | 'legacy'`：解析 URL query `plane=platform|tenant`（并记住当前 tab 的 `sessionStorage` 防止 hash 跳转丢失）；无参数时返回 `'legacy'` 兼容旧 `/admin` 入口；
     - `isHandoffSession(): boolean`：检测 URL query `handoff=1` 或当前 tab `sessionStorage` 中代理标记；
     - `getPlaneApiPrefix(): string`：`platform` → `'/platform'`、`tenant` → `'/tenant'`、`legacy` → `globSetting.urlPrefix`（`'/admin'`）；
     - `createPlaneStorage()`：
       - `isHandoffSession()` → `createStorage({ prefixKey: 'TENANT_HANDOFF__', storage: sessionStorage })`；
       - `plane === 'platform'` → `createStorage({ prefixKey: 'PLATFORM__', storage: localStorage })`；
       - `plane === 'tenant'` → `createStorage({ prefixKey: 'TENANT__', storage: localStorage })`；
       - `plane === 'legacy'` → 复用原 `storage`（零破坏旧会话）。
     - 导出 `buildTenantHandoffUrl(ticket: string): string`：自动适配开发（`/?plane=tenant&handoff=1#/handoff?ticket=...`）与生产单二进制（`/admin/?plane=tenant&handoff=1#/handoff?ticket=...`）。
  2. **接入 Axios 与 UserStore**：
     - `web/src/utils/http/axios/index.ts` 的请求前缀改用 `getPlaneApiPrefix()`；清理登录会话时使用 `planeStorage`；
     - `web/src/store/modules/user.ts` 的 Token/UserInfo 读写切换到 `planeStorage`，新增 `impersonatorName`、`impersonateMode`、`tenantName` 状态与 `HandoffLogin(ticket)` action；
     - 代理模式下（`impersonateMode` 非空），不再注入旧的 `X-Tenant-Id` 覆盖头（因为当前 Token 本身就是目标租户真实 Token！）。
  3. **新增 `/handoff` 落地页 `web/src/views/login/handoff.vue`** 并在 `web/src/router/index.ts`、`router-guards.ts` 放行免登录访问：
     - 解析 query `ticket`，调用 `userStore.HandoffLogin(ticket)`，成功后加载用户信息并跳转工作台首页；失败时用 Naive UI `<n-result>` 展示清晰错误原因与「关闭窗口」按钮（遵循前端红线：无内联 style，使用 scoped CSS）。
  4. **升级「租户管理 → 进入租户」交互**（`web/src/views/system/tenant/index.vue` + `web/src/api/tenant/index.ts`）：
     - 按钮权限 `hasPermission(['/tenant/handoff'])`；
     - 点击弹出 Naive UI 确认框，提供模式单选：**「租户超管模式（可代操作，全量审计）」**（默认）与 **「只读排查模式（禁止写入）」**；
     - 确认后调用 `POST /tenant/handoff`（平台平面下自动走 `/platform/tenant/handoff`），拿到 `ticket` 后通过 `window.open(buildTenantHandoffUrl(res.ticket), '_blank', 'noopener')` 在**新窗口打开目标租户**，原平台窗口保持不变！
  5. **顶栏代理横幅与登录页平面标识**：
     - 在布局顶部（复用或并列现有警示条位置），当 `userStore.impersonateMode` 非空时展示醒目提示条：「平台超管【{{ impersonatorName }}】代理进入【{{ tenantName }}】（{{ modeLabel }}）」+「退出并关闭窗口」按钮（调用登出清理本标签页 `sessionStorage` 并 `window.close()`）；
     - 登录页根据 `getAppPlane()` 显示副标题（「平台控制面」vs「租户业务工作台」），且仅在开发环境提供一键切换另一平面的便捷链接。
  6. **更新 `web/.env.development`**：在 `VITE_PROXY` 中新增 `["/platform","http://127.0.0.1:8000/platform"]` 与 `["/tenant","http://127.0.0.1:8000/tenant"]`。
- **禁止项**：
  - 严格遵守前端四条红线（仅用 `http.request`、仅用 Naive UI、禁止内联 `style`、字典走 `useDictStore`）；
  - 禁止新增任何 npm 依赖。
- **验收断言**：
  - `cd web && pnpm build` 0 错误通过；
  - `bash scripts/check-arch.sh`（含 `ARCH-06`）0 ERROR；
  - Gate DP1-B 通过。

---

### DP1-06：新增架构规则 `ARCH-08`（双面边界门禁）与规范同步

- **前置阅读**：
  - `server/utility/aikit/doctor.go`
  - `server/utility/aikit/doctor_test.go`
  - `server/utility/aikit/inspect.go`
  - `AGENTS.md`
  - `.agents/skills/firego-new-module/SKILL.md`
  - `.agents/skills/firego-crud-codegen/SKILL.md`
- **实现要求**：
  1. 在 `server/utility/aikit/doctor.go` 新增第 8 条架构规则 **`ARCH-08`（双面边界隔离）**：
     - 扫描 `server/internal/router/` 下的租户路由注册函数（`Tenant`），若绑定了任何平台专属控制器（`sys.Tenant`、`sys.Package`、`sys.Addons`、`sys.AiCode`、`sys.GenCodes`、`sys.Cron`、`sys.CronGroup`、`sys.Blacklist`、`sys.ServeLicense`、`admin.Monitor`、`admin.Menu`），直接报 ERROR；
     - 扫描 `server/internal/router/` 下的平台路由注册函数（`Platform`），若误绑了租户业务演示/业务控制器或通用业务 `genrouter.LoginRequiredRouter`（非平台白名单），直接报 ERROR；
     - 扫描 `server/addons/*`（`Scope != platform`）的路由文件，禁止硬编码或注册到 `/platform` 路由前缀。
  2. 在 `server/utility/aikit/doctor_test.go` 补充 `TestArch08DualPlaneBoundary` 正反例单测（合法通过 + 违规精准报错）。
  3. 同步更新 `AGENTS.md`（总行数保持 **≤ 260 行**）与 `.agents/skills/firego-{new-module,crud-codegen}/SKILL.md`：明确写入 **「双面开发铁律：平台治理走 `/platform`，全部租户业务研发与 AI 调试一律在 `/tenant`（真实租户 `tenant_id > 0`）下进行，禁止在平台端开发或验证业务」**。
- **禁止项**：
  - 禁止让 `AGENTS.md` 超过 260 行。
- **验收断言**：
  - `cd server && go test -v ./utility/aikit/... -count=1` 全绿；
  - `bash scripts/check-arch.sh` 输出 8 条规则 0 ERROR；
  - `wc -l AGENTS.md` ≤ 260；
  - Gate DP1-A 通过。

---

### DP1-07：全量回归门禁验收（Gate DP1-C）、证据归档与文档同步

- **前置阅读**：
  - `scripts/test-tenant.sh`
  - `docs/framework-upgrade/README.md`
  - 本文件 §2 DoD 与 §6 进度表
- **实现要求**：
  1. 将 `./internal/library/token/` 与 `./internal/router/` 纳入 `scripts/test-tenant.sh` 的 `PKGS` 清单，确保双面路由、代理 Token 与 Handoff 集成测试全部进入全量回归。
  2. 运行 **Gate DP1-C** 全部命令并落盘至 `docs/framework-upgrade/evidence/dp1/<YYYY-MM-DD>_DP1-07.log`：
     - `bash scripts/check-arch.sh`（8/8 PASS，0 ERROR）
     - `bash scripts/test-tenant.sh --fresh`（断言数 **≥ 890**，0 FAIL）
     - `cd server && go build -o /dev/null .`
     - `cd web && pnpm build`
     - `git diff --check`
  3. 核查红线：`p1`～`p21`、`server/resource/generate/default/**`、`go.mod`/`go.sum`/`web/package.json` 零修改；`internal/library/` 仅含本 Goal 授权的 2 处文件变更；未执行 `git commit` / `git push`。
  4. 更新本文件头部状态、§2 DoD 勾选、§6 进度表与 `docs/framework-upgrade/README.md` 为 `DONE`。
- **验收断言**：
  - DoD-1～DoD-7 全部满足，Gate DP1-C 全绿。

---

## 5. 测试规范与安全自查清单

### 5.1 测试纪律（强制）

1. **禁止 `t.Skip` 掩盖环境或断言失败**；DP1-01/02/03/06 新增单测必须为无 DB/无外网纯单测；DP1-04 写库集成测试（`DP01`～`DP08`）必须加 verify/test DB 守卫并通过 `scripts/test-tenant.sh --fresh` 执行。
2. **禁止直连开发库写数据**：严禁手工对本地开发库 `firego` 执行写 SQL。
3. **断言真实有效**：安全与隔离测试必须同时验证「正向放行」与「越权/重放/跨面拦截」。

### 5.2 每任务必勾安全自查清单（写入每份 evidence 日志末尾）

- [ ] 未新增任何第三方 Go / npm 依赖（`go.mod`/`go.sum`/`package.json` 零变更）
- [ ] 未修改任何已发布迁移文件（`p1`～`p21` 零变更）与代码生成模板（`server/resource/generate/default/**` 零变更）
- [ ] `internal/library/` 改动严格限定在本 Goal 授权的 2 处（`token/token.go` 与 `addons/` 路由前缀辅助函数）
- [ ] 一次性 Handoff 票据未在日志明文打印、具备 30s TTL 与防重放消费，且不踢掉真实客户单端登录态
- [ ] 未修改本地私有 `server/manifest/config/config.yaml`
- [ ] 对应任务 TDD 单测与 Gate 门禁命令全部真实执行并 PASS，无 `t.Skip`
- [ ] `bash scripts/check-arch.sh` 返回 0 ERROR

---

## 6. 执行进度表

| 任务 | 状态 | 完成日期 | 关键验证结果 | Evidence 日志 |
|---|---|---|---|---|
| DP1-01 | `DONE` | 2026-12-10 | Token/consts 单测 PASS；Gate A PASS；7/7 0 ERROR；go build PASS | [日志](evidence/dp1/2026-12-10_DP1-01.log) |
| DP1-02 | `DONE` | 2026-12-10 | 双面鉴权纯单测 18 子用例 PASS；Gate A PASS；go build PASS | [日志](evidence/dp1/2026-12-10_DP1-02.log) |
| DP1-03 | `DONE` | 2026-12-10 | 双面/legacy/插件/跳转路由测试 PASS；Gate A 与 go build PASS | [日志](evidence/dp1/2026-12-10_DP1-03.log) |
| DP1-04 | `DONE` | 2026-12-10 | DP01～DP08 PASS；fresh 897/0；PG/MySQL p22 双次幂等 PASS；Gate A PASS | [日志](evidence/dp1/2026-12-10_DP1-04.log) |
| DP1-05 | `DONE` | 2026-12-10 | 五套 Storage 隔离单测 PASS；pnpm build PASS；Gate B 0 ERROR | [日志](evidence/dp1/2026-12-10_DP1-05.log) |
| DP1-06 | `DONE` | 2026-12-10 | ARCH-08 正反例 PASS；check-arch 8/8 0 ERROR；AGENTS.md 240 行；go build PASS | [日志](evidence/dp1/2026-12-10_DP1-06.log) |
| DP1-07 | `DONE` | 2026-12-10 | Gate C 全绿：8/8 0 ERROR；fresh 897/0；go/pnpm build 与 diff-check PASS | [日志](evidence/dp1/2026-12-10_DP1-07.log) |

---

## 7. 明确非目标（Out of Scope，禁止在本 Goal 内顺手扩展）

1. **不拆微服务、不拆独立后端/前端 Git 仓库、不引入多数据库**（严格保持单仓单二进制）。
2. **不删除既有 `AdminAuth` / `X-Tenant-Id` 旧代管兼容逻辑**（避免破坏 882 条既有回归；旧 `/admin/*` 统一由 `router.admin.legacyCompat` 开关控制退场）。
3. **不在本 Goal 中重写菜单树表结构或批量改动已有业务页面 UI 风格**。
4. **不修改 `server/resource/generate/default/**` 模板**（模板是否切换默认路由前缀留待业务实战后按需演进）。
