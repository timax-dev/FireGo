package engine

import (
	"context"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm/handler"
)

// FireGoIdentityService 将 FireGo 的租户成员/角色/部门体系接入 gflow-engine。
//
// 所有查询均以显式 SystemScope 限定到目标租户（fail-closed），绝不跨租户越权。
type FireGoIdentityService struct{}

// 编译期断言：实现核心接口与可选安全扩展接口。
var (
	_ interface {
		GetUserIDsByRoleID(ctx context.Context, tenantID string, roleID string) ([]string, error)
		GetDepartmentManagerUserID(ctx context.Context, tenantID string, departmentID string) (string, error)
		GetUserIDsByGroupID(ctx context.Context, tenantID string, groupID string) ([]string, error)
		GetUserIDsByDepartmentID(ctx context.Context, tenantID string, departmentID string) ([]string, error)
		GetUserManagerID(ctx context.Context, tenantID string, userID string) (string, error)
		GetUserManagerHierarchy(ctx context.Context, tenantID string, userID string, levels int) ([]string, error)
		GetUserDepartmentID(ctx context.Context, tenantID string, userID string) (string, error)
		GetRoleIDsByUserID(ctx context.Context, tenantID string, userID string) ([]string, error)
		GetDepartmentIDsByUserID(ctx context.Context, tenantID string, userID string) ([]string, error)
	} = (*FireGoIdentityService)(nil)
)

// NewFireGoIdentityService 创建 FireGo 身份服务实现。
func NewFireGoIdentityService() *FireGoIdentityService {
	return &FireGoIdentityService{}
}

// tenantSystemCtx 构造限定到指定租户的系统上下文（无 HTTP 身份时生效）。
func tenantSystemCtx(tenantID string, purpose string) (context.Context, int64, error) {
	tid, err := strconv.ParseInt(strings.TrimSpace(tenantID), 10, 64)
	if err != nil || tid <= 0 {
		return nil, 0, gerror.Newf("非法的租户标识：%q", tenantID)
	}
	ctx := contexts.WithSystemScope(context.Background(), contexts.NewTenantScope(tid, purpose))
	return ctx, tid, nil
}

// identityMemberModel 租户成员查询模型（系统作用域 + 租户过滤，自动排除软删除）。
func identityMemberModel(ctx context.Context) *gdb.Model {
	return handler.Model(g.DB().Model("hg_admin_member").Ctx(ctx), &handler.Option{FilterAuth: false}).
		WhereNull("deleted_at")
}

// GetUserIDsByRoleID 按角色ID查询启用成员ID列表。
func (s *FireGoIdentityService) GetUserIDsByRoleID(ctx context.Context, tenantID string, roleID string) ([]string, error) {
	tctx, tid, err := tenantSystemCtx(tenantID, "gflow-identity")
	if err != nil {
		return nil, err
	}
	rid, err := strconv.ParseInt(strings.TrimSpace(roleID), 10, 64)
	if err != nil || rid <= 0 {
		return nil, gerror.Newf("非法的角色标识：%q", roleID)
	}
	vals, err := identityMemberModel(tctx).
		Where("tenant_id", tid).
		Where("role_id", rid).
		Where("status", 1).
		Fields("id").
		Array()
	if err != nil {
		return nil, err
	}
	return stringsOf(vals), nil
}

// GetDepartmentManagerUserID 获取部门主管成员ID。
func (s *FireGoIdentityService) GetDepartmentManagerUserID(ctx context.Context, tenantID string, departmentID string) (string, error) {
	tctx, tid, err := tenantSystemCtx(tenantID, "gflow-identity")
	if err != nil {
		return "", err
	}
	did, err := strconv.ParseInt(strings.TrimSpace(departmentID), 10, 64)
	if err != nil || did <= 0 {
		return "", gerror.Newf("非法的部门标识：%q", departmentID)
	}
	val, err := handler.Model(g.DB().Model("hg_admin_dept").Ctx(tctx), &handler.Option{FilterAuth: false}).
		Where("tenant_id", tid).Where("id", did).Value("leader")
	if err != nil {
		return "", err
	}
	leader := strings.TrimSpace(val.String())
	if leader == "" {
		return "", nil
	}
	if leaderId, parseErr := strconv.ParseInt(leader, 10, 64); parseErr == nil && leaderId > 0 {
		cnt, cerr := identityMemberModel(tctx).
			Where("tenant_id", tid).Where("id", leaderId).Where("status", 1).Count()
		if cerr != nil {
			return "", cerr
		}
		if cnt > 0 {
			return strconv.FormatInt(leaderId, 10), nil
		}
		return "", nil
	}
	// leader 字段可能存姓名/账号：回查同租户启用成员。
	vals, qerr := identityMemberModel(tctx).
		Where("tenant_id", tid).
		Where("dept_id", did).
		Where("status", 1).
		Where("(real_name = ? OR username = ?)", leader, leader).
		Fields("id").
		Array()
	if qerr != nil {
		return "", qerr
	}
	ids := stringsOf(vals)
	if len(ids) == 0 {
		return "", nil
	}
	return ids[0], nil
}

