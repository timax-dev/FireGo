import { http, jumpExport } from '@/utils/http/axios';

// 获取P8商品列表
export function List(params) {
  return http.request({
    url: '/p8CrudGoods/list',
    method: 'get',
    params,
  });
}

// 删除/批量删除P8商品
export function Delete(params) {
  return http.request({
    url: '/p8CrudGoods/delete',
    method: 'POST',
    params,
  });
}

// 添加/编辑P8商品
export function Edit(params) {
  return http.request({
    url: '/p8CrudGoods/edit',
    method: 'POST',
    params,
  });
}

// 修改P8商品状态
export function Status(params) {
  return http.request({
    url: '/p8CrudGoods/status',
    method: 'POST',
    params,
  });
}

// 获取P8商品指定详情
export function View(params) {
  return http.request({
    url: '/p8CrudGoods/view',
    method: 'GET',
    params,
  });
}

// 获取P8商品最大排序
export function MaxSort() {
  return http.request({
    url: '/p8CrudGoods/maxSort',
    method: 'GET',
  });
}

// 导出P8商品
export function Export(params) {
  jumpExport('/p8CrudGoods/export', params);
}