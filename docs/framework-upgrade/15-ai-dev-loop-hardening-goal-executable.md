# FireGo AI 研发闭环加固可执行 Goal（UPG-A3）

- **Goal ID**：`FG-UPG-A3-2026Q4`
- **前置基线**：`main@d86d1324`（执行前以 `git rev-parse --short HEAD` 为准；当前工作区含 `14-ai-goal-workflow-guide.md` 与本 Goal 等未提交文档，执行器不得顺手提交）
- **门禁基线**：`bash scripts/check-arch.sh` 8/8 PASS、`bash scripts/test-tenant.sh --fresh` 983 PASS / 0 FAIL / 0 SKIP（见 `docs/framework-upgrade/evidence/a2/2026-12-13_A2-05.log`）
- **背景痛点**：AI 接手仓库时仍有 5 个断点，导致“能看懂但难高效干对”：
  1. **发现难**：`inspect --json` 只输出插件与静态清单，缺“主模块/表/路由/菜单权限/前端页面/文档技能”的项目地图；
  2. **验证散**：交付要 AI 自己拼 `check-arch.sh` / `test-tenant.sh --fresh` / `pnpm build` / `go build`，无统一入口、无机器可读报告；CI 与本地门禁不一致；
  3. **测试有盲区**：`test-tenant.sh` 硬编码 24 个包，漏跑 8 个包（23 个测试函数）；Redis 是隐含前置未校验；`VERIFY_DB` 无名称保护；结果只有文本日志；
  4. **工具不可信**：`doctor --json` 遇解析错误会中止不出 JSON；`gen` 的 `--dry-run` 只给路径字节不给动作/内容，错误只有裸字符串，`gen crud` 非 dry-run 还会执行菜单 SQL 并吞掉失败，`--type tree` 在 CLI 下不可用；
  5. **前端/文档失真**：`pnpm build` 不做类型检查（示例存在未导入类型与 `console.log`，模板产出隐式 `any`、硬编码字典 key、内联 style）；多份“权威文档/Skill/示例”与现行实现矛盾。
- **目标**：在不破坏既有双面分离、多租户隔离与 983 断言基线的条件下，完成一次“AI 研发闭环加固”：
  1. 一条命令 `verify`（fast/full + JSON 报告）统一本地与 CI 门禁；
  2. 测试门禁自动发现用例、可读报告、安全护栏与可复现本地环境；
  3. `doctor` JSON 永远可解析且新增文档真实性规则；`gen` 产物可审阅、可自纠、可安全重跑；
  4. 前端类型检查进入快循环，黄金样板与生成模板消除已知失真；
  5. `inspect` 提供机器可读项目地图，文档纠偏并补齐高频任务配方。
- **执行原则**：先写失败测试（RED）→ 最小实现（GREEN）→ 每卡留存本地证据 → 跑通全部门禁；逐卡顺序推进；禁止 `git commit` / `git push`；禁止用 `t.Skip` 掩盖未测项；禁止顺手改无关文件。

---

## 0. 红线、授权边界与停止条件

### 0.1 始终禁止

- 禁止 `git commit` / `git push` / `git rebase` / 改写历史；执行器只改工作区并留证。
- 禁止新增 Go 第三方依赖；除 §0.2 明确授权的一项外，禁止新增任何 npm 依赖。
- 禁止修改已发布迁移 `server/storage/data/migrate/p1_*` ～ `p27_*`；本 Goal 原则上不新增迁移，如确需新增只能使用 `p28+` 或 `biz_*` 双端成对文件。
- 禁止修改 `server/internal/library/` 中除 §0.2 授权目录以外的任何文件。
- 禁止修改 `server/resource/generate/default/**` 中 §0.2 授权范围以外的模板；禁止修改 `server/addons/hgexample` 作为运行期代码重新注册。
- 禁止削弱任何既有安全/多租户边界（`ARCH-01`～`ARCH-08`、`PlatformOnlyModules`、`SharedTables`、双面鉴权、生产去指纹）。
- 禁止 `t.Skip`、空测试、以“环境问题”跳过硬门禁或降低 `test-tenant` 断言数基线。

### 0.2 显式授权（仅限对应任务卡范围内）

1. **前端 devDependency 例外（A3-05）**：允许 `web/package.json` 新增 `vue-tsc`（版本需与现有 TypeScript 5.x 兼容）并同步 `web/pnpm-lock.yaml`；仅此一项，不得引入其他 npm/Go 依赖。若执行环境离线无法安装，停止并上报，不得跳过 typecheck。
2. **生成器与模板最小修改（A3-04 / A3-05）**：允许修改 `server/utility/aikit/**`、`server/internal/cmd/ai_*.go`、`server/internal/cmd/cmd.go`、`server/internal/library/hggen/**`（仅预览/生成/错误处理/模板数据相关）、`server/resource/generate/default/curd/**`、`server/internal/library/hggen/views/*_test.go`。
3. **脚本/CI/前端/文档授权**：允许修改 `scripts/**`、`.github/workflows/**`、`docker-compose.pgsql.yaml`、`web/package.json`、`web/tsconfig.json`、`web/tests/**`、`web/src/views/{curdDemo,normalTreeDemo,optionTreeDemo}/**`、`AGENTS.md`、`CLAUDE.md`、`.github/copilot-instructions.md`、`.agents/skills/**`、`docs/**`、`README.md`、`server/internal/controller/admin/sys/curd_demo.go`、`server/internal/logic/sys/curd_demo.go`、`server/internal/model/input/sysin/curd_demo.go`、`server/api/admin/curddemo/curddemo.go`、`server/internal/router/genrouter/curd_demo.go`（仅当 A3-05 修复黄金样板需要时）。
4. **允许新增的文件**：`scripts/verify.sh`、`scripts/preflight.sh`（由 A3-02 创建）、任务卡列出的测试文件、`.agents/skills/firego-change-recipes/SKILL.md`、`server/utility/aikit/` 下新增的 `verify*/gate*/project_map*/doc*` 源文件与测试。

### 0.3 停止条件（触发即停并上报）

