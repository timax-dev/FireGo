# UPG-QA1 可执行 Goal：双面全按钮点击测试、授权边界核查与前端零报错清零

> Goal ID：`FG-UPG-QA1-2026Q4`
> 状态：`DONE`（2026-12-11 补齐 QA1-02～05 逐项点击、生产组件回归与 Gate QA1-B/C）
> 制定日期：2026-12-10
> 适用代码：FireGo `v3.2.0+`（含 UPG-DP1 双面分离 `5e6cf68`），分支 `main`
> 验收目标：**真实浏览器逐菜单、逐页、逐按钮点击巡检**，把双面（`/platform` & `/tenant`）与全角色（`admin`/`test`/`ameng`/`abai`/`asong` + 新窗口 `super`/`readonly` 代理）的 **授权缺陷、接口 404/403/500、Console Error、PageError 全部挖出并修至清零**
> 回归基线：`bash scripts/check-arch.sh` 8/8 0 ERROR；`bash scripts/test-tenant.sh --fresh` 断言数 **≥ 897** 且 0 FAIL；`go build` 与 `pnpm build` 全绿

---

## 0. 一页结论与零容忍标准

### 0.1 零容忍验收标准（每一页、每一个按钮都必须过关）

本次点击测试不是走过场，自动化浏览器必须全程挂载 3 个全局监听器并执行「零容忍」判定：
1. **0 Browser Console Error**：任何 `console.error`、Vue runtime error、组件缺失、未定义变量（如 `ReferenceError`/`TypeError`）一律判 FAIL。
2. **0 Uncaught PageError**：任何未捕获异常、Promise rejection 一律判 FAIL。
3. **0 意外网络/业务报错**：
   - 正向用例（有权限的页面与按钮）：所有静态资源与业务 API 必须 `HTTP 200` 且业务 `code === 0`（明确标注为负向越权测试的用例除外）；
   - 负向用例（无权限/跨面/只读写入/过期重放）：必须被精准拦截且前端给出清晰可读提示，**严禁白屏、死循环跳转或静默失败**。

### 0.2 任务总览（7 个任务、3 道门禁）

| 任务 | 一句话目标 | 依赖 | 可独立验证 |
|---|---|---|---|
| QA1-01 | 搭建可复用真实浏览器点击巡检基座（零新增项目依赖）+ 完成 6 项登录与跨面隔离实测（`/ops` vs `/app`、错面登录拦截、验证码刷新、平面切换） | 无 | 是 |
| QA1-02 | 平台控制面（`admin` 超管）全 4 组一级菜单、全页面、全 Tab/弹窗/抽屉/按钮逐一点击巡检，重点核查 `generateDemo`、配置管理各 Tab、AI 代码页、Swagger iframe 与导出按钮 | QA1-01 | 是 |
| QA1-03 | 平台普通管理员（`test` / `manage` 角色）全菜单按钮点击测试 + 越权核验（禁签发 `/platform/tenant/handoff`、禁调超管专属高危接口、按钮显隐与 Casbin 一致） | QA1-01 | 是 |
| QA1-04 | 租户业务面（`ameng` 租户管理员 + `abai` 商家 + `asong` 普通用户）全菜单全按钮点击巡检 + 越权测试（严禁出现平台专属菜单、严禁 `serveLog`/`smsLog`/配置项 404/403、严禁跨租户数据泄露、手敲平台路由必 403/404） | QA1-01 | 是 |
| QA1-05 | 平台 → 租户「新窗口 Handoff」双模式（`super` / `readonly`）+ 三窗口并存防串号 + F5 刷新横幅保持 + 只读拦截与服务端登出 + 票据防重放全流程实测 | QA1-01 | 是 |
| QA1-06 | 针对 QA1-01～QA1-05 发现的全部真实缺陷按 TDD 逐项修复、补齐自动化回归单测，并**重跑全部点击巡检直至 0 Error / 0 异常请求 / 0 越权漏洞** | QA1-01～QA1-05 | 是 |
| QA1-07 | 跑通 Gate QA1-C 全量门禁（`check-arch.sh` 8/8 + `test-tenant.sh --fresh` ≥ 897 + `go build` + `pnpm build` + `plane.test.ts` + `git diff --check`）、清理全部临时测试数据与脚本、归档点击测试总报告至 `evidence/qa1/` 并更新文档状态 | QA1-01～QA1-06 | 是 |

