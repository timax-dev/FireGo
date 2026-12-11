import type { RouteRecordRaw } from 'vue-router';
import { isNavigationFailure, Router } from 'vue-router';
import { useUserStoreWidthOut } from '@/store/modules/user';
import { useAsyncRouteStoreWidthOut } from '@/store/modules/asyncRoute';
import { ACCESS_TOKEN } from '@/store/mutation-types';
import { planeStorage } from '@/utils/plane';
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
function blockPlatformOnlyRoute(to, userStore, next, router: Router, asyncRouteStore): boolean {
  if (!to.meta?.platformOnly) return false;
  if (userStore.isPlatformView || userStore.isImpersonating) return false;
  window['$message']?.warning('该功能仅平台管理员可用');
  const fallback = resolveFirstAccessiblePath(router, asyncRouteStore) || PageEnum.BASE_HOME;
  next({ path: fallback, replace: true });
  return true;
}

/**
 * 解析登录后的默认落地页。
 *
 * 不能硬编码 /dashboard：菜单由「套餐功能授权」决定，租户套餐里可能不含
 * Dashboard（例如只授了系统设置/配置管理/字典管理），此时 /dashboard 不在
 * 动态路由表里，落到 404。这里按当前账号实际可访问的菜单取第一个叶子路由。
 *
 * 返回 null 表示找不到（例如该账号完全没有任何菜单），由调用方保留原目标。
 */
function resolveFirstAccessiblePath(router: Router, asyncRouteStore): string | null {
  const menus: any[] = (asyncRouteStore.getMenus as any) || [];

  // 深度优先取第一个「有 path 且不是纯目录」的节点
  const walk = (nodes: any[]): string | null => {
    for (const node of nodes) {
      if (node?.children?.length) {
        const found = walk(node.children);
        if (found) return found;
      }
      const path = node?.path;
      // 过滤外链、iframe、以及没有实际组件的目录节点
      if (!path || /^https?:/.test(path) || path === '/') continue;
      if (node?.meta?.hidden) continue;
      // 能解析到真实路由（不是 404 兜底）才算数
      if (!isErrorPageMatch(router.resolve(path))) {
        return path;
      }
    }
    return null;
  };

  return walk(menus);
}

/**
 * 解析结果是否落到了 404 兜底路由。
 *
 * 注意：ErrorPage 是「父 Layout + 子页面」两层结构（ErrorPage → ErrorPageSon），
 * 未注册的路径 resolve 出来的 name 是子路由 `ErrorPageSon` 而不是 `ErrorPage`。
 * 只比对自己的 name 会把 404 误判成「可访问」，因此必须检查整条 matched 链。
 */
function isErrorPageMatch(resolved): boolean {
  if (!resolved || !resolved.matched || resolved.matched.length === 0) return true;
  for (const record of resolved.matched) {
    const name = record?.name;
    if (name === PageEnum.ERROR_PAGE_NAME || name === 'ErrorPageSon') return true;
    if (record?.path === '/:path(.*)*') return true;
  }
  return false;
}

/**
 * 目标路径是否已不再可访问（不在动态路由表里 / 解析到 404）。
 */
function isPathAccessible(router: Router, path: string): boolean {
  return !isErrorPageMatch(router.resolve(path));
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

    // Handoff 自己负责票据兑换，不加载旧会话或动态业务路由。
    if (to.name === 'Handoff') {
      next();
      return;
    }

    // Whitelist can be directly entered
    if (whitePathList.includes(to.path as PageEnum)) {
      await userStore.LoadLoginConfig();
      next();
      return;
    }

    const token = planeStorage.get(ACCESS_TOKEN);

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
      if (blockPlatformOnlyRoute(to, userStore, next, router, asyncRouteStore)) {
        Loading && Loading.finish();
        return;
      }
      next();
      return;
    }

    const redirectPath = (from.query.redirect || to.path) as string;
    const redirect = decodeURIComponent(redirectPath);
    const nextData = to.path === redirect ? { ...to, replace: true } : { path: redirect };
    let userInfo;
    try {
      userInfo = await userStore.GetInfo();
      await userStore.LoadLoginConfig();
    } catch (_) {
      // 错面登录/会话失效已由 HTTP 层给出明确提示；清理该平面的错误身份，
      // 不把预期鉴权失败继续抛成未处理的导航 Promise rejection。
      userStore.clearLocalSession();
      Loading && Loading.finish();
      next({ path: LOGIN_PATH, replace: true });
      return;
    }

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
    const targetPath = nextData.path || redirect;
    const resolved = router.resolve(targetPath);
    if (blockPlatformOnlyRoute(resolved, userStore, next, router, asyncRouteStore)) {
      Loading && Loading.finish();
      return;
    }

    // 落地页兜底：目标不可访问时（典型是 / 与 /dashboard 不在该账号菜单里），
    // 跳到该账号实际可访问的第一个菜单。否则租户会被套餐授权收窄后直接吃 404。
    if (!isPathAccessible(router, targetPath)) {
      const fallback = resolveFirstAccessiblePath(router, asyncRouteStore);
      if (fallback && fallback !== targetPath) {
        next({ path: fallback, replace: true });
        Loading && Loading.finish();
        return;
      }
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
