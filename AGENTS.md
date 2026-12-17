# FireGo 项目开发规范

**生成或修改任何代码前，必须完整阅读本文档。**
本文件是全局宪法（精炼版），只承载每次任务都必须立刻可见的事实与红线；专题细节按需加载
`.agents/skills/firego-*`（索引见 §10），不得以本文件简短为由跳过对应 Skill。

---

## 核心心智模型（新 AI 必读）

FireGo 是**多租户 C 架构 + 单二进制双面分离**框架，**不是**单用户 RBAC：未特别说明时，新业务默认
**租户域 + `tenant_id` 行级隔离 + 走 `/tenant`**。实时同源数据（账号模型/双面拓扑/核心表/租户可覆盖
配置键/默认业务域）看 `cd server && go run main.go inspect --json` 的 `architecture` 段。

**① 全局账号 C 架构**（默认 `authMembership.model=account`）：`hg_admin_account`（全局自然人账号，
登录名全局唯一、手机号非空时唯一）↔ `hg_admin_member`（某租户内的成员关系，含
`account_id`/`tenant_id`/`dept_id`/`role_id`；一个账号可属多个租户，登录后选租户）↔ `hg_sys_tenant`
（租户实体）。平台身份 = `tenant_id=0 && dept.type='company'`；租户内层级 `tenant → merchant → user`。

**② 单二进制双面分离**（同进程同端口，按身份强制隔离，`ARCH-08`）：

```
控制面    ?plane=platform → /platform/* → PlatformAuth → PlatformLoginRequiredRouter（仅租户含功能授权/模块/菜单/运维/开发工具）
业务面    ?plane=tenant   → /tenant/*   → TenantAuth    → LoginRequiredRouter（全部租户业务研发与 AI 调试默认入口）
平台→租户 租户列表签发 30s 一次性 Handoff 票据（super/readonly 双模式，独立标签页 sessionStorage 隔离）
旧入口    /admin/* 仅 router.admin.legacyCompat=true 兼容过渡，禁止作为新业务开发/验证入口
```

**③ 三域归属决策表**（业务需求默认 `tenant` 域）：

| 域 | 适用场景 | 表字段 | 路由注册表（面） | 守卫要求 |
|----|----------|--------|------------------|----------|
| `platform` | 平台统一维护的共享数据（菜单/套餐/定时任务等） | 无归属列，须登记 `hgorm.SharedTables` | `PlatformLoginRequiredRouter`（`/platform`） | `hgorm.RequirePlatformIdentity` + 登记 `consts.PlatformOnlyModules`，禁止授予租户 |
| `tenant`（**默认**） | 租户内业务数据 | `tenant_id`（可叠加 `merchant_id`/`user_id`/`created_by`） | `LoginRequiredRouter`（`/tenant`） | `handler.Model` + `hook.SaveTenant`；读取 `FilterTenant` + `FilterAuth` |
| `account` | 跨租户归属自然人的个人数据 | `account_id`（不含 `tenant_id`），须 `hgorm.RegisterAccountOwnedTable` | `LoginRequiredRouter`（`/tenant`） | `handler.FilterAccount` 且强制 `FilterAuth: false`；菜单同样登记 `consts.PlatformOnlyModules` |

**④ 写代码前必答 3 问**：① 表归哪个域（`tenant` 默认带 `tenant_id` / `account` 带 `account_id` /
`platform` 无归属列且登记共享表）？② 挂哪个面（`/tenant` 或 `/platform`）？③ 用什么账号验证
（租户业务用真实租户成员账号 `tenant_id > 0`，**严禁用平台超管 `admin` 测**）？

## 0. 运行基线与黄金样板定位

- 后端 Go（module `hotgo`）+ GoFrame v2；前端 Vue 3 + Vite + TypeScript + Naive UI + Pinia
- PostgreSQL 为验收库（`bash scripts/test-tenant.sh --fresh`），MySQL 迁移脚本同步维护
- 本地开发：`bash scripts/dev.sh`（前后端双热更新）；打包：`bash scripts/start.sh`
- **禁止新增第三方 Go / npm 依赖**（需框架级设计与 Goal 授权）
- FireGo 是**AI 时代黄金样板仓**：薄底座，不做重型 SDK/事件总线/多仓热插拔。只守 3 条结果护栏：
  ① 数据与迁移命名空间边界；② 多租户、登录前去指纹、日志脱敏、CORS 与 Context 取消；③ 本规范 + Skills + 自动门禁。
