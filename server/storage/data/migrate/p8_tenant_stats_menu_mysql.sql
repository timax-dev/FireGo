-- =============================================================
-- 多租户升级 G-09 · 租户统计菜单按钮（MySQL 8.x）
-- 配套：docs/多租户升级/改进计划.md G-09 与 api/admin/tenant/tenant.go
-- 位置：系统设置 -> 租户管理(system_tenant) -> 租户统计 按钮
-- 口径与 PgSQL 版完全一致。
--
-- 前置：须先执行 p1_tenant_menu_mysql.sql 建立 system_tenant 页面。
--
-- 幂等：**逐条按 name 判存在**，可重复执行。
--   ⚠️ 刻意不复用 p1 的「页面已存在就整体跳过」守卫：p1 执行后页面已存在，
--      若照抄该守卫，本增量将永远跳过、按钮补不进去。
--   MySQL 无 DO 块，用存储过程承载判存在与前置校验（与 p3/p4 迁移同风格）。
--
-- 说明：/tenant/stats 走 casbin 权限校验（非 exceptAuth），必须有对应按钮，
--       非超管平台角色才能在「角色管理」中勾选授权。
--       超管(VerifySuperId)自动可见全部菜单；租户角色不授权即天然隐藏，
--       且 logic 层 assertPlatform 兜底拒绝非平台身份（G-04 口径）。
--       hg_admin_menu.name 无唯一约束，去重完全依赖本脚本的判存在逻辑。
-- =============================================================

DROP PROCEDURE IF EXISTS hg_p8_tenant_stats_menu;
DELIMITER $$
CREATE PROCEDURE hg_p8_tenant_stats_menu()
BEGIN
  DECLARE v_page_id BIGINT DEFAULT NULL;
  DECLARE v_tree    VARCHAR(500) DEFAULT NULL;
  DECLARE v_level   INT DEFAULT NULL;
  DECLARE v_now     DATETIME;

  SELECT `id`, `tree`, `level` INTO v_page_id, v_tree, v_level
    FROM `hg_admin_menu` WHERE `name` = 'system_tenant' LIMIT 1;

  IF v_page_id IS NULL THEN
    SIGNAL SQLSTATE '45000'
      SET MESSAGE_TEXT = '未找到租户管理菜单 system_tenant，请先执行 p1_tenant_menu_mysql.sql';
  END IF;

  -- 由页面自身的 tree/level 推导按钮层级，避免硬编码父级在菜单被移动后失效
  SET v_tree  = CONCAT(v_tree, 'tr_', v_page_id, ' ');
  SET v_now   = NOW();

  IF NOT EXISTS (SELECT 1 FROM `hg_admin_menu` WHERE `name` = '/tenant/stats') THEN
    INSERT INTO `hg_admin_menu`
      (`pid`,`level`,`tree`,`title`,`name`,`path`,`icon`,`type`,`redirect`,`permissions`,`permission_name`,
       `component`,`always_show`,`active_menu`,`is_root`,`is_frame`,`frame_src`,`keep_alive`,`hidden`,`affix`,
       `sort`,`remark`,`status`,`created_at`,`updated_at`)
    VALUES
      (v_page_id, v_level + 1, v_tree, '租户统计', '/tenant/stats', '', '', 3, '', '/tenant/stats', '',
       '', 1, '', 0, 0, '', 0, 0, 0,
       90, '租户维度成员数/订单数/附件存储统计（平台端）', 1, v_now, v_now);
  END IF;
END$$
DELIMITER ;

CALL hg_p8_tenant_stats_menu();

DROP PROCEDURE IF EXISTS hg_p8_tenant_stats_menu;