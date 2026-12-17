package sys

import (
	"encoding/json"
	"testing"

	engine "hotgo/addons/approval/engine"
)

func TestExtractFlowBizTypeBindingAndLegacy(t *testing.T) {
	cases := []struct {
		name string
		row  *FlowDefRow
		want string
	}{
		{"nil row", nil, ""},
		{"empty", &FlowDefRow{AdvancedJson: ""}, ""},
		{"empty object", &FlowDefRow{AdvancedJson: "{}"}, ""},
		{"standard bizBinding", &FlowDefRow{AdvancedJson: `{"bizBinding":{"bizType":"cms_article","addonName":"cms"}}`}, "cms_article"},
		{"legacy top-level bizType", &FlowDefRow{AdvancedJson: `{"bizType":"cms_article"}`}, "cms_article"},
		{"standard takes precedence", &FlowDefRow{AdvancedJson: `{"bizType":"legacy","bizBinding":{"bizType":"cms_article"}}`}, "cms_article"},
		{"unrelated config", &FlowDefRow{AdvancedJson: `{"actionPermissions":{"withdraw":true}}`}, ""},
		{"invalid json", &FlowDefRow{AdvancedJson: `{bad`}, ""},
	}
	for _, tc := range cases {
		if got := extractFlowBizType(tc.row); got != tc.want {
			t.Fatalf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestAdvancedConfigUnmarshalLegacyBizTypeKeepsBinding(t *testing.T) {
	var adv engine.AdvancedConfig
	if err := json.Unmarshal([]byte(`{"bizType":"cms_article"}`), &adv); err != nil {
		t.Fatal(err)
	}
	if adv.BizBinding != nil {
		t.Fatalf("legacy top-level bizType should not populate bizBinding")
	}
}
