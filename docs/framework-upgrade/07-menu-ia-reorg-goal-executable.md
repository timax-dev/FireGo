# UPG-IA1 可执行 Goal：后台菜单信息架构收敛与「关于」安全清除

> Goal ID：`FG-UPG-IA1-2026Q4`
> 状态：`DONE`（IA1-01～IA1-05 合规执行链完成；Gate IA1-A～IA1-C 通过，证据见 `evidence/ia1/compliant/`）
> 制定日期：2026-12-10
> 适用代码：FireGo `v3.1.0+`（含 UPG-M1 + UPG-D1 + UPG-A1），分支 `main`
> 数据库口径：PostgreSQL 为验收库（必须通过 `scripts/test-tenant.sh --fresh` 独立验证库执行）；MySQL 迁移脚本同步维护
> 回归基线：`bash scripts/test-tenant.sh --fresh` 断言数 **≥ 864**，且 `bash scripts/check-arch.sh` 保持 0 ERROR

---

## 0. 一页结论

本 Goal 将 FireGo 后台散乱的 **9 个一级菜单**收敛为 **4 个语义高度纯粹的可见底座一级菜单**，同步完成 3 项安全与架构收口：① **彻底物理删除「关于 (`about`)」页面、菜单及前端依赖版本清单注入**（消除底层组件版本号暴露的 CVE 情报泄露风险）；② 将 **「生成演示 (`generateDemo`)」** 归入「系统运维」作为开发态子项（生产自动隐藏）；③ 将 **「资金管理 (`asset`)」** 提升为独立一级菜单并默认停用隐藏。共 **5 个任务、3 道门禁**：

| 任务 | 一句话目标 | 依赖 | 可独立验证 |
|---|---|---|---|
| IA1-01 | `menu.go` 生产隐藏改为按子菜单 `name` 精准过滤（支持「系统运维」下混挂运维项与开发项/`generateDemo`，生产自动隐藏开发项）+ 单测 | 无 | 是 |
| IA1-02 | 彻底删除 `web/src/views/about/` 并清理 `vite.config.ts` 中 `dependencies`/`devDependencies` 注入（防版本号泄露）+ `system/module/index.vue` 改按路由 `name: '/package'` 跳转 | 无 | 是 |
| IA1-03 | 编写双端幂等迁移 `p19_menu_ia_reorg_{pgsql,mysql}.sql` 并合并至 `hotgo-pg.sql`（重排为 4 组可见一级菜单、物理删除 `about`/`about_index`、`generateDemo` 入 `Monitors`、`asset` 升一级并默认停用、递归重算全树 `tree`/`level`、保留隐藏 `home` 路由） | IA1-01 | 是 |
| IA1-04 | 同步菜单可见性回归测试（更新 `ai_code_test.go`、`package_module_sync_test.go` 新父级预期 + 新增 `IA01`～`IA08` 覆盖 4 组顶层菜单、`about` 彻底清除、`generateDemo` 开发/生产双态、`asset` 一级隐藏、`home` 不断链） | IA1-01, IA1-03 | 是 |
| IA1-05 | 跑通全量 Gate IA1-C 门禁（`check-arch.sh` + `test-tenant.sh --fresh` ≥ 864 + `go build` + `pnpm build`）、更新文档索引并归档 evidence | IA1-01～IA1-04 | 是 |

**执行铁律：一次只推进一个任务；先写测试再实现；严禁修改已发布迁移 `p1`～`p18`（只新增 `p19_*`）；除明确安全清除的 `about`/`about_index` 外，其余历史菜单停用一律 `status = 2` 不 `DELETE`；严禁破坏隐藏路由 `home`（个人中心 / 我的消息）；严禁 `t.Skip` 掩盖失败或连开发库写数据。**

---

## 1. 目标菜单信息架构全景

### 1.1 默认可见的 4 个底座顶级目录（`pid = 0, status = 1`）