- 基线门禁不绿（`check-arch.sh` 非 0 ERROR，或 `test-tenant.sh --fresh` 出现 FAIL/SKIP、断言数低于 983）。
- 需要引入 §0.2 之外的依赖、修改授权范围外的受保护文件、或修改已发布迁移。
- 本地 PG/Redis 等前置不具备导致无法执行硬门禁；必须先按 preflight 提示修复环境，仍无法解决则停止上报，不得跳过。
- 发现现有安全边界被本 Goal 改动破坏，或既有双面/多租户测试失败无法在不放宽断言的前提下修复。

---

## 1. 任务总览

| 任务 | 目标 | 依赖 | 主要证据 |
|---|---|---|---|
| A3-01 | 统一验证入口 `verify`（fast/full + JSON 报告） | 无 | `evidence/a3/<date>_A3-01.log` |
| A3-02 | 回归测试门禁加固（自动发现/安全护栏/preflight/报告/Redis） | 无 | `evidence/a3/<date>_A3-02.log` |
| A3-03 | `doctor` 可靠性修复、规则状态模型与口径对齐 | 无 | `evidence/a3/<date>_A3-03.log` |
| A3-04 | `gen` CLI 契约统一、可审阅 dry-run 与副作用显式化 | 无 | `evidence/a3/<date>_A3-04.log` |
| A3-05 | 前端类型检查门禁 + 黄金样板与生成模板修复 | A3-01 | `evidence/a3/<date>_A3-05.log` |
| A3-06 | `inspect --json` 项目地图与 schemaVersion | 无 | `evidence/a3/<date>_A3-06.log` |
| A3-07 | 文档纠偏、任务配方 Skill、AGENTS 路由表与 DOC-01 | A3-03/A3-04/A3-05 | `evidence/a3/<date>_A3-07.log` |
| A3-08 | 双面冒烟修正、统一 preflight 与本地可复现说明 | A3-01/A3-02 | `evidence/a3/<date>_A3-08.log` |
| A3-09 | CI 与本地同源对齐、索引收口与全量验收 | 全部 | `evidence/a3/<date>_A3-09.log` |

> 每张任务卡的证据写入 `docs/framework-upgrade/evidence/a3/<YYYY-MM-DD>_<TASK-ID>.log`（该目录已 `.gitignore`，仅本地保留）；每个日志必须包含执行的命令、完整关键输出、勾选清单，且零 `SKIP`/零未勾选项。

---

## 2. 任务卡

### A3-01：统一验证入口 `verify`

- **改动范围**：
  - 新增 `server/utility/aikit/verify.go` 与 `verify_test.go`
  - 新增 `server/internal/cmd/ai_verify.go`；修改 `cmd.go`、`ai_common.go`（`localToolCommands` 加入 `verify`）
  - 新增 `scripts/verify.sh`（薄封装）
  - 修改 `server/utility/aikit/inspect.go` 的 `CLICommands()` 注册 `verify` 及测试
- **具体要求**：
  1. 提供 `go run main.go verify [--fast|--full] [--json]`，默认 `--fast`；`verify` 加入 `localToolCommands`，不初始化数据库/迁移，不输出横幅日志，`--json` 时 stdout 仅为可解析 JSON。
  2. `--fast` 检查集合：`arch-doctor`（进程内调用 `aikit.RunDoctor`，不 `os.Exit`）、`go-build`（`cd server && go build -o /dev/null .`）、`go-vet`（`cd server && go vet ./...`）、`web-build`（`cd web && pnpm build`）。`--full` = `--fast` + `tenant-regression`（`bash scripts/test-tenant.sh --fresh`）+ `git-diff-check`（`git diff --check`）。
  3. 检查项可扩展：以注册表声明检查 ID/名称/命令/工作目录/fixHint；A3-05 完成后追加 `frontend-typecheck`、`frontend-unit-test`（由 A3-05 修改并补测试）。
  4. JSON 报告字段：`schemaVersion`（`"1"`）、`mode`、`passed`、`startedAt`、`durationMs`、`checks[]`（`id`、`name`、`status`=`PASS|FAIL`、`exitCode`、`durationMs`、`fixHint`、`logPath`）、`summary`（通过/失败数）；固定写入 `server/.temp/verify-report.json`（也可注入临时路径供单测）。
  5. 任一检查失败时继续执行其余检查（除 `tenant-regression` 这类前置失败可标记后续依赖 CHECK 状态外，至少不能静默早退），最终退出码 1；人读模式输出摘要与每个失败项的 `fixHint`。
  6. `scripts/verify.sh` 支持从仓库任意 cwd 调用并透传参数；`inspect.cliCommands` 增加 `verify` 条目与示例（`bash scripts/verify.sh --fast --json`）。
- **TDD 必测用例**（`verify_test.go` / `ai_verify_test.go`）：
  1. fake runner 下 fast 模式检查 ID 集合为 `arch-doctor/go-build/go-vet/web-build`；full 额外含 `tenant-regression/git-diff-check`；顺序确定。
  2. 任一步返回非 0 时 `passed=false`、该 check `status=FAIL`、带 `fixHint`，退出码语义正确。
  3. JSON schema 含 `schemaVersion` 且两次相同输入序列化确定；报告文件写入注入的临时路径成功。
  4. `IsLocalToolCommand(["verify"]) == true`；`--json` 选项解析正确；纯 JSON 输出不被日志污染（复用现有 `aiEmitJSON` 约定）。
  5. 证据日志执行 `bash scripts/verify.sh --fast --json` 与 `bash scripts/verify.sh --full --json`，均退出 0，`jq .passed` 为 `true`。

### A3-02：回归测试门禁加固（自动发现 + 安全护栏 + preflight + 报告）

- **改动范围**：
  - `scripts/test-tenant.sh`
  - 新增 `scripts/preflight.sh`（可被 `test-tenant.sh` 与后续 A3-08 的 `dev.sh --check` 复用）
  - `docker-compose.pgsql.yaml`（增加 Redis 服务与健康检查，保证全新克隆可一键起 PG+Redis）
