-- =============================================================
-- 多租户升级 P4 迁移脚本（PostgreSQL）
-- 配套：docs/多租户升级/实施清单.md §P4 可观测与运维「日志 Handler 附加 tenant_id」
-- 范围：hg_sys_serve_log（服务日志/异常日志）加 tenant_id，实现租户归属与读隔离。
-- 特性：可重复执行（ADD COLUMN IF NOT EXISTS / COMMENT / CREATE INDEX IF NOT EXISTS）。
-- 回填口径：服务日志无成员锚点，存量保持平台 0；新日志由 global.LoggingServeLogHandler
--   在入队/写库前以 contexts.GetTenantId(ctx) 固化归属（与 P3-6 访问/登录/短信/邮件日志一致）。
-- =============================================================

-- 1. 加列（统一 bigint NOT NULL DEFAULT 0，与 P1/P2/P3 一致）
ALTER TABLE hg_sys_serve_log ADD COLUMN IF NOT EXISTS tenant_id bigint NOT NULL DEFAULT 0;
COMMENT ON COLUMN hg_sys_serve_log.tenant_id IS '租户ID，0为平台';

-- 2. 复合索引（租户维度检索）
CREATE INDEX IF NOT EXISTS idx_sys_serve_log_tenant_id ON hg_sys_serve_log (tenant_id, id);