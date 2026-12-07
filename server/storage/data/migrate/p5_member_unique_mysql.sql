-- =============================================================
-- 多租户升级 P5 迁移脚本（MySQL 8.x）
-- 配套：docs/多租户升级/改进计划.md G-05（决策 D1：用户名/手机号全局唯一）
-- 口径与 PgSQL 版一致：用户名全局唯一；手机号仅非空全局唯一。
-- 注意：MySQL 不支持 ADD COLUMN IF NOT EXISTS / 部分唯一索引，
--   用存储过程查 information_schema 实现幂等；手机号空串经生成列 NULLIF 归一为 NULL，
--   唯一索引对多个 NULL 不冲突，等效 PgSQL 的部分唯一索引。
-- 本脚本尚未在 MySQL 实跑（本地无环境），上线前需补验。
-- =============================================================

-- 1. 幂等守卫过程
DROP PROCEDURE IF EXISTS hg_p5_drop_idx;
DROP PROCEDURE IF EXISTS hg_p5_add_uniq;
DROP PROCEDURE IF EXISTS hg_p5_add_col;
DELIMITER $$
CREATE PROCEDURE hg_p5_drop_idx(IN tbl VARCHAR(64), IN idx VARCHAR(64))
BEGIN
  IF EXISTS (SELECT 1 FROM information_schema.statistics
             WHERE table_schema = DATABASE() AND table_name = tbl AND index_name = idx) THEN
    SET @s = CONCAT('ALTER TABLE `', tbl, '` DROP INDEX `', idx, '`');
    PREPARE stmt FROM @s; EXECUTE stmt; DEALLOCATE PREPARE stmt;
  END IF;
END$$
CREATE PROCEDURE hg_p5_add_uniq(IN tbl VARCHAR(64), IN idx VARCHAR(64), IN cols VARCHAR(255))
BEGIN
  IF NOT EXISTS (SELECT 1 FROM information_schema.statistics
                 WHERE table_schema = DATABASE() AND table_name = tbl AND index_name = idx) THEN
    SET @s = CONCAT('ALTER TABLE `', tbl, '` ADD UNIQUE INDEX `', idx, '` (', cols, ')');
    PREPARE stmt FROM @s; EXECUTE stmt; DEALLOCATE PREPARE stmt;
  END IF;
END$$
CREATE PROCEDURE hg_p5_add_col(IN tbl VARCHAR(64), IN col VARCHAR(64), IN ddl VARCHAR(512))
BEGIN
  IF NOT EXISTS (SELECT 1 FROM information_schema.columns
                 WHERE table_schema = DATABASE() AND table_name = tbl AND column_name = col) THEN
    SET @s = CONCAT('ALTER TABLE `', tbl, '` ADD COLUMN ', ddl);
    PREPARE stmt FROM @s; EXECUTE stmt; DEALLOCATE PREPARE stmt;
  END IF;
END$$
DELIMITER ;

-- 2. 用户名全局唯一
CALL hg_p5_drop_idx('hg_admin_member', 'idx_admin_member_tenant_username');
CALL hg_p5_add_uniq('hg_admin_member', 'uk_admin_member_username', '`username`');

-- 3. 手机号全局唯一（非空）。生成列把空串归一为 NULL，多个 NULL 不冲突。
CALL hg_p5_drop_idx('hg_admin_member', 'idx_admin_member_tenant_mobile');
CALL hg_p5_add_col('hg_admin_member', 'mobile_uniq', '`mobile_uniq` varchar(20) GENERATED ALWAYS AS (NULLIF(`mobile`,'''')) STORED COMMENT ''手机号唯一化辅助列，空串归一NULL''');
CALL hg_p5_add_uniq('hg_admin_member', 'uk_admin_member_mobile', '`mobile_uniq`');

-- 4. 清理守卫过程
DROP PROCEDURE IF EXISTS hg_p5_drop_idx;
DROP PROCEDURE IF EXISTS hg_p5_add_uniq;
DROP PROCEDURE IF EXISTS hg_p5_add_col;