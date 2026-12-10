# UPG-A1 可执行 Goal：FireGo AI-Native 工程底座

> Goal ID：`FG-UPG-A1-2026Q4`
> 状态：`DONE`（A1-01～A1-07 全部完成，证据见 `evidence/a1/`）
> 制定日期：2026-12-10
> 设计依据：[05-ai-native-foundation-design.md](05-ai-native-foundation-design.md)
> 适用代码：FireGo `v3.1.0+`（含 UPG-M1 模块中心 + UPG-D1 双热更新），GoFrame `v2.10.6`/`v2.10.7`，分支 `main`
> 数据库口径：PostgreSQL 为验收库（必须通过 `scripts/test-tenant.sh --fresh` 独立验证库执行）；MySQL 迁移脚本同步维护

---

## 0. 一页结论

本 Goal 在**保留既有「开发工具 → 代码生成」页面**的前提下，一次性建成完整的 **AI-Native 工程底座**，共 **7 个任务、5 道门禁**：

| 任务 | 一句话目标 | 依赖 | 可独立验证 |
|---|---|---|---|
| A1-01 | 构建只读框架自省核心 `utility/aikit` 与 CLI `go run main.go inspect [--json]`（单一事实来源） | 无 | 是 |
| A1-02 | 构建 AST + 静态架构体检器 `go run main.go doctor [--json]`（7 条零误报规则）+ `scripts/check-arch.sh` | A1-01 | 是 |
| A1-03 | 构建面向 AI 的无头代码生成 CLI `go run main.go gen`（`dao` / `service` / `addon` / `crud`，支持 `--dry-run` 与 `--json`） | A1-01 | 是 |
| A1-04 | 后端只读接口 `GET /aiCode/inspect` 与 `GET /aiCode/doctor` + `PlatformOnlyModules` 登记 + `p18_ai_code_menu_{pgsql,mysql}.sql` 迁移与种子同步 | A1-01, A1-02 | 是 |
| A1-05 | 前端「开发工具 → AI 代码」零漂移工作台（实时健康体检 + CLI 命令构建器 + Prompt 复制台 + 实时约束快照） | A1-04 | 是 |
| A1-06 | `AGENTS.md` 瘦身（≤ 260 行）+ 4 个仓库级标准 Skills（`.agents/skills/firego-*`），确保零规范丢失 | A1-01～A1-05 | 是 |
| A1-07 | `scripts/test-tenant.sh` 补录 `./utility/aikit/...`、全量 Gate A1-E 回归门禁（断言 ≥ 842 + `doctor` 全绿 + `go build` + `pnpm build`）与文档收口 | A1-01～A1-06 | 是 |

**执行铁律：一次只推进一个任务；先写测试再实现；每个任务过验收断言与 §6 安全清单；严禁改动 `p1`～`p17` 已发布迁移、严禁改动 `server/resource/generate/default/**` 模板、严禁在 HTTP 接口暴露任何写源码能力、严禁 `t.Skip` 掩盖失败或连开发库写数据。**

---

## 1. Goal Statement

在不破坏既有「代码生成」Web 页面与 842+ 条多租户回归断言的前提下，一次性交付：

1. **AI 一条命令看清项目全貌**：`go run main.go inspect --json` 实时输出模块、平台专属清单、共享表白名单、可用字典、最新迁移号（`p18` → 推荐 `p19`）、CLI 能力与硬红线。
2. **AI 一条命令吐出 100% 合规骨架**：`go run main.go gen addon|crud|dao|service --dry-run --json` 无需网页配置表、复用 P8 三域引擎，1 秒吐出编译可过的标准骨架，把 AI 精力聚焦在业务逻辑修改。
3. **AI 改完代码一键架构自检**：`go run main.go doctor --json` 与 `bash scripts/check-arch.sh` 以 AST + 静态扫描自动拦截 7 类高频架构违规，并保证当前基线 0 ERROR。
4. **文档不再臃肿失真**：`AGENTS.md` 瘦身至 ≤ 260 行，按任务拆出 4 个仓库级标准 Skills（`.agents/skills/firego-*`），渐进式加载。
5. **后台新增零漂移「开发工具 → AI 代码」页面**：纯只读实时数据驱动，集「实时健康体检 + CLI 命令拼装复制 + AI Prompt 工作台 + 实时框架约束快照」于一体，绝不硬编码易过期文档。

---

## 2. Definition of Done

全部勾选方可标记本 Goal `DONE`：

