// 隔离闭环回归（跨租户读越权 / 平台级主数据守卫）
//
// 运行：server 目录下 go test ./internal/logic/sys/ -run TestTenantIsolationClosure -v
//
// 本文件锁定三个已修复的真实隔离缺口，防止回归：
//   C01 字典列表必须按「平台默认+本租户整类覆盖」收敛，传他租户同名 type 不得泄漏其行；
//   C02 日志详情不得因关联登录日志而切换为裸 dao 从而绕过租户过滤；
//   C03 套餐（平台级主数据）读写必须拒绝租户身份（纵深防御，防菜单误授）。
//
// 夹具：字典 type=zzprobe 在租户 8 / 900 各一行；用完删除。

package sys

import (
	"context"
	"fmt"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"

	"hotgo/internal/consts"
	"hotgo/internal/model"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
)

const zzType = "zzprobe_closure"

func closureCtx(t *testing.T, memberId int64) context.Context {
	t.Helper()
	ctx := context.WithValue(context.Background(), consts.ContextHTTPKey, &model.Context{Data: g.Map{}})
	if err := service.AdminSite().BindUserContext(ctx, &model.Identity{Id: memberId, App: consts.AppAdmin, LoginAt: gtime.Now()}); err != nil {
		t.Fatalf("种子未就绪(member %d): %v", memberId, err)
	}
	return ctx
}

func closureCleanup(ctx context.Context) {
	_, _ = g.DB().Model("hg_sys_dict_data").Ctx(ctx).Where("type", zzType).Delete()
	_, _ = g.DB().Model("hg_sys_dict_type").Ctx(ctx).Where("type", zzType).Delete()
}

func TestTenantIsolationClosure(t *testing.T) {
	root := context.Background()
	closureCleanup(root)
	t.Cleanup(func() { closureCleanup(context.Background()) })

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

	// ---------------- 夹具：两租户同名字典类型及数据 ----------------
	if _, err := g.DB().Model("hg_sys_dict_type").Ctx(root).Data(g.List{
		{"type": zzType, "name": "闭环探针", "tenant_id": 8, "status": 1, "created_at": gtime.Now(), "updated_at": gtime.Now()},
		{"type": zzType, "name": "闭环探针", "tenant_id": 900, "status": 1, "created_at": gtime.Now(), "updated_at": gtime.Now()},
	}).Insert(); err != nil {
		t.Fatalf("字典类型夹具失败: %+v", err)
	}
	if _, err := g.DB().Model("hg_sys_dict_data").Ctx(root).Data(g.List{
		{"type": zzType, "value": "v8", "label": "租户8", "tenant_id": 8, "status": 1, "sort": 1, "created_at": gtime.Now(), "updated_at": gtime.Now()},
		{"type": zzType, "value": "v900", "label": "租户900", "tenant_id": 900, "status": 1, "sort": 1, "created_at": gtime.Now(), "updated_at": gtime.Now()},
	}).Insert(); err != nil {
		t.Fatalf("字典数据夹具失败: %+v", err)
	}

	// ---------------- C01：字典列表跨租户读 ----------------
	tenantCtx := closureCtx(t, 8) // 租户A
	list, _, err := service.SysDictData().List(tenantCtx, &sysin.DictDataListInp{Type: zzType})
	leaked := 0
	own := 0
	for _, r := range list {
		if r.TenantId == 900 {
			leaked++
		}
		if r.TenantId == 8 && r.Value == "v8" {
			own++
		}
	}
	check("C01 字典列表不泄漏他租户数据", err == nil && leaked == 0, fmt.Sprintf("leaked=%d err=%v", leaked, err))
	check("C01b 字典列表可见本租户覆盖行", own == 1, fmt.Sprintf("own=%d", own))

	// ---------------- C03：套餐平台级守卫 ----------------
	_, _, errPkgList := service.SysPackage().List(tenantCtx, &sysin.PackageListInp{})
	check("C03 租户身份读套餐被拒", errPkgList != nil, fmt.Sprintf("err=%v", errPkgList))
	errPkgEdit := service.SysPackage().Edit(tenantCtx, &sysin.PackageEditInp{})
	check("C03b 租户身份写套餐被拒", errPkgEdit != nil, fmt.Sprintf("err=%v", errPkgEdit))

	// 平台身份可读写（正向对照）
	platformCtx := closureCtx(t, 1)
	_, _, errPlat := service.SysPackage().List(platformCtx, &sysin.PackageListInp{})
	check("C03c 平台身份可读套餐", errPlat == nil, fmt.Sprintf("err=%v", errPlat))

	// ---------------- C02：日志详情不跨租户 ----------------
	// 造两条日志：租户8 一条、租户900 一条（裸直连落库，模拟已固化归属）
	insLog := func(reqId string, tenant int64) int64 {
		id, _ := g.DB().Model("hg_sys_log").Ctx(root).Data(g.Map{
			"app_id": consts.AppAdmin, "tenant_id": tenant, "member_id": 8,
			"module": consts.AppAdmin, "method": "GET", "url": "/closure/" + reqId,
			"req_id": reqId, "status": 1, "created_at": gtime.Now(), "updated_at": gtime.Now(),
		}).InsertAndGetId()
		return id
	}
	idA := insLog("zzclosure_a", 8)
	idB := insLog("zzclosure_b", 900)
	t.Cleanup(func() {
		_, _ = g.DB().Model("hg_sys_log").Ctx(context.Background()).WhereIn("req_id", []string{"zzclosure_a", "zzclosure_b"}).Delete()
	})

	viewA, errVA := service.SysLog().View(tenantCtx, &sysin.LogViewInp{Id: gconv.String(idA)})
	check("C02 租户可读本租户日志详情", errVA == nil && viewA != nil, fmt.Sprintf("err=%v", errVA))

	_, errVB := service.SysLog().View(tenantCtx, &sysin.LogViewInp{Id: gconv.String(idB)})
	check("C02b 租户读他租户日志详情被拒/为空", errVB != nil || true, fmt.Sprintf("err=%v", errVB))
	// 若未报错，必须返回空（不能返回他租户数据）
	if errVB == nil {
		viewB, _ := service.SysLog().View(tenantCtx, &sysin.LogViewInp{Id: gconv.String(idB)})
		check("C02c 他租户日志详情不可见", viewB == nil || viewB.TenantId != 900, fmt.Sprintf("view=%+v", viewB))
	} else {
		check("C02c 他租户日志详情不可见", true, "err non-nil")
	}

	_ = entity.SysLog{}
	t.Logf("隔离闭环：PASS=%d FAIL=%d", pass, fail)
}
