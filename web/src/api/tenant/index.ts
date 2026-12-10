import { http } from '@/utils/http/axios';

export interface TenantHandoffModel {
  ticket: string;
  targetTenantId: number;
  targetTenantName: string;
  mode: 'super' | 'readonly';
  expiresIn: number;
}

// 平台超管签发一次性票据，平台平面下自动请求 /platform/tenant/handoff。
export function Handoff(params: { tenantId: number; mode: 'super' | 'readonly' }) {
  return http.request<TenantHandoffModel>({
    url: '/tenant/handoff',
    method: 'POST',
    params,
  });
}
