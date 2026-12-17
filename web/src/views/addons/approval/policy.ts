// 审批中心 2.0 纯函数策略：树形流程编辑、表单字段权限过滤、动作按钮可见态矩阵。
// 纯 TS（无 Vue/Naive 依赖），供设计器/工作台与单测共享。

export interface FormFieldOption {
  label: string;
  value: string | number;
}

export interface FormFieldSchema {
  name: string;
  label: string;
  type: string;
  required?: boolean;
  placeholder?: string;
  description?: string;
  options?: FormFieldOption[];
  dictType?: string;
  defaultValue?: any;
  multiple?: boolean;
  precision?: number;
  step?: number;
  min?: number | null;
  max?: number | null;
  showChinese?: boolean;
  maxNumber?: number;
  [key: string]: any;
}

export interface ApproverSpec {
  type: string;
  userIds?: string[];
  roleIds?: string[];
  deptIds?: string[];
  levels?: number;
  expression?: string;
  approveMode?: string;
  voteRule?: { type: string; value?: number };
  selfApproval?: string;
  emptyApproverPolicy?: string;
  rejectStrategy?: string;
  rejectTarget?: string;
  timeout?: { dueInMinutes: number; action: string };
}

export interface FlowTreeNode {
  id: string;
  type: string; // start | approver | cc | conditionGroup
  name: string;
  description?: string;
  approver?: ApproverSpec;
  cc?: { userIds: string[] };
  nodes?: FlowTreeNode[];
  branches?: ConditionBranch[];
  actionPermissions?: Record<string, boolean>;
  formPermissions?: Record<string, string>;
}

export interface ConditionBranch {
  key: string;
  name: string;
  expression: string;
  isDefault?: boolean;
  nodes: FlowTreeNode[];
}

export interface FlowTree {
  nodes: FlowTreeNode[];
}

export function newApproverNode(id: string, name = '审批节点'): FlowTreeNode {
  return {
    id,
    type: 'approver',
    name,
    approver: {
      type: 'user',
      userIds: [],
      roleIds: [],
      deptIds: [],
      levels: 1,
      approveMode: 'single',
      selfApproval: 'none',
      emptyApproverPolicy: 'tenant_admin',
      rejectStrategy: 'terminate',
    },
  };
}

export function newCCNode(id: string, name = '抄送节点'): FlowTreeNode {
  return { id, type: 'cc', name, cc: { userIds: [] } };
}

export function newConditionGroup(id: string, name = '条件分支'): FlowTreeNode {
  return {
    id,
    type: 'conditionGroup',
    name,
    branches: [
      { key: `${id}_branch_1`, name: '条件分支 1', expression: '', isDefault: false, nodes: [] },
      { key: `${id}_default`, name: '默认分支', expression: '', isDefault: true, nodes: [] },
    ],
  };
}

export function newConditionBranch(index: number, groupId: string): ConditionBranch {
  return {
    key: `${groupId}_branch_${index}`,
    name: `条件分支 ${index}`,
    expression: '',
    isDefault: false,
    nodes: [],
  };
}

/** 向树中某节点后插入 newNode；targetId 为空时插入根序列末尾。返回新数组（不修改原树）。 */
export function insertNodeAfter(nodes: FlowTreeNode[], targetId: string, newNode: FlowTreeNode): FlowTreeNode[] {
  if (!targetId) {
    return [...nodes, newNode];
  }
  let inserted = false;
  const walk = (list: FlowTreeNode[]): FlowTreeNode[] => {
    const out: FlowTreeNode[] = [];
    for (const node of list) {
      const cloned: FlowTreeNode = { ...node };
      if (cloned.nodes) cloned.nodes = [...cloned.nodes];
      if (cloned.branches) {
        cloned.branches = cloned.branches.map((b) => ({ ...b, nodes: [...(b.nodes || [])] }));
      }
      out.push(cloned);
      if (cloned.id === targetId && !inserted) {
        if (cloned.nodes) {
          cloned.nodes = [newNode, ...cloned.nodes];
        } else {
          cloned.nodes = [newNode];
        }
        inserted = true;
        continue;
      }
      if (cloned.nodes && cloned.nodes.length > 0) {
        cloned.nodes = walk(cloned.nodes);
      }
      if (cloned.branches) {
        cloned.branches = cloned.branches.map((b) => ({
          ...b,
          nodes: b.nodes && b.nodes.length ? walk(b.nodes) : b.nodes,
        }));
      }
      out.push(...[]); // keep order
    }
    return out;
  };
  const result = walk(nodes);
  return inserted ? result : [...nodes, newNode];
}

