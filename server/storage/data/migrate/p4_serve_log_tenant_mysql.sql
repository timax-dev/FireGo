-- =============================================================
-- 多租户升级 P4 迁移脚本（MySQL 8.x）
-- 配套：docs/多租户升级/实施清单.md §P4「日志 Handler 附加 tenant_id」
-- 范围：hg_sys_serve_log 加 tenant_id。口径与 PgSQL 版完全一致：
--   服务日志无成员锚点，存量保持平台 0；新日志由 LoggingServeLogHandler 固化归属。
-- 注意：MySQL 不支持 ADD COLUMN IF NOT EXISTS，用存储过程查 information_schema 实现幂等。
-- =============================================================

-- 1. 幂等加列 / 加索引 守卫过程
DROP PROCEDURE IF EXISTS hg_p4_add_col;
DROP PROCEDURE IF EXISTS hg_p4_add_idx;
DELIMITER $$
CREATE PROCEDURE hg_p4_add_col(IN tbl VARCHAR(64), IN col VARCHAR(64), IN ddl VARCHAR(512))
BEGIN
  IF NOT EXISTS (SELECT 1 FROM information_schema.columns
                 WHERE table_schema = DATABASE() AND table_name = tbl AND column_name = col) THEN
    SET @s = CONCAT('ALTER TABLE `', tbl, '` ADD COLUMN ', ddl);
    PREPARE stmt FROM @s; EXECUTE stmt; DEALLOCATE PREPARE stmt;
  END IF;
END$$
CREATE PROCEDURE hg_p4_add_idx(IN tbl VARCHAR(64), IN idx VARCHAR(64), IN cols VARCHAR(255))
BEGIN
  IF NOT EXISTS (SELECT 1 FROM information_schema.statistics
                 WHERE table_schema = DATABASE() AND table_name = tbl AND index_name = idx) THEN
    SET @s = CONCAT('ALTER TABLE `', tbl, '` ADD INDEX `', idx, '` (', cols, ')');
    PREPARE stmt FROM @s; EXECUTE stmt; DEALLOCATE PREPARE stmt;
  END IF;
END$$
DELIMITER ;

-- 2. 加列 + 复合索引
CALL hg_p4_add_col('hg_sys_serve_log', 'tenant_id', '`tenant_id` bigint(20) NOT NULL DEFAULT 0 COMMENT ''租户ID，0为平台'' AFTER `id`');
CALL hg_p4_add_idx('hg_sys_serve_log', 'idx_sys_serve_log_tenant_id', '`tenant_id`, `id`');

-- 3. 清理守卫过程
DROP PROCEDURE IF EXISTS hg_p4_add_col;
DROP PROCEDURE IF EXISTS hg_p4_add_idx;