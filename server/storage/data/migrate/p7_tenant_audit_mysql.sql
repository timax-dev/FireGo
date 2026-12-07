-- =============================================================
-- 多租户升级 P7 迁移脚本（MySQL 8.x）
-- 配套：docs/多租户升级/改进计划.md G-08「跨租户操作审计日志」
-- 范围：hg_sys_log 加 view_tenant_id。口径与 PgSQL 版完全一致：
--   tenant_id 仍为真实身份租户（平台0）不改写；view_tenant_id 单独记代管目标；
--   跨租户操作 = tenant_id=0 AND view_tenant_id>0；审计仅平台可见；存量保持0不回填。
-- 注意：MySQL 不支持 ADD COLUMN IF NOT EXISTS，用存储过程查 information_schema 实现幂等。
-- =============================================================

-- 1. 幂等加列 / 加索引 守卫过程
DROP PROCEDURE IF EXISTS hg_p7_add_col;
DROP PROCEDURE IF EXISTS hg_p7_add_idx;
DELIMITER $$
CREATE PROCEDURE hg_p7_add_col(IN tbl VARCHAR(64), IN col VARCHAR(64), IN ddl VARCHAR(512))
BEGIN
  IF NOT EXISTS (SELECT 1 FROM information_schema.columns
                 WHERE table_schema = DATABASE() AND table_name = tbl AND column_name = col) THEN
    SET @s = CONCAT('ALTER TABLE `', tbl, '` ADD COLUMN ', ddl);
    PREPARE stmt FROM @s; EXECUTE stmt; DEALLOCATE PREPARE stmt;
  END IF;
END$$
CREATE PROCEDURE hg_p7_add_idx(IN tbl VARCHAR(64), IN idx VARCHAR(64), IN cols VARCHAR(255))
BEGIN
  IF NOT EXISTS (SELECT 1 FROM information_schema.statistics
                 WHERE table_schema = DATABASE() AND table_name = tbl AND index_name = idx) THEN
    SET @s = CONCAT('ALTER TABLE `', tbl, '` ADD INDEX `', idx, '` (', cols, ')');
    PREPARE stmt FROM @s; EXECUTE stmt; DEALLOCATE PREPARE stmt;
  END IF;
END$$
DELIMITER ;

-- 2. 加列 + 索引
CALL hg_p7_add_col('hg_sys_log', 'view_tenant_id', '`view_tenant_id` bigint(20) NOT NULL DEFAULT 0 COMMENT ''代管目标租户ID，0表示未代管'' AFTER `tenant_id`');
CALL hg_p7_add_idx('hg_sys_log', 'idx_sys_log_view_tenant_id', '`view_tenant_id`, `id`');

-- 3. 清理守卫过程
DROP PROCEDURE IF EXISTS hg_p7_add_col;
DROP PROCEDURE IF EXISTS hg_p7_add_idx;