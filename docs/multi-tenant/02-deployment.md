# 多租户版本 安装与部署

> 文档编号：`MT-02`  
> 适用版本：含多租户能力的 HotGo v2.0  
> 关联文档：[设计规范](01-design.md) · [运维手册](03-operations.md)  
> 状态口径：描述当前部署行为，同时登记上线前必须完成的加固项；“实施要求”不代表代码已经完成。
> 部署库口径：**PostgreSQL 为实际部署库**。MySQL 脚本同步维护，但全新安装未实跑，仅通过静态切分校验。

---

## 1. 前提与组件

| 组件 | 要求 | 说明 |
|---|---|---|
| PostgreSQL | 与项目 CI 验证版本一致 | 实际部署库 |
| Redis | **多实例必需** | 发布订阅（缓存/策略失效广播）+ 共享缓存（Token/绑定状态）；只有显式 `lock.driver=redis` 时才承担迁移锁 |
| Go | 与 `server/go.mod` 一致 | 编译后端 |
| Node | 与 `web/package.json` 一致 | 构建前端 |

单实例可不配 Redis（使用默认本地 `file` 缓存）；**多实例必须配置 Redis 并将 `cache.adapter` 设为 `redis`**，原因见 §6。**P0-07 起启动时强校验**：`system.isCluster=true` 而 `cache.adapter` 非 `redis`（或 Redis 不可用）时直接中止启动。多租户环境不得通过 `multiTenant.enable=false` 回滚：该配置会关闭行级过滤并暴露跨租户数据。

---

## 2. 全新安装（PostgreSQL）

### 2.1 建库并导入种子

```bash
# 1) 建库
psql -U postgres -c "CREATE DATABASE hotgo;"

# 2) 导入种子（结构 + 初始数据）
psql -U postgres -d hotgo -v ON_ERROR_STOP=1 -f server/storage/data/hotgo-pg.sql
```

种子已包含多租户结构：`hg_sys_tenant`、各表 `tenant_id`、`/tenant/*` 菜单、`view_tenant_id` 审计字段、全局唯一索引、软删除字段。导入后结构即完整；启动时的迁移执行器会幂等跳过已存在的结构并登记版本记录。

两条路径均有测试覆盖：

- 仅种子路径：导入种子即可用；
- 种子 + 迁移叠加：重复执行不报错。

仍建议启动一次新版本服务端，建立 `hg_sys_migration` 版本基线，便于后续增量升级。

> **种子账号初始口令**：`admin`/`test`/`ameng`/`abai`/`asong`/`test_finance`/`user123` 等种子成员
> 初始口令统一为 **`admin@123`**（盐值各自独立）。**生产上线前必须逐个改为强口令**，
> 且不得与任何演示/文档公开的值相同。

### 2.2 配置

复制 `server/manifest/config/config.example.yaml` 为 `config.yaml`（该文件不入库），至少确认：

```yaml
database:
  default:
    link: "pgsql:postgres:<password>@tcp(127.0.0.1:5432)/hotgo"

system:
  isCluster: false        # 多实例部署改为 true，并配置 redis（见 §6）

multiTenant:
  enable: true            # 多租户总开关
  auditSelect: true       # Select 兜底审计
  blockOnMissing: true    # 审计命中即阻断（fail-closed）
  usableCacheTTL: 30      # 租户可用性短时缓存 TTL（秒）
```

> 代码内安全默认值：`enable=true`、`auditSelect=true`、`blockOnMissing=false`（仅告警）。  
> 部署示例将 `blockOnMissing` 设为 `true`，表示命中 `AuditTenantSelect` 条件的“缺少租户过滤查询”直接阻断；它覆盖不了裸 DAO、平台隐式跨租户或代管写入。`false` 只用于短时诊断且会丢失该审计阻断保护；不得把它当作常规修复，恢复前必须完成缺口修复和回归。

### 2.3 启动（自动完成迁移）

```bash
cd server && go build -o hotgo main.go && ./hotgo
```

