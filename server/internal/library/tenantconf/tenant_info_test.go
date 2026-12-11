// 租户端只读信息接口测试（实施清单 P3「租户端租户信息接口：只读本租户信息」验收）
//
// 运行：server 目录下 go test ./internal/library/tenantconf/ -run TestTenantInfo -v
//
// 覆盖 logic/sys/tenant.go 的 Info：
//   - 租户身份只读到本租户公开字段，租户ID 由上下文解析（接口无客户端入参，无法注入他租户ID）
//   - 平台身份（tenant_id=0）返回 IsPlatform=true，无租户行
//   - 跨租户互不可见：A 负责人读到 A，B 负责人读到 B
//   - 只读模型不暴露 Config/Remark 等内部扩展字段
//   - 阻断态（blockOnMissing=true）下 hg_sys_tenant 无 tenant_id 列，兜底审计不命中，正常读取
//
// 夹具用 940 系列（租户B），与 900/910/920/930/p3open_ 错开；用完即删，不触碰种子数据。

package tenantconf_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/crypto/gmd5"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"hotgo/internal/consts"
	"hotgo/internal/service"
)

const tiTenantB = int64(940)

func tiCleanup(ctx context.Context) {
	_, _ = g.DB().Model("hg_admin_member").Ctx(ctx).Unscoped().Where("id", tiTenantB).Delete()
	_, _ = g.DB().Model("hg_admin_dept").Ctx(ctx).Where("id", tiTenantB).Delete()
	_, _ = g.DB().Model("hg_sys_tenant").Ctx(ctx).Unscoped().Where("id", tiTenantB).Delete()
}

func tiFixtureFree(ctx context.Context) bool {
	return tcCount(ctx, "hg_sys_tenant", "id", tiTenantB) == 0 &&
		tcCount(ctx, "hg_admin_dept", "id", tiTenantB) == 0 &&
		tcCount(ctx, "hg_admin_member", "id", tiTenantB) == 0
}

func tiSetup(ctx context.Context) error {
	salt := "p3infosalt"
	pwd := gmd5.MustEncryptString("123456" + salt)
	if _, err := g.DB().Model("hg_sys_tenant").Ctx(ctx).Data(g.Map{
		"id": tiTenantB, "name": "P3信息测试租户B", "code": "p3info_b", "status": consts.TenantStatusEnabled,
	}).Save(); err != nil {
		return err
	}
	if _, err := g.DB().Model("hg_admin_dept").Ctx(ctx).Data(g.Map{
		"id": tiTenantB, "pid": 100, "type": consts.DeptTypeTenant, "name": "P3信息测试租户B",
		"level": 2, "tree": "tr_100", "tenant_id": tiTenantB, "status": 1,
	}).Save(); err != nil {
		return err
	}
	if _, err := g.DB().Model("hg_admin_member").Ctx(ctx).Data(g.Map{
		"id": tiTenantB, "username": "p3info_b", "real_name": "P3信息租户B负责人", "dept_id": tiTenantB,
		"role_id": 200, "tenant_id": tiTenantB, "pid": 1, "level": 2, "tree": "tr_1",
		"salt": salt, "password_hash": pwd, "status": 1,
	}).Save(); err != nil {
		return err
	}
	return nil
}

// tiRow 读取库内指定租户行，作为只读字段一致性的期望值。
func tiRow(ctx context.Context, id int64) gdb.Record {
	one, _ := g.DB().Model("hg_sys_tenant").Ctx(ctx).Unscoped().Where("id", id).One()
	return one
}

func TestTenantInfo(t *testing.T) {
	ctx := tcCtx()
	if !tcSeedReady(ctx) {
		t.Fatal("标准种子数据未就绪，跳过租户信息基线")
	}
	if !tiFixtureFree(ctx) {
		t.Fatal("夹具 940 已被占用，跳过以免污染现有数据")
	}
	if err := tiSetup(ctx); err != nil {
		t.Fatalf("搭建租户信息夹具失败: %+v", err)
	}
	t.Cleanup(func() { tiCleanup(context.Background()) })

	c := &tcChecker{t: t}
	platform := tcMustBind(t, "admin(1)", 1)
	aLeader := tcMustBind(t, "ameng(8)", tcTenantA)
	bLeader := tcMustBind(t, "p3info_b(940)", tiTenantB)

	// ---------------- 平台身份 ----------------
	pInfo, pErr := service.SysTenant().Info(platform)
	c.check("I01 平台身份返回 IsPlatform 且无租户行",
		pErr == nil && pInfo != nil && pInfo.IsPlatform && pInfo.Id == 0 && pInfo.Name == "",
		fmt.Sprintf("err=%v info=%+v", pErr, pInfo))

	// ---------------- 租户A 只读本租户 ----------------
	aInfo, aErr := service.SysTenant().Info(aLeader)
	aRow := tiRow(ctx, tcTenantA)
	c.check("I02 租户A负责人读到本租户(Id=8)",
		aErr == nil && aInfo != nil && !aInfo.IsPlatform && aInfo.Id == tcTenantA,
		fmt.Sprintf("err=%v info=%+v", aErr, aInfo))
	c.check("I03 租户A只读字段与库内行一致",
		aInfo != nil && aRow != nil && aInfo.Name == aRow["name"].String() &&
			aInfo.Code == aRow["code"].String() && aInfo.Status == aRow["status"].Int(),
		fmt.Sprintf("info=%+v row=%v", aInfo, aRow))
	c.check("I04 租户A返回Id等于上下文解析租户",
		aInfo != nil && aInfo.Id == tcTenantOf(aLeader),
		fmt.Sprintf("info=%+v ctxTenant=%d", aInfo, tcTenantOf(aLeader)))

	// ---------------- 租户B 只读本租户 ----------------
	bInfo, bErr := service.SysTenant().Info(bLeader)
	bRow := tiRow(ctx, tiTenantB)
	c.check("I05 租户B负责人读到本租户(Id=940)",
		bErr == nil && bInfo != nil && !bInfo.IsPlatform && bInfo.Id == tiTenantB,
		fmt.Sprintf("err=%v info=%+v", bErr, bInfo))
	c.check("I06 租户B只读字段与库内行一致",
		bInfo != nil && bRow != nil && bInfo.Name == bRow["name"].String() && bInfo.Code == bRow["code"].String(),
		fmt.Sprintf("info=%+v row=%v", bInfo, bRow))

	// ---------------- 跨租户互不可见 ----------------
	c.check("I07 跨租户互不可见(A≠B 且各自等于自身上下文)",
		aInfo != nil && bInfo != nil && aInfo.Id != bInfo.Id &&
			aInfo.Id == tcTenantOf(aLeader) && bInfo.Id == tcTenantOf(bLeader),
		fmt.Sprintf("aInfo=%+v bInfo=%+v", aInfo, bInfo))

	// ---------------- 阻断态下正常读取（hg_sys_tenant 无 tenant_id，审计不命中） ----------------
	c.check("I08 阻断态下两租户与平台均正常读取无错误",
		aErr == nil && bErr == nil && pErr == nil,
		fmt.Sprintf("aErr=%v bErr=%v pErr=%v", aErr, bErr, pErr))

	// ---------------- 只读模型不暴露内部扩展字段 ----------------
	aJSON, _ := json.Marshal(aInfo)
	c.check("I09 只读模型不暴露 config/remark 内部字段",
		!strings.Contains(string(aJSON), "\"config\"") && !strings.Contains(string(aJSON), "\"remark\""),
		string(aJSON))

	t.Logf("P3 租户端只读信息接口断言：通过 %d，失败 %d", c.pass, c.fail)
}
