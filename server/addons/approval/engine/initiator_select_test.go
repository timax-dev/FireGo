package engine

import (
	"strings"
	"testing"
)

func TestInitiatorSelectDefaultExpression(t *testing.T) {
	tree := `{"nodes":[{"id":"node_review","type":"approver","name":"审批环节1","approver":{"type":"initiatorSelect","userIds":[],"approveMode":"single"}}]}`
	dsl, err := CompileTree("flow_test_initiator_select", "发起人自选测试", "", tree, `{}`, "[]", "")
	if err != nil {
		t.Fatalf("编译发起人自选流程失败: %v", err)
	}
	if !strings.Contains(dsl, "${msg.approverId}") {
		t.Fatalf("未填充默认审批人表达式: %s", dsl)
	}
	if err := ValidateDSL(dsl); err != nil {
		t.Fatalf("发起人自选流程 DSL 校验失败: %v", err)
	}

	explicit := `{"nodes":[{"id":"node_review","type":"approver","name":"审批环节1","approver":{"type":"initiatorSelect","expression":"${msg.picked}","approveMode":"single"}}]}`
	dsl2, err := CompileTree("flow_test_initiator_select_explicit", "发起人自选表达式测试", "", explicit, `{}`, "[]", "")
	if err != nil {
		t.Fatalf("编译显式表达式失败: %v", err)
	}
	if !strings.Contains(dsl2, "${msg.picked}") || strings.Contains(dsl2, "${msg.approverId}") {
		t.Fatalf("显式表达式应保持原值: %s", dsl2)
	}
	if err := ValidateDSL(dsl2); err != nil {
		t.Fatalf("显式表达式 DSL 校验失败: %v", err)
	}
}
