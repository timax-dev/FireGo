-- hotgo自动生成菜单权限SQL 通常情况下只在首次生成代码时自动执行一次
-- 如需再次执行请先手动删除生成的菜单权限和SQL文件：/media/vdb/dsh-work/sms/server/storage/data/generate/demo_goods_menu.sql
-- Version: 3.0.0
-- Date: 2026-12-09 22:41:31
-- Link https://github.com/bufanyun/hotgo

--
-- 数据库： "hotgo"
--

-- --------------------------------------------------------

--
-- 插入表中的数据 "hg_admin_menu"
--

DO $$
DECLARE
    dir_id bigint;
    list_id bigint;
    edit_id bigint;
BEGIN

    -- 页面级菜单（单层，直接挂到上级菜单下；与官方 curdDemo 结构一致）
    INSERT INTO "hg_admin_menu" ("pid", "title", "name", "path", "icon", "type", "redirect", "permissions", "permission_name", "component", "always_show", "active_menu", "is_root", "is_frame", "frame_src", "keep_alive", "hidden", "affix", "level", "tree", "sort", "remark", "status", "created_at", "updated_at") 
    VALUES ('2366', '测试商品', 'demoGoods', 'demoGoods', 'MenuOutlined', '2', '', '/demoGoods/list', '', '/demoGoods/index', '1', 'demoGoods', '0', '1', '', '0', '0', '0', '3', 'tr_2097 tr_2366 ', '10', '', '1', now(), now()) 
    RETURNING id INTO dir_id;


    -- 菜单页面
    -- 列表

    -- 页面级：前面的页面节点即为列表页，按钮直接挂在它下面
    list_id := dir_id;



    -- 详情
    INSERT INTO "hg_admin_menu" ("pid", "title", "name", "path", "icon", "type", "redirect", "permissions", "permission_name", "component", "always_show", "active_menu", "is_root", "is_frame", "frame_src", "keep_alive", "hidden", "affix", "level", "tree", "sort", "remark", "status", "created_at", "updated_at") 
    VALUES (list_id, '测试商品详情', 'demoGoodsView', '', '', '3', '', '/demoGoods/view', '', '', '1', '', '0', '0', '', '0', '1', '0', '5', 'tr_2097 tr_2366 tr_' || dir_id || ' tr_' || list_id || ' ', '10', '', '1', now(), now());


    -- 菜单按钮

    -- 编辑
    INSERT INTO "hg_admin_menu" ("pid", "title", "name", "path", "icon", "type", "redirect", "permissions", "permission_name", "component", "always_show", "active_menu", "is_root", "is_frame", "frame_src", "keep_alive", "hidden", "affix", "level", "tree", "sort", "remark", "status", "created_at", "updated_at") 
    VALUES (list_id, '编辑/新增测试商品', 'demoGoodsEdit', '', '', '3', '', '/demoGoods/edit', '', '', '1', '', '0', '0', '', '0', '1', '0', '5', 'tr_2097 tr_2366 tr_' || dir_id || ' tr_' || list_id || ' ', '20', '', '1', now(), now()) 
    RETURNING id INTO edit_id;



    -- 获取最大排序
    INSERT INTO "hg_admin_menu" ("pid", "title", "name", "path", "icon", "type", "redirect", "permissions", "permission_name", "component", "always_show", "active_menu", "is_root", "is_frame", "frame_src", "keep_alive", "hidden", "affix", "level", "tree", "sort", "remark", "status", "created_at", "updated_at") 
    VALUES (edit_id, '获取测试商品最大排序', 'demoGoodsMaxSort', '', '', '3', '', '/demoGoods/maxSort', '', '', '1', '', '0', '0', '', '0', '0', '0', '6', 'tr_2097 tr_2366 tr_' || dir_id || ' tr_' || list_id || ' tr_' || edit_id || ' ', '30', '', '1', now(), now());



    -- 删除
    INSERT INTO "hg_admin_menu" ("pid", "title", "name", "path", "icon", "type", "redirect", "permissions", "permission_name", "component", "always_show", "active_menu", "is_root", "is_frame", "frame_src", "keep_alive", "hidden", "affix", "level", "tree", "sort", "remark", "status", "created_at", "updated_at") 
    VALUES (list_id, '删除测试商品', 'demoGoodsDelete', '', '', '3', '', '/demoGoods/delete', '', '', '1', '', '0', '0', '', '0', '0', '0', '5', 'tr_2097 tr_2366 tr_' || dir_id || ' tr_' || list_id || ' ', '40', '', '1', now(), now());



    -- 更新状态
    INSERT INTO "hg_admin_menu" ("pid", "title", "name", "path", "icon", "type", "redirect", "permissions", "permission_name", "component", "always_show", "active_menu", "is_root", "is_frame", "frame_src", "keep_alive", "hidden", "affix", "level", "tree", "sort", "remark", "status", "created_at", "updated_at") 
    VALUES (list_id, '修改测试商品状态', 'demoGoodsStatus', '', '', '3', '', '/demoGoods/status', '', '', '1', '', '0', '0', '', '0', '0', '0', '5', 'tr_2097 tr_2366 tr_' || dir_id || ' tr_' || list_id || ' ', '50', '', '1', now(), now());




    -- 导出
    INSERT INTO "hg_admin_menu" ("pid", "title", "name", "path", "icon", "type", "redirect", "permissions", "permission_name", "component", "always_show", "active_menu", "is_root", "is_frame", "frame_src", "keep_alive", "hidden", "affix", "level", "tree", "sort", "remark", "status", "created_at", "updated_at") 
    VALUES (list_id, '导出测试商品', 'demoGoodsExport', '', '', '3', '', '/demoGoods/export', '', '', '1', '', '0', '0', '', '0', '0', '0', '5', 'tr_2097 tr_2366 tr_' || dir_id || ' tr_' || list_id || ' ', '70', '', '1', now(), now());


END $$;