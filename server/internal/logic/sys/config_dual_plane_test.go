// Package sys 系统配置双面收口回归（DP3-01，Goal FG-UPG-DP3-2026Q4）
//
// 背景：双面分离后 /tenant 后台配置页仍可读取平台密钥分组（smtp/sms/pay/...），
// 且 basic 分组的平台运维键（basicDomain 等）透出给租户，保存必撞后端拒绝。
//
// 本测试锁定：
//
//	C1 租户身份经后台配置入口读平台分组 → 全部拒绝、零密钥返回；
//	C2 租户身份读 basic → 仅返回租户可覆盖白名单键，绝不含平台运维键；
//	C3 租户（含 Handoff super 目标租户身份）写 basicName → 落库 tenant_id=T 且不污染平台默认行；
//	   写 basicDomain → 仍被拒绝；
//	C4 平台身份后台读写全部分组 → 正常；
//	C5 租户身份内部能力读取（GetSmtp/GetLogin/GetBasic/GetGeo 与提现业务 GetConfigByGroup）→ 不受收口影响；
//	C6 租户调 Ems.SendTest / Sms.SendTest → 被平台守卫拒绝；平台身份通过鉴权校验。
//
// 运行：须在 fresh 副本库上执行（写库测试，禁止裸跑连开发库），
// 夹具用 zzdp3_ 前缀，用完即清理并失效租户配置缓存。
package sys

import (
	"context"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"

	commonApi "hotgo/api/admin/common"
	"hotgo/internal/consts"
	ccommon "hotgo/internal/controller/admin/common"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm"
	"hotgo/internal/library/tenantconf"
	"hotgo/internal/model"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
)

const (
	dp3TenantId  = int64(8) // 种子租户管理员 ameng 所属租户
	dp3MemberAm  = int64(8) // ameng：租户管理员
	dp3MemberAdm = int64(1) // admin：平台超管
	dp3Mark      = "zzdp3_"
)

// dp3MemberCtx 构造真实种子成员身份上下文（memberId=1 平台 / 8 租户）。
func dp3MemberCtx(t *testing.T, memberId int64) context.Context {
	t.Helper()
	ctx := context.WithValue(context.Background(), consts.ContextHTTPKey, &model.Context{Data: g.Map{}})
	if err := service.AdminSite().BindUserContext(ctx, &model.Identity{Id: memberId, App: consts.AppAdmin, LoginAt: gtime.Now()}); err != nil {
		t.Fatalf("种子未就绪(member %d): %v", memberId, err)
	}
	return ctx
}

// dp3HandoffCtx 构造 Handoff super 目标租户身份（平台超管以租户身份进入租户面）。
func dp3HandoffCtx(t *testing.T) context.Context {
	t.Helper()
	ctx := context.WithValue(context.Background(), consts.ContextHTTPKey, &model.Context{Data: g.Map{}})
	contexts.SetUser(ctx, &model.Identity{
		Id: dp3MemberAdm, App: consts.AppAdmin, Username: "handoff-super",
		DeptType: consts.DeptTypeTenant, TenantId: dp3TenantId, LoginAt: gtime.Now(),
	})
	return ctx
}

// dp3PlatformValue 读平台默认行当前值（tenant_id=0）。
func dp3PlatformValue(t *testing.T, ctx context.Context, key string) string {
	t.Helper()
	val, err := g.DB().Model("hg_sys_config").Ctx(ctx).
		Where("group", "basic").Where("key", key).Where("tenant_id", 0).Value("value")
	if err != nil {
		t.Fatalf("读取平台默认行 %s 失败: %v", key, err)
	}
	return gconv.String(val)
}

// dp3TenantOverrideIds 返回本租户在 basic 分组已有的覆盖行 ID（清理时只删新增行）。
func dp3TenantOverrideIds(t *testing.T, ctx context.Context) []int64 {
	t.Helper()
	res, err := g.DB().Model("hg_sys_config").Ctx(ctx).
		Where("group", "basic").Where("tenant_id", dp3TenantId).Array("id")
	if err != nil {
		t.Fatalf("读取租户覆盖行失败: %v", err)
	}
	return gconv.Int64s(res)
}

// dp3CleanupConfig 清理测试产生的租户覆盖行（保留测试前已存在的行）并失效缓存。
func dp3CleanupConfig(t *testing.T, ctx context.Context, beforeIds []int64) {
	t.Helper()
	keep := make(map[int64]struct{}, len(beforeIds))
	for _, id := range beforeIds {
		keep[id] = struct{}{}
	}
	ids, err := g.DB().Model("hg_sys_config").Ctx(ctx).
		Where("group", "basic").Where("tenant_id", dp3TenantId).Array("id")
	if err != nil {
		return
	}
	for _, id := range gconv.Int64s(ids) {
		if _, ok := keep[id]; ok {
			continue
		}
		_, _ = g.DB().Model("hg_sys_config").Ctx(ctx).Where("id", id).Delete()
	}
	tenantconf.Invalidate(ctx, dp3TenantId)
	tenantconf.Invalidate(ctx, 0)
}

