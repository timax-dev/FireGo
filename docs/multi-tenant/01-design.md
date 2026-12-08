# 多租户设计规范

> 文档编号：`MT-01`  
> 状态：当前实现基线 + 待加固项（2026-12-07 复审）
> 适用版本：HotGo v2.0（GoFrame v2 + Vue3 + Naive UI）  
> 关联文档：[文档索引](README.md) · [安装与部署](02-deployment.md) · [运维手册](03-operations.md)

---

## 1. 定位与适用范围

本文是多租户能力的**唯一设计口径**，统一定义：

- 平台/租户身份如何建立、如何在请求链路中传播；
- 后端读写隔离、配置覆盖、权限、日志、缓存、迁移的必须遵循的规范；
- 前端登录入口、状态层、请求层、路由菜单、租户管理页、租户配置的交互规范；
- 哪些做法是红线，哪些场景必须 fail-closed。

一期采用**方案 A：共享库 + `tenant_id` 行级隔离**。方案 B（每租户 Schema/分表）与方案 C（每租户独立库）不在本期范围，仅保留后续升级所需的字段与抽象。

### 1.1 核心术语

| 术语 | 含义 |
|---|---|
| 平台 | 运营方，`tenant_id = 0`；平台用户仅在明确授权的作用域内跨租户管理 |
| 租户 | 客户组织，`tenant_id > 0`；数据默认只能看到本租户 |
| 真实身份 | 登录者数据库中的租户归属，平台恒为 0 |
| 读视图 | 平台超管代管某租户时，读取范围临时收敛到目标租户 |
| 代管 | 平台超管显式切换读视图到某租户，真实身份不变，操作被审计 |
| 平台表 | 经登记由平台统一维护的表；可以无 `tenant_id`，也可以只保存 `tenant_id = 0` 的行 |
| 租户表 | 含 `tenant_id`，按行隔离（成员、部门、订单、日志、附件等） |
| 覆盖表 | `tenant_id = 0` 为平台默认，租户可新增自己的覆盖行（配置、字典） |

### 1.2 三条不可动摇的原则

1. **后端是隔离的唯一权威**。前端传什么租户参数都不作为隔离依据；租户归属一律由后端从数据库解析。
2. **默认隔离，例外显式放行**。`handler.Model` 默认挂载租户过滤；需要跨租户的查询必须显式 `SkipFilterTenant` 并说明理由。
3. **异常即拒绝（fail-closed）**。表字段元数据失败、非平台身份缺少租户 ID、代管校验失败、审计命中阻断配置，均拒绝请求，不回退为“放行全部”。无身份系统调用、平台跨租户和共享表例外必须使用显式作用域或白名单；当前代码仍存在隐式放行，见 §3.4、§3.5 与 §7，不能将目标口径当作已落地能力。

### 1.3 文档状态口径

- **当前实现**：代码中已经存在的行为，即使该行为被认定为风险，也如实描述。
- **实施要求**：为保证隔离正确性必须完成的改造；在完成代码、迁移和回归前均为“待实施”。
- **目标架构 C**：全局账号与租户成员关系拆分，单独见 MT-04，不与当前账号模型混写。

---

## 2. 总体架构

### 2.1 请求与数据链路

```text
后台 HTTP 请求
  -> AdminAuth
       -> IsExceptLogin? 否：DeliverUserContext
            -> BindUserContext
                 -> 读取 member / role / dept
                 -> resolveTenant（校验租户存在、启用、未到期）
                 -> 写入 Identity{ TenantId, TenantCode, ... }
       -> applyViewTenant（仅平台超管携带 X-Tenant-Id 时）
            -> ApplyViewTenant（平台 + 超管 + 目标租户有效）
            -> 写入 Identity.ViewTenantId
       -> casbin Verify（路径权限，主体含租户维度）
  -> Controller -> Service -> Logic
       -> handler.Model(ctx)（统一 ORM 入口）
            -> FilterTenant：按真实身份/代管视图过滤
            -> AuditTenantSelect：缺租户条件时告警或阻断
            -> SaveTenant：写入时按上下文维护归属
  -> DAO / DB
```

登录链路是唯一例外：登录时还没有请求身份，`resolveTenant` 直接查库建立身份，再签发 Token。

### 2.2 数据模型

```text
hg_sys_tenant（租户主数据，平台表）
  id / name / code / status / expire_at / package_id / domain / config / remark
  deleted_at（软删除）

hg_admin_dept
  tenant_id：平台部门为 0；租户根部门及其子部门为租户 ID

hg_admin_member
  tenant_id：平台用户为 0；租户用户为租户 ID

业务表
  tenant_id NOT NULL DEFAULT 0
  需要商户/用户级数据权限时保留 merchant_id / user_id
```

> 以上为**当前实现**。目标架构 C 将拆分为 `hg_admin_account`（全局账号）+ `hg_admin_member`（租户成员关系），详见 [04-global-account-membership.md](04-global-account-membership.md)。

### 2.3 表分类

| 分类 | 表 | 规则 |
|---|---|---|
| 平台表 | `hg_sys_tenant`、`hg_admin_menu`、`hg_sys_provinces`、`hg_sys_blacklist`、`hg_sys_cron`、`hg_sys_addons_install`、`hg_sys_gen_codes`、`hg_sys_serve_license` | 不隔离或不加 `tenant_id`；跨租户访问需显式平台守卫 |
| 角色关联表 | `hg_admin_role_menu`、`hg_admin_role_casbin` | **不是平台共享表**；无 `tenant_id`，必须继承角色的租户边界，所有读写先限定本租户角色或通过角色 Join/作用域守卫 |
| 租户表 | `hg_admin_dept`、`hg_admin_member`、`hg_admin_order`、`hg_admin_cash`、`hg_admin_credits_log`、`hg_pay_log`、`hg_pay_refund`、`hg_sys_attachment`、`hg_sys_log`、`hg_sys_login_log`、`hg_sys_sms_log`、`hg_sys_ems_log`、`hg_sys_serve_log`、岗位/公告/演示表 | `handler.Model` 默认按 `tenant_id` 过滤 |
| 覆盖表 | `hg_sys_config`、`hg_sys_dict_type`、`hg_sys_dict_data` | `tenant_id = 0` 为平台默认，租户覆盖行优先 |
| 角色 | `hg_admin_role` | 加 `tenant_id`；`(tenant_id, key)` 唯一；`role_menu`/`role_casbin` 随角色隔离 |

新增表时必须先归类，再决定是否加 `tenant_id`、是否建 `(tenant_id, ...)` 复合索引。**无 `tenant_id` 不自动等于平台共享表**：当前代码会放行此类表，目标实现必须维护显式共享表/无归属表白名单；未登记的新表在身份请求中应拒绝访问，避免漏加字段后静默变成全平台数据。

---

## 3. 后端规范

### 3.1 身份模型

`server/internal/model/context.go` 的 `Identity` 是唯一身份载体：

