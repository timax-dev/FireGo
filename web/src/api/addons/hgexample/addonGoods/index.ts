import { http, jumpExport } from '@/utils/http/axios';

// 获取插件测试商品列表
export function List(params) {
  return http.request({
    url: '/hgexample/addonGoods/list',
    method: 'get',
    params,
  });
}

// 删除/批量删除插件测试商品
export function Delete(params) {
  return http.request({
    url: '/hgexample/addonGoods/delete',
    method: 'POST',
    params,
  });
}

// 添加/编辑插件测试商品
export function Edit(params) {
  return http.request({
    url: '/hgexample/addonGoods/edit',
    method: 'POST',
    params,
  });
}

// 修改插件测试商品状态
export function Status(params) {
  return http.request({
    url: '/hgexample/addonGoods/status',
    method: 'POST',
    params,
  });
}

// 获取插件测试商品指定详情
export function View(params) {
  return http.request({
    url: '/hgexample/addonGoods/view',
    method: 'GET',
    params,
  });
}

// 获取插件测试商品最大排序
export function MaxSort() {
  return http.request({
    url: '/hgexample/addonGoods/maxSort',
    method: 'GET',
  });
}

// 导出插件测试商品
export function Export(params) {
  jumpExport('/hgexample/addonGoods/export', params);
}