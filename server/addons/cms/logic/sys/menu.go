package sys

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"hotgo/addons/cms/consts"
	"hotgo/addons/cms/model/input/sysin"
	"hotgo/addons/cms/service"
	mainconsts "hotgo/internal/consts"
)

type sSysMenu struct{}

func NewSysMenu() *sSysMenu { return &sSysMenu{} }

func init() {
	service.RegisterSysMenu(NewSysMenu())
}

func toMenuItem(row *cmsMenuRow) *sysin.MenuItemModel {
	if row == nil {
		return nil
	}
	return &sysin.MenuItemModel{
		Id:              row.Id,
		Pid:             row.Pid,
		Level:           row.Level,
		Tree:            row.Tree,
		Name:            row.Name,
		Code:            row.Code,
		MenuType:        row.MenuType,
		LinkUrl:         row.LinkUrl,
		Icon:            row.Icon,
		NeedApproval:    row.NeedApproval,
		ApprovalFlowKey: row.ApprovalFlowKey,
		ShowInNav:       row.ShowInNav,
		Sort:            row.Sort,
		Status:          row.Status,
		Remark:          row.Remark,
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
		Children:        []*sysin.MenuItemModel{},
	}
}

func buildMenuTree(rows []*cmsMenuRow) []*sysin.MenuItemModel {
	nodes := make(map[int64]*sysin.MenuItemModel, len(rows))
	order := make([]int64, 0, len(rows))
	for _, row := range rows {
		nodes[row.Id] = toMenuItem(row)
		order = append(order, row.Id)
	}
	roots := make([]*sysin.MenuItemModel, 0)
	for _, id := range order {
		node := nodes[id]
		parent, ok := nodes[node.Pid]
		if node.Pid > 0 && ok && node.Pid != node.Id {
			parent.Children = append(parent.Children, node)
		} else {
			roots = append(roots, node)
		}
	}
	return roots
}

func (s *sSysMenu) Tree(ctx context.Context, in *sysin.MenuTreeInp) (list []*sysin.MenuItemModel, err error) {
	if err = requireCmsModule(ctx); err != nil {
		return
	}
	if _, _, err = requireTenantIdentity(ctx); err != nil {
		return
	}
	mod := cmsMenuModel(ctx)
	if in != nil {
		if kw := strings.TrimSpace(in.Keyword); kw != "" {
			like := "%" + kw + "%"
			mod = mod.Where("(name LIKE ? OR code LIKE ?)", like, like)
		}
		if in.Status > 0 {
			mod = mod.Where("status", in.Status)
		}
	}
	var rows []*cmsMenuRow
	if err = mod.OrderAsc("sort").OrderAsc("id").Scan(&rows); err != nil {
		return nil, gerror.Wrap(err, "读取栏目树失败")
	}
	list = buildMenuTree(rows)
	return
}

func (s *sSysMenu) View(ctx context.Context, in *sysin.MenuViewInp) (res *sysin.MenuViewModel, err error) {
	if err = requireCmsModule(ctx); err != nil {
		return
	}
	if _, _, err = requireTenantIdentity(ctx); err != nil {
		return
	}
	if in == nil || in.Id <= 0 {
		return nil, gerror.New("栏目ID不能为空")
	}
	row, err := loadMenuByID(ctx, in.Id)
	if err != nil {
		return
	}
	res = toMenuItem(row)
	return
}

