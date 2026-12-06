// Package hook
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package hook

import (
	"context"
	"hotgo/internal/dao"
	"hotgo/utility/convert"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
)

// MemberInfo 后台用户信息
//
// 注意：gdb 的 Model.Hook() 是**覆盖**语义，调用方 .Hook(MemberInfo) 会顶掉
// 统一入口挂载的租户审计钩子。因此这里内部显式串联 AuditTenantSelect：
// 先做租户兜底审计（非平台身份缺失租户条件时告警/阻断），再补全部门/角色名称
// 并抹除敏感字段，两者都不丢。调用方无需再手工串联。
var MemberInfo = gdb.HookHandler{
	Select: func(ctx context.Context, in *gdb.HookSelectInput) (result gdb.Result, err error) {
		result, err = AuditTenantSelect.Select(ctx, in)
		if err != nil {
			return
		}
		return FillMemberInfo(ctx, result)
	},
}

// FillMemberInfo 为成员记录补全部门/角色名称并抹除敏感字段。
//
// 抽成独立函数是为了能与其它 Select 钩子串联：gdb 的 Model.Hook() 是覆盖语义，
// 直接 .Hook(MemberInfo) 会顶掉统一入口的租户审计钩子。
// 调用方可先执行审计拿到结果，再调用本函数做后处理。
func FillMemberInfo(ctx context.Context, result gdb.Result) (gdb.Result, error) {
	for i, record := range result {
		// 部门
		if !record["dept_id"].IsEmpty() {
			deptName, err := dao.AdminDept.Ctx(ctx).
				Fields(dao.AdminDept.Columns().Name).
				Where(dao.AdminDept.Columns().Id, record["dept_id"]).
				Value()
			if err != nil {
				break
			}
			record["deptName"] = deptName
		}

		// 角色
		if !record["role_id"].IsEmpty() {
			roleName, err := dao.AdminRole.Ctx(ctx).
				Fields(dao.AdminRole.Columns().Name).
				Where(dao.AdminRole.Columns().Id, record["role_id"]).
				Value()
			if err != nil {
				break
			}
			record["roleName"] = roleName
		}

		if !record["password_hash"].IsEmpty() {
			record["password_hash"] = gvar.New("")
		}

		if !record["salt"].IsEmpty() {
			record["salt"] = gvar.New("")
		}

		if !record["auth_key"].IsEmpty() {
			record["auth_key"] = gvar.New("")
		}

		result[i] = record
	}
	return result, nil
}

type MemberSumma struct {
	Id       int64  `json:"id"                 description:"管理员ID"`
	RealName string `json:"realName"           description:"真实姓名"`
	Username string `json:"username"           description:"帐号"`
	Avatar   string `json:"avatar"             description:"头像"`
}

// MemberSummary 操作人摘要信息
//
// 与 MemberInfo 同理：Model.Hook() 是覆盖语义，挂载本钩子会顶掉统一入口的
// 租户审计钩子，故内部先串联 AuditTenantSelect 再补全摘要，避免审计被静默丢弃。
// 摘要内的成员名称查询保持跨租户直连（平台查看租户记录时需要展示操作人姓名）。
var MemberSummary = gdb.HookHandler{
	Select: func(ctx context.Context, in *gdb.HookSelectInput) (result gdb.Result, err error) {
		result, err = AuditTenantSelect.Select(ctx, in)
		if err != nil {
			return
		}

		var (
			createdByIds []int64
			updatedByIds []int64
			deletedByIds []int64
			memberIds    []int64
		)

		for _, record := range result {
			if record["created_by"].Int64() > 0 {
				createdByIds = append(createdByIds, record["created_by"].Int64())
			}
			if record["updated_by"].Int64() > 0 {
				updatedByIds = append(updatedByIds, record["updated_by"].Int64())
			}
			if record["deleted_by"].Int64() > 0 {
				deletedByIds = append(deletedByIds, record["deleted_by"].Int64())
			}
			if record["member_id"].Int64() > 0 {
				memberIds = append(memberIds, record["member_id"].Int64())
			}
		}

		memberIds = append(memberIds, createdByIds...)
		memberIds = append(memberIds, updatedByIds...)
		memberIds = append(memberIds, deletedByIds...)
		memberIds = convert.UniqueSlice(memberIds)
		if len(memberIds) == 0 {
			return
		}

		var members []*MemberSumma
		if err = dao.AdminMember.Ctx(ctx).Fields(MemberSumma{}).WhereIn(dao.AdminMember.Columns().Id, memberIds).Scan(&members); err != nil {
			return nil, err
		}

		if len(members) == 0 {
			return
		}

		findMember := func(id *gvar.Var) *MemberSumma {
			for _, v := range members {
				if v.Id == id.Int64() {
					return v
				}
			}
			return nil
		}

		for _, record := range result {
			if record["created_by"].Int64() > 0 {
				record["createdBySumma"] = gvar.New(findMember(record["created_by"]))
			}
			if record["updated_by"].Int64() > 0 {
				record["updatedBySumma"] = gvar.New(findMember(record["updated_by"]))
			}
			if record["deleted_by"].Int64() > 0 {
				record["deletedBySumma"] = gvar.New(findMember(record["deleted_by"]))
			}
			if record["member_id"].Int64() > 0 {
				record["memberBySumma"] = gvar.New(findMember(record["member_id"]))
			}
		}
		return
	},
}
