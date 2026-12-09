import { http, jumpExport } from '@/utils/http/axios';

// 获取测试分类树列表
export function List(params) {
  return http.request({
    url: '/demoCategory/list',
    method: 'get',
    params,
  });
}

// 删除/批量删除测试分类树
export function Delete(params) {
  return http.request({
    url: '/demoCategory/delete',
    method: 'POST',
    params,
  });
}

// 添加/编辑测试分类树
export function Edit(params) {
  return http.request({
    url: '/demoCategory/edit',
    method: 'POST',
    params,
  });
}

// 修改测试分类树状态
export function Status(params) {
  return http.request({
    url: '/demoCategory/status',
    method: 'POST',
    params,
  });
}

// 获取测试分类树指定详情
export function View(params) {
  return http.request({
    url: '/demoCategory/view',
    method: 'GET',
    params,
  });
}

// 获取测试分类树最大排序
export function MaxSort() {
  return http.request({
    url: '/demoCategory/maxSort',
    method: 'GET',
  });
}

// 导出测试分类树
export function Export(params) {
  jumpExport('/demoCategory/export', params);
}

// 获取测试分类树关系树选项
export function TreeOption() {
  return http.request({
    url: '/demoCategory/treeOption',
    method: 'GET',
  });
}