- [x] **DoD-1**：A1-01～A1-07 状态均为 `DONE`，每项均有 evidence 存于 `docs/framework-upgrade/evidence/a1/`（含 §6.2 安全清单勾选）。
- [x] **DoD-2**：`cd server && go run main.go inspect --json` 输出合法 JSON 且包含 `modules`/`platformOnlyModules`/`sharedTables`/`dicts`/`migrations`/`cliCommands`/`hardRules` 全字段。
- [x] **DoD-3**：`bash scripts/check-arch.sh`（底层 `go run main.go doctor --json`）在当前仓库基线返回 exit code 0（7 条规则全绿），且每条规则均有构造临时违规目录（`t.TempDir()`）变红的负向单测。
- [x] **DoD-4**：`go run main.go gen addon --dry-run --json` 与 `go run main.go gen crud --dry-run --json` 均通过校验并输出结构化 JSON，且不向真实仓库落盘；测试使用 `t.TempDir()` 验证真实落盘产物符合 M1/P8 规范。
- [x] **DoD-5**：`GET /aiCode/inspect` 与 `GET /aiCode/doctor` 均受 `RequirePlatformIdentity` 保护（租户访问被拒），`develop_ai_code` 与 `/aiCode/` 已登记至 `PlatformOnlyModules`（租户套餐拒绝写入）。
- [x] **DoD-6**：`p18_ai_code_menu_{pgsql,mysql}.sql` 双端幂等可执行，已合并至 `hotgo-pg.sql`，且 `p1`～`p17` **零修改**。
- [x] **DoD-7**：`AGENTS.md` ≤ 260 行且 4 个 `.agents/skills/firego-*/SKILL.md` 均含规范 YAML frontmatter 与完整 SOP；原 `AGENTS.md` 核心约束无遗漏。
- [x] **DoD-8**：`bash scripts/test-tenant.sh --fresh` 全绿且断言数 **≥ 842**；`cd server && go build -o /dev/null .` 与 `cd web && pnpm build` 均零报错通过。

---

## 3. 执行协议（适配 ZCode `/goal` 无人值守执行）

### 3.1 单任务循环（不得跳步）

```text
1. 完整阅读本任务「前置阅读」列出的全部文件
2. 先编写测试（TDD：验证未实现或规则触发时的失败行为准确）
3. 编写最小清晰实现（严格遵循分层与 Naive UI 规范）
4. 运行本任务「验收断言」与对应 Gate 门禁命令
5. 逐项核对 §6.2 安全自查清单
6. 将完整测试与门禁输出落盘至 docs/framework-upgrade/evidence/a1/<YYYY-MM-DD>_<task-id>.log
7. 更新本文件 §7 进度表后再进入下一任务
```

### 3.2 门禁点（Gate Checkpoints）

| 门禁 | 触发时机 | 必跑命令 |
|---|---|---|
| **Gate A1-A** | A1-02 完成 | `cd server && go test ./utility/aikit/... -count=1 -v && bash scripts/check-arch.sh` |
| **Gate A1-B** | A1-03 完成 | `cd server && go test ./utility/aikit/... ./internal/cmd/... -count=1 -v && go build -o /dev/null .` |
| **Gate A1-C** | A1-04 完成 | `bash scripts/test-tenant.sh --fresh`（验证 `/aiCode/*` 权限守卫、`PlatformOnlyModules`、`p18` 幂等与既有回归全绿） |
| **Gate A1-D** | A1-05 完成 | `cd web && pnpm build` + `cd server && go build -o /dev/null .` |
| **Gate A1-E** | A1-07 完成 | `bash scripts/check-arch.sh` + `bash scripts/test-tenant.sh --fresh`（断言 ≥ 842）+ `cd web && pnpm build` + `cd server && go build -o /dev/null .` |

### 3.3 停止条件（触发即停并上报）

- `scripts/test-tenant.sh --fresh` 断言数低于 842 或任一既有租户/模块中心用例失败；
- 需要修改任何已发布迁移（`p1`～`p17`）或代码生成模板（`server/resource/generate/default/**`）；
- `doctor` 在当前干净仓库基线上出现无法通过修正规则逻辑解决的误报；
- 需要新增任何第三方 Go 或 npm 依赖；
- 测试向真实仓库写生成文件或连接开发库 `firego` 写数据。

---

## 4. 任务卡（A1-01 ～ A1-07）

---

### A1-01 框架实时自省引擎（`utility/aikit` + `inspect` CLI）

**目标**：建立全项目唯一的实时元数据自省引擎，供 CLI 与前端工作台共同读取，杜绝文档漂移。

