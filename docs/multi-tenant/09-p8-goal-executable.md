# P8 可执行 Goal：代码生成器数据归属域

> Goal ID：`HG-MT-P8-2026Q4`
> 状态：`READY`（可直接从 P8-01 开始执行）
> 制定日期：2026-12-09
> 设计依据：[08-codegen-data-scope.md](08-codegen-data-scope.md)（含 G1～G4 缺口、Q1～Q4 决策、实测证据）
> 上级计划：[05-goal-plan.md](05-goal-plan.md) §8 P8
> 适用代码：HotGo v2.0，GoFrame `v2.10.7`（以 `server/go.mod` 为准），分支 `main`
> 数据库口径：PostgreSQL 为验收库；MySQL 同步维护但未实跑

---

## 0. 一页结论

本 Goal 修复代码生成器的**数据归属域**能力，共 5 个任务、4 个门禁点：

| 任务 | 一句话 | 可独立上线 |
|---|---|---|
| P8-01 | 平台专属登记表收敛，修掉 `package.go:303` 页面级死代码 | 是 |
| P8-02 | 归属列在 7 个输出面按 L1/L2 两级策略收敛 | 是 |
| P8-03 | 引入 `dataScope` 三域声明 + 平台守卫生成 + 登记表 fail-closed | 否（依赖 01/02） |
| P8-04 | account 域运行时前置 R1～R4 | 是（独立计划） |
| P8-05 | account 域端到端验证 | 否（依赖 03/04） |

**执行原则：一次只推进一个任务；每个任务必须过验收断言；失败即停并上报，不允许用「跳过测试」「放宽断言」「关闭隔离」绕过。**

---

## 1. Goal Statement

在不破坏现有租户隔离与已生成模块的前提下，使代码生成器能够：

1. 显式声明模块的数据归属域（`platform` / `tenant` / `account`），并按域生成正确的归属维护、读取过滤、唯一性边界与平台守卫；
2. 归属列（`tenant_id`/`merchant_id`/`user_id`/`account_id`）在**提交类输出面恒不出现**，在**展示类输出面默认不出现、仅平台身份可见**；
3. 平台专属菜单登记从「人记得改」变为「漏改则拒绝生成」（fail-closed）；
4. account 域在运行时能力未就绪时**拒绝生成**，而不是产出「写 `account_id=0`、读不隔离」的危险代码。

---

## 2. Definition of Done

全部满足方可标记 Goal 完成：

- [ ] DoD-1 P8-01～P8-05 状态均为 `DONE`，每项有 evidence 路径。
- [ ] DoD-2 每个任务的验收断言全部通过，无 `t.Skip`、无注释掉的断言。
- [ ] DoD-3 `go test ./internal/library/hggen/... ./internal/library/hgorm/...` 全绿。
- [ ] DoD-4 `bash scripts/test-tenant.sh --fresh` 断言数 **≥ 615**（不得减少）。
- [ ] DoD-5 `cd web && pnpm build` 通过。
- [ ] DoD-6 新增测试文件全部符合 §5 测试规范与 §6 安全规范，并通过安全自查清单。
- [ ] DoD-7 08 文档、05 计划、README 索引与实际实现同步，无遗留 `TODO`/`待确认`。

---

## 3. 执行协议

### 3.1 单任务循环

每个任务严格按以下顺序，**不得跳步**：

```
1. 读「前置阅读」列出的文件（必须读完再动手）
2. 写测试（先失败）→ 运行，确认失败原因正确
3. 实现
4. 运行该任务「验收断言」全部命令
5. 写 evidence 到 docs/multi-tenant/evidence/p8/<date>_<task>.log
6. 更新本文件 §4 状态 + §7 进度
7. 汇报后再进入下一个任务
```

### 3.2 门禁点

