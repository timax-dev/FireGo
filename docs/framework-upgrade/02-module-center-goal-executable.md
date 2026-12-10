# UPG-M1 可执行 Goal：模块中心、多租户模块配置与套餐闭环改造

> Goal ID：`FG-UPG-M1-2026Q4`
> 状态：`DONE`（M1-01～M1-08 连续执行完成，Gate M1-A～M1-E 全部通过）
> 制定日期：2026-12-10
> 设计依据：[01-module-center-design.md](01-module-center-design.md)
> 接入规范：[03-ai-module-integration-guide.md](03-ai-module-integration-guide.md)
> 适用代码：FireGo `v3.1.0`，GoFrame `v2.10.6`，分支 `main`
> 数据库口径：PostgreSQL 为验收库（必须通过 `scripts/test-tenant.sh --fresh` 独立验证库执行）；MySQL 迁移脚本同步维护

---

## 0. 一页结论

本 Goal 一次性完成 4 件事：① 清理历史“插件市场”包袱，落地干净的 **「系统设置 → 模块中心」**；② 补齐 **`hg_sys_addons_config` 多租户隔离与覆盖**（封堵跨租户越权篡改洞）；③ 打通 **HTTP + WebSocket + Cron/Queue 全链路免重启熔断与集群缓存广播**；④ 与 **「套餐管理」** 形成“按模块一键勾选 + 安全增量同步存量租户”闭环。共 **8 个任务、5 个门禁点**：

| 任务 | 一句话目标 | 依赖 | 可独立验证 |
|---|---|---|---|
| M1-01 | 扩展模块元数据（`Scope`/`MenuRoot`/`Repo`）、清理电商分组、补齐 `PlatformOnlyModules`、净化 `hgexample` 归属列样板 | 无 | 是 |
| M1-02 | 模块中心后端聚合接口（反查套餐/租户、修分页过滤 bug）、禁用 `/addons/build`、新增 `/addons/status`、`install.go` 走 `handler.Model` | M1-01 | 是 |
| M1-03 | 全链路运行期软启停熔断（HTTP 中间件无 panic + WS 事件路由 + Cron/Queue 守卫 + `ClusterSyncModuleRuntime` 集群广播） | M1-02 | 是 |
| M1-04 | `hg_sys_addons_config` 多租户安全加固与租户级覆盖（`p16` 迁移 + 移出共享表 + 平台默认/租户覆盖/越权与代管拦截） | M1-01 | 是 |
| M1-05 | 套餐管理后端闭环：`GET /package/moduleGroups` + `POST /package/syncToTenants`（按 `pid=0` 租户根角色幂等只增不减 + Casbin 集群刷新） | M1-01 | 是 |
| M1-06 | 菜单迁移 `p17_module_center_menu_{pgsql,mysql}.sql` + 种子同步（上架「模块中心」、停用旧 `/addons` 与 `develop_addons`、验子菜单不泄漏） | M1-02, M1-05 | 是 |
| M1-07 | 前端「系统设置 → 模块中心」干净页面 + 「套餐管理」按模块勾选 & 同步存量租户 + 「租户编辑」换套餐提示闭环 | M1-02, M1-05, M1-06 | 是 |
| M1-08 | `scripts/test-tenant.sh` `PKGS` 补录 `./internal/library/addons/...`、规范同步、全量 Gate M1-E 回归与证据收口 | M1-01～M1-07 | 是 |

**执行铁律：一次只推进一个任务；先写测试再实现；每个任务必须过验收断言与 §6 安全清单；门禁失败立即停并修复，严禁 `t.Skip`、注释断言、降低基线或连开发库绕过。**

---

## 1. Goal Statement

在不破坏任何既有租户隔离、全局账号 C 架构与既有 754+ 回归断言的前提下，一次性达成：

1. **后台界面干净**：隐藏旧顶级菜单「插件应用（`/addons`）」与「开发工具 → 插件管理」，在「系统设置」下提供干净的「模块中心（`/system/module`）」，彻底去除“在线创建插件 / 安装 / 更新 / 卸载（需重启）”交互。
2. **多租户安全无盲区**：补齐 `hg_sys_addons_config` 租户隔离与覆盖（封堵租户篡改全局配置的越权洞），覆盖只读代管态写拦截，净化 `hgexample` 样板的归属列暴露，确保 AI 参照样板零坏示范。
3. **免重启全链路熔断**：模块编译即默认可用；平台在「模块中心」停用/启用模块后，通过 `ClusterSyncModuleRuntime` 集群广播，在 HTTP、WebSocket、Cron/Queue 全链路即时生效，无需重启进程。
4. **模块与套餐双向闭环**：「模块中心」反查套餐与活跃租户数；「套餐管理」支持按模块一键勾选菜单子树，并支持将套餐菜单安全增量同步至存量租户（`dryRun` 预览、精准 `pid=0` 根角色定位、只增不减、幂等、Casbin 集群刷新）。

---

## 2. Definition of Done

全部勾选方可标记本 Goal `DONE`：

