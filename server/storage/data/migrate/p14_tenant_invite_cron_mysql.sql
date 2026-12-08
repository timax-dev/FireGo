-- =============================================================
-- p14：租户邀请过期任务注册（MySQL）
-- 配套 p14_tenant_invite_cron_pgsql.sql，语义一致。
-- 可重复执行（NOT EXISTS 守卫）。
-- =============================================================

INSERT INTO hg_sys_cron (group_id, title, name, params, pattern, policy, count, sort, remark, status, created_at, updated_at)
SELECT 1, '租户邀请过期', 'tenant_invite_expire', '', '0 */5 * * * *', 1, 1, 120,
       '将已过期仍未接受的租户开通邀请置为 expired，并停用对应待开通租户；5 分钟运行一次',
       1, NOW(), NOW()
FROM DUAL
WHERE NOT EXISTS (SELECT 1 FROM hg_sys_cron WHERE name = 'tenant_invite_expire');