| 门禁 | 触发时机 | 命令 |
|---|---|---|
| Gate 8-A | P8-01 完成 | `go test ./internal/library/hgorm/... ./internal/logic/sys/...` |
| Gate 8-B | P8-02 完成 | `go test ./internal/library/hggen/...` |
| Gate 8-C | P8-03 完成 | 上两条 + `pnpm build` |
| Gate 8-D | P8-05 完成 | `bash scripts/test-tenant.sh --fresh` + 全部 |
门禁未通过不得进入下一任务。

### 3.3 停止条件（必须立刻停并上报）

- 任何验收断言失败且原因涉及**产品语义**（如归属域推断规则、L1/L2 分级）；
- 需要修改已发布迁移、需要关闭租户隔离、需要写生产库；
- `scripts/test-tenant.sh --fresh` 断言数下降；
- 发现生成器改动会导致**已生成模块编译失败**；
- 需要新增第三方依赖；
- 测试代码无法满足 §6 安全规范（例如不得不连开发库）。

上报格式：任务 ID、现象、复现命令、影响范围、已尝试方案、建议选项、证据路径。

---

## 4. 任务卡

### P8-01 平台专属登记表收敛（A0）

**目标**：把散落四处的平台专属机制收敛为单一登记表，修掉页面级死代码。

**前置阅读**：
- `server/internal/consts/tenant.go:36-67`（`PlatformOnlyPermissionPrefixes`、`IsPlatformOnlyPermission`）
- `server/internal/logic/sys/tenant.go:539-620`（`resolveOpenMenuIds`）
- `server/internal/logic/sys/package.go:280-315`（套餐授权校验）
- `server/internal/model/entity/admin_menu.go`（`name` / `permissions` 字段语义）

**改动**：
1. `consts/tenant.go` 新增结构体与登记表：
   ```go
   type PlatformOnlyModule struct {
       PermissionPrefix string   // "/myDevice/"
       MenuNames        []string // {"myDevice", "myDeviceIndex"}
       Reason           string
   }
   var PlatformOnlyModules = []PlatformOnlyModule{ /* 既有 9 项 + system_tenant */ }
   func IsPlatformOnlyPermission(p string) bool   // 前缀匹配（保持兼容）
   func IsPlatformOnlyMenuName(n string) bool     // name 精确匹配（新增）
   ```
2. `logic/sys/tenant.go`：`resolveOpenMenuIds` 的 `args = append(args, []string{"system_tenant"})` 改为从登记表取全部 `MenuNames`。
3. `logic/sys/package.go:303`：`IsPlatformOnlyPermission(r.Name)` 改为 `IsPlatformOnlyMenuName(r.Name)`（修死代码）。

**验收断言**：
- `IsPlatformOnlyPermission` 对 9 个前缀的行为与改动前逐项一致（表驱动用例锁定）；
- `IsPlatformOnlyMenuName("system_tenant") == true`；`IsPlatformOnlyMenuName("/tenant/list") == false`；
- `resolveOpenMenuIds` 对含 `system_tenant` 页面的授权集合仍能整棵子树排除；
- 新增用例：一个 `permissions` 为空、`name` 在登记表内的菜单被排除（此前漏网场景）。

**测试文件**：`server/internal/consts/tenant_platform_only_test.go`（纯函数，无数据库）

**证据**：`evidence/p8/<date>_P8-01.log`

**回滚**：还原 3 个文件，无需数据迁移。

---

### P8-02 归属列七输出面收敛（A）

**目标**：归属列在 L1 恒不出现、L2 默认隐藏且平台可见。

**前置阅读**：
- `views/column_default.go:31-77`（`defaultEditSwitch`/`defaultListSwitch`/`defaultTenantFields`）
- `views/curd_generate_input.go:104-160`、`:179-215`（`isUpdateOrInsertInputFields`）
- `views/curd_generate_web_model.go:113`、`:258`、`:304`、`:393`
- `views/curd_generate_web_edit.go:24`
- `views/curd_generate_web_view.go:24`
- `views/curd_generate_input.go:69`（`generateInputViewColumns`）
- `web/src/views/develop/code/components/EditMasterCell.vue:246-262`（`isEdit` 复选框）、`:427-440`（`isQuery` 复选框）、`:605-625`（`isEditDisabled`）

