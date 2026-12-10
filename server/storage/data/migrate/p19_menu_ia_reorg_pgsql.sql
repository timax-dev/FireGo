-- =============================================================
-- p19：后台菜单信息架构收敛与「关于」安全清除（PostgreSQL）
-- 目标：4 个可见一级目录；about/about_index 物理删除；asset 独立隐藏；
--       generateDemo 归入系统运维；全表递归重算 tree/level。
-- 可重复执行：按 name 定位并覆盖目标状态，关联清理与 super 授权均幂等。
-- =============================================================

-- Step A：安全物理删除「关于」及其角色/套餐授权。
DELETE FROM hg_admin_role_menu
WHERE menu_id IN (SELECT id FROM hg_admin_menu WHERE name IN ('about', 'about_index'));

DELETE FROM hg_sys_package_menu
WHERE menu_id IN (SELECT id FROM hg_admin_menu WHERE name IN ('about', 'about_index'));

DELETE FROM hg_admin_menu WHERE name IN ('about', 'about_index');

-- Step B：4 个保留可见顶级目录。
UPDATE hg_admin_menu
SET pid = 0, sort = 10, status = 1, updated_at = now()
WHERE name = 'Dashboard';

UPDATE hg_admin_menu
SET pid = 0, title = '组织权限', sort = 20, status = 1, updated_at = now()
WHERE name = 'Org';

UPDATE hg_admin_menu
SET pid = 0, title = '系统设置', sort = 30, status = 1, updated_at = now()
WHERE name = 'System';

UPDATE hg_admin_menu
SET pid = 0, title = '系统运维', redirect = '/monitor/online', sort = 40, status = 1, updated_at = now()
WHERE name = 'Monitors';

-- Step C：资金管理升级为独立一级菜单，默认停用隐藏。
UPDATE hg_admin_menu
SET pid = 0,
    level = 1,
    tree = '',
    component = 'LAYOUT',
    path = '/asset',
    redirect = '/asset/creditsLogIndex',
    icon = 'WalletOutlined',
    sort = 90,
    status = 2,
    updated_at = now()
WHERE name = 'asset';

-- Step D：组织权限。
UPDATE hg_admin_menu AS m
SET pid = p.id, sort = v.sort, status = 1, updated_at = now()
FROM hg_admin_menu AS p
JOIN (VALUES
    ('system_tenant', 10),
    ('/package', 20),
    ('system_module', 30),
    ('user', 40),
    ('org_dept', 50),
    ('org_post', 60),
    ('permission_role', 70),
    ('permission_menu', 80)
) AS v(name, sort) ON TRUE
WHERE m.name = v.name AND p.name = 'Org';

-- Step D：系统设置。
UPDATE hg_admin_menu AS m
SET pid = p.id, sort = v.sort, status = 1, updated_at = now()
FROM hg_admin_menu AS p
JOIN (VALUES
    ('system_config', 10),
    ('system_dict', 20),
    ('apply_notice', 30),
    ('apply_attachment', 40),
    ('apply_provinces', 50),
    ('Logs', 60),
    ('home', 999)
) AS v(name, sort) ON TRUE
WHERE m.name = v.name AND p.name = 'System';

UPDATE hg_admin_menu
SET redirect = '/system/log/log', updated_at = now()
WHERE name = 'Logs';

UPDATE hg_admin_menu
SET hidden = 1, status = 1, updated_at = now()
WHERE name = 'home';

-- Step D：系统运维；开发子项由 menu.go 在生产环境按 name 精准过滤。
UPDATE hg_admin_menu AS m
SET pid = p.id, sort = v.sort, status = 1, updated_at = now()
FROM hg_admin_menu AS p
JOIN (VALUES
    ('monitor_online', 10),
    ('monitor_serve_monitor', 20),
    ('monitor_netconn', 30),
    ('system_cron', 40),
    ('system_blacklist', 50),
    ('develop_code', 60),
    ('develop_code_deploy', 65),
    ('develop_ai_code', 70),
    ('apidocs', 80),
    ('generateDemo', 90)
) AS v(name, sort) ON TRUE
WHERE m.name = v.name AND p.name = 'Monitors';

UPDATE hg_admin_menu
SET hidden = 1, updated_at = now()
WHERE name = 'develop_code_deploy';

-- Step E：全表递归重算 level/tree（含停用目录、按钮与 asset 子树）。
WITH RECURSIVE menu_tree AS (
    SELECT id, pid, 1 AS level, ''::text AS tree
    FROM hg_admin_menu
    WHERE pid = 0

    UNION ALL

    SELECT c.id, c.pid, p.level + 1, p.tree || 'tr_' || p.id || ' '
    FROM hg_admin_menu AS c
    JOIN menu_tree AS p ON c.pid = p.id
)
UPDATE hg_admin_menu AS m
SET level = mt.level, tree = mt.tree
FROM menu_tree AS mt
WHERE mt.id = m.id;

-- Step F：旧空壳顶级目录仅停用，不删除。
UPDATE hg_admin_menu
SET status = 2, updated_at = now()
WHERE name IN ('Permission', 'Applys', 'Develops', 'doc');

-- Step G：平台 super 角色始终关联 4 个保留顶级目录。
INSERT INTO hg_admin_role_menu (role_id, menu_id)
SELECT r.id, m.id
FROM hg_admin_role AS r, hg_admin_menu AS m
WHERE r.key = 'super'
  AND r.tenant_id = 0
  AND m.name IN ('Dashboard', 'Org', 'System', 'Monitors')
  AND NOT EXISTS (
      SELECT 1 FROM hg_admin_role_menu AS rm
      WHERE rm.role_id = r.id AND rm.menu_id = m.id
  );
