# FireGo 全局清理冗余页面头部说明卡片（`n-layout-page-header`）与永久防回归可执行 Goal（UPG-UX2）

- **Goal ID**：`FG-UPG-UX2-2026Q4`
- **背景与痛点**：
  - 上游 HotGo v2 历史模板在每个列表/配置页顶部都放置了一块 `<div class="n-layout-page-header"><n-card :bordered="false" title="菜单名">一句话说明</n-card></div>`。
  - 实际运行中，左侧菜单高亮 + 顶栏面包屑 + 多标签页（TagsView）已将页面标题展示了 3 遍；顶部再叠一张 ~90px 高的说明卡片毫无信息增量，只白白压缩 15%～20% 首屏表格可视高度；且项目内体验最好的高频页面（`org/user/list.vue`、`permission/role/role.vue`、`system/config/system.vue`）早已去掉该卡片。
- **目标（三端彻底根治）**：
  1. **清存量**：移除全仓现有页面中的 `n-layout-page-header` 冗余标题说明卡片与全局死样式，特殊页面保留其有价值的运行态操作/状态条（不丢功能）；
  2. **改模板**：改造后端代码生成模板 `web.index.vue.template`（含专项授权），使未来 `gen crud` / 在线代码生成不再产出 `n-layout-page-header`；
  3. **锁未来**：将「禁止 `n-layout-page-header`」写入 `AGENTS.md` + `firego-frontend-naive` Skill，并固化进 `doctor`（`ARCH-06`）静态架构体检与 `hggen` 单测，任何 AI 或人工再引入即在 `verify.sh --fast` 阶段直接红灯拦截。

---

## 0. 硬约束与专项授权（执行前必读）

1. **先读规范与实时基线**：
   - 必读 `AGENTS.md` 与 `.agents/skills/firego-frontend-naive/SKILL.md`；
   - 开工前核实当前分支与全仓命中清单：
     ```bash
     grep -rn "n-layout-page-header" server/resource/generate/ web/src/
     ```
2. **模板目录修改专项 Goal 授权**：
   - 依据 `AGENTS.md §2/§9`，正常业务开发禁止改动 `server/resource/generate/default/**`；
   - **本 Goal 显式授权**修改 `server/resource/generate/default/curd/web.index.vue.template`（仅限移除顶部 `n-layout-page-header` 卡片块并保持生成 Vue 模板语法与缩进整洁），并要求补齐 `server/internal/library/hggen/views/` 单测验真。
3. **禁止破坏功能与规范边界**：
   - **严禁**删除页面中原本嵌在头部里的**有效交互/状态控件**（如 `develop/aiCode/index.vue` 的 `doctor` 体检状态 Tag 与刷新按钮、`system/module/index.vue` 的 4 项统计卡片、`dashboard/console/console_tenant.vue` 的「本租户」信息卡），须无损保留并采用紧凑样式呈现；
   - 严禁新增第三方 Go / npm 依赖，严禁修改 `p1`～`p29` 数据库迁移，严禁引入内联 `style`（顺手清理 `console_tenant.vue` 残留的 `style="margin-top: 12px"`）；
   - **禁止执行 `git commit` / `git push`**；
   - `AGENTS.md` 必须保持 `≤ 290` 行（受 `DOC-01` 门禁检查）；
   - 每卡实测输出写入 `docs/framework-upgrade/evidence/ux2/2026-12-17_<TASK-ID>.log`（该目录已 `.gitignore`），零 `SKIP`、零未勾选项。

---

## 1. 全仓清查清单（执行时以实际 `grep` 为准）

