# 代码生成器：多账户数据归属域设计

> 文档编号：`MT-08`
> 状态：**DESIGN ONLY**（设计说明与已实施归档；现行执行规则以 `.agents/skills/firego-crud-codegen/SKILL.md` 与 `AGENTS.md` 为准；P8-01～P8-05/R1～R4 已实施，执行记录见 [09-p8-goal-executable.md](09-p8-goal-executable.md)）
> 关联文档：[设计规范](01-design.md) · [全局账号+成员关系](04-global-account-membership.md) · [目标计划](05-goal-plan.md) · [收口审计](07-closure-audit.md) · [P8 可执行 Goal](09-p8-goal-executable.md)
> 定位：本文只定义「生成器如何理解数据归属」，不重复描述租户隔离运行时，运行时细节以 MT-01/MT-04 为准。

---

## 1. 背景

### 1.1 生成器现状结构

| 层 | 位置 | 职责 |
|---|---|---|
| 代码模板 | `server/resource/generate/default/curd/*.template` | api / controller / input / logic / router / web 三件套 |
| 拼装器 | `server/internal/library/hggen/views/*.go` | 读表字段 → 推导默认值 → 渲染模板变量 |
| 字段规则 | `views/column_default.go`、`views/curd_generate_input.go` | 表单组件、校验、查询方式、写入白名单 |

入口链路：`logic/sys/gen_codes.go`（`RequirePlatformIdentity` 平台守卫）→ `hggen.Build` → `views.Curd.DoBuild`。

### 1.2 现有的「半感知」能力

生成器目前只认识**租户**这一维度，且是零散的三处硬编码：

1. **归属字段写入白名单**：`views/column_default.go:68` 定义
   `defaultTenantFields = ["TenantId","MerchantId","UserId"]`，
   由 `views/curd_generate_input.go:203` 强行塞入 `InsertFields/UpdateFields`，
   因为 `hook.SaveTenant` 只维护白名单内出现的字段。
2. **读取隔离**：生成的 logic 统一 `s.Model(ctx)` → `handler.Model`，默认挂 `FilterAuth + FilterTenant`；
   新增用 `&handler.Option{FilterAuth:false}`，租户过滤仍保留（opt-out 设计）。
3. **唯一性**：生成的 `hgorm.IsUnique` 内部经 `tenantUniqueScope`（`hgorm/dao.go:185`）追加租户边界。

### 1.3 已核实的缺口

| # | 缺口 | 证据 | 影响 |
|---|---|---|---|
| G1 | 归属列泄漏到前端 | `defaultEditSwitch` / `defaultListSwitch`（`column_default.go:31`、`:43`）未包含 `tenant_id/merchant_id/user_id`，故 `IsEdit=true`、`IsList=true`；`generateWebModelStateItems` 也不做过滤 | **实测七个输出面受影响**（详见 §4.4）：提交类 `State`/`rules`/编辑表单/搜索表单/`ListInp`，展示类 columns/详情/导出；`hgexample` 演示模块已被人工打补丁且修补不全，与 MT-01 §3.5「前端不展示、不提交」直接冲突 |
| G2 | 生成器不认识 `account` 维度 | `defaultTenantFields` 无 `AccountId`；`consts` 只有 `TenantId/MerchantId/UserId`（`consts/debris.go:29`），无 `AccountId` | 表含 `account_id` 时既不进白名单、也不隐藏、不按账号隔离 |
| G3 | 归属维度不可声明 | `CurdStep`（`views/curd.go:41`）只有操作开关，无「数据归属域」概念 | 平台级 / 账号级 / 成员级模块只能手写，生成结果一律假设为租户业务表 |
| G4 | 平台级模块缺守卫 | 生成器不产出 `hgorm.RequirePlatformIdentity` | 平台共享表的防越权依赖人工补，`07-closure-audit.md` §2.6 已记录该类事故 |

### 1.4 一个必须前置的运行时事实

`hook.TenantTableGuard`（`hgorm/hook/tenant_guard.go`）对**非平台身份**访问「无 `tenant_id` 且未登记共享」的表一律 fail-closed：

```
多租户隔离：表[...]未登记为共享表且缺少 tenant_id，已拒绝跨租户访问
```

推论：账号域名下「含 `account_id`、不含 `tenant_id`」的表，**即使生成器正确产出代码，运行时也会拒绝租户身份访问**。因此 account 域的落地必须先补运行时能力（见 §5），生成器不能单独先行。

---

## 2. 目标与边界

### 2.1 目标

- 生成器引入**显式数据归属域声明**（`dataScope`），一个模块选一个域，生成期自动决定：归属列处理、写入钩子、读取过滤、唯一性边界、平台守卫、菜单归属、前端可见性。
- 消除 G1：归属列在**提交类表面**（`State`、`rules`、编辑表单、搜索表单）**零出现**；在展示类表面（列表列、详情、导出）默认不出现，仅平台身份可选开启（§4.4 的两级策略）。
- 为 account 域预留完整生成规则，并以「运行时能力探测」保证不会生成出跑不起来的代码。
- 保持现有已生成模块的编译与行为不变。

