# 全局账号 + 租户成员关系（C 方案）

> 文档编号：`MT-04`  
> 状态：**目标设计，尚未实施**（2026-12-07 按现有 HotGo Token、ORM、缓存与 schema 复审）。当前代码仍为一期「全局唯一账号 + 一个账号一个租户」的过渡态。
> 数据库口径：**DDL 与迁移以 PostgreSQL 为准**（`timestamptz`、部分唯一索引）；MySQL 同步维护兼容脚本，未实跑。  
> 关联文档：[设计规范](01-design.md) · [安装与部署](02-deployment.md) · [运维手册](03-operations.md)

---

## 1. 目标与边界

### 1.1 要解决的问题

一期登录按用户名/手机号跨租户定位唯一账号，导致：

- 同一自然人在多个租户必须使用不同用户名；
- 同一手机号只能绑定一个账号；
- 租户用户登录后不能切换租户，只能退出再换账号。

C 方案把「账号」与「租户成员关系」拆开：

```text
一个全局账号（用户名、手机号、密码、个人资料）
  ├── 租户 A 的成员关系（部门、角色、状态、钱包、业务数据）
  ├── 租户 B 的成员关系
  └── 平台成员关系（tenant_id = 0，仅平台人员）
```

一次登录、一个手机号，可在多个租户拥有不同部门/角色；登录后选择或切换租户。

### 1.2 目标

- 账号级唯一：用户名、非空手机号全局唯一，一个手机号只属于一个账号。
- 成员关系级隔离：部门、角色、数据权限、钱包、业务数据均归属成员关系。
- 登录后可选择租户；只有一个租户时保持现有体验（直接进入）。
- 支持会话内切换自己有权限的租户，切换后重新签发 Token。
- 保留平台代管：平台超管仍可只读代管任意租户，与“自己的成员关系切换”分开。
- 兼容现有业务外键：`member_id`、`created_by`、`updated_by` 仍指向成员关系 ID。

### 1.3 非目标

- 不做租户编码/域名登录（C 不需要；如后续需要可在 C 之上叠加）。
- 不做跨租户统一钱包/积分；钱包仍按成员关系（租户）独立。
- 不做账号合并工具（历史重复账号需人工清洗）。
- 不做第三方 OAuth 多账号合并（保持现有绑定关系，迁移时挂到账号上）。

---

## 2. 数据模型

### 2.1 表结构

#### `hg_admin_account`（全局账号，新增）

| 字段 | 说明 |
|---|---|
| `id` | 账号 ID |
| `username` | 登录名，全局唯一 |
| `mobile` | 手机号，非空时全局唯一 |
| `salt` / `password_hash` | 密码凭据，账号级 |
| `password_reset_token` | 密码重置令牌 |
| `real_name` / `avatar` / `sex` / `qq` / `email` / `birthday` / `city_id` / `address` | 个人资料，账号级 |
| `status` | 账号状态：0 待激活，1 启用，2 停用；只有启用账号可登录，停用后所有租户均不可登录 |
| `auth_version` | `BIGINT NOT NULL DEFAULT 0`；密码、手机号等凭据变更或账号停用时递增，用于使已有会话失效 |
| `remark` | 备注 |
| `created_at` / `updated_at` / `deleted_at` | 标准时间与软删除 |

唯一索引：

```sql
CREATE UNIQUE INDEX uk_admin_account_username ON hg_admin_account (username);
CREATE UNIQUE INDEX uk_admin_account_mobile
  ON hg_admin_account (mobile) WHERE mobile IS NOT NULL AND mobile <> '';
```

#### `hg_admin_member`（租户成员关系，语义调整）

保留现有表与主键，`id` 继续作为**成员关系 ID**，所有业务外键不变。

| 字段 | 变化 |
|---|---|
| `account_id` | **新增**，指向 `hg_admin_account.id` |
| `tenant_id` | 保持不变：平台成员为 0，租户成员为租户 ID |
| `dept_id` / `role_id` | 保持不变，按租户 |
| `status` | 语义改为**成员关系状态**（该租户内是否启用）；账号状态在 `hg_admin_account.status` |
| `deleted_at` | **新增**。当前成员表没有该列且删除为硬删；C 必须新增软删并同步改造查询/清理逻辑，不能假设已经存在 |
| `session_version` | `BIGINT NOT NULL DEFAULT 0`；成员停用、删除、恢复时递增，防止相同 `member.id` 的旧 Token 在恢复后复活 |
| `username` / `mobile` / `password_hash` / `salt` | **过渡期保留但不再作为权威**：由账号同步，非唯一；后续版本可删除 |
| `real_name` / `avatar` / `email` 等资料 | 过渡期保留同步，权威在账号；成员列表可改为 Join 账号 |
| `integral` / `balance` / `cash` | 保持成员关系级（租户钱包） |
| `pid` / `level` / `tree` | 保持成员关系级（租户内上下级） |
| `invite_code` | 当前为全局唯一且 `GetIdByCode` 按全局编码定位；C 初期继续保留全局唯一，不擅自改为租户内唯一。租户邀请另建邀请记录，不复用该字段承载待接受关系 |

唯一约束分阶段实施。P1/P2 仍保留旧 `member.username/mobile` 唯一索引，保证可回滚；只有进入允许多成员关系的 P3 才移除，详见 §8、§10。

```sql
-- P1 即建立；PostgreSQL 对活跃成员关系唯一。P1/P2 重入只能恢复原软删行，
-- P3 删除旧成员用户名/手机号唯一索引后才允许新建行重入
CREATE UNIQUE INDEX uk_admin_member_account_tenant
  ON hg_admin_member (account_id, tenant_id)
  WHERE deleted_at IS NULL;

-- P3 才允许执行；此前保留以支持旧登录回滚
DROP INDEX IF EXISTS uk_admin_member_username;
DROP INDEX IF EXISTS uk_admin_member_mobile;
```