/** 在指定条件分支的节点列表末尾追加节点。 */
export function appendNodeToBranch(
  nodes: FlowTreeNode[],
  groupId: string,
  branchKey: string,
  newNode: FlowTreeNode
): FlowTreeNode[] {
  const walk = (list: FlowTreeNode[]): FlowTreeNode[] =>
    list.map((node) => {
      const cloned: FlowTreeNode = { ...node };
      if (cloned.nodes) cloned.nodes = [...cloned.nodes];
      if (cloned.branches) {
        cloned.branches = cloned.branches.map((b) => ({ ...b, nodes: [...(b.nodes || [])] }));
      }
      if (cloned.type === 'conditionGroup' && cloned.id === groupId && cloned.branches) {
        cloned.branches = cloned.branches.map((b) =>
          b.key === branchKey ? { ...b, nodes: [...(b.nodes || []), newNode] } : b
        );
        return cloned;
      }
      if (cloned.nodes && cloned.nodes.length) cloned.nodes = walk(cloned.nodes);
      if (cloned.branches) {
        cloned.branches = cloned.branches.map((b) => ({
          ...b,
          nodes: b.nodes && b.nodes.length ? walk(b.nodes) : b.nodes,
        }));
      }
      return cloned;
    });
  return walk(nodes);
}

/** 从树中移除指定节点，保留并提升其下游串行节点（避免误删整条下游链）。 */
export function removeTreeNode(nodes: FlowTreeNode[], targetId: string): FlowTreeNode[] {
  const walk = (list: FlowTreeNode[]): FlowTreeNode[] => {
    const out: FlowTreeNode[] = [];
    for (const node of list) {
      if (node.id === targetId) {
        if (node.nodes && node.nodes.length > 0) {
          out.push(...walk(node.nodes));
        }
        continue;
      }
      const cloned: FlowTreeNode = { ...node };
      if (cloned.nodes) cloned.nodes = walk(cloned.nodes);
      if (cloned.branches) {
        cloned.branches = cloned.branches.map((b) => ({ ...b, nodes: walk(b.nodes || []) }));
      }
      out.push(cloned);
    }
    return out;
  };
  return walk(nodes);
}

/** 在条件组中新增分支。 */
export function addConditionBranch(group: FlowTreeNode): FlowTreeNode {
  const branches = [...(group.branches || [])];
  const index = branches.filter((b) => !b.isDefault).length + 1;
  const defaults = branches.filter((b) => b.isDefault);
  const others = branches.filter((b) => !b.isDefault);
  others.push(newConditionBranch(index, group.id));
  return { ...group, branches: [...others, ...defaults] };
}

/** 从条件组中移除指定非默认分支（至少保留一个非默认分支）。 */
export function removeConditionBranch(group: FlowTreeNode, branchKey: string): FlowTreeNode {
  const branches = [...(group.branches || [])];
  const target = branches.find((b) => b.key === branchKey);
  if (!target || target.isDefault) return group;
  const nonDefaults = branches.filter((b) => !b.isDefault);
  if (nonDefaults.length <= 1) return group;
  return { ...group, branches: branches.filter((b) => b.key !== branchKey) };
}

/** 收集树中所有审批节点（用于驳回指定目标节点选项）。 */
export function collectApproverNodes(nodes: FlowTreeNode[] = []): Array<{ id: string; name: string }> {
  const list: Array<{ id: string; name: string }> = [];
  const walk = (items: FlowTreeNode[]) => {
    for (const n of items || []) {
      if (!n) continue;
      if (n.type === 'approver' && n.id) {
        list.push({ id: n.id, name: n.name || n.id });
      }
      if (n.nodes) walk(n.nodes);
      if (n.branches) {
        for (const b of n.branches) walk(b.nodes || []);
      }
    }
  };
  walk(nodes);
  return list;
}

