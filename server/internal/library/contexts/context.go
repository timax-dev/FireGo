// Package contexts
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package contexts

import (
	"context"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"hotgo/internal/consts"
	"hotgo/internal/model"
)

// Init 初始化上下文对象指针到上下文对象中，以便后续的请求流程中可以修改
func Init(r *ghttp.Request, customCtx *model.Context) {
	r.SetCtxVar(consts.ContextHTTPKey, customCtx)
}

// Get 获得上下文变量，如果没有设置，那么返回nil
func Get(ctx context.Context) *model.Context {
	value := ctx.Value(consts.ContextHTTPKey)
	if value == nil {
		return nil
	}
	if localCtx, ok := value.(*model.Context); ok {
		return localCtx
	}
	return nil
}

// SetUser 将上下文信息设置到上下文请求中，注意是完整覆盖
func SetUser(ctx context.Context, user *model.Identity) {
	c := Get(ctx)
	if c == nil {
		g.Log().Warning(ctx, "contexts.SetUser, c == nil ")
		return
	}
	c.User = user
}

// SetResponse 设置组件响应 用于访问日志使用
func SetResponse(ctx context.Context, response *model.Response) {
	c := Get(ctx)
	if c == nil {
		g.Log().Warning(ctx, "contexts.SetResponse, c == nil ")
		return
	}
	c.Response = response
}

// SetModule 设置应用模块
func SetModule(ctx context.Context, module string) {
	c := Get(ctx)
	if c == nil {
		g.Log().Warning(ctx, "contexts.SetModule, c == nil ")
		return
	}
	c.Module = module
}

// GetUser 获取用户信息
func GetUser(ctx context.Context) *model.Identity {
	c := Get(ctx)
	if c == nil {
		return nil
	}
	return c.User
}

// GetUserId 获取用户ID
func GetUserId(ctx context.Context) int64 {
	user := GetUser(ctx)
	if user == nil {
		return 0
	}
	return user.Id
}

// GetRoleId 获取用户角色ID
func GetRoleId(ctx context.Context) int64 {
	user := GetUser(ctx)
	if user == nil {
		return 0
	}
	return user.RoleId
}

// GetRoleKey 获取用户角色唯一编码
func GetRoleKey(ctx context.Context) string {
	user := GetUser(ctx)
	if user == nil {
		return ""
	}
	return user.RoleKey
}

// GetDeptType 获取用户部门类型
func GetDeptType(ctx context.Context) string {
	user := GetUser(ctx)
	if user == nil {
		return ""
	}
	return user.DeptType
}

// IsCompanyDept 是否为公司部门
func IsCompanyDept(ctx context.Context) bool {
	return GetDeptType(ctx) == consts.DeptTypeCompany
}

// IsTenantDept 是否为租户部门
func IsTenantDept(ctx context.Context) bool {
	return GetDeptType(ctx) == consts.DeptTypeTenant
}

// IsMerchantDept 是否为商户部门
func IsMerchantDept(ctx context.Context) bool {
	return GetDeptType(ctx) == consts.DeptTypeMerchant
}

// IsUserDept 是否为普通用户部门
func IsUserDept(ctx context.Context) bool {
	return GetDeptType(ctx) == consts.DeptTypeUser
}

// GetTenantId 获取当前租户ID，平台用户返回0
func GetTenantId(ctx context.Context) int64 {
	user := GetUser(ctx)
	if user == nil {
		return consts.PlatformTenantId
	}
	return user.TenantId
}

// GetTenantCode 获取当前租户编码，平台用户返回空
func GetTenantCode(ctx context.Context) string {
	user := GetUser(ctx)
	if user == nil {
		return ""
	}
	return user.TenantCode
}

// IsPlatform 是否为平台身份（租户ID为0）
func IsPlatform(ctx context.Context) bool {
	return GetTenantId(ctx) == consts.PlatformTenantId
}

// SetViewTenant 设置代管目标租户（G-07）。
// 调用方必须已完成「真实平台超管 + 目标租户存在/启用/未到期」校验，
// 本函数只做写入，不做授权判断；无身份上下文时拒绝设置（fail-closed）。
func SetViewTenant(ctx context.Context, tenantId int64) bool {
	user := GetUser(ctx)
	if user == nil {
		return false
	}
	if tenantId < 0 {
		tenantId = 0
	}
	user.ViewTenantId = tenantId
	return true
}

