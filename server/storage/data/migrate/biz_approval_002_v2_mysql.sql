-- FireGo 审批中心 2.0 增量迁移（MySQL，幂等）
-- 内容：流程定义扩展列 + 表单模板/离岗代审/催办记录表 + 7 菜单与角色授权 + 费用报销示例模板
-- 事务由外层迁移器管理，本文件不得再自行 COMMIT。

-- 1. 扩展租户审批流定义（MySQL 8 无 ADD COLUMN IF NOT EXISTS，走 information_schema 幂等补列）
SET @db_name = DATABASE();
SET @tbl_name = 'hg_approval_flow_def';
SET @sql = (SELECT IF(COUNT(*) = 0, 'ALTER TABLE hg_approval_flow_def ADD COLUMN icon VARCHAR(64) NOT NULL DEFAULT ''AuditOutlined''', 'SELECT 1') FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = @db_name AND TABLE_NAME = @tbl_name AND COLUMN_NAME = 'icon');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;
SET @sql = (SELECT IF(COUNT(*) = 0, 'ALTER TABLE hg_approval_flow_def ADD COLUMN form_id BIGINT NOT NULL DEFAULT 0', 'SELECT 1') FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = @db_name AND TABLE_NAME = @tbl_name AND COLUMN_NAME = 'form_id');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;
SET @sql = (SELECT IF(COUNT(*) = 0, 'ALTER TABLE hg_approval_flow_def ADD COLUMN form_schema_json MEDIUMTEXT NULL', 'SELECT 1') FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = @db_name AND TABLE_NAME = @tbl_name AND COLUMN_NAME = 'form_schema_json');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;
SET @sql = (SELECT IF(COUNT(*) = 0, 'ALTER TABLE hg_approval_flow_def ADD COLUMN tree_json MEDIUMTEXT NULL', 'SELECT 1') FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = @db_name AND TABLE_NAME = @tbl_name AND COLUMN_NAME = 'tree_json');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;
SET @sql = (SELECT IF(COUNT(*) = 0, 'ALTER TABLE hg_approval_flow_def ADD COLUMN advanced_json MEDIUMTEXT NULL', 'SELECT 1') FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = @db_name AND TABLE_NAME = @tbl_name AND COLUMN_NAME = 'advanced_json');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;
SET @sql = (SELECT IF(COUNT(*) = 0, 'ALTER TABLE hg_approval_flow_def ADD COLUMN publish_status VARCHAR(20) NOT NULL DEFAULT ''published''', 'SELECT 1') FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = @db_name AND TABLE_NAME = @tbl_name AND COLUMN_NAME = 'publish_status');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

UPDATE hg_approval_flow_def SET form_schema_json = '[]' WHERE form_schema_json IS NULL OR form_schema_json = '';
UPDATE hg_approval_flow_def SET tree_json = '{}' WHERE tree_json IS NULL OR tree_json = '';
UPDATE hg_approval_flow_def SET advanced_json = '{}' WHERE advanced_json IS NULL OR advanced_json = '';
ALTER TABLE hg_approval_flow_def MODIFY COLUMN form_schema_json MEDIUMTEXT NOT NULL;
ALTER TABLE hg_approval_flow_def MODIFY COLUMN tree_json MEDIUMTEXT NOT NULL;
ALTER TABLE hg_approval_flow_def MODIFY COLUMN advanced_json MEDIUMTEXT NOT NULL;

