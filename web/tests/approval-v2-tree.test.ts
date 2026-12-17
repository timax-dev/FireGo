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
  resolveVisibleActions,
  isActionVisible,
  flattenExecutions,
  type FlowTreeNode,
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

// 6) 静态防回归：禁止调用不存在的 dict.getOptions()（useDictStore 只有 getOption / getOptionUnRef）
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
}
console.log('PASS approval v2 hardening (reparent, branch-remove, legacy-tree, no dict.getOptions)');