**前置阅读**：
- `server/internal/cmd/cmd.go` & `server/internal/cmd/tools.go`
- `server/internal/consts/tenant.go`（`PlatformOnlyModules`）
- `server/internal/library/hgorm/shared_tables.go`（`SharedTables`）
- `server/internal/library/dict/dict_register_enums.go` & `dict_register_func.go`（`GetAllEnums`、`GetAllFunc`）
- `server/internal/library/addons/module.go`（`GetSkeletons`）
- `server/internal/library/migrate/migrate.go`（`DefaultPath`）

**具体改动**：
1. 新增 `server/utility/aikit/inspect.go`：
   - 定义 `InspectReport`、`ModuleInfo`、`DictInfo`、`MigrationSummary`、`CLICommandSpec`、`HardRuleSpec` 结构体；
   - 实现 `Inspect(ctx context.Context, serverRoot string) (*InspectReport, error)`：
     - `modules`：读取 `addons.GetSkeletons()`；
     - `platformOnlyModules`：读取 `consts.PlatformOnlyModules`；
     - `sharedTables`：读取 `hgorm.SharedTables()` 并按表名升序排列；
     - `dicts`：合并 `dict.GetAllEnums()`（`kind="enum"`）与 `dict.GetAllFunc()`（`kind="func"`），按 `key` 升序排列；
     - `migrations`：扫描 `<serverRoot>/storage/data/migrate/` 下 `p<N>_*_pgsql.sql`（排除 `.disabled`），按数值 `N` 排序，准确计算 `latestNumber`（数值排序，避免 `p9` 排在 `p17` 后面！）与 `nextPrefix`（如 `"p18_"` / `"p19_"`）；
     - `cliCommands`：单一注册表返回 `gen addon` / `gen crud` / `gen dao` / `gen service` / `inspect` / `doctor` 的结构化定义与示例；
     - `hardRules`：返回 7 条硬约束及关联 `doctor` 规则 ID。
2. 新增 `server/internal/cmd/ai_inspect.go` 并在 `server/internal/cmd/cmd.go` 注册 `Inspect` 子命令：
   - 支持 `go run main.go inspect`（人类可读摘要）与 `go run main.go inspect --json`（纯净 JSON 输出到 stdout，不得混入框架 debug 日志污染 JSON 解析！注意在输出前按需关闭或分流日志，保证 stdout 可被 `jq` / `json.Unmarshal` 直接解析）。

**验收断言**：
- 纯函数单测：构造临时迁移目录含 `p2_a_pgsql.sql`、`p9_b_pgsql.sql`、`p17_c_pgsql.sql`、`p11_x.sql.disabled`，断言 `latestNumber == 17`、`nextPrefix == "p18_"`（验证数值序而非字典序）；
- 断言 `Inspect()` 返回的 `sharedTables`、`platformOnlyModules`、`dicts`、`cliCommands`、`hardRules` 均非空且排序确定；
- CLI 端到端验证：`cd server && go run main.go inspect --json` 的 stdout 可被 `json.Unmarshal` 干净解析且退出码为 0。

**测试文件**：`server/utility/aikit/inspect_test.go`（纯函数 + `t.TempDir()`，无 DB）

**证据**：`docs/framework-upgrade/evidence/a1/<date>_A1-01.log`

**回滚**：删除 `server/utility/aikit/inspect*.go`、`server/internal/cmd/ai_inspect.go` 并还原 `cmd.go`。

---

### A1-02 可执行架构体检器（`doctor` + `scripts/check-arch.sh`）

**目标**：把 FireGo 核心架构红线变成亚秒级自动化体检器，形成“AI 改完代码 → 跑体检 → 精确按行号修复”的反馈闭环。

**前置阅读**：
- `AGENTS.md`（分层约定、插件隔离、前端规范）
- `server/utility/aikit/inspect.go`（A1-01 产物）
- `server/addons/hgexample/`（检查现有 crons/queues/main.go 结构，确保零误报）

