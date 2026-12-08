-- =============================================================
-- 品牌资源替换 · 历史 logo / 默认头像改为自有品牌（PostgreSQL）
--
-- 背景：种子与存量数据里的默认头像、网站 logo、注册默认头像
--   仍指向上游 HotGo 的 CDN 图片
--   （https://gmycos.facms.cn/hotgo/attachment/2023-02-09/cqdq8er9nfkchdopav.png）。
--   该地址是上游演示站的资源，属于历史遗留：既暴露上游域名，
--   也随时可能被上游下架，导致头像 404。
--
-- 修正：统一指向本平台自有的静态资源 /upload/logo/firego-logo.png
--   （文件位于 server/resource/public/upload/logo/firego-logo.png，随服务端一起部署）。
--
-- 幂等：按「仍指向旧地址」为条件更新，重复执行不再改动；
--   未使用旧地址的环境（如已手工换过的）不受影响。
-- =============================================================
DO $$
DECLARE
  old_host_pattern text := '%gmycos.facms.cn%';
  old_file_pattern text := '%cqdq8er9nfkchdopav%';
  new_logo         text := '/upload/logo/firego-logo.png';
  n_member int := 0;
  n_config int := 0;
BEGIN
  UPDATE hg_admin_member
     SET avatar = new_logo, updated_at = now()
   WHERE avatar IS NOT NULL AND avatar <> ''
     AND (avatar LIKE old_host_pattern OR avatar LIKE old_file_pattern);
  GET DIAGNOSTICS n_member = ROW_COUNT;

  UPDATE hg_sys_config
     SET value = new_logo, updated_at = now()
   WHERE key IN ('basicLogo', 'loginAvatar')
     AND value IS NOT NULL AND value <> ''
     AND (value LIKE old_host_pattern OR value LIKE old_file_pattern);
  GET DIAGNOSTICS n_config = ROW_COUNT;

  RAISE NOTICE '品牌资源替换完成：成员头像 % 行，系统配置 % 行', n_member, n_config;
END $$;
