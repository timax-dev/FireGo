package sys

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"hotgo/addons/cms/consts"
	"hotgo/addons/cms/model/input/sysin"
	"hotgo/addons/cms/service"
	mainsysin "hotgo/internal/model/input/sysin"
	isc "hotgo/internal/service"
)

type sSysConfig struct{}

func NewSysConfig() *sSysConfig { return &sSysConfig{} }

func init() {
	service.RegisterSysConfig(NewSysConfig())
}

func validateConfigGroup(group string) error {
	if group != consts.ConfigGroupSite && group != consts.ConfigGroupPublish {
		return gerror.Newf("不支持的配置分组：%s", group)
	}
	return nil
}

func (s *sSysConfig) Get(ctx context.Context, in *sysin.ConfigGetInp) (res *sysin.ConfigGetModel, err error) {
	if err = requireCmsModule(ctx); err != nil {
		return
	}
	if _, _, err = requireTenantIdentity(ctx); err != nil {
		return
	}
	group := ""
	if in != nil {
		group = strings.TrimSpace(in.Group)
	}
	if err = validateConfigGroup(group); err != nil {
		return
	}
	list, err := getConfigGroup(ctx, group)
	if err != nil {
		return
	}
	res = &sysin.ConfigGetModel{Group: group, List: list}
	return
}

func (s *sSysConfig) Update(ctx context.Context, in *sysin.ConfigUpdateInp) (err error) {
	if err = requireCmsModule(ctx); err != nil {
		return
	}
	if _, _, err = requireTenantIdentity(ctx); err != nil {
		return
	}
	if in == nil {
		return gerror.New("参数不能为空")
	}
	group := strings.TrimSpace(in.Group)
	if err = validateConfigGroup(group); err != nil {
		return
	}
	if len(in.List) == 0 {
		return gerror.New("配置项不能为空")
	}
	return isc.SysAddonsConfig().UpdateConfigByGroup(ctx, &mainsysin.UpdateAddonsConfigInp{
		AddonName: "cms",
		Group:     group,
		List:      in.List,
	})
}

// filterCmsApprovalFlows 从审批中心启用流程中筛出适用于 CMS 文章发布的流程：
// 1. 优先仅返回在审批中心显式绑定了 cms_article 的外部业务免表单流；
// 2. 若租户尚未显式绑定（兼容历史预置种子），仅回退到未绑定其他业务且无独立表单的通用免表单流，
//    彻底排除“费用报销申请”等独立表单流或绑定其他业务模块的流程，杜绝串流与双表单困惑。
func filterCmsApprovalFlows(flows []*mainsysin.BizApprovalFlowOption) []*mainsysin.BizApprovalFlowOption {
	bound := make([]*mainsysin.BizApprovalFlowOption, 0, len(flows))
	generic := make([]*mainsysin.BizApprovalFlowOption, 0, len(flows))
	for _, f := range flows {
		if f == nil {
			continue
		}
		bt := strings.TrimSpace(f.BizType)
		if bt == consts.ApprovalBizTypeArticle {
			bound = append(bound, f)
			continue
		}
		if bt == "" && !f.HasForm {
			generic = append(generic, f)
		}
	}
	if len(bound) > 0 {
		return bound
	}
	return generic
}

func (s *sSysConfig) Meta(ctx context.Context) (res *sysin.ConfigMetaModel, err error) {
	if err = requireCmsModule(ctx); err != nil {
		return
	}
	if _, _, err = requireTenantIdentity(ctx); err != nil {
		return
	}
	res = &sysin.ConfigMetaModel{
		ApprovalEnabled:  false,
		ApprovalFlowPath: menuRoutePath(ctx, "approval_flow", "/approval/flow"),
		Flows:            []*mainsysin.BizApprovalFlowOption{},
	}
	if !isc.HasBizApproval() || !isc.BizApproval().IsAvailable(ctx) {
		res.Message = "审批中心模块未启用，发布审批策略不可用"
		return res, nil
	}
	flows, ferr := isc.BizApproval().ListEnabledFlows(ctx, "")
	if ferr != nil {
		g.Log().Warningf(ctx, "读取审批流选项失败: %v", ferr)
		res.Message = "审批流选项读取失败，请稍后重试"
		return res, nil
	}
	res.ApprovalEnabled = true
	res.Flows = filterCmsApprovalFlows(flows)
	return res, nil
}