**执行铁律**：
1. 一次只推进 1 个任务，每任务输出完整点击明细（页面、点击按钮列表、Console Error、异常请求、修复记录）到 `docs/framework-upgrade/evidence/qa1/<YYYY-MM-DD>_<task-id>.log` 并勾完 §5.2 清单，更新 §6 进度表再进入下一任务。
2. **严禁新增任何 Go / npm 依赖**（`go.mod`/`go.sum`/`web/package.json`/`pnpm-lock.yaml` 零变更）；若使用本机 Playwright/Chromium 驱动浏览器，仅用临时目录或本机全局工具，**不要把临时测试脚本或截图留在仓库中**（除非纳入标准单测）。
3. **数据洁癖**：在本地运行环境（`firego`）中点击「新增/编辑」类写按钮时，仅对 `zzqa_` 前缀的测试记录执行并在测试结束立即删除清理；严禁破坏现有种子账号（`admin`/`test`/`ameng`/`abai`/`asong`）密码、角色或租户状态。
4. **迁移红线**：严禁修改已发布迁移 `p1`～`p22`；若修复菜单归属/权限确需数据库迁移，必须成对新增幂等 `p23_<topic>_{pgsql,mysql}.sql` 并同步追加至 `server/storage/data/hotgo-pg.sql` 末尾。
5. **严禁修改 `server/resource/generate/default/**`、严禁 `t.Skip`、严禁执行 `git commit` 或 `git push`**。

---

## 1. 测试环境与账号矩阵

### 1.1 访问入口

优先使用双热更新开发入口（`bash scripts/dev.sh`，后端 `:8000` + Vite `:8001`）；若只起单二进制（`:8000`），对应入口见下表：

| 平面 | 开发态地址（`:8001`） | 单二进制地址（`:8000`） | 对应后端 API 前缀 |
|---|---|---|---|
| **平台控制面** | `http://127.0.0.1:8001/?plane=platform#/login` | `http://127.0.0.1:8000/ops` | `/platform/*` |
| **租户业务面** | `http://127.0.0.1:8001/?plane=tenant#/login` | `http://127.0.0.1:8000/app` | `/tenant/*` |

### 1.2 本地测试账号（初始口令均为 `admin@123`）

| 账号 | `tenant_id` | 角色 / 部门 | 测试定位 |
|---|---|---|---|
| `admin` | `0`（平台） | `super` / `company` | 平台超管：全量平台菜单 + 签发 Handoff 票据 |
| `test` | `0`（平台） | `manage` / `company` | 平台普通管理员：验证非超管权限边界与禁签 Handoff |
| `ameng` | `8`（`tenant_102`） | `tenant` / `tenant` | 租户管理员：租户业务面全量菜单与按钮点击 |
| `abai` | `8`（`tenant_102`） | `merchant` / `merchant` | 租户商家角色：角色权限隔离验证 |
| `asong` | `8`（`tenant_102`） | `user` / `user` | 租户普通用户：最小权限验证 |

> **图形验证码处理说明**：本地环境开启了 `loginCaptchaSwitch=1`。自动化点击测试登录时，可通过以下合规方式之一完成登录：① 在浏览器中读取验证码（仅本地自建测试服务）或临时确认测试接口；② 在 QA1-01 中若需登录获取会话，也可通过本地调试手段（如测试期临时关闭 `loginCaptchaSwitch` 测完务必恢复，或利用后端测试环境）——**但 QA1-01 必须包含至少 1 次真实验证码刷新按钮点击检查，且严禁改动生产默认配置或留下关闭验证码的脏状态！**

---

## 2. Definition of Done

全部勾选方可标记本 Goal `DONE`：

