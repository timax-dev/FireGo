import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import {
  newApproverNode,
  newCCNode,
  newConditionGroup,
  addConditionBranch,
  removeConditionBranch,
  updateConditionBranch,
  insertNodeAfter,
  insertNodeAtRootStart,
  appendNodeToBranch,
  prependNodeToBranch,
  removeTreeNode,
  buildConditionCases,
  countTreeNodes,
  collectNodeIds,
  collectApproverNodes,
  legacyNodesToTree,
  nextNodeId,
  filterFormFieldsByPermissions,
  FIELD_SPAN_OPTIONS,
  normalizeFieldSpan,
  fieldSpanClass,
  filterCategoryTree,
  excludeCategorySubtree,
  ensureCategoryParentExpanded,
  validateFieldName,
  sumSubtableColumn,
  formatSnapshotDiff,
  formatSnapshotDiffValue,
  stripReservedVariables,
  flattenTreeOptions,
  validateFormValues,
  type ApprovalCategoryNode,
  resolveVisibleActions,
  isActionVisible,
  flattenExecutions,
  resolveNodeRuntimeBadge,
  formatStayDuration,
  type FlowTreeNode,
  type RuntimeNodeState,
} from '../src/views/addons/approval/policy';

// 1) 树形节点增删与条件分支构建
let nodes: FlowTreeNode[] = [newApproverNode('node_1', '初审')];
nodes = insertNodeAfter(nodes, 'node_1', newApproverNode('node_2', '复审'));
nodes = insertNodeAfter(nodes, '', newCCNode('cc_1', '抄送归档'));
assert.equal(nodes.length, 2);
assert.equal(nodes[0].nodes?.[0].id, 'node_2');
assert.equal(nodes[1].type, 'cc');
assert.deepEqual(countTreeNodes(nodes), { approver: 2, cc: 1, condition: 0 });

let group = newConditionGroup('route_1', '金额分支');
assert.equal(group.branches?.length, 2);
assert.equal(group.branches?.[1].isDefault, true);
group = addConditionBranch(group);
assert.equal(group.branches?.filter((b) => !b.isDefault).length, 2);
group.branches![0].expression = 'msg.amount < 1000';
group.branches![1].expression = 'msg.amount >= 1000 && msg.amount < 5000';
const cases = buildConditionCases(group.branches || []);
assert.deepEqual(cases.map((c) => c.case), ['msg.amount < 1000', 'msg.amount >= 1000 && msg.amount < 5000']);
assert.ok(cases.every((c) => c.then.startsWith('route_1_branch_')));

let tree: FlowTreeNode[] = [newApproverNode('start_approver', '发起后初审'), group];
tree = appendNodeToBranch(tree, 'route_1', 'route_1_branch_2', newApproverNode('branch_approver', '分支审批'));
const branch2 = tree[1].branches?.find((b) => b.key === 'route_1_branch_2');
assert.equal(branch2?.nodes?.[0].id, 'branch_approver');
assert.deepEqual(countTreeNodes(tree), { approver: 2, cc: 0, condition: 1 });

const idsBefore = collectNodeIds(tree);
assert.ok(idsBefore.includes('branch_approver'));
const newId = nextNodeId('node', idsBefore);
assert.ok(!idsBefore.includes(newId));
tree = removeTreeNode(tree, 'branch_approver');
assert.equal(countTreeNodes(tree).approver, 1);
console.log('PASS approval v2 tree node add/remove and condition branches');

// 2) 前端表单权限过滤（r/w/h）
const fields = [
  { name: 'title', label: '标题', type: 'input', required: true },
  { name: 'amount', label: '金额', type: 'number', required: true },
  { name: 'reason', label: '事由', type: 'textarea' },
  { name: 'secret', label: '内部备注', type: 'input' },
];
const filtered = filterFormFieldsByPermissions(fields, { amount: 'r', secret: 'h' });
assert.deepEqual(
  filtered.map((f) => [f.name, f.permission]),
  [
    ['title', 'w'],
    ['amount', 'r'],
    ['reason', 'w'],
  ]
);
assert.equal(filtered.length, 3);
console.log('PASS approval v2 form permissions filter');

