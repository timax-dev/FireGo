-- =============================================================
-- 多租户升级 P1 迁移脚本（MySQL）
-- 与 p9_account_membership_pgsql.sql 等价。
-- MySQL 无部分唯一索引：用生成列模拟「仅活跃行唯一」。
-- 特性：可重复执行（IF NOT EXISTS / 守卫过程）。
--   MySQL 的 ADD COLUMN IF NOT EXISTS 在 8.0 早期版本不支持，
--   与既有 p2/p6 脚本一致改用存储过程守卫。
-- =============================================================

-- 1. 全局账号表 -------------------------------------------------------------
CREATE TABLE IF NOT EXISTS hg_admin_account (
    id                    BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    username              VARCHAR(64)  NOT NULL DEFAULT '',
    mobile                VARCHAR(20)  NOT NULL DEFAULT '',
    salt                  VARCHAR(32)  NOT NULL DEFAULT '',
    password_hash         VARCHAR(64)  NOT NULL DEFAULT '',
    password_reset_token  VARCHAR(150) NOT NULL DEFAULT '',
    real_name             VARCHAR(64),
    avatar                VARCHAR(255),
    sex                   SMALLINT DEFAULT 1,
    qq                    VARCHAR(20),
    email                 VARCHAR(60),
    birthday              DATE,
    city_id               BIGINT DEFAULT 0,
    address               VARCHAR(255),
    status                SMALLINT NOT NULL DEFAULT 1,
    auth_version          BIGINT   NOT NULL DEFAULT 0,
    remark                VARCHAR(255),
    created_at            datetime,
    updated_at            datetime,
    deleted_at            datetime,
    UNIQUE KEY uk_admin_account_username (username),
    KEY idx_admin_account_mobile (mobile)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='管理员_全局账号（C 架构）';

-- 手机号非空唯一：用生成列模拟部分唯一（'' 映射为 NULL 不参与唯一）
-- 若列已存在则跳过
DELIMITER $$
DROP PROCEDURE IF EXISTS p9_add_account_cols $$
CREATE PROCEDURE p9_add_account_cols()
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name='hg_admin_account' AND column_name='active_mobile'
    ) THEN
        ALTER TABLE hg_admin_account
            ADD COLUMN active_mobile VARCHAR(20)
            GENERATED ALWAYS AS (IF(mobile IS NULL OR mobile='', NULL, mobile)) STORED;
        ALTER TABLE hg_admin_account
            ADD UNIQUE KEY uk_admin_account_mobile (active_mobile);
    END IF;
END $$
DELIMITER ;
CALL p9_add_account_cols();
DROP PROCEDURE IF EXISTS p9_add_account_cols;

-- 2. 成员关系新增列 ---------------------------------------------------------
DELIMITER $$
DROP PROCEDURE IF EXISTS p9_add_member_cols $$
CREATE PROCEDURE p9_add_member_cols()
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='hg_admin_member' AND column_name='account_id') THEN
        ALTER TABLE hg_admin_member ADD COLUMN account_id BIGINT NOT NULL DEFAULT 0;
    END IF;
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='hg_admin_member' AND column_name='deleted_at') THEN
        ALTER TABLE hg_admin_member ADD COLUMN deleted_at datetime NULL;
    END IF;
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='hg_admin_member' AND column_name='session_version') THEN
        ALTER TABLE hg_admin_member ADD COLUMN session_version BIGINT NOT NULL DEFAULT 0;
    END IF;

END $$
DELIMITER ;
CALL p9_add_member_cols();
DROP PROCEDURE IF EXISTS p9_add_member_cols;

-- 6. 账号回填（P1-02，幂等）：account.id = member.id，再回填 account_id
INSERT INTO hg_admin_account
    (id, username, mobile, salt, password_hash, password_reset_token,
     real_name, avatar, sex, qq, email, birthday, city_id, address,
     status, auth_version, remark, created_at, updated_at)
SELECT m.id,
       COALESCE(NULLIF(m.username, ''), CONCAT('member_', m.id)),
       COALESCE(m.mobile, ''), COALESCE(m.salt, ''), COALESCE(m.password_hash, ''),
       COALESCE(m.password_reset_token, ''), NULLIF(m.real_name, ''), NULLIF(m.avatar, ''),
       COALESCE(m.sex, 1), NULLIF(m.qq, ''), NULLIF(m.email, ''), m.birthday,
       COALESCE(m.city_id, 0), NULLIF(m.address, ''), m.status, 0, 'P1 回填自动生成',
       m.created_at, m.updated_at
  FROM hg_admin_member m
 WHERE NOT EXISTS (SELECT 1 FROM hg_admin_account a WHERE a.id = m.id);

