package admin

import (
	"context"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"hotgo/internal/consts"
	_ "hotgo/internal/logic/admin"
	"hotgo/internal/model"
	"hotgo/internal/service"
)

func TestMonitorOfflineRequiresPlatformSuper(t *testing.T) {
	ctx := context.WithValue(context.Background(), consts.ContextHTTPKey, &model.Context{Data: g.Map{}})
	if err := service.AdminSite().BindUserContext(ctx, &model.Identity{Id: 3, App: consts.AppAdmin, LoginAt: gtime.Now()}); err != nil {
		t.Fatalf("绑定普通平台管理员失败: %v", err)
	}
	if err := requireMonitorOfflineSuper(ctx); err == nil {
		t.Fatal("普通平台管理员不得强制用户或服务下线")
	}
}
