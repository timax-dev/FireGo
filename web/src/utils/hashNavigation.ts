/** 更新 hash 路由的 query，保留页面级 plane/handoff 查询与原有 hash。 */
export function buildHashRouterParameterUrl(url: string, key: string, value: unknown): string {
  const hashIndex = url.indexOf('#');
  const baseWithQuery = hashIndex >= 0 ? url.slice(0, hashIndex) : url;
  const hash = hashIndex >= 0 ? url.slice(hashIndex) : '';
  const hashQueryIndex = hash.indexOf('?');
  const hashPath = hashQueryIndex >= 0 ? hash.slice(0, hashQueryIndex) : hash;
  const hashQuery = hashQueryIndex >= 0 ? hash.slice(hashQueryIndex + 1) : '';
  const params = new URLSearchParams(hashQuery);
  params.set(key, String(value));
  const query = params.toString();
  return `${baseWithQuery}${hashPath}${query ? `?${query}` : ''}`;
}
