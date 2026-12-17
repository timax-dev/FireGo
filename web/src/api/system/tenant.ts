import { http, jumpExport } from '@/utils/http/axios';

/**
 * 租户管理（平台端）与租户端只读信息 API。
 * 对接后端 server/api/admin/tenant/tenant.go。
 *
 * 隔离红线：
 *   - 列表/详情/导出一律不传 tenantId 过滤条件，隔离由后端登录上下文决定；
 *   - 表单提交体不含 tenant_id/tenantId（租户主数据自身的主键 id 除外）；
 *   - /tenant/info 不接受任何入参，租户ID 由后端从上下文解析。
 */

// 获取租户列表（平台端）
export function List(params) {
  return http.request({
    url: '/tenant/list',
    method: 'GET',
    params,
  });
}

// 获取指定租户详情（平台端）
export function View(params) {
  return http.request({
    url: '/tenant/view',
    method: 'GET',
    params,
  });
}

// 获取本租户信息（租户端只读，无入参）
export function Info() {
  return http.request({
    url: '/tenant/info',
    method: 'GET',
  });
}

// 添加/编辑租户主数据（平台端）
// 注意：Edit 只维护租户主数据行；要一次性交付可登录的租户请用 Open。
export function Edit(params) {
  return http.request({
    url: '/tenant/edit',
    method: 'POST',
    params,
  });
}

// 删除/批量删除租户（平台端）
export function Delete(params) {
  return http.request({
    url: '/tenant/delete',
    method: 'POST',
    params,
  });
}

// 修改租户状态（平台端）
export function Status(params) {
  return http.request({
    url: '/tenant/status',
    method: 'POST',
    params,
  });
}

// 导出租户（平台端，整页跳转下载）
export function Export(params) {
  jumpExport('/tenant/export', params);
}

// 开通租户（平台超管）：单事务交付 租户 + 根部门 + 管理员角色 + 菜单授权 + 负责人账号
export function Open(params) {
  return http.request({
    url: '/tenant/open',
    method: 'POST',
    params,
  });
}

// 租户续期（平台超管）：expireAt 留空表示改为不限期
export function Renew(params) {
  return http.request({
    url: '/tenant/renew',
    method: 'POST',
    params,
  });
}

// 租户维度统计（平台端，G-09）：成员数/订单数/附件存储。
// tenantId=0 返回全部租户（含平台自身行 tenantId=0）；>0 只返回指定租户。
// 汇总 summary 仅统计租户行（不含平台）。隔离与守卫由后端 assertPlatform 决定。
export function Stats(params?: { tenantId?: number }) {
  return http.request({
    url: '/tenant/stats',
    method: 'GET',
    params,
  });
}
// ==================== UPG-UX1：平台租户用户/角色运维（仅 /platform 控制面） ====================

// 目标租户角色树
export function TenantRoleList(params: { tenantId: number }) {
  return http.request({ url: '/tenant/role/list', method: 'GET', params });
}

// 目标租户内新增/更新角色
export function TenantRoleEdit(params: Recordable) {
  return http.request({ url: '/tenant/role/edit', method: 'POST', params });
}

// 删除目标租户角色
export function TenantRoleDelete(params: { tenantId: number; id: number }) {
  return http.request({ url: '/tenant/role/delete', method: 'POST', params });
}

// 获取目标租户角色菜单权限
export function TenantRolePermissions(params: { tenantId: number; roleId: number }) {
  return http.request({ url: '/tenant/role/permissions', method: 'GET', params });
}

// 更新目标租户角色菜单权限
export function TenantRoleUpdatePermissions(params: {
  tenantId: number;
  roleId: number;
  menuIds: number[];
}) {
  return http.request({ url: '/tenant/role/updatePermissions', method: 'POST', params });
}

// 更新目标租户角色数据权限
export function TenantRoleDataScopeEdit(params: {
  tenantId: number;
  id: number;
  dataScope: number;
  customDept: number[];
}) {
  return http.request({ url: '/tenant/role/dataScopeEdit', method: 'POST', params });
}

// 查询目标租户成员列表
export function TenantMemberList(params: Recordable) {
  return http.request({ url: '/tenant/member/list', method: 'GET', params });
}

// 获取目标租户成员表单选项
export function TenantMemberOptions(params: { tenantId: number }) {
  return http.request({ url: '/tenant/member/options', method: 'GET', params });
}

// 目标租户内新增/更新成员
export function TenantMemberEdit(params: Recordable) {
  return http.request({ url: '/tenant/member/edit', method: 'POST', params });
}

// 更新目标租户成员状态
export function TenantMemberStatus(params: { tenantId: number; id: number; status: number }) {
  return http.request({ url: '/tenant/member/status', method: 'POST', params });
}

// 重置目标租户成员密码
export function TenantMemberResetPwd(params: {
  tenantId: number;
  id: number;
  password: string;
}) {
  return http.request({ url: '/tenant/member/resetPwd', method: 'POST', params });
}

// 删除目标租户成员
export function TenantMemberDelete(params: { tenantId: number; id: number }) {
  return http.request({ url: '/tenant/member/delete', method: 'POST', params });
}

// ==================== UPG-AUTH1：租户功能授权（平台专属，仅 /platform 控制面） ====================

export interface TenantAuthModuleGroup {
  name: string;
  label: string;
  version?: string;
  scope?: string;
  brief?: string;
  enabled: boolean;
  rootMenuId?: number;
  menuIds: number[];
}

export interface TenantAuthModuleGroupsResult {
  list: TenantAuthModuleGroup[];
  baseMenuIds: number[];
}

export interface TenantAuthGetResult {
  menuIds: number[];
  memberLimit: number;
  memberCount: number;
  enabledModules: string[];
}

export interface TenantAuthUpdateParams {
  tenantId: number;
  menuIds: number[];
  memberLimit?: number;
  syncRootRole?: boolean;
}

export interface TenantAuthUpdateResult {
  menuCount: number;
  prunedRoleCount: number;
  prunedMenuCount: number;
  addedToRootCount: number;
}

// 获取可授权业务模块分组与基础系统能力菜单
export function TenantAuthModuleGroups(): Promise<TenantAuthModuleGroupsResult> {
  return http.request({ url: '/tenant/auth/moduleGroups', method: 'GET' });
}

// 获取目标租户当前功能授权
export function TenantAuthGet(params: { tenantId: number }): Promise<TenantAuthGetResult> {
  return http.request({ url: '/tenant/auth/get', method: 'GET', params });
}

// 保存目标租户功能授权（全量覆盖，事务内级联回收角色权限）
export function TenantAuthUpdate(params: TenantAuthUpdateParams): Promise<TenantAuthUpdateResult> {
  return http.request({ url: '/tenant/auth/update', method: 'POST', params });
}
