package sys

import (
	"context"

	"hotgo/api/admin/tenant"
	"hotgo/internal/service"
)

// TenantWorkspace 仅向租户面暴露本租户只读信息，不暴露平台租户管理能力。
var TenantWorkspace = cTenantWorkspace{}

type cTenantWorkspace struct{}

func (c *cTenantWorkspace) Info(ctx context.Context, req *tenant.InfoReq) (res *tenant.InfoRes, err error) {
	data, err := service.SysTenant().Info(ctx)
	if err != nil {
		return
	}
	res = new(tenant.InfoRes)
	res.TenantInfoModel = data
	return
}
