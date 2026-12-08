// Package sys
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2025 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package sys

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"

	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm"
	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/model/input/form"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
	"hotgo/utility/convert"
	"hotgo/utility/excel"
)

// sSysPackage 套餐档案（A 层：档案 + 租户下拉选择；不含计费）。
//
// 平台级主数据（无 tenant_id），登记在共享表白名单 hg_sys_package；
// 仅平台身份可维护，写操作走统一入口（handler.Model）。
type sSysPackage struct{}

func NewSysPackage() *sSysPackage { return &sSysPackage{} }

func init() {
	service.RegisterSysPackage(NewSysPackage())
}

// Model 套餐ORM模型（平台级主数据，跳过租户过滤）
func (s *sSysPackage) Model(ctx context.Context, option ...*handler.Option) *gdb.Model {
	if len(option) == 0 {
		option = append(option, &handler.Option{SkipFilterTenant: true})
	}
	return handler.Model(dao.SysPackage.Ctx(ctx), option...)
}

// assertPlatform 套餐档案为平台级主数据，仅平台身份可读写。
// 纵深防御：即使「套餐管理」菜单被误授给租户角色（casbin 放行），后端仍拒绝非平台身份。
// 复用 hgorm.RequirePlatformIdentity：同时要求「身份存在 + tenant_id=0 + 部门类型 company」，
// 避免只判 tenant_id 时把身份未加载（GetTenantId 返回0）误当平台放行。
func (s *sSysPackage) assertPlatform(ctx context.Context) error {
	return hgorm.RequirePlatformIdentity(ctx, "套餐管理")
}

// List 获取套餐列表
func (s *sSysPackage) List(ctx context.Context, in *sysin.PackageListInp) (list []*sysin.PackageListModel, totalCount int, err error) {
	if err = s.assertPlatform(ctx); err != nil {
		return nil, 0, err
	}
	mod := s.Model(ctx)
	cols := dao.SysPackage.Columns()

	if in.Id > 0 {
		mod = mod.Where(cols.Id, in.Id)
	}
	if in.Name != "" {
		mod = mod.WhereLike(cols.Name, "%"+in.Name+"%")
	}
	if in.Code != "" {
		mod = mod.WhereLike(cols.Code, "%"+in.Code+"%")
	}
	if in.Status > 0 {
		mod = mod.Where(cols.Status, in.Status)
	}
	if len(in.CreatedAt) == 2 {
		mod = mod.WhereBetween(cols.CreatedAt, in.CreatedAt[0], in.CreatedAt[1])
	}

	mod = mod.Page(in.Page, in.PerPage).OrderAsc(cols.Sort).OrderDesc(cols.Id)
	if err = mod.ScanAndCount(&list, &totalCount, false); err != nil {
		err = gerror.Wrap(err, "获取套餐列表失败，请稍后重试！")
		return
	}
	return
}

// Export 导出套餐
func (s *sSysPackage) Export(ctx context.Context, in *sysin.PackageListInp) (err error) {
	list, totalCount, err := s.List(ctx, in)
	if err != nil {
		return
	}
	tags, err := convert.GetEntityDescTags(sysin.PackageExportModel{})
	if err != nil {
		return
	}
	var (
		fileName  = "导出套餐-" + gctx.CtxId(ctx)
		sheetName = fmt.Sprintf("索引条件共%v行,共%v页,当前导出是第%v页,本页共%v行", totalCount, form.CalPageCount(totalCount, in.PerPage), in.Page, len(list))
		exports   []sysin.PackageExportModel
	)
	if err = gconv.Scan(list, &exports); err != nil {
		return
	}
	return excel.ExportByStructs(ctx, tags, exports, fileName, sheetName)
}

// Edit 修改/新增套餐
func (s *sSysPackage) Edit(ctx context.Context, in *sysin.PackageEditInp) (err error) {
	if err = s.assertPlatform(ctx); err != nil {
		return err
	}
	cols := dao.SysPackage.Columns()

	// 编码唯一（软删行不占用）
	q := dao.SysPackage.Ctx(ctx).Safe().Unscoped().Where(cols.Code, in.Code).WhereNull(cols.DeletedAt)
	if in.Id > 0 {
		q = q.WhereNot(cols.Id, in.Id)
	}
	exist, err := q.Exist()
	if err != nil {
		return gerror.Wrap(err, "校验套餐编码失败，请稍后重试！")
	}
	if exist {
		return gerror.New("套餐编码已存在，请换一个")
	}

	if in.Id > 0 {
		in.UpdatedBy = contexts.GetUserId(ctx)
		if _, err = s.Model(ctx).Fields(sysin.PackageUpdateFields{}).WherePri(in.Id).Data(in).Update(); err != nil {
			return gerror.Wrap(err, "修改套餐失败，请稍后重试！")
		}
		return
	}

	in.CreatedBy = contexts.GetUserId(ctx)
	if _, err = s.Model(ctx).Fields(sysin.PackageInsertFields{}).Data(in).OmitEmptyData().Insert(); err != nil {
		return gerror.Wrap(err, "新增套餐失败，请稍后重试！")
	}
	return
}

