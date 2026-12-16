package sys

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"

	"hotgo/addons/approval/engine"
	"hotgo/addons/approval/model/input/sysin"
	"hotgo/addons/approval/service"
)

type sSysStats struct{}

func NewSysStats() *sSysStats { return &sSysStats{} }

func init() {
	service.RegisterSysStats(NewSysStats())
}

func resolveStatsRange(in *sysin.StatsOverviewInp) (start, end *time.Time, startStr, endStr string, rng string, err error) {
	now := time.Now()
	loc := now.Location()
	dayStart := func(t time.Time) time.Time {
		return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
	}
	rng = "month"
	if in != nil && strings.TrimSpace(in.Range) != "" {
		rng = strings.ToLower(strings.TrimSpace(in.Range))
	}
	var s, e time.Time
	switch rng {
	case "today":
		s = dayStart(now)
		e = now
	case "week":
		wd := int(now.Weekday())
		if wd == 0 {
			wd = 7
		}
		s = dayStart(now).AddDate(0, 0, -(wd - 1))
		e = now
	case "month":
		s = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc)
		e = now
	case "quarter":
		qm := (int(now.Month())-1)/3*3 + 1
		s = time.Date(now.Year(), time.Month(qm), 1, 0, 0, 0, 0, loc)
		e = now
	case "year":
		s = time.Date(now.Year(), 1, 1, 0, 0, 0, 0, loc)
		e = now
	case "custom":
		if in == nil || strings.TrimSpace(in.StartDate) == "" || strings.TrimSpace(in.EndDate) == "" {
			return nil, nil, "", "", rng, gerror.New("自定义时间范围必须提供开始日期与结束日期")
		}
		ps, perr := time.ParseInLocation("2006-01-02", strings.TrimSpace(in.StartDate), loc)
		if perr != nil {
			return nil, nil, "", "", rng, gerror.New("开始日期格式应为 yyyy-MM-dd")
		}
		pe, perr2 := time.ParseInLocation("2006-01-02", strings.TrimSpace(in.EndDate), loc)
		if perr2 != nil {
			return nil, nil, "", "", rng, gerror.New("结束日期格式应为 yyyy-MM-dd")
		}
		s = ps
		e = pe.Add(24*time.Hour - time.Nanosecond)
	default:
		rng = "month"
		s = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc)
		e = now
	}
	if e.Before(s) {
		return nil, nil, "", "", rng, gerror.New("结束日期不能早于开始日期")
	}
	startStr = s.Format("2006-01-02")
	endStr = e.Format("2006-01-02")
	return &s, &e, startStr, endStr, rng, nil
}

func mapListToInterface(v interface{}) []map[string]interface{} {
	out := make([]map[string]interface{}, 0)
	if v == nil {
		return out
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return out
	}
	var list []map[string]interface{}
	if err := json.Unmarshal(raw, &list); err != nil {
		// 可能是 []interface{} 含 map
		for _, item := range gconv.SliceAny(v) {
			out = append(out, gconv.Map(item))
		}
		return out
	}
	for _, m := range list {
		out = append(out, map[string]interface{}(m))
	}
	return out
}

func (s *sSysStats) buildOverview(ctx context.Context, in *sysin.StatsOverviewInp) (*sysin.StatsOverviewModel, error) {
	start, end, startStr, endStr, rng, err := resolveStatsRange(in)
	if err != nil {
		return nil, err
	}
	e, eerr := engine.EnsureEngine(ctx)
	if eerr != nil {
		return nil, eerr
	}
	actor := actorFromCtx(ctx, false)
	stats, serr := e.WF.GetTaskService().GetApprovalStatisticsDetail(ctx, actor, start, end)
	if serr != nil {
		return nil, gerror.Wrap(serr, "获取审批统计失败")
	}
	res := &sysin.StatsOverviewModel{
		Range: rng, StartDate: startStr, EndDate: endStr,
		TodoCount:          g.NewVar(stats["todoCount"]).Int64(),
		DoneCount:          g.NewVar(stats["doneCount"]).Int64(),
		CcCount:            g.NewVar(stats["ccCount"]).Int64(),
		MyApplicationCount: g.NewVar(stats["myApplicationCount"]).Int64(),
		TotalCount:         g.NewVar(stats["totalCount"]).Int64(),
		ApplicationInRange: g.NewVar(stats["applicationInRange"]).Int64(),
		FilteredCount:      g.NewVar(stats["filteredCount"]).Int64(),
		TodayCompleted:     g.NewVar(stats["todayCompleted"]).Int64(),
		WeekCompleted:      g.NewVar(stats["weekCompleted"]).Int64(),
		MonthCompleted:     g.NewVar(stats["monthCompleted"]).Int64(),
		AvgDuration:        g.NewVar(stats["avgDuration"]).Int64(),
		MinDuration:        g.NewVar(stats["minDuration"]).Int64(),
		MaxDuration:        g.NewVar(stats["maxDuration"]).Int64(),
		OvertimeCount:      g.NewVar(stats["overtimeCount"]).Int64(),
		OvertimeRate:       g.NewVar(stats["overtimeRate"]).Float64(),
		RejectedCount:      g.NewVar(stats["rejectedCount"]).Int64(),
		RejectionRate:      g.NewVar(stats["rejectionRate"]).Float64(),
		TrendData:          mapListToInterface(stats["trendData"]),
		TypeDistribution:   mapListToInterface(stats["typeDistribution"]),
	}
	sort.SliceStable(res.TrendData, func(i, j int) bool {
		return fmt.Sprintf("%v", res.TrendData[i]["date"]) < fmt.Sprintf("%v", res.TrendData[j]["date"])
	})
	return res, nil
}