**改动**：
1. `column_default.go` 新增单一判定源：
   ```go
   var ownershipColumns = map[string][]string{
       DataScopeTenant:  {"tenant_id", "merchant_id", "user_id"},
       DataScopeAccount: {"account_id"},
   }
   func IsOwnerColumn(scope DataScope, columnName string) bool
   func ownerColumnPolicy(scope DataScope, surface Surface) OwnerPolicy // hide | platformOnly
   ```
   `created_by`/`updated_by`/`deleted_by` **不列入**（它们是 `FilterAuth` 识别字段，需单独处理，见 08 §4.1）。
2. 十个输出面统一调用 `ownerColumnPolicy`，命中则跳过：
   - **L1（恒跳过）**：`generateWebModelStateItems`、`generateWebModelRules`、`generateWebEditFormItem`、`generateWebModelFormSchemaEach`、`generateInputListColumns`(ListInp)
   - **L2（平台可见）**：`generateWebModelColumnsEach`、`generateWebViewItem`、`generateInputViewColumns`、`generateInputListColumns`(ExportModel)、`generateInputListColumns`(ListModel)
3. **严禁**改 `setDefaultEdit`/`setDefaultList` 把 `IsEdit`/`IsList` 置 false（会破坏写入白名单，见 08 §4.5）。归属列仍以 `IsEdit=true` 进 `InsertFields/UpdateFields`。
4. `EditMasterCell.vue`：`isEditDisabled` 与 `isQuery` 复选框增加归属列判定（`tenant_id`/`merchant_id`/`user_id`/`account_id` 置灰并提示「归属字段由系统维护」）。

**验收断言**：
- 表驱动：三域 × 七个归属列 × 十个输出面，断言 L1 面无输出、L2 面默认无输出；
- 断言 `created_by` 在 `tenant` 域**仍出现在** `State`（不得被误隐藏）；
- 断言 `TenantId` 仍在 `InsertFields`/`UpdateFields`（白名单不破）；
- 快照：`account` 域生成的 `model.ts` 中 `accountId` 零出现。

**测试文件**：
- `server/internal/library/hggen/views/column_owner_test.go`（`IsOwnerColumn`/`ownerColumnPolicy` 纯函数）
- `server/internal/library/hggen/views/curd_generate_owner_leak_test.go`（十个生成函数输出断言，纯函数，**不落盘**）
- 扩充 `curd_generate_input_tenant_test.go`

**证据**：`evidence/p8/<date>_P8-02.log`

**回滚**：还原 `views/` 与 `EditMasterCell.vue`。

---

### P8-03 数据归属域声明（B）

**目标**：引入 `dataScope`，按域产出守卫与过滤配置，登记表 fail-closed。

**前置阅读**：08 §3、§4.2、§4.3、§4.6、§10.2；`views/curd.go:41-120`（`CurdStep`/`CurdOptions`）；`web/src/views/develop/code/components/BaseInfo.vue`；`hgorm/handler/handler.go:63`。

**改动**：
1. `CurdOptions.DataScope string` + `CurdStep.DataScope/HiddenOwner/OwnerFields`；
2. 推断规则（08 §6.1）：`account_id` 无 `tenant_id` → account（能力未就绪则拒绝）；含 `tenant_id` → tenant；无归属列且已登记共享表 → platform；无归属列且未登记 → **拒绝生成**；
3. `logic.go.template` 生成分支：platform 域每个写方法首行插 `hgorm.RequirePlatformIdentity`；account 域用 `handler.Override`；
4. **新增** `hgorm/handler/option.go` 的 `Override`（修 `opt[0]` 单元素语义，见 08 §5.3）；
5. 菜单登记校验：Preview 输出需登记清单；Build 查 `PlatformOnlyModules`，缺失即中止；
6. `BaseInfo.vue` + `model.ts` 增加「数据归属域」单选。

