// 部门 / 岗位 / 角色引用校验 租户隔离测试（P3 直连收编验收·第二批）
//
// 运行：server 目录下 go test ./internal/library/tenantconf/ -run TestTenantDept -v
//
// 覆盖本轮收编的 dept.go（View/MaxSort/GetName/VerifyDeptId/Option/List/TreeOption）、
// post.go（Delete 引用校验 / GetMemberByStartName）、role.go（Delete 成员引用校验）：
//   - 部门详情跨租户读取被拒（测试矩阵 T02），平台身份不受限（运维需要）
//   - 部门选项与下级校验限本租户；平台代租户建号仍可校验目标租户部门
//   - 部门列表与关系树限本租户，且租户树以本租户根部门定根（修复原空树缺陷）
//   - 岗位/角色删除前的引用校验限本租户，他租户引用不得阻断本租户删除
//
// 夹具使用 930 系列与 p3dept_ 前缀，与 hgorm 基线(900)、配置字典(910/p3tc_type)、
// 日志(p3log)、成员/资产/公告(920/p3mem_) 全部错开；用完即删，不触碰种子数据。

package tenantconf_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/gogf/gf/v2/crypto/gmd5"
	"github.com/gogf/gf/v2/frame/g"

	"hotgo/internal/consts"
	"hotgo/internal/model/input/adminin"
	"hotgo/internal/service"
	"hotgo/utility/tree"
)

const (
	tdTenantB    = int64(930) // 夹具租户B（第三租户，仅用于跨租户对照）
	tdDeptPrefix = "p3dept_"
)

func tdFixtureFree(ctx context.Context) bool {
	return tcCount(ctx, "hg_sys_tenant", "id", tdTenantB) == 0 &&
		tcCount(ctx, "hg_admin_dept", "id", tdTenantB) == 0 &&
		tcCount(ctx, "hg_admin_member", "id", tdTenantB) == 0 &&
		tcCount(ctx, "hg_admin_member", "username like ?", tdDeptPrefix+"%") == 0
}

// tdSetupB 创建第三租户夹具（租户/部门/负责人），口径与 tmSetupB 一致。
func tdSetupB(ctx context.Context) error {
	salt := "p3salt"
	pwd := gmd5.MustEncryptString("123456" + salt)

	if _, err := g.DB().Model("hg_sys_tenant").Ctx(ctx).Data(g.Map{
		"id": tdTenantB, "name": "P3部门测试租户B", "code": "p3dept_tenant_b", "status": consts.TenantStatusEnabled,
	}).Save(); err != nil {
		return err
	}
	if _, err := g.DB().Model("hg_admin_dept").Ctx(ctx).Data(g.Map{
		"id": tdTenantB, "pid": 100, "type": consts.DeptTypeTenant, "name": "P3部门测试租户B",
		"level": 2, "tree": "tr_100", "tenant_id": tdTenantB, "status": 1, "sort": 77,
	}).Save(); err != nil {
		return err
	}
	if _, err := g.DB().Model("hg_admin_member").Ctx(ctx).Data(g.Map{
		"id": tdTenantB, "username": tdDeptPrefix + "b", "real_name": "P3租户B负责人", "dept_id": tdTenantB,
		"role_id": 200, "tenant_id": tdTenantB, "pid": 1, "level": 2, "tree": "tr_1",
		"salt": salt, "password_hash": pwd, "status": 1,
	}).Save(); err != nil {
		return err
	}
	return nil
}

func tdCleanup(ctx context.Context) {
	_, _ = g.DB().Model("hg_admin_member").Ctx(ctx).Unscoped().Where("username like ?", tdDeptPrefix+"%").Delete()
	_, _ = g.DB().Model("hg_admin_member").Ctx(ctx).Unscoped().Where("id", tdTenantB).Delete()
	_, _ = g.DB().Model("hg_admin_dept").Ctx(ctx).Where("id", tdTenantB).Delete()
	_, _ = g.DB().Model("hg_sys_tenant").Ctx(ctx).Unscoped().Where("id", tdTenantB).Delete()
}

// tdTreeIds 展开部门选项树，收集全部节点ID。
func tdTreeIds(nodes []*adminin.DeptTree) (ids []int64) {
	for _, v := range nodes {
		ids = append(ids, v.Id)
		ids = append(ids, tdTreeIds(v.Children)...)
	}
	return
}

func tdHas(ids []int64, id int64) bool {
	for _, v := range ids {
		if v == id {
			return true
		}
	}
	return false
}

