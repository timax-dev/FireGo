// Package middleware
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package middleware

import (
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"

	"hotgo/internal/service"
)

// headerViewTenant 平台超管代管租户的请求头（G-07）
const headerViewTenant = "X-Tenant-Id"

// applyViewTenant 解析并应用平台超管的代管租户。
//
// 取值来源：
//   - 常规请求：`X-Tenant-Id` 请求头；
//   - 导出请求：整页跳转无法携带自定义头，故**仅对 /export 结尾的路径**额外接受
//     `tenantId` 查询参数（与前端 jumpExport 约定一致）。其他路径不接受查询参数，
//     避免业务列表被 URL 参数绕过隔离。
//
// 未携带时不做任何事；携带但校验不通过一律拒绝（fail-closed），
// 不静默忽略——否则前端显示「正在代管 X」而实际返回平台全量数据，比不做更危险。
// 授权与租户可用性校验统一由 service.AdminSite().ApplyViewTenant 完成。
func (s *sMiddleware) applyViewTenant(r *ghttp.Request, path string) error {
	raw := gstr.Trim(r.Header.Get(headerViewTenant))
	if raw == "" && gstr.HasSuffix(path, "/export") {
		raw = gstr.Trim(r.Get("tenantId").String())
	}
	if raw == "" {
		return nil
	}

	if !gstr.IsNumeric(raw) {
		return gerror.Newf("%s 格式无效", headerViewTenant)
	}
	tenantId := gconv.Int64(raw)
	// 0 表示退出代管，等同未携带
	if tenantId == 0 {
		return nil
	}

	return service.AdminSite().ApplyViewTenant(r.Context(), tenantId)
}