MySQL 不支持 PostgreSQL 部分索引，使用 `active_account_id`、`active_tenant_id` 生成列：仅 `deleted_at IS NULL` 时取原值，否则为 NULL，再对两列建唯一索引。不得用普通 `(account_id, tenant_id)` 唯一索引替代。P1/P2 的旧成员用户名/手机号唯一索引仍会阻止新建行重入，因此这两个阶段只能恢复原软删行；新建行重入最早在 P3 开放。

> 过渡期 `member.username/mobile` 保留为冗余展示字段并同步写入；它们不再有唯一约束（P3 起），也不能用于登录定位。账号表的唯一索引是否包含软删行是独立决策；为避免账号被删除后登录名被他人复用，C 默认保留账号级全局唯一且编码不释放。

### 2.2 关键决策

| 决策 | 结论 | 理由 |
|---|---|---|
| 账号与成员关系是否分表 | **分表**（`hg_admin_account` + `hg_admin_member`） | 账号资料/凭据与租户内角色/部门职责不同生命周期 |
| 成员关系主键 | 保留 `member.id` | 订单、资金、日志、`created_by` 等大量外键已指向它 |
| 钱包/积分归属 | 成员关系 | 不同租户的资产必须隔离 |
| 个人资料归属 | 账号 | 姓名/头像/手机号跨租户一致 |
| 密码归属 | 账号 | 一个账号一套密码；不同租户不设不同密码（C 的明确取舍） |
| 第三方绑定（OAuth） | 账号 | 一个微信/第三方身份只绑定一个账号，迁移时从成员关系上移到账号 |
| 平台人员 | `tenant_id = 0` 的成员关系 | 复用现有平台身份与守卫，避免两套身份体系 |
| 平台超管 | 当前激活的平台成员关系（`tenant_id=0`、`dept_type=company`）关联平台 `super` 角色 | 仅角色 key 不足以证明平台超管；缓存、鉴权和数据巡检均须限定平台角色 |
| 账号能否同时有平台和租户成员关系 | 允许，但**以当前激活成员关系判定权限** | 切到租户成员关系后不再拥有平台权限 |

---

## 3. 登录与身份

### 3.1 登录流程

```text
输入用户名/手机号 + 密码/验证码
  -> 查 hg_admin_account（全局唯一）
  -> 校验账号存在、状态启用、密码/验证码
  -> 查该账号的全部可用成员关系
       条件：member.deleted_at IS NULL、member.status=启用；
              tenant_id=0 的平台成员走 company 部门 + 平台角色校验，
              tenant_id>0 的成员校验 tenant 存在、启用、未到期
  -> 0 条：拒绝（账号未加入任何可用租户）
  -> 1 条：直接签发 Token（保持现有单租户体验）
  -> 多条：返回“选择租户”挑战（不下发正式 Token）
        -> 前端弹出成员关系列表
        -> POST /site/selectTenant { selectionToken, memberId }
        -> 校验后签发 Token
```

要点：

- 租户候选只在密码/验证码校验通过后返回，避免未认证枚举租户归属。
- `selectionToken` 是高熵不透明随机值（至少 256 bit），不是可伪造的 JWT 简写；服务端只保存其散列，TTL 建议 5 分钟。
- 挑战必须绑定 `account_id`、签发时的 `auth_version`、允许选择的成员关系集合及过期时间；账号凭据或状态变化后挑战失效。
- 消费必须“取出并删除”原子完成，防止并发重放；仅用 Get 后再 Remove 不构成一次性。多实例使用共享 Redis 的原子操作，单实例可使用等效锁与原子消费实现。
- 挑战不进入业务 `Authorization`，不能访问 `/member/info` 或任何业务接口；`memberId` 必须属于挑战内候选集合，不能只检查它属于该账号。
- 原始挑战不得写访问日志、审计载荷或 URL；失败、过期、重放均返回统一错误，不泄漏其他账号或租户信息。
- 原子消费挑战后、签发正式 Token 前，必须重新读取并校验账号 `auth_version`、成员关系、角色、部门及租户当前状态；任一已失效则返回重新登录/重新选择，不签发立即可用性已失效的 Token。
- 候选列表只返回展示字段：`memberId / tenantId / tenantName / tenantCode / deptName / roleName / isPlatform`。
- 手机号登录与账号登录共用同一套“账号 → 成员关系”逻辑。
- 若账号只有一条成员关系，登录响应与现在完全一致，前端无需感知。

### 3.2 Token、认证版本与会话一致性

`Identity` 增加账号维度：

```go
type Identity struct {
    AccountId int64  // 全局账号 ID（新增）
    Id        int64  // 当前激活的成员关系 ID（沿用原 Id）
    TenantId  int64
    TenantCode string
    DeptId    int64
    DeptType  string
    RoleId    int64
    RoleKey   string
    // ... 其余资料字段
    ViewTenantId int64 // 平台代管目标，保持独立
}
```

当前 HotGo Token 是 HS256 JWT + `cache.Instance()` 中的服务端 Token 状态；单端绑定键按 `member.Id`。Token 与绑定键分两次写入，单端模式下旧会话登出会无条件删除绑定键，自动刷新也会异步续写两者。C 不能只把 `Id` 替换成 `AccountId`，必须同时处理并发与版本：

