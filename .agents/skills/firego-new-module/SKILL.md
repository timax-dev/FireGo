---
name: firego-new-module
description: FireGo 新建垂直业务插件模块或集成外部 GitHub 仓库的标准 SOP（inspect → gen addon → gen crud → 业务开发 → doctor → test-tenant --fresh），含插件隔离、运行期启停与配置隔离规范
---

# FireGo 新建模块 / 集成外部仓库

> 触发场景：新增插件模块、把外部 GitHub 项目集成进 FireGo、需要了解插件目录结构 / 路由前缀 / 运行期启停 / 配置隔离 / 定时任务 / 队列 / 隐式注册。
> 全局铁律见仓库根 `AGENTS.md`；本 Skill 只承载执行细节与模板。

## 0. 先读实时基线

**双面开发铁律：平台治理走 `/platform`；全部租户业务研发与 AI 调试一律在 `/tenant`（真实租户 `tenant_id > 0`）下进行，禁止在平台端开发或验证业务。** 旧 `/admin` 仅在 `router.admin.legacyCompat=true` 时兼容保留。

```bash
cd server && go run main.go inspect --json   # 模块/平台专属/共享表/字典/最新迁移号/CLI 能力
```

代码生成一律先 `--dry-run --json` 审阅文件清单，再落盘；完工后统一执行 `bash scripts/verify.sh --fast --json`（交付前 `--full --json`）。

## 1. 新建插件骨架

```bash
cd server
go run main.go gen addon --name blog --label 博客 --scope tenant --group 1 --dry-run --json
# 确认清单后去掉 --dry-run
go run main.go gen addon --name blog --label 博客 --scope tenant --group 1
```

- `--name`：`^[a-z][a-z0-9_]{1,23}$`，必须与目录名一致
- `--scope`：`platform` / `tenant` / `account`，空值默认 `tenant`
- `--group`：`1` 业务模块、`2` 外部集成、`3` 平台扩展、`4` 开发示例
- `--menu-root`：菜单根节点（对应 `hg_admin_menu.name`），默认等于 `name`
- 生成器存在同名模块/目标文件时 fail-closed 拒绝覆写；仅带 `@AutoGenerate` 标记的文件可按 `--force` 规则覆盖，生成结果用 `bash scripts/verify.sh --fast` 复核
- **实际产物范围**：CLI `gen addon` 只生成 10 文件极简可运行骨架（`main.go`、`global/global.go`、`global/init.go`、`router/admin.go`、`router/genrouter/init.go`、`logic/logic.go`、`service/doc.go`、`addons/modules/<name>.go`、web api/views 各 `.gitkeep`）；不生成 `api/controller/model/crons/queues/resource` 等目录，需按需手工补充；`server/resource/generate/default/addon/` 的丰富模板当前未启用、仅作参考，生成器也不修改模板

前端目录由生成器创建：

```
web/src/api/addons/<addonName>/
web/src/views/addons/<addonName>/
```

## 2. 插件目录结构

每个插件拥有独立微架构，与主模块镜像，包路径前缀 `hotgo/addons/<addonName>/`：

```
server/addons/<addonName>/
├── main.go           # 入口：module 结构体实现 Module 接口，init() 注册
├── global/
│   ├── global.go     # 插件级全局变量
│   └── init.go       # Init(ctx, skeleton) / GetSkeleton()
├── api/
│   ├── admin/        # 后台接口契约（同主模块 api 写法）
│   ├── api/          # 前台 API 契约
│   └── home/         # 首页接口契约（如有）
├── controller/
│   ├── admin/sys/    # 后台薄控制器
│   ├── api/          # 前台控制器
│   └── home/         # 首页控制器（如有）
├── logic/
│   ├── logic.go      # 匿名导入各 logic 子包触发 init()
│   └── sys/          # 业务实现（同主模块 logic 写法）
├── service/          # 插件内接口声明与注册（独立，不混入主模块 service）
├── model/
│   └── input/sysin/  # 插件内入参/出参（调用主模块服务时继承主模块 input 结构）
├── router/
│   ├── admin.go      # PlaneRouterPrefix + 按 Scope 选择 PlatformAuth/TenantAuth
│   ├── api.go        # 前台路由
│   ├── home.go       # 首页路由（如有）
│   ├── websocket.go  # WebSocket 路由（如有）
│   └── genrouter/
│       ├── init.go   # 插件版 genrouter：Register(ctx, group) 使用插件前缀
│       └── *.go      # 每个生成模块追加到插件 LoginRequiredRouter
├── consts/           # 插件内常量与字典（同主模块写法）
├── crons/            # 定时任务（可选，必须含 IsModuleEnabled 守卫）
├── queues/           # 队列消费者（可选，必须含 IsModuleEnabled 守卫）
└── resource/         # 静态资源与模板（可选）
```