// Delete 删除套餐（软删；被租户引用时拒绝）
func (s *sSysPackage) Delete(ctx context.Context, in *sysin.PackageDeleteInp) (err error) {
	if err = s.assertPlatform(ctx); err != nil {
		return err
	}
	id := gconv.Int64(in.Id)
	if id <= 0 {
		return gerror.New("ID不能为空")
	}
	used, err := dao.SysTenant.Ctx(ctx).Safe().Where(dao.SysTenant.Columns().PackageId, id).Exist()
	if err != nil {
		return gerror.Wrap(err, "校验套餐引用失败，请稍后重试！")
	}
	if used {
		return gerror.New("该套餐已被租户使用，无法删除；请先为相关租户更换套餐")
	}
	if _, err = s.Model(ctx).WherePri(id).Data(g.Map{
		dao.SysPackage.Columns().DeletedAt: gtime.Now(),
	}).Unscoped().Update(); err != nil {
		return gerror.Wrap(err, "删除套餐失败，请稍后重试！")
	}
	return
}

// Status 更新套餐状态
func (s *sSysPackage) Status(ctx context.Context, in *sysin.PackageStatusInp) (err error) {
	if err = s.assertPlatform(ctx); err != nil {
		return err
	}
	if _, err = s.Model(ctx).WherePri(in.Id).Data(g.Map{
		dao.SysPackage.Columns().Status:    in.Status,
		dao.SysPackage.Columns().UpdatedBy: contexts.GetUserId(ctx),
	}).Update(); err != nil {
		return gerror.Wrap(err, "更新套餐状态失败，请稍后重试！")
	}
	return
}

// MaxSort 获取最大排序
func (s *sSysPackage) MaxSort(ctx context.Context, in *sysin.PackageMaxSortInp) (res *sysin.PackageMaxSortModel, err error) {
	if err = s.assertPlatform(ctx); err != nil {
		return nil, err
	}
	if err = s.Model(ctx).Fields(dao.SysPackage.Columns().Sort).
		OrderDesc(dao.SysPackage.Columns().Sort).Scan(&res); err != nil {
		return nil, gerror.Wrap(err, "获取套餐最大排序失败，请稍后重试！")
	}
	if res == nil {
		res = new(sysin.PackageMaxSortModel)
	}
	res.Sort = form.DefaultMaxSort(res.Sort)
	return
}

// View 获取指定套餐信息
func (s *sSysPackage) View(ctx context.Context, in *sysin.PackageViewInp) (res *sysin.PackageViewModel, err error) {
	if err = s.assertPlatform(ctx); err != nil {
		return nil, err
	}
	if err = s.Model(ctx).WherePri(in.Id).Scan(&res); err != nil {
		return nil, gerror.Wrap(err, "获取套餐信息失败，请稍后重试！")
	}
	return
}

// Option 套餐下拉选项（仅启用套餐；供租户开通/编辑）
func (s *sSysPackage) Option(ctx context.Context, in *sysin.PackageOptionInp) (res *sysin.PackageOptionModel, err error) {
	if err = s.assertPlatform(ctx); err != nil {
		return nil, err
	}
	res = new(sysin.PackageOptionModel)
	cols := dao.SysPackage.Columns()
	var rows []*sysin.PackageOption
	if err = s.Model(ctx).
		Fields(cols.Id, cols.Name, cols.Code, cols.Price, cols.DurationDays, cols.MemberLimit).
		Where(cols.Status, consts.StatusEnabled).
		OrderAsc(cols.Sort).OrderAsc(cols.Id).
		Scan(&rows); err != nil {
		return nil, gerror.Wrap(err, "获取套餐选项失败，请稍后重试！")
	}
	res.List = rows
	if res.List == nil {
		res.List = []*sysin.PackageOption{}
	}
	return
}

// 确保 hgorm 被引用（共享表白名单登记在 hgorm 包内）
var _ = hgorm.IsSharedTable
