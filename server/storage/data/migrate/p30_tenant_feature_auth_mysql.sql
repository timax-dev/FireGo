-- UPG-AUTH1：租户功能授权天花板（MySQL 8.x，幂等）
-- 与 PostgreSQL 迁移保持相同语义；事务由执行器管理。

-- 1. 租户功能授权表
CREATE TABLE IF NOT EXISTS hg_sys_tenant_menu (
    id          BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    tenant_id   BIGINT NOT NULL,
    menu_id     BIGINT NOT NULL,
    created_at  DATETIME NULL DEFAULT NULL,
    UNIQUE KEY uk_hg_sys_tenant_menu_tid_mid (tenant_id, menu_id),
    KEY idx_hg_sys_tenant_menu_mid (menu_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='系统_租户功能授权（租户→菜单天花板）';

-- 2. 租户表扩展字段（幂等加列守卫过程）
DROP PROCEDURE IF EXISTS hg_p30_add_col;
DELIMITER $$
CREATE PROCEDURE hg_p30_add_col(IN tbl VARCHAR(64), IN col VARCHAR(64), IN ddl VARCHAR(1024))
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_schema = DATABASE() AND table_name = tbl AND column_name = col
  ) THEN
    SET @s = CONCAT('ALTER TABLE `', tbl, '` ADD COLUMN ', ddl);
    PREPARE stmt FROM @s; EXECUTE stmt; DEALLOCATE PREPARE stmt;
  END IF;
END$$
DELIMITER ;
CALL hg_p30_add_col('hg_sys_tenant', 'member_limit', '`member_limit` INT NOT NULL DEFAULT 0 COMMENT ''成员数上限，0表示不限''');
CALL hg_p30_add_col('hg_sys_tenant', 'auth_initialized', '`auth_initialized` SMALLINT NOT NULL DEFAULT 0 COMMENT ''功能授权是否已初始化：1是 0否''');
DROP PROCEDURE IF EXISTS hg_p30_add_col;

-- 3.1 存量租户回填：名下全部角色菜单并集（排除停用菜单、平台专属菜单及其后代）
INSERT INTO hg_sys_tenant_menu (tenant_id, menu_id, created_at)
SELECT DISTINCT t.id, m.id, NOW()
FROM hg_sys_tenant t
JOIN hg_admin_role r ON r.tenant_id = t.id
JOIN hg_admin_role_menu rm ON rm.role_id = r.id
JOIN hg_admin_menu m ON m.id = rm.menu_id
WHERE t.deleted_at IS NULL
  AND t.auth_initialized = 0
  AND NOT EXISTS (
    SELECT 1 FROM hg_admin_menu p
    WHERE (p.id = m.id OR m.tree LIKE CONCAT('%tr_', p.id, ' %'))
      AND (
        p.status <> 1
        OR p.name IN (
          'system_tenant', 'permission_menu', 'Permission', 'Develops', 'doc',
          'develop_code', 'develop_code_deploy', 'system_module', 'develop_addons',
          '/package', 'develop_ai_code', 'Monitors', 'monitor_online',
          'monitor_serve_monitor', 'monitor_netconn', 'system_cron', 'system_blacklist',
          'apidocs', 'monitor_serve_log', 'sms_log', 'generateDemo',
          'apply_provinces', 'provincesEdit', 'provincesDelete'
        )
        OR p.permissions LIKE '/tenant/%'
        OR p.permissions LIKE '/menu/%'
        OR p.permissions LIKE '/cron/%'
        OR p.permissions LIKE '/cronGroup/%'
        OR p.permissions LIKE '/blacklist/%'
        OR p.permissions LIKE '/genCodes/%'
        OR p.permissions LIKE '/addons/%'
        OR p.permissions LIKE '/serveLicense/%'
        OR p.permissions LIKE '/package/%'
        OR p.permissions LIKE '/aiCode/%'
        OR p.permissions LIKE '/monitor/%'
        OR p.permissions LIKE '/serveLog/%'
        OR p.permissions LIKE '/smsLog/%'
        OR p.permissions LIKE '/provinces/edit%'
        OR p.permissions LIKE '/provinces/delete%'
        OR p.permissions LIKE '/provinces/status%'
      )
  )
  AND NOT EXISTS (
    SELECT 1 FROM (SELECT * FROM hg_sys_tenant_menu) x
    WHERE x.tenant_id = t.id AND x.menu_id = m.id
  );

-- 3.2 兜底回填：角色菜单并集为空且所选套餐有功能授权时，按套餐菜单回填
INSERT INTO hg_sys_tenant_menu (tenant_id, menu_id, created_at)
SELECT DISTINCT t.id, m.id, NOW()
FROM hg_sys_tenant t
JOIN hg_sys_package_menu pm ON pm.package_id = t.package_id
JOIN hg_admin_menu m ON m.id = pm.menu_id
WHERE t.deleted_at IS NULL
  AND t.auth_initialized = 0
  AND t.package_id > 0
  AND NOT EXISTS (
    SELECT 1 FROM (SELECT * FROM hg_sys_tenant_menu) x WHERE x.tenant_id = t.id
  )
  AND NOT EXISTS (
    SELECT 1 FROM hg_admin_menu p
    WHERE (p.id = m.id OR m.tree LIKE CONCAT('%tr_', p.id, ' %'))
      AND (
        p.status <> 1
        OR p.name IN (
          'system_tenant', 'permission_menu', 'Permission', 'Develops', 'doc',
          'develop_code', 'develop_code_deploy', 'system_module', 'develop_addons',
          '/package', 'develop_ai_code', 'Monitors', 'monitor_online',
          'monitor_serve_monitor', 'monitor_netconn', 'system_cron', 'system_blacklist',
          'apidocs', 'monitor_serve_log', 'sms_log', 'generateDemo',
          'apply_provinces', 'provincesEdit', 'provincesDelete'
        )
        OR p.permissions LIKE '/tenant/%'
        OR p.permissions LIKE '/menu/%'
        OR p.permissions LIKE '/cron/%'
        OR p.permissions LIKE '/cronGroup/%'
        OR p.permissions LIKE '/blacklist/%'
        OR p.permissions LIKE '/genCodes/%'
        OR p.permissions LIKE '/addons/%'
        OR p.permissions LIKE '/serveLicense/%'
        OR p.permissions LIKE '/package/%'
        OR p.permissions LIKE '/aiCode/%'
        OR p.permissions LIKE '/monitor/%'
        OR p.permissions LIKE '/serveLog/%'
        OR p.permissions LIKE '/smsLog/%'
        OR p.permissions LIKE '/provinces/edit%'
        OR p.permissions LIKE '/provinces/delete%'
        OR p.permissions LIKE '/provinces/status%'
      )
  )
  AND NOT EXISTS (
    SELECT 1 FROM (SELECT * FROM hg_sys_tenant_menu) x
    WHERE x.tenant_id = t.id AND x.menu_id = m.id
  );

-- 3.3 标记所有存量租户已完成功能授权初始化
UPDATE hg_sys_tenant SET auth_initialized = 1 WHERE auth_initialized <> 1;

-- 4. 隐藏独立「套餐管理」左侧菜单（保留接口、status 与历史回归测试兼容）
UPDATE hg_admin_menu
SET hidden = 1, updated_at = NOW()
WHERE name = '/package' AND COALESCE(hidden, 0) <> 1;

-- 5. 新增「租户功能授权」平台按钮权限
INSERT INTO hg_admin_menu
  (pid, level, tree, title, name, path, icon, type, redirect, permissions, permission_name,
   component, always_show, active_menu, is_root, is_frame, frame_src, keep_alive, hidden, affix,
   sort, remark, status, created_at, updated_at)
SELECT p.id, p.level + 1, CONCAT(p.tree, 'tr_', p.id, ' '), '租户功能授权', '/tenant/auth', '', '', 3, '',
       '/tenant/auth/get,/tenant/auth/update,/tenant/auth/moduleGroups',
       '', '', 1, '', 0, 0, '', 0, 0, 0,
       35, '租户功能授权（模块+菜单天花板）', 1, NOW(), NOW()
FROM hg_admin_menu p
WHERE p.name = 'system_tenant'
  AND NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_admin_menu) x WHERE x.name = '/tenant/auth');

-- 6. 授予平台 super 角色（幂等）
INSERT INTO hg_admin_role_menu (role_id, menu_id)
SELECT r.id, m.id
FROM hg_admin_role r, hg_admin_menu m
WHERE r.key = 'super' AND r.tenant_id = 0 AND m.name = '/tenant/auth'
  AND NOT EXISTS (
    SELECT 1 FROM (SELECT * FROM hg_admin_role_menu) rm
    WHERE rm.role_id = r.id AND rm.menu_id = m.id
  );
