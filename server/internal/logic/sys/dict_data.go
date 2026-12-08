// Package sys
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package sys

import (
	"context"
	"errors"
	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/dict"
	"hotgo/internal/library/hgorm"
	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/library/tenantconf"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
)

type sSysDictData struct{}

func NewSysDictData() *sSysDictData {
	return &sSysDictData{}
}

func init() {
	service.RegisterSysDictData(NewSysDictData())
}

// Model 统一入口，写入自动维护租户归属，读取自动限定本租户。
func (s *sSysDictData) Model(ctx context.Context, option ...*handler.Option) *gdb.Model {
	return handler.Model(dao.SysDictData.Ctx(ctx), option...)
}

// assertWritable 确认目标行属于当前身份可写范围。
//
// 租户不得直接修改或删除平台默认字典（否则会污染所有租户），
// 需先新增本租户的字典项形成整类覆盖。这里显式报错而不是静默影响 0 行，
// 避免调用方误以为保存成功。
func (s *sSysDictData) assertWritable(ctx context.Context, id int64) error {
	if contexts.GetUser(ctx) == nil || contexts.IsCompanyDept(ctx) {
		return nil
	}
	tenantId := contexts.GetTenantId(ctx)
	if tenantId <= 0 {
		return gerror.New("当前身份缺少租户信息，无法修改字典")
	}
	cols := dao.SysDictData.Columns()
	// 用 One() 判存在：Value() 取到的 tenant_id=0 会被 gvar.IsEmpty 误判为“不存在”。
	// 这里跳过自动租户过滤是为了区分「平台默认」与「他租户」并给出不同报错，
	// 但必须显式带上租户范围条件（平台0 + 本租户），否则绕过审计会被 blockOnMissing 阻断。
	// 语义不变：他租户行被排除→不存在或无权访问；平台行→提示先建本租户覆盖；本租户行→放行。
	owner, err := s.Model(ctx, &handler.Option{FilterAuth: false, SkipFilterTenant: true}).
		Fields(cols.TenantId).Where(cols.Id, id).WhereIn(cols.TenantId, []int64{0, tenantId}).One()
	if err != nil {
		return gerror.Wrap(err, consts.ErrorORM)
	}
	if owner.IsEmpty() {
		return gerror.New("字典数据不存在或无权访问")
	}
	if owner[cols.TenantId].Int64() != tenantId {
		return gerror.New("平台默认字典不支持租户直接修改，请先新增本租户的字典项")
	}
	return nil
}

// Delete 删除
func (s *sSysDictData) Delete(ctx context.Context, in *sysin.DictDataDeleteInp) error {
	if err := s.assertWritable(ctx, gconv.Int64(in.Id)); err != nil {
		return err
	}
	n, err := s.Model(ctx).Where("id", in.Id).Delete()
	if err != nil {
		err = gerror.Wrap(err, consts.ErrorORM)
		return err
	}
	// assertWritable 已保证目标在本租户可写范围，这里再校验确实删掉了 1 行，
	// 防止并发删除后接口仍返回成功。
	return hgorm.AssertAffected(n, "字典数据不存在或已被删除")
}

// Edit 修改/新增
func (s *sSysDictData) Edit(ctx context.Context, in *sysin.DictDataEditInp) (err error) {
	// 修改
	if in.Id > 0 {
		if err = s.assertWritable(ctx, in.Id); err != nil {
			return err
		}
		n, e := s.Model(ctx).Fields(sysin.DictDataUpdateFields{}).WherePri(in.Id).Data(in).Update()
		if e != nil {
			err = gerror.Wrap(e, consts.ErrorORM)
			return err
		}
		if err = hgorm.AssertAffected(n, "字典数据不存在或已被删除"); err != nil {
			return err
		}
		return nil
	}

	// 新增
	in.Type, err = s.GetType(ctx, in.TypeID)
	if err != nil {
		err = gerror.Wrap(err, consts.ErrorORM)
		return err
	}

	if in.Type == "" {
		return gerror.Wrap(err, "类型选择无效，请检查")
	}

	_, err = s.Model(ctx).Fields(sysin.DictDataInsertFields{}).Data(in).OmitEmptyData().Insert()
	if err != nil {
		err = gerror.Wrap(err, consts.ErrorORM)
		return err
	}
	return nil
}

