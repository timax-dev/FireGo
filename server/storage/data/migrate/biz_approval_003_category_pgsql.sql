-- FireGo 审批中心流程分类树增量迁移（PostgreSQL，幂等）
-- 内容：租户流程分类表 + 种子分类 + 流程设计菜单分类权限
-- 事务由外层迁移器管理，本文件不得再自行 COMMIT。

CREATE SCHEMA IF NOT EXISTS biz;
DO $$
BEGIN
  BEGIN
    EXECUTE format('ALTER DATABASE %I SET search_path TO public, biz', current_database());
  EXCEPTION WHEN insufficient_privilege THEN
    NULL;
  END;
END $$;
SET search_path TO biz, public;

-- 1. 租户流程分类树（左侧分类树 CRUD 数据源）
CREATE TABLE IF NOT EXISTS hg_approval_category (
    id          BIGSERIAL PRIMARY KEY,
    tenant_id   BIGINT NOT NULL DEFAULT 0,
    pid         BIGINT NOT NULL DEFAULT 0,
    name        VARCHAR(100) NOT NULL DEFAULT '',
    code        VARCHAR(100) NOT NULL DEFAULT '',
    sort        INTEGER NOT NULL DEFAULT 0,
    created_by  BIGINT NOT NULL DEFAULT 0,
    updated_by  BIGINT NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at  TIMESTAMPTZ
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_hg_approval_category_tenant_code
    ON hg_approval_category (tenant_id, code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_hg_approval_category_tenant_pid
    ON hg_approval_category (tenant_id, pid, sort);

-- 2. 种子租户 tenant_id=8 默认分类（与历史字典编码保持兼容：gov/admin/hr/finance/other）
INSERT INTO hg_approval_category (tenant_id, pid, name, code, sort, created_by, updated_by, created_at, updated_at)
SELECT 8, 0, '政务审批', 'gov', 10, 8, 8, now(), now()
WHERE NOT EXISTS (SELECT 1 FROM hg_approval_category WHERE tenant_id = 8 AND code = 'gov' AND deleted_at IS NULL);

INSERT INTO hg_approval_category (tenant_id, pid, name, code, sort, created_by, updated_by, created_at, updated_at)
SELECT 8, 0, '行政审批', 'admin', 20, 8, 8, now(), now()
WHERE NOT EXISTS (SELECT 1 FROM hg_approval_category WHERE tenant_id = 8 AND code = 'admin' AND deleted_at IS NULL);

INSERT INTO hg_approval_category (tenant_id, pid, name, code, sort, created_by, updated_by, created_at, updated_at)
SELECT 8, 0, '人事审批', 'hr', 30, 8, 8, now(), now()
WHERE NOT EXISTS (SELECT 1 FROM hg_approval_category WHERE tenant_id = 8 AND code = 'hr' AND deleted_at IS NULL);

INSERT INTO hg_approval_category (tenant_id, pid, name, code, sort, created_by, updated_by, created_at, updated_at)
SELECT 8, 0, '财务审批', 'finance', 40, 8, 8, now(), now()
WHERE NOT EXISTS (SELECT 1 FROM hg_approval_category WHERE tenant_id = 8 AND code = 'finance' AND deleted_at IS NULL);

INSERT INTO hg_approval_category (tenant_id, pid, name, code, sort, created_by, updated_by, created_at, updated_at)
SELECT 8, 0, '其他', 'other', 50, 8, 8, now(), now()
WHERE NOT EXISTS (SELECT 1 FROM hg_approval_category WHERE tenant_id = 8 AND code = 'other' AND deleted_at IS NULL);

-- 3. 流程设计菜单补充分类树权限（权限串保持 <=512）
UPDATE hg_admin_menu SET
  permissions = '/approval/flow/list,/approval/flow/view,/approval/flow/edit,/approval/flow/saveDraft,/approval/flow/publish,/approval/flow/versions,/approval/flow/copy,/approval/flow/export,/approval/flow/import,/approval/flow/status,/approval/flow/delete,/approval/flow/options,/approval/flow/approverOptions,/approval/form/options,/approval/flow/categoryList,/approval/flow/categoryEdit,/approval/flow/categoryDelete',
  updated_at = now()
WHERE name = 'approval_flow';

-- 恢复默认 search_path（public 优先，后续迁移/记录写入 public 基准表）
SET search_path TO public, biz;
