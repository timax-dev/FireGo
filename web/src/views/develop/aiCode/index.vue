<template>
  <div>
    <div class="n-layout-page-header">
      <n-card :bordered="false" title="AI 代码">
        <div class="ai-code-header">
          <p class="ai-code-desc">
            面向 AI Agent 的零漂移工作台：框架自省、CLI 命令拼装、Prompt 模板与架构约束全部由后端
            <code>/aiCode/inspect</code> 与 <code>/aiCode/doctor</code> 实时驱动。本页面纯只读，写源码仅限本地
            CLI（<code>go run main.go gen ...</code>）。
          </p>
          <n-space align="center">
            <n-tag v-if="doctor && doctor.passed" type="success" :bordered="false">体检全绿</n-tag>
            <n-tag v-else-if="doctor" type="error" :bordered="false">
              {{ doctor.errorCount }} 个 ERROR
            </n-tag>
            <n-tag v-else type="default" :bordered="false">体检未加载</n-tag>
            <n-button
              size="small"
              type="primary"
              :loading="doctorLoading"
              :disabled="!canDoctor"
              @click="reloadDoctor"
            >
              重新体检
            </n-button>
          </n-space>
        </div>
      </n-card>
    </div>

    <n-alert v-if="loadError" type="error" class="ai-code-alert" title="加载失败">
      {{ loadError }}
    </n-alert>

    <n-spin :show="loading">
      <n-grid cols="1 s:2 m:4" responsive="screen" :x-gap="16" :y-gap="16" class="ai-code-summary">
        <n-grid-item>
          <n-card :bordered="false" class="ai-code-stat">
            <div class="ai-code-stat__label">FireGo 版本</div>
            <div class="ai-code-stat__value">v{{ inspect?.appVersion || '—' }}</div>
            <div class="ai-code-stat__hint">Go {{ inspect?.goVersion || '—' }}</div>
          </n-card>
        </n-grid-item>
        <n-grid-item>
          <n-card :bordered="false" class="ai-code-stat">
            <div class="ai-code-stat__label">已注册模块</div>
            <div class="ai-code-stat__value">{{ inspect?.modules?.length ?? 0 }}</div>
            <div class="ai-code-stat__hint">编译期注册（含归属域）</div>
          </n-card>
        </n-grid-item>
        <n-grid-item>
          <n-card :bordered="false" class="ai-code-stat">
            <div class="ai-code-stat__label">最新迁移</div>
            <div class="ai-code-stat__value">p{{ inspect?.migrations?.latestNumber ?? 0 }}</div>
            <div class="ai-code-stat__hint">
              下一建议 {{ inspect?.migrations?.nextPrefix || '—' }} · 共
              {{ inspect?.migrations?.total ?? 0 }} 份
            </div>
          </n-card>
        </n-grid-item>
        <n-grid-item>
          <n-card :bordered="false" class="ai-code-stat">
            <div class="ai-code-stat__label">架构体检</div>
            <div class="ai-code-stat__value">
              {{ doctor ? (doctor.passed ? '0 ERROR' : `${doctor.errorCount} ERROR`) : '—' }}
            </div>
            <div class="ai-code-stat__hint">{{ doctor?.ruleCount ?? 0 }} 条规则 · {{ doctor?.passed ? '全绿' : '待修复' }}</div>
          </n-card>
        </n-grid-item>
      </n-grid>

      <n-card :bordered="false" class="ai-code-panel">
        <n-tabs type="line" animated>
          <n-tab-pane name="cli" tab="CLI 命令构建器">
            <n-grid cols="1 s:2 m:3" responsive="screen" :x-gap="16" :y-gap="12">
              <n-grid-item>
                <div class="ai-code-field">
                  <div class="ai-code-field__label">命令</div>
                  <n-select v-model:value="commandForm.command" :options="commandOptions" />
                </div>
              </n-grid-item>
              <n-grid-item>
                <div class="ai-code-field">
                  <div class="ai-code-field__label">表名</div>
                  <n-select
                    v-model:value="commandForm.table"
                    :options="tableOptions"
                    filterable
                    clearable
                    placeholder="选择数据库表"
                  />
                </div>
              </n-grid-item>
              <n-grid-item>
                <div class="ai-code-field">
                  <div class="ai-code-field__label">归属域</div>
                  <n-select v-model:value="commandForm.scope" :options="scopeOptions" />
                </div>
              </n-grid-item>
              <n-grid-item>
                <div class="ai-code-field">
                  <div class="ai-code-field__label">模块名</div>
                  <n-input v-model:value="commandForm.moduleName" placeholder="如 blog（gen addon/crud 使用）" />
                </div>
              </n-grid-item>
              <n-grid-item>
                <div class="ai-code-field">
                  <div class="ai-code-field__label">显示名</div>
                  <n-input v-model:value="commandForm.label" placeholder="如 博客" />
                </div>
              </n-grid-item>
              <n-grid-item>
                <div class="ai-code-field">
                  <div class="ai-code-field__label">开关</div>
                  <n-space>
                    <n-checkbox v-model:checked="commandForm.dryRun">--dry-run</n-checkbox>
                    <n-checkbox v-model:checked="commandForm.json">--json</n-checkbox>
                  </n-space>
                </div>
              </n-grid-item>
            </n-grid>

            <n-input
              class="ai-code-code"
              type="textarea"
              readonly
              :value="commandText"
              :autosize="{ minRows: 2, maxRows: 5 }"
            />
            <n-space class="ai-code-actions">
              <n-button type="primary" @click="copyCommand">一键复制命令</n-button>
              <n-button quaternary @click="resetCommand">重置参数</n-button>
            </n-space>

            <n-divider>全部 CLI 能力（实时来自 inspect）</n-divider>
            <n-data-table
              size="small"
              :columns="cliTableColumns"
              :data="inspect?.cliCommands ?? []"
              :row-key="(row) => row.name"
              :pagination="false"
              :bordered="false"
            />
          </n-tab-pane>

          <n-tab-pane name="prompt" tab="AI 提示词工作台">
            <n-grid cols="1 s:2 m:3" responsive="screen" :x-gap="16" :y-gap="12">
              <n-grid-item>
                <div class="ai-code-field">
                  <div class="ai-code-field__label">场景</div>
                  <n-select v-model:value="promptForm.scenario" :options="promptScenarioOptions" />
                </div>
              </n-grid-item>
              <n-grid-item v-if="promptForm.scenario === 'github'">
                <div class="ai-code-field">
                  <div class="ai-code-field__label">GitHub 仓库</div>
                  <n-input v-model:value="promptForm.repo" placeholder="https://github.com/owner/repo" />
                </div>
              </n-grid-item>
              <n-grid-item v-if="promptForm.scenario !== 'migration'">
                <div class="ai-code-field">
                  <div class="ai-code-field__label">模块名</div>
                  <n-input v-model:value="promptForm.moduleName" placeholder="如 blog" />
                </div>
              </n-grid-item>
              <n-grid-item v-if="promptForm.scenario === 'table-crud'">
                <div class="ai-code-field">
                  <div class="ai-code-field__label">数据表</div>
                  <n-select
                    v-model:value="promptForm.table"
                    :options="tableOptions"
                    filterable
                    clearable
                    placeholder="选择数据库表"
                  />
                </div>
              </n-grid-item>
            </n-grid>

            <n-input
              class="ai-code-code"
              type="textarea"
              readonly
              :value="promptText"
              :autosize="{ minRows: 10, maxRows: 22 }"
            />
            <n-space class="ai-code-actions">
              <n-button type="primary" @click="copyPrompt">一键复制 Prompt</n-button>
            </n-space>
            <p class="ai-code-hint">
              提示词已自动注入实时最新迁移号（p{{ inspect?.migrations?.latestNumber ?? '?' }} → 下一
              {{ inspect?.migrations?.nextPrefix || 'p?_' }}）、4 个 Skills 路径与全量验收门禁命令。
            </p>
          </n-tab-pane>

          <n-tab-pane name="snapshot" tab="实时约束与元数据">
            <n-divider>架构硬红线 × doctor 实时状态</n-divider>
            <n-data-table
              size="small"
              :columns="hardRuleTableColumns"
              :data="hardRuleRows"
              :row-key="(row) => row.id"
              :pagination="false"
              :bordered="false"
            />

            <template v-if="doctor && doctor.issues.length">
              <n-divider>doctor 问题清单（{{ doctor.issues.length }}）</n-divider>
              <n-data-table
                size="small"
                :columns="issueTableColumns"
                :data="doctor.issues"
                :row-key="(row) => `${row.ruleId}-${row.file}-${row.line}`"
                :pagination="false"
                :bordered="false"
              />
            </template>

            <n-divider>平台专属模块（不得进入租户套餐与开通授权）</n-divider>
            <n-data-table
              size="small"
              :columns="platformOnlyTableColumns"
              :data="inspect?.platformOnlyModules ?? []"
              :row-key="(row) => row.permissionPrefix"
              :pagination="false"
              :bordered="false"
            />

            <n-divider>共享表白名单</n-divider>
            <n-data-table
              size="small"
              :columns="sharedTableColumnsDef"
              :data="inspect?.sharedTables ?? []"
              :row-key="(row) => row.table"
              :pagination="false"
              :bordered="false"
            />

            <n-divider>已注册模块</n-divider>
            <n-data-table
              size="small"
              :columns="moduleTableColumns"
              :data="inspect?.modules ?? []"
              :row-key="(row) => row.name"
              :pagination="false"
              :bordered="false"
            />

            <n-divider>可用字典（避免重复定义）</n-divider>
            <n-data-table
              size="small"
              :columns="dictTableColumns"
              :data="inspect?.dicts ?? []"
              :row-key="(row) => `${row.kind}-${row.key}`"
              :pagination="false"
              :bordered="false"
            />
          </n-tab-pane>
        </n-tabs>
      </n-card>
    </n-spin>
  </div>
