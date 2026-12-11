# FireGo 代码生成器双面适配与路由修复可执行 Goal（UPG-DP2）

- **Goal ID**：`FG-UPG-DP2-2026Q4`
- **前置基线**：`main@988d007`（已完成 `UPG-DP1` 双面分离与 `UPG-QA1` 全量 E2E 加固，当前门禁 `check-arch.sh` 8/8 PASS、`test-tenant.sh --fresh` **982 PASS / 0 FAIL / 0 SKIP**）
- **目标**：修复代码生成器（CLI `gen addon` / CLI `gen crud` / Web 代码生成）在 `/platform` 与 `/tenant` 双面分离架构下的 3 个真实缺口，确保「新建插件 → 生成 CRUD → 双面路由分流 → 生产权限隔离」端到端开箱即用，不破坏任何既有功能与 `legacyCompat` 兼容。
- **执行原则**：先补失败测试（TDD RED）→ 最小化实现（GREEN）→ 全量门禁验真；**全程禁止 `git commit` / `git push`，禁止新增 Go/npm 依赖，禁止修改既有迁移 `p1`～`p26`**。

---

## 0. 显式 Goal 授权（覆盖 AGENTS.md 默认只读边界）

本 Goal 显式授权以下**最小范围**改动（其余只读文件继续严格遵守 `AGENTS.md`）：

1. 允许最小化修改 `server/resource/generate/default/curd/router.go.template`（仅按 `DataScope` 与 `IsAddon` 选择 `PlatformLoginRequiredRouter` 或 `LoginRequiredRouter`）。
2. 允许同步刷新 `server/resource/generate/default/addon/` 下的只读参考模板（`main.go.template`、`router/admin.go.template`、`router/genrouter/init.go.template`），使其与 `gen addon` CLI 的双面规范保持一致。
3. 允许最小化扩展 `server/internal/library/hggen/views/curd_data_scope.go`（新增插件 `Scope` 与表 `DataScope` 一致性校验，保持既有 `validateDataScope` / `validatePlatformMenuRegistry` 行为完全向后兼容）。

---

## 1. 背景与待修复的 3 个真实问题

1. **问题 A（生产雷区）：`genrouter.RegisterPlatform` 误挂 `service.Middleware().Develop`**
   - 位置：`server/internal/router/genrouter/init.go`
   - 现状：`RegisterPlatform` 绑定了 `service.Middleware().PlatformAuth, service.Middleware().Develop`，而 `Develop` 强制校验 `hggen.allowedIPs` 白名单。导致「套餐管理（`sys.Package`）」及未来所有平台面生成模块在生产非白名单 IP 下被误拦（`"当前IP[...]没有配置生成白名单！"`）。
   - 修复：`RegisterPlatform` 只挂 `service.Middleware().PlatformAuth`；移除硬编码白名单，改为由各平台模块自身 `init()` 追加到 `PlatformLoginRequiredRouter`。
2. **问题 B（主模块 `scope=platform` 404 + 跨面暴露）：`router.go.template` 未分流平台域**
   - 位置：`server/resource/generate/default/curd/router.go.template`、`server/internal/router/genrouter/init.go`
   - 现状：模板永远生成 `LoginRequiredRouter = append(...)`，新生成的 `scope=platform` 主模块表在 `/platform/*` 返回 **404**，反而被 `RegisterTenant` 挂进了 `/tenant/*`。
   - 修复：主模块 `DataScope == platform`（`!IsAddon`）生成到 `PlatformLoginRequiredRouter`；`RegisterTenant` 自动跳过所有已注册在 `PlatformLoginRequiredRouter` 的控制器（不再手写 `switch case`）；旧 `Register`（`/admin` 兼容）同时去重绑定 `LoginRequiredRouter` 与 `PlatformLoginRequiredRouter`。