- **具体要求**：
  1. **自动发现测试包**：不再硬编码 `PKGS` 24 项。用确定性方法扫描 `server/` 下含 `_test.go` 的包（排除 `.temp`、`vendor`、`storage` 等非包目录），减去显式 `EXCLUDED_TEST_PACKAGES`（每项必须写原因注释）；必须覆盖当前 8 个漏跑包：`internal/controller/admin/admin`、`internal/logic/common`、`internal/library/hgrds/lock`、`internal/library/location`、`internal/library/network/tcp`、`internal/library/queue`、`utility/excel`、`utility/validate`，若某包因依赖特殊环境需排除，必须说明理由并在报告中列为 excluded，不得静默漏跑。
  2. 支持 `bash scripts/test-tenant.sh --list-packages`：不连数据库、无副作用，打印将执行的包清单/excluded 及原因，供 AI/CI 审计。
  3. **安全护栏**：`VERIFY_DB` 名称必须匹配 `verify|test`（大小写不敏感），否则在任何 `DROP DATABASE`/`CREATE DATABASE` 前以退出码 2 拒绝；非 `--fresh` 模式必须显式加 `--allow-dev-db` 才允许使用现有开发库，否则退出 2 并提示副作用。
  4. **preflight**：在任何写库/建库前调用 `scripts/preflight.sh` 检查 PostgreSQL 可达与 Redis 可达（默认 `127.0.0.1:6379`，支持 `REDIS_HOST/REDIS_PORT/REDIS_CONTAINER`），失败输出可执行的修复命令（含 `docker compose -f docker-compose.pgsql.yaml up -d`）并退出 2；`docker-compose.pgsql.yaml` 增加 `redis:7-alpine` 服务（映射 6379、healthcheck、独立/共享 volume 均可，不破坏现有 postgres 配置）。
  5. **结构化结果**：保持现有文本摘要，同时将机器可读报告写入仓库 `.temp/test-tenant-report.json`（`.temp/` 已忽略）并在日志打印路径；包含 `schemaVersion`、`pass`、`fail`、`skip`、`failedTests[]`、`durationMs`、`logPath`、`packages[]`、`excludedPackages[]`；统计 `--- SKIP`/`[SKIP]`，`SKIP > 0` 视为失败；失败日志路径仍可定位。
  6. 保留 `-p 1` 串行执行与既有环境变量/参数兼容（`--fresh`、`--keep`、`--help`）；更新脚本头部注释与退出码说明。
- **TDD / 验证断言**：
  1. `VERIFY_DB=hotgo bash scripts/test-tenant.sh --fresh` 退出 2 且未执行任何 psql DROP/CREATE（证据贴输出）。
  2. 不带 `--fresh` 且无 `--allow-dev-db` 时退出 2；带 `--allow-dev-db` 才进入旧行为提示。
  3. preflight 在错误 `PGPORT`/`REDIS_PORT` 下报可执行修复提示并退出 2，不修改数据库。
  4. `--list-packages` 输出包清单覆盖上面 8 个包（或列入 excluded 且有理由），并与 `find server -name '*_test.go'` 聚合结果一致。
  5. `bash scripts/test-tenant.sh --fresh` 全绿：PASS ≥ 983、FAIL=0、SKIP=0；`.temp/test-tenant-report.json` 为合法 JSON 且字段完整；日志中可见新纳入包实际运行（`ok` 或 `[PASS]`）。
  6. `docker compose -f docker-compose.pgsql.yaml config` 校验配置合法（或等效 YAML 解析）。

### A3-03：`doctor` 可靠性与规则状态模型

- **改动范围**：
  - `server/utility/aikit/doctor.go`、`doctor_dual_plane.go`、`doctor_test.go`（必要时新增测试文件）
  - `server/internal/cmd/ai_doctor.go`、`server/internal/logic/sys/ai_code.go`（仅提示文案/兼容字段）
- **具体要求**：
  1. **JSON 永可解析**：源码存在 Go 语法错误/文件读取错误时，`doctor --json` 仍输出合法 JSON 报告（将解析错误转成 `issue`，带 `file`/`line`/`fixHint`，其余规则继续执行）；无法解析根目录等致命错误也输出 JSON 错误信封（含 `schemaVersion`、`success:false`、`error`/`fixHint`），不得只吐纯文本。
  2. **报告状态模型**：保持既有字段（`passed`、`errorCount`、`ruleCount`、`rules`、`issues`）向后兼容；新增 `schemaVersion:"1"`、`skippedCount`，每个 rule 增加 `status: "PASS|FAIL|SKIPPED|ERROR"` 与可选 `reason`。目标目录（如 `web/`、`addons/`）缺失时规则为 `SKIPPED` 而非静默 PASS；`passed` 仅在无 ERROR 时为真。
  3. **规则口径对齐**：`ARCH-04`（`IsModuleEnabled` 守卫）与 `ARCH-05`（`Scope` 声明）实现与文档语义对齐（ARCH-04 收紧为入口函数起始守卫位置，若基线夹具不满足则按规范最小修正夹具并在证据说明）；同步修复 `ai_doctor.go` / `ai_code.go` 及帮助文案中的“7 条规则”硬编码，改为从报告动态取 `RuleCount`。
  4. `aikit` 测试使用 `t.TempDir()` 构造正/负向夹具，不依赖真实仓库或数据库；`doctor` 人类可读输出展示 SKIPPED 状态。
- **TDD 必测用例**（`doctor_test.go`）：
  1. 临时目录放入语法错误 `.go` 文件：`RunDoctor` 返回报告含该文件 issue，`passed=false`，`--json` 可正常序列化；其他规则结果仍在。
  2. 缺少 `web/` 或 `addons/` 时对应规则 `status=SKIPPED`，`skippedCount>0`，不会误报 PASS。
  3. 既有 `ARCH-01`～`ARCH-08` 正/负向用例全部保留且通过；ARCH-04 首行守卫负向用例（仅在函数末尾调用 `IsModuleEnabled`）必须 FAIL。
  4. 基线仓库 `cd server && go run main.go doctor --json` 退出 0、0 ERROR、JSON 合法、含 `schemaVersion`/`status` 字段。
  5. 现有 `inspect` hardRules 与规则数量一致性测试通过（如新增/调整测试需同步更新断言，不放宽现有校验）。

### A3-04：`gen` CLI 契约统一、可审阅 dry-run 与副作用显式化

