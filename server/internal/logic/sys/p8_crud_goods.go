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

type sSysP8CrudGoods struct{}

func NewSysP8CrudGoods() *sSysP8CrudGoods {
	return &sSysP8CrudGoods{}
}

func init() {
	service.RegisterSysP8CrudGoods(NewSysP8CrudGoods())
}

// Model P8商品ORM模型
func (s *sSysP8CrudGoods) Model(ctx context.Context, option ...*handler.Option) *gdb.Model {
	return handler.Model(dao.TestCrudGoods.Ctx(ctx), option...)
}

// List 获取P8商品列表
func (s *sSysP8CrudGoods) List(ctx context.Context, in *sysin.P8CrudGoodsListInp) (list []*sysin.P8CrudGoodsListModel, totalCount int, err error) {
	mod := s.Model(ctx)

	// 字段过滤
	mod = mod.Fields(sysin.P8CrudGoodsListModel{})

	// 查询ID
	if in.Id > 0 {
		mod = mod.Where(dao.TestCrudGoods.Columns().Id, in.Id)
	}

	// 查询状态
	if in.Status > 0 {
		mod = mod.Where(dao.TestCrudGoods.Columns().Status, in.Status)
	}

	// 查询创建时间
	if len(in.CreatedAt) == 2 {
		mod = mod.WhereBetween(dao.TestCrudGoods.Columns().CreatedAt, in.CreatedAt[0], in.CreatedAt[1])
	}

	// 分页
	mod = mod.Page(in.Page, in.PerPage)

	// 排序
	mod = mod.OrderAsc(dao.TestCrudGoods.Columns().Sort).OrderDesc(dao.TestCrudGoods.Columns().Id)

	// 操作人摘要信息
	mod = mod.Hook(hook.MemberSummary)

	// 查询数据
	if err = mod.ScanAndCount(&list, &totalCount, false); err != nil {
		err = gerror.Wrap(err, "获取P8商品列表失败，请稍后重试！")
		return
	}
	return
}

// Export 导出P8商品
func (s *sSysP8CrudGoods) Export(ctx context.Context, in *sysin.P8CrudGoodsListInp) (err error) {
	list, totalCount, err := s.List(ctx, in)
	if err != nil {
		return
	}

	// 字段的排序是依据tags的字段顺序，如果你不想使用默认的排序方式，可以直接定义 tags = []string{"字段名称", "字段名称2", ...}
	tags, err := convert.GetEntityDescTags(sysin.P8CrudGoodsExportModel{})
	if err != nil {
		return
	}

	var (
		fileName  = "导出P8商品-" + gctx.CtxId(ctx)
		sheetName = fmt.Sprintf("索引条件共%v行,共%v页,当前导出是第%v页,本页共%v行", totalCount, form.CalPageCount(totalCount, in.PerPage), in.Page, len(list))
		exports   []sysin.P8CrudGoodsExportModel
	)

	if err = gconv.Scan(list, &exports); err != nil {
		return
	}

	err = excel.ExportByStructs(ctx, tags, exports, fileName, sheetName)
	return
}

// Edit 修改/新增P8商品
func (s *sSysP8CrudGoods) Edit(ctx context.Context, in *sysin.P8CrudGoodsEditInp) (err error) {
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) (err error) {

		// 修改
		if in.Id > 0 {
			in.UpdatedBy = contexts.GetUserId(ctx)
			if _, err = s.Model(ctx).
				Fields(sysin.P8CrudGoodsUpdateFields{}).
				WherePri(in.Id).Data(in).Update(); err != nil {
				err = gerror.Wrap(err, "修改P8商品失败，请稍后重试！")
			}
			return
		}

		// 新增
		in.CreatedBy = contexts.GetUserId(ctx)
		if _, err = s.Model(ctx, &handler.Option{FilterAuth: false}).
			Fields(sysin.P8CrudGoodsInsertFields{}).
			Data(in).OmitEmptyData().Insert(); err != nil {
			err = gerror.Wrap(err, "新增P8商品失败，请稍后重试！")
		}
		return
	})
}

// Delete 删除P8商品
func (s *sSysP8CrudGoods) Delete(ctx context.Context, in *sysin.P8CrudGoodsDeleteInp) (err error) {

	if _, err = s.Model(ctx).WherePri(in.Id).Data(g.Map{
		dao.TestCrudGoods.Columns().DeletedBy: contexts.GetUserId(ctx),
		dao.TestCrudGoods.Columns().DeletedAt: gtime.Now(),
	}).Unscoped().Update(); err != nil {
		err = gerror.Wrap(err, "删除P8商品失败，请稍后重试！")
		return
	}
	return
}

// MaxSort 获取P8商品最大排序
func (s *sSysP8CrudGoods) MaxSort(ctx context.Context, in *sysin.P8CrudGoodsMaxSortInp) (res *sysin.P8CrudGoodsMaxSortModel, err error) {
	if err = s.Model(ctx).Fields(dao.TestCrudGoods.Columns().Sort).OrderDesc(dao.TestCrudGoods.Columns().Sort).Scan(&res); err != nil {
		err = gerror.Wrap(err, "获取P8商品最大排序，请稍后重试！")
		return
	}

	if res == nil {
		res = new(sysin.P8CrudGoodsMaxSortModel)
	}

	res.Sort = form.DefaultMaxSort(res.Sort)
	return
}

// View 获取P8商品指定信息
func (s *sSysP8CrudGoods) View(ctx context.Context, in *sysin.P8CrudGoodsViewInp) (res *sysin.P8CrudGoodsViewModel, err error) {
	if err = s.Model(ctx).WherePri(in.Id).Hook(hook.MemberSummary).Scan(&res); err != nil {
		err = gerror.Wrap(err, "获取P8商品信息，请稍后重试！")
		return
	}
	return
}

// Status 更新P8商品状态
func (s *sSysP8CrudGoods) Status(ctx context.Context, in *sysin.P8CrudGoodsStatusInp) (err error) {
	if _, err = s.Model(ctx).WherePri(in.Id).Data(g.Map{
		dao.TestCrudGoods.Columns().Status:    in.Status,
		dao.TestCrudGoods.Columns().UpdatedBy: contexts.GetUserId(ctx),
	}).Update(); err != nil {
		err = gerror.Wrap(err, "更新P8商品状态失败，请稍后重试！")
		return
	}
	return
}