-- =============================================================
-- p20：修复菜单 IA 升级后顶级目录组件与默认跳转（PostgreSQL）
-- 背景：历史嵌套迁移会把 Org/Monitors 的 component 改为 ParentLayout；
--       p19 将其恢复为顶级目录后必须同步恢复 LAYOUT，否则页面失去整站布局。
-- 幂等：按 name 覆盖目标值，可重复执行。
-- =============================================================

UPDATE hg_admin_menu
SET component = 'LAYOUT', sort = 10, status = 1, updated_at = now()
WHERE name = 'Dashboard' AND pid = 0;

UPDATE hg_admin_menu
SET component = 'LAYOUT', redirect = '/org/user', sort = 20, status = 1, updated_at = now()
WHERE name = 'Org' AND pid = 0;

UPDATE hg_admin_menu
SET component = 'LAYOUT', sort = 30, status = 1, updated_at = now()
WHERE name = 'System' AND pid = 0;

UPDATE hg_admin_menu
SET component = 'LAYOUT', redirect = '/monitor/online', sort = 40, status = 1, updated_at = now()
WHERE name = 'Monitors' AND pid = 0;