**具体改动**：
1. 新增 `server/utility/aikit/doctor.go`：
   - 实现 `RunDoctor(repoRoot string) (*DoctorReport, error)`，基于 Go 标准库 `go/parser`（`parser.ImportsOnly` / 完整 AST）与轻量文本扫描实现 7 条确定性规则：
     - `ARCH-01`：`server/internal/**/*.go`（排除 `*_test.go`）禁止 `import` 含 `hotgo/addons/`；
     - `ARCH-02`：`server/addons/<A>/**/*.go`（排除 `*_test.go`）禁止 `import` 其他模块 `hotgo/addons/<B>`（`B != A`）；
     - `ARCH-03`：`server/internal/controller/**/*.go` 与 `server/addons/*/controller/**/*.go`（排除 `*_test.go`）禁止 `import` `hotgo/internal/dao`；
     - `ARCH-04`：`server/addons/*/crons/*.go` 与 `queues/*.go`（排除 `*_test.go`）若声明 `Execute` 或 `Handle` 方法，方法体内必须出现 `IsModuleEnabled` 或 `RequireModuleEnabled`；
     - `ARCH-05`：`server/addons/*/main.go` 若包含 `addons.RegisterModule`，必须显式赋值 `Scope:` 字段；
     - `ARCH-06`：`web/src/views/**` 与 `web/src/api/**` 禁止裸用 `import ... from 'axios'`、`'element-plus'`、`'ant-design-vue'`；
     - `ARCH-07`：`server/storage/data/migrate/p<N>_*_pgsql.sql` 与 `p<N>_*_mysql.sql`（排除 `.disabled`）必须成对存在。
   - 输出 `DoctorReport`：`{ passed bool, errorCount int, ruleCount int, rules []DoctorRuleResult, issues []DoctorIssue }`，每条 issue 含 `ruleId`/`severity`/`file`/`line`/`message`/`fixHint`。
2. 新增 `server/internal/cmd/ai_doctor.go` 并在 `cmd.go` 注册 `Doctor` 子命令：
   - `go run main.go doctor`（人类可读报告）与 `go run main.go doctor --json`（纯净 JSON 到 stdout）；
   - 有任意 `ERROR` 时进程退出码非 0，全绿返回 0。
3. 新增可执行脚本 `scripts/check-arch.sh`（macOS/Linux 双平台兼容，`chmod +x`）：封装 `cd server && go run main.go doctor "$@"`。

**验收断言**：
- **7 条规则的负向单测（全部在 `t.TempDir()` 构造最小违规文件）**：逐条验证 `ARCH-01`～`ARCH-07` 均能精确命中并报出正确 `ruleId`、`file`、`line`，修复后变绿；
- **真实仓库基线验收**：运行 `bash scripts/check-arch.sh` 与 `bash scripts/check-arch.sh --json`，在当前 FireGo 仓库上 `passed == true`、`errorCount == 0`、`exit 0`；
- **Gate A1-A** 通过。

**测试文件**：`server/utility/aikit/doctor_test.go`（纯函数 + `t.TempDir()`，无 DB）

**证据**：`docs/framework-upgrade/evidence/a1/<date>_A1-02.log`

**回滚**：删除 `doctor*.go`、`ai_doctor.go`、`scripts/check-arch.sh` 并还原 `cmd.go`。

---

### A1-03 面向 AI 的无头代码生成 CLI（`go run main.go gen`）

**目标**：让 AI 通过一条 Shell 命令调用现有 `hggen`（P8 三域引擎）和 M1 规范生成干净骨架，支持 `--dry-run` 与 `--json`，彻底无需先操作网页表单。

**前置阅读**：
- `server/internal/library/hggen/hggen.go`（`Dao`、`ServiceWithCfg`、`TableColumns`、`Preview`、`Build`）
- `server/internal/library/hggen/views/curd.go` & `curd_data_scope.go`（`CurdOptions`、`DataScope`、`CurdPreviewInput`）
- `server/internal/library/addons/build.go` & `build_layout.go`（参考生成结构，但不修改原模板）
- `server/addons/hgexample/main.go` & `crons/crons.go` & `queues/queues.go`（M1 合规模块结构）

**具体改动**：
1. 新增 `server/utility/aikit/gen_addon.go`（纯生成逻辑，支持指定输出根目录 `repoRoot`，方便 `t.TempDir()` 单测）：
   - 参数 `GenAddonSpec`：`{ Name, Label, Scope, Group, MenuRoot, Repo, Brief, Author, Version, DryRun }`；
   - 校验：`Name` 匹配 `^[a-z][a-z0-9_]{1,23}$`、`Scope` 经 `addons.NormalizeScope` 校验、`Group` 在 1..4、`MenuRoot` 默认等于 `Name`；
   - 生成严格符合 UPG-M1 规范的极简模块骨架（不依赖旧 `resource/generate/default/addon/` 模板，不改动受禁模板文件）：
     - `server/addons/<name>/main.go`（含 `Scope`/`MenuRoot`/`Repo`、路由组挂 `Middleware().Addon`，无空壳电商代码）；
     - `server/addons/<name>/global/{global.go,init.go}`；
     - `server/addons/<name>/router/{admin.go,genrouter/init.go}`（使用 `addons.RouterPrefix`）；
     - `server/addons/<name>/logic/logic.go`、`server/addons/<name>/service/doc.go`；
     - `server/addons/modules/<name>.go`（隐式注册）；
     - `web/src/api/addons/<name>/.gitkeep`、`web/src/views/addons/<name>/.gitkeep`；
   - 存在冲突路径时 fail-closed 拒绝覆写；`DryRun=true` 仅返回拟创建文件清单与后续步骤 JSON（例如若 `Scope=="platform"` 明确提示登记 `PlatformOnlyModules`）。
