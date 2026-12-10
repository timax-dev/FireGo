import { http } from '@/utils/http/axios';

/**
 * AI 代码工作台：框架实时自省（平台专属，只读）
 */
export function Inspect() {
  return http.request({
    url: '/aiCode/inspect',
    method: 'get',
  });
}

/**
 * AI 代码工作台：架构体检（平台专属，只读）
 */
export function Doctor() {
  return http.request({
    url: '/aiCode/doctor',
    method: 'get',
  });
}
