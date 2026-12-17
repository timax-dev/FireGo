// UPG-AUTH1 租户功能授权纯函数与前端红线静态扫描单测
import assert from 'node:assert/strict';
import { readFileSync, readdirSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { dirname, resolve } from 'node:path';

const {
  getGroupProgress,
  toggleGroupSelection,
  selectAllGroups,
  selectBaseOnly,
  clearSelection,
} = await import('../src/views/system/tenant/featureAuth');
const { buildPermissionTree } = await import('../src/utils/permissionTree');

// T1 模块卡片三态判定（none / partial / all）
{
  const group = [101, 102, 103];
  assert.deepEqual(getGroupProgress(group, []), { state: 'none', selected: 0, total: 3 });
  assert.deepEqual(getGroupProgress(group, [101]), {
    state: 'partial',
    selected: 1,
    total: 3,
  });
  assert.deepEqual(getGroupProgress(group, [101, 102, 103]), {
    state: 'all',
    selected: 3,
    total: 3,
  });
  assert.deepEqual(getGroupProgress([], [101]), { state: 'none', selected: 0, total: 0 });
  console.log('PASS feature-auth: module tri-state (none/partial/all)');
}

// T2 勾选/取消模块与保留其它模块交并集
{
  const baseAndOther = [10, 11, 20];
  const groupA = [1, 2];
  const groupB = [3, 4];
  let keys: number[] = [...baseAndOther];

  keys = toggleGroupSelection(keys, groupA, true);
  assert.deepEqual(keys, [1, 2, 10, 11, 20], '勾选模块 A 应保留基础/其他已选');
  keys = toggleGroupSelection(keys, groupB, true);
  assert.deepEqual(keys, [1, 2, 3, 4, 10, 11, 20], '勾选模块 B 应与 A/基础取并集');

  keys = toggleGroupSelection(keys, groupA, false);
  assert.deepEqual(keys, [3, 4, 10, 11, 20], '取消模块 A 只移除 A 子树，保留 B 与基础');
  assert.deepEqual(getGroupProgress(groupB, keys).state, 'all');
  assert.deepEqual(getGroupProgress(groupA, keys).state, 'none');
  console.log('PASS feature-auth: toggle module preserves other selections');
}

// T3 基础能力快捷切换、全选与清空
{
  const groups = [
    { name: 'approval', label: '审批中心', menuIds: [1, 2] },
    { name: 'cms', label: '政务CMS', menuIds: [3, 4, 5] },
  ];
  const base = [10, 11, 12];
  assert.deepEqual(selectBaseOnly(base), [10, 11, 12]);
  assert.deepEqual(selectAllGroups(groups, base), [1, 2, 3, 4, 5, 10, 11, 12]);
  assert.deepEqual(clearSelection(), []);
  assert.deepEqual(toggleGroupSelection([10, 11, 999], base, false), [999]);
  console.log('PASS feature-auth: base shortcut / select-all / clear');
}

// T4 树感知联动：共享祖先目录保护、祖先自动补齐、空目录裁剪与非树内孤立 ID 过滤
{
  const rawTree = [
    {
      id: 10,
      type: 1,
      title: '共享目录',
      children: [
        {
          id: 11,
          type: 2,
          title: '模块A页面',
          children: [{ id: 12, type: 3, title: '模块A新增' }],
        },
        {
          id: 20,
          type: 2,
          title: '基础页面',
          children: [{ id: 21, type: 3, title: '基础查询' }],
        },
      ],
    },
  ];
  const tree = buildPermissionTree(rawTree);

  // 非树内孤立 ID（999）不得导致卡片永久停留在 partial
  assert.deepEqual(
    getGroupProgress([11, 12, 999], [10, 11, 12], tree),
    { state: 'all', selected: 2, total: 2 },
    '非树内 ID 应被过滤，全部可见节点勾选时卡片状态必须为 all',
  );

  // 勾选模块 A 自动补齐共享祖先目录 10
  let keys = toggleGroupSelection([], [11, 12, 999], true, tree);
  assert.deepEqual(keys, [10, 11, 12], '勾选模块 A 应自动补齐祖先目录并过滤非树内 ID');

  // 再勾选基础能力 B
  keys = toggleGroupSelection(keys, [20, 21], true, tree);
  assert.deepEqual(keys, [10, 11, 12, 20, 21]);

  // 取消模块 A（即使模块 A 列表包含共享目录 10），仍须保留共享目录 10（因为 B 仍在勾选态）
  keys = toggleGroupSelection(keys, [10, 11, 12], false, tree);
  assert.deepEqual(keys, [10, 20, 21], '取消模块 A 时不得删除仍被其他已选节点共享的祖先目录');

  // 再取消基础能力 B，空目录 10 应随之自底向上裁剪
  keys = toggleGroupSelection(keys, [20, 21], false, tree);
  assert.deepEqual(keys, [], '所有子节点取消后，空目录 10 应自动裁剪');

  console.log('PASS feature-auth: tree-aware toggle & shared-parent preservation');
}

// T5 静态扫描：新文件及本次改造文件零内联 style / 零 dict.getOptions() / 零 n-layout-page-header / 零裸 axios / 零旧 tab prop
{
  const baseDir = resolve(dirname(fileURLToPath(import.meta.url)), '../src');
  const tenantDir = resolve(baseDir, 'views/system/tenant');
  const roots = [
    ...readdirSync(tenantDir)
      .filter((name) => name.endsWith('.vue') || name.endsWith('.ts'))
      .map((name) => resolve(tenantDir, name)),
    resolve(baseDir, 'api/system/tenant.ts'),
    resolve(baseDir, 'api/system/role.ts'),
  ];
  assert.ok(roots.length >= 11, '应扫描到租户目录全部 .vue/.ts 与 API 文件');
  const issues: string[] = [];
  for (const file of roots) {
    const content = readFileSync(file, 'utf-8');
    if (/(?:\s|:|v-bind:)style\s*=\s*["']/.test(content)) issues.push(`${file}: 存在内联 style`);
    if (content.includes('dict.getOptions(')) issues.push(`${file}: 调用不存在的 dict.getOptions()`);
    if (content.includes('n-layout-page-header')) issues.push(`${file}: 使用 n-layout-page-header`);
    if (/from\s+['"]axios['"]/.test(content)) issues.push(`${file}: 禁止直接使用 axios`);
    if (/<n-tab-pane\b[^>]*\stab=/.test(content)) issues.push(`${file}: 禁止使用 <n-tab-pane tab=...>（须用 #tab 插槽）`);
  }
  assert.deepEqual(issues, [], issues.join('\n'));
  console.log('PASS feature-auth: static redline scan (no inline style / getOptions / page-header / axios / tab prop)');
}

console.log('PASS tenant-feature-auth: all checks passed');
