# FireGo / 火狗

<div align="center">
	<img width="140px" src="web/public/logo-256.png">
    <p>
        <h1>FireGo 管理系统</h1>
        <p>多租户 SaaS 管理平台 · 基于 HotGo v2 二次开发</p>
    </p>
    <p align="center">
        <a href="https://goframe.org/pages/viewpage.action?pageId=1114119" target="_blank">
	        <img src="https://img.shields.io/badge/goframe-2.10.6-green" alt="goframe">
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
		<img src="https://img.shields.io/badge/version-v1.0.0-orange" alt="version">
		<img src="https://img.shields.io/badge/multi--tenant-C%20architecture-purple" alt="multi-tenant">
	</p>
</div>

## 平台简介

**FireGo（火狗）管理系统**是一套面向 SaaS 场景的多租户管理平台。它在开源项目
[HotGo v2](https://github.com/bufanyun/hotgo) 的企业级全栈框架之上（GoFrame2 + Vue3 +
Naive UI + Vite + TypeScript），重点扩展**多租户能力**，并落地「全局账号 + 租户成员关系」
C 架构：一套系统承载多个互相隔离的租户，平台侧统一运营、审计与代管。

> **品牌与发版**：FireGo 自 v1.0.0 起使用独立版本线，不再沿用上游 2.x 版本号。
> 上游基线版本见下表「二次开发基线」，两者是不同维度的编号。

## 二次开发基线

| 项 | 值 |
|---|---|
| 上游项目 | [bufanyun/hotgo](https://github.com/bufanyun/hotgo)（HotGo v2.0 分支） |
| 二次开发基线版本 | **HotGo v2.0 / `2.19.0`**，上游提交 `5f6aae1`（2026-11-21） |
| 基线技术栈 | GoFrame v2、Vue 3、Naive UI、Vite、TypeScript、Casbin、JWT |
| 当前平台版本 | **`v1.0.0`**（后端 `consts.VersionApp`、前端 `web/package.json`） |
| 变更记录 | [更新历史](docs/guide-zh-CN/start-update-log.md) |
| 品牌 | FireGo / 火狗（展示名：FireGo管理系统） |

## 相对基线的升级

在 HotGo v2.0（2.19.0）基线上，本平台依次完成以下升级（合并为 `v2.20.x`）：

| 阶段 | 升级内容 |
|---|---|
| **依赖升级** | GoFrame 由基线的 **v2.10.3** 升级至 **v2.10.6**（前端 Vue 3.5 / Naive UI 2.45 / Vite 6 / TypeScript 5 沿用基线版本） |
| **多租户基础（G-01～G-16）** | 租户主数据与身份上下文、读写行级隔离默认化、租户级配置与字典覆盖、跨租户审计、平台超管只读代管、租户维度统计、集群缓存失效广播、并发启动迁移互斥、启动时迁移执行器、种子 SQL 多租户结构、CI 回归门禁 |
| **隔离加固（P0）** | 显式 `SystemScope`（platform/tenant/specified/all/account，无身份 fail-closed）、共享表白名单、平台默认只读 `tenant_id=0`、只读代管写守卫、超管平台条件、ORM Hook 防覆盖、集群强制 Redis、Pub/Sub 自动重连与全量兜底、迁移 checksum 不一致中止、WebSocket 身份失效、多租户关闭自助注册 |
| **全局账号 C 架构（P1–P5）** | `hg_admin_account` 账号表与事务双写、账号权威登录、Token 版本（`auth_version`/`session_version`）、登录选租户挑战、会话内切换、邀请与两阶段开通状态机、成员列表 Join 账号、成员软删/恢复、账号与成员凭据权限拆分 |
| **收尾与门禁（P6–P7）** | 全量回归至 **673 断言**、前端构建、备份/迁移演练/监控告警/smoke/回滚演练脚本 |
| **安全加固** | 移除登录页「演示角色登录」与演示页硬编码种子凭据、`system.isDemo` 缺省改为 `false`（fail-closed）、种子账号初始口令改为 `admin@123`（上线前须改强口令） |

> 升级过程与设计细节见 [多租户文档](docs/multi-tenant/README.md)：[设计规范](docs/multi-tenant/01-design.md) · [安装与部署](docs/multi-tenant/02-deployment.md) · [运维手册](docs/multi-tenant/03-operations.md) · [C 架构](docs/multi-tenant/04-global-account-membership.md) · [Goal 执行计划](docs/multi-tenant/05-goal-plan.md)。

### 多租户能力一览

| 能力 | 说明 |
|---|---|
| 行级隔离 | 共享库 + `tenant_id`，ORM 统一入口自动过滤；显式 `SystemScope`，无身份查询 fail-closed |
| 共享表白名单 | 未登记且无 `tenant_id` 的表对身份请求拒绝，避免漏加字段即跨租户可读 |
| 平台边界 | 平台身份默认只读 `tenant_id=0`；跨租户运维需显式作用域 + 超管 + 审计 |
| 只读代管 | 平台超管可代管租户查看；代管态写请求统一拒绝 |
| 全局账号 | 一个账号可加入多个租户；同一手机号只属于一个账号 |
| 登录与会话 | 登录选租户（`selectionToken` 挑战）、会话内切换租户、Token 版本失效 |
| 邀请与开通 | 两阶段开通 + 邀请状态机（pending/accepted/cancelled/expired），P3 起不可回退旧登录模式 |
| 成员管理 | 成员列表 Join 账号、软删/恢复、账号与成员权限拆分 |
| 集群一致性 | 集群强制 Redis 共享缓存；Pub/Sub 自动重连 + 全量兜底；迁移 checksum 不一致中止启动 |

### 多租户回归与上线

```bash
# 全量多租户回归（独立全新种子库，不影响开发库）
bash scripts/test-tenant.sh --fresh

# 上线门禁脚本（备份/冒烟/回滚演练）
bash scripts/backup-db.sh          # P7-01 数据库备份
bash scripts/smoke-tenant.sh       # P7-04 真实 HTTP 冒烟
bash scripts/rollback-drill.sh     # P7-05 回滚演练
```

## 演示地址

- [https://hotgo.facms.cn/admin](https://hotgo.facms.cn/admin)
  > 演示站点为上游开源项目所有，账号口令请以上游说明为准；本地部署的种子账号初始口令见 [安装部署文档](docs/multi-tenant/02-deployment.md)（**上线前必须改为强口令**）。

### 使用文档

[安装文档](docs/guide-zh-CN/start-installation.md) · [本地文档](docs/guide-zh-CN/README.md) · [更新历史](docs/guide-zh-CN/start-update-log.md) · [常见问题](docs/guide-zh-CN/start-issue.md) · [多租户文档](docs/multi-tenant/README.md)

## 特征

- 高生产率：极强的可扩展性，应用化、模块化、插件化机制敏捷开发，几分钟即可搭建一个应用开发骨架。
- 多应用入口：多入口分为 Admin (后台)、Home (前台页面)、Api (对外通用接口)、WebSocket (即时通讯接口)，不同的业务，进入不同的应用入口。
- 极致的插件化： 微核架构，功能隔离，高可定制性，可以渐进式开发，亦可以多人协同开发。支持一键创建插件模板、一键安装、更新、卸载插件、可以非常方便的将插件迁移到新项目中。
- 快速生成代码：无需编写代码，只需创建表进行简单配置就能生成一个完善的 CURD、树表等常用的开发代码，其中所需表单控件也是勾选即可直接生成。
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
15. 代码生成：支持自动化生成前后端代码。CURD关联表、树表、消息队列、定时任务一键生成等。
16. 插件应用：支持一键生成插件模板，每个插件之间开发隔离，拥有独立多应用入口、独立配置。完美支持多人协同开发、插件插拔不会对原系统产生影响等。
17. 服务监控：监视当前系统CPU、内存、磁盘、网络、堆栈等相关信息。
18. 附件管理：文件图片上传，大文件分片上传、断点续传，支持本地、阿里云oss、腾讯云cos、ucloud对象存储、七牛云对象存储、minio等多种上传驱动，后台一键切换配置，并集成了文件选择器。
19. TCP服务：基于gtcp的服务应用，支持长连接、断线重连、服务认证、路由分发、RPC消息、拦截器和数据绑定等。简化和规范了服务器开发流程。
20. 消息队列：同时兼容 kafka、redis、rocketmq、pgsql、磁盘队列，一键配置切换到场景适用的MQ。
21. 通知公告：采用WebSocket实时推送在线用户最新通知、公告、私信消息。
22. 地区编码：整合国内通用省市区编码，运用于项目于一身，支持动态省市区选项。
23. 常用工具：集成常用的工具包和命令行工具，可以快速开发自定义命令行，多种启动入口。
24. **多租户（SaaS）**：行级隔离 + 共享表白名单 + 系统作用域；「全局账号 + 租户成员关系」C 架构，一个账号加入多个租户、登录选租户与会话内切换、邀请/两阶段开通、平台只读代管、跨租户审计、租户维度统计。详见 [多租户文档](docs/multi-tenant/README.md)。

> HotGo开源以来得到了大家的很多支持，本项目初衷只为互相学习交流，没有任何盈利性目的！欢迎为HotGo贡献代码或提供建议！

## 演示图

<table>
    <tr>
        <td><img src="./docs/guide-zh-CN/images/demo/1.png"/></td>
        <td><img src="./docs/guide-zh-CN/images/demo/2.png"/></td>
    </tr>
    <tr>
        <td><img src="./docs/guide-zh-CN/images/demo/3.png"/></td>
        <td><img src="./docs/guide-zh-CN/images/demo/4.png"/></td>
    </tr>
    <tr>
        <td><img src="./docs/guide-zh-CN/images/demo/5.png"/></td>
        <td><img src="./docs/guide-zh-CN/images/demo/6.png"/></td>
    </tr>
    <tr>
        <td><img src="./docs/guide-zh-CN/images/demo/7.png"/></td>
        <td><img src="./docs/guide-zh-CN/images/demo/8.png"/></td>
    </tr>
    <tr>
        <td><img src="./docs/guide-zh-CN/images/demo/9.png"/></td>
        <td><img src="./docs/guide-zh-CN/images/demo/10.png"/></td>
    </tr>
    <tr>
        <td><img src="./docs/guide-zh-CN/images/demo/11.png"/></td>
        <td><img src="./docs/guide-zh-CN/images/demo/12.png"/></td>
    </tr>
</table>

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

## 交流QQ群

交流群①：190966648 <a target="_blank" href="https://qm.qq.com/cgi-bin/qm/qr?k=mJafkvme3VNyiQlCFIFNRtY8Xlr7pj9U&jump_from=webapi&authKey=jL10vIESr+vO8wpxwyd6DlChzkrbHpzN9uhAsIHgAinL/Vvd+nvuRyilf2UqUlCy"><img border="0" src="https://gmycos.facms.cn/hotgo/group.png" alt="HotGo框架交流1群" title="HotGo框架交流1群"></a>

> <img src="https://gmycos.facms.cn/hotgo/hotgo1qun.png" width="400px"/>

## 商用说明

> HotGo 是开源免费的，遵循 MIT 开源协议，意味着您无需支付任何费用，也无需授权，即可将它应用到您的产品中。

- 使用本项目必须保留所有版权信息。

- 本项目包含的第三方源码和二进制文件之版权信息另行标注。

- 版权所有Copyright © 2020 by Ms (https://github.com/bufanyun/hotgo)

- All rights reserved。

## 免责声明：

- HotGo为开源学习项目，一切商业行为与HotGo无关。

- 用户不得利用HotGo从事非法行为，用户应当合法合规的使用，发现用户在使用产品时有任何的非法行为，HotGo有权配合有关机关进行调查或向政府部门举报，HotGo不承担用户因非法行为造成的任何法律责任，一切法律责任由用户自行承担，如因用户使用造成第三方损害的，用户应当依法予以赔偿。

- 所有与使用HotGo相关的资源直接风险均由用户承担。

#### 如果对您有帮助，您可以点右上角 💘Star💘支持

## License

[MIT © HotGo](./LICENSE)