- [x] **DoD-1**：M1-01～M1-08 状态均为 `DONE`，每项均有对应的 evidence 日志文件（含 §6.2 安全清单勾选）。
- [x] **DoD-2**：所有新增单测与集成测试全部通过，无 `t.Skip` 掩盖失败、无注释断言、无恒真断言。
- [x] **DoD-3**：`scripts/test-tenant.sh` 的 `PKGS` 已包含 `./internal/library/addons/...`，`bash scripts/test-tenant.sh --fresh` 全部通过且总断言数 **≥ 754**（且高于基线）。
- [x] **DoD-4**：`hg_sys_addons_config` 多租户覆盖测试（租户读回退、租户写隔离不污染平台/他租户、平台域模块拒绝租户读写、代管只读拒绝写）全部 PASS。
- [x] **DoD-5**：全链路停用熔断测试（HTTP 中间件、WebSocket 事件路由、Cron/Queue 守卫、集群广播与 `RegisterResync`）全部 PASS。
- [x] **DoD-6**：`p16_addons_config_tenant_*.sql` 与 `p17_module_center_menu_*.sql` 双端（PG/MySQL）幂等可执行，已合并入 `hotgo-pg.sql`，且已发布迁移 `p1`～`p15` **零修改**。
- [x] **DoD-7**：`cd server && go build -o /dev/null .` 与 `cd web && pnpm build` 均零报错通过。
- [x] **DoD-8**：本文件 §7、[README.md](README.md)、[01-module-center-design.md](01-module-center-design.md)、[03-ai-module-integration-guide.md](03-ai-module-integration-guide.md) 与实际实现完全一致，无遗留 `TODO`。

---

## 3. 执行协议（适配 ZCode `/goal` 无人值守执行）

### 3.1 单任务循环（不得跳步）

```text
1. 完整阅读本任务「前置阅读」列出的所有文件与行号范围
2. 先编写测试（TDD：运行并确认未实现前的失败原因正确）
3. 编写最小清晰实现（严格遵循 AGENTS.md 后端分层与前端 Naive UI 规范）
4. 运行本任务「验收断言」与对应 Gate 门禁命令
5. 逐项核对 §6.2 安全自查清单
6. 将测试与门禁完整输出保存至 docs/framework-upgrade/evidence/m1/<YYYY-MM-DD>_<task-id>.log
7. 更新本文件 §7 进度表后，进入下一个任务
```

### 3.2 门禁点（Gate Checkpoints）

| 门禁 | 触发时机 | 必跑命令 |
|---|---|---|
| **Gate M1-A** | M1-01 完成 | `cd server && go test ./internal/consts/... ./internal/library/addons/... -count=1 -v` |
| **Gate M1-B** | M1-03 完成 | `cd server && go test ./internal/library/addons/... ./internal/logic/middleware/... ./internal/websocket/... ./internal/global/... -count=1 -v` |
| **Gate M1-C** | M1-05 完成 | `bash scripts/test-tenant.sh --fresh`（验证 `addons_config` 多租户覆盖 + 套餐模块分组 + 存量租户增量同步 + 既有回归全绿） |
| **Gate M1-D** | M1-07 完成 | `cd web && pnpm build` + `cd server && go build -o /dev/null .` |
| **Gate M1-E** | M1-08 完成 | `bash scripts/test-tenant.sh --fresh`（断言 ≥ 754，含 `addons` 包）+ `cd web && pnpm build` + `cd server && go build -o /dev/null .` |

### 3.3 停止条件（触发即停并上报，严禁硬绕）

- `scripts/test-tenant.sh --fresh` 断言数低于 754 或任一既有租户隔离/账号 C 架构用例失败；
- 发现改动需要修改任何**已发布迁移**（`p1_*`～`p15_*`）导致 checksum 变更；
- 需要新增第三方 Go/npm 依赖；
- 测试代码不得不连接开发库 `hotgo` 或对非测试库执行 DDL；
- 修改 `hg_sys_addons_config` 或 `hgexample` 导致既有业务代码无法编译且无法向后兼容。

---

## 4. 任务卡（M1-01 ～ M1-08）

---

### M1-01 模块元数据契约、字典收敛与 `hgexample` 样板净化

**目标**：建立模块声明单一事实来源，清理电商遗留分组，补齐平台专属菜单登记表，并清理 `hgexample` 样板中的归属列泄漏。

**前置阅读**：
- `server/internal/library/addons/module.go`（`Skeleton`、`RegisterModule`）
- `server/internal/consts/addons.go`（分组常量与字典选项）
- `server/internal/consts/tenant.go:36-125`（`PlatformOnlyModules`、`PlatformOnlyMenuNames`）
- `server/addons/hgexample/main.go`
- `server/addons/hgexample/model/input/sysin/tenant_order.go:82-123`
- `server/addons/hgexample/logic/sys/tenant_order.go:46-99`
- `server/internal/consts/tenant_platform_only_test.go`

**具体改动**：
1. `server/internal/library/addons/module.go`：
   - `Skeleton` 新增向后兼容字段：`Scope string`（`json:"scope"`）、`MenuRoot string`（`json:"menuRoot"`）、`Repo string`（`json:"repo"`）；
   - 新增纯函数 `NormalizeScope(scope string) (string, error)`：`""` 归一为 `"tenant"`，仅允许 `"platform"` / `"tenant"` / `"account"`，其余返回错误；
   - `RegisterModule` 调用 `NormalizeScope`：非法值直接 `panic`（fail-closed）；
   - 新增无 panic 查询方法 `TryGetModule(name string) (Module, bool)`。
2. `server/internal/consts/addons.go`：
   - 新增归属域常量（`ModuleScopePlatform = "platform"`、`ModuleScopeTenant = "tenant"`、`ModuleScopeAccount = "account"`）与字典注册 `moduleScopeOptions`；
   - 精简 `AddonsGroupOptions` 为 4 个通用工程分类（`1=业务模块`、`2=外部集成`、`3=平台扩展`、`4=开发示例`），保留既有常量符号兼容避免破坏编译；
   - 新增运行期状态字典 `addonsRuntimeStatus`（`1=启用`、`3=停用`）及缓存 Key 前缀常量 `CacheModuleRuntimeEnabledPrefix = "module:runtime:enabled:"`。
