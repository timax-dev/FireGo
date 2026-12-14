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

// 获取选项树表列表
export function List(params: ListParams): Promise<PageResult> {
  return http.request({
    url: '/optionTreeDemo/list',
    method: 'get',
    params,
  });
}

// 删除/批量删除选项树表
export function Delete(params: DeleteParams): Promise<unknown> {
  return http.request({
    url: '/optionTreeDemo/delete',
    method: 'POST',
    params,
  });
}

// 添加/编辑选项树表
export function Edit(params: EditParams): Promise<unknown> {
  return http.request({
    url: '/optionTreeDemo/edit',
    method: 'POST',
    params,
  });
}

// 获取选项树表指定详情
export function View(params: ViewParams): Promise<Recordable> {
  return http.request({
    url: '/optionTreeDemo/view',
    method: 'GET',
    params,
  });
}

// 获取选项树表最大排序
export function MaxSort(): Promise<{sort: number} > {
  return http.request({
    url: '/optionTreeDemo/maxSort',
    method: 'GET',
  });
}

// 获取选项树表关系树选项
export function TreeOption(): Promise<Recordable[]> {
  return http.request({
    url: '/optionTreeDemo/treeOption',
    method: 'GET',
  });
}
