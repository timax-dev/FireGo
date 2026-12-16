import assert from 'node:assert/strict';
import {
  resolveArticleApprovalPolicy,
  getArticleActionVisibility,
  resolvePublishActionLabel,
  buildApprovalJumpPath,
  resolveApprovalRoutePath,
  ARTICLE_STATUS,
} from '../src/views/addons/cms/policy';

// 1) 发布策略判定：栏目级覆盖站点级
assert.deepEqual(
  resolveArticleApprovalPolicy(
    { needApproval: 1, approvalFlowKey: 'menu_flow' },
    { needApproval: false, flowKey: 'site_flow' }
  ),
  { needApproval: true, flowKey: 'menu_flow' }
);
assert.deepEqual(
  resolveArticleApprovalPolicy(
    { needApproval: 1, approvalFlowKey: '' },
    { needApproval: false, flowKey: 'site_flow' }
  ),
  { needApproval: true, flowKey: 'site_flow' }
);
assert.deepEqual(
  resolveArticleApprovalPolicy(
    { needApproval: 2 },
    { needApproval: true, flowKey: 'site_flow' }
  ),
  { needApproval: false, flowKey: '' }
);
assert.deepEqual(
  resolveArticleApprovalPolicy(
    { needApproval: 0 },
    { needApproval: true, flowKey: 'site_flow' }
  ),
  { needApproval: true, flowKey: 'site_flow' }
);
assert.deepEqual(
  resolveArticleApprovalPolicy(
    { needApproval: 0 },
    { needApproval: false, flowKey: 'site_flow' }
  ),
  { needApproval: false, flowKey: '' }
);
assert.equal(resolvePublishActionLabel({ needApproval: true, flowKey: 'f' }), '提交审批');
assert.equal(resolvePublishActionLabel({ needApproval: false, flowKey: '' }), '发布');
console.log('PASS cms article approval policy resolution');

// 2) 按钮可见态矩阵
const pendingVisible = getArticleActionVisibility(
  { publishStatus: ARTICLE_STATUS.PENDING, approvalInstanceId: 'inst-1' },
  { approvalEnabled: true }
);
assert.deepEqual(pendingVisible, {
  edit: false,
  publish: false,
  cancelApproval: true,
  approvalDetail: true,
  offline: false,
  delete: false,
});

const draftVisible = getArticleActionVisibility(
  { publishStatus: ARTICLE_STATUS.DRAFT, approvalInstanceId: '' },
  { approvalEnabled: true }
);
assert.deepEqual(draftVisible, {
  edit: true,
  publish: true,
  cancelApproval: false,
  approvalDetail: false,
  offline: false,
  delete: true,
});

const rejectedVisible = getArticleActionVisibility(
  { publishStatus: ARTICLE_STATUS.REJECTED, approvalInstanceId: 'inst-2' },
  { approvalEnabled: true }
);
assert.equal(rejectedVisible.publish, true);
assert.equal(rejectedVisible.edit, true);
assert.equal(rejectedVisible.approvalDetail, true);
assert.equal(rejectedVisible.cancelApproval, false);

const offlineVisible = getArticleActionVisibility(
  { publishStatus: ARTICLE_STATUS.OFFLINE, approvalInstanceId: 'inst-3' },
  { approvalEnabled: true }
);
assert.equal(offlineVisible.publish, true);
assert.equal(offlineVisible.offline, false);

const publishedVisible = getArticleActionVisibility(
  { publishStatus: ARTICLE_STATUS.PUBLISHED, approvalInstanceId: 'inst-4' },
  { approvalEnabled: true }
);
assert.equal(publishedVisible.edit, false);
assert.equal(publishedVisible.offline, true);
assert.equal(publishedVisible.publish, false);

const disabledApproval = getArticleActionVisibility(
  { publishStatus: ARTICLE_STATUS.PENDING, approvalInstanceId: 'inst-5' },
  { approvalEnabled: false }
);
assert.equal(disabledApproval.cancelApproval, false);
assert.equal(disabledApproval.approvalDetail, false);
assert.equal(disabledApproval.edit, false);
console.log('PASS cms article action visibility matrix');

// 3) 审批跳转参数构造与动态路由解析
assert.equal(
  buildApprovalJumpPath('/approval/task', 'inst-1'),
  '/approval/task?instanceId=inst-1'
);
assert.equal(
  buildApprovalJumpPath('/approval/task/', 'a b/c'),
  '/approval/task?instanceId=a%20b%2Fc'
);
assert.equal(
  buildApprovalJumpPath('/approval/task?foo=1', 'inst-2'),
  '/approval/task?instanceId=inst-2'
);
assert.equal(buildApprovalJumpPath('', 'inst-1'), '');
assert.equal(
  resolveApprovalRoutePath(
    [
      { name: 'cms_article', path: '/cms/article' },
      { name: 'approval_task', path: '/approval/task' },
    ],
    'approval_task'
  ),
  '/approval/task'
);
assert.equal(resolveApprovalRoutePath([{ name: 'cms_article', path: '/cms/article' }]), '');
console.log('PASS cms approval jump path construction');
