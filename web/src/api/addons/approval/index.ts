import { http } from '@/utils/http/axios';

export type QueryValue = string | number | boolean | null | undefined | QueryValue[];
export interface Recordable<T = any> {
  [key: string]: T;
}
export interface PageResult<T = Recordable> {
  list: T[];
  page?: number;
  pageSize?: number;
  totalCount?: number;
  pageCount?: number;
}
export interface ApprovalFlowNode {
  nodeKey: string;
  name: string;
  signMode: number;
  approverType: string;
  userIds: number[];
  roleIds: number[];
}
export interface ListParams extends Recordable<QueryValue> {
  page?: number;
  pageSize?: number;
}
export interface TaskAttachment {
  fileName: string;
  fileUrl: string;
  fileSize?: number;
  mimeType?: string;
}

export function FlowList(params: ListParams): Promise<PageResult> {
  return http.request({ url: '/approval/flow/list', method: 'get', params });
}

export function FlowView(params: { id: number }): Promise<Recordable> {
  return http.request({ url: '/approval/flow/view', method: 'get', params });
}

export function FlowEdit(params: Recordable): Promise<Recordable> {
  return http.request({ url: '/approval/flow/edit', method: 'post', params });
}

export function FlowStatus(params: { id: number; status: number }): Promise<unknown> {
  return http.request({ url: '/approval/flow/status', method: 'post', params });
}

export function FlowDelete(params: { id: number }): Promise<unknown> {
  return http.request({ url: '/approval/flow/delete', method: 'post', params });
}

export function FlowOptions(params?: { category?: string }): Promise<{ list: Array<Recordable> }> {
  return http.request({ url: '/approval/flow/options', method: 'get', params });
}

export function FlowApproverOptions(): Promise<{
  users: Array<Recordable>;
  roles: Array<Recordable>;
  depts?: Array<Recordable>;
  dicts?: Array<Recordable>;
  bizModules?: Array<Recordable>;
}> {
  return http.request({ url: '/approval/flow/approverOptions', method: 'get' });
}

export function TaskTodo(params: ListParams): Promise<PageResult> {
  return http.request({ url: '/approval/task/todo', method: 'get', params });
}

export function TaskDone(params: ListParams): Promise<PageResult> {
  return http.request({ url: '/approval/task/done', method: 'get', params });
}

export function TaskApprove(params: {
  taskId: string;
  comment?: string;
  attachments?: TaskAttachment[];
}): Promise<unknown> {
  return http.request({ url: '/approval/task/approve', method: 'post', params });
}

export function TaskReject(params: {
  taskId: string;
  comment: string;
  attachments?: TaskAttachment[];
}): Promise<unknown> {
  return http.request({ url: '/approval/task/reject', method: 'post', params });
}

export function TaskTransfer(params: {
  taskId: string;
  toUserId: number;
  reason?: string;
  attachments?: TaskAttachment[];
}): Promise<unknown> {
  return http.request({ url: '/approval/task/transfer', method: 'post', params });
}

export function TaskTransferOptions(): Promise<{ users: Array<Recordable> }> {
  return http.request({ url: '/approval/task/transferOptions', method: 'get' });
}

export function InstanceMy(params: ListParams): Promise<PageResult> {
  return http.request({ url: '/approval/instance/my', method: 'get', params });
}

export function InstanceList(params: ListParams): Promise<PageResult> {
  return http.request({ url: '/approval/instance/list', method: 'get', params });
}

export function InstanceDetail(params: { instanceId: string }): Promise<Recordable> {
  return http.request({ url: '/approval/instance/detail', method: 'get', params });
}

export function InstanceCancel(params: { instanceId: string; reason?: string }): Promise<unknown> {
  return http.request({ url: '/approval/instance/cancel', method: 'post', params });
}

// ==================== V2 表单模板 ====================
export function FormList(params: ListParams): Promise<PageResult> {
  return http.request({ url: '/approval/form/list', method: 'get', params });
}
export function FormView(params: { id: number }): Promise<Recordable> {
  return http.request({ url: '/approval/form/view', method: 'get', params });
}
export function FormEdit(params: Recordable): Promise<unknown> {
  return http.request({ url: '/approval/form/edit', method: 'post', params });
}
export function FormStatus(params: { id: number; status: number }): Promise<unknown> {
  return http.request({ url: '/approval/form/status', method: 'post', params });
}
export function FormDelete(params: { id: number }): Promise<unknown> {
  return http.request({ url: '/approval/form/delete', method: 'post', params });
}
export function FormCopy(params: Recordable): Promise<Recordable> {
  return http.request({ url: '/approval/form/copy', method: 'post', params });
}
export function FormOptions(): Promise<{ list: Array<Recordable> }> {
  return http.request({ url: '/approval/form/options', method: 'get' });
}
export function FormExport(params: { id: number }): Promise<Recordable> {
  return http.request({ url: '/approval/form/export', method: 'get', params });
}
export function FormImport(params: { data: string }): Promise<Recordable> {
  return http.request({ url: '/approval/form/import', method: 'post', params });
}
export function FormDataSources(): Promise<{ list: Array<Recordable> }> {
  return http.request({ url: '/approval/form/dataSources', method: 'get' });
}
export function FormDataSourceQuery(params: {
  key: string;
  keyword?: string;
  params?: Recordable;
}): Promise<{ list: Array<Recordable> }> {
  return http.request({ url: '/approval/form/dataSourceQuery', method: 'post', params });
}

