// Package admin
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package admin

import (
	"context"
	"fmt"
	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm"
	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/adminin"
	"hotgo/internal/model/input/form"
	"hotgo/internal/service"
	"hotgo/internal/websocket"
	"hotgo/utility/simple"
	"hotgo/utility/validate"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

type sAdminNotice struct{}

func NewAdminNotice() *sAdminNotice {
	return &sAdminNotice{}
}

func init() {
	service.RegisterAdminNotice(NewAdminNotice())
}

// Model Orm模型
func (s *sAdminNotice) Model(ctx context.Context, option ...*handler.Option) *gdb.Model {
	return handler.Model(dao.AdminNotice.Ctx(ctx), option...)
}

// applyNoticeVisible 追加公告可见范围：本租户 + 平台（tenant_id=0）。
// 平台公告面向全部租户发布，不能按本租户严格过滤，否则租户用户会丢失平台公告；
// 与 messageIds 同口径。平台身份跨租户可见不追加条件；非平台缺租户则 fail-closed。
// col 为限定后的租户列名（如 "tenant_id" 或别名 "nr.tenant_id"）。
// 调用方需配合 SkipFilterTenant:true 使用，避免默认租户过滤叠加导致平台公告被裁剪。
func applyNoticeVisible(ctx context.Context, m *gdb.Model, col string) *gdb.Model {
	if contexts.IsCompanyDept(ctx) {
		return m
	}
	tenantId := contexts.GetTenantId(ctx)
	if tenantId <= 0 {
		return m.Where("1=0")
	}
	return m.WhereIn(col, []int64{consts.PlatformTenantId, tenantId})
}

// Delete 删除
//
// 必须检查影响行数：s.Model 已带租户过滤，越权目标会命中 0 行。
// 若不校验，删除他租户公告会「返回成功但什么也没删」，调用方误以为操作生效。
func (s *sAdminNotice) Delete(ctx context.Context, in *adminin.NoticeDeleteInp) (err error) {
	n, err := s.Model(ctx).Where("id", in.Id).Delete()
	if err != nil {
		return err
	}
	if aff, _ := n.RowsAffected(); aff != 1 {
		return gerror.New("公告不存在或无权操作")
	}
	return nil
}

// Edit 修改/新增
func (s *sAdminNotice) Edit(ctx context.Context, in *adminin.NoticeEditInp) (err error) {
	var member = contexts.GetUser(ctx)
	if member == nil {
		err = gerror.New("获取用户信息失败！")
		return
	}

	if in.Title == "" {
		err = gerror.New("标题不能为空")
		return
	}

	if in.Content == "" {
		err = gerror.New("请输入消息内容")
		return
	}

	if in.Type == consts.NoticeTypeLetter && len(in.Receiver) == 0 {
		err = gerror.New("私信类型必须选择接收人")
		return
	}

	// 检查选项接收人是否合法
	if in.Type == consts.NoticeTypeLetter {
		count, _ := handler.Model(dao.AdminMember.Ctx(ctx)).Handler(handler.FilterAuthWithField("id")).WhereIn("id", in.Receiver).Count()
		if count != len(in.Receiver) {
			err = gerror.New("接收人不合法")
			return
		}
		in.SenderAvatar = member.Avatar
	}

	// 修改
	if in.Id > 0 {
		in.UpdatedBy = member.Id
		n, e := s.Model(ctx).Where("id", in.Id).Data(in).Update()
		if e != nil {
			err = gerror.Wrap(e, consts.ErrorORM)
			return err
		}
		// 同样必须校验影响行数：跨租户目标命中 0 行却返回成功，
		// 会让调用方误以为改成功（实测租户 B 改租户 A 的公告即如此）。
		if aff, _ := n.RowsAffected(); aff != 1 {
			return gerror.New("公告不存在或无权操作")
		}
		return nil
	}

	// 新增
	in.CreatedBy = member.Id
	in.CreatedAt = gtime.Now()
	in.Id, err = s.Model(ctx, &handler.Option{FilterAuth: false}).Data(in).OmitEmptyData().InsertAndGetId()
	if err != nil {
		err = gerror.Wrap(err, consts.ErrorORM)
		return err
	}

	// 推送通知
	response := &websocket.WResponse{
		Event: "notice",
		Data:  in,
	}
	simple.SafeGoDetached(ctx, func(ctx context.Context) {
		// 隔离要求（实测曾泄漏）：公告/通知必须按「发布者租户」投递。
		// 原实现用 SendToAll 广播给全部在线连接，导致租户 A 发的公告
		// 连标题带内容直接推给了租户 B 的所有用户。
		var senderTenant int64
		if u := contexts.GetUser(ctx); u != nil {
			senderTenant = u.TenantId
		}
		if in.Type == consts.NoticeTypeLetter {
			// 私信：只发给同租户的接收人（TenantID 参与过滤）
			for _, receiverId := range in.Receiver {
				websocket.SendToUserInTenant(senderTenant, receiverId, response)
			}
			return
		}
		// 平台公告（tenant_id=0）只推平台在线用户；租户公告只推本租户用户。
		websocket.SendToTenant(senderTenant, response)
	})
	return
}

// Status 更新部门状态
func (s *sAdminNotice) Status(ctx context.Context, in *adminin.NoticeStatusInp) (err error) {
	if in.Id <= 0 {
		err = gerror.New("ID不能为空")
		return
	}

	if in.Status <= 0 {
		err = gerror.New("状态不能为空")
		return
	}

	if !validate.InSlice(consts.StatusSlice, in.Status) {
		err = gerror.New("状态不正确")
		return
	}

	// 修改
	n, err := s.Model(ctx).Where("id", in.Id).Data("status", in.Status).Update()
	if err != nil {
		return err
	}
	return hgorm.AssertAffected(n, "公告不存在或无权操作")
}

// MaxSort 最大排序
func (s *sAdminNotice) MaxSort(ctx context.Context, in *adminin.NoticeMaxSortInp) (res *adminin.NoticeMaxSortModel, err error) {
	if err = s.Model(ctx, &handler.Option{FilterAuth: false}).Order("sort desc").Scan(&res); err != nil {
		return
	}

	if res == nil {
		res = new(adminin.NoticeMaxSortModel)
	}

	res.Sort = form.DefaultMaxSort(res.Sort)
	return
}

// View 获取指定字典类型信息
func (s *sAdminNotice) View(ctx context.Context, in *adminin.NoticeViewInp) (res *adminin.NoticeViewModel, err error) {
	if err = s.Model(ctx).Where("id", in.Id).Scan(&res); err != nil {
		err = gerror.Wrap(err, consts.ErrorORM)
		return nil, err
	}

	return res, nil
}

// api列表 不需要登陆
func (s *sAdminNotice) ApiList(ctx context.Context, in *adminin.NoticeListInp) (list []*adminin.NoticeViewModel, totalCount int, err error) {

	mod := s.Model(ctx)

	if in.Title != "" {
		mod = mod.WhereLike("title", "%"+in.Title+"%")
	}

	if in.Content != "" {
		mod = mod.WhereLike("content", "%"+in.Content+"%")
	}

	if in.Type > 0 {
		mod = mod.Where("type", in.Type)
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

	if err = mod.Page(in.Page, in.PerPage).Order("id desc").Scan(&list); err != nil {
		err = gerror.Wrap(err, consts.ErrorORM)
		return list, totalCount, err
	}

	return list, totalCount, err
}

// List 获取列表
func (s *sAdminNotice) List(ctx context.Context, in *adminin.NoticeListInp) (list []*adminin.NoticeListModel, totalCount int, err error) {
	var memberId = contexts.GetUserId(ctx)
	if memberId <= 0 {
		err = gerror.New("获取用户信息失败！")
		return
	}

	mod := s.Model(ctx)

	if in.Title != "" {
		mod = mod.WhereLike("title", "%"+in.Title+"%")
	}

	if in.Content != "" {
		mod = mod.WhereLike("content", "%"+in.Content+"%")
	}

	if in.Type > 0 {
		mod = mod.Where("type", in.Type)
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

	if err = mod.Page(in.Page, in.PerPage).Order("id desc").Scan(&list); err != nil {
		err = gerror.Wrap(err, consts.ErrorORM)
		return list, totalCount, err
	}

	for _, v := range list {
		// 接收人头像组
		if v.Type == consts.NoticeTypeLetter {
			err = handler.Model(dao.AdminMember.Ctx(ctx)).
				Fields(fmt.Sprintf("%s as name,%s as src", dao.AdminMember.Columns().RealName, dao.AdminMember.Columns().Avatar)).
				WhereIn(dao.AdminMember.Columns().Id, v.Receiver.Var().Int64s()).
				Scan(&v.ReceiverGroup)
			if err != nil {
				return
			}
		}

		if g.IsNil(v.ReceiverGroup) || len(v.ReceiverGroup) == 0 {
			v.ReceiverGroup = make([]form.AvatarGroup, 0)
		}

		// 阅读次数（聚合全部阅读者，含平台阅读者，故用可见范围而非本租户严格过滤）
		v.ReadCount, err = applyNoticeVisible(ctx,
			handler.Model(dao.AdminNoticeRead.Ctx(ctx), &handler.Option{FilterAuth: false, SkipFilterTenant: true}),
			"tenant_id").Where("notice_id", v.Id).Sum("clicks")
		if err != nil {
			return
		}
	}
	return list, totalCount, err
}

// PullMessages 拉取未读消息列表
func (s *sAdminNotice) PullMessages(ctx context.Context, in *adminin.PullMessagesInp) (res *adminin.PullMessagesModel, err error) {
	var memberId = contexts.GetUserId(ctx)
	if memberId <= 0 {
		err = gerror.New("获取用户信息失败！")
		return
	}

	messageIds, err := s.messageIds(ctx, memberId)
	if err != nil {
		return
	}

	res = new(adminin.PullMessagesModel)
	unread, err := s.UnreadCount(ctx, &adminin.NoticeUnreadCountInp{MemberId: memberId, MessageIds: messageIds})
	if err != nil {
		return
	}

	if unread != nil {
		res.NoticeUnreadCountModel = unread
	}

	limit := in.Limit
	if limit <= 0 {
		limit = 100
	}
	if err = applyNoticeVisible(ctx,
		s.Model(ctx, &handler.Option{FilterAuth: false, SkipFilterTenant: true}),
		dao.AdminNotice.Columns().TenantId).
		WhereIn("id", messageIds).Limit(limit).Order("id desc").Scan(&res.List); err != nil {
		err = gerror.Wrap(err, consts.ErrorORM)
		return
	}

	for _, v := range res.List {
		count, _ := handler.Model(dao.AdminNoticeRead.Ctx(ctx), &handler.Option{FilterAuth: false}).Where(dao.AdminNoticeRead.Columns().NoticeId, v.Id).Where(dao.AdminNoticeRead.Columns().MemberId, memberId).Count()
		if count > 0 {
			v.IsRead = true
		}

		if v.Type == consts.NoticeTypeLetter {
			// 发送人头像属跨租户展示信息（平台公告发送人为平台成员），保持直连，与 FillMemberInfo 同口径。
			val, err := dao.AdminMember.Ctx(ctx).Fields(dao.AdminMember.Columns().Avatar).Where(dao.AdminMember.Columns().Id, v.CreatedBy).Value()
			if err == nil {
				v.SenderAvatar = val.String()
			}
		}
	}
	return
}

// UnreadCount 获取所有类型消息的未读数量
func (s *sAdminNotice) UnreadCount(ctx context.Context, in *adminin.NoticeUnreadCountInp) (res *adminin.NoticeUnreadCountModel, err error) {
	if in.MemberId <= 0 {
		if in.MemberId = contexts.GetUserId(ctx); in.MemberId <= 0 {
			err = gerror.New("获取用户信息失败！")
			return
		}
	}

	if len(in.MessageIds) == 0 {
		in.MessageIds, err = s.messageIds(ctx, in.MemberId)
		if err != nil {
			return
		}

		if len(in.MessageIds) == 0 {
			return
		}
	}

	stat := func(t int) (count int) {
		all, err := applyNoticeVisible(ctx,
			s.Model(ctx, &handler.Option{FilterAuth: false, SkipFilterTenant: true}), "nr.tenant_id").As("nr").
			Where("type", t).
			WhereIn("id", in.MessageIds).
			Count()
		if err != nil {
			g.Log().Infof(ctx, "UnreadCount stat err:%+v", err)
			return
		}

		if all == 0 {
			return
		}

		read, err := applyNoticeVisible(ctx,
			handler.Model(dao.AdminNoticeRead.Ctx(ctx), &handler.Option{FilterAuth: false, SkipFilterTenant: true}), "nr.tenant_id").As("nr").
			LeftJoin("admin_notice n", "nr.notice_id=n.id").
			Where("n.type", t).
			WhereIn("n.id", in.MessageIds).
			Where("nr.member_id", in.MemberId).
			Count()
		if err != nil {
			g.Log().Infof(ctx, "UnreadCount stat2 err:%+v", err)
			return
		}
		count = all - read
		return
	}

	res = new(adminin.NoticeUnreadCountModel)
	res.NotifyCount = stat(consts.NoticeTypeNotify)
	res.NoticeCount = stat(consts.NoticeTypeNotice)
	res.LetterCount = stat(consts.NoticeTypeLetter)
	return
}

// messageIds 获取我的消息所有的消息ID
func (s *sAdminNotice) messageIds(ctx context.Context, memberId int64) (ids []int64, err error) {
	// HotGo 支持 MySQL、PostgreSQL、SQLite，收件人在 Go 里过滤，不依赖某种库的 JSON 语法
	type messageRow struct {
		Id       int64       `orm:"id"`
		Type     int64       `orm:"type"`
		Receiver *gjson.Json `orm:"receiver"`
	}

	var rows []messageRow
	// 公告按发布范围隔离：本租户公告 + 平台公告（tenant_id=0）。
	// 平台公告面向全部租户发布，私信继续由下方 Go 侧收件人判定过滤，
	// 因此这里显式跳过默认租户过滤并自行限定可见范围，避免租户用户丢失平台公告。
	mod := s.Model(ctx, &handler.Option{FilterAuth: false, SkipFilterTenant: true}).
		Fields(dao.AdminNotice.Columns().Id, dao.AdminNotice.Columns().Type, dao.AdminNotice.Columns().Receiver).
		Where(dao.AdminNotice.Columns().Status, consts.StatusEnabled).
		WhereIn(dao.AdminNotice.Columns().Type, []int{consts.NoticeTypeNotify, consts.NoticeTypeNotice, consts.NoticeTypeLetter})

	if !contexts.IsCompanyDept(ctx) {
		tenantId := contexts.GetTenantId(ctx)
		if tenantId <= 0 {
			return nil, gerror.New("当前身份未关联租户，拒绝读取公告")
		}
		mod = mod.WhereIn(dao.AdminNotice.Columns().TenantId, []int64{consts.PlatformTenantId, tenantId})
	}

	err = mod.Scan(&rows)
	if err != nil {
		err = gerror.Wrap(err, "获取我的消息失败！")
		return
	}

	for _, row := range rows {
		if row.Type == consts.NoticeTypeLetter {
			if row.Receiver == nil || !validate.InSlice(row.Receiver.Var().Int64s(), memberId) {
				continue
			}
		}
		ids = append(ids, row.Id)
	}
	return
}

// UpRead 更新已读
func (s *sAdminNotice) UpRead(ctx context.Context, in *adminin.NoticeUpReadInp) (err error) {
	var (
		data     *entity.AdminNotice
		memberId = contexts.GetUserId(ctx)
	)

	if memberId <= 0 {
		err = gerror.New("获取用户信息失败！")
		return
	}

	if err = applyNoticeVisible(ctx,
		s.Model(ctx, &handler.Option{FilterAuth: false, SkipFilterTenant: true}), "tenant_id").Where("id", in.Id).Scan(&data); err != nil {
		err = gerror.Wrap(err, consts.ErrorORM)
		return
	}

	if data == nil {
		return gerror.New("公告不存在")
	}
	return s.updatedReadClicks(ctx, in.Id, memberId)
}

// ReadAll 已读全部
func (s *sAdminNotice) ReadAll(ctx context.Context, in *adminin.NoticeReadAllInp) (err error) {
	var memberId = contexts.GetUserId(ctx)
	if memberId <= 0 {
		err = gerror.New("获取用户信息失败！")
		return
	}

	allMessageIds, err := s.messageIds(ctx, memberId)
	if err != nil {
		return
	}

	if len(allMessageIds) == 0 {
		return
	}

	array, err := applyNoticeVisible(ctx,
		s.Model(ctx, &handler.Option{FilterAuth: false, SkipFilterTenant: true}), "tenant_id").
		Fields("id").
		Where("type", in.Type).
		WhereIn("id", allMessageIds).
		Array()
	if err != nil {
		return
	}

	var messageIds []int64
	for _, v := range array {
		messageIds = append(messageIds, v.Int64())
	}

	array, err = applyNoticeVisible(ctx,
		handler.Model(dao.AdminNoticeRead.Ctx(ctx), &handler.Option{FilterAuth: false, SkipFilterTenant: true}), "nr.tenant_id").As("nr").
		Fields("nr.notice_id").
		LeftJoin("admin_notice n", "nr.notice_id=n.id").
		Where("n.type", in.Type).
		WhereIn("n.id", messageIds).
		Where("nr.member_id", memberId).
		Array()
	if err != nil {
		return
	}

	var readIds []int64
	for _, v := range array {
		readIds = append(readIds, v.Int64())
	}

	for _, messageId := range messageIds {
		if !validate.InSlice(readIds, messageId) {
			if err = s.updatedReadClicks(ctx, messageId, memberId); err != nil {
				return
			}
		}
	}
	return
}

// updatedReadClicks 更新公告已读次数
func (s *sAdminNotice) updatedReadClicks(ctx context.Context, noticeId, memberId int64) (err error) {
	var models *entity.AdminNoticeRead
	err = handler.Model(dao.AdminNoticeRead.Ctx(ctx), &handler.Option{FilterAuth: false}).
		Where(dao.AdminNoticeRead.Columns().NoticeId, noticeId).
		Where(dao.AdminNoticeRead.Columns().MemberId, memberId).
		Scan(&models)
	if err != nil {
		return
	}

	if models == nil {
		// 已读记录归属阅读者租户（memberId 即当前登录者），显式写入，
		// 避免平台身份或系统上下文下 SaveTenant 不填充而落到 tenant_id=0。
		_, err = handler.Model(dao.AdminNoticeRead.Ctx(ctx), &handler.Option{FilterAuth: false}).
			Data(entity.AdminNoticeRead{NoticeId: noticeId, MemberId: memberId, TenantId: contexts.GetTenantId(ctx)}).OmitEmptyData().Insert()
		return
	}
	_, err = handler.Model(dao.AdminNoticeRead.Ctx(ctx), &handler.Option{FilterAuth: false}).Where(dao.AdminNoticeRead.Columns().Id, models.Id).Increment(dao.AdminNoticeRead.Columns().Clicks, 1)
	return
}

// MessageList 我的消息列表
func (s *sAdminNotice) MessageList(ctx context.Context, in *adminin.NoticeMessageListInp) (list []*adminin.NoticeMessageListModel, totalCount int, err error) {
	var memberId = contexts.GetUserId(ctx)
	if memberId <= 0 {
		err = gerror.New("获取用户信息失败！")
		return
	}

	allMessageIds, err := s.messageIds(ctx, memberId)
	if err != nil {
		return
	}

	if len(allMessageIds) == 0 {
		return
	}

	mod := applyNoticeVisible(ctx,
		s.Model(ctx, &handler.Option{FilterAuth: false, SkipFilterTenant: true}),
		dao.AdminNotice.Columns().TenantId).WhereIn("id", allMessageIds).Where("type", in.Type)
	totalCount, err = mod.Count()
	if err != nil {
		err = gerror.Wrap(err, consts.ErrorORM)
		return
	}

	if totalCount == 0 {
		return
	}

	if err = mod.Page(in.Page, in.PerPage).Order("id desc").Scan(&list); err != nil {
		err = gerror.Wrap(err, consts.ErrorORM)
		return
	}

	for _, v := range list {
		count, _ := handler.Model(dao.AdminNoticeRead.Ctx(ctx), &handler.Option{FilterAuth: false}).Where(dao.AdminNoticeRead.Columns().NoticeId, v.Id).Where(dao.AdminNoticeRead.Columns().MemberId, memberId).Count()
		if count > 0 {
			v.IsRead = true
		}

		if v.Type == consts.NoticeTypeLetter {
			// 发送人头像属跨租户展示信息，保持直连（同 PullMessages）。
			val, err := dao.AdminMember.Ctx(ctx).Fields(dao.AdminMember.Columns().Avatar).Where(dao.AdminMember.Columns().Id, v.CreatedBy).Value()
			if err == nil {
				v.SenderAvatar = val.String()
			}
		}
	}
	return
}