- **改动范围**：
  - `server/internal/cmd/ai_gen.go`、`ai_gen_test.go`
  - `server/utility/aikit/gen_addon.go`、`gen_crud.go`、相关测试
  - `server/internal/library/hggen/**` 内仅：预览方法透出、菜单 SQL 失败处理、生成动作/冲突语义相关最小改动
  - `server/utility/aikit/inspect.go` 的 `CLICommands()`（参数注册表同步）
- **具体要求**：
  1. **统一 JSON 信封**：`gen addon/crud/dao/service` 的 `--json` 成功与失败输出字段统一：`schemaVersion:"1"`、`success`、`command`、`dryRun`、`code`（失败时有，如 `VALIDATION/CONFLICT/CONFIG/DB/SIDE_EFFECT`）、`message`、`fixHint`、`files[]`、`sideEffects[]`、`nextSteps[]`；移除裸 `{success:false,command,error}` 形态（保留 `error` 字段别名兼容可同时输出）。可预期失败（参数错、配置缺失、冲突、DB 表不存在等）全部走该信封并退出 1；避免 `hggen.InIt`/DAO 生成器内部 `Fatalf` 绕过 JSON（在调用前做预检或最小改造返回错误）。
  2. **dry-run 可审阅**：
     - `gen addon` 与 `gen crud` 的 `--dry-run --json` 的每个文件输出 `action`（`create|skip|cover|conflict`）、`required`、`bytes`、`sha256`；`gen crud` 输出实际推断后的 `scopeResolved`（即使未传 `--scope`）；可选 `--diff` 输出每个文件的 unified diff 或新文件内容（超过合理大小上限时截断并标注）。
     - `gen dao`、`gen service` 支持 `--dry-run --json` 并返回将写/跳过的文件清单。
  3. **覆盖与重跑安全**：`gen crud` 重跑时文件已存在应准确报告 `skip`（不得再全量声称新生成），非 dry-run 仍会执行的自动操作（`gen dao`、`gen service`、菜单 SQL）必须在 `sideEffects` 中明确列出实际执行结果；`gen addon` 冲突保持 fail-closed，输出 `CONFLICT` 结构并列出冲突路径，且写入失败时清理本次已创建文件（避免半成品阻断重试）；支持 `--force` 仅在目标文件带 `@AutoGenerate` 标记或为生成器可覆盖文件时允许覆盖，手工修改无标记文件拒绝覆盖并提示。
  4. **`gen crud` CLI 可用性**：
     - 修复 `--type tree` 在 CLI 下因 `tree.titleColumn` 为空失败：新增 `--tree-title <column>`（可自动推断常见 `name`/`title` 列，仍无法推断时明确报错提示传参）；补充 `--menu-pid`、`--menu-icon`、`--menu-sort`、`--no-menu` 参数并在生成配置中生效。
     - 菜单 SQL 执行失败不得被吞掉：`hggen` 导入失败时返回错误，CLI 输出 `success:false`、`code:SIDE_EFFECT`、明确 `fixHint`（SQL 文件保留或说明路径），不得出现“代码已写+报告成功+菜单缺失”。
     - `--title` 默认行为与 `inspect.cliCommands` 描述对齐（二选一修正代码或文档，并在测试中断言）。
  5. **元数据单一来源**：`inspect.cliCommands` 补齐 `gen addon` 的 `--author/--brief/--version` 与新增参数；新增测试断言 `gen addon`/`gen crud` 的命令参数清单与 `CLICommands` 注册表一致（至少覆盖 flag 名称集合）。
- **TDD 必测用例**（`ai_gen_test.go` / `aikit` 测试 / `hggen/views` 测试）：
  1. 无效参数/缺表/缺配置时 `--json` 输出合法信封，含 `schemaVersion`/`success:false`/`code`/`fixHint`，退出 1，无纯文本/`Fatalf` 绕过（临时目录 fixture）。
  2. `gen addon` 在临时仓库 dry-run：`files[].action` 均为 `create`；目标已存在时返回 `CONFLICT` 结构化 JSON（不再只有裸字符串），且未写入任何文件；`--force` 覆盖规则按 `@AutoGenerate` 标记判定。
  3. `gen crud` 计划构建测试（不依赖真实 DB）：`--scope` 留空时 `scopeResolved` 为实际推断域；`--type tree --tree-title xxx` 设置 `TreeOptions.TitleColumn`；菜单参数进入生成配置；dry-run 文件项含 `action/sha256`；重复执行时 `action=skip`。
  4. `gen dao/service --dry-run --json` 返回文件清单且不写盘（临时目录/可注入路径）。
  5. 菜单 SQL 导入失败用例：返回错误/`success:false`，不报告成功（mock 或最小失败注入点）；`sideEffects` 含菜单执行结果。
  6. `CLICommands` 参数与 `GenAddon`/`GenCrud` 参数一致；`inspect --json` 仍为合法 JSON。
  7. 证据日志保存改造前后 `gen addon --dry-run --json`、`gen crud` 计划/错误信封样例。

### A3-05：前端类型检查门禁 + 黄金样板与生成模板修复

- **改动范围**：
  - `web/package.json`、`web/pnpm-lock.yaml`、`web/tsconfig.json`（如需）
  - `web/src/views/curdDemo/`、`normalTreeDemo/`、`optionTreeDemo/`（修复类型/交互/日志）
  - `web/tests/`（新增/调整纯单测执行说明或脚本；不改 Playwright 依赖方式）
  - `server/resource/generate/default/curd/web.*.template`、`server/internal/library/hggen/views/*.go` 及 `views/*_test.go`
  - `server/utility/aikit/verify.go`/`verify_test.go`：把 `frontend-typecheck`、`frontend-unit-test` 注册进 `verify --fast`
