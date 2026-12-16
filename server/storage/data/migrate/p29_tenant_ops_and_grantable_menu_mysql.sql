-- UPG-UX1：平台租户用户/角色运维菜单权限与可授权菜单树权限（MySQL 8.x，幂等）
-- 与 PostgreSQL 迁移保持相同语义；事务由执行器管理。

-- 1. 在 system_tenant 菜单下幂等新增租户用户管理 / 租户角色管理按钮权限
INSERT INTO hg_admin_menu
  (pid, level, tree, title, name, path, icon, type, redirect, permissions, permission_name,
   component, always_show, active_menu, is_root, is_frame, frame_src, keep_alive, hidden, affix,
   sort, remark, status, created_at, updated_at)
SELECT p.id, p.level + 1, CONCAT(p.tree, 'tr_', p.id, ' '), '租户用户管理', '/tenant/member', '', '', 3, '',
       '/tenant/member/list,/tenant/member/options,/tenant/member/edit,/tenant/member/status,/tenant/member/resetPwd,/tenant/member/delete',
       '', '', 1, '', 0, 0, '', 0, 0, 0,
       40, '目标租户用户管理（平台端）', 1, now(), now()
FROM hg_admin_menu p
WHERE p.name = 'system_tenant'
  AND NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_admin_menu) x WHERE x.name = '/tenant/member');

INSERT INTO hg_admin_menu
  (pid, level, tree, title, name, path, icon, type, redirect, permissions, permission_name,
   component, always_show, active_menu, is_root, is_frame, frame_src, keep_alive, hidden, affix,
   sort, remark, status, created_at, updated_at)
SELECT p.id, p.level + 1, CONCAT(p.tree, 'tr_', p.id, ' '), '租户角色管理', '/tenant/role', '', '', 3, '',
       '/tenant/role/list,/tenant/role/edit,/tenant/role/delete,/tenant/role/permissions,/tenant/role/updatePermissions,/tenant/role/dataScopeEdit',
       '', '', 1, '', 0, 0, '', 0, 0, 0,
       50, '目标租户角色与权限管理（平台端）', 1, now(), now()
FROM hg_admin_menu p
WHERE p.name = 'system_tenant'
  AND NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_admin_menu) x WHERE x.name = '/tenant/role');

-- 2. 授给平台 super 角色（幂等）
INSERT INTO hg_admin_role_menu (role_id, menu_id)
SELECT r.id, m.id
FROM hg_admin_role r, hg_admin_menu m
WHERE r.key = 'super' AND r.tenant_id = 0
  AND m.name IN ('/tenant/member', '/tenant/role')
  AND NOT EXISTS (
    SELECT 1 FROM hg_admin_role_menu rm WHERE rm.role_id = r.id AND rm.menu_id = m.id
  );

-- 3. 角色权限页补齐 /role/grantableMenus
UPDATE hg_admin_menu
SET permissions = CONCAT(permissions, ',/role/grantableMenus'), updated_at = now()
WHERE permissions LIKE '%/role/getPermissions%'
  AND permissions NOT LIKE '%/role/grantableMenus%';

-- 4. 独立按钮承载 /role/grantableMenus
INSERT INTO hg_admin_menu
  (pid, level, tree, title, name, path, icon, type, redirect, permissions, permission_name,
   component, always_show, active_menu, is_root, is_frame, frame_src, keep_alive, hidden, affix,
   sort, remark, status, created_at, updated_at)
SELECT p.id, p.level + 1, CONCAT(p.tree, 'tr_', p.id, ' '), '可授权菜单树', 'role_grantable_menus', '', '', 3, '',
       '/role/grantableMenus', '', '', 1, '', 0, 0, '', 0, 0, 0,
       5, '角色管理可授权菜单树读取', 1, now(), now()
FROM hg_admin_menu p
WHERE p.name = 'permission_role'
  AND NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_admin_menu) x WHERE x.name = 'role_grantable_menus');

-- 5. 同步存量已拥有 /role/getPermissions 的角色
INSERT INTO hg_admin_role_menu (role_id, menu_id)
SELECT DISTINCT rm.role_id, btn.id
FROM hg_admin_role_menu rm
JOIN hg_admin_menu src ON src.id = rm.menu_id
JOIN hg_admin_menu btn ON btn.name = 'role_grantable_menus'
WHERE src.permissions LIKE '%/role/getPermissions%'
  AND NOT EXISTS (
    SELECT 1 FROM hg_admin_role_menu x WHERE x.role_id = rm.role_id AND x.menu_id = btn.id
  );

-- 6. 平台 super 角色同步拥有该按钮
INSERT INTO hg_admin_role_menu (role_id, menu_id)
SELECT r.id, btn.id
FROM hg_admin_role r, hg_admin_menu btn
WHERE r.key = 'super' AND r.tenant_id = 0 AND btn.name = 'role_grantable_menus'
  AND NOT EXISTS (
    SELECT 1 FROM hg_admin_role_menu x WHERE x.role_id = r.id AND x.menu_id = btn.id
  );
