// WebSocket 握手令牌来源测试。
//
// 运行：server 目录下 go test ./internal/websocket/ -run TestNewClientTokenSource -v
//
// 背景：浏览器无法给 WebSocket 握手设置自定义 Header，前端把令牌放在 URL 查询参数
// （wsAddr?authorization=xxx）。NewClient 若只读 Header，TokenHeader 恒为空，
// P2-05 的会话状态校验会把每条 admin 消息（含 ping）判为「登录会话已失效」并关闭连接，
// 表现为服务监控等依赖 WS 的页面固定报「连接超时」。
//
// 这里锁定「Header 优先、缺失回退 query、去掉 Bearer 前缀」三种来源。

package websocket

import (
	"net/http/httptest"
	"testing"

	"github.com/gogf/gf/v2/net/ghttp"

	"hotgo/internal/library/token"
)

func TestNewClientTokenSource(t *testing.T) {
	var pass, fail int
	check := func(name string, ok bool, detail string) {
		if ok {
			pass++
			t.Logf("  [PASS] %-46s %s", name, detail)
			return
		}
		fail++
		t.Errorf("  [FAIL] %-46s %s", name, detail)
	}

	cases := []struct {
		name    string
		header  string
		query   string
		want    string
		wantSet bool
	}{
		{name: "仅 Header（带 Bearer）", header: "Bearer abc123", want: "abc123", wantSet: true},
		{name: "仅 Header（无 Bearer）", header: "abc123", want: "abc123", wantSet: true},
		{name: "仅 query（浏览器实际行为）", query: "abc123", want: "abc123", wantSet: true},
		{name: "Header 优先于 query", header: "Bearer headerTok", query: "queryTok", want: "headerTok", wantSet: true},
		{name: "两者都缺失", want: "", wantSet: false},
	}

	for _, c := range cases {
		target := "/socket"
		if c.query != "" {
			target += "?authorization=" + c.query
		}
		r := &ghttp.Request{Request: httptest.NewRequest("GET", target, nil)}
		if c.header != "" {
			r.Header.Set("Authorization", c.header)
		}
		got := token.GetAuthorization(r)
		ok := got == c.want
		check(c.name, ok, "got="+got+" want="+c.want)
	}

	t.Logf("WS 握手令牌来源：PASS=%d FAIL=%d", pass, fail)
}
