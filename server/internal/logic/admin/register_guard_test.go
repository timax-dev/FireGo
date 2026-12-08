// 自助注册关闭测试（P0-11 验收）
//
// 运行：server 目录下 go test ./internal/logic/admin/ -run TestRegisterGuard -v
//
// 直接验证 assertRegisterAllowed（不触发后续配置/验证码读取）：
//   - 多租户部署（multiTenant.enable=true）：拒绝并给出明确提示；
//   - 单租户专用部署（multiTenant.enable=false）：放行到后续开关校验。
//
// 运行时 Register 会先调用本守卫；端到端注册入口被拒由集成环境验证。
package admin

import (
	"context"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"

	"hotgo/internal/consts"
	"hotgo/internal/library/hgorm"
	"hotgo/internal/model"
)

func regCtx() context.Context {
	return context.WithValue(context.Background(), consts.ContextHTTPKey, &model.Context{Data: g.Map{}})
}

func regSetCfg(t *testing.T, key string, val any) {
	if err := g.Cfg().GetAdapter().(*gcfg.AdapterFile).Set(key, val); err != nil {
		t.Fatalf("设置配置 %s 失败: %+v", key, err)
	}
}

func TestRegisterGuard(t *testing.T) {
	ctx := regCtx()
	orig := hgorm.GetTenantConfig(ctx).Enable
	t.Cleanup(func() { regSetCfg(t, "multiTenant.enable", orig) })

	s := NewAdminSite()

	// 多租户部署：拒绝
	regSetCfg(t, "multiTenant.enable", true)
	err := s.assertRegisterAllowed(ctx)
	if err == nil {
		t.Fatal("多租户部署下自助注册必须被拒绝")
	}
	if !strings.Contains(err.Error(), "多租户") || !strings.Contains(err.Error(), "已关闭自助注册") {
		t.Errorf("拒绝提示应明确说明多租户关闭注册，实际: %v", err)
	}

	// 单租户专用部署：放行
	regSetCfg(t, "multiTenant.enable", false)
	if err := s.assertRegisterAllowed(ctx); err != nil {
		t.Errorf("单租户部署不应被多租户守卫拦截: %v", err)
	}
}
