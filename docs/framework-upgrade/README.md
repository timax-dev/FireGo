# FireGo Framework Upgrade Docs

> 本目录存放 **FireGo 平台底座（非单一业务）的框架级改造与升级文档**，采用英文目录与英文文件名规范，所有改造遵循「先设计文档 → 再可执行 Goal 计划 → 门禁验收留证」三段式闭环。

---

## 目录索引

| 编号 | 文档 | 类型 | 状态 | 说明 |
|---|---|---|---|---|
| UPG-M1 | [01-module-center-design.md](01-module-center-design.md) | 架构设计 | DONE | 去“插件市场化”，将 `/addons` 升级为模块中心（UPG-IA1 后归入「组织权限」），补齐 `hg_sys_addons_config` 多租户覆盖与全链路熔断，并与「套餐管理」形成 SaaS 闭环 |
| UPG-M1 | [02-module-center-goal-executable.md](02-module-center-goal-executable.md) | 可执行 Goal | DONE | 面向 ZCode `/goal` 一次性端到端落地的 M1-01～M1-08 任务卡、5 道门禁、测试规范与安全清单（Goal ID: `FG-UPG-M1-2026Q4`） |
| UPG-M1 | [03-ai-module-integration-guide.md](03-ai-module-integration-guide.md) | 接入规范 | SUPERSEDED | 历史接入指南，已由 `.agents/skills/firego-new-module/SKILL.md` 取代，仅作背景参考 |
| UPG-D1 | [04-dev-workflow-goal-executable.md](04-dev-workflow-goal-executable.md) | 可执行 Goal | DONE | 本地双热更新开发流（`gf run` @8000 + Vite HMR @8001）与 `scripts/start.sh` macOS/Linux 跨平台升级（Goal ID: `FG-UPG-D1-2026Q4`） |
| UPG-A1 | [05-ai-native-foundation-design.md](05-ai-native-foundation-design.md) | 架构设计 | DONE | FireGo AI-Native 工程底座：`inspect` 实时自省、`gen` 无头 CLI、`doctor` 架构体检、`AGENTS.md` 瘦身 + Skills、零漂移 AI 代码工作台（UPG-IA1 后归入「系统运维」） |
| UPG-A1 | [06-ai-native-foundation-goal-executable.md](06-ai-native-foundation-goal-executable.md) | 可执行 Goal | DONE | 面向 ZCode `/goal` 一次性落地的 A1-01～A1-07 任务卡、5 道门禁与安全清单（Goal ID: `FG-UPG-A1-2026Q4`） |
| UPG-IA1 | [07-menu-ia-reorg-goal-executable.md](07-menu-ia-reorg-goal-executable.md) | 可执行 Goal | DONE | 后台菜单已收敛为 4 组可见一级菜单（工作台 / 组织权限 / 系统设置 / 系统运维）、安全清除「关于」及依赖版本泄露、`generateDemo` 入系统运维、`asset` 升独立一级默认隐藏；Gate IA1-A～IA1-C 全绿（Goal ID: `FG-UPG-IA1-2026Q4`） |
| UPG-GF1 | [08-goframe-runtime-hardening-goal-executable.md](08-goframe-runtime-hardening-goal-executable.md) | 可执行 Goal | DONE | AI 时代黄金样板定位落地与 GoFrame 运行期/交付底座加固：恢复 Context 取消传播、清理 0ms 假 span 与日志敏感头/字段脱敏、生产 CORS 白名单、修复 `PreFilter` 双重反射/panic、底座 `p<N>` + 业务 `biz_*` 极简迁移排序与规范同步、多阶段 Docker 与资源打包统一（Goal ID: `FG-UPG-GF1-2026Q4`） |
| UPG-DP1 | [09-dual-plane-separation-goal-executable.md](09-dual-plane-separation-goal-executable.md) | 可执行 Goal | DONE | 平台控制面（`/platform/*`）与租户业务面（`/tenant/*`）单仓双面分离：入口中间件强制身份隔离、平台→租户新窗口 30 秒一次性跳转票据（支持超管/只读模式且不踢客户单端会话）、多窗口 Storage 隔离与 `ARCH-08` 双面门禁（Goal ID: `FG-UPG-DP1-2026Q4`） |
| UPG-QA1 | [10-dual-plane-e2e-click-test-goal-executable.md](10-dual-plane-e2e-click-test-goal-executable.md) | 可执行 Goal | DONE | 双面全按钮真实浏览器点击测试、全角色授权边界核查（`admin`/`test`/`ameng`/`abai`/`asong` + 新窗口 `super`/`readonly` 代理）与前端 0 报错/0 异常请求清零（Goal ID: `FG-UPG-QA1-2026Q4`） |
| UPG-DP2 | [11-codegen-dual-plane-goal-executable.md](11-codegen-dual-plane-goal-executable.md) | 可执行 Goal | DONE | 代码生成器双面适配与路由修复：`genrouter.RegisterPlatform` 移除误挂 `Develop`、`router.go.template` 按域分流、插件跨面校验、`gen addon` CLI 升级输出 `RegisterPlane` 双面路由；DP2-01～05 全绿留证 `evidence/dp2/`（Goal ID: `FG-UPG-DP2-2026Q4`） |
| UPG-DP3 | [12-tenant-subfeature-cleanup-goal-executable.md](12-tenant-subfeature-cleanup-goal-executable.md) | 可执行 Goal | DONE | 租户面共享子功能与配置双面清理：封堵 `/tenant/config/get` 平台密钥泄露与前端 8 个平台 Tab/运维字段残留、修复租户保存基本设置、收口 `Provinces` 共享表写权限（`p27`）及 `Ems/Sms.SendTest`、优化部门类型与字典只读覆盖体验；DP3-01～06 全绿留证 `evidence/dp3/`（Goal ID: `FG-UPG-DP3-2026Q4`） |
| UPG-A2 | [13-ai-onboarding-architecture-clarity-goal-executable.md](13-ai-onboarding-architecture-clarity-goal-executable.md) | 可执行 Goal | DONE | 新 AI 首次上手与架构心智模型清晰化：升级 `AGENTS.md` 首屏架构总览与开工 3 问、补齐薄 `CLAUDE.md`/Copilot 入口、清理过期多租户文档、增强 `inspect --json` 输出双面拓扑/C 架构/`tenantconf.OverridableKeys()`；A2-01～05 全绿留证 `evidence/a2/`（Goal ID: `FG-UPG-A2-2026Q4`） |
| 流程规范 | [14-ai-goal-workflow-guide.md](14-ai-goal-workflow-guide.md) | 协作指南 | ACTIVE | FireGo 推荐 AI 协作工作流：规划/复核 AI + ZCode `/goal` 执行器双角色制衡、6 步闭环、极简提示词模板与零信任复核清单 |
| UPG-UI1 | [16-deterministic-user-avatar-goal-executable.md](16-deterministic-user-avatar-goal-executable.md) | 可执行 Goal | DONE | 用户确定性默认头像升级：零依赖原生 Boring Avatars（`beam`/`marble`）SVG 引擎 + `<UserAvatar />` 自动兜底组件 + 全站 5 处用户头像位统一接入（零新增依赖、零 DB 迁移；Goal ID: `FG-UPG-UI1-2026Q4`） |
| UPG-UX1 | [17-tenant-ops-and-menu-ux-goal-executable.md](17-tenant-ops-and-menu-ux-goal-executable.md) | 可执行 Goal | DONE | 租户运维增强、全局默认菜单配置与权限菜单树体验升级：配置管理新增全局默认菜单/外观（个人配置优先）、租户管理卡片模式与租户用户/角色运维、权限树右侧多选+父子双向联动、过滤运营平台权限与菜单页分类（Goal ID: `FG-UPG-UX1-2026Q4`） |
| UPG-A3 | [15-ai-dev-loop-hardening-goal-executable.md](15-ai-dev-loop-hardening-goal-executable.md) | 可执行 Goal | DONE | AI 研发闭环加固：统一 `verify` 入口与 CI 同源、测试门禁自动发现/安全护栏/preflight、`doctor` 可解析状态模型与 DOC-01、`gen` 可审阅 dry-run 与副作用显式化、前端 typecheck 与黄金样板/模板修复、`inspect` 项目地图、文档纠偏与任务配方 Skill（Goal ID: `FG-UPG-A3-2026Q4`） |
| UPG-UX2 | [18-remove-page-header-card-goal-executable.md](18-remove-page-header-card-goal-executable.md) | 可执行 Goal | DONE | 全局清理冗余页面头部说明卡片 `n-layout-page-header`、改造代码生成模板、固化 `ARCH-06` 静态门禁与规范文档（Goal ID: `FG-UPG-UX2-2026Q4`） |
| UPG-AUTH1 | [19-tenant-feature-auth-and-card-ux-goal-executable.md](19-tenant-feature-auth-and-card-ux-goal-executable.md) | 可执行 Goal | DONE | 租户功能授权收口（`hg_sys_tenant_menu` 模块+菜单天花板 + 事务级联回收 + 成员上限硬校验）与租户卡片运维体验升级（默认 Card 模式、2 列紧凑字段、全部操作直出、共享 `TenantFeaturePicker` 模块卡片+菜单树）（Goal ID: `FG-UPG-AUTH1-2026Q4`） |

---

## 命名与留证规范

1. **目录与文件名**：统一使用英文小写 + 短横线（kebab-case），带两位序号前缀，例如：
   - `01-<topic>-design.md`（架构与决策设计）
   - `02-<topic>-goal-executable.md`（ZCode `/goal` 可执行计划）
   - `03-<topic>-guide.md`（长期参考规范/操作手册）
2. **证据归档**：执行 Goal 产出的测试日志、门禁输出、安全清单勾选统一写入 `docs/framework-upgrade/evidence/<upgrade-id>/<YYYY-MM-DD>_<task-id>.log`。
3. **跨文档原则**：
   - 多租户基线规范仍在 [../multi-tenant/README.md](../multi-tenant/README.md)；
   - 全局编码规范以仓库根目录 [../../AGENTS.md](../../AGENTS.md) 为唯一事实来源；
   - 框架升级不得削弱任何既有安全边界与多租户回归基线（`scripts/test-tenant.sh --fresh` 断言数不得下降）。