/** 将 1.0 线性 nodesJson 转换为 2.0 树节点数组（用于向后兼容编辑老流程）。 */
export function legacyNodesToTree(nodesJson: any): FlowTreeNode[] {
  let list: any[] = [];
  if (Array.isArray(nodesJson)) {
    list = nodesJson;
  } else if (typeof nodesJson === 'string') {
    const raw = nodesJson.trim();
    if (!raw || raw === '[]') return [];
    try {
      const parsed = JSON.parse(raw);
      if (Array.isArray(parsed)) list = parsed;
    } catch {
      return [];
    }
  }
  const result: FlowTreeNode[] = [];
  for (let i = 0; i < list.length; i++) {
    const item = list[i];
    if (!item) continue;
    const approverType = item.approverType === 'role' ? 'role' : 'user';
    const rawIds = Array.isArray(item.approverIds) ? item.approverIds.map((v: any) => String(v)) : [];
    const approveMode = Number(item.signMode) === 2 ? 'all' : 'single';
    const node = newApproverNode(item.nodeKey || `node_${i + 1}`, item.nodeName || `审批环节${i + 1}`);
    node.approver = {
      ...(node.approver || { type: approverType }),
      type: approverType,
      userIds: approverType === 'user' ? rawIds : [],
      roleIds: approverType === 'role' ? rawIds : [],
      approveMode,
    };
    result.push(node);
  }
  return result;
}

/** 在根节点序列最前面（紧接发起人之后）插入新节点。 */
export function insertNodeAtRootStart(nodes: FlowTreeNode[], newNode: FlowTreeNode): FlowTreeNode[] {
  return [newNode, ...(nodes || [])];
}

/** 在指定条件分支的节点列表顶部（紧接条件卡片之后）插入节点。 */
export function prependNodeToBranch(
  nodes: FlowTreeNode[],
  groupId: string,
  branchKey: string,
  newNode: FlowTreeNode
): FlowTreeNode[] {
  const walk = (list: FlowTreeNode[]): FlowTreeNode[] =>
    list.map((node) => {
      const cloned: FlowTreeNode = { ...node };
      if (cloned.nodes) cloned.nodes = [...cloned.nodes];
      if (cloned.branches) {
        cloned.branches = cloned.branches.map((b) => ({ ...b, nodes: [...(b.nodes || [])] }));
      }
      if (cloned.type === 'conditionGroup' && cloned.id === groupId && cloned.branches) {
        cloned.branches = cloned.branches.map((b) =>
          b.key === branchKey ? { ...b, nodes: [newNode, ...(b.nodes || [])] } : b
        );
        return cloned;
      }
      if (cloned.nodes && cloned.nodes.length) cloned.nodes = walk(cloned.nodes);
      if (cloned.branches) {
        cloned.branches = cloned.branches.map((b) => ({
          ...b,
          nodes: b.nodes && b.nodes.length ? walk(b.nodes) : b.nodes,
        }));
      }
      return cloned;
    });
  return walk(nodes);
}

/** 更新条件组中某一条分支的名称/表达式。 */
export function updateConditionBranch(
  group: FlowTreeNode,
  branchKey: string,
  patch: Partial<Pick<ConditionBranch, 'name' | 'expression'>>
): FlowTreeNode {
  const branches = (group.branches || []).map((b) =>
    b.key === branchKey ? { ...b, ...patch } : b
  );
  return { ...group, branches };
}

/** 生成条件分支 DSL cases（默认分支不生成 case）。 */
export function buildConditionCases(branches: ConditionBranch[] = []): Array<{ case: string; then: string }> {
  return branches
    .filter((b) => !b.isDefault && String(b.expression || '').trim() !== '')
    .map((b) => ({ case: String(b.expression).trim(), then: b.key }));
}

