-- FireGo 审批中心 2.1 加固迁移（MySQL，幂等）
-- 内容：审批意见附件、表单历史快照、超时处理日志表 + 菜单权限增量 + 超时巡检定时任务种子
-- 事务由外层迁移器管理，本文件不得再自行 COMMIT。

-- 1. 审批意见附件表（不修改引擎内部表 wf_task_comment）
CREATE TABLE IF NOT EXISTS hg_approval_task_attachment (
    id             BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    tenant_id      BIGINT NOT NULL DEFAULT 0,
    instance_id    VARCHAR(64) NOT NULL DEFAULT '',
    task_id        VARCHAR(64) NOT NULL DEFAULT '',
    node_id        VARCHAR(64) NOT NULL DEFAULT '',
    node_name      VARCHAR(128) NOT NULL DEFAULT '',
    action         VARCHAR(32) NOT NULL DEFAULT '',
    uploader_id    BIGINT NOT NULL DEFAULT 0,
    uploader_name  VARCHAR(64) NOT NULL DEFAULT '',
    file_name      VARCHAR(255) NOT NULL DEFAULT '',
    file_url       VARCHAR(512) NOT NULL DEFAULT '',
    file_size      BIGINT NOT NULL DEFAULT 0,
    mime_type      VARCHAR(128) NOT NULL DEFAULT '',
    created_at     DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    KEY idx_hg_approval_task_att_inst (tenant_id, instance_id, created_at),
    KEY idx_hg_approval_task_att_task (tenant_id, task_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='审批意见附件';

-- 2. 单据表单历史快照与字段修改 Diff
CREATE TABLE IF NOT EXISTS hg_approval_form_snapshot (
    id                BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    tenant_id         BIGINT NOT NULL DEFAULT 0,
    instance_id       VARCHAR(64) NOT NULL DEFAULT '',
    version_no        INT NOT NULL DEFAULT 1,
    submit_type       VARCHAR(32) NOT NULL DEFAULT 'initial',
    submitter_id      BIGINT NOT NULL DEFAULT 0,
    submitter_name    VARCHAR(64) NOT NULL DEFAULT '',
    form_schema_json  TEXT NOT NULL,
    form_data_json    TEXT NOT NULL,
    diff_json         TEXT NOT NULL,
    comment           VARCHAR(500) NOT NULL DEFAULT '',
    created_at        DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    UNIQUE KEY uk_hg_approval_form_snap_ver (tenant_id, instance_id, version_no)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='审批单表单历史快照';

-- 3. 任务超时处理幂等与防刷记录表
CREATE TABLE IF NOT EXISTS hg_approval_timeout_log (
    id           BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    tenant_id    BIGINT NOT NULL DEFAULT 0,
    instance_id  VARCHAR(64) NOT NULL DEFAULT '',
    task_id      VARCHAR(64) NOT NULL DEFAULT '',
    node_id      VARCHAR(64) NOT NULL DEFAULT '',
    action       VARCHAR(32) NOT NULL DEFAULT '',
    status       VARCHAR(20) NOT NULL DEFAULT 'success',
    detail       VARCHAR(500) NOT NULL DEFAULT '',
    triggered_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    KEY idx_hg_approval_timeout_task_act (tenant_id, task_id, action, triggered_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='审批任务超时处理日志';

-- 4. 菜单权限增量（严格保持每条权限串 <=512；严禁修改 approval_task.permissions）
UPDATE hg_admin_menu SET
  permissions = CASE
    WHEN permissions IS NULL OR TRIM(permissions) = '' THEN '/approval/apply/resubmit'
    WHEN LOCATE('/approval/apply/resubmit', permissions) = 0 THEN CONCAT(permissions, ',/approval/apply/resubmit')
    ELSE permissions
  END,
  updated_at = now()
WHERE name = 'approval_apply';

UPDATE hg_admin_menu SET
  permissions = CASE
    WHEN permissions IS NULL OR TRIM(permissions) = '' THEN '/approval/form/dataSourceQuery'
    WHEN LOCATE('/approval/form/dataSourceQuery', permissions) = 0 THEN CONCAT(permissions, ',/approval/form/dataSourceQuery')
    ELSE permissions
  END,
  updated_at = now()
WHERE name IN ('approval_apply', 'approval_form', 'approval_flow');

UPDATE hg_admin_menu SET
  permissions = CASE
    WHEN permissions IS NULL OR TRIM(permissions) = '' THEN '/approval/form/dataSources'
    WHEN LOCATE('/approval/form/dataSources', permissions) = 0 THEN CONCAT(permissions, ',/approval/form/dataSources')
    ELSE permissions
  END,
  updated_at = now()
WHERE name IN ('approval_form', 'approval_flow');

-- 5. 超时巡检定时任务种子（每分钟；由宿主 cron 进程加载）
-- 说明：种子数据中 hg_sys_cron 显式写入 id 后序列可能落后，这里显式取 MAX(id)+1 避免主键冲突。
INSERT INTO hg_sys_cron (id, group_id, title, name, params, pattern, policy, `count`, sort, remark, status, created_at, updated_at)
SELECT COALESCE((SELECT MAX(id) FROM (SELECT * FROM hg_sys_cron) mx), 0) + 1, 1, '审批任务超时巡检', 'approval_overdue_sweep', '', '0 */1 * * * *', 1, 0, 130,
       '每分钟扫描已逾期审批任务并执行超时提醒/自动通过/自动驳回', 1, NOW(), NOW()
FROM DUAL
WHERE NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_sys_cron) x WHERE x.name = 'approval_overdue_sweep');
