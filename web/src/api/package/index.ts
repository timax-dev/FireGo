import { http, jumpExport } from '@/utils/http/axios';

// 获取套餐列表
export function List(params) {
  return http.request({ url: '/package/list', method: 'get', params });
}

// 删除/批量删除套餐
export function Delete(params) {
  return http.request({ url: '/package/delete', method: 'POST', params });
}

// 添加/编辑套餐
export function Edit(params) {
  return http.request({ url: '/package/edit', method: 'POST', params });
}

// 修改套餐状态
export function Status(params) {
  return http.request({ url: '/package/status', method: 'POST', params });
}

// 获取套餐指定详情
export function View(params) {
  return http.request({ url: '/package/view', method: 'GET', params });
}

// 获取套餐最大排序
export function MaxSort() {
  return http.request({ url: '/package/maxSort', method: 'GET' });
}

// 套餐下拉选项（租户开通/编辑用）
export function Option() {
  return http.request({ url: '/package/option', method: 'GET' });
}

// 导出套餐
export function Export(params) {
  jumpExport('/package/export', params);
}

// 获取套餐已授权菜单
export function MenuIds(params) {
  return http.request({ url: '/package/menuIds', method: 'GET', params });
}

// 保存套餐功能授权（全量覆盖）
export function UpdateMenuIds(params) {
  return http.request({ url: '/package/updateMenuIds', method: 'POST', params });
}