// 3) actionPermissions 按钮可见态矩阵
const permMatrix = {
  claim: true,
  unclaim: false,
  approve: true,
  reject: true,
  recall: true,
  withdraw: false,
  urge: true,
  addComment: true,
  transfer: true,
  delegate: true,
  return: true,
  addSign: true,
  reduceSign: false,
  proxyAudit: false,
};
const visible = resolveVisibleActions(permMatrix);
assert.deepEqual(visible, [
  'claim',
  'approve',
  'reject',
  'recall',
  'urge',
  'addComment',
  'transfer',
  'delegate',
  'return',
  'addSign',
]);
assert.equal(isActionVisible(permMatrix, 'unclaim'), false);
assert.equal(isActionVisible(permMatrix, 'approve'), true);
assert.equal(isActionVisible({}, 'approve'), false);
assert.deepEqual(resolveVisibleActions({}, 'x' as any), []);
console.log('PASS approval v2 actionPermissions visibility matrix');

// 4) 时间线递归平铺（含加签子任务）
const flat = flattenExecutions([
  { taskId: 't1', subExecutions: [{ taskId: 't1-sub-1' }, { taskId: 't1-sub-2', subExecutions: [{ taskId: 't1-sub-2-1' }] }] },
  { taskId: 't2' },
]);
assert.deepEqual(flat.map((x) => x.taskId), ['t1', 't1-sub-1', 't1-sub-2', 't1-sub-2-1', 't2']);
console.log('PASS approval v2 executions flatten');

// 5) 删除中间节点保留下游链 + 分支删除保护 + 1.0 老流程转换 + 审批节点筛选
let chain: FlowTreeNode[] = [newApproverNode('mid_1', '一审')];
chain = insertNodeAfter(chain, 'mid_1', newApproverNode('mid_2', '二审'));
chain = insertNodeAfter(chain, 'mid_2', newCCNode('mid_cc', '抄送'));
const afterRemoveMid = removeTreeNode(chain, 'mid_1');
assert.equal(afterRemoveMid.length, 1);
assert.equal(afterRemoveMid[0].id, 'mid_2');
assert.equal(afterRemoveMid[0].nodes?.[0].id, 'mid_cc');

let g2 = addConditionBranch(newConditionGroup('rg', '金额条件'));
assert.equal(g2.branches?.length, 3);
g2 = removeConditionBranch(g2, g2.branches![0].key);
assert.equal(g2.branches?.length, 2);
// 仅剩 1 个非默认分支时禁止继续删除，且默认分支禁止删除
const g2Protected = removeConditionBranch(g2, g2.branches![0].key);
assert.equal(g2Protected.branches?.length, 2);
const g2DefProtected = removeConditionBranch(g2, g2.branches![1].key);
assert.equal(g2DefProtected.branches?.length, 2);

const legacyTree = legacyNodesToTree(
  JSON.stringify([
    { nodeKey: 'n1', nodeName: '初审', approverType: 'user', approverIds: [8], signMode: 1 },
    { nodeKey: 'n2', nodeName: '会签复审', approverType: 'role', approverIds: [11, 12], signMode: 2 },
  ])
);
assert.equal(legacyTree.length, 2);
assert.equal(legacyTree[0].approver?.approveMode, 'single');
assert.equal(legacyTree[1].approver?.type, 'role');
assert.equal(legacyTree[1].approver?.approveMode, 'all');

const approversOnly = collectApproverNodes([
  { id: 'start', type: 'start', name: '发起人' },
  newApproverNode('ap_1', '初审'),
  newCCNode('cc_1', '抄送'),
]);
assert.deepEqual(approversOnly, [{ id: 'ap_1', name: '初审' }]);