| 序号 | 顶级菜单 | 复用原菜单节点（`name` / `id`） | `sort` | 子菜单清单（按 `sort` 升序） | 租户可见性 |
|---|---|---|---|---|---|
| 1 | **工作台** | `Dashboard`（2047，保持不变） | 10 | 控制台（保持不变） | 平台 + 租户 |
| 2 | **组织权限** | `Org`（2061，标题改为 `组织权限`） | 20 | **平台治理区**：`租户管理(system_tenant)`、`套餐管理(/package)`、`模块中心(system_module)`<br>**组织与 RBAC 区**：`后台用户(user)`、`部门管理(org_dept)`、`岗位管理(org_post)`、`角色权限(permission_role)`、`菜单权限(permission_menu)` | 租户自动只见：后台用户、部门管理、岗位管理、角色权限（4 项）；平台专属 4 项由 `PlatformOnlyModules` 自动隔离 |
| 3 | **系统设置** | `System`（2068，保持名称） | 30 | `配置管理(system_config)`、`字典管理(system_dict)`、`通知公告(apply_notice)`、`附件管理(apply_attachment)`、`地区编码(apply_provinces)`、`日志管理(Logs, 2074)` + **隐藏节点** `个人中心(home, 2219, hidden=1)` | 平台 + 租户（租户可按授权访问站点配置、字典、公告、附件、本租户日志及我的消息） |
| 4 | **系统运维** | `Monitors`（2090，标题改为 `系统运维`） | 40 | **生产 + 开发可见**：`在线用户(monitor_online)`、`服务监控(monitor_serve_monitor)`、`在线服务(monitor_netconn)`、`定时任务(system_cron)`、`黑名单(system_blacklist)`<br>**仅开发态可见（生产自动隐藏）**：`代码生成(develop_code)`、`生成配置(develop_code_deploy, hidden=1)`、`AI 代码(develop_ai_code)`、`API文档(apidocs)`、`生成演示(generateDemo)` | 平台运维与开发专属 |

### 1.2 特殊处置的 3 类菜单

| 菜单 `name` | 处置方式 | 具体语义 |
|---|---|---|
| `about`（2102）、`about_index`（2103） | **安全物理清除** | 删除前端 `web/src/views/about/`、清理 `vite.config.ts` 中 `dependencies`/`devDependencies` 注入、`p19` 清理关联角色/套餐引用并删除 `hg_admin_menu` 中该两行，消除底层依赖版本号暴露风险 |
| `asset`（资金管理，2237） | **升级为一级菜单，默认停用隐藏** | `pid = 0, component = 'LAYOUT', path = '/asset', redirect = '/asset/creditsLogIndex', sort = 90, status = 2`（不显示在侧边栏，但独立成一级菜单、不挂在已停用的 `Applys` 下，其子页面 `asset_recharge`/`creditsLogIndex`/`asset_cash` 由递归 CTE 重算 `tree`/`level`，未来按需启用即立即可用） |
| `Permission`（2065）、`Applys`（2093）、`Develops`（2097）、`doc`（2120） | **停用隐藏（`status = 2`）** | 有效子项已全部迁入上述 4 个保留顶级目录；旧目录仅设 `status = 2`，不 `DELETE` |

> **关键防坑设计**：
> 1. `个人中心 (home, id=2219, hidden=1)` 及其子页面 `我的消息 (home_message, id=2220)` 原挂在 `Applys (2093)` 下；停用 `Applys` 时**必须先把 `2219` 迁移到 `System (2068)` 下（保持 `hidden=1, status=1`）**，否则顶部导航铃铛图标进入「我的消息」会 404！
> 2. `日志管理 (Logs, id=2074)` 原 `redirect='/apply/log/log'`，迁入 `System (2068)` 后必须同步修正 `redirect='/system/log/log'`。
> 3. **全表递归重算 `tree` 和 `level`**（含 `Org`/`System`/`Monitors` 与 `asset` 及其全部 2～5 级子页面与按钮），确保树检索与菜单层级 100% 一致无断链。

---

## 2. Definition of Done

全部勾选方可标记本 Goal `DONE`：

