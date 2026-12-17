-- FireGo 审批中心 2.2 防误删审计守卫增量迁移（MySQL，幂等）
-- 内容：
--   1. 新建 hg_approval_instance_delete_log（在途流程删除留痕审计表，带 tenant_id 强隔离）
--   2. 幂等向 approval_monitor.permissions 追加 /approval/monitor/deleteLogs（总长 <= 512，不触碰 approval_task / approval_flow）
-- 事务由外层迁移器管理，本文件不得再自行 COMMIT。

-- 1. 在途流程删除留痕审计表
CREATE TABLE IF NOT EXISTS hg_approval_instance_delete_log (
    id              BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    tenant_id       BIGINT NOT NULL DEFAULT 0,
    instance_id     VARCHAR(64) NOT NULL DEFAULT '',
    flow_key        VARCHAR(100) NOT NULL DEFAULT '',
    flow_name       VARCHAR(200) NOT NULL DEFAULT '',
    biz_type        VARCHAR(100) NOT NULL DEFAULT '',
    biz_id          BIGINT NOT NULL DEFAULT 0,
    biz_title       VARCHAR(300) NOT NULL DEFAULT '',
    submitter_id    BIGINT NOT NULL DEFAULT 0,
    submitter_name  VARCHAR(100) NOT NULL DEFAULT '',
    status_before   VARCHAR(32) NOT NULL DEFAULT '',
    current_node    VARCHAR(200) NOT NULL DEFAULT '',
    reason          VARCHAR(500) NOT NULL DEFAULT '',
    operator_id     BIGINT NOT NULL DEFAULT 0,
    operator_name   VARCHAR(64) NOT NULL DEFAULT '',
    snapshot_json   TEXT NOT NULL,
    deleted_at      DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    KEY idx_hg_approval_del_log_tenant_flow (tenant_id, flow_key, deleted_at),
    KEY idx_hg_approval_del_log_tenant_inst (tenant_id, instance_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='审批在途流程删除留痕审计表';

-- 2. 菜单权限增量（总长 506 <= 512；严禁修改 approval_task 与 approval_flow）
UPDATE hg_admin_menu SET
  permissions = CASE
    WHEN permissions IS NULL OR TRIM(permissions) = '' THEN '/approval/monitor/deleteLogs'
    WHEN LOCATE('/approval/monitor/deleteLogs', permissions) = 0 THEN CONCAT(permissions, ',/approval/monitor/deleteLogs')
    ELSE permissions
  END,
  updated_at = now()
WHERE name = 'approval_monitor';
