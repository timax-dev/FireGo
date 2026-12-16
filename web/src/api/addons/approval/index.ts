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

export function FlowApproverOptions(): Promise<{ users: Array<Recordable>; roles: Array<Recordable> }> {
  return http.request({ url: '/approval/flow/approverOptions', method: 'get' });
}

export function TaskTodo(params: ListParams): Promise<PageResult> {
  return http.request({ url: '/approval/task/todo', method: 'get', params });
}

export function TaskDone(params: ListParams): Promise<PageResult> {
  return http.request({ url: '/approval/task/done', method: 'get', params });
}

export function TaskApprove(params: { taskId: string; comment?: string }): Promise<unknown> {
  return http.request({ url: '/approval/task/approve', method: 'post', params });
}

export function TaskReject(params: { taskId: string; comment: string }): Promise<unknown> {
  return http.request({ url: '/approval/task/reject', method: 'post', params });
}

export function TaskTransfer(params: { taskId: string; toUserId: number; reason?: string }): Promise<unknown> {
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