// ==================== V2 流程设计 ====================
export function FlowSaveDraft(params: Recordable): Promise<Recordable> {
  return http.request({ url: '/approval/flow/saveDraft', method: 'post', params });
}
export function FlowPublish(params: Recordable): Promise<Recordable> {
  return http.request({ url: '/approval/flow/publish', method: 'post', params });
}
export function FlowVersions(params: {
  flowKey: string;
  page?: number;
  perPage?: number;
  pageSize?: number;
}): Promise<Recordable> {
  return http.request({ url: '/approval/flow/versions', method: 'get', params });
}
export function FlowCopy(params: Recordable): Promise<Recordable> {
  return http.request({ url: '/approval/flow/copy', method: 'post', params });
}
export function FlowExport(params: { id: number }): Promise<Recordable> {
  return http.request({ url: '/approval/flow/export', method: 'get', params });
}
export function FlowImport(params: { data: string }): Promise<Recordable> {
  return http.request({ url: '/approval/flow/import', method: 'post', params });
}
export function FlowCategoryList(): Promise<{ list: Array<Recordable>; tree: Array<Recordable> }> {
  return http.request({ url: '/approval/flow/categoryList', method: 'get' });
}
export function FlowCategoryEdit(params: Recordable): Promise<unknown> {
  return http.request({ url: '/approval/flow/categoryEdit', method: 'post', params });
}
export function FlowCategoryDelete(params: { id: number }): Promise<unknown> {
  return http.request({ url: '/approval/flow/categoryDelete', method: 'post', params });
}

// ==================== V2 发起申请 ====================
export function ApplyTemplates(params?: Recordable): Promise<{ groups: Array<Recordable>; list: Array<Recordable> }> {
  return http.request({ url: '/approval/apply/templates', method: 'get', params });
}
export function ApplyPreview(params: { flowKey: string; variables: Recordable }): Promise<Recordable> {
  return http.request({ url: '/approval/apply/preview', method: 'post', params });
}
export function ApplySaveDraft(params: Recordable): Promise<Recordable> {
  return http.request({ url: '/approval/apply/saveDraft', method: 'post', params });
}
export function ApplySubmit(params: Recordable): Promise<Recordable> {
  return http.request({ url: '/approval/apply/submit', method: 'post', params });
}
export function ApplyResubmit(params: {
  instanceId: string;
  variables: Recordable;
  comment?: string;
}): Promise<Recordable> {
  return http.request({ url: '/approval/apply/resubmit', method: 'post', params });
}

// ==================== V2 收件箱工作台 ====================
export function TaskInbox(params: ListParams): Promise<PageResult> {
  return http.request({ url: '/approval/task/inbox', method: 'get', params });
}
export function TaskBuckets(params?: { keyword?: string }): Promise<Recordable> {
  return http.request({ url: '/approval/task/buckets', method: 'get', params });
}
export function TaskClaim(params: { taskId: string }): Promise<unknown> {
  return http.request({ url: '/approval/task/claim', method: 'post', params });
}
export function TaskUnclaim(params: { taskId: string }): Promise<unknown> {
  return http.request({ url: '/approval/task/unclaim', method: 'post', params });
}
export function TaskBatchApprove(params: { taskIds: string[]; comment?: string }): Promise<Recordable> {
  return http.request({ url: '/approval/task/batchApprove', method: 'post', params });
}
export function TaskBatchReject(params: { taskIds: string[]; comment: string }): Promise<Recordable> {
  return http.request({ url: '/approval/task/batchReject', method: 'post', params });
}
export function TaskDelegate(params: {
  taskId: string;
  toUserId: number;
  reason?: string;
  attachments?: TaskAttachment[];
}): Promise<unknown> {
  return http.request({ url: '/approval/task/delegate', method: 'post', params });
}
export function TaskResolve(params: { taskId: string }): Promise<unknown> {
  return http.request({ url: '/approval/task/resolve', method: 'post', params });
}
export function TaskReturn(params: {
  taskId: string;
  targetActivityId: string;
  reason?: string;
  attachments?: TaskAttachment[];
}): Promise<unknown> {
  return http.request({ url: '/approval/task/return', method: 'post', params });
}
export function TaskAddSign(params: { taskId: string; userIds: number[]; reason?: string }): Promise<unknown> {
  return http.request({ url: '/approval/task/addSign', method: 'post', params });
}
export function TaskReduceSign(params: { taskId: string; userIds: number[]; reason?: string }): Promise<unknown> {
  return http.request({ url: '/approval/task/reduceSign', method: 'post', params });
}
export function TaskComments(params: { taskId: string }): Promise<{ list: Array<Recordable> }> {
  return http.request({ url: '/approval/task/comments', method: 'get', params });
}
export function TaskComment(params: { taskId: string; content: string }): Promise<{ id: string }> {
  return http.request({ url: '/approval/task/comment', method: 'post', params });
}

