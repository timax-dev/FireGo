# 多租户文档

> last-updated: 2026-12-14 · 基线：v3.3.0 · 回归基线：983 断言（`bash scripts/test-tenant.sh --fresh`，历史 615 为 P0～P6 归档值）

本目录是多租户能力的文档入口。文档统一使用英文文件名、两位数字前缀，便于持续新增与排序：

```text
docs/multi-tenant/
  README.md           # 本索引
  01-design.md        # 设计规范（后端逻辑 + 前端登录/配置 + API + 验收）
  02-deployment.md    # 安装、升级、迁移、集群前提、回滚
  03-operations.md    # 租户生命周期、代管、审计、缓存、排障、告警
  04-global-account-membership.md  # 默认账号模型：全局账号 + 租户成员关系（C，已落地）
  05-goal-plan.md     # 可执行 Goal：P0～P8 分阶段、门禁、验收与证据
  06-package.md       # 套餐档案（A 层）：套餐表/CRUD/租户选套餐与到期自动带出
  07-closure-audit.md # P0～P6 端到端闭环复审与缺口修复记录
  08-codegen-data-scope.md  # 代码生成器数据归属域设计（platform/tenant/account）
  09-p8-goal-executable.md  # P8 可执行 Goal（任务卡 + 测试规范 + 测试代码安全规范）
  evidence/           # 历史验证证据（日志/截图），只读归档
```

新增文档时沿用 `NN-<english-topic>.md` 命名，并在下表登记。

## 文档索引

| 文档 | 内容 | 读者 |
|---|---|---|
| [01-design.md](01-design.md) | 方案与边界、后端隔离/配置/权限/日志/缓存/迁移规范、前端登录入口与配置规范、API 契约、验收基线 | 后端、前端、测试、架构 |
| [02-deployment.md](02-deployment.md) | 全新安装、存量升级、迁移机制、集群部署、回滚、已知限制 | 运维、DBA、后端 |
| [03-operations.md](03-operations.md) | 身份边界、租户生命周期、平台代管、跨租户审计、缓存一致性、故障排查、告警建议 | 运维、值班、客服支持 |
| [04-global-account-membership.md](04-global-account-membership.md) | **C 架构设计**：账号与成员关系分表、登录选租户、Token、迁移与分期；已落地为 C 架构默认模型 `authMembership.model=account` | 架构、后端、前端、DBA |
| [05-goal-plan.md](05-goal-plan.md) | **执行计划**：P0 隔离加固 → P1 模型 → P2 认证 → P3 多成员 → P4 切换 → P5 管理 → P6 收尾 → P7 上线门禁 → P8 代码生成器归属域（独立轨道） | 执行者、后端、前端、测试、运维 |
| [06-package.md](06-package.md) | **套餐档案（A 层）**：`hg_sys_package` 表、CRUD 接口、租户开通/编辑下拉选择与到期时间自动带出；不含计费结算 | 后端、前端、产品、运维 |
| [07-closure-audit.md](07-closure-audit.md) | **P0～P6 闭环复审**：端到端复审发现的 9 个缺口（含 5 个可越权项）与修复记录 | 架构、后端、审计 |
| [08-codegen-data-scope.md](08-codegen-data-scope.md) | **代码生成器数据归属域**：platform/tenant/account 三域、归属列七输出面与 L1/L2 两级策略、平台专属登记表、account 运行时前置（R1～R4）与 Q1～Q4 决策 | 架构、后端、前端、测试 |
| [09-p8-goal-executable.md](09-p8-goal-executable.md) | **P8 可执行 Goal**：5 个任务卡（前置阅读/改动/验收断言/测试文件/回滚）、测试规范、**测试代码安全规范与自查清单** | 执行者、后端、测试 |
| [evidence/](evidence/) | 历史验证日志与截图，保留作审计追溯 | 审计、交付 |

## 当前状态

