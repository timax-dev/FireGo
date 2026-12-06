-- =============================================================
-- 多租户升级 P3 迁移脚本（PostgreSQL）
-- 配套：docs/多租户升级/实施清单.md 附录B（P3 表）/ 附录C（平台默认+租户覆盖）/ 附录D（角色）
-- 特性：可重复执行（ADD COLUMN IF NOT EXISTS / CREATE INDEX IF NOT EXISTS / DROP INDEX IF EXISTS
--       / WHERE tenant_id=0 守卫）
-- 顺序：加列 -> 回填 -> 唯一键改造 -> 复合索引
--
-- 范围说明：
--   附录B P3 表（岗位/成员岗位/成员角色/第三方绑定/公告/公告已读/演示业务表）：行级隔离。
--   附录C 表（sys_config / sys_dict_type / sys_dict_data）：tenant_id=0 为平台默认行，
--     租户可建同 key 覆盖行；读取先查租户行、未命中回退平台行（由 P3 租户配置服务实现）。
--   附录D hg_admin_role：加 tenant_id，0 为平台角色。
--     hg_admin_role_menu / hg_admin_role_casbin 不加列，随 role 关联隔离。
--
-- 回填口径（与 P2 一致：歧义保持平台 0）：
--   1) 含 member_id 的关联表：按 hg_admin_member.tenant_id 回填；成员不存在则保持 0。
--   2) 含 created_by 的表：按创建人归属回填；创建人属平台或不存在则保持 0。
--   3) 岗位/角色：按成员实际使用关系反推，仅当使用者唯一对应一个非平台租户时才回填；
--      被平台与租户成员共用、或无人使用的，保持 0（平台共享）。
--   4) 配置/字典：存量全部为平台默认行，保持 0，不做归属推断。
--   5) hg_test_category 无成员锚点，保持 0。
--
-- 唯一键改造（README §7.4/§7.5）：
--   dict_type: UNIQUE(type) -> UNIQUE(tenant_id, type)
--   dict_data: 新增 UNIQUE(tenant_id, type, value)
--   config:    新增 UNIQUE(tenant_id, key)
--   role:      新增 UNIQUE(tenant_id, key)
--   注：member 的 (tenant_id, username/mobile) 保持 P1 建立的普通索引，不升级为唯一索引——
--       存量存在大量空手机号，加唯一约束会直接失败；唯一性继续由应用层 hgorm.IsUnique 保证。
-- =============================================================

-- 1. 加列（统一 bigint NOT NULL DEFAULT 0，与 P1/P2 一致）
ALTER TABLE hg_admin_post            ADD COLUMN IF NOT EXISTS tenant_id bigint NOT NULL DEFAULT 0;
ALTER TABLE hg_admin_member_post     ADD COLUMN IF NOT EXISTS tenant_id bigint NOT NULL DEFAULT 0;
ALTER TABLE hg_admin_member_role     ADD COLUMN IF NOT EXISTS tenant_id bigint NOT NULL DEFAULT 0;
ALTER TABLE hg_admin_oauth           ADD COLUMN IF NOT EXISTS tenant_id bigint NOT NULL DEFAULT 0;
ALTER TABLE hg_admin_notice          ADD COLUMN IF NOT EXISTS tenant_id bigint NOT NULL DEFAULT 0;
ALTER TABLE hg_admin_notice_read     ADD COLUMN IF NOT EXISTS tenant_id bigint NOT NULL DEFAULT 0;
ALTER TABLE hg_addon_hgexample_table ADD COLUMN IF NOT EXISTS tenant_id bigint NOT NULL DEFAULT 0;
ALTER TABLE hg_sys_gen_curd_demo     ADD COLUMN IF NOT EXISTS tenant_id bigint NOT NULL DEFAULT 0;
ALTER TABLE hg_sys_gen_tree_demo     ADD COLUMN IF NOT EXISTS tenant_id bigint NOT NULL DEFAULT 0;
ALTER TABLE hg_test_category         ADD COLUMN IF NOT EXISTS tenant_id bigint NOT NULL DEFAULT 0;
ALTER TABLE hg_sys_config            ADD COLUMN IF NOT EXISTS tenant_id bigint NOT NULL DEFAULT 0;
ALTER TABLE hg_sys_dict_type         ADD COLUMN IF NOT EXISTS tenant_id bigint NOT NULL DEFAULT 0;
ALTER TABLE hg_sys_dict_data         ADD COLUMN IF NOT EXISTS tenant_id bigint NOT NULL DEFAULT 0;
ALTER TABLE hg_admin_role            ADD COLUMN IF NOT EXISTS tenant_id bigint NOT NULL DEFAULT 0;

