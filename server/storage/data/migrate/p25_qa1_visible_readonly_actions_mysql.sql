-- QA1 普通管理员可见行操作的只读辅助接口授权（MySQL，幂等）
-- 只补详情/日志读取，不授予编辑、执行任务或其他高危权限。
UPDATE hg_admin_menu
SET permissions = '/serveLicense/list,/serveLicense/view', updated_at = NOW()
WHERE name = 'monitor_netconn';

UPDATE hg_admin_menu
SET permissions = '/cron/list,/cron/dispatchLog', updated_at = NOW()
WHERE name = 'system_cron';