- **双面开发铁律**：平台治理走 `/platform`；全部租户业务研发与 AI 调试一律走 `/tenant`
  （真实租户 `tenant_id > 0`），禁止在平台端开发或验证业务；旧 `/admin` 仅供 `legacyCompat` 过渡。
- 外部仓库采用 **Absorb & Adapt**：将其视作可执行需求说明书，由 AI 吸收领域模型/算法并按本规范原生重写，
  不机械搬入依赖与重型适配层；跨项目底座升级采用**原子 commit + AI 定向合入 + 门禁验真**。

## 无需浪费 Token 读取的目录

- `server/.temp/`、`web/node_modules/`、`web/dist/`（构建产物与依赖）
- `docs/**/evidence/`、`docs/multi-tenant/evidence/`（历史留证，不代表现行规范）
- `server/storage/data/hotgo.sql`（历史 MySQL 导出，现行种子以 `server/storage/data/hotgo-pg.sql` 与迁移为准）
- `server/resource/public/**`、`server/internal/packed/**`（静态资源与打包产物）
- `web/pnpm-lock.yaml`（除依赖边界核对，避免整文件读取）

## 任务路由（先读谁 → 第一条命令）

| 任务 | 先读文档 / Skill | 第一条命令 |
|------|------------------|------------|
| 新增模块 / 外部集成 | `.agents/skills/firego-new-module/SKILL.md` | `cd server && go run main.go inspect --json` |
| 业务模块接入审批 / 复用设计器 | `.agents/skills/firego-new-module/SKILL.md`、`.agents/skills/firego-change-recipes/SKILL.md` | `cd server && go test ./internal/service -run TestBizApprovalBridge` |
| CRUD / 给表加字段 | `.agents/skills/firego-crud-codegen/SKILL.md`、`.agents/skills/firego-change-recipes/SKILL.md` | `cd server && go run main.go gen crud --table <t> --scope tenant --dry-run --json` |
| 迁移 / 种子 | `.agents/skills/firego-db-migration/SKILL.md` | `cd server && go run main.go inspect --json \| jq '.migrations'` |
| 前端页面 | `.agents/skills/firego-frontend-naive/SKILL.md` | `cd web && pnpm typecheck` |
| 菜单 / 权限 / 租户功能授权 | `.agents/skills/firego-change-recipes/SKILL.md`、`.agents/skills/firego-new-module/SKILL.md` | `cd server && go run main.go doctor --json` |
| 运行期 / 测试排障 | `.agents/skills/firego-change-recipes/SKILL.md` | `bash scripts/preflight.sh` |
| 验证门禁 | `AGENTS.md`、`.agents/skills/firego-change-recipes/SKILL.md` | `bash scripts/verify.sh --fast --json` |

## 1. 技术栈

| 层 | 技术 |
|----|------|
| 后端语言 | Go，module 名 `hotgo` |
| 后端框架 | GoFrame v2（gdb、ghttp、gcron、gerror、gctx、gjson、gvar） |
| 前端框架 | Vue 3 + Vite + TypeScript |
| UI 组件库 | **Naive UI**（未经允许不得引入其他 UI 库） |
| 状态管理 | Pinia |
| HTTP 客户端 | 项目封装 `@/utils/http/axios`（`http.request`），**禁止直接使用 axios** |
| 代码生成 | CLI `go run main.go gen ...`（复用 P8 三域引擎） |

## 2. 目录地图

