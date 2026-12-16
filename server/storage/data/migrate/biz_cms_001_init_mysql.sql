-- ============================================================================
-- FireGo 政务 CMS 插件：栏目树、文章、网站配置与发布审批策略（MySQL，幂等）
-- 事务由外层迁移器管理，本文件不得再自行 COMMIT。
-- ============================================================================

CREATE TABLE IF NOT EXISTS hg_cms_menu (
    id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    tenant_id BIGINT NOT NULL DEFAULT 0,
    pid BIGINT NOT NULL DEFAULT 0,
    level INT NOT NULL DEFAULT 1,
    tree VARCHAR(512) NOT NULL DEFAULT '',
    name VARCHAR(100) NOT NULL DEFAULT '',
    code VARCHAR(100) NOT NULL DEFAULT '',
    menu_type TINYINT NOT NULL DEFAULT 1,
    link_url VARCHAR(500) NOT NULL DEFAULT '',
    icon VARCHAR(100) NOT NULL DEFAULT '',
    need_approval TINYINT NOT NULL DEFAULT 0,
    approval_flow_key VARCHAR(100) NOT NULL DEFAULT '',
    show_in_nav TINYINT NOT NULL DEFAULT 1,
    sort INT NOT NULL DEFAULT 0,
    status TINYINT NOT NULL DEFAULT 1,
    remark VARCHAR(500) NOT NULL DEFAULT '',
    created_by BIGINT NOT NULL DEFAULT 0,
    updated_by BIGINT NOT NULL DEFAULT 0,
    deleted_by BIGINT NOT NULL DEFAULT 0,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    deleted_at DATETIME(3) NULL DEFAULT NULL,
    active_key TINYINT GENERATED ALWAYS AS (IF(deleted_at IS NULL, 1, NULL)) STORED,
    UNIQUE KEY uk_hg_cms_menu_tenant_code (tenant_id, code, active_key),
    KEY idx_hg_cms_menu_tenant_pid (tenant_id, pid)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='政务CMS栏目';

CREATE TABLE IF NOT EXISTS hg_cms_article (
    id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    tenant_id BIGINT NOT NULL DEFAULT 0,
    menu_id BIGINT NOT NULL DEFAULT 0,
    title VARCHAR(200) NOT NULL DEFAULT '',
    subtitle VARCHAR(200) NOT NULL DEFAULT '',
    summary VARCHAR(500) NOT NULL DEFAULT '',
    cover_image VARCHAR(500) NOT NULL DEFAULT '',
    author VARCHAR(100) NOT NULL DEFAULT '',
    source VARCHAR(200) NOT NULL DEFAULT '',
    content MEDIUMTEXT NOT NULL,
    attachments MEDIUMTEXT NOT NULL,
    is_top TINYINT NOT NULL DEFAULT 0,
    is_recommend TINYINT NOT NULL DEFAULT 0,
    publish_status VARCHAR(20) NOT NULL DEFAULT 'draft',
    approval_instance_id VARCHAR(64) NOT NULL DEFAULT '',
    approval_flow_key VARCHAR(100) NOT NULL DEFAULT '',
    approval_comment VARCHAR(500) NOT NULL DEFAULT '',
    published_at DATETIME(3) NULL DEFAULT NULL,
    published_by BIGINT NOT NULL DEFAULT 0,
    view_count BIGINT NOT NULL DEFAULT 0,
    sort INT NOT NULL DEFAULT 0,
    created_by BIGINT NOT NULL DEFAULT 0,
    updated_by BIGINT NOT NULL DEFAULT 0,
    deleted_by BIGINT NOT NULL DEFAULT 0,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    deleted_at DATETIME(3) NULL DEFAULT NULL,
    KEY idx_hg_cms_article_tenant_menu (tenant_id, menu_id),
    KEY idx_hg_cms_article_tenant_status (tenant_id, publish_status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='政务CMS文章';

INSERT INTO hg_sys_addons_config (tenant_id, addon_name, `group`, name, type, `key`, value, default_value, sort, tip, is_default, status, created_at, updated_at)
SELECT 0, 'cms', 'site', '网站名称', 'string', 'cmsSiteName', '政务门户网站', '政务门户网站', 10, '', 1, 1, now(), now()
FROM DUAL WHERE NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_sys_addons_config) x WHERE x.tenant_id = 0 AND x.addon_name = 'cms' AND x.`group` = 'site' AND x.`key` = 'cmsSiteName');
INSERT INTO hg_sys_addons_config (tenant_id, addon_name, `group`, name, type, `key`, value, default_value, sort, tip, is_default, status, created_at, updated_at)
SELECT 0, 'cms', 'site', '网站Logo', 'string', 'cmsSiteLogo', '', '', 20, '', 1, 1, now(), now()
FROM DUAL WHERE NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_sys_addons_config) x WHERE x.tenant_id = 0 AND x.addon_name = 'cms' AND x.`group` = 'site' AND x.`key` = 'cmsSiteLogo');
INSERT INTO hg_sys_addons_config (tenant_id, addon_name, `group`, name, type, `key`, value, default_value, sort, tip, is_default, status, created_at, updated_at)
SELECT 0, 'cms', 'site', '主办单位', 'string', 'cmsGovUnit', '', '', 30, '', 1, 1, now(), now()
FROM DUAL WHERE NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_sys_addons_config) x WHERE x.tenant_id = 0 AND x.addon_name = 'cms' AND x.`group` = 'site' AND x.`key` = 'cmsGovUnit');
INSERT INTO hg_sys_addons_config (tenant_id, addon_name, `group`, name, type, `key`, value, default_value, sort, tip, is_default, status, created_at, updated_at)
SELECT 0, 'cms', 'site', '政务编码', 'string', 'cmsGovCode', '', '', 40, '', 1, 1, now(), now()
FROM DUAL WHERE NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_sys_addons_config) x WHERE x.tenant_id = 0 AND x.addon_name = 'cms' AND x.`group` = 'site' AND x.`key` = 'cmsGovCode');
INSERT INTO hg_sys_addons_config (tenant_id, addon_name, `group`, name, type, `key`, value, default_value, sort, tip, is_default, status, created_at, updated_at)
SELECT 0, 'cms', 'site', 'ICP备案号', 'string', 'cmsIcpNo', '', '', 50, '', 1, 1, now(), now()
FROM DUAL WHERE NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_sys_addons_config) x WHERE x.tenant_id = 0 AND x.addon_name = 'cms' AND x.`group` = 'site' AND x.`key` = 'cmsIcpNo');
INSERT INTO hg_sys_addons_config (tenant_id, addon_name, `group`, name, type, `key`, value, default_value, sort, tip, is_default, status, created_at, updated_at)
SELECT 0, 'cms', 'site', '联系电话', 'string', 'cmsContactPhone', '', '', 60, '', 1, 1, now(), now()
FROM DUAL WHERE NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_sys_addons_config) x WHERE x.tenant_id = 0 AND x.addon_name = 'cms' AND x.`group` = 'site' AND x.`key` = 'cmsContactPhone');
INSERT INTO hg_sys_addons_config (tenant_id, addon_name, `group`, name, type, `key`, value, default_value, sort, tip, is_default, status, created_at, updated_at)
SELECT 0, 'cms', 'site', '页脚文字', 'string', 'cmsFooterText', '', '', 70, '', 1, 1, now(), now()
FROM DUAL WHERE NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_sys_addons_config) x WHERE x.tenant_id = 0 AND x.addon_name = 'cms' AND x.`group` = 'site' AND x.`key` = 'cmsFooterText');
INSERT INTO hg_sys_addons_config (tenant_id, addon_name, `group`, name, type, `key`, value, default_value, sort, tip, is_default, status, created_at, updated_at)
SELECT 0, 'cms', 'site', '网站状态', 'bool', 'cmsSiteStatus', 'true', 'true', 80, '', 1, 1, now(), now()
FROM DUAL WHERE NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_sys_addons_config) x WHERE x.tenant_id = 0 AND x.addon_name = 'cms' AND x.`group` = 'site' AND x.`key` = 'cmsSiteStatus');
INSERT INTO hg_sys_addons_config (tenant_id, addon_name, `group`, name, type, `key`, value, default_value, sort, tip, is_default, status, created_at, updated_at)
SELECT 0, 'cms', 'publish', '文章发布需要审批', 'bool', 'cmsPublishNeedApproval', 'true', 'true', 10, '', 1, 1, now(), now()
FROM DUAL WHERE NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_sys_addons_config) x WHERE x.tenant_id = 0 AND x.addon_name = 'cms' AND x.`group` = 'publish' AND x.`key` = 'cmsPublishNeedApproval');
INSERT INTO hg_sys_addons_config (tenant_id, addon_name, `group`, name, type, `key`, value, default_value, sort, tip, is_default, status, created_at, updated_at)
SELECT 0, 'cms', 'publish', '默认审批流标识', 'string', 'cmsPublishFlowKey', 'gov_single_publish', 'gov_single_publish', 20, '', 1, 1, now(), now()
FROM DUAL WHERE NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_sys_addons_config) x WHERE x.tenant_id = 0 AND x.addon_name = 'cms' AND x.`group` = 'publish' AND x.`key` = 'cmsPublishFlowKey');
INSERT INTO hg_sys_addons_config (tenant_id, addon_name, `group`, name, type, `key`, value, default_value, sort, tip, is_default, status, created_at, updated_at)
SELECT 0, 'cms', 'publish', '审批模块停用时允许绕过发布', 'bool', 'cmsAllowDirectPublishOnNoApproval', 'false', 'false', 30, '', 1, 1, now(), now()
FROM DUAL WHERE NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_sys_addons_config) x WHERE x.tenant_id = 0 AND x.addon_name = 'cms' AND x.`group` = 'publish' AND x.`key` = 'cmsAllowDirectPublishOnNoApproval');