</template>

<script lang="ts" setup>
  /**
   * 开发工具 → AI 代码（UPG-A1）
   *
   * 零漂移：页面所有元数据均来自 /aiCode/inspect 与 /aiCode/doctor 实时返回，
   * 不在前端硬编码模块清单、迁移号、字典或约束文案。
   * 安全：接口受 RequirePlatformIdentity 保护；本页面不提供任何在线写源码入口。
   */
  import { computed, onMounted, reactive, ref } from 'vue';
  import { useMessage } from 'naive-ui';
  import { usePermission } from '@/hooks/web/usePermission';
  import { Doctor, Inspect } from '@/api/develop/aiCode';
  import {
    AiCodeInspectData,
    DoctorReport,
    buildCliCommand,
    buildPrompt,
    cliColumns,
    copyText,
    dictColumns,
    hardRuleColumns,
    issueColumns,
    mergeHardRules,
    moduleColumns,
    newCommandForm,
    newPromptForm,
    platformOnlyColumns,
    sharedTableColumns,
  } from './model';

  const message = useMessage();
  const { hasPermission } = usePermission();

  const inspect = ref<AiCodeInspectData | null>(null);
  const doctor = ref<DoctorReport | null>(null);
  const loading = ref(false);
  const doctorLoading = ref(false);
  const loadError = ref('');

  const commandForm = reactive(newCommandForm());
  const promptForm = reactive(newPromptForm());

  const canDoctor = computed(() => hasPermission(['/aiCode/doctor']));

  const tableOptions = computed(() =>
    (inspect.value?.tables ?? []).map((table) => ({ label: table, value: table }))
  );

  const commandText = computed(() => buildCliCommand(commandForm));

  const promptText = computed(() =>
    buildPrompt(promptForm, {
      appVersion: inspect.value?.appVersion ?? '-',
      latestNumber: inspect.value?.migrations?.latestNumber ?? 0,
      nextPrefix: inspect.value?.migrations?.nextPrefix ?? 'p?_',
    })
  );

  const hardRuleRows = computed(() => mergeHardRules(inspect.value, doctor.value));

  const cliTableColumns = cliColumns();
  const hardRuleTableColumns = hardRuleColumns();
  const issueTableColumns = issueColumns();
  const platformOnlyTableColumns = platformOnlyColumns();
  const sharedTableColumnsDef = sharedTableColumns();
  const moduleTableColumns = moduleColumns();
  const dictTableColumns = dictColumns();

  async function loadInspect() {
    loading.value = true;
    loadError.value = '';
    try {
      const data = (await Inspect()) as AiCodeInspectData;
      inspect.value = data;
      if (!commandForm.table && data.tables?.length) {
        commandForm.table = data.tables[0];
      }
    } catch (err: any) {
      loadError.value = err?.message || String(err);
    } finally {
      loading.value = false;
    }
  }

  async function loadDoctor() {
    doctorLoading.value = true;
    try {
      doctor.value = (await Doctor()) as DoctorReport;
    } catch (err: any) {
      message.error(err?.message || '架构体检失败');
    } finally {
      doctorLoading.value = false;
    }
  }

  function reloadDoctor() {
    loadDoctor();
  }

  async function copyCommand() {
    const ok = await copyText(commandText.value);
    ok ? message.success('命令已复制') : message.error('复制失败，请手动选择文本复制');
  }

  async function copyPrompt() {
    const ok = await copyText(promptText.value);
    ok ? message.success('Prompt 已复制，可直接发给 ZCode / Claude / Kimi') : message.error('复制失败，请手动选择文本复制');
  }

  function resetCommand() {
    Object.assign(commandForm, newCommandForm());
    if (inspect.value?.tables?.length) {
      commandForm.table = inspect.value.tables[0];
    }
  }

  onMounted(async () => {
    await loadInspect();
    if (canDoctor.value) {
      await loadDoctor();
    }
  });
