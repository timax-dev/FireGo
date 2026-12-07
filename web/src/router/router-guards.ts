import type { RouteRecordRaw } from 'vue-router';
import { isNavigationFailure, Router } from 'vue-router';
import { useUserStoreWidthOut } from '@/store/modules/user';
import { useAsyncRouteStoreWidthOut } from '@/store/modules/asyncRoute';
import { ACCESS_TOKEN } from '@/store/mutation-types';
import { storage } from '@/utils/Storage';
import { PageEnum } from '@/enums/pageEnum';
import { ErrorPageRoute } from '@/router/base';
import { jump } from '@/utils/http/axios';
import { getNowUrl } from '@/utils/urlUtils';

const LOGIN_PATH = PageEnum.BASE_LOGIN;
const whitePathList = [LOGIN_PATH]; // no redirect whitelist

/**
 * 多租户：平台专属路由兜底守卫。
 *
 * 租户身份（tenantId > 0）访问 meta.platformOnly 的路由时重定向到首页。
 * 这是纵深防御，不替代后端鉴权：后端 /tenant/* 的写接口本身就限平台超管。
 * 平台超管代管某租户期间真实身份仍是平台，后端 assertPlatform 认真实身份，
 * 故代管态同样放行（与前端实施方案 §3.1 一致），否则代管中无法退出或切换其他租户。
 * 返回 true 表示已拦截并接管导航。
 */
function blockPlatformOnlyRoute(to, userStore, next): boolean {
  if (!to.meta?.platformOnly) return false;
  if (userStore.isPlatformView || userStore.isImpersonating) return false;
  window['$message']?.warning('该功能仅平台管理员可用');
  next({ path: PageEnum.BASE_HOME, replace: true });
  return true;
}

export function createRouterGuards(router: Router) {
  const userStore = useUserStoreWidthOut();
  const asyncRouteStore = useAsyncRouteStoreWidthOut();
  router.beforeEach(async (to, from, next) => {
    const Loading = window['$loading'] || null;
    Loading && Loading.start();

    if (from.path === LOGIN_PATH && to.name === 'errorPage') {
      next(PageEnum.BASE_HOME);
      return;
    }

    // Whitelist can be directly entered
    if (whitePathList.includes(to.path as PageEnum)) {
      await userStore.LoadLoginConfig();
      next();
      return;
    }

    const token = storage.get(ACCESS_TOKEN);

    if (!token) {
      // You can access without permissions. You need to set the routing meta.ignoreAuth to true
      if (to.meta.ignoreAuth) {
        next();
        return;
      }

      // redirect login page
      const redirectData: { path: string; replace: boolean; query?: Recordable<string> } = {
        path: LOGIN_PATH,
        replace: true,
      };
      if (to.path) {
        redirectData.query = {
          ...redirectData.query,
          redirect: to.path,
        };
      }
      next(redirectData);
      return;
    }

    if (asyncRouteStore.getIsDynamicAddedRoute) {
      // 身份已在首次加载时解析完毕，此处可直接判定
      if (blockPlatformOnlyRoute(to, userStore, next)) {
        Loading && Loading.finish();
        return;
      }
      next();
      return;
    }

    const redirectPath = (from.query.redirect || to.path) as string;
    const redirect = decodeURIComponent(redirectPath);
    const nextData = to.path === redirect ? { ...to, replace: true } : { path: redirect };
    const userInfo = await userStore.GetInfo();
    await userStore.LoadLoginConfig();

    // 是否允许获取微信openid
    if (userStore.allowWxOpenId()) {
      let path = nextData.path;
      if (path === LOGIN_PATH) {
        path = PageEnum.BASE_HOME_REDIRECT;
      }

      const URI = getNowUrl() + '#' + path;
      jump('/wechat/authorize', { type: 'openId', syncRedirect: URI });
      return;
    }

    await userStore.GetConfig();
    const routes = await asyncRouteStore.generateRoutes(userInfo);

    // 动态添加可访问路由表
    routes.forEach((item) => {
      router.addRoute(item as unknown as RouteRecordRaw);
    });

    //添加404
    const isErrorPage = router.getRoutes().findIndex((item) => item.name === ErrorPageRoute.name);
    if (isErrorPage === -1) {
      router.addRoute(ErrorPageRoute as unknown as RouteRecordRaw);
    }

    asyncRouteStore.setDynamicAddedRoute(true);

    // 首次加载：身份与路由刚就绪，需重新解析目标路由的 meta 后再判定
    const resolved = router.resolve(nextData.path || redirect);
    if (blockPlatformOnlyRoute(resolved, userStore, next)) {
      Loading && Loading.finish();
      return;
    }

    next(nextData);
    Loading && Loading.finish();
  });

  router.afterEach((to, _, failure) => {
    document.title = (to?.meta?.title as string) || document.title;
    if (isNavigationFailure(failure)) {
      //console.log('failed navigation', failure)
    }
    const Loading = window['$loading'] || null;
    Loading && Loading.finish();
  });

  router.onError((error) => {
    console.log(error, '路由错误');
  });
}
