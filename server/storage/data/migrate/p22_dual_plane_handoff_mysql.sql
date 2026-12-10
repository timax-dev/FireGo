-- p22：平台控制面进入租户业务面的一次性跳转按钮（MySQL 8.x）
-- 可重复执行：按钮与平台 super 角色授权均使用 NOT EXISTS 守卫。

INSERT INTO hg_admin_menu (pid, level, tree, title, name, path, component, type, permissions, sort, status, created_at, updated_at)
SELECT p.id, p.level + 1, CONCAT(p.tree, 'tr_', p.id, ' '), '进入租户(新窗口)', 'system_tenant_handoff', '', '', 3, '/tenant/handoff', 30, 1, now(), now()
FROM hg_admin_menu p
WHERE p.name = 'system_tenant'
  AND p.id = (SELECT id FROM hg_admin_menu WHERE name = 'system_tenant' ORDER BY id LIMIT 1)
  AND NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_admin_menu) x WHERE x.name = 'system_tenant_handoff');

INSERT INTO hg_admin_role_menu (role_id, menu_id)
SELECT r.id, m.id
FROM hg_admin_role r, hg_admin_menu m
WHERE r.key = 'super' AND r.tenant_id = 0
  AND m.name = 'system_tenant_handoff'
  AND NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_admin_role_menu) rm WHERE rm.role_id = r.id AND rm.menu_id = m.id);