- [x] **DoD-1**：IA1-01～IA1-05 状态均为 `DONE`，每项均有合规执行链 evidence 存于 `docs/framework-upgrade/evidence/ia1/compliant/`（含 §5.2 安全清单勾选）。
- [x] **DoD-2**：`server/internal/logic/admin/menu.go` 生产过滤改为按开发子项 `name` 精准隐藏，并有单测验证 `isProduct=false`（`Monitors` 下可见运维项 + `develop_code`/`develop_ai_code`/`apidocs`/`generateDemo`）与 `isProduct=true`（`Monitors` 下保留运维项，开发子项全部隐藏）。
- [x] **DoD-3**：`web/src/views/about/` 已物理删除；`web/vite.config.ts` 中 `__APP_INFO__` 不再注入 `dependencies`/`devDependencies`（构建产物 `web/dist` 中不再打包完整依赖版本号清单）；`web/src/views/system/module/index.vue` 已改用 `router.push({ name: '/package' })`。
- [x] **DoD-4**：`p19_menu_ia_reorg_{pgsql,mysql}.sql` 双端幂等可重复执行，已合并入 `hotgo-pg.sql`，且 `p1`～`p18` **零修改**。
- [x] **DoD-5**：实测动态菜单（`AdminMenu.GetMenuList`）与库表验证：
  - 平台超管（非生产）可见顶层一级菜单恰好为 `Dashboard`、`Org`（组织权限）、`System`（系统设置）、`Monitors`（系统运维）共 **4 个**；
  - `hg_admin_menu` 中 `about` 与 `about_index` 行数为 **0**（已彻底删除，关联表无残留）；
  - `Monitors` 下可见运维项 + `develop_code`/`develop_ai_code`/`apidocs`/`generateDemo`（非生产）；
  - `asset` 为一级菜单（`pid = 0, level = 1, tree = '', status = 2`），不在可见顶层列表中，但其子节点 `tree` 指向 `asset` 无断链；
  - `System` 下保留隐藏节点 `home`（含 `home_message`）且 `Logs.Redirect == "/system/log/log"`；
  - `Permission`/`Applys`/`Develops`/`doc`/`addons`/`develop_addons` 均不再出现；全表无 `tree`/`level` 断链。
- [x] **DoD-6**：`bash scripts/check-arch.sh` 返回 0 ERROR；`bash scripts/test-tenant.sh --fresh` 断言数 **≥ 864** 且 0 FAIL；`cd server && go build -o /dev/null .` 与 `cd web && pnpm build` 全绿。
- [x] **DoD-7**：本文件 §6 进度表与 `docs/framework-upgrade/README.md` 同步更新为 `DONE`。

---

## 3. 执行协议（适配 ZCode `/goal` 无人值守执行）

### 3.1 单任务循环（不得跳步）

```text
1. 完整阅读本任务「前置阅读」列出的全部文件
2. 先编写测试（TDD：验证未实现前的失败原因准确）
3. 编写最小清晰实现
4. 运行本任务「验收断言」与对应 Gate 门禁命令
5. 逐项核对 §5.2 安全自查清单
6. 将输出落盘至 docs/framework-upgrade/evidence/ia1/<YYYY-MM-DD>_<task-id>.log
7. 更新本文件 §6 进度表后再进入下一任务
```

### 3.2 门禁点（Gate Checkpoints）

| 门禁 | 触发时机 | 必跑命令 |
|---|---|---|
| **Gate IA1-A** | IA1-02 完成 | `cd server && go test ./internal/logic/admin/... -count=1 -v && cd ../web && pnpm build` |
| **Gate IA1-B** | IA1-04 完成 | `bash scripts/test-tenant.sh --fresh`（断言 ≥ 864，0 FAIL） |
| **Gate IA1-C** | IA1-05 完成 | `bash scripts/check-arch.sh` + `bash scripts/test-tenant.sh --fresh`（断言 ≥ 864）+ `cd server && go build -o /dev/null .` + `cd web && pnpm build` |

### 3.3 停止条件（触发即停并上报）

- 需要修改 `p1`～`p18` 任何已发布迁移文件；
- `scripts/test-tenant.sh --fresh` 断言数低于 864 或破坏租户隔离/套餐授权/开通裁剪逻辑；
- 发现 `web/src/` 中有未预料文件强依赖 `views/about` 或 `__APP_INFO__.pkg.dependencies` 导致前端无法构建；
- 需要新增任何第三方 Go / npm 依赖。

---

## 4. 任务卡（IA1-01 ～ IA1-05）

---

### IA1-01 生产态开发子菜单精准隐藏（`menu.go`）

**目标**：让「系统运维」既能在开发环境挂载代码生成 / AI 代码 / API文档 / 生成演示，又能在生产环境自动隐藏这些开发子项而不误伤运维监控。