| 字段 | 含义 | 来源 |
|---|---|---|
| `TenantId` | 真实租户归属，平台 0 | 登录/每请求从 `hg_admin_member` + `hg_sys_tenant` 解析 |
| `TenantCode` | 租户编码，平台空串 | 同上 |
| `ViewTenantId` | 代管目标租户，0 表示未代管 | 仅 `ApplyViewTenant` 校验后写入 |

`server/internal/library/contexts/context.go` 提供统一读取：

```go
contexts.GetTenantId(ctx)        // 真实租户，无身份返回 0
contexts.GetTenantCode(ctx)
contexts.IsPlatform(ctx)         // 真实租户 == 0
contexts.GetViewTenantId(ctx)    // 代管目标
contexts.IsImpersonating(ctx)    // 平台公司身份 且 ViewTenantId > 0
contexts.GetEffectiveTenantId(ctx) // 代管态返回目标租户，否则真实租户；仅用于读范围与配置
contexts.WithRealIdentity(ctx)   // 派生上下文，临时解除代管视图；仅限“自身数据”
```

约束：

- `GetEffectiveTenantId` **只允许**用于数据读取与租户级配置解析，**不得**用于鉴权与写入归属。
- `WithRealIdentity` **只允许**用于 `/member/info` 等“登录者自身”数据；业务查询使用它会绕过代管隔离。
- 任何代码不得直接把当前登录者 `member.id` 当租户 ID 使用。

### 3.2 登录入口

登录页只有一个入口，平台用户与租户用户共用。

接口：

| 接口 | 说明 |
|---|---|
| `POST /site/accountLogin` | 用户名 + 密码（+ 验证码） |
| `POST /site/mobileLogin` | 手机号 + 短信验证码 |

登录规范：

1. **不提供租户选择、不输入租户编码**。登录按用户名/手机号跨租户定位账号；因此 `hg_admin_member.username`、`mobile` 必须**全局唯一**（`uk_admin_member_username`、非空手机号部分唯一索引 `uk_admin_member_mobile`）。
2. 登录成功只返回 `token / id / username / expires`，**不返回租户字段**。租户信息以登录后的 `GET /member/info` 为准。
3. 登录时 `resolveTenant` 必须校验：租户存在（未软删）、`status = 启用`、`expire_at` 为空或未到期。
4. **fail-closed**：非公司部门（`dept_type != company`）且 `tenant_id <= 0` 时直接拒绝登录，不允许把“未关联租户”误判为平台身份。
5. 平台（公司部门）用户固定 `tenant_id = 0`，不查租户表。
6. Token 中即使携带租户字段也只作辅助；**每次请求重新从数据库解析**，避免旧 Token 或改租户后权限不收敛。
7. 多租户生产环境必须关闭现有自助注册。当前注册通过裸 DAO 写 `hg_admin_member`，未显式维护 `tenant_id`，且依赖默认部门配置；可能生成平台成员或“部门租户与成员租户不一致”的不可登录数据。目标 C 的自助注册只创建全局账号，不自动创建平台成员关系，详见 MT-04 §5.5。

登录拒绝文案要求面向用户，例如：

- `账号未关联租户，请联系管理员`
- `租户已被停用，如有疑问请联系管理员`
- `租户已到期，请联系管理员续期`
- `租户不存在或已被删除`

#### 3.2.1 同一自然人在多个租户的账号

一期**不支持**“同一个用户名/手机号同时属于多个租户”。这是全局唯一策略的直接结果，必须明确告知实施与运营：

| 场景 | 一期行为 |
|---|---|
| 同一人在租户 A、租户 B 都需要账号 | 建两条 `hg_admin_member`，`tenant_id` 分别为 A/B，**用户名必须不同** |
| 同一手机号 | 非空手机号全局唯一，只能绑定其中一个账号；其他租户账号需留空手机号或使用其他号码 |
| 手机号登录 | 只能登录绑定该手机号的那一个账号，无法按租户选择 |
| 登录后切换租户 | 租户用户不支持会话内切换；需退出后用另一租户的账号重新登录 |
| 密码 | 各账号独立，可设置相同密码，但仍是两个账号、两份审计归属 |

原因：当前登录实现按用户名/手机号**跨租户定位唯一一行**：

```go
// AccountLogin
dao.AdminMember.Ctx(ctx).Where("username", in.Username).Scan(&mb)

// MobileLogin
dao.AdminMember.Ctx(ctx).Where("mobile", in.Mobile).Scan(&mb)
```

如果放开为租户内唯一，同一个用户名会命中多行，`Scan` 只能取其中一行，导致“登录到哪个租户”不确定，属于登录歧义与越权风险。因此数据库层的 `uk_admin_member_username` 与 `uk_admin_member_mobile` 是最后一道防线，**不能在未改造登录链路前删除**。

**决策（2026-12）：采用 C「全局账号 + 租户成员关系」作为目标架构。**  
目标设计、数据模型、登录选择、Token、迁移与分期见 [04-global-account-membership.md](04-global-account-membership.md)。

C 的核心变化：

- 一个全局账号（用户名/手机号/密码/资料）可拥有多个租户成员关系；
- 登录后有多条成员关系时由用户选择租户；只有一条时保持现有“直接进入”体验；
- 会话内可切换自己的成员关系，切换后重新签发 Token；
- 部门、角色、钱包、业务数据归属成员关系；`member.id` 继续作为业务外键；
- 平台代管保持独立：代管不改变真实身份，与“切换自己的成员关系”是两套机制。

在 C 实施完成前：

- 当前代码仍按本节上述“全局唯一、一人多账号”策略运行；
- **不能提前删除** `uk_admin_member_username` / `uk_admin_member_mobile`，否则登录会命中多行；
- 运维与实施仍按 [03-operations.md](03-operations.md) 的账号口径执行。

### 3.3 每请求身份解析

`BindUserContext` 负责把 Token 还原为最新身份：

1. 按 `claims.Id` 查成员，校验存在与启用；
2. 查角色、部门，校验存在与启用；
3. `resolveTenant(ctx, member, deptType, useCache = true)`：
   - 每请求路径走 `tenantconf.GetTenantCached` 短时缓存；
   - 登录与代管切换**恒查库**（低频、敏感）；
   - 缓存命中后仍执行 `checkTenantUsable`，到期按当前时间实时判定；
4. 写入新的 `Identity`，覆盖 Token 中的旧值。

租户可用性缓存的失效由租户服务负责：`Edit / Status / Delete / Renew / Open` 成功后先本地失效，再广播集群。

### 3.4 读取隔离

**唯一入口**：`server/internal/library/hgorm/handler.Model`。

```go
func Model(m *gdb.Model, opt ...*Option) *gdb.Model
```

默认行为：

- 挂载 `FilterAuth`（数据权限）与 `FilterTenant`（租户隔离）；
- 通过合并后的 `gdb.HookHandler` 同时挂载 `AuditTenantSelect` 与 `SaveTenant`；
- 采用 **opt-out**：调用方传 `SkipFilterTenant: true` 才跳过租户过滤。