3. **问题 C（插件双面 404）：`gen addon` CLI 仍生成旧单面 `/admin/<name>` 路由**
   - 位置：`server/utility/aikit/gen_addon.go`（`router/admin.go` 与 `router/genrouter/init.go`）
   - 现状：`gen addon` 生成的新插件只调用 `addons.RouterPrefix(ctx, consts.AppAdmin, ...)`，完全未调用 `addons.PlaneRouterPrefix(ctx, scope, name)` 与 `PlatformAuth`/`TenantAuth`。新插件再跑 `gen crud --addon <name>` 后，在 `/tenant/<name>/*` 和 `/platform/<name>/*` 全部 **404**。
   - 修复：对齐 `server/addons/hgexample/router/{admin.go,genrouter/init.go}`，生成 `genrouter.RegisterPlane(ctx, group, skeleton.Scope)` + `legacyCompat` 条件兼容注册；并在 `curd_data_scope.go` 补齐「插件 `Scope` 与表 `DataScope` 跨面冲突 fail-closed 校验」。

---

## 2. 执行任务卡（DP2-01 ～ DP2-05）

每个任务卡完成后须在 `docs/framework-upgrade/evidence/dp2/2026-12-11_<TASK-ID>.log` 留存命令输出、测试结果与检查项勾选（禁止 `SKIP` 与未勾选项）。

### DP2-01：重构主模块 `genrouter` 双面注册机制并移除 `Develop` 误拦

- **改动范围**：
  - `server/internal/router/genrouter/init.go`
  - `server/internal/router/genrouter/package.go`
  - `server/internal/router/genrouter/ai_code.go`
  - `server/internal/router/dual_plane_router_test.go`
- **实现要求**：
  1. `server/internal/router/genrouter/init.go`：
     - `PlatformLoginRequiredRouter []interface{}` 改为零值切片（不再硬编码 `sys.Package, sys.AiCode`），由各平台模块生成文件在 `init()` 中 `append`；
     - `RegisterPlatform(ctx, group)` 仅挂 `service.Middleware().PlatformAuth`（**删除 `service.Middleware().Develop`**），绑定 `PlatformLoginRequiredRouter...`；
     - `RegisterTenant(ctx, group)` 保留 `NoLoginRouter` + `TenantAuth`，绑定 `LoginRequiredRouter` 时通过辅助函数自动排除任何已出现在 `PlatformLoginRequiredRouter` 中的控制器（按实例相等/类型去重，消除硬编码 `switch`）；
     - `Register(ctx, group)`（旧 `/admin` 兼容入口）绑定 `NoLoginRouter`，在 `AdminAuth` 下去重绑定 `LoginRequiredRouter` 与 `PlatformLoginRequiredRouter`，确保 `legacyCompat=true` 行为不回退。
  2. `server/internal/router/genrouter/package.go` 与 `server/internal/router/genrouter/ai_code.go`：
     - 改为 `PlatformLoginRequiredRouter = append(PlatformLoginRequiredRouter, sys.Package)` / `sys.AiCode`。
     - 注意：确认 `sys.AiCode` 为只读工作台且在 `PlatformAuth` + `RequirePlatformIdentity` 保护下，原有 `TestDualPlaneRouterBoundaries`（`/platform/aiCode/inspect` 存在、`/tenant/aiCode/inspect` 不存在）保持全绿。
- **TDD 必测用例**（写入 `server/internal/router/dual_plane_router_test.go`）：
  1. `TestGenRouterPlatformDynamicDispatch`：动态向 `PlatformLoginRequiredRouter` 追加测试控制器（`t.Cleanup` 还原），验证 `/platform/<route>` 命中、`/tenant/<route>` 返回 404、`legacyCompat=true` 时 `/admin/<route>` 命中；
  2. `TestGenRouterPlatformNotBlockedByDevelopWhitelist`：配置 `hggen.allowedIPs=[]`（生产空开发白名单），请求 `GET /platform/package/list`，验证返回的是 `PlatformAuth` 未登录拦截（而非 `Develop` 中间件的 `"请配置生成白名单"`）；
  3. 既有 `TestDualPlaneRouterBoundaries` 与 `TestDualPlaneLegacyCompatibility` 全部通过。

---