// 5b) 根节点顶部插入、分支顶部插入与条件分支更新
const rootInserted = insertNodeAtRootStart([newApproverNode('r2', '二审')], newApproverNode('r1', '一审'));
assert.deepEqual(rootInserted.map((n) => n.id), ['r1', 'r2']);
const updatedGrp = updateConditionBranch(g2, g2.branches![0].key, { name: '小额报销', expression: 'msg.amount < 1000' });
assert.equal(updatedGrp.branches![0].name, '小额报销');
assert.equal(updatedGrp.branches![0].expression, 'msg.amount < 1000');
const prepended = prependNodeToBranch([updatedGrp], 'rg', updatedGrp.branches![0].key, newApproverNode('bp1', '分支首审'));
assert.equal(prepended[0].branches![0].nodes[0].id, 'bp1');

// 5c) 表单字段栅格宽度：100%/1/2/1/3/1/4 归一化与 12 栅格类映射
assert.deepEqual(
  FIELD_SPAN_OPTIONS.map((o) => [o.span, o.label]),
  [
    [12, '100%'],
    [6, '1/2'],
    [4, '1/3'],
    [3, '1/4'],
  ]
);
assert.equal(normalizeFieldSpan(undefined, 'input'), 12);
assert.equal(normalizeFieldSpan('', 'input'), 12);
assert.equal(normalizeFieldSpan(7, 'input'), 12);
assert.equal(normalizeFieldSpan(6, 'input'), 6);
assert.equal(normalizeFieldSpan(4, 'select'), 4);
assert.equal(normalizeFieldSpan(3, 'number'), 3);
assert.equal(normalizeFieldSpan(3, 'divider'), 12);
assert.equal(normalizeFieldSpan(3, 'alert'), 12);
assert.equal(fieldSpanClass({ colSpan: 6, type: 'input' }), 'fd-span-6');
assert.equal(fieldSpanClass({ type: 'input' }), 'fd-span-12');
assert.equal(fieldSpanClass(null), 'fd-span-12');

// 5d) 流程分类树过滤与父级候选排除
const categoryTreeForTest: ApprovalCategoryNode[] = [
  {
    id: 1,
    pid: 0,
    name: '财务审批',
    code: 'finance',
    children: [
      { id: 2, pid: 1, name: '费用报销', code: 'finance_reimburse', children: [] },
      { id: 3, pid: 1, name: '付款申请', code: 'finance_pay', children: [] },
    ],
  },
  { id: 4, pid: 0, name: '人事审批', code: 'hr', children: [] },
];
const filteredByName = filterCategoryTree(categoryTreeForTest, '报销');
assert.deepEqual(filteredByName.map((n) => n.id), [1]);
assert.deepEqual(filteredByName[0].children?.map((n) => n.id), [2]);
const filteredByCode = filterCategoryTree(categoryTreeForTest, 'finance_pay');
assert.deepEqual(filteredByCode.map((n) => n.id), [1]);
assert.deepEqual(filteredByCode[0].children?.map((n) => n.id), [3]);
assert.equal(filterCategoryTree(categoryTreeForTest, '').length, 2);
assert.equal(filterCategoryTree(categoryTreeForTest, '不存在').length, 0);
assert.deepEqual(excludeCategorySubtree(categoryTreeForTest, 1).map((n) => n.id), [4]);
const excludedChild = excludeCategorySubtree(categoryTreeForTest, 2);
assert.deepEqual(excludedChild.map((n) => n.id), [1, 4]);
assert.deepEqual(excludedChild[0].children?.map((n) => n.id), [3]);
assert.deepEqual(excludeCategorySubtree(categoryTreeForTest, 0).map((n) => n.id), [1, 4]);

// 5d-2) 新建子分类后自动展开父分类
assert.deepEqual(ensureCategoryParentExpanded(categoryTreeForTest, [0], 1), [0, 1]);
assert.deepEqual(ensureCategoryParentExpanded(categoryTreeForTest, [0, 1], 1), [0, 1]);
assert.deepEqual(ensureCategoryParentExpanded(categoryTreeForTest, [0], 4), [0]);
assert.deepEqual(ensureCategoryParentExpanded(categoryTreeForTest, [0], 999), [0]);
assert.deepEqual(ensureCategoryParentExpanded(categoryTreeForTest, [0], 0), [0]);

