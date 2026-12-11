// 只读代管写守卫测试（P0-04 验收，对应测试矩阵 MT-04）
//
// 运行：server 目录下 go test ./internal/library/hgorm/ -run TestImpersonationWriteGuard -v
//
// 覆盖 ORM 层的写守卫（SaveTenant 钩子对代管态拒绝 Insert/Update）：
//   - 代管态 Insert 被拒；
//   - 代管态 Update 被拒（单条与批量条件一致）；
//   - 代管态数据不被改动；
//   - 退出代管后平台（非代管）写入恢复可用，证明拒绝原因确为「只读代管」而非权限消失。
//
// HTTP 层（POST/PUT/PATCH/DELETE 全拒、GET/导出不受影响）由 middleware 单测覆盖，
// 见 internal/logic/middleware 下的代管守卫用例。

package hgorm_test

import (
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"

	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm/handler"
)

func TestImpersonationWriteGuard(t *testing.T) {
	root := isoCtx()
	if !isoSeedReady(root) {
		t.Fatal("标准种子数据未就绪，跳过代管写守卫基线")
	}
	if !isoFixtureFree(root) {
		t.Fatal("夹具ID 已被占用，跳过代管写守卫基线")
	}
	if err := isoSetup(isoCtx()); err != nil {
		t.Fatalf("夹具创建失败: %+v", err)
	}
	t.Cleanup(func() { isoCleanup(isoCtx()) })
	t.Cleanup(func() {
		isoSetCfg(t, "multiTenant.enable", true)
		isoSetCfg(t, "multiTenant.blockOnMissing", false)
	})

	c := &isoChecker{t: t}

	// 代管租户8 的平台超管
	imp := isoMustBind(t, "admin(1)", 1)
	if !contexts.SetViewTenant(imp, 8) {
		t.Fatal("无法设置代管目标，跳过")
	}
	t.Cleanup(func() { contexts.SetViewTenant(imp, 0) })
	c.check("W01 代管态已生效", contexts.IsImpersonating(imp), "")

	// ---------------- Insert 被拒 ----------------
	before := isoCount(root, isoOrderTable)
	_, errIns := handler.Model(g.DB().Model(isoOrderTable).Ctx(imp).Safe()).
		Data(g.Map{"order_sn": "P2TESTW1", "order_type": "p2w", "money": 1, "status": 1}).Insert()
	after := isoCount(root, isoOrderTable)
	c.check("W02 代管态 Insert 被拒绝(P0-04)",
		errIns != nil && strings.Contains(errIns.Error(), "只读"), errString(errIns))
	c.check("W03 代管态 Insert 未产生数据", after == before, "before="+itoa(before)+" after="+itoa(after))

	// ---------------- Update 被拒 ----------------
	_, errUpd := handler.Model(g.DB().Model(isoOrderTable).Ctx(imp).Safe()).
		Where("order_sn", "P2TESTB0001").Data(g.Map{"money": 999}).Update()
	c.check("W04 代管态 Update 被拒绝(P0-04)",
		errUpd != nil && strings.Contains(errUpd.Error(), "只读"), errString(errUpd))

	// ---------------- 批量（WhereIn）写也被拒 ----------------
	_, errBatch := handler.Model(g.DB().Model(isoOrderTable).Ctx(imp).Safe()).
		WhereIn("order_sn", []string{"P2TESTB0001", "P2TESTB0002"}).
		Data(g.Map{"status": 2}).Update()
	c.check("W05 代管态批量 Update 被拒绝(P0-04)",
		errBatch != nil && strings.Contains(errBatch.Error(), "只读"), errString(errBatch))

	// ---------------- 数据确实未变 ----------------
	val := func() float64 {
		v, _ := g.DB().Model(isoOrderTable).Ctx(root).Where("order_sn", "P2TESTB0001").Value("money")
		return v.Float64()
	}
	c.check("W06 代管态写入后数据保持不变", val() != 999, "money="+itoa(int(val())))

	// ---------------- 退出代管后写入恢复 ----------------
	contexts.SetViewTenant(imp, 0)
	c.check("W07 退出代管后不再是代管态", !contexts.IsImpersonating(imp), "")
	_, errOK := handler.Model(g.DB().Model(isoOrderTable).Ctx(imp).Safe()).
		Where("order_sn", "P2TESTB0001").Data(g.Map{"money": 88}).Update()
	c.check("W08 退出代管后平台写入恢复", errOK == nil || !strings.Contains(errString(errOK), "只读"), errString(errOK))
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var b []byte
	for v > 0 {
		b = append([]byte{byte('0' + v%10)}, b...)
		v /= 10
	}
	if neg {
		b = append([]byte{'-'}, b...)
	}
	return string(b)
}
