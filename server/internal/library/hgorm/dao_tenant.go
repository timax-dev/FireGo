// Package hgorm
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package hgorm

import (
	"context"
	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/utility/tree"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/text/gstr"
)

// TenantRelation 租户关系
type TenantRelation struct {
	DeptType   string // 部门类型
	TenantId   int64  // 租户ID
	MerchantId int64  // 商户ID
	UserId     int64  // 用户ID
}

// GetTenantRelation 获取租户关系
// 租户ID 以 hg_admin_member.tenant_id 为唯一权威来源（P1 起由 BindUserContext 同源解析），
// 不再按 member.tree 推导，也不再把租户ID等同于租户负责人的 member.id：
// 后者仅对首个兼容租户成立，通过接口新建的租户（自增ID）会解析错误。
// 商户/用户锚点改按【部门】祖先链定位，避免成员 tree 缺失或过期导致解析失败。
func GetTenantRelation(ctx context.Context, memberId int64) (tr *TenantRelation, err error) {

	data, err := g.Model(gstr.Join([]string{dao.AdminMember.Table(), "u"}, " ")).Ctx(ctx).
		LeftJoin(gstr.Join([]string{dao.AdminDept.Table(), "d"}, " "), "u.dept_id=d.id").
		Fields("u.tenant_id,d.id,d.type,d.tree").
		Where("u.id", memberId).One()
	if err != nil {
		return nil, err
	}

	if data.IsEmpty() {
		err = gerror.Newf("未找到用户[%v]的租户关系,该用户不存在", memberId)
		return
	}

	tr = new(TenantRelation)
	tr.DeptType = data["type"].String()

	// 公司（平台）身份不属于任何租户，TenantId 保持 0
	if tr.DeptType == consts.DeptTypeCompany {
		return
	}

	tr.TenantId = data["tenant_id"].Int64()
	if tr.TenantId <= 0 {
		err = gerror.Newf("用户[%v]未关联租户,拒绝解析租户关系", memberId)
		return nil, err
	}

	// 祖先部门集合（含本部门）
	deptIds := append(tree.GetIds(data["tree"].String()), data["id"].Int64())

	getRelationId := func(deptType string) (int64, error) {
		id, err := g.Model(gstr.Join([]string{dao.AdminMember.Table(), "u"}, " ")).Ctx(ctx).
			LeftJoin(gstr.Join([]string{dao.AdminDept.Table(), "d"}, " "), "u.dept_id=d.id").
			Fields("u.id").
			WhereIn("u.dept_id", deptIds).Where("d.type", deptType).
			OrderAsc("u.level"). // 确保是第一关系
			Limit(1).
			Value()
		if err != nil {
			return 0, err
		}
		if id.Int64() < 1 {
			err = gerror.Newf("未找到有效的租户关系,memberId:%v,deptType:%v", memberId, deptType)
			return 0, err
		}
		return id.Int64(), nil
	}

	switch tr.DeptType {
	// 租户
	case consts.DeptTypeTenant:
		// 租户负责人自身即租户锚点，TenantId 已取自 tenant_id 列

		// 商户
	case consts.DeptTypeMerchant:
		tr.MerchantId = memberId
		// 用户
	case consts.DeptTypeUser:
		tr.MerchantId, err = getRelationId(consts.DeptTypeMerchant)
		if err != nil {
			return nil, err
		}
		tr.UserId = memberId
	default:
		err = gerror.Newf("未找到用户[%v]的租户关系,部门类型[%v] 无效", memberId, tr.DeptType)
		return nil, err
	}
	return
}