// GetViewTenantId 获取代管目标租户ID，未代管返回0
func GetViewTenantId(ctx context.Context) int64 {
	user := GetUser(ctx)
	if user == nil {
		return 0
	}
	return user.ViewTenantId
}

// IsImpersonating 是否处于「平台超管代管某租户」状态。
// 要求真实身份确为平台（TenantId=0 且部门类型为 company），避免身份未知被误判。
func IsImpersonating(ctx context.Context) bool {
	user := GetUser(ctx)
	if user == nil {
		return false
	}
	return user.TenantId == consts.PlatformTenantId &&
		user.DeptType == consts.DeptTypeCompany &&
		user.ViewTenantId > 0
}

// GetEffectiveTenantId 获取「读视图」的有效租户ID：
// 代管态返回目标租户，否则返回真实租户。仅用于数据读取范围与租户级配置解析，
// 不得用于鉴权或写入归属（那两处一律以真实身份为准）。
func GetEffectiveTenantId(ctx context.Context) int64 {
	if IsImpersonating(ctx) {
		return GetViewTenantId(ctx)
	}
	return GetTenantId(ctx)
}

// WithRealIdentity 返回一个「代管读视图被临时解除」的派生上下文（G-07）。
//
// 用途仅限解析登录者**自身**的身份/权限/统计等「自我数据」：这类数据归属真实身份，
// 若被代管视图过滤，平台超管在代管租户8时会查不到自己（tenant_id=0），
// 导致 /member/info 报「用户不存在」、前端重载后丢失身份而退出代管态。
//
// 严禁用于业务数据查询——那会绕过代管隔离，使代管态看到平台全量数据。
// 采用副本而非原地改写，避免污染同一请求内后续的业务查询。
func WithRealIdentity(ctx context.Context) context.Context {
	c := Get(ctx)
	if c == nil || c.User == nil || c.User.ViewTenantId == 0 {
		return ctx
	}
	userCopy := *c.User
	userCopy.ViewTenantId = 0
	ctxCopy := *c
	ctxCopy.User = &userCopy
	return context.WithValue(ctx, consts.ContextHTTPKey, &ctxCopy)
}

// GetModule 获取应用模块
func GetModule(ctx context.Context) string {
	c := Get(ctx)
	if c == nil {
		return ""
	}
	return c.Module
}

// SetAddonName 设置插件信息
func SetAddonName(ctx context.Context, name string) {
	c := Get(ctx)
	if c == nil {
		g.Log().Warning(ctx, "contexts.SetAddonName, c == nil ")
		return
	}
	Get(ctx).AddonName = name
}

// IsAddonRequest 是否为插件模块请求
func IsAddonRequest(ctx context.Context) bool {
	c := Get(ctx)
	if c == nil {
		return false
	}
	return GetAddonName(ctx) != ""
}

// GetAddonName 获取插件信息
func GetAddonName(ctx context.Context) string {
	c := Get(ctx)
	if c == nil {
		return ""
	}
	return Get(ctx).AddonName
}

// SetData 设置额外数据
func SetData(ctx context.Context, k string, v interface{}) {
	c := Get(ctx)
	if c == nil {
		g.Log().Warning(ctx, "contexts.SetData, c == nil ")
		return
	}
	Get(ctx).Data[k] = v
}

// SetDataMap 设置额外数据
func SetDataMap(ctx context.Context, vs g.Map) {
	c := Get(ctx)
	if c == nil {
		g.Log().Warning(ctx, "contexts.SetData, c == nil ")
		return
	}

	for k, v := range vs {
		Get(ctx).Data[k] = v
	}
}

// GetData 获取额外数据
func GetData(ctx context.Context) g.Map {
	c := Get(ctx)
	if c == nil {
		return nil
	}
	return c.Data
}

// GetAccountId 获取当前全局账号ID（P2，member 模式可能为 0）。
func GetAccountId(ctx context.Context) int64 {
	user := GetUser(ctx)
	if user == nil {
		return 0
	}
	return user.AccountId
}