/** 统计树中审批/抄送/条件节点数量。 */
export function countTreeNodes(nodes: FlowTreeNode[] = []): { approver: number; cc: number; condition: number } {
  const count = { approver: 0, cc: 0, condition: 0 };
  const walk = (list: FlowTreeNode[]) => {
    for (const n of list || []) {
      if (n.type === 'approver') count.approver++;
      else if (n.type === 'cc') count.cc++;
      else if (n.type === 'conditionGroup') count.condition++;
      if (n.nodes) walk(n.nodes);
      if (n.branches) {
        for (const b of n.branches) walk(b.nodes || []);
      }
    }
  };
  walk(nodes || []);
  return count;
}

/** 表单字段权限过滤：h 隐藏 / r 只读 / w 或缺省可写。 */
export function filterFormFieldsByPermissions(
  fields: FormFieldSchema[] = [],
  formPermissions: Record<string, string> = {}
): Array<FormFieldSchema & { permission: 'r' | 'w' | 'h' }> {
  const out: Array<FormFieldSchema & { permission: 'r' | 'w' | 'h' }> = [];
  for (const field of fields || []) {
    if (!field || !field.name) continue;
    const permRaw = String(formPermissions?.[field.name] || '').toLowerCase();
    const permission: 'r' | 'w' | 'h' = permRaw === 'h' ? 'h' : permRaw === 'r' ? 'r' : 'w';
    if (permission === 'h') continue;
    out.push({ ...field, permission });
  }
  return out;
}

/** 动作按钮可见态矩阵：仅 true 视为可用。 */
export function resolveVisibleActions(actionPermissions: Record<string, any> = {}): string[] {
  const keys = [
    'claim',
    'unclaim',
    'approve',
    'reject',
    'recall',
    'withdraw',
    'urge',
    'addComment',
    'transfer',
    'delegate',
    'return',
    'addSign',
    'reduceSign',
    'proxyAudit',
  ];
  return keys.filter((key) => actionPermissions && actionPermissions[key] === true);
}

export function isActionVisible(actionPermissions: Record<string, any> = {}, key: string): boolean {
  return !!actionPermissions && actionPermissions[key] === true;
}

/** 从审批详情 extraction 递归收集时间线平铺列表（含加签子任务）。 */
export function flattenExecutions(executions: any[] = []): any[] {
  const out: any[] = [];
  const walk = (list: any[]) => {
    for (const item of list || []) {
      if (!item) continue;
      out.push(item);
      if (item.subExecutions && item.subExecutions.length) {
        walk(item.subExecutions);
      }
    }
  };
  walk(executions || []);
  return out;
}

/** 审批流节点增删后重排节点 id 保证唯一（用于新建节点）。 */
export function nextNodeId(prefix: string, existing: string[] = []): string {
  const used = new Set(existing);
  let i = 1;
  while (used.has(`${prefix}_${i}`)) i++;
  return `${prefix}_${i}`;
}

export function collectNodeIds(nodes: FlowTreeNode[] = []): string[] {
  const ids: string[] = [];
  const walk = (list: FlowTreeNode[]) => {
    for (const n of list || []) {
      if (n.id) ids.push(n.id);
      if (n.nodes) walk(n.nodes);
      if (n.branches) for (const b of n.branches) walk(b.nodes || []);
    }
  };
  walk(nodes || []);
  return ids;
}

/** 通过动态路由表按菜单名查找审批工作台路由路径（不硬编码菜单路径）。 */
export function resolveApprovalRoutePath(
  routes: Array<{ name?: unknown; path?: string }>,
  menuName = 'approval_task'
): string {
  if (!Array.isArray(routes)) return '';
  const found = routes.find((route) => route && String(route.name) === menuName);
  return found?.path || '';
}

export function buildApprovalJumpPath(routePath: string, instanceId: string): string {
  const raw = String(routePath || '').trim();
  if (!raw) return '';
  const base = raw.split('?')[0].replace(/\/+$/, '');
  if (!base) return '';
  return `${base}?instanceId=${encodeURIComponent(String(instanceId || ''))}`;
}