// 5e) 字段标识校验 validateFieldName
const fieldListForName = [
  { name: 'amount', type: 'money' },
  { name: 'reason', type: 'textarea' },
  { name: 'divider_1', type: 'divider' },
];
assert.equal(validateFieldName('amount', fieldListForName, 0), '');
assert.equal(validateFieldName('new_field_1', fieldListForName, 1), '');
assert.equal(validateFieldName('', fieldListForName, -1), '字段标识不能为空');
assert.equal(validateFieldName('expenseType', [{ name: 'amount', type: 'money' }], -1), '');
assert.equal(validateFieldName('Abc', fieldListForName, -1), '');
assert.equal(validateFieldName('123abc', fieldListForName, -1), '字段标识需以字母开头，仅支持字母（含大小写）、数字、下划线，最多 48 位');
assert.equal(validateFieldName('中文名', fieldListForName, -1), '字段标识需以字母开头，仅支持字母（含大小写）、数字、下划线，最多 48 位');
assert.equal(validateFieldName('_abc', fieldListForName, -1), '字段标识需以字母开头，仅支持字母（含大小写）、数字、下划线，最多 48 位');
assert.equal(validateFieldName('a'.repeat(49), fieldListForName, -1), '字段标识需以字母开头，仅支持字母（含大小写）、数字、下划线，最多 48 位');
assert.equal(validateFieldName('a'.repeat(48), fieldListForName, -1), '');
assert.equal(validateFieldName('bizType', fieldListForName, -1), '字段标识不能使用系统保留字段名');
assert.equal(validateFieldName('summary', fieldListForName, -1), '字段标识不能使用系统保留字段名');
assert.equal(validateFieldName('amount', fieldListForName, 1), '字段标识在当前表单中重复');
assert.equal(validateFieldName('divider_1', fieldListForName, 0), '字段标识在当前表单中重复');

// 5f) 明细子表合计计算（空行/小数精度/异常值归零）
assert.equal(sumSubtableColumn([], 'amount'), 0);
assert.equal(sumSubtableColumn([{ amount: 0.1 }, { amount: 0.2 }], 'amount'), 0.3);
assert.equal(sumSubtableColumn([{ amount: 10 }, { amount: '2.5' }, { amount: null }, { amount: '' }], 'amount'), 12.5);
assert.equal(sumSubtableColumn([{ amount: 'abc' }, { amount: NaN }, { amount: Infinity }, { amount: 5 }], 'amount'), 5);
assert.equal(sumSubtableColumn([{ amount: 1.005 }, { amount: 2.005 }], 'amount'), 3.01);
assert.equal(sumSubtableColumn([{ other: 99 }], 'amount'), 0);

// 5g) 表单快照 Diff 展示格式化
const diffAmount = { field: 'amount', label: '报销金额', before: 800, after: 1200, beforeLabel: '800', afterLabel: '1200' };
assert.deepEqual(formatSnapshotDiff(diffAmount), { label: '报销金额', before: '800', after: '1200' });
assert.equal(formatSnapshotDiffValue({ field: 'x', before: 0, after: '' }, 'before'), '0');
assert.equal(formatSnapshotDiffValue({ field: 'x', beforeLabel: '旧值', afterLabel: '新值' }, 'before'), '旧值');
assert.equal(formatSnapshotDiffValue({ field: 'x', before: null, after: undefined }, 'before'), '（空）');
assert.equal(formatSnapshotDiffValue({ field: 'x', before: { a: 1 }, after: [1, 2] }, 'after'), '[1,2]');
const diffSelect = { field: 'expenseType', label: '报销类型', before: 'office', after: 'travel', beforeLabel: '办公费', afterLabel: '差旅费' };
assert.equal(formatSnapshotDiff(diffSelect).before, '办公费');
assert.equal(formatSnapshotDiff(diffSelect).after, '差旅费');

// 5h) 重提剥离保留键、树形受控数据源拍平、明细子表子列必填校验
const stripped = stripReservedVariables({
  amount: 1200,
  reason: '新事由',
  summary: '¥800.00 · 旧事由',
  bizTitle: '旧标题',
  bizType: 'approval_form',
  fallback_policy: 'tenant_admin',
  proxy_actor: '1',
});
assert.deepEqual(stripped, { amount: 1200, reason: '新事由' });

