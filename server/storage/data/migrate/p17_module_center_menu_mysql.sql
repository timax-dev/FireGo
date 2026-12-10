-- =============================================================
-- p17：系统设置 → 模块中心与套餐闭环权限（MySQL 8.x）
-- 可重复执行：菜单、按钮、super 授权均使用 NOT EXISTS 守卫。
-- 旧插件菜单仅停用，不删除，保留历史授权与审计数据。
-- =============================================================

INSERT INTO hg_admin_menu (pid, level, tree, title, name, path, component, type, permissions, sort, status, created_at, updated_at)
SELECT p.id, p.level + 1, CONCAT(p.tree, 'tr_', p.id, ' '), '模块中心', 'system_module', 'module', '/system/module/index', 2, '', 52, 1, now(), now()
FROM hg_admin_menu p
WHERE p.name = 'System'
  AND NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_admin_menu) x WHERE x.name = 'system_module');

INSERT INTO hg_admin_menu (pid, level, tree, title, name, permissions, type, sort, status, created_at, updated_at)
SELECT p.id, p.level + 1, CONCAT(p.tree, 'tr_', p.id, ' '), v.title, v.nm, v.perm, 3, v.srt, 1, now(), now()
FROM hg_admin_menu p
JOIN (
  SELECT '模块列表' title, 'system_module_list' nm, '/addons/list' perm, 1 srt UNION ALL
  SELECT '模块启停', 'system_module_status', '/addons/status', 2
) v
WHERE p.name = 'system_module'
  AND NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_admin_menu) b WHERE b.permissions = v.perm);

INSERT INTO hg_admin_menu (pid, level, tree, title, name, permissions, type, sort, status, created_at, updated_at)
SELECT p.id, p.level + 1, CONCAT(p.tree, 'tr_', p.id, ' '), v.title, v.nm, v.perm, 3, v.srt, 1, now(), now()
FROM hg_admin_menu p
JOIN (
  SELECT '套餐模块分组' title, 'package_module_groups' nm, '/package/moduleGroups' perm, 9 srt UNION ALL
  SELECT '同步套餐至存量租户', 'package_sync_to_tenants', '/package/syncToTenants', 10
) v
WHERE p.name = '/package'
  AND NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_admin_menu) b WHERE b.permissions = v.perm);

INSERT INTO hg_admin_role_menu (role_id, menu_id)
SELECT r.id, m.id FROM hg_admin_role r, hg_admin_menu m
WHERE r.key = 'super' AND r.tenant_id = 0
  AND (m.name = 'system_module' OR m.permissions IN ('/addons/list', '/addons/status', '/package/moduleGroups', '/package/syncToTenants'))
  AND NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_admin_role_menu) rm WHERE rm.role_id = r.id AND rm.menu_id = m.id);

UPDATE hg_admin_menu SET status = 2, updated_at = now()
WHERE name IN ('addons', 'develop_addons');
