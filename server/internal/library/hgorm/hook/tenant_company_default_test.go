package hook

import (
	"testing"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/util/gconv"

	"hotgo/internal/consts"
)

// TestApplyMapDefaults 平台归属兜底：仅在数据缺失时补 0，不覆盖显式值。
//
// 背景：平台身份新增租户归属表数据时，SaveTenant 的公司分支此前为空，
// 导致 tenant_id 落 NULL；而 FilterTenant 对平台按 tenant_id=0 过滤，
// NULL 不匹配，表现为「提示新增成功但列表看不到」。
func TestApplyMapDefaults(t *testing.T) {
	t.Run("缺失时补 0", func(t *testing.T) {
		data := gdb.Map{"name": "x"}
		applyMapDefaults(data, gdb.Map{consts.TenantId: consts.PlatformTenantId})
		if gconv.Int64(data[consts.TenantId]) != 0 {
			t.Errorf("应补 tenant_id=0, got %v", data[consts.TenantId])
		}
	})

	t.Run("显式租户值时保留", func(t *testing.T) {
		// 平台代租户写入：调用方显式传 tenant_id=8，不得被覆盖为 0
		data := gdb.Map{consts.TenantId: int64(8), "name": "x"}
		applyMapDefaults(data, gdb.Map{consts.TenantId: consts.PlatformTenantId})
		if gconv.Int64(data[consts.TenantId]) != 8 {
			t.Errorf("显式 tenant_id 被覆盖, got %v", data[consts.TenantId])
		}
	})

	t.Run("nil 时补 0", func(t *testing.T) {
		data := gdb.Map{consts.TenantId: nil}
		applyMapDefaults(data, gdb.Map{consts.TenantId: consts.PlatformTenantId})
		if data[consts.TenantId] == nil {
			t.Error("nil 应被补为 0")
		}
	})

	t.Run("defaults 为空时无副作用", func(t *testing.T) {
		data := gdb.Map{"name": "x"}
		applyMapDefaults(data, gdb.Map{})
		if len(data) != 1 {
			t.Errorf("不应写入任何键, got %v", data)
		}
	})
}
