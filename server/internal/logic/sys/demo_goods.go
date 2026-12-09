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

type sSysDemoGoods struct{}

func NewSysDemoGoods() *sSysDemoGoods {
	return &sSysDemoGoods{}
}

func init() {
	service.RegisterSysDemoGoods(NewSysDemoGoods())
}

// Model 测试商品ORM模型
func (s *sSysDemoGoods) Model(ctx context.Context, option ...*handler.Option) *gdb.Model {
	return handler.Model(dao.TestCrudGoods.Ctx(ctx), option...)
}

// List 获取测试商品列表
func (s *sSysDemoGoods) List(ctx context.Context, in *sysin.DemoGoodsListInp) (list []*sysin.DemoGoodsListModel, totalCount int, err error) {
	mod := s.Model(ctx)

	// 字段过滤
	mod = mod.Fields(sysin.DemoGoodsListModel{})

	// 查询商品名
	if in.Name != "" {
		mod = mod.WhereLike(dao.TestCrudGoods.Columns().Name, in.Name)
	}

	// 查询备注
	if in.Remark != "" {
		mod = mod.WhereLike(dao.TestCrudGoods.Columns().Remark, in.Remark)
	}

	// 查询排序
	if in.Sort > 0 {
		mod = mod.Where(dao.TestCrudGoods.Columns().Sort, in.Sort)
	}

	// 查询状态
	if in.Status > 0 {
		mod = mod.Where(dao.TestCrudGoods.Columns().Status, in.Status)
	}

	// 查询创建者
	if in.CreatedBy != "" {
		ids, err := service.AdminMember().GetIdsByKeyword(ctx, in.CreatedBy)
		if err != nil {
			return nil, 0, err
		}
		mod = mod.WhereIn(dao.TestCrudGoods.Columns().CreatedBy, ids)
	}

	// 查询更新者
	if in.UpdatedBy != "" {
		ids, err := service.AdminMember().GetIdsByKeyword(ctx, in.UpdatedBy)
		if err != nil {
			return nil, 0, err
		}
		mod = mod.WhereIn(dao.TestCrudGoods.Columns().UpdatedBy, ids)
	}

	// 查询删除者
	if in.DeletedBy != "" {
		ids, err := service.AdminMember().GetIdsByKeyword(ctx, in.DeletedBy)
		if err != nil {
			return nil, 0, err
		}
		mod = mod.WhereIn(dao.TestCrudGoods.Columns().DeletedBy, ids)
	}

	// 查询创建时间
	if len(in.CreatedAt) == 2 {
		mod = mod.WhereBetween(dao.TestCrudGoods.Columns().CreatedAt, in.CreatedAt[0], in.CreatedAt[1])
	}

	// 查询更新时间
	if in.UpdatedAt != nil {
		mod = mod.Where(dao.TestCrudGoods.Columns().UpdatedAt, in.UpdatedAt)
	}

	// 分页
	mod = mod.Page(in.Page, in.PerPage)

	// 排序
	mod = mod.OrderAsc(dao.TestCrudGoods.Columns().Sort).OrderDesc(dao.TestCrudGoods.Columns().Id)

	// 操作人摘要信息
	mod = mod.Hook(hook.MemberSummary)

	// 查询数据
	if err = mod.ScanAndCount(&list, &totalCount, false); err != nil {
		err = gerror.Wrap(err, "获取测试商品列表失败，请稍后重试！")
		return
	}
	return
}