- Claims 至少包含 `AccountId`、当前成员关系 `Id`、`AuthVersion`、`MemberVersion`；旧 Token 缺少这些字段时统一重新登录。
- `hg_admin_account.auth_version` 在用户名、密码、手机号、可用于登录/邀请验证的邮箱、账号状态或其他全局凭据变化时递增；姓名、头像等普通资料变化不递增。每次请求同时校验账号状态并比较 Token `AuthVersion` 与数据库当前值，不一致即拒绝（61），使所有旧会话失效。
- 成员关系停用、删除、恢复必须递增 `member.session_version` 并撤销该成员全部会话；恢复不恢复旧会话，必须重新登录。账号删除和恢复也都递增 `auth_version`，恢复后账号先保持停用，需显式启用并重新授权成员关系。
- 成员关系状态、角色、部门和租户可用性仍按当前成员 `Id` 每请求解析，并比较 Token `MemberVersion` 与当前 `session_version`；`auth_version` 不能替代这些校验。
- `MultiLogin=false` 时单端绑定键改为 `AccountId`；`MultiLogin=true` 时各 Token 独立存在，不能用“切换时删除账号绑定键”误伤其他设备。
- 登录、选择租户、切换租户、登出、凭据变更和**自动刷新**等所有 Token 状态写路径均按 `AccountId` 串行化；集群部署必须使用 Redis/数据库实现的跨实例锁，进程内锁不足。解绑/登出前必须确认绑定键当前值仍指向本次 `tokenKey`，禁止旧会话删掉新会话绑定。
- 自动刷新只能在锁内确认 Token 仍为 `active`、`AuthVersion/MemberVersion` 未变、会话代际未变后续期。**仅 `MultiLogin=false`** 时再校验账号单端绑定仍指向当前 `tokenKey`；`MultiLogin=true` 不读写该绑定。已撤销或已替换 Token 不得被异步刷新重新写活。
- 新 Token 与绑定状态的写入失败必须清理本次已写入状态并返回失败；服务进程崩溃形成的未下发 Token 不得成为可用会话。多节点必须共享 Redis，默认 file 缓存不满足要求。
- 切换使用服务端会话状态 `pending/active/revoked`：新 Token 先写为 `pending`，此时不能通过认证；旧 Token 撤销及必要的绑定更新完成后才激活新 Token。若提交点后激活失败，按 `relogin` 处理，不复活旧 Token。

每请求 `BindUserContext`：

1. 按 `AccountId` 查账号，校验存在、未删除、状态启用及 `auth_version`；
2. 按 `Id` 查成员关系，校验存在、未删除、`member.account_id == account.id`，并比较 `MemberVersion == member.session_version`；
3. 校验成员关系状态启用；
4. 校验所属租户可用：`tenant_id=0` 的平台成员不查租户表，改为校验 company 部门与平台角色；`tenant_id>0` 时校验租户存在、启用、未到期；
5. 查角色/部门，构建 `Identity`。

任何一步失败均拒绝请求（61），不回退到“默认平台”。

### 3.3 租户切换（自己的成员关系）

接口：

| 接口 | 方法 | 说明 |
|---|---|---|
| `/site/myTenants` | GET | 当前账号的可用成员关系列表 |
| `/site/switchTenant` | POST | 切换到指定 `memberId`，返回新 Token |
| `/site/selectTenant` | POST | 登录阶段用 `selectionToken` 选择租户 |

`switchTenant` 校验与提交顺序：

- 登录账号拥有该成员关系（`member.account_id == account.id`），目标在当前可用候选集合内；
- 成员关系启用、未删除，租户可用，角色/部门存在且启用；
- 在账号级锁内重新读取目标关系与 `auth_version`，先将新 Token 写为不可用的 `pending`，再撤销**当前请求的旧 Token**并更新单端绑定，最后激活新 Token；多端模式保留其他设备会话；
- 以旧 Token 撤销为提交点。提交点之后若响应丢失或后续缓存写失败，前端不能承诺原 Token 仍有效，应提示重新登录；不得把旧 Token 留在缓存中作为回退；
- 审计记录账号、当前成员、原成员关系、目标成员关系、原/目标租户、请求 ID 与结果，不能只记录两个租户 ID；
- 成功响应使用 `switchStatus=switched + token`，不返回含义模糊的旧会话状态；失败响应使用 `switchStatus=rejected|unknown`，并用 `oldSessionStatus=active|revoked|unknown` 明确旧 Token 是否可继续使用。只有 `rejected + active` 可保留原会话，其余均重新登录；
- 服务端在切换提交、登出、账号版本变化和关键撤权时关闭旧成员身份的 WebSocket，或对每条消息/订阅持续校验 Token 状态与成员身份；仅要求前端重连不构成安全边界。

与平台代管的区别：

| 能力 | 自己的成员关系切换 | 平台代管 |
|---|---|---|
| 谁可用 | 任何拥有多条成员关系的账号 | 仅平台超管 |
| 真实身份 | **改变**为成员关系所属租户 | 保持平台 0 |
| 请求头 | 不需要 | `X-Tenant-Id` |
| Token | **重新签发** | 不变 |
| 审计 | 记录切换前后租户 | `tenant_id=0 AND view_tenant_id>0` |
| 写入归属 | 目标租户 | 只读；独立平台代写接口例外 |

两者可共存：平台超管先用平台成员关系登录，再通过代管只读某租户；也可以拥有租户成员关系，通过切换进入真实租户身份。

---

## 4. 权限与平台身份

- 角色、菜单、casbin 仍按成员关系所属租户：
  - casbin 主体 `tenantId:roleKey`；
  - 菜单由当前激活成员关系的角色授权；
  - 切换成员关系后重新拉取 `/member/info`、`/role/dynamic`、字典、配置。
- `assertPlatform` 判定改为：当前激活成员关系 `tenant_id = 0` 且部门类型为 `company`。
- 平台超管缓存 `LoadSuperAdmin` 只加载角色表与成员表均为 `tenant_id = 0`、部门类型为 `company` 且角色 key 为 `super` 的成员关系；`VerifySuperId` 校验当前激活成员关系 ID。
- 账号同时拥有平台成员关系和租户成员关系时：
  - 激活平台成员关系 → 拥有平台权限；
  - 激活租户成员关系 → 只拥有该租户权限，不能调用 `/tenant/*` 平台接口。
- 平台代管仍只允许平台超管，且 `ViewTenantId` 只在激活平台成员关系时有效。

---

## 5. 成员管理与开通

### 5.1 成员列表

- 列表行是成员关系，Join 账号显示用户名、手机号、姓名、头像。
- 同一账号在多个租户会出现多行，分别显示租户、部门、角色、状态。
- 平台可按账号聚合查看（后续能力）；一期先按成员关系展示。

