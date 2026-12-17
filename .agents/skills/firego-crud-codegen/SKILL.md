---
name: firego-crud-codegen
description: FireGo 三域 CRUD 代码生成与分层写法规范（gen crud、api/controller/service/logic/model/router 六件套、字典、数据权限、树表、缓存、日志、错误处理与响应格式）
---

# FireGo CRUD 代码生成与分层写法

> 触发场景：基于数据表生成 CRUD、手写或修改 api/controller/service/logic/model/router、使用字典/缓存/日志/错误包装/数据权限/树表。
> 全局铁律见仓库根 `AGENTS.md`；建表与迁移见 `firego-db-migration`；前端页面见 `firego-frontend-naive`。

**双面开发铁律：平台治理走 `/platform`；全部租户业务研发与 AI 调试一律在 `/tenant`（真实租户 `tenant_id > 0`）下进行，禁止在平台端开发或验证业务。** 旧 `/admin` 仅供 `legacyCompat` 兼容。

## 1. 生成命令（无需网页表单）

```bash
cd server
go run main.go gen crud --table hg_xxx --scope tenant --type curd --dry-run --json
go run main.go gen crud --table hg_xxx --scope tenant --type curd          # 落盘
go run main.go gen crud --table hg_xxx --addon blog --dry-run --json      # 插件模板
go run main.go gen dao        # entity/do/dao/internal/dao（CLI 生成，禁止手写）
go run main.go gen service [--addon blog]
```

- 三域：`tenant`（表含 `tenant_id`）、`account`（表含 `account_id` 且无 `tenant_id`）、`platform`（无归属列）。
- 留空 `--scope` 由表结构自动推断；显式声明与表结构矛盾会 fail-closed。
- `platform`/`account` 域且勾选生成菜单权限时，权限前缀与菜单名必须已登记 `consts.PlatformOnlyModules`，否则拒绝生成。
- 生成结果字段落盘在 `entity`/`do`/`dao`/`internal`/`web/src` 对应路径；生成后统一跑 `bash scripts/verify.sh --fast --json`（交付前 `bash scripts/verify.sh --full --json`）。

## 2. 标准 CRUD 接口清单

| 接口 | method | 说明 |
|------|--------|------|
| `/xxx/list` | GET | 分页列表 |
| `/xxx/view` | GET | 详情 |
| `/xxx/edit` | POST | 新增/编辑（id>0 为编辑） |
| `/xxx/delete` | POST | 删除（支持批量 ids） |
| `/xxx/status` | POST | 启用/禁用 |
| `/xxx/switch` | POST | 开关字段切换 |
| `/xxx/maxSort` | GET | 最大排序值 |
| `/xxx/export` | GET | 导出列表 |

**最小 CRUD 接口集合**：`List`、`Edit`、`Delete`、`View`（列表/新增编辑/删除/详情）；`Status`、`Switch`、`MaxSort`、`Export`、`TreeOption` 依据表字段与 `autoOps` 按需生成，不强制全部实现。

## 3. 分层职责（禁止跨层）

```
api（HTTP契约） → controller（参数透传） → service（接口） → logic（业务实现） → dao（数据访问）
```

- controller 只转调 service，**禁止**直接 dao / 写业务逻辑
- logic 不出现 HTTP 代码；校验放 `Filter()` 或 `g.Validator()`
- `internal/dao/internal/`、`entity/`、`do/` 由 CLI 生成，**禁止手改**

### 3.1 API 层 `api/admin/<module>/<module>.go`

```go
type ListReq struct {
    g.Meta `path:"/xxxModule/list" method:"get" tags:"XXX模块" summary:"获取XXX列表"`
    sysin.XxxListInp
}
type ListRes struct {
    form.PageRes
    List []*sysin.XxxListModel `json:"list" dc:"数据列表"`
}
```

### 3.2 Controller 层 `internal/controller/admin/sys/<module>.go`

```go
var XxxModule = cXxxModule{}
type cXxxModule struct{}

func (c *cXxxModule) List(ctx context.Context, req *xxxmodule.ListReq) (res *xxxmodule.ListRes, err error) {
    list, totalCount, err := service.SysXxxModule().List(ctx, &req.XxxListInp)
    if err != nil { return }
    if list == nil { list = []*sysin.XxxListModel{} }
    res = new(xxxmodule.ListRes)
    res.List = list
    res.PageRes.Pack(req, totalCount)
    return
}
```

### 3.3 Service 层 `internal/service/sys.go`

在**同一文件追加** `ISysXxxModule` 接口、`SysXxxModule()` 获取函数与 `RegisterSysXxxModule()`；**禁止**在主模块 service 目录新建文件。

### 3.4 Logic 层 `internal/logic/sys/<module>.go`

```go
type sSysXxxModule struct{}
func init() { service.RegisterSysXxxModule(NewSysXxxModule()) }

func (s *sSysXxxModule) Model(ctx context.Context, option ...*handler.Option) *gdb.Model {
    return handler.Model(dao.XxxTable.Ctx(ctx), option...)
}
```