### 2.2 非目标

- 不改 `hggen/internal/cmd/*`（DAO/Service/Controller 生成属于上游 GoFrame 能力，与归属域无关）。
- 不做「一个模块跨多个域」的混合生成。需要混合时拆成多个模块。
- 不实现账号合并、历史数据清洗。
- 不在生成期执行 DDL 变更（加列/加索引仍由迁移脚本负责）。

---

## 3. 数据归属域模型

### 3.1 三个域（Q3 已定：不设独立 member 域，理由见 §10.3）

| 域 | 语义 | 归属列 | 典型表 |
|---|---|---|---|
| `platform` | 平台统一维护的共享数据 | 无（或仅审计列） | 定时任务、菜单、黑名单、套餐、代码生成配置 |
| `tenant` | 租户内的业务数据，**含成员级数据权限** | `tenant_id`（可叠加 `created_by`/`member_id`） | 订单、商品、公告、我的客户、我的任务 |
| `account` | 跨租户属于全局账号的个人数据 | `account_id` | 我的设备、我的收藏、账号级通知设置、第三方绑定 |

`account` 与 `tenant` 的区别是关键：`tenant` 域的数据随成员关系（租户）切换而切换，成员级收敛由 `FilterAuth` 按角色 `DataScope` 自动完成；`account` 域的数据跨租户跟随自然人，**不随租户切换变化**（与 MT-04 §1.3「钱包/资产仍按成员关系」形成互补）。

### 3.2 每域的生成规则矩阵

| 规则项 | `platform` | `tenant` | `account` |
|---|---|---|---|
| 归属列入 WriteFields 白名单 | 否 | `tenant_id`（+ 既有 `merchant_id/user_id`） | `account_id` |
| 归属列前端可见 | 否 | 否 | 否 |
| 写入归属维护 | 无 | `hook.SaveTenant`（`created_by` 由生成器已自动赋值） | 账号归属填充，组合进 `hook.TenantHooks`（**已实施**，见 §5.2/R1） |
| `Model()` 读取过滤 | 无归属过滤 | `FilterTenant` + `FilterAuth` | `FilterAccount`，**强制 `FilterAuth: false`**（§5.1） |
| 平台守卫 | `RequirePlatformIdentity` | 无 | 无 |
| 唯一性边界 | 全局 | 租户内 | 账号内（**已实施**，见 R4） |
| 菜单权限归属 | 平台专属（登记表） | 租户可授 | 平台专属（登记表，Q1 已定） |
| 导出范围 | 平台全量 | 本租户 / 数据权限范围内 | 本账号 |

`tenant` 域是否叠加成员级过滤，由表字段自动决定（含 `created_by` 或 `member_id` 即生效），生成器不额外产码，但会在 `Model()` 注释中标注该事实（§10.3）。

### 3.3 生成选项声明

在 `CurdOptions` 增加字段（与现有 `options` JSON 同层，向后兼容）：

```go
// views/curd.go
type CurdOptions struct {
    // ...既有字段
    DataScope string `json:"dataScope"` // platform|tenant|account，空值走推断(§6.1)
}

// 归一化后的生成期开关
type CurdStep struct {
    // ...既有字段
    DataScope   DataScope // 归一化结果
    HiddenOwner bool      // 归属列前端隐藏
    OwnerFields []string  // 该域需要维护的归属列（GoName）
}
```

前端 `web/src/views/develop/code/components/BaseInfo.vue` 增加「数据归属域」单选（Naive UI `n-radio-group`），默认值由推断规则给出并标注「自动推断」。

---

## 4. 生成期改造点

### 4.1 字段分类（新增单一事实来源）

在 `views/column_default.go` 替换硬编码列表：

```go
// ownershipColumns 归属列定义：列名 → 所属域
// 生成期与测试共用，避免「后端白名单」与「前端隐藏」两处漂移。
var ownershipColumns = map[string][]string{
    DataScopeTenant:  {"tenant_id", "merchant_id", "user_id"},
    DataScopeAccount: {"account_id"},
}
```

要点：

- **不再用 GoName 列表**（现 `defaultTenantFields` 用 `TenantId`），改为物理列名匹配，避免 `json` 命名风格差异导致漏匹配。
- `merchant_id/user_id` 保留在 `tenant` 域内继续白名单化（现有行为），但**不再参与前端展示**。
- `created_by` 不列入归属列：它由既有逻辑（`curd_generate_input.go:194`、`curd_generate_logic.go:120`）单独处理，且是 `FilterAuth` 的识别字段，放进归属列会被误隐藏，导致数据权限在界面上不可见。
- 归属列判定函数 `IsOwnerColumn(scope, columnName)` 同时供 input 白名单、web 隐藏、唯一性校验三处调用。

