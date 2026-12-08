-- =============================================================
-- 套餐档案迁移脚本（PostgreSQL）
-- 配套：docs/multi-tenant/06-package.md（A 层：套餐档案 + 租户下拉选择）
-- 范围：新建 hg_sys_package（套餐档案），并向租户表 package_id 提供可选值。
-- 特性：可重复执行（IF NOT EXISTS / ON CONFLICT）。
--
-- 边界说明（重要）：
--   本脚本只建立「套餐档案」（名称/编码/月价/默认时长/状态/排序/备注）。
--   不含计费、账单、支付、权益结算、发票——这些属 Goal 计划 §2.2 明确排除项。
-- =============================================================

CREATE TABLE IF NOT EXISTS hg_sys_package (
    id            BIGSERIAL PRIMARY KEY,
    name          VARCHAR(64)   NOT NULL DEFAULT '',
    code          VARCHAR(64)   NOT NULL DEFAULT '',
    price         NUMERIC(12,2) NOT NULL DEFAULT 0.00,
    duration_days INTEGER       NOT NULL DEFAULT 0,   -- 默认开通天数，0 表示不限期
    member_limit  INTEGER       NOT NULL DEFAULT 0,   -- 成员数上限，0 表示不限（仅展示，暂不校验）
    sort          INTEGER       NOT NULL DEFAULT 0,
    status        SMALLINT      NOT NULL DEFAULT 1,   -- 1启用 2停用
    remark        VARCHAR(255)  DEFAULT '',
    created_by    BIGINT        NOT NULL DEFAULT 0,
    updated_by    BIGINT        NOT NULL DEFAULT 0,
    created_at    timestamptz,
    updated_at    timestamptz,
    deleted_at    timestamptz
);
COMMENT ON TABLE  hg_sys_package IS '系统_套餐档案';
COMMENT ON COLUMN hg_sys_package.id IS '套餐ID';
COMMENT ON COLUMN hg_sys_package.name IS '套餐名称';
COMMENT ON COLUMN hg_sys_package.code IS '套餐编码，唯一';
COMMENT ON COLUMN hg_sys_package.price IS '月价（仅档案，不含计费）';
COMMENT ON COLUMN hg_sys_package.duration_days IS '默认开通天数，0 表示不限期';
COMMENT ON COLUMN hg_sys_package.member_limit IS '成员数上限，0 表示不限（当前仅展示）';
COMMENT ON COLUMN hg_sys_package.sort IS '排序';
COMMENT ON COLUMN hg_sys_package.status IS '状态：1启用 2停用';
COMMENT ON COLUMN hg_sys_package.remark IS '备注';
COMMENT ON COLUMN hg_sys_package.created_at IS '创建时间';
COMMENT ON COLUMN hg_sys_package.updated_at IS '更新时间';
COMMENT ON COLUMN hg_sys_package.deleted_at IS '软删除时间，NULL 表示未删除';

-- 套餐编码全局唯一（平台级主数据，无 tenant_id）
CREATE UNIQUE INDEX IF NOT EXISTS uk_sys_package_code ON hg_sys_package (code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_sys_package_status ON hg_sys_package (status, sort);

-- 内置三个示例套餐（幂等）
INSERT INTO hg_sys_package (name, code, price, duration_days, member_limit, sort, status, remark)
VALUES
    ('体验版', 'trial',   0.00,  30,  5,   1, 1, '内置示例套餐'),
    ('标准版', 'standard',99.00, 365, 50,  2, 1, '内置示例套餐'),
    ('企业版', 'enterprise',299.00, 0, 0,  3, 1, '内置示例套餐（不限期、不限成员）')
ON CONFLICT DO NOTHING;