`FilterTenant` 的**当前代码行为与加固要求**如下。表中的放行行为是事实记录，不代表均符合最终安全目标：

| 场景 | 当前代码行为 | 风险与实施要求 |
|---|---|---|
| `multiTenant.enable = false` | 不做行级过滤 | 会直接暴露跨租户数据；多租户环境禁止作为普通回滚开关，仅允许单租户专用部署使用 |
| 无身份上下文（登录前、队列、定时任务） | 直接放行 | 权限边界依赖调用方；必须迁移到显式 `SystemScope`，区分平台、本租户、指定租户和全租户，禁止隐式全量 |
| 平台公司身份，未代管 | 跨租户放行 | 当前所有平台成员均可能读全量；目标默认只看 `tenant_id=0`，跨租户必须显式作用域 + 权限守卫 + 审计 |
| 平台公司身份，代管中 | 含 `tenant_id` 的表按 `ViewTenantId` 过滤 | 读取范围有效；写入必须另受只读代管守卫，见 §3.5、§3.7 |
| 非平台身份，`tenant_id > 0` | 含 `tenant_id` 的表按本租户过滤；商户/用户身份再叠加 `merchant_id/user_id` | 保持；不得由客户端覆盖 |
| 非平台身份，缺少 `tenant_id` | fail-closed，`WHERE 1=0` | 保持 |
| 表元数据不可用 | fail-closed，`WHERE 1=0` | 保持；不得用普通 `TableFields` panic 恢复逻辑代替显式错误处理 |
| 表不含任何归属字段 | 自动视为平台共享表并放行 | 存在漏加字段即共享的风险；改为显式白名单，未登记表达 fail-closed |

无身份 `SystemScope` 是**待实施的显式授权原语**，不是再给客户端增加租户参数。它至少应携带 `Mode`、必要的 `TenantId`、调用用途，并由系统代码创建；普通 HTTP 身份不得伪造。全租户任务必须逐项审计，指定租户任务必须校验租户可用性。

禁止：

- 业务 logic 直接 `dao.Xxx.Ctx(ctx)` 查询租户表绕过统一入口；
- 用原始条件字符串 `"a OR b"` 而不加外层括号（会与后续 AND 条件错误结合，造成越权）；
- 依赖 `gvar.IsEmpty()` 判断 `tenant_id = 0` 的行是否存在（它把 0 视为空，必须用 `One()` 判记录）。

#### ORM Hook 不可静默覆盖

GoFrame v2.10.6 的 `Model.Hook` 是**覆盖**语义，不是追加：`m.Hook(A).Hook(B)` 会让 B 替换 A。`handler.Model` 当前通过一个合并后的 `tenantHooks` 同时保留 Select 审计与 Insert/Update 归属维护。

实施要求：

- 禁止在 `handler.Model` 返回值上直接追加 `.Hook(...)`；
- 自定义 Hook 必须经统一组合器，逐操作合并并明确执行顺序，不能用多组 `.Hook` 叠加；
- `MemberInfo`、`MemberSummary` 等已有手工 Hook 链必须保留 `AuditTenantSelect`，重构时不得回归为覆盖；
- 裸 DAO、原生 SQL、`Unscoped`、`SkipFilterTenant` 和自定义 Handler 均须登记适用表、调用理由与不变量，并有越权回归用例。

需要 Join 多表且都存在 `tenant_id` 时：

```go
handler.Model(dao.Main.Ctx(ctx), &handler.Option{SkipFilterTenant: true}).
    Handler(handler.FilterTenantWithField("main.tenant_id"))
```

`FilterTenantWithField` 只解决列歧义，其余守卫与 `FilterTenant` 相同。

### 3.5 写入归属

`SaveTenant` 在统一入口的 Insert/Update 上自动维护归属：

| 身份 | 当前代码行为 | 实施要求 |
|---|---|---|
| 无身份上下文 | 不介入，由默认值或调用方决定归属，可能写为 `0` | 系统写入必须显式携带归属或 `SystemScope`；归属缺失时拒绝，不再默认平台 |
| 平台公司身份 | 不重写 `tenant_id`，允许调用方显式指定 | 普通平台写入默认 `0`；跨租户写入仅允许独立授权接口，并显式目标、校验关系、记录审计 |
| 代管中的平台超管 | 与平台身份相同，不按 `ViewTenantId` 重写 | 业务写请求统一拒绝，防止新增落平台或误写他租户；不能只靠前端禁用按钮 |
| 租户身份 | `tenant_id` 以上下文为准；商户/用户身份再由服务端补 `merchant_id/user_id` | 保持 |
| 租户身份缺少 `tenant_id` | 拒绝写入 | 保持 |
| 非平台身份提交他租户 `tenant_id` | 拒绝写入（`checkTenantBoundary`） | 保持 |
| 关系伪造（他租户的 `merchant_id/user_id`） | 校验基准以目标用户关系为准，不匹配即拒绝 | 保持并补充批量写入、事务内写入回归 |

约束：

- 前端表单**不展示、不提交** `tenant_id/tenantId`，后端也不信任客户端传值。
- 代码生成模板必须把 `TenantId` 纳入新增/修改字段白名单，保证经统一入口写入时自动填充。
- 完全绕过 `handler.Model` 的裸 `dao` 写入不会触发自动填充，必须显式赋值归属，并在代码评审中说明原因。
- `SaveTenant` 对平台身份不重写归属；平台代租户建号、开通租户、资产流水按目标成员归属等场景，需用 `hgorm.GetTenantRelation` 取目标归属并显式赋值。

### 3.6 Select 兜底审计

`hook.AuditTenantSelect` 由 `handler.Model` 无条件挂载：

- 作用对象：非平台身份、目标表含 `tenant_id`、最终 SQL 缺少真正的 `tenant_id` 比较条件。
- 默认仅记录 `Warning` 日志；`multiTenant.blockOnMissing = true` 时直接返回错误阻断查询。
- 判定正则要求 `tenant_id` 后紧跟比较运算符，避免把 SELECT 字段列表或 ORDER BY 中的同名列误判为已过滤。
- 审计是**兜底**，不是隔离机制；不能因为“审计只告警”就放松 `FilterTenant`。

### 3.7 平台守卫与代管

租户管理接口是平台级能力，必须在 logic 层显式守卫：

```go
assertPlatform(ctx) // 身份存在 且 TenantId == 0，否则 code 62
```

`/tenant/open`、`/tenant/renew` 进一步要求平台超管（`VerifySuperId`）。

代管规范：