// Export 导出测试商品
func (s *sSysDemoGoods) Export(ctx context.Context, in *sysin.DemoGoodsListInp) (err error) {
	list, totalCount, err := s.List(ctx, in)
	if err != nil {
		return
	}

	// 字段的排序是依据tags的字段顺序，如果你不想使用默认的排序方式，可以直接定义 tags = []string{"字段名称", "字段名称2", ...}
	tags, err := convert.GetEntityDescTags(sysin.DemoGoodsExportModel{})
	if err != nil {
		return
	}

	var (
		fileName  = "导出测试商品-" + gctx.CtxId(ctx)
		sheetName = fmt.Sprintf("索引条件共%v行,共%v页,当前导出是第%v页,本页共%v行", totalCount, form.CalPageCount(totalCount, in.PerPage), in.Page, len(list))
		exports   []sysin.DemoGoodsExportModel
	)

	if err = gconv.Scan(list, &exports); err != nil {
		return
	}

	err = excel.ExportByStructs(ctx, tags, exports, fileName, sheetName)
	return
}

// Edit 修改/新增测试商品
func (s *sSysDemoGoods) Edit(ctx context.Context, in *sysin.DemoGoodsEditInp) (err error) {
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) (err error) {

		// 修改
		if in.Id > 0 {
			in.UpdatedBy = contexts.GetUserId(ctx)
			if _, err = s.Model(ctx).
				Fields(sysin.DemoGoodsUpdateFields{}).
				WherePri(in.Id).Data(in).Update(); err != nil {
				err = gerror.Wrap(err, "修改测试商品失败，请稍后重试！")
			}
			return
		}

		// 新增
		in.CreatedBy = contexts.GetUserId(ctx)
		if _, err = s.Model(ctx, &handler.Option{FilterAuth: false}).
			Fields(sysin.DemoGoodsInsertFields{}).
			Data(in).OmitEmptyData().Insert(); err != nil {
			err = gerror.Wrap(err, "新增测试商品失败，请稍后重试！")
		}
		return
	})
}

// Delete 删除测试商品
func (s *sSysDemoGoods) Delete(ctx context.Context, in *sysin.DemoGoodsDeleteInp) (err error) {

	if _, err = s.Model(ctx).WherePri(in.Id).Data(g.Map{
		dao.TestCrudGoods.Columns().DeletedBy: contexts.GetUserId(ctx),
		dao.TestCrudGoods.Columns().DeletedAt: gtime.Now(),
	}).Unscoped().Update(); err != nil {
		err = gerror.Wrap(err, "删除测试商品失败，请稍后重试！")
		return
	}
	return
}

// MaxSort 获取测试商品最大排序
func (s *sSysDemoGoods) MaxSort(ctx context.Context, in *sysin.DemoGoodsMaxSortInp) (res *sysin.DemoGoodsMaxSortModel, err error) {
	if err = s.Model(ctx).Fields(dao.TestCrudGoods.Columns().Sort).OrderDesc(dao.TestCrudGoods.Columns().Sort).Scan(&res); err != nil {
		err = gerror.Wrap(err, "获取测试商品最大排序，请稍后重试！")
		return
	}

	if res == nil {
		res = new(sysin.DemoGoodsMaxSortModel)
	}

	res.Sort = form.DefaultMaxSort(res.Sort)
	return
}

// View 获取测试商品指定信息
func (s *sSysDemoGoods) View(ctx context.Context, in *sysin.DemoGoodsViewInp) (res *sysin.DemoGoodsViewModel, err error) {
	if err = s.Model(ctx).WherePri(in.Id).Hook(hook.MemberSummary).Scan(&res); err != nil {
		err = gerror.Wrap(err, "获取测试商品信息，请稍后重试！")
		return
	}
	return
}

// Status 更新测试商品状态
func (s *sSysDemoGoods) Status(ctx context.Context, in *sysin.DemoGoodsStatusInp) (err error) {
	if _, err = s.Model(ctx).WherePri(in.Id).Data(g.Map{
		dao.TestCrudGoods.Columns().Status:    in.Status,
		dao.TestCrudGoods.Columns().UpdatedBy: contexts.GetUserId(ctx),
	}).Update(); err != nil {
		err = gerror.Wrap(err, "更新测试商品状态失败，请稍后重试！")
		return
	}
	return
}