- **具体要求**：
  1. **类型检查落地**：按 §0.2 授权新增 `vue-tsc` devDependency；`web/package.json` 增加 `"typecheck": "vue-tsc --noEmit"`，移除/修复失效的 `"build typecheck"` 脚本名；新增 `"test:unit"` 顺序运行 `web/tests/{plane,runtime-guards,plane-config,plane-dept-dict}.test.ts`（不依赖运行中服务/浏览器/系统 Chrome）；不要降低 `tsconfig` strict 配置来逃避错误。
  2. **修复全部类型错误**：`cd web && pnpm typecheck` 必须 0 错误；修复黄金样板 `curdDemo/index.vue` 缺失 `State` 导入、join 展示字段（如 `testCategoryName`）未进入 `State` 等潜在错误；清理 `curdDemo/model.ts` 等示例中的 `console.log`；使 `curdDemo` 示例与当前模板一致（右侧抽屉而非旧 `n-modal`，版本标记与当前模板一致），`normalTreeDemo`/`optionTreeDemo` 同样通过 typecheck 且无已知类型缺陷。
  3. **模板修复**（生成结果必须通过 typecheck 且符合前端红线）：
     - 列表模板字典渲染使用实际配置的字典类型，不再硬编码 `sys_normal_disable`；
     - 去掉生成 Vue 模板/代码中的内联 `style`（改用 class/组件属性），满足“禁止内联 style”；
     - `State` 包含 join/展示字段（可选类型或按返回模型补齐），不再出现“列有字段但 State 没有”的漂移；
     - `web.api.ts.template` 去除隐式 `any` 参数/返回，生成基础 TS 请求/响应类型（至少覆盖列表、编辑、删除入参），并保证生成结果可通过 typecheck；
     - 树表模板使用配置的标题字段，不再硬编码 `selectedState.title` / `pid`（保留合理默认行为）。
  4. **门禁接线**：`verify --fast` 增加 `frontend-typecheck`（`pnpm typecheck`）与 `frontend-unit-test`（`pnpm test:unit`），`inspect.cliCommands`/验证报告文档同步；更新 `verify_test.go` 断言。
- **TDD 必测用例**：
  1. RED 证据：改动前在证据中记录 `pnpm typecheck`（新增脚本后）失败输出与错误清单（证明测试能抓住问题），修复后同命令退出 0。
  2. `server/internal/library/hggen/views/*_test.go` 新增渲染断言：自定义字典类型不被硬编码覆盖；生成 Vue 模板不含 `style=` 内联样式；API 模板不含无类型 `params` 参数；join 字段进入 State/类型；树模板不再硬编码标题字段。
  3. `cd web && pnpm test:unit` 全部通过；`pnpm build` 通过。
  4. `bash scripts/verify.sh --fast --json` 包含 `frontend-typecheck`/`frontend-unit-test` 且 `passed=true`。
  5. 生成样例/黄金样板 grep 无 `console.log`、无未导入的 `State` 类型引用（证据附 grep 输出）。

### A3-06：`inspect --json` 项目地图与 schemaVersion

- **改动范围**：
  - `server/utility/aikit/inspect.go`、`inspect_test.go`，新增 `server/utility/aikit/project_map.go`（及测试）
  - `server/internal/cmd/ai_inspect.go`
  - 若影响 `/aiCode/inspect` 模型：`server/internal/model/input/sysin/ai_code.go` 及后端接口测试（保持向后兼容）
- **具体要求**：
  1. 顶层新增 `schemaVersion:"1"`，保留全部既有字段与含义不变（`architecture`、`modules`、`platformOnlyModules`、`sharedTables`、`dicts`、`migrations`、`cliCommands`、`hardRules`）。
  2. 新增 `projectMap`（纯静态、无需数据库、全新检出可用，全部排序确定）：
     - `businessModules[]`：从 `internal/router/genrouter/*.go`、`api/admin/**`、`controller/admin/**` 等静态信息发现主模块（如 `curdDemo`/`normalTreeDemo`/`optionTreeDemo`），字段含 `name`、`plane`（依据注册到 `PlatformLoginRequiredRouter` 还是 `LoginRequiredRouter` 判定）、`apiPackage`、`controller`、`routes[]`、`frontendPaths[]`（仅列存在的路径）；
     - `routes[]`：用 Go AST 解析 `api/admin/**/*.go` 与插件 `api/admin/**/*.go` 的 `g.Meta`（`path`、`method`、`summary`），关联 `module` 与 `plane`；
     - `tables[]`：从 `internal/dao` 生成定义静态提取表名与 Dao 符号（如 `hg_sys_gen_curd_demo`），不连数据库；
     - `docs.skills[]`：解析 `.agents/skills/**/SKILL.md` frontmatter 输出 `name/description/path`；`docs.goals[]`：扫描 `docs/framework-upgrade/*goal-executable*.md` 输出文件名/Goal ID/状态（若可解析）；
     - `verifyCommands` 或引用 `cliCommands` 的 `verify` 条目保持可发现。
  3. 插件/主模块均不得依赖运行期注册才能发现；未注册的 `hgexample` 不列入运行期 `modules` 的既有语义保持不变（`projectMap` 可按“仅主模块/静态目录”规则明确处理，但不能误报为运行模块）。
  4. `GET /aiCode/inspect` 继续复用 `InspectReport` 并保留其数据库表名 `tables` 字段；新字段可被前端工作台兼容反序列化；`inspect --json` 仍是纯 JSON、无数据库前置。
- **TDD 必测用例**（`inspect_test.go` / `project_map_test.go`）：
  1. `t.TempDir()` 构造含 `genrouter/*.go`（分别含 `PlatformLoginRequiredRouter`/`LoginRequiredRouter`）、`api/admin` `g.Meta`、`dao` 表定义、`.agents/skills` 的最小仓库，断言 `projectMap` 各列表内容、`plane` 判定、排序确定性、缺失目录返回空数组不 panic。
  2. 真实仓库基线：`inspect --json` 含合法 `schemaVersion` 与 `projectMap`；`curdDemo` 出现在 `businessModules` 且 `plane=tenant`；`/curdDemo/list` 出现在 `routes`；`hg_sys_gen_curd_demo`（或该示例实际表名）出现在 `tables`；`docs.skills` 含 4 个既有 skill；`hgexample` 不在运行期 `modules`。
  3. 既有 `TestInspectJSON` 等字段回退测试全部通过；HTTP `/aiCode/inspect` 相关测试（接口契约/平台守卫）通过。
  4. 证据日志：`cd server && go run main.go inspect --json | jq '{schemaVersion, businessModules: (.projectMap.businessModules|length), routes: (.projectMap.routes|length), tables: (.projectMap.tables|length), skills: (.projectMap.docs.skills|length)}'`。