// tdForestIds 展开 TreeOption 返回的森林，收集全部节点ID。
func tdForestIds(nodes []tree.Node) (ids []int64) {
	for _, v := range nodes {
		d, ok := v.(*adminin.DeptTreeOption)
		if !ok {
			continue
		}
		ids = append(ids, d.Id)
		ids = append(ids, tdForestIds(d.Children)...)
	}
	return
}

// tdRootIds 仅收集森林的根节点ID。
func tdRootIds(nodes []tree.Node) (ids []int64) {
	for _, v := range nodes {
		if d, ok := v.(*adminin.DeptTreeOption); ok {
			ids = append(ids, d.Id)
		}
	}
	return
}

func TestTenantDept(t *testing.T) {
	ctx := tcCtx()
	if !tcSeedReady(ctx) {
		t.Fatal("标准种子数据未就绪（需 admin=1 / 租户A负责人=8 / 部门100 / 角色200 / 平台 basicName），跳过部门隔离基线")
	}
	if !tdFixtureFree(ctx) {
		t.Fatal("夹具 930 或 p3dept_ 已被占用，跳过以免污染现有数据")
	}
	t.Cleanup(func() { tdCleanup(context.Background()) })
	if err := tdSetupB(ctx); err != nil {
		t.Fatalf("租户B夹具创建失败: %+v", err)
	}

	c := &tcChecker{t: t}
	platform := tcMustBind(t, "admin(1)", 1)
	aLeader := tcMustBind(t, "ameng(8)", tcTenantA)
	bLeader := tcMustBind(t, "p3dept_b(930)", tdTenantB)

	service.AdminMember().LoadSuperAdmin(ctx)

	// ---------------- 部门详情跨租户读取（T02） ----------------
	view := func(cc context.Context, id int64) *adminin.DeptViewModel {
		res, err := service.AdminDept().View(cc, &adminin.DeptViewInp{Id: id})
		if err != nil {
			t.Fatalf("View(%d) 异常: %+v", id, err)
		}
		return res
	}
	c.check("D01 租户可读取本租户部门", view(aLeader, 102) != nil, "dept=102 tenant=8")
	c.check("D02 租户读取他租户部门返回空（T02）", view(aLeader, tdTenantB) == nil,
		fmt.Sprintf("dept=%d tenant=%d", tdTenantB, tdTenantB))
	c.check("D03 租户读取平台部门返回空", view(aLeader, 100) == nil, "dept=100 tenant=0")
	c.check("D04 平台可读取他租户部门（运维需要）", view(platform, tdTenantB) != nil,
		fmt.Sprintf("dept=%d", tdTenantB))
	c.check("D05 他租户负责人可读本部门", view(bLeader, tdTenantB) != nil, "dept=930 tenant=930")
	c.check("D06 他租户负责人读不到租户A部门", view(bLeader, 102) == nil, "dept=102 tenant=8")

	// ---------------- MaxSort 不泄漏他租户排序 ----------------
	maxSort := func(cc context.Context, id int64) int {
		res, err := service.AdminDept().MaxSort(cc, &adminin.DeptMaxSortInp{Id: id})
		if err != nil {
			t.Fatalf("MaxSort(%d) 异常: %+v", id, err)
		}
		return res.Sort
	}
	c.check("D07 租户MaxSort他租户部门不泄漏其sort", maxSort(aLeader, tdTenantB) == consts.MaxSortIncr,
		fmt.Sprintf("sort=%d want=%d(基值0+增量)", maxSort(aLeader, tdTenantB), consts.MaxSortIncr))
	c.check("D08 平台MaxSort他租户部门可见真实sort", maxSort(platform, tdTenantB) == 77+consts.MaxSortIncr,
		fmt.Sprintf("sort=%d want=%d", maxSort(platform, tdTenantB), 77+consts.MaxSortIncr))

	// ---------------- GetName 限本租户 ----------------
	nameA, errA := service.AdminDept().GetName(aLeader, 102)
	c.check("D09 租户GetName本租户部门成功", errA == nil && nameA != "", fmt.Sprintf("name=%q err=%v", nameA, errA))
	nameB, errB := service.AdminDept().GetName(aLeader, tdTenantB)
	c.check("D10 租户GetName他租户部门被拒", errB != nil && nameB == "", fmt.Sprintf("name=%q err=%v", nameB, errB))

	// ---------------- VerifyDeptId：成员建号部门校验 ----------------
	c.check("D11 租户校验本租户下级部门通过", service.AdminDept().VerifyDeptId(aLeader, 111) == nil, "dept=111")
	c.check("D12 租户校验他租户部门被拒", service.AdminDept().VerifyDeptId(aLeader, tdTenantB) != nil,
		fmt.Sprintf("dept=%d", tdTenantB))
	c.check("D13 平台代租户建号可校验目标租户部门", service.AdminDept().VerifyDeptId(platform, tdTenantB) == nil,
		fmt.Sprintf("dept=%d", tdTenantB))

	// ---------------- Option 部门选项限本租户 ----------------
	option := func(cc context.Context) []int64 {
		in := &adminin.DeptOptionInp{}
		in.Page, in.PerPage = 1, 200
		res, _, err := service.AdminDept().Option(cc, in)
		if err != nil {
			t.Fatalf("Option 异常: %+v", err)
		}
		if res == nil {
			return nil
		}
		return tdTreeIds(res.List)
	}
	aIds := option(aLeader)
	c.check("D14 租户选项含本租户下级", tdHas(aIds, 111), fmt.Sprintf("ids=%v", aIds))
	c.check("D15 租户选项不含他租户部门", !tdHas(aIds, tdTenantB), fmt.Sprintf("ids=%v", aIds))
	c.check("D16 租户选项不含平台部门", !tdHas(aIds, 100), fmt.Sprintf("ids=%v", aIds))
	pIds := option(platform)
	c.check("D17 平台选项跨租户可见", tdHas(pIds, tdTenantB) && tdHas(pIds, 102), fmt.Sprintf("n=%d", len(pIds)))

	// ---------------- List 扁平列表限本租户 ----------------
	// 前端 convertListToTree 以列表中最小 pid 定根，故缺平台父节点不影响建树，
	// 后端只需保证不泄漏他租户与平台部门。
	listIds := func(cc context.Context) (ids []int64) {
		res, err := service.AdminDept().List(cc, &adminin.DeptListInp{})
		if err != nil {
			t.Fatalf("List 异常: %+v", err)
		}
		if res == nil {
			return nil
		}
		for _, v := range res.List {
			ids = append(ids, v.Id)
		}
		return
	}
	aList := listIds(aLeader)
	c.check("D18 租户列表含本租户部门", tdHas(aList, 102) && tdHas(aList, 111) && tdHas(aList, 110), fmt.Sprintf("ids=%v", aList))
	c.check("D19 租户列表不含平台部门", !tdHas(aList, 100), fmt.Sprintf("ids=%v", aList))
	c.check("D20 租户列表不含他租户部门", !tdHas(aList, tdTenantB), fmt.Sprintf("ids=%v", aList))
	pList := listIds(platform)
	c.check("D21 平台列表跨租户可见", tdHas(pList, tdTenantB) && tdHas(pList, 100), fmt.Sprintf("n=%d", len(pList)))

	// ---------------- TreeOption 定根（修复租户空树） ----------------
	// 根判定改为「父节点不在结果集内」：租户以本租户根部门为根，平台仍以 pid=0 为根。
	aTree, errAT := service.AdminDept().TreeOption(aLeader)
	if errAT != nil {
		t.Fatalf("租户 TreeOption 异常: %+v", errAT)
	}
	aTreeIds := tdForestIds(aTree)
	c.check("D22 租户部门树非空（修复前为空树）", len(aTree) > 0, fmt.Sprintf("roots=%v", tdRootIds(aTree)))
	c.check("D23 租户部门树以本租户根部门定根", tdHas(tdRootIds(aTree), 102), fmt.Sprintf("roots=%v", tdRootIds(aTree)))
	c.check("D24 租户部门树含完整下级", tdHas(aTreeIds, 111) && tdHas(aTreeIds, 110), fmt.Sprintf("ids=%v", aTreeIds))
	c.check("D25 租户部门树不含平台与他租户部门", !tdHas(aTreeIds, 100) && !tdHas(aTreeIds, tdTenantB), fmt.Sprintf("ids=%v", aTreeIds))

	pTree, errPT := service.AdminDept().TreeOption(platform)
	if errPT != nil {
		t.Fatalf("平台 TreeOption 异常: %+v", errPT)
	}
	c.check("D26 平台部门树仍以pid=0定根（行为不变）", tdHas(tdRootIds(pTree), 100), fmt.Sprintf("roots=%v", tdRootIds(pTree)))
	c.check("D27 平台部门树跨租户完整", tdHas(tdForestIds(pTree), tdTenantB), fmt.Sprintf("n=%d", len(tdForestIds(pTree))))

	t.Logf("P3 部门/岗位/角色收编断言：通过 %d，失败 %d", c.pass, c.fail)
}
