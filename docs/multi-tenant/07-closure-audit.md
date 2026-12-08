# 多租户闭环审查报告（2026-12-08）

> 范围：P0–P6 全部交付之后，对「多租户隔离是否闭环」做一次端到端复审。
> 方法：按 6 条链路逐项审查（读取入口、登录/身份、写入归属、异步路径、平台模块、状态机），
> 每个发现都用可执行的回归用例锁定，最后跑全量 `scripts/test-tenant.sh --fresh`。

---

## 1. 结论

**已闭环（有测试锁定）。** 本轮共发现并修复 **9 个真实缺口**，其中 3 个属可越权利用的安全缺陷：

| # | 缺口 | 严重度 | 可利用性 |
|---|------|--------|----------|
| 1 | 字典列表跨租户读（`DictData.List` 绕过可见范围） | 高 | 租户身份直接读到其他租户字典行 |
| 2 | 日志详情跨租户读（`Log.View` 切换为裸 DAO） | 高 | 凭 id 读取任意租户操作日志（可能含请求参数） |
| 3 | 接受邀请无令牌校验（`/site/acceptInvitation` 公开接口） | 高 | 枚举 inviteId+tenantId 接管待开通租户 |
| 4 | 部门类型提权（租户可把部门改成 company） | 高 | 变为平台身份，绕过全部平台级守卫 |
| 5 | 租户成员可持有平台角色 | 高 | 继承平台菜单授权（casbin 放行） |
| 6 | 平台模块缺少逻辑层守卫 | 中 | 菜单误授即可改定时任务/黑名单/菜单/插件 |
| 7 | 开通租户仅排除 `/tenant/*` | 中 | 新租户角色被授予平台模块权限 |
| 8 | 登录前短信/邮件频控失效 | 中 | 无身份 → 读取 fail-closed → 限额恒放行（短信轰炸/费用） |
| 9 | 邀请过期状态机无出口 | 低 | 过期邀请把租户永久留在 pending+停用 |

---

## 2. 逐项说明

### 2.1 字典列表跨租户读（C01）

`SysDictData.List` 曾直接使用 `dao.SysDictData.Ctx(ctx)`，绕过 `tenantconf.DictDataModel`
的「平台默认 + 本租户整类覆盖」收敛逻辑。租户只要传入他租户同名字典 type，即可读到对方数据行。

- 修复：`List`/`Select` 统一走 `tenantconf.DictDataModel(ctx)`。
- 用例：`internal/logic/sys/tenant_isolation_closure_test.go` C01/C01b（两租户同 type 夹具，断言 leaked=0）。

### 2.2 日志详情跨租户读（C02）

`SysLog.View` 曾切到裸 `dao.SysLog.Ctx(ctx)`（为关联登录日志），丢失租户过滤。

- 修复：始终使用 `s.Model(ctx)`。
- 用例：同文件 C02/C02b/C02c（租户 A 读租户 B 的日志 id，必须为空或报错）。

### 2.3 接受邀请无令牌校验（R2-1）

`/site/acceptInvitation` 在 `exceptLogin` 中（登录前可调用），旧实现只校验
`inviteId + tenantId + status=pending`。两者都是自增/可枚举值，攻击者遍历即可代为「接受」，
从而激活任意待开通租户并拿到该租户管理员成员关系。

- 修复：
  - `hg_admin_tenant_invite.invite_token` 落库为 `md5(raw)`，明文只在开通响应中返回一次；
  - `AcceptInvitationInp.InviteToken` 必填，服务端用 `subtle.ConstantTimeCompare` 比对；
  - 令牌缺失/错误统一返回「邀请无效、已过期或已被处理」，不泄漏区分信息。
- 用例：`two_phase_open_test.go` TP04b（缺令牌被拒）、TP04c（错误令牌被拒）、
  TP02 断言响应确实带令牌。

### 2.4 部门类型提权（R2-2）

身份类型 `DeptType` 来自 `hg_admin_dept.type`，而部门是租户可编辑的数据。
旧实现 `resolveTenant(ctx, mb, deptType)` 只看 `deptType == company` 就直接返回平台身份
（`tenantId=0`）。租户管理员只要编辑自己的部门为 `company`，下一次请求即成为平台身份。

- 修复（两层）：
  1. **写入侧**：`AdminDept.Edit` 拒绝非平台身份写入 `type=company`；
  2. **解析侧**：`resolveTenant` 改为接收 `*entity.AdminDept`，平台身份要求
     「`type=company` + `member.tenant_id=0` + `dept.tenant_id=0`」三者同时成立；
     租户身份要求 `dept.tenant_id == member.tenant_id`。
- 用例：`internal/logic/admin/tenant_resolve_test.go` TU16b/TU16c/TU16d；
  `internal/logic/admin/dept_escalation_test.go` DE01–DE05。

同时把 `getLoginRoleAndDept` 的字段列表补上 `tenant_id`（漏取会让所有租户成员被误判归属不一致）。

### 2.5 租户成员持有平台角色（R2-2 关联）

`role_id` 决定 casbin 菜单权限。成员若挂平台角色（`tenant_id=0`，如 `super`/`manage`），
即继承平台菜单授权。

- 修复：`assertRoleAndDeptOwnership` 拒绝「租户成员的 role.tenant_id=0」。
  对「他租户自建角色 / 存量共享角色」不阻断（其数据访问仍按成员 `tenant_id` 过滤），
  但记 warning 供运维收敛 —— 存量升级环境中这类行真实存在，强拒绝会让整批租户无法登录。