### DP2-02：更新 CRUD 路由模板按域分流，并增加插件跨面 fail-closed 校验

- **改动范围**：
  - `server/resource/generate/default/curd/router.go.template`
  - `server/internal/library/hggen/views/curd.go`
  - `server/internal/library/hggen/views/curd_data_scope.go`
  - `server/internal/library/hggen/views/curd_render_three_scopes_test.go`
  - `server/internal/library/hggen/views/curd_generate_scope_test.go`（或新建 `curd_addon_scope_test.go`）
- **实现要求**：
  1. 更新 `server/resource/generate/default/curd/router.go.template`：
     - 当 `DataScope == "platform"` 且 `not IsAddon` 时，输出：
       ```go
       PlatformLoginRequiredRouter = append(PlatformLoginRequiredRouter, @{.templateGroup}.@{.varName}) // @{.tableComment}
       ```
     - 其他情况（主模块 `tenant`/`account`，或任意插件 `IsAddon == true`）输出：
       ```go
       LoginRequiredRouter = append(LoginRequiredRouter, @{.templateGroup}.@{.varName}) // @{.tableComment}
       ```
     - 注意模板变量路径对齐 `curd.go` 中 `options.Step.DataScope`（类型为 `DataScope`，确认 GoFrame `gview` 字符串比较 `eq .options.Step.DataScope "platform"` 或提供布尔辅助字段，必须用真实模板渲染单测验证，不得盲猜！）。
  2. 在 `curd_data_scope.go` 新增 `validateAddonDataScope(ctx, in)` 并在 `curd.go` 校验链中调用：
     - 当 `in.options.Step.IsAddon && in.In.AddonName != ""` 时解析目标插件的 `Scope`：
       - 先查已注册模块 `addons.TryGetModule(addonName)`；
       - 若未编译注册（例如刚执行 `gen addon` 尚未重编），则向上定位 `server/addons/<addonName>/main.go` 读取 `Skeleton.Scope` 声明（支持常量 `consts.ModuleScopePlatform/Tenant/Account` 与字符串字面量）；若文件不存在则给出明确错误提示（先执行 `gen addon`）。
     - 跨面一致性规则（fail-closed）：
       - 插件为 `platform` 域时，仅允许 `DataScope == platform` 的表；
       - 插件为 `tenant` 或 `account` 域时，禁止生成 `DataScope == platform` 的表（跨面报错并提示改用同域插件或主模块）。
- **TDD 必测用例**：
  1. `curd_render_three_scopes_test.go` 新增 `TestRenderRouterTemplateDualPlane`：使用真实 `router.go.template` 渲染 5 种组合：
     - 主模块 `platform` → 含 `PlatformLoginRequiredRouter = append`，不含 `LoginRequiredRouter = append`，`go/parser` 语法合法；
     - 主模块 `tenant` → 含 `LoginRequiredRouter = append`，不含 `PlatformLoginRequiredRouter`，`go/parser` 语法合法；
     - 主模块 `account` → 含 `LoginRequiredRouter = append`，`go/parser` 语法合法；
     - 插件 `platform` → 含 `LoginRequiredRouter = append`（防止插件内引用不存在的 `PlatformLoginRequiredRouter` 导致编译失败！），`go/parser` 语法合法；
     - 插件 `tenant` → 含 `LoginRequiredRouter = append`，`go/parser` 语法合法。
  2. 新增插件跨面校验单测：
     - `tenant` 插件 + `tenant` 表 → 放行；
     - `tenant` 插件 + `account` 表 → 放行；
     - `tenant` 插件 + `platform` 表 → 拒绝（返回明确中文错误）；
     - `platform` 插件 + `platform` 表 → 放行；
     - `platform` 插件 + `tenant` 表 → 拒绝（返回明确中文错误）；
     - 未编译落盘的新插件目录（仅存在 `addons/<tmp>/main.go`）→ 也能正确读取 `Scope` 并执行上述校验。

---

### DP2-03：升级 `gen addon` CLI 与插件参考模板全面支持双面路由

