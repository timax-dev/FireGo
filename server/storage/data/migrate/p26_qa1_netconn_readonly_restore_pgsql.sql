-- QA1 恢复在线服务列表读取并保留许可证详情（PostgreSQL，幂等）
UPDATE hg_admin_menu
SET permissions = '/monitor/netOnlineList,/monitor/netOption,/serveLicense/list,/serveLicense/view', updated_at = now()
WHERE name = 'monitor_netconn';
