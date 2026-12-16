package sys

import (
	"context"

	"hotgo/addons/approval/api/admin/stats"
	"hotgo/addons/approval/service"
)

var Stats = cStats{}

type cStats struct{}

func (c *cStats) Overview(ctx context.Context, req *stats.OverviewReq) (res *stats.OverviewRes, err error) {
	data, err := service.SysStats().Overview(ctx, &req.StatsOverviewInp)
	if err != nil {
		return
	}
	res = new(stats.OverviewRes)
	res.StatsOverviewModel = data
	return
}

func (c *cStats) Export(ctx context.Context, req *stats.ExportReq) (res *stats.ExportRes, err error) {
	data, err := service.SysStats().Export(ctx, &req.StatsOverviewInp)
	if err != nil {
		return
	}
	res = new(stats.ExportRes)
	res.StatsExportModel = data
	return
}
