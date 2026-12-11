# FireGo 租户面共享子功能与配置双面清理可执行 Goal（UPG-DP3）

- **Goal ID**：`FG-UPG-DP3-2026Q4`
- **前置基线**：`UPG-DP1` + `UPG-QA1` + 当前工作区 `UPG-DP2`（不要回退当前工作区已完成的 `UPG-DP2` 改动）
- **背景触发**：在租户业务面（包括平台超管 Handoff `super` 新窗口 `?plane=tenant&handoff=1#/system/config?type=1`）点击「系统配置 → 基本设置 → 保存更新」时，报错 `配置项[basicDomain]属于平台统一配置，不支持租户单独设置`。经全面审计 `/tenant` 全部共享页面与子功能，发现双面分离阶段在**子 Tab、表单字段、共享表写权限、联调测试接口**层面仍有 4 类遗留缺口（含 2 个高危安全漏洞：租户可读取平台支付/微信/云存储/短信/邮件密钥、租户可改删全平台共享省市区表）。
- **目标**：彻底清干净 `/tenant` 业务面所有“平台统一配置 / 平台专属子功能”残留，做到**后端强制鉴权防泄露 + 前端只展示租户真正可用且能保存的项**，让普通租户管理员（`ameng`）与 Handoff `super` 进入租户后每一个可见表单/按钮都能正常使用、零撞墙、零密钥泄露。
- **执行原则**：严格 TDD（先补失败测试 RED → 最小实现 GREEN → 真实回归验证）；**禁止 `git commit` / `git push`，禁止新增 Go/npm 依赖，禁止修改已存在迁移 `p1`～`p26`**。

---

## 1. 全量审计发现的 4 类子功能遗留问题

| # | 页面 / 模块 | 严重度 | 现状问题 | 目标态 |
|---|---|---|---|---|
| 1 | 系统配置 `/system/config`（`sys.Config` + `common.Ems/Sms`） | **高危安全 + 功能损坏** | ① 后端 `GetConfigByGroup` 未拦截租户读取 `smtp`/`sms`/`upload`/`pay`/`wechat`/`geo`/`login`/`cash` 分组，**平台私钥/AppSecret/SecretKey/SMTP 密码直接透出给租户浏览器**；② 前端租户面照样展示 9 个 Tab 和 `basicDomain`/`basicWsAddr`/`basicSystemOpen` 运维字段，保存基本设置必报 `配置项[basicDomain]属于平台统一配置`；③ `Ems.SendTest` / `Sms.SendTest` 未做平台身份守卫，租户可盗用平台通道发测试邮件/短信 | ① HTTP `/tenant/config/get` 仅放行含租户可覆盖键的分组（`basic`/`theme`），且只返回 `tenantconf.IsOverridable` 白名单键；纯平台分组强制拒绝（服务端内部 `GetBasic`/`GetLogin`/`GetSmtp`/`GetGeo`/`GetCash` 走内部读取，不影响发验证码/登录/提现）；② `Ems.SendTest`/`Sms.SendTest` 强制平台身份；③ 前端租户面仅显示「基本设置」Tab，隐藏平台运维字段，仅提交白名单展示字段，URL 强跳 `?type=4..11` 自动回落 `type=1` |
| 2 | 地区编码 `/apply/provinces`（`sys.Provinces`） | **高危越权写共享表** | `hg_sys_provinces` 是全局共享表（无 `tenant_id`），但 `Edit`/`Delete`/`Status` 无 `RequirePlatformIdentity` 守卫，且 `p24` 仍把 `apply_provinces` 管理权限授给了租户管理员 `ameng`，任意租户可篡改/删除全平台省市区数据 | ① `Provinces.Edit`/`Delete`/`Status` 强制 `RequirePlatformIdentity`；② **保留全部只读接口**（`Tree`/`Select`/`CityLabel`/`ChildrenList`/`View` 等）供租户表单省市区选择器使用；③ 将 `apply_provinces` 菜单与写权限纳入 `PlatformOnlyModules`（**不得封禁整个 `/provinces/` 前缀**以免误杀只读选择器），新增双端迁移 `p27` 收回租户角色管理权限 |
| 3 | 部门管理 `/org/dept` | **中（默认必报错）** | 后端禁止租户创建 `type='company'` 部门，但前端 `model.ts` 默认 `type = 'company'` 且 `edit.vue` 把 `company` 单选项暴露给了租户，新建部门不改类型直接报错 | 租户面过滤掉 `company` 部门类型选项，新建部门默认使用租户合法部门类型（如 `department`） |
| 4 | 字典管理 `/system/dict` | **中（只读/覆盖混淆）** | 后端已实现「平台默认（`tenant_id=0` 只读）+ 本租户覆盖（可改删）」，但前端未区分来源，租户点编辑/删除平台默认项直接弹后端报错 | 利用响应已有的 `tenantId` 字段，租户面对 `tenantId === 0` 项显示「平台默认」标识并禁用直接编辑/删除，提示通过「添加」创建本租户覆盖 |