- [x] **DoD-1**：QA1-01～QA1-07 均为 `DONE`，每项均有详细点击记录与 evidence 存于 `docs/framework-upgrade/evidence/qa1/<YYYY-MM-DD>_<task-id>.log`（含 §5.2 安全清单勾选）。
- [x] **DoD-2**：双面登录与跨面隔离 6 项实测全部通过：`ameng` 进 `/ops` 被拒、`admin` 进 `/app` 被拒，前端有清晰错误提示、无白屏/死循环；两面各自正常登录接口前缀严格为 `/platform/*` 与 `/tenant/*`。
- [x] **DoD-3**：平台超管 `admin` 4 组一级菜单下**全部可见页面、Tab、弹窗、抽屉、工具栏按钮**均已逐一点击实测，最终 **0 Console Error、0 PageError、0 意外 4xx/5xx/业务报错**（含修复 `generateDemo` 若在 `/platform` 出现 404 的问题）。
- [x] **DoD-4**：平台普通管理员 `test` 全可见页面点击无报错，且验证无权调用 `POST /platform/tenant/handoff` 与超管专属接口。
- [x] **DoD-5**：租户管理员 `ameng` 及普通角色 `abai`/`asong` 在 `/app` 全可见页面与按钮逐一点击实测，最终 **0 Console Error、0 PageError、0 意外 404/403**（含核查修复日志子页 `serveLog`/`smsLog` 或配置 Tab 越权报错、平台菜单零残留、跨租户零泄露）。
- [x] **DoD-6**：平台 → 租户「新窗口 Handoff」双模式（`super` / `readonly`）+ 三窗口（平台 + 普通租户 + 代理租户）并存防串号 + F5 刷新横幅保持 + 只读拦截写与正常服务端登出 + 票据防重放全部实测通过。
- [x] **DoD-7**：所有发现的缺陷均已按 TDD 修复并补齐回归单测；`bash scripts/check-arch.sh` 8/8 0 ERROR；`bash scripts/test-tenant.sh --fresh` **PASS ≥ 897 且 FAIL=0**；`cd server && go build -o /dev/null .`、`cd web && pnpm build`、`cd web && pnpm exec esno tests/plane.test.ts`、`git diff --check` 全绿；本地无 `zzqa_` 残留数据，本文件 §6 与 `README.md` 同步更新为 `DONE`。

---

## 3. 执行协议（适配 ZCode `/goal` 无人值守执行）

### 3.1 单任务循环（不得跳步）

```text
1. 确认 8000/8001 服务在线，按本任务清单在真实浏览器中逐页、逐按钮点击执行
2. 记录每一页的：访问路径、点击过的按钮/Tab/弹窗清单、Console Error、PageError、异常 HTTP/业务响应
3. 发现缺陷立即定位根因并登记到本任务缺陷表（QA1-01～05 发现阻断性问题可当场按 TDD 修复，其余统一在 QA1-06 闭环清零并重测）
4. 跑完对应 Gate 门禁命令
5. 逐项核对 §5.2 安全自查清单
6. 将明细与结论写入 docs/framework-upgrade/evidence/qa1/<YYYY-MM-DD>_<task-id>.log
7. 更新本文件 §6 进度表后再进下一任务
```

### 3.2 门禁点（Gate Checkpoints）

| 门禁 | 触发时机 | 必跑命令 | 通过标准 |
|---|---|---|---|
| **Gate QA1-A** | QA1-01～QA1-05 每完成一项后 | 真实浏览器点击脚本执行报告（若该任务含代码修复则补跑 `bash scripts/check-arch.sh` + 对应单测） | 本任务覆盖的每个页面与按钮均有真实点击记录，缺陷清单明确无遗漏 |
| **Gate QA1-B** | QA1-06 缺陷清零与全量复测后 | 重跑全部 5 组真实浏览器点击测试 + `bash scripts/check-arch.sh` + 对应 Go/前端单测 | **全场景 0 Console Error、0 PageError、0 意外 4xx/5xx/业务报错** |
| **Gate QA1-C** | QA1-07 最终验收 | `bash scripts/check-arch.sh` + `bash scripts/test-tenant.sh --fresh` + `cd server && go build -o /dev/null .` + `cd web && pnpm build` + `cd web && pnpm exec esno tests/plane.test.ts` + `git diff --check` | 8/8 0 ERROR、`--fresh` PASS ≥ 897 & FAIL=0、前后端构建与单测全绿 |

---

## 4. 任务卡详规（逐页、逐按钮清单）

### QA1-01：点击巡检基座就绪 + 登录与跨面隔离 6 项实测

- **前置检查**：
  - 验证 `http://127.0.0.1:8001/?plane=platform#/login`、`http://127.0.0.1:8000/ops`、`http://127.0.0.1:8000/app` 可达（若开发服务未启动先检查原因并启动）；
  - 在 `/tmp/firego-qa1/` 准备可重复运行的真实浏览器巡检脚本（收集 `console.error`、`pageerror`、HTTP `>= 400`、业务 `code != 0`，每次点击后等待网络空闲并断言 DOM 渲染非空白）。
