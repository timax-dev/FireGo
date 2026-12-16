package stats

import (
	"github.com/gogf/gf/v2/frame/g"

	"hotgo/addons/approval/model/input/sysin"
)

type OverviewReq struct {
	g.Meta `path:"/stats/overview" method:"get" tags:"审批统计" summary:"审批统计概览"`
	sysin.StatsOverviewInp
}
type OverviewRes struct {
	*sysin.StatsOverviewModel
}

type ExportReq struct {
	g.Meta `path:"/stats/export" method:"get" tags:"审批统计" summary:"导出审批统计 CSV 报告"`
	sysin.StatsOverviewInp
}
type ExportRes struct {
	*sysin.StatsExportModel
}