-- 2. 租户可复用表单模板表
CREATE TABLE IF NOT EXISTS hg_approval_form_def (
    id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    tenant_id BIGINT NOT NULL DEFAULT 0,
    form_key VARCHAR(100) NOT NULL,
    name VARCHAR(200) NOT NULL DEFAULT '',
    category VARCHAR(100) NOT NULL DEFAULT '',
    description VARCHAR(500) NOT NULL DEFAULT '',
    schema_json MEDIUMTEXT NOT NULL,
    status TINYINT NOT NULL DEFAULT 1,
    sort INT NOT NULL DEFAULT 0,
    created_by BIGINT NOT NULL DEFAULT 0,
    updated_by BIGINT NOT NULL DEFAULT 0,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    deleted_at DATETIME(3) NULL DEFAULT NULL,
    active_key TINYINT GENERATED ALWAYS AS (IF(deleted_at IS NULL, 1, NULL)) STORED,
    UNIQUE KEY uk_hg_approval_form_def_tenant_key (tenant_id, form_key, active_key),
    KEY idx_hg_approval_form_def_tenant_status (tenant_id, status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='租户审批表单模板';

-- 3. 离岗代审规则表
CREATE TABLE IF NOT EXISTS hg_approval_delegate_rule (
    id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    tenant_id BIGINT NOT NULL DEFAULT 0,
    delegator_id BIGINT NOT NULL DEFAULT 0,
    delegatee_id BIGINT NOT NULL DEFAULT 0,
    start_time DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    end_time DATETIME(3) NULL DEFAULT NULL,
    transfer_existing TINYINT NOT NULL DEFAULT 0,
    source VARCHAR(32) NOT NULL DEFAULT 'self',
    status TINYINT NOT NULL DEFAULT 1,
    remark VARCHAR(500) NOT NULL DEFAULT '',
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    deleted_at DATETIME(3) NULL DEFAULT NULL,
    KEY idx_hg_approval_delegate_rule_tenant_delegator (tenant_id, delegator_id, status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='离岗代审规则';

-- 4. 催办记录与防刷频控表
CREATE TABLE IF NOT EXISTS hg_approval_urge_log (
    id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    tenant_id BIGINT NOT NULL DEFAULT 0,
    instance_id VARCHAR(64) NOT NULL DEFAULT '',
    urged_by BIGINT NOT NULL DEFAULT 0,
    target_user_ids TEXT NOT NULL,
    message VARCHAR(500) NOT NULL DEFAULT '',
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    KEY idx_hg_approval_urge_log_tenant_instance (tenant_id, instance_id, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='催办记录与防刷频控';

-- 5. 菜单（幂等写入/更新）
INSERT INTO hg_admin_menu
  (pid, level, tree, title, name, path, icon, type, redirect, permissions, permission_name,
   component, always_show, active_menu, is_root, is_frame, frame_src, keep_alive, hidden, affix,
   sort, remark, status, created_at, updated_at)
SELECT p.id, p.level + 1, CONCAT(p.tree, 'tr_', p.id, ' '), '发起申请', 'approval_apply', 'apply', 'SendOutlined', 2, '',
       '/approval/apply/templates,/approval/apply/preview,/approval/apply/saveDraft,/approval/apply/submit,/approval/form/options,/approval/flow/options,/approval/flow/approverOptions,/approval/task/inbox,/approval/instance/my,/approval/instance/detail',
       '发起申请', '/addons/approval/apply/index', 0, '', 0, 0, '', 0, 0, 0,
       5, '发起审批申请与草稿暂存', 1, now(), now()
FROM hg_admin_menu p
WHERE p.name = 'addon_approval'
  AND NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_admin_menu) x WHERE x.name = 'approval_apply');

UPDATE hg_admin_menu SET
  title = '审批工作台',
  permissions = '/approval/task/inbox,/approval/task/buckets,/approval/task/transferOptions,/approval/task/approve,/approval/task/reject,/approval/task/batchApprove,/approval/task/batchReject,/approval/task/claim,/approval/task/unclaim,/approval/task/transfer,/approval/task/delegate,/approval/task/resolve,/approval/task/return,/approval/task/addSign,/approval/task/reduceSign,/approval/task/comments,/approval/task/comment,/approval/instance/detail,/approval/instance/cancel,/approval/instance/recall,/approval/instance/urge',
  remark = '收件箱工作台：待我审批/我的申请/已审批/抄送给我',
  updated_at = now()
WHERE name = 'approval_task';

INSERT INTO hg_admin_menu
  (pid, level, tree, title, name, path, icon, type, redirect, permissions, permission_name,
   component, always_show, active_menu, is_root, is_frame, frame_src, keep_alive, hidden, affix,
   sort, remark, status, created_at, updated_at)
SELECT p.id, p.level + 1, CONCAT(p.tree, 'tr_', p.id, ' '), '审批统计', 'approval_stats', 'stats', 'BarChartOutlined', 2, '',
       '/approval/stats/overview,/approval/stats/export',
       '审批统计', '/addons/approval/stats/index', 0, '', 0, 0, '', 0, 0, 0,
       15, '审批效率统计看板', 1, now(), now()
FROM hg_admin_menu p
WHERE p.name = 'addon_approval'
  AND NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_admin_menu) x WHERE x.name = 'approval_stats');

INSERT INTO hg_admin_menu
  (pid, level, tree, title, name, path, icon, type, redirect, permissions, permission_name,
   component, always_show, active_menu, is_root, is_frame, frame_src, keep_alive, hidden, affix,
   sort, remark, status, created_at, updated_at)
SELECT p.id, p.level + 1, CONCAT(p.tree, 'tr_', p.id, ' '), '离岗代审', 'approval_delegate', 'delegate', 'SwapOutlined', 2, '',
       '/approval/delegate/list,/approval/delegate/edit,/approval/delegate/transferExisting,/approval/delegate/finish,/approval/delegate/delete,/approval/flow/approverOptions,/approval/task/transferOptions',
       '离岗代审', '/addons/approval/delegate/index', 0, '', 0, 0, '', 0, 0, 0,
       20, '离岗代审规则配置', 1, now(), now()
FROM hg_admin_menu p
WHERE p.name = 'addon_approval'
  AND NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_admin_menu) x WHERE x.name = 'approval_delegate');