</script>

<style lang="less" scoped>
  .ai-code-header {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
  }

  .ai-code-desc {
    flex: 1;
    min-width: 280px;
    margin: 0;
    line-height: 1.7;
    opacity: 0.85;
  }

  .ai-code-alert {
    margin-bottom: 16px;
  }

  .ai-code-summary {
    margin-bottom: 16px;
  }

  .ai-code-stat__label {
    font-size: 13px;
    opacity: 0.65;
  }

  .ai-code-stat__value {
    margin-top: 8px;
    font-size: 24px;
    font-weight: 600;
    line-height: 1.2;
  }

  .ai-code-stat__hint {
    margin-top: 6px;
    font-size: 12px;
    opacity: 0.6;
  }

  .ai-code-panel {
    margin-bottom: 16px;
  }

  .ai-code-field__label {
    margin-bottom: 6px;
    font-size: 13px;
    opacity: 0.75;
  }

  .ai-code-code {
    margin-top: 8px;
  }

  .ai-code-actions {
    margin: 12px 0;
  }

  .ai-code-hint {
    margin: 8px 0 0;
    font-size: 12px;
    opacity: 0.65;
  }
</style>

<style lang="less">
  .ai-code-copy-holder {
    position: fixed;
    top: -1000px;
    left: -1000px;
  }
</style>
