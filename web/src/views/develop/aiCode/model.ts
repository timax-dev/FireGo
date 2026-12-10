import { h } from 'vue';
import type { DataTableColumns } from 'naive-ui';
import { NTag } from 'naive-ui';

/**
 * AI 代码工作台数据模型与纯函数工具。
 *
 * 所有展示数据均来自 `/aiCode/inspect` 与 `/aiCode/doctor` 实时返回，
 * 本文件不硬编码任何易过期的框架文案（迁移号、模块清单、字典、约束均实时渲染）。
 */

export interface ModuleInfo {
  name: string;
  label: string;
  scope: string;
  menuRoot: string;
  group: number;
  version: string;
  repo: string;
  brief: string;
}

export interface PlatformOnlyModuleInfo {
  permissionPrefix: string;
  menuNames: string[];
  reason: string;
}

export interface SharedTableInfo {
  table: string;
  reason: string;
}

export interface DictInfo {
  key: string;
  label: string;
  kind: string;
}

export interface MigrationSummary {
  latestNumber: number;
  latestFile: string;
  nextPrefix: string;
  total: number;
  files: string[];
}

export interface CliArgSpec {
  name: string;
  description: string;
  required: boolean;
}

export interface CliCommandSpec {
  name: string;
  summary: string;
  usage: string;
  example: string;
  args: CliArgSpec[];
  writesFiles: boolean;
  supportsDryRun: boolean;
  supportsJson: boolean;
}

export interface HardRuleSpec {
  id: string;
  title: string;
  rule: string;
  doctorRuleId: string;
}

export interface InspectReport {
  appVersion: string;
  goVersion: string;
  serverRoot: string;
  modules: ModuleInfo[];
  platformOnlyModules: PlatformOnlyModuleInfo[];
  sharedTables: SharedTableInfo[];
  dicts: DictInfo[];
  migrations: MigrationSummary;
  cliCommands: CliCommandSpec[];
  hardRules: HardRuleSpec[];
}

export interface AiCodeInspectData extends InspectReport {
  tables: string[];
}

export interface DoctorRuleResult {
  ruleId: string;
  name: string;
  description: string;
  issueCount: number;
  passed: boolean;
}

export interface DoctorIssue {
  ruleId: string;
  severity: string;
  file: string;
  line: number;
  message: string;
  fixHint: string;
}

export interface DoctorReport {
  passed: boolean;
  errorCount: number;
  ruleCount: number;
  rules: DoctorRuleResult[];
  issues: DoctorIssue[];
}

export type AiCodeDoctorData = DoctorReport;

export const scopeOptions = [
  { label: '租户归属 tenant', value: 'tenant' },
  { label: '平台专属 platform', value: 'platform' },
  { label: '账号归属 account', value: 'account' },
];

export const commandOptions = [
  { label: 'gen addon · 新建插件骨架', value: 'gen addon' },
  { label: 'gen crud · 按表生成 CRUD', value: 'gen crud' },
  { label: 'gen dao · 生成 DAO 模型', value: 'gen dao' },
  { label: 'gen service · 生成 service', value: 'gen service' },
  { label: 'inspect · 框架实时自省', value: 'inspect' },
  { label: 'doctor · 架构体检', value: 'doctor' },
];

export interface CommandForm {
  command: string;
  table: string;
  moduleName: string;
  label: string;
  scope: string;
  dryRun: boolean;
  json: boolean;
}

export function newCommandForm(): CommandForm {
  return {
    command: 'gen crud',
    table: '',
    moduleName: '',
    label: '',
    scope: 'tenant',
    dryRun: true,
    json: true,
  };
}