COMMENT ON COLUMN hg_admin_post.tenant_id            IS '租户ID，0为平台';
COMMENT ON COLUMN hg_admin_member_post.tenant_id     IS '租户ID，0为平台';
COMMENT ON COLUMN hg_admin_member_role.tenant_id     IS '租户ID，0为平台';
COMMENT ON COLUMN hg_admin_oauth.tenant_id           IS '租户ID，0为平台';
COMMENT ON COLUMN hg_admin_notice.tenant_id          IS '租户ID，0为平台公告';
COMMENT ON COLUMN hg_admin_notice_read.tenant_id     IS '租户ID，0为平台';
COMMENT ON COLUMN hg_addon_hgexample_table.tenant_id IS '租户ID，0为平台';
COMMENT ON COLUMN hg_sys_gen_curd_demo.tenant_id     IS '租户ID，0为平台';
COMMENT ON COLUMN hg_sys_gen_tree_demo.tenant_id     IS '租户ID，0为平台';
COMMENT ON COLUMN hg_test_category.tenant_id         IS '租户ID，0为平台';
COMMENT ON COLUMN hg_sys_config.tenant_id            IS '租户ID，0为平台默认配置，租户可建同key覆盖行';
COMMENT ON COLUMN hg_sys_dict_type.tenant_id         IS '租户ID，0为平台默认字典，租户可建同type覆盖行';
COMMENT ON COLUMN hg_sys_dict_data.tenant_id         IS '租户ID，0为平台默认字典数据';
COMMENT ON COLUMN hg_admin_role.tenant_id            IS '租户ID，0为平台角色';

-- 2. 回填：含 member_id 的关联表按成员归属
UPDATE hg_admin_member_post t SET tenant_id = m.tenant_id
FROM hg_admin_member m WHERE t.member_id = m.id AND t.tenant_id = 0 AND m.tenant_id > 0;

UPDATE hg_admin_member_role t SET tenant_id = m.tenant_id
FROM hg_admin_member m WHERE t.member_id = m.id AND t.tenant_id = 0 AND m.tenant_id > 0;

UPDATE hg_admin_oauth t SET tenant_id = m.tenant_id
FROM hg_admin_member m WHERE t.member_id = m.id AND t.tenant_id = 0 AND m.tenant_id > 0;

UPDATE hg_admin_notice_read t SET tenant_id = m.tenant_id
FROM hg_admin_member m WHERE t.member_id = m.id AND t.tenant_id = 0 AND m.tenant_id > 0;

-- 3. 回填：含 created_by 的表按创建人归属
UPDATE hg_admin_notice t SET tenant_id = m.tenant_id
FROM hg_admin_member m WHERE t.created_by = m.id AND t.tenant_id = 0 AND m.tenant_id > 0;

UPDATE hg_sys_gen_curd_demo t SET tenant_id = m.tenant_id
FROM hg_admin_member m WHERE t.created_by = m.id AND t.tenant_id = 0 AND m.tenant_id > 0;

UPDATE hg_sys_gen_tree_demo t SET tenant_id = m.tenant_id
FROM hg_admin_member m WHERE t.created_by = m.id AND t.tenant_id = 0 AND m.tenant_id > 0;

UPDATE hg_addon_hgexample_table t SET tenant_id = m.tenant_id
FROM hg_admin_member m WHERE t.created_by = m.id AND t.tenant_id = 0 AND m.tenant_id > 0;

-- 4. 回填：岗位按使用关系反推，仅当使用者唯一对应一个非平台租户
--    HAVING 同时约束「只有一个不同租户」与「该租户非平台」，
--    因此被平台成员与租户成员共用的岗位不会被错误划归某一租户。
UPDATE hg_admin_post p SET tenant_id = x.tenant_id
FROM (
  SELECT mp.post_id, MIN(m.tenant_id) AS tenant_id
  FROM hg_admin_member_post mp
  JOIN hg_admin_member m ON m.id = mp.member_id
  WHERE mp.post_id > 0
  GROUP BY mp.post_id
  HAVING COUNT(DISTINCT m.tenant_id) = 1 AND MIN(m.tenant_id) > 0
) x
WHERE p.id = x.post_id AND p.tenant_id = 0;

-- 5. 回填：角色按成员实际使用反推，口径同岗位
UPDATE hg_admin_role r SET tenant_id = x.tenant_id
FROM (
  SELECT m.role_id, MIN(m.tenant_id) AS tenant_id
  FROM hg_admin_member m
  WHERE m.role_id > 0
  GROUP BY m.role_id
  HAVING COUNT(DISTINCT m.tenant_id) = 1 AND MIN(m.tenant_id) > 0
) x
WHERE r.id = x.role_id AND r.tenant_id = 0;