### 4.2 input 层

`views/curd_generate_input.go:203` 的判定改为：

```go
if in.options.Step.HiddenOwner && IsOwnerColumn(in.options.Step.DataScope, field.Name) {
    return true  // 进白名单，但不进前端
}
```

`ListInp` 中归属列默认不生成查询条件（现状 `IsQuery` 对 `tenant_id` 为 false 已符合，改为显式断言，防止人工勾选后泄漏到接口入参）。

### 4.3 logic 层

| 域 | `Model()` 生成内容 |
|---|---|
| `platform` | `handler.Model(dao.X, option...)` + 每个写方法首行 `if err = hgorm.RequirePlatformIdentity(ctx, "模块名"); err != nil { return }` |
| `tenant` | 现状不变；若表含 `created_by`/`member_id`，在 `Model()` 注释中标注「数据权限由 FilterAuth 按角色 DataScope 生效」 |
| `account` | `handler.Model(dao.X, handler.Override(option, func(o *handler.Option){ o.AccountOwned = true; o.FilterAuth = false })...)`（依赖 §5.3 的合并函数；**不可**用 `append(option, ...)`，会被 `opt[0]` 语义吞掉） |

`Edit` 新增路径对 `account` 域需显式校验：`account_id` 只能由服务端从 `contexts.GetAccountId(ctx)` 写入，**不得**取自请求体（生成代码中不出现 `in.AccountId = ...`）。

### 4.4 归属列的七个输出面与两级策略

先给实测证据：`server/addons/hgexample` 的演示模块已被人**手工修补**过，说明生成器确实会产出这些字段，且修补不彻底：

| 位置 | 现状 | 说明 |
|---|---|---|
| `web/.../tenantOrder/model.ts:15-16` | 手工删掉 `tenantId`，并留注释「多租户红线」 | 人工补丁，重新生成会被覆盖 |
| 同文件 `:17-18` | **`merchantId`/`userId` 仍在 `State`** | 修补遗漏 → 仍会被前端提交 |
| 同文件 `:135` | `tenantId` 仍在 `columns`，加 `ifShow: userStore.isPlatformView` | 说明**平台视角确实需要看租户号** |
| 同文件 `:45-53` | `rules` 只剩 `money` | 表里 `merchant_id`/`user_id` 均为 `NOT NULL`（`hotgo-pg.sql:130-131`），按 `setDefault` 会置 `Required=true` 并生成必填规则——**此处亦被手工删除**，证明 `rules` 确实会泄漏 |
| `server/addons/hgexample/model/input/sysin/tenant_order.go:114-116` | `ExportModel` 含 `TenantId/MerchantId/UserId` | **导出 Excel 会带出归属列**（此前遗漏） |
| 同文件 `:78-80` | `ViewModel` 直接嵌入 `entity` | 详情接口返回全部实体字段（含归属列） |
| 同文件 `:86-88` | `ListInp` 含 `TenantId/MerchantId/UserId` | 用户勾选「查询」后即出现在入参（此前遗漏） |

结论：**不是四处，是七处**，且其中「平台视角要看归属列」是真实需求，不能用「一律隐藏」处理。改为两级：

| 级别 | 输出面 | 策略 |
|---|---|---|
| **L1 禁止出现**（安全红线：可被提交或误导查询） | `State`（`generateWebModelStateItems`）、`rules`（`generateWebModelRules`）、编辑表单（`generateWebEditFormItem`）、搜索表单（`generateWebModelFormSchemaEach`）、`ListInp` 查询项 | **恒不生成**，与域无关。归属只能由服务端写入，搜索由后端过滤决定 |
| **L2 默认隐藏、可按身份展示** | 列表列（`generateWebModelColumnsEach`）、详情（`generateWebViewItem`）、导出（`ExportModel`）、`ViewModel` | 默认不生成；勾选「平台可见」时生成并附 `ifShow: () => userStore.isPlatformView`（列）/ 平台专属导出模块（Excel） |

`ViewModel` 的特殊处理：它是**接口契约**，删字段会破坏后续可能依赖它的调用方。建议保留 `entity` 嵌入（后端内部需要），但**不生成前端读取路径**；如需彻底收敛，改为显式字段白名单，放在 B 阶段可选项，不阻塞 A。

判定单点：`IsOwnerColumn(scope, field.Name)` + `ownerColumnPolicy(scope, surface)`，所有输出面统一调用，禁止各处自行判断（否则重演「后端隐藏、前端泄漏」）。

### 4.5 实现陷阱：不可通过改 `IsEdit` 来隐藏

看似最省事的做法是在 `setDefaultEdit`/`setDefaultList` 里把归属列置为 `false`，但**会破坏写入链路**：

