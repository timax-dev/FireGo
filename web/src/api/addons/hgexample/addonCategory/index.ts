import { http, jumpExport } from '@/utils/http/axios';

// 获取插件测试分类列表
export function List(params) {
  return http.request({
    url: '/hgexample/addonCategory/list',
    method: 'get',
    params,
  });
}

// 删除/批量删除插件测试分类
export function Delete(params) {
  return http.request({
    url: '/hgexample/addonCategory/delete',
    method: 'POST',
    params,
  });
}

// 添加/编辑插件测试分类
export function Edit(params) {
  return http.request({
    url: '/hgexample/addonCategory/edit',
    method: 'POST',
    params,
  });
}

// 修改插件测试分类状态
export function Status(params) {
  return http.request({
    url: '/hgexample/addonCategory/status',
    method: 'POST',
    params,
  });
}

// 获取插件测试分类指定详情
export function View(params) {
  return http.request({
    url: '/hgexample/addonCategory/view',
    method: 'GET',
    params,
  });
}

// 获取插件测试分类最大排序
export function MaxSort() {
  return http.request({
    url: '/hgexample/addonCategory/maxSort',
    method: 'GET',
  });
}

// 导出插件测试分类
export function Export(params) {
  jumpExport('/hgexample/addonCategory/export', params);
}

// 获取插件测试分类关系树选项
export function TreeOption() {
  return http.request({
    url: '/hgexample/addonCategory/treeOption',
    method: 'GET',
  });
}