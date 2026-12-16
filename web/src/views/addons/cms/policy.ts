export interface CmsMenuPolicyInput {
  needApproval?: number | string | null;
  approvalFlowKey?: string | null;
}

export interface CmsSitePolicyInput {
  needApproval?: boolean;
  flowKey?: string | null;
  allowDirectOnNoApproval?: boolean;
}

export interface ArticlePolicyResult {
  needApproval: boolean;
  flowKey: string;
}

export const CMS_NEED_APPROVAL_FOLLOW = 0;
export const CMS_NEED_APPROVAL_REQUIRED = 1;
export const CMS_NEED_APPROVAL_EXEMPT = 2;

export const ARTICLE_STATUS = {
  DRAFT: 'draft',
  PENDING: 'pending',
  PUBLISHED: 'published',
  REJECTED: 'rejected',
  OFFLINE: 'offline',
} as const;

/**
 * 文章发布审批策略判定：栏目级策略优先于站点级策略。
 */
export function resolveArticleApprovalPolicy(
  menu: CmsMenuPolicyInput | null | undefined,
  site: CmsSitePolicyInput | null | undefined
): ArticlePolicyResult {
  const siteNeedApproval = site?.needApproval === true;
  const siteFlowKey = (site?.flowKey || '').trim();
  const menuPolicy = Number(menu?.needApproval ?? CMS_NEED_APPROVAL_FOLLOW);
  if (menuPolicy === CMS_NEED_APPROVAL_REQUIRED) {
    return {
      needApproval: true,
      flowKey: (menu?.approvalFlowKey || '').trim() || siteFlowKey,
    };
  }
  if (menuPolicy === CMS_NEED_APPROVAL_EXEMPT) {
    return { needApproval: false, flowKey: '' };
  }
  return {
    needApproval: siteNeedApproval,
    flowKey: siteNeedApproval ? siteFlowKey : '',
  };
}

export type ArticleActionKey =
  | 'edit'
  | 'publish'
  | 'cancelApproval'
  | 'approvalDetail'
  | 'offline'
  | 'delete';

export interface ArticleActionInput {
  publishStatus?: string | null;
  approvalInstanceId?: string | null;
}

export interface ArticleActionContext {
  approvalEnabled?: boolean;
}

/**
 * 文章列表操作按钮可见态矩阵（纯函数，便于单测与表格/详情复用）。
 */
export function getArticleActionVisibility(
  article: ArticleActionInput | null | undefined,
  context: ArticleActionContext = {}
): Record<ArticleActionKey, boolean> {
  const status = String(article?.publishStatus || ARTICLE_STATUS.DRAFT);
  const pending = status === ARTICLE_STATUS.PENDING;
  const published = status === ARTICLE_STATUS.PUBLISHED;
  const hasInstance = String(article?.approvalInstanceId || '').trim() !== '';
  const approvalEnabled = context.approvalEnabled !== false;
  return {
    edit: !pending && !published,
    publish: [ARTICLE_STATUS.DRAFT, ARTICLE_STATUS.REJECTED, ARTICLE_STATUS.OFFLINE].includes(status as any),
    cancelApproval: pending && hasInstance && approvalEnabled,
    approvalDetail: hasInstance && approvalEnabled,
    offline: published,
    delete: !pending,
  };
}

export function resolvePublishActionLabel(policy: ArticlePolicyResult): string {
  return policy.needApproval ? '提交审批' : '发布';
}

/**
 * 审批中心跳转参数构造：保留路由 query 规范并携带 instanceId。
 */
export function buildApprovalJumpPath(routePath: string, instanceId: string): string {
  const raw = String(routePath || '').trim();
  if (!raw) return '';
  const base = raw.split('?')[0].replace(/\/+$/, '');
  if (!base) return '';
  return `${base}?instanceId=${encodeURIComponent(String(instanceId || ''))}`;
}

/**
 * 通过动态路由表按菜单名查找审批工作台路由路径（不硬编码菜单路径）。
 */
export function resolveApprovalRoutePath(
  routes: Array<{ name?: unknown; path?: string }>,
  menuName = 'approval_task'
): string {
  if (!Array.isArray(routes)) return '';
  const found = routes.find((route) => route && String(route.name) === menuName);
  return found?.path || '';
}
