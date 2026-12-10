package websocket

import (
	"context"
	"fmt"
	"strings"
	"testing"

	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"
	"github.com/gogf/gf/v2/frame/g"

	"hotgo/internal/consts"
	"hotgo/internal/library/addons"
)

const addonRuntimeWSModule = "ws_runtime_guard"

type addonRuntimeWSTestModule struct {
	skeleton *addons.Skeleton
	ctx      context.Context
}

func (m *addonRuntimeWSTestModule) Start(option *addons.Option) error { return nil }
func (m *addonRuntimeWSTestModule) Stop() error                       { return nil }
func (m *addonRuntimeWSTestModule) Ctx() context.Context              { return m.ctx }
func (m *addonRuntimeWSTestModule) GetSkeleton() *addons.Skeleton     { return m.skeleton }
func (m *addonRuntimeWSTestModule) Install(context.Context) error     { return nil }
func (m *addonRuntimeWSTestModule) Upgrade(context.Context) error     { return nil }
func (m *addonRuntimeWSTestModule) UnInstall(context.Context) error   { return nil }

func requireAddonRuntimeWSVerifyDB(t *testing.T) {
	t.Helper()
	name := g.DB().GetConfig().Name
	if !strings.Contains(name, "verify") && !strings.Contains(name, "test") {
		t.Fatalf("WebSocket 运行期写库测试只允许 verify/test 数据库，当前 db=%q", name)
	}
}

func addonRuntimeWSCheck(t *testing.T, name string, ok bool, detail string) {
	t.Helper()
	if ok {
		t.Logf("  [PASS] %-52s %s", name, detail)
		return
	}
	t.Errorf("  [FAIL] %-52s %s", name, detail)
}

func TestExtractAddonNameFromEvent(t *testing.T) {
	tests := []struct {
		event string
		want  string
	}{
		{event: "admin/addons/hgexample/testMessage", want: "hgexample"},
		{event: "addons/hgexample/testMessage", want: "hgexample"},
		{event: "/admin/addons/hgexample/test/extra", want: "hgexample"},
		{event: "admin/addons/hgexample", want: ""},
		{event: "admin/addons/", want: ""},
		{event: "admin/other/hgexample/testMessage", want: ""},
		{event: "api/addons/hgexample/testMessage", want: ""},
		{event: "hgexample/testMessage", want: ""},
		{event: "", want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.event, func(t *testing.T) {
			got := extractAddonNameFromEvent(tt.event)
			addonRuntimeWSCheck(t, "WS事件解析 "+tt.event, got == tt.want, fmt.Sprintf("got=%q want=%q", got, tt.want))
		})
	}
}

func TestAddonRuntimeWebSocketGuard(t *testing.T) {
	requireAddonRuntimeWSVerifyDB(t)
	ctx := context.Background()
	module := &addonRuntimeWSTestModule{
		skeleton: &addons.Skeleton{Name: addonRuntimeWSModule, Label: "WS运行期守卫", Scope: consts.ModuleScopeTenant},
		ctx:      ctx,
	}
	addons.RegisterModule(module)
	cleanup := func() {
		_, _ = addons.GetModel(context.Background()).Where("name", addonRuntimeWSModule).Delete()
		addons.InvalidateModuleEnabledCache(context.Background(), addonRuntimeWSModule)
	}
	cleanup()
	t.Cleanup(cleanup)
	if err := addons.SetRuntimeStatus(ctx, module, consts.AddonsInstallStatusUn); err != nil {
		t.Fatalf("写入 WS 停用夹具失败: %v", err)
	}
	addons.InvalidateModuleEnabledCache(ctx, addonRuntimeWSModule)

	event := "admin/addons/" + addonRuntimeWSModule + "/testMessage"
	handlerCalls := 0
	RegisterMsg(EventHandlers{event: func(client *Client, request *WRequest) { handlerCalls++ }})
	client := &Client{Send: make(chan *WResponse, 1)}
	handlerMsg(client, []byte(fmt.Sprintf(`{"event":%q}`, event)))
	select {
	case response := <-client.Send:
		addonRuntimeWSCheck(t, "WS01 停用模块事件被熔断", strings.Contains(response.ErrorMsg, "已停用或维护中"), response.ErrorMsg)
	default:
		addonRuntimeWSCheck(t, "WS01 停用模块事件被熔断", false, "未收到错误响应")
	}
	addonRuntimeWSCheck(t, "WS02 停用事件未进入业务处理器", handlerCalls == 0, fmt.Sprintf("calls=%d", handlerCalls))
}
