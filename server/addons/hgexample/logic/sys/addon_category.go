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
	"hotgo/addons/hgexample/model/input/sysin"
	"hotgo/addons/hgexample/service"
	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm"
	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/library/hgorm/hook"
	"hotgo/internal/model/input/form"
	isc "hotgo/internal/service"
	"hotgo/utility/convert"
	"hotgo/utility/excel"
	"hotgo/utility/tree"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
)

type sSysAddonCategory struct{}

func NewSysAddonCategory() *sSysAddonCategory {
	return &sSysAddonCategory{}
}

func init() {
	service.RegisterSysAddonCategory(NewSysAddonCategory())
}

// Model 插件测试分类ORM模型
func (s *sSysAddonCategory) Model(ctx context.Context, option ...*handler.Option) *gdb.Model {
	return handler.Model(dao.TestTreeDept.Ctx(ctx), option...)
}

// List 获取插件测试分类列表
func (s *sSysAddonCategory) List(ctx context.Context, in *sysin.AddonCategoryListInp) (list []*sysin.AddonCategoryListModel, totalCount int, err error) {
	mod := s.Model(ctx)

	// 字段过滤
	mod = mod.Fields(sysin.AddonCategoryListModel{})

	// 查询上级ID
	if in.Pid > 0 {
		mod = mod.Where(dao.TestTreeDept.Columns().Pid, in.Pid)
	}

	// 查询分类名
	if in.Name != "" {
		mod = mod.WhereLike(dao.TestTreeDept.Columns().Name, in.Name)
	}

	// 查询排序
	if in.Sort > 0 {
		mod = mod.Where(dao.TestTreeDept.Columns().Sort, in.Sort)
	}

	// 查询状态
	if in.Status > 0 {
		mod = mod.Where(dao.TestTreeDept.Columns().Status, in.Status)
	}

	// 查询创建者
	if in.CreatedBy != "" {
		ids, err := isc.AdminMember().GetIdsByKeyword(ctx, in.CreatedBy)
		if err != nil {
			return nil, 0, err
		}
		mod = mod.WhereIn(dao.TestTreeDept.Columns().CreatedBy, ids)
	}

	// 查询更新者
	if in.UpdatedBy != "" {
		ids, err := isc.AdminMember().GetIdsByKeyword(ctx, in.UpdatedBy)
		if err != nil {
			return nil, 0, err
		}
		mod = mod.WhereIn(dao.TestTreeDept.Columns().UpdatedBy, ids)
	}

	// 查询删除者
	if in.DeletedBy != "" {
		ids, err := isc.AdminMember().GetIdsByKeyword(ctx, in.DeletedBy)
		if err != nil {
			return nil, 0, err
		}
		mod = mod.WhereIn(dao.TestTreeDept.Columns().DeletedBy, ids)
	}

	// 查询创建时间
	if len(in.CreatedAt) == 2 {
		mod = mod.WhereBetween(dao.TestTreeDept.Columns().CreatedAt, in.CreatedAt[0], in.CreatedAt[1])
	}

	// 查询更新时间
	if in.UpdatedAt != nil {
		mod = mod.Where(dao.TestTreeDept.Columns().UpdatedAt, in.UpdatedAt)
	}

	// 树形列表判断是否需要分页
	if in.Pagination {
		mod = mod.Page(in.Page, in.PerPage)
	}

	// 排序
	mod = mod.OrderAsc(dao.TestTreeDept.Columns().Sort).OrderDesc(dao.TestTreeDept.Columns().Id)

	// 操作人摘要信息
	mod = mod.Hook(hook.MemberSummary)

	// 查询数据
	if err = mod.ScanAndCount(&list, &totalCount, false); err != nil {
		err = gerror.Wrap(err, "获取插件测试分类列表失败，请稍后重试！")
		return
	}
	return
}

// Export 导出插件测试分类
func (s *sSysAddonCategory) Export(ctx context.Context, in *sysin.AddonCategoryListInp) (err error) {
	list, totalCount, err := s.List(ctx, in)
	if err != nil {
		return
	}

	// 字段的排序是依据tags的字段顺序，如果你不想使用默认的排序方式，可以直接定义 tags = []string{"字段名称", "字段名称2", ...}
	tags, err := convert.GetEntityDescTags(sysin.AddonCategoryExportModel{})
	if err != nil {
		return
	}

	var (
		fileName  = "导出插件测试分类-" + gctx.CtxId(ctx)
		sheetName = fmt.Sprintf("索引条件共%v行,共%v页,当前导出是第%v页,本页共%v行", totalCount, form.CalPageCount(totalCount, in.PerPage), in.Page, len(list))
		exports   []sysin.AddonCategoryExportModel
	)

	if err = gconv.Scan(list, &exports); err != nil {
		return
	}

	err = excel.ExportByStructs(ctx, tags, exports, fileName, sheetName)
	return
}

