<template>
  <div>
    <n-drawer v-model:show="showModal" :width="dialogWidth" placement="right">
      <n-drawer-content
        :title="formValue.id > 0 ? `编辑文章 #${formValue.id}` : '新增文章'"
        closable
        :native-scrollbar="false"
      >
        <n-spin :show="loading" description="请稍候..." class="cms-article-spin">
          <n-form
            ref="formRef"
            :model="formValue"
            :rules="rules"
            label-placement="left"
            :label-width="76"
            class="cms-article-layout"
          >
            <!-- 左侧：文章信息字段 -->
            <div class="cms-article-info">
              <n-grid cols="1 s:1 m:2 l:2 xl:2 2xl:2" responsive="screen" :x-gap="12" :y-gap="2">
                <n-gi span="2">
                  <n-form-item label="文章标题" path="title">
                    <n-input v-model:value="formValue.title" placeholder="请输入文章标题" />
                  </n-form-item>
                </n-gi>
                <n-gi span="2">
                  <n-form-item label="所属栏目" path="menuId">
                    <n-tree-select
                      v-model:value="formValue.menuId"
                      :options="menuOptions"
                      key-field="id"
                      label-field="name"
                      default-expand-all
                      filterable
                      clearable
                      placeholder="请选择所属栏目"
                    />
                  </n-form-item>
                </n-gi>
                <n-gi span="2">
                  <n-form-item label="副标题" path="subtitle">
                    <n-input v-model:value="formValue.subtitle" placeholder="请输入副标题" />
                  </n-form-item>
                </n-gi>
                <n-gi>
                  <n-form-item label="作者" path="author">
                    <n-input v-model:value="formValue.author" placeholder="请输入作者" />
                  </n-form-item>
                </n-gi>
                <n-gi>
                  <n-form-item label="来源" path="source">
                    <n-input v-model:value="formValue.source" placeholder="请输入来源" />
                  </n-form-item>
                </n-gi>
                <n-gi span="2">
                  <n-form-item label="摘要" path="summary">
                    <n-input
                      v-model:value="formValue.summary"
                      type="textarea"
                      :autosize="{ minRows: 2, maxRows: 4 }"
                      placeholder="请输入文章摘要"
                    />
                  </n-form-item>
                </n-gi>
                <n-gi span="2">
                  <n-form-item label="封面图" path="coverImage">
                    <FileChooser
                      v-model:value="formValue.coverImage"
                      file-type="image"
                      :max-number="1"
                    />
                  </n-form-item>
                </n-gi>
                <n-gi>
                  <n-form-item label="置顶" path="isTop">
                    <n-switch
                      v-model:value="formValue.isTop"
                      :checked-value="1"
                      :unchecked-value="0"
                    />
                  </n-form-item>
                </n-gi>
                <n-gi>
                  <n-form-item label="推荐" path="isRecommend">
                    <n-switch
                      v-model:value="formValue.isRecommend"
                      :checked-value="1"
                      :unchecked-value="0"
                    />
                  </n-form-item>
                </n-gi>
                <n-gi span="2">
                  <n-form-item label="排序" path="sort">
                    <n-input-number
                      v-model:value="formValue.sort"
                      placeholder="请输入排序"
                      class="cms-article-sort"
                    />
                  </n-form-item>
                </n-gi>
              </n-grid>
            </div>

            <!-- 右侧：富文本编辑器（动态填满剩余高度） -->
            <div class="cms-article-editor-wrap">
              <div class="cms-article-editor-head">
                <span class="cms-article-editor-title">正文内容</span>
                <span class="cms-article-editor-tip">支持富文本排版与图片上传</span>
              </div>
              <div class="cms-article-editor-box">
                <Editor
                  class="cms-article-editor"
                  id="cms-article-content"
                  v-model:value="formValue.content"
                />
              </div>
            </div>
          </n-form>
        </n-spin>
        <template #footer>
          <n-space>
            <n-button @click="closeForm">取消</n-button>
            <n-button
              v-if="hasPermission(['/cms/article/edit'])"
              type="info"
              :loading="formBtnLoading"
              @click="saveArticle(false)"
            >
              保存草稿
            </n-button>
            <n-button
              v-if="hasPermission(['/cms/article/publish']) && formValue.publishStatus !== 'published'"
              type="primary"
              :loading="formBtnLoading"
              @click="saveArticle(true)"
            >
              {{ publishActionLabel }}
            </n-button>
          </n-space>
        </template>
      </n-drawer-content>
    </n-drawer>
  </div>
