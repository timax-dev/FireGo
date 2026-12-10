import { http } from '@/utils/http/axios';

// 获取模块中心列表
export function List(params) {
  return http.request({ url: '/addons/list', method: 'get', params });
}

// 调整模块运行状态
export function Status(params) {
  return http.request({ url: '/addons/status', method: 'POST', params });
}
