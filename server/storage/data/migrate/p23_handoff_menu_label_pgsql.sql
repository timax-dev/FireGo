-- p23：简化进入租户按钮名称；仅更新菜单标题，不改权限与树归属。
UPDATE hg_admin_menu
SET title = '进入租户', updated_at = now()
WHERE name = 'system_tenant_handoff'
  AND title <> '进入租户';