1. 入口：请求头 `X-Tenant-Id: <id>`；**不采信 Token 内的代管值**。
2. 导出例外：路径以 `/export` 结尾时额外接受查询参数 `tenantId`（整页跳转无法带自定义头）。
3. 校验：真实身份平台公司 + 平台超管 + 目标租户存在/启用/未到期；任一失败拒绝，不静默忽略。
4. `X-Tenant-Id: 0` 等同退出代管。
5. 代管只改 `ViewTenantId`，真实身份不变；鉴权、写入归属、审计的真实租户仍取 `TenantId`。
6. 代管态下 `/member/info` 等自身数据必须使用 `contexts.WithRealIdentity(ctx)`，否则平台超管会按目标租户过滤而查不到自己。
7. **目标语义为只读代管**。当前实现只收敛查询/导出，并未统一拦截写入；`SaveTenant` 仍按真实平台身份处理。上线前必须在后端中间件对代管态业务写请求统一拒绝，并覆盖 POST/PUT/PATCH/DELETE、批量操作及会触发写的 GET。确需平台代写的运维动作必须走独立接口，显式指定目标租户、单独授权、二次确认并记录审计，不能复用代管读视图隐式放权。

### 3.8 租户级配置

实现：`server/internal/library/tenantconf`。

读取：

- `EffectiveRows(ctx, group)`：平台默认（`tenant_id = 0`）+ 本租户覆盖，同键租户值优先；代管态按 `ViewTenantId` 解析。
- `PlatformRows(ctx, group)`：只读平台默认，供进程级全局单例加载器使用。
- 缓存键 `tenantconf:effective:<tenantId>:<group>`，TTL 60 秒，变更主动失效。

覆盖白名单（仅这些键允许租户覆盖）：

```text
basicName, basicLogo, basicCopyright, basicIcpCode, basicCloseText,
themeAppTheme, themeDarkTheme, themeNavTheme
```

以下配置**必须保持平台统一**，不得开放租户覆盖：

```text
pay* / sms* / smtp* / upload* / wechat* / geo* / login* / cash* /
basicSystemOpen / basicWsAddr / basicDomain
```

原因：这些值会灌入进程级全局单例（支付、短信、存储、微信、令牌等），按租户覆盖会被最后一个访问的租户污染，造成跨租户串用凭据。

写入：

- 平台身份修改 `tenant_id = 0` 的默认行，并触发进程级配置同步。
- 租户首次修改某展示键时，`EnsureTenantOverride` 从平台默认行复制一条属于本租户的行；此后只改自己的行，**平台默认值永不被租户改写**。
- 租户修改非白名单键必须报错，不能静默写入 0 行。
- 平台默认值变更后，`Invalidate(ctx, 0)` 清空所有租户的生效缓存；租户变更只清自己的缓存；随后发布 `cluster.sync.sysConfig`。

### 3.9 租户级字典

实现：`tenantconf.DictTypeModel` / `DictDataModel`。

- 语义：**整类覆盖**。某字典类型只要租户维护了自己的数据行，就整套使用租户的，不与平台默认逐条混合。
- 可见范围条件下推 SQL：`tenant_id IN (0, 本租户)`；租户已覆盖的类型排除平台行。
- 原始条件必须自带外层括号，例如 `((tenant_id = ? AND type NOT IN (?)) OR tenant_id = ?)`。
- 租户不得直接修改/删除平台默认字典；`assertWritable` 必须提示“请先新增本租户的字典类型”，不能静默影响 0 行。
- 字典写入与读取均需经过租户范围条件，避免被 `blockOnMissing` 误阻断。

### 3.10 角色与菜单

- `hg_admin_role` 加 `tenant_id`；唯一键为 `(tenant_id, key)`，允许不同租户复用角色编码。
- `hg_admin_menu` 保持平台统一维护，**不加 `tenant_id`**；租户角色只做菜单授权。
- casbin 策略主体为 `tenantId:roleKey`，规则字符串不内嵌角色 ID；`Refresh` 从库表全量重建策略即完成迁移。
- `hg_admin_role_menu`、`hg_admin_role_casbin` 不加 `tenant_id`，但也不得进入共享表白名单；必须提供“角色继承作用域”的显式 Handler/仓储方法，先按 `role_id` 查询并锁定本租户角色，再操作关联行。批量角色 ID 必须全部属于同一当前租户，禁止仅凭客户端提交的角色 ID 直接增删关联行。
- 租户开通编排 `Open` 必须：
  - 单事务交付租户主数据 + 根部门 + 管理员角色 + 菜单授权 + 负责人账号；
  - 仅平台超管可执行；
  - 强制排除租户管理菜单子树（`/tenant/*` 与 `system_tenant`），否则租户角色可读写全部租户；
  - 用户名按全局口径预检，避免登录歧义；
  - 角色归属显式赋值 `tenant_id`，不能复用会落平台的 `AdminRole().Edit()`。
- 超管识别必须同时满足：当前成员关系有效、`tenant_id = 0`、部门类型为 `company`、角色为平台 `super`。当前 `LoadSuperAdmin` 仅按 `role.key='super'` 查询，缺少角色租户条件；虽然 `AdminRole.Edit` 阻止通过正常 API 新建 `super`，开通、存量和人工数据仍可绕过该入口。必须补齐平台角色限定、存量数据检查与回归，不能只依赖入口约定。

### 3.11 日志与审计

`hg_sys_log` 采用双字段口径：

| 字段 | 含义 |
|---|---|
| `tenant_id` | 真实身份归属；平台操作记 0 |
| `view_tenant_id` | 代管目标租户；非代管记 0 |

跨租户操作：`tenant_id = 0 AND view_tenant_id > 0`。审计行仅平台可见（租户按自身租户过滤天然看不到），避免向租户泄漏平台运维信息。

归属固化原则：

- 日志归属在**入队前**写入消息载荷，不依赖落库时的请求上下文。
- `queue.Push(topic, data)` 没有 `ctx` 参数，调用方必须把 `tenant_id` 固化进消息体。
- 访问日志、登录日志、短信/邮件日志、服务日志均已携带/固化 `tenant_id`。
- 服务日志 `RealWrite` 保持裸直连（无身份消费者不改写归属），读取侧仍按租户隔离。
- 链路追踪在身份绑定后产出 `middleware.tenant` span，写入 `tenant_id / view_tenant_id / member_id`；代管生效后补记 `middleware.view_tenant` span。

### 3.12 附件

- `hg_sys_attachment` 按 `tenant_id` 隔离；md5 秒传不得跨租户命中。
- 物理路径包含 `tenant/<id>/`，本地存储的简单上传也必须拼接租户分目录。
- 上传/下载接口不接收租户参数，归属由后端上下文决定。

### 3.13 队列、定时任务与 WebSocket

| 场景 | 规范 |
|---|---|
| 队列生产者 | 消息体必须携带 `tenant_id`；`Push` 无 `ctx`，归属只能由调用方固化 |
| 队列消费者 | 日志消费者按载荷归属落库；其他消费者必须按载荷建立显式 `SystemScope`，禁止无身份默认全量 |
| 平台级定时任务 | 当前以无身份 `ctx` 跨租户批处理；目标使用显式全租户 `SystemScope`，并登记用途与审计 |
| 租户级新任务 | 按租户循环执行，或任务参数显式携带 `tenant_id`，执行前建立指定租户 `SystemScope` 并校验租户可用性 |
| WebSocket | 当前握手复用 `DeliverUserContext`，与 AdminAuth 同一套租户解析；前端不传租户参数。切换、登出、账号版本变化和关键撤权时，目标实现还必须由服务端关闭旧连接或逐消息/订阅重验身份，不能只依赖前端重连 |