## 3. 插件入口 `main.go`

```go
package <addonName>

import (
    "context"
    "github.com/gogf/gf/v2/net/ghttp"
    "github.com/gogf/gf/v2/os/gctx"
    _ "hotgo/addons/<addonName>/crons"
    "hotgo/addons/<addonName>/global"
    _ "hotgo/addons/<addonName>/logic"
    _ "hotgo/addons/<addonName>/queues"
    "hotgo/addons/<addonName>/router"
    "hotgo/internal/consts"
    "hotgo/internal/library/addons"
    "hotgo/internal/service"
    "sync"
)

type module struct {
    skeleton *addons.Skeleton
    ctx      context.Context
    sync.Mutex
}

func init() { newModule() }

func newModule() {
    m := &module{
        skeleton: &addons.Skeleton{
            Label:       "插件显示名",
            Name:        "<addonName>",              // 与目录名一致
            Scope:       consts.ModuleScopeTenant,   // platform/tenant/account（必填）
            MenuRoot:    "<addonName>",              // 对应 hg_admin_menu.name，供「租户功能授权」按模块卡片自动分组
            Repo:        "",                         // 可选：来源仓库
            Group:       1,                          // 1业务 2外部集成 3平台扩展 4开发示例
            Brief:       "简介",
            Description: "详细描述",
            Author:      "作者",
            Version:     "v1.0.0",
        },
        ctx: gctx.New(),
    }
    addons.RegisterModule(m)
}

func (m *module) Start(option *addons.Option) (err error) {
    global.Init(m.ctx, m.skeleton)
    option.Server.Group("/", func(group *ghttp.RouterGroup) {
        group.Middleware(service.Middleware().Addon)
        router.Admin(m.ctx, group)
        router.Api(m.ctx, group)
    })
    return
}
// 其余方法：Stop、Ctx、GetSkeleton、Install、Upgrade、UnInstall（默认留空）
```

⚠️ `Scope` 必须显式声明合法值（`ARCH-05` 强制）；`MenuRoot` 用于「租户功能授权」及「开通租户」中的模块卡片自动分组（`TenantAuthModuleGroups`）。

## 4. global / router / genrouter

`global/init.go`：

```go
func Init(ctx context.Context, sk *addons.Skeleton) { skeleton = sk }
func GetSkeleton() *addons.Skeleton {
    if skeleton == nil { panic("addon skeleton not initialized.") }
    return skeleton
}
```

`router/admin.go`（前台 `api.go` / 首页 `home.go` 同理）：

```go
func Admin(ctx context.Context, group *ghttp.RouterGroup) {
    sk := global.GetSkeleton()
    planeAuth := service.Middleware().TenantAuth
    if sk.Scope == consts.ModuleScopePlatform {
        planeAuth = service.Middleware().PlatformAuth
    }
    group.Group(addons.PlaneRouterPrefix(ctx, sk.Scope, sk.Name), func(group *ghttp.RouterGroup) {
        group.Bind(sys.Index)
        group.Middleware(planeAuth)
        group.Bind(sys.Comp, sys.Config)
    })
    genrouter.RegisterPlane(ctx, group, sk.Scope)

    if !g.Cfg().MustGet(ctx, "router.admin.legacyCompat", true).Bool() { return }
    prefix := addons.RouterPrefix(ctx, consts.AppAdmin, sk.Name)
    group.Group(prefix, func(group *ghttp.RouterGroup) {
        group.Bind(sys.Index)                                  // 旧入口免登录配置不变
        group.Middleware(service.Middleware().AdminAuth)       // 旧入口兼容鉴权
        group.Bind(sys.Comp, sys.Config)
    })
    genrouter.Register(ctx, group)                             // 仅 legacy 代码生成路由
}
```

