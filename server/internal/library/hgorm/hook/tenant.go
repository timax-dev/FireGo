// Package hook
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package hook

import (
	"context"
	"database/sql"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"hotgo/internal/consts"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm"
	"hotgo/utility/convert"
)

// SaveTenant 自动维护更新租户关系字段
// 根据部门类型识别当前租户、商户、用户身份
var SaveTenant = gdb.HookHandler{
	Insert: func(ctx context.Context, in *gdb.HookInsertInput) (result sql.Result, err error) {
		h, err := newHookSaveTenant(ctx, in)
		if err != nil {
			return nil, err
		}
		return h.handle()
	},
	Update: func(ctx context.Context, in *gdb.HookUpdateInput) (result sql.Result, err error) {
		h, err := newHookSaveTenant(ctx, in)
		if err != nil {
			return nil, err
		}
		return h.handle()
	},
}

type hookSaveTenant struct {
	ctx         context.Context
	in          any
	isNewRecord bool
	relations   map[int64]*hgorm.TenantRelation
}

func newHookSaveTenant(ctx context.Context, in any) (*hookSaveTenant, error) {
	h := new(hookSaveTenant)
	h.ctx = ctx
	h.in = in
	_, h.isNewRecord = in.(*gdb.HookInsertInput)
	h.relations = make(map[int64]*hgorm.TenantRelation)
	return h, nil
}

// getFields 获取表字段
func (h *hookSaveTenant) getFields() []string {
	if h.isNewRecord {
		in := h.in.(*gdb.HookInsertInput)
		return convert.EscapeFieldsToSlice(in.Model.GetFieldsStr())
	}
	in := h.in.(*gdb.HookUpdateInput)
	return convert.EscapeFieldsToSlice(in.Model.GetFieldsStr())
}

// getRelation 获取指定用户的租户关系
func (h *hookSaveTenant) getRelation(id int64) (tr *hgorm.TenantRelation, err error) {
	v, ok := h.relations[id]
	if ok {
		return v, nil
	}

	h.relations[id], err = hgorm.GetTenantRelation(h.ctx, id)
	if err != nil {
		return nil, err
	}
	return h.relations[id], nil
}

// getData 获取更新数据
func (h *hookSaveTenant) getData() any {
	if h.isNewRecord {
		in := h.in.(*gdb.HookInsertInput)
		return in.Data
	}
	in := h.in.(*gdb.HookUpdateInput)
	return in.Data
}

// setData 修改更新数据
func (h *hookSaveTenant) setData(data any) {
	if h.isNewRecord {
		in := h.in.(*gdb.HookInsertInput)
		in.Data = data.(gdb.List)
		return
	}
	in := h.in.(*gdb.HookUpdateInput)
	in.Data = data
}

func (h *hookSaveTenant) next() (result sql.Result, err error) {
	if h.isNewRecord {
		in := h.in.(*gdb.HookInsertInput)
		return in.Next(h.ctx)
	}
	in := h.in.(*gdb.HookUpdateInput)
	return in.Next(h.ctx)
}

// checkRelationConsistent 检查关系是否一致
func (h *hookSaveTenant) checkRelationConsistent(tid, mid, uid any) error {
	var (
		tenantId   = gconv.Int64(tid)
		merchantId = gconv.Int64(mid)
		userId     = gconv.Int64(uid)
	)

	// 非平台身份未提交 tenant_id 时，以上下文租户为校验基准，
	// 避免伪造他租户的 merchant_id/user_id 因基准为 0 而跳过校验。
	if tenantId <= 0 && !contexts.IsCompanyDept(h.ctx) {
		tenantId = contexts.GetTenantId(h.ctx)
	}

	// 存在用户，优先用用户开始检查
	if userId > 0 {
		tr, err := h.getRelation(userId)
		if err != nil {
			return err
		}
		if tenantId > 0 && tr.TenantId != tenantId {
			err = gerror.Newf("租户[%v]与用户[%v]关系不匹配", tenantId, userId)
			return err
		}
		if merchantId > 0 && tr.MerchantId != merchantId {
			err = gerror.Newf("商户[%v]与用户[%v]关系不匹配", merchantId, userId)
			return err
		}
		return nil
	}

	if merchantId > 0 {
		tr, err := h.getRelation(merchantId)
		if err != nil {
			return err
		}
		if tenantId > 0 && tr.TenantId != tenantId {
			err = gerror.Newf("租户[%v]与商户[%v]关系不匹配", tenantId, merchantId)
			return err
		}
		return nil
	}
	return nil
}