// GetUserIDsByGroupID FireGo 无用户组概念，返回空列表。
func (s *FireGoIdentityService) GetUserIDsByGroupID(ctx context.Context, tenantID string, groupID string) ([]string, error) {
	if _, _, err := tenantSystemCtx(tenantID, "gflow-identity"); err != nil {
		return nil, err
	}
	return []string{}, nil
}

// GetUserIDsByDepartmentID 按部门ID查询启用成员ID列表。
func (s *FireGoIdentityService) GetUserIDsByDepartmentID(ctx context.Context, tenantID string, departmentID string) ([]string, error) {
	tctx, tid, err := tenantSystemCtx(tenantID, "gflow-identity")
	if err != nil {
		return nil, err
	}
	did, err := strconv.ParseInt(strings.TrimSpace(departmentID), 10, 64)
	if err != nil || did <= 0 {
		return nil, nil
	}
	vals, err := identityMemberModel(tctx).
		Where("tenant_id", tid).
		Where("dept_id", did).
		Where("status", 1).
		Fields("id").
		Array()
	if err != nil {
		return nil, err
	}
	return stringsOf(vals), nil
}

// GetUserManagerID 获取成员上级成员ID（成员 pid）。
func (s *FireGoIdentityService) GetUserManagerID(ctx context.Context, tenantID string, userID string) (string, error) {
	tctx, tid, err := tenantSystemCtx(tenantID, "gflow-identity")
	if err != nil {
		return "", err
	}
	uid, err := strconv.ParseInt(strings.TrimSpace(userID), 10, 64)
	if err != nil || uid <= 0 {
		return "", nil
	}
	val, err := identityMemberModel(tctx).
		Where("tenant_id", tid).Where("id", uid).Value("pid")
	if err != nil {
		return "", err
	}
	pid := val.Int64()
	if pid <= 0 {
		return "", nil
	}
	return strconv.FormatInt(pid, 10), nil
}

// GetUserManagerHierarchy 获取成员多级上级链（直接上级在前）。
func (s *FireGoIdentityService) GetUserManagerHierarchy(ctx context.Context, tenantID string, userID string, levels int) ([]string, error) {
	tctx, tid, err := tenantSystemCtx(tenantID, "gflow-identity")
	if err != nil {
		return nil, err
	}
	if levels < 0 {
		levels = 0
	}
	cur := strings.TrimSpace(userID)
	seen := map[string]bool{cur: true}
	result := make([]string, 0, levels)
	for steps := 0; cur != "" && (levels == 0 || steps < levels); steps++ {
		uid, parseErr := strconv.ParseInt(cur, 10, 64)
		if parseErr != nil || uid <= 0 {
			break
		}
		val, verr := identityMemberModel(tctx).
			Where("tenant_id", tid).Where("id", uid).Value("pid")
		if verr != nil {
			return nil, verr
		}
		pid := val.Int64()
		if pid <= 0 {
			break
		}
		next := strconv.FormatInt(pid, 10)
		if seen[next] {
			break
		}
		seen[next] = true
		result = append(result, next)
		cur = next
	}
	return result, nil
}

// GetUserDepartmentID 获取成员所属部门ID。
func (s *FireGoIdentityService) GetUserDepartmentID(ctx context.Context, tenantID string, userID string) (string, error) {
	tctx, tid, err := tenantSystemCtx(tenantID, "gflow-identity")
	if err != nil {
		return "", err
	}
	uid, err := strconv.ParseInt(strings.TrimSpace(userID), 10, 64)
	if err != nil || uid <= 0 {
		return "", nil
	}
	val, err := identityMemberModel(tctx).
		Where("tenant_id", tid).Where("id", uid).Value("dept_id")
	if err != nil {
		return "", err
	}
	deptId := val.Int64()
	if deptId <= 0 {
		return "", nil
	}
	return strconv.FormatInt(deptId, 10), nil
}

// GetRoleIDsByUserID 按成员ID查其角色ID列表。
func (s *FireGoIdentityService) GetRoleIDsByUserID(ctx context.Context, tenantID string, userID string) ([]string, error) {
	tctx, tid, err := tenantSystemCtx(tenantID, "gflow-identity")
	if err != nil {
		return nil, err
	}
	uid, err := strconv.ParseInt(strings.TrimSpace(userID), 10, 64)
	if err != nil || uid <= 0 {
		return []string{}, nil
	}
	val, err := identityMemberModel(tctx).
		Where("tenant_id", tid).Where("id", uid).Value("role_id")
	if err != nil {
		return nil, err
	}
	roleId := val.Int64()
	if roleId <= 0 {
		return []string{}, nil
	}
	return []string{strconv.FormatInt(roleId, 10)}, nil
}

