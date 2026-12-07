-- =============================================================
-- 多租户升级 P5 迁移脚本（PostgreSQL）
-- 配套：docs/多租户升级/改进计划.md G-05（决策 D1：本 Goal 用户名/手机号全局唯一）
-- 背景：登录按 username 跨租户解析（site.go AccountLogin），手机号登录 likewise
--   （MobileLogin 按 mobile 跨租户 Scan）。租户内唯一会造成登录歧义，故收口为全局唯一。
-- 特性：可重复执行（DROP/CREATE IF EXISTS）。存量已核对无全局重名。
-- =============================================================

-- 1. 用户名全局唯一（取代 P1 的租户内复合索引 idx_admin_member_tenant_username）
DROP INDEX IF EXISTS idx_admin_member_tenant_username;
CREATE UNIQUE INDEX IF NOT EXISTS uk_admin_member_username ON hg_admin_member (username);

-- 2. 手机号全局唯一（仅非空参与）。
--    大量成员未填手机号（空串/NULL），普通唯一索引会因多个空值冲突；
--    部分唯一索引只对非空手机号生效，与 MySQL 版生成列方案口径一致。
DROP INDEX IF EXISTS idx_admin_member_tenant_mobile;
CREATE UNIQUE INDEX IF NOT EXISTS uk_admin_member_mobile
  ON hg_admin_member (mobile)
  WHERE mobile IS NOT NULL AND mobile <> '';

-- 3. 核对（执行后人工确认）
-- SELECT username, count(*) FROM hg_admin_member GROUP BY username HAVING count(*)>1;
-- SELECT mobile, count(*) FROM hg_admin_member WHERE mobile<>'' GROUP BY mobile HAVING count(*)>1;