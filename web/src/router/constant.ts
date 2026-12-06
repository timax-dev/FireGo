export const RedirectName = 'Redirect';
export const ErrorPage = () => import('@/views/exception/404.vue');
export const Layout = () => import('@/layout/index.vue');
export const ParentLayout = () => import('@/layout/parentLayout.vue');

/**
 * 仅平台身份可访问的路由（按后端菜单 name 匹配）。
 *
 * 后端菜单表没有「平台专属」标记，故由前端维护此清单，在路由生成时写入 meta.platformOnly，
 * 再由路由守卫兜底拦截。这只是纵深防御的一层：
 *   - 租户角色本就不会被授权这些菜单，正常情况下看不到入口；
 *   - 真正的越权拦截在后端（/tenant/open、/tenant/renew、/tenant/edit 等均限平台超管）。
 * 新增平台专属页面时同步登记到这里。
 */
export const PLATFORM_ONLY_MENU_NAMES = ['system_tenant'];