2. 新增 `server/internal/cmd/ai_gen.go` 并在 `cmd.go` 注册 `Gen` 子命令：
   - `go run main.go gen dao [--json]` → 调用 `hggen.Dao`；
   - `go run main.go gen service [--addon <name>] [--json]` → 调用 `hggen.ServiceWithCfg`；
   - `go run main.go gen addon --name ... --label ... [--scope tenant] [--group 1] [--menu-root ...] [--repo ...] [--dry-run] [--json]`；
   - `go run main.go gen crud --table <table> [--scope tenant|platform|account] [--type curd|tree] [--addon <name>] [--var-name <Var>] [--title <title>] [--db default] [--dry-run] [--json]`：
     - 内存中构造 `sysin.GenCodesPreviewInp`（调用 `hggen.TableColumns` 读取字段并填充 `MasterColumns`、设置 `Options.DataScope`、按 `--addon` 自动选择主模块/插件模板索引），**不往 `hg_sys_gen_codes` 写垃圾配置行**；
     - `--dry-run` 走 `hggen.Preview` 返回拟生成文件清单与状态 JSON；非 `--dry-run` 走 `hggen.Build` 落盘并返回结果 JSON。

**验收断言**：
- `GenAddon` 单测（全部落盘在 `t.TempDir()`，绝不污染真实仓库）：
  - `DryRun=true` 不创建文件但返回完整文件清单；
  - `DryRun=false` 生成的文件结构合法、`main.go` 含 `Scope` 与 `MenuRoot`，且将 `RunDoctor(tempDir)` 跑在生成结果上 0 ERROR；
  - 同名模块二次生成被拒绝（防误覆写）；非法 `Name` 或非法 `Scope` 被拒绝；
- `gen crud` 参数构造与 `--dry-run --json` 测试（纯函数校验参数组装 + 在 `t.TempDir()` 或 `--fresh` 验证库表上实测 `--dry-run --json` 返回合法 JSON 且零仓库文件改动）；
- **Gate A1-B** 通过。

**测试文件**：
- 新增 `server/utility/aikit/gen_addon_test.go`（纯 `t.TempDir()`，无 DB）
- 新增 `server/internal/cmd/ai_gen_test.go`（参数解析与 JSON 输出单测）

**证据**：`docs/framework-upgrade/evidence/a1/<date>_A1-03.log`

**回滚**：删除 `gen_addon*.go`、`ai_gen*.go` 并还原 `cmd.go`。

---

### A1-04 后端只读工作台接口 + 权限登记 + `p18` 菜单迁移

**目标**：为前端「开发工具 → AI 代码」页面提供与 CLI 完全同源的只读数据接口，严格隔离租户访问并完成菜单迁移。

**前置阅读**：
- `server/internal/consts/tenant.go`（`PlatformOnlyModules`）
- `server/api/admin/gencodes/gencodes.go` & `server/internal/controller/admin/sys/gen_codes.go`（参考开发工具接口风格）
- `server/internal/router/admin.go`（路由注册）
- `server/storage/data/migrate/p17_module_center_menu_pgsql.sql` & `p17_module_center_menu_mysql.sql`
- `server/storage/data/hotgo-pg.sql`（`Develops` 菜单与末尾迁移区）

**具体改动**：
1. **平台专属登记**：`server/internal/consts/tenant.go` 的 `PlatformOnlyModules` 新增：
   ```go
   {PermissionPrefix: "/aiCode/", MenuNames: []string{"develop_ai_code"}, Reason: "AI 代码工作台暴露框架元数据与架构体检，仅限平台开发使用"},
   ```
2. **后端分层实现（严格遵循 `AGENTS.md`：api → controller → service → logic）**：
   - `server/internal/model/input/sysin/ai_code.go`：`AiCodeInspectModel`（嵌入 `*aikit.InspectReport` + `Tables []string` 当前默认库表名清单供命令构建器下拉）、`AiCodeDoctorModel`（嵌入 `*aikit.DoctorReport`）；
   - `server/internal/service/sys.go`：追加 `ISysAiCode`（`Inspect`、`Doctor`）；
   - `server/internal/logic/sys/ai_code.go`：
     - `Inspect` 与 `Doctor` 首行均强制 `hgorm.RequirePlatformIdentity(ctx, "AI 代码工作台")`；
     - 复用 `aikit.Inspect` 与 `aikit.RunDoctor`（零重复逻辑、纯只读，无任何写文件逻辑）；
   - `server/api/admin/aicode/aicode.go`：`GET /aiCode/inspect`、`GET /aiCode/doctor`；
   - `server/internal/controller/admin/sys/ai_code.go`：薄控制器透传；
   - `server/internal/router/genrouter/ai_code.go`：追加 `sys.AiCode` 到 `LoginRequiredRouter`。