-- 6. 唯一键改造：租户内唯一，跨租户可复用同名 key/type
--    角色 key 改为租户内唯一后，casbin 鉴权主体必须带租户维度（见 P3 代码改造），
--    否则不同租户的同名 key 会合并权限造成越权。
DROP INDEX IF EXISTS dict_type_idx;
CREATE UNIQUE INDEX IF NOT EXISTS uk_sys_dict_type_tenant_type      ON hg_sys_dict_type (tenant_id, type);
CREATE UNIQUE INDEX IF NOT EXISTS uk_sys_dict_data_tenant_type_value ON hg_sys_dict_data (tenant_id, type, value);
CREATE UNIQUE INDEX IF NOT EXISTS uk_sys_config_tenant_key          ON hg_sys_config    (tenant_id, key);
CREATE UNIQUE INDEX IF NOT EXISTS uk_admin_role_tenant_key          ON hg_admin_role    (tenant_id, key);

-- 7. 复合索引（tenant_id 前导，覆盖各表主要查询路径）
CREATE INDEX IF NOT EXISTS idx_admin_post_tenant_code        ON hg_admin_post            (tenant_id, code);
CREATE INDEX IF NOT EXISTS idx_admin_post_tenant_status      ON hg_admin_post            (tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_admin_member_post_tenant_member ON hg_admin_member_post   (tenant_id, member_id);
CREATE INDEX IF NOT EXISTS idx_admin_member_post_tenant_post ON hg_admin_member_post     (tenant_id, post_id);
CREATE INDEX IF NOT EXISTS idx_admin_member_role_tenant_member ON hg_admin_member_role   (tenant_id, member_id);
CREATE INDEX IF NOT EXISTS idx_admin_member_role_tenant_role ON hg_admin_member_role     (tenant_id, role_id);
CREATE INDEX IF NOT EXISTS idx_admin_oauth_tenant_member     ON hg_admin_oauth           (tenant_id, member_id);
CREATE INDEX IF NOT EXISTS idx_admin_notice_tenant_status    ON hg_admin_notice          (tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_admin_notice_tenant_creator   ON hg_admin_notice          (tenant_id, created_by);
CREATE INDEX IF NOT EXISTS idx_admin_notice_read_tenant_member ON hg_admin_notice_read   (tenant_id, member_id);
CREATE INDEX IF NOT EXISTS idx_admin_notice_read_tenant_notice ON hg_admin_notice_read   (tenant_id, notice_id);
CREATE INDEX IF NOT EXISTS idx_hgexample_table_tenant_cate   ON hg_addon_hgexample_table (tenant_id, category_id);
CREATE INDEX IF NOT EXISTS idx_gen_curd_demo_tenant_cate     ON hg_sys_gen_curd_demo     (tenant_id, category_id);
CREATE INDEX IF NOT EXISTS idx_gen_tree_demo_tenant_cate     ON hg_sys_gen_tree_demo     (tenant_id, category_id);
CREATE INDEX IF NOT EXISTS idx_test_category_tenant_status   ON hg_test_category         (tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_sys_config_tenant_group       ON hg_sys_config            (tenant_id, "group");
CREATE INDEX IF NOT EXISTS idx_sys_dict_data_tenant_type     ON hg_sys_dict_data         (tenant_id, type);
CREATE INDEX IF NOT EXISTS idx_admin_role_tenant_status      ON hg_admin_role            (tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_admin_role_tenant_pid         ON hg_admin_role            (tenant_id, pid);

-- 8. 核对（执行后人工确认）
-- SELECT 'role' t, tenant_id, count(*) FROM hg_admin_role GROUP BY tenant_id
-- UNION ALL SELECT 'post', tenant_id, count(*) FROM hg_admin_post GROUP BY tenant_id
-- UNION ALL SELECT 'member_post', tenant_id, count(*) FROM hg_admin_member_post GROUP BY tenant_id
-- UNION ALL SELECT 'member_role', tenant_id, count(*) FROM hg_admin_member_role GROUP BY tenant_id
-- UNION ALL SELECT 'notice', tenant_id, count(*) FROM hg_admin_notice GROUP BY tenant_id
-- UNION ALL SELECT 'config', tenant_id, count(*) FROM hg_sys_config GROUP BY tenant_id
-- UNION ALL SELECT 'dict_type', tenant_id, count(*) FROM hg_sys_dict_type GROUP BY tenant_id
-- UNION ALL SELECT 'dict_data', tenant_id, count(*) FROM hg_sys_dict_data GROUP BY tenant_id;