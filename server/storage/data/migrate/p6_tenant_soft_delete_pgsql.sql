-- =============================================================
-- 多租户升级 P6 迁移脚本（PostgreSQL）
-- 配套：docs/多租户升级/改进计划.md G-12（决策 D3：软删除 + 停用，2026-12-07 用户确认）
-- 范围：hg_sys_tenant 加 deleted_at，删除租户改为软删除并同步停用。
-- 特性：可重复执行（ADD COLUMN IF NOT EXISTS / COMMENT / CREATE INDEX IF NOT EXISTS）。
--
-- 语义说明（重要）：
--   1. 软删除后行仍在库中，数据全部保留、可恢复，不产生孤儿数据；
--      GoFrame ORM 对含 deleted_at 的表自动追加 deleted_at IS NULL 过滤，
--      故列表/详情/登录校验/代管校验天然看不到已删租户（裸 dao 亦生效）。
--   2. uk_sys_tenant_code 保持「全局唯一（含已软删行）」不变。
--      软删除是可恢复语义，行仍占有该编码，故编码必须继续保留，
--      不得改成部分唯一索引让编码被复用，否则恢复时会撞唯一键。
--      对应地，开通/编辑的编码预检需带 Unscoped 看到已删行，给出友好提示。
--   3. 删除同时把 status 置为 2（停用），双保险：即便某处漏了软删过滤，
--      checkTenantUsable 仍会因停用而拒绝登录与代管。
-- =============================================================

-- 1. 加列（可空；NULL 表示未删除，与项目既有软删表 hg_admin_notice 等口径一致）
ALTER TABLE hg_sys_tenant ADD COLUMN IF NOT EXISTS deleted_at timestamptz NULL;
COMMENT ON COLUMN hg_sys_tenant.deleted_at IS '软删除时间，NULL 表示未删除';

-- 2. 索引（软删过滤 + 租户维度检索）
CREATE INDEX IF NOT EXISTS idx_sys_tenant_deleted_at ON hg_sys_tenant (deleted_at);

-- 3. 核对（执行后人工确认）
-- SELECT id, code, status, deleted_at FROM hg_sys_tenant ORDER BY id;