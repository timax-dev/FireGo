// Package sys 地区编码写操作平台独占回归（DP3-03，Goal FG-UPG-DP3-2026Q4）
//
// hg_sys_provinces 是全局共享表（无 tenant_id），任何租户都不得改删。
// 但表单里的省市区只读选择器（Tree/Select/CityLabel/ChildrenList/UniqueId/View/MaxSort）
// 必须继续可用。
package sys

import (
	"strings"
	"testing"

	"hotgo/internal/consts"
	"hotgo/internal/library/hgorm"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
)

// TestDp3ProvincesWritePlatformOnly 租户身份调用 Edit/Delete/Status 全部拒绝；
// 平台身份写操作通过鉴权校验。
func TestDp3ProvincesWritePlatformOnly(t *testing.T) {
	tenantCtx := dp3MemberCtx(t, dp3MemberAm)

	// 租户写：Edit
	editErr := service.SysProvinces().Edit(tenantCtx, &sysin.ProvincesEditInp{
		SysProvinces: entity.SysProvinces{Id: 110000, Title: dp3Mark + "evil", Pid: 0},
	})
	if editErr == nil {
		t.Fatal("租户 Provinces.Edit 必须被拒绝")
	}
	if !strings.Contains(editErr.Error(), "仅限平台身份") {
		t.Fatalf("Edit 错误应说明仅限平台身份，实际: %v", editErr)
	}

	// 租户写：Delete
	deleteErr := service.SysProvinces().Delete(tenantCtx, &sysin.ProvincesDeleteInp{Id: 110000})
	if deleteErr == nil {
		t.Fatal("租户 Provinces.Delete 必须被拒绝")
	}
	if !strings.Contains(deleteErr.Error(), "仅限平台身份") {
		t.Fatalf("Delete 错误应说明仅限平台身份，实际: %v", deleteErr)
	}

	// 租户写：Status
	statusErr := service.SysProvinces().Status(tenantCtx, &sysin.ProvincesStatusInp{
		SysProvinces: entity.SysProvinces{Id: 110000, Status: 2},
	})
	if statusErr == nil {
		t.Fatal("租户 Provinces.Status 必须被拒绝")
	}
	if !strings.Contains(statusErr.Error(), "仅限平台身份") {
		t.Fatalf("Status 错误应说明仅限平台身份，实际: %v", statusErr)
	}

	// 平台身份守卫直接通过（不真写数据）
	platformCtx := dp3MemberCtx(t, dp3MemberAdm)
	if err := hgorm.RequirePlatformIdentity(platformCtx, "地区编码管理"); err != nil {
		t.Fatalf("平台身份应通过地区编码写守卫: %v", err)
	}
}

// TestDp3ProvincesReadStillAvailable 租户身份调用全部只读选择器接口必须成功。
func TestDp3ProvincesReadStillAvailable(t *testing.T) {
	tenantCtx := dp3MemberCtx(t, dp3MemberAm)

	if _, err := service.SysProvinces().Tree(tenantCtx); err != nil {
		t.Fatalf("租户读 Provinces.Tree 必须可用: %v", err)
	}
	if _, err := service.SysProvinces().Select(tenantCtx, &sysin.ProvincesSelectInp{}); err != nil {
		t.Fatalf("租户读 Provinces.Select 必须可用: %v", err)
	}
	if _, err := service.SysProvinces().View(tenantCtx, &sysin.ProvincesViewInp{Id: 110000}); err != nil {
		t.Fatalf("租户读 Provinces.View 必须可用: %v", err)
	}
	if _, _, err := service.SysProvinces().ChildrenList(tenantCtx, &sysin.ProvincesChildrenListInp{}); err != nil {
		t.Fatalf("租户读 Provinces.ChildrenList 必须可用: %v", err)
	}
	if _, err := service.SysProvinces().MaxSort(tenantCtx, &sysin.ProvincesMaxSortInp{}); err != nil {
		t.Fatalf("租户读 Provinces.MaxSort 必须可用: %v", err)
	}
	if _, err := service.SysProvinces().UniqueId(tenantCtx, &sysin.ProvincesUniqueIdInp{}); err != nil {
		t.Fatalf("租户读 Provinces.UniqueId 必须可用: %v", err)
	}
}

// TestDp3ProvincesMenuRegistry PlatformOnlyModules 精确登记：
//   - apply_provinces / provincesEdit / provincesDelete 菜单名登记为平台专属
//   - 写权限 /provinces/edit /provinces/delete /provinces/status 登记为平台专属
//   - 只读接口 /provinces/tree /provinces/select /provinces/cityLabel 绝不能被登记
func TestDp3ProvincesMenuRegistry(t *testing.T) {
	if !consts.IsPlatformOnlyMenuName("apply_provinces") {
		t.Error("apply_provinces 管理菜单必须登记为平台专属")
	}
	if !consts.IsPlatformOnlyMenuName("provincesEdit") {
		t.Error("provincesEdit 写按钮必须登记为平台专属")
	}
	if !consts.IsPlatformOnlyMenuName("provincesDelete") {
		t.Error("provincesDelete 写按钮必须登记为平台专属")
	}
	for _, perm := range []string{"/provinces/edit", "/provinces/delete", "/provinces/status"} {
		if !consts.IsPlatformOnlyPermission(perm) {
			t.Errorf("写权限 %s 必须登记为平台专属", perm)
		}
	}
	for _, ro := range []string{
		"/provinces/tree", "/provinces/select", "/provinces/cityLabel",
		"/provinces/list", "/provinces/childrenList", "/provinces/uniqueId",
		"/provinces/view", "/provinces/maxSort",
	} {
		if consts.IsPlatformOnlyPermission(ro) {
			t.Errorf("只读接口 %s 绝不能登记为平台专属，否则租户选择器会 403", ro)
		}
	}
}
