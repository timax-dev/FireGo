# UPG-M1 架构设计：模块中心、多租户模块配置与套餐闭环改造

> 升级编号：`UPG-M1`（Framework Upgrade Milestone 1）
> 状态：`DONE`（M1-01～M1-08 已实现并通过 Gate M1-A～M1-E）
> 制定日期：2026-12-10
> 关联执行计划：[02-module-center-goal-executable.md](02-module-center-goal-executable.md)
> 关联接入规范：[03-ai-module-integration-guide.md](03-ai-module-integration-guide.md)
> 理论依据：[GoFrame 模块化设计](https://goframe.org/docs/design/modular) · [FireGo 套餐档案与功能授权](../multi-tenant/06-package.md) · [数据归属域](../multi-tenant/08-codegen-data-scope.md)
> 后续菜单口径（UPG-IA1，2026-12-10）：本文所述「系统设置 → 模块中心 / 套餐管理」现统一归入「组织权限」；代码生成、AI 代码与生成演示归入「系统运维」并由生产过滤自动隐藏；「关于」已安全清除；「资金管理」为默认停用隐藏的独立一级菜单。

---

## 1. 改造背景与代码实测诊断

FireGo 承袭自 HotGo v2 的 `addons`（插件应用）体系。结合 GoFrame 模块化理念与 FireGo 多租户改造实测，当前体系存在**历史模式过时**与**多租户安全缺口**两类问题：

### 1.1 历史“插件市场”包袱（与 AI 时代及 Go 静态编译冲突）
1. **时代前提已变**：传统开源后台通过“插件市场 + 在线安装卸载 + 营销/微商城分类”售卖插件产生收入；但在 **AI 编码时代**，新增业务模块的最高效路径是直接把外部 GitHub 仓库或需求文档交给 AI，按规范静态集成进代码库并跑通回归测试。
2. **伪动态插拔与 Go 静态编译矛盾**：当前页面提供「安装 / 更新 / 卸载（均需重启服务）」按钮，但 `hgexample/main.go` 中的 `Install/Upgrade/UnInstall` 全为空壳；且 `addons/list` 存在“先切片分页再按条件过滤”的计数 bug。
3. **后台界面不够干净**：顶级菜单 `/addons`（插件应用）直接重定向到 `hgexample/portal` 演示页；`consts/addons.go` 仍充斥「小程序 / 客户关系 / 营销及活动 / 行业解决方案」等电商分组；在线写源码的 `/addons/build` 在生产环境属于危险能力。

### 1.2 多租户安全与闭环缺口（代码实测发现）
1. **`hg_sys_addons_config` 存在跨租户越权篡改风险（高危）**：
   - `server/internal/logic/sys/addons_config.go` 中 `GetConfigByGroup` / `UpdateConfigByGroup` **无 `RequirePlatformIdentity` 守卫、未走 `handler.Model`**，直接裸查/裸改无 `tenant_id` 的全局表 `hg_sys_addons_config`（且第 71-72 行有重复赋值 bug）。
   - 一旦任意租户获得某业务模块的「模块配置」页面权限，租户 A 改配置就会直接覆写全局配置，污染平台和所有其他租户。对比主干 `hg_sys_config`（已有 `tenantconf.go` 租户覆盖体系），`hg_sys_addons_config` 一直遗留在多租户改造之外。
2. **停用熔断仅拦 HTTP 不够完整**：
   - `hgexample/main.go` 靠 `init()` 注册 `crons` / `queues`，`hgexample/router/websocket.go` 靠 `ws.RegisterMsg(...)` 注册消息路由——它们都**不经过 HTTP `Addon` 中间件**，如果停用时只拦 HTTP，后台定时任务、队列消费和 WebSocket 事件仍在静默执行。
   - 原 `Addon` 中间件调用 `addons.GetModule(ss[0])` 在未知模块名时会直接 `panic`。
3. **模块体系与「套餐管理」断层**：
   - 无法在模块视角反查“被哪些套餐包含、覆盖多少租户”；
   - 套餐编辑页无法按模块一键勾选菜单子树，且套餐新增模块后缺乏安全增量同步存量租户的能力；
   - 租户编辑页修改 `package_id` 后缺少同步提示，易让运营误以为换套餐菜单即刻生效。
4. **AI 参考样板 `hgexample` 遗留坏示范**：
   - `server/addons/hgexample/model/input/sysin/tenant_order.go` 的 `ListInp` 与 `ExportModel` 仍残留 `TenantId`/`MerchantId`/`UserId`（违背 v3.1.0 归属列零暴露规则），直接被 AI 参照会带偏新模块。
5. **回归门禁盲区**：
   - `scripts/test-tenant.sh` 的 `PKGS` 清单未收录 `./internal/library/addons/...`。

---

## 2. 目标架构：极简四步闭环

本改造遵循 **GoFrame 模块化设计（CCP 优先 + 底层聚合 + 业务自治）** 与 **“做减法、补安全、不造冗余业务表”** 原则：

```text
[AI 集成模块]                   [模块中心（平台）]                [套餐管理（平台）]               [租户工作台]
server/addons/<mod>/   --->    系统设置 → 模块中心    <===>    系统设置 → 套餐管理    --->    租户直接看到已授权的
声明 Skeleton(Scope/            盘点已编译模块                  按模块一键勾选菜单              干净业务一级菜单 +
MenuRoot/Repo)                 反查套餐覆盖/租户数             写入 hg_sys_package_menu        本租户隔离的模块配置
                               全链路运行期熔断(免重启)         安全增量同步存量租户
```

### 2.1 保留 vs 砍掉决策表

| 类别 | 决策 | 具体内容 |
|---|---|---|
| **保留（核心资产）** | 物理目录隔离 | 保留 `server/addons/<name>/` 与 `web/src/views/addons/<name>/` 垂直切片结构，便于 AI 集成与整体移除 |
| **保留（净化升级）** | 演示模块代码与表 | 保留 `hgexample` 后端代码与 `hg_addon_hgexample_tenant_order`（多租户回归测试依赖），清理其归属列暴露并从正式导航隐藏 |
| **保留（零破表）** | 既有授权主表 | 复用 `hg_sys_package`、`hg_sys_package_menu`、`hg_sys_addons_install`，**不新增多余业务表** |
| **升级（补安全洞）** | 模块配置租户化 | `hg_sys_addons_config` 增补 `tenant_id`（`p16`），对齐 `tenantconf` 实现「平台默认 + 租户覆盖」与越权守卫 |
| **砍掉（界面净化）** | 插件应用顶级菜单 | 停用隐藏原顶级菜单 `插件应用(/addons)` 与 `开发工具 → 插件管理(develop_addons)`，统一收拢至 `系统设置 → 模块中心` |
| **砍掉（安全减负）** | 在线写源码 Build | 禁用前端「创建新插件」入口，后端 `/addons/build` 默认 fail-closed 拒绝 |
| **砍掉（伪热插拔）** | 安装/更新/卸载按钮 | 页面不再展示「安装/更新/卸载（需重启）」，改为「运行期启用/停用（免重启全链路熔断）」 |
| **砍掉（历史包袱）** | 电商/营销分组字典 | 精简 `consts/addons.go` 分组为 4 个通用工程分类：`业务模块 / 外部集成 / 平台扩展 / 开发示例` |

---

## 3. 核心机制详细设计

### 3.1 模块声明契约（Single Source of Truth）

扩展 `server/internal/library/addons/module.go` 中的 `Skeleton` 结构体（增量向后兼容，不破坏 `Module` 接口签名）：

```go
type Skeleton struct {
    Label       string `json:"label"`       // 显示名称（如：工单中心）
    Name        string `json:"name"`        // 唯一编码（与目录名一致，如：ticket）
    Group       int    `json:"group"`       // 分类：1业务模块 2外部集成 3平台扩展 4开发示例
    Logo        string `json:"logo"`        // 图标名或 URL
    Brief       string `json:"brief"`       // 一句话简介
    Description string `json:"description"` // 详细说明
    Author      string `json:"author"`      // 维护者
    Version     string `json:"version"`     // 语义化版本
    RootPath    string `json:"rootPath"`    // 模块相对路径
    Scope       string `json:"scope"`       // 数据归属域：platform | tenant | account（默认 tenant）
    MenuRoot    string `json:"menuRoot"`    // 关联 hg_admin_menu 根菜单 name（用于套餐联动）
    Repo        string `json:"repo"`        // 可选：来源 GitHub 仓库或说明链接
}
```

- `RegisterModule` 启动校验：`Scope == ""` 默认归一化为 `"tenant"`；非法 `Scope` 直接 `panic`（fail-closed）。
- `Scope == "platform"` 的模块禁止被纳入任何租户套餐，且其模块配置接口强制 `RequirePlatformIdentity`。

### 3.2 模块中心数据聚合（零新表反查闭环）

升级 `GET /addons/list`（`RequirePlatformIdentity` 守卫），修复原“先分页后过滤” bug，并自动聚合：

| 字段 | 类型 | 数据来源 |
|---|---|---|
| `scope` / `scopeName` | `string` | `Skeleton.Scope` + 字典 `moduleScopeOptions` |
| `menuRoot` / `menuId` / `menuCount` | `string` / `int64` / `int` | 批量按 `MenuRoot` 查 `hg_admin_menu` 及其 `tree` 子树 |
| `routePrefix` | `string` | `addons.RouterPrefix(ctx, consts.AppAdmin, sk.Name)` |
| `enabled` | `bool` | 运行期状态（默认 `true`；仅 `hg_sys_addons_install.status == 3` 为 `false`） |
| `packages` | `[]ModulePackageRef` | 批量反查 `hg_sys_package_menu` JOIN `hg_sys_package`（未软删） |
| `tenantCount` | `int64` | 批量统计 `hg_sys_tenant` 中未软删且 `package_id` 属于 `packages` 的活跃租户数 |

### 3.3 全链路运行期软启停（免重启 + 集群广播）

1. **启动预挂载**：`addons.StartModules` 对所有已编译注册的模块统一挂载路由与静态路径，是否放行交由运行期状态守卫判定——彻底消除“停用再启用必须重启服务”的痛点。
2. **统一判活与缓存失效**：
   - 提供 `addons.TryGetModule(name)`（无 panic）与 `addons.IsModuleEnabled(ctx, name) bool`（基于 `gcache`/独立缓存实例，Key 前缀 `consts.CacheModuleRuntimeEnabledPrefix`，TTL 5 分钟兜底，默认编译即启用）；
   - `POST /addons/status`（平台守卫 + 只读代管写拦截）经 `handler.Model` 持久化至 `hg_sys_addons_install` 后，立即调用 `addons.InvalidateModuleEnabledCache(ctx, name)` 并发布集群消息 `global.PublishClusterSync(ctx, consts.ClusterSyncModuleRuntime, name)`；
   - 在 `server/internal/global/cluster.go` 注册 `consts.ClusterSyncModuleRuntime` 的 `pubsub.SubscribeMap` 与 `pubsub.RegisterResync`（断线重连全清兜底），对齐 G-11 集群一致性规范。
3. **四条入口全链路拦截**：
   - **HTTP 路由**：`sMiddleware.Addon` 改用 `TryGetModule`，停用时直接 `response.JsonExit` 返回“模块「xxx」已停用或维护中”；
   - **WebSocket 事件**：`server/internal/websocket/router.go` 的 `handlerMsg` 中，对匹配 `addons/<name>/`（如 `admin/addons/hgexample/testMessage`）的事件执行 `IsModuleEnabled` 校验，停用时直接 `SendError` 拦截；
   - **Cron / Queue 任务**：提供 `addons.RequireModuleEnabled(ctx, name)` 守卫函数并在 `hgexample` 定时任务/队列消费入口接入，同时纳入 AI 接入强制规范。

### 3.4 模块配置表 `hg_sys_addons_config` 多租户安全加固

彻底修复原版无 `tenant_id` 且无身份守卫的跨租户篡改漏洞：

1. **结构升级（迁移 `p16_addons_config_tenant_{pgsql,mysql}.sql`）**：
   - `hg_sys_addons_config` 新增 `tenant_id BIGINT NOT NULL DEFAULT 0`；
   - 建立幂等复合唯一索引 `uk_sys_addons_config_tenant_addon_group_key (tenant_id, addon_name, "group", key)`；
   - 将 `hg_sys_addons_config` 从 `server/internal/library/hgorm/shared_tables.go` 移出（与 `hg_sys_config` 一致，不再作为无租户列共享表）。
2. **读写隔离逻辑（对齐 `internal/library/tenantconf/tenantconf.go`）**：
   - 若目标模块 `Scope == "platform"`（或模块未注册）：读写均强制 `hgorm.RequirePlatformIdentity(ctx, "模块配置")`（fail-closed）；
   - 若目标模块 `Scope == "tenant"` 或 `"account"`：
     - **读（`GetConfigByGroup`）**：解析有效租户（平台身份无代管为 `0`，平台代管某租户为 `view_tenant_id`，租户身份为 `tenant_id`；非平台缺租户 fail-closed），查询 `tenant_id IN (0, effTenantId)` 并按 `key` 合并（租户行覆盖 `tenant_id=0` 平台默认行）；
     - **写（`UpdateConfigByGroup`）**：
       - 平台身份（非代管）：仅更新 `tenant_id = 0` 默认行；
       - 平台只读代管态：一律拒绝写入；
       - 租户身份：先校验对应 `key` 在 `tenant_id = 0` 模板行存在，再**仅写/插入本租户 `tenant_id = T` 的覆盖行**，绝不修改 `tenant_id = 0` 或其他租户行；
     - 写入成功后发布 `consts.ClusterSyncSysconfig`（或独立模块配置缓存失效），同步多节点；顺手修复原第 71-72 行重复赋值。

### 3.5 与「套餐管理」的双向闭环

1. **按模块快捷勾选（`GET /package/moduleGroups`）**：
   - 仅平台身份可调用；返回所有 `Scope != "platform"` 且 `MenuRoot != ""` 的模块及其合法菜单子树 IDs（过滤掉任何命中 `PlatformOnlyModules` 的菜单）；
   - 前端 `package/edit.vue` 提供「按模块快捷勾选」区域，支持全选/半选/取消，保存仍走既有 `POST /package/updateMenuIds`（底层 `hg_sys_package_menu` 不变）。
2. **存量租户增量同步（`POST /package/syncToTenants`）**：
   - 仅平台身份（且非只读代管态）可调用；入参 `{ id, dryRun }`；
   - **租户管理员角色精确口径**（对齐 `server/internal/logic/sys/tenant.go:441-462`）：
     - 开通租户时创建的租户主角色 `key` 为动态 `in.RoleKey`，**不固定为 `"tenant_admin"`**；
     - 准确筛选条件为 `hg_admin_role` 中 `tenant_id = T AND pid = 0 AND status = 1`（租户内自治根角色）；对无 `pid = 0` 根角色的异常租户显式记录 `SkippedTenantCount` 并写告警日志，不静默失败；
   - 同步前再次用 `consts.PlatformOnlyModules` 过滤套餐菜单（纵深防御）；
   - `dryRun = true` 仅返回预览 `{ tenantCount, roleCount, skippedTenantCount, addedGrantCount }` 不写库；
   - `dryRun = false` 在事务内仅做**幂等增量插入（只追加差集，绝不删除租户已有自定义授权）**，提交后调用 `casbin.Refresh(ctx)` 并发布 `global.PublishClusterSync(ctx, consts.ClusterSyncCasbin, nil)`；
   - **换套餐闭环提示**：在租户编辑页修改 `package_id` 保存成功后，给出温和提示引导前往「套餐管理 → 同步存量租户」按需执行增量下发，消除认知落差。

### 3.6 菜单收敛与安全边界

- 迁移 `p17_module_center_menu_{pgsql,mysql}.sql`（不改已发布 `p1`～`p15`）：
  - 在 `System`（系统设置）下新增 `模块中心`（`name = 'system_module'`，`path = 'module'`，`component = '/system/module/index'`，`sort = 52`）；
  - 注册权限：`/addons/list`、`/addons/status`、`/package/moduleGroups`、`/package/syncToTenants` 并授予平台 `super` 角色；
  - 将旧顶级菜单 `addons`（id=2227）与旧 `develop_addons`（id=2229）置为 `status = 2`（停用隐藏，不 `DELETE`），并通过 `AdminMenu.GetMenuList` 实测验证 `2227` 的子菜单（`hgexample` 演示页）不会孤立暴露；
  - `consts.PlatformOnlyModules` 的 `/addons/` 项补齐 `MenuNames: []string{"system_module", "develop_addons"}`，彻底封死页面级节点漏入租户套餐的可能。

---

## 4. 兼容性与风险边界

1. **绝不破坏既有 754+ 多租户回归基线**：`consts.PlatformOnlyPermissionPrefixes` 继续包含 `"/addons/"`；`hgexample` 保持完整可编译；`ISysAddons` 旧方法签名向后兼容。
2. **`internal/library/` 改动授权边界**：本升级仅允许按设计最小修改 `internal/library/addons/`（元数据与运行期判活）和 `internal/library/hgorm/shared_tables.go`（移除已租户化的 `hg_sys_addons_config`），严禁削弱 `hgorm` 隔离核心。
3. **零新增第三方依赖**：全栈使用既有 GoFrame v2 与 Naive UI 能力。
