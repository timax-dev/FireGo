-- =============================================================
-- 套餐管理菜单（MySQL），与 p13_package_menu_pgsql.sql 等价。
-- 特性：可重复执行（NOT EXISTS 守卫）。
-- =============================================================

INSERT INTO hg_admin_menu (pid, level, tree, title, name, path, component, type, permissions, sort, status, created_at, updated_at)
SELECT p.id, p.level + 1, CONCAT(p.tree, 'tr_', p.id, ' '), '套餐管理', '/package', 'package', '/system/package/index', 2, '', 51, 1, now(), now()
FROM hg_admin_menu p
WHERE p.name = 'System'
  AND NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_admin_menu) x WHERE x.name = '/package');

INSERT INTO hg_admin_menu (pid, level, tree, title, name, permissions, type, sort, status, created_at, updated_at)
SELECT p.id, p.level + 1, CONCAT(p.tree, 'tr_', p.id, ' '), v.title, v.nm, v.perm, 3, v.srt, 1, now(), now()
FROM hg_admin_menu p
JOIN (
  SELECT '套餐列表' title, '/package/list' nm, '/package/list' perm, 1 srt UNION ALL
  SELECT '套餐编辑', '/package/edit', '/package/edit', 2 UNION ALL
  SELECT '套餐删除', '/package/delete', '/package/delete', 3 UNION ALL
  SELECT '套餐状态', '/package/status', '/package/status', 4 UNION ALL
  SELECT '套餐导出', '/package/export', '/package/export', 5 UNION ALL
  SELECT '套餐选项', '/package/option', '/package/option', 6
) v
WHERE p.name = '/package'
  AND NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_admin_menu) b WHERE b.permissions = v.perm);

INSERT INTO hg_admin_role_menu (role_id, menu_id)
SELECT r.id, m.id FROM hg_admin_role r, hg_admin_menu m
WHERE r.key = 'super' AND r.tenant_id = 0
  AND (m.name = '/package' OR m.permissions LIKE '/package/%')
  AND NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_admin_role_menu) rm WHERE rm.role_id = r.id AND rm.menu_id = m.id);
