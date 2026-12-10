# UPG-A1 架构设计：FireGo AI-Native 工程底座

> 升级编号：`UPG-A1`（AI-Native Engineering Foundation）
> 状态：`DONE`（2026-12-10 完成，证据见 `evidence/a1/`）
> 制定日期：2026-12-10
> 关联执行计划：[06-ai-native-foundation-goal-executable.md](06-ai-native-foundation-goal-executable.md)
> 前置升级：[01-module-center-design.md](01-module-center-design.md)（UPG-M1）· [04-dev-workflow-goal-executable.md](04-dev-workflow-goal-executable.md)（UPG-D1）· [08-codegen-data-scope.md](../multi-tenant/08-codegen-data-scope.md)（MT-08）
> 后续菜单口径（UPG-IA1，2026-12-10）：模块中心归入「组织权限」；本文所述代码生成、AI 代码及生成演示现归入「系统运维」，生产环境按子菜单 name 精准隐藏开发项；「关于」已安全清除；「资金管理」为默认停用隐藏的独立一级菜单。

---

## 1. 背景与核心设计哲学

在 Vibe Coding / AI Agent 主导编码的研发形态下，FireGo 现有开发体验面临三个结构性问题：

1. **确定性资产被锁在 Web 表单里**：v3.1.0（P8）投入大量精力完成了 `hggen` 的三域归属（`platform`/`tenant`/`account`）、归属列七输出面隐藏与 fail-closed 校验，但调用入口仍强耦合在后台网页 `/develop/code` 与 `hg_sys_gen_codes` 表记录中，AI Agent 无法通过一条简洁 Shell 命令直接驱动。
2. **靠长文档教 AI 效率递减**：[AGENTS.md](../../AGENTS.md) 已膨胀至 960 行 / 35 KB，每次对话都在稀释注意力，且人工维护的文本天然与代码漂移；AI 真正需要的是**可执行的 CLI + 实时自省 JSON + 精确报错的静态体检器**。
3. **缺少统一、不发霉的 AI 能力入口**：开发者希望在保留既有「开发工具 → 代码生成」页面的同时，新增一个「开发工具 → AI 代码」页面查看 AI 约束与 CLI 能力——但如果做成前端硬编码静态文案，几周内就会过时；它必须由**后端同一套自省与体检引擎实时驱动**，并附带“一键拼装/复制 CLI 命令与 AI Prompt”的真实生产力能力。

### 核心分工原则

> **确定性工具出 80 分合规骨架（0 Token、0 规范漂移） + AI 专注改 20% 差异化业务逻辑 + 自动化架构体检与多租户门禁兜底验证。**

- **保留既有「代码生成」页面**：人用 Web 可视化预览/微调，AI 用无头 CLI 跑命令行，底层共用同一套 `hggen` 引擎；且「开发工具（`Develops`）」在生产环境由 `gmode.IsProduct()` 自动隐藏，不污染线上业务后台。
- **零重型基建**：不引入自建 RAG、向量库或私有 MCP Server，坚持 **纯 Shell CLI + `--json` + 仓库级 Skills + 零漂移只读工作台**，确保 ZCode / Claude Code / Kimi / Cursor 等任意 AI 工具零配置即用。

---

## 2. 五大支柱架构全景

```text
                        ┌──────────────────────────────────────────────┐
                        │        FireGo AI-Native 工程底座 (UPG-A1)      │
                        └──────────────────────┬───────────────────────┘
          ┌───────────────────┬────────────────┼────────────────┬──────────────────┐
          ▼                   ▼                ▼                ▼                  ▼
  [Pillar 1: inspect]  [Pillar 2: gen]  [Pillar 3: doctor] [Pillar 4: Context] [Pillar 5: Web UI]
  实时框架自省 JSON     无头代码生成 CLI   AST+静态架构体检    AGENTS.md 瘦身     开发工具 → AI 代码
  模块/白名单/字典/     gen addon/crud/   7 条确定性规则      + 4 个仓库级       实时健康看板 +
  最新迁移号/CLI清单    dao/service       报错带行号与修法    .agents/skills/    CLI/Prompt 复制台
          │                                     │                                  ▲
          └────────────── 同一套只读数据引擎（零漂移）──────────────────────────────┘
```

