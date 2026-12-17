-- FireGo 审批中心流程分类树增量迁移（MySQL，幂等）
-- 内容：租户流程分类表 + 种子分类 + 流程设计菜单分类权限
-- 事务由外层迁移器管理，本文件不得再自行 COMMIT。

-- 1. 租户流程分类树
CREATE TABLE IF NOT EXISTS hg_approval_category (
    id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    tenant_id BIGINT NOT NULL DEFAULT 0,
    pid BIGINT NOT NULL DEFAULT 0,
    name VARCHAR(100) NOT NULL DEFAULT '',
    code VARCHAR(100) NOT NULL DEFAULT '',
    sort INT NOT NULL DEFAULT 0,
    created_by BIGINT NOT NULL DEFAULT 0,
    updated_by BIGINT NOT NULL DEFAULT 0,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    deleted_at DATETIME(3) NULL DEFAULT NULL,
    active_key TINYINT GENERATED ALWAYS AS (IF(deleted_at IS NULL, 1, NULL)) STORED,
    UNIQUE KEY uk_hg_approval_category_tenant_code (tenant_id, code, active_key),
    KEY idx_hg_approval_category_tenant_pid (tenant_id, pid, sort)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='租户审批流程分类';

-- 2. 种子租户 tenant_id=8 默认分类
INSERT INTO hg_approval_category (tenant_id, pid, name, code, sort, created_by, updated_by, created_at, updated_at)
SELECT 8, 0, '政务审批', 'gov', 10, 8, 8, now(), now() FROM DUAL
WHERE NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_approval_category) x WHERE x.tenant_id = 8 AND x.code = 'gov' AND x.deleted_at IS NULL);

INSERT INTO hg_approval_category (tenant_id, pid, name, code, sort, created_by, updated_by, created_at, updated_at)
SELECT 8, 0, '行政审批', 'admin', 20, 8, 8, now(), now() FROM DUAL
WHERE NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_approval_category) x WHERE x.tenant_id = 8 AND x.code = 'admin' AND x.deleted_at IS NULL);

INSERT INTO hg_approval_category (tenant_id, pid, name, code, sort, created_by, updated_by, created_at, updated_at)
SELECT 8, 0, '人事审批', 'hr', 30, 8, 8, now(), now() FROM DUAL
WHERE NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_approval_category) x WHERE x.tenant_id = 8 AND x.code = 'hr' AND x.deleted_at IS NULL);

INSERT INTO hg_approval_category (tenant_id, pid, name, code, sort, created_by, updated_by, created_at, updated_at)
SELECT 8, 0, '财务审批', 'finance', 40, 8, 8, now(), now() FROM DUAL
WHERE NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_approval_category) x WHERE x.tenant_id = 8 AND x.code = 'finance' AND x.deleted_at IS NULL);

INSERT INTO hg_approval_category (tenant_id, pid, name, code, sort, created_by, updated_by, created_at, updated_at)
SELECT 8, 0, '其他', 'other', 50, 8, 8, now(), now() FROM DUAL
WHERE NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_approval_category) x WHERE x.tenant_id = 8 AND x.code = 'other' AND x.deleted_at IS NULL);

-- 3. 流程设计菜单补充分类树权限
UPDATE hg_admin_menu SET
  permissions = '/approval/flow/list,/approval/flow/view,/approval/flow/edit,/approval/flow/saveDraft,/approval/flow/publish,/approval/flow/versions,/approval/flow/copy,/approval/flow/export,/approval/flow/import,/approval/flow/status,/approval/flow/delete,/approval/flow/options,/approval/flow/approverOptions,/approval/form/options,/approval/flow/categoryList,/approval/flow/categoryEdit,/approval/flow/categoryDelete',
  updated_at = now()
WHERE name = 'approval_flow';