---

## 2. 执行任务卡（DP3-01 ～ DP3-06）

每张任务卡完成后在 `docs/framework-upgrade/evidence/dp3/2026-12-11_<TASK-ID>.log` 留存命令输出、测试结果与检查项勾选（禁止 `SKIP` 与未勾选项）。

### DP3-01：后端系统配置 `/config/get` 防密钥泄露与测试通道平台守卫

- **改动范围**：
  - `server/internal/logic/sys/config.go`
  - `server/internal/controller/admin/sys/config.go`（如需区分后台配置读取与 `GetCash`）
  - `server/internal/controller/admin/common/ems.go`、`server/internal/controller/admin/common/sms.go`（或对应 service 层；遵守 `AGENTS.md` 薄控制器规范，鉴权守卫优先放在 logic/service 或最小合规入口）
  - `server/internal/library/tenantconf/tenantconf.go`（仅当需要新增只读辅助函数如 `IsTenantReadableGroup` / `FilterOverridableMap` 时做最小向后兼容扩展）
  - `server/internal/library/tenantconf/tenantconf_test.go`（或新建 `server/internal/logic/sys/config_dual_plane_test.go`）
- **实现要求**：
  1. **分离「内部服务读配置」与「后台配置页读配置」**：
     - 内部方法 `GetBasic`、`GetLogin`、`GetGeo`、`GetSmtp`、`GetWechat`、`GetPay`、`GetSms`、`GetUpload` 及 `admin/cash.go` / `config.GetCash` 等系统运行时能力读取**必须继续正常工作**（例如租户用户换绑邮箱触发 `SysEmsLog().Send` 调用 `GetSmtp`，登录页调用 `GetLogin` / `GetBasic`，绝不能因后台收口而破坏）。
     - 后台配置查询 `GetConfigByGroup`（或供 `controller/admin/sys/config.go` `GetConfig` 调用的入口）在检测到非平台身份（`contexts.GetUser(ctx) != nil && !contexts.IsCompanyDept(ctx)`）时：
       - 若请求的 `in.Group` 属于纯平台配置分组（如 `smtp`、`sms`、`login`、`cash`、`upload`、`geo`、`pay`、`wechat`，或该分组中不存在任何 `tenantconf.IsOverridable(k)` 键）：**直接返回错误**（`gerror.Newf("配置分组[%v]属于平台统一配置，不支持租户查看或修改", in.Group)`），绝不返回任何密钥或敏感字段；
       - 若请求的 `in.Group` 允许租户自定义（如 `basic`、`theme`）：仅保留 `tenantconf.IsOverridable(k)` 为 `true` 的键值（过滤掉 `basicDomain`、`basicWsAddr`、`basicSystemOpen` 等平台运维键）。
  2. **核查 `UpdateConfigByGroup`**：
     - 保持租户身份（含 Handoff `super` 目标租户身份，`DeptType=tenant, TenantId=T`）只允许写入 `tenantconf.IsOverridable(k)` 白名单键且仅落库到 `tenant_id = T`（绝不修改 `tenant_id = 0` 平台默认行）；
     - 平台身份（`DeptType=company, TenantId=0`）仍可完整读写全部分组与全部键。
  3. **收口联调测试接口**：
     - `Ems.SendTest`（发送测试邮件）与 `Sms.SendTest`（发送测试短信）增加 `hgorm.RequirePlatformIdentity(ctx, "配置联调测试")` 拦截；
     - **保留** `Ems.SendBindEms`、`Sms.SendBindSms` 给租户用户换绑自己邮箱/手机号正常使用。
