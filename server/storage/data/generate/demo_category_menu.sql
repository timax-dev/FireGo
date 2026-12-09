-- hotgo自动生成菜单权限SQL 通常情况下只在首次生成代码时自动执行一次
-- 如需再次执行请先手动删除生成的菜单权限和SQL文件：/media/vdb/dsh-work/sms/server/storage/data/generate/demo_category_menu.sql
-- Version: 3.0.0
-- Date: 2026-12-09 21:53:01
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
    VALUES ('2366', '测试分类树', 'demoCategory', 'demoCategory', 'MenuOutlined', '2', '', '/demoCategory/list', '', '/demoCategory/index', '1', 'demoCategory', '0', '1', '', '0', '0', '0', '3', 'tr_2097 tr_2366 ', '10', '', '1', now(), now()) 
    RETURNING id INTO dir_id;


    -- 菜单页面
    -- 列表

    -- 页面级：前面的页面节点即为列表页，按钮直接挂在它下面
    list_id := dir_id;



    -- 详情
    INSERT INTO "hg_admin_menu" ("pid", "title", "name", "path", "icon", "type", "redirect", "permissions", "permission_name", "component", "always_show", "active_menu", "is_root", "is_frame", "frame_src", "keep_alive", "hidden", "affix", "level", "tree", "sort", "remark", "status", "created_at", "updated_at") 
    VALUES (list_id, '测试分类树详情', 'demoCategoryView', '', '', '3', '', '/demoCategory/view', '', '', '1', '', '0', '0', '', '0', '1', '0', '5', 'tr_2097 tr_2366 tr_' || dir_id || ' tr_' || list_id || ' ', '10', '', '1', now(), now());


    -- 菜单按钮

    -- 编辑
    INSERT INTO "hg_admin_menu" ("pid", "title", "name", "path", "icon", "type", "redirect", "permissions", "permission_name", "component", "always_show", "active_menu", "is_root", "is_frame", "frame_src", "keep_alive", "hidden", "affix", "level", "tree", "sort", "remark", "status", "created_at", "updated_at") 
    VALUES (list_id, '编辑/新增测试分类树', 'demoCategoryEdit', '', '', '3', '', '/demoCategory/edit', '', '', '1', '', '0', '0', '', '0', '1', '0', '5', 'tr_2097 tr_2366 tr_' || dir_id || ' tr_' || list_id || ' ', '20', '', '1', now(), now()) 
    RETURNING id INTO edit_id;



    -- 获取最大排序
    INSERT INTO "hg_admin_menu" ("pid", "title", "name", "path", "icon", "type", "redirect", "permissions", "permission_name", "component", "always_show", "active_menu", "is_root", "is_frame", "frame_src", "keep_alive", "hidden", "affix", "level", "tree", "sort", "remark", "status", "created_at", "updated_at") 
    VALUES (edit_id, '获取测试分类树最大排序', 'demoCategoryMaxSort', '', '', '3', '', '/demoCategory/maxSort', '', '', '1', '', '0', '0', '', '0', '0', '0', '6', 'tr_2097 tr_2366 tr_' || dir_id || ' tr_' || list_id || ' tr_' || edit_id || ' ', '30', '', '1', now(), now());



    -- 删除
    INSERT INTO "hg_admin_menu" ("pid", "title", "name", "path", "icon", "type", "redirect", "permissions", "permission_name", "component", "always_show", "active_menu", "is_root", "is_frame", "frame_src", "keep_alive", "hidden", "affix", "level", "tree", "sort", "remark", "status", "created_at", "updated_at") 
    VALUES (list_id, '删除测试分类树', 'demoCategoryDelete', '', '', '3', '', '/demoCategory/delete', '', '', '1', '', '0', '0', '', '0', '0', '0', '5', 'tr_2097 tr_2366 tr_' || dir_id || ' tr_' || list_id || ' ', '40', '', '1', now(), now());



    -- 更新状态
    INSERT INTO "hg_admin_menu" ("pid", "title", "name", "path", "icon", "type", "redirect", "permissions", "permission_name", "component", "always_show", "active_menu", "is_root", "is_frame", "frame_src", "keep_alive", "hidden", "affix", "level", "tree", "sort", "remark", "status", "created_at", "updated_at") 
    VALUES (list_id, '修改测试分类树状态', 'demoCategoryStatus', '', '', '3', '', '/demoCategory/status', '', '', '1', '', '0', '0', '', '0', '0', '0', '5', 'tr_2097 tr_2366 tr_' || dir_id || ' tr_' || list_id || ' ', '50', '', '1', now(), now());




    -- 导出
    INSERT INTO "hg_admin_menu" ("pid", "title", "name", "path", "icon", "type", "redirect", "permissions", "permission_name", "component", "always_show", "active_menu", "is_root", "is_frame", "frame_src", "keep_alive", "hidden", "affix", "level", "tree", "sort", "remark", "status", "created_at", "updated_at") 
    VALUES (list_id, '导出测试分类树', 'demoCategoryExport', '', '', '3', '', '/demoCategory/export', '', '', '1', '', '0', '0', '', '0', '0', '0', '5', 'tr_2097 tr_2366 tr_' || dir_id || ' tr_' || list_id || ' ', '70', '', '1', now(), now());



    -- 关系树选项
    INSERT INTO "hg_admin_menu" ("pid", "title", "name", "path", "icon", "type", "redirect", "permissions", "permission_name", "component", "always_show", "active_menu", "is_root", "is_frame", "frame_src", "keep_alive", "hidden", "affix", "level", "tree", "sort", "remark", "status", "created_at", "updated_at") 
    VALUES (list_id, '获取测试分类树关系树选项', 'demoCategoryTreeOption', '', '', '3', '', '/demoCategory/treeOption', '', '', '1', '', '0', '0', '', '0', '0', '0', '5', 'tr_2097 tr_2366 tr_' || dir_id || ' tr_' || list_id || ' ', '70', '', '1', now(), now());

END $$;