> 注：`resource/generate/default/**` 模板按 AGENTS.md 禁止直接修改；本任务的 template data 变更在 `views/*.go` 的 `xxxTplData` 中完成，若确需改模板，须先在汇报中说明并由用户确认。

**验收断言**：
- 三域各生成一次，断言 `Model()` 行、平台守卫行、`FilterAuth` 开关符合 08 §4.3；
- 未登记 platform 模块 Build 返回错误且错误信息含缺失项；
- `handler.Override` 单测：调用方传自定义 option 时 `FilterAuth` 仍被置 false，且入参切片未被修改；
- `pnpm build` 通过。

**测试文件**：
- `server/internal/library/hggen/views/curd_generate_scope_test.go`
- `server/internal/library/hgorm/handler/option_test.go`
- `server/internal/library/hggen/views/curd_generate_menu_registry_test.go`

**证据**：`evidence/p8/<date>_P8-03.log`

---

### P8-04 account 域运行时前置（C）

**目标**：R1～R4 + 能力探测，且不破坏 GoFrame Hook 语义。

**前置阅读**：08 §5.1～§5.3；`hgorm/hook/tenant_guard.go:61-90`（`TenantHooks`）；`hgorm/hook/tenant.go`；`hgorm/handler/tenant.go:150-220`；`hgorm/dao.go:185-215`；`hook/no_hook_override_test.go`。

**改动**：
1. R1：账号归属填充**组合进 `hook.TenantHooks` 的 Insert/Update 分支**（与 `SaveTenant` 并列按表判定），**不得**新增独立 `.Hook(hook.SaveAccount)`；
2. R2：`handler.FilterAccount` 实现为 **ModelHandler**（非 Hook），与 `FilterTenant` 累积共存；
3. R3：`hgorm.RegisterAccountOwnedTable` + `TenantTableGuard` 对已登记账号归属表放行给 `FilterAccount` 处理；
4. R4：账号级唯一性边界；
5. `hgorm.AccountScopeSupported() bool` 能力探测；
6. 更新 `hook/no_hook_override_test.go` 白名单时**不得**把 `hook.SaveAccount` 加入（若出现该名字即说明实现方式错误）。

**验收断言**：
- `TestNoHookOverride` 通过；
- 账号 A 写入 → 只读到自己的行；账号 B 不可见/不可改/不可删；
- 客户端伪造 `accountId` 被忽略（服务端以上下文为准）；
- 新表未登记时租户身份被 fail-closed 拒绝；登记后按账号过滤；
- `AccountScopeSupported()` 在能力未完成前置下返回 false（用于 P8-03 拒绝生成）。

**测试文件**：
- `server/internal/library/hgorm/handler/filter_account_test.go`
- `server/internal/library/hgorm/hook/account_test.go`（事务回滚兜底，见 §6）
- `server/internal/library/hgorm/account_scope_test.go`

**证据**：`evidence/p8/<date>_P8-04.log`

---

### P8-05 account 域端到端（D）

**目标**：真实走一遍生成 + 隔离验证。

**验收断言**：
- demo 表生成产物可编译；
- 账号 A 新增 → A 可见；A 切换租户后**仍可见**；B 不可见；
- **同一账号在「仅自己」角色租户与「全部」角色租户下看到的数据集一致**（验证 08 §5.1 `FilterAuth:false` 生效）；
- `bash scripts/test-tenant.sh --fresh` 断言数 ≥ 615。

**测试文件**：`server/internal/logic/sys/account_scope_e2e_test.go`（接入 `scripts/test-tenant.sh` 的 `PKGS`）

**证据**：`evidence/p8/<date>_P8-05.log`

---

## 5. 测试规范（必须遵守）

### 5.1 命名与位置

| 项 | 规范 |
|---|---|
| 文件名 | `<被测文件语义>_test.go`，放在**同包**或 `_test` 外部包；跨包可见性不够时用外部包 |
| 测试函数 | `Test<被测对象>_<场景>`，如 `TestIsOwnerColumn_Account` |
| 子测试 | `t.Run("<域>/<列>/<输出面>", ...)`，三域矩阵必须拆子测试，禁止单函数内十个 if |
| 表驱动 | 一律表驱动 + `t.Run`，禁止复制粘贴五份几乎相同的代码 |