- `isUpdateOrInsertInputFields`（`curd_generate_input.go:190-206`）依赖 `field.IsEdit` 决定是否进 `InsertFields/UpdateFields`；
- `hook.SaveTenant` 只维护**白名单内出现**的字段；
- 若 `IsEdit=false`，归属列被排除在白名单外 → 写入时 `tenant_id` 落 `0` 或数据库默认值 → **比前端泄漏更严重的归属错乱**。

因此必须保持 `IsEdit` 原值，仅在**渲染层**按 `ownerColumnPolicy` 跳过。现有 `defaultTenantFields` 的「进白名单但不展示」分离设计正是为此，A 阶段只是把它的覆盖面从「白名单」扩到「全部输出面」。

同理，字段重置/同步（`ColumnList`/`ResetColumn`）会重跑 `setDefault`，若把隐藏逻辑写进 `setDefault`，同步后会「复活」；写在渲染层则始终生效。

**UI 层护栏**：`EditMasterCell.vue` 的「编辑」「查询」复选框对归属列应置灰，避免人工勾选后绕过渲染层判定。这是最后一道防线，不能省略——否则用户手滑勾上「查询」，`ListInp` 又会带出归属列。

**`merchant_id/user_id` 的语义补充**：二者由 `SaveTenant` 依据操作者部门关系写入，不是用户可选字段，因此同样归入 L1；但它们在多商户场景下是**有意义的展示信息**，L2 的「平台可见」开关同样适用。

### 4.6 菜单 SQL 与平台专属登记

`source.sql.template` 生成的菜单不含 `tenant_id`（菜单是平台共享数据），本身正确。`platform`/`account` 域的风险在**平台专属登记是否覆盖目录节点**。

先纠正一个易错判断。生成的三层菜单结构（`source.sql.template:24-68`）字段分布是：

| 层级 | type | `name` | `permissions` |
|---|---|---|---|
| 目录 | 1 | `varName` | **空** |
| 页面（列表） | 2 | `varNameIndex` | `/apiPrefix/list`（**非空**） |
| 按钮 | 3 | `/apiPrefix/view` 等 | `/apiPrefix/view` 等 |

结合 `resolveOpenMenuIds`（`logic/sys/tenant.go:543`）的「权限前缀 LIKE」+「tree 子级整词排除」：

- **页面与按钮会被正确排除**——它们的 `permissions` 以 `/apiPrefix/` 开头，命中前缀；按钮作为页面子级再被 tree 匹配排除。
- **目录节点会漏**——`permissions` 为空、`name` 不在硬编码名单，两条判定都不命中，租户侧留下一个**空目录菜单**。

因此生成器按 §10.2 的建议处理：

1. **Preview / Build**：当 `dataScope=platform|account` 且勾选 `genMenuPermissions` 时，检查登记表，任一缺失即**中止生成**并列出缺失项，同时给出**可直接粘贴的 `PlatformOnlyModules` 条目**（含 PermissionPrefix / MenuNames / Reason），用户补登记后重试即可。
2. 生成器**永不自动修改** `consts`。
3. **account 域额外提示**：账号级页面（我的设备、通知设置）语义上属于个人中心，默认不应出现在租户后台菜单树。生成时若 account 域勾选生成菜单，记录 Warning 提示用户确认这是有意为之——不阻断（平台侧管理页确有需要），但避免默认把自然人数据塞进后台菜单。

> 这也意味着登记表不能只存前缀：目录节点只能靠 `name` 精确匹配，`IsPlatformOnlyMenuName` 是必需能力，不是可选项。

---

## 5. 运行时前置条件（account 域）

以下四项是 `dataScope=account` 的硬依赖，缺一不可。本文只列契约，实现另立计划。

| # | 能力 | 现状 | 目标 |
|---|---|---|---|
| R1 | 写入归属维护 | `hook.SaveTenant` 只处理 `tenant/merchant/user` | **已实施**：`hook.fillAccountOwnership`，由 `TenantHooks.Insert/Update` 按表登记分流调用（非独立 `.Hook`，见 §5.2） |
| R2 | 读取隔离 | `FilterTenant` 的 `ScopeModeAccount` 是占位（按平台放行 + Debug 日志，`handler/tenant.go:203`） | **已实施**：`handler.FilterAccount`（ModelHandler，与 `FilterTenant` 在 `handler.Model` 中互斥择一） |
| R3 | 共享表守卫 | `TenantTableGuard` 对「无 `tenant_id` 且未登记」表 fail-closed | **已实施**：`hgorm.RegisterAccountOwnedTable` + 守卫放行已登记账号表 |
| R4 | 唯一性边界 | `tenantUniqueScope` 仅处理 `tenant_id` | **已实施**：`tenantUniqueScope` 对「含 `account_id` 且无 `tenant_id`」的表按 `account_id` 建边界，缺账号 ID 时 fail-closed |

### 5.1 account 域必须关闭 FilterAuth

