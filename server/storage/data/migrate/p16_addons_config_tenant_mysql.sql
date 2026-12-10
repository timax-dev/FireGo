-- =============================================================
-- p16：模块配置多租户隔离（MySQL 8.x）
-- tenant_id=0 为平台默认；tenant_id>0 为对应租户覆盖。
-- MySQL 不支持 ADD COLUMN IF NOT EXISTS，使用 information_schema 守卫实现幂等。
-- =============================================================

DROP PROCEDURE IF EXISTS hg_p16_add_addons_config_tenant;
DROP PROCEDURE IF EXISTS hg_p16_drop_addons_config_index;
DROP PROCEDURE IF EXISTS hg_p16_add_addons_config_index;
DELIMITER $$
CREATE PROCEDURE hg_p16_add_addons_config_tenant()
BEGIN
  IF NOT EXISTS (SELECT 1 FROM information_schema.columns
                 WHERE table_schema = DATABASE() AND table_name = 'hg_sys_addons_config' AND column_name = 'tenant_id') THEN
    ALTER TABLE hg_sys_addons_config
      ADD COLUMN `tenant_id` BIGINT NOT NULL DEFAULT 0 COMMENT '租户ID，0为平台默认配置' AFTER `id`;
  END IF;
END$$
CREATE PROCEDURE hg_p16_drop_addons_config_index(IN idx VARCHAR(64))
BEGIN
  IF EXISTS (SELECT 1 FROM information_schema.statistics
             WHERE table_schema = DATABASE() AND table_name = 'hg_sys_addons_config' AND index_name = idx) THEN
    SET @s = CONCAT('ALTER TABLE `hg_sys_addons_config` DROP INDEX `', idx, '`');
    PREPARE stmt FROM @s; EXECUTE stmt; DEALLOCATE PREPARE stmt;
  END IF;
END$$
CREATE PROCEDURE hg_p16_add_addons_config_index()
BEGIN
  IF NOT EXISTS (SELECT 1 FROM information_schema.statistics
                 WHERE table_schema = DATABASE() AND table_name = 'hg_sys_addons_config'
                   AND index_name = 'uk_sys_addons_config_tenant_addon_group_key') THEN
    ALTER TABLE hg_sys_addons_config
      ADD UNIQUE INDEX `uk_sys_addons_config_tenant_addon_group_key` (`tenant_id`, `addon_name`, `group`, `key`);
  END IF;
END$$
DELIMITER ;

CALL hg_p16_add_addons_config_tenant();
CALL hg_p16_drop_addons_config_index('addon_name_2');
CALL hg_p16_drop_addons_config_index('uk_sys_addons_config_addon_key');
CALL hg_p16_add_addons_config_index();

DROP PROCEDURE IF EXISTS hg_p16_add_addons_config_tenant;
DROP PROCEDURE IF EXISTS hg_p16_drop_addons_config_index;
DROP PROCEDURE IF EXISTS hg_p16_add_addons_config_index;