> 关键认知：给平台级任务注入单租户上下文会漏处理其他租户；但“无身份即全量”同样过宽。正确方向是显式选择全租户或单租户系统作用域。普通队列只负责投递，不是事务消息；涉及账号凭据或成员关系的一致性写入不得依赖普通队列做跨表双写。

### 3.14 缓存与集群

| 缓存 | 键/位置 | TTL | 失效 |
|---|---|---|---|
| 租户可用性 | `tenantconf:usable:<id>`（独立 `gcache`） | `multiTenant.usableCacheTTL`，默认 30 秒，0/负数关闭 | 服务层本地失效 + `cluster.sync.tenantUsable` 广播 |
| 生效配置 | `tenantconf:effective:<tenantId>:<group>` | 60 秒 | `Invalidate` + `cluster.sync.sysConfig` 广播 |
| casbin 策略 | 进程内存 | 无 TTL | `casbin.Refresh` + `cluster.sync.casbin` 广播 |

租户可用性缓存的安全口径：

- 到期按当前时间实时比较，缓存不延迟自然到期；
- 登录与代管切换恒查库；
- 租户不存在（nil）不缓存，本节点下次查询可看到软删/恢复结果；其他节点依赖正常广播近实时收敛，未开集群或广播失败时最长陈旧一个 TTL；
- 数据库错误不缓存；
- 直改库停用/到期的测试必须手动 `InvalidateTenantCache`。

集群前提：

- 多实例部署必须 `system.isCluster: true` 并配置 Redis 发布订阅；同时必须设置 `cache.adapter: redis`，让 Token、单端绑定、登出状态和登录失败计数使用共享缓存。仅配置 Redis Pub/Sub 而仍使用默认 `file` 缓存，不能保证多节点登录态一致。
- Redis 分布式锁与缓存/Pub/Sub 是不同职责。迁移锁默认按数据库方言使用 PG advisory lock 或 MySQL `GET_LOCK`，只有 `lock.driver=redis` 时才使用 Redis。
- 未开启集群时：租户状态/配置最长陈旧一个 TTL；**casbin 权限策略无 TTL 兜底，撤权后其他节点会继续放行直到重启**。
- 当前 Pub/Sub 订阅连接异常后退出，没有自动重连；Redis Pub/Sub 也不提供离线消息回放。发布失败仅记录日志，订阅端重载失败会保留旧策略。因此广播只能作为失效加速，必须补充订阅重连、启动全量加载、持久化 revision、周期对账及失败告警；在这些能力落地前，不能把广播描述为可靠事件总线。
- 迁移临界区使用跨实例锁 `hotgo:migrate:boot`；抢不到锁则等待，120 秒超时中止启动，绝不绕过互斥执行 DDL。

### 3.15 数据库与迁移

迁移脚本目录 `server/storage/data/migrate/`，命名 `p{阶段}_{用途}_{dialect}.sql`，按文件名升序执行。

当前 10 份脚本（PG / MySQL 各一套）：

```text
p1_multi_tenant        p1_tenant_menu       p2_tenant_columns
p3_tenant_columns      p3_tenant_open_menu  p4_serve_log_tenant
p5_member_unique       p6_tenant_soft_delete
p7_tenant_audit        p8_tenant_stats_menu
```

规范：

- 版本表 `hg_sys_migration(name, checksum, applied_at)`，平台级元数据，无 `tenant_id`。
- 双层幂等：版本表跳过已应用脚本 + 脚本自身 `IF NOT EXISTS` / 守卫过程。
- 当前实现对已应用脚本的 checksum 变化**只告警并继续启动**，不能据此认定结构一致。实施要求为 checksum 不一致即中止启动，由 DBA 明确处理；新增变更必须新增增量脚本，禁止编辑已发布脚本。
- PostgreSQL 每份脚本在事务中执行，脚本成功后写入版本记录；MySQL DDL 不能整体事务回滚，失败重跑依赖脚本幂等，必须保留错误并中止启动。
- 默认迁移锁来自数据库方言：PG advisory lock / MySQL `GET_LOCK`；`lock.driver=redis` 是显式可选实现，不是默认前提。
- PostgreSQL 使用 `timestamptz`，禁止 `timestamp`（lib/pq 按 UTC 解析，会与本地时间偏差 8 小时，导致到期校验失效）。
- MySQL 使用 `datetime`，迁移执行器按 `DELIMITER` 切分存储过程后逐条执行。
- 迁移执行使用裸 `g.DB()`，不经过 `handler.Model`（必须在租户字段就绪前运行）。
- 全新安装：种子 SQL 已包含多租户结构，导入即完整；启动迁移执行器幂等跳过并登记版本。
- 存量升级：先备份，再启动新版本自动迁移；唯一索引类迁移前必须自查跨租户重名。

### 3.16 错误码与日志

| 码 | 含义 | 典型场景 |
|---|---|---|
| `0` | 成功 | — |
| `51` | 参数校验失败 | 载荷缺字段（排查越权时注意假阳性） |
| `61` | 身份未授权 | 未登录、身份失效、租户停用/到期/删除 |
| `62` | 权限不足 | casbin 拒绝、跨租户访问平台接口、平台守卫拒绝 |

日志要求：

- 必须传 `ctx`，关键日志附带 `tenant_id / member_id / view_tenant_id / url`。
- 隔离相关异常使用 `g.Log().Warning` 或 `Error`，包含表名、成员、部门类型、租户 ID。
- 禁止用 `fmt.Println` 打印调试信息。

### 3.17 新增模块检查清单

- [ ] 表已登记分类；未登记的表不得因缺少 `tenant_id` 自动成为共享表。
- [ ] 查询全部经 `handler.Model`；确实需要跨租户时显式 `SkipFilterTenant` 并写明理由。
- [ ] 未用后续 `.Hook(...)` 覆盖租户审计/写入 Hook；自定义 Hook 经统一组合器。
- [ ] 写入经统一入口；系统写入使用显式 `SystemScope` 和归属，裸直连写入有白名单及不变量。
- [ ] 平台普通读取默认平台范围；跨租户读取和写入均有显式授权与审计。
- [ ] 代管态所有业务写路径均被后端拒绝。
- [ ] 生成模板已把 `TenantId` 纳入字段白名单，前端不暴露。
- [ ] 列表/详情/编辑/删除/导出均有跨租户测试。
- [ ] 若涉及配置/字典，确认白名单与整类覆盖语义。
- [ ] 若涉及队列/定时任务，消息体或任务参数携带 `tenant_id`。
- [ ] 若涉及无 `tenant_id` 的角色关联表，已使用角色继承作用域并验证本租户角色，不得登记为共享表。
- [ ] 若涉及平台级接口，logic 层有 `assertPlatform` 守卫。

