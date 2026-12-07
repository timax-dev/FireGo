# 多租户升级改造计划

> 状态：规划稿 v1.0（改造已执行，进度与结论见 [Goal 计划](改进计划.md) 与 [Goal 复盘](Goal复盘.md)）  
> 适用版本：HotGo v2.0（GoFrame v2.10.3 + Vue3）  
> 关联文档：[SaaS 多租户（现状说明）](../guide-zh-CN/sys-tenant.md)、[实施清单](实施清单.md)

## 文档索引

| 文档 | 用途 |
|---|---|
| [Goal 计划](改进计划.md) | 工作分解、KR/DoD、当前状态与证据索引 |
| [实施清单](实施清单.md) | 逐项改造口径与自动化断言矩阵 |
| [前端实施方案](前端实施方案.md) | 前端改造与红线 |
| **[安装与部署](安装与部署.md)** | 全新安装、存量升级、迁移机制、集群前提、回滚 |
| **[运维手册](运维手册.md)** | 租户生命周期、代管、审计查询、缓存一致性、故障排查、告警清单 |
| **[Goal 复盘](Goal复盘.md)** | KR/DoD 逐项核对、遗留项、经验与下一步 |

---

## 0. 一页结论

- HotGo 已经有一套“部门树 + `tenant_id` 行级过滤”的多租户原型，但只完成了演示闭环。
- 一期采用**方案 A：共享库 + 行级隔离（GoFrame 原生实现）**，改造量最小、上线最快。
- 方案 B（每租户 Schema / 分表）和方案 C（每租户独立库）不在一期范围，作为后续按客户分级的隔离开关。
- 工期预估：最小可演示版本约 **2 周**；生产可用版本 1 名后端约 **5～6 周**，2 名后端并行约 **3～4 周**。
- 验收底线：两个租户互相访问对方数据（列表、详情、编辑、删除、导出、附件）必须全部失败。

---

## 1. 背景与现状

### 1.1 现有实现

| 能力 | 现有代码 | 说明 |
|---|---|---|
| 组织类型 | `server/internal/consts/dept.go` | 部门类型分为 `company / tenant / merchant / user` |
| 登录身份 | `server/internal/logic/admin/site.go` | 登录时把 `DeptId`、`DeptType`、`RoleId` 写入 `Identity` |
| 租户关系反查 | `server/internal/library/hgorm/dao_tenant.go` | 沿部门树查找租户 / 商户 / 用户负责人 |
| 写入维护 | `server/internal/library/hgorm/hook/tenant.go` | `SaveTenant` 自动填充并校验 `tenant_id / merchant_id / user_id` |
| 读取过滤 | `server/internal/library/hgorm/handler/tenant.go` | 根据部门类型选择过滤字段，用当前用户 ID 过滤 |
| 过滤开关 | `server/internal/library/hgorm/handler/handler.go` | `handler.Option{FilterTenant: true}`，需业务显式开启 |
| 演示模块 | `server/addons/hgexample/` | 多租户订单示例 |

### 1.2 关键缺口

1. `Identity` 没有 `TenantId`，过滤器把“当前用户 ID”当租户 ID 使用，只有租户负责人本人登录才正确。
2. 租户过滤不是默认开启，新模块漏写 `FilterTenant` 就会跨租户泄露。
3. 没有独立的租户主数据表，租户无法独立管理状态、到期、套餐、域名。
4. 平台表与租户表没有明确划分，字典、配置、菜单、角色、附件、日志存在互相可见风险。
5. 唯一性约束是全局的，不同租户不能使用相同用户名、手机号、订单号。
6. 后台任务、队列、定时任务不经过 HTTP 中间件，当前实现拿不到租户上下文。

---

## 2. 目标与非目标

### 2.1 一期目标

- 建立独立租户主数据，支持租户开通、停用、到期。
- 登录身份、请求上下文、Token 全链路携带 `TenantId`。
- 租户数据读写默认隔离，业务代码尽量无感。
- 平台运营端与租户业务端权限边界清晰。
- 具备跨租户越权测试、日志审计和回滚能力。

