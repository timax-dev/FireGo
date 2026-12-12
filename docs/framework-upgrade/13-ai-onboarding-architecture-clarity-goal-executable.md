# FireGo 新 AI 首次上手与架构心智模型清晰化可执行 Goal（UPG-A2）

- **Goal ID**：`FG-UPG-A2-2026Q4`
- **前置基线**：`v3.3.0`（`main@63e8315e`，当前门禁 `check-arch.sh` 8/8 PASS、`test-tenant.sh --fresh` **983 PASS / 0 FAIL / 0 SKIP**）
- **背景痛点**：将 FireGo 投入真实业务项目时，发现一个**全新的 AI 第一次读取本仓库**容易出现 3 类误判：
  1. 默认按单用户 RBAC 建表写代码，忽略「全局账号 + 租户成员关系」C 架构与 `tenant_id` 行级隔离；
  2. 不理解单二进制双面分离（`/platform/*` vs `/tenant/*`），误在平台端写/测业务，或被旧 `/admin` 与 `hgexample` 参考实现带偏；
  3. 不同 AI 工具（Claude Code / Copilot 等）未必自动加载 `AGENTS.md`，且 `docs/multi-tenant/README.md`、`docs/guide-zh-CN/sys-tenant.md` 仍留有“尚未实施/部分不支持多租户”的过期表述。
- **目标**：以最小改动（遵循薄底座与单一事实来源原则，不堆重文档、不引入漂移），让任何**首次打开仓库的新 AI** 在 30 秒内建立准确心智模型：**默认租户多隔离、双面分离、三域归属清晰、工具链自省一步到位**。
- **执行原则**：先补/更新测试（TDD）→ 最小实现 → 全量门禁验真；**禁止 `git commit` / `git push`，禁止新增 Go/npm 依赖，禁止修改 `internal/library/`、`p1`～`p27` 迁移与 `server/resource/generate/default/**`**。

---

## 1. 任务卡（A2-01 ～ A2-05）

每张任务卡完成后在 `docs/framework-upgrade/evidence/a2/2026-12-13_<TASK-ID>.log` 留存验证输出与检查项勾选（零 `SKIP`、零未勾选项）。

### A2-01：升级 `AGENTS.md` 为「1 屏架构总览 + 开工 3 问」

- **改动范围**：`AGENTS.md`（目标总行数保持精炼，建议 **≤ 290 行**，不膨胀成手册）
- **具体要求**：
  1. 在文档最顶部（原 §0 紧邻位置，确保首屏可见）新增 **「核心心智模型（新 AI 必读）」** 精炼卡片，包含：
     - **全局账号 C 架构**（3 张核心表关系）：`hg_admin_account`（全局自然人账号，手机号唯一）↔ `hg_admin_member`（某租户内的成员关系，含 `tenant_id`/`dept_id`/`role_id`）↔ `hg_sys_tenant`（租户实体）；平台身份 `dept.type='company' && tenant_id=0`，租户内层级 `tenant → merchant → user`；
     - **单二进制双面分离（ASCII 简洁拓扑）**：
       - 控制面：`?plane=platform` → `/platform/*` → `PlatformAuth` → `PlatformLoginRequiredRouter`（仅租户/套餐/模块/菜单/运维/开发工具）；
       - 业务面：`?plane=tenant` → `/tenant/*` → `TenantAuth` → `LoginRequiredRouter`（**全部租户业务研发与 AI 调试默认入口**）；
       - 平台→租户：租户列表 30s 一次性 Handoff 票据（`super`/`readonly` 双模式，独立标签页 `sessionStorage` 隔离）；
       - 旧 `/admin/*` 仅 `router.admin.legacyCompat=true` 兼容过渡，禁止作为新业务开发/验证入口；
     - **三域归属决策表**（`platform` / `tenant` / `account` 各自适用场景、表字段、路由注册表、守卫要求，明确：**业务需求默认 `tenant` 域**）；
     - **写代码前必答 3 问**：① 表归哪个域（`tenant` 默认带 `tenant_id` / `account` 带 `account_id` / `platform` 无归属列且登记共享表）？② 挂哪个面（`/tenant` 或 `/platform`）？③ 用什么账号验证（租户业务严禁用平台超管 `admin` 测）？
  2. 修正既有目录地图与参考实现中的过时点：
     - §2 目录树补全 `dual_plane.go`、`internal/library/tenantconf/`、`web/src/utils/plane.ts`；
     - §11 参考实现中明确标注：`server/addons/hgexample/` 已从生产运行期摘除，**仅作插件代码结构参考与回归测试夹具**；
     - §12 升级与专题文档补挂 `UPG-DP1`（`09-dual-plane-separation-goal-executable.md`）、`UPG-DP2`（`11-codegen-dual-plane-goal-executable.md`）、`UPG-DP3`（`12-tenant-subfeature-cleanup-goal-executable.md`）、`docs/multi-tenant/README.md`。
