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
export interface ListParams extends Recordable<QueryValue> {
  page?: number;
  pageSize?: number;
}

export function MenuTree(params?: ListParams): Promise<{ list: Array<Recordable> }> {
  return http.request({ url: '/cms/menu/tree', method: 'get', params });
}

export function MenuList(params?: ListParams): Promise<PageResult> {
  return http.request({ url: '/cms/menu/list', method: 'get', params });
}

export function MenuView(params: { id: number }): Promise<Recordable> {
  return http.request({ url: '/cms/menu/view', method: 'get', params });
}

export function MenuEdit(params: Recordable): Promise<unknown> {
  return http.request({ url: '/cms/menu/edit', method: 'post', params });
}

export function MenuDelete(params: { id: number }): Promise<unknown> {
  return http.request({ url: '/cms/menu/delete', method: 'post', params });
}

export function MenuStatus(params: { id: number; status: number }): Promise<unknown> {
  return http.request({ url: '/cms/menu/status', method: 'post', params });
}

export function MenuOptions(): Promise<{ list: Array<Recordable> }> {
  return http.request({ url: '/cms/menu/options', method: 'get' });
}

export function ArticleList(params: ListParams): Promise<PageResult> {
  return http.request({ url: '/cms/article/list', method: 'get', params });
}

export function ArticleView(params: { id: number }): Promise<Recordable> {
  return http.request({ url: '/cms/article/view', method: 'get', params });
}

export function ArticleEdit(params: Recordable): Promise<{ id: number }> {
  return http.request({ url: '/cms/article/edit', method: 'post', params });
}

export function ArticleDelete(params: { id: number }): Promise<unknown> {
  return http.request({ url: '/cms/article/delete', method: 'post', params });
}

export function ArticlePublish(params: { id: number }): Promise<Recordable> {
  return http.request({ url: '/cms/article/publish', method: 'post', params });
}

export function ArticleOffline(params: { id: number }): Promise<unknown> {
  return http.request({ url: '/cms/article/offline', method: 'post', params });
}

export function ArticleCancelApproval(params: { id: number }): Promise<unknown> {
  return http.request({ url: '/cms/article/cancelApproval', method: 'post', params });
}

export function ArticleApprovalDetail(params: { id: number }): Promise<Recordable> {
  return http.request({ url: '/cms/article/approvalDetail', method: 'get', params });
}

export function ConfigGet(params: { group: string }): Promise<{ group: string; list: Recordable }> {
  return http.request({ url: '/cms/config/get', method: 'get', params });
}

export function ConfigUpdate(params: { group: string; list: Recordable }): Promise<unknown> {
  return http.request({ url: '/cms/config/update', method: 'post', params });
}

export function ConfigMeta(): Promise<{
  approvalEnabled: boolean;
  approvalFlowPath?: string;
  flows: Array<Recordable>;
  message: string;
}> {
  return http.request({ url: '/cms/config/meta', method: 'get' });
}