### A. 常规列表 / 树表 / 配置 / 日志 / 演示页（直接移除 `n-layout-page-header` 块，主内容由 `<n-card :bordered="false" class="proCard">` 承接）
1. `web/src/views/system/tenant/index.vue`
2. `web/src/views/system/module/index.vue`（保留下方 `module-summary` 统计网格）
3. `web/src/views/system/dict/index.vue`
4. `web/src/views/system/package/index.vue`
5. `web/src/views/permission/menu/menu.vue`（移除 `<div class="n-layout-page-header" v-if="!isModal">...</div>`，保留下方 `<n-grid>` 完整布局）
6. `web/src/views/apply/provinces/index.vue`
7. `web/src/views/apply/notice/index.vue`
8. `web/src/views/home/message/message.vue`
9. `web/src/views/monitor/netconn/index.vue`
10. `web/src/views/monitor/serve-log/index.vue`
11. `web/src/views/develop/addons/index.vue`
12. `web/src/views/asset/creditsLog/index.vue`
13. `web/src/views/asset/recharge/recharge.vue`
14. `web/src/views/asset/payRefund/index.vue`
15. `web/src/views/log/sms-log/index.vue`
16. `web/src/views/log/login-log/index.vue`
17. `web/src/views/log/log/index.vue`
18. `web/src/views/testCategory/index.vue`
19. `web/src/views/curdDemo/index.vue`
20. `web/src/views/normalTreeDemo/index.vue`
21. `web/src/views/optionTreeDemo/index.vue`
22. 若当前分支含业务插件页，一并清理：`web/src/views/addons/**/*.vue`（如 `addons/cms/{config,menu,article}/index.vue`、`addons/approval/{task,flow}/index.vue`）

### B. 特殊工作台 / 控制台页（移除 `n-layout-page-header` 外壳与废话标题，无损保留有效内容）
1. `web/src/views/develop/aiCode/index.vue`：
   - 移除 `<div class="n-layout-page-header">` 与重复的 `title="AI 代码"` 卡片头；
   - 将原 `doctor` 体检状态 Tag、刷新按钮与简短工作台定位说明收敛为紧凑工具条卡片 `<n-card :bordered="false" size="small" class="proCard ai-code-toolbar">`（零内联 `style`），不丢失任何交互与体检展示。
2. `web/src/views/dashboard/console/console_tenant.vue`：
   - 移除顶部废话占位卡（`"这是租户的首页，如果需要，你可以定制TA"`）；
   - 直接展示「本租户」信息卡，并把该卡上的内联 `style="margin-top: 12px"` 清理掉。
3. `web/src/views/dashboard/console/console_merchant.vue` / `console_user.vue` / `console.vue`：
   - 移除 `<div class="n-layout-page-header">` 包裹，改为直接渲染 `<n-card :bordered="false" class="proCard">`（保留原有空态提示语义，不引入 `n-layout-page-header`）。

### C. 全局样式清理
- `web/src/styles/common.less`：移除已废弃的 `.n-layout-page-header` 与 `.n-layout-page-header .n-card` 样式规则。

---

## 2. 任务卡（UX2-01 ～ UX2-05）

### UX2-01：清理全仓存量页面 `n-layout-page-header` 与死样式
- **改动范围**：
  - 上述清单 A（含 `addons/**` 若存在）+ 清单 B 全部页面；
  - `web/src/styles/common.less` 移除 `.n-layout-page-header` 样式规则。
- **要求**：
  - 移除后检查页面顶部外边距与间距自然贴合（`proCard` 自身已有统一圆角与布局边距，无需多余空壳 `<div>` 或内联 `style`）；
  - 若某个文件因删除 `n-layout-page-header` 导致 `isModal` 等 props/变量或 scoped CSS 选择器变死代码，同步核查是否仍在别处使用，避免 `vue-tsc` 报 unused 错误；
  - 确认全仓 `web/src/` 下 `grep -rn "n-layout-page-header" web/src/` 命中数为 **0**。
- **验收**：`cd web && pnpm typecheck && pnpm test:unit && pnpm build` 全部通过；`grep -rn "n-layout-page-header" web/src/` 返回空。

---

### UX2-02：改造代码生成模板（防未来 `gen crud` 再生成）
- **改动范围**：
  - `server/resource/generate/default/curd/web.index.vue.template`（本 Goal 专项授权）：删除第 4～8 行 `<div class="n-layout-page-header">...</div>`；
  - 同步排查 `server/resource/generate/default/**` 下全部模板文件（`curd/`、`addon/` 等），确认零残留 `n-layout-page-header`；
  - 在 `server/internal/library/hggen/views/` 现有测试文件中补充断言：渲染普通 CRUD 表格与树表（`IsOptionTreeTable=false/true`）的 `index.vue` 输出**不得包含 `n-layout-page-header`**，且首行主容器为 `<n-card :bordered="false" class="proCard">` 或 `<n-grid ...>`。
- **验收**：
  - `grep -rn "n-layout-page-header" server/resource/generate/` 返回空；
  - `cd server && go test ./internal/library/hggen/... -count=1` 全部 PASS。