func (s *sSysMenu) Edit(ctx context.Context, in *sysin.MenuEditInp) (err error) {
	if err = requireCmsModule(ctx); err != nil {
		return
	}
	tenantId, userId, err := requireTenantIdentity(ctx)
	if err != nil {
		return
	}
	if in == nil {
		return gerror.New("参数不能为空")
	}
	in.Name = strings.TrimSpace(in.Name)
	in.Code = strings.TrimSpace(in.Code)
	if in.Name == "" {
		return gerror.New("栏目名称不能为空")
	}
	if in.Code == "" {
		return gerror.New("栏目编码不能为空")
	}
	if in.MenuType == 0 {
		in.MenuType = consts.MenuTypeContent
	}
	if in.MenuType != consts.MenuTypeContent && in.MenuType != consts.MenuTypeLink {
		return gerror.Newf("栏目类型不合法：%d", in.MenuType)
	}
	if in.NeedApproval < consts.NeedApprovalFollow || in.NeedApproval > consts.NeedApprovalExempt {
		return gerror.Newf("栏目审批策略不合法：%d", in.NeedApproval)
	}
	if in.Status == 0 {
		in.Status = mainconsts.StatusEnabled
	}
	if in.Status != mainconsts.StatusEnabled && in.Status != mainconsts.StatusDisable {
		return gerror.Newf("栏目状态不合法：%d", in.Status)
	}
	if in.Pid < 0 {
		in.Pid = 0
	}
	if in.Id > 0 && in.Pid == in.Id {
		return gerror.New("上级栏目不能选择自身")
	}
	// 校验编码唯一（同租户未删除）
	dupMod := cmsMenuModel(ctx).Where("code", in.Code)
	if in.Id > 0 {
		dupMod = dupMod.WhereNot("id", in.Id)
	}
	dup, derr := dupMod.Count()
	if derr != nil {
		return gerror.Wrap(derr, "校验栏目编码失败")
	}
	if dup > 0 {
		return gerror.New("栏目编码已存在")
	}
	level, treePath := 1, ""
	if in.Pid > 0 {
		parent, perr := loadMenuByID(ctx, in.Pid)
		if perr != nil {
			return gerror.New("上级栏目不存在")
		}
		// 防环：沿父链完整向上检查（包含顶级父节点 Pid==0 的场景），并防已有脏环死循环。
		visited := map[int64]bool{}
		cursor := parent
		for cursor != nil {
			if in.Id > 0 && cursor.Id == in.Id {
				return gerror.New("上级栏目不能选择自身或自身的子栏目")
			}
			if visited[cursor.Id] || cursor.Pid <= 0 {
				break
			}
			visited[cursor.Id] = true
			next, nerr := loadMenuByID(ctx, cursor.Pid)
			if nerr != nil {
				break
			}
			cursor = next
		}
		level = parent.Level + 1
		treePath = parent.Tree + "tr_" + g.NewVar(parent.Id).String() + " "
	}
	now := gtime.Now()
	data := g.Map{
		"pid":               in.Pid,
		"level":             level,
		"tree":              treePath,
		"name":              in.Name,
		"code":              in.Code,
		"menu_type":         in.MenuType,
		"link_url":          in.LinkUrl,
		"icon":              in.Icon,
		"need_approval":     in.NeedApproval,
		"approval_flow_key": in.ApprovalFlowKey,
		"show_in_nav":       in.ShowInNav,
		"sort":              in.Sort,
		"status":            in.Status,
		"remark":            in.Remark,
		"updated_by":        userId,
		"updated_at":        now,
	}
	if in.Id > 0 {
		if _, err = loadMenuByID(ctx, in.Id); err != nil {
			return err
		}
		if _, err = cmsMenuModel(ctx).Where("id", in.Id).Data(data).Update(); err != nil {
			return gerror.Wrap(err, "更新栏目失败")
		}
	} else {
		data["tenant_id"] = tenantId
		data["created_by"] = userId
		data["created_at"] = now
		if _, err = cmsMenuModel(ctx).Data(data).Insert(); err != nil {
			return gerror.Wrap(err, "创建栏目失败")
		}
	}
	return recomputeMenuTree(ctx, tenantId)
}