// C1+C2 租户经后台配置入口读取：平台分组全部拒绝；basic 仅白名单键。
func TestDp3BackstageConfigTenantReadGuard(t *testing.T) {
	ctx := dp3MemberCtx(t, dp3MemberAm)

	for _, group := range []string{"smtp", "sms", "upload", "pay", "wechat", "geo", "login", "cash"} {
		res, err := service.SysConfig().GetConfigForBackstage(ctx, &sysin.GetConfigInp{Group: group})
		if err == nil {
			keys := make([]string, 0, len(res.List))
			for k := range res.List {
				keys = append(keys, k)
			}
			t.Fatalf("租户读后台配置分组[%s]必须被拒绝，实际返回键: %v", group, keys)
		}
		if !strings.Contains(err.Error(), "平台统一配置") {
			t.Fatalf("分组[%s]错误信息应说明属于平台统一配置，实际: %v", group, err)
		}
	}

	res, err := service.SysConfig().GetConfigForBackstage(ctx, &sysin.GetConfigInp{Group: "basic"})
	if err != nil {
		t.Fatalf("租户读 basic 分组应成功: %v", err)
	}
	allowed := map[string]bool{
		"basicName": true, "basicLogo": true, "basicCopyright": true,
		"basicIcpCode": true, "basicCloseText": true,
	}
	for k := range res.List {
		if !allowed[k] {
			t.Errorf("租户读 basic 返回了非白名单键 %q", k)
		}
	}
	for _, banned := range []string{"basicDomain", "basicWsAddr", "basicSystemOpen"} {
		if _, ok := res.List[banned]; ok {
			t.Errorf("租户读 basic 泄露平台运维键 %q", banned)
		}
	}
	for _, want := range []string{"basicName", "basicLogo", "basicCopyright", "basicIcpCode", "basicCloseText"} {
		if _, ok := res.List[want]; !ok {
			t.Errorf("租户读 basic 缺少可覆盖键 %q（租户应以平台默认值为初始展示）", want)
		}
	}
}

// C3 租户与 Handoff super 写 basic：落库 tenant_id=T、不污染平台默认；写 basicDomain 被拒。
func TestDp3BackstageConfigTenantWriteScope(t *testing.T) {
	ctx := dp3MemberCtx(t, dp3MemberAm)
	beforeIds := dp3TenantOverrideIds(t, ctx)
	platformBefore := dp3PlatformValue(t, ctx, "basicName")
	defer dp3CleanupConfig(t, ctx, beforeIds)

	// 普通租户管理员写入白名单键
	if err := service.SysConfig().UpdateConfigByGroup(ctx, &sysin.UpdateConfigInp{
		Group: "basic",
		List:  g.Map{"basicName": dp3Mark + "ameng"},
	}); err != nil {
		t.Fatalf("租户写 basicName 应成功: %v", err)
	}
	tenantVal, err := g.DB().Model("hg_sys_config").Ctx(ctx).
		Where("group", "basic").Where("key", "basicName").Where("tenant_id", dp3TenantId).Value("value")
	if err != nil || gconv.String(tenantVal) != dp3Mark+"ameng" {
		t.Fatalf("租户覆盖行未落库 tenant_id=%d: val=%v err=%v", dp3TenantId, tenantVal, err)
	}
	if got := dp3PlatformValue(t, ctx, "basicName"); got != platformBefore {
		t.Fatalf("平台默认 basicName 被污染: before=%q after=%q", platformBefore, got)
	}

	// Handoff super（目标租户身份）写入白名单键
	hCtx := dp3HandoffCtx(t)
	if err := service.SysConfig().UpdateConfigByGroup(hCtx, &sysin.UpdateConfigInp{
		Group: "basic",
		List:  g.Map{"basicName": dp3Mark + "handoff"},
	}); err != nil {
		t.Fatalf("Handoff super 写 basicName 应成功: %v", err)
	}
	hVal, _ := g.DB().Model("hg_sys_config").Ctx(ctx).
		Where("group", "basic").Where("key", "basicName").Where("tenant_id", dp3TenantId).Value("value")
	if gconv.String(hVal) != dp3Mark+"handoff" {
		t.Fatalf("Handoff super 覆盖行未落库: %v", hVal)
	}
	if got := dp3PlatformValue(t, ctx, "basicName"); got != platformBefore {
		t.Fatalf("Handoff 写入污染了平台默认 basicName: %q", got)
	}

	// 写平台运维键仍被拒绝
	if err := service.SysConfig().UpdateConfigByGroup(hCtx, &sysin.UpdateConfigInp{
		Group: "basic",
		List:  g.Map{"basicDomain": dp3Mark + "evil.example.com"},
	}); err == nil {
		t.Fatal("租户写 basicDomain 必须被拒绝")
	}
}