</template>

<script lang="ts" setup>
  import { ref, computed } from 'vue';
  import { useRouter } from 'vue-router';
  import { useDialog, useMessage } from 'naive-ui';
  import Editor from '@/components/Editor/editor.vue';
  import FileChooser from '@/components/FileChooser/index.vue';
  import { ArticleEdit, ArticlePublish, ArticleView, MenuOptions, ConfigGet } from '@/api/addons/cms';
  import { State, newState, rules, menuOptions } from './model';
  import {
    resolveArticleApprovalPolicy,
    resolvePublishActionLabel,
    resolveApprovalRoutePath,
    buildApprovalJumpPath,
  } from '../policy';
  import { usePermission } from '@/hooks/web/usePermission';
  import { adaModalWidth } from '@/utils/hotgo';

  const emit = defineEmits(['reloadTable']);
  const router = useRouter();
  const dialog = useDialog();
  const message = useMessage();
  const { hasPermission } = usePermission();
  const loading = ref(false);
  const showModal = ref(false);
  const formValue = ref<State>(newState(null));
  const formRef = ref<any>({});
  const formBtnLoading = ref(false);
  const sitePolicy = ref<{ needApproval: boolean; flowKey: string }>({
    needApproval: true,
    flowKey: 'gov_single_publish',
  });

  const dialogWidth = computed(() => adaModalWidth(1320));

  function toBool(value: any, fallback: boolean) {
    if (typeof value === 'boolean') return value;
    if (value === 'true' || value === 1 || value === '1') return true;
    if (value === 'false' || value === 0 || value === '0') return false;
    return fallback;
  }

  function findMenu(nodes: any[], id: number | null): any {
    if (!id) return null;
    for (const node of nodes || []) {
      if (Number(node.id) === Number(id)) return node;
      if (node.children && node.children.length) {
        const found = findMenu(node.children, id);
        if (found) return found;
      }
    }
    return null;
  }

  const publishPolicy = computed(() =>
    resolveArticleApprovalPolicy(findMenu(menuOptions.value, formValue.value.menuId), sitePolicy.value)
  );
  const publishActionLabel = computed(() => {
    const label = resolvePublishActionLabel(publishPolicy.value);
    return label === '提交审批' ? '保存并提交审批' : '保存并发布';
  });

  function loadAuxiliary() {
    MenuOptions()
      .then((res) => {
        menuOptions.value = res?.list ?? [];
      })
      .catch(() => {
        // 保持现有栏目选项
      });
    ConfigGet({ group: 'publish' })
      .then((res) => {
        const list = res?.list || {};
        sitePolicy.value = {
          needApproval: toBool(list.cmsPublishNeedApproval, true),
          flowKey: String(list.cmsPublishFlowKey || 'gov_single_publish'),
        };
      })
      .catch(() => {
        // 保持默认策略
      });
  }

  function gotoApproval(result: any) {
    const routePath = resolveApprovalRoutePath(router.getRoutes());
    const path = buildApprovalJumpPath(routePath, result?.instanceId || '');
    if (!path) {
      message.warning('未找到审批工作台菜单，请前往审批中心查看');
      return;
    }
    router.push(path);
  }

  function saveArticle(publish: boolean) {
    formRef.value.validate((errors) => {
      if (errors) {
        message.error('请填写完整信息');
        return;
      }
      formBtnLoading.value = true;
      const payload = {
        id: formValue.value.id,
        menuId: formValue.value.menuId,
        title: formValue.value.title,
        subtitle: formValue.value.subtitle,
        summary: formValue.value.summary,
        coverImage: formValue.value.coverImage,
        author: formValue.value.author,
        source: formValue.value.source,
        content: formValue.value.content,
        attachments: formValue.value.attachments || '[]',
        isTop: formValue.value.isTop,
        isRecommend: formValue.value.isRecommend,
        sort: formValue.value.sort,
      };
      ArticleEdit(payload)
        .then((saved) => {
          const articleId = saved?.id || formValue.value.id;
          formValue.value.id = articleId;
          if (!publish) {
            message.success('保存成功');
            closeForm();
            emit('reloadTable');
            return;
          }
          return ArticlePublish({ id: articleId }).then((res) => {
            closeForm();
            emit('reloadTable');
            if (res?.mode === 'approval') {
              dialog.info({
                title: '已提交审批',
                content: `文章已提交发布审批（流程：${res.approvalFlowKey || publishPolicy.value.flowKey}），可在审批中心查看审批进度。`,
                positiveText: '前往审批中心查看',
                negativeText: '留在当前页',
                onPositiveClick: () => {
                  gotoApproval(res);
                },
              });
            } else {
              message.success('发布成功');
            }
          });
        })
        .finally(() => {
          formBtnLoading.value = false;
        });
    });
  }

  function closeForm() {
    showModal.value = false;
    loading.value = false;
  }

  function openModal(state: State | null) {
    showModal.value = true;
    loadAuxiliary();
    if (!state || state.id < 1) {
      formValue.value = newState(null);
      return;
    }
    loading.value = true;
    ArticleView({ id: state.id })
      .then((res) => {
        formValue.value = newState(res);
      })
      .finally(() => {
        loading.value = false;
      });
  }

  defineExpose({ openModal });