- **改动范围**：
  - `server/utility/aikit/gen_addon.go`
  - `server/utility/aikit/gen_addon_test.go`
  - `server/utility/aikit/doctor_dual_plane.go` & `server/utility/aikit/doctor_test.go`（按需加固 `ARCH-08`）
  - `server/resource/generate/default/addon/main.go.template`
  - `server/resource/generate/default/addon/router/admin.go.template`
  - `server/resource/generate/default/addon/router/genrouter/init.go.template`
- **实现要求**：
  1. 更新 `server/utility/aikit/gen_addon.go` 中生成的 `router/admin.go` 与 `router/genrouter/init.go`：
     - `router/admin.go`：
       ```go
       func Admin(ctx context.Context, group *ghttp.RouterGroup) {
       	skeleton := global.GetSkeleton()
       	genrouter.RegisterPlane(ctx, group, skeleton.Scope)
       	if !g.Cfg().MustGet(ctx, "router.admin.legacyCompat", true).Bool() {
       		return
       	}
       	genrouter.Register(ctx, group)
       }
       ```
     - `router/genrouter/init.go`：
       - 提供 `RegisterPlane(ctx context.Context, group *ghttp.RouterGroup, scope string)`：使用 `addons.PlaneRouterPrefix(ctx, scope, global.GetSkeleton().Name)`，按 `scope == consts.ModuleScopePlatform` 切换 `service.Middleware().PlatformAuth` / `service.Middleware().TenantAuth`，绑定 `NoLoginRouter` 与 `LoginRequiredRouter`；
       - 保留 `Register(ctx, group)` 用于 `legacyCompat=true` 的旧 `/admin/<name>` 过渡。
     - `NextSteps` 输出补充双面访问路径提示（`platform` 插件走 `/platform/<name>/...`，`tenant`/`account` 插件走 `/tenant/<name>/...`）。
  2. 同步更新 `server/resource/generate/default/addon/` 的 3 个参考模板，消除文档/模板漂移（`main.go.template` 补齐 `Scope` 与 `MenuRoot`，`router/admin.go.template` 与 `router/genrouter/init.go.template` 对齐 `RegisterPlane` + `legacyCompat`）。
  3. 检查 `ARCH-08`（`doctor_dual_plane.go`）：确保新建的 `platform`/`tenant`/`account` 插件通过 `check-arch.sh` 8/8 PASS，同时若某插件的 `router/admin.go` 与 `router/genrouter/init.go` 只注册了旧 `consts.AppAdmin` 而缺失 `PlaneRouterPrefix` / `RegisterPlane`，给出明确校验（验证不会误报任何合法插件）。
- **TDD 必测用例**（写入 `server/utility/aikit/gen_addon_test.go` & `server/utility/aikit/doctor_test.go`）：
  1. `TestGenAddonDualPlaneRouter`：分别对 `scope=tenant`、`scope=platform`、`scope=account` 执行 `GenAddon` 落盘到 `t.TempDir()`：
     - 验证 `router/admin.go` 与 `router/genrouter/init.go` 均通过 `go/parser` 语法解析；
     - 验证包含 `RegisterPlane`、`addons.PlaneRouterPrefix`、`PlatformAuth`、`TenantAuth`、`router.admin.legacyCompat`；
     - 验证 `RunDoctor(repo)` 返回 **0 ERROR**（8 条规则全部通过）。
  2. `TestGenAddonGeneratedCodeCompiles`：验证在真实模块上下文（或临时验证包/构建检查）中，生成的插件骨架代码无未定义符号、无未使用 import（**零编译错误**）。

---

### DP2-04：端到端真实验证（CLI + 双面路由冒烟 + Web 代码生成接口）