```
server/
├── addons/                       # 插件（独立微架构，见 §5）
│   ├── modules/                  # 隐式注册（每插件一个匿名 import 文件）
│   └── <addonName>/
├── api/admin/<module>/           # HTTP 契约：Req/Res + g.Meta
├── internal/
│   ├── consts/                   # 常量与字典选项（定义 + init 注册）
│   ├── controller/admin/sys/     # 薄控制器（仅透传）
│   ├── crons/  queues/           # 主模块定时任务与队列
│   ├── logic/sys/                # 业务实现（sSysXxx + init 注册）
│   ├── library/                  # 基础库（addons/dict/hgorm/tenantconf/cache/queue/cron）
│   ├── service/                  # 接口 ISysXxx + 注册函数（只改 sys.go）
│   ├── dao/                      # 对外 DAO；internal/dao/internal/ CLI 生成，禁止手改
│   ├── model/{entity,do,input/sysin}/   # entity/do CLI 生成，禁止手改
│   └── router/{admin.go,dual_plane.go,genrouter/}   # 路由；dual_plane.go 双面入口，genrouter 每个生成模块一个文件
├── resource/generate/default/    # 代码生成模板（只读参考，禁止修改）
├── storage/data/{migrate,hotgo-pg.sql}
└── utility/                      # convert/excel/validate/aikit 等
web/src/
├── api/<module>/index.ts         # HTTP 封装
├── views/<module>/{index.vue,edit.vue,model.ts}
├── components/                   # BasicTable / BasicForm / BasicModal
├── store/modules/dict.ts         # 字典 store
└── utils/{http/axios.ts,dateUtil.ts,plane.ts}   # plane.ts：双面判定与 Storage 隔离
```

## 3. 后端分层铁律

```
api（HTTP契约） → controller（参数透传） → service（接口） → logic（业务实现） → dao（数据访问）
```

- **controller**：不写业务逻辑、**禁止直接调用 dao**，只转调 service
- **logic**：不出现 HTTP 代码；校验走 `Filter()` / `g.Validator()`，不重复 Filter 已做校验
- **service**：主模块接口只在 `internal/service/sys.go` **追加**，禁止新建文件
- **dao**：`internal/dao/internal/`、`entity/`、`do/` 由 CLI 生成，**禁止手改**
- 列名必须 `dao.XxxTable.Columns().FieldName`，**禁止硬编码字段名字符串**
- `Edit` 以 `in.Id > 0` 区分更新/新增，分别用 `XxxUpdateFields` / `XxxInsertFields`


完整六件套模板、标准 CRUD 接口清单、字典/缓存/日志/错误/数据权限/树表模板见
`.agents/skills/firego-crud-codegen/SKILL.md`。

## 4. 多租户 4 条红线

1. **业务表必须含归属列**（`tenant_id` 或 `account_id`），增改经 `handler.Model` + `hook.SaveTenant`
   维护；**禁止裸 `g.DB()` 绕过租户过滤**写业务表。
2. **平台专属能力必须双保险**：`hgorm.RequirePlatformIdentity(ctx, "<动作>")` + 在
   `consts.PlatformOnlyModules` 登记（权限前缀/`MenuRoot`），**禁止进入租户功能授权与开通授权**；
   逗号分隔菜单权限统一经 `consts.IsPlatformOnlyMenuPermissions` 判定（豁免 `home_account` 的 `/tenant/info`）。
3. **两层租户权限天花板**：第一层由平台「租户功能授权」（`hg_sys_tenant_menu` + `member_limit`）划定租户可用模块/菜单与成员上限；第二层租户角色授权全部读写入口须受 `GetTenantAllowedMenuIds` 约束，回收模块时事务内级联裁剪全部角色并刷新 Casbin；新增/恢复成员须在事务内调 `AssertTenantMemberLimit`。
4. **共享表必须显式登记**：无 `tenant_id` 的表只有在 `hgorm.SharedTables` 白名单内才允许身份请求访问，
   未登记 fail-closed；角色关联表（`hg_admin_role_menu`/`_casbin`）与 `hg_sys_tenant_menu` 不得登记。
5. **插件配置必须经 `service.SysAddonsConfig()`** 读写 `hg_sys_addons_config`（0 平台模板 / T 租户覆盖），
   **禁止裸查裸写**；租户只能覆盖平台模板已有 key，平台配置强制平台身份，只读代管态禁止写入。

## 5. 插件（Addon）核心规范

