-- QA1 双面菜单与授权闭环（PostgreSQL，幂等）
-- 平台超管不再看到租户生成演示；租户只保留自身业务，不暴露平台运维/敏感日志。
-- 迁移器已在外层事务中执行，本文件不得再自行 COMMIT。

-- 1. 现有页面的辅助只读接口与可见性保持一致；高危写操作不随页面下放。
UPDATE hg_admin_menu SET permissions = '/dept/list,/dept/view,/dept/treeOption,/dept/maxSort', updated_at = now()
WHERE name = 'org_dept';
UPDATE hg_admin_menu SET permissions = '/provinces/list,/provinces/tree,/provinces/childrenList,/provinces/uniqueId,/provinces/view,/provinces/maxSort', updated_at = now()
WHERE name = 'apply_provinces';
UPDATE hg_admin_menu SET permissions = '/monitor/netOnlineList,/monitor/netOption', updated_at = now()
WHERE name = 'monitor_netconn';
UPDATE hg_admin_menu SET permissions = '/loginLog/list', updated_at = now()
WHERE name = 'login_log';
UPDATE hg_admin_menu SET permissions = '/config/get', updated_at = now()
WHERE name = 'system_config';
UPDATE hg_admin_menu SET permissions = '/dictType/tree,/dictData/list,/config/typeSelect', updated_at = now()
WHERE name = 'system_dict';
UPDATE hg_admin_menu SET permissions = '/member/info,/member/updateProfile,/member/updatePwd,/tenant/info', updated_at = now()
WHERE name = 'home_account';

-- 2. 全平台/租户禁用生成演示菜单及其子树；控制器仍仅属于 /tenant 业务面。
UPDATE hg_admin_menu
SET status = 2, updated_at = now()
WHERE name = 'generateDemo'
   OR tree LIKE '%' || (SELECT 'tr_' || id || ' ' FROM hg_admin_menu WHERE name = 'generateDemo' LIMIT 1) || '%';

-- 3. 从所有租户角色撤销平台运维、开发文档、服务日志和短信记录及其子树。
DELETE FROM hg_admin_role_menu rm
USING hg_admin_role r, hg_admin_menu m
WHERE rm.role_id = r.id AND rm.menu_id = m.id AND r.tenant_id > 0
  AND (m.name IN ('Monitors','monitor_online','monitor_serve_monitor','monitor_netconn','system_cron','system_blacklist','develop_code','develop_ai_code','apidocs','monitor_serve_log','sms_log','generateDemo','permission_menu')
       OR m.tree LIKE '%' || (SELECT 'tr_' || id || ' ' FROM hg_admin_menu WHERE name = 'Monitors' LIMIT 1) || '%'
       OR m.tree LIKE '%' || (SELECT 'tr_' || id || ' ' FROM hg_admin_menu WHERE name = 'monitor_serve_log' LIMIT 1) || '%'
       OR m.tree LIKE '%' || (SELECT 'tr_' || id || ' ' FROM hg_admin_menu WHERE name = 'sms_log' LIMIT 1) || '%'
       OR m.tree LIKE '%' || (SELECT 'tr_' || id || ' ' FROM hg_admin_menu WHERE name = 'generateDemo' LIMIT 1) || '%');

-- 4. 规范租户 8 的自治根角色，保留商家/普通用户为租户内部子角色。
UPDATE hg_admin_role SET pid = 0, level = 1, tree = '', updated_at = now()
WHERE tenant_id = 8 AND key = 'tenant';
UPDATE hg_admin_role child SET pid = root.id, level = 2, tree = 'tr_' || root.id || ' ', updated_at = now()
FROM hg_admin_role root
WHERE child.tenant_id = 8 AND child.key = 'merchant' AND root.tenant_id = 8 AND root.key = 'tenant';
UPDATE hg_admin_role child SET pid = parent.id, level = 3, tree = parent.tree || 'tr_' || parent.id || ' ', updated_at = now()
FROM hg_admin_role parent
WHERE child.tenant_id = 8 AND child.key = 'user' AND parent.tenant_id = 8 AND parent.key = 'merchant';

-- 5. ameng：完整租户业务管理，不授予平台治理/运维菜单。
DELETE FROM hg_admin_role_menu rm USING hg_admin_role r
WHERE rm.role_id = r.id AND r.tenant_id = 8 AND r.key = 'tenant';
INSERT INTO hg_admin_role_menu (role_id, menu_id)
SELECT r.id, m.id FROM hg_admin_role r, hg_admin_menu m
WHERE r.tenant_id = 8 AND r.key = 'tenant' AND m.status = 1 AND m.name IN (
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
ON CONFLICT DO NOTHING;

-- 6. abai：商户只读工作台、附件、个人消息/设置，无组织管理与平台运维。
DELETE FROM hg_admin_role_menu rm USING hg_admin_role r
WHERE rm.role_id = r.id AND r.tenant_id = 8 AND r.key = 'merchant';
INSERT INTO hg_admin_role_menu (role_id, menu_id)
SELECT r.id, m.id FROM hg_admin_role r, hg_admin_menu m
WHERE r.tenant_id = 8 AND r.key = 'merchant' AND m.status = 1 AND m.name IN (
  'Dashboard','dashboard_console','dashboard_workplace','System','apply_attachment','home','home_message','home_account'
)
ON CONFLICT DO NOTHING;

-- 7. asong：普通用户仅工作台、消息和个人设置；附件上传不再对最小权限角色开放。
DELETE FROM hg_admin_role_menu rm USING hg_admin_role r
WHERE rm.role_id = r.id AND r.tenant_id = 8 AND r.key = 'user';
INSERT INTO hg_admin_role_menu (role_id, menu_id)
SELECT r.id, m.id FROM hg_admin_role r, hg_admin_menu m
WHERE r.tenant_id = 8 AND r.key = 'user' AND m.status = 1 AND m.name IN (
  'Dashboard','dashboard_console','dashboard_workplace','home','home_message','home_account'
)
ON CONFLICT DO NOTHING;

-- 由迁移器提交外层事务。