### 2.6 平台模块缺少逻辑层守卫（R2-3）

定时任务、黑名单、菜单、代码生成、插件、服务许可证、套餐都是**平台统一维护的共享数据**
（多数表无 `tenant_id`，读写不受租户过滤约束，写入还是裸 DAO）。
原先只有套餐有 `assertPlatform`，其余完全依赖 casbin 菜单授权。

- 修复：新增 `hgorm.RequirePlatformIdentity(ctx, action)`（fail-closed：身份存在
  + `tenant_id=0` + `dept_type=company` 三重校验），接入：
  `SysCron`(Delete/Edit/Status/OnlineExec)、`SysCronGroup`、`SysBlacklist`、
  `SysGenCodes`、`SysAddons`、`SysServeLicense`、`AdminMenu`(Edit/Delete)，
  并把套餐的 `assertPlatform` 统一改为该函数。
- 用例：`tenant_closure_round2_test.go` R2-3a…R2-3g。

### 2.7 开通租户仅排除 `/tenant/*`（R2-4）

`resolveOpenMenuIds` 只剔除租户管理子树，其余平台模块会被模板角色复制给新租户。

- 修复：新增 `consts.PlatformOnlyPermissionPrefixes`（9 个前缀）+ `IsPlatformOnlyPermission`，
  开通裁剪与逻辑层守卫**同源**，避免两处漂移。
- 用例：同文件 R2-4（9 个必须拒绝 + 6 个必须放行）。

### 2.8 登录前短信/邮件频控失效（R2-5）

`/sms/send` 是 `exceptLogin` 接口；`SendCode`/`VerifyCode` 用 `s.Model(ctx)` 读历史记录做
间隔与单 IP 日限额。无身份 + 无 `SystemScope` → `FilterTenant` fail-closed（`WHERE 1=0`）
→ 查询恒空 → `AllowSend` 直接放行。邮件 `SysEmsLog.Send` 同理。

- 修复：`smsScopedCtx` / `emsScopedCtx` 在「无身份且未声明作用域」时补
  `contexts.NewAllScope("sms:send" / "ems:send")`；已登录身份不受影响（仍按本租户过滤）。

### 2.9 邀请过期状态机无出口（R2-6）

`ExpireInvite` 存在但无调用方，过期邀请会把租户永久留在 `pending` + 停用。

- 修复：
  - `ExpireInvite` 提升为 `ISysTenant` 方法；
  - 新增 `internal/crons/tenant_invite.go`（`tenant_invite_expire`，5 分钟一轮，单轮 200 条）；
  - 迁移 `p14_tenant_invite_cron_pgsql.sql` / `_mysql.sql` 注册任务，种子库同步补行。

---

## 3. 复审后确认「本身正确」的项

| 链路 | 结论 |
|------|------|
| 平台默认作用域 | 平台普通成员收敛到 `tenant_id=0`，超管跨租户读需 `PlatformOpsOption()` 且写审计 |
| 只读代管 | ORM `SaveTenant` 拒绝写入 + `AdminAuth` 拒绝 POST/PUT/PATCH/DELETE，双保险 |
| 共享表白名单 | 未登记且无 `tenant_id` 的表对租户身份 fail-closed（`hg_admin_role_menu` 故意不登记） |
| 登录/切换 Token | `auth_version` / `session_version` 双版本，pending→revoke→activate |
| 选租户挑战 | `selectionToken` 高熵 + 原子消费 + 候选集校验，重放被拒 |
| 角色类型提权 | `super` 编码保留，`LoadSuperAdmin` 三重条件（平台租户 + company 部门 + super 角色） |
| 队列日志归属 | 生产侧把 `tenant_id` 固化进载荷，消费侧保持裸直连（不依赖无身份钩子） |
| 定时任务 | `GenCronCtx` 显式 `NewAllScope`，逐次审计 |
| WebSocket | 每条消息重验身份 + Token 会话状态 + 版本比对 |
| 租户软删 | 软删 + 停用同事务，可用性缓存主动失效并广播 |
| 裸 DAO 使用点 | 均为「登录前无法确定身份」或「日志消费无身份」等有明确理由的场景，且读取侧仍走 `s.Model` |

---

## 4. 回归

```bash
bash scripts/test-tenant.sh --fresh    # 从种子新建独立验证库，不触碰开发库
```

覆盖 13 个包：`hgorm`、`casbin`、`tenantconf`、`hggen`、`migrate`、`cache`、`pubsub`、
`websocket`、`logic/admin`、`logic/sys`、`logic/middleware`、`global`、`storager`。

断言结果见提交说明与 CI 日志。

---

## 5. 遗留（非本次范围）

- **P6-01 停止双写**、**P7 上线门禁** 仍为 DEFERRED（需预发/生产环境，已书面确认）。
- 存量「角色租户归属不一致」数据未强清（登录记 warning）。建议上线前执行：
  ```sql
  SELECT m.id, m.username, m.tenant_id, r.id role_id, r.tenant_id role_tenant
    FROM hg_admin_member m JOIN hg_admin_role r ON r.id = m.role_id
   WHERE m.tenant_id <> r.tenant_id;
  ```
  对平台角色（`role_tenant=0` 而成员非 0）必须整改，否则该成员会被拒绝登录。
