import { http } from '@/utils/http/axios';

/**
 * @description: 角色列表
 */
export function getRoleList(params) {
  return http.request({
    url: '/role/list',
    method: 'GET',
    params,
  });
}

export function getRoleOption() {
  const params = { pageSize: 100 };
  return getRoleList(params);
}

export function Edit(params) {
  return http.request({
    url: '/role/edit',
    method: 'POST',
    params,
  });
}

export function Delete(params) {
  return http.request({
    url: '/role/delete',
    method: 'POST',
    params,
  });
}

export function UpdatePermissions(params) {
  return http.request({
    url: '/role/updatePermissions',
    method: 'POST',
    params,
  });
}

export function GetPermissions(params) {
  return http.request({
    url: '/role/getPermissions',
    method: 'GET',
    params,
  });
}

export function DataScopeSelect() {
  return http.request({
    url: '/role/dataScope/select',
    method: 'GET',
  });
}

export function DataScopeEdit(params) {
  return http.request({
    url: '/role/dataScope/edit',
    method: 'POST',
    params,
  });
}

// 获取可授权菜单树（双面可用，scope: tenant | platform）
// 平台身份可传 targetTenantId 按目标租户功能授权天花板裁剪。
export interface GrantableMenusParams {
  scope?: 'tenant' | 'platform' | string;
  targetTenantId?: number;
}

export function GetGrantableMenus(params?: GrantableMenusParams) {
  return http.request({
    url: '/role/grantableMenus',
    method: 'GET',
    params,
  });
}
