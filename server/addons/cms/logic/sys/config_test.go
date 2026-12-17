package sys

import (
	"testing"

	"hotgo/addons/cms/consts"
	mainsysin "hotgo/internal/model/input/sysin"
)

func TestFilterCmsApprovalFlows(t *testing.T) {
	expense := &mainsysin.BizApprovalFlowOption{
		FlowKey: "gov_expense_reimburse", Name: "费用报销申请", BizType: "", HasForm: true,
	}
	otherBiz := &mainsysin.BizApprovalFlowOption{
		FlowKey: "contract_approve", Name: "合同审批", BizType: "biz_contract", HasForm: false,
	}
	legacyGeneric := &mainsysin.BizApprovalFlowOption{
		FlowKey: "gov_single_publish", Name: "政务信息发布单级审批", BizType: "", HasForm: false,
	}
	cmsBound := &mainsysin.BizApprovalFlowOption{
		FlowKey: "cms_three_review", Name: "CMS三审三校", BizType: consts.ApprovalBizTypeArticle, HasForm: false,
	}

	// 场景1：存在显式绑定 cms_article 的流程时，仅返回显式绑定流程
	got1 := filterCmsApprovalFlows([]*mainsysin.BizApprovalFlowOption{expense, otherBiz, legacyGeneric, cmsBound})
	if len(got1) != 1 || got1[0].FlowKey != "cms_three_review" {
		t.Fatalf("expected only explicitly bound cms_article flow, got %+v", got1)
	}

	// 场景2：尚无显式绑定时，仅兼容无独立表单的通用流，彻底剔除独立表单流与其他业务流
	got2 := filterCmsApprovalFlows([]*mainsysin.BizApprovalFlowOption{expense, otherBiz, legacyGeneric})
	if len(got2) != 1 || got2[0].FlowKey != "gov_single_publish" {
		t.Fatalf("expected only legacy non-form generic flow, got %+v", got2)
	}

	// 场景3：仅有独立表单流与其他业务流时返回空（前端引导去审批中心创建）
	got3 := filterCmsApprovalFlows([]*mainsysin.BizApprovalFlowOption{expense, otherBiz})
	if len(got3) != 0 {
		t.Fatalf("expected empty flows, got %+v", got3)
	}
}
