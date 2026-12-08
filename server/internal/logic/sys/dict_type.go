// Package sys
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package sys

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"

	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/dict"
	"hotgo/internal/library/hgorm"
	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/library/tenantconf"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
)

type sSysDictType struct{}

func NewSysDictType() *sSysDictType {
	return &sSysDictType{}
}

func init() {
	service.RegisterSysDictType(NewSysDictType())
}

// Model 统一入口，写入自动维护租户归属，读取自动限定本租户。
func (s *sSysDictType) Model(ctx context.Context, option ...*handler.Option) *gdb.Model {
	return handler.Model(dao.SysDictType.Ctx(ctx), option...)
}

// assertWritable 确认目标类型属于当前身份可写范围。
// 租户不得直接修改或删除平台默认字典类型，需先新增本租户的同名类型形成覆盖。
func (s *sSysDictType) assertWritable(ctx context.Context, id int64) error {
	if contexts.GetUser(ctx) == nil || contexts.IsCompanyDept(ctx) {
		return nil
	}
	tenantId := contexts.GetTenantId(ctx)
	if tenantId <= 0 {
		return gerror.New("当前身份缺少租户信息，无法修改字典类型")
	}
	cols := dao.SysDictType.Columns()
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
		return gerror.New("字典类型不存在或无权访问")
	}
	if owner[cols.TenantId].Int64() != tenantId {
		return gerror.New("平台默认字典类型不支持租户直接修改，请先新增本租户的字典类型")
	}
	return nil
}

// Tree 树
func (s *sSysDictType) Tree(ctx context.Context) (list []*sysin.DictTypeTree, err error) {
	mod, err := tenantconf.DictTypeModel(ctx)
	if err != nil {
		return
	}
	var models []*entity.SysDictType
	if err = mod.Order("sort asc,id asc").Scan(&models); err != nil {
		err = gerror.Wrap(err, consts.ErrorORM)
		return
	}

	list = s.treeList(0, models)
	return
}

// Delete 删除
func (s *sSysDictType) Delete(ctx context.Context, in *sysin.DictTypeDeleteInp) (err error) {
	if err = s.assertWritable(ctx, gconv.Int64(in.Id)); err != nil {
		return
	}

	var models *entity.SysDictType
	if err = s.Model(ctx).Where("id", in.Id).Scan(&models); err != nil {
		return
	}

	if models == nil {
		err = gerror.New("数据不存在或已删除！")
		return
	}

	// 字典数据与子级类型的占用检查限定在本归属内，
	// 避免租户删除自己的类型时被平台同名数据误拦。
	dataExist, err := handler.Model(dao.SysDictData.Ctx(ctx)).Where(dao.SysDictData.Columns().Type, models.Type).One()
	if err != nil {
		err = gerror.Wrap(err, consts.ErrorORM)
		return err
	}
	if !dataExist.IsEmpty() {
		err = gerror.New("请先删除该字典类型下得所有字典数据！")
		return
	}

	pidExist, err := s.Model(ctx).Where("pid", models.Id).One()
	if err != nil {
		err = gerror.Wrap(err, consts.ErrorORM)
		return err
	}

	if !pidExist.IsEmpty() {
		err = gerror.New("请先删除该字典类型下得所有子级类型！")
		return
	}

	n, err := s.Model(ctx).Where("id", in.Id).Delete()
	if err != nil {
		return err
	}
	return hgorm.AssertAffected(n, "字典类型不存在或已被删除")
}

// Edit 修改/新增
func (s *sSysDictType) Edit(ctx context.Context, in *sysin.DictTypeEditInp) (err error) {
	if err = hgorm.IsUnique(ctx, &dao.SysDictType, g.Map{dao.SysDictType.Columns().Name: in.Name}, "名称已存在", in.Id); err != nil {
		return
	}

	// 修改
	if in.Id > 0 {
		if err = s.assertWritable(ctx, gconv.Int64(in.Id)); err != nil {
			return
		}
		n, e := s.Model(ctx).Fields(sysin.DictTypeUpdateFields{}).WherePri(in.Id).Data(in).Update()
		if e != nil {
			err = gerror.Wrap(e, consts.ErrorORM)
			return
		}
		err = hgorm.AssertAffected(n, "字典类型不存在或已被删除")
		return
	}

	// 新增
	if _, err = s.Model(ctx).Fields(sysin.DictTypeInsertFields{}).Data(in).OmitEmptyData().Insert(); err != nil {
		err = gerror.Wrap(err, consts.ErrorORM)
	}
	return
}

// TreeSelect 获取类型关系树选项
func (s *sSysDictType) TreeSelect(ctx context.Context, in *sysin.DictTreeSelectInp) (list []*sysin.DictTypeTree, err error) {
	mod, err := tenantconf.DictTypeModel(ctx)
	if err != nil {
		return
	}
	var models []*entity.SysDictType
	if err = mod.Order("pid asc,sort asc").Scan(&models); err != nil {
		err = gerror.Wrap(err, consts.ErrorORM)
		return
	}

	list = s.treeList(0, models)
	list = append(list, s.BuiltinSelect()...)
	return
}

// BuiltinSelect 内置字典选项
func (s *sSysDictType) BuiltinSelect() (list []*sysin.DictTypeTree) {
	top := &sysin.DictTypeTree{
		SysDictType: entity.SysDictType{
			Id:  dict.BuiltinId,
			Pid: 0,
		},
		Label: "内置字典",
		Value: dict.BuiltinId,
		Key:   dict.BuiltinId,
	}

	enums := &sysin.DictTypeTree{
		SysDictType: entity.SysDictType{
			Id:  dict.EnumsId,
			Pid: dict.BuiltinId,
		},
		Label: "枚举字典",
		Value: dict.EnumsId,
		Key:   dict.EnumsId,
	}

	for _, v := range dict.GetAllEnums() {
		children := &sysin.DictTypeTree{
			SysDictType: entity.SysDictType{
				Id:  v.Id,
				Pid: dict.EnumsId,
			},
			Label: v.Label,
			Value: v.Id,
			Key:   v.Id,
		}
		enums.Children = append(enums.Children, children)
	}

	fun := &sysin.DictTypeTree{
		SysDictType: entity.SysDictType{
			Id:  dict.FuncId,
			Pid: dict.BuiltinId,
		},
		Label: "方法字典",
		Value: dict.FuncId,
		Key:   dict.FuncId,
	}

	for _, v := range dict.GetAllFunc() {
		children := &sysin.DictTypeTree{
			SysDictType: entity.SysDictType{
				Id:  v.Id,
				Pid: dict.FuncId,
			},
			Label: v.Label,
			Value: v.Id,
			Key:   v.Id,
		}
		fun.Children = append(fun.Children, children)
	}

	top.Children = append(top.Children, enums, fun)
	list = append(list, top)
	return
}

// treeList 树状列表
func (s *sSysDictType) treeList(pid int64, nodes []*entity.SysDictType) (list []*sysin.DictTypeTree) {
	list = make([]*sysin.DictTypeTree, 0)
	for _, v := range nodes {
		if v.Pid == pid {
			item := new(sysin.DictTypeTree)
			item.SysDictType = *v
			item.Label = v.Name
			item.Value = v.Id
			item.Key = v.Id

			child := s.treeList(v.Id, nodes)
			if len(child) > 0 {
				item.Children = child
			}
			list = append(list, item)
		}
	}
	return
}