// GetDepartmentIDsByUserID 按成员ID查其部门ID列表。
func (s *FireGoIdentityService) GetDepartmentIDsByUserID(ctx context.Context, tenantID string, userID string) ([]string, error) {
	deptId, err := s.GetUserDepartmentID(ctx, tenantID, userID)
	if err != nil || deptId == "" {
		return []string{}, err
	}
	return []string{deptId}, nil
}

// IsUserInTenant 判断成员是否属于目标租户（跨租户转办/发起/抄送防护）。
func (s *FireGoIdentityService) IsUserInTenant(ctx context.Context, tenantID string, userID string) (bool, error) {
	tctx, tid, err := tenantSystemCtx(tenantID, "gflow-identity")
	if err != nil {
		return false, err
	}
	uid, err := strconv.ParseInt(strings.TrimSpace(userID), 10, 64)
	if err != nil || uid <= 0 {
		return false, nil
	}
	count, err := identityMemberModel(tctx).
		Where("tenant_id", tid).Where("id", uid).Where("status", 1).Count()
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// AreUsersInTenant 批量判断成员是否属于目标租户。
func (s *FireGoIdentityService) AreUsersInTenant(ctx context.Context, tenantID string, userIDs []string) (map[string]bool, error) {
	out := make(map[string]bool, len(userIDs))
	if len(userIDs) == 0 {
		return out, nil
	}
	tctx, tid, err := tenantSystemCtx(tenantID, "gflow-identity")
	if err != nil {
		return out, err
	}
	for _, userID := range userIDs {
		out[userID] = false
		uid, parseErr := strconv.ParseInt(strings.TrimSpace(userID), 10, 64)
		if parseErr != nil || uid <= 0 {
			continue
		}
	}
	ids := make([]int64, 0, len(userIDs))
	for _, userID := range userIDs {
		if uid, parseErr := strconv.ParseInt(strings.TrimSpace(userID), 10, 64); parseErr == nil && uid > 0 {
			ids = append(ids, uid)
		}
	}
	if len(ids) == 0 {
		return out, nil
	}
	vals, err := identityMemberModel(tctx).
		Where("tenant_id", tid).WhereIn("id", ids).Where("status", 1).Fields("id").Array()
	if err != nil {
		return out, err
	}
	for _, idStr := range stringsOf(vals) {
		out[idStr] = true
	}
	return out, nil
}

// AreActiveUsers 批量判断成员存在且启用。
func (s *FireGoIdentityService) AreActiveUsers(ctx context.Context, tenantID string, userIDs []string) (map[string]bool, error) {
	return s.AreUsersInTenant(ctx, tenantID, userIDs)
}

// GetTenantAdminUserIDs 获取租户管理员（根角色/超管角色）启用成员ID列表。
func (s *FireGoIdentityService) GetTenantAdminUserIDs(ctx context.Context, tenantID string) ([]string, error) {
	tctx, tid, err := tenantSystemCtx(tenantID, "gflow-identity")
	if err != nil {
		return nil, err
	}
	vals, err := handler.Model(g.DB().Model("hg_admin_role").Ctx(tctx), &handler.Option{FilterAuth: false}).
		Where("tenant_id", tid).
		WhereIn("key", g.Slice{"tenant", "super"}).
		Fields("id").Array()
	if err != nil {
		return nil, err
	}
	roleIds := make([]int64, 0, len(vals))
	for _, v := range stringsOf(vals) {
		if rid, parseErr := strconv.ParseInt(v, 10, 64); parseErr == nil && rid > 0 {
			roleIds = append(roleIds, rid)
		}
	}
	if len(roleIds) == 0 {
		return []string{}, nil
	}
	userVals, err := identityMemberModel(tctx).
		Where("tenant_id", tid).WhereIn("role_id", roleIds).Where("status", 1).Fields("id").Array()
	if err != nil {
		return nil, err
	}
	return stringsOf(userVals), nil
}

// lookupMemberName 获取成员显示名（用于事件/台账冗余字段），同时校验租户归属。
func lookupMemberName(ctx context.Context, tid int64, userID string) string {
	uid, err := strconv.ParseInt(strings.TrimSpace(userID), 10, 64)
	if err != nil || uid <= 0 {
		return ""
	}
	uCtx := contexts.WithSystemScope(context.Background(), contexts.NewTenantScope(tid, "gflow-member-name"))
	var row struct {
		RealName string `json:"real_name" orm:"real_name"`
		Username string `json:"username" orm:"username"`
	}
	if err := handler.Model(g.DB().Model("hg_admin_member").Ctx(uCtx), &handler.Option{FilterAuth: false}).
		Where("tenant_id", tid).Where("id", uid).WhereNull("deleted_at").Fields("real_name,username").Scan(&row); err != nil {
		return ""
	}
	if strings.TrimSpace(row.RealName) != "" {
		return row.RealName
	}
	return row.Username
}

func stringsOf(vals gdb.Array) []string {
	out := make([]string, 0, len(vals))
	for _, v := range vals {
		s := strings.TrimSpace(g.NewVar(v).String())
		if s != "" && s != "0" {
			out = append(out, s)
		}
	}
	return out
}
