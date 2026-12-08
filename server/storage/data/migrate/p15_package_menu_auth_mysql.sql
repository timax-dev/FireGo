-- =============================================================
-- p15：套餐功能授权（MySQL）
-- 配套 p15_package_menu_auth_pgsql.sql，语义一致。
-- 可重复执行（IF NOT EXISTS / NOT EXISTS 守卫）。
-- =============================================================

CREATE TABLE IF NOT EXISTS hg_sys_package_menu (
    id         BIGINT AUTO_INCREMENT PRIMARY KEY,
    package_id BIGINT NOT NULL,
    menu_id    BIGINT NOT NULL,
    created_at datetime
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='系统_套餐功能授权（套餐→菜单集合）';

CREATE UNIQUE INDEX uk_sys_package_menu ON hg_sys_package_menu (package_id, menu_id);

-- 体验版示例授权（仅在该套餐尚无授权行时写入）
INSERT INTO hg_sys_package_menu (package_id, menu_id, created_at)
SELECT p.id, m.id, NOW()
  FROM hg_sys_package p
  JOIN hg_admin_menu m ON m.name IN ('System', 'system_config', 'system_dict')
 WHERE p.code = 'trial'
   AND NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_sys_package_menu) x WHERE x.package_id = p.id);

-- 注册「功能授权」按钮权限（可重复执行）
INSERT INTO hg_admin_menu (pid, level, tree, title, name, permissions, type, sort, status, created_at, updated_at)
SELECT p.id, p.level + 1, CONCAT(p.tree, 'tr_', p.id, ' '), v.title, v.nm, v.perm, 3, v.srt, 1, now(), now()
FROM hg_admin_menu p
JOIN (
  SELECT '套餐功能授权读取' title, '/package/menuIds' nm, '/package/menuIds' perm, 7 srt UNION ALL
  SELECT '套餐功能授权保存', '/package/updateMenuIds', '/package/updateMenuIds', 8
) v
WHERE p.name = '/package'
  AND NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_admin_menu) b WHERE b.permissions = v.perm);

INSERT INTO hg_admin_role_menu (role_id, menu_id)
SELECT r.id, m.id FROM hg_admin_role r, hg_admin_menu m
WHERE r.key = 'super' AND r.tenant_id = 0
  AND m.permissions IN ('/package/menuIds', '/package/updateMenuIds')
  AND NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_admin_role_menu) rm WHERE rm.role_id = r.id AND rm.menu_id = m.id);
