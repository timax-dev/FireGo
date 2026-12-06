-- =============================================================
-- 多租户升级 P2 迁移脚本（MySQL 8.x）
-- 配套：docs/多租户升级/实施清单.md §1.3 附录B（P2 必改表）
-- 特性：可重复执行（守卫式加列/加索引 + WHERE tenant_id=0 守卫）
-- 顺序：加列 -> 回填 -> 复合索引
-- 口径与 PgSQL 版完全一致：
--   含 member_id 的表按成员归属回填；短信/邮件日志按 mobile/email 反查，
--   跨租户歧义时保持 0（平台）；写入路径自动填充属 P3。
-- 注意：MySQL 不支持 ADD COLUMN IF NOT EXISTS，用存储过程查 information_schema 实现幂等。
-- =============================================================

-- 1. 幂等加列 / 加索引 守卫过程
DROP PROCEDURE IF EXISTS hg_p2_add_col;
DROP PROCEDURE IF EXISTS hg_p2_add_idx;
DELIMITER $$
CREATE PROCEDURE hg_p2_add_col(IN tbl VARCHAR(64), IN col VARCHAR(64), IN ddl VARCHAR(512))
BEGIN
  IF NOT EXISTS (SELECT 1 FROM information_schema.columns
                 WHERE table_schema = DATABASE() AND table_name = tbl AND column_name = col) THEN
    SET @s = CONCAT('ALTER TABLE `', tbl, '` ADD COLUMN ', ddl);
    PREPARE stmt FROM @s; EXECUTE stmt; DEALLOCATE PREPARE stmt;
  END IF;
END$$
CREATE PROCEDURE hg_p2_add_idx(IN tbl VARCHAR(64), IN idx VARCHAR(64), IN cols VARCHAR(255))
BEGIN
  IF NOT EXISTS (SELECT 1 FROM information_schema.statistics
                 WHERE table_schema = DATABASE() AND table_name = tbl AND index_name = idx) THEN
    SET @s = CONCAT('ALTER TABLE `', tbl, '` ADD INDEX `', idx, '` (', cols, ')');
    PREPARE stmt FROM @s; EXECUTE stmt; DEALLOCATE PREPARE stmt;
  END IF;
END$$
DELIMITER ;

-- 2. 加列
CALL hg_p2_add_col('hg_admin_order',       'tenant_id', '`tenant_id` bigint(20) NOT NULL DEFAULT 0 COMMENT ''租户ID，0为平台'' AFTER `id`');
CALL hg_p2_add_col('hg_admin_cash',        'tenant_id', '`tenant_id` bigint(20) NOT NULL DEFAULT 0 COMMENT ''租户ID，0为平台'' AFTER `id`');
CALL hg_p2_add_col('hg_admin_credits_log', 'tenant_id', '`tenant_id` bigint(20) NOT NULL DEFAULT 0 COMMENT ''租户ID，0为平台'' AFTER `id`');
CALL hg_p2_add_col('hg_pay_log',           'tenant_id', '`tenant_id` bigint(20) NOT NULL DEFAULT 0 COMMENT ''租户ID，0为平台'' AFTER `id`');
CALL hg_p2_add_col('hg_pay_refund',        'tenant_id', '`tenant_id` bigint(20) NOT NULL DEFAULT 0 COMMENT ''租户ID，0为平台'' AFTER `id`');
CALL hg_p2_add_col('hg_sys_attachment',    'tenant_id', '`tenant_id` bigint(20) NOT NULL DEFAULT 0 COMMENT ''租户ID，0为平台'' AFTER `id`');
CALL hg_p2_add_col('hg_sys_log',           'tenant_id', '`tenant_id` bigint(20) NOT NULL DEFAULT 0 COMMENT ''租户ID，0为平台'' AFTER `id`');
CALL hg_p2_add_col('hg_sys_login_log',     'tenant_id', '`tenant_id` bigint(20) NOT NULL DEFAULT 0 COMMENT ''租户ID，0为平台'' AFTER `id`');
CALL hg_p2_add_col('hg_sys_sms_log',       'tenant_id', '`tenant_id` bigint(20) NOT NULL DEFAULT 0 COMMENT ''租户ID，0为平台'' AFTER `id`');
CALL hg_p2_add_col('hg_sys_ems_log',       'tenant_id', '`tenant_id` bigint(20) NOT NULL DEFAULT 0 COMMENT ''租户ID，0为平台'' AFTER `id`');

-- 3. 回填：含 member_id 的表按成员归属
UPDATE hg_admin_order t JOIN hg_admin_member m ON t.member_id = m.id
SET t.tenant_id = m.tenant_id WHERE t.tenant_id = 0 AND m.tenant_id > 0;

UPDATE hg_admin_cash t JOIN hg_admin_member m ON t.member_id = m.id
SET t.tenant_id = m.tenant_id WHERE t.tenant_id = 0 AND m.tenant_id > 0;

UPDATE hg_admin_credits_log t JOIN hg_admin_member m ON t.member_id = m.id
SET t.tenant_id = m.tenant_id WHERE t.tenant_id = 0 AND m.tenant_id > 0;

UPDATE hg_pay_log t JOIN hg_admin_member m ON t.member_id = m.id
SET t.tenant_id = m.tenant_id WHERE t.tenant_id = 0 AND m.tenant_id > 0;

UPDATE hg_pay_refund t JOIN hg_admin_member m ON t.member_id = m.id
SET t.tenant_id = m.tenant_id WHERE t.tenant_id = 0 AND m.tenant_id > 0;