- **逐项点击与断言**：
  1. **平台登录页 UI**：打开 `/?plane=platform#/login`，检查「平台控制面」Tag、点击验证码图片刷新、点击密码可见图标、点击「切换到租户业务工作台」确认跳到 `?plane=tenant#/login`；
  2. **跨面拦截（租户 → 平台）**：在 `?plane=platform#/login` 用 `ameng` / `admin@123` 登录，验证被 `/platform/*` 拒绝、页面不白屏、不死循环刷新、给出明确中文错误提示；
  3. **平台正常登录**：在 `?plane=platform#/login` 用 `admin` / `admin@123` 登录成功进入工作台，校验 Network 所有业务请求均走 `/platform/*`；
  4. **跨面拦截（平台 → 租户）**：在 `?plane=tenant#/login` 用 `admin` / `admin@123` 登录，验证被 `/tenant/*` 拒绝、不白屏、给出明确中文错误提示；
  5. **租户正常登录**：在 `?plane=tenant#/login` 用 `ameng` / `admin@123` 登录成功进入工作台，校验 Network 所有业务请求均走 `/tenant/*` 且 `GET /tenant/tenant/info` 200 OK；
  6. **快捷入口跳转**：校验 `GET http://127.0.0.1:8000/ops` 302 到 `/admin/?plane=platform#/login`，`GET http://127.0.0.1:8000/app` 302 到 `/admin/?plane=tenant#/login`。
- **验收断言**：6 项均有真实浏览器执行记录；发现的任何报错/死循环/空白提示均登记待修（或就地修复）；Gate QA1-A 通过。

---

### QA1-02：平台控制面（`admin` 超管）全菜单、全页面、全按钮逐一点击巡检

- **点击规范**：对下表**每一页**依次执行：① 侧边栏点击进入 → ② 断言页面主内容渲染完整、0 Console Error、0 异常 API → ③ 点击查询/重置/刷新/密度/列设置 → ④ 逐个点开页面上所有非破坏性操作按钮（新增/编辑/详情/配置/授权抽屉或弹窗、每个 Tab 页签、表格行操作按钮），核验弹窗表单渲染、字典下拉加载无报错后点「取消/关闭」→ ⑤ 核验 TagsView 切换与关闭。
- **必须逐一覆盖的平台页面清单**：
  1. **Dashboard**：
     - `主控台`（`/dashboard/console`）：检查统计卡片与图表渲染；
     - `工作台`（`/dashboard/workplace`）：检查快捷入口与卡片点击。
  2. **组织权限**：
     - `租户管理`：搜索/重置、新增/开通弹窗、编辑弹窗、续期弹窗、详情弹窗、**进入租户（新窗口）弹窗**（检查超管/只读单选渲染后取消）；
     - `套餐管理`：新增/编辑弹窗（核查模块分组勾选与菜单树加载、无 403/报错）、同步存量租户按钮确认框；
     - `模块中心`：列表加载、状态标签、跳转套餐管理按钮（验证按路由 `name: '/package'` 正常跳转）；
     - `后台用户`：左侧部门树点击过滤、新增/编辑抽屉、角色/部门/岗位下拉、详情/重置密码弹窗；
     - `部门管理`：树展开/折叠、新增/编辑弹窗；
     - `岗位管理`：搜索、新增/编辑弹窗；
     - `角色权限`：新增/编辑弹窗、**菜单权限抽屉**（勾选树加载）、**数据权限抽屉**；
     - `菜单权限`：树展开/搜索、新增/编辑抽屉（图标选择器点开验证）。
  3. **系统设置**：
     - `配置管理`：**逐个点击所有左侧/顶部配置 Tab**（基本配置/主题/邮件/短信/上传/登录/安全/微信/支付/地理/缓存等），验证每个 Tab 的 `getConfig` 接口均 200 OK 且表单渲染无报错；
     - `字典管理`：左侧字典类型树逐项点选 3～5 个典型字典、新增字典类型弹窗、右侧字典数据新增/编辑弹窗；
     - `通知公告`：切换 Tab（通知/公告/私信）、新增弹窗、详情弹窗；
     - `附件管理`：搜索/筛选、上传弹窗；
     - `地区编码`：省市区树逐级展开、搜索；
     - `日志管理`：`全局日志`（含点击「详情」）、`登录日志`、`服务日志`、`短信记录`；
     - 顶栏全局按钮：铃铛图标（`我的消息`）、全屏、锁屏（或主题设置抽屉）、右上角头像 → `个人设置`（逐 Tab 点击）。
  4. **系统运维**：
     - `在线用户`：列表加载、搜索；
     - `服务监控`：实时监控指标与图表渲染；
     - `在线服务`：列表与新增/编辑弹窗；
     - `定时任务`：列表、定时任务分组弹窗、新增/编辑弹窗、执行日志弹窗；
     - `黑名单`：列表、新增/编辑弹窗；
     - `代码生成`：列表、生成配置弹窗、新建生成弹窗；
     - `AI 代码`：自省信息渲染、点击**「运行架构体检」**按钮（确认返回 8 条规则全绿）、切换所有 Tab 与 CLI 命令构建器；
     - `API 文档`：验证 `/swagger` iframe 与 `/api.json` 正常加载无 404；
     - `生成演示`（`CURD列表` / `普通树表` / `选项树表` / `测试分类`）：**重点实测！** 若在 `/platform` 平面点击出现 404（因 `dual_plane.go` 将其归入 `/tenant` 业务面），必须明确记录为高优缺陷并在 QA1-06 根治（避免平台侧留着点了必报错的死菜单！）。
