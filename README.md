# FireGo / 火狗

<div align="center">
	<img width="140px" src="web/public/logo-256.png">
    <p>
        <h1>FireGo 管理系统</h1>
        <p>多租户 SaaS 管理平台 · 基于 HotGo v2 二次开发</p>
    </p>
    <p align="center">
        <a href="https://goframe.org/pages/viewpage.action?pageId=1114119" target="_blank">
	        <img src="https://img.shields.io/badge/goframe-2.10.7-green" alt="goframe">
	    </a>
	    <a href="https://v3.vuejs.org/" target="_blank">
	        <img src="https://img.shields.io/badge/vue.js-vue3.5-green" alt="vue">
	    </a>
	    <a href="https://www.naiveui.com" target="_blank">
	        <img src="https://img.shields.io/badge/naiveui-%3E2.45.3-blue" alt="naiveui">
	    </a>
		<a href="https://www.tslang.cn/" target="_blank">
	        <img src="https://img.shields.io/badge/typescript-%3E4.0.0-blue" alt="typescript">
	    </a>
		<a href="https://vitejs.dev/" target="_blank">
		    <img src="https://img.shields.io/badge/vite-%3E6.4.4-yellow" alt="vite">
		</a>
		<img src="https://img.shields.io/badge/license-MIT-success" alt="license">
		<img src="https://img.shields.io/badge/version-v3.6.0-orange" alt="version">
		<img src="https://img.shields.io/badge/multi--tenant-C%20architecture-purple" alt="multi-tenant">
	</p>
</div>

## 平台简介

