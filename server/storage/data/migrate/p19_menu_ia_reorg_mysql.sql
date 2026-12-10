-- =============================================================
-- p19：后台菜单信息架构收敛与「关于」安全清除（MySQL 8.x）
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
JOIN hg_admin_menu AS p ON p.name = 'Org'
JOIN (
    SELECT 'system_tenant' AS name, 10 AS sort UNION ALL
    SELECT '/package', 20 UNION ALL
    SELECT 'system_module', 30 UNION ALL
    SELECT 'user', 40 UNION ALL
    SELECT 'org_dept', 50 UNION ALL
    SELECT 'org_post', 60 UNION ALL
    SELECT 'permission_role', 70 UNION ALL
    SELECT 'permission_menu', 80
) AS v ON m.name = v.name
SET m.pid = p.id, m.sort = v.sort, m.status = 1, m.updated_at = now();

-- Step D：系统设置。
UPDATE hg_admin_menu AS m
JOIN hg_admin_menu AS p ON p.name = 'System'
JOIN (
    SELECT 'system_config' AS name, 10 AS sort UNION ALL
    SELECT 'system_dict', 20 UNION ALL
    SELECT 'apply_notice', 30 UNION ALL
    SELECT 'apply_attachment', 40 UNION ALL
    SELECT 'apply_provinces', 50 UNION ALL
    SELECT 'Logs', 60 UNION ALL
    SELECT 'home', 999
) AS v ON m.name = v.name
SET m.pid = p.id, m.sort = v.sort, m.status = 1, m.updated_at = now();

UPDATE hg_admin_menu
SET redirect = '/system/log/log', updated_at = now()
WHERE name = 'Logs';

UPDATE hg_admin_menu
SET hidden = 1, status = 1, updated_at = now()
WHERE name = 'home';

-- Step D：系统运维；开发子项由 menu.go 在生产环境按 name 精准过滤。
UPDATE hg_admin_menu AS m
JOIN hg_admin_menu AS p ON p.name = 'Monitors'
JOIN (
    SELECT 'monitor_online' AS name, 10 AS sort UNION ALL
    SELECT 'monitor_serve_monitor', 20 UNION ALL
    SELECT 'monitor_netconn', 30 UNION ALL
    SELECT 'system_cron', 40 UNION ALL
    SELECT 'system_blacklist', 50 UNION ALL
    SELECT 'develop_code', 60 UNION ALL
    SELECT 'develop_code_deploy', 65 UNION ALL
    SELECT 'develop_ai_code', 70 UNION ALL
    SELECT 'apidocs', 80 UNION ALL
    SELECT 'generateDemo', 90
) AS v ON m.name = v.name
SET m.pid = p.id, m.sort = v.sort, m.status = 1, m.updated_at = now();

UPDATE hg_admin_menu
SET hidden = 1, updated_at = now()
WHERE name = 'develop_code_deploy';

-- Step E：全表递归重算 level/tree（含停用目录、按钮与 asset 子树）。
WITH RECURSIVE menu_tree AS (
    SELECT id, pid, 1 AS level, CAST('' AS CHAR(512)) AS tree
    FROM hg_admin_menu
    WHERE pid = 0

    UNION ALL

    SELECT c.id, c.pid, p.level + 1, CONCAT(p.tree, 'tr_', p.id, ' ')
    FROM hg_admin_menu AS c
    JOIN menu_tree AS p ON c.pid = p.id
)
UPDATE hg_admin_menu AS m
JOIN menu_tree AS mt ON mt.id = m.id
SET m.level = mt.level, m.tree = mt.tree;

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
      SELECT 1 FROM (SELECT * FROM hg_admin_role_menu) AS rm
      WHERE rm.role_id = r.id AND rm.menu_id = m.id
  );