- **验收断言**：所有 28+ 个平台页面与全部交互按钮均有实测结果，缺陷清单完整无遗漏；Gate QA1-A 通过。

---

### QA1-03：平台普通管理员（`test`）权限边界点击测试

- **执行步骤**：
  1. 在 `?plane=platform#/login` 使用 `test` / `admin@123` 登录；
  2. 逐一点击 `test` 侧边栏全部可见菜单与页面内可见按钮，确认 0 Console Error、0 PageError、无 403/500 报错弹窗；
  3. **按钮权限与接口越权双核查**：
     - 若 `test` 能看到租户列表，验证「进入租户（新窗口）」按钮不可见或点击/直调 `POST /platform/tenant/handoff` 必须被后端拒绝（`code != 0`，仅平台超管可签发）；
     - 直调超管专属高危接口验证被拒。
- **验收断言**：`test` 全部可见操作 0 前端报错，越权尝试 100% 被后端拦截；Gate QA1-A 通过。

---

### QA1-04：租户业务面（`ameng` + `abai` + `asong`）全菜单全按钮点击与越权测试

- **执行步骤**：
  1. **租户管理员 `ameng`（`tenant_id = 8`）**：
     - 在 `?plane=tenant#/login` 登录，校验侧边栏菜单树：
       - **绝不得出现**「租户管理 / 套餐管理 / 模块中心 / 菜单权限 / 系统运维（含代码生成/AI 代码/定时任务/黑名单/服务监控）」；
     - 逐一点击 `ameng` 全部可见页面与页内按钮/Tab/弹窗（工作台、后台用户、部门管理、岗位管理、角色权限、配置管理全部 Tab、字典管理、通知公告、附件管理、地区编码、日志管理下所有可见子页、我的消息、个人设置）；
     - **重点高危核查项**（出现即登记为必修缺陷）：
       - 日志管理下是否仍有「服务日志 / 短信记录」菜单且点开报 404/403？
       - 配置管理各 Tab 在 `/tenant` 下是否报错？
       - 后台用户/部门/角色列表是否严格只含 `tenant_id = 8` 数据（不含 `admin`/`test` 等 `tenant_id = 0` 数据）？
       - 租户管理员尝试手敲或直调 `GET /tenant/tenant/list`、`GET /tenant/package/list`、`GET /tenant/addons/list`、`GET /platform/member/list` 是否全部被 403/404 拒绝？
       - `GET /tenant/tenant/info` 是否 200 OK 且返回租户 `8` 信息？
  2. **租户普通角色 `abai`（商家）与 `asong`（普通用户）**：
     - 分别在 `?plane=tenant#/login` 登录，逐一点击各自可见的全部菜单与页面按钮，确认 0 Console Error、0 PageError、无异常 403 报错、无越权可见按钮。
- **验收断言**：3 个租户角色全量点击均有记录，隔离与权限边界清晰；Gate QA1-A 通过。

---

### QA1-05：新窗口 Handoff 双模式（`super` / `readonly`）+ 多窗口防串号实测