`handler.FilterAuth`（`hgorm/handler/filter_auth.go:24`）是**按表字段自动触发**的：表含 `created_by`（优先）或 `member_id` 就会挂载，再按「当前角色」的 `DataScope` 过滤。

账号域的语义是「跨租户跟随自然人」，而 `FilterAuth` 用的 `role` 来自**当前激活的成员关系**，属租户内角色。两者叠加会产生矛盾结果：

```
账号 A 在租户1 的角色是「仅自己」 → 看到 created_by=A 的行
账号 A 切到租户2 的角色是「全部」   → 看到全部，包括他人数据
```

同一批账号级数据在不同租户下可见范围不同，等于 account 域被租户角色反向污染，跨租户一致性被破坏。

因此 account 域生成的 `Model()` 必须强制 `FilterAuth: false`，隔离只由 `FilterAccount` 负责；同时建表约定应提示「account 级表不要加 `created_by`，如需操作者审计用 `last_op_by` 之类非 FilterAuth 识别列名」。这一条已列入 §9 风险。

### 5.2 GoFrame 约束：Hook 覆盖 vs Handler 累积

实现 R1/R2 前必须区分 GoFrame 的两种挂载机制，源码依据（gf v2.10.7，与 `server/go.mod` 一致）：

| 机制 | 源码 | 语义 |
|---|---|---|
| `Model.Hook(h)` | `gdb/gdb_model_hook.go:301` `model.hookHandler = h` | **覆盖**：后挂的独占，前一个被静默丢弃 |
| `Model.Handler(hs...)` | `gdb/gdb_model.go:406` `for _, handler := range handlers { model = handler(model) }` | **累积**：依次套用，可共存 |

因此：

- `FilterAccount` 应实现为 `ModelHandler`，与 `FilterTenant` 通过 `handler.Model` 的 `Handler(...)` 依次套用，天然共存。
- 账号归属填充**不能**做成独立钩子再让业务 `.Hook(hook.SaveAccount)`——那会顶掉 `hook.TenantHooks`（共享表守卫 + Select 兜底审计）。正确做法是在 `hook.TenantHooks.Insert/Update` 内部按「表是否账号归属」分支调用填充函数，与 `SaveTenant` 并列。
- 仓库已有两道防线，新增代码必须继续满足：`hook/no_hook_override_test.go` 的静态扫描（`handler.Model(...)` 后 400 字符窗口内不得出现非白名单 `.Hook(`），以及 `TenantHooks` 作为唯一合法组合器的注释约定。
- 生成器模板中已有的 `mod.Hook(hook.MemberSummary)` 是安全的，因为 `MemberSummary` 内部先串联 `TenantHooks.Select`。新增模板逻辑必须沿用「钩子内部自串联」模式，不得产出裸 `.Hook(...)`。

### 5.3 handler.Option 只读首元素（生成代码的易错点）

`handler.Model` 的签名只取第一个 option：

```go
func Model(m *gdb.Model, opt ...*Option) *gdb.Model {
    if len(opt) > 0 { option = opt[0] } else { option = DefaultOption }
    ...
}
```

因此 §4.3 里 `append(option, &handler.Option{AccountOwned: true, FilterAuth: false})` 这种写法**是错的**：调用方只要传了自己的 option，追加的那个就被静默忽略，`FilterAuth` 仍是 true，§5.1 的修复失效。

B 阶段已提供合并函数（当前实现位于 `server/internal/library/hgorm/handler/handler.go`），生成代码统一用它：

```go
// server/internal/library/hgorm/handler/handler.go
// Override 返回以 base 为基础、按位覆盖的副本；只处理本函数关心的字段。
func Override(opt []*Option, fn func(*Option)) []*Option {
    base := DefaultOption
    if len(opt) > 0 && opt[0] != nil {
        cp := *opt[0]
        base = &cp
    }
    fn(base)
    return []*Option{base}
}
```

生成结果：

```go
return handler.Model(dao.X.Ctx(ctx), handler.Override(option, func(o *handler.Option) {
    o.AccountOwned = true
    o.FilterAuth = false
})...)
```

这样既不改调用方切片，也不会被 `opt[0]` 语义吞掉。

**能力探测**：生成器在 `dataScope=account` 时检测 R1～R4 与 `handler.Override` 是否就绪（实际实现位于 `server/internal/library/hggen/views/curd_data_scope.go` 的 `AccountScopeSupported()`，当前基线返回 true）；若探测未就绪则**拒绝生成**并提示缺失项，而不是生成出「写 `account_id=0`、读不隔离」的代码。

---

## 6. 兼容与迁移

### 6.1 旧配置推断（一个发布周期内）

`options.dataScope` 为空时按表结构推断，并在预览页显著提示「自动推断，请确认」：

| 表结构 | 推断结果 |
|---|---|
| 含 `account_id`，不含 `tenant_id` | `account`（运行时已就绪；若能力探测未就绪则**降级为拒绝**并提示） |
| 含 `tenant_id` | `tenant` |
| 无归属列且已登记共享表 | `platform` |
| 无归属列且未登记共享表 | **拒绝生成**，要求显式选择或先登记共享表 |