INSERT INTO hg_admin_menu
  (pid, level, tree, title, name, path, icon, type, redirect, permissions, permission_name,
   component, always_show, active_menu, is_root, is_frame, frame_src, keep_alive, hidden, affix,
   sort, remark, status, created_at, updated_at)
SELECT 0, 1, '', '政务CMS', 'addon_cms', '/cms', 'GlobalOutlined', 1, '/cms/menu', '', '',
       'LAYOUT', 1, '', 0, 0, '', 0, 0, 0,
       120, '政务CMS插件根菜单', 1, now(), now()
FROM DUAL
WHERE NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_admin_menu) x WHERE x.name = 'addon_cms');

INSERT INTO hg_admin_menu
  (pid, level, tree, title, name, path, icon, type, redirect, permissions, permission_name,
   component, always_show, active_menu, is_root, is_frame, frame_src, keep_alive, hidden, affix,
   sort, remark, status, created_at, updated_at)
SELECT p.id, p.level + 1, CONCAT(p.tree, 'tr_', p.id, ' '), '栏目管理', 'cms_menu', 'menu', 'FolderOpenOutlined', 2, '',
       '/cms/menu/tree,/cms/menu/list,/cms/menu/view,/cms/menu/edit,/cms/menu/delete,/cms/menu/status,/cms/menu/options,/cms/config/meta',
       '栏目管理', '/addons/cms/menu/index', 0, '', 0, 0, '', 0, 0, 0,
       10, '政务栏目树管理', 1, now(), now()