### 5.2 新增成员

规则：

1. 账号定位必须无歧义：
   - 同时提供用户名/手机号时，两者必须指向同一个未删除账号，否则拒绝；
   - 命中已软删账号按唯一冲突处理，不得当作“不存在”后再次创建；命中停用账号时先走平台恢复流程，不创建邀请；命中 `status=0` 待激活账号时只允许完成原激活流程，验证原联系方式并启用后才能接受新邀请；所有非启用状态均不得按“不存在”重复创建；
   - 接受邀请时再次发生唯一冲突必须回滚并重新核对账号，不能自动把新出现的账号挂入租户。
2. 不存在的账号：只创建包含拟定用户名/联系方式、目标部门/角色的激活邀请，**接受前不创建账号或成员关系**。接受时验证受邀手机号/邮箱、设置凭据，再在同一事务创建账号和成员关系，避免后台预建账号占用全局标识。
3. 已存在的启用账号：**不能静默接管**，只能由账号本人验证并接受邀请后激活成员关系；平台超管和 `Open` 编排同样受此约束。
4. 同一账号在同一租户只能有一条活跃成员关系。P1/P2 重入只能恢复原软删行；P3 起才可按邀请新建行重入。
5. 平台人员也通过 `tenant_id = 0` 的成员关系加入平台，但必须走 company 部门和平台角色校验，不查 `hg_sys_tenant` 的 0 行。

### 5.3 编辑与删除

| 操作 | 权限 | 影响范围 |
|---|---|---|
| 修改成员关系（部门、角色、状态） | 该租户管理员 | 仅本租户 |
| 修改账号资料（姓名、头像） | 本人或平台 | 所有租户 |
| 修改用户名/手机号/密码 | 本人或平台 | 所有租户，需二次验证 |
| 重置密码 | 本人或平台 | 账号级；**禁止租户管理员调用**，后端必须在 P2 前完成该权限拆分 |
| 删除成员关系 | 该租户管理员 | 软删并递增 `session_version`、撤销该成员全部会话；仅移出本租户，账号保留 |
| 恢复成员关系 | 该租户管理员 | 恢复原行时再次递增 `session_version`；旧 Token 不复活，须重新登录 |
| 删除账号 | 平台 | 软删、递增 `auth_version`、停用全部成员并撤销全部会话 |
| 恢复账号 | 平台 | 再次递增 `auth_version`，账号先保持停用；不得自动恢复成员或旧会话 |

> 核心安全边界：**租户管理员只能管理“成员关系”，不能修改账号级凭据与全局资料**。

### 5.4 开通租户

`Open` 编排调整：

1. 按 §5.2 定位账号，所有开通均返回 `pendingAcceptance=true`。`hg_sys_tenant` 新增 `provisioning_status=pending|active|cancelled|expired`，存量租户回填 `active`；新开通统一为 `status=disabled + provisioning_status=pending`：
   - 不存在：创建停用租户、根部门、管理员角色、菜单授权和 `tenant_open` 邀请；邀请保存拟定账号资料与部门/角色快照，**不创建账号或成员关系**；
   - 已存在且启用：额外创建停用成员关系，邀请绑定本次租户、成员关系、角色、部门及受邀账号，账号凭据保持不变。
2. 受邀人通过 `/site/acceptInvitation` 完成验证：新账号路径创建并启用账号与成员关系；已有账号路径只激活既有成员关系。两条路径均在同一事务原子消费邀请，并将租户从 `pending` 迁为 `active + status=enabled`。成功后提示密码沿用原账号或使用本次设置的新密码。
3. 邀请状态只允许 `pending → accepted|cancelled|expired` 的单次迁移。接受、取消开通、停用和删除必须按统一顺序锁定 `tenant → invitation → account（如已有）→ member（如已有）`，或使用等效版本条件更新，防止并发交错；每个租户最多一条 `pending` 开通邀请，由活跃行唯一约束兜底。
4. 接受时必须校验：邀请为 `pending` 且未过期、账号可用、租户未删除/未到期且 `provisioning_status=pending`、部门/角色快照未变化、成员关系与邀请一致。取消/过期/删除、账号停用、租户状态被其他操作改变均拒绝。
5. 通用 `/tenant/status` 不得把 `pending/cancelled/expired` 租户直接启用；只有开通邀请接受事务可执行 `pending → active`。`/tenant/edit` 不得绕过该状态机修改已快照的开通角色/部门，`renew` 可修改到期时间但接受时仍须重验，`delete` 先取消待处理邀请再软删。
6. 取消或过期时，租户分别进入 `cancelled/expired` 并保持停用；已有账号的预建停用成员关系必须软删并递增 `session_version`，避免占用活跃唯一约束。再次开通只能通过显式“重新发起”操作新建邀请：同账号可恢复原成员行并再次递增版本，不同账号新建成员关系；不得复用旧邀请。
7. 平台取消开通或主动停用待接受租户时，在同一状态机内取消邀请；事务提交后再刷新租户缓存并广播，避免旧邀请重新启用租户。
8. 平台 `super` 角色只能引用平台既有角色；为租户创建角色时禁止把输入 `roleKey=super` 直接落成新的租户超管角色，避免 `LoadSuperAdmin` 类全局缓存误识别。

### 5.5 注册与邀请

- 多租户生产环境关闭现有裸 DAO 自助注册。目标 C 的自助注册只创建 `hg_admin_account`，**不创建平台成员关系、不签发业务 Token**；没有可用成员关系时登录返回统一拒绝。
- 邀请使用独立邀请表，至少包含邀请类型、目标租户、邀请人、受邀账号/拟定账号定位信息、部门/角色快照、状态、版本、过期时间、一次性接受凭据散列和接受时间；不得用 `member.invite_code` 代替。
- 新账号：接受前不创建账号/成员关系；验证受邀手机号/邮箱并设置账号凭据后，才在同一事务创建并激活两者。唯一冲突或邀请失效均回滚。
- 已存在账号：必须重新验证账号凭据，或在已认证账号会话中显式接受邀请；租户管理员和 `Open` 均不能静默接管。
- 邀请接受、账号创建/复用、成员关系激活、开通租户启用和审计在同一数据库事务及 §5.4 状态机内完成；普通队列只用于通知，不承担权威状态双写。