**前置阅读**：
- `server/internal/logic/admin/menu.go:221-276`（`GetMenuList` 中 `gmode.IsProduct()` 过滤段）
- `server/internal/model/input/adminin/menu.go`（`MenuRouteSummary` 定义）

**具体改动**：
1. 在 `server/internal/logic/admin/menu.go` 中抽取纯函数：
   ```go
   // productHiddenMenuNames 生产环境自动隐藏的开发/示例菜单标识（按子项 name 精准隐藏，
   // 使运维监控与开发工具合并在「系统运维」下时，生产仍保留运维能力且自动收起开发工具）。
   var productHiddenMenuNames = []string{
       "Develops",
       "doc",
       "develop_code",
       "develop_code_deploy",
       "develop_ai_code",
       "apidocs",
       "generateDemo",
   }

   func filterProductMenus(allMenus []*adminin.MenuRouteSummary, isProduct bool) []*adminin.MenuRouteSummary
   ```
2. `GetMenuList` 第 253-262 行改为调用 `allMenus = filterProductMenus(allMenus, gmode.IsProduct())`。

**验收断言**：
- 纯函数单测 `TestFilterProductMenus`：
  - `isProduct = false`：保留 `Monitors` 及其全部运维子项与开发子项（`develop_code`/`develop_ai_code`/`apidocs`/`generateDemo`）；
  - `isProduct = true`：保留 `Monitors` 与全部运维子项（`monitor_online`/`system_cron`/`system_blacklist`），精准移除 `develop_code`/`develop_code_deploy`/`develop_ai_code`/`apidocs`/`generateDemo`/`Develops`/`doc`。

**测试文件**：新增 `server/internal/logic/admin/menu_product_filter_test.go`（纯函数，无 DB）

**证据**：`docs/framework-upgrade/evidence/ia1/<date>_IA1-01.log`

**回滚**：还原 `menu.go` 并删除 `menu_product_filter_test.go`。

---

### IA1-02 安全清除「关于」页面与依赖版本暴露 + 解耦前端路由跳转

**目标**：物理移除暴露前端底层组件版本号的 `views/about` 页面与 `vite.config.ts` 依赖清单注入，并修复 `system/module/index.vue` 的硬编码跳转路径。

**前置阅读**：
- `web/src/views/about/`（全部文件）
- `web/vite.config.ts:1-50`（`__APP_INFO__` 注入 `dependencies`/`devDependencies`）
- `web/src/views/system/module/index.vue:70-77`（`onPackage`）

**具体改动**：
1. **彻底移除「关于」前端页面**：删除整个 `web/src/views/about/` 目录。
2. **清除打包产物中的依赖版本号泄露**：修改 `web/vite.config.ts` 中 `__APP_INFO__`，移除 `dependencies` 与 `devDependencies`（仅保留最小必要元信息 `pkg: { name, version }` 与 `lastBuildTime`，避免任意访客从前端 JS 静态包直接枚举全部底层依赖及漏洞版本号）。
3. **解除硬编码菜单路径**：将 `web/src/views/system/module/index.vue` 第 74 行的 `router.push({ path: '/system/package' })` 改为 `router.push({ name: '/package' })`。
4. 全仓检查 `web/src/` 无任何对 `views/about`、`/about` 或 `__APP_INFO__.pkg.dependencies` 的残留引用。

**验收断言**：
- `test ! -d web/src/views/about` 成立；
- `grep -rn "devDependencies\|views/about\|path: '/system/package'" web/src/ web/vite.config.ts` 返回空；
- `cd web && pnpm build` 零错误通过；
- **Gate IA1-A** 通过。

**证据**：`docs/framework-upgrade/evidence/ia1/<date>_IA1-02.log`

**回滚**：还原 `web/src/views/about/`、`web/vite.config.ts` 与 `web/src/views/system/module/index.vue`。

---

### IA1-03 菜单重排与「关于」清除双端幂等迁移（`p19`）与种子同步

**目标**：以幂等双端 SQL 将后台菜单重排为 4 组可见一级菜单，物理删除 `about`/`about_index`，将 `generateDemo` 归入 `Monitors`，将 `asset` 升为默认隐藏的一级菜单，并递归重算全表 `tree`/`level`。

