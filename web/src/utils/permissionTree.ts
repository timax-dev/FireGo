// 权限菜单树纯函数引擎（UPG-UX1 / UX1-04）
//
// 职责：
//   1. 将后端菜单树拆分为「左侧目录/菜单树 + 右侧 type=3 操作/数据权限多选」；
//   2. 父子双向联动（选父带全子 / 选子带全父 / 取消父清全子 / 单个权限取消保留菜单）；
//   3. 关键字搜索（标题/路由/按钮标题/permissions 路径）、统计与展开键计算。
//
// 对外 checkedKeys 始终为「已选节点 + 完整祖先链」的去重升序 ID 集合，
// 直接兼容 AdminRole.UpdatePermissions / SysPackage.UpdateMenuIds / SysTenant.Open。

export interface PermissionActionNode {
  id: number;
  key: number;
  title: string;
  permissions: string;
  type: 3;
  raw: any;
}

export interface PermissionMenuNode {
  id: number;
  key: number;
  title: string;
  name: string;
  path: string;
  permissions: string;
  type: number;
  children: PermissionMenuNode[];
  actions: PermissionActionNode[];
  raw: any;
}

interface IndexEntry {
  id: number;
  node?: PermissionMenuNode;
  action?: PermissionActionNode;
  parent?: PermissionMenuNode;
  ancestors: number[];
}

function toId(raw: any): number {
  const v = Number(raw?.id ?? raw?.key ?? 0);
  return Number.isFinite(v) ? v : 0;
}

function collectActionNodes(children: any[]): PermissionActionNode[] {
  const out: PermissionActionNode[] = [];
  if (!Array.isArray(children)) return out;
  for (const child of children) {
    if (!child) continue;
    if (Number(child.type) === 3) {
      const id = toId(child);
      if (id > 0) {
        out.push({
          id,
          key: id,
          title: String(child.title ?? child.label ?? child.name ?? `#${id}`),
          permissions: String(child.permissions ?? ''),
          type: 3,
          raw: child,
        });
      }
      // 若 type=3 下仍有子按钮，一并归入右侧多选区
      if (Array.isArray(child.children) && child.children.length) {
        out.push(...collectActionNodes(child.children));
      }
    }
  }
  return out;
}

function buildMenuNode(raw: any): PermissionMenuNode | null {
  if (!raw) return null;
  const id = toId(raw);
  if (id <= 0) return null;
  const type = Number(raw.type ?? 0);
  if (type === 3) return null;
  const rawChildren = Array.isArray(raw.children) ? raw.children : [];
  const children = rawChildren
    .filter((c: any) => c && Number(c.type) !== 3)
    .map(buildMenuNode)
    .filter((n: PermissionMenuNode | null): n is PermissionMenuNode => Boolean(n));
  return {
    id,
    key: id,
    title: String(raw.title ?? raw.label ?? raw.name ?? `#${id}`),
    name: String(raw.name ?? ''),
    path: String(raw.path ?? ''),
    permissions: String(raw.permissions ?? ''),
    type,
    children,
    actions: collectActionNodes(rawChildren),
    raw,
  };
}

/** 后端原始菜单树 → 左侧菜单树（type=3 全部剥离至各节点 actions） */
export function buildPermissionTree(rawMenus: any[]): PermissionMenuNode[] {
  if (!Array.isArray(rawMenus)) return [];
  return rawMenus
    .map(buildMenuNode)
    .filter((n): n is PermissionMenuNode => Boolean(n));
}

function buildIndex(nodes: PermissionMenuNode[]): Map<number, IndexEntry> {
  const index = new Map<number, IndexEntry>();
  const walk = (list: PermissionMenuNode[], ancestors: number[]) => {
    for (const node of list) {
      const nodeAncestors = [...ancestors];
      index.set(node.id, { id: node.id, node, ancestors: nodeAncestors });
      for (const action of node.actions) {
        index.set(action.id, {
          id: action.id,
          action,
          parent: node,
          ancestors: [...nodeAncestors, node.id],
        });
      }
      const nextAncestors = [...nodeAncestors, node.id];
      if (node.children.length) walk(node.children, nextAncestors);
    }
  };
  walk(nodes, []);
  return index;
}