`router/genrouter/init.go`（插件版，必须传 ctx/group）：

```go
func RegisterPlane(ctx context.Context, group *ghttp.RouterGroup, scope string) {
    prefix := addons.PlaneRouterPrefix(ctx, scope, global.GetSkeleton().Name)
    auth := service.Middleware().TenantAuth
    if scope == consts.ModuleScopePlatform { auth = service.Middleware().PlatformAuth }
    group.Group(prefix, func(group *ghttp.RouterGroup) {
        if len(NoLoginRouter) > 0 { group.Bind(NoLoginRouter...) }
        group.Middleware(auth)
        if len(LoginRequiredRouter) > 0 { group.Bind(LoginRequiredRouter...) }
    })
}

// Register 保持原签名，仅供 legacyCompat 旧入口调用。
func Register(ctx context.Context, group *ghttp.RouterGroup) {
    prefix := addons.RouterPrefix(ctx, consts.AppAdmin, global.GetSkeleton().Name)
    group.Group(prefix, func(group *ghttp.RouterGroup) {
        if len(NoLoginRouter) > 0 { group.Bind(NoLoginRouter...) }
        group.Middleware(service.Middleware().AdminAuth)
        if len(LoginRequiredRouter) > 0 { group.Bind(LoginRequiredRouter...) }
    })
}
```

`router/genrouter/<module>.go`：

```go
func init() {
    LoginRequiredRouter = append(LoginRequiredRouter, sys.XxxModule)
}
```

`gen addon` CLI 生成的插件骨架已内置双面路由（DP2-03）：`router/admin.go` 调用 `genrouter.RegisterPlane(ctx, group, skeleton.Scope)` 并以 `router.admin.legacyCompat` 条件保留 `Register` 旧入口；`router/genrouter/init.go` 提供 `RegisterPlane`（`addons.PlaneRouterPrefix` + 按 `Scope` 切换 `PlatformAuth`/`TenantAuth`）。`platform` 插件生成路由位于 `/platform/<name>/...`，`tenant`/`account` 插件位于 `/tenant/<name>/...`；`doctor`（`ARCH-08`）会对只注册旧 `/admin` 单面路由的插件报 ERROR。

## 5. 路由前缀（禁止硬编码）

```
平台后台：/platform/<addonName>/...（仅 Scope=platform）
租户后台：/tenant/<addonName>/...（Scope=tenant/account）
旧后台：/admin/<addonName>/...（仅 legacyCompat=true）
前台：/api/<addonName>/...     → controller/api/
首页：/home/<addonName>/...    → controller/home/
WebSocket：/socket/<addonName>/...
```

双面后台前缀一律 `addons.PlaneRouterPrefix(ctx, scope, global.GetSkeleton().Name)` 生成；非 platform 插件禁止注册 `/platform`（`ARCH-08`）。旧前缀 `addons.RouterPrefix` 仅用于兼容入口，禁止写死路径。

## 6. 运行期启停与配置隔离

- 模块编译期注册；平台在「组织权限 → 模块中心」通过 `/addons/status` 控制运行期启停，HTTP/WebSocket/Cron/Queue 即时生效，无需重启；不再提供在线安装/更新/卸载/源码构建入口。
- HTTP 由 `service.Middleware().Addon` 自动熔断；WebSocket 事件名必须为 `admin/addons/<addonName>/<event>` 或 `addons/<addonName>/<event>`，否则统一守卫无法识别。
- 自定义 Cron/Queue 执行入口**首行**必须守卫（`ARCH-04` 强制）：

```go
if !addons.IsModuleEnabled(ctx, global.GetSkeleton().Name) {
    return nil
}
```

