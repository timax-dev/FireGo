-- =============================================================
-- 多租户升级 P3 迁移脚本（MySQL）—— 开放多成员关系（不可逆边界）
-- 与 p10_account_multi_member_pgsql.sql 等价。
-- 特性：可重复执行（守卫过程）。
-- =============================================================

-- 1. 移除成员级用户名/手机号全局唯一（改由账号表唯一）
DELIMITER $$
DROP PROCEDURE IF EXISTS p10_drop_member_uniq $$
CREATE PROCEDURE p10_drop_member_uniq()
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.statistics WHERE table_name='hg_admin_member' AND index_name='uk_admin_member_username') THEN
        ALTER TABLE hg_admin_member DROP INDEX uk_admin_member_username;
    END IF;
    IF EXISTS (SELECT 1 FROM information_schema.statistics WHERE table_name='hg_admin_member' AND index_name='uk_admin_member_mobile') THEN
        ALTER TABLE hg_admin_member DROP INDEX uk_admin_member_mobile;
    END IF;
END $$
DELIMITER ;
CALL p10_drop_member_uniq();
DROP PROCEDURE IF EXISTS p10_drop_member_uniq;

-- 2. 成员冗余列普通索引（不唯一）
DELIMITER $$
DROP PROCEDURE IF EXISTS p10_member_normal_idx $$
CREATE PROCEDURE p10_member_normal_idx()
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.statistics WHERE table_name='hg_admin_member' AND index_name='idx_admin_member_username') THEN
        ALTER TABLE hg_admin_member ADD INDEX idx_admin_member_username (username);
    END IF;
    IF NOT EXISTS (SELECT 1 FROM information_schema.statistics WHERE table_name='hg_admin_member' AND index_name='idx_admin_member_mobile') THEN
        ALTER TABLE hg_admin_member ADD INDEX idx_admin_member_mobile (mobile);
    END IF;
END $$
DELIMITER ;
CALL p10_member_normal_idx();
DROP PROCEDURE IF EXISTS p10_member_normal_idx;

-- 3. 活跃成员唯一（account_id, tenant_id）保持；MySQL 生成列方案已排除 account_id=0，
--    P3 起双写保证 account_id 恒非 0，生成列等价收紧，无需重建。