---

## 6. 前端规范

### 6.1 登录页

- 登录页仍不输入租户编码/不选租户。
- 登录成功后：
  - 单成员关系：直接保存 Token，进入首页（与现在一致）；
  - 多成员关系：展示“选择租户”弹窗，列出租户名称/编码/部门/角色；
  - 选择后调用 `/site/selectTenant`，保存返回 Token。
- 登录响应新增字段（仅多成员关系时）：

```ts
interface LoginRes {
  token?: string;
  needSelectTenant?: boolean;
  selectionToken?: string;
  memberships?: Array<{
    memberId: number;
    tenantId: number;
    tenantName: string;
    tenantCode: string;
    deptName: string;
    roleName: string;
    isPlatform: boolean;
  }>;
}
```

### 6.2 用户状态

`userStore` 增加：

```ts
interface UserInfoState {
  accountId: number;
  tenantId: number;
  tenantCode: string;
  memberId: number;   // 当前激活成员关系
  // ...
}
```

- `tenantId` 仍为当前激活成员关系的租户，平台 0。
- 新增 `memberships`（当前账号可用成员关系列表）。
- 新增 `hasMultipleTenants`：成员关系数 > 1。
- 自己的租户切换与平台代管分开：
  - 自己的切换：`switchTenant`，替换 Token，真实身份改变；
  - 平台代管：`viewTenantId` + `X-Tenant-Id`，真实身份不变。

### 6.3 租户切换器

- 顶部切换器在 `memberships.length > 1` 时显示“我的租户”。
- 平台超管的“代管租户”入口保持独立，不与自己的成员关系混用。
- 切换流程：
  1. 二次确认；
  2. 调 `/site/switchTenant` 获取新 Token；
  3. 先 `setViewTenantId(0)` 并移除 `VIEW_TENANT_ID` 存储键，再替换 Token、清空标签页、字典和配置缓存；
  4. 整页重载，重新拉取 `/member/info`、路由、菜单、字典、配置，确保任何引导请求都不携带旧 `X-Tenant-Id`；
  5. WebSocket 重连。
- 后端成功响应为 `switchStatus=switched + token`，前端收到新 Token 后才替换本地 Token 并整页刷新；失败时只有 `switchStatus=rejected + oldSessionStatus=active` 可保留原 Token，`unknown` 或旧会话 `revoked/unknown` 均要求重新登录。
- 服务端负责关闭或持续重验旧身份 WebSocket；前端整页刷新后的重连只是配合措施。

### 6.4 个人中心

- 账号资料（姓名、头像、手机号、密码）为账号级；
- “所属租户”展示当前激活成员关系，并可列出“我的租户”；
- 租户内部门/角色为成员关系级，只读展示。

---

## 7. API 变更

| 接口 | 变更 |
|---|---|
| `POST /site/accountLogin` | 可能返回 `needSelectTenant + selectionToken + memberships`，不再保证直接返回 Token |
| `POST /site/mobileLogin` | 同上 |
| `POST /site/selectTenant` | **新增**，用 `selectionToken + memberId` 换 Token |
| `GET /site/myTenants` | **新增**，当前账号可用成员关系 |
| `POST /site/switchTenant` | **新增**，切换自己的成员关系并换 Token |
| `GET /member/info` | 返回 `accountId / memberId / tenantId / tenantCode`，租户字段取自当前成员关系 |
| 成员管理接口 | 列表/详情 Join 账号；新增区分“创建账号”和“加入已有账号” |
| `/tenant/open` | 开通统一进入待接受状态；新账号接受时才创建账号/成员，已有账号接受后激活成员，随后启用租户 |
| `POST /site/acceptInvitation` | **新增**，验证账号并原子消费邀请；普通开通邀请激活成员关系，开通邀请同时启用对应租户 |

---

## 8. 数据迁移

### 8.1 迁移步骤（PostgreSQL 示例）

1. 创建 `hg_admin_account`（含 `auth_version`），为 `hg_admin_member` 增加 `account_id`、`deleted_at`、`session_version`，为 `hg_sys_tenant` 增加 `provisioning_status` 并将存量租户回填为 `active`。
2. 以现有 `hg_admin_member` 为种子生成账号（当前用户名/手机号全局唯一，一成员对一账号）：

```sql
INSERT INTO hg_admin_account (
  id, username, mobile, salt, password_hash, password_reset_token,
  real_name, avatar, sex, qq, email, birthday, city_id, address,
  status, auth_version, remark, created_at, updated_at
)
SELECT
  id, username, mobile, salt, password_hash, password_reset_token,
  real_name, avatar, sex, qq, email, birthday, city_id, address,
  status, 0, remark, created_at, updated_at
FROM hg_admin_member;
```

> 使用 `member.id` 作为 `account.id` 便于一次性回填。必须先锁定写入窗口或在迁移事务内阻止并发开户，并确认账号表序列起点大于当前最大成员 ID；否则回填期间可能产生身份错配。