- **验收**：通读前 60 行即可完整回答「是否多租户、账号模型是什么、双面怎么分流、新业务表怎么建、用哪个账号验」5 个问题；总行数 ≤ 290 行。

---

### A2-02：补齐薄的多工具 AI 入口（零内容复制，单一事实来源）

- **改动范围**：
  - 新建 `CLAUDE.md`（≤ 25 行）
  - 新建 `.github/copilot-instructions.md`（≤ 25 行）
- **具体要求**：
  - 两个文件都**不得复制长篇规范**（避免与 `AGENTS.md` 漂移），仅承担 3 件事：
    1. 明确声明唯一规范来源是根目录 `AGENTS.md`，开工前必须先完整阅读；
    2. 给出 3 条最关键防呆提醒（FireGo 是 **C 架构多租户 + 双面分离**框架，严禁按单用户 RBAC 开发；业务研发默认走 `tenant` 域与 `/tenant`；开工先跑 `cd server && go run main.go inspect --json`）；
    3. 列出 4 份仓库级 `.agents/skills/firego-*/SKILL.md` 按需加载路径。
- **验收**：两个文件均 ≤ 25 行，引用路径全部真实存在，无重复维护的规则正文。

---

### A2-03：清理 2 处最误导新 AI 的过期文档

- **改动范围**：
  - `docs/multi-tenant/README.md`
  - `docs/guide-zh-CN/sys-tenant.md`
- **具体要求**：
  1. `docs/multi-tenant/README.md`：
     - 修正表格中 `04-global-account-membership.md` 的过期说明（移除“尚未实施”，改为“已落地为 C 架构默认模型 `authMembership.model=account`”）；
     - 更新「当前状态」段：
       - 移除“当前实现为全局唯一账号……代码尚未实施”等自相矛盾的旧描述；
       - 补充已落地的双面分离（`UPG-DP1`）、代码生成器双面适配（`UPG-DP2`）、租户面子功能安全收口（`UPG-DP3`），并将回归断言基线更新为 **983 项全绿**（`v3.3.0`），标注历史 `615` 仅为 P0～P6 阶段归档值。
  2. `docs/guide-zh-CN/sys-tenant.md`：
     - 仅在文件最顶部添加显眼的过期提示引用块（不重写全文，保留上游历史文档 traceability）：明确指出本文为上游 HotGo v2 历史文档，FireGo **已完成多租户 C 架构与双面分离改造**，AI 与开发者一律以根目录 `AGENTS.md` 与 `docs/multi-tenant/README.md` 为准。
- **验收**：全文检索确认 `docs/multi-tenant/README.md` 不再出现“尚未实施”误导表述；`sys-tenant.md` 顶部重定向提示清晰可见。

---

### A2-04：增强 `inspect --json` 架构拓扑输出与租户默认示例

- **改动范围**：
  - `server/utility/aikit/inspect.go`
  - `server/internal/cmd/ai_inspect.go`
  - `server/utility/aikit/inspect_test.go`
