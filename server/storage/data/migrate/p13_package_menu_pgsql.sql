-- =============================================================
-- 套餐管理菜单（PostgreSQL）
-- 配套：p12_package_pgsql.sql（套餐档案表）与 docs/multi-tenant/06-package.md
-- 作用：在「系统设置」下注册「套餐管理」页面及其按钮权限，使套餐页在菜单中可见可用。
-- 特性：可重复执行（NOT EXISTS 守卫）。
-- =============================================================

-- 1. 页面菜单（挂在系统设置 pid=2068 下；如你的系统设置菜单 id 不同，请替换）
INSERT INTO hg_admin_menu (pid, level, tree, title, name, path, component, type, permissions, sort, status, created_at, updated_at)
SELECT p.id, p.level + 1, p.tree || 'tr_' || p.id || ' ', '套餐管理', '/package', 'package', '/system/package/index', 2, '', 51, 1, now(), now()
FROM hg_admin_menu p
WHERE p.name = 'System'
  AND NOT EXISTS (SELECT 1 FROM hg_admin_menu WHERE name = '/package');

-- 2. 按钮权限
INSERT INTO hg_admin_menu (pid, level, tree, title, name, permissions, type, sort, status, created_at, updated_at)
SELECT p.id, p.level + 1, p.tree || 'tr_' || p.id || ' ', v.title, v.nm, v.perm, 3, v.srt, 1, now(), now()
FROM hg_admin_menu p
CROSS JOIN (VALUES
  ('套餐列表', '/package/list',   '/package/list',   1),
  ('套餐编辑', '/package/edit',   '/package/edit',   2),
  ('套餐删除', '/package/delete', '/package/delete', 3),
  ('套餐状态', '/package/status', '/package/status', 4),
  ('套餐导出', '/package/export', '/package/export', 5),
  ('套餐选项', '/package/option', '/package/option', 6)
) AS v(title, nm, perm, srt)
WHERE p.name = '/package'
  AND NOT EXISTS (SELECT 1 FROM hg_admin_menu b WHERE b.permissions = v.perm);

-- 3. 授予平台超管角色（role key = super）全部套餐菜单
INSERT INTO hg_admin_role_menu (role_id, menu_id)
SELECT r.id, m.id FROM hg_admin_role r, hg_admin_menu m
WHERE r.key = 'super' AND r.tenant_id = 0
  AND (m.name = '/package' OR m.permissions LIKE '/package/%')
  AND NOT EXISTS (SELECT 1 FROM hg_admin_role_menu rm WHERE rm.role_id = r.id AND rm.menu_id = m.id);
