-- =============================================================
-- 多租户升级 P1 迁移脚本（PostgreSQL）
-- 配套：docs/多租户升级/实施清单.md §1.1 §1.2 §1.6
-- 特性：可重复执行（IF NOT EXISTS / ON CONFLICT / WHERE tenant_id=0 守卫）
-- 顺序：建表 -> 加列 -> 回填租户主数据 -> 回填部门 -> 回填成员 -> 索引 -> 序列
-- 兼容策略：首个租户主数据沿用旧租户ID（= 租户根部门负责人的 member.id），
--           使存量业务数据（如 hg_addon_hgexample_tenant_order.tenant_id=8）无需改动，
--           且与旧 GetTenantRelation / SaveTenant 行为在 P1->P2 过渡期保持一致。
-- =============================================================

-- 1. 租户主数据表
--    时间列统一使用 timestamptz，与项目其余 37 张表保持一致。
--    不可使用 timestamp（without time zone）：lib/pq 对该类型固定按 UTC 解析，
--    而 gf ORM 写入的是本地墙钟字面量，会使 expire_at 与 gtime.Now() 的比较偏差 +8 小时。
CREATE TABLE IF NOT EXISTS hg_sys_tenant (
  id          bigserial    PRIMARY KEY,
  name        varchar(64)  NOT NULL,
  code        varchar(64)  NOT NULL,
  status      smallint     NOT NULL DEFAULT 1,
  expire_at   timestamptz  DEFAULT NULL,
  package_id  bigint       NOT NULL DEFAULT 0,
  domain      varchar(128) DEFAULT '',
  config      json         DEFAULT NULL,
  remark      varchar(255) DEFAULT '',
  created_at  timestamptz  DEFAULT NULL,
  updated_at  timestamptz  DEFAULT NULL
);
COMMENT ON TABLE  hg_sys_tenant IS '租户';
COMMENT ON COLUMN hg_sys_tenant.id IS '租户ID';
COMMENT ON COLUMN hg_sys_tenant.name IS '租户名称';
COMMENT ON COLUMN hg_sys_tenant.code IS '租户编码';
COMMENT ON COLUMN hg_sys_tenant.status IS '状态：1启用 2停用';
COMMENT ON COLUMN hg_sys_tenant.expire_at IS '到期时间，NULL 表示不限';
COMMENT ON COLUMN hg_sys_tenant.package_id IS '套餐ID';
COMMENT ON COLUMN hg_sys_tenant.domain IS '独立域名';
COMMENT ON COLUMN hg_sys_tenant.config IS '租户扩展配置';
COMMENT ON COLUMN hg_sys_tenant.remark IS '备注';
COMMENT ON COLUMN hg_sys_tenant.created_at IS '创建时间';
COMMENT ON COLUMN hg_sys_tenant.updated_at IS '更新时间';
CREATE UNIQUE INDEX IF NOT EXISTS uk_sys_tenant_code   ON hg_sys_tenant (code);
CREATE INDEX IF NOT EXISTS idx_sys_tenant_domain       ON hg_sys_tenant (domain);
CREATE INDEX IF NOT EXISTS idx_sys_tenant_status       ON hg_sys_tenant (status);

-- 1.1 存量库时间列类型对齐（幂等：仅当仍为 timestamp without time zone 时执行）
--     适用于已按本脚本初版（timestamp）建库的环境。
--     存量值按写入来源分别解释，避免整体平移 8 小时：
--       created_at            <- 第3节 now() 写入，会话时区为 UTC，故按 UTC 解释
--       updated_at / expire_at <- gf ORM 写入的本地墙钟字面量，故按 Asia/Shanghai 解释
--     注意：若在执行本转换前已通过租户管理接口新建过租户，那些行的 created_at
--           同样来自 ORM（本地墙钟），需改用下面注释中的 Asia/Shanghai 分支。
DO $$
BEGIN
  IF EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_schema = 'public'
      AND table_name   = 'hg_sys_tenant'
      AND column_name  = 'created_at'
      AND data_type    = 'timestamp without time zone'
  ) THEN
    ALTER TABLE hg_sys_tenant
      ALTER COLUMN created_at TYPE timestamptz USING created_at AT TIME ZONE 'UTC',
      ALTER COLUMN updated_at TYPE timestamptz USING updated_at AT TIME ZONE 'Asia/Shanghai',
      ALTER COLUMN expire_at  TYPE timestamptz USING expire_at  AT TIME ZONE 'Asia/Shanghai';
    -- 若存量行全部由 ORM 写入（无 now() 种子行），改用：
    -- ALTER TABLE hg_sys_tenant
    --   ALTER COLUMN created_at TYPE timestamptz USING created_at AT TIME ZONE 'Asia/Shanghai',
    --   ALTER COLUMN updated_at TYPE timestamptz USING updated_at AT TIME ZONE 'Asia/Shanghai',
    --   ALTER COLUMN expire_at  TYPE timestamptz USING expire_at  AT TIME ZONE 'Asia/Shanghai';
  END IF;