- `hg_sys_addons_config` 按 `tenant_id` 隔离：`0` 平台默认模板，`T` 租户覆盖。配置读写必须经 `service.SysAddonsConfig()`，**禁止裸查/裸写**；租户只能覆盖平台模板已有 key；平台与 `platform` 域模块配置强制 `hgorm.RequirePlatformIdentity`；只读代管态禁止写入。
- `platform` 域模块必须在 `consts.PlatformOnlyModules` 登记权限前缀与 `MenuRoot`，禁止进入租户功能授权与开通授权；`tenant`/`account` 域的非空 `MenuRoot` 会自动出现在平台「租户管理 → 功能授权」和「开通租户」的模块卡片分组中（由 `TenantAuthModuleGroups` 实时聚合，无需手改前端），独立「套餐管理」菜单自 `v3.6.0`（`p30`）起默认隐藏仅留后端兼容。

## 7. 插件调用主模块服务（避免 import cycle）

在插件 input 层继承主模块 input 结构：

```go
// 插件 model/input/sysin/config.go
type UpdateConfigInp struct {
    sysin.UpdateAddonsConfigInp
}

// 插件 logic 中
in.UpdateAddonsConfigInp.AddonName = global.GetSkeleton().Name
return service.SysAddonsConfig().UpdateConfigByGroup(ctx, in.UpdateAddonsConfigInp)
```

插件内部获取自身信息：`global.GetSkeleton()`；判断插件请求：`contexts.IsAddonRequest(ctx)` / `contexts.GetAddonName(ctx)`。

**插件间完全隔离**：禁止 import 另一个插件的包（`ARCH-02` 强制），跨插件协作只能经主模块 service。

### 7.1 业务插件接入审批中心标准 SOP（`RegisterBizApprovalModule`）

任何垂直业务插件（CMS、合同、采购、资产、工单等）需要接入审批流时，**严禁 `import "hotgo/addons/approval/..."`**，必须通过主模块桥接契约（`server/internal/model/input/sysin/approval_bridge.go` + `server/internal/service/sys.go`）完成标准接入：

1. **一次声明模块元数据与回调出口**（在插件 `logic/sys/approval_callback.go` 的 `init()` 中）：

```go
func init() {
    isc.RegisterBizApprovalModule(&sysin.BizApprovalModuleMeta{
        BizType:     "contract_sign",       // 全局唯一业务标识
        AddonName:   "contract",            // 所属插件名（模块中心停用时自动隐藏）
        ModuleLabel: "合同管理 · 合同签署",  // 流程设计器与审批详情展示名
        Description: "合同提交审批后驱动签署/驳回/撤回状态流转",
        JumpPath:    "/contract/list",      // 审批详情回跳业务单据路由
        Fields: []*sysin.BizApprovalField{  // 提交审批时透传的路由变量（供条件分支构造器与只读回显）
            {Name: "contractAmount", Label: "合同金额", Type: "number", Description: "条件分支可用 msg.contractAmount"},
            {Name: "isUrgent", Label: "是否加急", Type: "switch"},
        },
        Events: []string{
            sysin.BizApprovalEventApproved,
            sysin.BizApprovalEventRejected,
            sysin.BizApprovalEventCanceled,
            sysin.BizApprovalEventNodePassed,
        },
    }, &contractApprovalCallback{})
}
```

2. **实现幂等回调 `IBizApprovalCallback.OnApprovalEvent`**：
   - 入口先守卫 `addons.IsModuleEnabled(ctx, "<addonName>")`；
   - 按 `tenant_id + id + 当前审批中状态 + approval_instance_id` 条件更新业务表，防止旧实例回调覆盖新状态。
3. **业务提交审批（先 CAS 锁状态再调引擎）**：
   - 先校验 `isc.HasBizApproval() && isc.BizApproval().IsAvailable(ctx)`；
   - CAS 将单据状态改为审批中（`RowsAffected == 0` 防重复提交），再调用 `isc.BizApproval().SubmitApproval(ctx, &mainsysin.BizApprovalSubmitInp{...})`；
   - `Variables` 中**必须透传与 `Fields` 同名的变量**，失败时立即回滚单据状态。
