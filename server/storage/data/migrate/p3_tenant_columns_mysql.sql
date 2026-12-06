-- =============================================================
-- 多租户升级 P3 迁移脚本（MySQL 8.x）
-- 配套：docs/多租户升级/实施清单.md 附录B（P3 表）/ 附录C（平台默认+租户覆盖）/ 附录D（角色）
-- 特性：可重复执行（守卫式加列/加索引/删索引 + WHERE tenant_id=0 守卫）
-- 顺序：加列 -> 回填 -> 唯一键改造 -> 复合索引
-- 口径与 PgSQL 版完全一致：
--   关联表按 member_id 归属、含 created_by 的表按创建人归属；
--   岗位/角色按使用关系反推，仅当使用者唯一对应一个非平台租户时才回填，共用或无人使用保持 0；
--   配置/字典存量全部为平台默认行保持 0；hg_test_category 无成员锚点保持 0。
-- 注意：MySQL 不支持 ADD COLUMN IF NOT EXISTS，用存储过程查 information_schema 实现幂等。
--   hg_admin_member_post / hg_admin_member_role 无 id 列，加列位置用 AFTER member_id。
-- =============================================================

-- 1. 幂等加列 / 加索引 / 加唯一索引 / 删索引 守卫过程
DROP PROCEDURE IF EXISTS hg_p3_add_col;
DROP PROCEDURE IF EXISTS hg_p3_add_idx;
DROP PROCEDURE IF EXISTS hg_p3_add_uniq;
DROP PROCEDURE IF EXISTS hg_p3_drop_idx;
DELIMITER $$
CREATE PROCEDURE hg_p3_add_col(IN tbl VARCHAR(64), IN col VARCHAR(64), IN ddl VARCHAR(512))
BEGIN
  IF NOT EXISTS (SELECT 1 FROM information_schema.columns
                 WHERE table_schema = DATABASE() AND table_name = tbl AND column_name = col) THEN
    SET @s = CONCAT('ALTER TABLE `', tbl, '` ADD COLUMN ', ddl);
    PREPARE stmt FROM @s; EXECUTE stmt; DEALLOCATE PREPARE stmt;
  END IF;
END$$
CREATE PROCEDURE hg_p3_add_idx(IN tbl VARCHAR(64), IN idx VARCHAR(64), IN cols VARCHAR(255))
BEGIN
  IF NOT EXISTS (SELECT 1 FROM information_schema.statistics
                 WHERE table_schema = DATABASE() AND table_name = tbl AND index_name = idx) THEN
    SET @s = CONCAT('ALTER TABLE `', tbl, '` ADD INDEX `', idx, '` (', cols, ')');
    PREPARE stmt FROM @s; EXECUTE stmt; DEALLOCATE PREPARE stmt;
  END IF;
END$$
CREATE PROCEDURE hg_p3_add_uniq(IN tbl VARCHAR(64), IN idx VARCHAR(64), IN cols VARCHAR(255))
BEGIN
  IF NOT EXISTS (SELECT 1 FROM information_schema.statistics
                 WHERE table_schema = DATABASE() AND table_name = tbl AND index_name = idx) THEN
    SET @s = CONCAT('ALTER TABLE `', tbl, '` ADD UNIQUE INDEX `', idx, '` (', cols, ')');
    PREPARE stmt FROM @s; EXECUTE stmt; DEALLOCATE PREPARE stmt;
  END IF;
END$$
CREATE PROCEDURE hg_p3_drop_idx(IN tbl VARCHAR(64), IN idx VARCHAR(64))
BEGIN
  IF EXISTS (SELECT 1 FROM information_schema.statistics
             WHERE table_schema = DATABASE() AND table_name = tbl AND index_name = idx) THEN
    SET @s = CONCAT('ALTER TABLE `', tbl, '` DROP INDEX `', idx, '`');
    PREPARE stmt FROM @s; EXECUTE stmt; DEALLOCATE PREPARE stmt;
  END IF;
END$$
DELIMITER ;

