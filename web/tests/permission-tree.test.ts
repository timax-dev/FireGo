// UPG-UX1 权限菜单树纯函数引擎单测（UX1-04）
import assert from 'node:assert/strict';

const {
  buildPermissionTree,
  normalizeCheckedKeys,
  toggleNodeSelection,
  toggleActionSelection,
  getNodeCheckState,
  getSelectionStats,
  selectAllKeys,
  filterPermissionMenuTree,
  getSearchExpandedKeys,
  getAllExpandableKeys,
} = await import('../src/utils/permissionTree');

// 夹具：目录(1) > 菜单(2) > 按钮(3) 两层，含 data 权限
const rawTree = [
  {
    id: 1,
    type: 1,
    title: '系统设置',
    name: 'System',
    path: '/system',
    children: [
      {
        id: 11,
        type: 2,
        title: '配置管理',
        name: 'system_config',
        path: 'config',
        permissions: '/config/get,/config/update',
        children: [
          { id: 111, type: 3, title: '读取配置', permissions: '/config/get' },
          { id: 112, type: 3, title: '保存配置', permissions: '/config/update' },
        ],
      },
      {
        id: 12,
        type: 2,
        title: '字典管理',
        name: 'system_dict',
        path: 'dict',
        children: [{ id: 121, type: 3, title: '字典列表', permissions: '/dict/list' }],
      },
    ],
  },
  {
    id: 2,
    type: 2,
    title: '个人中心',
    name: 'home',
    path: 'home',
    children: [{ id: 21, type: 3, title: '资料', permissions: '/member/info' }],
  },
];

const tree = buildPermissionTree(rawTree);
const configNode = tree[0].children[0];
const dictNode = tree[0].children[1];
const homeNode = tree[1];

// T1 type=3 全部剥离至 actions，左侧树仅含 type 1 & 2
assert.equal(tree.length, 2);
assert.equal(tree[0].type, 1);
assert.equal(tree[0].children.length, 2);
assert.deepEqual(configNode.actions.map((a: any) => a.id), [111, 112]);
assert.deepEqual(dictNode.actions.map((a: any) => a.id), [121]);
assert.equal(tree.some((n: any) => n.type === 3), false, '左侧树不得出现 type=3');
assert.equal(tree[0].actions.length, 0);

// T2 勾选单个右侧 type=3 权限 → 自动选中父菜单与全部祖先目录；父菜单半选
{
  let keys: number[] = [];
  keys = toggleActionSelection(tree, keys, 111, true);
  assert.deepEqual(keys, [1, 11, 111], '勾选权限应带上菜单与祖先目录');
  const state = getNodeCheckState(configNode, keys);
  assert.equal(state.checked, false, '尚有未选兄弟权限时菜单半选');
  assert.equal(state.indeterminate, true);
  assert.equal(getNodeCheckState(tree[0], keys).indeterminate, true, '祖先目录半选');
  assert.equal(getNodeCheckState(homeNode, keys).checked, false);
}

// T3 勾选目录(父节点) → 选中所有子目录、子菜单与全部右侧权限
{
  const keys = toggleNodeSelection(tree, [], 1, true);
  assert.deepEqual(keys, [1, 11, 12, 111, 112, 121]);
  assert.equal(getNodeCheckState(configNode, keys).checked, true);
  assert.equal(getNodeCheckState(configNode, keys).indeterminate, false);
  assert.equal(getNodeCheckState(tree[0], keys).checked, true);
  const stats = getSelectionStats(tree, keys);
  assert.equal(stats.menus, 3, '目录+菜单共 3 个');
  assert.equal(stats.actions, 3, '操作权限共 3 项');
}

// T4 取消勾选目录 → 清空所有后代并自动取消已变空的祖先目录
{
  // 先选中目录 1 与个人中心 2 的部分
  let keys = [1, 11, 12, 111, 112, 121, 2, 21];
  keys = toggleNodeSelection(tree, keys, 1, false);
  assert.deepEqual(keys, [2, 21], '取消目录 1 后清空其全部后代');
  // 嵌套：选中配置管理与其权限，再取消配置管理
  let nested = toggleNodeSelection(tree, [], 11, true);
  assert.deepEqual(nested, [1, 11, 111, 112]);
  nested = toggleNodeSelection(tree, nested, 11, false);
  assert.deepEqual(nested, [], '取消子菜单后无剩余后代的空目录 1 也被清理');
}

// T5 取消勾选单个右侧权限 → 仅移除该权限，所属菜单保持选中
{
  let keys = toggleNodeSelection(tree, [], 1, true);
  keys = toggleActionSelection(tree, keys, 112, false);
  assert.ok(!keys.includes(112), '仅移除权限 112');
  assert.ok(keys.includes(11), '所属菜单 11 保持选中');
  assert.ok(keys.includes(1), '祖先目录 1 保持选中');
  const state = getNodeCheckState(configNode, keys);
  assert.equal(state.checked, false);
  assert.equal(state.indeterminate, true);
  // 再取消最后一项权限：菜单 11 仍保留页面访问权
  keys = toggleActionSelection(tree, keys, 111, false);
  assert.ok(keys.includes(11), '权限全取消后菜单页面仍保留');
  assert.ok(!keys.includes(111) && !keys.includes(112));
}

// T6 全选 / 清空 / 按右侧权限 API 路径关键字搜索
{
  const all = selectAllKeys(tree);
  assert.deepEqual(all, [1, 2, 11, 12, 21, 111, 112, 121]);
  const cleared = toggleNodeSelection(tree, all, 1, false);
  assert.deepEqual(cleared, [2, 21], '清空目录 1 后仅剩个人中心');
  const clearedAll = toggleNodeSelection(tree, cleared, 2, false);
  assert.deepEqual(clearedAll, []);

  const byApi = filterPermissionMenuTree(tree, '/dict/list');
  assert.equal(byApi.length, 1, '按按钮 API 路径命中应保留祖先分支');
  assert.equal(byApi[0].id, 1);
  assert.equal(byApi[0].children.length, 1);
  assert.equal(byApi[0].children[0].id, 12);
  assert.deepEqual(byApi[0].children[0].actions.map((a: any) => a.id), [121]);
  assert.ok(getSearchExpandedKeys(tree, '/dict/list').includes(1), '命中分支需自动展开');

  const byPath = filterPermissionMenuTree(tree, '/system');
  assert.equal(byPath[0].id, 1, '按路由地址命中目录');
  const byBtnTitle = filterPermissionMenuTree(tree, '保存配置');
  assert.equal(byBtnTitle[0].children[0].actions[0].id, 112);
  const byTitle = filterPermissionMenuTree(tree, '个人中心');
  assert.equal(byTitle.length, 1);
  assert.equal(byTitle[0].id, 2);
  assert.deepEqual(getAllExpandableKeys(tree), [1]);
}

// T7 normalizeCheckedKeys：补齐祖先、过滤未知ID、去重升序
{
  const normalized = normalizeCheckedKeys(tree, [112, 111, 112, 999]);
  assert.deepEqual(normalized, [1, 11, 111, 112]);
  const empty = normalizeCheckedKeys(tree, []);
  assert.deepEqual(empty, []);
}

console.log('PASS permission-tree: split actions + parent/child linkage + search + normalize + stats');