4. **业务配置页拉取与消费审批流（单一生产源，降低培训成本）**：
   - 调用 `isc.BizApproval().ListEnabledFlows(ctx, "")`，**优先只展示 `BizType == "<mine>"` 的绑定流**；无显式绑定时仅兼容 `BizType == "" && !HasForm` 的通用免表单流，**严禁把带独立表单的审批流（`HasForm == true`）混入业务配置下拉**；
   - 前端按可用流程数量自适应：**0 条**展示空态引导 + 跳转审批中心按钮（路由由后端 `menuRoutePath` 下发，禁止前端硬编码）；**1 条**自动关联生效、免两头重复选；**≥ 2 条**再展示下拉框指定默认流并允许按子维度覆盖。

**完成以上 4 步后，审批中心前后端零改代码自动获得**：
- 「流程设计 → 外部业务免表单」自动出现该业务模块选项与标准契约卡片；
- 「③ 流程设计 → 条件分支快捷构造器」自动载入 `Fields` 声明的 `msg.<name>` 变量；
- 「审批工作台 → 单据详情」自动展示 `ModuleLabel`、用 `Fields` 中文化只读回显业务变量并提供单据回跳；
- 已绑定外部业务模块的流程自动从独立「发起申请」页隐藏，避免员工误发起空单据。

标杆参考：`server/addons/cms/logic/sys/approval_callback.go`、`server/addons/cms/logic/sys/article.go`。

### 7.2 受控表单数据源注册（`RegisterFormDataSource`）

审批表单设计器的 `select`/`radio`/`checkbox` 支持「静态选项 / 系统字典 / 受控数据源」三选一；业务插件可为动态表单提供**服务端安全解析**的选项数据源（禁止浏览器直连任意外部 URL，杜绝 SSRF）：

```go
// 在任意插件（或主模块注册钩子）的 init() 中：
func init() {
    isc.RegisterFormDataSource(
        &sysin.FormDataSourceMeta{
            Key:         "contract_types",   // 全局唯一 key，表单字段通过 dataSourceKey 引用
            Label:       "合同类型",
            Description: "本租户启用的合同类型选项",
        },
        func(ctx context.Context, tenantId int64, keyword string, params map[string]interface{}) ([]*sysin.FormDataSourceOption, error) {
            // tenantId 由主模块服务端从身份上下文提取，客户端无法伪造
            return []*sysin.FormDataSourceOption{
                {Label: "采购合同", Value: "purchase", Extra: map[string]interface{}{"code": "CG"}},
                {Label: "服务合同", Value: "service", Children: []*sysin.FormDataSourceOption{}},
            }, nil
        },
    )
}
```

- 主模块桥接契约（只追加，不改 `internal/library/`）：`server/internal/model/input/sysin/approval_bridge.go` 的 `FormDataSourceMeta` / `FormDataSourceOption` / `FormDataSourceQueryInp` / `FormDataSourceResolver` 与 `server/internal/service/sys.go` 的 `RegisterFormDataSource` / `ListFormDataSources` / `QueryFormDataSource` / `UnregisterFormDataSource`。
- 解析器签名固定 `resolver(ctx, tenantId, keyword, params)`，实现必须按 `tenantId` 强制租户隔离；审批插件已内置 `tenant_depts`（本租户启用部门树）与 `tenant_members`（本租户在职成员，`keyword` 模糊过滤，单次最多 100 条）。
- 前端通过审批表单接口 `GET /tenant/approval/form/dataSources` 与 `POST /tenant/approval/form/dataSourceQuery` 消费；`FormRenderer` 自带结果缓存与只读态 `value -> label` 翻译。

## 8. 隐式注册

`server/addons/modules/<addonName>.go` 仅一行匿名导入：

```go
package modules

import _ "hotgo/addons/<addonName>"
```

`gen addon` 会自动生成该文件。

## 9. 定时任务与消息队列

主模块放 `internal/crons` / `internal/queues`，插件放 `addons/<name>/crons|queues`，均通过 `init()` 注册。