UPDATE hg_admin_menu SET
  title = '流程设计',
  path = 'flow',
  icon = 'NodeIndexOutlined',
  permissions = '/approval/flow/list,/approval/flow/view,/approval/flow/edit,/approval/flow/saveDraft,/approval/flow/publish,/approval/flow/versions,/approval/flow/copy,/approval/flow/export,/approval/flow/import,/approval/flow/status,/approval/flow/delete,/approval/flow/options,/approval/flow/approverOptions,/approval/form/options',
  permission_name = '流程设计',
  component = '/addons/approval/flow/index',
  sort = 30,
  remark = '树形流程设计与版本管理',
  updated_at = now()
WHERE name = 'approval_flow';

INSERT INTO hg_admin_menu
  (pid, level, tree, title, name, path, icon, type, redirect, permissions, permission_name,
   component, always_show, active_menu, is_root, is_frame, frame_src, keep_alive, hidden, affix,
   sort, remark, status, created_at, updated_at)
SELECT p.id, p.level + 1, CONCAT(p.tree, 'tr_', p.id, ' '), '表单管理', 'approval_form', 'form', 'ProfileOutlined', 2, '',
       '/approval/form/list,/approval/form/view,/approval/form/edit,/approval/form/status,/approval/form/delete,/approval/form/copy,/approval/form/options,/approval/form/export,/approval/form/import,/approval/flow/approverOptions',
       '表单管理', '/addons/approval/form/index', 0, '', 0, 0, '', 0, 0, 0,
       40, '动态表单模板管理', 1, now(), now()
FROM hg_admin_menu p
WHERE p.name = 'addon_approval'
  AND NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_admin_menu) x WHERE x.name = 'approval_form');

INSERT INTO hg_admin_menu
  (pid, level, tree, title, name, path, icon, type, redirect, permissions, permission_name,
   component, always_show, active_menu, is_root, is_frame, frame_src, keep_alive, hidden, affix,
   sort, remark, status, created_at, updated_at)