3. `server/internal/consts/tenant.go`：
   - `PlatformOnlyModules` 中 `/addons/` 项补齐 `MenuNames: []string{"system_module", "develop_addons"}`。
4. `server/addons/hgexample/main.go`：
   - 补齐 `Scope: consts.ModuleScopeTenant`、`MenuRoot: "hgexample"`、`Group: 4`（开发示例）。
5. **净化 AI 黄金样板 `hgexample/tenant_order`**：
   - `server/addons/hgexample/model/input/sysin/tenant_order.go`：移除 `TenantOrderListInp` 和 `TenantOrderExportModel` 中的 `TenantId`/`MerchantId`/`UserId`（**严禁**移除 `TenantOrderInsertFields`/`TenantOrderUpdateFields` 中的归属列，保持 `SaveTenant` 写入白名单完整）；
   - `server/addons/hgexample/logic/sys/tenant_order.go`：同步移除 `List` 中对 `in.TenantId`/`in.MerchantId`/`in.UserId` 的客户端过滤（归属隔离由 `handler.Model` 自动保障）。

**验收断言**：
- `NormalizeScope` 表驱动测试覆盖 `"" -> "tenant"`、三域合法值、非法值返回错误；
- `TryGetModule("not_exists")` 返回 `(nil, false)` 且不 panic；
- `IsPlatformOnlyMenuName("system_module") == true`、`IsPlatformOnlyMenuName("develop_addons") == true`、`consts/tenant_platform_only_test.go` 全绿；
- 反射断言 `sysin.TenantOrderListInp` 与 `sysin.TenantOrderExportModel` 不含 `TenantId`/`MerchantId`/`UserId` 字段，而 `TenantOrderInsertFields` 仍保留上述字段。

**测试文件**：
- 新增 `server/internal/library/addons/module_meta_test.go`（纯函数，无 DB）
- 扩充 `server/internal/consts/tenant_platform_only_test.go`

**证据**：`docs/framework-upgrade/evidence/m1/<date>_M1-01.log`

**回滚**：还原上述 5 个源文件与测试文件，无数据库变更。

---

### M1-02 模块中心后端聚合与状态管理接口

**目标**：将 `/addons/list` 改造为「模块中心」闭环反查接口，禁用 `/addons/build`，新增 `/addons/status`，并让 `install.go` 走统一 ORM 入口。

**前置阅读**：
- `server/internal/logic/sys/addons.go`
- `server/internal/model/input/sysin/addons.go`
- `server/api/admin/addons/addons.go`
- `server/internal/controller/admin/sys/addons.go`
- `server/internal/service/sys.go`（`ISysAddons` 接口）
- `server/internal/library/addons/install.go`

**具体改动**：
1. `server/internal/library/addons/install.go`：
   - `GetModel(ctx)` 改为通过 `handler.Model(dao.SysAddonsInstall.Ctx(ctx), &handler.Option{FilterAuth: false, SkipFilterTenant: true})` 访问（统一入口，`hg_sys_addons_install` 已在共享表白名单）；
   - 新增 `SetRuntimeStatus(ctx context.Context, m Module, status int) error`：事务内 upsert `hg_sys_addons_install`（按 `name` 存在则更新 `status`/`version`，不存在则插入）。
2. `server/internal/model/input/sysin/addons.go`：
   - 新增 `ModulePackageRef`：`{ Id int64, Name string, Code string }`；
   - `AddonsListModel` 新增 `ScopeName string`、`RoutePrefix string`、`Enabled bool`、`MenuId int64`、`MenuCount int`、`Packages []*ModulePackageRef`、`TenantCount int64`；
   - `AddonsListInp` 新增 `Scope string`、`Enabled int`（`0=全部, 1=启用, 2=停用`）；
   - 新增 `AddonsStatusInp`：`{ Name string, Status int }` + `Filter(ctx)`（校验 `Name` 对应模块已注册、`Status` 仅允许 `consts.AddonsInstallStatusOk` 或 `consts.AddonsInstallStatusUn`）。
3. `server/internal/logic/sys/addons.go`：
   - **`List`**：
     - 守卫 `hgorm.RequirePlatformIdentity(ctx, "模块中心")`；
     - **先全量筛选（`Name` 模糊匹配 `Label/Name/Brief`、`Group`、`Scope`、`Enabled`），再计算 `totalCount` 并切片分页**（修复原分页计数错乱 bug）；
     - 批量查 `hg_admin_menu` 解析各模块 `MenuRoot` 及其 `tree` 子树 IDs（零 N+1）；
     - 批量反查 `hg_sys_package_menu` + `hg_sys_package`（未软删）组装 `Packages`；
     - 批量查 `hg_sys_tenant`（未软删）统计 `package_id` 属于 `Packages` 的去重活跃租户数 `TenantCount`；
     - 运行期 `Enabled` 语义：默认 `true`；仅 `hg_sys_addons_install.status == consts.AddonsInstallStatusUn` 为 `false`。
   - **`Status`**：
     - 守卫 `hgorm.RequirePlatformIdentity(ctx, "模块中心")`；
     - 只读代管态检查：若 `contexts.IsImpersonating(ctx)`（或 `contexts.GetViewTenantId(ctx) > 0`），直接拒绝写入；
     - 调用 `addons.SetRuntimeStatus` 持久化，随后失效本地运行期缓存并发布集群广播（M1-03 接入 `ClusterSyncModuleRuntime`）。
   - **`Build`**：
     - 保留平台守卫，直接返回 `gerror.New("在线构建插件脚手架已停用，请通过代码仓库与 AI 集成规范接入新模块")`（fail-closed，不写磁盘）。