启动时 `global.Init` 调用 `migrate.Run`，按方言扫描 `storage/data/migrate/*_pgsql.sql`，按文件名顺序应用尚未应用的脚本。首次启动会应用全部 10 份脚本；由于种子已含这些结构，脚本内的 `IF NOT EXISTS` / 守卫过程使其成为结构上的空操作，随后写入版本记录。

### 2.4 前端

```bash
cd web && pnpm install && pnpm build
```

---

## 3. 存量库升级

1. **先备份**（迁移含 DDL：加字段、加唯一索引、加菜单行）。
2. 直接用新版本二进制启动，迁移执行器自动补齐差异，无需手工执行 SQL。
3. 迁移脚本为幂等写法，已在开发库手工执行过部分脚本的库可直接启动：版本表无记录时会尝试应用全部脚本，脚本自身的 `IF NOT EXISTS` / 守卫过程会跳过已完成的部分。

> **注意唯一索引类迁移**：`p5_member_unique` 将用户名/手机号收口为全局唯一。若存量数据已有跨租户重复值，该脚本会失败。升级前先自查：
>
> ```sql
> SELECT username, count(*) FROM hg_admin_member GROUP BY username HAVING count(*) > 1;
> SELECT mobile,   count(*) FROM hg_admin_member WHERE mobile <> '' GROUP BY mobile HAVING count(*) > 1;
> ```
>
> 有重复必须先人工消歧，再启动迁移。

---

## 4. 迁移机制

| 项 | 说明 |
|---|---|
| 脚本目录 | `server/storage/data/migrate/` |
| 命名 | `p{阶段}_{用途}_{dialect}.sql`，按文件名顺序执行 |
| 版本表 | `hg_sys_migration(name PRIMARY KEY, checksum, applied_at)`，平台级元数据、无 `tenant_id` |
| 幂等第一层 | 已记录于版本表的脚本不再执行 |
| 幂等第二层 | 脚本自身 `IF NOT EXISTS` / 守卫过程 |
| 并发安全 | 迁移临界区持跨实例锁 `hotgo:migrate:boot`。默认按方言使用 PG advisory lock / MySQL `GET_LOCK`；显式 `lock.driver=redis` 时才使用 Redis。抢不到则轮询等待，**120s 超时中止启动** |
| 事务与版本记录 | PG 每份脚本在事务内执行，成功后写版本记录；MySQL DDL 不能整体回滚，失败重跑依赖脚本幂等，错误必须中止启动 |
| checksum | **P0-09 起：已应用脚本内容变更即中止启动**（`migrate.verifyChecksum`），错误信息提示新增增量脚本。已发布脚本禁止编辑；确需修正历史记录须 DBA 确认后手工处理版本表 |
| 执行方式 | 裸 `g.DB()`，不经 `handler.Model`（迁移必须在租户字段就绪前运行） |

当前 12 份脚本（PG 与 MySQL 各一套）：

```text
p1_multi_tenant        p1_tenant_menu       p2_tenant_columns
p3_tenant_columns      p3_tenant_open_menu  p4_serve_log_tenant
p5_member_unique       p6_tenant_soft_delete
p7_tenant_audit        p8_tenant_stats_menu
p9_account_membership  # P1：全局账号 + 成员关系分表 + 回填
p10_account_multi_member  # P3：开放多成员（移除成员级唯一、建邀请表）
```

`p10_account_multi_member` 说明（P3，**不可逆边界**）：
- 移除 `hg_admin_member` 的 `username/mobile` 全局唯一索引（账号表为唯一权威），成员冗余列改普通索引。
- 新建 `hg_admin_tenant_invite`（邀请状态机 pending/accepted/cancelled/expired，每租户最多一条 pending）。
- 本脚本后禁止回退 `authMembership.model=member`（`authmode` 启动守卫据此拒绝）。