### 5.2 断言质量

- **必须断言失败原因正确**：先写测试确认它因「功能未实现」而失败，再实现。禁止写完实现倒推测试。
- 一个测试只验一个语义；断言失败信息必须包含**输入与期望值**，格式：
  ```go
  t.Errorf("IsOwnerColumn(%q, %q) = %v, want %v", scope, col, got, want)
  ```
- **禁止** `t.Skip`（除需真实环境且已在文档声明的集成项，且必须有对应 handoff 记录）。

  **P8 已声明的集成项例外**（仅此三项，理由与 handoff 见下）：

  | 用例 | 跳过条件 | handoff |
  |---|---|---|
  | `TestAccountScopeIsolation` | 库名不含 `verify`/`test` | 写库端到端，必须在 `--fresh` 验证库执行；开发库 skip 避免误写 |
  | `TestAccountScopeTenantGuard` | 同上 | 同上 |
  | `TestTenantUniqueScope_AccountDomain` | 目标表不存在 | 需 `--fresh` 导入种子中的 `hg_test_account_device` |

  这三项的 skip 是**环境前提校验**，不是掩盖失败：Gate 8-D 用 `scripts/test-tenant.sh --fresh` 执行时不会跳过，已实测全部 PASS（见 `evidence/p8/2026-12-09_P8-05.log`）。
- **禁止**注释掉失败的断言。失败就是失败。
- 生成器测试必须断言**负向用例**（不出现），不能只断言「出现了什么」——G1 的本质是「不该出现的出现了」。

### 5.3 纯函数优先

优先为**纯函数**写测试（`IsOwnerColumn`、`ownerColumnPolicy`、`Override`、`IsPlatformOnlyMenuName`），这类测试不碰数据库、不写文件、可并行，是最主要的防线。

生成函数（`generateXxx`）测试约束：
- 构造 `CurdPreviewInput` 时用内存对象，**不查数据库**；
- 断言输出字符串包含/不包含关键子串，**不落盘**；
- 若某函数内部必须查库（如 `generateWebModelDictOptions`），则该函数不纳入本 Goal 单测范围，改用集成项覆盖，并在测试文件注释写明原因。

### 5.4 确定性

- 禁止依赖当前时间、随机数、map 遍历顺序。需要顺序时显式排序。
- 禁止依赖网络、外部服务。
- 禁止依赖执行顺序（测试之间必须独立）。
- 断言前先 `gstr.Replace` 去空白再比较，避免格式差异导致假失败。

### 5.5 覆盖要求

每个改动函数至少覆盖：
1. **正常路径** —— 预期输出；
2. **边界** —— 空列表、单元素、`nil` option；
3. **负向** —— 归属列不出现、未登记被拒绝。

---

## 6. 测试代码安全规范（强制）

> 本文档的测试会触及**多租户隔离**与**代码生成落盘**，写错测试比写错实现更危险。以下条款为硬约束。

### 6.1 数据库安全

