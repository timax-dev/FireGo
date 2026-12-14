# AI 时代外部模块接入规范（FireGo Module Integration Guide）

> **SUPERSEDED（已废弃，仅作历史背景参考）**：现行执行规范统一以 [`.agents/skills/firego-new-module/SKILL.md`](../../.agents/skills/firego-new-module/SKILL.md) 与根目录 [AGENTS.md](../../AGENTS.md) 为准；门禁统一执行 `bash scripts/verify.sh --fast` / `bash scripts/verify.sh --full --json`。下文路径与命令已按当前基线修订，但不再作为独立执行依据。

> 定位：FireGo 是 **AI 时代黄金样板仓**，坚持薄底座，不做重型插件 SDK、事件总线或多仓热插拔。
> 当你希望把一个**外部 GitHub 仓库**或**全新业务子系统**接入 FireGo 时，采用 **Absorb & Adapt**：把外部仓库视作可执行需求说明书，由 AI 吸收核心领域模型、算法与交互意图，按本规范重写为原生干净代码，避免冗余依赖与重型适配层。
> 编译上线后模块**自动出现在「组织权限 → 模块中心」**，并**自动支持在「套餐管理」中按模块一键授权给租户**。
> 跨项目同步底座升级采用**原子 commit + 本目录变更说明 + AI 定向合入 + 门禁验真**，不追求机械零冲突 merge。

---

## 1. 模块边界原则（GoFrame 模块化对齐）

1. **垂直切片自包含**：模块后端代码收敛在 `server/addons/<moduleName>/`，前端代码收敛在 `web/src/views/addons/<moduleName>/` 与 `web/src/api/addons/<moduleName>/`，便于 AI 完整读取上下文，也便于未来整块移除。
2. **严格单向依赖**：
   - 允许：`addons/<mod>` → `internal/service`（面向接口）、`internal/library/*`、`utility/*`；
   - **禁止**：主干 `internal/*` 反向 `import` 任何具体 `addons/<mod>`；
   - **禁止**：`addons/<modA>` 与 `addons/<modB>` 互相 `import`（跨模块通信走主干抽象接口或消息队列 `internal/library/queue`）。
3. **无伪热插拔，全链路受控**：
   - 模块增减由编译期 `server/addons/modules/<moduleName>.go` 决定，无需手写空壳 `Install/Upgrade/UnInstall`；
   - 运行期启停由平台「模块中心」统一控制：HTTP 与 WebSocket（事件名符合 `admin/addons/<name>/...`）自动受控；**模块内自定义的 Cron 与 Queue 任务必须在入口首行调用 `if !addons.IsModuleEnabled(ctx, global.GetSkeleton().Name) { return nil }`**。

---

## 2. 接入 5 步清单（给 AI 执行的标准 SOP）

### Step 1：确定模块身份与数据归属域

在 `server/addons/<moduleName>/main.go` 的 `addons.Skeleton` 中声明：

| 字段 | 要求 | 示例 |
|---|---|---|
| `Name` | 唯一英文小写标识（2～24 字符，与目录名一致） | `"ticket"` |
| `Label` | 简洁中文模块名（≤20 字） | `"工单中心"` |
| `Group` | `1=业务模块` / `2=外部集成` / `3=平台扩展` / `4=开发示例` | `1` |
| `Scope` | 数据归属域：`tenant`（默认） / `platform` / `account` | `"tenant"` |
| `MenuRoot` | 本模块在 `hg_admin_menu` 中的根菜单 `name` | `"ticket"` |
| `Version` | 语义化版本号 | `"v1.0.0"` |
| `Repo` | 可选：来源 GitHub 仓库或说明链接 | `"https://github.com/..."` |

`Scope` 为空时由 `NormalizeScope` 归一为 `tenant`；仅允许 `platform` / `tenant` / `account`，其他值在 `RegisterModule` 阶段直接 panic（fail-closed）。

### Step 2：数据库建表、模块配置与多租户归属（强制）

遵循 `AGENTS.md` 与 [../multi-tenant/08-codegen-data-scope.md](../multi-tenant/08-codegen-data-scope.md)：
- **`tenant` 域模块**：
  - 业务表必须含 `tenant_id BIGINT NOT NULL DEFAULT 0`；
  - ORM 统一走 `handler.Model(dao.Xxx.Ctx(ctx))`，严禁裸用 `g.DB().Model(...)` 绕过租户过滤；
  - **归属列零暴露**：`ListInp`/`ExportModel`/前端表单与搜索均不得暴露 `tenant_id`/`merchant_id`/`user_id`（仅保留在 `InsertFields`/`UpdateFields` 供 `SaveTenant` 写入白名单使用）；
  - **模块配置**：若模块需要配置项，统一初始化到 `hg_sys_addons_config`（`tenant_id = 0` 默认模板），并通过 `service.SysAddonsConfig()` 读写，自动获得「平台默认 + 租户覆盖隔离」能力，严禁自行裸查配置表。
- **`platform` 域模块**：
  - 表登记至 `hgorm.RegisterSharedTable`；所有读写敏感方法首行调用 `hgorm.RequirePlatformIdentity(ctx, "<模块名>")`；
  - 必须将模块的权限前缀与 `MenuRoot` 登记到 `server/internal/consts/tenant.go` 的 `PlatformOnlyModules`（防止漏入租户套餐）。