---

## 3. 各支柱详细设计

### 3.1 Pillar 1：框架实时自省引擎（`inspect`）

新建纯分析工具包 `server/utility/aikit/`（遵循 `AGENTS.md`：不随意侵入受保护的 `internal/library/` 核心，复用各包既有公开只读接口），并提供 CLI 子命令 `go run main.go inspect [--json]`：

**实时聚合输出结构（`InspectReport`）**：

| 字段 | 数据来源（100% 实时读取，零硬编码） | 用途 |
|---|---|---|
| `appVersion` / `goVersion` | `consts.VersionApp`、`runtime.Version()` | 让 AI 精确知晓版本基线 |
| `modules` | `addons.GetSkeletons()` | 当前编译注册模块（`name`/`label`/`scope`/`menuRoot`/`version`/`repo`） |
| `platformOnlyModules` | `consts.PlatformOnlyModules` | 平台专属前缀与页面菜单清单（防止漏入租户套餐） |
| `sharedTables` | `hgorm.SharedTables()`（排序输出） | 共享表白名单清单 |
| `dicts` | `dict.GetAllEnums()` + `dict.GetAllFunc()`（排序输出） | 系统可用字典 Key 与名称，避免重复定义 |
| `migrations` | 扫描 `server/storage/data/migrate/` | 当前最大编号（如 `18`）、下一可用前缀（如 `p19_`）、脚本总数 |
| `cliCommands` | 单一注册表 `aikit.CLICommands()` | `gen` / `inspect` / `doctor` 全量命令、参数、示例 |
| `hardRules` | 与 `doctor` 规则 ID 同源的硬约束清单 | 架构红线与对应自动检测规则 ID |

### 3.2 Pillar 2：面向 AI 的无头代码生成 CLI（`gen`）

在 `server/internal/cmd/` 新增 `gen.go` 并注册 `Gen` 子命令至 `Main.AddCommand(...)`，封装 4 个子能力（均支持 `--json` 结构化输出，写文件类支持 `--dry-run` 预览不落盘）：

1. **`go run main.go gen dao [--json]`**
   - 直接复用 `hggen.Dao(ctx)` 生成 `entity`/`do`/`dao/internal`/`dao`。
2. **`go run main.go gen service [--addon <name>] [--json]`**
   - 复用 `hggen.ServiceWithCfg(ctx, cfg)`；传 `--addon <name>` 时自动指向 `addons/<name>/logic` → `addons/<name>/service`。
3. **`go run main.go gen addon --name <name> --label <label> [--scope tenant|platform|account] [--group 1..4] [--menu-root <root>] [--repo <url>] [--dry-run] [--json]`**
   - 接管此前出于安全禁用的网页版 `/addons/build`（**严禁重新开放 HTTP 在线写源码**，仅本地 CLI 可用）；
   - 生成严格对齐 UPG-M1 规范的模块骨架：`main.go` 含 `Scope`/`MenuRoot`/`Repo`、`crons`/`queues` 含 `addons.IsModuleEnabled` 守卫、隐式注册 `addons/modules/<name>.go`、基础目录结构；
   - `--dry-run` 仅校验参数、冲突路径并返回拟生成文件列表 JSON，不写磁盘。
4. **`go run main.go gen crud --table <table> [--scope tenant|platform|account] [--type curd|tree] [--addon <name>] [--var-name <Var>] [--title <title>] [--db default] [--dry-run] [--json]`**
   - 直接复用 v3.1.0（P8）的 `hggen.TableColumns` + `hggen.Preview` + `hggen.Build` 引擎，**无需先在数据库 `hg_sys_gen_codes` 手工建配置行**；
   - 自动按表结构推导默认列配置、归属域与三域守卫（与网页版规则完全同源；冲突或 `platform` 未登记时 fail-closed 返回结构化错误 JSON）；
   - `--dry-run` 调用 `hggen.Preview` 输出拟生成文件路径与代码摘要 JSON，零落盘。