</script>

<style lang="less" scoped>
  .cms-article-spin {
    height: 100%;
  }

  .cms-article-layout {
    display: flex;
    align-items: stretch;
    gap: 16px;
    height: calc(100vh - 148px);
    min-height: 520px;
  }

  .cms-article-info {
    flex: 0 0 460px;
    width: 460px;
    min-width: 0;
    overflow-y: auto;
    padding-right: 4px;
  }

  .cms-article-sort {
    width: 100%;
  }

  .cms-article-editor-wrap {
    flex: 1 1 auto;
    min-width: 0;
    min-height: 0;
    display: flex;
    flex-direction: column;
    border: 1px solid var(--n-border-color, #efeff5);
    border-radius: 4px;
    overflow: hidden;
  }

  .cms-article-editor-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    padding: 8px 12px;
    border-bottom: 1px solid var(--n-border-color, #efeff5);
    flex: 0 0 auto;
  }

  .cms-article-editor-title {
    font-size: 14px;
    font-weight: 600;
  }

  .cms-article-editor-tip {
    font-size: 12px;
    color: #999;
  }

  .cms-article-editor-box {
    flex: 1 1 auto;
    min-height: 0;
    display: flex;
    flex-direction: column;
    overflow: hidden;

    :deep(.ql-toolbar.ql-snow) {
      flex: 0 0 auto;
      border-left: none;
      border-right: none;
      border-top: none;
    }

    :deep(.ql-container.ql-snow) {
      flex: 1 1 auto;
      min-height: 0;
      height: auto;
      display: flex;
      flex-direction: column;
      border: none;
    }

    :deep(.ql-editor) {
      flex: 1 1 auto;
      min-height: 0;
      height: 100%;
      overflow-y: auto;
    }
  }

  .cms-article-editor {
    flex: 1 1 auto;
    min-height: 0;
    width: 100%;
  }

  @media screen and (max-width: 1100px) {
    .cms-article-layout {
      flex-direction: column;
      height: auto;
      min-height: 0;
    }

    .cms-article-info {
      flex: none;
      width: 100%;
      overflow: visible;
    }

    .cms-article-editor-wrap {
      height: 460px;
    }
  }
</style>
