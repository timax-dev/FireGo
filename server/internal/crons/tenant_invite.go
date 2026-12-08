// Package crons — 租户邀请过期任务（补齐状态机出口）。
//
// 背景：开通租户支持两阶段（requireAcceptance=true）——租户建为 pending + 停用，
// 邀请 pending，等受邀人凭令牌接受后才 active。状态机的过期/取消分支（ExpireInvite /
// CancelInvite）此前没有任何调用方：既无定时任务、也无接口。结果是邀请一旦过期，
// 租户会永久停留在 pending + 停用（成员无法登录、平台也无法重新开通），成为悬挂状态。
//
// 本任务按固定节奏扫描已过期且仍 pending 的邀请，逐条走 ExpireInvite，
// 使 邀请→expired 与 租户→expired+停用 的迁移真正可达。
package crons

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"hotgo/internal/dao"
	"hotgo/internal/library/cron"
	"hotgo/internal/service"
)

func init() {
	cron.Register(TenantInviteExpire)
}

// TenantInviteExpire 过期未接受的租户开通邀请
var TenantInviteExpire = &cTenantInviteExpire{name: "tenant_invite_expire"}

type cTenantInviteExpire struct {
	name string
}

func (c *cTenantInviteExpire) GetName() string {
	return c.name
}

// batchSize 单轮最多处理的邀请数，避免一次拉取过多影响其他任务。
const batchSize = 200

// Execute 执行任务
//
// 归属说明：扫描与状态迁移都是平台级系统操作，cron 上下文已声明「全租户」SystemScope，
// 因此不受租户过滤裁剪（邀请表本身不含 tenant_id，属平台级流程数据）。
func (c *cTenantInviteExpire) Execute(ctx context.Context, parser *cron.Parser) (err error) {
	cols := dao.AdminTenantInvite.Columns()

	type pendingInvite struct {
		Id       int64 `orm:"id"`
		TenantId int64 `orm:"tenant_id"`
	}
	var rows []*pendingInvite
	if err = g.DB().Model(dao.AdminTenantInvite.Table()).Safe().Ctx(ctx).
		Fields(cols.Id, cols.TenantId).
		Where(cols.Status, "pending").
		WhereLTE(cols.ExpireAt, gtime.Now()).
		Limit(batchSize).
		Scan(&rows); err != nil {
		g.Log().Warningf(ctx, "tenant_invite_expire 查询待过期邀请失败: %+v", err)
		return
	}
	if len(rows) == 0 {
		return
	}

	ok, failed := 0, 0
	for _, v := range rows {
		if v.TenantId <= 0 {
			failed++
			continue
		}
		if e := service.SysTenant().ExpireInvite(ctx, v.Id, v.TenantId); e != nil {
			// 单条失败（并发已被接受/取消等）不影响其余邀请
			g.Log().Warningf(ctx, "tenant_invite_expire 过期邀请失败 inviteId:%v tenantId:%v err:%+v",
				v.Id, v.TenantId, e)
			failed++
			continue
		}
		ok++
	}

	parser.Logger.Infof(ctx, "tenant_invite_expire 完成：过期成功 %d 条，跳过/失败 %d 条", ok, failed)
	return
}
