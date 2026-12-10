-- =============================================================
-- p21：补齐后台导航菜单 icon（PostgreSQL）
-- 范围：type=1 目录 + type=2 菜单（type=3 按钮不参与侧边栏渲染）
-- 幂等：只填充空 icon；未登记的新菜单统一使用 AppstoreOutlined 兜底。
-- =============================================================

UPDATE hg_admin_menu
SET icon = CASE name
    WHEN 'system_config' THEN 'SettingOutlined'
    WHEN 'monitor_online' THEN 'TeamOutlined'
    WHEN 'hgexample' THEN 'AppstoreOutlined'
    WHEN 'creditsLogIndex' THEN 'AccountBookOutlined'
    WHEN 'system_tenant' THEN 'TeamOutlined'
    WHEN 'dashboard_console' THEN 'DashboardOutlined'
    WHEN 'system_dict' THEN 'BookOutlined'
    WHEN 'monitor_serve_monitor' THEN 'DashboardOutlined'
    WHEN 'asset_recharge' THEN 'WalletOutlined'
    WHEN '/package' THEN 'GiftOutlined'
    WHEN 'apply_notice' THEN 'NotificationOutlined'
    WHEN 'asset_cash' THEN 'MoneyCollectOutlined'
    WHEN 'monitor_netconn' THEN 'ApiOutlined'
    WHEN 'system_module' THEN 'AppstoreAddOutlined'
    WHEN 'dashboard_workplace' THEN 'DesktopOutlined'
    WHEN 'user' THEN 'UserOutlined'
    WHEN 'system_cron' THEN 'ClockCircleOutlined'
    WHEN 'apply_attachment' THEN 'PaperClipOutlined'
    WHEN 'org_dept' THEN 'ApartmentOutlined'
    WHEN 'system_blacklist' THEN 'StopOutlined'
    WHEN 'apply_provinces' THEN 'EnvironmentOutlined'
    WHEN 'org_post' THEN 'IdcardOutlined'
    WHEN 'Logs' THEN 'FileTextOutlined'
    WHEN 'develop_code' THEN 'CodeOutlined'
    WHEN 'develop_code_deploy' THEN 'SettingOutlined'
    WHEN 'permission_role' THEN 'SafetyCertificateOutlined'
    WHEN 'develop_ai_code' THEN 'RobotOutlined'
    WHEN 'permission_menu' THEN 'MenuOutlined'
    WHEN 'apidocs' THEN 'ApiOutlined'
    WHEN 'generateDemo' THEN 'ExperimentOutlined'
    WHEN 'hgexample_portal' THEN 'HomeOutlined'
    WHEN 'hgexample_config' THEN 'SettingOutlined'
    WHEN 'home_account' THEN 'UserOutlined'
    WHEN 'log' THEN 'FileSearchOutlined'
    WHEN 'hgexample_table_index' THEN 'TableOutlined'
    WHEN 'curdDemo' THEN 'TableOutlined'
    WHEN 'table_view' THEN 'EyeOutlined'
    WHEN 'log_view' THEN 'EyeOutlined'
    WHEN '/addons/hgexample/table/tree' THEN 'ApartmentOutlined'
    WHEN 'login_log' THEN 'LoginOutlined'
    WHEN 'home_message' THEN 'MessageOutlined'
    WHEN 'develop_addons' THEN 'AppstoreAddOutlined'
    WHEN 'monitor_serve_log' THEN 'BugOutlined'
    WHEN 'sms_log' THEN 'MessageOutlined'
    WHEN 'normalTreeDemo' THEN 'ApartmentOutlined'
    WHEN 'tenantOrder' THEN 'TeamOutlined'
    WHEN 'optionTreeDemo' THEN 'BranchesOutlined'
    WHEN 'hgexample_comp' THEN 'BuildOutlined'
    WHEN 'testCategory' THEN 'TagsOutlined'
    WHEN 'https://github.com/bufanyun/hotgo/tree/v2.0/docs/guide-zh-CN' THEN 'ReadOutlined'
    ELSE icon
END,
updated_at = now()
WHERE type IN (1, 2)
  AND coalesce(icon, '') = '';

UPDATE hg_admin_menu
SET icon = 'AppstoreOutlined', updated_at = now()
WHERE type IN (1, 2)
  AND coalesce(icon, '') = '';