### 2.2 一期非目标

- 不实现每租户独立数据库 / 独立实例（方案 C）。
- 不实现每租户 Schema / 分表（方案 B）。
- 不做租户计费、发票、套餐结算，只保留套餐字段。
- 不做跨租户运营报表平台，先提供基础租户统计。

---

## 3. 方案对比与选型

| 方案 | 隔离级别 | 首次改造 | 上线后运维 | 适用场景 |
|---|---|---|---|---|
| **A 共享库 + 行级隔离** | 行级 | 3～4 周 | 低 | 标准 SaaS 客户，租户数量多 |
| B 共享库 + 每租户 Schema / 分表 | Schema 级 | 8～12 周 | 中高 | 中等客户，要求较强隔离 |
| C 每租户独立库 / 实例 | 物理隔离 | 8～12 周+ | 高 | 大客户私有化、合规要求 |
| D 平台端 + 租户端双平面 | 取决于底层 | 12～20 周 | 中 | 多客户 SaaS 的最终形态 |

### 选型结论

1. **一期做 A**：它是 B、C、D 的共同地基，先做不会产生沉没成本。
2. **B、C 后续按客户分级启用**：头部客户走 C，中等客户需要强隔离时走 B。
3. **D 是产品形态**：在 A 稳定后再拆平台端和租户端，不在本期一次性做完。

GoFrame 原生能力的使用方式：

| 需求 | GoFrame 能力 | 使用方式 |
|---|---|---|
| 租户上下文 | `gctx` + `ghttp` 中间件 | 请求入口写入 `contexts.Context` |
| 行级过滤 | `Model.Handler` + `HookHandler.Select` | `handler.Model` 统一入口，Select 钩子兜底 |
| 写入补全 | `HookHandler.Insert / Update` | 复用 `SaveTenant` |
| 查询缓存 | `Model.Cache` + `gcache` | 租户条件必须进 SQL |
| 事务 | `Model.Transaction` / `gdb.TXFromCtx` | 租户上下文随 `ctx` 传播 |
| 租户配置 | `gcfg.Adapter` | 平台默认值 → 租户覆盖 |
| 租户内唯一 | `gvalid.RegisterRule` | 自定义 `uniqueInTenant` 规则 |
| 日志与追踪 | `glog.Handler` + `gtrace` | 自动附加 `tenant_id` |
| 后续独立库 | `gdb.AddConfigNode` + `g.DB(group)` | 按租户 group 取连接，实例与连接池由 GF 缓存 |
| 后续 Schema / 分表 | `Model.Sharding` + `ShardingRule` | 注意：仅支持同一数据库实例内切 Schema |

---

## 4. 目标架构（方案 A）

### 4.1 数据模型

```text
sys_tenant（租户主数据）
  id / name / code / status / expire_at / package / domain / config

admin_dept
  tenant_id  -> 平台部门为 0，租户根部门为其 tenant_id

admin_member
  tenant_id  -> 平台用户为 0，租户用户为其 tenant_id

业务表
  tenant_id NOT NULL DEFAULT 0
  （需要商户 / 用户级数据权限时保留 merchant_id / user_id）
```

### 4.2 请求链路

```text
ghttp 请求
  -> Ctx 中间件（初始化 contexts.Context）
  -> AdminAuth（解析 Token、加载用户）
  -> BindUserContext（从 member / dept 解析 TenantId）
  -> Controller -> Service -> Logic
  -> handler.Model(ctx)
       -> FilterTenant：按 contexts.GetTenantId(ctx) 过滤
       -> Select Hook：兜底补租户条件
  -> SaveTenant：写入时以上下文 TenantId 为准
```

### 4.3 隔离规则

