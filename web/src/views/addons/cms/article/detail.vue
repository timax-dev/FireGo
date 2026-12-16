<template>
  <div>
    <n-drawer v-model:show="showModal" :width="dialogWidth" placement="right">
      <n-drawer-content title="文章详情与审批进度" closable :native-scrollbar="false">
        <n-spin :show="loading" description="请稍候...">
          <div v-if="article && article.id" class="detail-body">
            <div class="article-header">
              <h2 class="article-title">{{ article.title }}</h2>
              <n-space>
                <n-tag :type="statusTagType(article.publishStatus)" :bordered="false" size="small">
                  {{ dict.getLabel('cmsArticleStatus', article.publishStatus) || article.publishStatus }}
                </n-tag>
                <n-tag v-if="article.menuName" :bordered="false" size="small">{{ article.menuName }}</n-tag>
                <n-tag v-if="article.isTop === 1" type="warning" :bordered="false" size="small">置顶</n-tag>
              </n-space>
            </div>
            <n-descriptions bordered :column="2" size="small" label-placement="left" class="article-meta">
              <n-descriptions-item label="副标题">{{ article.subtitle || '-' }}</n-descriptions-item>
              <n-descriptions-item label="作者">{{ article.author || '-' }}</n-descriptions-item>
              <n-descriptions-item label="来源">{{ article.source || '-' }}</n-descriptions-item>
              <n-descriptions-item label="发布时间">{{ article.publishedAt || '-' }}</n-descriptions-item>
              <n-descriptions-item label="摘要" :span="2">{{ article.summary || '-' }}</n-descriptions-item>
              <n-descriptions-item v-if="article.approvalComment" label="审批意见" :span="2">
                {{ article.approvalComment }}
              </n-descriptions-item>
            </n-descriptions>
            <div v-if="article.coverImage" class="cover-box">
              <n-image :src="article.coverImage" width="180" :preview-disabled="false" />
            </div>
            <n-divider>正文预览</n-divider>
            <div class="article-content" v-html="article.content || '<p>暂无正文</p>'"></div>

            <template v-if="article.approvalInstanceId">
              <n-divider>审批进度</n-divider>
              <n-alert v-if="approvalError" type="warning" :bordered="false">
                {{ approvalError }}
              </n-alert>
              <template v-else-if="approvalDetail">
                <n-space class="approval-summary">
                  <n-tag :type="approvalStatusTagType(approvalDetail.status)" :bordered="false" size="small">
                    {{ dict.getLabel('approvalInstanceStatus', approvalDetail.status) || approvalDetail.status }}
                  </n-tag>
                  <span class="approval-node">当前节点：{{ approvalDetail.currentNode || '-' }}</span>
                </n-space>
                <n-timeline>
                  <n-timeline-item
                    v-for="(item, index) in approvalDetail.history || []"
                    :key="`${item.taskId || 'row'}-${index}`"
                    :type="timelineType(item.action)"
                    :title="item.nodeName || item.nodeKey || '审批节点'"
                    :time="item.endedAt || item.createdAt || ''"
                  >
                    <div class="history-row">
                      <UserAvatar
                        :src="item.avatar || ''"
                        :name="item.assigneeName || ''"
                        :seed="item.assignee || ''"
                        :size="26"
                      />
                      <span>{{ item.assigneeName || item.assignee || '待认领' }}</span>
                      <n-tag :type="actionTagType(item.action)" :bordered="false" size="small">
                        {{ actionLabel(item.action) }}
                      </n-tag>
                    </div>
                    <div v-if="item.comment" class="history-comment">{{ item.comment }}</div>
                  </n-timeline-item>
                </n-timeline>
              </template>
            </template>

            <div class="detail-actions">
              <n-space>
                <n-button
                  v-if="article.approvalInstanceId"
                  type="primary"
                  @click="gotoApproval"
                >
                  前往审批中心处理
                </n-button>
                <n-button
                  v-if="article.publishStatus === 'pending' && hasPermission(['/cms/article/cancelApproval'])"
                  type="warning"
                  :loading="actionLoading"
                  @click="handleCancelApproval"
                >
                  撤回审批
                </n-button>
              </n-space>
            </div>
          </div>
          <n-result v-else status="info" title="暂无文章信息" />
        </n-spin>
      </n-drawer-content>
    </n-drawer>
  </div>
</template>