3. **幂等迁移脚本** `server/storage/data/migrate/p18_ai_code_menu_pgsql.sql` & `p18_ai_code_menu_mysql.sql`（同步合并至 `hotgo-pg.sql` 末尾，**严禁修改 `p1`～`p17`**）：
   - 在 `Develops`（开发工具）下注册页面菜单：`title='AI 代码'`、`name='develop_ai_code'`、`path='aiCode'`、`component='/develop/aiCode/index'`、`type=2`、`sort=15`、`status=1`；
   - 注册按钮权限：`/aiCode/inspect`（AI 框架自省）、`/aiCode/doctor`（AI 架构体检）；
   - 幂等授予平台 `super` 角色（`key='super' AND tenant_id=0`）。

**验收断言**：
- 负向安全测试：
  - 租户身份调用 `Inspect`、`Doctor` 均被 `RequirePlatformIdentity` 拒绝；
  - `Package.UpdateMenuIds` 拒绝将 `develop_ai_code` 或 `/aiCode/*` 纳入租户套餐；
  - `resolveOpenMenuIds` 自动裁剪 `develop_ai_code`；
- 正向测试：平台身份调用 `Inspect` 返回非空 `modules`/`sharedTables`/`cliCommands`/`tables`、`migrations.latestNumber >= 18`；调用 `Doctor` 返回 `passed == true`；
- `p18` 重复执行两次幂等无错；`AdminMenu.GetMenuList` 在非生产模式下 `Develops` 下同时可见 `代码生成` 与 `AI 代码`；
- **Gate A1-C**（`bash scripts/test-tenant.sh --fresh`）全绿。

**测试文件**：
- 新增 `server/internal/logic/sys/ai_code_test.go`（遵循 §6：`requireVerifyDB`）
- 扩充 `server/internal/consts/tenant_platform_only_test.go`

**证据**：`docs/framework-upgrade/evidence/a1/<date>_A1-04.log`

**回滚**：删除 `ai_code*`、`p18_*` 并还原 `tenant.go`、`service/sys.go`、`hotgo-pg.sql`。

---

### A1-05 前端「开发工具 → AI 代码」零漂移工作台

**目标**：交付干净、纯 Naive UI、100% 由后端自省接口驱动的「AI 代码」工作台页面（保留既有「代码生成」页面不动）。

**前置阅读**：
- `AGENTS.md` 前端规范（纯 Naive UI、严禁内联 `style`、严禁裸 `axios`、权限走 `usePermission`）
- `web/src/views/system/module/index.vue`（参考最新干净风格与 `:deep(...)` 写法）

**具体改动**：
1. 新增 `web/src/api/develop/aiCode.ts`：`Inspect()`（`GET /aiCode/inspect`）、`Doctor()`（`GET /aiCode/doctor`）。
2. 新增 `web/src/views/develop/aiCode/model.ts` & `web/src/views/develop/aiCode/index.vue`：
   - **顶部摘要卡片**：展示 FireGo 版本、已注册模块数、最新迁移号与下一建议编号（如 `p18` → `p19_`）、`doctor` 体检通过状态（附「重新体检」按钮，带 `hasPermission(['/aiCode/doctor'])` 守卫）；
   - **Tab 1 — CLI 命令构建器**：
     - 展示 `/aiCode/inspect` 返回的全部 `cliCommands`；
     - 提供轻量表单（选择表名、填模块名/标签、选归属域 `tenant`/`platform`/`account`、勾选 `--dry-run`/`--json`）→ 实时生成标准 `go run main.go gen ...` 命令 → 一键复制到剪贴板并提示成功；
   - **Tab 2 — AI 提示词工作台（Prompt Builder）**：
     - 4 个场景切换（集成外部 GitHub 仓库 / 新建业务模块 / 基于数据表开发业务 / 新增双端迁移 SQL）；
     - 自动注入实时最新迁移号、关联 Skill 路径（`.agents/skills/firego-*`）和必跑验收命令（`check-arch.sh`、`test-tenant.sh --fresh`、`pnpm build`）→ 一键复制发给 ZCode / Kimi / Claude；
   - **Tab 3 — 实时架构约束与元数据快照**：
     - 全部直接渲染 `/aiCode/inspect` 与 `/aiCode/doctor` 数据：架构硬红线 + 对应 `doctor` 规则实时状态、平台专属模块清单、共享表白名单、可用字典列表、已注册模块清单。
   - **严禁**：不硬编码长篇过时文档、不使用内联 `style`、不提供任何在线写源码按钮。

