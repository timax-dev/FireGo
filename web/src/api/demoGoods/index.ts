import { http, jumpExport } from '@/utils/http/axios';

// 获取测试商品列表
export function List(params) {
  return http.request({
    url: '/demoGoods/list',
    method: 'get',
    params,
  });
}

// 删除/批量删除测试商品
export function Delete(params) {
  return http.request({
    url: '/demoGoods/delete',
    method: 'POST',
    params,
  });
}

// 添加/编辑测试商品
export function Edit(params) {
  return http.request({
    url: '/demoGoods/edit',
    method: 'POST',
    params,
  });
}

// 修改测试商品状态
export function Status(params) {
  return http.request({
    url: '/demoGoods/status',
    method: 'POST',
    params,
  });
}

// 获取测试商品指定详情
export function View(params) {
  return http.request({
    url: '/demoGoods/view',
    method: 'GET',
    params,
  });
}

// 获取测试商品最大排序
export function MaxSort() {
  return http.request({
    url: '/demoGoods/maxSort',
    method: 'GET',
  });
}

// 导出测试商品
export function Export(params) {
  jumpExport('/demoGoods/export', params);
}