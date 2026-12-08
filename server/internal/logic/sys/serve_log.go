// Package sys
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package sys

import (
	"context"
	"fmt"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/gmode"
	"hotgo/internal/dao"
	"hotgo/internal/global"
	"hotgo/internal/library/hgorm"
	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/form"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
	"hotgo/utility/convert"
	"hotgo/utility/excel"
)

type sSysServeLog struct{}

func NewSysServeLog() *sSysServeLog {
	return &sSysServeLog{}
}

func init() {
	service.RegisterSysServeLog(NewSysServeLog())
}

// Model 服务日志Orm模型
func (s *sSysServeLog) Model(ctx context.Context, option ...*handler.Option) *gdb.Model {
	// P0-03：平台超管需跨租户运维查看（部门/成员/日志/附件/订单等），
	// 默认声明跨租户读取；平台普通成员仍收敛到 tenant_id=0，租户身份不受影响。
	if len(option) == 0 {
		option = append(option, handler.PlatformOpsOption())
	}
	return handler.Model(dao.SysServeLog.Ctx(ctx), option...)
}

// List 获取服务日志列表
func (s *sSysServeLog) List(ctx context.Context, in *sysin.ServeLogListInp) (list []*sysin.ServeLogListModel, totalCount int, err error) {
	// 服务日志 LeftJoin 访问日志（两表均含 tenant_id），默认 FilterTenant 追加未限定 tenant_id 会触发歧义列，
	// 故跳过默认过滤，改用限定的跨租户版本：平台超管可跨租户运维查看（P0-03），
	// 平台普通成员收敛到 tenant_id=0，租户身份仍按本租户过滤。
	mod := s.Model(ctx, &handler.Option{SkipFilterTenant: true}).
		Handler(handler.FilterTenantPlatformCrossWithField(dao.SysServeLog.Table() + "." + dao.SysServeLog.Columns().TenantId))

	// 查询链路ID
	if in.TraceId != "" {
		mod = mod.Where(dao.SysServeLog.Columns().TraceId, in.TraceId)
	}

	// 非生产环境，允许关键词查询日志
	// 生成环境使用需谨慎，日志量大易产生慢日志
	if !gmode.IsProduct() && in.Content != "" {
		like := "%" + in.Content + "%"
		contentCol := dao.SysServeLog.Columns().Content
		stackCol := dao.SysServeLog.Columns().Stack
		mod = mod.Where(fmt.Sprintf("(%s LIKE ? OR %s LIKE ?)", contentCol, stackCol), like, like)
	}

	// 查询日志级别
	if in.LevelFormat != "" {
		mod = mod.WhereLike(dao.SysServeLog.Columns().LevelFormat, in.LevelFormat)
	}

	// 查询触发时间(ns)
	if len(in.TriggerNs) == 2 {
		mod = mod.WhereBetween(dao.SysServeLog.Columns().TriggerNs, in.TriggerNs[0], in.TriggerNs[1])
	}

	// 查询创建时间
	if len(in.CreatedAt) == 2 {
		mod = mod.WhereBetween(dao.SysServeLog.Columns().CreatedAt, in.CreatedAt[0], in.CreatedAt[1])
	}

	// 关联表sysLog
	mod = mod.LeftJoin(hgorm.GenJoinOnRelation(
		dao.SysServeLog.Table(), dao.SysServeLog.Columns().TraceId, // 主表表名,关联条件
		dao.SysLog.Table(), "sysLog", dao.SysLog.Columns().ReqId, // 关联表表名,别名,关联条件
	)...)

	totalCount, err = mod.Clone().Count()
	if err != nil || totalCount == 0 {
		return
	}

	// 关联表select
	fields, err := hgorm.GenJoinSelect(ctx, sysin.ServeLogListModel{}, &dao.SysServeLog, []*hgorm.Join{
		{Dao: &dao.SysLog, Alias: "sysLog"},
	})

	if err != nil {
		return
	}

	err = mod.Fields(fields).Handler(handler.FilterAuth).Page(in.Page, in.PerPage).OrderDesc(dao.SysServeLog.Columns().Id).Scan(&list)
	return
}

// Export 导出服务日志
func (s *sSysServeLog) Export(ctx context.Context, in *sysin.ServeLogListInp) (err error) {
	list, totalCount, err := s.List(ctx, in)
	if err != nil {
		return
	}

	// 字段的排序是依据tags的字段顺序，如果你不想使用默认的排序方式，可以直接定义 tags = []string{"字段名称", "字段名称2", ...}
	tags, err := convert.GetEntityDescTags(sysin.ServeLogExportModel{})
	if err != nil {
		return
	}

	var (
		fileName  = "导出服务日志-" + gctx.CtxId(ctx)
		sheetName = fmt.Sprintf("索引条件共%v行,共%v页,当前导出是第%v页,本页共%v行", totalCount, form.CalPageCount(totalCount, in.PerPage), in.Page, len(list))
		exports   []sysin.ServeLogExportModel
	)

	if err = gconv.Scan(list, &exports); err != nil {
		return err
	}

	err = excel.ExportByStructs(ctx, tags, exports, fileName, sheetName)
	return
}

// Delete 删除服务日志
func (s *sSysServeLog) Delete(ctx context.Context, in *sysin.ServeLogDeleteInp) (err error) {
	n, err := s.Model(ctx).Where(dao.SysServeLog.Columns().Id, in.Id).Delete()
	if err != nil {
		return err
	}
	return hgorm.AssertAffected(n, "服务日志不存在或无权操作")
}

// View 获取服务日志指定信息
func (s *sSysServeLog) View(ctx context.Context, in *sysin.ServeLogViewInp) (res *sysin.ServeLogViewModel, err error) {
	err = s.Model(ctx).Where(dao.SysServeLog.Columns().Id, in.Id).Scan(&res)
	return
}

// RealWrite 真实写入
// 与访问/登录日志一致（P3-6）：归属由 LoggingServeLogHandler 在入队/写库前固化进载荷，
// 此处保持裸直连、不经写入钩子——队列消费者落库时无请求身份，避免归属被介入改写。
// 读取侧（列表/详情/删除）仍统一走 s.Model，按租户隔离。
func (s *sSysServeLog) RealWrite(ctx context.Context, models entity.SysServeLog) (err error) {
	// 写库失败时数据库组件会打日志，防止写回服务日志表
	ctx = global.MarkServeLogWrite(ctx)
	_, err = dao.SysServeLog.Ctx(ctx).FieldsEx(dao.SysServeLog.Columns().Id).Data(models).OmitEmptyData().Insert()
	return
}