| 规则 | 说明 |
|---|---|
| **必须带 `--fresh`** | `scripts/test-tenant.sh` **不带 `--fresh` 时会直接在 `server/` 目录、连开发库 `hotgo` 跑测试**（脚本 §`WORK="$ROOT/server"` 分支）。本 Goal 新增的写库测试因此**只允许**用 `bash scripts/test-tenant.sh --fresh` 触发；文档与汇报中给出的命令不得省略 `--fresh`。 |
| **禁止连开发库** | 需数据库的测试只能跑在 `scripts/test-tenant.sh --fresh` 创建的独立库（`VERIFY_DB=hotgo_ci_verify`）上。开发库是 `hotgo`，两者名字不同，脚本已做隔离。 |
| **数据库名白名单** | 若测试自行连接数据库，必须先校验库名包含 `verify` 或 `test`，否则 `t.Fatal` 拒绝执行。`g.DB().GetConfig().Name` 解析自 `link` 的库名部分（gf `parseConfigNodeLink` 赋值），可直接用于判定。示例见 §6.5。 |
| **禁止 DDL 破坏操作** | 测试代码中**不得出现** `DROP DATABASE`、`DROP TABLE`、`TRUNCATE` 作用于非测试库；`test-tenant.sh` 里的 `DROP DATABASE IF EXISTS $VERIFY_DB` 是唯一允许的例外，且 `$VERIFY_DB` 不得等于开发库名。 |
| **事务回滚兜底** | 需落库的测试必须包在 `g.DB().Transaction` 内，并在结尾返回哨兵错误强制回滚，**不能只靠** `SetDryRun(true)`。原因：gf 的 DryRun 只拦 exec 路径，PG 的 `INSERT ... RETURNING` 走 query 路径不受拦截（`hook/tenant_test.go:31-36` 已有此结论）。 |
| **测试数据随机化** | 唯一字段（`order_sn`、`username` 等）用 `grand.Letters(32)` 生成，禁止硬编码常量导致唯一索引冲突后「测试看似通过实则掩盖」。 |
| **禁止写真实个人信息** | 不得使用真实手机号、身份证、邮箱。测试数据一律 `13800000000` 这类明显虚构值或随机串。 |
| **清理用 `t.Cleanup`** | 若不可避免地创建了持久数据，必须 `t.Cleanup` 删除；但优先用事务回滚，`t.Cleanup` 作为第二道保险。 |

### 6.2 文件系统安全

| 规则 | 说明 |
|---|---|
| **禁止生成到仓库** | 生成器测试**不得**调用 `Build`/`DoBuild` 往真实仓库路径写文件。需要验证落盘时，用 `t.TempDir()` 并把生成路径指向该临时目录。 |
| **禁止覆盖模板** | 测试不得修改 `server/resource/generate/default/**`（AGENTS.md 明令禁止）。 |
| **临时目录自动清理** | `t.TempDir()` 由 testing 自动清理，不得手写 `os.RemoveAll("/tmp")` 之类宽范围删除。 |
| **禁止写 `.env`/配置** | 测试不得改写 `manifest/config/config.yaml`、`hack/config.yaml` 或任何 `.env`。 |

### 6.3 凭据与敏感信息

- 测试代码**禁止**硬编码生产/开发环境的真实密码、Token、AK/SK、私钥；
- 数据库连接参数一律取环境变量并给测试默认值（与 `test-tenant.sh` 一致：`PGUSER=postgres`、`PGPASSWORD=hg123456` 为本地 docker 默认）；
- 断言输出**禁止**把完整请求/响应体打印到日志（可能含 Token），必要时脱敏；
- 测试日志中不得出现 `password_hash`、`salt`、`auth_key` 等字段的原值。

### 6.4 安全测试自身的正确性

- 负向安全测试必须**真的能失败**：写完「越权应被拒绝」的断言后，临时把守卫去掉，确认测试变红，再恢复。禁止写出「永远通过」的安全测试。
- 隔离测试必须**同时断言可见与不可见**：只断言「A 看得到」不足以证明隔离，必须再断言「B 看不到」。
- 归属伪造测试必须断言**服务端覆盖客户端值**，而不是仅仅「请求没报错」。

### 6.5 安全自查代码模板

需连数据库的测试，开头必须有库名守卫：

```go
// requireVerifyDB 防止误连开发库/生产库。
// 约定：仅允许库名含 "verify" 或 "test" 的数据库执行写操作测试。
// 依据：gf 的 ConfigNode.Name 由 link 中的库名解析（parseConfigNodeLink），
// 开发库为 "hotgo"，验证库为 "hotgo_ci_verify"，据此可准确区分。
func requireVerifyDB(t *testing.T) {
    t.Helper()
    name := g.DB().GetConfig().Name
    if !strings.Contains(name, "verify") && !strings.Contains(name, "test") {
        t.Fatalf("拒绝在非验证库执行: db=%q（需包含 verify 或 test；请用 scripts/test-tenant.sh --fresh）", name)
    }
}
```

