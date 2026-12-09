import { http, jumpExport } from '@/utils/http/axios';

// 获取P8分类树列表
export function List(params) {
  return http.request({
    url: '/p8TreeDept/list',
    method: 'get',
    params,
  });
}

// 删除/批量删除P8分类树
export function Delete(params) {
  return http.request({
    url: '/p8TreeDept/delete',
    method: 'POST',
    params,
  });
}

// 添加/编辑P8分类树
export function Edit(params) {
  return http.request({
    url: '/p8TreeDept/edit',
    method: 'POST',
    params,
  });
}

// 修改P8分类树状态
export function Status(params) {
  return http.request({
    url: '/p8TreeDept/status',
    method: 'POST',
    params,
  });
}

// 获取P8分类树指定详情
export function View(params) {
  return http.request({
    url: '/p8TreeDept/view',
    method: 'GET',
    params,
  });
}

// 获取P8分类树最大排序
export function MaxSort() {
  return http.request({
    url: '/p8TreeDept/maxSort',
    method: 'GET',
  });
}

// 导出P8分类树
export function Export(params) {
  jumpExport('/p8TreeDept/export', params);
}

// 获取P8分类树关系树选项
export function TreeOption() {
  return http.request({
    url: '/p8TreeDept/treeOption',
    method: 'GET',
  });
}