### A3-07：文档纠偏、任务配方 Skill、AGENTS 路由表与 DOC-01

- **改动范围**：
  - `AGENTS.md`、`CLAUDE.md`、`.github/copilot-instructions.md`
  - `.agents/skills/**`（4 个既有 skill 纠偏 + 新增 `.agents/skills/firego-change-recipes/SKILL.md`）
  - `docs/framework-upgrade/03-ai-module-integration-guide.md`、`docs/framework-upgrade/README.md`
  - `docs/multi-tenant/08-codegen-data-scope.md`、`docs/multi-tenant/README.md`、`README.md`
  - `server/utility/aikit/doctor_docs.go`（或等价实现）、对应测试、`inspect.go` 的 `HardRules()`
- **具体要求**：
  1. **清理已知失真**：
     - `03-ai-module-integration-guide.md`：顶部标记 `SUPERSEDED`（指向 `firego-new-module`），并修正/移除 `addons.RouterPrefix`→`PlaneRouterPrefix`、`isc.SysAddonsConfig()`→`service.SysAddonsConfig()`、菜单位置“系统设置 → 模块中心”→“组织权限 → 模块中心”、`hgexample` 运行期定位与门禁命令；`docs/framework-upgrade/README.md` 对应状态改为 `SUPERSEDED`。
     - 4 个既有 skill：`firego-new-module` 修正菜单位置/`hgexample` 说明/CLI `gen addon` 实际产物范围（10 文件骨架 vs 未启用的丰富模板）；`firego-crud-codegen` 修正 `form.PageInp`→`form.PageReq`、`XxxDeleteInp` 实际形态、树表示例路径（`normal_tree_demo.go`/`option_tree_demo.go`、`normalTreeDemo`/`optionTreeDemo`）、补充明确最小 CRUD 接口集合；`firego-db-migration` 把 `latestNumber:18`/`p19` 示例改为动态说明（“以 `inspect --json` 的 `nextPrefix` 为准”，当前基线 `p27` 后为 `p28`），菜单示例父级改用当前可用菜单（`Org`/`System`/`Monitors`，不得用停用 `Develops`）；`firego-frontend-naive` 去除“合理默认值”等模糊表述，补菜单/权限/抽屉规范引用；全部 skill 门禁统一指向 `verify.sh`。
     - `docs/multi-tenant/08-codegen-data-scope.md`：顶部加 `DESIGN ONLY` 标记（执行以 skills 为准）；解决“已实施/待实现”矛盾；修正 `hgorm.AccountScopeSupported`→`hggen/views/curd_data_scope.go` 实际位置、`handler/option.go`→`handler/handler.go`、615→983（标注历史值）与失效行号引用。
     - `docs/multi-tenant/README.md`：清理重复/过期状态文案并加 last-updated/基线说明；`README.md`：明确 `/admin` 作为 SPA 页面基路径与旧 API 前缀的区别、历史断言数标注、门禁命令改为 `verify.sh`。
     - `ai_doctor.go`/`ai_code.go` 里“7 条规则”文案与当前规则数统一（A3-03 已动态化则同步引用）。
  2. **AGENTS 瘦身与路由表**：
     - 保留首屏心智模型、三域表、红线与开工 3 问（满足 A2 验收“前 60 行回答 5 问”）；删除与技能重复的模板正文，改为指向对应 skill；总行数 ≤290（目标 ≤260）。
     - 新增“任务 → 先读哪份文档/Skill → 第一条命令”路由表，覆盖：新增模块/外部集成、CRUD/加字段、迁移/种子、前端页面、菜单权限、排障、验证门禁。
     - §10/§12 补齐新 skill、`14-ai-goal-workflow-guide.md`、`03`（标注 superseded）；门禁命令统一为 `bash scripts/verify.sh --fast|--full`（保留现有单条命令作为底层细节说明亦可）。
     - `CLAUDE.md`、`.github/copilot-instructions.md` 仅同步 skill 列表/验证入口，不复制规则正文、保持 ≤25 行。
  3. **新增任务配方 Skill**：`.agents/skills/firego-change-recipes/SKILL.md`（含 YAML frontmatter），至少包含 5 个可复制配方，每个含触发场景、涉及文件、步骤命令、验证命令、常见坑：
     - 给已有表加字段（迁移 → `hotgo-pg.sql` 种子同步 → `gen dao` → entity/model/logic → 前端 model/表单/列 → 测试）；
     - 新增菜单 + 页面/按钮权限 + 角色/套餐授权（含 `PlatformOnlyModules` 边界）；
     - 运行期/测试失败排障（复现、身份/面判定、traceID/日志、数据库作用域、smoke、回滚）；
     - WebSocket 事件（事件命名、路由/处理器注册、鉴权、前端注册）；
     - Excel 导入（上传/解析/校验/事务/错误报告，与现有 export 对照）。
  4. **DOC-01 规则**（`doctor` 增加文档真实性体检，`HardRules` 同步登记）：
     - 检查 `AGENTS.md` 存在且行数 ≤290；
     - 检查 `AGENTS.md`、`.agents/skills/**/SKILL.md` 中引用为仓库路径的项（`server/...`、`web/...`、`scripts/...`、`docs/...`、`.agents/...`、`.github/...`）实际存在，跳过含 `<`/`{`/`*` 的占位或通配写法并在规则说明中定义边界；
     - 检查 `AGENTS.md` 索引的 skill 路径均存在；
     - 违规输出 `ruleId=DOC-01`、`file`、`line`、`message`、`fixHint`；用 `t.TempDir()` 单测缺失路径/超长文件/合法通过。