- 方案：共享库 + `tenant_id` 行级隔离（方案 A）。
- **C 架构进度（2026-12-08）**：P0 隔离加固、P1 账号/成员模型（可回滚）、P2 账号权威登录/Token 版本/权限拆分、P3 多成员/邀请状态机/不可逆守卫、P4 登录切换/两阶段开通/前端选择、P5 成员 Join/软删恢复/我的租户 **均已完成并通过 Gate 0–5**；默认 `authMembership.model=account`。P6-01 停止双写为破坏性变更 DEFERRED（需稳定发布周期+备份，已备 `.disabled` 迁移并书面确认）。**P7 已用本地 staging（Docker PG18+Redis7，独立 :8090，isCluster+redis）真实执行**：P7-01 备份/P7-02 迁移演练/P7-03 告警规则/P7-04 smoke(10/10)/P7-05 回滚演练(含 P3 不可逆守卫、Redis 重连) 均 DONE，证据见 `evidence/p7/`；P7-06 24h 观察为 PARTIAL（时间不可压缩，需满 24h 回填）。按 §4 DoD-8，P7-06 满 24h 后 Goal 方可收口，当前 **IN_PROGRESS**。详见 `evidence/2026-12-08_P*_summary.md`。
- 部署库：PostgreSQL；MySQL 脚本同步维护但未实跑全新安装。
- **P8 代码生成器归属域（2026-12-09，P8-01～P8-05 全部 DONE）**：生成器已支持 platform/tenant/account 三域声明；D9～D13 全部落地；运行时 R1～R4（写入填充/读取隔离/表登记/账号内唯一性）已交付，`AccountScopeSupported()` 返回 true。设计见 [08-codegen-data-scope.md](08-codegen-data-scope.md)，执行记录见 [09-p8-goal-executable.md](09-p8-goal-executable.md)。
- **双面分离（UPG-DP1，`v3.3.0` 已落地）**：单二进制双面——平台控制面 `/platform/*`（`PlatformAuth`）与租户业务面 `/tenant/*`（`TenantAuth`）按身份强制隔离；平台→租户经 30 秒一次性 Handoff 票据（`super`/`readonly` 双模式）；旧 `/admin/*` 仅 `router.admin.legacyCompat=true` 兼容过渡。租户业务研发与调试默认走 `/tenant`，开发铁律以根目录 [AGENTS.md](../../AGENTS.md) 为准。见 [09-dual-plane-separation-goal-executable.md](../framework-upgrade/09-dual-plane-separation-goal-executable.md)。
- **代码生成器双面适配（UPG-DP2）**：生成路由按归属域分流（`platform` 域主模块 → `PlatformLoginRequiredRouter`，`tenant`/`account` 域主模块与全部插件 → `LoginRequiredRouter`），`gen addon` 产出 `RegisterPlane` 双面路由。见 [11-codegen-dual-plane-goal-executable.md](../framework-upgrade/11-codegen-dual-plane-goal-executable.md)。
- **租户面子功能安全收口（UPG-DP3）**：封堵 `/tenant/config/get` 平台密钥泄露、收口 `Provinces` 共享表写权限与 `Ems/Sms.SendTest`、清理租户面平台 Tab 与运维字段残留。见 [12-tenant-subfeature-cleanup-goal-executable.md](../framework-upgrade/12-tenant-subfeature-cleanup-goal-executable.md)。
- 自动化回归：**983 项断言全绿**（`v3.3.0`，`bash scripts/test-tenant.sh --fresh`）；历史 `615` 项仅为 P0～P6 阶段归档值。
- 租户隔离、平台守卫、全局账号 + 租户成员关系、代管读视图、跨租户审计、租户统计、链路租户属性、集群缓存/权限广播已有实现与历史验证。
- **2026-12-07 复审结论（历史快照）**：当时 468 项断言只证明已覆盖用例通过，不代表全部隔离边界闭环；所列无身份/平台隐式跨租户、无 `tenant_id` 表自动共享、代管写入未统一拦截、超管角色缺少平台租户条件，**已由 P0 隔离加固（P0-01～P0-05）全部关闭**，现状见 [01-design.md](01-design.md) §7。
- 多实例部署硬要求：`system.isCluster=true`、Redis Pub/Sub、`cache.adapter=redis`（P0-07 启动强校验）。Pub/Sub 自动重连与重连后全量兜底、casbin 周期刷新已由 P0-08 加固；仍不得仅凭广播实测延迟认定集群可靠收敛。
- 多租户生产环境应关闭现有自助注册；`multiTenant.enable=false` 会关闭隔离，不是安全回滚手段。
- 上线历史缺口（P7 本地 staging 已完成演练，证据见 `evidence/p7/`）：24 小时观察仍按时间要求留档，不改变当前代码门禁结论。
- 未实现：套餐计费、域名白标、租户编码登录。
- 账号模型：C 架构「全局账号 + 租户成员关系」**已落地为默认模型**（`authMembership.model=account`）——一个自然人一个全局账号 `hg_admin_account`（登录名全局唯一、手机号非空时唯一），经 `hg_admin_member` 可加入多个租户并各持部门/角色，登录后选择或切换租户；设计见 [04-global-account-membership.md](04-global-account-membership.md)。

## 快速入口

```bash
# 统一验证入口（本地与 CI 同源）
bash scripts/verify.sh --fast --json
bash scripts/verify.sh --full --json   # 底层含 test-tenant.sh --fresh 独立验证库回归

# 全量租户回归（独立全新种子库，不触碰开发库）
bash scripts/test-tenant.sh --fresh

# 让集群各节点重建 casbin 策略（当前版本自动广播）
./hotgo tools -m casbin -a1 refresh
```

## 阅读建议

- 第一次接触：先读 [01-design.md](01-design.md) §1～§2，再按角色读后端 §3 或前端 §4。
- 准备上线：读 [02-deployment.md](02-deployment.md) 全文，按 [03-operations.md](03-operations.md) §7 配置告警。
- 排查隔离问题：先看 [03-operations.md](03-operations.md) §6，再对照 [01-design.md](01-design.md) §3.4～§3.7；同时检查 §7 的待加固项，避免把当前隐式放行误认为安全目标。
- 理解 C 架构（已落地的默认账号模型）：重点阅读 [04-global-account-membership.md](04-global-account-membership.md) §2、§3、§8、§10，确认活跃唯一索引、认证版本、会话提交点和 P3 不可逆边界。
- 新增/改造业务模块前：先读 [08-codegen-data-scope.md](08-codegen-data-scope.md) §3 归属域矩阵，确认模块属于 platform/tenant/account 哪一域，再决定是否用生成器。
- 执行 P8：直接按 [09-p8-goal-executable.md](09-p8-goal-executable.md) 从 P8-01 开始；**写测试前先读 §6 测试代码安全规范**，避免误连开发库或向仓库落盘。
- 历史执行计划：[05-goal-plan.md](05-goal-plan.md) 的 P0～P8 任务卡状态以该文档表格为准（含 DEFERRED/PARTIAL 项），仅作追溯，**不要重复执行**；新需求另立 Goal。