- 列名必须用 `dao.XxxTable.Columns().FieldName`，**禁止硬编码字段名**
- `Edit` 以 `in.Id > 0` 区分更新/新增；更新用 `XxxUpdateFields`，新增用 `XxxInsertFields`
- 不重复 `Filter()` 已完成的校验

### 3.5 Model 层 `internal/model/input/sysin/<module>.go`

| 类型 | 用途 |
|------|------|
| `XxxUpdateFields` | 更新字段白名单 |
| `XxxInsertFields` | 新增字段白名单 |
| `XxxEditInp` | 嵌入 `entity.XxxTable`，含 `Filter()` |
| `XxxListInp` | 列表入参，嵌入 `form.PageReq` |
| `XxxListModel` | 列表返回 |
| `XxxViewInp` / `XxxViewModel` | 详情 |
| `XxxDeleteInp` | 删除入参（实际生成形态为 `Id interface{} \`json:"id" v:"required#ID不能为空"\``，兼容单删 `id` 与批量 `id[]`） |
| `XxxStatusInp` / `XxxMaxSortInp` | 其他操作 |

### 3.6 路由 `internal/router/genrouter/<module>.go`

```go
func init() {
    LoginRequiredRouter = append(LoginRequiredRouter, sys.XxxModule)
}
```

新建文件即可由 `genrouter/init.go` 的 `init()` 链自动加载。旧 `LoginRequiredRouter` 保持 legacy 兼容；`RegisterTenant` 自动纳入全部非平台白名单业务（按注册表类型去重排除平台控制器），`RegisterPlatform` 仅挂 `PlatformAuth` 绑定 `PlatformLoginRequiredRouter`（不再挂 `Develop` 开发白名单，生产非白名单 IP 不误拦）。禁止把通用 `LoginRequiredRouter` 绑入 Platform（`ARCH-08`），禁止用平台账号验证租户 CRUD。

**双面分流（DP2-02）**：`gen crud` 生成的路由文件按表归属域自动分流——主模块 `platform` 域（`!IsAddon`）追加到 `PlatformLoginRequiredRouter`（进 `/platform`）；主模块 `tenant`/`account` 域与全部插件追加到 `LoginRequiredRouter`（插件经各自 `RegisterPlane` 按 `Skeleton.Scope` 分流）。插件内生成 CRUD 时，生成器按插件 `Scope` 与表 `DataScope` 做同面校验（`validateAddonDataScope`，跨面 fail-closed 拒绝）。

## 4. 字典与枚举（后端统一维护）

### 4.1 定义与注册（`internal/consts/<module>.go`）

```go
const (
    XxxStatusEnabled = 1
    XxxStatusDisable = 2
)

var XxxStatusOptions = []*model.Option{
    dict.GenSuccessOption(XxxStatusEnabled, "启用"),
    dict.GenWarningOption(XxxStatusDisable, "禁用"),
}

func init() { dict.RegisterEnums("XxxStatusOptions", "XXX状态选项", XxxStatusOptions) }
```

样式函数：`GenSuccess`（正常/启用）、`GenWarning`（待处理/禁用）、`GenError`（失败/封禁）、`GenInfo`（中性）、`GenPrimary`（强调）、`GenDefault`（默认）、`GenHash`（动态数量）。

### 4.2 Logic 中使用

```go
label := dict.GetOptionLabel(consts.XxxStatusOptions, in.Status)
if !dict.HasOptionKey(consts.XxxStatusOptions, in.Status) {
    return gerror.New("状态值不合法")
}
```

### 4.3 前端使用

- 加载：`dict.loadOptions(['XxxStatusOptions', 'sys_normal_disable'])`
- 渲染：`dict.getLabel('XxxStatusOptions', row.status)`
- 下拉：`options: dict.getOption('XxxStatusOptions')`（或 `computed(() => dict.getOptionUnRef('XxxStatusOptions'))`）
- **禁止**前端硬编码枚举值文本

## 5. 数据权限与多租户

```go
// 数据权限过滤（表需含 created_by / member_id）
dao.XxxTable.Ctx(ctx).Handler(handler.FilterAuth).Scan(&res)
dao.XxxTable.Ctx(ctx).Handler(handler.FilterAuthWithField("custom_field")).Scan(&res)

// 多租户过滤：Model() 开启
func (s *sSysXxx) Model(ctx context.Context, option ...*handler.Option) *gdb.Model {
    if len(option) == 0 {
        option = append(option, &handler.Option{FilterTenant: true})
    }
    return handler.Model(dao.XxxTable.Ctx(ctx), option...)
}

// 多租户增改自动维护归属列
dao.XxxTable.Ctx(ctx).Fields(sysin.XxxInsertFields{}).Hook(hook.SaveTenant).Data(in).Insert()
s.Model(ctx).Fields(sysin.XxxUpdateFields{}).WherePri(in.Id).Data(in).Hook(hook.SaveTenant).Update()
```

业务表禁止裸 `g.DB()` 读写绕过租户过滤；平台专属操作先 `hgorm.RequirePlatformIdentity(ctx, "<动作>")`。

## 6. 树表特殊约定