**验收断言**：
- `cd web && pnpm build` 零报错通过；
- `bash scripts/check-arch.sh`（含 `ARCH-06`）通过；
- 静态检查 `web/src/views/develop/aiCode/` 与 `web/src/api/develop/aiCode.ts` 无内联 `style`、无裸 `axios`。

**证据**：`docs/framework-upgrade/evidence/a1/<date>_A1-05.log`

**回滚**：删除 `web/src/views/develop/aiCode/` 与 `web/src/api/develop/aiCode.ts`。

---

### A1-06 `AGENTS.md` 瘦身与 4 个仓库级标准 Skills

**目标**：把 960 行臃肿单文档重构为「精炼全局宪法 + 按需加载的专业 Skills」，大幅提升 AI 读懂并遵守 FireGo 规范的准确率。

**前置阅读**：
- `AGENTS.md`（全文，逐章核对所有硬规则，确保迁移零丢失）
- `docs/framework-upgrade/03-ai-module-integration-guide.md`
- `docs/multi-tenant/08-codegen-data-scope.md`

**具体改动**：
1. 在仓库根目录创建 4 个标准 Skill（均含合规 YAML frontmatter `name` + `description`）：
   - `.agents/skills/firego-new-module/SKILL.md`：外部 GitHub 仓库集成 / 新建垂直业务模块完整 SOP（`inspect` → `gen addon` → `gen crud` → 业务开发 → `doctor` → `--fresh`）；
   - `.agents/skills/firego-crud-codegen/SKILL.md`：三域 `gen crud`、分层写法、缓存/日志/错误/字典/数据权限/树表规范；
   - `.agents/skills/firego-db-migration/SKILL.md`：PostgreSQL + MySQL 双端幂等迁移、种子同步与禁改已发布迁移规范；
   - `.agents/skills/firego-frontend-naive/SKILL.md`：Naive UI 组件矩阵、BasicTable/BasicForm/Drawer、`useDictStore`、`usePermission` 与 `:deep()` scoped CSS 规范。
2. 重构 `AGENTS.md`（严格控制在 **≤ 260 行**）：
   - 保留：技术栈、目录地图、后端分层铁律、多租户 4 条红线、前端 4 条红线、AI 工具链命令速查（`dev.sh` / `inspect` / `gen` / `doctor` / `check-arch.sh` / `test-tenant.sh --fresh`）、常见禁止清单、以及指向上述 4 个 Skills 与升级文档的索引表；
   - 确认原 `AGENTS.md` 的每一条禁止规则在精简版或对应 Skill 中均有落位（做逐项对照清单写入 evidence）。

**验收断言**：
- `wc -l AGENTS.md` **≤ 260**；
- 4 个 `.agents/skills/firego-*/SKILL.md` 均存在、非空、含 YAML frontmatter `name:` 与 `description:`；
- 对照原 `AGENTS.md` 全部禁止清单逐项核验无遗漏。

**证据**：`docs/framework-upgrade/evidence/a1/<date>_A1-06.log`

**回滚**：还原 `AGENTS.md` 并删除 `.agents/skills/firego-*`。

---

### A1-07 门禁收录、全量回归与收口

**目标**：把 `utility/aikit` 正式纳入多租户回归门禁，跑通全量验收并归档证据。

**具体改动**：
1. `scripts/test-tenant.sh`：在 `PKGS` 数组中新增 `./utility/aikit/...`；
2. 同步更新本文件 §2 DoD、§7 进度表、[05-ai-native-foundation-design.md](05-ai-native-foundation-design.md) 与 [README.md](README.md) 状态为 `DONE`；
3. 运行 **Gate A1-E** 全量门禁：
   - `bash scripts/check-arch.sh`（0 ERROR）
   - `cd server && go run main.go inspect --json`（校验合法 JSON）
   - `bash scripts/test-tenant.sh --fresh`（断言数 **≥ 842** 且 0 FAIL）
   - `cd server && go build -o /dev/null .`
   - `cd web && pnpm build`

**证据**：`docs/framework-upgrade/evidence/a1/<date>_A1-07.log`

---

## 5. 测试规范（强制）