---

## 4. 前端规范

> 原则：**隔离以后端上下文为准，前端只做展示与交互，不承担安全边界。**  
> 菜单权限模式为 `permissionMode: 'BACK'`，菜单/路由由后端 `/role/dynamic` 下发。

### 4.1 登录入口

| 项 | 规范 |
|---|---|
| 入口 | 唯一登录页 `/login`，平台与租户共用 |
| 登录方式 | 账号密码、手机号验证码 |
| 租户输入 | **不提供**租户选择、租户编码、租户域名输入 |
| 登录响应 | 只含 `token / id / username / expires`，不含租户字段 |
| 租户信息来源 | 登录后 `GET /member/info` 下发 `tenantId / tenantCode` |
| 登录配置 | `GET /site/loginConfig`；登录前无身份，实际取平台值 |
| 登录失败 | 租户停用/到期/未关联/不存在时后端返回 61，前端直接展示后端文案 |
| 账号唯一性 | 用户名/手机号全局唯一，由后端和数据库索引保证 |

前端 `handleLogin` 只持久化 Token 与基础用户信息；身份中的租户字段以 `GetInfo()` 覆盖后的结果为准。**不得**在登录页根据输入推断租户。

登录链路：

```text
打开 /login
  -> LoadLoginConfig（/site/loginConfig，平台值）
  -> accountLogin / mobileLogin
  -> 保存 token
  -> 路由守卫 GetInfo（/member/info，拿到 tenantId / tenantCode）
  -> GetConfig（/site/config，平台默认 + 本租户覆盖）
  -> 生成动态路由并进入首页
```

### 4.2 状态层

`web/src/store/modules/user.ts`：

```ts
interface UserInfoState {
  tenantId: number;      // 0 为平台
  tenantCode: string;    // 平台为空串
  tenantName?: string;   // /member/info 不下发，按需经 /tenant/info 读取
}

interface IUserState {
  viewTenantId: number;  // 平台超管代管目标，0 表示未代管
}
```

getters：

| getter | 语义 |
|---|---|
| `getTenantId` | 当前登录者真实租户，平台 0 |
| `hasTenantIdentity` | `tenantId` 是否已由后端下发（`typeof === 'number'`） |
| `isPlatformView` | 身份已确认 + 真实租户 0 + 未代管 |
| `isImpersonating` | 身份已确认 + 真实租户 0 + `viewTenantId > 0` |
| `getViewTenantId` | 代管目标 |

**fail-closed 要求**：

- 身份未加载时 `getTenantId` 兜底 0 仅供展示，**不得**用 `getTenantId === 0` 判定平台身份；安全判定一律走 `isPlatformView` / `isImpersonating`。
- `setUserInfo` 必须校正残留代管态：非平台身份（含身份未知）一律清零 `viewTenantId` 并移除存储键。
- `setViewTenantId` 只允许平台身份调用；租户用户即使本地存储被篡改也不会生效。
- `logout` 清空 `viewTenantId` 与 `VIEW_TENANT_ID` 存储键。

### 4.3 请求层

`web/src/utils/http/axios/index.ts`：

```ts
// 仅平台代管态注入；租户用户永不携带
if (userStore.isImpersonating) {
  config.headers['X-Tenant-Id'] = String(userStore.getViewTenantId);
}
```

导出：

- `jumpExport` 是整页跳转，无法带自定义头；代管态下拼接 `tenantId=<viewTenantId>` 查询参数。
- 后端仅对 `/export` 结尾的路径接受该查询参数，其他路径不接受，避免列表被 URL 参数绕过。

WebSocket：

- 当前握手鉴权后由后端从 Token/数据库恢复租户上下文，前端**不传租户参数**；长连接收敛仍需按 §3.13 加固。
- 切换/退出代管后整页重载，WebSocket 随之断开重连；这只是前端配合，目标实现还须由服务端关闭旧连接或逐消息/订阅重验。

禁止：

- 列表查询 `params` 中出现 `tenantId` 作为过滤条件；
- 表单提交体包含 `tenant_id/tenantId`；
- 用 URL 参数传租户来“实现隔离”。

### 4.4 路由与菜单

- 菜单由后端按角色授权下发；租户角色不下发租户管理菜单。
- 前端兜底：`web/src/router/constant.ts` 维护 `PLATFORM_ONLY_MENU_NAMES = ['system_tenant']`；路由生成时写入 `meta.platformOnly`。
- `web/src/router/router-guards.ts` 在「首次加载」与「后续导航」两条分支都拦截：
  `!isPlatformView && !isImpersonating` 访问 `platformOnly` 路由时重定向首页并提示。
- 这只是纵深防御；真正的越权拦截在后端 `/tenant/*` 的平台守卫。
- 新增平台专属页面时，必须同步登记到 `PLATFORM_ONLY_MENU_NAMES`。

### 4.5 平台端租户管理页

文件：

```text
web/src/api/system/tenant.ts
web/src/views/system/tenant/{index.vue,edit.vue,model.ts,open.vue,renew.vue}
```

规范：

- 列表：名称/编码/状态/创建时间/到期区间筛选；列含名称、编码、状态开关、到期时间、套餐、域名、创建时间。
- **不提供「添加」按钮**：新建统一走「开通租户」`open.vue`，避免产生无部门、无管理员账号的孤儿租户行。
- `open.vue` 不暴露 `deptPid`，由后端取平台根公司部门。
- 编辑：名称、编码、状态、到期时间、套餐 ID、域名、备注；**不展示、不提交 `tenant_id`**。
- `config` 内部字段不展示，但编辑时经 `View` 原样回传，避免清空后端扩展。
- `expireAt` 为空表示不限期；清空提交后写入 NULL。
- 状态开关停用前二次确认；执行节点本地立即失效，正常广播下其他节点近实时收敛；未开集群或广播失败时最长陈旧一个 `usableCacheTTL`。
- 续期 `renew.vue` 只改到期时间；留空表示不限期。
- 权限标识与后端路径一致：`/tenant/list`、`/tenant/view`、`/tenant/edit`、`/tenant/delete`、`/tenant/status`、`/tenant/export`、`/tenant/open`、`/tenant/renew`、`/tenant/stats`。

### 4.6 平台代管交互

入口：

- 顶部导航 `layout/components/Header/TenantSwitch.vue`；
- 租户列表行操作「进入租户」。

流程：

1. 点击切换 → `dialog.warning` 二次确认。当前写守卫未落地前，文案必须明确“代管期间查询/导出限定目标租户，请勿执行写操作，操作会被审计”；后端只读写守卫上线并回归后，才能改为“业务写入被禁止”。
2. 确认 → `setViewTenantId(id)` 持久化 → 清空业务标签页、`CURRENT_DICT`、`CURRENT_CONFIG`、`TABS_ROUTES` → `location.reload()`。
3. 重载后路由守卫重新拉取 `/member/info`、配置、字典，重建路由；WebSocket 重连。
4. 顶部常驻 `TenantImpersonateBar` 警示条：显示“正在代管：{name}”+“退出代管”。
5. 退出同样二次确认，`setViewTenantId(0)` 后再次全局刷新。
6. 租户名称读取失败退化为 `#ID`，不影响代管态判定。