// checkRelationSingle 检查单个用户关系
func (h *hookSaveTenant) checkRelationSingle(idx any, relation, limitType string) (err error) {
	id := gconv.Int64(idx)
	if id < 1 {
		return
	}

	ok := false
	tr, err := h.getRelation(id)
	if err != nil {
		return err
	}

	if tr.DeptType != limitType {
		err = gerror.Newf("用户[%v]关系验证不通过,类型身份不匹配[%v != %v]", id, tr.DeptType, limitType)
		return
	}

	relationId := contexts.GetUserId(h.ctx)
	switch relation {
	case consts.DeptTypeTenant:
		// 租户边界以上下文租户ID为准（不再等同于登录者 member.id）
		relationId = contexts.GetTenantId(h.ctx)
		if ok = tr.TenantId == relationId; !ok {
			err = gerror.Newf("%v的租户不是%v", id, relationId)
			return
		}
	case consts.DeptTypeMerchant:
		if ok = tr.MerchantId == relationId; !ok {
			err = gerror.Newf("%v的商户不是%v", id, relationId)
			return
		}
	}
	return
}

// checkTenantBoundary 拒绝非平台身份提交跨租户的 tenant_id
// 平台（company）身份可代租户写入，故不受此限制。
func (h *hookSaveTenant) checkTenantBoundary(data gdb.Map) error {
	if contexts.IsCompanyDept(h.ctx) {
		return nil
	}
	v, ok := data[consts.TenantId]
	if !ok {
		return nil
	}
	submitted := gconv.Int64(v)
	current := contexts.GetTenantId(h.ctx)
	if submitted > 0 && submitted != current {
		return gerror.Newf("不允许跨租户写入：提交租户[%v]与当前租户[%v]不一致", submitted, current)
	}
	return nil
}

// 检查用户关系是否有效
func (h *hookSaveTenant) checkRelation(deptType string, data gdb.Map) (err error) {
	switch deptType {
	// 公司和用户，检查关系是否一致
	case consts.DeptTypeCompany, consts.DeptTypeUser:
		if err = h.checkRelationConsistent(data[consts.TenantId], data[consts.MerchantId], data[consts.UserId]); err != nil {
			return
		}
	// 租户，检查商户和用户是否属于自己
	case consts.DeptTypeTenant:
		if err = h.checkRelationSingle(data[consts.MerchantId], consts.DeptTypeTenant, consts.DeptTypeMerchant); err != nil {
			return
		}
		if err = h.checkRelationSingle(data[consts.UserId], consts.DeptTypeTenant, consts.DeptTypeUser); err != nil {
			return
		}
		// 商户，检查用户是否属于自己
	case consts.DeptTypeMerchant:
		if err = h.checkRelationSingle(data[consts.UserId], consts.DeptTypeMerchant, consts.DeptTypeUser); err != nil {
			return
		}
	}
	return
}