```go
// 定时任务
var MyTask = &cMyTask{name: "myTask"}   // name 与后台配置一致
func init() { cron.Register(MyTask) }
func (c *cMyTask) Execute(ctx context.Context, parser *cron.Parser) (err error) {
    parser.Logger.Infof(ctx, "任务执行：%v", ...)
    return
}

// 队列消费者：topic 统一定义在 consts/queue.go（或模块 consts）
func init() { queue.RegisterConsumer(MyConsumer) }
func (q *qMyConsumer) GetTopic() string { return consts.QueueMyTopic }
func (q *qMyConsumer) Handle(ctx context.Context, mqMsg queue.MqMsg) (err error) {
    var data MyData
    if err = json.Unmarshal(mqMsg.Body, &data); err != nil { return }
    return
}

// 发送
queue.Push(consts.QueueMyTopic, data)
queue.SendDelayMsg(consts.QueueMyTopic, data, 10) // redis: 秒；rocketmq: 延迟级别
```

## 10. 集成外部 GitHub 仓库：Absorb & Adapt

把外部仓库当作**可执行需求说明书**，由 AI 吸收核心领域模型、算法与交互意图，再按 FireGo 规范重写为原生干净代码；
不机械搬运路由/ORM，不引入冗余依赖、重型适配层或插件 SDK。

1. `inspect --json` 读取模块/迁移/字典基线，确认命名与归属域。
2. `gen addon` 生成骨架 → 在 `api/controller/service/logic/model/router` 分层实现，而不是复制外部工程结构。
3. 持久化表命名 `hg_<domain>_*`，迁移命名 `biz_<domain>_<NNN>_*_{pgsql,mysql}.sql`，见 `firego-db-migration`；
   业务 `biz_*` 自动排在全部底座 `p<N>` 后，禁止占用底座编号。
4. 外部依赖尽量消除；**禁止新增第三方 Go/npm 依赖**（需设计文档与 Goal 授权）。
5. 平台型能力发布前在 `consts.PlatformOnlyModules` 登记。
6. 跨项目同步底座升级：采用**原子 commit + `docs/framework-upgrade/` 变更说明 + AI 定向合入 + 门禁验真**，
   不依赖机械零冲突 merge、独立多仓 SDK 或事件总线。
7. 门禁：统一执行 `bash scripts/verify.sh --fast --json`；交付前执行 `bash scripts/verify.sh --full --json`（底层含 arch-doctor、go build/vet、前端 typecheck/单测/构建、独立验证库全量回归与 git diff --check）。

## 11. 新增插件检查清单

后端：
- [ ] `addons/<name>/main.go`：Module 接口 + `Scope`/`MenuRoot`/`Repo`
- [ ] `addons/<name>/global/`、`addons/modules/<name>.go`
- [ ] `addons/<name>/service/`（独立接口声明）与 `logic/logic.go`
- [ ] `logic/sys/<module>.go`、`model/input/sysin/<module>.go`
- [ ] `api/admin/<module>/<module>.go`、`controller/admin/sys/<module>.go`
- [ ] `router/admin.go`、`router/genrouter/{init.go,<module>.go}` 按 Scope 分流，ARCH-08 无跨面注册
- [ ] `crons/`、`queues/` 执行入口含 `IsModuleEnabled` 守卫（如有）
- [ ] `biz_<domain>_<NNN>_*_{pgsql,mysql}.sql` 中全部 `type IN (1, 2)` 菜单均显式配置贴合语义的 `@vicons/antd` `*Outlined` 图标（不留空、不用 `AppstoreOutlined` 占位、同级不重复，见 `firego-db-migration §3.1`）

前端：
- [ ] `web/src/api/addons/<name>/index.ts`
- [ ] `web/src/views/addons/<name>/model.ts`、`index.vue`、`edit.vue`

## 12. 参考实现

- 参考插件（非运行期模块）：`server/addons/hgexample/`（main/global/router/genrouter/logic/config；已从生产 `addons/modules/` 摘除，仅作代码结构参考与测试夹具）
- 跨插件接入审批中心标准样板：`server/addons/cms/logic/sys/approval_callback.go`、`server/internal/model/input/sysin/approval_bridge.go`、`server/addons/approval/logic/sys/bridge.go`
- 插件路由注册：`server/addons/hgexample/router/admin.go`
- 插件 genrouter：`server/addons/hgexample/router/genrouter/`
- 插件调用主模块服务：`server/addons/hgexample/logic/sys/config.go`
- 生成模板（仅参考，禁止修改）：`server/resource/generate/default/addon/`