- **TDD 必测用例**：
  1. 租户身份调 `GetConfigByGroup` 请求 `smtp`/`sms`/`upload`/`pay`/`wechat`/`geo`/`login`/`cash` → 全部被拒，**零密钥返回**；
  2. 租户身份调 `GetConfigByGroup(Group: "basic")` → 成功，且返回的 `List` **仅包含**白名单键（`basicName`/`basicLogo`/`basicCopyright`/`basicIcpCode`/`basicCloseText`），**绝不含** `basicDomain`/`basicWsAddr`/`basicSystemOpen`；
  3. 租户身份（含 Handoff `super`）提交 `basicName`/`basicLogo`/`basicCopyright`/`basicIcpCode`/`basicCloseText` 更新 → 成功落库 `tenant_id=T`，不污染 `tenant_id=0`；提交 `basicDomain` → 仍被拒绝；
  4. 平台身份（`admin`）读写 `basic`/`smtp`/`pay` 等全部分组 → 全部正常；
  5. 租户身份触发内部 `GetSmtp`/`GetLogin`/`GetBasic` → 正常（不破坏换绑发信与登录）；
  6. 租户身份调 `Ems.SendTest` / `Sms.SendTest` → 被拒；平台身份调用 → 通过鉴权校验。

---

### DP3-02：前端系统配置 `/system/config` 双面分流与 `BasicSetting.vue` 保存修复

- **改动范围**：
  - `web/src/views/system/config/system.vue`
  - `web/src/views/system/config/BasicSetting.vue`
  - 可抽取纯函数 helper（如 `web/src/views/system/config/planeConfig.ts`）便于单测覆盖
  - `web/tests/runtime-guards.test.ts`（或新建 `web/tests/plane-config.test.ts`）
- **实现要求**：
  1. `web/src/views/system/config/system.vue`：
     - 基于当前平面（`getCurrentPlane() === 'platform'`）计算可见 `visibleTabList`：
       - **平台面**：展示全部 9 个 Tab（基本设置、邮件设置、短信配置、登录注册、提现配置、云存储、地理位置、支付配置、微信配置）；
       - **租户面**（含 Handoff `super`/`readonly`）：**仅展示「基本设置」（`key: 1`）**；在页面给出简洁清晰的 `n-alert`（`type="info"`）说明「当前为租户工作区，仅支持自定义本租户的站点品牌展示；邮件、短信、支付、存储、登录等基础设施由平台统一配置」。
     - 当租户面 URL 携带非法或平台专属 `?type=4`～`11` 时，自动纠正回落到 `type = 1`（且不发起 `/tenant/config/get?group=smtp|pay|...` 请求！）。
  2. `web/src/views/system/config/BasicSetting.vue`：
     - 根据当前平面区分展示与提交：
       - **平台面**：保持原有全部字段（网站名称、Logo、域名、WebSocket 地址、网站开启访问、关闭提示、备案编号、版权所有）；同时清理 `formValue` 中数据库并不存在的 3 个历史死字段（`basicLoginCode`、`basicRegisterSwitch`、`basicCaptchaSwitch`，先核查 `hotgo-pg.sql` 确认 `hg_sys_config` 的 `basic` 分组确无这 3 个键，避免平台面误报“暂不支持从前台添加变量”）；
       - **租户面**：隐藏 `basicDomain`、`basicWsAddr`、`basicSystemOpen` 三个平台运维项；点击「保存更新」时，仅构造并提交租户可覆盖白名单字段（`basicName`、`basicLogo`、`basicCloseText`、`basicIcpCode`、`basicCopyright`）。
     - 遵守前端四条红线（禁用内联 `style`，使用 Naive UI 组件与 scoped CSS，异常不产生 unhandled rejection）。
- **TDD 必测用例**：
  1. 单元测试覆盖 `visibleTabList`：平台面 9 项，租户面仅 1 项（`key: 1`）；
  2. 单元测试覆盖 URL `?type=10`（支付配置）在租户面自动回落 `type=1`，平台面保持 `type=10`；
  3. 单元测试覆盖 `buildBasicConfigPayload(form, isPlatform)`：租户面 payload **绝不含** `basicDomain`/`basicWsAddr`/`basicSystemOpen` 及废弃键，只含 5 个白名单键；平台面含完整 `basic` 字段。

---

### DP3-03：地区编码 `/apply/provinces` 写操作平台独占 + 双端迁移 `p27`

