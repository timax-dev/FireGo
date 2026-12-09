// Package sys
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2026 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
// @AutoGenerate Version 3.0.0
package sys

import (
	"context"
	"fmt"
	"hotgo/internal/dao"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/library/hgorm/hook"
	"hotgo/internal/model/input/form"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
	"hotgo/utility/convert"
	"hotgo/utility/excel"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
)

type sSysP8CrudMulti struct{}

func NewSysP8CrudMulti() *sSysP8CrudMulti {
	return &sSysP8CrudMulti{}
}

func init() {
	service.RegisterSysP8CrudMulti(NewSysP8CrudMulti())
}

// Model P8多条件ORM模型
func (s *sSysP8CrudMulti) Model(ctx context.Context, option ...*handler.Option) *gdb.Model {
	return handler.Model(dao.SysGenCurdDemo.Ctx(ctx), option...)
}

// List 获取P8多条件列表
func (s *sSysP8CrudMulti) List(ctx context.Context, in *sysin.P8CrudMultiListInp) (list []*sysin.P8CrudMultiListModel, totalCount int, err error) {
	mod := s.Model(ctx)

	// 字段过滤
	mod = mod.Fields(sysin.P8CrudMultiListModel{})

	// 查询ID
	if in.Id > 0 {
		mod = mod.Where(dao.SysGenCurdDemo.Columns().Id, in.Id)
	}

	// 查询状态
	if in.Status > 0 {
		mod = mod.Where(dao.SysGenCurdDemo.Columns().Status, in.Status)
	}

	// 查询创建时间
	if len(in.CreatedAt) == 2 {
		mod = mod.WhereBetween(dao.SysGenCurdDemo.Columns().CreatedAt, in.CreatedAt[0], in.CreatedAt[1])
	}

	// 分页
	mod = mod.Page(in.Page, in.PerPage)

	// 排序
	mod = mod.OrderAsc(dao.SysGenCurdDemo.Columns().Sort).OrderDesc(dao.SysGenCurdDemo.Columns().Id)

	// 操作人摘要信息
	mod = mod.Hook(hook.MemberSummary)

	// 查询数据
	if err = mod.ScanAndCount(&list, &totalCount, false); err != nil {
		err = gerror.Wrap(err, "获取P8多条件列表失败，请稍后重试！")
		return
	}
	return
}

// Export 导出P8多条件
func (s *sSysP8CrudMulti) Export(ctx context.Context, in *sysin.P8CrudMultiListInp) (err error) {
	list, totalCount, err := s.List(ctx, in)
	if err != nil {
		return
	}

	// 字段的排序是依据tags的字段顺序，如果你不想使用默认的排序方式，可以直接定义 tags = []string{"字段名称", "字段名称2", ...}
	tags, err := convert.GetEntityDescTags(sysin.P8CrudMultiExportModel{})
	if err != nil {
		return
	}

	var (
		fileName  = "导出P8多条件-" + gctx.CtxId(ctx)
		sheetName = fmt.Sprintf("索引条件共%v行,共%v页,当前导出是第%v页,本页共%v行", totalCount, form.CalPageCount(totalCount, in.PerPage), in.Page, len(list))
		exports   []sysin.P8CrudMultiExportModel
	)

	if err = gconv.Scan(list, &exports); err != nil {
		return
	}

	err = excel.ExportByStructs(ctx, tags, exports, fileName, sheetName)
	return
}

// Edit 修改/新增P8多条件
func (s *sSysP8CrudMulti) Edit(ctx context.Context, in *sysin.P8CrudMultiEditInp) (err error) {
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) (err error) {

		// 修改
		if in.Id > 0 {
			in.UpdatedBy = contexts.GetUserId(ctx)
			if _, err = s.Model(ctx).
				Fields(sysin.P8CrudMultiUpdateFields{}).
				WherePri(in.Id).Data(in).Update(); err != nil {
				err = gerror.Wrap(err, "修改P8多条件失败，请稍后重试！")
			}
			return
		}

		// 新增
		in.CreatedBy = contexts.GetUserId(ctx)
		if _, err = s.Model(ctx, &handler.Option{FilterAuth: false}).
			Fields(sysin.P8CrudMultiInsertFields{}).
			Data(in).OmitEmptyData().Insert(); err != nil {
			err = gerror.Wrap(err, "新增P8多条件失败，请稍后重试！")
		}
		return
	})
}

// Delete 删除P8多条件
func (s *sSysP8CrudMulti) Delete(ctx context.Context, in *sysin.P8CrudMultiDeleteInp) (err error) {

	if _, err = s.Model(ctx).WherePri(in.Id).Data(g.Map{
		dao.SysGenCurdDemo.Columns().DeletedBy: contexts.GetUserId(ctx),
		dao.SysGenCurdDemo.Columns().DeletedAt: gtime.Now(),
	}).Unscoped().Update(); err != nil {
		err = gerror.Wrap(err, "删除P8多条件失败，请稍后重试！")
		return
	}
	return
}

// MaxSort 获取P8多条件最大排序
func (s *sSysP8CrudMulti) MaxSort(ctx context.Context, in *sysin.P8CrudMultiMaxSortInp) (res *sysin.P8CrudMultiMaxSortModel, err error) {
	if err = s.Model(ctx).Fields(dao.SysGenCurdDemo.Columns().Sort).OrderDesc(dao.SysGenCurdDemo.Columns().Sort).Scan(&res); err != nil {
		err = gerror.Wrap(err, "获取P8多条件最大排序，请稍后重试！")
		return
	}

	if res == nil {
		res = new(sysin.P8CrudMultiMaxSortModel)
	}

	res.Sort = form.DefaultMaxSort(res.Sort)
	return
}

// View 获取P8多条件指定信息
func (s *sSysP8CrudMulti) View(ctx context.Context, in *sysin.P8CrudMultiViewInp) (res *sysin.P8CrudMultiViewModel, err error) {
	if err = s.Model(ctx).WherePri(in.Id).Hook(hook.MemberSummary).Scan(&res); err != nil {
		err = gerror.Wrap(err, "获取P8多条件信息，请稍后重试！")
		return
	}
	return
}

// Status 更新P8多条件状态
func (s *sSysP8CrudMulti) Status(ctx context.Context, in *sysin.P8CrudMultiStatusInp) (err error) {
	if _, err = s.Model(ctx).WherePri(in.Id).Data(g.Map{
		dao.SysGenCurdDemo.Columns().Status:    in.Status,
		dao.SysGenCurdDemo.Columns().UpdatedBy: contexts.GetUserId(ctx),
	}).Update(); err != nil {
		err = gerror.Wrap(err, "更新P8多条件状态失败，请稍后重试！")
		return
	}
	return
}