- **TDD / 验证断言**：
  1. `doctor_docs_test.go`：构造临时文档缺路径、AGENTS 超 290 行、合法文档三种夹具，分别断言 FAIL/FAIL/PASS 与 file/line/fixHint 输出。
  2. 基线 `cd server && go run main.go doctor --json` 9 条规则（含 DOC-01）0 ERROR；`inspect --json` 的 `hardRules` 与新规则映射一致（更新既有断言但不得放宽）。
  3. 文档纠偏 grep 断言全部无命中（在证据日志保留）：`form.PageInp`、`isc.SysAddonsConfig`、`RouterPrefix`（03 正文，允许 superseded 说明除外）、`"latestNumber": 18`、`p19_` 作为推荐示例、`系统设置 → 模块中心`、`从「系统设置」`、`615 断言`作为当前基线、`handler/option.go`、`hgorm.AccountScopeSupported`、`tree_demo.go`、`views/develop/curd/treeDemo`、`完整插件.*hgexample`（按实际文案调整但不得再把 hgexample 描述为运行期模块）。
  4. `wc -l AGENTS.md` ≤290；`bash scripts/verify.sh --fast --json` 仍全绿；`docs/framework-upgrade/README.md` 已登记 UPG-A3 且 03 状态为 SUPERSEDED。

### A3-08：双面冒烟修正、统一 preflight 与本地可复现说明

- **改动范围**：
  - `scripts/smoke-tenant.sh`
  - `scripts/dev.sh`（`--check` 复用 `scripts/preflight.sh`）
  - `README.md`（本地启动/验证/测试账号段落）与 `firego-change-recipes` 排障配方（同步命令）
- **具体要求**：
  1. **冒烟改双面**：将 `scripts/smoke-tenant.sh` 的旧 `/admin/*` API 调用替换为当前双面入口 API（平台面 `/platform/*`、租户面 `/tenant/*`，以 `server/internal/router/dual_plane.go` 实际绑定为准），不再依赖 `router.admin.legacyCompat=true`；保留/完善环境变量（`BASE`、平台与租户账号密码），增加租户面断言：租户账号登录、`/tenant/*` 自身信息读取成功、访问平台专属接口被拒绝（负向断言）；输出结构化摘要（可加 `--json`，至少保留 PASS/FAIL 计数与退出码 0/1/2）。
  2. **统一 preflight**：`scripts/dev.sh --check` 调用 `scripts/preflight.sh`（A3-02 产物），除 Go/pnpm/node_modules/config/端口外检查 PostgreSQL/Redis 可达并给出一条可复制的修复命令；退出码明确；`test-tenant.sh` 与其行为一致。
  3. **本地可复现文档**：更新 `README.md` 与配方 skill，给出全新克隆的“启动依赖（docker compose，PG+Redis）→ 配置副本 → `verify --fast` → `test-tenant.sh --fresh` → `dev.sh`”最小序列；说明 `test-tenant --fresh` 种子中的本地测试身份（含 `tenant_id > 0` 的租户账号，严禁用平台超管测租户业务），不要在任何代码中硬编码真实生产凭据。
  4. 冒烟脚本不写死敏感值，默认值只允许示例/环境变量；脚本通过 `bash -n` 语法检查。
- **TDD / 验证断言**：
  1. `bash -n scripts/smoke-tenant.sh scripts/preflight.sh` 通过。
  2. preflight 负向：`REDIS_PORT=6399 bash scripts/preflight.sh` 输出可执行修复并退出 2；`dev.sh --check` 同样报出问题。
  3. 启动本地 dev 实例并使用新鲜种子（或 `--fresh` 同源验证库）执行 `smoke-tenant.sh`：平台与租户正向断言均 PASS，跨面负向断言 PASS（若本机端口/环境不可用，先按 preflight 修复后重跑，仍不可用按 §0.3 停止上报）。
  4. 证据日志贴出冒烟完整输出、退出码，以及 `dev.sh --check` 正常/异常示例。

### A3-09：CI 与本地同源对齐、索引收口与全量验收

- **改动范围**：
  - `.github/workflows/tenant-regression.yml`（或新增等价 workflow，保持同一检查集）
  - `docs/framework-upgrade/README.md`、本 Goal 文档末尾进度表
  - `README.md` / `AGENTS.md` 中最终验证入口说明（如 A3-07 未完全同步则补齐）
- **具体要求**：
  1. **CI 使用同一入口**：workflow 配置 Go 1.25、Node 24、pnpm 9、PostgreSQL 18.6、Redis 7 服务，安装 `postgresql-client` 与前端依赖后，执行 `bash scripts/verify.sh --full --json`（或拆分作业但必须执行完全相同的检查集合：`check-arch`/`doctor`、`go build`、`go vet`、`test-tenant --fresh`、`pnpm typecheck`、`pnpm test:unit`、`pnpm build`、`git diff --check`）；`pnpm install` 使用 `--frozen-lockfile`；上传 `server/.temp/verify-report.json` 与测试报告/日志为 artifact（使用 `actions/upload-artifact@v4` 等既有官方 action，不引入运行时依赖）。
  2. **路径过滤**：触发路径包含 `server/**`、`web/**`、`scripts/**`、`.github/workflows/**`、`AGENTS.md`、`.agents/skills/**`、`docker-compose.pgsql.yaml`；更新 workflow 注释，移除“未在真实 runner 执行过”的含糊说明，改为说明本地等价验证证据位置（不能伪造远端 CI 已跑）。
  3. **索引与状态收口**：`docs/framework-upgrade/README.md` 增加 UPG-A3 行并标记 `DONE`（全部门禁通过后）；本 Goal 文档 §4 进度表逐项更新 DONE 并记录证据文件名；`AGENTS.md` 的验证命令如果仍为多命令拼接，更新为 `verify.sh` 为主入口。
  4. **依赖边界核对**：确认 `git diff server/go.mod server/go.sum` 无变化；`web/package.json` 变更仅 `vue-tsc`（及脚本字段）；`pnpm-lock.yaml` 同步且无额外包。
