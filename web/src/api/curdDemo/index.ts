import { http, jumpExport } from '@/utils/http/axios';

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
export interface EditParams extends Recordable<QueryValue> {
  id?: number;
}
export interface DeleteParams extends Recordable<QueryValue> {
  id?: number | number[];
}
export interface StatusParams extends Recordable<QueryValue> {
  id: number;
  status: number;
}
export interface SwitchParams extends Recordable<QueryValue> {
  id: number;
  key: string;
  value: number;
}
export interface ViewParams extends Recordable<QueryValue> {
  id: number;
}

// 获取CURD列表列表
export function List(params: ListParams): Promise<PageResult> {
  return http.request({
    url: '/curdDemo/list',
    method: 'get',
    params,
  });
}

// 删除/批量删除CURD列表
export function Delete(params: DeleteParams): Promise<unknown> {
  return http.request({
    url: '/curdDemo/delete',
    method: 'POST',
    params,
  });
}

// 添加/编辑CURD列表
export function Edit(params: EditParams): Promise<unknown> {
  return http.request({
    url: '/curdDemo/edit',
    method: 'POST',
    params,
  });
}

// 修改CURD列表状态
export function Status(params: StatusParams): Promise<unknown> {
  return http.request({
    url: '/curdDemo/status',
    method: 'POST',
    params,
  });
}

// 操作CURD列表开关
export function Switch(params: SwitchParams): Promise<unknown> {
  return http.request({
    url: '/curdDemo/switch',
    method: 'POST',
    params,
  });
}

// 获取CURD列表指定详情
export function View(params: ViewParams): Promise<Recordable> {
  return http.request({
    url: '/curdDemo/view',
    method: 'GET',
    params,
  });
}

// 获取CURD列表最大排序
export function MaxSort(): Promise<{sort: number} > {
  return http.request({
    url: '/curdDemo/maxSort',
    method: 'GET',
  });
}

// 导出CURD列表
export function Export(params?: ListParams): void {
  jumpExport('/curdDemo/export', params);
}