const flatDepts = flattenTreeOptions([
  { label: '总公司', value: '1', children: [{ label: '研发部', value: '2', children: [{ label: '后端组', value: '3' }] }] },
]);
assert.deepEqual(
  flatDepts.map((o) => [o.value, o.label]),
  [
    ['1', '总公司'],
    ['2', '总公司 / 研发部'],
    ['3', '总公司 / 研发部 / 后端组'],
  ]
);

const subtableSchema = [
  {
    name: 'items',
    label: '报销明细',
    type: 'subtable',
    required: true,
    columns: [
      { key: 'name', label: '项目', type: 'input', required: true },
      { key: 'amount', label: '金额', type: 'money', required: true },
    ],
  },
];
assert.equal(validateFormValues(subtableSchema, { items: [] }), '请填写必填项：报销明细');
assert.equal(
  validateFormValues(subtableSchema, { items: [{ name: '打车', amount: null }] }),
  '请填写必填项：报销明细第1行·金额'
);
assert.equal(validateFormValues(subtableSchema, { items: [{ name: '打车', amount: 88 }] }), '');

// 5i) 运行态工具函数：节点徽标与停留时长格式化
const currentState: RuntimeNodeState = { status: 'current', assignees: ['刘芳', '李明'], stayMinutes: 135 };
assert.deepEqual(resolveNodeRuntimeBadge(currentState), {
  status: 'current',
  mark: '●',
  label: '当前审批中',
  className: 'rt-node-current',
});
assert.deepEqual(resolveNodeRuntimeBadge({ status: 'completed' }), {
  status: 'completed',
  mark: '✓',
  label: '已通过',
  className: 'rt-node-completed',
});
assert.deepEqual(resolveNodeRuntimeBadge({ status: 'rejected' }), {
  status: 'rejected',
  mark: '✕',
  label: '已驳回',
  className: 'rt-node-rejected',
});
assert.deepEqual(resolveNodeRuntimeBadge({ status: 'pending' }), {
  status: 'pending',
  mark: '○',
  label: '未到达',
  className: 'rt-node-pending',
});
assert.deepEqual(resolveNodeRuntimeBadge(null), {
  status: 'pending',
  mark: '○',
  label: '未到达',
  className: 'rt-node-pending',
});
assert.equal(formatStayDuration(0), '0分钟');
assert.equal(formatStayDuration(15), '15分钟');
assert.equal(formatStayDuration(60), '1小时');
assert.equal(formatStayDuration(135), '2小时15分');
assert.equal(formatStayDuration(1440), '1天');
assert.equal(formatStayDuration(1500), '1天1小时');
assert.equal(formatStayDuration(-5), '0分钟');
assert.equal(formatStayDuration('abc'), '0分钟');
console.log('PASS approval v4 runtime badge and stay duration');