| 身份 | `tenant_id` | 读取 | 写入 |
|---|---|---|---|
| 平台运营 | 0 | 默认跨租户；显式切换租户时按切换值 | 必须显式指定目标租户并审计 |
| 租户管理员 / 员工 | > 0 | 强制过滤为当前租户 | 自动写入当前租户，拒绝客户端传入值 |
| 商户 / 普通用户 | > 0 | 先租户过滤，再叠加 `FilterAuth` 数据范围 | 同上 |

### 4.4 表分类

- **平台表**：`sys_tenant`、`admin_menu`、`sys_provinces`、插件安装记录、平台级配置等。
- **租户表**：`admin_member`、`admin_dept`、业务订单、资金、附件、日志等。
- **平台 + 租户覆盖表**：`sys_config`、`sys_dict_type`、`sys_dict_data`，以 `tenant_id = 0` 作为平台默认值。
- **角色表**：`admin_role` 增加 `tenant_id`；`admin_menu` 保持平台定义，租户角色只做菜单授权。

---

## 5. 分阶段实施计划

### P0 基线加固（3～5 天）

- 整理“平台表 / 租户表 / 覆盖表”清单。
- 补充跨租户越权测试，覆盖列表、详情、编辑、删除、导出。
- 确认 `FilterTenant` 依赖的表字段元数据行为，避免运行时 panic。
- 统一 `handler.Model` 作为业务查询唯一入口的规范。

**交付**：表清单、测试基线、代码规范说明。

### P1 租户主数据与身份（1 周）

- 新建 `sys_tenant` 表。
- `admin_dept`、`admin_member` 增加 `tenant_id`。
- `Identity` 增加 `TenantId`、`TenantCode`。
- 登录与 `BindUserContext` 解析租户并校验租户状态。
- 平台用户固定 `tenant_id = 0`。

**交付**：登录后可获取租户身份；租户停用后无法登录。

### P2 读写隔离默认化（2 周）

- `FilterTenant` 改为按 `TenantId` 过滤。
- `handler.Model` 对含 `tenant_id` 的表默认开启租户过滤。
- 增加 `HookHandler.Select` 读兜底。
- `SaveTenant` 以上下文 `TenantId` 为准，忽略客户端传值。
- 改造代码生成模板，新模块默认生成租户过滤与字段白名单。
- 核心业务表补 `tenant_id` 与复合索引。

**交付**：新模块默认隔离；跨租户读写测试全部失败。

### P3 租户级配置与组织隔离（1～2 周）

- [x] `sys_config`、`sys_dict_*` 支持平台默认 + 租户覆盖。
      配置按**键**覆盖且限业务展示类白名单；字典按**整类**覆盖。
      含密钥的进程级配置（支付/短信/邮件/存储/微信）保持平台统一，不开放租户覆盖。
- [x] `admin_role` 增加 `tenant_id`；菜单保持平台定义。
      唯一键改为 `(tenant_id, key)`，casbin 主体改为 `tenantId:roleKey`，允许租户复用角色编码。
- [x] 附件、访问日志、登录日志、短信/邮件日志增加 `tenant_id`。
      附件同时按 `tenant/<id>/` 分物理目录；日志归属在入队前固化，避免队列消费落成平台。
- [x] 岗位、成员岗位/角色关联、公告及已读、插件与生成器演示表纳入隔离。
- [x] 绕过统一入口的直连查询收编：成员、提现、资产流水、公告改走 `handler.Model`；
      资产流水归属按**目标成员**租户、公告可见范围为**本租户 + 平台**。
      邀请码解析与超管缓存刷新保持跨租户直连（登录前 / 进程级全局数据）。
      部门详情/排序/名称/下级校验/选项/列表/关系树、岗位与角色删除引用校验同步收编。
      菜单、角色菜单、黑名单、定时任务、省市表**无 `tenant_id` 列**，豁免。
- [x] 修复租户部门树空树（P2 遗留）：`TreeOption` 改以「父节点不在结果集内」定根，
      租户以本租户根部门为根、平台行为不变；`List` 无需改前端（`convertListToTree` 按最小 pid 定根）。