- **改动范围**：
  - `server/internal/logic/sys/provinces.go`
  - `server/internal/consts/tenant.go`（`PlatformOnlyModules` 登记）
  - `server/internal/consts/tenant_platform_only_test.go`
  - `server/storage/data/migrate/p27_dp3_provinces_platform_only_pgsql.sql`
  - `server/storage/data/migrate/p27_dp3_provinces_platform_only_mysql.sql`
  - `server/storage/data/hotgo-pg.sql`（末尾同步追加 `p27` PG 片段）
  - 对应回归单测（`server/internal/logic/sys/provinces_guard_test.go` 或集成到现有安全回归测试）
- **实现要求**：
  1. **后端写守卫**：`sSysProvinces.Edit`、`Delete`、`Status` 首行强制调用 `hgorm.RequirePlatformIdentity(ctx, "地区编码管理")`；
  2. **保留只读能力给租户业务表单**：`Tree`、`Select`、`CityLabel`、`ChildrenList`、`UniqueId`、`View`、`MaxSort` 等只读接口**保持租户可访问**（例如编辑会员/收货地址时省市区联动选择器不受影响）；
  3. **`PlatformOnlyModules` 精确登记**：
     - 登记 `apply_provinces`（及写按钮 `provincesEdit`、`provincesDelete`）菜单名和精确写权限（`/provinces/edit`、`/provinces/delete`、`/provinces/status`），**注意不得登记泛前缀 `/provinces/`**，以免 `TenantAuth` 误杀 `/tenant/provinces/tree`、`/tenant/provinces/select`、`/tenant/provinces/cityLabel`！
     - 核查 `IsPlatformOnlyPermission("/provinces/tree")` 仍为 `false`（租户表单可用），而 `IsPlatformOnlyMenuName("apply_provinces")` 为 `true`（管理菜单只出现于平台面，不进入租户套餐与租户侧边栏）。
  4. **新增双端幂等迁移 `p27`**（PG + MySQL 成对，无 `\r`，并同步追加 `hotgo-pg.sql` 末尾）：
     - 从所有租户角色（`r.tenant_id > 0`）撤销 `apply_provinces` 及其子按钮（`provincesEdit`、`provincesDelete`）的菜单授权（`hg_admin_role_menu`），并确保平台端保持正常。
- **TDD 必测用例**：
  1. 租户身份调用 `Provinces.Edit` / `Delete` / `Status` → 全部被拒；
  2. 租户身份调用 `Provinces.Tree` / `Select` / `CityLabel` → 正常返回；
  3. 平台身份调用 `Provinces.Edit` / `Delete` / `Status`（事务回滚）→ 正常通过；
  4. 租户菜单树（`ameng`）不再包含 `apply_provinces` 管理菜单；`TenantAuth` 放行 `GET /tenant/provinces/tree`，拒绝 `POST /tenant/provinces/edit`。

---

### DP3-04：部门管理 `/org/dept` 与字典管理 `/system/dict` 租户面体验收口

- **改动范围**：
  - `web/src/views/org/dept/model.ts`、`web/src/views/org/dept/edit.vue`
  - `web/src/views/system/dict/index.vue`、`web/src/views/system/dict/list.vue`
  - 前端对应纯函数 helper 与单元测试
- **实现要求**：
  1. **部门管理 `/org/dept`**：
     - 在租户面（`getCurrentPlane() !== 'platform'`），部门类型单选组过滤掉 `value === 'company'` 选项；
     - 新建部门时，平台面默认 `type` 可保持 `'company'`（或现有默认），租户面默认 `'department'`（或过滤后的第一个合法租户部门类型），确保租户点「添加部门」填完名称即可一次提交成功，不再因默认 `company` 撞后端拒绝。
  2. **字典管理 `/system/dict`**：
     - 后端 `DictTypeTree` 与 `DictDataListModel` 已携带 `tenantId` 字段；
     - 在租户面：
       - 当选中左侧字典类型为 `tenantId === 0`（平台默认）时，顶部展示清晰标签/提示「平台默认字典（只读），如需自定义请点击“添加”创建本租户字典」，并禁用针对该平台默认类型的「编辑」「删除」按钮；
       - 在右侧字典数据列表 `list.vue` 中，对 `tenantId === 0` 的平台默认数据行显示「平台默认」标签，并隐藏/禁用该行的直接「编辑」「删除」操作（仅允许对本租户自有行编辑/删除，或点击新增创建本租户覆盖）。
     - 平台面行为完全不变（可正常编辑/删除 `tenantId === 0` 字典）。
