-- =============================================================
-- 多租户升级 P1 · 租户管理菜单（PostgreSQL）
-- 位置：系统设置(2068) -> 租户管理 -> 列表/详情/编辑/删除/状态/导出 按钮
-- 幂等：按 name='system_tenant' 判断，已存在则跳过。
-- 说明：超管(VerifySuperId)自动可见全部菜单与权限；非超管平台角色需在"角色管理"中勾选授权。
--       租户角色不授权本菜单，即天然隐藏（BACK 菜单模式）。
-- =============================================================
DO $$
DECLARE
  page_id bigint;
  now_ts  timestamp := now();
BEGIN
  IF EXISTS (SELECT 1 FROM hg_admin_menu WHERE name = 'system_tenant') THEN
    RAISE NOTICE '租户管理菜单已存在，跳过';
    RETURN;
  END IF;

  -- 菜单页面（type=2）
  INSERT INTO hg_admin_menu
    (pid, level, tree, title, name, path, icon, type, redirect, permissions, permission_name,
     component, always_show, active_menu, is_root, is_frame, frame_src, keep_alive, hidden, affix,
     sort, remark, status, created_at, updated_at)
  VALUES
    (2068, 2, 'tr_2068 ', '租户管理', 'system_tenant', 'tenant', '', 2, '', '', '',
     '/system/tenant/index', 1, '', 0, 0, '', 0, 0, 0,
     50, '', 1, now_ts, now_ts)
  RETURNING id INTO page_id;

  -- 菜单按钮（type=3）
  INSERT INTO hg_admin_menu
    (pid, level, tree, title, name, path, icon, type, redirect, permissions, permission_name,
     component, always_show, active_menu, is_root, is_frame, frame_src, keep_alive, hidden, affix,
     sort, remark, status, created_at, updated_at)
  VALUES
    (page_id, 3, 'tr_2068 tr_' || page_id || ' ', '租户列表', '/tenant/list',   '', '', 3, '', '/tenant/list',   '', '', 1, '', 0, 0, '', 0, 0, 0, 10, '', 1, now_ts, now_ts),
    (page_id, 3, 'tr_2068 tr_' || page_id || ' ', '租户详情', '/tenant/view',   '', '', 3, '', '/tenant/view',   '', '', 1, '', 0, 0, '', 0, 0, 0, 20, '', 1, now_ts, now_ts),
    (page_id, 3, 'tr_2068 tr_' || page_id || ' ', '编辑租户', '/tenant/edit',   '', '', 3, '', '/tenant/edit',   '', '', 1, '', 0, 0, '', 0, 0, 0, 30, '', 1, now_ts, now_ts),
    (page_id, 3, 'tr_2068 tr_' || page_id || ' ', '删除租户', '/tenant/delete', '', '', 3, '', '/tenant/delete', '', '', 1, '', 0, 0, '', 0, 0, 0, 40, '', 1, now_ts, now_ts),
    (page_id, 3, 'tr_2068 tr_' || page_id || ' ', '修改状态', '/tenant/status', '', '', 3, '', '/tenant/status', '', '', 1, '', 0, 0, '', 0, 0, 0, 50, '', 1, now_ts, now_ts),
    (page_id, 3, 'tr_2068 tr_' || page_id || ' ', '导出租户', '/tenant/export', '', '', 3, '', '/tenant/export', '', '', 1, '', 0, 0, '', 0, 0, 0, 60, '', 1, now_ts, now_ts);
END $$;