- [x] **开启 `multiTenant.blockOnMissing = true`**（绕过隔离即阻断）。
      先补齐字典 `assertWritable` 与角色 `super` 守卫的租户范围条件（语义等价），
      并逐一核对全部 `SkipFilterTenant` 调用点；开启后 219 项断言全绿，无业务回归。
- [ ] **待产品口径**：自助注册的租户归属（现恒落平台 `tenant_id=0`，维持现状）。
      详见[实施清单 §P3 顺延项](实施清单.md)。
- [x] 租户管理接口（平台端）：列表/详情/编辑/停用启用/导出已交付；
      **开通编排 `Open`、续期 `Renew` 已于 P3-7 交付**（O01～O34）；
      **开通/续期菜单按钮 SQL 已补齐**（`p3_tenant_open_menu_{pgsql,mysql}.sql`，逐条按 name 判存在，
      不可照抄 p1 的「页面存在即整体跳过」守卫）。PgSQL 已实跑验证幂等，MySQL 版仅静态审查（无运行环境）。
- [ ] **待产品口径**：套餐体系（现仅 `package_id` 字段）、域名路由（现仅 `domain` 字段）。
- [x] 租户端只读信息接口 `/tenant/info`：租户ID 由上下文解析，只读本租户公开字段（I01～I09）。
- [x] 租户信息页面（租户端，只读本租户）：**并入个人中心**「所属租户」标签
      （`views/home/account/TenantSetting.vue`），复用个人中心可达性，无需新增菜单与授权。
- [x] 前端 `userStore` 增加租户信息与平台/租户视图判断（含 `viewTenantId` 与平台守卫的 `setViewTenantId`）。
- [x] 平台端租户管理页（列表/编辑/开通/续期/停用/删除/导出）+ `api/system/tenant.ts`；
      `platformOnly` 路由兜底守卫；业务页红线清理（`hgexample/tenantOrder` 表单与搜索项去除 `tenantId`）。
      `vite build` 通过，产物 chunk 已核验。详见[实施清单 §3](实施清单.md)。
- [x] 平台端「切换租户」代管（G-07 已交付）：后端 fail-closed `X-Tenant-Id` 解析 + 前端请求拦截器 / 警示条 / 切换器 + 二次确认；
      验收 V01～V33 + HTTP 18 项 + 浏览器 U01～U13。

**交付**：租户之间的配置、字典、角色、日志互不可见。
自动化断言累计 219 项全部通过（阻断态下跑绿，详见[实施清单 §4](实施清单.md)）。

### P4 可观测与运维（1 周）

- 日志自动附加 `tenant_id`（访问/登录/短信/邮件/服务日志均已固化归属，服务日志本轮补齐）；链路追踪 Span 附加 `tenant_id` 待做。
- 后台任务 / 队列 / WebSocket 租户上下文（BT01～BT09）：**已逐项核对源码并完成**。
  队列消息体均携 `tenant_id`（`Push` 无 `ctx`，归属只能由调用方固化）；WebSocket 认证复用 `DeliverUserContext`，P1 时已恢复租户上下文。
  ⚠️ **日志消费者与平台级定时任务无需也不得注入单一租户上下文**：前者归属取自载荷，
  后者（如 `CloseOrder`）必须跨租户批处理，注入单租户反而会漏处理其他租户。详见[实施清单 §后台任务与队列](实施清单.md)。
- 租户停用 / 到期的中间件校验与缓存（**正确性已具备**：`resolveTenant` 每请求从 DB 解析并校验停用/到期；余下仅为短时缓存性能优化，待定 TTL 与失效策略）。
- 平台跨租户操作审计日志。
- 租户维度基础统计（用户数、订单数、存储占用）。

**交付**：可按租户排查问题、可按租户停服、可审计跨租户操作。

### P5 可选隔离升级（按客户需要）