func (s *sSysStats) Overview(ctx context.Context, in *sysin.StatsOverviewInp) (res *sysin.StatsOverviewModel, err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	if _, _, err = requireTenantIdentity(ctx); err != nil {
		return
	}
	return s.buildOverview(ctx, in)
}

func (s *sSysStats) Export(ctx context.Context, in *sysin.StatsOverviewInp) (res *sysin.StatsExportModel, err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	if _, _, err = requireTenantIdentity(ctx); err != nil {
		return
	}
	overview, oerr := s.buildOverview(ctx, in)
	if oerr != nil {
		return nil, oerr
	}
	var b strings.Builder
	b.WriteString("\ufeff")
	w := csv.NewWriter(&b)
	_ = w.Write([]string{"指标", "值"})
	_ = w.Write([]string{"统计范围", overview.Range})
	_ = w.Write([]string{"开始日期", overview.StartDate})
	_ = w.Write([]string{"结束日期", overview.EndDate})
	rows := [][2]string{
		{"待办数量", fmt.Sprintf("%d", overview.TodoCount)},
		{"已办数量", fmt.Sprintf("%d", overview.DoneCount)},
		{"抄送数量", fmt.Sprintf("%d", overview.CcCount)},
		{"我发起的申请", fmt.Sprintf("%d", overview.MyApplicationCount)},
		{"总数量", fmt.Sprintf("%d", overview.TotalCount)},
		{"区间申请数", fmt.Sprintf("%d", overview.ApplicationInRange)},
		{"区间已办数", fmt.Sprintf("%d", overview.FilteredCount)},
		{"今日完成", fmt.Sprintf("%d", overview.TodayCompleted)},
		{"本周完成", fmt.Sprintf("%d", overview.WeekCompleted)},
		{"本月完成", fmt.Sprintf("%d", overview.MonthCompleted)},
		{"平均耗时(ms)", fmt.Sprintf("%d", overview.AvgDuration)},
		{"最快耗时(ms)", fmt.Sprintf("%d", overview.MinDuration)},
		{"最慢耗时(ms)", fmt.Sprintf("%d", overview.MaxDuration)},
		{"超时数", fmt.Sprintf("%d", overview.OvertimeCount)},
		{"超时率(%)", fmt.Sprintf("%.2f", overview.OvertimeRate)},
		{"驳回数", fmt.Sprintf("%d", overview.RejectedCount)},
		{"驳回率(%)", fmt.Sprintf("%.2f", overview.RejectionRate)},
	}
	for _, r := range rows {
		_ = w.Write([]string{r[0], r[1]})
	}
	_ = w.Write([]string{"", ""})
	_ = w.Write([]string{"趋势日期", "完成数量"})
	for _, item := range overview.TrendData {
		_ = w.Write([]string{fmt.Sprintf("%v", item["date"]), fmt.Sprintf("%v", item["count"])})
	}
	_ = w.Write([]string{"", ""})
	_ = w.Write([]string{"流程分类", "完成数量"})
	for _, item := range overview.TypeDistribution {
		_ = w.Write([]string{fmt.Sprintf("%v", item["type"]), fmt.Sprintf("%v", item["count"])})
	}
	w.Flush()
	return &sysin.StatsExportModel{
		Filename: fmt.Sprintf("approval_stats_%s_%s_%s.csv", overview.Range, overview.StartDate, overview.EndDate),
		Content:  b.String(),
		Encoding: "utf-8-bom",
	}, nil
}