**前置阅读**：
- `server/storage/data/hotgo-pg.sql`（确认菜单 `2047`/`2061`/`2065`/`2068`/`2074`/`2090`/`2093`/`2097`/`2102`/`2103`/`2120`/`2219`/`2237`/`2366` 的原始 `id`、`name`、`tree`、`level`）
- `server/storage/data/migrate/p17_module_center_menu_{pgsql,mysql}.sql` & `p18_ai_code_menu_{pgsql,mysql}.sql`

**具体改动**：
1. 新增幂等迁移脚本 `server/storage/data/migrate/p19_menu_ia_reorg_pgsql.sql` 与配套 `p19_menu_ia_reorg_mysql.sql`：
   - **Step A：安全物理删除「关于」菜单及其关联授权（幂等）**：
     - 先删除 `hg_admin_role_menu` 与 `hg_sys_package_menu` 中 `menu_id IN (SELECT id FROM hg_admin_menu WHERE name IN ('about', 'about_index'))`；
     - 再删除 `hg_admin_menu` 中 `name IN ('about', 'about_index')`。
   - **Step B：更新 4 个保留可见顶级目录的标题与排序**（按 `name` 定位）：
     - `Dashboard`：`sort = 10`, `status = 1`
     - `Org`：`title = '组织权限'`, `sort = 20`, `status = 1`
     - `System`：`title = '系统设置'`, `sort = 30`, `status = 1`
     - `Monitors`：`title = '系统运维'`, `sort = 40`, `redirect = '/monitor/online'`, `status = 1`
   - **Step C：「资金管理 (`asset`)」升级为一级菜单并默认停用隐藏**：
     - `UPDATE hg_admin_menu SET pid = 0, level = 1, tree = '', component = 'LAYOUT', path = '/asset', redirect = '/asset/creditsLogIndex', icon = 'WalletOutlined', sort = 90, status = 2, updated_at = now() WHERE name = 'asset'`（icon 若原非空可保留或补齐）。
   - **Step D：迁移各二级菜单的 `pid`、`sort`（以及 `Logs` 的 `redirect`）**：
     - 迁入 `Org`（组织权限）：`system_tenant`(10)、`/package`(20)、`system_module`(30)、`user`(40)、`org_dept`(50)、`org_post`(60)、`permission_role`(70)、`permission_menu`(80)
     - 迁入 `System`（系统设置）：`system_config`(10)、`system_dict`(20)、`apply_notice`(30)、`apply_attachment`(40)、`apply_provinces`(50)、`Logs`(60, `redirect = '/system/log/log'`)、`home`(个人中心，保持 `hidden = 1, status = 1`, sort 999)
     - 迁入 `Monitors`（系统运维）：`monitor_online`(10)、`monitor_serve_monitor`(20)、`monitor_netconn`(30)、`system_cron`(40)、`system_blacklist`(50)、`develop_code`(60)、`develop_code_deploy`(65, `hidden = 1`)、`develop_ai_code`(70)、`apidocs`(80)、`generateDemo`(90, `status = 1`)
   - **Step E：递归 CTE 重算整张 `hg_admin_menu` 表的 `level` 与 `tree`**（PG 与 MySQL 8 双端 `WITH RECURSIVE`，根为 `level = 1, tree = ''`，子节点 `level = p.level + 1, tree = p.tree || 'tr_' || p.id || ' '`），一次性修复所有 2～5 级子页面与按钮（包括 `generateDemo` 下 `curdDemo`/`testCategory` 及 `asset` 下子页面的 `tree`/`level`）。
   - **Step F：停用旧空壳顶级目录（只设 `status = 2`，不 `DELETE`）**：
     - `WHERE name IN ('Permission', 'Applys', 'Develops', 'doc')`
   - **Step G：幂等确保平台 `super` 角色（`key='super' AND tenant_id=0`）对 4 个保留顶级目录均有关联记录**。
2. 将 `p19_menu_ia_reorg_pgsql.sql` 按同格式合并入 `server/storage/data/hotgo-pg.sql` 末尾。
3. **严禁修改 `p1`～`p18` 任何已发布迁移脚本**。

**验收断言**：
- PostgreSQL 验证库连续执行 `p19_menu_ia_reorg_pgsql.sql` 两次零报错且结果完全一致；
- MySQL 脚本语法合规且 `ARCH-07`（双端成对）通过。

**证据**：`docs/framework-upgrade/evidence/ia1/<date>_IA1-03.log`

