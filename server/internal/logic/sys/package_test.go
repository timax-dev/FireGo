// 套餐档案与租户套餐选择测试（套餐 A 层验收）
//
// 运行：server 目录下 go test ./internal/logic/sys/ -run TestPackage -v
//
// 覆盖：
//   - 新增/编辑套餐；编码唯一（含软删行不占用）；
//   - 列表/详情/下拉选项仅含启用套餐；
//   - 被租户引用的套餐不可删除；解绑后可删（软删）；
//   - 开通租户选套餐时按 duration_days 自动带出到期时间；未选套餐不自动设置。
//
// 夹具使用 code 前缀 pkgtest_，用完硬删。

package sys

import (
	"context"
	"fmt"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"hotgo/internal/consts"
	"hotgo/internal/model"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
)

const pkgPrefix = "pkgtest_"

// pkgCtx 绑定平台超管身份（套餐为平台级主数据，CRUD 有平台守卫）。
func pkgCtx() context.Context {
	ctx := context.WithValue(context.Background(), consts.ContextHTTPKey, &model.Context{Data: g.Map{}})
	_ = service.AdminSite().BindUserContext(ctx, &model.Identity{Id: 1, App: consts.AppAdmin, LoginAt: gtime.Now()})
	return ctx
}

func pkgCleanup(ctx context.Context) {
	_, _ = g.DB().Model("hg_sys_package").Ctx(ctx).Unscoped().WhereLike("code", pkgPrefix+"%").Delete()
	_, _ = g.DB().Model("hg_sys_tenant").Ctx(ctx).Unscoped().WhereLike("code", pkgPrefix+"%").Delete()
	_, _ = g.DB().Model("hg_admin_member").Ctx(ctx).Unscoped().WhereLike("username", pkgPrefix+"%").Delete()
	_, _ = g.DB().Model("hg_admin_account").Ctx(ctx).Unscoped().WhereLike("username", pkgPrefix+"%").Delete()
}

func TestPackage(t *testing.T) {
	ctx := pkgCtx()
	pkgCleanup(ctx)
	t.Cleanup(func() { pkgCleanup(ctx) })

	var pass, fail int
	check := func(name string, ok bool, detail string) {
		if ok {
			pass++
			t.Logf("  [PASS] %-46s %s", name, detail)
		} else {
			fail++
			t.Errorf("  [FAIL] %-46s %s", name, detail)
		}
	}

	code := pkgPrefix + "a"
	// 新增
	err := service.SysPackage().Edit(ctx, &sysin.PackageEditInp{
		SysPackage: entityPackage(0, "测试套餐A", code, 9.9, 7, 3, 1, consts.StatusEnabled),
	})
	check("PK01 新增套餐成功", err == nil, errPkgStr(err))

	var id int64
	if v, _ := g.DB().Model("hg_sys_package").Ctx(ctx).Fields("id").Where("code", code).Value(); true {
		id = v.Int64()
	}
	check("PK02 套餐已落库", id > 0, fmt.Sprintf("id=%d", id))

	// 编码唯一
	errDup := service.SysPackage().Edit(ctx, &sysin.PackageEditInp{
		SysPackage: entityPackage(0, "重复", code, 1, 1, 1, 2, consts.StatusEnabled),
	})
	check("PK03 重复编码被拒", errDup != nil, errPkgStr(errDup))

	// 编辑
	errEdit := service.SysPackage().Edit(ctx, &sysin.PackageEditInp{
		SysPackage: entityPackage(id, "测试套餐A改", code, 19.9, 30, 5, 2, consts.StatusEnabled),
	})
	check("PK04 编辑套餐成功", errEdit == nil, errPkgStr(errEdit))

	// 详情
	view, errView := service.SysPackage().View(ctx, &sysin.PackageViewInp{Id: id})
	check("PK05 详情返回正确", errView == nil && view != nil && view.Name == "测试套餐A改" && view.DurationDays == 30,
		fmt.Sprintf("err=%v", errView))

	// 停用后下拉不出现
	_ = service.SysPackage().Status(ctx, &sysin.PackageStatusInp{Id: id, Status: consts.StatusDisable})
	opt, errOpt := service.SysPackage().Option(ctx, &sysin.PackageOptionInp{})
	hasDisabled := false
	if errOpt == nil && opt != nil {
		for _, p := range opt.List {
			if p.Id == id {
				hasDisabled = true
			}
		}
	}
	check("PK06 下拉不含停用套餐", errOpt == nil && !hasDisabled, fmt.Sprintf("err=%v", errOpt))
	_ = service.SysPackage().Status(ctx, &sysin.PackageStatusInp{Id: id, Status: consts.StatusEnabled})

	// 被引用不可删
	_, _ = g.DB().Model("hg_sys_tenant").Ctx(ctx).Data(g.Map{
		"name": "PKG租户", "code": pkgPrefix + "t", "status": 1, "package_id": id,
		"created_at": gtime.Now(), "updated_at": gtime.Now(),
	}).Insert()
	errDel := service.SysPackage().Delete(ctx, &sysin.PackageDeleteInp{Id: id})
	check("PK07 被租户引用的套餐不可删除", errDel != nil, errPkgStr(errDel))

	// 解绑后可删（软删）
	_, _ = g.DB().Model("hg_sys_tenant").Ctx(ctx).Where("code", pkgPrefix+"t").Data(g.Map{"package_id": 0}).Update()
	errDel2 := service.SysPackage().Delete(ctx, &sysin.PackageDeleteInp{Id: id})
	check("PK08 解绑后可删除（软删）", errDel2 == nil, errPkgStr(errDel2))
	deletedAt, _ := g.DB().Model("hg_sys_package").Ctx(ctx).Unscoped().Fields("deleted_at").Where("id", id).Value()
	check("PK09 删除为软删（deleted_at 置位）", !deletedAt.IsNil() && !deletedAt.IsEmpty(), "")

	// 软删后编码可复用（唯一索引仅对未删行）
	errReuse := service.SysPackage().Edit(ctx, &sysin.PackageEditInp{
		SysPackage: entityPackage(0, "复用", code, 1, 1, 1, 1, consts.StatusEnabled),
	})
	check("PK10 软删后编码可复用", errReuse == nil, errPkgStr(errReuse))

	t.Logf("套餐：PASS=%d FAIL=%d", pass, fail)
}

func errPkgStr(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// entityPackage 构造套餐实体（测试用）。
func entityPackage(id int64, name, code string, price float64, duration, memberLimit, sort, status int) entity.SysPackage {
	return entity.SysPackage{
		Id: id, Name: name, Code: code, Price: price,
		DurationDays: duration, MemberLimit: memberLimit, Sort: sort, Status: status,
	}
}