3. 回填 `hg_admin_member.account_id = id`，确认无 NULL、无孤儿；建立 PostgreSQL 活跃行部分唯一索引，MySQL 建立等效生成列唯一索引。
4. **P1/P2 保留** `uk_admin_member_username`、`uk_admin_member_mobile` 及旧登录能力。只有 P3 准备开放第二成员关系时，才将二者改为非唯一普通索引（或按查询需要保留索引），这是不可逆边界的一部分。
5. `hg_sys_log` 增加 `account_id`（可空），按当前 `member_id` 回填；切换/邀请审计同时记录原、目标成员关系。
6. 第三方绑定（`hg_admin_oauth`）新增 `account_id` 并按 `member.account_id` 回填。当前表仍有 `member_id/tenant_id`，且 `(oauth_client, oauth_openid)` 只是普通索引；切换账号登录前必须建立账号级唯一约束、处理重复绑定，并明确 `unionid` 优先级。历史 `member_id/tenant_id` 可在过渡期保留追溯，但不得继续作为权威绑定。
7. 更新种子 SQL、双方言迁移脚本和 DAO。迁移 checksum 变化必须阻止启动；不得修改已发布脚本绕过版本记录。
8. 上线前冻结注册/成员/密码/OAuth 写入口，执行回填与校验，再切换账号权威读取。

### 8.2 迁移期双写与系统作用域

P1/P2 保留双写，仅用于单成员关系阶段的可回滚性：

- 创建/修改账号资料时同步更新对应 `member.username/mobile/real_name/...`；密码与重置凭据也按旧结构需要同步；
- 账号与成员冗余字段的权威写入必须在**同一数据库事务**完成。普通 `queue.Push` 无上下文且不是事务消息，不得用于保证凭据双写一致性；
- 同步某账号的全部成员冗余资料属于显式账号系统操作，必须通过专用 `SystemScope(accountId)` 按账号 ID 定位成员，禁止沿用普通请求的单一租户上下文跨租户更新；
- `account` 模式下登录只读账号表；`member` 模式仅用于 P1/P2 旧登录和回滚。**P1 已完成（Gate 1）**；**P2 已完成（2026-12-08，Gate 2）**：账号权威登录、选择挑战（`selectionToken`）、Token 版本（`AccountId/AuthVersion/MemberVersion`）与按账号绑定、账号/成员凭据权限拆分、WebSocket 版本/会话失效。**P3 已完成（2026-12-08，Gate 3）**：开放多成员（移除成员级唯一、账号级唯一）、邀请/开通状态机（`hg_admin_tenant_invite`，pending→accepted/cancelled/expired）、多成员登录选择、P3 不可逆守卫。**默认已切到 `authMembership.model=account`**（配置键，代码见 `internal/library/authmode`）。member 模式保留为 P1/P2 回滚路径，回滚守卫检测第二成员关系或 P3 邀请表即拒绝回退；
- P3 起禁止切回 `member`。稳定一个发布周期且确认无需回滚后，P6 才停止双写并删除成员表冗余凭据列。

P1/P2 回滚依赖以下**同事务写矩阵**，缺少任一项都不得切换或回滚：

| 操作 | 账号侧权威写入 | 为旧模式保留的写入 |
|---|---|---|
| 用户名/手机号/密码/登录邮箱变化 | 更新 account，递增 `auth_version` | 同步对应 member 冗余字段；单成员阶段保持旧唯一约束 |
| 普通资料变化 | 更新 account，不递增 `auth_version` | 同步 member 展示字段 |
| 成员停用/删除/恢复 | 不提升为账号级状态 | 更新 member 状态/`deleted_at`，递增 `session_version` 并撤销该成员会话 |
| 账号停用/删除 | 更新 account 状态/`deleted_at`，递增 `auth_version` | 同事务停用全部活跃 member，并分别递增 `session_version`；失败整体回滚 |
| 账号恢复/启用 | 恢复也递增 `auth_version`，恢复后先停用，再显式启用 | **不得自动恢复或启用任何 member**；逐个重新授权，旧模式因此仍 fail-closed |
| P1 旧入口新增 OAuth | 回填 `account_id` | 同事务写 `member_id/tenant_id` 与账号映射 |
| P2 账号入口新增 OAuth | 写账号级 `account_id` 并校验唯一 | 单成员阶段同事务保留对应 `member_id/tenant_id`；历史字段只用于回滚/追溯 |

切换 `account` 前及每次回滚 `member` 前，都须重跑账号、成员状态、OAuth 和冗余凭据对账；发现缺失映射、账号已停用但成员仍启用、或第二成员关系时拒绝切换/回滚。账号全局状态只能向成员做“停用”方向传播，任何成员状态都不得反向提升全局账号状态。

### 8.3 迁移校验

```sql
-- 每个成员都有账号
SELECT count(*) FROM hg_admin_member m
 LEFT JOIN hg_admin_account a ON a.id = m.account_id
 WHERE a.id IS NULL;                        -- 期望 0

-- 账号无重复用户名/手机号
SELECT username, count(*) FROM hg_admin_account GROUP BY username HAVING count(*)>1;
SELECT mobile, count(*) FROM hg_admin_account WHERE mobile<>'' GROUP BY mobile HAVING count(*)>1;

-- 一个账号在一个租户只有一条活跃成员关系
SELECT account_id, tenant_id, count(*) FROM hg_admin_member
 WHERE deleted_at IS NULL
 GROUP BY account_id, tenant_id HAVING count(*)>1;  -- 期望 0

-- P3 前不得出现第二成员关系；P3 后此查询只用于判定禁止回滚
SELECT account_id, count(*) FROM hg_admin_member
 WHERE deleted_at IS NULL
 GROUP BY account_id HAVING count(*)>1;

-- 第三方身份在账号级不得重复
SELECT oauth_client, oauth_openid, count(*) FROM hg_admin_oauth
 GROUP BY oauth_client, oauth_openid HAVING count(*)>1; -- 期望 0
```

### 8.4 回滚与不可逆边界

