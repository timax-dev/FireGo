-- FireGo 审批中心分类外部业务标记增量迁移（MySQL，幂等）
-- 内容：
--   1. hg_approval_category 幂等新增 is_external（1=外部业务分类，该分类及其子分类下流程不出现在发起申请页）
--   2. 为种子租户 tenant_id=8 预置一级外部业务分类「外部业务」(external_biz, is_external=1)
--   3. 将预置 CMS 业务流（gov_single_publish / gov_two_level_publish）归口至外部业务分类并补齐 bizType=cms_article
-- 事务由外层迁移器管理，本文件不得再自行 COMMIT。

-- 1. 分类表幂等新增外部业务标记列
SET @db_name = DATABASE();
SET @tbl_name = 'hg_approval_category';
SET @sql = (SELECT IF(COUNT(*) = 0, 'ALTER TABLE hg_approval_category ADD COLUMN is_external TINYINT NOT NULL DEFAULT 0 COMMENT ''是否外部业务分类（1是 0否，不在发起申请页展示）'' AFTER sort', 'SELECT 1') FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = @db_name AND TABLE_NAME = @tbl_name AND COLUMN_NAME = 'is_external');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

-- 2. 为种子租户 tenant_id=8 预置一级「外部业务」分类（幂等）
INSERT INTO hg_approval_category (tenant_id, pid, name, code, sort, is_external, created_by, updated_by, created_at, updated_at)
SELECT 8, 0, '外部业务', 'external_biz', 60, 1, 8, 8, now(), now() FROM DUAL
WHERE NOT EXISTS (
    SELECT 1 FROM (SELECT * FROM hg_approval_category) x WHERE x.tenant_id = 8 AND x.code = 'external_biz' AND x.deleted_at IS NULL
);

UPDATE hg_approval_category
SET is_external = 1, updated_at = now()
WHERE tenant_id = 8 AND code = 'external_biz' AND deleted_at IS NULL AND is_external <> 1;

-- 3. 归口历史预置的 CMS 发布流程至外部业务分类，并补齐 bizType=cms_article
UPDATE hg_approval_flow_def
SET category = 'external_biz',
    advanced_json = CASE
        WHEN advanced_json IS NULL OR TRIM(advanced_json) IN ('', '{}') THEN '{"bizType":"cms_article"}'
        WHEN LOCATE('"bizType"', advanced_json) > 0 THEN advanced_json
        ELSE JSON_SET(advanced_json, '$.bizType', 'cms_article')
    END,
    updated_at = now()
WHERE tenant_id = 8
  AND flow_key IN ('gov_single_publish', 'gov_two_level_publish')
  AND deleted_at IS NULL
  AND (category = 'gov' OR LOCATE('"bizType"', COALESCE(advanced_json, '')) = 0);