- **TDD / 验证断言**：
  1. workflow YAML 可被解析（用仓库已有 `js-yaml`/等价方式或严格静态检查）且静态断言包含 Redis service、`--frozen-lockfile`、`verify.sh --full --json`、artifact 上传、更新后的路径过滤。
  2. 本地等价执行 `bash scripts/verify.sh --full --json` 通过：报告中每个 check `status=PASS`，`passed=true`；`.temp/test-tenant-report.json` 中 FAIL=0、SKIP=0、PASS≥983。
  3. `cd server && go run main.go doctor --json` 退出 0、0 ERROR；`cd server && go run main.go inspect --json` 纯 JSON；`cd web && pnpm typecheck && pnpm test:unit && pnpm build` 退出 0。
  4. `git diff --check` 0 输出；`git status --porcelain -uall` 无意外临时文件/证据文件/未授权改动；未执行任何 git commit/push。
  5. 最终证据日志包含上述全部门禁原始关键输出与 DoD 勾选。

---

## 3. 硬门禁（全部退出码 0，禁止 SKIP）

1. `bash scripts/verify.sh --fast --json` —— `passed=true`，含 `frontend-typecheck` / `frontend-unit-test`（A3-05 后）。
2. `bash scripts/verify.sh --full --json` —— `passed=true`；`test-tenant.sh --fresh` 结果 `FAIL=0 / SKIP=0 / PASS ≥ 983`。
3. `cd server && go run main.go doctor --json` —— `errorCount=0`，含 `DOC-01` 且 `schemaVersion` 存在。
4. `cd server && go run main.go inspect --json` —— stdout 为合法 JSON，含 `schemaVersion`、`architecture`、`projectMap`。
5. `cd web && pnpm typecheck && pnpm test:unit && pnpm build` —— 全部 0 报错。
6. `git diff --check` 无输出；未新增除 `vue-tsc` 外的 Go/npm 依赖；未修改已发布迁移 `p1`～`p27`。
7. 每张任务卡证据日志存在于 `docs/framework-upgrade/evidence/a3/`，无 `SKIP`、无未勾选 `- [ ]`，且执行器未 `git commit` / `git push`。

---

## 4. Definition of Done

- [x] A3-01～A3-09 状态全部更新为 `DONE`，每卡有完整本地证据日志。
- [x] `verify` CLI 与 `scripts/verify.sh` 可用，fast/full/JSON 报告稳定，CI 与本地执行同一入口/同一检查集。
- [x] `test-tenant.sh` 自动发现所有测试包或有理由的显式排除清单，含 `VERIFY_DB` 名称保护、`--allow-dev-db`、PG/Redis preflight、JSON 报告；`--fresh` 全绿且 PASS ≥ 983、FAIL=0、SKIP=0。
- [x] `doctor --json` 在语法错误/缺失目录下仍输出合法 JSON 与明确状态；规则口径与文档一致；新增 DOC-01 且基线 0 ERROR。
- [x] `gen` 所有子命令 JSON 信封统一；dry-run 可审阅（动作/推断域/哈希或 diff）；`--type tree` CLI 可用；菜单参数可配；菜单 SQL 失败不再吞错；重复执行/覆盖策略安全明确；`inspect.cliCommands` 与实际参数一致。
- [x] 前端 `pnpm typecheck` 与 `pnpm test:unit` 进入 `verify --fast`；黄金样板/模板无类型错误、无 `console.log`、无内联 style、字典 key 动态、join 字段入 State、API 参数有类型。
- [x] `inspect --json` 输出 `schemaVersion` 与 `projectMap`（主模块/路由/表/文档技能），DB-less 可运行，HTTP `/aiCode/inspect` 兼容。
- [x] 文档失真清零：03 标 SUPERSEDED、菜单位置/符号/迁移示例/多租户设计文档/README `/admin` 说明/过期 skill 引用全部修正；新增 `firego-change-recipes` 5 个配方；`AGENTS.md` ≤290 行且含任务路由表。
- [x] `smoke-tenant.sh` 使用 `/platform` + `/tenant` 双面入口并有跨面负向断言；`dev.sh --check` 与 `test-tenant.sh` 共用 preflight；README 有全新克隆可复现步骤与测试身份说明。
- [x] CI workflow 覆盖完整门禁并上传报告；`docs/framework-upgrade/README.md` 登记 UPG-A3 状态 `DONE`；无未授权依赖、无迁移改动、无 git commit/push。

---

## 5. 进度表

| 任务 | 状态 | 完成日期 | 证据文件 |
|---|---|---|---|
| A3-01 | DONE | 2026-12-14 | `docs/framework-upgrade/evidence/a3/2026-12-14_A3-01.log` |
| A3-02 | DONE | 2026-12-14 | `docs/framework-upgrade/evidence/a3/2026-12-14_A3-02.log` |
| A3-03 | DONE | 2026-12-14 | `docs/framework-upgrade/evidence/a3/2026-12-14_A3-03.log` |
| A3-04 | DONE | 2026-12-14 | `docs/framework-upgrade/evidence/a3/2026-12-14_A3-04.log` |
| A3-05 | DONE | 2026-12-14 | `docs/framework-upgrade/evidence/a3/2026-12-14_A3-05.log` |
| A3-06 | DONE | 2026-12-14 | `docs/framework-upgrade/evidence/a3/2026-12-14_A3-06.log` |
| A3-07 | DONE | 2026-12-14 | `docs/framework-upgrade/evidence/a3/2026-12-14_A3-07.log` |
| A3-08 | DONE | 2026-12-14 | `docs/framework-upgrade/evidence/a3/2026-12-14_A3-08.log` |
| A3-09 | DONE | 2026-12-14 | `docs/framework-upgrade/evidence/a3/2026-12-14_A3-09.log` |

---

## 6. 推荐 `/goal` 启动提示词

```text
严格按 docs/framework-upgrade/15-ai-dev-loop-hardening-goal-executable.md（Goal ID: FG-UPG-A3-2026Q4）执行 A3-01 到 A3-09。
先完整阅读 AGENTS.md 与该 Goal 文档，遵循 TDD（先写失败测试再实现），逐卡推进并更新进度表。
仅允许 Goal §0.2 授权的改动与唯一新增依赖 vue-tsc；不新增其他依赖，不改已发布迁移 p1～p27，不修改授权范围外文件。
每张任务卡证据写入 docs/framework-upgrade/evidence/a3/<YYYY-MM-DD>_<TASK-ID>.log 且零 SKIP、零未勾选项。
全部门禁全绿并清理临时文件后结束；不要执行 git commit 或 git push。
```
