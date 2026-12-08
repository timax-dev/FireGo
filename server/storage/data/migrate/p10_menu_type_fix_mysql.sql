-- =============================================================
-- 菜单类型修正 · 代码生成演示模块的「目录 + 唯一隐藏页」两层结构（MySQL 8.x）
-- 口径与 PgSQL 版（p10_menu_type_fix_pgsql.sql）完全一致。
--
-- 背景：代码生成器为演示模块产出「目录(type=1) + 列表页(type=2, hidden=1)」两层结构，
--   挂在已有目录下就变成「CURD列表」带展开箭头却展开为空，点开还会跳旧 URL；
--   同时「生成演示」被写成 type=2 却当目录用，
--   「短信记录」「在线服务」被写成 type=1 却挂真实页面组件。
--
-- 修正口径：一个业务模块 = 一个菜单(type=2，直接挂页面组件) + 若干按钮(type=3)。
--
-- 幂等：每条动作都以「当前仍是缺陷形态」为前置条件，重复执行不会二次改动。
--   MySQL 无数组，故用具名参数的存储过程，逐对调用，避免游标 + NOT FOUND 处理器
--   把「子查询无行」误判成「游标结束」导致循环提前退出。
-- =============================================================

DROP PROCEDURE IF EXISTS hg_p10_fix_pair;
DELIMITER $$
CREATE PROCEDURE hg_p10_fix_pair(IN p_dir_name VARCHAR(128), IN p_child_name VARCHAR(128))
BEGIN
  DECLARE v_dir   BIGINT DEFAULT NULL;
  DECLARE v_child BIGINT DEFAULT NULL;

  -- 用标量子查询赋值：无行时得到 NULL，且不触发 NOT FOUND 处理器
  SET v_dir = (SELECT id FROM hg_admin_menu
                WHERE name = p_dir_name AND type = 1
                ORDER BY id LIMIT 1);

  IF v_dir IS NOT NULL THEN
    SET v_child = (SELECT id FROM hg_admin_menu
                    WHERE name = p_child_name AND pid = v_dir
                    ORDER BY id LIMIT 1);
  END IF;

  IF v_dir IS NOT NULL AND v_child IS NOT NULL THEN
    -- 目录行升级为菜单行，并入子页的页面属性
    UPDATE hg_admin_menu AS c
      JOIN hg_admin_menu AS ch ON ch.id = v_child
       SET c.type            = 2,
           c.component       = ch.component,
           c.permissions     = ch.permissions,
           c.permission_name = ch.permission_name,
           c.keep_alive      = ch.keep_alive,
           c.active_menu     = '',
           c.redirect        = '',
           c.updated_at      = NOW()
     WHERE c.id = v_dir;

    -- 子页的直属子节点整体上挂一层（pid 指向提升后的菜单行，层级 -1）
    UPDATE hg_admin_menu
       SET pid   = v_dir,
           level = level - 1,
           tree  = REPLACE(tree, CONCAT('tr_', v_child, ' '), ''),
           updated_at = NOW()
     WHERE pid = v_child;

    -- 子页的更深后代只做层级上移与 tree 清理，pid 必须保持原父级
    -- （如「最大排序」挂在「编辑」按钮下，不能因为隔了一层就改挂到菜单行）
    UPDATE hg_admin_menu
       SET level = level - 1,
           tree  = REPLACE(tree, CONCAT('tr_', v_child, ' '), ''),
           updated_at = NOW()
     WHERE id <> v_child
       AND pid <> v_child
       AND INSTR(tree, CONCAT('tr_', v_child, ' ')) > 0;

    -- 角色授权从子页迁移到提升后的菜单行
    INSERT IGNORE INTO hg_admin_role_menu (role_id, menu_id)
      SELECT role_id, v_dir FROM hg_admin_role_menu WHERE menu_id = v_child;
    DELETE FROM hg_admin_role_menu WHERE menu_id = v_child;

    DELETE FROM hg_admin_menu WHERE id = v_child;
  END IF;
END$$
DELIMITER ;

CALL hg_p10_fix_pair('curdDemo',       'curdDemoIndex');
CALL hg_p10_fix_pair('testCategory',   'testCategoryIndex');
CALL hg_p10_fix_pair('normalTreeDemo', 'normalTreeDemoIndex');
CALL hg_p10_fix_pair('optionTreeDemo', 'optionTreeDemoIndex');
CALL hg_p10_fix_pair('tenantOrder',    'tenantOrderIndex');

DROP PROCEDURE IF EXISTS hg_p10_fix_pair;

-- 「生成演示」是分组目录，却被写成菜单
UPDATE hg_admin_menu
   SET type = 1, updated_at = NOW()
 WHERE name = 'generateDemo' AND type = 2;

-- 「短信记录」「在线服务」是叶子页面，却被写成目录
UPDATE hg_admin_menu
   SET type = 2, updated_at = NOW()
 WHERE name IN ('sms_log', 'monitor_netconn') AND type = 1;

-- 「功能案例」是插件分组目录，却把 component 写成一个并不存在的页面路径
-- （前端 views/ 下没有 hgexample 目录），应与其他分组目录一致用容器组件。
UPDATE hg_admin_menu
   SET component = 'ParentLayout', updated_at = NOW()
 WHERE name = 'hgexample' AND type = 1
   AND component <> '' AND component NOT IN ('LAYOUT', 'ParentLayout');

-- 标题拼写错误（仅演示模块）
UPDATE hg_admin_menu
   SET title = REPLACE(title, 'CUDR', 'CURD'), updated_at = NOW()
 WHERE name LIKE 'curdDemo%' AND title LIKE '%CUDR%';
