package sys

import (
	"net/http"
	"reflect"
	"testing"

	"github.com/gogf/gf/v2/encoding/gjson"

	"hotgo/internal/consts"
)

func TestSanitizeLogHeaders(t *testing.T) {
	headers := http.Header{
		"Authorization":       []string{"Bearer live-token"},
		"proxy-authorization": []string{"Basic proxy-secret"},
		"Cookie":              []string{"session=live-cookie"},
		"Set-Cookie":          []string{"session=new-cookie"},
		"x-token":             []string{"live-token"},
		"X-Api-Key":           []string{"live-key"},
		"Content-Type":        []string{"application/json"},
	}
	original := headers.Clone()
	sanitized := sanitizeLogHeaders(headers).Map()

	for _, key := range []string{"Authorization", "proxy-authorization", "Cookie", "Set-Cookie", "x-token", "X-Api-Key"} {
		if !reflect.DeepEqual(sanitized[key], []any{"******"}) {
			t.Errorf("敏感头 %s 未脱敏: %#v", key, sanitized[key])
		}
	}
	if !reflect.DeepEqual(sanitized["Content-Type"], []any{"application/json"}) {
		t.Errorf("普通请求头不应被误伤: %#v", sanitized["Content-Type"])
	}
	if !reflect.DeepEqual(headers, original) {
		t.Fatalf("脱敏不得原地污染 request.Header: before=%#v after=%#v", original, headers)
	}
}

func TestSanitizeLogPostData(t *testing.T) {
	input := map[string]any{
		"username": "alice",
		"ticket":   "plain-handoff-ticket",
		"nested": map[string]any{
			"Password":    "plain-password",
			"new_passwd":  "plain-passwd",
			"userPass":    "plain-pass",
			"apiSecret":   "plain-secret",
			"auth_token":  "plain-token",
			"PrivateKey":  "plain-private-key",
			"private_key": "plain-private-key",
			"items": []any{
				map[string]any{"passwordConfirm": "nested-password", "safe": 42},
				[]any{map[string]any{"secretKey": "deep-secret"}},
			},
		},
	}
	source := gjson.New(input)
	sanitized := sanitizeLogPostData(source).Map()
	nested := sanitized["nested"].(map[string]any)
	for _, key := range []string{"Password", "new_passwd", "userPass", "apiSecret", "auth_token", "PrivateKey", "private_key"} {
		if nested[key] != "******" {
			t.Errorf("递归敏感字段 %s 未脱敏: %#v", key, nested[key])
		}
	}
	items := nested["items"].([]any)
	first := items[0].(map[string]any)
	if first["passwordConfirm"] != "******" || first["safe"] != float64(42) && first["safe"] != 42 {
		t.Errorf("数组内对象脱敏或普通字段保留失败: %#v", first)
	}
	deep := items[1].([]any)[0].(map[string]any)
	if deep["secretKey"] != "******" {
		t.Errorf("深层数组内敏感字段未脱敏: %#v", deep)
	}
	if sanitized["ticket"] != "******" {
		t.Errorf("一次性 Handoff 票据必须脱敏: %#v", sanitized["ticket"])
	}
	if sanitized["username"] != "alice" {
		t.Errorf("普通字段不应被误伤: %#v", sanitized["username"])
	}
	if source.Get("nested.Password").String() != "plain-password" {
		t.Fatal("脱敏不得原地修改请求体")
	}

	if got := sanitizeLogPostData(gjson.New(nil)).MustToJsonString(); got != consts.NilJsonToString {
		t.Fatalf("空对象应返回 %s，实际为 %s", consts.NilJsonToString, got)
	}
}
