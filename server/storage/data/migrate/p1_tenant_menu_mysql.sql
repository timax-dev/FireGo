-- =============================================================
-- 多租户升级 P1 · 租户管理菜单（MySQL 8.x）
-- 位置：系统设置(2068) -> 租户管理 -> 列表/详情/编辑/删除/状态/导出 按钮
-- 幂等：每行 INSERT ... SELECT ... WHERE NOT EXISTS，可重复执行。
-- 说明：超管自动可见全部菜单；非超管平台角色需在"角色管理"勾选授权；租户角色不授权即隐藏。
-- =============================================================
SET @now := NOW();

-- 菜单页面（type=2）
INSERT INTO `hg_admin_menu`
  (`pid`,`level`,`tree`,`title`,`name`,`path`,`icon`,`type`,`redirect`,`permissions`,`permission_name`,
   `component`,`always_show`,`active_menu`,`is_root`,`is_frame`,`frame_src`,`keep_alive`,`hidden`,`affix`,
   `sort`,`remark`,`status`,`created_at`,`updated_at`)
SELECT 2068,2,'tr_2068 ','租户管理','system_tenant','tenant','',2,'','','',
       '/system/tenant/index',1,'',0,0,'',0,0,0,50,'',1,@now,@now
FROM DUAL
WHERE NOT EXISTS (SELECT 1 FROM `hg_admin_menu` WHERE `name`='system_tenant');

SET @pageId := (SELECT `id` FROM `hg_admin_menu` WHERE `name`='system_tenant' LIMIT 1);
SET @tree := CONCAT('tr_2068 tr_', @pageId, ' ');

-- 菜单按钮（type=3）
INSERT INTO `hg_admin_menu`
  (`pid`,`level`,`tree`,`title`,`name`,`path`,`icon`,`type`,`redirect`,`permissions`,`permission_name`,
   `component`,`always_show`,`active_menu`,`is_root`,`is_frame`,`frame_src`,`keep_alive`,`hidden`,`affix`,
   `sort`,`remark`,`status`,`created_at`,`updated_at`)
SELECT @pageId,3,@tree,'租户列表','/tenant/list','','',3,'','/tenant/list','','',1,'',0,0,'',0,0,0,10,'',1,@now,@now
FROM DUAL WHERE NOT EXISTS (SELECT 1 FROM `hg_admin_menu` WHERE `permissions`='/tenant/list');

INSERT INTO `hg_admin_menu`
  (`pid`,`level`,`tree`,`title`,`name`,`path`,`icon`,`type`,`redirect`,`permissions`,`permission_name`,
   `component`,`always_show`,`active_menu`,`is_root`,`is_frame`,`frame_src`,`keep_alive`,`hidden`,`affix`,
   `sort`,`remark`,`status`,`created_at`,`updated_at`)
SELECT @pageId,3,@tree,'租户详情','/tenant/view','','',3,'','/tenant/view','','',1,'',0,0,'',0,0,0,20,'',1,@now,@now
FROM DUAL WHERE NOT EXISTS (SELECT 1 FROM `hg_admin_menu` WHERE `permissions`='/tenant/view');

INSERT INTO `hg_admin_menu`
  (`pid`,`level`,`tree`,`title`,`name`,`path`,`icon`,`type`,`redirect`,`permissions`,`permission_name`,
   `component`,`always_show`,`active_menu`,`is_root`,`is_frame`,`frame_src`,`keep_alive`,`hidden`,`affix`,
   `sort`,`remark`,`status`,`created_at`,`updated_at`)
SELECT @pageId,3,@tree,'编辑租户','/tenant/edit','','',3,'','/tenant/edit','','',1,'',0,0,'',0,0,0,30,'',1,@now,@now
FROM DUAL WHERE NOT EXISTS (SELECT 1 FROM `hg_admin_menu` WHERE `permissions`='/tenant/edit');

INSERT INTO `hg_admin_menu`
  (`pid`,`level`,`tree`,`title`,`name`,`path`,`icon`,`type`,`redirect`,`permissions`,`permission_name`,
   `component`,`always_show`,`active_menu`,`is_root`,`is_frame`,`frame_src`,`keep_alive`,`hidden`,`affix`,
   `sort`,`remark`,`status`,`created_at`,`updated_at`)
SELECT @pageId,3,@tree,'删除租户','/tenant/delete','','',3,'','/tenant/delete','','',1,'',0,0,'',0,0,0,40,'',1,@now,@now
FROM DUAL WHERE NOT EXISTS (SELECT 1 FROM `hg_admin_menu` WHERE `permissions`='/tenant/delete');

INSERT INTO `hg_admin_menu`
  (`pid`,`level`,`tree`,`title`,`name`,`path`,`icon`,`type`,`redirect`,`permissions`,`permission_name`,
   `component`,`always_show`,`active_menu`,`is_root`,`is_frame`,`frame_src`,`keep_alive`,`hidden`,`affix`,
   `sort`,`remark`,`status`,`created_at`,`updated_at`)
SELECT @pageId,3,@tree,'修改状态','/tenant/status','','',3,'','/tenant/status','','',1,'',0,0,'',0,0,0,50,'',1,@now,@now
FROM DUAL WHERE NOT EXISTS (SELECT 1 FROM `hg_admin_menu` WHERE `permissions`='/tenant/status');

INSERT INTO `hg_admin_menu`
  (`pid`,`level`,`tree`,`title`,`name`,`path`,`icon`,`type`,`redirect`,`permissions`,`permission_name`,
   `component`,`always_show`,`active_menu`,`is_root`,`is_frame`,`frame_src`,`keep_alive`,`hidden`,`affix`,
   `sort`,`remark`,`status`,`created_at`,`updated_at`)
SELECT @pageId,3,@tree,'导出租户','/tenant/export','','',3,'','/tenant/export','','',1,'',0,0,'',0,0,0,60,'',1,@now,@now
FROM DUAL WHERE NOT EXISTS (SELECT 1 FROM `hg_admin_menu` WHERE `permissions`='/tenant/export');