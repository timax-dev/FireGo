-- QA1 双面菜单与授权闭环（MySQL 8.x，幂等）
-- 与 PostgreSQL 迁移保持相同的语句集，事务由执行器管理。

UPDATE hg_admin_menu SET permissions = '/dept/list,/dept/view,/dept/treeOption,/dept/maxSort', updated_at = NOW()
WHERE name = 'org_dept';
UPDATE hg_admin_menu SET permissions = '/provinces/list,/provinces/tree,/provinces/childrenList,/provinces/uniqueId,/provinces/view,/provinces/maxSort', updated_at = NOW()
WHERE name = 'apply_provinces';
UPDATE hg_admin_menu SET permissions = '/monitor/netOnlineList,/monitor/netOption', updated_at = NOW()
WHERE name = 'monitor_netconn';
UPDATE hg_admin_menu SET permissions = '/loginLog/list', updated_at = NOW()
WHERE name = 'login_log';
UPDATE hg_admin_menu SET permissions = '/config/get', updated_at = NOW()
WHERE name = 'system_config';
UPDATE hg_admin_menu SET permissions = '/dictType/tree,/dictData/list,/config/typeSelect', updated_at = NOW()
WHERE name = 'system_dict';
UPDATE hg_admin_menu SET permissions = '/member/info,/member/updateProfile,/member/updatePwd,/tenant/info', updated_at = NOW()
WHERE name = 'home_account';

UPDATE hg_admin_menu
SET status = 2, updated_at = NOW()
WHERE name = 'generateDemo'
   OR tree LIKE CONCAT('%', (SELECT tree_name FROM (SELECT CONCAT('tr_', id, ' ') AS tree_name FROM hg_admin_menu WHERE name = 'generateDemo' LIMIT 1) AS demo_tree), '%');

DELETE rm FROM hg_admin_role_menu rm
JOIN hg_admin_role r ON rm.role_id = r.id
JOIN hg_admin_menu m ON rm.menu_id = m.id
WHERE r.tenant_id > 0
  AND (m.name IN ('Monitors','monitor_online','monitor_serve_monitor','monitor_netconn','system_cron','system_blacklist','develop_code','develop_ai_code','apidocs','monitor_serve_log','sms_log','generateDemo','permission_menu')
       OR m.tree LIKE CONCAT('%', (SELECT tree_name FROM (SELECT CONCAT('tr_', id, ' ') AS tree_name FROM hg_admin_menu WHERE name = 'Monitors' LIMIT 1) AS monitor_tree), '%')
       OR m.tree LIKE CONCAT('%', (SELECT tree_name FROM (SELECT CONCAT('tr_', id, ' ') AS tree_name FROM hg_admin_menu WHERE name = 'monitor_serve_log' LIMIT 1) AS serve_tree), '%')
       OR m.tree LIKE CONCAT('%', (SELECT tree_name FROM (SELECT CONCAT('tr_', id, ' ') AS tree_name FROM hg_admin_menu WHERE name = 'sms_log' LIMIT 1) AS sms_tree), '%')
       OR m.tree LIKE CONCAT('%', (SELECT tree_name FROM (SELECT CONCAT('tr_', id, ' ') AS tree_name FROM hg_admin_menu WHERE name = 'generateDemo' LIMIT 1) AS demo_tree), '%'));

UPDATE hg_admin_role SET pid = 0, level = 1, tree = '', updated_at = NOW()
WHERE tenant_id = 8 AND `key` = 'tenant';
UPDATE hg_admin_role child JOIN hg_admin_role root ON root.tenant_id = 8 AND root.`key` = 'tenant'
SET child.pid = root.id, child.level = 2, child.tree = CONCAT('tr_', root.id, ' '), child.updated_at = NOW()
WHERE child.tenant_id = 8 AND child.`key` = 'merchant';
UPDATE hg_admin_role child JOIN hg_admin_role parent ON parent.tenant_id = 8 AND parent.`key` = 'merchant'
SET child.pid = parent.id, child.level = 3, child.tree = CONCAT(parent.tree, 'tr_', parent.id, ' '), child.updated_at = NOW()
WHERE child.tenant_id = 8 AND child.`key` = 'user';

DELETE rm FROM hg_admin_role_menu rm JOIN hg_admin_role r ON rm.role_id = r.id
WHERE r.tenant_id = 8 AND r.`key` = 'tenant';
INSERT INTO hg_admin_role_menu (role_id, menu_id)
SELECT r.id, m.id FROM hg_admin_role r CROSS JOIN hg_admin_menu m
WHERE r.tenant_id = 8 AND r.`key` = 'tenant' AND m.status = 1 AND m.name IN (
  'Dashboard','dashboard_console','dashboard_workplace',
  'Org','user','org_user_edit','org_user_delete','org_user_status','member_list','member_reset_pwd',
  'org_dept','dept_edit','dept_delete','dept_status',
  'org_post','post_edit','post_delete','post_status',
  'permission_role','updatePermissions','dataScopeEdit','roleEdit','roleDelete',
  'System','system_config','config_get','config_update',
  'system_dict','dict_data_list','dict_data_edit','dict_data_delete','dict_type_edit','dict_type_delete',
  'apply_notice','noticeMaxSort','noticeDelete','noticeStatus','noticeSwitch','noticeEditNotify','noticeEditNotice','noticeEditLetter','noticeEdit',
  'apply_attachment','uploadFile','apply_provinces','provincesEdit','provincesDelete',
  'Logs','log','login_log','log_view','home','home_message','home_account'
)
ON DUPLICATE KEY UPDATE role_id = VALUES(role_id);

DELETE rm FROM hg_admin_role_menu rm JOIN hg_admin_role r ON rm.role_id = r.id
WHERE r.tenant_id = 8 AND r.`key` = 'merchant';
INSERT INTO hg_admin_role_menu (role_id, menu_id)
SELECT r.id, m.id FROM hg_admin_role r CROSS JOIN hg_admin_menu m
WHERE r.tenant_id = 8 AND r.`key` = 'merchant' AND m.status = 1 AND m.name IN (
  'Dashboard','dashboard_console','dashboard_workplace','System','apply_attachment','home','home_message','home_account'
)
ON DUPLICATE KEY UPDATE role_id = VALUES(role_id);

DELETE rm FROM hg_admin_role_menu rm JOIN hg_admin_role r ON rm.role_id = r.id
WHERE r.tenant_id = 8 AND r.`key` = 'user';
INSERT INTO hg_admin_role_menu (role_id, menu_id)
SELECT r.id, m.id FROM hg_admin_role r CROSS JOIN hg_admin_menu m
WHERE r.tenant_id = 8 AND r.`key` = 'user' AND m.status = 1 AND m.name IN (
  'Dashboard','dashboard_console','dashboard_workplace','home','home_message','home_account'
)
ON DUPLICATE KEY UPDATE role_id = VALUES(role_id);

-- 由迁移器提交。
