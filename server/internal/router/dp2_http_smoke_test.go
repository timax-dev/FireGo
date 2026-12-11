package router

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gtime"
)

// dp2SmokeResponse 统一响应结构。
type dp2SmokeResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// dp2DoRequest 发起真实 HTTP 请求（TCP 监听地址，非 ServeHTTP 内存回放）。
func dp2DoRequest(t *testing.T, base, method, path string) (int, dp2SmokeResponse, string) {
	t.Helper()
	req, err := http.NewRequest(method, base+path, nil)
	if err != nil {
		t.Fatalf("构造请求失败: %v", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("请求 %s %s 失败: %v", method, path, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("读取响应失败: %v", err)
	}
	var decoded dp2SmokeResponse
	_ = json.Unmarshal(body, &decoded)
	return resp.StatusCode, decoded, string(body)
}

// TestDp2RealHttpDualPlaneSmoke DP2-04 真实 HTTP 双面路由冒烟（登录前鉴权态）：
//  1. 平台面生成工具（/platform/genCodes）正常进入鉴权链路（非 404、非白名单拦截）；
//  2. 租户面不存在生成工具路由（/tenant/genCodes/list 返回 404）；
//  3. hggen.allowedIPs=[] 时 /platform/package/list 不被 Develop 白名单误拦。
func TestDp2RealHttpDualPlaneSmoke(t *testing.T) {
	t.Run("平台生成工具正常鉴权且租户面404", func(t *testing.T) {
		ctx := dualPlaneTestConfigWithGenIPs(t, true, []string{"*"})
		server := ghttp.GetServer("dp2-smoke-gencode-" + gtime.TimestampNanoStr())
		server.Group("/", func(group *ghttp.RouterGroup) { Admin(ctx, group) })
		startDualPlaneServer(t, server)
		base := "http://" + server.GetListenedAddress()

		for _, probe := range []struct {
			method string
			path   string
		}{
			{http.MethodGet, "/platform/genCodes/list"},
			{http.MethodPost, "/platform/genCodes/preview"},
		} {
			status, decoded, body := dp2DoRequest(t, base, probe.method, probe.path)
			if status == http.StatusNotFound {
				t.Fatalf("%s %s 不应 404，实际 HTTP %d", probe.method, probe.path, status)
			}
			if strings.Contains(body, "白名单") {
				t.Fatalf("%s %s 被 Develop 白名单拦截：%s", probe.method, probe.path, body)
			}
			if decoded.Code == gcode.CodeOK.Code() {
				t.Fatalf("%s %s 未登录不应放行到业务（code=0）：%s", probe.method, probe.path, body)
			}
			if decoded.Code != gcode.CodeNotAuthorized.Code() {
				t.Fatalf("%s %s 应返回未授权码 %d，实际 code=%d body=%s",
					probe.method, probe.path, gcode.CodeNotAuthorized.Code(), decoded.Code, body)
			}
		}

		status, _, body := dp2DoRequest(t, base, http.MethodGet, "/tenant/genCodes/list")
		if status != http.StatusNotFound {
			t.Fatalf("租户面 /tenant/genCodes/list 必须 404，实际 HTTP %d body=%s", status, body)
		}
	})

	t.Run("空白名单不误拦套餐管理", func(t *testing.T) {
		ctx := dualPlaneTestConfigWithGenIPs(t, true, []string{})
		server := ghttp.GetServer("dp2-smoke-package-" + gtime.TimestampNanoStr())
		server.Group("/", func(group *ghttp.RouterGroup) { Admin(ctx, group) })
		startDualPlaneServer(t, server)
		base := "http://" + server.GetListenedAddress()

		deadline := time.Now().Add(3 * time.Second)
		var status int
		var decoded dp2SmokeResponse
		var body string
		for {
			status, decoded, body = dp2DoRequest(t, base, http.MethodGet, "/platform/package/list")
			if status != http.StatusNotFound || time.Now().After(deadline) {
				break
			}
			time.Sleep(50 * time.Millisecond)
		}
		if status == http.StatusNotFound {
			t.Fatal("/platform/package/list 不应 404")
		}
		if strings.Contains(body, "白名单") {
			t.Fatalf("hggen.allowedIPs=[] 时套餐管理被 Develop 误拦：%s", body)
		}
		if decoded.Code != gcode.CodeNotAuthorized.Code() {
			t.Fatalf("应返回未授权码 %d（PlatformAuth 拦截），实际 code=%d body=%s",
				gcode.CodeNotAuthorized.Code(), decoded.Code, body)
		}
	})
}