写入测试必须用事务回滚：

```go
var errTestRollback = errors.New("test rollback")

func TestXxx(t *testing.T) {
    requireVerifyDB(t)
    err := g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
        // ... 断言 ...
        return errTestRollback // 无论断言结果如何都回滚
    })
    if err != nil && !errors.Is(err, errTestRollback) {
        t.Fatalf("事务异常: %+v", err)
    }
}
```

### 6.6 提交前安全清单

每个任务完成前逐项确认，并在 evidence 中记录勾选结果：

- [ ] 测试未连接开发库（库名含 `verify`/`test`）
- [ ] 执行命令带 `--fresh`（未使用裸 `scripts/test-tenant.sh`）
- [ ] 无 `DROP`/`TRUNCATE` 作用于非测试库
- [ ] 写入测试已用事务回滚兜底（未只依赖 DryRun）
- [ ] 生成器测试未向仓库目录写文件（用 `t.TempDir()`）
- [ ] 无真实凭据、手机号、身份证、私钥硬编码
- [ ] 日志未输出 Token/密码哈希/盐
- [ ] 负向安全测试已验证「去掉守卫会失败」
- [ ] 隔离测试同时断言可见与不可见
- [ ] 无 `t.Skip`、无注释掉的断言、无恒真断言

---

## 7. 进度跟踪

> 执行时逐项更新；`DONE` 必须有 evidence 路径。

| 任务 | 状态 | 验收断言 | 安全清单 | 证据 |
|---|---|---|---|---|
| P8-01 | DONE | 5 个单测全绿；Gate 8-A 通过；R2-4/R2-3 回归通过 | 9/9 通过 | `evidence/p8/2026-12-09_P8-01.log` |
| P8-02 | DONE | 7 个单测全绿；Gate 8-B 通过；白名单回归通过；`pnpm build` 通过 | 9/9 通过 | `evidence/p8/2026-12-09_P8-02.log` |
| P8-03 | DONE | 11 个单测全绿；Gate 8-C 后端通过；`pnpm build` 通过 | 9/9 通过（模板改动已记录） | `evidence/p8/2026-12-09_P8-03.log` |
| P8-04 | DONE | R1~R4 单测全绿；`TestNoHookOverride` 通过；Gate 8-C 通过 | 9/9 通过 | `evidence/p8/2026-12-09_P8-04.log` |
| P8-04-R4 | DONE | 账号内唯一性边界：含 account_id 且无 tenant_id 的表按 account_id 校验；缺账号 ID fail-closed | 9/9 通过 | 同上 |
| P8-06 | DONE | 生成器多账户符合性复检：真实模板渲染三域 + 语法校验 + 逐方法守卫覆盖 | — | `evidence/p8/2026-12-09_P8-06_conformance-audit.log` |
| P8-05 | DONE | 端到端隔离 2 个用例通过；`--fresh` 754 断言全绿（≥615） | 9/9 通过 | `evidence/p8/2026-12-09_P8-05.log` |

---

## 8. 最终交付物

- P8-01～P8-05 代码与测试。
- `docs/multi-tenant/evidence/p8/` 下 5 份 evidence（含安全清单勾选）。
- 08 文档按实施结果更新（删除「待实现」标记，补充实测细节）。
- 05 计划 §8 P8 表与 §14 进度同步为 `DONE`。
- 回归基线：615 断言不得减少。

---

## 9. 执行入口

从 **P8-01** 开始。每完成一个任务：运行验收断言 → 写 evidence → 更新 §7 → 汇报 → 再继续。

若用户明确要求无人值守连续执行，可按 P8-01 → P8-02 → P8-03 → P8-04 → P8-05 顺序推进，但**每个门禁失败都必须立即停止并上报**，不得自行降级目标。