function uniqueSorted(ids: Iterable<number>): number[] {
  return Array.from(new Set(Array.from(ids).filter((n) => Number.isFinite(n) && n > 0))).sort(
    (a, b) => a - b,
  );
}

/** 归一化：仅保留树内已知 ID，并补齐所有已选节点的完整祖先链（去重升序） */
export function normalizeCheckedKeys(nodes: PermissionMenuNode[], rawKeys: number[] | undefined): number[] {
  const index = buildIndex(nodes);
  const out = new Set<number>();
  for (const raw of rawKeys || []) {
    const id = Number(raw);
    const entry = index.get(id);
    if (!entry) continue;
    out.add(id);
    for (const anc of entry.ancestors) out.add(anc);
  }
  return uniqueSorted(out);
}

function collectSubtreeIds(node: PermissionMenuNode, out: Set<number>) {
  out.add(node.id);
  for (const a of node.actions) out.add(a.id);
  for (const c of node.children) collectSubtreeIds(c, out);
}

function collectSubtreeIdsOnly(node: PermissionMenuNode, out: Set<number>) {
  out.add(node.id);
  for (const a of node.actions) out.add(a.id);
  for (const c of node.children) collectSubtreeIdsOnly(c, out);
}

function hasSelectedDescendant(node: PermissionMenuNode, keys: Set<number>): boolean {
  for (const a of node.actions) {
    if (keys.has(a.id)) return true;
  }
  for (const c of node.children) {
    if (keys.has(c.id) || hasSelectedDescendant(c, keys)) return true;
  }
  return false;
}

function sortedFromSet(keys: Set<number>): number[] {
  return uniqueSorted(Array.from(keys));
}

/** 勾选/取消左侧目录或菜单 */
export function toggleNodeSelection(
  nodes: PermissionMenuNode[],
  checkedKeys: number[] | undefined,
  nodeId: number,
  checked: boolean,
): number[] {
  const index = buildIndex(nodes);
  const entry = index.get(Number(nodeId));
  if (!entry || !entry.node) {
    return normalizeCheckedKeys(nodes, checkedKeys);
  }
  const keys = new Set(normalizeCheckedKeys(nodes, checkedKeys));
  const node = entry.node;

  if (checked) {
    // 选父带全子：自身 + 全部后代目录/菜单 + 全部后代右侧 type=3 权限 + 全部祖先
    collectSubtreeIds(node, keys);
    for (const anc of entry.ancestors) keys.add(anc);
    return sortedFromSet(keys);
  }

  // 取消父清全子：自身 + 全部后代
  const removed = new Set<number>();
  collectSubtreeIdsOnly(node, removed);
  for (const id of removed) keys.delete(id);

  // 向上递归清理已无任何选中后代的空目录（type===1）
  for (let i = entry.ancestors.length - 1; i >= 0; i--) {
    const ancId = entry.ancestors[i];
    const ancEntry = index.get(ancId);
    if (!ancEntry?.node) continue;
    if (ancEntry.node.type === 1 && !hasSelectedDescendant(ancEntry.node, keys)) {
      keys.delete(ancId);
    }
  }
  return sortedFromSet(keys);
}

/** 勾选/取消右侧 type=3 操作/数据权限 */
export function toggleActionSelection(
  nodes: PermissionMenuNode[],
  checkedKeys: number[] | undefined,
  actionId: number,
  checked: boolean,
): number[] {
  const index = buildIndex(nodes);
  const entry = index.get(Number(actionId));
  if (!entry || !entry.action) {
    return normalizeCheckedKeys(nodes, checkedKeys);
  }
  const keys = new Set(normalizeCheckedKeys(nodes, checkedKeys));
  if (checked) {
    // 选子带全父：补齐全祖先链
    keys.add(entry.id);
    for (const anc of entry.ancestors) keys.add(anc);
  } else {
    // 取消单个权限：仅取消该权限本身，保留所属菜单页面访问权
    keys.delete(entry.id);
  }
  return sortedFromSet(keys);
}

function nodeFullySelected(node: PermissionMenuNode, keys: Set<number>): boolean {
  if (!keys.has(node.id)) return false;
  for (const a of node.actions) {
    if (!keys.has(a.id)) return false;
  }
  for (const c of node.children) {
    if (!nodeFullySelected(c, keys)) return false;
  }
  return true;
}