<script lang="ts" setup>
  import { ref, computed } from 'vue';
  import { useRouter } from 'vue-router';
  import { useDialog, useMessage } from 'naive-ui';
  import {
    ArticleView,
    ArticleApprovalDetail,
    ArticleCancelApproval,
  } from '@/api/addons/cms';
  import { useDictStore } from '@/store/modules/dict';
  import { usePermission } from '@/hooks/web/usePermission';
  import { adaModalWidth } from '@/utils/hotgo';
  import UserAvatar from '@/components/UserAvatar/index.vue';
  import { resolveApprovalRoutePath, buildApprovalJumpPath } from '../policy';
  import type { Recordable } from '@/api/addons/cms';

  const emit = defineEmits(['reloadTable']);
  const router = useRouter();
  const dialog = useDialog();
  const message = useMessage();
  const dict = useDictStore();
  const { hasPermission } = usePermission();

  const showModal = ref(false);
  const loading = ref(false);
  const actionLoading = ref(false);
  const article = ref<Recordable>({});
  const approvalDetail = ref<Recordable | null>(null);
  const approvalError = ref('');

  const dialogWidth = computed(() => adaModalWidth(900));

  function statusTagType(value: string) {
    const type = dict.getType('cmsArticleStatus', value);
    return type && type !== 'default' ? type : 'default';
  }
  function approvalStatusTagType(value: string) {
    const type = dict.getType('approvalInstanceStatus', value);
    return type && type !== 'default' ? type : 'default';
  }
  function timelineType(action: string) {
    if (action === 'approved') return 'success';
    if (action === 'rejected') return 'error';
    return 'info';
  }
  function actionTagType(action: string) {
    const type = dict.getType('approvalTaskStatus', action);
    return type && type !== 'default' ? type : 'default';
  }
  function actionLabel(action: string) {
    return dict.getLabel('approvalTaskStatus', action) || action || '-';
  }

  function loadDetail(id: number) {
    loading.value = true;
    approvalDetail.value = null;
    approvalError.value = '';
    ArticleView({ id })
      .then((res) => {
        article.value = res || {};
        if (article.value.approvalInstanceId) {
          ArticleApprovalDetail({ id })
            .then((detail) => {
              approvalDetail.value = detail || null;
            })
            .catch((err) => {
              approvalError.value = err?.message || '审批进度暂不可用';
            });
        }
      })
      .finally(() => {
        loading.value = false;
      });
  }

  function gotoApproval() {
    const instanceId = article.value?.approvalInstanceId;
    if (!instanceId) return;
    const routePath = resolveApprovalRoutePath(router.getRoutes());
    const path = buildApprovalJumpPath(routePath, instanceId);
    if (!path) {
      message.warning('未找到审批工作台菜单，请前往审批中心查看');
      return;
    }
    router.push(path);
  }

  function handleCancelApproval() {
    if (!article.value?.id) return;
    dialog.warning({
      title: '撤回审批',
      content: '确定撤回该文章的发布审批吗？撤回后文章回到草稿状态。',
      positiveText: '确定',
      negativeText: '取消',
      onPositiveClick: () => {
        actionLoading.value = true;
        ArticleCancelApproval({ id: article.value.id })
          .then(() => {
            message.success('已撤回审批');
            emit('reloadTable');
            loadDetail(article.value.id);
          })
          .finally(() => {
            actionLoading.value = false;
          });
      },
    });
  }

  function openModal(id: number) {
    showModal.value = true;
    article.value = {};
    approvalDetail.value = null;
    approvalError.value = '';
    loadDetail(id);
  }

  defineExpose({ openModal });
</script>

<style lang="less" scoped>
  .detail-body {
    padding-bottom: 16px;
  }

  .article-header {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    margin-bottom: 12px;
  }

  .article-title {
    margin: 0;
    font-size: 18px;
    font-weight: 600;
  }

  .article-meta {
    margin-bottom: 12px;
  }

  .cover-box {
    margin-bottom: 12px;
  }

  .article-content {
    padding: 12px;
    border-radius: 6px;
    background-color: #fafafa;
    line-height: 1.7;
    word-break: break-word;
  }

  .approval-summary {
    margin-bottom: 12px;
  }

  .approval-node {
    color: #595959;
  }

  .history-row {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .history-comment {
    margin-top: 6px;
    color: #595959;
  }

  .detail-actions {
    margin-top: 20px;
  }
</style>
