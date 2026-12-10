package sys

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gfile"

	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/library/cache"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/token"
	"hotgo/internal/model"
	"hotgo/internal/model/input/adminin"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
	"hotgo/utility/aikit"
)

var errTenantHandoffRollback = errors.New("tenant handoff test rollback")

func requireHandoffVerifyDB(t *testing.T) {
	t.Helper()
	name := g.DB().GetConfig().Name
	if !strings.Contains(name, "verify") && !strings.Contains(name, "test") {
		t.Fatalf("Handoff 写库测试只允许 verify/test 数据库，当前 db=%q；请使用 scripts/test-tenant.sh --fresh", name)
	}
}

func handoffTestCheck(t *testing.T, name string, ok bool, detail any) {
	t.Helper()
	if ok {
		t.Logf("  [PASS] %-58s %v", name, detail)
		return
	}
	t.Errorf("  [FAIL] %-58s %v", name, detail)
}

func handoffTestCtx(ctx context.Context, user *model.Identity) context.Context {
	return context.WithValue(ctx, consts.ContextHTTPKey, &model.Context{Data: g.Map{}, User: user})
}

func handoffUnique() string {
	return "dp1_" + strconv.FormatInt(time.Now().UnixNano(), 36)
}

func insertHandoffMember(t *testing.T, ctx context.Context, tenantId int64, deptType, roleKey string) *model.Identity {
	t.Helper()
	unique := handoffUnique()
	deptCols := dao.AdminDept.Columns()
	deptId, err := g.DB().Model(dao.AdminDept.Table()).Ctx(ctx).Data(g.Map{
		deptCols.Pid: 0, deptCols.Name: unique, deptCols.Type: deptType,
		deptCols.Level: 1, deptCols.Tree: "", deptCols.Status: consts.StatusEnabled, deptCols.TenantId: tenantId,
	}).InsertAndGetId()
	if err != nil {
		t.Fatalf("创建 Handoff 部门夹具失败: %v", err)
	}
	roleCols := dao.AdminRole.Columns()
	var roleId int64
	if roleKey == consts.SuperRoleKey {
		// super 在每个归属域内唯一，复用既有平台超管角色，仅新增独立成员关系。
		roleValue, roleErr := g.DB().Model(dao.AdminRole.Table()).Ctx(ctx).Fields(roleCols.Id).
			Where(roleCols.Key, consts.SuperRoleKey).Where(roleCols.TenantId, 0).Where(roleCols.Status, consts.StatusEnabled).Value()
		roleId = roleValue.Int64()
		if roleErr != nil || roleId <= 0 {
			t.Fatalf("读取平台超管角色夹具失败: id=%d err=%v", roleId, roleErr)
		}
	} else {
		actualRoleKey := roleKey
		if roleKey != "tenant" {
			actualRoleKey += "_" + unique
		}
		roleId, err = g.DB().Model(dao.AdminRole.Table()).Ctx(ctx).Data(g.Map{
			roleCols.Name: unique, roleCols.Key: actualRoleKey, roleCols.Pid: 0, roleCols.Level: 1, roleCols.Tree: "",
			roleCols.DataScope: consts.RoleDataSelfAndAllSub, roleCols.Status: consts.StatusEnabled, roleCols.TenantId: tenantId,
		}).InsertAndGetId()
		if err != nil {
			t.Fatalf("创建 Handoff 角色夹具失败: %v", err)
		}
	}
	accountCols := dao.AdminAccount.Columns()
	accountId, err := g.DB().Model(dao.AdminAccount.Table()).Ctx(ctx).Data(g.Map{
		accountCols.Username: unique, accountCols.Salt: "unused", accountCols.PasswordHash: "unused", accountCols.Status: consts.StatusEnabled,
	}).InsertAndGetId()
	if err != nil {
		t.Fatalf("创建 Handoff 账号夹具失败: %v", err)
	}
	memberCols := dao.AdminMember.Columns()
	memberId, err := g.DB().Model(dao.AdminMember.Table()).Ctx(ctx).Data(g.Map{
		memberCols.AccountId: accountId, memberCols.Username: unique, memberCols.RealName: unique,
		memberCols.Salt: "unused", memberCols.PasswordHash: "unused", memberCols.Pid: 0, memberCols.Level: 1, memberCols.Tree: "",
		memberCols.DeptId: deptId, memberCols.RoleId: roleId, memberCols.TenantId: tenantId, memberCols.Status: consts.StatusEnabled,
	}).InsertAndGetId()
	if err != nil {
		t.Fatalf("创建 Handoff 成员夹具失败: %v", err)
	}
	return &model.Identity{
		Id: memberId, AccountId: accountId, DeptId: deptId, RoleId: roleId, RoleKey: roleKey,
		TenantId: tenantId, DeptType: deptType, Username: unique, RealName: unique, App: consts.AppAdmin,
	}
}

