package sys

import (
	"context"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"

	"hotgo/addons/cms/consts"
	mainconsts "hotgo/internal/consts"
	"hotgo/internal/library/addons"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/model"
	mainsysin "hotgo/internal/model/input/sysin"
	isc "hotgo/internal/service"
)

type cmsMenuRow struct {
	Id              int64       `json:"id"               orm:"id"`
	TenantId        int64       `json:"tenant_id"        orm:"tenant_id"`
	Pid             int64       `json:"pid"              orm:"pid"`
	Level           int         `json:"level"            orm:"level"`
	Tree            string      `json:"tree"             orm:"tree"`
	Name            string      `json:"name"             orm:"name"`
	Code            string      `json:"code"             orm:"code"`
	MenuType        int         `json:"menu_type"        orm:"menu_type"`
	LinkUrl         string      `json:"link_url"         orm:"link_url"`
	Icon            string      `json:"icon"             orm:"icon"`
	NeedApproval    int         `json:"need_approval"    orm:"need_approval"`
	ApprovalFlowKey string      `json:"approval_flow_key" orm:"approval_flow_key"`
	ShowInNav       int         `json:"show_in_nav"      orm:"show_in_nav"`
	Sort            int         `json:"sort"             orm:"sort"`
	Status          int         `json:"status"           orm:"status"`
	Remark          string      `json:"remark"           orm:"remark"`
	CreatedBy       int64       `json:"created_by"       orm:"created_by"`
	UpdatedBy       int64       `json:"updated_by"       orm:"updated_by"`
	CreatedAt       *gtime.Time `json:"created_at"       orm:"created_at"`
	UpdatedAt       *gtime.Time `json:"updated_at"       orm:"updated_at"`
}

type cmsArticleRow struct {
	Id                 int64       `json:"id"                   orm:"id"`
	TenantId           int64       `json:"tenant_id"            orm:"tenant_id"`
	MenuId             int64       `json:"menu_id"              orm:"menu_id"`
	Title              string      `json:"title"                orm:"title"`
	Subtitle           string      `json:"subtitle"             orm:"subtitle"`
	Summary            string      `json:"summary"              orm:"summary"`
	CoverImage         string      `json:"cover_image"          orm:"cover_image"`
	Author             string      `json:"author"               orm:"author"`
	Source             string      `json:"source"               orm:"source"`
	Content            string      `json:"content"              orm:"content"`
	Attachments        string      `json:"attachments"          orm:"attachments"`
	IsTop              int         `json:"is_top"               orm:"is_top"`
	IsRecommend        int         `json:"is_recommend"         orm:"is_recommend"`
	PublishStatus      string      `json:"publish_status"       orm:"publish_status"`
	ApprovalInstanceId string      `json:"approval_instance_id" orm:"approval_instance_id"`
	ApprovalFlowKey    string      `json:"approval_flow_key"    orm:"approval_flow_key"`
	ApprovalComment    string      `json:"approval_comment"     orm:"approval_comment"`
	PublishedAt        *gtime.Time `json:"published_at"         orm:"published_at"`
	PublishedBy        int64       `json:"published_by"         orm:"published_by"`
	ViewCount          int64       `json:"view_count"           orm:"view_count"`
	Sort               int         `json:"sort"                 orm:"sort"`
	CreatedBy          int64       `json:"created_by"           orm:"created_by"`
	UpdatedBy          int64       `json:"updated_by"           orm:"updated_by"`
	CreatedAt          *gtime.Time `json:"created_at"           orm:"created_at"`
	UpdatedAt          *gtime.Time `json:"updated_at"           orm:"updated_at"`
}

func cmsMenuModel(ctx context.Context) *gdb.Model {
	return handler.Model(g.DB().Model(consts.TableMenu).Ctx(ctx), &handler.Option{FilterAuth: false}).WhereNull("deleted_at")
}

func cmsArticleModel(ctx context.Context) *gdb.Model {
	return handler.Model(g.DB().Model(consts.TableArticle).Ctx(ctx), &handler.Option{FilterAuth: false}).WhereNull("deleted_at")
}

func loadMenuByID(ctx context.Context, id int64) (*cmsMenuRow, error) {
	var row *cmsMenuRow
	if err := cmsMenuModel(ctx).Where("id", id).Scan(&row); err != nil {
		return nil, gerror.Wrap(err, "读取栏目失败")
	}
	if row == nil || row.Id == 0 {
		return nil, gerror.New("栏目不存在或已删除")
	}
	return row, nil
}