- **仅 P1/P2 可行为回滚**：此时保留旧成员级唯一索引、每个账号最多一条活跃成员关系，且双写一致，才允许 `auth.membershipModel=member`。
- **P3 是不可逆边界**：移除成员级唯一索引或任一账号产生第二成员关系后，旧登录无法唯一定位，配置回滚必须被拒绝。不能用“回滚后变成多个独立账号”描述为可接受结果。
- P3 之后只能向前修复，或经过审批从备份恢复/执行独立的数据拆分方案。备份恢复会丢失备份后的业务数据，不是无损回滚。
- 可以关闭“新增成员、邀请、切换”等入口，但不能关闭账号权威认证来规避问题，否则已有多成员账号会无法登录。
- 上线前必须验证回滚守卫：检测到第二成员关系或 P3 schema 时，`member` 模式直接拒绝启动并给出明确错误。
- 结构回滚不提供自动脚本。预发至少演练 P2 回滚登录、P3 回滚拒绝、账号凭据变更全端失效、并发切换和队列断连场景。

---

## 9. 改造清单

### 9.1 后端

- [ ] `hg_admin_account` 表、DAO/entity/do。
- [ ] `hg_admin_member.account_id/deleted_at/session_version` 与活跃成员唯一索引；P1/P2 保留旧唯一索引，P3 才移除。
- [ ] `hg_sys_tenant.provisioning_status`、存量回填及 pending/active/cancelled/expired 状态机。
- [ ] `Identity` 增加 `AccountId`；Claims 增加 `AuthVersion/MemberVersion`，`BindUserContext` 校验账号版本、成员会话版本与成员关系。
- [ ] 登录：账号查询、成员关系列表、单/多租户分支、原子一次性 `selectionToken`。
- [ ] `/site/selectTenant`、`/site/myTenants`、`/site/switchTenant`，以及明确的 `switchStatus/oldSessionStatus`。
- [ ] Token 单端绑定键改为 `AccountId`；所有 Token 写路径（含自动刷新）使用跨实例账号锁，并校验会话状态、代际和绑定值；多端会话保留、旧 Token 失效。
- [ ] 旧成员管理接口对账号级凭据/资料的写入在 P2 前关闭或拆分，后端禁止租户管理员修改全局账号。
- [ ] `AdminMember` 逻辑拆分为账号资料与成员关系；列表、详情、`LoginMemberInfo`、`VerifyUnique`、`GetIdsByKeyword` 改为 Join 账号。
- [ ] 新增成员/开通租户使用邀请接受流程；已有账号不得被静默复用。
- [ ] 密码、用户名、手机号、登录/邀请邮箱及账号状态修改改为账号级；仅全局凭据或状态变化递增 `auth_version`，普通资料修改不递增；权威双写在同一事务完成。
- [ ] 超管缓存只加载平台成员关系及平台 super 角色；`VerifySuperId` 使用激活成员关系 ID。
- [ ] OAuth 增加 `account_id`、回填、第三方身份唯一约束及 `unionid` 规则；P1/P2 新旧绑定字段按写矩阵同事务保留。
- [ ] 自助注册只创建账号，不创建平台成员关系；现有裸 DAO 注册在多租户生产环境关闭。
- [ ] 账号/成员/OAuth 回滚写矩阵与切换前对账；账号停用向成员传播，成员状态不反向提升账号状态。
- [ ] 日志增加 `account_id` 与切换原/目标成员关系；租户邀请、接受、开通全程审计。
- [ ] 迁移脚本、种子 SQL、DAO 重新生成。

- [ ] 现有租户隔离、配置、字典、casbin 逻辑保持不变。

### 9.2 前端

- [ ] 登录响应增加选择租户分支与弹窗。
- [ ] `userStore` 增加 `accountId / memberId / memberships`。
- [ ] 新增“我的租户”切换器（与平台代管分开）。
- [ ] 切换租户前先清除 `viewTenantId/VIEW_TENANT_ID`，再替换 Token、清缓存、整页重载；引导请求不得携带旧代管头。
- [ ] 成员列表/编辑区分账号资料与成员关系。
- [ ] 个人中心区分账号资料与当前租户。
- [ ] 登录/切换失败提示与 `switchStatus/oldSessionStatus` 处理，不一律承诺保留原 Token。

### 9.3 测试

- [ ] 一个账号两个租户、同一手机号登录 → 出现选择租户。
- [ ] 选择租户后 Token 的 `tenantId/role/dept` 正确。
- [ ] 切换租户后当前旧 Token 失效；`MultiLogin=true` 时其他设备会话不被误删，false 时仅当前账号绑定有效。
- [ ] 旧会话登出不能删除新会话绑定；并发切换/刷新/登出无死锁、无旧 Token 复活。
- [ ] 密码/手机号修改、账号停用递增 `auth_version`，已有 Token 与选租户挑战全部失效。
- [ ] 成员删除—恢复、账号删除—恢复后旧 Token 均不复活；`MemberVersion/AuthVersion` 和 WebSocket 同步失效。
- [ ] P1/P2 新增 OAuth 后回滚仍可登录；账号停用后回滚仍拒绝，账号恢复不自动恢复成员。
- [ ] 代管态切换自有成员、再切回平台成员，启动引导均无陈旧 `X-Tenant-Id`。
- [ ] 租户 A 的权限/数据在租户 B 不可见。
- [ ] 账号停用后的下一请求起所有租户均拒绝。
- [ ] 成员关系停用/删除 → 仅该租户拒绝。
- [ ] 租户停用/到期 → 该租户成员关系不可选/不可切。
- [ ] `provisioning_status` 阻止通用状态接口直接启用待开通租户；取消/过期清理预建成员，重新发起不复用旧邀请。
- [ ] 平台成员关系与租户成员关系切换后平台权限正确收放。
- [ ] 平台超管代管与自己的租户切换互不干扰。
- [ ] 租户管理员不能接管已有账号。
- [ ] 开通租户统一先进入待接受状态；新账号接受时才创建账号/成员，已有账号接受后才激活，均不重置已有密码。
- [ ] 邀请接受与取消/停用/删除按固定行锁顺序串行化；过期、取消、账号/租户/角色状态变化后不能激活。
- [ ] 选租户挑战不可访问业务接口、不可重放、不泄漏到日志/URL，账号版本变化后失效。
- [ ] 切换/登出/账号版本变化后，旧身份 WebSocket 被服务端关闭或逐消息重验，不能依赖客户端刷新。
- [ ] OAuth 回填无重复第三方绑定；账号级唯一约束生效。
- [ ] 迁移：P2 可回滚登录；P3 或第二成员关系存在时旧模式拒绝启动。