最后一行是 fail-closed 的体现：旧实现在这种情况下会生成「看起来能用、实际越权」的模块。

### 6.2 存量产物

- 已生成并提交的代码不重写，不受影响。
- 重新生成同一模块时按新规则覆盖，属于预期行为；升级说明需提示「重新生成前先 diff，归属列相关变更需人工复核」。

### 6.3 兼容开关

`hg_sys_gen_codes` 是共享表 + 平台守卫，无租户列，配置存储本身无需迁移。新增的 `dataScope` 落在既有 `options` JSON 内，无需 DDL。

---

## 7. 实施拆解

| 阶段 | 内容 | 主要文件 | 依赖 |
|---|---|---|---|
| **A0. 登记表收敛** | 平台专属清单合并为 `PlatformOnlyModules`（前缀 + 菜单名 + 理由），修掉 `package.go:303` 死代码，`resolveOpenMenuIds` 改用统一入口 | `consts/tenant.go`、`logic/sys/tenant.go`、`logic/sys/package.go` | 无（可独立先做） |
| **A. 修漏（可独立上线）** | G1 前端隐藏 + G2 把 `account_id` 纳入归属列识别 + **七个输出面统一判定（L1/L2 两级）** + 快照测试 | `column_default.go`、`curd_generate_web_model.go`、`curd_generate_web_edit.go`、`curd_generate_web_view.go`、`curd_generate_input.go`、`curd_generate_input_tenant_test.go` | 无 |
| **B. 域声明** | `dataScope` 选项、推断规则、`CurdStep` 扩展、平台守卫生成、`handler.Override` 合并函数、登记表校验（Preview 提示 / Build 拒绝）、前端单选 | `curd.go`、`hgorm/handler/handler.go`、`BaseInfo.vue`、`model.ts`、`logic.go.template` | A + A0 |
| **C. 账号运行时** | R1～R4 + 能力探测 + §5.1 `FilterAuth` 关闭 + §5.2 Hook/Handler 语义约束 + §5.3 Option 合并 | `hgorm/hook/account.go`、`hgorm/handler/account.go`、`hgorm/dao.go`、`hgorm/hook/tenant_guard.go`、`consts` | 独立计划 |
| **D. 端到端** | 账号域 demo 表生成 + 隔离用例 | `views/*_test.go`、`scripts/test-tenant.sh` | B+C |

建议顺序：**A 与 A0 先合入**（前者修复真实前端泄漏，后者修掉平台专属登记的真实缺陷，两者互不依赖、均可独立上线）；B 依赖两者；C 可并行；C 完成后打开 D。

---

## 8. 测试方案

### 8.1 单元（生成器，无需数据库）

1. **归属列分类**：三域分别断言 `IsOwnerColumn` 命中/不命中；特别断言 `created_by` **不**被判为归属列（否则 FilterAuth 字段被误隐藏）。
2. **写入白名单**：扩充现有 `TestTenantFieldsInWriteWhitelist`，覆盖 `account` 域，并保留「关联表不白名单化」的既有断言。
3. **前端零泄漏**（新增，G1 的回归防线）：构造含归属列字段，按 §4.4 的两级策略断言——
   - L1 五个面（`State`/`rules`/编辑表单/搜索表单/`ListInp`）**恒不含**归属列，任何域都一样；
   - L2 四个面（columns/ViewItem/ExportModel/ViewModel）默认不含，开启「平台可见」后含且带 `isPlatformView` 守卫。
4. **模板快照**：对同一张表按三域各生成一次，比对 logic 模板中 `Model()` / 平台守卫行 / `FilterAuth` 开关是否符合 §4.3。
5. **登记表校验**：构造未登记的 `platform` 域模块，断言 Build 被拒绝且列出缺失项；已登记则放行。
6. **Option 合并**（§5.3）：单测 `handler.Override`——传入自定义 option 时能保留其字段并覆盖 `FilterAuth`；不修改入参切片。

### 8.2 集成（需数据库）

- 建一张 `account` 域 demo 表，走完整生成流程，跑：
  - 账号 A 新增数据 → 账号 A 可见；
  - 账号 A 切换租户后仍可见（跨租户跟随账号）；
  - 账号 B 不可见、不可改、不可删；
  - 客户端伪造 `accountId` 提交被忽略；
  - **同一账号在「仅自己」角色租户与「全部」角色租户下看到的数据集一致**（验证 §5.1 的 FilterAuth 关闭确实生效）。
- `platform` 域 demo：租户身份调用任一写接口必须被 `RequirePlatformIdentity` 拒绝。

### 8.3 回归门禁

