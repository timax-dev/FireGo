-- =============================================================
-- p18：开发工具 → AI 代码工作台菜单与按钮权限（MySQL 8.x）
-- 可重复执行：页面、按钮、super 授权均使用 NOT EXISTS 守卫。
-- 页面挂载在 Develops（开发工具）下；该目录在生产环境由 gmode.IsProduct() 自动隐藏。
-- =============================================================

INSERT INTO hg_admin_menu (pid, level, tree, title, name, path, component, type, permissions, sort, status, created_at, updated_at)
SELECT p.id, p.level + 1, CONCAT(p.tree, 'tr_', p.id, ' '), 'AI 代码', 'develop_ai_code', 'aiCode', '/develop/aiCode/index', 2, '', 15, 1, now(), now()
FROM hg_admin_menu p
WHERE p.name = 'Develops'
  AND NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_admin_menu) x WHERE x.name = 'develop_ai_code');

INSERT INTO hg_admin_menu (pid, level, tree, title, name, permissions, type, sort, status, created_at, updated_at)
SELECT p.id, p.level + 1, CONCAT(p.tree, 'tr_', p.id, ' '), v.title, v.nm, v.perm, 3, v.srt, 1, now(), now()
FROM hg_admin_menu p
JOIN (
  SELECT 'AI 框架自省' title, 'develop_ai_code_inspect' nm, '/aiCode/inspect' perm, 1 srt UNION ALL
  SELECT 'AI 架构体检', 'develop_ai_code_doctor', '/aiCode/doctor', 2
) v
WHERE p.name = 'develop_ai_code'
  AND NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_admin_menu) b WHERE b.permissions = v.perm);

INSERT INTO hg_admin_role_menu (role_id, menu_id)
SELECT r.id, m.id FROM hg_admin_role r, hg_admin_menu m
WHERE r.key = 'super' AND r.tenant_id = 0
  AND (m.name = 'develop_ai_code' OR m.permissions IN ('/aiCode/inspect', '/aiCode/doctor'))
  AND NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_admin_role_menu) rm WHERE rm.role_id = r.id AND rm.menu_id = m.id);