可见性：`isPlatformView || isImpersonating`。平台非超管可能看到入口，但后端 `ApplyViewTenant` 会拒绝（62）；安全边界在后端。

### 4.7 租户端只读信息

- 并入个人中心「所属租户」标签：`views/home/account/TenantSetting.vue` + `account.vue` 第 5 个标签。
- 数据来自 `GET /tenant/info`：无入参，租户 ID 由后端上下文解析，只读本租户公开字段（不含 `config/remark`）。
- 平台身份显示“当前为平台身份，无所属租户”。
- 租户首页 `dashboard/console/console_tenant.vue` 展示「本租户」只读卡片（名称/编码/状态/到期），到期给出 warning。
- 租户端不出现任何“切换租户/租户管理”入口。

### 4.8 配置与字典

- 站点配置通过 `userStore.GetConfig()` 从后端获取；租户身份自动获得“平台默认 + 本租户覆盖”的生效值，前端**不自行合并**。

```text
userStore.GetConfig()
  -> GET /site/config
  -> 后端 tenantconf.EffectiveRows(group)
  -> 平台默认行（tenant_id=0）+ 本租户覆盖行（白名单键）
  -> 前端只消费最终值
```

- 登录配置 `LoadLoginConfig` 在登录页与路由守卫中加载；`login*` 键不允许租户覆盖，实际为平台值。
- 字典通过 `dict.loadOptions([...])` 加载，使用 `dict.getLabel()` / `dict.getOptions()` 渲染；禁止在前端硬编码枚举文本。
- 租户状态字典类型为 `tenantStatus`，前端枚举 `TenantStatusEnum` 与后端 `consts.TenantStatusEnabled/Disabled` 对齐。
- 切换/退出代管后必须清除 `CURRENT_CONFIG`、`CURRENT_DICT`，否则会沿用平台态缓存。

### 4.9 前端红线清单

- [ ] 登录页不出现租户选择/租户编码输入。
- [ ] 业务列表不传 `tenantId` 过滤条件。
- [ ] 业务表单不展示、不提交 `tenant_id/tenantId`。
- [ ] 导出使用 `jumpExport`；代管态自动带租户标识。
- [ ] 请求头注入仅限 `isImpersonating`。
- [ ] 平台专属路由登记 `PLATFORM_ONLY_MENU_NAMES`。
- [ ] 身份未确认时不判定为平台（fail-closed）。
- [ ] 租户用户不可设置 `viewTenantId`；`setUserInfo` 会校正残留。
- [ ] 不硬编码字典文本、不引入 Naive UI 以外的 UI 库、不使用内联 style。

---

## 5. API 契约

### 5.1 登录与身份

| 接口 | 方法 | 说明 |
|---|---|---|
| `/site/accountLogin` | POST | 账号登录，返回 token |
| `/site/mobileLogin` | POST | 手机号验证码登录 |
| `/member/info` | GET | 登录者信息，含 `tenantId/tenantCode`；`exceptAuth` |
| `/site/config` | GET | 站点配置（租户生效值） |
| `/site/loginConfig` | GET | 登录配置（平台值） |

### 5.2 租户管理

| 接口 | 方法 | 权限 | 说明 |
|---|---|---|---|
| `/tenant/list` | GET | 平台 | 分页列表 |
| `/tenant/view` | GET | 平台 | 详情 |
| `/tenant/info` | GET | 登录即可 | 本租户只读信息；`exceptAuth` |
| `/tenant/edit` | POST | 平台 | 修改/新增租户主数据 |
| `/tenant/delete` | POST | 平台 | 软删除 + 停用（同事务） |
| `/tenant/status` | POST | 平台 | 启用/停用 |
| `/tenant/export` | GET | 平台 | 导出；代管态限定目标租户 |
| `/tenant/open` | POST | 平台超管 | 开通编排：租户 + 根部门 + 管理员角色 + 菜单 + 负责人 |
| `/tenant/renew` | POST | 平台超管 | 续期；空表示不限期 |
| `/tenant/stats` | GET | 平台 | 租户维度统计 |

---

## 6. 验收基线

必须覆盖的场景：

| 编号 | 场景 | 预期 |
|---|---|---|
| T01 | 租户甲登录查询列表 | 只返回甲的数据 |
| T02 | 租户甲用乙的 ID 查详情 | 不存在/无权限 |
| T03 | 租户甲编辑/删除乙数据 | 失败 |
| T04 | 租户甲导出 | 只含甲的数据 |
| T05 | 租户甲下载乙附件 | 失败 |
| T06 | 租户甲 WebSocket 订阅 | 收不到乙数据 |
| T07 | 队列/异步任务 | 按消息中的 `tenant_id` 处理 |
| T08 | 平台超管切换租户 | 只见目标租户数据，有审计 |
| T09 | 租户停用/到期 | 登录失败或请求 61 |
| T10 | 新模块按模板生成 | 默认带租户过滤 |
| T11 | 核心列表 SQL | 以 `tenant_id` 开头命中索引 |
| T12 | 旧 Token 不含租户 | 仍按数据库解析正确归属 |

自动化回归入口：

```bash
# 全新独立种子库 + 服务端副本，不触碰开发库（CI 使用此模式）
bash scripts/test-tenant.sh --fresh

# 针对现有开发库
bash scripts/test-tenant.sh
```

覆盖包：`hgorm`、`casbin`、`tenantconf`、`hggen/views`、`migrate`、`logic/admin`、`logic/middleware`、`storager`、`global`。

当前基线：**468 项断言全绿**（2026-12-07，`--fresh` 全新种子库复验）。`multiTenant.blockOnMissing = true` 的阻断态下跑绿。

测试卫生要求：

- 夹具 ID 分段使用，跨包换前缀，用完即删；
- 直改租户状态/到期的测试必须手动失效缓存；
- 含软删列的表清理必须 `Unscoped().Delete()`；
- 菜单断言按 `name` 动态解析，不硬编码 id。

---

## 7. 已知限制与后续