- `go test ./internal/library/hggen/...` 全绿；
- `go test ./internal/library/hgorm/...` 全绿（A0 触及 consts 与 tenant 逻辑）；
- 现有 `bash scripts/test-tenant.sh --fresh` 断言基线（983，历史归档值 615）不减少；门禁统一 `bash scripts/verify.sh --fast` / `--full --json`；
- `pnpm build` 通过（生成器前端改动）。

---

## 9. 风险

| 风险 | 说明 | 缓解 |
|---|---|---|
| 推断误判 | 旧配置表结构不典型时推断出错误域 | 预览页强制确认；未登记且无归属列直接拒绝 |
| 生成期静默改全局常量 | 自动往平台专属清单写前缀会改变全平台授权 | 见 §10 Q2 结论：不改常量，Build 期 fail-closed |
| account 域与 FilterAuth 冲突 | 账号表若含 `created_by`，会被租户角色 DataScope 反向污染，破坏跨租户一致性 | 生成期强制 `FilterAuth: false`；建表约定避免 `created_by`（§5.1） |
| 插件场景 | 插件模块的归属域与主模块一致，但插件不得 import 主模块之外的插件 | 复用主模块 `handler/hook`，生成器不改插件隔离规则；addon 的 `ApiPrefix = addonName/varName`，平台域判定需排除，防止把租户业务模块误标为平台专属 |
| 重新生成覆盖 | 手工改动会被覆盖（`hgexample/tenantOrder` 已有手工补丁，重新生成会丢失） | 文档提示 + 生成前 diff；A 阶段合入后该模块可按新规则重新生成并删除补丁 |
| `handler.Option` 单元素语义 | `Model(opt...)` 只用 `opt[0]`，追加式写法会被静默忽略 | 统一用 `handler.Override`（§5.3）；纳入工具函数单测 |
| L2「平台可见」误开 | 租户身份本不该看到归属列，若开关默认开或守卫写成 `!isTenantDept` 外的条件，会泄漏 | 默认关闭；守卫固定为 `userStore.isPlatformView`（已存在且有语义）；快照测试锁定 |

---

## 10. 决策记录

### 10.1 Q1 —— account 域菜单归属（已定：平台专属）

**结论：`dataScope=account` 的菜单按平台专属处理**，纳入 §10.2 的平台专属登记表。

理由：账号级页面（我的设备、通知设置）语义上属于自然人，不属于任何租户；若落进租户后台菜单树并被授予租户角色，等于让租户管理员决定「自然人跨租户数据」的可见性，模型上是错的。同时按 Q2 结论，登记表要同时覆盖权限前缀与页面菜单名，避免只登记前缀导致目录/页面节点漏网。

### 10.2 Q2 —— 平台专属清单：自动写入 vs 只告警（建议：都不采用，改为 Build 期 fail-closed）

先纠正一个前提：**平台专属事实上散落在四处**，不是一处常量：

| # | 机制 | 位置 | 覆盖对象 |
|---|---|---|---|
| a | `PlatformOnlyPermissionPrefixes`（9 个前缀） | `consts/tenant.go:47` | 带 `permissions` 的菜单/按钮（路径前缀匹配） |
| b | `IsPlatformOnlyPermission` | `consts/tenant.go:60` | a 的包装，仅 `package.go:303` 调用 |
| c | 硬编码菜单名 `system_tenant` | `logic/sys/tenant.go:597` | **`permissions` 为空的页面级菜单** |
| d | 逐模块手写 `RequirePlatformIdentity` | 7 个 logic 文件 | 逻辑层守卫 |

**实测到的缺陷**：`package.go:303` 的 `consts.IsPlatformOnlyPermission(r.Name)` 对「`permissions` 为空的菜单」**是死代码**。该类菜单行 `name='system_tenant'`、`permissions=''`（种子 SQL `hotgo.sql:5948`），而前缀是 `/tenant/` 这种带斜杠形式，`'system_tenant'` 不以 `/tenant/` 开头 → 返回 false；`r.Permissions` 为空更不会命中。带权限的按钮行（`name='/tenant/list'`）能命中，所以问题只暴露在空权限菜单上。这类菜单目前**只靠 c 的硬编码名单**兜住。

推论（对生成器的直接影响，见 §4.6 的字段核对）：生成模块的**页面与按钮**因带 `permissions` 会被前缀正确排除；但**目录节点** `permissions` 为空、`name='varName'`，既不在 c 的名单里也命中不了前缀，**会作为空目录残留在租户菜单中**。运行时守卫生效时它不是提权，但属于可见的功能泄漏与明确的 bug。

**两个选项的权衡：**