FROM hg_admin_menu p
WHERE p.name = 'addon_cms'
  AND NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_admin_menu) x WHERE x.name = 'cms_menu');

INSERT INTO hg_admin_menu
  (pid, level, tree, title, name, path, icon, type, redirect, permissions, permission_name,
   component, always_show, active_menu, is_root, is_frame, frame_src, keep_alive, hidden, affix,
   sort, remark, status, created_at, updated_at)
SELECT p.id, p.level + 1, CONCAT(p.tree, 'tr_', p.id, ' '), '文章管理', 'cms_article', 'article', 'FormOutlined', 2, '',
       '/cms/article/list,/cms/article/view,/cms/article/edit,/cms/article/delete,/cms/article/publish,/cms/article/offline,/cms/article/cancelApproval,/cms/article/approvalDetail,/cms/menu/options,/cms/config/get,/cms/config/meta',
       '文章管理', '/addons/cms/article/index', 0, '', 0, 0, '', 0, 0, 0,
       20, '政务文章与发布审批', 1, now(), now()
FROM hg_admin_menu p
WHERE p.name = 'addon_cms'
  AND NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_admin_menu) x WHERE x.name = 'cms_article');

INSERT INTO hg_admin_menu
  (pid, level, tree, title, name, path, icon, type, redirect, permissions, permission_name,
   component, always_show, active_menu, is_root, is_frame, frame_src, keep_alive, hidden, affix,
   sort, remark, status, created_at, updated_at)