/** 按表单实时拼装可复制的 CLI 命令（与 `cliCommands` 定义同源）。 */
export function buildCliCommand(form: CommandForm): string {
  const parts: string[] = [];
  const flags: string[] = [];

  switch (form.command) {
    case 'gen addon': {
      parts.push('go run main.go gen addon');
      if (form.moduleName) parts.push(`--name ${form.moduleName}`);
      if (form.label) parts.push(`--label ${form.label}`);
      if (form.scope) parts.push(`--scope ${form.scope}`);
      break;
    }
    case 'gen crud': {
      parts.push('go run main.go gen crud');
      if (form.table) parts.push(`--table ${form.table}`);
      if (form.scope) parts.push(`--scope ${form.scope}`);
      if (form.moduleName) parts.push(`--addon ${form.moduleName}`);
      break;
    }
    case 'gen service': {
      parts.push('go run main.go gen service');
      if (form.moduleName) parts.push(`--addon ${form.moduleName}`);
      break;
    }
    case 'gen dao':
    case 'inspect':
    case 'doctor':
      parts.push(`go run main.go ${form.command}`);
      break;
    default:
      parts.push('go run main.go inspect');
  }

  if (form.dryRun && form.command.startsWith('gen ')) flags.push('--dry-run');
  if (form.json) flags.push('--json');

  const command = [...parts, ...flags].join(' ');
  return `cd server && ${command}`;
}

export type PromptScenario = 'github' | 'new-module' | 'table-crud' | 'migration';

export const promptScenarioOptions = [
  { label: '集成外部 GitHub 仓库', value: 'github' },
  { label: '新建垂直业务模块', value: 'new-module' },
  { label: '基于数据表开发业务', value: 'table-crud' },
  { label: '新增双端迁移 SQL', value: 'migration' },
];

export interface PromptForm {
  scenario: PromptScenario;
  repo: string;
  moduleName: string;
  table: string;
}

export function newPromptForm(): PromptForm {
  return {
    scenario: 'new-module',
    repo: '',
    moduleName: 'blog',
    table: '',
  };
}

export interface PromptContext {
  appVersion: string;
  latestNumber: number;
  nextPrefix: string;
}