- 表必须含 `pid`、`level`、`tree`；三者由系统自动维护，**禁止在编辑表单手动设置**
- 前端使用树形表格（`BasicTable` 的 `childrenKey` / `treeData` 模式）
- 参考：`server/internal/logic/sys/normal_tree_demo.go`、`server/internal/logic/sys/option_tree_demo.go`、`web/src/views/normalTreeDemo/`、`web/src/views/optionTreeDemo/`

## 7. 缓存

统一 `cache.Instance()`，**禁止直接 `g.Redis().Do()`**（适配器由配置决定）。

```go
err := cache.Instance().Set(ctx, "user:info:1", userInfo, 30*time.Minute)
val, err := cache.Instance().Get(ctx, "user:info:1")
_, err = cache.Instance().Remove(ctx, "user:info:1")
val, err := cache.Instance().GetOrSet(ctx, "user:info:1", func(ctx context.Context) (interface{}, error) {
    return dao.AdminMember.Ctx(ctx).Where(...).One()
}, 30*time.Minute)
```

- Key 格式 `模块:实体:唯一标识`；插件加插件名前缀 `hgexample:order:1`
- Key 统一定义在 `internal/consts/cache.go` 或模块 consts，**禁止散落硬编码**
- 更新/删除后主动清缓存；配置/状态 5～30 分钟，字典/枚举可更长；空结果写短缓存（1 分钟）防穿透

## 8. 日志

| 级别 | 方法 | 场景 |
|------|------|------|
| Info | `g.Log().Info/Infof` | 正常流程关键节点（登录、订单、支付回调） |
| Warning | `g.Log().Warning/Warningf` | 有错误但不影响主流程（重试、降级、外部异常） |
| Panic | `g.Log().Panic/Panicf` | 必须立即终止（核心配置缺失、依赖不可用） |

- 必须传 `ctx`；关键日志带业务字段 `g.Map{"uid":..., "orderId":...}`
- **禁止** `fmt.Println` 替代日志；禁止 logic/controller 裸打印调试信息

## 9. 错误处理与响应格式

```go
return gerror.New("用户名已存在")                       // 业务校验
return gerror.Wrap(err, "创建用户失败")                 // 包装底层错误
return gerror.Newf("订单 %d 状态不合法，当前：%d", id, status)
```

- logic：底层错误 `Wrap` 附上下文；业务校验 `New`
- controller：直接 `return` 透传，**不再包装、不打印日志**
- 统一响应由框架中间件生成：`{code, message, timestamp, traceID, data}`，成功 `0`、失败 `-1`
- **禁止**在 controller 手动 `Write`/`WriteJSON`

## 10. 新增 CRUD 检查清单

后端（建议从下往上）：
- [ ] `internal/consts/<module>.go` 常量/选项/字典注册
- [ ] CLI 生成 `entity`/`do`/`dao/internal`/`dao`（禁止手写）
- [ ] `internal/model/input/sysin/<module>.go`
- [ ] `internal/service/sys.go` 追加接口与注册函数
- [ ] `internal/logic/sys/<module>.go`
- [ ] `internal/controller/admin/sys/<module>.go`
- [ ] `api/admin/<module>/<module>.go`
- [ ] `internal/router/genrouter/<module>.go`

前端：见 `firego-frontend-naive` 检查清单。

## 11. 参考实现

| 文件 | 说明 |
|------|------|
| `server/internal/consts/status.go` | 字典常量与注册 |
| `server/api/admin/curddemo/curddemo.go` | API 契约 |
| `server/internal/controller/admin/sys/curd_demo.go` | 薄控制器 |
| `server/internal/logic/sys/curd_demo.go` | Logic（关联查询/导出/字段过滤） |
| `server/internal/model/input/sysin/curd_demo.go` | 入参/出参模型 |
| `server/internal/router/genrouter/curd_demo.go` | 路由注册 |
| `server/resource/generate/default/curd/` | 生成模板（只读参考，禁止修改） |

> 验收门禁统一：`bash scripts/verify.sh --fast --json`（含 arch-doctor / go build / go vet / web build / frontend-typecheck / frontend-unit-test）；交付前 `bash scripts/verify.sh --full --json`。

## 12. 工具库使用规范

**后端 `server/utility/` 优先使用已有工具，禁止重复造轮子：**

| 包 | 用途 |
|----|------|
| `utility/convert` | 数据类型转换 |
| `utility/encrypt` | 加密/解密 |
| `utility/excel` | 电子表格导出/导入（导出接口统一用此包） |
| `utility/validate` | 数据验证 |
| `utility/tree` | 树形结构处理 |
| `utility/simple` | 简捷函数集合 |
| `utility/format` | 数据格式化 |
| `utility/aikit` | AI 原生自省/体检/生成（只读聚合，勿在业务里复制其逻辑） |

**前端 `web/src/utils/` 优先使用已有工具（详见 `firego-frontend-naive`）：**
`http.request`、`defRangeShortcuts`、`renderImage/renderFile/renderPopoverMemberSumma`、
`useDictStore`、`usePermission`。