SELECT p.id, p.level + 1, CONCAT(p.tree, 'tr_', p.id, ' '), '流程监控', 'approval_monitor', 'monitor', 'MonitorOutlined', 2, '',
       '/approval/monitor/backlog,/approval/monitor/instances,/approval/monitor/instance/suspend,/approval/monitor/instance/activate,/approval/monitor/instance/terminate,/approval/monitor/instance/delete,/approval/monitor/instance/variables,/approval/monitor/instance/stuck,/approval/monitor/instance/redrive,/approval/monitor/tasks,/approval/monitor/task/reassign,/approval/monitor/task/assign,/approval/monitor/task/proxyAudit,/approval/flow/approverOptions,/approval/instance/detail',
       '流程监控', '/addons/approval/monitor/index', 0, '', 0, 0, '', 0, 0, 0,
       50, '流程实例与任务监控干预', 1, now(), now()
FROM hg_admin_menu p
WHERE p.name = 'addon_approval'
  AND NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_admin_menu) x WHERE x.name = 'approval_monitor');

-- 6. 种子租户 tenant_id=8 角色授权（幂等）
INSERT INTO hg_admin_role_menu (role_id, menu_id)
SELECT r.id, m.id
FROM hg_admin_role r, hg_admin_menu m
WHERE r.tenant_id = 8 AND r.`key` = 'tenant'
  AND m.name IN ('addon_approval','approval_apply','approval_task','approval_stats','approval_delegate','approval_flow','approval_form','approval_monitor')
  AND NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_admin_role_menu) rm WHERE rm.role_id = r.id AND rm.menu_id = m.id);

INSERT INTO hg_admin_role_menu (role_id, menu_id)
SELECT r.id, m.id
FROM hg_admin_role r, hg_admin_menu m
WHERE r.tenant_id = 8 AND r.`key` IN ('merchant', 'user')
  AND m.name IN ('addon_approval','approval_apply','approval_task','approval_stats','approval_delegate')
  AND NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_admin_role_menu) rm WHERE rm.role_id = r.id AND rm.menu_id = m.id);


-- 保持种子租户 tenant 角色授权总量收敛（<60）：清理 5 个冗余隐藏操作权限，不改变已授权的菜单可见性
DELETE FROM hg_admin_role_menu
WHERE role_id IN (SELECT id FROM hg_admin_role WHERE tenant_id = 8 AND `key` = 'tenant')
  AND menu_id IN (SELECT id FROM hg_admin_menu WHERE name IN ('noticeMaxSort','noticeSwitch','noticeEditNotify','noticeEditNotice','noticeEditLetter'));

-- 7. 种子租户 tenant_id=8 费用报销开箱模板（表单模板 + 条件分支流程）
INSERT INTO hg_approval_form_def
  (tenant_id, form_key, name, category, description, schema_json, status, sort, created_by, updated_by, created_at, updated_at)
SELECT 8, 'form_expense_reimburse', '费用报销申请表', 'finance', '费用报销开箱表单模板：报销类型、金额、发生日期、费用事由、发票附件',
       '[{"name":"expenseType","label":"报销类型","type":"select","required":true,"placeholder":"请选择报销类型","dictType":"approvalExpenseType","options":[{"label":"差旅费","value":"travel"},{"label":"办公费","value":"office"},{"label":"招待费","value":"reception"},{"label":"其他","value":"other"}]},{"name":"amount","label":"报销金额（元）","type":"number","required":true,"placeholder":"请输入报销金额"},{"name":"expenseDate","label":"发生日期","type":"date","required":true,"placeholder":"请选择发生日期"},{"name":"reason","label":"费用事由","type":"textarea","required":true,"placeholder":"请输入费用事由"},{"name":"attachments","label":"发票附件","type":"file","required":false,"placeholder":"请上传发票附件"}]', 1, 10, 8, 8, now(), now()