### 3.3 Pillar 3：可执行架构体检（`doctor`）

在 `server/utility/aikit/doctor.go` 实现基于 Go 标准库 `go/parser` + AST 与静态文件扫描的体检器（零外部依赖、单次运行 < 2 秒），通过 `go run main.go doctor [--json]` 与薄封装脚本 `scripts/check-arch.sh` 调用：

| 规则 ID | 级别 | 检查内容 | 价值 |
|---|---|---|---|
| `ARCH-01` | ERROR | `server/internal/**` 非测试文件禁止反向 `import hotgo/addons/*` | 守住内核单向依赖铁律 |
| `ARCH-02` | ERROR | `server/addons/<A>/**` 非测试文件禁止跨模块 `import hotgo/addons/<B>`（`A != B`） | 守住模块间完全隔离 |
| `ARCH-03` | ERROR | `controller/**` 禁止直接 `import hotgo/internal/dao` | 守住薄控制器分层约定 |
| `ARCH-04` | ERROR | `server/addons/<mod>/crons/`、`queues/` 中的 `Execute`/`Handle` 必须调用 `addons.IsModuleEnabled` 或 `RequireModuleEnabled` | 守住模块运行期全链路熔断 |
| `ARCH-05` | ERROR | `server/addons/<mod>/main.go` 注册的 `Skeleton` 必须显式声明合法 `Scope` | 防止模块漏声明归属域 |
| `ARCH-06` | ERROR | `web/src/views/` 与 `web/src/api/` 禁止直接 `import axios from 'axios'` 或引入 `element-plus` / `ant-design-vue` | 守住前端 HTTP 与 Naive UI 规范 |
| `ARCH-07` | ERROR | `server/storage/data/migrate/p<N>_*_pgsql.sql` 与 `p<N>_*_mysql.sql` 必须成对存在（排除 `.disabled`） | 防止双端迁移遗漏 |

**设计要求**：
- 当前仓库在基线状态下跑 `doctor` 必须 **0 ERROR（全绿）**，避免引入高误报规则导致开发者忽略体检结果；
- 每条违规项输出 `{ ruleId, severity, file, line, message, fixHint }`，AI 可直接按行号自动修复。

### 3.4 Pillar 4：`AGENTS.md` 瘦身 + 仓库级渐进式 Skills

1. **瘦身 [AGENTS.md](../../AGENTS.md)**（从 960 行压缩至 **≤ 260 行**）：
   - 保留每次任务都必须立刻可见的**全局事实**：技术栈、后端分层铁律、多租户 4 条红线、前端 4 条红线、AI 工具链命令速查（`dev.sh` / `gen` / `inspect` / `doctor` / `test-tenant.sh`）、以及指向 `.agents/skills/` 的索引表；
   - 删除与具体专题高度重复的大段样板代码（改为精准迁移至对应 Skill，不丢失任何一条既有规范！）。
2. **沉淀 4 个仓库级标准 Skills（`.agents/skills/`）**：
   - `.agents/skills/firego-new-module/SKILL.md`：集成外部 GitHub 仓库或新建垂直业务模块的标准 SOP（`inspect` → `gen addon` → `gen crud` → 业务逻辑 → `doctor` → `--fresh`）；
   - `.agents/skills/firego-crud-codegen/SKILL.md`：使用 `gen crud` 产出三域骨架及自定义扩展规范（含缓存、日志、错误包装、数据权限、树表）；
   - `.agents/skills/firego-db-migration/SKILL.md`：PostgreSQL + MySQL 双端幂等迁移、种子同步与“严禁改动已发布迁移”红线；
   - `.agents/skills/firego-frontend-naive/SKILL.md`：Naive UI + `BasicTable` / `BasicForm` / 抽屉 / `useDictStore` / `usePermission` 编码规范。

