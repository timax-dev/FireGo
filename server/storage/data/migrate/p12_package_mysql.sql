-- =============================================================
-- 套餐档案迁移脚本（MySQL）
-- 与 p12_package_pgsql.sql 等价。特性：可重复执行（IF NOT EXISTS / 守卫）。
-- =============================================================

CREATE TABLE IF NOT EXISTS hg_sys_package (
    id            BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    name          VARCHAR(64)   NOT NULL DEFAULT '',
    code          VARCHAR(64)   NOT NULL DEFAULT '',
    price         DECIMAL(12,2) NOT NULL DEFAULT 0.00,
    duration_days INT           NOT NULL DEFAULT 0,
    member_limit  INT           NOT NULL DEFAULT 0,
    sort          INT           NOT NULL DEFAULT 0,
    status        SMALLINT      NOT NULL DEFAULT 1,
    remark        VARCHAR(255)  DEFAULT '',
    created_by    BIGINT        NOT NULL DEFAULT 0,
    updated_by    BIGINT        NOT NULL DEFAULT 0,
    created_at    datetime,
    updated_at    datetime,
    deleted_at    datetime,
    KEY idx_sys_package_status (status, sort)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='系统_套餐档案';

-- 编码唯一：生成列模拟「仅未软删行唯一」
DELIMITER $$
DROP PROCEDURE IF EXISTS p12_pkg_unique $$
CREATE PROCEDURE p12_pkg_unique()
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='hg_sys_package' AND column_name='active_code') THEN
        ALTER TABLE hg_sys_package
            ADD COLUMN active_code VARCHAR(64)
            GENERATED ALWAYS AS (IF(deleted_at IS NULL, code, NULL)) STORED;
        ALTER TABLE hg_sys_package
            ADD UNIQUE KEY uk_sys_package_code (active_code);
    END IF;
END $$
DELIMITER ;
CALL p12_pkg_unique();
DROP PROCEDURE IF EXISTS p12_pkg_unique;

INSERT IGNORE INTO hg_sys_package (name, code, price, duration_days, member_limit, sort, status, remark)
VALUES
    ('体验版', 'trial',   0.00,  30,  5,   1, 1, '内置示例套餐'),
    ('标准版', 'standard',99.00, 365, 50,  2, 1, '内置示例套餐'),
    ('企业版', 'enterprise',299.00, 0, 0,  3, 1, '内置示例套餐（不限期、不限成员）');