// List 获取列表
//
// 安全：必须经 tenantconf.DictDataModel 取得「平台默认(tenant_id=0) + 本租户整类覆盖」的
// 可见范围，禁止裸 dao 查询——否则传入某 type 时会把其他租户的同名类型数据一并读出（跨租户泄漏）。
func (s *sSysDictData) List(ctx context.Context, in *sysin.DictDataListInp) (list []*sysin.DictDataListModel, totalCount int, err error) {
	mod, err := tenantconf.DictDataModel(ctx)
	if err != nil {
		return list, totalCount, gerror.Wrap(err, "获取字典数据可见范围失败")
	}
	// 类型ID
	if in.TypeID > 0 {
		types, err := s.GetTypes(ctx, in.TypeID)
		if err != nil {
			return list, totalCount, err
		}
		mod = mod.WhereIn("type", types)
	}

	if in.Type != "" {
		mod = mod.Where("type", in.Type)
	}

	if in.Value != "" {
		mod = mod.Where("value", in.Value)
	}

	if in.Label != "" {
		mod = mod.WhereLike("label", "%"+in.Label+"%")
	}

	if in.Status > 0 {
		mod = mod.Where("status", in.Status)
	}

	totalCount, err = mod.Count()
	if err != nil {
		err = gerror.Wrap(err, consts.ErrorORM)
		return list, totalCount, err
	}

	if totalCount == 0 {
		return list, totalCount, nil
	}

	if err = mod.Page(in.Page, in.PerPage).Order("sort asc,id desc").Scan(&list); err != nil {
		err = gerror.Wrap(err, consts.ErrorORM)
		return list, totalCount, err
	}

	for _, v := range list {
		v.TypeID, _ = s.GetId(ctx, v.Type)
	}
	return list, totalCount, err
}

// GetId 获取指定类型的ID
// 同类型存在平台默认与租户覆盖时，优先取租户行。
func (s *sSysDictData) GetId(ctx context.Context, t string) (id int64, err error) {
	m, err := tenantconf.DictTypeModel(ctx)
	if err != nil {
		return 0, err
	}
	cols := dao.SysDictType.Columns()
	val, err := m.Fields(cols.Id).Where(cols.Type, t).Where(cols.Status, consts.StatusEnabled).
		OrderDesc(cols.TenantId).OrderDesc(cols.Id).Value()
	if err != nil {
		err = gerror.Wrap(err, consts.ErrorORM)
		return 0, err
	}
	return val.Int64(), nil
}

// GetType 获取指定ID的类型标识
func (s *sSysDictData) GetType(ctx context.Context, id int64) (types string, err error) {
	m, err := tenantconf.DictTypeModel(ctx)
	if err != nil {
		return types, err
	}
	cols := dao.SysDictType.Columns()
	val, err := m.Fields(cols.Type).Where(cols.Id, id).Where(cols.Status, consts.StatusEnabled).Value()
	if err != nil {
		err = gerror.Wrap(err, consts.ErrorORM)
		return types, err
	}
	return val.String(), nil
}

// GetTypes 获取指定ID的所有类型标识，包含下级
func (s *sSysDictData) GetTypes(ctx context.Context, id int64) (types []string, err error) {
	m, err := tenantconf.DictTypeModel(ctx)
	if err != nil {
		return types, err
	}
	cols := dao.SysDictType.Columns()
	columns, err := m.Fields(cols.Type).
		Where(cols.Id, id).WhereOr(cols.Pid, id).Where(cols.Status, consts.StatusEnabled).
		Array()
	types = g.NewVar(columns).Strings()
	return
}

// Select 获取列表
func (s *sSysDictData) Select(ctx context.Context, in *sysin.DataSelectInp) (list sysin.DataSelectModel, err error) {
	// 优先从内置字典中获取
	options, err := dict.GetOptions(ctx, in.Type)
	if err == nil {
		return options, nil
	}
	if !errors.Is(err, dict.NotExistKeyError) {
		return nil, err
	}

	mod, err := tenantconf.DictDataModel(ctx)
	if err != nil {
		return nil, err
	}
	mod = mod.Where("type", in.Type)
	if err = mod.Order("sort asc,id desc").Scan(&list); err != nil {
		err = gerror.Wrap(err, consts.ErrorORM)
		return
	}

	for k, v := range list {
		list[k].Value = consts.ConvType(v.Value, v.ValueType)
		list[k].Key = list[k].Value
	}

	if len(list) == 0 {
		list = make(sysin.DataSelectModel, 0)
	}
	return
}