UPDATE hg_sys_attachment t JOIN hg_admin_member m ON t.member_id = m.id
SET t.tenant_id = m.tenant_id WHERE t.tenant_id = 0 AND m.tenant_id > 0;

UPDATE hg_sys_log t JOIN hg_admin_member m ON t.member_id = m.id
SET t.tenant_id = m.tenant_id WHERE t.tenant_id = 0 AND m.tenant_id > 0;

UPDATE hg_sys_login_log t JOIN hg_admin_member m ON t.member_id = m.id
SET t.tenant_id = m.tenant_id WHERE t.tenant_id = 0 AND m.tenant_id > 0;

-- 4. 回填：短信/邮件日志按 mobile/email 反查，跨租户歧义时保持平台归属
UPDATE hg_sys_sms_log s
JOIN (
  SELECT mobile, MIN(tenant_id) AS tenant_id
  FROM hg_admin_member
  WHERE tenant_id > 0 AND mobile IS NOT NULL AND mobile <> ''
  GROUP BY mobile
  HAVING COUNT(DISTINCT tenant_id) = 1
) x ON s.mobile = x.mobile
SET s.tenant_id = x.tenant_id
WHERE s.tenant_id = 0;

UPDATE hg_sys_ems_log e
JOIN (
  SELECT email, MIN(tenant_id) AS tenant_id
  FROM hg_admin_member
  WHERE tenant_id > 0 AND email IS NOT NULL AND email <> ''
  GROUP BY email
  HAVING COUNT(DISTINCT tenant_id) = 1
) x ON e.email = x.email
SET e.tenant_id = x.tenant_id
WHERE e.tenant_id = 0;

-- 5. 复合索引（tenant_id 前导）
CALL hg_p2_add_idx('hg_admin_order',       'idx_admin_order_tenant_member',     '`tenant_id`, `member_id`');
CALL hg_p2_add_idx('hg_admin_order',       'idx_admin_order_tenant_sn',         '`tenant_id`, `order_sn`');
CALL hg_p2_add_idx('hg_admin_cash',        'idx_admin_cash_tenant_member',      '`tenant_id`, `member_id`');
CALL hg_p2_add_idx('hg_admin_cash',        'idx_admin_cash_tenant_status',      '`tenant_id`, `status`');
CALL hg_p2_add_idx('hg_admin_credits_log', 'idx_admin_credits_tenant_member',   '`tenant_id`, `member_id`');
CALL hg_p2_add_idx('hg_admin_credits_log', 'idx_admin_credits_tenant_group',    '`tenant_id`, `credit_group`');
CALL hg_p2_add_idx('hg_pay_log',           'idx_pay_log_tenant_member',         '`tenant_id`, `member_id`');
CALL hg_p2_add_idx('hg_pay_log',           'idx_pay_log_tenant_sn',             '`tenant_id`, `order_sn`');
CALL hg_p2_add_idx('hg_pay_refund',        'idx_pay_refund_tenant_member',      '`tenant_id`, `member_id`');
CALL hg_p2_add_idx('hg_pay_refund',        'idx_pay_refund_tenant_sn',          '`tenant_id`, `order_sn`');
CALL hg_p2_add_idx('hg_sys_attachment',    'idx_sys_attachment_tenant_member',  '`tenant_id`, `member_id`');
CALL hg_p2_add_idx('hg_sys_attachment',    'idx_sys_attachment_tenant_cate',    '`tenant_id`, `cate_id`');
CALL hg_p2_add_idx('hg_sys_log',           'idx_sys_log_tenant_member',         '`tenant_id`, `member_id`');
CALL hg_p2_add_idx('hg_sys_log',           'idx_sys_log_tenant_merchant',       '`tenant_id`, `merchant_id`');
CALL hg_p2_add_idx('hg_sys_login_log',     'idx_sys_login_log_tenant_member',   '`tenant_id`, `member_id`');
CALL hg_p2_add_idx('hg_sys_login_log',     'idx_sys_login_log_tenant_username', '`tenant_id`, `username`');
CALL hg_p2_add_idx('hg_sys_sms_log',       'idx_sys_sms_log_tenant_mobile',     '`tenant_id`, `mobile`');
CALL hg_p2_add_idx('hg_sys_sms_log',       'idx_sys_sms_log_tenant_event',      '`tenant_id`, `event`');
CALL hg_p2_add_idx('hg_sys_ems_log',       'idx_sys_ems_log_tenant_email',      '`tenant_id`, `email`');
CALL hg_p2_add_idx('hg_sys_ems_log',       'idx_sys_ems_log_tenant_event',      '`tenant_id`, `event`');

-- 6. 清理守卫过程
DROP PROCEDURE IF EXISTS hg_p2_add_col;
DROP PROCEDURE IF EXISTS hg_p2_add_idx;

-- 7. 核对（执行后人工确认）
-- SELECT 'order' t, tenant_id, count(*) FROM hg_admin_order GROUP BY tenant_id
-- UNION ALL SELECT 'cash', tenant_id, count(*) FROM hg_admin_cash GROUP BY tenant_id
-- UNION ALL SELECT 'credits', tenant_id, count(*) FROM hg_admin_credits_log GROUP BY tenant_id
-- UNION ALL SELECT 'sys_log', tenant_id, count(*) FROM hg_sys_log GROUP BY tenant_id
-- UNION ALL SELECT 'login_log', tenant_id, count(*) FROM hg_sys_login_log GROUP BY tenant_id
-- UNION ALL SELECT 'sms_log', tenant_id, count(*) FROM hg_sys_sms_log GROUP BY tenant_id
-- UNION ALL SELECT 'ems_log', tenant_id, count(*) FROM hg_sys_ems_log GROUP BY tenant_id;