4. `server/api/admin/addons/addons.go`、`server/internal/controller/admin/sys/addons.go`、`server/internal/service/sys.go`：
   - 新增 `StatusReq`（`path:"/addons/status" method:"post"`）/ `StatusRes`，透传至 `service.SysAddons().Status`；保持旧方法签名兼容。

**验收断言**：
- 负向安全测试：租户身份调用 `List`/`Status`/`Build` 均被拒；平台超管只读代管态调用 `Status` 被拒；平台调用 `Build` 返回明确错误且不写任何文件；
- 筛选与分页测试：按 `Name` 模糊、按 `Scope`、按 `Group`、按 `Enabled` 筛选返回正确的列表与 `totalCount`；
- 闭环反查测试：当套餐关联 `hgexample` 菜单树且有租户引用该套餐时，`List` 返回的 `hgexample.Packages` 含该套餐且 `TenantCount >= 1`；
- `Status` 切换 `3` → `List` 返回 `Enabled=false`；切回 `1` → `Enabled=true`。

**测试文件**：
- 新增 `server/internal/logic/sys/addons_module_center_test.go`（写库用例遵循 §6：`requireVerifyDB` + 事务回滚或随机前缀清理）

**证据**：`docs/framework-upgrade/evidence/m1/<date>_M1-02.log`

**回滚**：还原 `install.go`、`addons.go`（logic/controller/api/sysin）与 `service/sys.go`。

---

### M1-03 全链路运行期软启停熔断与集群缓存广播

**目标**：让模块停用/启用在 **HTTP + WebSocket + Cron/Queue** 全链路免重启即时生效，并接入 FireGo 集群 Pub/Sub 缓存失效机制。

**前置阅读**：
- `server/internal/library/addons/module.go`（`StartModules`、`AddStaticPath`、`filterInstalled`）
- `server/internal/logic/middleware/init.go:133-165`（`sMiddleware.Addon`）
- `server/internal/websocket/router.go:19-83`（`handlerMsg`）
- `server/addons/hgexample/router/websocket.go` & `server/addons/hgexample/crons/` & `server/addons/hgexample/queues/`
- `server/internal/consts/pubsub.go`
- `server/internal/global/cluster.go` & `server/internal/global/cluster_tenant_test.go`

**具体改动**：
1. `server/internal/library/addons/runtime.go`（新增）：
   - 维护独立进程内 `gcache`（TTL 5 分钟，Key = `consts.CacheModuleRuntimeEnabledPrefix + name`），对齐 `tenantconf/tenant_usable.go` 模式；
   - `IsModuleEnabled(ctx context.Context, name string) bool`：缓存未命中时查 `hg_sys_addons_install`，无记录或 `status == 1` 返回 `true`，`status == 3` 返回 `false`；
   - `RequireModuleEnabled(ctx context.Context, name string) error`：停用时返回 `gerror.Newf("模块「%s」已停用或维护中", label)`；
   - `InvalidateModuleEnabledCache(ctx context.Context, name string)`：`name == ""` 清空全部模块运行期缓存（用于断线重连全量兜底），否则清除指定模块键。
2. `server/internal/library/addons/module.go`：
   - `StartModules` 与 `AddStaticPath` 改为对全部已编译注册的模块挂载路由与静态路径（确保运行期重新启用无需重启即可立刻生效）。
3. **集群缓存失效广播**：
   - `server/internal/consts/pubsub.go` 新增 `ClusterSyncModuleRuntime = "cluster.sync.moduleRuntime"`；
   - `server/internal/global/cluster.go` 注册 `pubsub.SubscribeMap`（收到消息调用 `addons.InvalidateModuleEnabledCache(ctx, payload)`）与 `pubsub.RegisterResync`（重连时调用 `addons.InvalidateModuleEnabledCache(ctx, "")` 全清）；
   - `server/internal/logic/sys/addons.go` 的 `Status` 成功后调用 `addons.InvalidateModuleEnabledCache(ctx, in.Name)` + `global.PublishClusterSync(ctx, consts.ClusterSyncModuleRuntime, in.Name)`。
4. **全链路拦截**：
   - **HTTP**：`server/internal/logic/middleware/init.go`（`sMiddleware.Addon`）改用 `addons.TryGetModule(ss[0])`（不存在返回错误不 panic），并校验 `addons.RequireModuleEnabled(ctx, sk.Name)`，停用时 `response.JsonExit` 拦截；
   - **WebSocket**：`server/internal/websocket/router.go`（`handlerMsg`）新增辅助纯函数 `extractAddonNameFromEvent(event string) string`（匹配 `admin/addons/<name>/...` 或 `addons/<name>/...`），若命中模块则调用 `addons.RequireModuleEnabled(mctx, name)`，停用时 `SendError` 并返回；
   - **Cron / Queue**：在 `server/addons/hgexample/crons/` 与 `queues/` 的执行入口接入 `if !addons.IsModuleEnabled(ctx, global.GetSkeleton().Name) { return nil }` 作为样板示范。

**验收断言**：
- HTTP 中间件测试：默认放行 → 停用后免重启立即拦截返回“已停用或维护中” → 启用并失效缓存后立即放行 → 未知模块名不 panic；
- WebSocket 路由测试：`extractAddonNameFromEvent` 表驱动覆盖 + 停用模块时 `admin/addons/hgexample/testMessage` 被拦截；
- 集群广播测试（对齐 `cluster_tenant_test.go`）：模拟收到 `ClusterSyncModuleRuntime` 消息与 `Resync` 回调后，对应/全部本地缓存被清除。

