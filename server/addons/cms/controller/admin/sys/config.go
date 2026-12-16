package sys

import (
	"context"

	"hotgo/addons/cms/api/admin/config"
	"hotgo/addons/cms/service"
)

var Config = cConfig{}

type cConfig struct{}

func (c *cConfig) Get(ctx context.Context, req *config.GetReq) (res *config.GetRes, err error) {
	data, err := service.SysConfig().Get(ctx, &req.ConfigGetInp)
	if err != nil {
		return
	}
	res = new(config.GetRes)
	res.ConfigGetModel = data
	return
}

func (c *cConfig) Update(ctx context.Context, req *config.UpdateReq) (res *config.UpdateRes, err error) {
	err = service.SysConfig().Update(ctx, &req.ConfigUpdateInp)
	return
}

func (c *cConfig) Meta(ctx context.Context, req *config.MetaReq) (res *config.MetaRes, err error) {
	data, err := service.SysConfig().Meta(ctx)
	if err != nil {
		return
	}
	res = new(config.MetaRes)
	res.ConfigMetaModel = data
	return
}
