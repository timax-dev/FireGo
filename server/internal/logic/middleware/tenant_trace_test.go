// 链路租户属性注入测试（G-10 验收，TR01～TR04）
//
// 运行：server 目录下 go test ./internal/logic/middleware/ -run TestTraceTenant -v
//
// 用 otel 内存 span 记录器替代真实 jaeger 上报，直接断言 traceTenant 产出的
// span 名称与租户属性，无需外部 collector。覆盖租户身份、代管视图与开关关闭三种形态。

package middleware

import (
	"context"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcfg"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"hotgo/internal/consts"
	"hotgo/internal/model"
)

type mtChecker struct {
	t    *testing.T
	pass int
	fail int
}

func (c *mtChecker) check(name string, ok bool, detail string) {
	if ok {
		c.pass++
		c.t.Logf("  [PASS] %-52s %s", name, detail)
		return
	}
	c.fail++
	c.t.Errorf("  [FAIL] %-52s %s", name, detail)
}

func mtSetCfg(t *testing.T, key string, val any) {
	if err := g.Cfg().GetAdapter().(*gcfg.AdapterFile).Set(key, val); err != nil {
		t.Fatalf("设置配置 %s 失败: %+v", key, err)
	}
}

func mtRequest(user *model.Identity) *ghttp.Request {
	ctx := context.WithValue(context.Background(), consts.ContextHTTPKey, &model.Context{
		Data: g.Map{},
		User: user,
	})
	r := &ghttp.Request{Request: httptest.NewRequest("GET", "/admin/member/list", nil)}
	r.SetCtx(ctx)
	return r
}

func mtInt64Attrs(span sdktrace.ReadOnlySpan) map[string]int64 {
	out := make(map[string]int64)
	for _, kv := range span.Attributes() {
		if kv.Value.Type() == attribute.INT64 {
			out[string(kv.Key)] = kv.Value.AsInt64()
		}
	}
	return out
}

func TestTraceTenant(t *testing.T) {
	ctx := context.Background()
	sr := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(sr))
	prev := otel.GetTracerProvider()
	otel.SetTracerProvider(tp)

	originSwitch := g.Cfg().MustGet(ctx, "jaeger.switch").Bool()
	t.Cleanup(func() {
		otel.SetTracerProvider(prev)
		mtSetCfg(t, "jaeger.switch", originSwitch)
	})
	mtSetCfg(t, "jaeger.switch", true)

	c := &mtChecker{t: t}
	s := NewMiddleware()

	// ---------------- 租户身份 span ----------------
	s.traceTenant(mtRequest(&model.Identity{Id: 8, TenantId: 8, App: consts.AppAdmin}), "middleware.tenant")
	spans := sr.Ended()
	c.check("TR01 开关开启产出租户span", len(spans) == 1 && spans[0].Name() == "middleware.tenant",
		fmt.Sprintf("n=%d", len(spans)))
	if len(spans) >= 1 {
		attrs := mtInt64Attrs(spans[0])
		c.check("TR02 租户身份属性正确（真实归属）",
			attrs["tenant_id"] == 8 && attrs["view_tenant_id"] == 0 && attrs["member_id"] == 8,
			fmt.Sprintf("%v", attrs))
	} else {
		c.check("TR02 租户身份属性正确（真实归属）", false, "无span")
	}

	// ---------------- 代管视图 span ----------------
	s.traceTenant(mtRequest(&model.Identity{Id: 1, TenantId: 0, ViewTenantId: 8, App: consts.AppAdmin}), "middleware.view_tenant")
	spans2 := sr.Ended()
	ok3 := len(spans2) == 2 && spans2[1].Name() == "middleware.view_tenant"
	if ok3 {
		attrs := mtInt64Attrs(spans2[1])
		ok3 = attrs["tenant_id"] == 0 && attrs["view_tenant_id"] == 8 && attrs["member_id"] == 1
	}
	c.check("TR03 代管视图属性正确（真实0+视图8）", ok3, fmt.Sprintf("n=%d", len(spans2)))

	// ---------------- 开关关闭 ----------------
	mtSetCfg(t, "jaeger.switch", false)
	s.traceTenant(mtRequest(&model.Identity{Id: 8, TenantId: 8, App: consts.AppAdmin}), "middleware.tenant")
	c.check("TR04 开关关闭不产生span", len(sr.Ended()) == 2, fmt.Sprintf("n=%d", len(sr.Ended())))

	t.Logf("G-10 链路租户属性断言：通过 %d，失败 %d", c.pass, c.fail)
}