END $$;

-- 2. 组织与身份表加列
ALTER TABLE hg_admin_dept   ADD COLUMN IF NOT EXISTS tenant_id bigint NOT NULL DEFAULT 0;
ALTER TABLE hg_admin_member ADD COLUMN IF NOT EXISTS tenant_id bigint NOT NULL DEFAULT 0;
COMMENT ON COLUMN hg_admin_dept.tenant_id   IS '租户ID，0为平台';
COMMENT ON COLUMN hg_admin_member.tenant_id IS '租户ID，0为平台';

-- 3. 回填租户主数据：每个 tenant 类型部门 -> 一条租户记录
--    兼容ID = 该部门下最小 member.id（即旧租户负责人）；编码 tenant_<deptId> 作为部门映射键
INSERT INTO hg_sys_tenant (id, name, code, status, created_at, updated_at)
SELECT d.leader_id, d.name, 'tenant_' || d.id, 1, now(), now()
FROM (
  SELECT dept.id, dept.name, MIN(m.id) AS leader_id
  FROM hg_admin_dept dept
  JOIN hg_admin_member m ON m.dept_id = dept.id
  WHERE dept.type = 'tenant'
  GROUP BY dept.id, dept.name
) d
WHERE d.leader_id IS NOT NULL
ON CONFLICT (id) DO NOTHING;

-- 4. 回填部门 tenant_id
-- 4.1 租户根部门本身
UPDATE hg_admin_dept d SET tenant_id = t.id
FROM hg_sys_tenant t
WHERE d.tenant_id = 0 AND d.type = 'tenant' AND t.code = 'tenant_' || d.id;

-- 4.2 租户根部门的子树（tree 形如 "tr_100 tr_102"，用空格包裹做整词匹配，避免 tr_102 误配 tr_1020）
UPDATE hg_admin_dept d SET tenant_id = t.id
FROM hg_sys_tenant t
JOIN hg_admin_dept root ON t.code = 'tenant_' || root.id
WHERE d.tenant_id = 0
  AND (' ' || d.tree || ' ') LIKE '% tr_' || root.id || ' %';

-- 5. 回填成员 tenant_id（按所属部门归属，修正旧 member.tree 回填的遗漏）
UPDATE hg_admin_member m SET tenant_id = d.tenant_id
FROM hg_admin_dept d
WHERE m.dept_id = d.id AND m.tenant_id = 0 AND d.tenant_id > 0;

-- 6. 复合索引（普通索引；唯一性升级待存量核对后另行处理）
CREATE INDEX IF NOT EXISTS idx_admin_dept_tenant_pid        ON hg_admin_dept   (tenant_id, pid);
CREATE INDEX IF NOT EXISTS idx_admin_member_tenant_dept     ON hg_admin_member (tenant_id, dept_id);
CREATE INDEX IF NOT EXISTS idx_admin_member_tenant_username ON hg_admin_member (tenant_id, username);
CREATE INDEX IF NOT EXISTS idx_admin_member_tenant_mobile   ON hg_admin_member (tenant_id, mobile);

-- 7. 重置自增序列，确保新租户ID不与兼容ID冲突
SELECT setval(pg_get_serial_sequence('hg_sys_tenant', 'id'),
              (SELECT COALESCE(MAX(id), 0) + 1 FROM hg_sys_tenant), false);

-- 8. 核对（执行后人工确认）
-- SELECT id, name, code, status FROM hg_sys_tenant;
-- SELECT tenant_id, count(*) FROM hg_admin_dept   GROUP BY tenant_id ORDER BY tenant_id;
-- SELECT tenant_id, count(*) FROM hg_admin_member GROUP BY tenant_id ORDER BY tenant_id;