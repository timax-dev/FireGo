// Package admin
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package admin

import (
	"context"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"hotgo/internal/dao"
	"hotgo/internal/library/hgorm"
	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/model/entity"
	"hotgo/internal/service"
)

type sAdminMemberPost struct{}

func NewAdminMemberPost() *sAdminMemberPost {
	return &sAdminMemberPost{}
}

func init() {
	service.RegisterAdminMemberPost(NewAdminMemberPost())
}

// Model 成员岗位关联ORM模型，统一经 handler.Model 入口
func (s *sAdminMemberPost) Model(ctx context.Context, option ...*handler.Option) *gdb.Model {
	return handler.Model(dao.AdminMemberPost.Ctx(ctx), option...)
}

// UpdatePostIds 更新用户岗位
func (s *sAdminMemberPost) UpdatePostIds(ctx context.Context, memberId int64, postIds []int64) (err error) {
	// P3：关联行的租户归属以【目标成员】为准，而非操作者上下文。
	// 平台管理员可代租户维护成员岗位，若按操作者上下文取租户会错写成平台归属(0)。
	// GetTenantRelation 走平台级查询，不受租户过滤影响，可读到任意成员的归属。
	tr, err := hgorm.GetTenantRelation(ctx, memberId)
	if err != nil {
		return gerror.Wrap(err, "获取成员租户归属失败，请稍后重试！")
	}
	if tr == nil {
		return gerror.New("成员不存在，无法维护岗位归属")
	}

	// 岗位关联表按成员批量清理：0 行合法（该成员原本没有岗位）。
	if _, err = s.Model(ctx).Where(dao.AdminMemberPost.Columns().MemberId, memberId).Delete(); err != nil {
		err = gerror.Wrap(err, "清理用户旧岗位数据失败，请稍后重试！")
		return
	}

	for i := 0; i < len(postIds); i++ {
		// 显式赋值目标成员租户：平台身份下 SaveTenant 不重写归属，且归属主体
		// （目标成员）可能≠上下文操作者，不能依赖自动填充。
		_, err = s.Model(ctx).OmitEmptyData().Insert(entity.AdminMemberPost{
			MemberId: memberId,
			PostId:   postIds[i],
			TenantId: tr.TenantId,
		})
		if err != nil {
			err = gerror.Wrap(err, "加入用户岗位数据失败，请稍后重试！")
			return err
		}
	}
	return
}