1. **先红后绿**：`doctor` 的 7 条规则必须逐条先构造违规夹具验证能准确检出，再验证修复后变绿。
2. **文件写入零污染**：所有涉及代码生成的测试（`GenAddon`、违规文件夹具）必须全部使用 `t.TempDir()`，绝不向真实仓库写临时源码。
3. **零跳过 & 零弱断言**：禁止 `t.Skip` 掩盖失败，禁止注释断言，禁止只检查“不报错”而不检查 JSON 内容与结构。
4. **负向安全测试必填**：验证租户身份调用 `/aiCode/inspect`、`/aiCode/doctor` 被拒，验证 `develop_ai_code` 无法写入租户套餐。

---

## 6. 安全与执行红线（强制）

### 6.1 硬约束

- **严禁连接开发库 `firego` 写数据**：写库测试必须带 `verify/test` 库名守卫，仅通过 `bash scripts/test-tenant.sh --fresh` 执行；
- **严禁修改 `p1`～`p17` 已发布迁移**与 **`server/resource/generate/default/**` 模板**；
- **严禁在 HTTP 接口开放写源码能力**：`/aiCode/*` 永远保持纯只读，代码生成写盘仅限本地 CLI；
- **严禁新增第三方 Go / npm 依赖**；
- **严禁泄露凭据/Token/密码哈希**到 evidence 日志。

### 6.2 逐任务安全自查清单（写入 evidence）

- [ ] 未连接开发库执行写测试（写库集成仅跑 `--fresh` 独立验证库）
- [ ] 已发布迁移 `p1`～`p17` 与代码生成模板 `server/resource/generate/default/**` 零修改
- [ ] 无新增 HTTP 写源码接口，`/aiCode/*` 纯只读且受平台守卫与 `PlatformOnlyModules` 保护
- [ ] 生成器与体检器测试均使用 `t.TempDir()`，未向真实仓库落盘垃圾文件
- [ ] `doctor` 7 条规则在当前仓库基线 0 ERROR，且各有负向变红用例
- [ ] 无 `t.Skip`、无注释断言、无新增第三方依赖
- [ ] `scripts/test-tenant.sh --fresh` 断言数 ≥ 842，且 `go build` / `pnpm build` 全绿

---

## 7. 进度跟踪

> 执行时逐项更新；标 `DONE` 必须附带 evidence 路径。

| 任务 | 状态 | 验收断言与门禁 | 安全清单 | 证据 |
|---|---|---|---|---|
| A1-01 | DONE | `inspect` 纯函数与 `--json` CLI 验收通过 | 已检 | [2026-12-10_A1-01.log](evidence/a1/2026-12-10_A1-01.log) |
| A1-02 | DONE | Gate A1-A（`doctor` 7 规则负向 + 基线 0 ERROR）通过 | 已检 | [2026-12-10_A1-02.log](evidence/a1/2026-12-10_A1-02.log) |
| A1-03 | DONE | Gate A1-B（`gen addon/crud/dao/service` + `t.TempDir()`）通过 | 已检 | [2026-12-10_A1-03.log](evidence/a1/2026-12-10_A1-03.log) |
| A1-04 | DONE | Gate A1-C（`/aiCode/*` 守卫 + `p18` 幂等 + `--fresh` 864/0）通过 | 已检 | [2026-12-10_A1-04.log](evidence/a1/2026-12-10_A1-04.log) |
| A1-05 | DONE | Gate A1-D（AI 代码工作台 + `pnpm build` + `go build`）通过 | 已检 | [2026-12-10_A1-05.log](evidence/a1/2026-12-10_A1-05.log) |
| A1-06 | DONE | `AGENTS.md` 229 行 + 4 个 Skills 完整性核验通过 | 已检 | [2026-12-10_A1-06.log](evidence/a1/2026-12-10_A1-06.log) |
| A1-07 | DONE | Gate A1-E 全量门禁（断言 864 ≥ 842 + `check-arch.sh` + `pnpm build` + `go build`）通过 | 已检 | [2026-12-10_A1-07.log](evidence/a1/2026-12-10_A1-07.log) |

---

## 8. 执行入口（供 ZCode `/goal` 直接启动）

请按 **A1-01 → A1-02 → A1-03 → A1-04 → A1-05 → A1-06 → A1-07** 顺序一次性连续执行：
- 每个任务严格执行 §3.1 单任务循环并落盘 evidence 至 `docs/framework-upgrade/evidence/a1/`；
- 每个门禁点（Gate A1-A ～ Gate A1-E）必须真实运行并通过后才可进入下一任务；
- 若触发 §3.3 停止条件，立即停止并按「任务 ID / 现象 / 复现命令 / 影响范围 / 建议选项 / 证据路径」格式上报，不得私自降级目标或跳过验收。