/** 四个场景的 AI Prompt 模板：注入实时迁移号、Skill 路径与必跑门禁。 */
export function buildPrompt(form: PromptForm, ctx: PromptContext): string {
  const moduleName = form.moduleName || 'blog';
  const table = form.table || '<待生成表名>';
  const repo = form.repo || '<GitHub 仓库地址>';
  const gates = [
    'bash scripts/check-arch.sh',
    'bash scripts/test-tenant.sh --fresh',
    'cd web && pnpm build',
  ].join('\n');
  const skills = [
    '.agents/skills/firego-new-module/SKILL.md',
    '.agents/skills/firego-crud-codegen/SKILL.md',
    '.agents/skills/firego-db-migration/SKILL.md',
    '.agents/skills/firego-frontend-naive/SKILL.md',
  ].join('\n');

  const header = [
    `你是 FireGo v${ctx.appVersion} 项目的开发助手。`,
    '先阅读 AGENTS.md，并按需加载以下仓库级 Skills：',
    skills,
    '',
  ].join('\n');

  const footer = [
    '',
    '交付前必须执行以下门禁并全部通过：',
    gates,
    '',
    `当前最新迁移编号：p${ctx.latestNumber}；新增迁移请使用 ${ctx.nextPrefix} 前缀，PostgreSQL 与 MySQL 双端成对。`,
    '严禁修改 p1~p' + ctx.latestNumber + ' 已发布迁移与 server/resource/generate/default/** 模板。',
  ].join('\n');

  switch (form.scenario) {
    case 'github':
      return [
        header,
        `目标：把外部 GitHub 仓库 ${repo} 的能力集成为 FireGo 插件（目录 server/addons/${moduleName}）。`,
        '',
        '执行步骤：',
        '1. cd server && go run main.go inspect --json（读取模块/迁移/字典/共享表实时基线）',
        `2. go run main.go gen addon --name ${moduleName} --label <模块名> --scope tenant --dry-run --json`,
        '3. 确认文件清单后去掉 --dry-run 落盘，按 UPG-M1 规范补齐 router/service/logic',
        '4. go run main.go gen crud --table <表名> --addon ' + moduleName + ' --dry-run --json',
        '5. go run main.go doctor --json（必须 0 ERROR）',
        footer,
      ].join('\n');

    case 'new-module':
      return [
        header,
        `目标：新建垂直业务插件模块 ${moduleName}（归属域 tenant，菜单根节点 ${moduleName}）。`,
        '',
        '执行步骤：',
        `1. cd server && go run main.go gen addon --name ${moduleName} --label <模块显示名> --scope tenant --dry-run --json`,
        '2. 去掉 --dry-run 落盘后，在 server/addons/' + moduleName + ' 内实现业务逻辑',
        `3. go run main.go gen crud --table <表名> --addon ${moduleName} --dry-run --json 生成三域 CRUD 骨架`,
        '4. go run main.go gen service --addon ' + moduleName,
        '5. go run main.go doctor --json（必须 0 ERROR）',
        footer,
      ].join('\n');

    case 'table-crud':
      return [
        header,
        `目标：基于数据表 ${table} 生成完整 CRUD（接口/控制器/service/logic/前端页面），并扩展业务逻辑。`,
        '',
        '执行步骤：',
        `1. cd server && go run main.go gen crud --table ${table} --scope tenant --dry-run --json`,
        '2. 核对 --scope 与表结构（tenant_id/account_id 归属列）一致；platform 域须先登记 PlatformOnlyModules',
        '3. 去掉 --dry-run 落盘后，在 logic 层补充业务校验（优先 Filter()），controller 仅透传',
        '4. go run main.go doctor --json（必须 0 ERROR）',
        footer,
      ].join('\n');

    case 'migration':
    default:
      return [
        header,
        `目标：新增一组双端幂等迁移脚本，编号前缀 ${ctx.nextPrefix}。`,
        '',
        '执行步骤：',
        `1. 创建 server/storage/data/migrate/${ctx.nextPrefix}<topic>_pgsql.sql 与 ${ctx.nextPrefix}<topic>_mysql.sql`,
        '2. 双端脚本必须幂等（IF NOT EXISTS / NOT EXISTS 守卫），并同步追加到 server/storage/data/hotgo-pg.sql 末尾',
        '3. 严禁修改 p1~p' + ctx.latestNumber + ' 已发布迁移',
        '4. cd server && go run main.go doctor --json（ARCH-07 校验双端成对）',
        '5. bash scripts/test-tenant.sh --fresh（从种子重建独立验证库）',
        footer,
      ].join('\n');
  }
}

export interface HardRuleRow extends HardRuleSpec {
  passed: boolean;
  issueCount: number;
}

/** 合并硬约束与 doctor 实时结果（按 doctorRuleId 关联）。 */
export function mergeHardRules(inspect: InspectReport | null, doctor: DoctorReport | null): HardRuleRow[] {
  if (!inspect) return [];
  const statusMap = new Map<string, DoctorRuleResult>();
  (doctor?.rules ?? []).forEach((rule) => statusMap.set(rule.ruleId, rule));
  return inspect.hardRules.map((rule) => {
    const status = statusMap.get(rule.doctorRuleId);
    return {
      ...rule,
      passed: status ? status.passed : false,
      issueCount: status ? status.issueCount : 0,
    };
  });
}

function statusTag(passed: boolean, issueCount: number) {
  return h(
    NTag,
    { type: passed ? 'success' : 'error', size: 'small', bordered: false },
    { default: () => (passed ? 'PASS' : `FAIL (${issueCount})`) }
  );
}

export function cliColumns(): DataTableColumns<CliCommandSpec> {
  return [
    { title: '命令', key: 'name', width: 120 },
    { title: '说明', key: 'summary', minWidth: 220, ellipsis: { tooltip: true } },
    {
      title: '写文件',
      key: 'writesFiles',
      width: 90,
      render: (row) =>
        h(
          NTag,
          { type: row.writesFiles ? 'warning' : 'default', size: 'small', bordered: false },
          { default: () => (row.writesFiles ? '是' : '否') }
        ),
    },
    { title: '用法', key: 'usage', minWidth: 320, ellipsis: { tooltip: true } },
  ];
}

