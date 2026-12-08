-- =============================================================
-- 菜单类型修正 · 代码生成演示模块的「目录 + 唯一隐藏页」两层结构（PostgreSQL）
--
-- 背景（实测发现的菜单配置缺陷）：
--   代码生成器为演示模块产出的是「目录(type=1) + 列表页(type=2, hidden=1)」两层结构。
--   挂在已有目录下的模块因此变成：
--     开发工具 → 生成演示 → CURD列表(目录) → [唯一的隐藏列表页]
--   侧边栏里表现为「CURD列表」带展开箭头但展开后什么都没有，
--   点它又因为 redirect 直接跳到旧 URL，标签页标题还是「CUDR列表列表」。
--   同时「生成演示」本身被写成 type=2（菜单）却在充当目录使用，
--   而「短信记录」「在线服务」被写成 type=1（目录）却挂的是真实页面组件。
--
-- 修正口径（与「租户管理」「字典管理」等既有正确模块一致）：
--   一个业务模块 = 一个菜单(type=2，直接挂页面组件) + 若干按钮(type=3)。
--   目录(type=1)只用于真实的分组，且顶层目录才用 LAYOUT。
--
-- 具体动作：
--   1) 5 个「目录+唯一隐藏子页」模块：把目录提升为菜单（沿用其 id，保住角色授权），
--      子页的组件/权限/keep_alive 并入目录行，子页下的按钮整体上挂一层，然后删除子页行；
--   2) 「生成演示」type 2 → 1（它确实是分组目录）；
--   3) 「短信记录」「在线服务」type 1 → 2（叶子页面不是目录）；
--   4) 顺带修正标题拼写 CUDR → CURD。
--
-- 幂等：每条动作都以「当前仍是缺陷形态」为前置条件，重复执行不会二次改动，
--       子页删除后对应语句自然不再命中。
-- 注意：不删除任何角色授权，仅把授权从子页行迁移到提升后的菜单行。
-- =============================================================
DO $$
DECLARE
  pairs text[][] := ARRAY[
    ['curdDemo',       'curdDemoIndex'],
    ['testCategory',   'testCategoryIndex'],
    ['normalTreeDemo', 'normalTreeDemoIndex'],
    ['optionTreeDemo', 'optionTreeDemoIndex'],
    ['tenantOrder',    'tenantOrderIndex']
  ];
  i        int;
  v_dir    bigint;
  v_child  bigint;
  v_moved  int := 0;
BEGIN
  FOR i IN 1..array_length(pairs, 1) LOOP
    v_dir := NULL;
    v_child := NULL;

    -- 只在「目录仍为 type=1」时处理，保证幂等
    SELECT id INTO v_dir
      FROM hg_admin_menu
     WHERE name = pairs[i][1] AND type = 1
     ORDER BY id LIMIT 1;

    IF v_dir IS NOT NULL THEN
      SELECT id INTO v_child
        FROM hg_admin_menu
       WHERE name = pairs[i][2] AND pid = v_dir
       ORDER BY id LIMIT 1;
    END IF;

    IF v_dir IS NOT NULL AND v_child IS NOT NULL THEN
      -- 目录行升级为菜单行，并入子页的页面属性
      UPDATE hg_admin_menu AS c
         SET type            = 2,
             component       = ch.component,
             permissions     = ch.permissions,
             permission_name = ch.permission_name,
             keep_alive      = ch.keep_alive,
             active_menu     = '',
             redirect        = '',
             updated_at      = now()
        FROM hg_admin_menu AS ch
       WHERE c.id = v_dir AND ch.id = v_child;

      -- 子页的直属子节点整体上挂一层（pid 指向提升后的菜单行，层级 -1）
      UPDATE hg_admin_menu
         SET pid   = v_dir,
             level = level - 1,
             tree  = replace(tree, 'tr_' || v_child || ' ', ''),
             updated_at = now()
       WHERE pid = v_child;

      -- 子页的更深后代只做层级上移与 tree 清理，pid 必须保持原父级
      -- （如「最大排序」挂在「编辑」按钮下，不能因为隔了一层就改挂到菜单行）
      UPDATE hg_admin_menu
         SET level = level - 1,
             tree  = replace(tree, 'tr_' || v_child || ' ', ''),
             updated_at = now()
       WHERE id <> v_child
         AND pid <> v_child
         AND strpos(tree, 'tr_' || v_child || ' ') > 0;

      -- 角色授权从子页迁移到提升后的菜单行（保留已有授权，避免重复键）
      INSERT INTO hg_admin_role_menu (role_id, menu_id)
      SELECT rm.role_id, v_dir
        FROM hg_admin_role_menu rm
       WHERE rm.menu_id = v_child
      ON CONFLICT DO NOTHING;
      DELETE FROM hg_admin_role_menu WHERE menu_id = v_child;

      DELETE FROM hg_admin_menu WHERE id = v_child;

      v_moved := v_moved + 1;
      RAISE NOTICE '已修正菜单两层结构: % (dir id=%)', pairs[i][1], v_dir;
    END IF;
  END LOOP;

  -- 「生成演示」是分组目录，却被写成菜单
  UPDATE hg_admin_menu
     SET type = 1, updated_at = now()
   WHERE name = 'generateDemo' AND type = 2;

  -- 「短信记录」「在线服务」是叶子页面，却被写成目录
  UPDATE hg_admin_menu
     SET type = 2, updated_at = now()
   WHERE name IN ('sms_log', 'monitor_netconn') AND type = 1;

  -- 「功能案例」是插件分组目录，却把 component 写成一个并不存在的页面路径
  -- （前端 views/ 下没有 hgexample 目录），应与其他分组目录一致用容器组件。
  UPDATE hg_admin_menu
     SET component = 'ParentLayout', updated_at = now()
   WHERE name = 'hgexample' AND type = 1
     AND component <> '' AND component NOT IN ('LAYOUT', 'ParentLayout');

  -- 标题拼写错误（仅演示模块）
  UPDATE hg_admin_menu
     SET title = replace(title, 'CUDR', 'CURD'), updated_at = now()
   WHERE name LIKE 'curdDemo%' AND title LIKE '%CUDR%';

  RAISE NOTICE '菜单类型修正完成，共提升 % 个模块', v_moved;
END $$;
