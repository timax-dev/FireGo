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

type sSysMtGoods struct{}

func NewSysMtGoods() *sSysMtGoods {
	return &sSysMtGoods{}
}

func init() {
	service.RegisterSysMtGoods(NewSysMtGoods())
}

// Model 多租户商品ORM模型
func (s *sSysMtGoods) Model(ctx context.Context, option ...*handler.Option) *gdb.Model {
	return handler.Model(dao.TestMtGoods.Ctx(ctx), option...)
}

// List 获取多租户商品列表
func (s *sSysMtGoods) List(ctx context.Context, in *sysin.MtGoodsListInp) (list []*sysin.MtGoodsListModel, totalCount int, err error) {
	mod := s.Model(ctx)

	// 字段过滤
	mod = mod.Fields(sysin.MtGoodsListModel{})

	// 查询id
	if in.Id > 0 {
		mod = mod.Where(dao.TestMtGoods.Columns().Id, in.Id)
	}

	// 查询status
	if in.Status > 0 {
		mod = mod.Where(dao.TestMtGoods.Columns().Status, in.Status)
	}

	// 查询created_at
	if len(in.CreatedAt) == 2 {
		mod = mod.WhereBetween(dao.TestMtGoods.Columns().CreatedAt, in.CreatedAt[0], in.CreatedAt[1])
	}

	// 分页
	mod = mod.Page(in.Page, in.PerPage)

	// 排序
	mod = mod.OrderAsc(dao.TestMtGoods.Columns().Sort).OrderDesc(dao.TestMtGoods.Columns().Id)

	// 操作人摘要信息
	mod = mod.Hook(hook.MemberSummary)

	// 查询数据
	if err = mod.ScanAndCount(&list, &totalCount, false); err != nil {
		err = gerror.Wrap(err, "获取多租户商品列表失败，请稍后重试！")
		return
	}
	return
}

// Export 导出多租户商品
func (s *sSysMtGoods) Export(ctx context.Context, in *sysin.MtGoodsListInp) (err error) {
	list, totalCount, err := s.List(ctx, in)
	if err != nil {
		return
	}

	// 字段的排序是依据tags的字段顺序，如果你不想使用默认的排序方式，可以直接定义 tags = []string{"字段名称", "字段名称2", ...}
	tags, err := convert.GetEntityDescTags(sysin.MtGoodsExportModel{})
	if err != nil {
		return
	}

	var (
		fileName  = "导出多租户商品-" + gctx.CtxId(ctx)
		sheetName = fmt.Sprintf("索引条件共%v行,共%v页,当前导出是第%v页,本页共%v行", totalCount, form.CalPageCount(totalCount, in.PerPage), in.Page, len(list))
		exports   []sysin.MtGoodsExportModel
	)

	if err = gconv.Scan(list, &exports); err != nil {
		return
	}

	err = excel.ExportByStructs(ctx, tags, exports, fileName, sheetName)
	return
}

// Edit 修改/新增多租户商品
func (s *sSysMtGoods) Edit(ctx context.Context, in *sysin.MtGoodsEditInp) (err error) {
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) (err error) {

		// 修改
		if in.Id > 0 {
			in.UpdatedBy = contexts.GetUserId(ctx)
			if _, err = s.Model(ctx).
				Fields(sysin.MtGoodsUpdateFields{}).
				WherePri(in.Id).Data(in).Update(); err != nil {
				err = gerror.Wrap(err, "修改多租户商品失败，请稍后重试！")
			}
			return
		}

		// 新增
		in.CreatedBy = contexts.GetUserId(ctx)
		if _, err = s.Model(ctx, &handler.Option{FilterAuth: false}).
			Fields(sysin.MtGoodsInsertFields{}).
			Data(in).OmitEmptyData().Insert(); err != nil {
			err = gerror.Wrap(err, "新增多租户商品失败，请稍后重试！")
		}
		return
	})
}

// Delete 删除多租户商品
func (s *sSysMtGoods) Delete(ctx context.Context, in *sysin.MtGoodsDeleteInp) (err error) {

	if _, err = s.Model(ctx).WherePri(in.Id).Data(g.Map{
		dao.TestMtGoods.Columns().DeletedBy: contexts.GetUserId(ctx),
		dao.TestMtGoods.Columns().DeletedAt: gtime.Now(),
	}).Unscoped().Update(); err != nil {
		err = gerror.Wrap(err, "删除多租户商品失败，请稍后重试！")
		return
	}
	return
}

// MaxSort 获取多租户商品最大排序
func (s *sSysMtGoods) MaxSort(ctx context.Context, in *sysin.MtGoodsMaxSortInp) (res *sysin.MtGoodsMaxSortModel, err error) {
	if err = s.Model(ctx).Fields(dao.TestMtGoods.Columns().Sort).OrderDesc(dao.TestMtGoods.Columns().Sort).Scan(&res); err != nil {
		err = gerror.Wrap(err, "获取多租户商品最大排序，请稍后重试！")
		return
	}

	if res == nil {
		res = new(sysin.MtGoodsMaxSortModel)
	}

	res.Sort = form.DefaultMaxSort(res.Sort)
	return
}

// View 获取多租户商品指定信息
func (s *sSysMtGoods) View(ctx context.Context, in *sysin.MtGoodsViewInp) (res *sysin.MtGoodsViewModel, err error) {
	if err = s.Model(ctx).WherePri(in.Id).Hook(hook.MemberSummary).Scan(&res); err != nil {
		err = gerror.Wrap(err, "获取多租户商品信息，请稍后重试！")
		return
	}
	return
}

// Status 更新多租户商品状态
func (s *sSysMtGoods) Status(ctx context.Context, in *sysin.MtGoodsStatusInp) (err error) {
	if _, err = s.Model(ctx).WherePri(in.Id).Data(g.Map{
		dao.TestMtGoods.Columns().Status:    in.Status,
		dao.TestMtGoods.Columns().UpdatedBy: contexts.GetUserId(ctx),
	}).Update(); err != nil {
		err = gerror.Wrap(err, "更新多租户商品状态失败，请稍后重试！")
		return
	}
	return
}