- **执行步骤（使用同一浏览器上下文的多标签页真实模拟）**：
  1. **准备双窗口基态**：
     - Tab 1（平台）：`?plane=platform#/login` 登录 `admin`；
     - Tab 2（租户常态）：`?plane=tenant#/login` 登录 `ameng`；
     - 刷新 Tab 1 与 Tab 2，验证两个窗口各自独立在线、互不串号。
  2. **超管代理新窗口（`super`）**：
     - 在 Tab 1 进入「组织权限 → 租户管理」，点租户 `8` 的「进入租户（新窗口）」→ 选「租户超管模式」→ 点「打开新窗口」，捕获新弹出的 Tab 3（`?plane=tenant&handoff=1#/handoff?ticket=...`）；
     - 验证 Tab 3 自动完成票据兑换进入租户工作台，顶部显示红色横幅（操作者 `admin` + 租户名 +「租户超管」）；
     - **关键检验：对 Tab 3 执行页面刷新（F5 / `page.reload()`）**，验证红色代理横幅与代理状态依然保持，不丢失！
     - 验证 Tab 1 刷新仍为 `admin`（平台）、Tab 2 刷新仍为 `ameng`（未被单端踢下线！）；
     - 在 Tab 3 执行 1 次安全写操作（如编辑/还原一个 `zzqa_` 岗位或备注并立即清理），回到 Tab 1 访问日志确认该请求记录了 `X-Impersonated-By` / `X-Impersonator-Name` / `X-Impersonate-Mode = super`。
  3. **只读代理新窗口（`readonly`）**：
     - Tab 1 再次点「进入租户（新窗口）」→ 选「只读排查模式」→ 打开 Tab 4；
     - 验证 Tab 4 列表浏览、搜索、详情全部 200 OK、0 报错；
     - 验证在 Tab 4 触发一次写操作（如新增岗位提交）被精准拒绝并提示「只读排查模式禁止写入」；
     - 点击 Tab 4 红色横幅 **「退出并关闭窗口」**，验证 `POST /tenant/site/logout` 返回 200 OK（服务端注销成功）且本地 `sessionStorage` 清空，同时 Tab 1 和 Tab 2 仍保持正常登录态！
  4. **防重放与异常票据**：
     - 新开标签页重放已使用过的 `/handoff?ticket=...` 与缺失 ticket 的 `/handoff`，验证展示 Naive UI 错误页与「关闭窗口」按钮、0 Console Error、0 PageError。
- **验收断言**：A/B/C/D 四段场景 100% 实测记录，发现任何横幅丢失/串号/报错立即登记；Gate QA1-A 通过。

---

### QA1-06：缺陷集中修复、补齐自动化单测与全量点击复测清零

- **执行步骤**：
  1. 汇总 QA1-01～QA1-05 发现的全部缺陷，按「缺陷编号 / 现象 / 复现路径 / 根因 / 修复方案」列表；
  2. 对**每一项缺陷**严格按 TDD 修复（先补 Go 或前端单测复现，再写最小清晰修复）：
     - 若某页面菜单归属在双面模式下存在矛盾（如平台控制面出现 `generateDemo` 死链、或租户角色菜单里残留平台专属子页 `serveLog`/`smsLog` 等），从根源彻底修清（代码层或新增 `p23_*` 双端幂等迁移 + `hotgo-pg.sql` 同步，严禁改 `p1`～`p22`）；
     - 严禁通过隐藏错误日志、吞异常或加 `t.Skip` 掩盖问题！
  3. 修复完成后，**完整重跑 QA1-01～QA1-05 全部浏览器点击巡检**，确认全部角色×全部页面×全部按钮达到 **0 Console Error、0 PageError、0 意外 4xx/5xx/业务报错**。
- **验收断言**：Gate QA1-B 全绿。

---

### QA1-07：全量回归门禁总验收（Gate QA1-C）、清理与报告归档