// 6) 静态防回归：禁止调用不存在的 dict.getOptions() 及错位字典键 approvalEmptyApprover
const currentDir = path.dirname(fileURLToPath(import.meta.url));
const approvalViewsDir = path.resolve(currentDir, '../src/views/addons/approval');
const walkVueTs = (dir: string): string[] => {
  const out: string[] = [];
  for (const ent of fs.readdirSync(dir, { withFileTypes: true })) {
    const full = path.join(dir, ent.name);
    if (ent.isDirectory()) out.push(...walkVueTs(full));
    else if (/\.(vue|ts)$/.test(ent.name)) out.push(full);
  }
  return out;
};
for (const file of walkVueTs(approvalViewsDir)) {
  const src = fs.readFileSync(file, 'utf8');
  assert.ok(!src.includes('dict.getOptions('), `found invalid dict.getOptions() in ${file}`);
  assert.ok(!src.includes('approvalEmptyApprover'), `found stale dict key approvalEmptyApprover in ${file}`);
  assert.ok(!src.includes('n-layout-page-header'), `found forbidden n-layout-page-header in ${file}`);
  // 前端硬红线：零内联 style（含 :style 绑定）。
  assert.ok(!/\sstyle\s*=/.test(src), `found inline style attribute in ${file}`);
  assert.ok(!/\s:style\s*=/.test(src), `found inline :style binding in ${file}`);
  // Naive UI 自闭合 <n-tab-pane tab="..."/> 在无子槽时运行期标签渲染为空，必须使用 #tab 插槽。
  assert.ok(!/<n-tab-pane[^>]*\btab=/.test(src), `n-tab-pane tab prop without #tab slot in ${file}`);
  // Naive UI n-code 必须注入 hljs，否则运行期控制台报 [naive/code]: hljs is not set.
  for (const tag of src.match(/<n-code\b[^>]*>/g) || []) {
    assert.ok(tag.includes(':hljs='), `n-code without hljs in ${file}: ${tag}`);
  }
}
// 6a) TreeCanvas 只读运行态连线防回归：不得在连线容器上直接 v-if="!readonly"，避免连线消失
const treeCanvasSrc = fs.readFileSync(path.join(approvalViewsDir, 'flow/TreeCanvas.vue'), 'utf8');
const treeCanvasNodeSrc = fs.readFileSync(path.join(approvalViewsDir, 'flow/TreeCanvasNode.vue'), 'utf8');
assert.ok(!/<div[^>]*v-if="!readonly"[^>]*class="[^"]*root-connector/.test(treeCanvasSrc), 'TreeCanvas .root-connector must stay rendered in readonly mode');
assert.ok(!/<div[^>]*v-if="!readonly"[^>]*class="[^"]*connector-slot/.test(treeCanvasNodeSrc), 'TreeCanvasNode .connector-slot must stay rendered in readonly mode');
assert.ok(treeCanvasSrc.includes('instanceStatus?: string'), 'TreeCanvas must accept instanceStatus prop for accurate canceled/terminated end card');
// 6b) 审批工作台详情固定底部操作栏布局防回归
const taskIndexSrc = fs.readFileSync(path.join(approvalViewsDir, 'task/index.vue'), 'utf8');
const wbHeightMatch = taskIndexSrc.match(/\.wb-body\s*\{[\s\S]*?height:\s*calc\(100vh\s*-\s*(\d+)px\)/);
assert.ok(wbHeightMatch, 'task/index.vue .wb-body must constrain height with calc(100vh - N px)');
assert.ok(Number(wbHeightMatch[1]) >= 120, `task/index.vue .wb-body height offset too small (${wbHeightMatch[1]}px), bottom action bar will be pushed below viewport`);
assert.ok(Number(wbHeightMatch[1]) <= 140, `task/index.vue .wb-body height offset too large (${wbHeightMatch[1]}px), action bar will float above bottom`);
assert.ok(taskIndexSrc.includes('class="approval-workbench-page"'), 'workbench page lock class missing');
assert.ok(
  taskIndexSrc.includes('.workbench-card :deep(.n-card-content:first-child)') &&
    /\.workbench-card\s*:deep\(\.n-card-content:first-child\)\s*\{[\s\S]*?padding(-bottom)?:\s*0/.test(taskIndexSrc),
  'workbench card :first-child padding must be 0 to beat common.less body .proCard specificity'
);
const commonLess = fs.readFileSync(path.resolve(currentDir, '../src/styles/common.less'), 'utf8');
assert.ok(!commonLess.includes('html:has(.approval-workbench-page)'), 'workbench page must not trap outer window with overflow: hidden');
// 审批工作台：顶部视图 Tab 已迁移到左侧分类导航，标签每行最多 2 个汉字，且移除顶部刷新按钮。
assert.ok(taskIndexSrc.includes('class="wb-nav"') && taskIndexSrc.includes('class="wb-nav-item"'), 'left category nav missing');
assert.ok(/\.wb-nav-label\s*\{[\s\S]*?width:\s*2em;[\s\S]*?word-break:\s*break-all;/.test(taskIndexSrc), 'left tab labels must wrap every 2 Chinese characters');
assert.ok(!taskIndexSrc.includes('view-tabs-right') && !taskIndexSrc.includes('@click="refreshAll"'), 'workbench top refresh button must be removed');
const detailPaneSrc = fs.readFileSync(path.join(approvalViewsDir, 'task/ApprovalDetailPane.vue'), 'utf8');
assert.ok(/\.detail-scroll-zone\s*\{[\s\S]*?flex:\s*1[^;]*;[\s\S]*?min-height:\s*0;[\s\S]*?overflow:\s*hidden;/.test(detailPaneSrc), 'detail-scroll-zone must be flex:1/min-height:0/overflow:hidden so tab headers stay fixed');
assert.ok(/\.detail-scroll-zone\s+\.detail-tabs\s+:deep\(\.n-tab-pane\)\s*\{[\s\S]*?overflow-y:\s*auto;/.test(detailPaneSrc), 'tab pane body must scroll independently while tab headers remain fixed');
assert.ok(/\.action-bar\s*\{[\s\S]*?flex-shrink:\s*0;/.test(detailPaneSrc), 'action-bar must be flex-shrink:0 fixed footer');
assert.ok(/@media print\s*\{[\s\S]*?\.action-bar\s*\{[\s\S]*?display:\s*none\s*!important;/.test(detailPaneSrc), 'action-bar must hide in print media');
assert.ok(
  detailPaneSrc.includes(`querySelector('[data-runtime-status="current"]')`) &&
    detailPaneSrc.includes("closest('.tree-canvas-viewport')") &&
    detailPaneSrc.includes("behavior: 'smooth'"),
  'flow chart tab must scroll only inside .tree-canvas-viewport without scrolling outer window'
);
// Naive UI NSpace 会给所有子项包裹固定 key:1 的 div，动态 v-if 子项切换时会累积重复按钮 DOM；固定操作栏禁止使用 n-space，且操作栏必须位于 #approval-print-area 之外以免 print-js 打出按钮。
const printAreaStart = detailPaneSrc.indexOf('id="approval-print-area"');
const actionBarMatch = detailPaneSrc.match(/<div[^>]*class="action-bar">/);
assert.ok(printAreaStart > 0 && actionBarMatch && actionBarMatch.index !== undefined, 'print area and action-bar container must exist');
const actionBarStart = actionBarMatch.index;
const actionBarEnd = detailPaneSrc.indexOf('</div>\n        </div>\n      </template>', actionBarStart);
assert.ok(actionBarEnd > actionBarStart, 'action-bar closing structure missing');
assert.ok(!detailPaneSrc.slice(actionBarStart, actionBarEnd).includes('<n-space'), 'action-bar must not use n-space around dynamic v-if action buttons');
assert.ok(detailPaneSrc.includes('class="action-bar-buttons"'), 'action-bar-buttons flex container missing');
// 6c) 全局固定多页签（TagsView + Layout）防回归：必须使用 position: sticky 并开放祖先 overflow-y: visible
const tagsViewSrc = fs.readFileSync(path.resolve(currentDir, '../src/layout/components/TagsView/index.vue'), 'utf8');
const layoutSrc = fs.readFileSync(path.resolve(currentDir, '../src/layout/index.vue'), 'utf8');
assert.ok(/\.tabs-view-fix\s*\{[\s\S]*?position:\s*sticky;/.test(tagsViewSrc), 'TagsView .tabs-view-fix must use position: sticky');
assert.ok(!tagsViewSrc.includes('onScroll'), 'TagsView must not retain stale onScroll listener or removeEventListener reference');
assert.ok(layoutSrc.includes('overflow: visible;'), 'layout must keep overflow: visible on sticky ancestor wrappers');
assert.ok(
  layoutSrc.includes('class="layout-main"') &&
    /\.layout-main\s*\{[\s\S]*?min-width:\s*0;/.test(layoutSrc) &&
    /\.layout-content\s*\{[\s\S]*?min-width:\s*0;/.test(layoutSrc),
  'right layout flex item must set min-width: 0 so scroll-x tables shrink inside viewport instead of widening the page'
);
console.log('PASS approval v2 hardening (reparent, branch-remove, legacy-tree, no dict.getOptions)');