### 3.5 Pillar 5：零漂移前端「开发工具 → AI 代码」实时工作台

保留既有「开发工具 → 代码生成（`/develop/code`）」，在其旁新增「开发工具 → AI 代码（`/develop/aiCode`）」：

1. **后端只读接口（严格平台守卫）**：
   - `GET /aiCode/inspect`：平台守卫 `hgorm.RequirePlatformIdentity(ctx, "AI 代码工作台")`，直接返回 Pillar 1 的 `InspectReport`（额外附带当前数据库表名选项供命令行构建器下拉选择）；
   - `GET /aiCode/doctor`：平台守卫 `hgorm.RequirePlatformIdentity(ctx, "AI 代码工作台")`，只读执行 Pillar 3 的 7 条静态规则检查并返回报告（**绝不在 HTTP 层提供任何写源码接口**）。
2. **权限与菜单迁移（`p18_ai_code_menu_{pgsql,mysql}.sql` + 种子同步）**：
   - 在 `Develops`（开发工具）下新增页面菜单：`title='AI 代码'`、`name='develop_ai_code'`、`path='aiCode'`、`component='/develop/aiCode/index'`、`type=2`、`sort=15`、`status=1`；
   - 新增按钮权限：`/aiCode/inspect`、`/aiCode/doctor`，幂等授予平台 `super` 角色；
   - 在 `server/internal/consts/tenant.go` 的 `PlatformOnlyModules` 中登记 `{PermissionPrefix: "/aiCode/", MenuNames: []string{"develop_ai_code"}, Reason: "AI 研发工作台暴露框架结构与架构体检，仅限平台开发使用"}`（fail-closed，绝不漏入租户套餐）。
3. **前端页面（`web/src/views/develop/aiCode/index.vue`，纯 Naive UI、零内联 `style`）**：
   - **顶部实时概览**：版本、已注册模块数、最新迁移号（自动提示下一可用编号 `p19`）、`doctor` 健康状态（点击「重新体检」实时刷新 7 条规则结果）；
   - **Tab 1 — CLI 命令构建器**：从后端实时获取全部 `cliCommands` 与数据库表清单，选择场景（新建模块 / 生成 CRUD / 框架自省 / 架构体检）并填表名/模块名/归属域 → 实时拼出完整可执行命令 → 一键复制；
   - **Tab 2 — AI 提示词工作台（Prompt Builder）**：内置 4 个场景模板（集成外部 GitHub 仓库 / 新建业务模块 / 基于表定制复杂业务 / 编写双端迁移 SQL），自动注入当前实时最新迁移号、关联 Skill 路径与验收门禁命令 → 一键复制给 ZCode / Claude / Kimi；
   - **Tab 3 — 实时框架约束与元数据快照**：全部由 `/aiCode/inspect` 实时渲染（架构硬红线清单、平台专属模块表、共享表白名单、可用字典列表、已注册业务模块），零硬编码文案，永不脱节。

---

## 4. 安全与兼容性边界

1. **零 HTTP 写源码攻击面**：新增的 `/aiCode/inspect` 与 `/aiCode/doctor` 均为**纯只读接口**，且受 `RequirePlatformIdentity` + `PlatformOnlyModules` + `gmode.IsProduct()` 隐藏三重保护；所有写代码操作仅存在于本地 CLI `go run main.go gen`。
2. **零破坏既有资产**：既有 `/develop/code` 页面、842+ 条多租户回归断言、`p1`～`p17` 已发布迁移与 `server/resource/generate/default/**` 模板均保持完全兼容且不被篡改。
3. **零新增第三方依赖**：全栈仅使用 Go 标准库（`go/parser`、`go/ast`）、既有 GoFrame v2 与 Naive UI。