- 定位：按业务域聚合目录、便于整块删除与菜单售卖，不追求跨项目零耦合热插拔；插件间**完全隔离**，
  **禁止 import 另一个插件的包**（`ARCH-02`），跨插件协作只能经主模块 service。
- 入口 `main.go` 注册 `addons.Skeleton`，**必须显式声明合法 `Scope`**（`platform`/`tenant`/`account`，
  `ARCH-05`）与 `MenuRoot`（对应 `hg_admin_menu.name`，供「租户功能授权」按模块卡片自动分组）。
- 双面插件路由用 `PlaneRouterPrefix(ctx, scope, name)` 并选 `PlatformAuth`/`TenantAuth`；
  `platform` 入 `/platform`，`tenant`/`account` 入 `/tenant`，禁止跨面注册（`ARCH-08`）。
- 旧 `/admin` 前缀仍用 `addons.RouterPrefix` 生成，仅在 `router.admin.legacyCompat=true` 时保留；
  **禁止在路由文件硬编码前缀**：
  `/admin/<name>/...`、`/api/<name>/...`、`/home/<name>/...`、`/socket/<name>/...`。
- 编译期注册 + 运行期启停（模块中心 `/addons/status`）：HTTP 由 `service.Middleware().Addon` 熔断；
  WebSocket 事件名必须为 `admin/addons/<name>/<event>` 或 `addons/<name>/<event>`。
- 插件 `crons/`、`queues/` 执行入口**首行必须**熔断（`ARCH-04`）：
  `if !addons.IsModuleEnabled(ctx, global.GetSkeleton().Name) { return nil }`。
- 隐式注册：`server/addons/modules/<name>.go` 仅 `import _ "hotgo/addons/<name>"`。
- 调用主模块服务时在插件 input 层**继承主模块 input 结构**，避免 import cycle。
- 插件配置、路由、genrouter、完整目录结构与检查清单见 `.agents/skills/firego-new-module/SKILL.md`。

## 6. 前端四条红线

1. HTTP 只走 `@/utils/http/axios` 的 `http.request`，**禁止直接使用 axios**（`ARCH-06`）。
2. UI 只用 Naive UI（及项目在其上封装的 `BasicTable`/`BasicForm`/`BasicModal`），**禁止引入
   Element Plus、Ant Design Vue 等其他 UI 库**。
3. 字典值一律 `useDictStore` 渲染（`dict.getLabel` / `dict.getOption` / `dict.getOptionUnRef`，**无 `dict.getOptions`**），**禁止硬编码枚举文本**。
4. **禁止内联 `style`**（用 props 或 scoped class，穿透用 `:deep(...)`）；**禁止在源码里硬编码
   菜单路由路径**（路由由后端菜单驱动，权限用 `hasPermission`）。

Vue 3 使用 `<script setup>` + Composition API；字典选项传组件用 `dict.getOption('XxxOptions')`（返回
`ComputedRef`）或 `computed(() => dict.getOptionUnRef('XxxOptions'))` 保持响应式。组件矩阵、model.ts、API 封装与完整
检查清单见 `.agents/skills/firego-frontend-naive/SKILL.md`。

## 7. AI 工具链命令速查

| 目的 | 命令 |
|------|------|
| 实时自省（架构拓扑/模块/字典/迁移号/CLI/硬约束；`--map` 按需项目地图） | `cd server && go run main.go inspect --json` / `inspect --json --map` |
| 统一门禁（fast/full + JSON 报告） | `bash scripts/verify.sh --fast --json` / `bash scripts/verify.sh --full --json` |
| 架构体检（9 规则，ERROR 退出码 1） | `cd server && go run main.go doctor --json` / `bash scripts/check-arch.sh` |
| 生成插件骨架 | `cd server && go run main.go gen addon --name <n> --label <l> --dry-run --json` |
| 按表生成 CRUD（三域） | `cd server && go run main.go gen crud --table <t> --scope tenant --dry-run --json` |
| 生成 DAO / service | `cd server && go run main.go gen dao` / `gen service [--addon <n>]` |
| 全量回归（独立验证库） | `bash scripts/test-tenant.sh --fresh` |
| 本地双热更新 | `bash scripts/dev.sh` |
| 生产打包 | `bash scripts/start.sh` |