- **具体要求**：
  1. **向后兼容新增 `Architecture *ArchitectureSummary` 字段**（不修改、不删除 `InspectReport` 任何既有 JSON 字段，保证 `web/src/views/develop/aiCode/` 零影响）：
     ```go
     type ArchitectureSummary struct {
         AccountModel          string            `json:"accountModel"          dc:"账号与成员模型"`
         TenantHierarchy       []string          `json:"tenantHierarchy"       dc:"租户层级"`
         Planes                []PlaneSpec       `json:"planes"                dc:"双面路由拓扑"`
         CoreTables            map[string]string `json:"coreTables"            dc:"C 架构核心表说明"`
         TenantOverridableKeys []string          `json:"tenantOverridableKeys" dc:"允许租户覆盖的系统配置键（来自 tenantconf.OverridableKeys，升序）"`
         DefaultBusinessScope  string            `json:"defaultBusinessScope"  dc:"新业务模块默认归属域"`
         HandoffModes          []string          `json:"handoffModes"          dc:"平台进租户跳转模式"`
     }
     ```
     - `TenantOverridableKeys` **必须直接调用 `tenantconf.OverridableKeys()` 并 `sort.Strings` 排序**，杜绝硬编码漂移！
     - `Planes` 明确给出 `/platform`（`PlatformAuth`、`PlatformLoginRequiredRouter`、`?plane=platform`）与 `/tenant`（`TenantAuth`、`LoginRequiredRouter`、`?plane=tenant`）及 `legacyCompat` 旧 `/admin` 说明；
     - `DefaultBusinessScope` 为 `"tenant"`。
  2. **修正 `CLICommands()` 中 `gen crud` 示例**：
     - 将 `Example` 从 `cd server && go run main.go gen crud --table hg_sys_config --scope platform --dry-run --json` 改为租户业务示例：
       `cd server && go run main.go gen crud --table hg_sys_gen_curd_demo --scope tenant --dry-run --json`
  3. **更新 `printInspectSummary`**：在人类可读输出顶部简要打印「架构模型 / 双面拓扑 / 默认业务域 / 租户可覆盖配置键数」。
- **TDD 必测用例**（写入 `server/utility/aikit/inspect_test.go`）：
  1. `Inspect()` 返回的 `Architecture` 非空，`DefaultBusinessScope == "tenant"`，`Planes` 覆盖 `/platform` 与 `/tenant`，`CoreTables` 包含 `hg_admin_account`、`hg_admin_member`、`hg_sys_tenant`；
  2. `Architecture.TenantOverridableKeys` 与 `tenantconf.OverridableKeys()` 集合完全一致且已升序排列（确定性输出）；
  3. `CLICommands()` 中 `gen crud` 的 `Example` 包含 `--scope tenant`；
  4. `TestInspectJSON` 保持既有全部字段不回退，且 `go run main.go inspect --json` 输出纯净可解析 JSON。

---

### A2-05：全量门禁、文档索引更新与新 AI 视角复核

- **文档同步**：更新 `docs/framework-upgrade/README.md` 中 `UPG-A2` 状态为 `DONE`。
- **必跑 5 道门禁（全部退出码 0，输出原样写入 `docs/framework-upgrade/evidence/a2/2026-12-13_A2-05.log`）**：
  1. `bash scripts/check-arch.sh`（**8/8 PASS，0 ERROR**）
  2. `PG_CONTAINER=yusponge-postgres PGUSER=yudao PGPASSWORD=Yudao@123456 bash scripts/test-tenant.sh --fresh`（**PASS ≥ 983，FAIL=0，SKIP=0**）
  3. `cd server && go run main.go inspect --json` 合法 JSON 且包含 `architecture` 字段；`go run main.go inspect` 人类可读摘要正常
  4. `cd web && pnpm build`（0 报错）
  5. `cd server && go build -o /dev/null .` 且 `git diff --check` 0 输出
- **新 AI 视角验收清单**（在 `2026-12-13_A2-05.log` 逐项勾选）：
  - [ ] 仅读 `CLAUDE.md` → `AGENTS.md` 前 60 行 + 运行 `inspect --json`，即可无歧义回答：多租户模型、双面入口、新业务表默认归属域、租户测试账号原则、可用可覆盖配置键
  - [ ] `AGENTS.md` 总行数 ≤ 290；`CLAUDE.md` 与 `.github/copilot-instructions.md` 均 ≤ 25 行
  - [ ] 无修改 `internal/library/`、`p1`～`p27`、`server/resource/generate/default/**`、无新增依赖

---

## 2. 完成判据（Definition of Done）

- [ ] `AGENTS.md` 首屏包含完整「核心心智模型 + 开工 3 问 + 双面拓扑 + 三域决策表」，且修正目录树、`hgexample` 说明与 §12 文档索引
- [ ] `CLAUDE.md` 与 `.github/copilot-instructions.md` 作为薄入口已落地（均 ≤ 25 行）
- [ ] `docs/multi-tenant/README.md` 与 `docs/guide-zh-CN/sys-tenant.md` 已消除误导性的历史状态表述
- [ ] `inspect --json` 已输出同源 `architecture` 字段（含 `tenantconf.OverridableKeys()`），且 `gen crud` 示例改为 `--scope tenant`
- [ ] 5 道门禁全绿，`docs/framework-upgrade/evidence/a2/2026-12-13_A2-01.log` ～ `A2-05.log` 证据齐全，未执行 `git commit` / `git push`