**回滚**：删除 `p19_*` 并还原 `hotgo-pg.sql` 末尾增量段。

---

### IA1-04 同步菜单回归测试与安全/多租户验收用例

**目标**：更新依赖旧父目录的 2 处既有断言，并新增 `IA01`～`IA08` 完整验证用例。

**前置阅读**：
- `server/internal/logic/sys/package_module_sync_test.go:214-275`（`TestModuleCenterMenuVisibility`）
- `server/internal/logic/sys/ai_code_test.go:235-255`（`AIC09`）
- `server/internal/consts/tenant.go`（核查 `PlatformOnlyModules` 登记完整性）

**具体改动**：
1. 更新 `server/internal/logic/sys/package_module_sync_test.go`：`system_module` 断言挂载在 `Org`（组织权限）下。
2. 更新 `server/internal/logic/sys/ai_code_test.go`（`AIC09`）：非生产模式下断言 `Monitors`（系统运维）下同时可见 `develop_code` 与 `develop_ai_code`，顶层无 `Develops`。
3. 新增 `server/internal/logic/sys/menu_ia_reorg_test.go`（`requireVerifyDB` 守卫）：
   - **IA01 顶层菜单收敛**：平台超管调用 `AdminMenu.GetMenuList`，顶层可见一级菜单恰好为 `Dashboard`、`Org`（组织权限）、`System`（系统设置）、`Monitors`（系统运维）共 **4 个**；
   - **IA02 「关于」安全清除**：查库确认 `hg_admin_menu` 中 `name IN ('about', 'about_index')` 为 0 行，关联表无残留；
   - **IA03 旧空壳菜单全部隐藏**：顶层及子树中不出现 `Permission`/`Applys`/`Develops`/`doc`/`addons`/`develop_addons`；
   - **IA04 「资金管理」一级默认隐藏**：查库确认 `asset` 满足 `pid = 0, level = 1, tree = '', component = 'LAYOUT', status = 2`，不出现在可见动态路由中，且其子页面的 `tree` 含 `tr_<asset.id>` 无断链；
   - **IA05 各组核心子菜单与隐藏路由齐全**：
     - `Org` 下含 `system_tenant`、`/package`、`system_module`、`user`、`org_dept`、`org_post`、`permission_role`、`permission_menu`；
     - `System` 下含 `system_config`、`system_dict`、`apply_notice`、`apply_attachment`、`apply_provinces`、`Logs`（`Redirect == "/system/log/log"`）以及隐藏节点 `home`（含 `home_message`）；
     - `Monitors` 下含 `monitor_online`、`monitor_serve_monitor`、`monitor_netconn`、`system_cron`、`system_blacklist`、`develop_code`、`develop_ai_code`、`apidocs`、`generateDemo`（非生产）；
   - **IA06 全表 `tree`/`level` 零断链**：任意 `pid > 0` 行的 `tree` 必须包含 `'tr_' || pid`；
   - **IA07 多租户隔离不退化**：`resolveOpenMenuIds` 与 `Package.UpdateMenuIds` 仍拒绝全部平台专属菜单；
   - **IA08 `p19` 二次执行幂等**（事务回滚验证）。
4. 运行 **Gate IA1-B**：`bash scripts/test-tenant.sh --fresh` 全绿且断言数 ≥ 864。

**证据**：`docs/framework-upgrade/evidence/ia1/<date>_IA1-04.log`

**回滚**：还原测试文件改动。

---

### IA1-05 全量门禁验收与文档收口

**目标**：执行最终全量门禁并同步升级文档索引。

**具体改动**：
1. 在 `docs/framework-upgrade/README.md` 与 `01-module-center-design.md`/`05-ai-native-foundation-design.md` 备注说明菜单已由 `UPG-IA1` 收敛为 4 组一级菜单（模块中心归入「组织权限」，代码生成/AI 代码/生成演示归入「系统运维」，「关于」已安全清除，「资金管理」为默认隐藏的一级菜单）；
2. 运行 **Gate IA1-C** 全量门禁：
   - `bash scripts/check-arch.sh`（0 ERROR）
   - `bash scripts/test-tenant.sh --fresh`（断言数 **≥ 864**，0 FAIL）
   - `cd server && go build -o /dev/null .`
   - `cd web && pnpm build`