- 代码生成**先 `--dry-run --json` 审阅清单再落盘**；写源码只允许本地 CLI，HTTP 接口永远只读。
- **5 秒局部单测**：`cd server && go test ./internal/library/hggen/views/ -run TestName -count=1`（前端纯单测：`cd web && pnpm test:unit`）。
- 交付前必跑：`bash scripts/verify.sh --fast --json` → `bash scripts/verify.sh --full --json`（`--full` 覆盖 arch-doctor、go build/vet、web 构建、typecheck/单测、独立验证库回归与 `git diff --check`）。

## 8. 常用底线

- **字典**：枚举只在 `internal/consts` 定义并 `dict.RegisterEnums` 注册；使用 `dict.GetOptionLabel` / `dict.HasOptionKey`，前端不硬编码。
- **错误**：业务错误 `gerror.New`，底层错误 `gerror.Wrap` 附上下文；controller 直接透传，**禁止** `fmt.Println` / `g.Log().Error` 重复打印。
- **响应**：统一 `{code,message,timestamp,traceID,data}` 由框架中间件生成，**禁止** controller 手动 `Write`/`WriteJSON`。
- **缓存**：统一 `cache.Instance()`，**禁止直接 `g.Redis().Do()`**；Key 集中定义在 consts，更新后主动失效。
- **日志**：必须传 `ctx`；Info 记关键流程、Warning 记已降级异常、Panic 仅启动致命缺失；**禁止**裸打印调试信息。
- **迁移与业务数据边界**：底座 `p<N>_*_{pgsql,mysql}.sql` 与业务 `biz_<domain>_<NNN>_*_{pgsql,mysql}.sql` 均须双端成对（`ARCH-07`）；`p<N>` 按数值序先执行，`biz_*` 自动排在其后且不与底座撞号。业务表用 `hg_<domain>_*`；**严禁修改已发布迁移**，种子统一追加 `hotgo-pg.sql` 末尾；细节见 `.agents/skills/firego-db-migration/SKILL.md`。
- **基础库**：**禁止未经框架级设计与 Goal 授权修改 `internal/library/`**；获授权的最小扩展必须保持向后兼容并补齐回归测试。

## 9. 常见错误禁止清单

**后端**
- 禁止 controller 直接调用 dao、写业务逻辑
- 禁止硬编码字段名字符串（用 `dao.Table.Columns().Field`）
- 禁止手改 `entity/`、`do/`、`dao/internal/`、`server/resource/generate/default/**`
- 禁止 logic 重复做 `Filter()` 已完成校验
- 禁止在 `internal/service/sys.go` 之外新建主模块 service 文件
- 禁止插件 import 其他插件；禁止插件路由硬编码前缀
- 禁止平台控制器进入 `/tenant`，禁止租户业务/通用生成路由进入 `/platform`（`ARCH-08`）
- 禁止新增第三方依赖；禁止未经授权改 `internal/library/`
- 禁止在 HTTP 接口暴露写源码能力；写盘仅限本地 `gen` CLI

**前端**
- 禁止直接使用 axios，必须 `http.request`
- 禁止硬编码字典值文本，必须 `dict.getLabel()`
- 禁止 Naive UI 以外的 UI 框架
- 禁止内联 style
- 禁止在源码里硬编码菜单路由路径
- 禁止使用 `n-layout-page-header` 顶部占位说明卡片（`ARCH-06` 强制检查）

## 10. 仓库级 Skills 索引

| Skill | 何时加载 |
|-------|---------|
| `.agents/skills/firego-new-module/SKILL.md` | 新建插件、集成外部 GitHub 仓库、插件路由/启停/配置/定时任务/队列 |
| `.agents/skills/firego-crud-codegen/SKILL.md` | `gen crud`、六件套写法、字典、缓存、日志、错误、数据权限、树表 |
| `.agents/skills/firego-db-migration/SKILL.md` | 建表、双端迁移、种子同步、共享表登记、`--fresh` 验证 |
| `.agents/skills/firego-frontend-naive/SKILL.md` | 前端页面、API/model.ts、BasicTable/BasicForm、字典与权限、scoped CSS |
| `.agents/skills/firego-change-recipes/SKILL.md` | 高频任务配方：加字段、菜单权限、排障、WebSocket、Excel 导入 |

