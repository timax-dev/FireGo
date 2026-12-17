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
  /** 栅格宽度（12 栅格）：12=100%、6=1/2、4=1/3、3=1/4，缺省按 12 处理 */
  colSpan?: number;
  [key: string]: any;
}

export interface FieldSpanOption {
  span: number;
  label: string;
  title: string;
  glyphClass: string;
}

export const FIELD_SPAN_OPTIONS: FieldSpanOption[] = [
  { span: 12, label: '100%', title: '整行 100%', glyphClass: 'fd-width-glyph-full' },
  { span: 6, label: '1/2', title: '半行 1/2', glyphClass: 'fd-width-glyph-half' },
  { span: 4, label: '1/3', title: '三分之一行 1/3', glyphClass: 'fd-width-glyph-third' },
  { span: 3, label: '1/4', title: '四分之一行 1/4', glyphClass: 'fd-width-glyph-quarter' },
];

/** 归一化字段栅格宽度：布局字段固定整行，非法值回退整行。 */
export function normalizeFieldSpan(value: any, type?: string): number {
  if (type === 'divider' || type === 'alert') return 12;
  const span = Number(value);
  return FIELD_SPAN_OPTIONS.some((opt) => opt.span === span) ? span : 12;
}

/** 字段宽度对应 12 栅格 CSS 类。 */
export function fieldSpanClass(field: Pick<FormFieldSchema, 'colSpan' | 'type'> | null | undefined): string {
  return `fd-span-${normalizeFieldSpan(field?.colSpan, field?.type)}`;
}

export interface ApprovalSnapshotDiff {
  field: string;
  label?: string;
  before?: any;
  after?: any;
  beforeLabel?: string;
  afterLabel?: string;
}

/** 快照 Diff 单侧展示文本：优先翻译后的 label，其次原始值，空值显示（空）。 */
export function formatSnapshotDiffValue(
  item: ApprovalSnapshotDiff | null | undefined,
  side: 'before' | 'after'
): string {
  if (!item) return '';
  const label = side === 'before' ? item.beforeLabel : item.afterLabel;
  const raw = side === 'before' ? item.before : item.after;
  if (label !== undefined && label !== null && String(label).trim() !== '') {
    return String(label);
  }
  if (raw === null || raw === undefined || raw === '') return '（空）';
  if (typeof raw === 'object') {
    try {
      return JSON.stringify(raw);
    } catch {
      return String(raw);
    }
  }
  return String(raw);
}

/** 格式化一条字段修改记录，返回字段名与修改前后文本。 */
export function formatSnapshotDiff(item: ApprovalSnapshotDiff | null | undefined): {
  label: string;
  before: string;
  after: string;
} {
  return {
    label: String(item?.label || item?.field || ''),
    before: formatSnapshotDiffValue(item, 'before'),
    after: formatSnapshotDiffValue(item, 'after'),
  };
}

export const RESERVED_FIELD_NAMES = ['bizType', 'bizTitle', 'flowName', 'summary'];

const ENGINE_RESERVED_PREFIXES = ['fallback_', 'proxy_', 'reassign_', 'transfer_', 'sign_', '_gflow_'];

/** 剥离提交/重提表单数据中的系统保留键与引擎保留键，防止旧摘要固化或引擎拒绝写入。 */
export function stripReservedVariables(vars: Record<string, any> | null | undefined): Record<string, any> {
  const out: Record<string, any> = {};
  for (const [k, v] of Object.entries(vars || {})) {
    const key = String(k || '').trim();
    if (!key) continue;
    if (RESERVED_FIELD_NAMES.includes(key) || key === 'bizId' || key === 'jumpPath' || key === 'flowKey' || key === 'instanceId') {
      continue;
    }
    if (key === '_sequentialAssignees' || ENGINE_RESERVED_PREFIXES.some((p) => key.startsWith(p))) {
      continue;
    }
    out[key] = v;
  }
  return out;
}

