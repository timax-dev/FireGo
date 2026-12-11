-- DP3 地区编码共享表写权限平台独占（MySQL 8.x，幂等）
-- 与 PostgreSQL 迁移保持相同语义；事务由执行器管理。

-- 1. apply_provinces 菜单 permissions 收敛为只读集合。
UPDATE hg_admin_menu
SET permissions = '/provinces/list,/provinces/tree,/provinces/childrenList,/provinces/uniqueId,/provinces/view,/provinces/maxSort,/provinces/select,/provinces/cityLabel',
    updated_at = NOW()
WHERE name = 'apply_provinces';

-- 2. 撤销所有租户角色（tenant_id > 0）对 apply_provinces 及写按钮的授权。
DELETE rm FROM hg_admin_role_menu rm
JOIN hg_admin_role r ON rm.role_id = r.id
JOIN hg_admin_menu m ON rm.menu_id = m.id
WHERE r.tenant_id > 0
  AND m.name IN ('apply_provinces', 'provincesEdit', 'provincesDelete');

-- 3. 平台端（tenant_id = 0）保持既有授权。

-- 由迁移器提交。