-- 2. 加列
CALL hg_p3_add_col('hg_admin_post',            'tenant_id', '`tenant_id` bigint(20) NOT NULL DEFAULT 0 COMMENT ''租户ID，0为平台'' AFTER `id`');
CALL hg_p3_add_col('hg_admin_member_post',     'tenant_id', '`tenant_id` bigint(20) NOT NULL DEFAULT 0 COMMENT ''租户ID，0为平台'' AFTER `member_id`');
CALL hg_p3_add_col('hg_admin_member_role',     'tenant_id', '`tenant_id` bigint(20) NOT NULL DEFAULT 0 COMMENT ''租户ID，0为平台'' AFTER `member_id`');
CALL hg_p3_add_col('hg_admin_oauth',           'tenant_id', '`tenant_id` bigint(20) NOT NULL DEFAULT 0 COMMENT ''租户ID，0为平台'' AFTER `id`');
CALL hg_p3_add_col('hg_admin_notice',          'tenant_id', '`tenant_id` bigint(20) NOT NULL DEFAULT 0 COMMENT ''租户ID，0为平台公告'' AFTER `id`');
CALL hg_p3_add_col('hg_admin_notice_read',     'tenant_id', '`tenant_id` bigint(20) NOT NULL DEFAULT 0 COMMENT ''租户ID，0为平台'' AFTER `id`');
CALL hg_p3_add_col('hg_addon_hgexample_table', 'tenant_id', '`tenant_id` bigint(20) NOT NULL DEFAULT 0 COMMENT ''租户ID，0为平台'' AFTER `id`');
CALL hg_p3_add_col('hg_sys_gen_curd_demo',     'tenant_id', '`tenant_id` bigint(20) NOT NULL DEFAULT 0 COMMENT ''租户ID，0为平台'' AFTER `id`');
CALL hg_p3_add_col('hg_sys_gen_tree_demo',     'tenant_id', '`tenant_id` bigint(20) NOT NULL DEFAULT 0 COMMENT ''租户ID，0为平台'' AFTER `id`');
CALL hg_p3_add_col('hg_test_category',         'tenant_id', '`tenant_id` bigint(20) NOT NULL DEFAULT 0 COMMENT ''租户ID，0为平台'' AFTER `id`');
CALL hg_p3_add_col('hg_sys_config',            'tenant_id', '`tenant_id` bigint(20) NOT NULL DEFAULT 0 COMMENT ''租户ID，0为平台默认配置'' AFTER `id`');
CALL hg_p3_add_col('hg_sys_dict_type',         'tenant_id', '`tenant_id` bigint(20) NOT NULL DEFAULT 0 COMMENT ''租户ID，0为平台默认字典'' AFTER `id`');
CALL hg_p3_add_col('hg_sys_dict_data',         'tenant_id', '`tenant_id` bigint(20) NOT NULL DEFAULT 0 COMMENT ''租户ID，0为平台默认字典数据'' AFTER `id`');
CALL hg_p3_add_col('hg_admin_role',            'tenant_id', '`tenant_id` bigint(20) NOT NULL DEFAULT 0 COMMENT ''租户ID，0为平台角色'' AFTER `id`');

-- 3. 回填：含 member_id 的关联表按成员归属
UPDATE hg_admin_member_post t JOIN hg_admin_member m ON t.member_id = m.id
SET t.tenant_id = m.tenant_id WHERE t.tenant_id = 0 AND m.tenant_id > 0;

UPDATE hg_admin_member_role t JOIN hg_admin_member m ON t.member_id = m.id
SET t.tenant_id = m.tenant_id WHERE t.tenant_id = 0 AND m.tenant_id > 0;

UPDATE hg_admin_oauth t JOIN hg_admin_member m ON t.member_id = m.id
SET t.tenant_id = m.tenant_id WHERE t.tenant_id = 0 AND m.tenant_id > 0;

UPDATE hg_admin_notice_read t JOIN hg_admin_member m ON t.member_id = m.id
SET t.tenant_id = m.tenant_id WHERE t.tenant_id = 0 AND m.tenant_id > 0;

-- 4. 回填：含 created_by 的表按创建人归属
UPDATE hg_admin_notice t JOIN hg_admin_member m ON t.created_by = m.id
SET t.tenant_id = m.tenant_id WHERE t.tenant_id = 0 AND m.tenant_id > 0;

UPDATE hg_sys_gen_curd_demo t JOIN hg_admin_member m ON t.created_by = m.id
SET t.tenant_id = m.tenant_id WHERE t.tenant_id = 0 AND m.tenant_id > 0;

UPDATE hg_sys_gen_tree_demo t JOIN hg_admin_member m ON t.created_by = m.id
SET t.tenant_id = m.tenant_id WHERE t.tenant_id = 0 AND m.tenant_id > 0;

UPDATE hg_addon_hgexample_table t JOIN hg_admin_member m ON t.created_by = m.id
SET t.tenant_id = m.tenant_id WHERE t.tenant_id = 0 AND m.tenant_id > 0;

-- 5. 回填：岗位按使用关系反推，仅当使用者唯一对应一个非平台租户
UPDATE hg_admin_post p JOIN (
  SELECT mp.post_id, MIN(m.tenant_id) AS tenant_id
  FROM hg_admin_member_post mp
  JOIN hg_admin_member m ON m.id = mp.member_id
  WHERE mp.post_id > 0
  GROUP BY mp.post_id
  HAVING COUNT(DISTINCT m.tenant_id) = 1 AND MIN(m.tenant_id) > 0
) x ON p.id = x.post_id
SET p.tenant_id = x.tenant_id WHERE p.tenant_id = 0;