**测试文件**：
- 新增 `server/internal/logic/middleware/addon_runtime_guard_test.go`
- 新增 `server/internal/websocket/addon_guard_test.go`
- 扩充 `server/internal/global/cluster_tenant_test.go`（或新增 `server/internal/global/cluster_module_test.go`）

**证据**：`docs/framework-upgrade/evidence/m1/<date>_M1-03.log`

**回滚**：还原 `runtime.go`、`module.go`、`middleware/init.go`、`websocket/router.go`、`pubsub.go`、`global/cluster.go`。

---

### M1-04 `hg_sys_addons_config` 多租户安全加固与租户级覆盖

**目标**：彻底封堵原版 `addons_config.go` 无 `tenant_id` 且无守卫的跨租户篡改高危漏洞，对齐主干 `tenantconf.go` 实现「平台默认 + 租户覆盖」。

**前置阅读**：
- `server/internal/logic/sys/addons_config.go`（全文）
- `server/internal/library/tenantconf/tenantconf.go`（`currentTenantId`、`mergeRows`、`EffectiveRows`、`EnsureTenantOverride`）
- `server/internal/library/tenantconf/tenantconf_test.go`
- `server/internal/library/hgorm/shared_tables.go:30-46`
- `server/storage/data/hotgo-pg.sql:744-790`（`hg_sys_addons_config` 建表结构）
- `server/internal/model/entity/sys_addons_config.go` & `server/internal/dao/internal/sys_addons_config.go`

**具体改动**：
1. **幂等迁移脚本** `server/storage/data/migrate/p16_addons_config_tenant_pgsql.sql` & `p16_addons_config_tenant_mysql.sql`：
   - 为 `hg_sys_addons_config` 增加 `tenant_id BIGINT NOT NULL DEFAULT 0`（`ADD COLUMN IF NOT EXISTS`）；
   - 清理旧的无租户唯一索引（若存在），创建复合唯一索引 `uk_sys_addons_config_tenant_addon_group_key (tenant_id, addon_name, "group", key)`；
   - 同步更新种子 `server/storage/data/hotgo-pg.sql`。
2. **更新 DAO / Entity / Do**（使用 `gf gen dao` 或严格同步 `sys_addons_config` 的 `TenantId` 列定义；若用 `gf gen dao`，仅提交 `sys_addons_config` 相关文件，不得带入无关表改动）。
3. **移除共享表白名单**：从 `server/internal/library/hgorm/shared_tables.go` 移除 `"hg_sys_addons_config"`（已具备 `tenant_id`，回归正常租户隔离监管）。
4. **重构 `server/internal/logic/sys/addons_config.go`**：
   - 修复第 71-72 行重复赋值；
   - 按模块 `Scope` 判定权限边界（通过 `addons.TryGetModule(in.AddonName)`）：
     - 模块未注册或 `Scope == "platform"`：读写均强制 `hgorm.RequirePlatformIdentity(ctx, "模块配置")`（fail-closed）；
     - 模块 `Scope == "tenant"` 或 `"account"`：
       - **读（`GetConfigByGroup`）**：解析有效租户（平台非代管为 `0`，平台代管为 `view_tenant_id`，租户为 `tenant_id`；非平台缺租户 fail-closed），经 `handler.Model(..., &handler.Option{SkipFilterTenant: true, FilterAuth: false})` 显式限定 `tenant_id IN (0, effTenantId)` 读取，同 `key` 以租户行覆盖 `tenant_id = 0` 默认行；
       - **写（`UpdateConfigByGroup`）**：
         - 平台只读代管态一律拒绝；
         - 平台非代管态仅写 `tenant_id = 0` 默认行；
         - 租户态先核验 `key` 在 `tenant_id = 0` 默认模板存在，再在事务内仅 upsert 本租户 `tenant_id = T` 的覆盖行（克隆 `name/type/default_value/sort/tip` 元数据，绝不触碰 `tenant_id = 0` 或其他租户行）；
       - 写入成功后发布 `global.PublishClusterSync(ctx, consts.ClusterSyncSysconfig, nil)`。

**验收断言**：
- **越权负向测试**：
  - 租户身份读写 `platform` 域模块配置 → 被拒绝；
  - 平台超管只读代管态写任意模块配置 → 被拒绝；
- **租户覆盖隔离测试**：
  - 平台更新 `hgexample` 默认配置（`tenant_id=0`）→ 租户 A、租户 B 均读到新默认值；
  - 租户 A 覆盖写入某 key → 租户 A 读到覆盖值；**平台（`tenant_id=0`）与租户 B 仍读到原默认值（零污染）**；
  - 平台只读代管租户 A 时读配置 → 看到租户 A 的覆盖值（视图一致）；
  - 租户提交不存在于 `tenant_id=0` 模板中的非法 key → 返回明确错误。

**测试文件**：
- 新增 `server/internal/logic/sys/addons_config_tenant_test.go`（遵循 §6：`requireVerifyDB` + 事务回滚）

**证据**：`docs/framework-upgrade/evidence/m1/<date>_M1-04.log`

**回滚**：删除 `p16_*`、还原 `addons_config.go`、`shared_tables.go`、`sys_addons_config` 模型与 `hotgo-pg.sql`。

---

### M1-05 套餐管理后端闭环（模块快捷分组 + 存量租户安全增量同步）

**目标**：让「套餐管理」原生感知业务模块，并按 FireGo 精确租户根角色口径实现“套餐菜单安全增量同步至存量租户”。