UPDATE hg_admin_member m
  JOIN hg_admin_account a ON a.username = m.username
   SET m.account_id = a.id
 WHERE m.account_id = 0;

-- 活跃成员关系唯一：必须在 account_id 回填后创建（生成列依赖 account_id 非 0）
DELIMITER $$
DROP PROCEDURE IF EXISTS p9_member_active_unique $$
CREATE PROCEDURE p9_member_active_unique()
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='hg_admin_member' AND column_name='active_account_id') THEN
        ALTER TABLE hg_admin_member
            ADD COLUMN active_account_id BIGINT
            GENERATED ALWAYS AS (IF(deleted_at IS NULL AND account_id > 0, account_id, NULL)) STORED;
        ALTER TABLE hg_admin_member
            ADD COLUMN active_tenant_id BIGINT
            GENERATED ALWAYS AS (IF(deleted_at IS NULL AND account_id > 0, tenant_id, NULL)) STORED;
        ALTER TABLE hg_admin_member
            ADD UNIQUE KEY uk_admin_member_account_tenant (active_account_id, active_tenant_id);
    END IF;
END $$
DELIMITER ;
CALL p9_member_active_unique();
DROP PROCEDURE IF EXISTS p9_member_active_unique;

-- 3. 租户开通状态 -----------------------------------------------------------
DELIMITER $$
DROP PROCEDURE IF EXISTS p9_add_tenant_provisioning $$
CREATE PROCEDURE p9_add_tenant_provisioning()
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='hg_sys_tenant' AND column_name='provisioning_status') THEN
        ALTER TABLE hg_sys_tenant ADD COLUMN provisioning_status VARCHAR(16) NOT NULL DEFAULT 'active';
    END IF;
END $$
DELIMITER ;
CALL p9_add_tenant_provisioning();
DROP PROCEDURE IF EXISTS p9_add_tenant_provisioning;
UPDATE hg_sys_tenant SET provisioning_status = 'active'
  WHERE provisioning_status IS NULL OR provisioning_status = '';

-- 4. 第三方登录账号化 -------------------------------------------------------
DELIMITER $$
DROP PROCEDURE IF EXISTS p9_add_oauth_account $$
CREATE PROCEDURE p9_add_oauth_account()
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='hg_admin_oauth' AND column_name='account_id') THEN
        ALTER TABLE hg_admin_oauth ADD COLUMN account_id BIGINT NOT NULL DEFAULT 0;
        ALTER TABLE hg_admin_oauth ADD INDEX idx_admin_oauth_account_id (account_id);
    END IF;
END $$
DELIMITER ;
CALL p9_add_oauth_account();
DROP PROCEDURE IF EXISTS p9_add_oauth_account;

-- 5. 操作日志账号维度 -------------------------------------------------------
DELIMITER $$
DROP PROCEDURE IF EXISTS p9_add_log_account $$
CREATE PROCEDURE p9_add_log_account()
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='hg_sys_log' AND column_name='account_id') THEN
        ALTER TABLE hg_sys_log ADD COLUMN account_id BIGINT NOT NULL DEFAULT 0;
    END IF;
END $$
DELIMITER ;
CALL p9_add_log_account();
DROP PROCEDURE IF EXISTS p9_add_log_account;

-- 7. OAuth 账号化回填（P1-04，幂等）
UPDATE hg_admin_oauth o
  JOIN hg_admin_member m ON m.id = o.member_id
   SET o.account_id = m.account_id
 WHERE o.account_id = 0 AND m.account_id > 0;

-- 账号级唯一（生成列：仅 account_id>0 参与唯一）
DELIMITER $$
DROP PROCEDURE IF EXISTS p9_oauth_unique $$
CREATE PROCEDURE p9_oauth_unique()
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='hg_admin_oauth' AND column_name='active_bind_key') THEN
        ALTER TABLE hg_admin_oauth
            ADD COLUMN active_bind_key VARCHAR(512)
            GENERATED ALWAYS AS (IF(account_id > 0, CONCAT(account_id, ':', oauth_client, ':', oauth_openid), NULL)) STORED;
        ALTER TABLE hg_admin_oauth
            ADD UNIQUE KEY uk_admin_oauth_account_client_openid (active_bind_key);
    END IF;
END $$
DELIMITER ;
CALL p9_oauth_unique();
DROP PROCEDURE IF EXISTS p9_oauth_unique;