func handoffRequestWithToken(raw string) *ghttp.Request {
	req := httptest.NewRequest(http.MethodGet, "/tenant/member/info", nil)
	req.Header.Set("Authorization", "Bearer "+raw)
	return &ghttp.Request{Request: req}
}

func TestTenantHandoffDP01ToDP08(t *testing.T) {
	requireHandoffVerifyDB(t)
	cache.InitForTest()
	oldTokenConfig := token.GetConfig()
	token.SetConfig(&model.TokenConfig{SecretKey: "{{SECRET_dtcsoymb}}", Expires: 3600, MultiLogin: false})
	t.Cleanup(func() { token.SetConfig(oldTokenConfig) })

	err := g.DB().Transaction(context.Background(), func(ctx context.Context, tx gdb.TX) error {
		operator := insertHandoffMember(t, ctx, 0, consts.DeptTypeCompany, consts.SuperRoleKey)
		operator.ImpersonatorName = operator.Username
		platformCtx := handoffTestCtx(ctx, operator)
		service.AdminMember().LoadSuperAdmin(platformCtx)
		manager := insertHandoffMember(t, ctx, 0, consts.DeptTypeCompany, "manager")

		tenantCols := dao.SysTenant.Columns()
		tenantId, err := g.DB().Model(dao.SysTenant.Table()).Ctx(ctx).Data(g.Map{
			tenantCols.Name: "DP1 目标租户", tenantCols.Code: handoffUnique(), tenantCols.Status: consts.TenantStatusEnabled,
		}).InsertAndGetId()
		if err != nil {
			t.Fatalf("创建目标租户夹具失败: %v", err)
		}
		target := insertHandoffMember(t, ctx, tenantId, consts.DeptTypeTenant, "tenant")
		tenantCtx := handoffTestCtx(ctx, target)

		_, err = service.SysTenant().Handoff(tenantCtx, &sysin.TenantHandoffInp{TenantId: tenantId})
		handoffTestCheck(t, "DP01 非平台身份拒签", err != nil && strings.Contains(err.Error(), "平台"), err)

		_, err = service.SysTenant().Handoff(handoffTestCtx(ctx, manager), &sysin.TenantHandoffInp{TenantId: tenantId})
		handoffTestCheck(t, "DP02 平台非超管拒签", err != nil && strings.Contains(err.Error(), "超级管理员"), err)

		disabledId, err := g.DB().Model(dao.SysTenant.Table()).Ctx(ctx).Data(g.Map{
			tenantCols.Name: "DP1 停用租户", tenantCols.Code: "dp1_disabled_" + strconv.FormatInt(time.Now().UnixNano(), 36), tenantCols.Status: consts.TenantStatusDisabled,
		}).InsertAndGetId()
		if err != nil {
			t.Fatalf("创建停用租户夹具失败: %v", err)
		}
		_, err = service.SysTenant().Handoff(platformCtx, &sysin.TenantHandoffInp{TenantId: disabledId})
		handoffTestCheck(t, "DP03a 停用租户拒签", err != nil && strings.Contains(err.Error(), "停用"), err)
		expiredId, err := g.DB().Model(dao.SysTenant.Table()).Ctx(ctx).Data(g.Map{
			tenantCols.Name: "DP1 过期租户", tenantCols.Code: "dp1_expired_" + strconv.FormatInt(time.Now().UnixNano(), 36),
			tenantCols.Status: consts.TenantStatusEnabled, tenantCols.ExpireAt: time.Now().Add(-time.Hour),
		}).InsertAndGetId()
		if err != nil {
			t.Fatalf("创建过期租户夹具失败: %v", err)
		}
		_, err = service.SysTenant().Handoff(platformCtx, &sysin.TenantHandoffInp{TenantId: expiredId})
		handoffTestCheck(t, "DP03b 过期租户拒签", err != nil && strings.Contains(err.Error(), "到期"), err)
		_, err = service.SysTenant().Handoff(platformCtx, &sysin.TenantHandoffInp{TenantId: tenantId, Mode: "invalid"})
		handoffTestCheck(t, "DP03c 非法代理模式拒签", err != nil && strings.Contains(err.Error(), "代理模式"), err)

		issued, err := service.SysTenant().Handoff(platformCtx, &sysin.TenantHandoffInp{TenantId: tenantId, Mode: consts.HandoffModeSuper})
		if err != nil {
			handoffTestCheck(t, "DP04 正常签发票据", false, err)
			return errTenantHandoffRollback
		}
		handoffTestCheck(t, "DP04a 30秒随机票据", len(issued.Ticket) == 64 && issued.ExpiresIn == 30 && issued.TargetTenantId == tenantId, g.Map{"targetTenantId": issued.TargetTenantId, "mode": issued.Mode, "expiresIn": issued.ExpiresIn})
		login, err := service.AdminSite().HandoffLogin(ctx, &adminin.HandoffLoginInp{Ticket: issued.Ticket})
		if err != nil {
			handoffTestCheck(t, "DP04b 正常兑换代理Token", false, err)
			return errTenantHandoffRollback
		}
		proxy, parseErr := token.ParseLoginUser(handoffRequestWithToken(login.Token))
		handoffTestCheck(t, "DP04b 正常兑换代理Token", parseErr == nil && proxy.TenantId == tenantId && proxy.Id == target.Id && proxy.ImpersonatedBy == operator.Id && proxy.ImpersonatorName == operator.Username && proxy.ImpersonateMode == consts.HandoffModeSuper && login.TenantName == "DP1 目标租户", parseErr)

		_, err = service.AdminSite().HandoffLogin(ctx, &adminin.HandoffLoginInp{Ticket: issued.Ticket})
		handoffTestCheck(t, "DP05 一次性票据防重放", err != nil, err)

		expiredTicket := strings.Repeat("a", 64)
		expiredPayload := &model.TenantHandoffTicket{TenantId: tenantId, TenantName: "DP1 目标租户", MemberId: target.Id, ImpersonatedBy: operator.Id, ImpersonatorName: operator.Username, Mode: consts.HandoffModeReadonly}
		if err = cache.Instance().Set(ctx, consts.CacheTenantHandoffPrefix+expiredTicket, expiredPayload, time.Nanosecond); err != nil {
			t.Fatalf("写入过期票据夹具失败: %v", err)
		}
		time.Sleep(20 * time.Millisecond)
		_, err = service.AdminSite().HandoffLogin(ctx, &adminin.HandoffLoginInp{Ticket: expiredTicket})
		handoffTestCheck(t, "DP06 过期票据拒绝", err != nil, err)

		customerToken, _, err := token.Login(ctx, target)
		if err != nil {
			t.Fatalf("签发客户 Token 失败: %v", err)
		}
		issuedAgain, err := service.SysTenant().Handoff(platformCtx, &sysin.TenantHandoffInp{TenantId: tenantId, Mode: consts.HandoffModeReadonly})
		if err != nil {
			handoffTestCheck(t, "DP07 readonly 签发", false, err)
			return errTenantHandoffRollback
		}
		loginAgain, err := service.AdminSite().HandoffLogin(ctx, &adminin.HandoffLoginInp{Ticket: issuedAgain.Ticket})
		if err != nil {
			handoffTestCheck(t, "DP07 readonly 兑换", false, err)
			return errTenantHandoffRollback
		}
		_, customerErr := token.ParseLoginUser(handoffRequestWithToken(customerToken))
		proxyReadonly, proxyErr := token.ParseLoginUser(handoffRequestWithToken(loginAgain.Token))
		handoffTestCheck(t, "DP07a 代理不踢客户且readonly保留", customerErr == nil && proxyErr == nil && proxyReadonly.ImpersonateMode == consts.HandoffModeReadonly, fmt.Sprintf("customer=%v proxy=%v", customerErr, proxyErr))
		bindCtx := handoffTestCtx(ctx, nil)
		bindErr := service.AdminSite().BindUserContext(bindCtx, proxyReadonly)
		bound := contexts.GetUser(bindCtx)
		handoffTestCheck(t, "DP07b 身份重建保留代理字段", bindErr == nil && bound != nil && bound.TenantId == tenantId && bound.ImpersonatedBy == operator.Id && bound.ImpersonatorName == operator.Username && bound.ImpersonateMode == consts.HandoffModeReadonly, bindErr)
		logoutErr := token.Logout(handoffRequestWithToken(loginAgain.Token))
		_, customerAfterLogoutErr := token.ParseLoginUser(handoffRequestWithToken(customerToken))
		handoffTestCheck(t, "DP07c 代理登出不影响客户", logoutErr == nil && customerAfterLogoutErr == nil, fmt.Sprintf("logout=%v customer=%v", logoutErr, customerAfterLogoutErr))

		auditUser := *target
		auditUser.ImpersonatedBy = operator.Id
		auditUser.ImpersonatorName = operator.Username
		auditUser.ImpersonateMode = consts.HandoffModeSuper
		req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1/tenant/member/edit", strings.NewReader(`{"status":1}`))
		req.RemoteAddr = "127.0.0.1:12345"
		req.Header.Set("X-Impersonated-By", "999")
		request := &ghttp.Request{Request: req}
		auditCtx := context.WithValue(ctx, consts.ContextHTTPKey, &model.Context{Data: g.Map{"request.body": gjson.New(nil)}, Response: &model.Response{}, User: &auditUser, Module: consts.AppTenant})
		request.SetCtx(auditCtx)
		logEntry := service.SysLog().AnalysisLog(request.Context())
		handoffTestCheck(t, "DP08 代理操作日志固化审计且防伪造", logEntry.TenantId == tenantId && logEntry.HeaderData.Get("X-Impersonated-By").Int64() == operator.Id && logEntry.HeaderData.Get("X-Impersonator-Name").String() == operator.Username && logEntry.HeaderData.Get("X-Impersonate-Mode").String() == consts.HandoffModeSuper, logEntry.HeaderData)

		serverRoot, rootErr := aikit.ResolveServerRoot(gfile.Pwd())
		if rootErr != nil {
			t.Fatalf("定位 p22 迁移目录失败: %v", rootErr)
		}
		migration, readErr := os.ReadFile(filepath.Join(serverRoot, "storage/data/migrate/p22_dual_plane_handoff_pgsql.sql"))
		if readErr != nil {
			t.Fatalf("读取 p22 失败: %v", readErr)
		}
		execMigrationSQL(t, ctx, string(migration))
		button, queryErr := g.DB().Model(dao.AdminMenu.Table()).Ctx(ctx).Where(dao.AdminMenu.Columns().Name, "system_tenant_handoff").One()
		if queryErr != nil {
			t.Fatalf("读取 p22 按钮失败: %v", queryErr)
		}
		buttonCount, queryErr := g.DB().Model(dao.AdminMenu.Table()).Ctx(ctx).Where(dao.AdminMenu.Columns().Name, "system_tenant_handoff").Count()
		if queryErr != nil {
			t.Fatalf("统计 p22 按钮失败: %v", queryErr)
		}
		parent, queryErr := g.DB().Model(dao.AdminMenu.Table()).Ctx(ctx).WherePri(button[dao.AdminMenu.Columns().Pid].Int64()).One()
		if queryErr != nil {
			t.Fatalf("读取 p22 父菜单失败: %v", queryErr)
		}
		grantBefore, queryErr := g.DB().Model(dao.AdminRoleMenu.Table()).Ctx(ctx).Where(dao.AdminRoleMenu.Columns().MenuId, button[dao.AdminMenu.Columns().Id].Int64()).Count()
		if queryErr != nil {
			t.Fatalf("读取 p22 授权失败: %v", queryErr)
		}
		execMigrationSQL(t, ctx, string(migration))
		grantAfter, queryErr := g.DB().Model(dao.AdminRoleMenu.Table()).Ctx(ctx).Where(dao.AdminRoleMenu.Columns().MenuId, button[dao.AdminMenu.Columns().Id].Int64()).Count()
		if queryErr != nil {
			t.Fatalf("复核 p22 授权失败: %v", queryErr)
		}
		expectedTree := parent[dao.AdminMenu.Columns().Tree].String() + fmt.Sprintf("tr_%d ", parent[dao.AdminMenu.Columns().Id].Int64())
		handoffTestCheck(t, "DP08-MIG p22 PG双次幂等与树归属", buttonCount == 1 && button[dao.AdminMenu.Columns().Type].Int() == 3 && button[dao.AdminMenu.Columns().Permissions].String() == "/tenant/handoff" && button[dao.AdminMenu.Columns().Level].Int() == parent[dao.AdminMenu.Columns().Level].Int()+1 && button[dao.AdminMenu.Columns().Tree].String() == expectedTree && grantBefore > 0 && grantAfter == grantBefore, fmt.Sprintf("grants=%d/%d tree=%s", grantBefore, grantAfter, expectedTree))
		return errTenantHandoffRollback
	})
	if !errors.Is(err, errTenantHandoffRollback) {
		t.Fatalf("Handoff 集成测试事务必须回滚: %v", err)
	}
	service.AdminMember().LoadSuperAdmin(context.Background())
}
