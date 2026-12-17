package sys

import (
	"context"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"hotgo/addons/approval/model/input/sysin"
	"hotgo/internal/library/hgorm/handler"
	mainsysin "hotgo/internal/model/input/sysin"
	isc "hotgo/internal/service"
)

const (
	DataSourceTenantDepts   = "tenant_depts"
	DataSourceTenantMembers = "tenant_members"
)

func init() {
	isc.RegisterFormDataSource(&mainsysin.FormDataSourceMeta{
		Key:         DataSourceTenantDepts,
		Label:       "本租户部门树",
		Description: "当前租户启用的组织部门树数据源（强制租户隔离）",
	}, resolveTenantDeptsDataSource)
	isc.RegisterFormDataSource(&mainsysin.FormDataSourceMeta{
		Key:         DataSourceTenantMembers,
		Label:       "本租户在职成员",
		Description: "当前租户启用成员列表，支持关键字模糊过滤，单次最多返回 100 条",
	}, resolveTenantMembersDataSource)
}

type deptOptionRow struct {
	Id   int64  `orm:"id"`
	Pid  int64  `orm:"pid"`
	Name string `orm:"name"`
	Sort int    `orm:"sort"`
}

func resolveTenantDeptsDataSource(ctx context.Context, tenantId int64, keyword string, _ map[string]interface{}) ([]*mainsysin.FormDataSourceOption, error) {
	if tenantId <= 0 {
		return nil, gerror.New("租户信息缺失，无法查询部门数据源")
	}
	sysCtx := systemTenantCtx(tenantId, "approval-datasource-depts")
	var rows []*deptOptionRow
	if err := handler.Model(g.DB().Model("hg_admin_dept").Ctx(sysCtx), &handler.Option{FilterAuth: false}).
		Where("tenant_id", tenantId).Where("status", 1).
		Fields("id,pid,name,sort").OrderAsc("sort").OrderAsc("id").Scan(&rows); err != nil {
		return nil, gerror.Wrap(err, "读取本租户部门数据源失败")
	}
	nodes := make(map[int64]*mainsysin.FormDataSourceOption, len(rows))
	ids := make(map[int64]bool, len(rows))
	for _, row := range rows {
		if row == nil || row.Id <= 0 {
			continue
		}
		nodes[row.Id] = &mainsysin.FormDataSourceOption{
			Label: strings.TrimSpace(row.Name),
			Value: strconv.FormatInt(row.Id, 10),
			Extra: map[string]interface{}{"pid": row.Pid, "sort": row.Sort},
		}
		ids[row.Id] = true
	}
	roots := make([]*mainsysin.FormDataSourceOption, 0)
	for _, row := range rows {
		if row == nil || row.Id <= 0 {
			continue
		}
		node := nodes[row.Id]
		if node == nil {
			continue
		}
		if row.Pid > 0 && ids[row.Pid] && row.Pid != row.Id {
			parent := nodes[row.Pid]
			parent.Children = append(parent.Children, node)
		} else {
			roots = append(roots, node)
		}
	}
	kw := strings.ToLower(strings.TrimSpace(keyword))
	if kw == "" {
		return roots, nil
	}
	var filter func(items []*mainsysin.FormDataSourceOption) []*mainsysin.FormDataSourceOption
	filter = func(items []*mainsysin.FormDataSourceOption) []*mainsysin.FormDataSourceOption {
		out := make([]*mainsysin.FormDataSourceOption, 0)
		for _, item := range items {
			if item == nil {
				continue
			}
			matchedChildren := filter(item.Children)
			if strings.Contains(strings.ToLower(item.Label), kw) || len(matchedChildren) > 0 {
				cp := *item
				cp.Children = matchedChildren
				out = append(out, &cp)
			}
		}
		return out
	}
	return filter(roots), nil
}

type memberOptionRow struct {
	Id       int64  `orm:"id"`
	RealName string `orm:"real_name"`
	Username string `orm:"username"`
	DeptId   int64  `orm:"dept_id"`
	RoleId   int64  `orm:"role_id"`
}

func resolveTenantMembersDataSource(ctx context.Context, tenantId int64, keyword string, _ map[string]interface{}) ([]*mainsysin.FormDataSourceOption, error) {
	if tenantId <= 0 {
		return nil, gerror.New("租户信息缺失，无法查询成员数据源")
	}
	sysCtx := systemTenantCtx(tenantId, "approval-datasource-members")
	mod := handler.Model(g.DB().Model("hg_admin_member").Ctx(sysCtx), &handler.Option{FilterAuth: false}).
		Where("tenant_id", tenantId).Where("status", 1).WhereNull("deleted_at").
		Fields("id,real_name,username,dept_id,role_id").OrderAsc("id")
	if kw := strings.TrimSpace(keyword); kw != "" {
		like := "%" + kw + "%"
		mod = mod.Where("(real_name LIKE ? OR username LIKE ?)", like, like)
	}
	var rows []*memberOptionRow
	if err := mod.Limit(100).Scan(&rows); err != nil {
		return nil, gerror.Wrap(err, "读取本租户成员数据源失败")
	}
	out := make([]*mainsysin.FormDataSourceOption, 0, len(rows))
	for _, row := range rows {
		if row == nil || row.Id <= 0 {
			continue
		}
		label := strings.TrimSpace(row.RealName)
		if label == "" {
			label = strings.TrimSpace(row.Username)
		}
		if label == "" {
			label = strconv.FormatInt(row.Id, 10)
		}
		out = append(out, &mainsysin.FormDataSourceOption{
			Label: label,
			Value: strconv.FormatInt(row.Id, 10),
			Extra: map[string]interface{}{
				"username": row.Username,
				"deptId":   row.DeptId,
				"roleId":   row.RoleId,
			},
		})
	}
	return out, nil
}

func (s *sSysForm) DataSources(ctx context.Context) (res *sysin.FormDataSourceListModel, err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	if _, _, err = requireTenantIdentity(ctx); err != nil {
		return
	}
	return &sysin.FormDataSourceListModel{List: isc.ListFormDataSources()}, nil
}

func (s *sSysForm) QueryDataSource(ctx context.Context, in *sysin.FormDataSourceQueryInp) (res *sysin.FormDataSourceQueryModel, err error) {
	if err = requireApprovalModule(ctx); err != nil {
		return
	}
	if _, _, err = requireTenantIdentity(ctx); err != nil {
		return
	}
	if in == nil || strings.TrimSpace(in.Key) == "" {
		return nil, gerror.New("数据源标识不能为空")
	}
	list, qerr := isc.QueryFormDataSource(ctx, &mainsysin.FormDataSourceQueryInp{
		Key:     strings.TrimSpace(in.Key),
		Keyword: strings.TrimSpace(in.Keyword),
		Params:  in.Params,
	})
	if qerr != nil {
		return nil, qerr
	}
	return &sysin.FormDataSourceQueryModel{List: list}, nil
}
