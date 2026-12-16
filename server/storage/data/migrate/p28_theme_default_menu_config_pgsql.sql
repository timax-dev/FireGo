-- UPG-UX1：全局默认菜单与外观配置（PostgreSQL，幂等）
-- 在 hg_sys_config（tenant_id=0，group='theme'）幂等写入 9 个默认布局展示键。
-- 保留既有 themeDarkTheme / themeAppTheme / themeNavTheme 不动；
-- 仅 INSERT WHERE NOT EXISTS，不破坏存量租户或平台已修改的值。
-- 事务由外层迁移器管理，本文件不得再自行 COMMIT。

-- 对齐未改动的历史未启用默认主题为浅色（与前端 designSetting.ts 默认一致；若管理员后续改为 dark 因 default_value 已变不会覆盖）
UPDATE hg_sys_config
SET value = 'light', default_value = 'light', updated_at = now()
WHERE tenant_id = 0 AND "group" = 'theme' AND key = 'themeDarkTheme'
  AND default_value = 'dark' AND value = 'dark';

INSERT INTO hg_sys_config ("group", name, type, key, value, default_value, sort, tip, is_default, status, tenant_id, created_at, updated_at)
SELECT 'theme', '默认导航模式', 'string', 'themeNavMode', 'double-column', 'double-column', 80, '', 1, 1, 0, now(), now()
WHERE NOT EXISTS (
  SELECT 1 FROM hg_sys_config WHERE tenant_id = 0 AND key = 'themeNavMode'
);
INSERT INTO hg_sys_config ("group", name, type, key, value, default_value, sort, tip, is_default, status, tenant_id, created_at, updated_at)
SELECT 'theme', '默认固定顶栏', 'bool', 'themeHeaderFixed', 'true', 'true', 90, '', 1, 1, 0, now(), now()
WHERE NOT EXISTS (
  SELECT 1 FROM hg_sys_config WHERE tenant_id = 0 AND key = 'themeHeaderFixed'
);
INSERT INTO hg_sys_config ("group", name, type, key, value, default_value, sort, tip, is_default, status, tenant_id, created_at, updated_at)
SELECT 'theme', '默认显示重载按钮', 'bool', 'themeHeaderReload', 'true', 'true', 100, '', 1, 1, 0, now(), now()
WHERE NOT EXISTS (
  SELECT 1 FROM hg_sys_config WHERE tenant_id = 0 AND key = 'themeHeaderReload'
);
INSERT INTO hg_sys_config ("group", name, type, key, value, default_value, sort, tip, is_default, status, tenant_id, created_at, updated_at)
SELECT 'theme', '默认显示多页签', 'bool', 'themeMultiTabsShow', 'true', 'true', 110, '', 1, 1, 0, now(), now()
WHERE NOT EXISTS (
  SELECT 1 FROM hg_sys_config WHERE tenant_id = 0 AND key = 'themeMultiTabsShow'
);
INSERT INTO hg_sys_config ("group", name, type, key, value, default_value, sort, tip, is_default, status, tenant_id, created_at, updated_at)
SELECT 'theme', '默认固定多页签', 'bool', 'themeMultiTabsFixed', 'true', 'true', 120, '', 1, 1, 0, now(), now()
WHERE NOT EXISTS (
  SELECT 1 FROM hg_sys_config WHERE tenant_id = 0 AND key = 'themeMultiTabsFixed'
);
INSERT INTO hg_sys_config ("group", name, type, key, value, default_value, sort, tip, is_default, status, tenant_id, created_at, updated_at)
SELECT 'theme', '默认显示面包屑', 'bool', 'themeCrumbsShow', 'true', 'true', 130, '', 1, 1, 0, now(), now()
WHERE NOT EXISTS (
  SELECT 1 FROM hg_sys_config WHERE tenant_id = 0 AND key = 'themeCrumbsShow'
);
INSERT INTO hg_sys_config ("group", name, type, key, value, default_value, sort, tip, is_default, status, tenant_id, created_at, updated_at)
SELECT 'theme', '默认面包屑显示图标', 'bool', 'themeCrumbsShowIcon', 'false', 'false', 140, '', 1, 1, 0, now(), now()
WHERE NOT EXISTS (
  SELECT 1 FROM hg_sys_config WHERE tenant_id = 0 AND key = 'themeCrumbsShowIcon'
);
INSERT INTO hg_sys_config ("group", name, type, key, value, default_value, sort, tip, is_default, status, tenant_id, created_at, updated_at)
SELECT 'theme', '默认启用路由动画', 'bool', 'themeIsPageAnimate', 'true', 'true', 150, '', 1, 1, 0, now(), now()
WHERE NOT EXISTS (
  SELECT 1 FROM hg_sys_config WHERE tenant_id = 0 AND key = 'themeIsPageAnimate'
);
INSERT INTO hg_sys_config ("group", name, type, key, value, default_value, sort, tip, is_default, status, tenant_id, created_at, updated_at)
SELECT 'theme', '默认路由动画类型', 'string', 'themePageAnimateType', 'zoom-fade', 'zoom-fade', 160, '', 1, 1, 0, now(), now()
WHERE NOT EXISTS (
  SELECT 1 FROM hg_sys_config WHERE tenant_id = 0 AND key = 'themePageAnimateType'
);