// ==================== V2 实例动作 ====================
export function InstanceRecall(params: { instanceId: string; reason?: string }): Promise<unknown> {
  return http.request({ url: '/approval/instance/recall', method: 'post', params });
}
export function InstanceUrge(params: { instanceId: string; message?: string }): Promise<unknown> {
  return http.request({ url: '/approval/instance/urge', method: 'post', params });
}

// ==================== V2 审批统计 ====================
export function StatsOverview(params: Recordable): Promise<Recordable> {
  return http.request({ url: '/approval/stats/overview', method: 'get', params });
}
export function StatsExport(params: Recordable): Promise<Recordable> {
  return http.request({ url: '/approval/stats/export', method: 'get', params });
}

// ==================== V2 离岗代审 ====================
export function DelegateList(params: ListParams): Promise<PageResult> {
  return http.request({ url: '/approval/delegate/list', method: 'get', params });
}
export function DelegateEdit(params: Recordable): Promise<{ id: number }> {
  return http.request({ url: '/approval/delegate/edit', method: 'post', params });
}
export function DelegateTransferExisting(params: { id: number }): Promise<Recordable> {
  return http.request({ url: '/approval/delegate/transferExisting', method: 'post', params });
}
export function DelegateFinish(params: { id: number }): Promise<unknown> {
  return http.request({ url: '/approval/delegate/finish', method: 'post', params });
}
export function DelegateDelete(params: { id: number }): Promise<unknown> {
  return http.request({ url: '/approval/delegate/delete', method: 'post', params });
}

// ==================== V2 流程监控 ====================
export function MonitorBacklog(): Promise<{ list: Array<Recordable> }> {
  return http.request({ url: '/approval/monitor/backlog', method: 'get' });
}
export function MonitorInstances(params: ListParams): Promise<PageResult> {
  return http.request({ url: '/approval/monitor/instances', method: 'get', params });
}
export function MonitorSuspend(params: { instanceId: string }): Promise<unknown> {
  return http.request({ url: '/approval/monitor/instance/suspend', method: 'post', params });
}
export function MonitorActivate(params: { instanceId: string }): Promise<unknown> {
  return http.request({ url: '/approval/monitor/instance/activate', method: 'post', params });
}
export function MonitorTerminate(params: { instanceId: string; reason: string }): Promise<unknown> {
  return http.request({ url: '/approval/monitor/instance/terminate', method: 'post', params });
}
export function MonitorDelete(params: { instanceId: string; reason: string }): Promise<unknown> {
  return http.request({ url: '/approval/monitor/instance/delete', method: 'post', params });
}
export function MonitorVariables(params: { instanceId: string }): Promise<Recordable> {
  return http.request({ url: '/approval/monitor/instance/variables', method: 'get', params });
}
export function MonitorSaveVariables(params: { instanceId: string; variables: Recordable }): Promise<unknown> {
  return http.request({ url: '/approval/monitor/instance/variables', method: 'post', params });
}
export function MonitorStuck(): Promise<{ list: Array<Recordable> }> {
  return http.request({ url: '/approval/monitor/instance/stuck', method: 'get' });
}
export function MonitorRedrive(params: { instanceId: string }): Promise<unknown> {
  return http.request({ url: '/approval/monitor/instance/redrive', method: 'post', params });
}
export function MonitorTasks(params: ListParams): Promise<PageResult> {
  return http.request({ url: '/approval/monitor/tasks', method: 'get', params });
}
export function MonitorReassign(params: { taskId: string; newAssignee: number; reason?: string }): Promise<unknown> {
  return http.request({ url: '/approval/monitor/task/reassign', method: 'post', params });
}
export function MonitorAssign(params: { taskId: string; assignee: number; reason: string }): Promise<unknown> {
  return http.request({ url: '/approval/monitor/task/assign', method: 'post', params });
}
export function MonitorProxyAudit(params: { taskId: string; approved: boolean; reason: string }): Promise<unknown> {
  return http.request({ url: '/approval/monitor/task/proxyAudit', method: 'post', params });
}
export function MonitorDeleteLogs(params: ListParams): Promise<PageResult> {
  return http.request({ url: '/approval/monitor/deleteLogs', method: 'get', params });
}
