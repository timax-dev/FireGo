-- =============================================================
-- 多租户升级 P7 迁移脚本（PostgreSQL）
-- 配套：docs/多租户升级/改进计划.md G-08「跨租户操作审计日志」
-- 范围：hg_sys_log（后台操作日志）加 view_tenant_id，记录「平台超管代管了哪个租户」。
-- 特性：可重复执行（ADD COLUMN IF NOT EXISTS / COMMENT / CREATE INDEX IF NOT EXISTS）。
--
-- 为什么需要这一列（G-07 遗留的审计盲区）：
--   操作日志的 tenant_id 固化的是**真实身份**租户。平台超管代管租户8时，
--   其所有操作仍记为 tenant_id=0，于是既看不出动的是哪个租户的数据，
--   也无法按目标租户回溯，跨租户操作实际不可审计。
--
-- 口径（重要）：
--   1. tenant_id 仍为真实身份租户（平台 0），不改写——写入归属一律认真实身份。
--      view_tenant_id 单独记录代管目标，未代管为 0。
--   2. 跨租户操作 = tenant_id=0 AND view_tenant_id>0，可直接按此检索。
--   3. 审计仅平台可见：这些行 tenant_id=0，租户用户的日志列表按自身
--      tenant_id 过滤，天然看不到平台管理员的操作、IP 与参数。
--      这是有意设计，避免把平台侧运维信息泄漏给租户。
--   4. 存量行无代管锚点，保持 0（与本 Goal 其它日志加列口径一致，不回填）。
-- =============================================================

-- 1. 加列
ALTER TABLE hg_sys_log ADD COLUMN IF NOT EXISTS view_tenant_id bigint NOT NULL DEFAULT 0;
COMMENT ON COLUMN hg_sys_log.view_tenant_id IS '代管目标租户ID，0表示未代管（平台超管跨租户操作审计）';

-- 2. 索引：按代管目标回溯 + 跨租户操作检索
CREATE INDEX IF NOT EXISTS idx_sys_log_view_tenant_id ON hg_sys_log (view_tenant_id, id);

-- 3. 核对（执行后人工确认）
-- SELECT id, member_id, tenant_id, view_tenant_id, url FROM hg_sys_log
--   WHERE tenant_id = 0 AND view_tenant_id > 0 ORDER BY id DESC LIMIT 20;