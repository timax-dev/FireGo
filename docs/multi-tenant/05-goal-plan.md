# 多租户生产加固与 C 架构落地 Goal 计划

> Goal ID：`HG-MT-2026Q4-R2`  
> 状态：`READY`（可直接按本文从 P0-01 开始执行）  
> 制定日期：2026-12-08  
> 适用代码：HotGo v2.0（GoFrame v2 + Vue3），分支 `v2.0`  
> 数据库口径：**PostgreSQL 为实施与验收库**；MySQL 同步维护脚本，未实跑前不得声称兼容完成  
> 关联文档：[设计规范](01-design.md) · [安装与部署](02-deployment.md) · [运维手册](03-operations.md) · [C 目标架构](04-global-account-membership.md) · [闭环复审](07-closure-audit.md) · [生成器归属域](08-codegen-data-scope.md) · [P8 可执行 Goal](09-p8-goal-executable.md)

---

## 0. 一页结论

本 Goal 分两条主线、八个阶段 + 一条独立轨道：

1. **先补当前隔离缺口（P0）**：SystemScope、共享表白名单、平台默认范围、只读代管、超管条件、共享缓存、集群可靠收敛、迁移 checksum、WebSocket、自助注册。
2. **再落 C 架构（P1～P6）**：账号/成员关系分表 → 账号权威认证 → 多成员登录与邀请 → 租户切换与开通 → 成员管理体验 → 收尾清理。
3. **P7 是上线门禁**：备份、预发演练、监控告警、回滚演练、24h 观察。没有预发/生产环境时只能标记 `DEFERRED`，Goal 不得收口。
4. **P8 是独立轨道**：代码生成器数据归属域，修复归属列泄漏、补平台守卫、打通 account 域。可并行推进，不改变 P0～P7 的收口口径。

执行原则：**一次只推进一个任务；每阶段必须过门禁；失败即停，不允许用关闭隔离、跳过测试或改已发布迁移来“绕过”。**

---

## 1. Goal Statement

在保证现有租户数据不泄漏、不误写、可回滚的前提下，完成多租户隔离加固与「全局账号 + 租户成员关系」C 架构落地，使系统达到：

- 当前隔离阻断项全部关闭，跨租户读写/代管/异步/长连接均有回归证据；
- 一个账号可加入多个租户，同一手机号只属于一个账号，登录后可选择/切换租户；
- 账号、成员关系、租户生命周期、邀请、会话版本、迁移与回滚均有明确状态机；
- P6 后全量回归、前端构建、迁移幂等、回滚守卫全部通过；
- P7 上线门禁完成，或经用户书面确认 `DEFERRED` 并保持 Goal 未完成。

---

## 2. 范围

### 2.1 In Scope

- P0 当前隔离缺口加固。
- P1 账号表、成员关系字段、租户开通状态、OAuth 账号化、双写与回滚。
- P2 账号权威登录、Token 版本、跨实例会话一致性、权限拆分。
- P3 多成员关系、邀请与开通状态机、移除成员级唯一索引、P3 不可逆守卫。
- P4 登录选租户、租户切换、两阶段开通、前端交互。
- P5 成员列表/编辑、账号与成员权限边界、成员软删/恢复。
- P6 停止双写、删除冗余列/索引、文档与回归收尾。
- P7 预发/生产上线门禁。
- P8 代码生成器数据归属域（独立轨道）：平台专属登记表收敛、归属列前端隐藏、三域声明、account 域运行时前置与端到端验证。

### 2.2 Out of Scope

- 套餐计费、权益结算、发票。
- 域名白标路由与租户编码登录（C 不依赖）。
- 每租户独立库/独立 Schema（方案 B/C 物理隔离）。
- 跨租户运营报表平台。
- 账号合并工具、历史重复账号自动清洗（需人工方案）。
- 第三方 OAuth 多账号合并（只做账号级迁移与去重）。

---

## 3. 基线