/** 拍平树形受控数据源供 select/radio/checkbox 渲染与只读翻译，保留层级路径标签。 */
export function flattenTreeOptions(
  items: Array<Record<string, any>> = [],
  parentPath = ''
): Array<{ label: string; value: any; rawLabel: string }> {
  const out: Array<{ label: string; value: any; rawLabel: string }> = [];
  for (const item of items || []) {
    if (!item) continue;
    const rawLabel = String(item.label ?? item.value ?? '');
    const fullLabel = parentPath ? `${parentPath} / ${rawLabel}` : rawLabel;
    out.push({ label: fullLabel, value: item.value, rawLabel });
    if (Array.isArray(item.children) && item.children.length > 0) {
      out.push(...flattenTreeOptions(item.children, fullLabel));
    }
  }
  return out;
}

/** 统一校验表单字段与明细子表子列必填项；通过返回空字符串，否则返回首个缺失项文案。 */
export function validateFormValues(
  schemaFields: Array<FormFieldSchema> = [],
  values: Record<string, any> | null | undefined = {}
): string {
  const isEmpty = (val: any) =>
    val === undefined ||
    val === null ||
    (typeof val === 'string' && val.trim() === '') ||
    (Array.isArray(val) && val.length === 0);

  for (const f of schemaFields || []) {
    if (!f || isLayoutFieldType(f.type)) continue;
    const val = values?.[f.name];
    if (f.required && isEmpty(val)) {
      return `请填写必填项：${f.label || f.name}`;
    }
    if (f.type === 'subtable' && Array.isArray(val) && val.length > 0 && Array.isArray(f.columns)) {
      for (let rowIdx = 0; rowIdx < val.length; rowIdx++) {
        const row = val[rowIdx] || {};
        for (const col of f.columns) {
          if (!col?.required) continue;
          if (isEmpty(row[col.key])) {
            return `请填写必填项：${f.label || f.name}第${rowIdx + 1}行·${col.label || col.key}`;
          }
        }
      }
    }
  }
  return '';
}

export function isLayoutFieldType(type?: string): boolean {
  return type === 'divider' || type === 'alert';
}

/**
 * 校验表单字段标识（流程变量名）：
 * 必填、^[A-Za-z][A-Za-z0-9_]{0,47}$（兼容历史 camelCase 字段）、不得使用系统保留键、同表单唯一。
 * 返回空字符串表示合法，否则返回可读错误信息。
 */
export function validateFieldName(
  name: any,
  allFields: Array<{ name?: string; type?: string }> = [],
  currentIndex = -1
): string {
  const value = String(name ?? '').trim();
  if (!value) return '字段标识不能为空';
  if (RESERVED_FIELD_NAMES.includes(value)) return '字段标识不能使用系统保留字段名';
  if (!/^[A-Za-z][A-Za-z0-9_]{0,47}$/.test(value)) {
    return '字段标识需以字母开头，仅支持字母（含大小写）、数字、下划线，最多 48 位';
  }
  const fields = Array.isArray(allFields) ? allFields : [];
  for (let i = 0; i < fields.length; i++) {
    if (i === currentIndex) continue;
    const f = fields[i];
    if (!f) continue;
    if (String(f.name ?? '').trim() === value) {
      return '字段标识在当前表单中重复';
    }
  }
  return '';
}

/** 明细子表整列求和：忽略空行/非数字/异常值，保留两位小数避免浮点误差。 */
export function sumSubtableColumn(
  rows: Array<Record<string, any>> = [],
  columnKey = ''
): number {
  let sum = 0;
  for (const row of rows || []) {
    if (!row || !columnKey) continue;
    const raw = row[columnKey];
    if (raw === null || raw === undefined || raw === '') continue;
    const n = Number(raw);
    if (!Number.isFinite(n)) continue;
    sum += n;
  }
  return Math.round((sum + Number.EPSILON) * 100) / 100;
}

export interface ApprovalCategoryNode {
  id: number;
  pid: number;
  name: string;
  code: string;
  sort?: number;
  isExternal?: boolean;
  effectiveExternal?: boolean;
  flowCount?: number;
  totalFlowCount?: number;
  children?: ApprovalCategoryNode[];
  [key: string]: any;
}

