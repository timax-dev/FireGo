-- DP3 地区编码共享表写权限平台独占（PostgreSQL，幂等）
-- hg_sys_provinces 为全局共享表（无 tenant_id），任何租户角色都不得改删。
-- 只读选择器（tree/select/cityLabel/list/view/childrenList/uniqueId/maxSort）保持可用。
-- 事务由外层迁移器管理，本文件不得再自行 COMMIT。

-- 1. 把 apply_provinces 菜单 permissions 收敛为只读集合（写权限改由独立按钮节点承载）。
UPDATE hg_admin_menu
SET permissions = '/provinces/list,/provinces/tree,/provinces/childrenList,/provinces/uniqueId,/provinces/view,/provinces/maxSort,/provinces/select,/provinces/cityLabel',
    updated_at = now()
WHERE name = 'apply_provinces';

-- 2. 从所有租户角色（tenant_id > 0）撤销 apply_provinces 及其写按钮。
DELETE FROM hg_admin_role_menu rm
USING hg_admin_role r, hg_admin_menu m
WHERE rm.role_id = r.id
  AND rm.menu_id = m.id
  AND r.tenant_id > 0
  AND m.name IN ('apply_provinces', 'provincesEdit', 'provincesDelete');

-- 3. 平台端（tenant_id = 0）保持既有授权，本迁移不做任何变更。

-- 由迁移器提交外层事务。