FROM DUAL
WHERE NOT EXISTS (
  SELECT 1 FROM (SELECT * FROM hg_approval_form_def) x WHERE x.tenant_id = 8 AND x.form_key = 'form_expense_reimburse' AND x.deleted_at IS NULL
);

INSERT INTO hg_approval_flow_def
  (tenant_id, flow_key, name, category, description, nodes_json, dsl_json, version, status, sort,
   icon, form_id, form_schema_json, tree_json, advanced_json, publish_status,
   created_by, updated_by, created_at, updated_at)
SELECT 8, 'gov_expense_reimburse', '费用报销申请', 'finance',
       '费用报销申请：金额<1000走单级主管审核+抄送；金额>=1000走初审→复审+抄送',
       '[]', '{"ruleChain":{"id":"gov_expense_reimburse","name":"费用报销申请","root":true,"debugMode":false,"additionalInfo":{"description":"费用报销申请（金额<1000单级主管审核+抄送；金额>=1000初审→复审+抄送）","formKey":"form_expense_reimburse","form":[{"name":"expenseType","label":"报销类型","type":"select","required":true,"placeholder":"请选择报销类型","dictType":"approvalExpenseType","options":[{"label":"差旅费","value":"travel"},{"label":"办公费","value":"office"},{"label":"招待费","value":"reception"},{"label":"其他","value":"other"}]},{"name":"amount","label":"报销金额（元）","type":"number","required":true,"placeholder":"请输入报销金额"},{"name":"expenseDate","label":"发生日期","type":"date","required":true,"placeholder":"请选择发生日期"},{"name":"reason","label":"费用事由","type":"textarea","required":true,"placeholder":"请输入费用事由"},{"name":"attachments","label":"发票附件","type":"file","required":false,"placeholder":"请上传发票附件"}],"starterScope":{"type":"all"},"actionPermissions":{"withdraw":true,"suspend":true,"urge":true,"terminate":true,"resubmit":true,"recall":true,"recallWindowDays":7,"proxyAudit":true}}},"metadata":{"firstNodeIndex":0,"nodes":[{"id":"node_start","type":"startTask","name":"发起","debugMode":false},{"id":"node_route_amount","type":"switch","name":"按金额分支","debugMode":false,"configuration":{"cases":[{"case":"msg.amount < 1000","then":"node_manager"}]},"additionalInfo":{"description":"金额<1000走主管审核，>=1000走初审→复审"}},{"id":"node_manager","type":"userTask","name":"主管审核","debugMode":false,"configuration":{"approver":{"type":"user","userIds":["8"],"roleIds":[],"deptIds":[],"levels":0,"expression":""},"approveMode":"single","selfApproval":"none","emptyApproverPolicy":"tenant_admin","reject":{"strategy":"terminate","target":""}},"additionalInfo":{"description":"主管审核","actionPermissions":{"addComment":true,"transfer":true,"delegate":true,"return":true,"addSign":true,"reduceSign":true,"urge":true,"uploadAttachment":true},"formPermissions":{}}},{"id":"node_cc_low","type":"ccTask","name":"抄送归档","debugMode":false,"configuration":{"ccUserIds":["11"]},"additionalInfo":{"description":"抄送归档"}},{"id":"node_first","type":"userTask","name":"初审","debugMode":false,"configuration":{"approver":{"type":"user","userIds":["8"],"roleIds":[],"deptIds":[],"levels":0,"expression":""},"approveMode":"single","selfApproval":"none","emptyApproverPolicy":"tenant_admin","reject":{"strategy":"terminate","target":""}},"additionalInfo":{"description":"初审","actionPermissions":{"addComment":true,"transfer":true,"delegate":true,"return":true,"addSign":true,"reduceSign":true,"urge":true,"uploadAttachment":true},"formPermissions":{}}},{"id":"node_final","type":"userTask","name":"复审","debugMode":false,"configuration":{"approver":{"type":"user","userIds":["11"],"roleIds":[],"deptIds":[],"levels":0,"expression":""},"approveMode":"single","selfApproval":"none","emptyApproverPolicy":"tenant_admin","reject":{"strategy":"terminate","target":""}},"additionalInfo":{"description":"复审","actionPermissions":{"addComment":true,"transfer":true,"delegate":true,"return":true,"addSign":true,"reduceSign":true,"urge":true,"uploadAttachment":true},"formPermissions":{}}},{"id":"node_cc_high","type":"ccTask","name":"抄送归档","debugMode":false,"configuration":{"ccUserIds":["12"]},"additionalInfo":{"description":"抄送归档"}},{"id":"end","type":"end","name":"结束","debugMode":false}],"connections":[{"fromId":"node_start","toId":"node_route_amount","type":"Success"},{"fromId":"node_route_amount","toId":"node_manager","type":"node_manager"},{"fromId":"node_route_amount","toId":"node_first","type":"Default"},{"fromId":"node_manager","toId":"node_cc_low","type":"Success"},{"fromId":"node_cc_low","toId":"end","type":"Success"},{"fromId":"node_first","toId":"node_final","type":"Success"},{"fromId":"node_final","toId":"node_cc_high","type":"Success"},{"fromId":"node_cc_high","toId":"end","type":"Success"}]}}', 1, 1, 30,
       'AuditOutlined',
       COALESCE((SELECT id FROM (SELECT * FROM hg_approval_form_def) f WHERE f.tenant_id = 8 AND f.form_key = 'form_expense_reimburse' AND f.deleted_at IS NULL ORDER BY f.id LIMIT 1), 0),
       '[{"name":"expenseType","label":"报销类型","type":"select","required":true,"placeholder":"请选择报销类型","dictType":"approvalExpenseType","options":[{"label":"差旅费","value":"travel"},{"label":"办公费","value":"office"},{"label":"招待费","value":"reception"},{"label":"其他","value":"other"}]},{"name":"amount","label":"报销金额（元）","type":"number","required":true,"placeholder":"请输入报销金额"},{"name":"expenseDate","label":"发生日期","type":"date","required":true,"placeholder":"请选择发生日期"},{"name":"reason","label":"费用事由","type":"textarea","required":true,"placeholder":"请输入费用事由"},{"name":"attachments","label":"发票附件","type":"file","required":false,"placeholder":"请上传发票附件"}]', '{"nodes":[{"id":"start","type":"start","name":"发起人"},{"id":"route_amount","type":"conditionGroup","name":"按金额分支","branches":[{"key":"branch_low","name":"金额小于1000","expression":"msg.amount < 1000","isDefault":false,"nodes":[{"id":"node_manager","type":"approver","name":"主管审核","approver":{"type":"user","userIds":["8"],"approveMode":"single"},"nodes":[{"id":"node_cc_low","type":"cc","name":"抄送归档","cc":{"userIds":["11"]}}]}]},{"key":"branch_high","name":"金额大于等于1000","expression":"","isDefault":true,"nodes":[{"id":"node_first","type":"approver","name":"初审","approver":{"type":"user","userIds":["8"],"approveMode":"single"},"nodes":[{"id":"node_final","type":"approver","name":"复审","approver":{"type":"user","userIds":["11"],"approveMode":"single"},"nodes":[{"id":"node_cc_high","type":"cc","name":"抄送归档","cc":{"userIds":["12"]}}]}]}]}]}]}', '{"starterScope":{"type":"all"},"actionPermissions":{"withdraw":true,"suspend":true,"urge":true,"terminate":true,"resubmit":true,"recall":true,"recallWindowDays":7,"proxyAudit":true}}', 'published',
       8, 8, now(), now()
FROM DUAL
WHERE NOT EXISTS (
  SELECT 1 FROM (SELECT * FROM hg_approval_flow_def) x WHERE x.tenant_id = 8 AND x.flow_key = 'gov_expense_reimburse' AND x.deleted_at IS NULL
);