-- 6. 回填：角色按成员实际使用反推，口径同岗位
UPDATE hg_admin_role r JOIN (
  SELECT m.role_id, MIN(m.tenant_id) AS tenant_id
  FROM hg_admin_member m
  WHERE m.role_id > 0
  GROUP BY m.role_id
  HAVING COUNT(DISTINCT m.tenant_id) = 1 AND MIN(m.tenant_id) > 0
) x ON r.id = x.role_id
SET r.tenant_id = x.tenant_id WHERE r.tenant_id = 0;

-- 7. 唯一键改造：租户内唯一，跨租户可复用同名 key/type
--    角色 key 改为租户内唯一后，casbin 鉴权主体必须带租户维度（见 P3 代码改造）。
CALL hg_p3_drop_idx('hg_sys_dict_type', 'dict_type_idx');
CALL hg_p3_add_uniq('hg_sys_dict_type', 'uk_sys_dict_type_tenant_type',       '`tenant_id`, `type`');
CALL hg_p3_add_uniq('hg_sys_dict_data', 'uk_sys_dict_data_tenant_type_value', '`tenant_id`, `type`, `value`');
CALL hg_p3_add_uniq('hg_sys_config',    'uk_sys_config_tenant_key',           '`tenant_id`, `key`');
CALL hg_p3_add_uniq('hg_admin_role',    'uk_admin_role_tenant_key',           '`tenant_id`, `key`');

-- 8. 复合索引（tenant_id 前导）
CALL hg_p3_add_idx('hg_admin_post',            'idx_admin_post_tenant_code',          '`tenant_id`, `code`');
CALL hg_p3_add_idx('hg_admin_post',            'idx_admin_post_tenant_status',        '`tenant_id`, `status`');
CALL hg_p3_add_idx('hg_admin_member_post',     'idx_admin_member_post_tenant_member', '`tenant_id`, `member_id`');
CALL hg_p3_add_idx('hg_admin_member_post',     'idx_admin_member_post_tenant_post',   '`tenant_id`, `post_id`');
CALL hg_p3_add_idx('hg_admin_member_role',     'idx_admin_member_role_tenant_member', '`tenant_id`, `member_id`');
CALL hg_p3_add_idx('hg_admin_member_role',     'idx_admin_member_role_tenant_role',   '`tenant_id`, `role_id`');
CALL hg_p3_add_idx('hg_admin_oauth',           'idx_admin_oauth_tenant_member',       '`tenant_id`, `member_id`');
CALL hg_p3_add_idx('hg_admin_notice',          'idx_admin_notice_tenant_status',      '`tenant_id`, `status`');
CALL hg_p3_add_idx('hg_admin_notice',          'idx_admin_notice_tenant_creator',     '`tenant_id`, `created_by`');
CALL hg_p3_add_idx('hg_admin_notice_read',     'idx_admin_notice_read_tenant_member', '`tenant_id`, `member_id`');
CALL hg_p3_add_idx('hg_admin_notice_read',     'idx_admin_notice_read_tenant_notice', '`tenant_id`, `notice_id`');
CALL hg_p3_add_idx('hg_addon_hgexample_table', 'idx_hgexample_table_tenant_cate',     '`tenant_id`, `category_id`');
CALL hg_p3_add_idx('hg_sys_gen_curd_demo',     'idx_gen_curd_demo_tenant_cate',       '`tenant_id`, `category_id`');
CALL hg_p3_add_idx('hg_sys_gen_tree_demo',     'idx_gen_tree_demo_tenant_cate',       '`tenant_id`, `category_id`');
CALL hg_p3_add_idx('hg_test_category',         'idx_test_category_tenant_status',     '`tenant_id`, `status`');
CALL hg_p3_add_idx('hg_sys_config',            'idx_sys_config_tenant_group',         '`tenant_id`, `group`');
CALL hg_p3_add_idx('hg_sys_dict_data',         'idx_sys_dict_data_tenant_type',       '`tenant_id`, `type`');
CALL hg_p3_add_idx('hg_admin_role',            'idx_admin_role_tenant_status',        '`tenant_id`, `status`');
CALL hg_p3_add_idx('hg_admin_role',            'idx_admin_role_tenant_pid',           '`tenant_id`, `pid`');

-- 9. 清理守卫过程
DROP PROCEDURE IF EXISTS hg_p3_add_col;
DROP PROCEDURE IF EXISTS hg_p3_add_idx;
DROP PROCEDURE IF EXISTS hg_p3_add_uniq;
DROP PROCEDURE IF EXISTS hg_p3_drop_idx;