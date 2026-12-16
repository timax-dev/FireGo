-- ============================================================================
-- FireGo 政务 CMS 插件：栏目树、文章、网站配置与发布审批策略（PostgreSQL，幂等）
-- 事务由外层迁移器管理，本文件不得再自行 COMMIT。
-- ============================================================================

-- ============================================================================
-- 业务插件表使用独立 schema biz（不污染 public 基准表集合，PG 连接默认 search_path 为 public, biz）
-- ============================================================================
CREATE SCHEMA IF NOT EXISTS biz;
DO $$
BEGIN
  BEGIN
    EXECUTE format('ALTER DATABASE %I SET search_path TO public, biz', current_database());
  EXCEPTION WHEN insufficient_privilege THEN
    NULL;
  END;
END $$;
SET search_path TO biz, public;

CREATE TABLE IF NOT EXISTS hg_cms_menu (
    id                BIGSERIAL PRIMARY KEY,
    tenant_id         BIGINT NOT NULL DEFAULT 0,
    pid               BIGINT NOT NULL DEFAULT 0,
    level             INTEGER NOT NULL DEFAULT 1,
    tree              VARCHAR(512) NOT NULL DEFAULT '',
    name              VARCHAR(100) NOT NULL DEFAULT '',
    code              VARCHAR(100) NOT NULL DEFAULT '',
    menu_type         SMALLINT NOT NULL DEFAULT 1,
    link_url          VARCHAR(500) NOT NULL DEFAULT '',
    icon              VARCHAR(100) NOT NULL DEFAULT '',
    need_approval     SMALLINT NOT NULL DEFAULT 0,
    approval_flow_key VARCHAR(100) NOT NULL DEFAULT '',
    show_in_nav       SMALLINT NOT NULL DEFAULT 1,
    sort              INTEGER NOT NULL DEFAULT 0,
    status            SMALLINT NOT NULL DEFAULT 1,
    remark            VARCHAR(500) NOT NULL DEFAULT '',
    created_by        BIGINT NOT NULL DEFAULT 0,
    updated_by        BIGINT NOT NULL DEFAULT 0,
    deleted_by        BIGINT NOT NULL DEFAULT 0,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at        TIMESTAMPTZ
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_hg_cms_menu_tenant_code
    ON hg_cms_menu (tenant_id, code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_hg_cms_menu_tenant_pid ON hg_cms_menu (tenant_id, pid);

CREATE TABLE IF NOT EXISTS hg_cms_article (
    id                   BIGSERIAL PRIMARY KEY,
    tenant_id            BIGINT NOT NULL DEFAULT 0,
    menu_id              BIGINT NOT NULL DEFAULT 0,
    title                VARCHAR(200) NOT NULL DEFAULT '',
    subtitle             VARCHAR(200) NOT NULL DEFAULT '',
    summary              VARCHAR(500) NOT NULL DEFAULT '',
    cover_image          VARCHAR(500) NOT NULL DEFAULT '',
    author               VARCHAR(100) NOT NULL DEFAULT '',
    source               VARCHAR(200) NOT NULL DEFAULT '',
    content              TEXT NOT NULL DEFAULT '',
    attachments          TEXT NOT NULL DEFAULT '[]',
    is_top               SMALLINT NOT NULL DEFAULT 0,
    is_recommend         SMALLINT NOT NULL DEFAULT 0,
    publish_status       VARCHAR(20) NOT NULL DEFAULT 'draft',
    approval_instance_id VARCHAR(64) NOT NULL DEFAULT '',
    approval_flow_key    VARCHAR(100) NOT NULL DEFAULT '',
    approval_comment     VARCHAR(500) NOT NULL DEFAULT '',
    published_at         TIMESTAMPTZ,
    published_by         BIGINT NOT NULL DEFAULT 0,
    view_count           BIGINT NOT NULL DEFAULT 0,
    sort                 INTEGER NOT NULL DEFAULT 0,
    created_by           BIGINT NOT NULL DEFAULT 0,
    updated_by           BIGINT NOT NULL DEFAULT 0,
    deleted_by           BIGINT NOT NULL DEFAULT 0,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at           TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_hg_cms_article_tenant_menu ON hg_cms_article (tenant_id, menu_id);
CREATE INDEX IF NOT EXISTS idx_hg_cms_article_tenant_status ON hg_cms_article (tenant_id, publish_status);

-- 平台默认配置模板（tenant_id=0），租户通过 service.SysAddonsConfig() 覆盖。
INSERT INTO hg_sys_addons_config (tenant_id, addon_name, "group", name, type, "key", value, default_value, sort, tip, is_default, status, created_at, updated_at)
SELECT 0, 'cms', 'site', '网站名称', 'string', 'cmsSiteName', '政务门户网站', '政务门户网站', 10, '', 1, 1, now(), now()
WHERE NOT EXISTS (SELECT 1 FROM hg_sys_addons_config WHERE tenant_id = 0 AND addon_name = 'cms' AND "group" = 'site' AND "key" = 'cmsSiteName');
INSERT INTO hg_sys_addons_config (tenant_id, addon_name, "group", name, type, "key", value, default_value, sort, tip, is_default, status, created_at, updated_at)
SELECT 0, 'cms', 'site', '网站Logo', 'string', 'cmsSiteLogo', '', '', 20, '', 1, 1, now(), now()
WHERE NOT EXISTS (SELECT 1 FROM hg_sys_addons_config WHERE tenant_id = 0 AND addon_name = 'cms' AND "group" = 'site' AND "key" = 'cmsSiteLogo');
INSERT INTO hg_sys_addons_config (tenant_id, addon_name, "group", name, type, "key", value, default_value, sort, tip, is_default, status, created_at, updated_at)
SELECT 0, 'cms', 'site', '主办单位', 'string', 'cmsGovUnit', '', '', 30, '', 1, 1, now(), now()
WHERE NOT EXISTS (SELECT 1 FROM hg_sys_addons_config WHERE tenant_id = 0 AND addon_name = 'cms' AND "group" = 'site' AND "key" = 'cmsGovUnit');
INSERT INTO hg_sys_addons_config (tenant_id, addon_name, "group", name, type, "key", value, default_value, sort, tip, is_default, status, created_at, updated_at)
SELECT 0, 'cms', 'site', '政务编码', 'string', 'cmsGovCode', '', '', 40, '', 1, 1, now(), now()
WHERE NOT EXISTS (SELECT 1 FROM hg_sys_addons_config WHERE tenant_id = 0 AND addon_name = 'cms' AND "group" = 'site' AND "key" = 'cmsGovCode');
INSERT INTO hg_sys_addons_config (tenant_id, addon_name, "group", name, type, "key", value, default_value, sort, tip, is_default, status, created_at, updated_at)
SELECT 0, 'cms', 'site', 'ICP备案号', 'string', 'cmsIcpNo', '', '', 50, '', 1, 1, now(), now()
WHERE NOT EXISTS (SELECT 1 FROM hg_sys_addons_config WHERE tenant_id = 0 AND addon_name = 'cms' AND "group" = 'site' AND "key" = 'cmsIcpNo');
INSERT INTO hg_sys_addons_config (tenant_id, addon_name, "group", name, type, "key", value, default_value, sort, tip, is_default, status, created_at, updated_at)
SELECT 0, 'cms', 'site', '联系电话', 'string', 'cmsContactPhone', '', '', 60, '', 1, 1, now(), now()
WHERE NOT EXISTS (SELECT 1 FROM hg_sys_addons_config WHERE tenant_id = 0 AND addon_name = 'cms' AND "group" = 'site' AND "key" = 'cmsContactPhone');
INSERT INTO hg_sys_addons_config (tenant_id, addon_name, "group", name, type, "key", value, default_value, sort, tip, is_default, status, created_at, updated_at)
SELECT 0, 'cms', 'site', '页脚文字', 'string', 'cmsFooterText', '', '', 70, '', 1, 1, now(), now()
WHERE NOT EXISTS (SELECT 1 FROM hg_sys_addons_config WHERE tenant_id = 0 AND addon_name = 'cms' AND "group" = 'site' AND "key" = 'cmsFooterText');
INSERT INTO hg_sys_addons_config (tenant_id, addon_name, "group", name, type, "key", value, default_value, sort, tip, is_default, status, created_at, updated_at)
SELECT 0, 'cms', 'site', '网站状态', 'bool', 'cmsSiteStatus', 'true', 'true', 80, '', 1, 1, now(), now()
WHERE NOT EXISTS (SELECT 1 FROM hg_sys_addons_config WHERE tenant_id = 0 AND addon_name = 'cms' AND "group" = 'site' AND "key" = 'cmsSiteStatus');

INSERT INTO hg_sys_addons_config (tenant_id, addon_name, "group", name, type, "key", value, default_value, sort, tip, is_default, status, created_at, updated_at)
SELECT 0, 'cms', 'publish', '文章发布需要审批', 'bool', 'cmsPublishNeedApproval', 'true', 'true', 10, '', 1, 1, now(), now()
WHERE NOT EXISTS (SELECT 1 FROM hg_sys_addons_config WHERE tenant_id = 0 AND addon_name = 'cms' AND "group" = 'publish' AND "key" = 'cmsPublishNeedApproval');
INSERT INTO hg_sys_addons_config (tenant_id, addon_name, "group", name, type, "key", value, default_value, sort, tip, is_default, status, created_at, updated_at)
SELECT 0, 'cms', 'publish', '默认审批流标识', 'string', 'cmsPublishFlowKey', 'gov_single_publish', 'gov_single_publish', 20, '', 1, 1, now(), now()
WHERE NOT EXISTS (SELECT 1 FROM hg_sys_addons_config WHERE tenant_id = 0 AND addon_name = 'cms' AND "group" = 'publish' AND "key" = 'cmsPublishFlowKey');
INSERT INTO hg_sys_addons_config (tenant_id, addon_name, "group", name, type, "key", value, default_value, sort, tip, is_default, status, created_at, updated_at)
SELECT 0, 'cms', 'publish', '审批模块停用时允许绕过发布', 'bool', 'cmsAllowDirectPublishOnNoApproval', 'false', 'false', 30, '', 1, 1, now(), now()
WHERE NOT EXISTS (SELECT 1 FROM hg_sys_addons_config WHERE tenant_id = 0 AND addon_name = 'cms' AND "group" = 'publish' AND "key" = 'cmsAllowDirectPublishOnNoApproval');

-- 菜单（幂等）
INSERT INTO hg_admin_menu
  (pid, level, tree, title, name, path, icon, type, redirect, permissions, permission_name,
   component, always_show, active_menu, is_root, is_frame, frame_src, keep_alive, hidden, affix,
   sort, remark, status, created_at, updated_at)
SELECT 0, 1, '', '政务CMS', 'addon_cms', '/cms', 'GlobalOutlined', 1, '/cms/menu', '', '',
       'LAYOUT', 1, '', 0, 0, '', 0, 0, 0,
       120, '政务CMS插件根菜单', 1, now(), now()
WHERE NOT EXISTS (SELECT 1 FROM hg_admin_menu WHERE name = 'addon_cms');

INSERT INTO hg_admin_menu
  (pid, level, tree, title, name, path, icon, type, redirect, permissions, permission_name,
   component, always_show, active_menu, is_root, is_frame, frame_src, keep_alive, hidden, affix,
   sort, remark, status, created_at, updated_at)
SELECT p.id, p.level + 1, p.tree || 'tr_' || p.id || ' ', '栏目管理', 'cms_menu', 'menu', 'FolderOpenOutlined', 2, '',
       '/cms/menu/tree,/cms/menu/list,/cms/menu/view,/cms/menu/edit,/cms/menu/delete,/cms/menu/status,/cms/menu/options,/cms/config/meta',
       '栏目管理', '/addons/cms/menu/index', 0, '', 0, 0, '', 0, 0, 0,
       10, '政务栏目树管理', 1, now(), now()
FROM hg_admin_menu p
WHERE p.name = 'addon_cms'
  AND NOT EXISTS (SELECT 1 FROM hg_admin_menu x WHERE x.name = 'cms_menu');

INSERT INTO hg_admin_menu
  (pid, level, tree, title, name, path, icon, type, redirect, permissions, permission_name,
   component, always_show, active_menu, is_root, is_frame, frame_src, keep_alive, hidden, affix,
   sort, remark, status, created_at, updated_at)
SELECT p.id, p.level + 1, p.tree || 'tr_' || p.id || ' ', '文章管理', 'cms_article', 'article', 'FormOutlined', 2, '',
       '/cms/article/list,/cms/article/view,/cms/article/edit,/cms/article/delete,/cms/article/publish,/cms/article/offline,/cms/article/cancelApproval,/cms/article/approvalDetail,/cms/menu/options,/cms/config/get,/cms/config/meta',
       '文章管理', '/addons/cms/article/index', 0, '', 0, 0, '', 0, 0, 0,
       20, '政务文章与发布审批', 1, now(), now()
FROM hg_admin_menu p
WHERE p.name = 'addon_cms'
  AND NOT EXISTS (SELECT 1 FROM hg_admin_menu x WHERE x.name = 'cms_article');

INSERT INTO hg_admin_menu
  (pid, level, tree, title, name, path, icon, type, redirect, permissions, permission_name,
   component, always_show, active_menu, is_root, is_frame, frame_src, keep_alive, hidden, affix,
   sort, remark, status, created_at, updated_at)
SELECT p.id, p.level + 1, p.tree || 'tr_' || p.id || ' ', '网站配置', 'cms_config', 'config', 'ControlOutlined', 2, '',
       '/cms/config/get,/cms/config/update,/cms/config/meta',
       '网站配置', '/addons/cms/config/index', 0, '', 0, 0, '', 0, 0, 0,
       30, '网站基础配置与发布审批策略', 1, now(), now()
FROM hg_admin_menu p
WHERE p.name = 'addon_cms'
  AND NOT EXISTS (SELECT 1 FROM hg_admin_menu x WHERE x.name = 'cms_config');

-- 种子租户 tenant_id=8 管理员角色授权（幂等）
INSERT INTO hg_admin_role_menu (role_id, menu_id)
SELECT r.id, m.id
FROM hg_admin_role r, hg_admin_menu m
WHERE r.tenant_id = 8 AND r.key = 'tenant'
  AND m.name IN ('addon_cms', 'cms_menu', 'cms_article', 'cms_config')
  AND NOT EXISTS (SELECT 1 FROM hg_admin_role_menu rm WHERE rm.role_id = r.id AND rm.menu_id = m.id);

-- 种子租户 tenant_id=8 预置政务栏目与示例草稿文章（幂等）
INSERT INTO hg_cms_menu (tenant_id, pid, level, tree, name, code, menu_type, need_approval, show_in_nav, sort, status, remark, created_by, updated_by, created_at, updated_at)
SELECT 8, 0, 1, '', '政务公开', 'gov_open', 1, 0, 1, 10, 1, '', 8, 8, now(), now()
WHERE NOT EXISTS (SELECT 1 FROM hg_cms_menu WHERE tenant_id = 8 AND code = 'gov_open' AND deleted_at IS NULL);
INSERT INTO hg_cms_menu (tenant_id, pid, level, tree, name, code, menu_type, need_approval, show_in_nav, sort, status, remark, created_by, updated_by, created_at, updated_at)
SELECT 8, 0, 1, '', '通知公告', 'gov_notice', 1, 0, 1, 20, 1, '', 8, 8, now(), now()
WHERE NOT EXISTS (SELECT 1 FROM hg_cms_menu WHERE tenant_id = 8 AND code = 'gov_notice' AND deleted_at IS NULL);
INSERT INTO hg_cms_menu (tenant_id, pid, level, tree, name, code, menu_type, need_approval, show_in_nav, sort, status, remark, created_by, updated_by, created_at, updated_at)
SELECT 8, 0, 1, '', '政策法规', 'gov_policy', 1, 0, 1, 30, 1, '', 8, 8, now(), now()
WHERE NOT EXISTS (SELECT 1 FROM hg_cms_menu WHERE tenant_id = 8 AND code = 'gov_policy' AND deleted_at IS NULL);

INSERT INTO hg_cms_article (tenant_id, menu_id, title, subtitle, summary, author, source, content, publish_status, sort, created_by, updated_by, created_at, updated_at)
SELECT 8, (SELECT id FROM hg_cms_menu WHERE tenant_id = 8 AND code = 'gov_notice' AND deleted_at IS NULL ORDER BY id LIMIT 1),
       '关于政务门户栏目试运行的示例草稿', '', '示例草稿文章，用于演示政务 CMS 文章管理。', '政务管理员', '本站',
       '<p>示例草稿文章内容，可在编辑后提交发布审批。</p>', 'draft', 10, 8, 8, now(), now()
WHERE NOT EXISTS (
  SELECT 1 FROM hg_cms_article WHERE tenant_id = 8 AND title = '关于政务门户栏目试运行的示例草稿' AND deleted_at IS NULL
);

-- 恢复默认 search_path（public 优先，后续迁移/记录写入 public 基准表）
SET search_path TO public, biz;