**前置阅读**：
- `server/internal/logic/sys/package.go`（全文）
- `server/internal/model/input/sysin/package.go`
- `server/api/admin/package/` & `server/internal/controller/admin/sys/package.go`
- `server/internal/logic/sys/tenant.go:441-474`（租户管理员根角色创建口径：`tenant_id = tenantId, pid = 0`）
- `server/internal/logic/sys/package_menu_test.go`

**具体改动**：
1. **新增 `GET /package/moduleGroups`**（平台守卫 `assertPlatform`）：
   - 扫描 `addons.GetSkeletons()` 中 `Scope != consts.ModuleScopePlatform` 且 `MenuRoot != ""` 的模块；
   - 解析模块在 `hg_admin_menu` 的完整菜单子树 IDs，过滤掉任何命中 `consts.IsPlatformOnlyPermission` / `consts.IsPlatformOnlyMenuName` 的节点；
   - 返回 `[]PackageModuleGroup`：`{ Name, Label, Version, Scope, Brief, RootMenuId, MenuIds []int64 }`。
2. **新增 `POST /package/syncToTenants`**（平台守卫 `assertPlatform` + 拒绝只读代管态）：
   - 入参 `PackageSyncTenantsInp`：`{ Id int64, DryRun bool }`；
   - 出参 `PackageSyncTenantsModel`：`{ PackageId int64, TenantCount int, RoleCount int, SkippedTenantCount int, AddedGrantCount int, DryRun bool }`；
   - 精确执行逻辑：
     1. 校验套餐存在且 `status == consts.StatusEnabled`；
     2. 读取该套餐 `hg_sys_package_menu` 中的 `menuIds`，再次用 `consts.PlatformOnlyModules` 过滤（纵深防御）；
     3. 经 `handler.PlatformOpsOption()` 查询 `hg_sys_tenant` 中 `package_id = in.Id` 且未软删的租户 IDs；
     4. 对每个租户精确查询 `hg_admin_role` 中 **`tenant_id = T AND pid = 0 AND status = 1`** 的租户管理员根角色（与 `tenant.go:441-462` 完全同源）；若某租户缺失 `pid = 0` 根角色，`SkippedTenantCount++` 并写 `g.Log().Warningf` 告警跳过；
     5. 对每个目标角色计算差集 `toAdd = packageMenuIds - existingRoleMenuIds`：
        - `DryRun == true`：只统计不写库；
        - `DryRun == false`：在事务内仅执行**幂等增量插入（只追加，绝不删除租户已有任何自定义授权）**，提交后执行 `casbin.Refresh(ctx)` 并发布 `global.PublishClusterSync(ctx, consts.ClusterSyncCasbin, nil)`。

**验收断言**：
- `ModuleGroups`：仅返回非 `platform` 域模块，且其 `MenuIds` 不含任何平台专属菜单；
- `SyncToTenants`：
  - 租户身份调用被拒绝；平台只读代管态调用被拒绝；停用/不存在套餐被拒绝；
  - `DryRun=true` 返回准确统计且 `hg_admin_role_menu` 行数零变化；
  - 自定义 `RoleKey`（非 `"tenant_admin"`）的租户（`pid=0`）能够被正确命中并增量获得新菜单，且原有自定义菜单未被删除；
  - 缺失 `pid=0` 根角色的租户计入 `SkippedTenantCount` 且不阻断其他租户；
  - 重复调用完全幂等（第二次 `AddedGrantCount == 0`）；
  - 手工往 `hg_sys_package_menu` 塞入一条平台专属菜单后调用 `SyncToTenants`，该平台菜单被拦截过滤，绝不落入租户 `hg_admin_role_menu`。
- **Gate M1-C**：`bash scripts/test-tenant.sh --fresh` 全绿。

**测试文件**：
- 新增 `server/internal/logic/sys/package_module_sync_test.go`

**证据**：`docs/framework-upgrade/evidence/m1/<date>_M1-05.log`

**回滚**：还原 `package.go`（logic/controller/api/sysin/service）。

---

### M1-06 菜单迁移与种子同步（`p17`）

**目标**：正式上架「系统设置 → 模块中心」，停用隐藏旧「插件应用」与「插件管理」，并验证旧子菜单不会孤立暴露。

**前置阅读**：
- `server/storage/data/migrate/p13_package_menu_pgsql.sql` & `p15_package_menu_auth_pgsql.sql`
- `server/storage/data/hotgo-pg.sql`（末尾迁移区与菜单 `2227/2228/2229` 行）
- `server/internal/logic/admin/menu.go:221-276`（`GetMenuList` 树组装逻辑）

**具体改动**：
1. 新增幂等迁移脚本 `server/storage/data/migrate/p17_module_center_menu_pgsql.sql` 与配套 `p17_module_center_menu_mysql.sql`：
   - 在 `System`（系统设置）下幂等注册页面菜单：`title='模块中心'`、`name='system_module'`、`path='module'`、`component='/system/module/index'`、`type=2`、`sort=52`、`status=1`；
   - 在 `system_module` 下注册按钮权限：`模块列表`（`/addons/list`）、`模块启停`（`/addons/status`）；
   - 在 `/package` 下补充按钮权限：`套餐模块分组`（`/package/moduleGroups`）、`同步套餐至存量租户`（`/package/syncToTenants`）；
   - 将以上新增菜单与按钮权限幂等授予平台 `super` 角色（`key='super' AND tenant_id=0`）；
   - 将旧顶级菜单 `name='addons'`（2227）与旧 `name='develop_addons'`（2229）置为 `status = 2`（停用隐藏，**不 `DELETE`**）。