**FireGo（火狗）管理系统**是一套面向 SaaS 场景的多租户管理平台。它在开源项目
[HotGo v2](https://github.com/bufanyun/hotgo) 的企业级全栈框架之上（GoFrame2 + Vue3 +
Naive UI + Vite + TypeScript），重点扩展**多租户能力**，并落地「全局账号 + 租户成员关系」
C 架构：一套系统承载多个互相隔离的租户，平台侧统一运营、审计与代管。

> **品牌与发版**：FireGo 使用独立版本线，不沿用上游 2.x 编号。
> 版本线：`v1.0.0` 品牌首版 → `v2.x` 二开阶段（沿用上游编号，已冻结）→ **`v3.0.0` 起品牌自主发版**（当前 `v3.6.0`）。
> 上游基线版本见下表「二次开发基线」，两者是不同维度的编号。

## 二次开发基线

| 项 | 值 |
|---|---|
| 上游项目 | [bufanyun/hotgo](https://github.com/bufanyun/hotgo)（HotGo v2.0 分支） |
| 二次开发基线版本 | **HotGo v2.0 / `2.19.0`**，上游提交 `5f6aae1`（2026-11-21） |
| 基线技术栈 | GoFrame v2、Vue 3、Naive UI、Vite、TypeScript、Casbin、JWT |
| 当前平台版本 | **`v3.6.0`**（后端 `consts.VersionApp`、前端 `web/package.json`） |
| 变更记录 | [更新历史](docs/guide-zh-CN/start-update-log.md) |
| 品牌 | FireGo / 火狗（展示名：FireGo管理系统） |

## 相对基线的升级

在 HotGo v2.0（2.19.0）基线上，本平台依次完成以下升级（合并为 `v2.20.x`）：

| 阶段 | 升级内容 |
|---|---|
| **依赖升级** | GoFrame 由基线的 **v2.10.3** 升级至 **v2.10.7**（前端 Vue 3.5 / Naive UI 2.45 / Vite 6 / TypeScript 5 沿用基线版本） |
| **多租户基础（G-01～G-16）** | 租户主数据与身份上下文、读写行级隔离默认化、租户级配置与字典覆盖、跨租户审计、平台超管只读代管、租户维度统计、集群缓存失效广播、并发启动迁移互斥、启动时迁移执行器、种子 SQL 多租户结构、CI 回归门禁 |
| **隔离加固（P0）** | 显式 `SystemScope`（platform/tenant/specified/all/account，无身份 fail-closed）、共享表白名单、平台默认只读 `tenant_id=0`、只读代管写守卫、超管平台条件、ORM Hook 防覆盖、集群强制 Redis、Pub/Sub 自动重连与全量兜底、迁移 checksum 不一致中止、WebSocket 身份失效、多租户关闭自助注册 |
| **全局账号 C 架构（P1–P5）** | `hg_admin_account` 账号表与事务双写、账号权威登录、Token 版本（`auth_version`/`session_version`）、登录选租户挑战、会话内切换、邀请与两阶段开通状态机、成员列表 Join 账号、成员软删/恢复、账号与成员凭据权限拆分 |
| **收尾与门禁（P6–P7）** | 全量回归至 **673 断言**、前端构建、备份/迁移演练/监控告警/smoke/回滚演练脚本 |
| **安全加固** | 移除登录页「演示角色登录」与演示页硬编码种子凭据、`system.isDemo` 缺省改为 `false`（fail-closed）、种子账号初始口令改为 `admin@123`（上线前须改强口令） |
| **代码生成器（v3.1.0）** | 数据归属域三态（platform/tenant/account）、归属列七个输出面统一收敛、平台/账号域守卫与表登记、菜单页面级结构、id 隐藏与查询字段放开、新增/编辑统一抽屉 |
| **AI 时代黄金样板底座（v3.2.0）** | 模块中心与套餐分组授权闭环（UPG-M1）、双热更新开发流与 macOS 兼容（UPG-D1）、AI-Native 工具链 `inspect`/`doctor`/`gen` + `AGENTS.md` + 4 Skills 与只读工作台（UPG-A1）、4 组精简一级菜单与清除关于页依赖泄露（UPG-IA1）、生产去指纹/调试面关闭/日志脱敏/CORS 白名单/Context 取消/`p<N>`+`biz_*` 分轨排序/多阶段 Docker（UPG-GF1） |
| **双面分离与全量加固（v3.3.0）** | 平台控制面（`/platform/*`）与租户业务面（`/tenant/*`）单二进制双面分离与 30 秒一次性新窗口跳转票据（UPG-DP1）；全角色真实浏览器 E2E 点击验收与缺陷清零（UPG-QA1）；代码生成器 `genrouter`/CRUD 模板/`gen addon` CLI 双面适配与 `RegisterPlatform` 移除误挂 `Develop`（UPG-DP2）；租户面 `/system/config` 封堵平台密钥泄露、省市区共享表写权限收口（`p27`）、部门类型与字典只读覆盖体验收口（UPG-DP3）；独立验证库全量回归达 **983 断言（0 失败 / 0 跳过）** |
| **AI 研发闭环与上手体验（v3.4.0）** | 新 AI 首屏架构心智模型 + 薄多工具入口（`CLAUDE.md`/Copilot）+ `inspect --json` 架构段（UPG-A2）；AI 双角色 Goal 工作流指南；统一门禁 `scripts/verify.sh`（fast/full + JSON）、自动发现 30 个测试包的 `test-tenant.sh` 与 PG/Redis `preflight.sh`、`doctor` 永可解析与 `DOC-01`（9 规则）、双面 `smoke-tenant.sh`、`gen` CLI 统一契约与可审阅 dry-run、渐进式前端 `vue-tsc` + `test:unit`、按需 `inspect --json --map`、`firego-change-recipes` Skill 与同源 CI（UPG-A3） |
| **确定性默认头像升级（v3.4.1）** | 零依赖原生 Boring Avatars（经典笑脸 `beam` / 流体 `marble`）确定性 SVG 引擎与 `<UserAvatar />` 统一兜底组件（UPG-UI1），全站 5 处用户头像位统一接入；修复新增/注册/个人资料保存时未上传头像的默认替代问题并清理种子默认 logo 头像 |
| **租户运维与菜单权限体验升级（v3.5.0）** | 租户端新增全局默认菜单/主题配置（个人配置优先，`p28`）；平台运营租户管理新增卡片模式及租户级用户/角色运维抽屉（`p29`），统一遵循 `BasicTable`+`BasicForm`+`TableAction`+右侧 `n-drawer` 规范；重构统一 `<PermissionMenuTree />`（动作权限右侧多选、父子节点双向级联、自适应全高、平台专属菜单严格过滤与按面分类）；修复多标签页浏览器缓存跨会话残留缺陷 |
| **租户功能授权天花板、审批中心 2.0 与政务 CMS（v3.6.0）** | **UPG-AUTH1**：落地「租户功能授权天花板（`hg_sys_tenant_menu`）→ 租户角色授权」两层权限模型（`p30`），隐藏独立套餐菜单并保留兼容、支持模块回收事务级联裁剪全部角色与 Casbin 实时刷新、新增/恢复成员事务行锁校验 `member_limit`；租户管理默认卡片视图、2 列紧凑信息格、全部操作直出与共享 `<TenantFeaturePicker />` 模块卡片+菜单树联动。<br>**BIZ-GOV1～GOV4**：集成 `rulego/gflow-engine v1.4.1` 打造纯 Naive UI 零额外依赖**企业级审批中心 2.0**（所见即所得表单设计器 + 明细子表/部门选择器/受控数据源/历史快照与差异对比、GFlow 钉钉式树形流程设计器 + 只读运行态高亮回显、工作台固定办理栏/紧凑记录、停用保护与在途删除审计留痕、表单数据统计与 CSV 导出）及**政务 CMS 插件**（栏目/文章/站点配置），通过主模块零耦合桥接契约（`RegisterBizApprovalModule` / `RegisterFormDataSource`）实现跨插件协同。<br>**UPG-UX2 & 布局打磨**：全局清除冗余 `n-layout-page-header` 说明卡片并固化 `ARCH-06` 门禁与菜单语义图标约束；固定多页签改用 CSS `sticky` 覆盖全导航模式并消除双栏菜单 `64px` 幽灵滚动；独立验证库全量回归达 **1272 断言（0 失败 / 0 跳过）** |

> 升级过程与设计细节见 [多租户文档](docs/multi-tenant/README.md) 与 [框架升级文档](docs/framework-upgrade/README.md)。

### 多租户能力一览

| 能力 | 说明 |
|---|---|
| 行级隔离 | 共享库 + `tenant_id`，ORM 统一入口自动过滤；显式 `SystemScope`，无身份查询 fail-closed |
| 共享表白名单 | 未登记且无 `tenant_id` 的表对身份请求拒绝，避免漏加字段即跨租户可读 |
| 平台边界 | 平台身份默认只读 `tenant_id=0`；跨租户运维需显式作用域 + 超管 + 审计 |
| 双面分离 | 平台控制面（`/platform/*`）与租户业务面（`/tenant/*`）入口强制身份隔离与菜单按面过滤，杜绝在平台端开发租户业务 |
| 新窗口进入租户 | 平台超管在租户列表通过 30 秒一次性 Handoff 票据打开独立租户窗口，支持「超管维护 / 只读排查」双模式，`sessionStorage` 隔离且不踢客户会话；只读态写请求统一拒绝 |
| 全局账号 | 一个账号可加入多个租户；同一手机号只属于一个账号 |
| 登录与会话 | 登录选租户（`selectionToken` 挑战）、会话内切换租户、Token 版本失效 |
| 邀请与开通 | 两阶段开通 + 邀请状态机（pending/accepted/cancelled/expired），P3 起不可回退旧登录模式 |
| 成员管理 | 成员列表 Join 账号、软删/恢复、账号与成员权限拆分 |
| 集群一致性 | 集群强制 Redis 共享缓存；Pub/Sub 自动重连 + 全量兜底；迁移 checksum 不一致中止启动 |

### 代码生成器能力（v3.1.0）

内置 CRUD 与树表两套前端模板，均支持主模块与插件两种输出位置。生成结果遵循多租户归属规则：

| 能力 | 说明 |
|---|---|
| 数据归属域 | `platform` / `tenant` / `account` 三态声明；按表结构自动推断，冲突时拒绝生成 |
| 归属列收敛 | `tenant_id`/`merchant_id`/`user_id`/`account_id` 前端零出现（表单、搜索、列表、导出） |
| 平台域守卫 | `platform` 域自动生成 `RequirePlatformIdentity`；`account` 域强制关闭 `FilterAuth` 并登记归属表 |
| 字段默认 | 主键 `id` 不在列表/导出/搜索中出现；其余可检索字段默认全部作为查询条件 |
| 搜索区 | 默认收起，仅当查询条件超出一行时才生成「展开」按钮，避免按钮点了无反应 |
| 交互统一 | 新增/编辑与详情统一使用右侧抽屉，点击遮罩空白区即可关闭 |
| 菜单结构 | 默认页面级单层菜单（与既有演示模块一致），可选目录级 |
| 模板扩展 | 同一套 Go 拼装器 + 可替换的模板文件；新增风格只需复制 `resource/generate/default/curd` 并注册到 `hggen.application.crud.templates` |

> 设计与决策细节见 [代码生成器数据归属域](docs/multi-tenant/08-codegen-data-scope.md) 与 [P8 可执行 Goal](docs/multi-tenant/09-p8-goal-executable.md)。

### 多租户回归与上线

```bash
# 全新克隆最小可复现序列（PostgreSQL + Redis 一键启动）
docker compose -f docker-compose.pgsql.yaml up -d
cp server/manifest/config/config.example.yaml server/manifest/config/config.yaml   # 按本机环境修改连接
bash scripts/preflight.sh                # 检查 PostgreSQL/Redis 可达（失败会打印修复命令）
bash scripts/verify.sh --fast            # 统一快速门禁（arch-doctor/go-build/go-vet/web-build/frontend-typecheck/frontend-unit-test）

# 全量多租户回归（自动发现测试包，独立全新种子库，不影响开发库，当前 1272 断言）
bash scripts/test-tenant.sh --fresh
bash scripts/verify.sh --full --json     # 完整门禁 + 机器可读报告 server/.temp/verify-report.json

# 上线门禁脚本（备份/双面冒烟/回滚演练）
bash scripts/backup-db.sh          # P7-01 数据库备份
BASE=http://127.0.0.1:8000 \
  PLATFORM_USER=<平台账号> PLATFORM_PASS=<平台密码> \
  TENANT_USER=<租户账号> TENANT_PASS=<租户密码> \
  bash scripts/smoke-tenant.sh     # 双面真实 HTTP 冒烟（/platform + /tenant + 跨面负向断言）
bash scripts/rollback-drill.sh     # P7-05 回滚演练

# 日常开发（双热更新，推荐）
bash scripts/dev.sh --install-gf         # 首次安装 GoFrame CLI；已安装可跳过
bash scripts/dev.sh --check              # 自检依赖/配置/端口并复用 preflight 检查 PostgreSQL/Redis
bash scripts/dev.sh                      # gf 热编译 @8000 + Vite HMR @8001
bash scripts/dev.sh --status             # 查看双端状态
bash scripts/dev.sh --stop               # 优雅停止本项目双端进程

# 单二进制打包 / 生产验收（前端构建 + packed.go + Go 编译）
bash scripts/start.sh                    # 全量构建并后台启动 @8000
bash scripts/start.sh --no-web           # 只改了后端时跳过前端构建
bash scripts/start.sh --fg               # 前台运行（仅调试，Ctrl+C 停止）
bash scripts/start.sh --stop             # 停止
bash scripts/start.sh --status           # 查看状态
bash scripts/start.sh --install-service  # 生成 systemd unit（长期运行）
```

**测试身份与安全边界**：`scripts/test-tenant.sh --fresh` 导入的种子中，`admin` 属于平台超管（`tenant_id=0`），只能验证平台控制面；租户业务必须使用真实租户成员账号（如种子中的 `ameng` / `user123`，`tenant_id > 0`），**严禁用平台超管测试租户业务**。种子账号初始口令仅用于本地验证、上线前必须修改；脚本不要写死任何真实凭据，统一通过环境变量传入。

**双面入口与两套启动方式不要混用：**
- **日常开发（`bash scripts/dev.sh`）**：前端 Vite HMR @8001、后端 `gf run` @8000 监听 `.go`/`.yaml`/`.sql` 自动重编重启，代理覆盖 `/platform`、`/tenant`、`/admin`、`/upload`、`/socket`、`/api`、`/home`、`/addons`，无需重新生成 `packed.go`：
  - 平台控制面（租户/套餐/模块/系统运维）：<http://127.0.0.1:8001/?plane=platform#/login>
  - 租户业务面（全部业务研发与 AI 调试默认入口）：<http://127.0.0.1:8001/?plane=tenant#/login>
- **单二进制打包 / 生产验收（`bash scripts/start.sh`）**：访问 <http://127.0.0.1:8000/admin/?plane=platform#/login> 与 <http://127.0.0.1:8000/admin/?plane=tenant#/login>。这里的 `/admin` 是**前端 SPA 页面基路径**（加载前端路由），不是后端 API 前缀；旧 API 前缀 `/admin/*` 仅在 `router.admin.legacyCompat=true` 时保留兼容，新业务与验证统一走 `/platform/*` 与 `/tenant/*`。macOS 与 Linux 均可使用上述脚本。

> 生产环境建议用 systemd 托管：`scripts/hotgo.service` 已配置 `Restart=always`，
> 进程异常退出会自动拉起，避免「服务挂了没人管」。

### 使用文档

[安装文档](docs/guide-zh-CN/start-installation.md) · [本地文档](docs/guide-zh-CN/README.md) · [更新历史](docs/guide-zh-CN/start-update-log.md) · [常见问题](docs/guide-zh-CN/start-issue.md) · [多租户文档](docs/multi-tenant/README.md) · [框架升级文档](docs/framework-upgrade/README.md) · [AI 开发规范](AGENTS.md)

## 特征

- 高生产率：极强的可扩展性，应用化、模块化机制敏捷开发，配合 `inspect`/`doctor`/`gen` AI-Native CLI 与 `AGENTS.md` + Skills 快速构建规范业务。
- 双面多应用入口：后台划分为 Platform（平台控制面）与 Tenant（租户业务面，保留 Admin 兼容入口），并配 Home（前台页面）、Api（对外通用接口）、WebSocket（即时通讯接口）。
- 业务模块隔离：按业务域聚合目录（`server/addons/<name>`），插件间完全隔离，支持模块中心运行期启停、租户配置覆盖与租户功能授权天花板闭环，并内置主模块零耦合审批桥接契约。
- 快速生成代码：支持 Web 可视化与本地无头 CLI（`go run main.go gen ...`）生成多租户三域 CURD、树表与插件骨架，内置 9 条架构体检门禁（含文档路径真实性 DOC-01）。
- 认证机制：采用 JWT 的用户状态认证及 casbin 的权限认证
- 路由模式：得益于 GoFrame 提供了规范化的路由注册方式，无需注解自动生成api文档
- 模块化设计，面向接口开发

## 内置功能

1. 用户管理：用户是系统操作者，该功能主要完成系统用户配置。
2. 部门管理：配置系统组织机构（公司、部门、岗位），树结构展现支持数据权限。
3. 岗位管理：配置系统用户所属担任职务。
4. 菜单管理：配置系统菜单，操作权限，按钮权限标识等。
5. 角色管理：角色菜单权限分配、设置角色按机构或按上下级关系进行数据范围权限划分。
6. 字典管理：对系统中经常使用的一些特定数据进行维护，支持枚举字典和自定义方法字典。
7. 配置管理：对系统动态配置常用参数。
8. 操作日志：系统正常操作日志记录和查询；系统异常信息日志记录和查询。
9. 登录日志：系统登录日志记录查询包含登录异常。
10. 服务日志：服务端运行所产生的警告、异常、崩溃日志的详细数据和堆栈信息。
11. 支付网关：集成支付宝、微信支付、QQ支付等多种支付方式，只需简单配置即可使用。
12. 资金管理：支持在线充值、订单申请/原路退款、资金提现、资金/积分变动明细等通用模块。
13. 在线用户：当前系统中活跃用户状态监控。
14. 定时任务：在线（添加、修改、删除)任务调度包含执行结果日志。
15. 代码生成与 AI 工作台：支持自动化生成三域前后端代码（CURD/树表/插件骨架），内置本地 CLI（`inspect`/`doctor`/`gen`）与零漂移只读 AI 代码工作台。
16. 模块中心与租户功能授权：统一管理已编译业务模块，支持运行期启停熔断、多租户配置覆盖，并在租户管理内以「模块卡片 + 细粒度菜单树 + 成员上限」形成租户功能授权天花板与级联回收闭环。
17. 服务监控：监视当前系统CPU、内存、磁盘、网络、堆栈等相关信息。
18. 附件管理：文件图片上传，大文件分片上传、断点续传，支持本地、阿里云oss、腾讯云cos、ucloud对象存储、七牛云对象存储、minio等多种上传驱动，后台一键切换配置，并集成了文件选择器。
19. TCP服务：基于gtcp的服务应用，支持长连接、断线重连、服务认证、路由分发、RPC消息、拦截器和数据绑定等。简化和规范了服务器开发流程。
20. 消息队列：同时兼容 kafka、redis、rocketmq、pgsql、磁盘队列，一键配置切换到场景适用的MQ。
21. 通知公告：采用WebSocket实时推送在线用户最新通知、公告、私信消息。
22. 地区编码：整合国内通用省市区编码，运用于项目于一身，支持动态省市区选项。
23. 常用工具：集成常用的工具包和命令行工具，可以快速开发自定义命令行，多种启动入口。
24. **多租户（SaaS）与双面分离**：行级隔离 + 共享表白名单 + 系统作用域；「全局账号 + 租户成员关系」C 架构；平台控制面（`/platform`）与租户业务面（`/tenant`）分离、新窗口一次性票据安全跳转（超管维护/只读排查）、登录选租户与会话内切换、租户功能授权两层天花板、邀请/两阶段开通、跨租户审计、租户维度统计。详见 [多租户文档](docs/multi-tenant/README.md) 与 [框架升级文档](docs/framework-upgrade/README.md)。
25. **企业级审批中心 2.0（Approval 插件）**：基于 `gflow-engine v1.4.1` 与纯 Naive UI 打造，内置所见即所得表单设计器（16+ 控件、明细子表合计回写、部门选择器、受控数据源、历史版本快照与字段级 Diff）、GFlow 钉钉式树形流程设计器（编辑态 + 只读运行态高亮）、工作台（待办/已办/发起/抄送、加签/减签/转办/委派/回退/催办/离岗代审、固定办理栏）、流程停用保护与在途删除审计留痕、表单数据统计与导出，并经 `RegisterBizApprovalModule` 向外部业务插件提供零耦合审批接入能力。
26. **政务内容管理（CMS 插件）**：多租户栏目树管理、文章发布与站点头尾配置，示范外部业务插件如何通过 `RegisterBizApprovalModule` 零耦合接入审批中心实现「发布审批 → 自动上下线」闭环。

## 感谢(排名不分先后)

> gf框架 [https://github.com/gogf/gf](https://github.com/gogf/gf)
>
> naive-ui [https://www.naiveui.com](https://www.naiveui.com)
>
> naive-ui-admin [https://github.com/jekip/naive-ui-admin](https://github.com/jekip/naive-ui-admin)
>
> websocket [https://github.com/gorilla/websocket](github.com/gorilla/websocket)
>
> casbin [https://github.com/casbin/casbin](https://github.com/casbin/casbin)
>
> gopay [https://github.com/go-pay/gopay](https://github.com/go-pay/gopay)

## 许可与归属

FireGo 基于 MIT 许可的开源项目 [HotGo v2](https://github.com/bufanyun/hotgo) 二次开发。

- 本项目遵循 **MIT** 许可，可免费用于商业用途，无需授权，但须保留原始版权声明（见 [LICENSE](./LICENSE)）。
- 上游版权：`Copyright (c) 2021-present HotGo`。
- 本项目衍生部分版权：`Copyright (c) 2026-present FireGo`。
- 本项目包含的第三方源码和二进制文件之版权信息另行标注。

## 免责声明

- 使用本项目产生的直接或间接风险由使用者自行承担。
- 使用者应合法合规使用本软件；因使用者违法或违规使用造成的任何法律责任，由使用者自行承担。

## License

[MIT](./LICENSE)
