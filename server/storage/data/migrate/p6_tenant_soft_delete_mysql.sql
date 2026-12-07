-- =============================================================
-- 多租户升级 P6 迁移脚本（MySQL 8.x）
-- 配套：docs/多租户升级/改进计划.md G-12（决策 D3：软删除 + 停用，2026-12-07 用户确认）
-- 范围：hg_sys_tenant 加 deleted_at。口径与 PgSQL 版完全一致：
--   软删除保留全部数据、可恢复、不产生孤儿；删除同时置 status=2 停用；
--   uk_sys_tenant_code 保持全局唯一（含已软删行），编码继续保留不可复用。
-- 注意：MySQL 不支持 ADD COLUMN IF NOT EXISTS，用存储过程查 information_schema 实现幂等。
-- =============================================================

-- 1. 幂等加列 / 加索引 守卫过程
DROP PROCEDURE IF EXISTS hg_p6_add_col;
DROP PROCEDURE IF EXISTS hg_p6_add_idx;
DELIMITER $$
CREATE PROCEDURE hg_p6_add_col(IN tbl VARCHAR(64), IN col VARCHAR(64), IN ddl VARCHAR(512))
BEGIN
  IF NOT EXISTS (SELECT 1 FROM information_schema.columns
                 WHERE table_schema = DATABASE() AND table_name = tbl AND column_name = col) THEN
    SET @s = CONCAT('ALTER TABLE `', tbl, '` ADD COLUMN ', ddl);
    PREPARE stmt FROM @s; EXECUTE stmt; DEALLOCATE PREPARE stmt;
  END IF;
END$$
CREATE PROCEDURE hg_p6_add_idx(IN tbl VARCHAR(64), IN idx VARCHAR(64), IN cols VARCHAR(255))
BEGIN
  IF NOT EXISTS (SELECT 1 FROM information_schema.statistics
                 WHERE table_schema = DATABASE() AND table_name = tbl AND index_name = idx) THEN
    SET @s = CONCAT('ALTER TABLE `', tbl, '` ADD INDEX `', idx, '` (', cols, ')');
    PREPARE stmt FROM @s; EXECUTE stmt; DEALLOCATE PREPARE stmt;
  END IF;
END$$
DELIMITER ;

-- 2. 加列 + 索引
CALL hg_p6_add_col('hg_sys_tenant', 'deleted_at', '`deleted_at` datetime NULL DEFAULT NULL COMMENT ''软删除时间，NULL 表示未删除''');
CALL hg_p6_add_idx('hg_sys_tenant', 'idx_sys_tenant_deleted_at', '`deleted_at`');

-- 3. 清理守卫过程
DROP PROCEDURE IF EXISTS hg_p6_add_col;
DROP PROCEDURE IF EXISTS hg_p6_add_idx;