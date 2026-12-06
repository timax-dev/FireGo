-- =============================================================
-- 多租户升级 P1 迁移脚本（MySQL 8.x）
-- 配套：docs/多租户升级/实施清单.md §1.1 §1.2 §1.6
-- 特性：可重复执行（CREATE TABLE IF NOT EXISTS + 守卫式加列/加索引 + INSERT IGNORE + WHERE tenant_id=0）
-- 兼容策略：与 PgSQL 版一致，首个租户沿用旧租户ID（租户根部门负责人 member.id）。
-- 注意：MySQL 不支持 ADD COLUMN IF NOT EXISTS，这里用存储过程查 information_schema 实现幂等。
-- =============================================================

-- 1. 租户主数据表
CREATE TABLE IF NOT EXISTS `hg_sys_tenant` (
  `id`         bigint(20)   NOT NULL AUTO_INCREMENT COMMENT '租户ID',
  `name`       varchar(64)  NOT NULL COMMENT '租户名称',
  `code`       varchar(64)  NOT NULL COMMENT '租户编码',
  `status`     tinyint(1)   NOT NULL DEFAULT '1' COMMENT '状态：1启用 2停用',
  `expire_at`  datetime     DEFAULT NULL COMMENT '到期时间，NULL 表示不限',
  `package_id` bigint(20)   NOT NULL DEFAULT '0' COMMENT '套餐ID',
  `domain`     varchar(128) DEFAULT '' COMMENT '独立域名',
  `config`     json         DEFAULT NULL COMMENT '租户扩展配置',
  `remark`     varchar(255) DEFAULT '' COMMENT '备注',
  `created_at` datetime     DEFAULT NULL COMMENT '创建时间',
  `updated_at` datetime     DEFAULT NULL COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_sys_tenant_code` (`code`),
  KEY `idx_sys_tenant_domain` (`domain`),
  KEY `idx_sys_tenant_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='租户';

-- 2. 幂等加列 / 加索引 守卫过程
DROP PROCEDURE IF EXISTS hg_p1_add_col;
DROP PROCEDURE IF EXISTS hg_p1_add_idx;
DELIMITER $$
CREATE PROCEDURE hg_p1_add_col(IN tbl VARCHAR(64), IN col VARCHAR(64), IN ddl VARCHAR(512))
BEGIN
  IF NOT EXISTS (SELECT 1 FROM information_schema.columns
                 WHERE table_schema = DATABASE() AND table_name = tbl AND column_name = col) THEN
    SET @s = CONCAT('ALTER TABLE `', tbl, '` ADD COLUMN ', ddl);
    PREPARE stmt FROM @s; EXECUTE stmt; DEALLOCATE PREPARE stmt;
  END IF;
END$$
CREATE PROCEDURE hg_p1_add_idx(IN tbl VARCHAR(64), IN idx VARCHAR(64), IN cols VARCHAR(255))
BEGIN
  IF NOT EXISTS (SELECT 1 FROM information_schema.statistics
                 WHERE table_schema = DATABASE() AND table_name = tbl AND index_name = idx) THEN
    SET @s = CONCAT('ALTER TABLE `', tbl, '` ADD INDEX `', idx, '` (', cols, ')');
    PREPARE stmt FROM @s; EXECUTE stmt; DEALLOCATE PREPARE stmt;
  END IF;
END$$
DELIMITER ;

CALL hg_p1_add_col('hg_admin_dept',   'tenant_id', '`tenant_id` bigint(20) NOT NULL DEFAULT 0 COMMENT ''租户ID，0为平台'' AFTER `id`');
CALL hg_p1_add_col('hg_admin_member', 'tenant_id', '`tenant_id` bigint(20) NOT NULL DEFAULT 0 COMMENT ''租户ID，0为平台'' AFTER `id`');

-- 3. 回填租户主数据（兼容ID = 租户根部门下最小 member.id；编码 tenant_<deptId>）
INSERT IGNORE INTO `hg_sys_tenant` (`id`, `name`, `code`, `status`, `created_at`, `updated_at`)
SELECT d.leader_id, d.name, CONCAT('tenant_', d.id), 1, NOW(), NOW()
FROM (
  SELECT dept.id, dept.name, MIN(m.id) AS leader_id
  FROM hg_admin_dept dept
  JOIN hg_admin_member m ON m.dept_id = dept.id
  WHERE dept.type = 'tenant'
  GROUP BY dept.id, dept.name
) d
WHERE d.leader_id IS NOT NULL;

-- 4. 回填部门 tenant_id
-- 4.1 租户根部门本身
UPDATE hg_admin_dept d
JOIN hg_sys_tenant t ON t.code = CONCAT('tenant_', d.id)
SET d.tenant_id = t.id
WHERE d.tenant_id = 0 AND d.type = 'tenant';

-- 4.2 租户根部门子树（整词匹配 tr_<id>，避免 tr_102 误配 tr_1020）
UPDATE hg_admin_dept d
JOIN hg_admin_dept root ON CONCAT(' ', d.tree, ' ') LIKE CONCAT('% tr_', root.id, ' %')
JOIN hg_sys_tenant t ON t.code = CONCAT('tenant_', root.id)
SET d.tenant_id = t.id
WHERE d.tenant_id = 0;

-- 5. 回填成员 tenant_id（按所属部门归属）
UPDATE hg_admin_member m
JOIN hg_admin_dept d ON m.dept_id = d.id
SET m.tenant_id = d.tenant_id
WHERE m.tenant_id = 0 AND d.tenant_id > 0;

-- 6. 复合索引（普通索引；唯一性升级待存量核对后另行处理）
CALL hg_p1_add_idx('hg_admin_dept',   'idx_admin_dept_tenant_pid',        '`tenant_id`, `pid`');
CALL hg_p1_add_idx('hg_admin_member', 'idx_admin_member_tenant_dept',     '`tenant_id`, `dept_id`');
CALL hg_p1_add_idx('hg_admin_member', 'idx_admin_member_tenant_username', '`tenant_id`, `username`');
CALL hg_p1_add_idx('hg_admin_member', 'idx_admin_member_tenant_mobile',   '`tenant_id`, `mobile`');

-- 7. 清理守卫过程
DROP PROCEDURE IF EXISTS hg_p1_add_col;
DROP PROCEDURE IF EXISTS hg_p1_add_idx;

-- 8. 核对（执行后人工确认）
-- SELECT id, name, code, status FROM hg_sys_tenant;
-- SELECT tenant_id, count(*) FROM hg_admin_dept   GROUP BY tenant_id ORDER BY tenant_id;
-- SELECT tenant_id, count(*) FROM hg_admin_member GROUP BY tenant_id ORDER BY tenant_id;