- **验证要求**（全部使用临时目录/事务回滚/即建即清，**不得在仓库和开发库遗留任何测试文件或测试数据**）：
  1. **CLI `gen addon` + `gen crud` 闭环验证**：
     - 运行 `cd server && go run main.go gen addon --name zzdp2 --label 双面验证 --scope tenant --dry-run --json`：确认返回 10 个文件、退出码 0、零落盘；
     - 运行 `cd server && go run main.go gen crud --table hg_sys_curd_demo --scope tenant --dry-run --json`：确认预览清单合法、无报错；
     - 在隔离单测中同时验证 `scope=platform` 表的 CRUD 渲染产物（`router.go` 走 `PlatformLoginRequiredRouter`，`web/api` 为相对路径 `/xxx/list`、`logic.go` 含 `RequirePlatformIdentity`）与 `scope=tenant` 表的 CRUD 渲染产物（`router.go` 走 `LoginRequiredRouter`，`web/api` 为相对路径）。
  2. **真实 HTTP 双面路由冒烟**：
     - 平台面 `GET /platform/genCodes/list` & `POST /platform/genCodes/preview` 正常鉴权；
     - 租户面 `GET /tenant/genCodes/list` 返回 **404**；
     - `hggen.allowedIPs=[]` 时，平台面 `GET /platform/package/list` 不被 `Develop` 白名单拦截。
  3. 确认 `git status` 无 `zzdp2`、`tmpgen` 或测试残留。

---

### DP2-05：规范同步、全量门禁复跑与证据归档

- **文档同步**：
  1. 检查 [AGENTS.md](../../AGENTS.md) §3 与 §5，确保主模块 `genrouter` 片段注明 `PlatformLoginRequiredRouter`（`platform` 域）与 `LoginRequiredRouter`（`tenant`/`account` 域）；
  2. 检查 [.agents/skills/firego-crud-codegen/SKILL.md](../../.agents/skills/firego-crud-codegen/SKILL.md) 与 [.agents/skills/firego-new-module/SKILL.md](../../.agents/skills/firego-new-module/SKILL.md)，同步双面 `genrouter` 与 `RegisterPlane` 说明；
  3. 更新 [docs/framework-upgrade/README.md](README.md) 中 `UPG-DP2` 状态为 `DONE`。
- **4 道必跑门禁（全部退出码 0，输出原样写入 `docs/framework-upgrade/evidence/dp2/2026-12-11_DP2-05.log`）**：
  1. `bash scripts/check-arch.sh`（8/8 PASS，0 ERROR）
  2. `PG_CONTAINER=yusponge-postgres PGUSER=yudao PGPASSWORD=Yudao@123456 bash scripts/test-tenant.sh --fresh`（断言数 **≥ 982**，**FAIL=0**，**SKIP=0**）
  3. `cd web && pnpm exec esno tests/plane.test.ts && pnpm exec esno tests/runtime-guards.test.ts && pnpm build`
  4. `cd server && go build -o /dev/null .`
  5. `git diff --check`（0 空白错误）

---

## 3. 完成判据（Definition of Done）

- [ ] `genrouter.RegisterPlatform` 已移除 `Develop` 中间件，生产非白名单 IP 访问 `/platform/package/list` 等平台生成路由不再被误拦
- [ ] `router.go.template` 已支持主模块 `platform` → `PlatformLoginRequiredRouter`、主模块 `tenant`/`account` 与插件 → `LoginRequiredRouter`
- [ ] `curd_data_scope.go` 已对插件内生成 CRUD 执行 `Addon.Scope` 与 `DataScope` 同面校验（fail-closed）
- [ ] `gen addon` CLI（及只读参考模板）已输出 `genrouter.RegisterPlane` + `addons.PlaneRouterPrefix` + `legacyCompat` 兼容逻辑，生成的新插件可直接在 `/tenant/<name>/*` 或 `/platform/<name>/*` 工作且通过 `doctor`
- [ ] 全量门禁全绿（`check-arch.sh` 8/8、`test-tenant.sh --fresh` PASS ≥ 982 / FAIL=0 / SKIP=0、`pnpm build`、`go build`）
- [ ] `docs/framework-upgrade/evidence/dp2/2026-12-11_DP2-01.log` ～ `DP2-05.log` 证据齐全，无未勾选项、无残留文件、未执行 `git commit` / `git push`
