-- =============================================================
-- p15：套餐功能授权（PostgreSQL）
-- 配套：docs/multi-tenant/06-package.md「A+ 套餐功能范围」
--
-- 背景：原套餐档案只有「时长 + 成员上限」，没有「功能范围」——
-- 租户选了套餐，实际能用哪些菜单仍要在开通时手工勾选，套餐并不完整。
-- 本表把「套餐 → 菜单集合」固化为可复用模板，开通租户时可直接套用。
--
-- 边界：仍不含计费/账单/支付（Goal §2.2 排除项）。member_limit 也仍是展示值。
-- 可重复执行（IF NOT EXISTS）。
-- =============================================================

CREATE TABLE IF NOT EXISTS hg_sys_package_menu (
    id         BIGSERIAL PRIMARY KEY,
    package_id BIGINT NOT NULL,
    menu_id    BIGINT NOT NULL,
    created_at timestamptz
);
COMMENT ON TABLE  hg_sys_package_menu IS '系统_套餐功能授权（套餐→菜单集合）';
COMMENT ON COLUMN hg_sys_package_menu.package_id IS '套餐ID（hg_sys_package.id）';
COMMENT ON COLUMN hg_sys_package_menu.menu_id    IS '菜单ID（hg_admin_menu.id）';

-- 同一套餐内菜单不重复；同时作为「按套餐取授权」的查询索引。
CREATE UNIQUE INDEX IF NOT EXISTS uk_sys_package_menu ON hg_sys_package_menu (package_id, menu_id);

-- 内置套餐的功能范围：体验版/标准版/企业版的示例授权。
-- 只在「该套餐尚无任何授权行」时写入，避免覆盖管理员后续的自定义配置。
INSERT INTO hg_sys_package_menu (package_id, menu_id, created_at)
SELECT p.id, m.id, now()
  FROM hg_sys_package p
  JOIN hg_admin_menu m ON m.name IN ('System', 'system_config', 'system_dict')
 WHERE p.code = 'trial'
   AND NOT EXISTS (SELECT 1 FROM hg_sys_package_menu x WHERE x.package_id = p.id);

-- 注册「功能授权」按钮权限（可重复执行）
INSERT INTO hg_admin_menu (pid, level, tree, title, name, permissions, type, sort, status, created_at, updated_at)
SELECT p.id, p.level + 1, p.tree || 'tr_' || p.id || ' ', v.title, v.nm, v.perm, 3, v.srt, 1, now(), now()
FROM hg_admin_menu p
CROSS JOIN (VALUES
  ('套餐功能授权读取', '/package/menuIds',       '/package/menuIds',       7),
  ('套餐功能授权保存', '/package/updateMenuIds', '/package/updateMenuIds', 8)
) AS v(title, nm, perm, srt)
WHERE p.name = '/package'
  AND NOT EXISTS (SELECT 1 FROM hg_admin_menu b WHERE b.permissions = v.perm);

INSERT INTO hg_admin_role_menu (role_id, menu_id)
SELECT r.id, m.id FROM hg_admin_role r, hg_admin_menu m
WHERE r.key = 'super' AND r.tenant_id = 0
  AND m.permissions IN ('/package/menuIds', '/package/updateMenuIds')
  AND NOT EXISTS (SELECT 1 FROM hg_admin_role_menu rm WHERE rm.role_id = r.id AND rm.menu_id = m.id);