- 中等客户：启用 `Model.Sharding`，按租户切 Schema 或分表。
- 大客户：启用 `gdb.AddConfigNode` + `g.DB(group)` 切独立库。
- 跨租户报表单独建设汇总库，不直接查分片库。

---

## 6. 工期与人力

| 阶段 | 1 名后端 | 2 名后端并行 | 说明 |
|---|---|---|---|
| P0 | 3～5 天 | 3～5 天 | 以梳理和测试为主 |
| P1 | 1 周 | 1 周 | 数据库与登录链路 |
| P2 | 2 周 | 1～1.5 周 | 核心改造，可拆读写两条线 |
| P3 | 1～2 周 | 1 周 | 需要前端配合 |
| P4 | 1 周 | 1 周 | 可与其他阶段并行 |
| **合计** | **5～6 周** | **3～4 周** | 不含方案 B/C |

最小可演示版本只做 P0 + P1 + P2 的最小集，约 2 周。

---

## 7. 数据库改造

详细 DDL、迁移顺序和索引清单见 [实施清单](实施清单.md#1-数据库变更)。

核心变更：

1. 新建 `sys_tenant`。
2. `admin_dept`、`admin_member` 增加 `tenant_id`。
3. 业务表增加 `tenant_id`，默认 0，并建立以 `tenant_id` 开头的复合索引。
4. `sys_config`、`sys_dict_*` 的唯一键改为 `(tenant_id, ...)`。
5. 用户名、手机号等业务唯一键改为 `(tenant_id, username)`、`(tenant_id, mobile)`。
6. 历史数据迁移：平台数据置 0；按部门树回填租户数据。

迁移要求：

- 先加列、后回填、再改唯一索引，最后加非空约束。
- 每一步可重复执行，迁移脚本带版本号。
- 上线前完整备份，保留回滚窗口。

### 7.1 迁移的两条落地路径（G-03 已实现）

全新环境与存量升级分别由以下两条路径保证，二者可叠加且互不冲突：

| 场景 | 路径 | 说明 |
|---|---|---|
| 全新安装 | 导入种子 SQL | `hotgo-pg.sql` / `hotgo.sql` 末尾已合并「多租户结构段」，导入后即具备完整租户结构，无需再手工跑迁移 |
| 存量升级 | 启动时自动迁移 | `internal/library/migrate` 在 `InitConfig` 之前执行未应用的脚本，已应用记录在 `hg_sys_migration` |

执行器要点：

- 按 `database.default.type` 识别方言，只执行 `_pgsql` / `_mysql` 对应后缀的脚本，按文件名升序。
- **PostgreSQL**：整份文件一次 `Exec`（lib/pq 无参数时走简单查询协议，支持多语句），
  从而完整保留 `DO $$ ... $$` 块——块内含分号，按分号切分会破坏语法。外层事务保证单份脚本原子生效。
- **MySQL**：必须按 `DELIMITER` 指令切分后逐条执行。`DELIMITER` 是 mysql 客户端指令、服务端不识别；
  迁移用存储过程实现幂等加列，过程体内部含分号。DDL 隐式提交无法回滚，故依赖脚本自身的幂等守卫。
- 脚本内容变更**不自动重跑**（仅告警）：重跑已应用的结构迁移可能覆盖生产数据，正确做法是新增增量脚本。
- 开关 `migration.switch`（默认 `true`）。生产若由 DBA 统一控变，可置 `false` 并手动执行迁移。

迁移脚本更新后，需重新生成种子里的结构段：

```bash
python3 server/storage/data/merge_tenant_seed.py
```

该脚本按标记整段替换，可重复运行不会累积；不改写种子原有表定义，避免手工改 31 张表的回归风险。

验证情况：PostgreSQL 侧已用一次性空库完整实跑（仅种子路径、种子+执行器叠加、重复启动幂等）；
MySQL 侧因本地无 MySQL 环境，采用切分单元测试 + 6 份真实脚本静态核对，**尚未实跑**，
上线前需在有 MySQL 的环境补做一次全新安装验证。

---

## 8. 后端改造清单

文件级清单见 [实施清单](实施清单.md#2-后端改造)。关键点：

- `server/internal/model/context.go`：`Identity` 增加 `TenantId`、`TenantCode`。
- `server/internal/logic/admin/site.go`：登录与 `BindUserContext` 解析租户。
- `server/internal/library/contexts/context.go`：增加 `GetTenantId`、`IsPlatform`。
- `server/internal/library/hgorm/handler/tenant.go`：改为按 `TenantId` 过滤。
- `server/internal/library/hgorm/handler/handler.go`：默认开启租户过滤。
- `server/internal/library/hgorm/hook/tenant.go`：写入以 `TenantId` 为准，拒绝跨租户。
- `server/internal/library/hgorm/hook/`：新增 `Select` 兜底钩子。
- `server/internal/consts/`：新增租户状态、错误码。
- `server/resource/generate/default/curd/`：模板默认生成租户处理。
- `server/internal/crons/`、`server/internal/queues/`：任务与消息显式携带 `tenant_id`。
- `server/internal/logic/middleware/`：租户解析与租户状态校验。

**实现注意**：`SaveTenant` 只会处理出现在 `XxxInsertFields` / `XxxUpdateFields` 中的字段，因此生成模板必须把 `TenantId` 放进字段白名单，但前端不暴露该字段。

---

## 9. 前端改造

> 文件级详细方案（现状盘点、代码示例、切换租户交互、分阶段验收）见：[前端实施方案](前端实施方案.md)。

- [x] `web/src/store/modules/user.ts`：增加 `tenantId`、`tenantCode`、`isPlatformView`（另含 `viewTenantId`）。
- [x] 平台端增加租户管理页面：列表、开通、停用、到期、套餐、域名。
- [x] 租户端隐藏平台级菜单（后端按角色下发 + 前端 `platformOnly` 守卫兜底）。
- [x] 表单中不展示、不提交 `tenant_id`。
- [x] 列表查询不依赖前端传租户条件，隔离以后端上下文为准。
- [x] 平台端显式切换租户并提示当前租户（G-07）：后端 fail-closed + 前端切换器/警示条/二次确认，整页刷新上下文。

---

## 10. 验收标准

### 10.1 功能

- 平台用户可创建、停用、到期租户。
- 租户用户登录后只能看到本租户数据。
- 租户内继续支持按部门 / 角色 / 创建人细分数据权限。

### 10.2 隔离

以下场景必须全部失败并返回无权限或数据不存在：

- 租户甲用租户乙的 ID 查询详情。
- 租户甲修改 / 删除租户乙的数据。
- 租户甲导出包含租户乙数据的文件。
- 租户甲下载租户乙的附件。
- 租户甲通过 WebSocket 或异步任务拿到租户乙数据。

### 10.3 性能与安全

- 核心列表查询 SQL 必须以 `tenant_id` 开头命中索引。
- 日志与链路追踪可按 `tenant_id` 检索。
- 平台跨租户操作有审计记录。
- 回归测试覆盖登录、权限、组织、核心业务 CRUD。

---

## 11. 风险与应对

| 风险 | 影响 | 应对 |
|---|---|---|
| 业务漏用 `handler.Model` | 跨租户泄露 | 代码生成模板 + Select 钩子兜底 + CI 检查 |
| 后台任务没有租户上下文 | 数据写错租户 | 消息体 / 任务参数显式带 `tenant_id`，执行前注入 |
| 历史数据回填错误 | 数据归属混乱 | 迁移脚本可重跑，先备份，抽样核对 |
| 唯一索引改造锁表 | 上线窗口变长 | 低峰期执行，先加索引后删旧索引 |
| 平台超管越权 | 数据风险 | 显式切换租户 + 二次确认 + 审计 |
| `Sharding` 跨实例限制 | 方案 B 不能按预期落地 | 先 PoC；跨实例走方案 C |
| Token 缺租户字段 | 旧 Token 失效 | 每次请求从数据库解析租户，Token 只做辅助 |

---

## 12. 回滚方案

1. 增加配置开关 `multiTenant.enable`。
2. 关闭开关后，`FilterTenant` 对租户用户退化为原有行为，`SaveTenant` 继续写 `tenant_id`（不影响旧逻辑）。
3. 数据库新增列保持可空或默认 0，不在回滚时删除。
4. 回滚顺序：先关开关，再回滚代码，最后按需回滚索引。
5. 每次发布前备份数据库，保留至少一个发布周期的回滚窗口。

---

## 13. 里程碑

| 里程碑 | 时间 | 验收人 | 交付物 |
|---|---|---|---|
| M1 方案确认 | 第 0 周 | 产品 + 技术负责人 | 本文档 |
| M2 最小演示版 | 第 2 周 | 产品 + 销售 | 两租户隔离演示 |
| M3 生产可用版 | 第 4～6 周 | 技术负责人 | 隔离测试报告 |
| M4 租户运营版 | 第 6～8 周 | 运营 | 租户管理、配置覆盖、审计 |
| M5 分级隔离 | 按客户 | 技术负责人 | 方案 B / C PoC 报告 |

---

## 附录：关键文件索引

- [SaaS 多租户现状说明](../guide-zh-CN/sys-tenant.md)
- [登录身份构建](../../server/internal/logic/admin/site.go)
- [身份模型](../../server/internal/model/context.go)
- [租户上下文](../../server/internal/library/contexts/context.go)
- [租户过滤 Handler](../../server/internal/library/hgorm/handler/tenant.go)
- [Handler 选项](../../server/internal/library/hgorm/handler/handler.go)
- [写入 Hook](../../server/internal/library/hgorm/hook/tenant.go)
- [租户关系反查](../../server/internal/library/hgorm/dao_tenant.go)
- [演示模块](../../server/addons/hgexample/logic/sys/tenant_order.go)
- [代码生成模板](../../server/resource/generate/default/curd)

---

## 14. 回归测试入口（G-06）

统一入口：`scripts/test-tenant.sh`

```bash
# 推荐：从种子新建独立验证库 + 服务端副本后运行（CI 用此模式）
bash scripts/test-tenant.sh --fresh

#  against 现有开发库（需已导入种子）
bash scripts/test-tenant.sh

# 保留验证库与副本便于排查
bash scripts/test-tenant.sh --fresh --keep
```

`--fresh` 的隔离保证：由 `storage/data/hotgo-pg.sql` 新建独立数据库，复制 server 树到临时目录，
**仅改写副本的数据库连接串**；不触碰开发库、不改开发配置、不影响正在运行的实例，退出时自动清理。
`config.yaml` 被 gitignore，CI 检出时不存在，脚本会由 `config.example.yaml` 初始化副本配置
（示例默认 MySQL，脚本显式改写为 PostgreSQL）。

覆盖包：`hgorm/...`、`casbin/...`、`tenantconf/...`、`hggen/views/`、`migrate/`、`logic/admin/`、`storager/`。
当前基线：**302 项断言，全新种子库与开发库双侧全绿**。

CI：`.github/workflows/tenant-regression.yml`（postgres:18.6 + redis:7；backend 走 `--fresh`，frontend 走 `pnpm build`）。
**该工作流尚未在真实 runner 上执行过**，核心步骤已本地等价实跑，见
`evidence/2026-12-07_G-06_kr4-ci.log`。

> 注意：测试**不得硬编码菜单 id**。种子 `ALTER SEQUENCE ... RESTART` 后按 `name` 插入菜单且不指定 id，
> 全新安装与既有开发库的 id 会整体错位；产品侧按 `name`/`component` 定位不受影响，
> 测试须按 `name` 动态解析（参见 `tenant_guard_test.go` 的 `guardResolveMenuIds`）。