`p9_account_membership` 说明（P1）：
- 新建 `hg_admin_account`（含 `auth_version`），为 `hg_admin_member` 增加 `account_id/deleted_at/session_version`，为 `hg_sys_tenant` 增加 `provisioning_status`（存量回填 `active`），为 `hg_admin_oauth`/`hg_sys_log` 增加 `account_id`。
- 回填 `account.id = member.id` 并回填 `account_id`；活跃成员唯一索引限定 `account_id > 0`（P1/P2 尚未双写的历史行不参与唯一，P3 收紧）。
- OAuth 按 `member.account_id` 回填并建账号级唯一约束。
- 幂等可重复执行；与种子同日更新，全新库导入种子即含 P1 结构。

**账号模型开关（P2）**：配置项 `authMembership.model`：

```yaml
authMembership:
  model: "account"   # account=P2 权威账号登录（默认）；member=P1/P2 回滚旧登录
```

- 默认 `account`。切回 `member` 仅在「无第二成员关系、无 P3 邀请表」时允许，否则启动守卫中止。
- 选择租户接口 `/admin/site/selectTenant` 在 `router.admin.exceptLogin` 白名单内（仅凭 selectionToken，不能访问业务接口）。
- Token 单端绑定键按 `AccountId`；集群部署必须 `cache.adapter=redis`（P0-07 已强校验）。

> **为什么必须加并发锁**：PostgreSQL 的 `CREATE TABLE IF NOT EXISTS` 在并发下仍会撞 `pg_type_typname_nsp_index` 唯一索引，导致后启动实例 Fatal 退出。滚动发布必然并发启动，当前版本已加跨实例锁并有并发实证。锁的默认实现来自数据库，不要求为了迁移锁单独改用 Redis。

---

## 5. 安装后校验

### 5.1 结构校验

```sql
-- 1) 10 份脚本均已记录
SELECT count(*) FROM hg_sys_migration;                    -- 期望 10

-- 2) 租户主表与关键字段
SELECT id, name, code, status FROM hg_sys_tenant;         -- 种子按部门回填出租户行（非空）
SELECT column_name FROM information_schema.columns
 WHERE table_name='hg_admin_member' AND column_name='tenant_id';   -- 应存在
SELECT column_name FROM information_schema.columns
 WHERE table_name='hg_sys_log' AND column_name='view_tenant_id';   -- 应存在

-- 3) 全局唯一索引：应返回 uk_admin_member_username
SELECT indexname FROM pg_indexes WHERE tablename='hg_admin_member'
   AND indexname = 'uk_admin_member_username';

-- 4) 租户菜单已入库
SELECT id, permissions FROM hg_admin_menu WHERE permissions LIKE '/tenant/%' ORDER BY id;
```

### 5.2 功能冒烟

1. 平台超管登录 → 租户列表可访问。
2. 开通一个租户（`POST /tenant/open`）→ 自动建管理员、部门、角色与初始授权。
3. 用新租户管理员登录 → **只能看到本租户数据**；调 `/tenant/list` 应被拒（平台专属）。
4. 平台超管切换代管该租户 → 查询/导出收敛为该租户数据，且出现常驻警示条；当前代码尚未统一阻止代管写入，上线前须补后端写守卫并增加 POST/PUT/PATCH/DELETE 冒烟。
5. 停用该租户 → 执行节点下一请求拒绝；正常广播下其他节点近实时拒绝，未开集群或广播失败时最长等待一个 `usableCacheTTL`。
6. 多实例执行登录、登出、单端互踢和密码/权限撤销冒烟，确认所有节点读取同一共享缓存，而非各自 file 缓存；同时验证旧 WebSocket 被服务端关闭或持续重验。

> 完整回归入口：`bash scripts/test-tenant.sh --fresh`（独立库，当前 **468 项断言**）。

---

## 6. 集群部署（多实例）

**必须同时满足**：

```yaml
system:
  isCluster: true
redis:
  default:
    address: 127.0.0.1:6379
    db: 2
cache:
  adapter: redis        # 必须：多实例共享 Token、单端绑定、登出和登录失败计数
```

### 6.1 不开启集群的后果（重要）