// C4 平台身份后台读写全部分组正常。
func TestDp3BackstageConfigPlatformReadWrite(t *testing.T) {
	ctx := dp3MemberCtx(t, dp3MemberAdm)

	for _, group := range []string{"basic", "smtp", "pay", "wechat", "sms", "upload", "geo", "login", "cash", "theme"} {
		res, err := service.SysConfig().GetConfigForBackstage(ctx, &sysin.GetConfigInp{Group: group})
		if err != nil {
			t.Fatalf("平台读分组[%s]不应被拒: %v", group, err)
		}
		if len(res.List) == 0 {
			t.Fatalf("平台读分组[%s]返回空配置", group)
		}
	}

	// 平台写入：以当前值回写平台默认键（真实验证写路径，不改变数据）
	current := dp3PlatformValue(t, ctx, "basicName")
	if err := service.SysConfig().UpdateConfigByGroup(ctx, &sysin.UpdateConfigInp{
		Group: "basic",
		List:  g.Map{"basicName": current, "basicDomain": dp3PlatformValue(t, ctx, "basicDomain")},
	}); err != nil {
		t.Fatalf("平台写 basic（含平台运维键）应成功: %v", err)
	}
}

// C5 租户身份的内部能力读取不受后台收口影响（换绑发信/登录/提现业务）。
func TestDp3InternalConfigReadsUnaffected(t *testing.T) {
	ctx := dp3MemberCtx(t, dp3MemberAm)

	if _, err := service.SysConfig().GetSmtp(ctx); err != nil {
		t.Fatalf("租户身份内部 GetSmtp 不应受收口影响: %v", err)
	}
	if _, err := service.SysConfig().GetLogin(ctx); err != nil {
		t.Fatalf("租户身份内部 GetLogin 不应受收口影响: %v", err)
	}
	if _, err := service.SysConfig().GetBasic(ctx); err != nil {
		t.Fatalf("租户身份内部 GetBasic 不应受收口影响: %v", err)
	}
	if _, err := service.SysConfig().GetGeo(ctx); err != nil {
		t.Fatalf("租户身份内部 GetGeo 不应受收口影响: %v", err)
	}
	// 提现业务内部读取（logic/admin/cash.go 同路径）
	if _, err := service.SysConfig().GetConfigByGroup(ctx, &sysin.GetConfigInp{Group: "cash"}); err != nil {
		t.Fatalf("租户身份内部读取 cash 分组（提现业务）不应被拒: %v", err)
	}
}

// C6 配置联调测试通道：租户被拒、平台通过鉴权校验（不实际投递）。
func TestDp3SendTestPlatformGuard(t *testing.T) {
	tenantCtx := dp3MemberCtx(t, dp3MemberAm)

	_, err := ccommon.Ems.SendTest(tenantCtx, &commonApi.SendTestEmailReq{To: dp3Mark + "guard@example.com"})
	if err == nil {
		t.Fatal("租户调 Ems.SendTest 必须被拒绝")
	}
	if !strings.Contains(err.Error(), "仅限平台身份") {
		t.Fatalf("Ems.SendTest 应被平台身份守卫拦截，实际: %v", err)
	}

	_, err = ccommon.Sms.SendTest(tenantCtx, &commonApi.SendTestSmsReq{
		SendCodeInp: sysin.SendCodeInp{Event: dp3Mark + "guard", Mobile: "13800000000"},
	})
	if err == nil {
		t.Fatal("租户调 Sms.SendTest 必须被拒绝")
	}
	if !strings.Contains(err.Error(), "仅限平台身份") {
		t.Fatalf("Sms.SendTest 应被平台身份守卫拦截，实际: %v", err)
	}

	// 平台身份：守卫放行（此处仅验证鉴权校验结果，不触发真实投递）
	platformCtx := dp3MemberCtx(t, dp3MemberAdm)
	if _, err := service.SysConfig().GetConfigForBackstage(platformCtx, &sysin.GetConfigInp{Group: "smtp"}); err != nil {
		t.Fatalf("平台身份守卫校验失败: %v", err)
	}
	if err := hgorm.RequirePlatformIdentity(platformCtx, "配置联调测试"); err != nil {
		t.Fatalf("平台身份应通过配置联调测试守卫: %v", err)
	}
}