function nodeAnySelected(node: PermissionMenuNode, keys: Set<number>): boolean {
  if (keys.has(node.id)) return true;
  for (const a of node.actions) {
    if (keys.has(a.id)) return true;
  }
  for (const c of node.children) {
    if (nodeAnySelected(c, keys)) return true;
  }
  return false;
}

/** 计算左侧节点勾选态（checked / indeterminate） */
export function getNodeCheckState(
  node: PermissionMenuNode,
  checkedKeys: number[] | undefined,
): { checked: boolean; indeterminate: boolean } {
  const keys = new Set((checkedKeys || []).map(Number));
  const checked = nodeFullySelected(node, keys);
  const anySelected = nodeAnySelected(node, keys);
  return { checked, indeterminate: !checked && anySelected };
}

/** 实时统计：已选菜单数（目录+菜单）/ 已选操作权限数（type=3） */
export function getSelectionStats(
  nodes: PermissionMenuNode[],
  checkedKeys: number[] | undefined,
): { menus: number; actions: number } {
  const keys = new Set((checkedKeys || []).map(Number));
  let menus = 0;
  let actions = 0;
  const walk = (list: PermissionMenuNode[]) => {
    for (const n of list) {
      if (keys.has(n.id)) menus++;
      for (const a of n.actions) {
        if (keys.has(a.id)) actions++;
      }
      if (n.children.length) walk(n.children);
    }
  };
  walk(nodes);
  return { menus, actions };
}

/** 全选：所有目录、菜单与右侧操作权限 ID（去重升序） */
export function selectAllKeys(nodes: PermissionMenuNode[]): number[] {
  const out = new Set<number>();
  const walk = (list: PermissionMenuNode[]) => {
    for (const n of list) {
      collectSubtreeIdsOnly(n, out);
      if (n.children.length) walk(n.children);
    }
  };
  walk(nodes);
  return uniqueSorted(out);
}

/** 可展开节点键（含子节点或右侧权限的节点） */
export function getAllExpandableKeys(nodes: PermissionMenuNode[]): number[] {
  const out: number[] = [];
  const walk = (list: PermissionMenuNode[]) => {
    for (const n of list) {
      if (n.children.length > 0) {
        out.push(n.id);
        walk(n.children);
      }
    }
  };
  walk(nodes);
  return out;
}

/** 关键字搜索：匹配菜单标题/路由/按钮标题/permissions 路径，命中时保留并展开分支 */
export function filterPermissionMenuTree(
  nodes: PermissionMenuNode[],
  keyword: string,
): PermissionMenuNode[] {
  const kw = (keyword || '').trim().toLowerCase();
  if (!kw) return nodes;

  const filterNode = (node: PermissionMenuNode): PermissionMenuNode | null => {
    const selfText = [node.title, node.name, node.path, node.permissions]
      .join(' ')
      .toLowerCase();
    const selfMatch = selfText.includes(kw);
    const matchedActions = node.actions.filter((a) =>
      `${a.title} ${a.permissions}`.toLowerCase().includes(kw),
    );
    const matchedChildren = node.children
      .map(filterNode)
      .filter((n): n is PermissionMenuNode => Boolean(n));
    if (!selfMatch && matchedActions.length === 0 && matchedChildren.length === 0) {
      return null;
    }
    if (selfMatch) {
      // 菜单自身命中时保留完整子树，避免搜索结果只剩标题而无从勾选
      return node;
    }
    return {
      ...node,
      actions: matchedActions,
      children: matchedChildren,
    };
  };

  return nodes
    .map(filterNode)
    .filter((n): n is PermissionMenuNode => Boolean(n));
}

/** 搜索结果中需要展开的分支键（祖先链） */
export function getSearchExpandedKeys(
  nodes: PermissionMenuNode[],
  keyword: string,
): number[] {
  const kw = (keyword || '').trim().toLowerCase();
  if (!kw) return getAllExpandableKeys(nodes);
  const filtered = filterPermissionMenuTree(nodes, keyword);
  return getAllExpandableKeys(filtered);
}