func (s *sSysMenu) Delete(ctx context.Context, in *sysin.MenuDeleteInp) (err error) {
	if err = requireCmsModule(ctx); err != nil {
		return
	}
	tenantId, userId, err := requireTenantIdentity(ctx)
	if err != nil {
		return
	}
	if in == nil || in.Id <= 0 {
		return gerror.New("栏目ID不能为空")
	}
	if _, err = loadMenuByID(ctx, in.Id); err != nil {
		return err
	}
	childCount, cerr := cmsMenuModel(ctx).Where("pid", in.Id).Count()
	if cerr != nil {
		return gerror.Wrap(cerr, "校验子栏目失败")
	}
	if childCount > 0 {
		return gerror.New("请先删除子栏目")
	}
	now := gtime.Now()
	if _, err = cmsMenuModel(ctx).Where("id", in.Id).Data(g.Map{
		"deleted_at": now,
		"deleted_by": userId,
		"updated_by": userId,
		"updated_at": now,
	}).Update(); err != nil {
		return gerror.Wrap(err, "删除栏目失败")
	}
	return recomputeMenuTree(ctx, tenantId)
}

func (s *sSysMenu) Status(ctx context.Context, in *sysin.MenuStatusInp) (err error) {
	if err = requireCmsModule(ctx); err != nil {
		return
	}
	_, userId, err := requireTenantIdentity(ctx)
	if err != nil {
		return
	}
	if in == nil || in.Id <= 0 {
		return gerror.New("栏目ID不能为空")
	}
	if in.Status != mainconsts.StatusEnabled && in.Status != mainconsts.StatusDisable {
		return gerror.Newf("栏目状态不合法：%d", in.Status)
	}
	if _, err = loadMenuByID(ctx, in.Id); err != nil {
		return err
	}
	if _, err = cmsMenuModel(ctx).Where("id", in.Id).Data(g.Map{
		"status":     in.Status,
		"updated_by": userId,
		"updated_at": gtime.Now(),
	}).Update(); err != nil {
		return gerror.Wrap(err, "更新栏目状态失败")
	}
	return nil
}

func (s *sSysMenu) Options(ctx context.Context, in *sysin.MenuOptionsInp) (list []*sysin.MenuItemModel, err error) {
	return s.Tree(ctx, &sysin.MenuTreeInp{Status: mainconsts.StatusEnabled})
}

// recomputeMenuTree 重算租户公告栏目树的 level/tree，保证移动父级后子树关系正确。
func recomputeMenuTree(ctx context.Context, tenantId int64) error {
	sysCtx := systemTenantCtx(tenantId, "cms-menu-recompute")
	var rows []*cmsMenuRow
	if err := cmsMenuModel(sysCtx).Where("tenant_id", tenantId).OrderAsc("id").Scan(&rows); err != nil {
		return gerror.Wrap(err, "重算栏目树读取失败")
	}
	byID := make(map[int64]*cmsMenuRow, len(rows))
	for _, r := range rows {
		byID[r.Id] = r
	}
	visited := map[int64]bool{}
	var compute func(row *cmsMenuRow, depth int) (int, string)
	compute = func(row *cmsMenuRow, depth int) (int, string) {
		if row.Pid <= 0 || byID[row.Pid] == nil || visited[row.Pid] || depth > 32 {
			return 1, ""
		}
		parent := byID[row.Pid]
		parentLevel, parentTree := compute(parent, depth+1)
		return parentLevel + 1, parentTree + "tr_" + g.NewVar(parent.Id).String() + " "
	}
	for _, row := range rows {
		visited = map[int64]bool{row.Id: true}
		level, treePath := compute(row, 0)
		if row.Level != level || row.Tree != treePath {
			if _, err := cmsMenuModel(sysCtx).Where("id", row.Id).Where("tenant_id", tenantId).Data(g.Map{
				"level":      level,
				"tree":       treePath,
				"updated_at": gtime.Now(),
			}).Update(); err != nil {
				return gerror.Wrap(err, "重算栏目树更新失败")
			}
		}
	}
	return nil
}
