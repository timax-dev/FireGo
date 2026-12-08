-- =============================================================
-- p14：租户邀请过期任务注册（PostgreSQL）
--
-- 背景：两阶段开通（requireAcceptance=true）会留下 pending 邀请 + pending 租户。
-- 邀请过期后若不迁移状态，租户会永久停留在「pending + 停用」——成员无法登录、
-- 平台也无法重新开通。代码侧已提供 ExpireInvite 与 internal/crons/tenant_invite.go，
-- 但定时任务只有登记在 hg_sys_cron 且 status=1 时才会被 StartCron 加载。
--
-- 特性：可重复执行（NOT EXISTS 守卫）。pattern 为 6 段（秒 分 时 日 月 周）。
-- =============================================================

INSERT INTO hg_sys_cron (group_id, title, name, params, pattern, policy, count, sort, remark, status, created_at, updated_at)
SELECT 1, '租户邀请过期', 'tenant_invite_expire', '', '0 */5 * * * *', 1, 1, 120,
       '将已过期仍未接受的租户开通邀请置为 expired，并停用对应待开通租户；5 分钟运行一次',
       1, now(), now()
WHERE NOT EXISTS (SELECT 1 FROM hg_sys_cron WHERE name = 'tenant_invite_expire');