func (h *hookSaveTenant) handle() (result sql.Result, err error) {
	// 回滚开关：关闭后不介入归属字段，等同单租户行为
	if !hgorm.GetTenantConfig(h.ctx).Enable {
		return h.next()
	}

	// P0-04 只读代管写守卫：平台超管代管租户期间，业务写请求一律拒绝。
	// 代管只用于「只读查看」；代租户写入必须走独立的显式代写接口（目标租户、单独授权、审计），
	// 否则新增行会落到平台（tenant_id=0）或误写他租户，且仅靠前端禁用按钮无法防守。
	if contexts.IsImpersonating(h.ctx) {
		return nil, gerror.New("代管租户为只读模式，禁止写入；如需代租户操作请联系平台管理员")
	}

	var (
		update   = make(g.Map) // 无条件覆盖调用方提交值
		defaults = make(g.Map) // 仅在调用方未提供时补齐（平台归属 0）
		fields   = h.getFields()
		memberId = contexts.GetUserId(h.ctx)
		deptType = contexts.GetDeptType(h.ctx)
		tenantId = contexts.GetTenantId(h.ctx)
		tr       *hgorm.TenantRelation
	)

	// 无身份上下文属系统内部调用（登录前写日志、定时任务、队列消费者等），
	// 与 FilterTenant 的处理口径一致：不介入归属字段，记录保持平台归属（tenant_id=0）。
	// 此处若报错会让所有系统写入失败，故放行而非拒绝。
	if memberId == 0 || len(deptType) == 0 {
		return h.next()
	}

	// 非公司类型，加载自己的租户关系，用于重写商户/用户归属
	if !contexts.IsCompanyDept(h.ctx) {
		// 租户ID 以上下文为唯一权威来源，缺失即拒绝写入
		if tenantId <= 0 {
			return nil, gerror.New("当前身份未关联租户，拒绝写入")
		}
		tr, err = h.getRelation(memberId)
		if err != nil {
			return nil, err
		}
	}

	switch deptType {
	// 公司（平台）
	case consts.DeptTypeCompany:
		// 平台数据默认归属平台（tenant_id=0），但**不得覆盖**调用方显式值。
		//
		// 此前该分支为空：平台身份新增租户归属表数据时完全不写 tenant_id，
		// 而多数业务表的 tenant_id 允许 NULL 且无默认值，落库即为 NULL。
		// 随后 FilterTenant 对平台身份按 tenant_id=0 过滤，NULL 不匹配，
		// 于是「提示新增成功但列表看不到，刷新也没有」。
		//
		// 又因为平台的 update 是无条件覆盖语义，这里不能用 update 填充——
		// 平台代租户写入（显式传 tenant_id）必须保留原值。故放入 defaults，
		// 仅在数据缺失时补 0。
		if gstr.InArray(fields, consts.TenantId) {
			defaults[consts.TenantId] = consts.PlatformTenantId
		}

		// 租户
	case consts.DeptTypeTenant:
		if gstr.InArray(fields, consts.TenantId) {
			update[consts.TenantId] = tenantId
		}

		// 商户
	case consts.DeptTypeMerchant:
		if gstr.InArray(fields, consts.TenantId) {
			update[consts.TenantId] = tenantId
		}
		if gstr.InArray(fields, consts.MerchantId) {
			update[consts.MerchantId] = tr.MerchantId
		}

		// 用户
	case consts.DeptTypeUser:
		if gstr.InArray(fields, consts.TenantId) {
			update[consts.TenantId] = tenantId
		}
		if gstr.InArray(fields, consts.MerchantId) {
			update[consts.MerchantId] = tr.MerchantId
		}
		if gstr.InArray(fields, consts.UserId) {
			update[consts.UserId] = tr.UserId
		}
	default:
		err = gerror.Newf("当前用户部门类型[%v] 找到有效的hook，请检查！", deptType)
		return nil, err
	}

	switch value := h.getData().(type) {
	case gdb.List:
		for i, data := range value {
			if err = h.checkTenantBoundary(data); err != nil {
				return nil, err
			}
			if err = h.checkRelation(deptType, data); err != nil {
				return nil, err
			}
			if h.isNewRecord {
				applyMapDefaults(data, defaults)
			}
			for k, v := range update {
				data[k] = v
			}
			value[i] = data
		}
		h.setData(value)
	case gdb.Map:
		if err = h.checkTenantBoundary(value); err != nil {
			return nil, err
		}
		if err = h.checkRelation(deptType, value); err != nil {
			return nil, err
		}
		if h.isNewRecord {
			applyMapDefaults(value, defaults)
		}
		for k, v := range update {
			value[k] = v
		}
		h.setData(value)
	}
	return h.next()
}

// applyMapDefaults 只在 data 未提供该键（或值为 nil/空）时补默认值。
//
// 用于平台身份的归属兜底：平台新增租户归属表数据时若未显式指定 tenant_id，
// 补 0 使其归属平台；若调用方已显式指定（平台代租户写入），保持原值。
func applyMapDefaults(data gdb.Map, defaults g.Map) {
	for k, v := range defaults {
		if cur, ok := data[k]; !ok || cur == nil || gconv.String(cur) == "" {
			data[k] = v
		}
	}
}