- **执行步骤**：
  1. 清理所有本次测试创建的 `zzqa_` 临时数据及 `/tmp/firego-qa1/` 临时脚本（确认本地 `firego` 库中种子账号、租户、登录验证码配置均恢复原状）；
  2. 运行 **Gate QA1-C** 全部命令：
     - `bash scripts/check-arch.sh`（8/8 PASS，0 ERROR）
     - `bash scripts/test-tenant.sh --fresh`（断言数 **≥ 897**，0 FAIL）
     - `cd server && go build -o /dev/null .`
     - `cd web && pnpm build`
     - `cd web && pnpm exec esno tests/plane.test.ts`
     - `git diff --check`
  3. 核查红线：`go.mod`/`go.sum`/`web/package.json`/`pnpm-lock.yaml` 零变更；`p1`～`p22` 与 `server/resource/generate/default/**` 零变更；未执行 `git commit` 或 `git push`；
  4. 将完整测试汇总报告（覆盖页面数、按钮点击总数、发现与修复缺陷对照表、Gate QA1-C 结果）写入 `docs/framework-upgrade/evidence/qa1/2026-12-10_QA1-07.log`，更新本文件头部状态、§2 DoD、§6 进度表与 `docs/framework-upgrade/README.md` 为 `DONE`。
- **验收断言**：DoD-1～DoD-7 全部满足，Gate QA1-C 全绿。

---

## 5. 测试规范与安全自查清单

### 5.1 测试纪律（强制）

1. **禁止纸上谈兵**：必须使用真实浏览器逐页逐按钮点击，并在 evidence 中记录每个页面的真实 URL、点击按钮名称与监听到的错误数。
2. **禁止 `t.Skip` 与删断言**：所有新增回归单测不得 `t.Skip`，既有 897 条断言只增不减。
3. **禁止留脏数据与临时文件**：本地库 `zzqa_` 测试记录必须清理干净，仓库中不得残留截图、临时脚本或日志垃圾。

### 5.2 每任务必勾安全自查清单（写入每份 evidence 日志末尾）

- [ ] 未新增任何第三方 Go / npm 依赖（`go.mod`/`go.sum`/`package.json`/`pnpm-lock.yaml` 零变更）
- [ ] 未修改任何已发布迁移文件（`p1`～`p22` 零变更）与代码生成模板（`server/resource/generate/default/**` 零变更）
- [ ] 未破坏本地 `firego` 种子账号密码、角色权限与 `loginCaptchaSwitch` 配置，无 `zzqa_` 脏数据残留
- [ ] 真实浏览器点击巡检全量挂载 `console.error` / `pageerror` / 异常网络监听，无遗漏跳过
- [ ] 所有修复均附自动化单测并通过对应 Gate 门禁，无 `t.Skip`
- [ ] `bash scripts/check-arch.sh` 返回 8/8 0 ERROR

---

## 6. 执行进度表

| 任务 | 状态 | 完成日期 | 关键验证结果 | Evidence 日志 |
|---|---|---|---|---|
| QA1-01 | `DONE`（首轮实测，复测待 QA1-06） | 2026-12-10 | 六项隔离场景实测；发现 D01～D05，未宣称 0 Error；check-arch 8/8 | [2026-12-10_QA1-01.log](evidence/qa1/2026-12-10_QA1-01.log) |
| QA1-02 | `DONE`（首轮实测，复测待 QA1-06） | 2026-12-10 | admin 全四组页面/主要按钮巡检；新增 D06～D11；check-arch 8/8 | [2026-12-10_QA1-02.log](evidence/qa1/2026-12-10_QA1-02.log) |
| QA1-03 | `DONE`（首轮实测，复测待 QA1-06） | 2026-12-10 | test 18 可见页面与超管负向核验；发现 D12～D14，接口越权待修 | [2026-12-10_QA1-03.log](evidence/qa1/2026-12-10_QA1-03.log) |
| QA1-04 | `DONE`（首轮实测，复测待 QA1-06） | 2026-12-10 | 三租户角色登录/可见页/越权实测；D15～D17，业务菜单授权不足 | [2026-12-10_QA1-04.log](evidence/qa1/2026-12-10_QA1-04.log) |
| QA1-05 | `DONE`（首轮实测，写入对照待 QA1-06） | 2026-12-10 | 双模式/F5/三窗口/只读登出/真实票据防重放通过；写入审计待补 | [2026-12-10_QA1-05.log](evidence/qa1/2026-12-10_QA1-05.log) |
| QA1-06 | `DONE` | 2026-12-11 | 缺陷 TDD 修复与全角色点击复测清零；Handoff 写入审计完成 | [2026-12-10_QA1-06.log](evidence/qa1/2026-12-10_QA1-06.log) |
| QA1-07 | `DONE` | 2026-12-11 | Gate QA1-C 全绿：8/8、fresh 978/0、前后端构建与前端测试通过，临时数据清理 | [2026-12-10_QA1-07.log](evidence/qa1/2026-12-10_QA1-07.log) |
