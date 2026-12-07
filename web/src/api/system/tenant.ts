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