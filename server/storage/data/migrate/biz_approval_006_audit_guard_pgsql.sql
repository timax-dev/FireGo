-- FireGo 审批中心 2.2 防误删审计守卫增量迁移（PostgreSQL，幂等）
-- 内容：
--   1. 新建 hg_approval_instance_delete_log（在途流程删除留痕审计表，带 tenant_id 强隔离）
--   2. 幂等向 approval_monitor.permissions 追加 /approval/monitor/deleteLogs（总长 <= 512，不触碰 approval_task / approval_flow）
-- 事务由外层迁移器管理，本文件不得再自行 COMMIT。

CREATE SCHEMA IF NOT EXISTS biz;
DO $$
BEGIN
    EXECUTE 'ALTER DATABASE ' || quote_ident(current_database()) || ' SET search_path TO public, biz';
END $$;
SET search_path TO biz, public;

-- 1. 在途流程删除留痕审计表
CREATE TABLE IF NOT EXISTS hg_approval_instance_delete_log (
    id              BIGSERIAL PRIMARY KEY,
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
    snapshot_json   TEXT NOT NULL DEFAULT '{}',
    deleted_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

COMMENT ON TABLE  hg_approval_instance_delete_log IS '审批在途流程删除留痕审计表';
COMMENT ON COLUMN hg_approval_instance_delete_log.tenant_id      IS '租户ID';
COMMENT ON COLUMN hg_approval_instance_delete_log.instance_id    IS '被删除流程实例ID';
COMMENT ON COLUMN hg_approval_instance_delete_log.flow_key       IS '流程标识';
COMMENT ON COLUMN hg_approval_instance_delete_log.flow_name      IS '流程名称';
COMMENT ON COLUMN hg_approval_instance_delete_log.biz_type       IS '业务类型';
COMMENT ON COLUMN hg_approval_instance_delete_log.biz_id         IS '业务ID';
COMMENT ON COLUMN hg_approval_instance_delete_log.biz_title      IS '单据标题';
COMMENT ON COLUMN hg_approval_instance_delete_log.submitter_id   IS '发起人ID';
COMMENT ON COLUMN hg_approval_instance_delete_log.submitter_name IS '发起人姓名';
COMMENT ON COLUMN hg_approval_instance_delete_log.status_before  IS '删除前状态：active/suspended/draft';
COMMENT ON COLUMN hg_approval_instance_delete_log.current_node   IS '删除前所在节点';
COMMENT ON COLUMN hg_approval_instance_delete_log.reason         IS '删除原因（必填）';
COMMENT ON COLUMN hg_approval_instance_delete_log.operator_id    IS '操作人ID';
COMMENT ON COLUMN hg_approval_instance_delete_log.operator_name  IS '操作人姓名';
COMMENT ON COLUMN hg_approval_instance_delete_log.snapshot_json  IS '删除前单据台账与变量快照JSON';
COMMENT ON COLUMN hg_approval_instance_delete_log.deleted_at     IS '删除时间';

CREATE INDEX IF NOT EXISTS idx_hg_approval_del_log_tenant_flow
    ON hg_approval_instance_delete_log (tenant_id, flow_key, deleted_at);
CREATE INDEX IF NOT EXISTS idx_hg_approval_del_log_tenant_inst
    ON hg_approval_instance_delete_log (tenant_id, instance_id);

-- 2. 菜单权限增量（总长 506 <= 512；严禁修改 approval_task 与 approval_flow）
UPDATE hg_admin_menu SET
  permissions = CASE
    WHEN permissions IS NULL OR btrim(permissions) = '' THEN '/approval/monitor/deleteLogs'
    WHEN POSITION('/approval/monitor/deleteLogs' IN permissions) = 0 THEN permissions || ',/approval/monitor/deleteLogs'
    ELSE permissions
  END,
  updated_at = now()
WHERE name = 'approval_monitor';

SET search_path TO public, biz;
