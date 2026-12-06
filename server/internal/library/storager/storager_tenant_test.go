// 附件租户路径测试（实施清单 P3-5 验收，对应测试矩阵 T20a～T20d）
//
// 运行：server 目录下 go test ./internal/library/storager/ -run TestTenantAttachmentPath -v
//
// 附件记录的读写隔离断言见 hgorm 包的 TestTenantAttachment（需 service 层已注册）。
//
// 直接构造身份上下文，不依赖 service 层，避免与 logic 形成导入环。

package storager

import (
	"context"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"hotgo/internal/consts"
	"hotgo/internal/model"
)

type attChecker struct {
	t    *testing.T
	pass int
	fail int
}

func (c *attChecker) check(name string, ok bool, detail string) {
	if ok {
		c.pass++
		c.t.Logf("  [PASS] %-50s %s", name, detail)
		return
	}
	c.fail++
	c.t.Errorf("  [FAIL] %-50s %s", name, detail)
}

// attCtx 构造指定归属的身份上下文
func attCtx(tenantId int64, deptType string, memberId int64) context.Context {
	mc := &model.Context{Data: g.Map{}}
	ctx := context.WithValue(context.Background(), consts.ContextHTTPKey, mc)
	user := &model.Identity{
		Id:       memberId,
		TenantId: tenantId,
		DeptType: deptType,
		App:      consts.AppAdmin,
		LoginAt:  gtime.Now(),
	}
	mc.User = user
	return ctx
}

func TestTenantAttachmentPath(t *testing.T) {
	c := &attChecker{t: t}
	platform := attCtx(0, consts.DeptTypeCompany, 1)
	aLeader := attCtx(8, consts.DeptTypeTenant, 8)
	bLeader := attCtx(900, consts.DeptTypeTenant, 900)

	// ---------------- 物理路径按租户分目录 ----------------
	pA := GenFullPath(aLeader, "upload/", ".png")
	c.check("T20a 租户上传路径含 tenant/<租户ID>/", strings.Contains(pA, "upload/tenant/8/"), pA)

	pB := GenFullPath(bLeader, "upload/", ".png")
	c.check("T20b 不同租户路径互不重叠", strings.Contains(pB, "upload/tenant/900/") && pA != pB, pB)

	pP := GenFullPath(platform, "upload/", ".png")
	c.check("T20c 平台身份路径落在 tenant/0/", strings.Contains(pP, "upload/tenant/0/"), pP)

	pSys := GenFullPath(context.Background(), "upload/", ".png")
	c.check("T20d 无身份系统调用路径可预测（tenant/0/）", strings.Contains(pSys, "upload/tenant/0/"), pSys)

	t.Logf("P3-5 附件路径断言：通过 %d，失败 %d", c.pass, c.fail)
}