---

### UX2-03：把「禁止 `n-layout-page-header`」锁进 `doctor`（`ARCH-06`）自动门禁
- **改动范围**：
  - `server/utility/aikit/doctor.go`：扩展现有 `ARCH-06`（`checkFrontendConvention`）静态扫描规则：
    1. 扫描 `web/src/views/**/*.vue` 与 `web/src/styles/**/*.{less,css,scss}`：若出现 `n-layout-page-header`，报 `ARCH-06 ERROR`（带精确文件、行号与修复提示：「移除冗余顶部说明卡片 `n-layout-page-header`，列表/配置页直接以 `<n-card :bordered="false" class="proCard">` 承接主内容」）；
    2. 扫描 `server/resource/generate/default/**`：若模板出现 `n-layout-page-header`，同样报 `ARCH-06 ERROR`；
  - `server/utility/aikit/doctor_test.go`：补充单测夹具，验证：
    - 干净仓库通过 `ARCH-06`；
    - 在临时目录的 `web/src/views/foo/index.vue`、`web/src/styles/common.less` 或 `server/resource/generate/default/curd/web.index.vue.template` 中写入 `n-layout-page-header` 时，`RunDoctor` 精准报 `ARCH-06` 错误且 `Passed == false`。
- **验收**：
  - `cd server && go test ./utility/aikit/... -count=1` PASS；
  - `cd server && go run main.go doctor --json` 9/9 PASS（`errorCount == 0`）。

---

### UX2-04：同步规范文档（`AGENTS.md` + `firego-frontend-naive` Skill + 升级索引）
- **改动范围**：
  - `.agents/skills/firego-frontend-naive/SKILL.md`：
    - 在页面布局与红线章节明确写入硬规范：**禁止在任何页面或生成模板中使用 `n-layout-page-header` 顶部菜单标题+说明卡片**；常规 CRUD 列表/树表/配置页直接用 `<n-card :bordered="false" class="proCard">` 进入筛选表单与表格；确有运行态重要提醒时使用轻量 `<n-alert>` 或紧凑状态条；
  - `AGENTS.md`（**严格保持 `≤ 290` 行**）：在 §6 前端红线或 §9 常见错误禁止清单中补记一条精炼禁令（禁止 `n-layout-page-header` 顶部占位说明卡片，`ARCH-06` 强制检查）；
  - `docs/framework-upgrade/README.md`：登记 `18-remove-page-header-card-goal-executable.md`（`UPG-UX2`）状态为 `DONE`。
- **验收**：
  - `wc -l AGENTS.md` `≤ 290`；
  - `cd server && go run main.go doctor --json`（含 `ARCH-06` + `DOC-01`）全部 PASS。

---

### UX2-05：全量门禁复检与证据归档
- **必跑命令**（全部写入 `docs/framework-upgrade/evidence/ux2/2026-12-17_UX2-05.log`）：
  1. `grep -rn "n-layout-page-header" web/src/ server/resource/generate/`（必须 0 命中）；
  2. `cd server && go run main.go doctor --json`（`passed: true`, `errorCount: 0`）；
  3. `cd server && go test ./utility/aikit/... ./internal/library/hggen/... -count=1`（全绿）；
  4. `bash scripts/verify.sh --full --json`（**8/8 PASS**，0 FAIL / 0 SKIP）；
  5. `git diff --check`（0 空白错误）并核对未改动 `p1`～`p29`、未新增第三方依赖。

---

## 3. DoD 总验收清单

- [x] `web/src/` 全仓零 `n-layout-page-header`（含页面 Vue 与 `common.less`）
- [x] `develop/aiCode/index.vue`、`system/module/index.vue`、`dashboard/console/console_tenant.vue` 核心状态与交互零丢失
- [x] `server/resource/generate/default/**` 零 `n-layout-page-header`，且 `hggen/views` 单测覆盖验证
- [x] `doctor` `ARCH-06` 强制拦截 `web/src/views`、`web/src/styles` 与 `server/resource/generate/default` 中的 `n-layout-page-header` 并含正负单测
- [x] `AGENTS.md`（≤ 290 行）与 `.agents/skills/firego-frontend-naive/SKILL.md` 已固化禁令
- [x] `bash scripts/verify.sh --full --json` **8/8 PASS**，每卡证据日志齐全，未执行 `git commit` / `git push`
