-- =============================================================
-- 多租户升级 P3 收尾 · 租户开通/续期菜单按钮（PostgreSQL）
-- 配套：docs/多租户升级/实施清单.md §P3-7 与 api/admin/tenant/tenant.go
-- 位置：系统设置(2068) -> 租户管理(system_tenant) -> 开通租户 / 租户续期 按钮
--
-- 前置：须先执行 p1_tenant_menu_pgsql.sql 建立 system_tenant 页面。
--
-- 幂等：**逐条按 name 判存在**，可重复执行。
--   ⚠️ 刻意不复用 p1 的「IF EXISTS(name='system_tenant') THEN RETURN」整体守卫：
--      p1 执行后页面已存在，若照抄该守卫，本增量将永远跳过、按钮补不进去。
--
-- 说明：/tenant/open 与 /tenant/renew 在 AdminAuth 中走 casbin 权限校验（非 exceptAuth），
--       故必须有对应菜单按钮，非超管平台角色才能在「角色管理」中勾选授权。
--       /tenant/info 属租户端只读接口且已加入 exceptAuth（登录即可用），**不建按钮**。
--       超管(VerifySuperId)自动可见全部菜单；租户角色不授权本菜单即天然隐藏。
--       hg_admin_menu.name 无唯一约束，重复执行的去重完全依赖本脚本的判存在逻辑。
-- =============================================================
DO $$
DECLARE
  page_id    bigint;
  page_tree  varchar;
  page_level int;
  btn_tree   varchar;
  now_ts     timestamp := now();
BEGIN
  SELECT id, tree, level INTO page_id, page_tree, page_level
    FROM hg_admin_menu WHERE name = 'system_tenant' LIMIT 1;

  IF page_id IS NULL THEN
    RAISE EXCEPTION '未找到租户管理菜单 system_tenant，请先执行 p1_tenant_menu_pgsql.sql';
  END IF;

  -- 由页面自身的 tree/level 推导按钮层级，避免硬编码 2068 在菜单被移动后失效
  btn_tree := page_tree || 'tr_' || page_id || ' ';

  IF NOT EXISTS (SELECT 1 FROM hg_admin_menu WHERE name = '/tenant/open') THEN
    INSERT INTO hg_admin_menu
      (pid, level, tree, title, name, path, icon, type, redirect, permissions, permission_name,
       component, always_show, active_menu, is_root, is_frame, frame_src, keep_alive, hidden, affix,
       sort, remark, status, created_at, updated_at)
    VALUES
      (page_id, page_level + 1, btn_tree, '开通租户', '/tenant/open', '', '', 3, '', '/tenant/open', '',
       '', 1, '', 0, 0, '', 0, 0, 0,
       70, '单事务交付租户+根部门+管理员角色+菜单+负责人', 1, now_ts, now_ts);
    RAISE NOTICE '已新增菜单按钮 /tenant/open';
  ELSE
    RAISE NOTICE '菜单按钮 /tenant/open 已存在，跳过';
  END IF;

  IF NOT EXISTS (SELECT 1 FROM hg_admin_menu WHERE name = '/tenant/renew') THEN
    INSERT INTO hg_admin_menu
      (pid, level, tree, title, name, path, icon, type, redirect, permissions, permission_name,
       component, always_show, active_menu, is_root, is_frame, frame_src, keep_alive, hidden, affix,
       sort, remark, status, created_at, updated_at)
    VALUES
      (page_id, page_level + 1, btn_tree, '租户续期', '/tenant/renew', '', '', 3, '', '/tenant/renew', '',
       '', 1, '', 0, 0, '', 0, 0, 0,
       80, '改写到期时间，留空为不限期', 1, now_ts, now_ts);
    RAISE NOTICE '已新增菜单按钮 /tenant/renew';
  ELSE
    RAISE NOTICE '菜单按钮 /tenant/renew 已存在，跳过';
  END IF;
END $$;