2. 将 `p17_module_center_menu_pgsql.sql` 合并至 `server/storage/data/hotgo-pg.sql` 末尾。
3. **严禁改动** `p1`～`p15` 任何已发布迁移文件。

**验收断言**：
- `p17` 重复执行幂等无错；
- 调用 `service.AdminMenu().GetMenuList(ctx, superMemberId)` 返回的动态菜单树中：
  - `System` 下包含 `system_module`（模块中心）；
  - 顶级菜单不含 `addons`（插件应用），`Develops` 下不含 `develop_addons`（插件管理），且不存在 `2227` 下孤立暴露的 `hgexample` 子页面；
- `resolveOpenMenuIds` 与 `Package.UpdateMenuIds` 均拒绝将 `system_module` 纳入租户套餐。

**测试文件**：
- 在 `server/internal/logic/sys/package_module_sync_test.go`（或 `server/internal/logic/admin/`）补充动态菜单可见性与防漏入断言。

**证据**：`docs/framework-upgrade/evidence/m1/<date>_M1-06.log`

**回滚**：删除 `p17_*` 并还原 `hotgo-pg.sql` 末尾增量段。

---

### M1-07 前端「模块中心」页面与「套餐/租户」闭环交互

**目标**：交付干净、纯 Naive UI 的前端「模块中心」与「套餐管理」闭环交互，彻底清除旧插件市场文案与按钮。

**前置阅读**：
- `AGENTS.md` 前端规范（纯 Naive UI、严禁内联 `style`、字典走 `useDictStore`、权限走 `usePermission`）
- `web/src/views/develop/addons/index.vue` & `model.ts`
- `web/src/views/system/package/edit.vue` & `index.vue`
- `web/src/views/system/tenant/edit.vue`（检查换套餐保存交互）
- `web/src/api/package/index.ts`

**具体改动**：
1. 新增 `web/src/api/system/module.ts`：`List(params)`（`GET /addons/list`）、`Status(params)`（`POST /addons/status`）。
2. 新增 `web/src/views/system/module/model.ts` & `web/src/views/system/module/index.vue`：
   - 顶部说明卡片：**模块中心**（盘点系统已编译模块、查看套餐覆盖与活跃租户数、控制运行期启停）；
   - 轻量统计摘要（总模块数 / 运行中 / 租户业务模块 / 平台扩展）；
   - 筛选栏：名称/编码模糊搜索、分类（`addonsGroupOptions`）、归属域（`moduleScopeOptions`）、运行状态（`addonsRuntimeStatus`）；
   - 表格列：模块名称与编码、版本、分类标签、归属域标签、路由前缀、已纳入套餐（`NTag` 点击直达 `/system/package`）、覆盖租户数、简介、运行状态开关（`n-switch`，带 `hasPermission(['/addons/status'])` 守卫与二次确认“立即生效、无需重启”）；
   - **零历史痕迹**：不出现“创建新插件 / 安装 / 更新 / 卸载 / 重启生效”字样。
3. 增强 `web/src/api/package/index.ts`、`web/src/views/system/package/edit.vue` & `index.vue`：
   - 新增 `ModuleGroups()` 与 `SyncToTenants(params)`；
   - `package/edit.vue` 功能授权树上方增加「按模块快捷勾选」区（展示非平台域模块、支持全选/半选/取消，联动下方菜单树）；
   - `package/index.vue` 增加「同步存量租户」操作（权限守卫 `hasPermission(['/package/syncToTenants'])`）：先调 `dryRun: true` 弹窗展示影响租户数/角色数/预计新增授权数（及异常跳过数），确认后调用 `dryRun: false`。
4. `web/src/views/system/tenant/edit.vue`：编辑已有租户并变更 `packageId` 保存成功时，给出温和提示（如 `message.info('套餐已更新；如需把新套餐功能同步至该租户，请前往「套餐管理 → 同步存量租户」')`）。

**验收断言**：
- `cd web && pnpm build` 零错误通过；
- 静态检查新增 `.vue`/`.ts` 文件：无内联 `style`、无裸 `axios`、无硬编码字典文案、无旧插件市场按钮。

**证据**：`docs/framework-upgrade/evidence/m1/<date>_M1-07.log`

**回滚**：删除 `web/src/views/system/module/`、`web/src/api/system/module.ts` 并还原 `package`、`tenant` 页面改动。

---

### M1-08 门禁收录、规范同步与全量回归收口

**目标**：把模块中心核心包正式纳入 CI 回归脚本，同步规范文档，跑完最终全量门禁并留证。

**具体改动**：
1. `scripts/test-tenant.sh`：在 `PKGS` 数组（第 43-58 行）中新增 `./internal/library/addons/...`，确保以后每次多租户回归都自动覆盖模块契约与运行期守卫；
2. 核对并同步 [03-ai-module-integration-guide.md](03-ai-module-integration-guide.md) 与 `AGENTS.md`（插件/模块章节与实际 `Skeleton`、`hg_sys_addons_config` 租户化规则一致）；
3. 执行 **Gate M1-E** 全量门禁：
   - `bash scripts/test-tenant.sh --fresh`（断言数 ≥ 754 且 0 FAIL）
   - `cd server && go build -o /dev/null .`
   - `cd web && pnpm build`
4. 更新本文件 §2 DoD、§7 进度表与 `docs/framework-upgrade/README.md` 状态为 `DONE`。

**证据**：`docs/framework-upgrade/evidence/m1/<date>_M1-08.log`

---

## 5. 测试规范（强制）

