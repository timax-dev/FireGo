package router

import (
	"context"

	"github.com/gogf/gf/v2/net/ghttp"

	"hotgo/internal/consts"
	"hotgo/internal/controller/admin/admin"
	"hotgo/internal/controller/admin/common"
	"hotgo/internal/controller/admin/pay"
	"hotgo/internal/controller/admin/sys"
	"hotgo/internal/router/genrouter"
	"hotgo/internal/service"
	"hotgo/utility/simple"
)

// Platform 平台控制面：仅注册治理、运维和平台自身组织基础服务。
func Platform(ctx context.Context, group *ghttp.RouterGroup) {
	group.Group(simple.RouterPrefix(ctx, consts.AppPlatform), func(group *ghttp.RouterGroup) {
		group.Bind(common.Site)
		group.Middleware(service.Middleware().PlatformAuth)
		group.Bind(
			common.SiteAuth, // 当前账号的租户成员关系与切换（平台自身基础服务）
			common.Console,
			common.Ems,
			common.Sms,
			common.Upload,
			common.Wechat,
			sys.Config,
			sys.DictType,
			sys.DictData,
			sys.Attachment,
			sys.Provinces,
			sys.Cron,
			sys.CronGroup,
			sys.Blacklist,
			sys.Tenant,
			sys.Log,
			sys.LoginLog,
			sys.ServeLog,
			sys.SmsLog,
			sys.ServeLicense,
			admin.Member,
			admin.Monitor,
			admin.Role,
			admin.Dept,
			admin.Menu,
			admin.Notice,
			admin.Post,
		)
		group.Middleware(service.Middleware().Develop)
		group.Bind(sys.GenCodes, sys.Addons)
	})
	genrouter.RegisterPlatform(ctx, group)
}

// Tenant 租户业务面：保留租户自身只读信息，不注册任何平台治理控制器。
func Tenant(ctx context.Context, group *ghttp.RouterGroup) {
	group.Group(simple.RouterPrefix(ctx, consts.AppTenant), func(group *ghttp.RouterGroup) {
		group.Bind(common.Site)
		group.Middleware(service.Middleware().TenantAuth)
		group.Bind(
			common.SiteAuth,
			common.Console,
			common.Ems,
			common.Sms,
			common.Upload,
			common.Wechat,
			sys.Config,
			sys.DictType,
			sys.DictData,
			sys.Attachment,
			sys.Provinces,
			sys.TenantWorkspace,
			sys.Log,
			sys.LoginLog,
			admin.Member,
			admin.Role,
			admin.Dept,
			admin.Notice,
			admin.Post,
			admin.Order,
			admin.CreditsLog,
			admin.Cash,
			pay.Refund,
		)
	})
	genrouter.RegisterTenant(ctx, group)
}
