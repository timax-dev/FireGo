-- =============================================================
-- p16：模块配置多租户隔离（PostgreSQL）
-- tenant_id=0 为平台默认；tenant_id>0 为对应租户覆盖。
-- 可重复执行：加列、旧唯一索引清理与复合唯一索引均有存在性守卫。
-- =============================================================

ALTER TABLE hg_sys_addons_config
    ADD COLUMN IF NOT EXISTS tenant_id BIGINT NOT NULL DEFAULT 0;

COMMENT ON COLUMN hg_sys_addons_config.tenant_id IS '租户ID，0为平台默认配置';

-- 历史种子中的无租户唯一索引由 PostgreSQL 自动命名；另一名为早期升级环境兼容。
DROP INDEX IF EXISTS hg_sys_addons_config_addon_name_key_idx;
DROP INDEX IF EXISTS uk_sys_addons_config_addon_key;

CREATE UNIQUE INDEX IF NOT EXISTS uk_sys_addons_config_tenant_addon_group_key
    ON hg_sys_addons_config (tenant_id, addon_name, "group", key);
