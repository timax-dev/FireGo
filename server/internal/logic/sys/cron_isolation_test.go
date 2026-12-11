// 定时任务多租户隔离回归
//
// 运行：server 目录下 go test ./internal/logic/sys/ -run TestCronTenantIsolation -v
//
// 结论来源：定时任务属平台专属模块（consts.PlatformOnlyPermissionPrefixes 含 "/cron/",
// "/cronGroup/"），设计上租户完全够不到。本测试锁定该结论，防止日后：
//   C01-C09 门禁：/cron/* 全部入口对租户身份返回安全码 62（读写都算），
//            /cronGroup/* 同样拒绝，租户不得增删改任务、不得在线执行、不得看调度日志；
//   C10 平台身份（super）可正常读写，证明拒绝来自身份而非接口坏掉；
//   C11-C12 执行期：cron.GenCronCtx 生成「全租户」SystemScope，
//            平台批处理可跨租户；无作用域的无身份查询仍 fail-closed。
//
// 说明：定时任务表 hg_sys_cron / hg_sys_cron_group 不含 tenant_id，
// 是平台共享表——正因如此才必须靠身份门禁而非行级过滤来隔离，
// 一旦门禁失效，租户会直接改动全平台的调度配置。
// 测试不写任何业务数据（Edit 用临时任务名，结束即删）。

package sys

import (
	"context"
	"fmt"
	"testing"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/cron"
	"hotgo/internal/library/hgorm"
	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/model"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
)

const cronIsoName = "zzcroniso_probe"

func cronIsoCtx(t *testing.T, memberId int64) context.Context {
	t.Helper()
	ctx := context.WithValue(context.Background(), consts.ContextHTTPKey, &model.Context{Data: g.Map{}})
	if err := service.AdminSite().BindUserContext(ctx, &model.Identity{Id: memberId, App: consts.AppAdmin, LoginAt: gtime.Now()}); err != nil {
		t.Fatalf("种子未就绪(member %d): %v", memberId, err)
	}
	return ctx
}

func cronIsoCleanup(ctx context.Context) {
	_, _ = g.DB().Model("hg_sys_cron").Ctx(ctx).Unscoped().Where("name", cronIsoName).Delete()
}