3. 更新本文件 §2 DoD、§6 进度表与 `docs/framework-upgrade/README.md` 状态为 `DONE`。

**证据**：`docs/framework-upgrade/evidence/ia1/<date>_IA1-05.log`

---

## 5. 安全与测试红线（强制）

### 5.1 硬约束
- **严禁连接开发库 `firego` 写数据**：写库测试必须带 `verify/test` 库名守卫，仅通过 `bash scripts/test-tenant.sh --fresh` 执行；
- **严禁修改 `p1`～`p18` 已发布迁移**；
- **只允许物理删除明确安全清除的 `about`/`about_index`**，其余旧菜单（`Permission`/`Applys`/`Develops`/`doc`/`asset`）一律 `status = 2` 不 `DELETE`；
- **严禁遗漏 `home`（个人中心 / 我的消息）隐藏路由**；
- **严禁在前端产物中重新暴露 `dependencies`/`devDependencies` 版本号清单**；
- **严禁 `t.Skip`、注释断言或新增第三方依赖**。

### 5.2 逐任务安全自查清单（写入 evidence）
- [ ] 未连接开发库执行写测试（仅通过 `--fresh` 独立验证库）
- [ ] `p1`～`p18` 已发布迁移零修改
- [ ] `web/src/views/about/` 已物理删除，`vite.config.ts` 不再注入 `dependencies`/`devDependencies`，`hg_admin_menu` 中 `about`/`about_index` 行数为 0
- [ ] `asset` 为独立一级菜单且 `status = 2` 默认隐藏，`generateDemo` 归入 `Monitors` 且生产自动隐藏
- [ ] 隐藏路由 `home`（个人中心 / 我的消息）完好挂载于 `System` 下
- [ ] 全表迁移菜单及其按钮子节点的 `tree`/`level` 零断链
- [ ] `check-arch.sh` 0 ERROR、`test-tenant.sh --fresh` 断言数 ≥ 864、`go build` / `pnpm build` 全绿

---

## 6. 进度跟踪

> 执行时逐项更新；标 `DONE` 必须附带 evidence 路径。

| 任务 | 状态 | 验收断言与门禁 | 安全清单 | 证据 |
|---|---|---|---|---|
| IA1-01 | DONE | 合规链基线：`TestFilterProductMenus` dev/prod 双态 PASS，无数据库连接 | §5.2 全项通过 | [2026-12-10_IA1-01.log](evidence/ia1/compliant/2026-12-10_IA1-01.log) |
| IA1-02 | DONE | 合规执行链 Gate IA1-A PASS；后端仅 `hotgo_ci_verify`，前端构建全绿 | §5.2 全项通过 | [2026-12-10_IA1-02.log](evidence/ia1/compliant/2026-12-10_IA1-02.log) |
| IA1-03 | DONE | 合规链：PG `--fresh` 验证库/MySQL 8 新容器各连续执行 `p19` 两次且快照一致；ARCH-07 PASS | §5.2 全项通过 | [2026-12-10_IA1-03.log](evidence/ia1/compliant/2026-12-10_IA1-03.log) |
| IA1-04 | DONE | 合规链 Gate IA1-B PASS=877 / FAIL=0；IA01～IA08、AIC09、MC05 全绿 | §5.2 全项通过 | [2026-12-10_IA1-04.log](evidence/ia1/compliant/2026-12-10_IA1-04.log) |
| IA1-05 | DONE | 合规链 Gate IA1-C：0 ERROR、PASS=877 / FAIL=0、`go build` / `pnpm build` 全绿；文档收口完成 | §5.2 全项通过 | [2026-12-10_IA1-05.log](evidence/ia1/compliant/2026-12-10_IA1-05.log) |

---

## 7. 执行入口（供 ZCode `/goal` 直接启动）

请按 **IA1-01 → IA1-02 → IA1-03 → IA1-04 → IA1-05** 顺序一次性连续执行：
- 每个任务严格执行 §3.1 单任务循环并落盘 evidence 至 `docs/framework-upgrade/evidence/ia1/`；
- 每个门禁点（Gate IA1-A ～ Gate IA1-C）必须真实运行并通过后才可进入下一任务；
- 若触发 §3.3 停止条件，立即停止并按「任务 ID / 现象 / 复现命令 / 影响范围 / 建议选项 / 证据路径」格式上报，不得私自降级目标或跳过验收。