| 项 | 状态 | 说明 |
|---|---|---|
| 套餐体系 | **档案已实现（A 层）** | `hg_sys_package` 套餐档案 + 租户下拉选择 + 到期自动带出，见 [06-package.md](06-package.md)；**计费/权益结算/发票仍不做**（`member_limit` 仅展示不校验） |
| 域名路由 | 未实现 | 仅 `domain` 字段存储，无按域名定位租户 |
| 租户编码登录 | 未实现 | 采用全局唯一用户名/手机号过渡；同一自然人在多个租户需使用不同用户名，手机号只能绑定一个账号（详见 §3.2.1） |
| 全局账号 + 租户成员关系（C） | **目标架构，未实施** | 当前仍为“一人多账号”过渡态；目标设计见 [04-global-account-membership.md](04-global-account-membership.md) |
| 自助注册租户归属 | **已关闭（P0-11）** | 多租户部署下 `Register` 一律拒绝（`assertRegisterAllowed`），启动时告警提示关闭 `basicRegisterSwitch`；单租户专用部署可显式开启 |
| 无身份/平台隐式跨租户 | **已加固（P0-01/P0-03）** | 无身份需显式 `SystemScope`（platform/tenant/specified/all/account），缺省 fail-closed；平台默认只读 `tenant_id=0`，跨租户需 `PlatformOpsOption` + super 角色 + 审计 |
| 无 `tenant_id` 表自动共享 | **已加固（P0-02）** | `hgorm` 共享表白名单显式登记；未登记且无 `tenant_id` 的表对身份请求 fail-closed（`hook.TenantTableGuard`） |
| 代管写入 | **已拦截（P0-04）** | 只读代管：ORM `SaveTenant` 钩子拒绝代管态写，`AdminAuth` 中间件拒绝 POST/PUT/PATCH/DELETE；GET/导出不受影响 |
| ORM Hook 防覆盖 | **已加固（P0-06）** | `hook.TenantHooks` 统一组合器；`no_hook_override_test.go` 静态扫描禁止 `handler.Model(...).Hook(...)`；MemberInfo/MemberSummary 串联守卫 |
| 超管角色租户边界 | **已加固（P0-05）** | `LoadSuperAdmin` 限定平台角色（tenant_id=0）+ 成员 tenant_id=0 + company 部门；`VerifySuperId` 二次校验激活成员关系 |
| 平台非超管可见代管入口 | 已知 UX 限制 | 后端拒绝；如需隐藏需下发超管标识 |
| MySQL 全新安装 | 未实跑 | PostgreSQL 为部署库；MySQL 仅静态切分校验 |
| CI | 未在真实 runner 实跑 | workflow 与回归脚本已提供 |
| 预发演练/监控/回滚演练/24h 观察 | DEFERRED | 需预发或生产环境，上线前必须补做 |
| 链路追踪 | 无 Jaeger UI 证据 | 已有内存 span 断言与 jaeger=on smoke |
| WebSocket 长连接身份收敛 | **已加固（P0-10）** | 消息级身份重验（`websocket/identity.go`），失效即拒绝并关闭连接；`CloseUserConnections` 供停用/登出/切换主动关闭 |
| casbin/PubSub 断连与重载失败 | **已加固（P0-08）** | 订阅自动重连（指数退避）+ 重连后 `RegisterResync` 全量兜底 + 启动全量加载；casbin 重载失败记 Error 告警 |
| 多实例 Token 共享缓存 | **已强校验（P0-07）** | `system.isCluster=true` 时强制 `cache.adapter=redis`，否则启动中止（`cache.ValidateClusterAdapter`） |
| 迁移 checksum 不一致 | **已中止（P0-09）** | checksum 不一致即返回错误中止启动，提示新增增量脚本（`migrate.verifyChecksum`） |

后续隔离升级：中等客户可评估 `Model.Sharding`（同实例内 Schema/分表）；大客户可评估 `gdb.AddConfigNode + g.DB(group)` 独立库；跨租户报表应单独建设汇总库。

---

## 8. 关键文件索引

### 后端

| 文件 | 说明 |
|---|---|
| `server/internal/model/context.go` | `Identity` 身份模型 |
| `server/internal/library/contexts/context.go` | 租户/代管上下文读取 |
| `server/internal/logic/admin/site.go` | 登录、`resolveTenant`、`BindUserContext`、`ApplyViewTenant` |
| `server/internal/library/hgorm/handler/handler.go` | `handler.Model` 统一入口 |
| `server/internal/library/hgorm/handler/tenant.go` | `FilterTenant` / `FilterTenantWithField` |
| `server/internal/library/hgorm/hook/tenant.go` | `SaveTenant` 写入归属 |
| `server/internal/library/hgorm/hook/tenant_audit.go` | `AuditTenantSelect` |
| `server/internal/library/hgorm/tenant_config.go` | `multiTenant` 开关与字段元数据安全读取 |
| `server/internal/library/tenantconf/tenantconf.go` | 配置覆盖 |
| `server/internal/library/tenantconf/dict.go` | 字典整类覆盖 |
| `server/internal/library/tenantconf/tenant_usable.go` | 租户可用性短时缓存 |
| `server/internal/logic/middleware/admin_auth.go` | 鉴权与代管应用顺序 |
| `server/internal/logic/middleware/view_tenant.go` | `X-Tenant-Id` 解析 |
| `server/internal/logic/sys/tenant.go` | 租户生命周期、开通、续期、统计、守卫 |
| `server/internal/logic/sys/config.go` | 配置读取/写入 |
| `server/internal/logic/sys/dict_type.go` / `dict_data.go` | 字典读写与 `assertWritable` |
| `server/api/admin/tenant/tenant.go` | 租户 API 契约 |
| `server/storage/data/migrate/` | 多租户迁移脚本 |

### 前端

| 文件 | 说明 |
|---|---|
| `web/src/store/modules/user.ts` | 租户状态、视图判定、代管设置 |
| `web/src/store/mutation-types.ts` | `VIEW_TENANT_ID` |
| `web/src/enums/tenantEnum.ts` | 租户枚举与平台租户 ID |
| `web/src/utils/http/axios/index.ts` | `X-Tenant-Id` 注入与导出参数 |
| `web/src/utils/tenant/viewTenant.ts` | 代管切换、二次确认、全局刷新 |
| `web/src/components/TenantImpersonateBar/` | 代管警示条 |
| `web/src/layout/components/Header/TenantSwitch.vue` | 顶部租户切换器 |
| `web/src/router/constant.ts` | 平台专属菜单清单 |
| `web/src/router/generator-routers.ts` | 写入 `meta.platformOnly` |
| `web/src/router/router-guards.ts` | 平台路由兜底守卫 |
| `web/src/api/system/tenant.ts` | 租户 API 封装 |
| `web/src/views/system/tenant/` | 平台端租户管理页 |
| `web/src/views/home/account/TenantSetting.vue` | 个人中心「所属租户」 |
| `web/src/views/dashboard/console/console_tenant.vue` | 租户首页只读卡片 |

### 配置

```yaml
multiTenant:
  enable: true            # 多租户部署必须保持 true；false 仅用于无多租户数据的单租户专用部署
  auditSelect: true       # Select 兜底审计
  blockOnMissing: true    # 审计命中阻断（部署示例为 true；代码安全默认为 false 仅告警）
  usableCacheTTL: 30      # 租户可用性缓存秒数，0/负数关闭
system:
  isCluster: false        # 多实例必须 true + Redis Pub/Sub
cache:
  adapter: file           # 单实例示例；多实例必须 redis，共享 Token 与绑定状态
```