| 维度 | 当前值 | 说明 |
|---|---|---|
| 当前架构 | 共享库 + `tenant_id` 行级隔离 | 一期方案 A |
| 账号模型 | 全局唯一用户名/手机号，一账号一租户 | 过渡态 |
| 回归基线 | 468 项断言全绿 | `bash scripts/test-tenant.sh --fresh` |
| 前端 | `pnpm build` 通过 | 租户页面已存在 |
| 隔离缺口 | 见 [01-design.md §7](01-design.md#7-已知限制与后续) | P0 必须关闭 |
| C 设计 | 见 [04-global-account-membership.md](04-global-account-membership.md) | 目标架构未实施 |
| 部署库 | PostgreSQL | MySQL 脚本未实跑 |
| 集群 | Redis Pub/Sub + 共享缓存 | 当前无自动重连/回放 |

**启动前置检查（P0 开始前必须完成）：**

1. `git status` 确认没有需保留的未提交修改；如有，先由用户确认。
2. 备份当前数据库；记录备份路径与时间。
3. 记录当前 `scripts/test-tenant.sh --fresh` 基线结果。
4. 确认本地 PostgreSQL、Redis（集群测试）、Go、Node 版本可用。
5. 确认分支为 `v2.0`；不自动 push，不自动部署生产。

---

## 4. Definition of Done（DoD）

Goal 完成必须同时满足：

| ID | 完成定义 | 证据 |
|---|---|---|
| DoD-1 隔离加固 | P0 阻断项全部关闭；跨租户、平台默认、共享表、代管写、超管条件、WebSocket、checksum 均有回归 | P0 evidence + 全量回归 |
| DoD-2 可迁移 | P1 账号/成员/租户状态迁移可重复执行；P1/P2 回滚登录演练通过 | 迁移日志 + 回滚日志 |
| DoD-3 可认证 | P2 账号权威登录、`auth_version`/`session_version`、跨实例 Token 锁、并发刷新/登出通过；无第二成员关系 | P2 测试日志 |
| DoD-4 可多租户 | P3 一个账号多租户、同一手机号、邀请/开通状态机、P3 不可逆守卫通过 | P3 测试日志 |
| DoD-5 可切换 | P4 登录选租户、会话内切换、旧 Token/旧 WebSocket 失效、两阶段开通通过 | P4 测试 + 前端构建/E2E |
| DoD-6 可管理 | P5 成员列表 Join 账号、账号/成员权限拆分、软删/恢复/重加入通过 | P5 测试 + 浏览器验证 |
| DoD-7 可收尾 | P6 停止双写、删除冗余列/索引、全量回归与文档更新 | 最终回归 + 文档 diff |
| DoD-8 可上线 | P7 备份、预发迁移演练、监控告警、回滚演练、24h 观察完成 | 上线检查表 + 监控截图 |

> P7 如因无预发/生产环境无法执行，只能由用户书面确认 `DEFERRED`；此时 Goal 状态保持 `IN_PROGRESS`，不得标记完成。

---

## 5. Key Results

| KR | 指标 | 目标 | 证据 |
|---|---|---|---|
| KR1 隔离闭环 | P0 阻断项关闭率 | 100% | P0 测试 + 全量回归 |
| KR2 迁移可回滚 | P1/P2 迁移幂等 + 回滚演练 | 2/2 通过 | 迁移/回滚日志 |
| KR3 认证一致性 | 多租户登录、切换、版本失效、并发会话 | 全部通过 | P2/P3/P4 测试 |
| KR4 前端可用 | 登录选租户、切换、成员管理 | `pnpm build` + E2E 通过 | 构建日志/截图 |
| KR5 可维护 | 文档、CI、证据、任务状态 | 全部更新 | 文档 + CI 日志 |
| KR6 可上线 | P7 门禁项 | 全部完成或书面 DEFERRED | 上线检查表 |

---

## 6. 阶段总览与门禁

```text
P0 当前隔离加固
  -> Gate 0：全量回归 + 安全用例
P1 可回滚模型
  -> Gate 1：迁移幂等 + P1 回滚登录
P2 认证与权限契约
  -> Gate 2：账号权威登录 + 版本/并发 + P2 回滚
P3 多成员与邀请
  -> Gate 3：多成员 + 不可逆守卫
P4 切换与开通
  -> Gate 4：切换 + 前端 + 旧会话失效
P5 成员管理体验
  -> Gate 5：成员/账号边界 + 浏览器验证
P6 收尾
  -> Gate 6：全量回归 + 文档
P7 上线门禁（需环境）
P8 代码生成器数据归属域（独立轨道，可并行）
  -> Gate 8：生成器/ORM 包测试 + 全量回归 + 前端构建
```

每阶段门禁未通过，**不得进入下一阶段**；不得以“后续再补”跳过。

---

## 7. 无人值守执行协议

本计划可直接交给执行者/代理按顺序执行，但必须遵守：

1. **一次一个任务**：按编号顺序推进；同一时间只改一个任务的代码与迁移。
2. **每任务闭环**：实现 → 定向测试 → 更新本文状态 → 写 evidence；四项齐全才算完成。
3. **每阶段门禁**：运行该阶段全量测试与检查；失败即停，记录原因，不绕过。
4. **迁移只增不改**：已发布的迁移脚本禁止编辑；变更必须新增增量脚本。checksum 不一致按 P0-09 处理。
5. **不关闭隔离**：禁止用 `multiTenant.enable=false` 作为回滚或调试手段；禁止删除租户条件、关闭审计阻断来“让测试通过”。
6. **不破坏数据**：生产/预发操作必须先备份；禁止 `git reset --hard`、强制覆盖、批量删除未确认数据。
7. **不自动发布**：不 push、不部署生产、不改 CI 密钥；P7 需用户明确授权。
8. **文档同步**：行为、配置、接口、迁移、回滚边界变化时，同步更新 01/02/03/04，不把“实施要求”写成“已完成”。
9. **阻塞即上报**：需求冲突、代码现实与设计不一致、测试环境缺失时，停止并记录，不擅自扩大/缩小范围。
10. **提交策略**：默认每个阶段完成后暂停等待用户确认；若用户明确要求无人值守提交，则每阶段一个 commit，不 push，commit message 带阶段 ID。

---

## 8. 工作分解

> 状态标记：`TODO` / `DOING` / `DONE` / `BLOCKED` / `DEFERRED`。执行时直接在本表更新。

### P0 当前隔离加固

> 目标：在不改变账号模型的前提下，先关闭当前代码的隔离缺口。P0 是 P1 的前置。

| ID | 任务 | 关键改动 | 依赖 | 验收 | 状态 |
|---|---|---|---|---|---|
| P0-01 | 显式 SystemScope | 新增系统作用域原语：`platform / tenant / specified / all / account`；无身份业务查询默认拒绝；HTTP 身份不可伪造；全租户任务逐项登记 | 无 | 无身份查询不再隐式全量；指定租户/全租户任务有授权与审计；回归通过 | DONE |
| P0-02 | 共享表白名单 | 维护显式共享表清单；未登记且无 `tenant_id` 的表在身份请求中 fail-closed；新增表检查 | P0-01 | 新表漏加 `tenant_id` 不再自动全量可读；白名单外拒绝 | DONE |
| P0-03 | 平台默认范围 | 平台公司身份默认只读 `tenant_id=0`；跨租户读取必须显式作用域 + 权限 + 审计 | P0-01 | 平台普通成员无法隐式读全量；显式跨租户用例通过 | DONE |
| P0-04 | 只读代管写守卫 | 代管态业务写请求统一拒绝；独立平台代写接口显式目标租户、单独授权、审计；覆盖 POST/PUT/PATCH/DELETE 与批量 | P0-03 | 代管态写全部拒绝；代写接口有目标/权限/审计；GET 导出不受影响 | DONE |
| P0-05 | 超管平台条件 | `LoadSuperAdmin` 只加载平台 `tenant_id=0`、company、`super` 角色；存量异常数据检查；`VerifySuperId` 使用激活成员关系 | P0-01 | 非平台 super 不被识别；超管缓存无租户污染 | DONE |
| P0-06 | ORM Hook 防覆盖 | 统一 Hook 组合器；禁止在 `handler.Model` 返回值追加 `.Hook`；静态检查/回归覆盖 `MemberInfo/MemberSummary` | 无 | 审计 Hook 不被业务 Hook 覆盖；回归通过 | DONE |
| P0-07 | 集群缓存前置校验 | `system.isCluster=true` 时必须 `cache.adapter=redis`；启动校验/明确失败；Token、绑定、登出、失败计数共享 | 无 | file 缓存 + 集群启动失败；跨节点登录/登出互通 | DONE |
| P0-08 | Pub/Sub 可靠收敛 | 订阅自动重连；启动全量加载；revision/周期对账；casbin 周期刷新；失败告警 | P0-07 | Redis 断连恢复后自动收敛；无消息回放时也有兜底 | DONE |
| P0-09 | 迁移 checksum 中止 | checksum 不一致即中止启动；测试覆盖；文档同步 | 无 | 改已应用脚本后启动失败并有明确错误 | DONE |
| P0-10 | WebSocket 身份失效 | 切换/登出/账号停用/撤权时服务端关闭旧连接或逐消息/订阅重验 | P0-01 | 旧 Token/旧身份消息被拒；前端重连非唯一防线 | DONE |
| P0-11 | 自助注册关闭 | 多租户环境禁止现有自助注册；配置/启动校验；注册入口返回明确提示 | P0-01 | 多租户下注册不可用；单租户专用部署可显式开启 | DONE |
| P0-12 | P0 回归与文档 | 全量回归、P0 专项用例、01/02/03 更新，记录 P0 evidence | P0-01～P0-11 | Gate 0 全绿 | DONE |

**Gate 0 命令：**

```bash
cd server
go test ./internal/library/hgorm/... ./internal/library/casbin/... \
        ./internal/library/tenantconf/... ./internal/library/hggen/views/...
go test ./internal/global/... ./internal/logic/admin/... ./internal/logic/middleware/...
bash ../scripts/test-tenant.sh --fresh
cd ../web && pnpm build
```

**Gate 0 必须新增/通过：** SystemScope、共享表白名单、平台默认范围、代管写、超管条件、Hook 覆盖、集群 file 缓存拒绝、Pub/Sub 重连/对账、checksum 中止、WebSocket 失效、注册关闭。

---

### P1 可回滚模型

> 目标：建立账号/成员关系 schema 与双写，但 P1 默认仍走旧 `member` 登录，保证可回滚。

| ID | 任务 | 关键改动 | 依赖 | 验收 | 状态 |
|---|---|---|---|---|---|
| P1-01 | 账号与成员 schema | 新建 `hg_admin_account`（含 `auth_version`）；`hg_admin_member` 加 `account_id/deleted_at/session_version`；`hg_sys_tenant` 加 `provisioning_status`；双方言迁移 + 种子 | 无 | 迁移可重复；字段/索引存在；存量租户回填 `active` | DONE |
| P1-02 | 账号回填与索引 | 以 `member.id` 回填 `account.id`；回填 `account_id`；活跃行部分唯一索引；P1/P2 保留旧成员唯一索引 | P1-01 | 无孤儿；无重复；P1/P2 不可出现第二成员关系 | DONE |
| P1-03 | 事务双写矩阵 | 账号/成员资料、密码、状态、OAuth 按矩阵同事务双写；SystemScope(accountId) 定位；禁止普通队列保证凭据一致性 | P1-02、P0-01 | 双写对账通过；回滚模式可登录 | DONE |
| P1-04 | OAuth 账号化 | `hg_admin_oauth` 加 `account_id`；回填/去重；账号级唯一约束；`unionid` 优先级明确 | P1-01 | 无重复绑定；OAuth 回滚可追溯 | DONE |
| P1-05 | 模式开关与回滚守卫 | `auth.membershipModel=member/account`；P1 默认 `member`；启动检查无第二成员关系；P1 回滚登录演练 | P1-03、P1-04 | P1 回滚登录成功；检测第二成员关系拒绝切回 | DONE |
| P1-06 | P1 测试与文档 | 迁移幂等、回填、双写、OAuth、回滚；更新 01/02/04 | P1-01～P1-05 | Gate 1 全绿 | DONE |

**Gate 1：**

```bash
# 迁移在一次性空库/副本库执行
bash scripts/test-tenant.sh --fresh
# P1 回滚登录演练（member 模式）
# 记录：迁移日志、回填校验 SQL、回滚登录日志
```

---

### P2 认证与权限契约

> 目标：账号权威认证、Token 版本/会话一致性、账号与成员权限拆分。P2 结束时切到 `account` 模式，但仍不允许第二成员关系。

| ID | 任务 | 关键改动 | 依赖 | 验收 | 状态 |
|---|---|---|---|---|---|
| P2-01 | 账号权威登录 | 用户名/手机号/OAuth 查账号；校验 `auth_version`；单成员直接签发；旧 member 登录入口只保留回滚 | P1-05 | 账号登录成功；旧 Token 无版本字段强制重登 | DONE |
| P2-02 | Token 版本与绑定 | Claims 增加 `AccountId/AuthVersion/MemberVersion`；绑定键按 `AccountId`；跨实例锁；刷新校验状态/版本/代际；`MultiLogin` 语义 | P2-01、P0-07 | 并发刷新/登出/切换无复活、无误删；多端不互伤 | DONE |
| P2-03 | 选择挑战 | `selectionToken` 高熵散列、原子消费、绑定账号/版本/候选集合；P2 仅单成员验证 | P2-01 | 重放/枚举/跨账号使用失败；单成员不影响体验 | DONE |
| P2-04 | 账号/成员权限拆分 | 租户管理员只改成员关系；账号资料/密码/手机号/重置仅本人或平台；关闭旧全局凭据写入口 | P2-01 | 租户管理员无法改账号级凭据；后端测试通过 | DONE |
| P2-05 | WebSocket 版本失效 | 账号停用、凭据变化、成员停用/删除、登出、切换时服务端使旧连接失效 | P0-10、P2-02 | 旧连接不能继续收发；重连后使用新身份 | DONE |
| P2-06 | P2 测试与切换 | P2 专项测试；切换 `auth.membershipModel=account`；P2 回滚演练 | P2-01～P2-05 | Gate 2 全绿；仍无第二成员关系 | DONE |

**Gate 2：**

```bash
cd server
go test ./internal/logic/admin/... ./internal/library/token/... ./internal/logic/middleware/...
bash ../scripts/test-tenant.sh --fresh
cd ../web && pnpm build
```

专项必须覆盖：`auth_version` 失效、`session_version` 失效、并发刷新、旧登出不删新绑定、`MultiLogin` 两种模式、选择挑战重放、账号停用全端失效、P2 回滚登录。

---

### P3 多成员与邀请（不可逆边界）

> 目标：开放第二成员关系、邀请与开通状态机、登录选择候选。P3 是回滚边界。

| ID | 任务 | 关键改动 | 依赖 | 验收 | 状态 |
|---|---|---|---|---|---|
| P3-01 | 开放多成员 | P3 才移除 `uk_admin_member_username/mobile`；活跃成员唯一索引；软删行重入规则 | P2-06 | 同账号多租户可建；同租户唯一；软删重入正确 | DONE |
| P3-02 | 邀请与开通状态机 | 邀请表；`provisioning_status=pending/active/cancelled/expired`；接受/取消/过期；固定锁顺序/版本条件 | P3-01 | 并发接受/取消/停用无交错；过期/取消不可激活 | DONE |
| P3-03 | 多成员登录选择 | 登录返回候选；选择后签发；候选只含展示字段；不泄漏租户归属 | P3-01、P2-03 | 一账号两租户登录可选；单租户体验不变 | DONE |
| P3-04 | 不可逆守卫 | 检测第二成员关系或 P3 schema 时禁止 `member` 模式启动；回滚拒绝有明确错误 | P3-01 | P3 后回滚被拒；P2 回滚仍可 | DONE |
| P3-05 | P3 测试与文档 | 多成员、邀请、选择、不可逆守卫；更新 01/03/04 | P3-01～P3-04 | Gate 3 全绿 | DONE |

**Gate 3 必测：** 同一手机号一账号两租户、第二成员关系、邀请接受/取消/过期、并发状态机、P3 回滚拒绝、软删重入、旧 Token 不复活。

---

### P4 切换与开通

> 目标：会话内切换自有成员关系；两阶段租户开通；前端选择/切换。

| ID | 任务 | 关键改动 | 依赖 | 验收 | 状态 |
|---|---|---|---|---|---|
| P4-01 | 我的租户与切换 | `/site/myTenants`、`/site/switchTenant`；`pending/active/revoked` 会话状态；旧 Token 撤销/新 Token 激活顺序；审计前后租户 | P3-03、P2-02 | 切换成功；旧 Token 失效；失败返回 `switchStatus/oldSessionStatus` | DONE |
| P4-02 | 两阶段开通 | `/tenant/open` 先建 pending 邀请；接受后激活账号/成员/租户；已有账号不重置密码；排除租户管理菜单 | P3-02 | 新/旧账号开通均需接受；取消/过期清理预建成员 | DONE |
| P4-03 | 前端登录选择与切换 | 登录选择租户弹窗；顶部“我的租户”切换器；与平台代管分开；清缓存/换 Token/整页刷新 | P4-01 | 构建通过；选择/切换/退出 E2E 通过 | DONE |
| P4-04 | P4 测试与文档 | 后端专项 + 前端 E2E + 更新 01/03/04 | P4-01～P4-03 | Gate 4 全绿 | DONE |

**Gate 4：** 切换后旧 Token/旧 WebSocket 失效；多端模式不误删其他设备；两阶段开通接受前不可登录；前端整页刷新后身份/菜单/字典/配置正确。

---

### P5 成员管理体验

| ID | 任务 | 关键改动 | 依赖 | 验收 | 状态 |
|---|---|---|---|---|---|
| P5-01 | 成员列表/编辑拆分 | 列表 Join 账号；账号资料与成员关系分表单；租户管理员只能改成员关系 | P2-04 | 列表显示账号+租户；越权编辑被拒 | DONE |
| P5-02 | 软删/恢复/重加入 | 成员软删、恢复、重新加入；`session_version` 递增；旧 Token 不复活 | P3-01 | 删除/恢复/重加入用例通过 | DONE |
| P5-03 | 个人中心与我的租户 | 账号资料、当前租户、我的租户列表；与平台代管区分 | P4-03 | 浏览器验证通过 | DONE |
| P5-04 | P5 测试与文档 | 后端 + 前端 + 文档 | P5-01～P5-03 | Gate 5 全绿 | DONE |

---

### P6 收尾

| ID | 任务 | 关键改动 | 依赖 | 验收 | 状态 |
|---|---|---|---|---|---|
| P6-01 | 停止双写 | 稳定一个发布周期后停止双写；删除成员冗余凭据列/索引；保留必要追溯字段 | P5-04 | 登录/资料/密码/OAuth 全部走账号；回归通过 | DEFERRED（破坏性，需稳定发布周期+备份；已备 .disabled 迁移） |
| P6-02 | 最终回归与文档 | 全量回归、前端构建、CI、01～04 更新、证据归档 | P6-01 | Gate 6 全绿 | DONE |

**Gate 6：**

```bash
bash scripts/test-tenant.sh --fresh
cd web && pnpm build
cd ../server && go test ./...   # 至少覆盖多租户相关包
```

---

### P7 上线门禁（需环境，不可自动完成）

| ID | 任务 | 验收 | 状态 |
|---|---|---|---|
| P7-01 | 数据库完整备份并记录路径 | 备份文件 + 校验 | DONE（本地 staging 实测，见 evidence/p7/） |
| P7-02 | 预发迁移演练与数据核对 | 演练报告 + 每租户数据抽样 | DONE（本地 staging 实测，见 evidence/p7/） |
| P7-03 | 监控告警配置（`syncCasbin`、审计阻断、登录失败、62 突增、慢查询、迁移锁、缓存/订阅） | 告警截图/配置 | DONE（本地 staging 实测，见 evidence/p7/） |
| P7-04 | smoke：平台登录、租户登录、选择/切换、列表、详情、编辑、导出、附件 | 通过记录 | DONE（本地 staging 实测，见 evidence/p7/） |
| P7-05 | 回滚演练（应用回滚、缓存/订阅恢复、P3 后回滚拒绝） | 回滚记录 | DONE（本地 staging 实测，见 evidence/p7/） |
| P7-06 | 24 小时观察 | 错误日志/慢查询/审计抽查 | PARTIAL（已采样，24h 未满；见 evidence/p7/） |

> 无预发/生产环境时，P7 只能由用户书面确认 `DEFERRED`；Goal 保持 `IN_PROGRESS`。

---

### P8 代码生成器数据归属域（2026-12-09 新增，独立轨道）

> **可执行 Goal 文档：[09-p8-goal-executable.md](09-p8-goal-executable.md)** —— 含逐任务前置阅读、验收断言、测试规范、测试代码安全规范、安全自查清单。本表仅为索引，执行以 09 为准。
> 设计依据：[08-codegen-data-scope.md](08-codegen-data-scope.md)（含 Q1～Q4 决策与实测证据）。
> 定位：**独立轨道**，不改变 P0～P7 的 DoD-8 口径，不阻塞 P7-06 的 24h 观察；但 P8 产物不得在 P7 收口前引入回归。
> 动因：生成器当前只认识租户一个维度，存在四类实测缺陷——归属列泄漏到前端（G1）、不识别 `account_id`（G2）、归属维度不可声明（G3）、平台级模块不产出守卫（G4），叠加「目录级平台专属菜单漏登记」的运行时空洞。

| ID | 任务 | 关键改动 | 依赖 | 验收 | 状态 |
|---|---|---|---|---|---|
| P8-01 | 平台专属登记表收敛（A0） | `consts/tenant.go` 合并为 `PlatformOnlyModules`（权限前缀 + 菜单名 + 理由）；新增 `IsPlatformOnlyMenuName`；`resolveOpenMenuIds` 与 `package.go` 改用统一入口，修掉 `package.go:303` 页面级死代码 | 无 | 既有 9 前缀 + `system_tenant` 行为不变；新增页面名匹配用例 | DONE |
| P8-02 | 归属列七输出面收敛（A） | 归属列改物理列名识别（`tenant_id/merchant_id/user_id/account_id`）；L1 恒隐藏（`State`/`rules`/编辑表单/搜索表单/`ListInp`）+ L2 平台可见（columns/详情/导出）；`created_by` 不列为归属列 | 无 | 生成产物 L1 面无归属列；单测锁定（详见 09 §4） | DONE |
| P8-03 | 数据归属域声明（B） | `options.dataScope`（platform/tenant/account）+ 推断规则 + `CurdStep` 扩展；platform 域产出 `RequirePlatformIdentity`；account 域经 `handler.Override` 强制 `FilterAuth:false`；登记表缺口 Preview 提示 / Build 拒绝 | P8-01、P8-02 | 三域模板快照通过；未登记 platform 模块 Build 被拒 | DONE |
| P8-04 | 账号域运行时（C） | R1 账号归属填充（组合进 `TenantHooks`，不得独立 `.Hook`）、R2 `FilterAccount`（ModelHandler）、R3 账号归属表登记、R4 账号级唯一性；`hgorm.AccountScopeSupported()` 能力探测 | 独立计划 | 账号 A/B 隔离用例；伪造 `accountId` 被忽略；`TestNoHookOverride` 通过 | DONE |
| P8-05 | 端到端（D） | account 域 demo 表全流程生成 + 隔离/一致性用例；接入回归脚本 | P8-03、P8-04 | Gate 8 全绿 | DONE |

**Gate 8：**

```bash
cd server && go test ./internal/library/hggen/... ./internal/library/hgorm/...
bash scripts/test-tenant.sh --fresh   # 断言数不得少于 615
cd ../web && pnpm build
```

> 顺序建议：**P8-01 与 P8-02 可立即并行合入**（互不依赖，均为缺陷修复，风险低）；P8-03 依赖两者；P8-04 可并行；P8-05 最后。
> 若在 P7 收口前执行，P8 任一任务失败即停并上报，不得以「生成器改动」为由放宽 Gate 8。
> 测试代码须遵守 [09-p8-goal-executable.md](09-p8-goal-executable.md) §6 安全规范（禁止连开发库、事务回滚兜底、不向仓库落盘、无真实凭据）。

---

## 9. 配置与迁移清单

### 9.1 关键配置

```yaml
multiTenant:
  enable: true            # 多租户部署必须 true；禁止用 false 回滚
  auditSelect: true
  blockOnMissing: true
  usableCacheTTL: 30

system:
  isCluster: true         # 多实例必须
cache:
  adapter: redis          # 多实例必须共享 Token/绑定/登出状态
lock:
  driver: ""              # 空=按方言；可选 redis，但迁移锁默认不需要改

auth:
  membershipModel: member # P1/P2 可回滚；P3 后禁止 member
```

### 9.2 迁移清单

| 阶段 | 新增/变更 |
|---|---|
| P1 | `hg_admin_account`；`member.account_id/deleted_at/session_version`；`tenant.provisioning_status`；`oauth.account_id`；`log.account_id` |
| P3 | 移除 `uk_admin_member_username/mobile`；活跃成员唯一索引；邀请表 |
| P4 | 会话状态/选租户挑战存储（Redis 或等价共享存储） |
| P6 | 删除成员冗余凭据列/索引 |

要求：PG 使用 `timestamptz`、部分唯一索引；MySQL 使用生成列模拟部分唯一；每份脚本幂等；已发布脚本不改；checksum 不一致中止启动。

---

## 10. 测试矩阵与命令

### 10.1 必测场景

| 编号 | 场景 | 阶段 |
|---|---|---|
| MT-01 | 无身份业务查询默认拒绝/显式 SystemScope 放行 | P0 |
| MT-02 | 未登记无 `tenant_id` 表拒绝；共享表白名单放行 | P0 |
| MT-03 | 平台普通成员默认只读平台；显式跨租户需权限+审计 | P0 |
| MT-04 | 代管态写全部拒绝；独立代写接口显式目标+审计 | P0 |
| MT-05 | 非平台 super 不识别；平台 super 正常 | P0 |
| MT-06 | 业务 Hook 不覆盖审计 Hook | P0 |
| MT-07 | 集群 + file 缓存启动失败；Redis 共享登录/登出 | P0 |
| MT-08 | Redis 断连恢复、revision 对账、casbin 周期刷新 | P0 |
| MT-09 | checksum 不一致启动失败 | P0 |
| MT-10 | 旧 WebSocket 身份失效 | P0/P2 |
| MT-11 | 账号回填、双写、OAuth 去重、P1 回滚登录 | P1 |
| MT-12 | `auth_version`/`session_version` 失效；并发刷新/登出/切换 | P2 |
| MT-13 | 一账号两租户、同一手机号、登录选择 | P3 |
| MT-14 | 邀请接受/取消/过期/并发 | P3 |
| MT-15 | P3 不可逆守卫 | P3 |
| MT-16 | 会话内切换、旧 Token/旧 WebSocket 失效 | P4 |
| MT-17 | 两阶段开通、已有账号不重置密码 | P4 |
| MT-18 | 成员列表 Join 账号、账号/成员权限拆分、软删/恢复 | P5 |
| MT-19 | 全量回归 468+ 新增用例 | P6 |

### 10.2 命令

```bash
# 全量租户回归（独立全新库）
bash scripts/test-tenant.sh --fresh

# 保留验证库便于排查
bash scripts/test-tenant.sh --fresh --keep

# 后端重点包
cd server
go test ./internal/library/hgorm/... ./internal/library/casbin/... \
        ./internal/library/tenantconf/... ./internal/library/hggen/views/...
go test ./internal/global/... ./internal/logic/admin/... ./internal/logic/middleware/...
go test ./internal/library/migrate/... ./internal/library/token/... ./internal/library/storager/...

# 前端
cd web && pnpm build
```

---

## 11. 证据与提交规范

### 11.1 证据

统一放在 `docs/multi-tenant/evidence/`：

```text
YYYY-MM-DD_{TASK-ID}_{kr}-{n}.log
YYYY-MM-DD_{TASK-ID}_{kr}-{n}.png
```

示例：

```text
2026-12-09_P0-01_kr1-systemscope.log
2026-12-10_P1-02_kr2-backfill.log
2026-12-12_P3-03_kr3-login-select.log
```

要求：

- 每个任务至少一份命令输出或测试日志；
- 失败记录保留，不清理；
- 截图只用于 UI/监控/告警，不替代测试日志；
- 证据中不得包含密码、Token、手机号等敏感信息。

### 11.2 提交

- 默认每阶段完成后暂停，向用户汇报 diff、测试、证据、风险；
- 用户明确要求无人值守时，每阶段一个 commit，不 push；
- commit message 使用 `feat(tenant): P0-xx ...` / `fix(tenant): ...` / `docs(tenant): ...`；
- 不提交 `config.yaml`、密钥、临时库、`.temp`；
- P3 移除唯一索引的迁移必须单独 commit 并在说明中标注“不可逆边界”。

---

## 12. 风险与决策

### 12.1 关键决策（默认值，执行前可调整）

| ID | 决策 | 默认 | 说明 |
|---|---|---|---|
| D1 | 账号回填 ID | `account.id = member.id` | 迁移最简单；需锁定写入窗口并调整序列 |
| D2 | 多租户登录交互 | 先认证后选租户 | 不在登录前输入租户编码 |
| D3 | P1/P2 登录模式 | P1 `member`，P2 切 `account` | 保证可回滚 |
| D4 | 已有账号加入租户 | 必须邀请/本人接受 | 平台超管也不能静默接管 |
| D5 | 平台人员模型 | `tenant_id=0` 成员关系 | 复用现有平台守卫 |
| D6 | 开放多成员阶段 | P3 | P3 前保留成员级唯一索引 |
| D7 | 集群本地缓存 | 集群 + file 直接拒绝启动 | 避免跨节点登录态不一致 |
| D8 | 上线环境 | 由用户提供 | 无环境则 P7 DEFERRED |
| D9 | account 域菜单归属 | **平台专属** | 账号级数据属自然人、不属任何租户；授予租户角色等于让租户决定跨租户数据可见性（2026-12-09 已定） |
| D10 | 平台专属清单维护方式 | **生成器不改常量；Preview 提示 + Build 拒绝** | 自动写 `consts` 会改变全平台授权且需重启才生效；只告警又拦不住漏配（§2.6 事故根因）。由登记表 + fail-closed 兜住 |
| D11 | 是否独立 `member` 域 | **不独立**，保持三域 platform/tenant/account | `FilterAuth` 按表字段自动触发，`created_by`/`member_id` 已由既有生成逻辑覆盖，独立枚举产物逐字节相同、只会误导维护者 |
| D12 | account 域与 `FilterAuth` | **强制 `FilterAuth:false`** | `FilterAuth` 用当前成员关系的角色 `DataScope`，会按租户反向污染账号级数据，破坏跨租户一致性 |
| D13 | 平台超管跨账号只读 | **暂不开放** | 账号级数据（设备/收藏/通知设置）排查价值低；开放需第三种审计口径，待真实运维诉求 |

> D9～D13 的完整论证与证据见 [08-codegen-data-scope.md](08-codegen-data-scope.md) §10；变更任一项须同步该文档与本表。

### 12.2 主要风险

| 风险 | 应对 |
|---|---|
| P0 加固与现有业务冲突 | 每项加回归；SystemScope 先适配登录/队列/定时任务；失败即停 |
| P1 回填 ID 冲突 | 迁移事务/锁；序列对齐；回填校验 |
| P2 Token 改造导致全端下线 | 旧 Token 强制重登；灰度发布；回滚演练 |
| P3 移除唯一索引不可逆 | P3 前完成 P1/P2 回滚演练；P3 后禁止 `member` 模式 |
| 邀请/开通状态机并发 | 固定锁顺序/版本条件；并发测试 |
| 前端切换残留缓存 | 换 Token + 清字典/配置/标签页 + 整页刷新 |
| 集群广播不可靠 | 重连、revision、周期对账、启动全量加载；不依赖单次广播 |
| 生产环境缺失 | P7 DEFERRED，Goal 不收口；取得环境后补做 |

---

## 13. 停止条件与上报

出现以下任一情况，执行必须停止并上报，不得继续“猜着改”：

- P0 门禁失败且原因涉及产品语义（平台默认范围、共享表白名单）；
- P1 回填出现孤儿/重复/身份错配；
- P2 并发测试出现 Token 复活、误删新会话、跨账号串用；
- P3 并发邀请/开通出现状态交错，或回滚守卫失效；
- P4 切换后旧 Token/旧 WebSocket 仍有效；
- 需要修改已发布迁移、需要关闭隔离、需要生产写操作；
- 缺少预发/生产环境导致 P7 无法执行。

上报格式：任务 ID、现象、复现步骤、影响范围、已尝试方案、建议选项、证据路径。

---

## 14. 进度跟踪

> 执行时逐项更新；`DONE` 必须有 evidence 路径。

| 阶段 | 任务数 | DONE | BLOCKED | 门禁 |
|---|---:|---:|---:|---|
| P0 | 12 | 12 | 0 | PASS（518 断言 + pnpm build） |
| P1 | 6 | 6 | 0 | PASS（554 断言 + pnpm build） |
| P2 | 6 | 6 | 0 | PASS（579 断言 + pnpm build，account 模式） |
| P3 | 5 | 5 | 0 | PASS（589 断言 + pnpm build） |
| P4 | 4 | 4 | 0 | PASS（606 断言 + pnpm build） |
| P5 | 4 | 4 | 0 | PASS（615 断言 + pnpm build） |
| P6 | 2 | 1 | 0 | Gate6 PASS；P6-01 DEFERRED（已书面确认） |
| P7 | 6 | 5 | 0 | P7-01～05 DONE（本地 staging 实测）；P7-06 PARTIAL（24h 未满） |
| P8 | 5 | 5 | 0 | P8-01～P8-05 DONE（`--fresh` 754 断言） |

---

## 15. 最终交付物

- [x] P0 隔离加固代码与回归证据。
- [x] 账号/成员/租户状态迁移脚本（PG + MySQL）与种子更新（p9、p10）。
- [x] 账号权威登录、Token 版本/会话一致性、权限拆分。
- [x] 多成员登录选择、邀请/开通状态机、租户切换。
- [x] 前端登录选择、我的租户（成员管理沿用既有页面）。
- [x] P6 最终回归与文档（615 断言；P6-01 停双写 DEFERRED）。
- [x] 01～04 文档按实施结果更新。
- [x] P7 上线检查表、监控告警、回滚演练、24h 观察。
  - **本地 staging 实测（2026-12-08）**：P7-01 备份+校验、P7-02 迁移演练、P7-03 告警规则（12 条结构校验）、P7-04 smoke（10/10 真实 HTTP）、P7-05 回滚演练（含 P3 不可逆守卫拒绝 member 模式、Redis 重启后订阅自动重连收敛）均 **DONE**，证据见 `evidence/p7/` 与 `p7-checklist.md`。
  - **P7-06 24h 观察为 PARTIAL**：已真实启动采样（服务健康 200、审计阻断 0、Redis PONG、订阅重连计数），但 24h 时间窗口不可压缩，需服务持续运行满 24h 后按 `p7-checklist.md` 回填。
- [x] 本文件 §14 状态全部 `DONE` 或明确 `DEFERRED`。
  - 当前：P0–P6-02 DONE；P6-01 经用户书面确认 DEFERRED；P7-01～05 本地 staging 实测 DONE，P7-06 PARTIAL（24h 未满）。
  - **2026-12-08 闭环复审**：对 P0–P6 交付做端到端复审，修复 9 个缺口（含 5 个可越权利用项），
    全部用回归用例锁定，见 [07-closure-audit.md](./07-closure-audit.md)。
  - 按 §4 DoD-8 / §13：P7-06 满 24h 回填后，DoD-8 方完全满足；在此之前 Goal 保持 **IN_PROGRESS**。

---

## 16. 执行入口

从 **P0-01** 开始，按编号顺序推进。每个任务完成后：

1. 运行该任务定向测试；
2. 写 evidence；
3. 更新 §8 状态与 §14 统计；
4. 阶段结束运行 Gate 命令；
5. 向用户汇报后再进入下一阶段（除非用户明确要求无人值守连续执行）。
