-- =============================================================
-- 多租户升级 P1 迁移脚本（PostgreSQL）
-- 配套：docs/multi-tenant/04-global-account-membership.md §8（P1 账号与成员 schema）
-- 范围：
--   1. 新建 hg_admin_account（全局账号，含 auth_version）
--   2. hg_admin_member 增加 account_id / deleted_at / session_version
--   3. hg_sys_tenant 增加 provisioning_status，存量回填 active
--   4. hg_admin_oauth 增加 account_id
--   5. hg_sys_log 增加 account_id
-- 特性：可重复执行（IF NOT EXISTS / ADD COLUMN IF NOT EXISTS / 守卫回填）。
--
-- 阶段语义（P1 仍走旧 member 登录，保证可回滚）：
--   - 本脚本只做「结构 + 回填」，不改变登录/写入口径；
--   - account.id 按决策 D1 直接等于 member.id，避免回填映射表；
--   - P1/P2 保留旧成员用户名/手机号唯一索引，P3 才移除。
-- =============================================================

-- 1. 全局账号表 -------------------------------------------------------------
CREATE TABLE IF NOT EXISTS hg_admin_account (
    id                    BIGSERIAL PRIMARY KEY,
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
    created_at            timestamptz,
    updated_at            timestamptz,
    deleted_at            timestamptz
);
COMMENT ON TABLE  hg_admin_account IS '管理员_全局账号（C 架构：账号与租户成员关系分表）';
COMMENT ON COLUMN hg_admin_account.username     IS '登录名，全局唯一（含软删行，编码不释放）';
COMMENT ON COLUMN hg_admin_account.mobile       IS '手机号，非空时全局唯一';
COMMENT ON COLUMN hg_admin_account.status       IS '账号状态：0待激活 1启用 2停用';
COMMENT ON COLUMN hg_admin_account.auth_version IS '认证版本：凭据/状态变更时递增，使旧会话失效';
COMMENT ON COLUMN hg_admin_account.deleted_at   IS '软删除时间，NULL 表示未删除';

-- 唯一索引：username 全局唯一（含软删行，避免删除后登录名被他人复用）
CREATE UNIQUE INDEX IF NOT EXISTS uk_admin_account_username ON hg_admin_account (username);
-- 手机号：非空时全局唯一
CREATE UNIQUE INDEX IF NOT EXISTS uk_admin_account_mobile
  ON hg_admin_account (mobile) WHERE mobile IS NOT NULL AND mobile <> '';

-- 2. 成员关系表新增列 -------------------------------------------------------
ALTER TABLE hg_admin_member ADD COLUMN IF NOT EXISTS account_id      BIGINT NOT NULL DEFAULT 0;
ALTER TABLE hg_admin_member ADD COLUMN IF NOT EXISTS deleted_at      timestamptz NULL;
ALTER TABLE hg_admin_member ADD COLUMN IF NOT EXISTS session_version BIGINT NOT NULL DEFAULT 0;
COMMENT ON COLUMN hg_admin_member.account_id      IS '所属全局账号ID（P1 起与 member.id 一一对应）';
COMMENT ON COLUMN hg_admin_member.deleted_at      IS '成员关系软删除时间，NULL 表示未删除';
COMMENT ON COLUMN hg_admin_member.session_version IS '会话版本：成员停用/删除/恢复时递增，旧 Token 不复活';

-- 3. 租户开通状态 -----------------------------------------------------------
ALTER TABLE hg_sys_tenant ADD COLUMN IF NOT EXISTS provisioning_status VARCHAR(16) NOT NULL DEFAULT 'active';
COMMENT ON COLUMN hg_sys_tenant.provisioning_status IS '开通状态：pending/active/cancelled/expired';
-- 存量租户回填 active（幂等：仅赋值空值/默认）
UPDATE hg_sys_tenant SET provisioning_status = 'active'
  WHERE provisioning_status IS NULL OR provisioning_status = '';

-- 4. 第三方登录账号化 -------------------------------------------------------
ALTER TABLE hg_admin_oauth ADD COLUMN IF NOT EXISTS account_id BIGINT NOT NULL DEFAULT 0;
COMMENT ON COLUMN hg_admin_oauth.account_id IS '所属全局账号ID（C 架构权威绑定，member_id 过渡保留）';
CREATE INDEX IF NOT EXISTS idx_admin_oauth_account_id ON hg_admin_oauth (account_id);

-- 5. 操作日志账号维度 -------------------------------------------------------
ALTER TABLE hg_sys_log ADD COLUMN IF NOT EXISTS account_id BIGINT NOT NULL DEFAULT 0;
COMMENT ON COLUMN hg_sys_log.account_id IS '操作账号ID（切换/邀请审计同时记录原、目标成员关系）';

-- 6. 账号回填（P1-02，幂等）：account.id = member.id，再回填 account_id
INSERT INTO hg_admin_account
    (id, username, mobile, salt, password_hash, password_reset_token,
     real_name, avatar, sex, qq, email, birthday, city_id, address,
     status, auth_version, remark, created_at, updated_at)
SELECT m.id,
       COALESCE(NULLIF(m.username, ''), 'member_' || m.id),
       COALESCE(m.mobile, ''),
       COALESCE(m.salt, ''),
       COALESCE(m.password_hash, ''),
       COALESCE(m.password_reset_token, ''),
       NULLIF(m.real_name, ''), NULLIF(m.avatar, ''), COALESCE(m.sex, 1),
       NULLIF(m.qq, ''), NULLIF(m.email, ''), m.birthday, COALESCE(m.city_id, 0),
       NULLIF(m.address, ''), m.status, 0, 'P1 回填自动生成', m.created_at, m.updated_at
  FROM hg_admin_member m
 WHERE NOT EXISTS (SELECT 1 FROM hg_admin_account a WHERE a.id = m.id);

UPDATE hg_admin_member m SET account_id = a.id
  FROM hg_admin_account a
 WHERE m.account_id = 0 AND a.username = m.username;

-- 活跃成员关系唯一：必须在 account_id 回填后创建，否则 account_id=0 行冲突。
-- P1 阶段限定 account_id > 0：尚未双写的旧写入路径 account_id=0 不参与唯一。
-- P1-03 完成事务双写后 account_id 恒非 0，P3 可收紧/移除该谓词。
CREATE UNIQUE INDEX IF NOT EXISTS uk_admin_member_account_tenant
  ON hg_admin_member (account_id, tenant_id) WHERE deleted_at IS NULL AND account_id > 0;

SELECT setval(pg_get_serial_sequence('hg_admin_account', 'id'),
              COALESCE((SELECT MAX(id) FROM hg_admin_account), 0) + 1, false);

-- 7. OAuth 账号化回填（P1-04，幂等）：按 oauth.member_id -> member.account_id 回填
UPDATE hg_admin_oauth o SET account_id = m.account_id
  FROM hg_admin_member m
 WHERE o.account_id = 0 AND o.member_id = m.id AND m.account_id > 0;
-- 账号级唯一约束：同一 (oauth_client, oauth_openid) 只能绑定一个账号（去重后建）
CREATE UNIQUE INDEX IF NOT EXISTS uk_admin_oauth_account_client_openid
  ON hg_admin_oauth (account_id, oauth_client, oauth_openid) WHERE account_id > 0;

-- 6. 核对（执行后人工确认，不自动执行）
-- SELECT count(*) FROM hg_admin_member WHERE account_id = 0;   -- 回填前应等于总数
-- SELECT id, code, provisioning_status FROM hg_sys_tenant ORDER BY id;