export function hardRuleColumns(): DataTableColumns<HardRuleRow> {
  return [
    { title: '编号', key: 'id', width: 90 },
    { title: '约束', key: 'title', width: 140 },
    { title: '内容', key: 'rule', minWidth: 260, ellipsis: { tooltip: true } },
    { title: 'doctor 规则', key: 'doctorRuleId', width: 110 },
    {
      title: '实时状态',
      key: 'passed',
      width: 120,
      render: (row) => statusTag(row.passed, row.issueCount),
    },
  ];
}

export function issueColumns(): DataTableColumns<DoctorIssue> {
  return [
    { title: '规则', key: 'ruleId', width: 90 },
    { title: '文件', key: 'file', minWidth: 260, ellipsis: { tooltip: true } },
    { title: '行', key: 'line', width: 70 },
    { title: '问题', key: 'message', minWidth: 220, ellipsis: { tooltip: true } },
    { title: '修复提示', key: 'fixHint', minWidth: 260, ellipsis: { tooltip: true } },
  ];
}

export function platformOnlyColumns(): DataTableColumns<PlatformOnlyModuleInfo> {
  return [
    { title: '权限前缀', key: 'permissionPrefix', width: 160 },
    {
      title: '页面级菜单',
      key: 'menuNames',
      width: 200,
      render: (row) => (row.menuNames?.length ? row.menuNames.join(', ') : '—'),
    },
    { title: '平台专属原因', key: 'reason', minWidth: 260, ellipsis: { tooltip: true } },
  ];
}

export function sharedTableColumns(): DataTableColumns<SharedTableInfo> {
  return [
    { title: '表名', key: 'table', width: 240 },
    { title: '共享理由', key: 'reason', minWidth: 300, ellipsis: { tooltip: true } },
  ];
}

export function dictColumns(): DataTableColumns<DictInfo> {
  return [
    { title: '字典 Key', key: 'key', width: 240 },
    { title: '名称', key: 'label', minWidth: 200, ellipsis: { tooltip: true } },
    {
      title: '类型',
      key: 'kind',
      width: 100,
      render: (row) =>
        h(
          NTag,
          { type: row.kind === 'enum' ? 'info' : 'default', size: 'small', bordered: false },
          { default: () => row.kind }
        ),
    },
  ];
}

export function moduleColumns(): DataTableColumns<ModuleInfo> {
  return [
    { title: '模块', key: 'name', width: 150 },
    { title: '显示名', key: 'label', width: 140 },
    {
      title: '归属域',
      key: 'scope',
      width: 110,
      render: (row) =>
        h(
          NTag,
          { type: row.scope === 'platform' ? 'warning' : 'success', size: 'small', bordered: false },
          { default: () => row.scope }
        ),
    },
    { title: '菜单根', key: 'menuRoot', width: 140 },
    { title: '版本', key: 'version', width: 100 },
    { title: '简介', key: 'brief', minWidth: 220, ellipsis: { tooltip: true } },
  ];
}

/** 复制文本到剪贴板（含旧浏览器兜底）。 */
export async function copyText(text: string): Promise<boolean> {
  if (!text) return false;
  if (navigator.clipboard?.writeText) {
    try {
      await navigator.clipboard.writeText(text);
      return true;
    } catch {
      // 继续走兜底方案（非 HTTPS 环境可能拒绝）
    }
  }
  try {
    const textarea = document.createElement('textarea');
    textarea.value = text;
    textarea.setAttribute('readonly', 'readonly');
    textarea.className = 'ai-code-copy-holder';
    document.body.appendChild(textarea);
    textarea.select();
    const ok = document.execCommand('copy');
    document.body.removeChild(textarea);
    return ok;
  } catch {
    return false;
  }
}