## 11. 参考实现

| 文件 | 说明 |
|------|------|
| `server/api/admin/curddemo/curddemo.go` | API 契约标准写法 |
| `server/internal/controller/admin/sys/curd_demo.go` | 薄控制器 |
| `server/internal/logic/sys/curd_demo.go` | Logic（关联/导出/字段过滤） |
| `server/internal/model/input/sysin/curd_demo.go` | 入参/出参模型 |
| `server/internal/router/genrouter/curd_demo.go` | 主模块路由注册 |
| `server/addons/hgexample/{main.go,router/genrouter/init.go,logic/sys/config.go}` | 插件入口 / 插件 genrouter / 插件调用主模块服务。**已从生产运行期摘除**（`addons/modules/` 不再隐式导入），**仅作插件代码结构参考与回归测试夹具**，不是运行期已注册模块 |
| `web/src/views/curdDemo/{model.ts,index.vue,edit.vue}` | 前端 CRUD 标准写法 |
| `web/src/views/system/module/index.vue` | 最新干净风格（`:deep`） |
| `web/src/views/develop/aiCode/` | 零漂移只读工作台（实时数据驱动） |
| `server/addons/cms/logic/sys/approval_callback.go` | 外部业务插件经 `RegisterBizApprovalModule` 零耦合接入审批中心样板 |
| `web/src/views/addons/approval/{form/FormDesignerCore.vue,flow/TreeCanvas.vue}` | 可复用所见即所得表单设计器与 GFlow 钉钉式树形流程设计器 |
| `server/internal/logic/sys/tenant_auth.go` | 两层租户功能授权天花板、事务级联回收与成员上限行锁校验样板 |
| `web/src/views/system/tenant/{TenantCardGrid.vue,TenantFeaturePicker.vue,TenantAuthDrawer.vue}` | 默认卡片运维视图、树感知模块卡片+菜单树联动授权与抽屉竞态防线样板 |
| `server/resource/generate/default/{curd,addon}/` | 生成模板（参考，禁止修改） |

## 12. 升级与专题文档

- AI-Native 底座：`docs/framework-upgrade/05-ai-native-foundation-design.md`、`docs/framework-upgrade/06-ai-native-foundation-goal-executable.md`
- 模块中心（UPG-M1）：`docs/framework-upgrade/01-module-center-design.md`
- 开发工作流（UPG-D1）：`docs/framework-upgrade/04-dev-workflow-goal-executable.md`
- 双面分离（UPG-DP1）：`docs/framework-upgrade/09-dual-plane-separation-goal-executable.md`
- 代码生成双面适配（UPG-DP2）：`docs/framework-upgrade/11-codegen-dual-plane-goal-executable.md`
- 租户面子功能安全收口（UPG-DP3）：`docs/framework-upgrade/12-tenant-subfeature-cleanup-goal-executable.md`
- 代码生成数据归属（DESIGN ONLY，执行以 skills 为准）：`docs/multi-tenant/08-codegen-data-scope.md`
- 多租户文档入口（现状与回归基线）：`docs/multi-tenant/README.md`
- AI 协作工作流指南：`docs/framework-upgrade/14-ai-goal-workflow-guide.md`
- AI 研发闭环加固（UPG-A3）：`docs/framework-upgrade/15-ai-dev-loop-hardening-goal-executable.md`
- 清除冗余页头与菜单图标规范（UPG-UX2）：`docs/framework-upgrade/18-remove-page-header-card-goal-executable.md`
- 租户功能授权天花板与卡片运维升级（UPG-AUTH1）：`docs/framework-upgrade/19-tenant-feature-auth-and-card-ux-goal-executable.md`
- 历史接入指南（SUPERSEDED，已由 `firego-new-module` 取代）：`docs/framework-upgrade/03-ai-module-integration-guide.md`