| 变更类型 | 未开启集群时其他节点的表现 | 兜底 |
|---|---|---|
| 租户停用/到期/删除/续期 | 最长陈旧 `usableCacheTTL`（默认 30s） | **有 TTL 兜底** |
| 系统配置变更 | 最长陈旧配置 TTL（60s） | **有 TTL 兜底** |
| **角色/菜单授权变更（含撤权）** | **一直用旧策略，直到该节点重启** | **无 TTL 兜底** |

最后一行是安全敏感项：撤销某角色权限后，未重载的节点会继续放行已撤销的权限。因此多实例部署必须开启 `isCluster` + Redis，并使用共享缓存。

当前 Pub/Sub 没有自动重连，断线期间消息不会回放；发布失败和订阅端重载失败也只留下日志。上线前必须增加订阅重连、节点启动全量加载、持久化 revision 与周期对账，至少对 casbin 撤权提供不依赖单次广播的收敛兜底。临时应急可使用 CLI 刷新，但 CLI 成功不代表每个节点都已成功重载。

若临时无法开启，应急手段是执行 `./hotgo tools -m casbin -a1 refresh`（当前版本该命令会广播全集群；未开启集群时它只能刷新自身进程，等于无效，此时只能逐节点重启）。

### 6.2 滚动发布

迁移已加跨实例互斥锁，多实例同时启动安全：先抢到锁的实例应用脚本，其余等待后判定无待应用脚本。等待超过 120s 会中止启动（宁可启动失败，也不并发执行 DDL）。

---

## 7. 回滚

| 层级 | 手段 | 影响与边界 |
|---|---|---|
| 多租户开关 | **禁止在多租户数据已共存时设置 `multiTenant.enable: false`** | 当前代码会关闭行级过滤和归属维护，造成跨租户读取/写入风险；只允许无多租户数据的单租户专用部署使用 |
| 应用回滚 | 回滚到已验证兼容的应用版本 | 必须确认新旧版本对同一 schema、Token claims 和缓存键兼容；不能用关闭隔离代替应用回滚 |
| 审计降级 | `multiTenant.blockOnMissing: false` | 只告警不阻断，**降低隔离强度，仅限短时诊断**，须登记、告警并尽快恢复 |
| 缓存关闭 | `multiTenant.usableCacheTTL: 0` | 每请求恒查库（升高 DB 负载，换取实时性），不影响其他隔离保护 |
| 结构回滚 | **不提供自动回滚脚本** | 迁移为增量 DDL，回滚需从升级前备份恢复；恢复会丢失备份后的数据，须单独评估和审批 |

> 升级前备份、兼容应用版本和经过演练的恢复流程共同构成回滚方案。`enable=false` 不是安全回滚手段。目标 C 进入多成员关系阶段后另有不可逆边界，见 MT-04 §8.4。

---

## 8. 已知限制（如实登记，勿静默跳过）

| 项 | 状态 |
|---|---|
| MySQL 全新安装 | **未实跑**。脚本同步维护并通过静态切分校验，实际部署库为 PG |
| CI 流水线 | 已提供 workflow 与回归脚本，**未在真实 runner 实跑** |
| 预发迁移演练与数据核对 | **DEFERRED**（本地无预发/生产环境） |
| 监控告警、回滚演练、24h 观察 | **DEFERRED**，上线前必须补做 |
| 链路追踪 | 已注入租户维度，但无 Jaeger collector 环境，未提供 UI 截图 |
| 当前隔离加固 | 无身份/平台隐式跨租户、共享表自动放行、代管写入、超管角色租户条件仍需按 MT-01 §7 完成；不能仅凭现有 468 项回归认定已闭环 |
| 集群可靠收敛 | Pub/Sub 自动重连、revision 对账和 casbin 周期刷新尚未落地，上线前必须补齐或提供经过验证的等效兜底 |

详见 [运维手册](03-operations.md) 与 [设计规范 §7](01-design.md#7-已知限制与后续)。