- **TDD 必测用例**：
  1. 部门类型过滤与默认值 helper 单测：平台面包含 `company`，租户面排除 `company` 且默认类型为非 `company`；
  2. 字典可写判定 helper 单测：平台面 `tenantId === 0` 可编辑/删除；租户面 `tenantId === 0` 只读不可编辑/删除，`tenantId > 0` 可编辑/删除。

---

### DP3-05：租户面全共享页面逐页核查与真实端到端回归

- **逐页核查清单**（在 `docs/framework-upgrade/evidence/dp3/2026-12-11_DP3-05.log` 逐项给出核查结论与依据）：
  - `system/config`（`ameng` + Handoff `super` + Handoff `readonly`）：
    - 仅见「基本设置」Tab，无 `basicDomain`/`basicWsAddr`/`basicSystemOpen`；
    - 修改 `basicName`（加测试后缀）→ 点保存 → **成功** → 刷新仍生效 → 检查平台端 `admin` 的 `basicName` **未被污染** → 还原 `basicName`；
    - 强行访问 `?plane=tenant#/system/config?type=10` → 自动回落 `type=1`，Network 无 `/tenant/config/get?group=pay` 200 返回；
    - Handoff `readonly` 下保存仍被只读写守卫拦截。
  - `apply/provinces`：租户侧边栏无该管理页；表单省市区选择器（如个人中心/用户地址）接口 `/tenant/provinces/*` 正常返回。
  - `org/dept`：租户面新建部门表单无 `company` 选项，默认合法类型可成功创建（随后清理）。
  - `system/dict`：租户面平台默认项显示只读标识且禁用改删，不触发后端报错。
  - 逐一复查其余共享页面是否存在类似平台项泄露：`apply/attachment`、`apply/notice`、`org/user`、`org/role`、`org/post`、`log/log`、`log/login-log`、`home/account`；若发现同类的真实漏网项，按最小改动原则一并补单测修复并记录。
- **数据零残留**：确认开发库 `firego` 中租户配置、部门、字典等恢复原样，无测试脏数据。

---

### DP3-06：全量门禁复跑与证据归档

- **文档同步**：更新 [docs/framework-upgrade/README.md](README.md) 中 `UPG-DP3` 状态为 `DONE`。
- **必跑 5 道门禁（全部退出码 0，输出写入 `docs/framework-upgrade/evidence/dp3/2026-12-11_DP3-06.log`）**：
  1. `bash scripts/check-arch.sh`（**8/8 PASS，0 ERROR**）
  2. `PG_CONTAINER=yusponge-postgres PGUSER=yudao PGPASSWORD=Yudao@123456 bash scripts/test-tenant.sh --fresh`（**PASS ≥ 982，FAIL=0，SKIP=0**）
  3. `cd web && pnpm exec esno tests/plane.test.ts && pnpm exec esno tests/runtime-guards.test.ts`（及本 Goal 新增前端单测全绿）
  4. `cd web && pnpm build`（0 报错）
  5. `cd server && go build -o /dev/null .` 且 `git diff --check` 0 输出

---

## 3. 完成判据（Definition of Done）

- [ ] HTTP `/tenant/config/get` 彻底拦截平台密钥分组（`smtp`/`sms`/`upload`/`pay`/`wechat`/`geo`/`login`/`cash`），读取 `basic` 仅返回白名单展示键；服务端内部 `GetSmtp`/`GetLogin`/`GetBasic`/`GetGeo` 不受影响
- [ ] `Ems.SendTest` / `Sms.SendTest` 已加平台身份守卫，租户换绑 `SendBindEms`/`SendBindSms` 正常
- [ ] 前端 `/tenant/#/system/config` 仅显示「基本设置」且隐藏平台运维字段，`ameng` 与 Handoff `super` 保存「基本设置」100% 成功且不污染平台默认值
- [ ] `Provinces.Edit`/`Delete`/`Status` 已加 `RequirePlatformIdentity`，`p27` 双端迁移及 `hotgo-pg.sql` 已同步，租户管理菜单已移除且表单省市区只读选择器保持可用
- [ ] `/org/dept` 租户面过滤 `company` 选项且默认合法类型；`/system/dict` 租户面清晰标注平台默认只读并禁用直接改删
- [ ] 其余租户共享页面完成逐页核查与实测，无测试脏数据残留
- [ ] 5 道门禁全绿，`docs/framework-upgrade/evidence/dp3/2026-12-11_DP3-01.log` ～ `DP3-06.log` 留痕齐全，未执行 `git commit` / `git push`
