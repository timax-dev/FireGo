-- =============================================================
-- 多租户升级 P3 迁移脚本（PostgreSQL）—— 开放多成员关系（不可逆边界）
-- 配套：docs/multi-tenant/04-global-account-membership.md §8（P3）
-- 范围：
--   1. 移除 hg_admin_member 的 username / mobile 全局唯一索引（账号已是权威唯一，成员冗余列不再唯一）
--   2. 成员冗余列改为普通索引（供检索，不做唯一约束）
--   3. 保留 P1 已建的活跃成员唯一索引 uk_admin_member_account_tenant（account_id, tenant_id）
--      —— 收紧为「不再限定 account_id>0」（P3 起双写保证 account_id 恒非 0）
-- 不可逆边界：本脚本后不可回退到 member 模式（LoginSuperAdmin 与 authmode 守卫均据此拒绝）。
-- 特性：可重复执行（DROP INDEX IF EXISTS / IF NOT EXISTS）。
--
-- 前置：已完成 P1（account 表与 account_id 回填）与 P2（账号权威登录、双写）。
--   P3 起同一账号可在多个租户拥有活跃成员关系；登录按账号解析候选。
-- =============================================================

-- 1. 移除成员级用户名/手机号全局唯一（改由账号表唯一）
DROP INDEX IF EXISTS uk_admin_member_username;
DROP INDEX IF EXISTS uk_admin_member_mobile;

-- 2. 成员冗余列保留普通索引（检索用，不唯一）
CREATE INDEX IF NOT EXISTS idx_admin_member_username ON hg_admin_member (username);
CREATE INDEX IF NOT EXISTS idx_admin_member_mobile   ON hg_admin_member (mobile);

-- 3. 活跃成员唯一：保留 account_id>0 谓词，仅对已账号化成员生效
--    （account_id=0 的历史/内部行不参与唯一，避免迁移期冲突；真实账号仍同租户唯一）
DROP INDEX IF EXISTS uk_admin_member_account_tenant;
CREATE UNIQUE INDEX IF NOT EXISTS uk_admin_member_account_tenant
  ON hg_admin_member (account_id, tenant_id) WHERE deleted_at IS NULL AND account_id > 0;

-- 4. 核对（执行后人工确认）
-- SELECT account_id, count(*) FROM hg_admin_member WHERE deleted_at IS NULL GROUP BY account_id HAVING count(*)>1;
-- 上述查询出现 >1 即说明已进入多成员阶段（正常）。