- [ ] 现有 468 项隔离断言全部回归。

---

## 10. 分阶段实施

| 阶段 | 内容 | 退出标准 |
|---|---|---|
| P0 当前隔离加固 | 显式 SystemScope、共享表白名单、平台默认范围、只读代管、超管租户条件、共享缓存与集群对账 | MT-01 §7 的上线阻断项有代码与回归证据；生产自助注册关闭 |
| P1 可回滚模型 | 账号表（含 `auth_version`）、成员 `account_id/deleted_at/session_version`、租户 `provisioning_status` 及存量回填、事务双写、OAuth 回填/去重/账号级唯一约束；保留旧成员唯一索引和单成员限制 | 现有登录不受影响；迁移可重复；OAuth 数据可回溯；P1 回滚登录演练通过 |
| P2 认证与权限契约 | 账号权威密码/手机号/OAuth 登录、认证版本、跨实例 Token 锁与刷新校验、`selectionToken` 单成员验证；后端完成账号/成员权限拆分并关闭旧全局凭据写入口；账号停用/删除/登出及凭据或版本变化时由服务端使旧 WebSocket 失效 | 旧 Token 与旧 WebSocket 失效、并发刷新/会话、OAuth 和权限边界通过；P2 回滚登录演练通过；仍无第二成员关系 |
| P3 多成员与邀请开放 | 移除成员级全局唯一索引；上线邀请接受、已有账号加入、第二成员关系和登录选择 | 回滚守卫生效；邀请是合规入租户路径；并发状态机、选择挑战和软删新建行重入用例全绿 |
| P4 切换与开通 | `/site/switchTenant`、前端切换器、两阶段租户开通、成员切换后旧身份 WebSocket 的服务端失效 | 当前旧 Token 失效、多端不互伤、切换后的旧连接收敛；已有/新账号均须接受邀请 |
| P5 成员管理体验 | 列表 Join 账号、账号/成员编辑 UI、成员软删/恢复/重加入口 | 后端权限边界已在 P2 验证；双方言唯一约束语义一致 |
| P6 收尾 | 确认不再需要回滚后停止双写、删除冗余列/索引、文档与回归 | 既有隔离断言及新增账号/会话/迁移用例全绿，文档更新 |

---

## 11. 风险与应对

| 风险 | 影响 | 应对 |
|---|---|---|
| 同一账号多租户导致权限串用 | 高 | 每次切换重签 Token；`BindUserContext` 校验成员关系归属；前端整页刷新 |
| 旧 Token 无 `AccountId/AuthVersion/MemberVersion` | 中 | 升级后强制重新登录，不保留语义不明的兼容路径 |
| 成员或账号删除后恢复导致旧 Token 复活 | 高 | 删除、恢复分别递增 `session_version/auth_version`，恢复时重新授权并重新登录；每请求同时校验两个版本，且不得复用已撤销会话 |
| 单端绑定与并发切换/刷新 | 高 | 绑定键改用 `AccountId`；所有 Token 写路径使用跨实例账号锁并校验状态、代际和绑定；多端不删除其他会话 |
| 账号凭据变化后旧会话仍可用 | 高 | `auth_version` 每请求校验；凭据变化同步使 Token 与挑战失效 |
| 选租户挑战被重放或枚举 | 高 | 高熵散列存储、原子一次性、绑定候选集合和账号版本、禁止业务访问与日志泄漏 |
| 租户管理员接管已有账号 | 高 | 所有已有账号加入租户均须账号本人验证/接受邀请；平台超管和开通编排也不例外 |
| 成员级唯一索引移除过早 | 高 | P1/P2 保留；只有 P3 开放多成员时移除，并启用禁止旧模式回滚的守卫 |
| 账号级资料被租户管理员修改 | 高 | P2 前关闭旧写入口并完成后端权限拆分；租户管理员只改成员关系 |
| 业务外键误以为 `member.id` 是账号 | 中 | 明确 `member.id` 仍是成员关系 ID；账号 ID 只用于登录/身份 |
| 成员软删与唯一索引冲突 | 中 | PG 活跃行部分唯一索引；MySQL 活跃生成列唯一索引；邀请码仍全局唯一 |
| OAuth 仍绑定成员或第三方身份重复 | 高 | P1 回填/去重/建账号级唯一约束，P2 才切换账号权威 OAuth 登录 |
| 邀请接受与取消/停用竞争 | 高 | 统一状态机、固定行锁顺序或版本条件更新；事务提交后才广播 |
| WebSocket 保留旧身份 | 高 | 服务端关闭旧连接或逐消息/订阅重验 Token、成员与权限，不依赖前端刷新 |
| 跨租户双写绕过或丢失隔离 | 高 | 同事务专用账号 SystemScope，按 account_id 定位；禁止普通队列保证权威双写 |
| 超管缓存含非平台成员关系 | 高 | `LoadSuperAdmin` 只加载 `tenant_id=0` 的 super 成员关系 |
| P3 后试图回退旧成员登录 | 高 | P3/第二成员关系检测拒绝启动；只能向前修复或经审批恢复备份/拆分 |
| 平台代管与自有切换混淆 | 中 | 两套 UI/接口/Token 语义严格区分 |

---

## 12. 与一期文档的关系

- [01-design.md](01-design.md) 描述当前已落地的一期行为，并单列当前隔离加固项；本文不表示这些代码改造已经完成。
- 本文是**目标架构**；P3 开放多成员后，01-design 的 §3.2.1 与身份模型需按本文更新，P1/P2 仍保留旧登录回滚边界。
- 在 C 实施完成前，运维与实施仍按 [03-operations.md](03-operations.md) 的“一人多账号、用户名不同、手机号只绑一个账号”执行。
