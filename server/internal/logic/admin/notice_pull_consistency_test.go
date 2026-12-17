package admin

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"

	"hotgo/internal/consts"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/adminin"
	"hotgo/internal/model/input/form"
	"hotgo/internal/service"
)

// TestNoticePullMessagesPlatformVisibleConsistency 回归：租户消息角标统计与下拉列表/消息列表数据源一致。
// 平台公告(tenant_id=0)应对租户可见；此前角标统计包含平台公告，但列表查询被默认租户过滤裁掉，
// 导致“角标有数字、Tab 列表为空”的不一致。
func TestNoticePullMessagesPlatformVisibleConsistency(t *testing.T) {
	dbName := g.DB().GetConfig().Name
	if !strings.Contains(dbName, "verify") && !strings.Contains(dbName, "test") {
		t.Fatalf("公告消息一致性测试只允许 verify/test 数据库，当前 db=%q", dbName)
	}

	plat := fwPlatCtx()
	service.AdminMember().LoadSuperAdmin(plat)
	title := fmt.Sprintf("zzfw_platform_notice_%d", time.Now().UnixNano())
	if err := service.AdminNotice().Edit(plat, &adminin.NoticeEditInp{
		AdminNotice: entity.AdminNotice{
			Title: title, Content: "平台公告列表一致性测试", Type: consts.NoticeTypeNotify,
			Status: consts.StatusEnabled, Sort: 1,
		},
	}); err != nil {
		t.Fatalf("创建平台公告失败: %v", err)
	}
	nv, _ := g.DB().Model("hg_admin_notice").Ctx(plat).Fields("id").Where("title", title).Value()
	noticeId := nv.Int64()
	t.Cleanup(func() {
		if noticeId > 0 {
			_, _ = g.DB().Model("hg_admin_notice").Ctx(plat).Unscoped().WherePri(noticeId).Delete()
		}
	})

	tenantCtx := fwCtx(t, 8)
	res, err := service.AdminNotice().PullMessages(tenantCtx, &adminin.PullMessagesInp{Limit: 100})
	if err != nil {
		t.Fatalf("拉取消息失败: %v", err)
	}
	foundInList := false
	listUnread := map[int64]int{}
	for _, row := range res.List {
		if row == nil {
			continue
		}
		if row.Title == title {
			foundInList = true
		}
		if !row.IsRead {
			listUnread[row.Type]++
		}
	}
	if !foundInList {
		t.Fatalf("平台公告未出现在租户下拉消息列表: counts=%d/%d/%d list=%d",
			res.NotifyCount, res.NoticeCount, res.LetterCount, len(res.List))
	}
	if res.NotifyCount != listUnread[consts.NoticeTypeNotify] ||
		res.NoticeCount != listUnread[consts.NoticeTypeNotice] ||
		res.LetterCount != listUnread[consts.NoticeTypeLetter] {
		t.Fatalf("角标未读数与列表未读数不一致: counts=%d/%d/%d list=%d/%d/%d",
			res.NotifyCount, res.NoticeCount, res.LetterCount,
			listUnread[consts.NoticeTypeNotify], listUnread[consts.NoticeTypeNotice], listUnread[consts.NoticeTypeLetter])
	}

	msgList, total, err := service.AdminNotice().MessageList(tenantCtx, &adminin.NoticeMessageListInp{
		PageReq: form.PageReq{Page: 1, PerPage: 100},
		Type:    consts.NoticeTypeNotify,
	})
	if err != nil {
		t.Fatalf("查询我的消息列表失败: %v", err)
	}
	foundInMessageList := false
	for _, row := range msgList {
		if row != nil && row.Title == title {
			foundInMessageList = true
		}
	}
	if !foundInMessageList || total <= 0 {
		t.Fatalf("平台公告未出现在我的消息列表: found=%v total=%d", foundInMessageList, total)
	}
}