SELECT p.id, p.level + 1, CONCAT(p.tree, 'tr_', p.id, ' '), '网站配置', 'cms_config', 'config', 'ControlOutlined', 2, '',
       '/cms/config/get,/cms/config/update,/cms/config/meta',
       '网站配置', '/addons/cms/config/index', 0, '', 0, 0, '', 0, 0, 0,
       30, '网站基础配置与发布审批策略', 1, now(), now()
FROM hg_admin_menu p
WHERE p.name = 'addon_cms'
  AND NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_admin_menu) x WHERE x.name = 'cms_config');

INSERT INTO hg_admin_role_menu (role_id, menu_id)
SELECT r.id, m.id
FROM hg_admin_role r, hg_admin_menu m
WHERE r.tenant_id = 8 AND r.`key` = 'tenant'
  AND m.name IN ('addon_cms', 'cms_menu', 'cms_article', 'cms_config')
  AND NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_admin_role_menu) rm WHERE rm.role_id = r.id AND rm.menu_id = m.id);

INSERT INTO hg_cms_menu (tenant_id, pid, level, tree, name, code, menu_type, need_approval, show_in_nav, sort, status, remark, created_by, updated_by, created_at, updated_at)
SELECT 8, 0, 1, '', '政务公开', 'gov_open', 1, 0, 1, 10, 1, '', 8, 8, now(), now()
FROM DUAL WHERE NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_cms_menu) x WHERE x.tenant_id = 8 AND x.code = 'gov_open' AND x.deleted_at IS NULL);
INSERT INTO hg_cms_menu (tenant_id, pid, level, tree, name, code, menu_type, need_approval, show_in_nav, sort, status, remark, created_by, updated_by, created_at, updated_at)
SELECT 8, 0, 1, '', '通知公告', 'gov_notice', 1, 0, 1, 20, 1, '', 8, 8, now(), now()
FROM DUAL WHERE NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_cms_menu) x WHERE x.tenant_id = 8 AND x.code = 'gov_notice' AND x.deleted_at IS NULL);
INSERT INTO hg_cms_menu (tenant_id, pid, level, tree, name, code, menu_type, need_approval, show_in_nav, sort, status, remark, created_by, updated_by, created_at, updated_at)
SELECT 8, 0, 1, '', '政策法规', 'gov_policy', 1, 0, 1, 30, 1, '', 8, 8, now(), now()
FROM DUAL WHERE NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_cms_menu) x WHERE x.tenant_id = 8 AND x.code = 'gov_policy' AND x.deleted_at IS NULL);

INSERT INTO hg_cms_article (tenant_id, menu_id, title, subtitle, summary, author, source, content, attachments, publish_status, sort, created_by, updated_by, created_at, updated_at)
SELECT 8, (SELECT id FROM (SELECT * FROM hg_cms_menu) m WHERE m.tenant_id = 8 AND m.code = 'gov_notice' AND m.deleted_at IS NULL ORDER BY m.id LIMIT 1),
       '关于政务门户栏目试运行的示例草稿', '', '示例草稿文章，用于演示政务 CMS 文章管理。', '政务管理员', '本站',
       '<p>示例草稿文章内容，可在编辑后提交发布审批。</p>', '[]', 'draft', 10, 8, 8, now(), now()
FROM DUAL WHERE NOT EXISTS (
  SELECT 1 FROM (SELECT * FROM hg_cms_article) x WHERE x.tenant_id = 8 AND x.title = '关于政务门户栏目试运行的示例草稿' AND x.deleted_at IS NULL
);