| | 自动写入 `consts` | 只告警 |
|---|---|---|
| 漏配风险 | 无 | 高（§2.6 的事故正是「人漏了」） |
| 影响面 | 生成器直接改「全局授权边界」常量；前缀推导一旦出错（尤其 addon 的 `addonName/varName` 形式）会把租户业务模块误标为平台专属，**全平台租户同时失去访问** | 无副作用 |
| 生效时机 | `consts` 编译进二进制，生成后需重启才生效；且 Preview（只读）无法反映 | 无此问题 |
| 工程性质 | 生成器目前只写**新文件**，改手写 Go 文件是新行为（幂等、格式、并发） | 无新增机制 |
| 可审计性 | 安全边界变更混在「点生成」里，diff 不显眼 | 人工 diff 明确 |

**建议：两者都不选，改为「预览告警 + 构建拒绝」（fail-closed）。**

1. 生成器在 `dataScope=platform|account` 且勾选 `genMenuPermissions` 时，推导本模块的权限前缀（`/<apiPrefix>/`）与两个菜单名（`varName`、`varNameIndex` 及按钮名）。
2. **Preview**：只提示「以下条目需登记，否则开通租户会泄漏页面菜单」，并给出可直接粘贴的代码片段——不阻断，保证能看生成结果。
3. **Build**：查 `consts` 登记表，缺任何一条即**中止生成**并列出缺失项。用户补登记、重启、再生成。
4. 生成器**永不自动修改** `consts`。

配套前置重构（建议独立小步 A0，与生成器解耦）：

```go
// consts/tenant.go —— 单一登记表，同时承载权限前缀与菜单名
type PlatformOnlyModule struct {
    PermissionPrefix string   // "/myDevice/"
    MenuNames        []string // {"myDevice", "myDeviceIndex"}
    Reason           string
}
var PlatformOnlyModules = []PlatformOnlyModule{ /* 9 个既有项 + system_tenant */ }
func IsPlatformOnlyPermission(p string) bool // 前缀匹配
func IsPlatformOnlyMenuName(n string) bool   // 新增，名字精确匹配
```

收益：修掉 `package.go:303` 的死代码；把 c 的硬编码名单并入登记表；`resolveOpenMenuIds` 与套餐授权用**同一张表**；生成器只需查这张表。这三处目前是同源声明的「半实现」，A0 之后才真正同源。

### 10.3 Q3 —— `member` 域是否独立（建议：不独立）

**关键事实：`member` 域与 `tenant` 域的生成产物逐字节相同。**

理由是链路已经全自动，不需要声明：

1. `handler.FilterAuth`（`filter_auth.go:24`）按**表字段**自动触发：含 `created_by` 就用它，否则用 `member_id`，再按 `role.DataScope` 收敛。
2. 生成器已自动处理归属写入：`isUpdateOrInsertInputFields`（`curd_generate_input.go:194`）特判 `CreatedBy` 进 `InsertFields`、`UpdatedBy` 进 `UpdateFields`，`generateLogicEdit`（`curd_generate_logic.go:120`）自动产出 `in.CreatedBy = contexts.GetUserId(ctx)`。
3. 因此一张「`tenant_id` + `created_by`」的表，在 `dataScope=tenant` 下已经具备成员级数据权限，**无需任何额外生成逻辑**。

新增 `member` 枚举的净收益只有一个：生成配置里语义更直观。净成本有三项：
- 多一条代码路径，且它与 `tenant` 的输出完全相同，等于用两个值表达同一件事；
- 暗示运行时存在「成员域 vs 租户域」的区分，而实际不存在，后续维护者会按错误的心智模型改代码；
- 同构表容易被人为选成不同域，产生无语义差异却难以解释的配置漂移。

**建议：保持三域（`platform` / `tenant` / `account`）**。改为在生成期做「自动提示」而非新增枚举：当 `tenant` 域的表含 `created_by` 或 `member_id` 时，在生成的 `Model()` 注释里写明「本表含 created_by，数据权限已由 FilterAuth 按角色 DataScope 自动生效」，让意图在产物里可见。

**重新评估的触发条件**（任一条出现再考虑独立，不要提前设计）：
- 需要「列表默认只看自己」而**不受**角色 `DataScope` 影响（当前 `FilterAuth` 一定走角色配置，做不到无条件收敛）；
- 出现成员级钱包/积分表，需要不同于租户表的写入钩子；
- 需要把 `member_id`/`created_by` 从列表、导出中默认隐藏（当前它们是可见列，`IsList=true`）。

> 附带说明：`FilterAuth` 在角色查询失败与未知 `DataScope` 时调用 `g.Log().Panic`（`filter_auth.go:69`、`:105`）。生成代码默认挂载它，属于既有行为，本次不改；但若将来对 `member` 域做「降级放行」，必须避开这条 panic 路径。

### 10.4 Q4 —— 平台超管是否可跨账号只读（仍待定）

账号域数据是否允许平台超管跨账号只读（运维排查）？若允许，需要在 `CrossTenant` 之外定义第三种审计口径（按 `account_id` 而非 `tenant_id` 记录）。当前不建议开放：账号级数据（设备、收藏、通知设置）排查价值低，开放即扩大数据面。等出现真实运维诉求再议。