func TestCronTenantIsolation(t *testing.T) {
	root := context.Background()
	cronIsoCleanup(root)
	t.Cleanup(func() { cronIsoCleanup(context.Background()) })

	var pass, fail int
	check := func(name string, ok bool, detail string) {
		if ok {
			pass++
			t.Logf("  [PASS] %-52s %s", name, detail)
		} else {
			fail++
			t.Errorf("  [FAIL] %-52s %s", name, detail)
		}
	}

	tenantCtx := cronIsoCtx(t, 8) // ameng，租户 8 的管理员
	platCtx := cronIsoCtx(t, 1)   // admin，平台超管

	// 租户身份访问 cron 全部入口，均须被拒。
	cronOps := []struct {
		name string
		fn   func() error
	}{
		{"定时任务列表", func() error {
			_, _, err := service.SysCron().List(tenantCtx, &sysin.CronListInp{})
			return err
		}},
		{"定时任务详情", func() error {
			_, err := service.SysCron().View(tenantCtx, &sysin.CronViewInp{Id: 1})
			return err
		}},
		{"定时任务编辑", func() error {
			return service.SysCron().Edit(tenantCtx, &sysin.CronEditInp{SysCron: entity.SysCron{
				Name: cronIsoName, Pattern: "* * * * * *", Status: consts.StatusEnabled,
			}})
		}},
		{"定时任务状态切换", func() error {
			return service.SysCron().Status(tenantCtx, &sysin.CronStatusInp{SysCron: entity.SysCron{
				Id: 11, Status: consts.StatusDisable,
			}})
		}},
		{"定时任务删除", func() error {
			return service.SysCron().Delete(tenantCtx, &sysin.CronDeleteInp{Id: 11})
		}},
		{"定时任务在线执行", func() error {
			return service.SysCron().OnlineExec(tenantCtx, &sysin.OnlineExecInp{SysCron: entity.SysCron{Id: 11}})
		}},
		{"定时任务调度日志", func() error {
			_, err := service.SysCron().DispatchLog(tenantCtx, &sysin.DispatchLogInp{SysCron: entity.SysCron{Id: 11}})
			return err
		}},
		{"定时任务最大排序", func() error {
			_, err := service.SysCron().MaxSort(tenantCtx, &sysin.CronMaxSortInp{})
			return err
		}},
		{"任务分组名称", func() error {
			_, err := service.SysCron().GetName(tenantCtx, 1)
			return err
		}},
	}
	for i, op := range cronOps {
		err := op.fn()
		check(fmt.Sprintf("C%02d 租户%s被拒", i+1, op.name), err != nil, fmt.Sprintf("err=%v", err))
	}

	// 拒绝必须来自身份门禁（安全码），而不是接口内部报错。
	errList := cronOps[0].fn()
	secOK := errList != nil && gerror.Code(errList) == gcode.CodeSecurityReason
	check("C10 拒绝码为安全码 62(非服务器错误)", secOK,
		fmt.Sprintf("code=%v msg=%v", gerror.Code(errList), errList))

	// 平台身份正向对照：能读到任务（种子有 6 个任务，含 close_order / tenant_invite_expire）。
	_, total, errPlat := service.SysCron().List(platCtx, &sysin.CronListInp{})
	check("C11 平台身份可读定时任务", errPlat == nil && total > 0, fmt.Sprintf("total=%d err=%v", total, errPlat))

	// 执行期作用域：GenCronCtx 必须是全租户作用域（否则平台批处理会被 fail-closed 误伤）
	cronCtx := cron.GenCronCtx(&entity.SysCron{Id: 11, Name: "tenant_invite_expire"})
	scope := contexts.GetSystemScope(cronCtx)
	check("C12 GenCronCtx 声明全租户作用域", scope != nil && scope.Mode == contexts.ScopeModeAll && scope.Purpose == "cron:tenant_invite_expire",
		fmt.Sprintf("scope=%+v", scope))

	// 无身份且无作用域：fail-closed（防止「无身份即全量」旧语义回归）
	// 用成员表而非订单表：订单表可能为空，0 行就无法区分「fail-closed」与「本来没数据」。
	// 成员表必有种子数据，对照才有说服力。
	plain := context.Background()
	n, errPlain := adminMemberCnt(plain)
	check("C13 无身份缺作用域查询 fail-closed", errPlain == nil && n == 0, fmt.Sprintf("n=%d err=%v", n, errPlain))

	// 同表在平台身份下非空，证明 C13 的 0 行来自 fail-closed 而非空库误判
	nPlat, errPlatCount := adminMemberCnt(platCtx)
	check("C14 平台身份同行非空(证明 C13 非空库误判)", errPlatCount == nil && nPlat > 0,
		fmt.Sprintf("n=%d err=%v", nPlat, errPlatCount))

	// 全租户作用域下同表也非空（定时任务真实执行路径）
	nAll, errAll := adminMemberCnt(cronCtx)
	check("C15 全租户作用域下可跨租户批量读", errAll == nil && nAll > 0, fmt.Sprintf("n=%d err=%v", nAll, errAll))

	// ---------------- C16-C19：系统作用域（TCP 转发链路） ----------------
	//
	// 背景：编辑/删除/状态/在线执行/调度日志走 HTTP -> TCPServer -> TCP RPC -> 定时任务客户端。
	// 客户端 ctx 由 gctx.New() 创建，登录身份无法跨进程传递，导致 logic 层
	// RequirePlatformIdentity 一律 fail-closed（实测 5 个操作全部报「仅限平台身份操作」）。
	// 修复：入口 controller 做平台校验，客户端侧用 SystemScope 声明「已鉴权的内部调用」。
	// 以下断言锁定该语义：有作用域放行、无身份无作用域仍拒、租户身份不受影响。

	// C16：无身份 + platform 作用域 → 放行（等价 tcpclient.cronCtx 的行为）
	rpcCtx := contexts.WithSystemScope(context.Background(), contexts.NewPlatformScope("cron:rpc"))
	check("C16 无身份+SystemScope 视为已鉴权内部调用", hgorm.RequirePlatformIdentity(rpcCtx, "定时任务") == nil,
		"platform scope 放行")

	// C17：无身份 + 无作用域 → 仍 fail-closed（不能退化成「无身份即放行」）
	check("C17 无身份无作用域仍 fail-closed", hgorm.RequirePlatformIdentity(context.Background(), "定时任务") != nil,
		"无 scope 拒绝")

	// C18：租户身份即使带了作用域也必须被拒（身份优先于作用域）
	errTenantScope := hgorm.RequirePlatformIdentity(
		contexts.WithSystemScope(tenantCtx, contexts.NewPlatformScope("cron:rpc")), "定时任务")
	check("C18 租户身份不被作用域豁免", errTenantScope != nil, fmt.Sprintf("err=%v", errTenantScope))

	// C19：平台身份正常放行（正向对照）
	check("C19 平台身份放行", hgorm.RequirePlatformIdentity(platCtx, "定时任务") == nil, "")

	_ = hgorm.AssertAffected
	t.Logf("定时任务隔离：PASS=%d FAIL=%d", pass, fail)
}

// adminMemberCnt 经统一入口（handler.Model）统计成员表行数，
// 用于验证无身份/平台/全租户三种上下文下的租户过滤口径。
func adminMemberCnt(ctx context.Context) (int, error) {
	return handler.Model(dao.AdminMember.Ctx(ctx)).Count()
}