/** 流程分类树关键字过滤：匹配名称或编码，保留命中子节点的父级路径。 */
export function filterCategoryTree(
  nodes: ApprovalCategoryNode[] = [],
  keyword = ''
): ApprovalCategoryNode[] {
  const kw = String(keyword || '').trim().toLowerCase();
  if (!kw) return nodes || [];
  const walk = (list: ApprovalCategoryNode[]): ApprovalCategoryNode[] => {
    const out: ApprovalCategoryNode[] = [];
    for (const node of list || []) {
      if (!node) continue;
      const selfMatch =
        String(node.name || '').toLowerCase().includes(kw) ||
        String(node.code || '').toLowerCase().includes(kw);
      const matchedChildren = walk(node.children || []);
      if (selfMatch) {
        out.push({ ...node, children: node.children || [] });
      } else if (matchedChildren.length > 0) {
        out.push({ ...node, children: matchedChildren });
      }
    }
    return out;
  };
  return walk(nodes || []);
}

/** 从分类树中移除指定节点及其整棵子树（用于编辑时屏蔽自身与下级作为父级）。 */
export function excludeCategorySubtree(
  nodes: ApprovalCategoryNode[] = [],
  excludeId: number
): ApprovalCategoryNode[] {
  if (!excludeId) return nodes || [];
  const walk = (list: ApprovalCategoryNode[]): ApprovalCategoryNode[] => {
    const out: ApprovalCategoryNode[] = [];
    for (const node of list || []) {
      if (!node) continue;
      if (Number(node.id) === Number(excludeId)) continue;
      out.push({ ...node, children: walk(node.children || []) });
    }
    return out;
  };
  return walk(nodes || []);
}

/** 新建子分类成功后确保父分类处于展开态，避免新节点因父级折叠而不可见。 */
export function ensureCategoryParentExpanded(
  nodes: ApprovalCategoryNode[] = [],
  expandedKeys: any[] = [],
  parentId: number
): any[] {
  const keys = Array.isArray(expandedKeys) ? [...expandedKeys] : [];
  if (!parentId) return keys;
  const findNode = (list: ApprovalCategoryNode[]): ApprovalCategoryNode | null => {
    for (const node of list || []) {
      if (!node) continue;
      if (Number(node.id) === Number(parentId)) return node;
      const found = findNode(node.children || []);
      if (found) return found;
    }
    return null;
  };
  const parent = findNode(nodes || []);
  if (!parent || !Array.isArray(parent.children) || parent.children.length === 0) return keys;
  if (!keys.some((k) => Number(k) === Number(parentId))) {
    keys.push(Number(parentId));
  }
  return keys;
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

// ==================== 2.2 流程运行态（只读流程图） ====================

export interface RuntimeNodeRecord {
  taskId?: string;
  userId?: string;
  userName?: string;
  action?: string;
  time?: string;
  comment?: string;
}

export interface RuntimeNodeState {
  status: 'current' | 'completed' | 'rejected' | 'pending' | string;
  assignees?: string[];
  stayMinutes?: number;
  records?: RuntimeNodeRecord[];
}

export interface RuntimeNodeBadge {
  status: string;
  mark: string;
  label: string;
  className: string;
}

/** 节点运行态徽标：当前审批中 / 已通过 / 已驳回 / 未到达。 */
export function resolveNodeRuntimeBadge(state?: RuntimeNodeState | null): RuntimeNodeBadge {
  const status = String(state?.status || 'pending');
  if (status === 'current') {
    return { status, mark: '●', label: '当前审批中', className: 'rt-node-current' };
  }
  if (status === 'completed') {
    return { status, mark: '✓', label: '已通过', className: 'rt-node-completed' };
  }
  if (status === 'rejected') {
    return { status, mark: '✕', label: '已驳回', className: 'rt-node-rejected' };
  }
  return { status: 'pending', mark: '○', label: '未到达', className: 'rt-node-pending' };
}

/** 停留时长格式化：分钟 → 如 2小时15分 / 3天4小时。 */
export function formatStayDuration(minutes: any): string {
  const total = Math.max(0, Math.floor(Number(minutes) || 0));
  if (total < 60) return `${total}分钟`;
  const hours = Math.floor(total / 60);
  const mins = total % 60;
  if (hours < 24) return mins > 0 ? `${hours}小时${mins}分` : `${hours}小时`;
  const days = Math.floor(hours / 24);
  const remHours = hours % 24;
  return remHours > 0 ? `${days}天${remHours}小时` : `${days}天`;
}