func loadArticleByID(ctx context.Context, id int64) (*cmsArticleRow, error) {
	var row *cmsArticleRow
	if err := cmsArticleModel(ctx).Where("id", id).Scan(&row); err != nil {
		return nil, gerror.Wrap(err, "读取文章失败")
	}
	if row == nil || row.Id == 0 {
		return nil, gerror.New("文章不存在或已删除")
	}
	return row, nil
}

func requireCmsModule(ctx context.Context) error {
	return addons.RequireModuleEnabled(ctx, "cms")
}

func requireTenantIdentity(ctx context.Context) (tenantId int64, userId int64, err error) {
	user := contexts.GetUser(ctx)
	if user == nil {
		return 0, 0, gerror.New("当前身份无效，请重新登录")
	}
	if user.TenantId <= 0 {
		return 0, 0, gerror.New("当前身份缺少租户信息，无法访问政务CMS")
	}
	if user.Id <= 0 {
		return 0, 0, gerror.New("当前身份缺少成员信息，无法访问政务CMS")
	}
	return user.TenantId, user.Id, nil
}

func systemTenantCtx(tenantId int64, purpose string) context.Context {
	return contexts.WithSystemScope(context.Background(), contexts.NewTenantScope(tenantId, purpose))
}

// portalTenantCtx 构造公开门户的租户只读上下文（不含真实用户身份）。
func portalTenantCtx(tenantId int64) context.Context {
	c := &model.Context{
		User: &model.Identity{
			Id:       0,
			TenantId: tenantId,
			DeptType: mainconsts.DeptTypeTenant,
		},
	}
	return context.WithValue(context.Background(), mainconsts.ContextHTTPKey, c)
}

// getConfigGroup 读取 CMS 插件指定分组配置（合并平台默认与租户覆盖）。
func getConfigGroup(ctx context.Context, group string) (g.Map, error) {
	res, err := isc.SysAddonsConfig().GetConfigByGroup(ctx, &mainsysin.GetAddonsConfigInp{
		AddonName: "cms",
		Group:     group,
	})
	if err != nil {
		return nil, err
	}
	if res == nil || res.List == nil {
		return g.Map{}, nil
	}
	return res.List, nil
}

// publishPolicyFromConfig 读取发布审批策略配置（含默认值）。
func publishPolicyFromConfig(cfg g.Map) (needApproval bool, flowKey string, allowBypass bool) {
	needApproval = true
	flowKey = "gov_single_publish"
	allowBypass = false
	if v, ok := cfg[consts.ConfigKeyPublishNeed]; ok && v != nil {
		needApproval = gconv.Bool(v)
	}
	if v, ok := cfg[consts.ConfigKeyPublishFlow]; ok && v != nil {
		if s := strings.TrimSpace(gconv.String(v)); s != "" {
			flowKey = s
		}
	}
	if v, ok := cfg[consts.ConfigKeyAllowBypass]; ok && v != nil {
		allowBypass = gconv.Bool(v)
	}
	return
}

// menuRoutePath 通过后端菜单数据动态拼接路由路径（禁止前端硬编码菜单路径）。
func menuRoutePath(ctx context.Context, menuName, fallback string) string {
	type menuPathRow struct {
		Pid  int64  `json:"pid" orm:"pid"`
		Path string `json:"path" orm:"path"`
	}
	var child menuPathRow
	if err := handler.Model(g.DB().Model("hg_admin_menu").Ctx(ctx), &handler.Option{FilterAuth: false}).
		Where("name", menuName).Fields("pid,path").Scan(&child); err != nil || child.Path == "" {
		return fallback
	}
	childPath := strings.TrimSpace(child.Path)
	if strings.HasPrefix(childPath, "/") {
		return childPath
	}
	parentPath := ""
	if child.Pid > 0 {
		var parent menuPathRow
		if err := handler.Model(g.DB().Model("hg_admin_menu").Ctx(ctx), &handler.Option{FilterAuth: false}).
			Where("id", child.Pid).Fields("pid,path").Scan(&parent); err == nil {
			parentPath = strings.TrimSpace(parent.Path)
		}
	}
	if parentPath != "" {
		return strings.TrimRight(parentPath, "/") + "/" + strings.TrimLeft(childPath, "/")
	}
	if strings.HasPrefix(childPath, "/") {
		return childPath
	}
	return "/" + childPath
}

func toInt64Strings(vals gdb.Array) []string {
	out := make([]string, 0, len(vals))
	for _, v := range vals {
		s := strings.TrimSpace(gconv.String(v))
		if s != "" && s != "0" {
			out = append(out, s)
		}
	}
	return out
}

func parseID(s string) int64 {
	id, _ := strconv.ParseInt(s, 10, 64)
	return id
}
