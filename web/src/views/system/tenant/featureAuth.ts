// UPG-AUTH1：租户功能授权模块卡片与菜单树的纯函数状态引擎。
//
// 卡片三态（none / partial / all）与勾选/取消模块均完全由这里的纯函数决定，
// 组件层只负责渲染与透传，便于 web/tests/tenant-feature-auth.test.ts 直接验证。

import { normalizeCheckedKeys } from '@/utils/permissionTree';
import type { PermissionMenuNode } from '@/utils/permissionTree';

export interface FeatureModuleLike {
  name: string;
  label: string;
  version?: string;
  brief?: string;
  scope?: string;
  enabled?: boolean;
  rootMenuId?: number;
  menuIds?: number[];
}

export type FeatureGroupState = 'none' | 'partial' | 'all';

export interface FeatureGroupProgress {
  state: FeatureGroupState;
  selected: number;
  total: number;
}

function normalizeIds(ids: number[] | undefined | null): number[] {
  const out = new Set<number>();
  for (const raw of ids || []) {
    const id = Number(raw);
    if (Number.isFinite(id) && id > 0) out.add(id);
  }
  return Array.from(out).sort((a, b) => a - b);
}

/** 收集菜单权限树中所有可见节点与按钮权限的 ID 集合。 */
export function collectTreeMenuIds(tree: PermissionMenuNode[] | undefined): Set<number> {
  const out = new Set<number>();
  const walk = (nodes: PermissionMenuNode[] | undefined) => {
    for (const node of nodes || []) {
      out.add(node.id);
      for (const action of node.actions || []) {
        out.add(action.id);
      }
      if (node.children?.length) {
        walk(node.children);
      }
    }
  };
  walk(tree);
  return out;
}

/** 将模块/基础能力 ID 列表与当前权限树取交集，避免非树内孤立 ID 导致卡片永久停在 partial。 */
export function filterGroupIdsByTree(
  groupMenuIds: number[] | undefined,
  tree?: PermissionMenuNode[],
): number[] {
  const normalized = normalizeIds(groupMenuIds);
  if (!tree || tree.length === 0) {
    return normalized;
  }
  const treeIds = collectTreeMenuIds(tree);
  return normalized.filter((id) => treeIds.has(id));
}

/** 自底向上裁剪没有任何已选后代/按钮的空目录（type === 1）。 */
function pruneEmptyDirectories(nodes: PermissionMenuNode[], keys: Set<number>): boolean {
  let anyKept = false;
  for (const node of nodes) {
    const childKept = node.children?.length ? pruneEmptyDirectories(node.children, keys) : false;
    const actionKept = (node.actions || []).some((a) => keys.has(a.id));
    if (node.type === 1) {
      if (!childKept && !actionKept) {
        keys.delete(node.id);
      } else if (keys.has(node.id)) {
        anyKept = true;
      }
    } else if (keys.has(node.id) || childKept || actionKept) {
      anyKept = true;
    }
  }
  return anyKept;
}

/** 计算模块卡片三态与已选/总数进度。 */
export function getGroupProgress(
  groupMenuIds: number[] | undefined,
  checkedKeys: number[] | undefined,
  tree?: PermissionMenuNode[],
): FeatureGroupProgress {
  const group = filterGroupIdsByTree(groupMenuIds, tree);
  const total = group.length;
  if (total === 0) {
    return { state: 'none', selected: 0, total: 0 };
  }
  const checked = new Set(normalizeIds(checkedKeys));
  let selected = 0;
  for (const id of group) {
    if (checked.has(id)) selected++;
  }
  let state: FeatureGroupState = 'none';
  if (selected >= total) state = 'all';
  else if (selected > 0) state = 'partial';
  return { state, selected, total };
}

/**
 * 勾选/取消整个模块子树，保留其他模块与基础能力的已选交集。
 * 传入 tree 时额外保证：
 * - 勾选时补齐必要祖先目录并过滤非树内 ID；
 * - 取消时保留其他已选节点共享的祖先目录，同时裁剪无剩余子节点的空目录（type===1）。
 */
export function toggleGroupSelection(
  checkedKeys: number[] | undefined,
  groupMenuIds: number[] | undefined,
  checked: boolean,
  tree?: PermissionMenuNode[],
): number[] {
  const keys = new Set(normalizeIds(checkedKeys));
  const group = filterGroupIdsByTree(groupMenuIds, tree);
  for (const id of group) {
    if (checked) keys.add(id);
    else keys.delete(id);
  }
  if (!tree || tree.length === 0) {
    return Array.from(keys).sort((a, b) => a - b);
  }
  if (!checked) {
    pruneEmptyDirectories(tree, keys);
  }
  return normalizeCheckedKeys(tree, Array.from(keys));
}

/** 全选模块：所有业务模块分组 + 基础系统能力。 */
export function selectAllGroups(
  moduleGroups: FeatureModuleLike[] | undefined,
  baseMenuIds: number[] | undefined,
  tree?: PermissionMenuNode[],
): number[] {
  const keys = new Set<number>(filterGroupIdsByTree(baseMenuIds, tree));
  for (const group of moduleGroups || []) {
    for (const id of filterGroupIdsByTree(group?.menuIds, tree)) keys.add(id);
  }
  if (!tree || tree.length === 0) {
    return Array.from(keys).sort((a, b) => a - b);
  }
  return normalizeCheckedKeys(tree, Array.from(keys));
}

/** 仅基础能力：只勾选基础系统能力菜单。 */
export function selectBaseOnly(
  baseMenuIds: number[] | undefined,
  tree?: PermissionMenuNode[],
): number[] {
  const ids = filterGroupIdsByTree(baseMenuIds, tree);
  if (!tree || tree.length === 0) {
    return ids;
  }
  return normalizeCheckedKeys(tree, ids);
}

/** 清空全部勾选。 */
export function clearSelection(): number[] {
  return [];
}
