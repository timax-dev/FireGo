import { http, jumpExport } from '@/utils/http/axios';

// 获取多租户商品列表
export function List(params) {
  return http.request({
    url: '/mtGoods/list',
    method: 'get',
    params,
  });
}

// 删除/批量删除多租户商品
export function Delete(params) {
  return http.request({
    url: '/mtGoods/delete',
    method: 'POST',
    params,
  });
}

// 添加/编辑多租户商品
export function Edit(params) {
  return http.request({
    url: '/mtGoods/edit',
    method: 'POST',
    params,
  });
}

// 修改多租户商品状态
export function Status(params) {
  return http.request({
    url: '/mtGoods/status',
    method: 'POST',
    params,
  });
}

// 获取多租户商品指定详情
export function View(params) {
  return http.request({
    url: '/mtGoods/view',
    method: 'GET',
    params,
  });
}

// 获取多租户商品最大排序
export function MaxSort() {
  return http.request({
    url: '/mtGoods/maxSort',
    method: 'GET',
  });
}

// 导出多租户商品
export function Export(params) {
  jumpExport('/mtGoods/export', params);
}