1. **TDD 先红后绿**：每个任务先写测试验证失败原因正确，再写实现。
2. **表驱动 + 子测试**：多域/多状态矩阵一律表驱动 + `t.Run`。
3. **负向安全测试可验证**：
   - 租户身份访问 `/addons/list`、`/addons/status`、`/addons/build`、`/package/moduleGroups`、`/package/syncToTenants` 及 `platform` 域模块配置必须全部被拒；
   - 平台超管只读代管态执行 `/addons/status`、`/package/syncToTenants`、模块配置写入必须全部被拒；
   - 隔离测试必须**同时断言可见与不可见**（租户 A 覆盖模块配置 → A 见新值、平台与租户 B 仍见默认值）。
4. **纯函数优先 & 零跳过**：禁止 `t.Skip` 掩盖失败、禁止注释断言。

---

## 6. 测试与执行安全规范（强制）

### 6.1 数据库与文件安全红线

- **严禁连接开发库 `hotgo` 执行写测试**：所有写库测试开头必须有库名守卫（校验 `g.DB().GetConfig().Name` 含 `verify` 或 `test`），且只通过 `bash scripts/test-tenant.sh --fresh` 执行；
- **事务回滚或随机前缀清理**：写库测试优先 `g.DB().Transaction` 哨兵错误回滚；跨事务集成测试使用 `grand.Letters` 随机前缀 + `t.Cleanup` 清理；
- **严禁篡改已发布迁移**：只新增 `p16_*`、`p17_*`，绝不动 `p1_*`～`p15_*`；
- **严禁修改代码生成模板**（`server/resource/generate/default/**`）；
- **严禁硬编码真实凭据/手机号/Token**，测试日志不输出密码哈希或 Token。

### 6.2 逐任务安全自查清单（写入 evidence）

- [ ] 测试未连接开发库（仅用 `--fresh` 独立验证库）
- [ ] 无 `DROP` / `TRUNCATE` 作用于非测试库
- [ ] 已发布迁移 `p1`～`p15` 未被修改
- [ ] 负向越权测试已验证（租户越权被拒、平台代管态写操作被拒、平台模块/菜单不漏入租户套餐）
- [ ] `hg_sys_addons_config` 隔离测试已验证（A 覆盖不污染平台与 B）
- [ ] 同步存量租户测试已验证（精准 `pid=0` 根角色、只增不减、幂等、`dryRun` 不写库）
- [ ] 全链路停用测试已验证（HTTP + WS + Cron/Queue + 集群广播）
- [ ] 无 `t.Skip`、无注释断言、无恒真断言
- [ ] `scripts/test-tenant.sh --fresh` 断言数 ≥ 754（含 `./internal/library/addons/...`）

---

## 7. 进度跟踪

> 执行时逐项更新；标 `DONE` 必须附带 evidence 路径与门禁结果。

| 任务 | 状态 | 验收断言与门禁 | 安全清单 | 证据 |
|---|---|---|---|---|
| M1-01 | DONE | Gate M1-A PASS（纯函数、平台菜单登记、归属字段反射断言全绿） | 已检 | [2026-12-10_M1-01.log](evidence/m1/2026-12-10_M1-01.log) |
| M1-02 | DONE | 模块聚合/筛选分页/套餐租户反查/状态切换/Build 禁用全绿；`--fresh` PASS=754 FAIL=0 | 已检 | [2026-12-10_M1-02.log](evidence/m1/2026-12-10_M1-02.log) |
| M1-03 | DONE | Gate M1-B PASS；HTTP/WS/Cron/Queue/集群广播与 Resync 全绿；`--fresh` PASS=784 FAIL=0 | 已检 | [2026-12-10_M1-03.log](evidence/m1/2026-12-10_M1-03.log) |
| M1-04 | DONE | AC01～AC19 全绿；`--fresh` PASS=804 FAIL=0；p16 PG/MySQL 双端两次幂等执行通过 | 已检 | [2026-12-10_M1-04.log](evidence/m1/2026-12-10_M1-04.log) |
| M1-05 | DONE | Gate M1-C PASS=821 FAIL=0；模块分组、dryRun、精准根角色、只增不减、幂等与平台菜单拦截全绿 | 已检 | [2026-12-10_M1-05.log](evidence/m1/2026-12-10_M1-05.log) |
| M1-06 | DONE | MC01～MC11 全绿；`--fresh` PASS=833 FAIL=0；p17 PG/MySQL 双端两次幂等执行通过 | 已检 | [2026-12-10_M1-06.log](evidence/m1/2026-12-10_M1-06.log) |
| M1-07 | DONE | Gate M1-D PASS；模块中心/套餐快捷分组/dryRun 同步/换套餐提示交付，静态检查全绿 | 已检 | [2026-12-10_M1-07.log](evidence/m1/2026-12-10_M1-07.log) |
| M1-08 | DONE | Gate M1-E PASS=842 FAIL=0（含 addons）；go build / pnpm build 均 PASS；DoD 审计完成 | 已检 | [2026-12-10_M1-08.log](evidence/m1/2026-12-10_M1-08.log) |

---

## 8. 执行入口（供 ZCode `/goal` 直接启动）

请按 **M1-01 → M1-02 → M1-03 → M1-04 → M1-05 → M1-06 → M1-07 → M1-08** 顺序一次性连续推进：
- 每个任务严格执行 §3.1 单任务循环并落盘 evidence 至 `docs/framework-upgrade/evidence/m1/`；
- 每个门禁点（Gate M1-A ～ Gate M1-E）必须真实运行并全部通过后才可进入下一任务；
- 若触发 §3.3 停止条件，立即停止并按「任务 ID / 现象 / 复现命令 / 影响范围 / 建议选项 / 证据路径」格式上报，不得私自降级目标或跳过验收。