- **`account` 域模块**：表含 `account_id` 无 `tenant_id`，登记 `hgorm.RegisterAccountOwnedTable`，Model 层关闭 `FilterAuth`。
- 业务表命名 `hg_<domain>_*`；建表、默认配置与菜单脚本统一以**幂等 SQL** 落地至
  `server/storage/data/migrate/biz_<domain>_<NNN>_<topic>_{pgsql,mysql}.sql`（双端基名成对）。
  业务 `biz_*` 自动排在全部底座 `p<N>` 之后执行并受 `ARCH-07` 守卫，独立编号不与底座升级撞号；
  底座自身迁移才用 `p<N>_*_{pgsql,mysql}.sql`。**严禁改动已发布迁移**，种子同步追加 `server/storage/data/hotgo-pg.sql` 末尾。

### Step 3：后端微架构落位与隐式注册

标准目录结构（可参考 `server/addons/hgexample/`；注意 `hgexample` 已从生产运行期摘除，仅作代码结构参考与回归测试夹具，不是运行期已注册模块）：

```text
server/addons/<moduleName>/
├── main.go                    # 定义 module，注册 Skeleton(含 Scope/MenuRoot/Repo)
├── global/                    # global.go + init.go
├── api/admin/<submod>/        # HTTP 契约 Req/Res
├── controller/admin/sys/      # 薄控制器（仅参数透传）
├── service/                   # 模块内独立 service 接口
├── logic/                     # logic.go + sys/<submod>.go（业务实现）
├── model/input/sysin/         # 入参/出参/Filter 校验（归属列零暴露）
├── router/                    # admin.go + genrouter/（路由前缀必须用 addons.PlaneRouterPrefix(ctx, scope, name)）
├── crons/                     # 可选定时任务（入口必须判 addons.IsModuleEnabled）
├── queues/                    # 可选队列消费（入口必须判 addons.IsModuleEnabled）
└── consts/                    # 模块字典与常量
```

在 `server/addons/modules/<moduleName>.go` 添加一行隐式注册：

```go
package modules

import _ "hotgo/addons/<moduleName>"
```

若模块包含 WebSocket 事件路由，事件名必须使用 `admin/addons/<moduleName>/<event>`（或 `addons/<moduleName>/<event>`）格式，以便统一接入运行期启停熔断。

### Step 4：前端页面与菜单绑定

- API 封装：`web/src/api/addons/<moduleName>/index.ts`（统一用 `@/utils/http/axios` 的 `http.request`）；
- 页面组件：`web/src/views/addons/<moduleName>/`（纯 Naive UI，严禁内联 `style`，字典走 `useDictStore`，权限走 `usePermission`）；
- 菜单 SQL：创建根菜单 `name = "<MenuRoot>"`（与 `Skeleton.MenuRoot` **精确一致**）及其页面/按钮子节点，并授予平台 `super` 角色。
  - **无需额外手配模块中心或套餐表**：只要 `Skeleton.MenuRoot` 与 `hg_admin_menu.name` 一致，模块编译启动后会自动出现在「组织权限 → 模块中心」，且非 `platform` 域模块会自动出现在「套餐管理」的按模块快捷勾选区。

### Step 5：接入验收门禁（AI 完成前必跑）

AI 完成外部模块集成后，必须全部通过以下门禁方可交付：

1. **统一快速门禁**：`bash scripts/verify.sh --fast --json`（含 arch-doctor/go build/go vet/web build/frontend-typecheck/frontend-unit-test）
2. **全量门禁**：`bash scripts/verify.sh --full --json`（含独立验证库 `test-tenant.sh --fresh` 与 `git diff --check`）
3. **模块单测与多租户隔离验证**：
   - `tenant` 域：断言租户 A 不可见/不可改租户 B 数据，且归属列未暴露在 `ListInp`/`ExportModel`；
   - `platform` 域：断言租户身份调用被拒、且不可写入租户套餐；
   - 若含定时任务/队列：断言模块停用时任务跳过执行。

---

## 3. 给 AI 的推荐提示词模板

以后拉取外部仓库集成时，可直接这样下发指令：

> 请参考 `AGENTS.md` 与 `.agents/skills/firego-new-module/SKILL.md`（本文为 SUPERSEDED 历史背景），将仓库 `<GitHub URL>`（或以下需求）作为独立业务模块 `<moduleName>` 集成到 FireGo：
> 1. 数据归属域：`tenant`（或 `platform` / `account`）；
> 2. 在 `server/addons/<moduleName>/` 与 `web/src/views/addons/<moduleName>/` 按规范实现，并在 `Skeleton` 中正确声明 `Scope`、`MenuRoot`、`Repo`；
> 3. 若有模块配置走 `service.SysAddonsConfig()` 租户覆盖机制，若有 Cron/Queue 入口加入 `addons.IsModuleEnabled` 守卫，若有 WS 事件遵循 `admin/addons/<moduleName>/...` 命名；
> 4. 按 Absorb & Adapt 原生重写；业务表用 `hg_<domain>_*`，迁移用 `biz_<domain>_<NNN>_*_{pgsql,mysql}.sql`，双端成对并同步种子，严禁改动既有迁移；
> 5. 补齐隔离/权限单测，并跑通 `bash scripts/verify.sh --fast` 与 `bash scripts/verify.sh --full --json`。