// Edit 修改/新增插件测试分类
func (s *sSysAddonCategory) Edit(ctx context.Context, in *sysin.AddonCategoryEditInp) (err error) {
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) (err error) {
		in.Pid, in.Level, in.Tree, err = hgorm.AutoUpdateTree(ctx, &dao.TestTreeDept, in.Id, in.Pid)
		if err != nil {
			return err
		}
		// 修改
		if in.Id > 0 {
			in.UpdatedBy = contexts.GetUserId(ctx)
			if _, err = s.Model(ctx).
				Fields(sysin.AddonCategoryUpdateFields{}).
				WherePri(in.Id).Data(in).Update(); err != nil {
				err = gerror.Wrap(err, "修改插件测试分类失败，请稍后重试！")
			}
			return
		}

		// 新增
		in.CreatedBy = contexts.GetUserId(ctx)
		if _, err = s.Model(ctx, &handler.Option{FilterAuth: false}).
			Fields(sysin.AddonCategoryInsertFields{}).
			Data(in).OmitEmptyData().Insert(); err != nil {
			err = gerror.Wrap(err, "新增插件测试分类失败，请稍后重试！")
		}
		return
	})
}

// Delete 删除插件测试分类
func (s *sSysAddonCategory) Delete(ctx context.Context, in *sysin.AddonCategoryDeleteInp) (err error) {
	count, err := s.Model(ctx).Where(dao.TestTreeDept.Columns().Pid, in.Id).Count()
	if err != nil {
		err = gerror.Wrap(err, consts.ErrorORM)
		return err
	}
	if count > 0 {
		return gerror.New("请先删除该插件测试分类下的所有下级！")
	}

	if _, err = s.Model(ctx).WherePri(in.Id).Data(g.Map{
		dao.TestTreeDept.Columns().DeletedBy: contexts.GetUserId(ctx),
		dao.TestTreeDept.Columns().DeletedAt: gtime.Now(),
	}).Unscoped().Update(); err != nil {
		err = gerror.Wrap(err, "删除插件测试分类失败，请稍后重试！")
		return
	}
	return
}

// MaxSort 获取插件测试分类最大排序
func (s *sSysAddonCategory) MaxSort(ctx context.Context, in *sysin.AddonCategoryMaxSortInp) (res *sysin.AddonCategoryMaxSortModel, err error) {
	if err = s.Model(ctx).Fields(dao.TestTreeDept.Columns().Sort).OrderDesc(dao.TestTreeDept.Columns().Sort).Scan(&res); err != nil {
		err = gerror.Wrap(err, "获取插件测试分类最大排序，请稍后重试！")
		return
	}

	if res == nil {
		res = new(sysin.AddonCategoryMaxSortModel)
	}

	res.Sort = form.DefaultMaxSort(res.Sort)
	return
}

// View 获取插件测试分类指定信息
func (s *sSysAddonCategory) View(ctx context.Context, in *sysin.AddonCategoryViewInp) (res *sysin.AddonCategoryViewModel, err error) {
	if err = s.Model(ctx).WherePri(in.Id).Hook(hook.MemberSummary).Scan(&res); err != nil {
		err = gerror.Wrap(err, "获取插件测试分类信息，请稍后重试！")
		return
	}
	return
}

// Status 更新插件测试分类状态
func (s *sSysAddonCategory) Status(ctx context.Context, in *sysin.AddonCategoryStatusInp) (err error) {
	if _, err = s.Model(ctx).WherePri(in.Id).Data(g.Map{
		dao.TestTreeDept.Columns().Status:    in.Status,
		dao.TestTreeDept.Columns().UpdatedBy: contexts.GetUserId(ctx),
	}).Update(); err != nil {
		err = gerror.Wrap(err, "更新插件测试分类状态失败，请稍后重试！")
		return
	}
	return
}

// TreeOption 获取插件测试分类关系树选项
func (s *sSysAddonCategory) TreeOption(ctx context.Context) (nodes []tree.Node, err error) {
	var models []*sysin.AddonCategoryTreeOption
	if err = s.Model(ctx).Fields(sysin.AddonCategoryTreeOption{}).OrderAsc(dao.TestTreeDept.Columns().Pid).OrderAsc(dao.TestTreeDept.Columns().Sort).OrderDesc(dao.TestTreeDept.Columns().Id).Scan(&models); err != nil {
		err = gerror.Wrap(err, "获取插件测试分类关系树选项失败！")
		return
	}
	nodes = make([]tree.Node, len(models))
	for i, v := range models {
		nodes[i] = v
	}
	return tree.ListToTree(0, nodes)
}