-- =============================================================
-- 品牌资源替换 · 历史 logo / 默认头像改为自有品牌（MySQL 8.x）
-- 口径与 PgSQL 版（p11_brand_assets_pgsql.sql）完全一致。
--
-- 背景：种子与存量数据里的默认头像、网站 logo、注册默认头像
--   仍指向上游 HotGo 的 CDN 图片（gmycos.facms.cn/.../cqdq8er9nfkchdopav.png）。
--   属于历史遗留：暴露上游域名，且随时可能被上游下架导致头像 404。
--
-- 修正：统一指向本平台自有静态资源 /upload/logo/firego-logo.png
--   （文件位于 server/resource/public/upload/logo/firego-logo.png）。
--
-- 幂等：按「仍指向旧地址」为条件更新，重复执行不再改动。
-- =============================================================

UPDATE `hg_admin_member`
   SET `avatar` = '/upload/logo/firego-logo.png', `updated_at` = NOW()
 WHERE `avatar` IS NOT NULL AND `avatar` <> ''
   AND (`avatar` LIKE '%gmycos.facms.cn%' OR `avatar` LIKE '%cqdq8er9nfkchdopav%');

UPDATE `hg_sys_config`
   SET `value` = '/upload/logo/firego-logo.png', `updated_at` = NOW()
 WHERE `key` IN ('basicLogo', 'loginAvatar')
   AND `value` IS NOT NULL AND `value` <> ''
   AND (`value` LIKE '%gmycos.facms.cn%' OR `value` LIKE '%cqdq8er9nfkchdopav%');
