-- =============================================================
-- 多租户升级 P2 迁移脚本（PostgreSQL）
-- 配套：docs/多租户升级/实施清单.md §1.3 附录B（P2 必改表）
-- 特性：可重复执行（ADD COLUMN IF NOT EXISTS / CREATE INDEX IF NOT EXISTS / WHERE tenant_id=0 守卫）
-- 顺序：加列 -> 回填 -> 复合索引
--
-- 范围说明：
--   本脚本只负责“表具备租户归属能力”（加列 + 索引 + 存量回填）。
--   写入路径自动填充 tenant_id 属 P3（日志表写入 tenant_id），
--   在此之前由系统上下文（无身份）写入的记录 tenant_id 保持 0，即平台归属。
--
-- 回填口径：
--   1) 含 member_id 的表：按 hg_admin_member.tenant_id 回填（P1 已回填成员归属）。
--   2) 短信/邮件日志无成员锚点，按 mobile/email 反查成员；
--      仅当该号码/邮箱唯一对应一个租户时才回填，存在跨租户歧义则保持 0（平台），
--      避免把验证码记录错误划归某一租户。
--   3) 成员本身属平台（tenant_id=0）或成员不存在的记录，保持 0。
-- =============================================================

-- 1. 加列（统一 bigint NOT NULL DEFAULT 0，与 P1 的 member/dept 一致）
ALTER TABLE hg_admin_order       ADD COLUMN IF NOT EXISTS tenant_id bigint NOT NULL DEFAULT 0;
ALTER TABLE hg_admin_cash        ADD COLUMN IF NOT EXISTS tenant_id bigint NOT NULL DEFAULT 0;
ALTER TABLE hg_admin_credits_log ADD COLUMN IF NOT EXISTS tenant_id bigint NOT NULL DEFAULT 0;
ALTER TABLE hg_pay_log           ADD COLUMN IF NOT EXISTS tenant_id bigint NOT NULL DEFAULT 0;
ALTER TABLE hg_pay_refund        ADD COLUMN IF NOT EXISTS tenant_id bigint NOT NULL DEFAULT 0;
ALTER TABLE hg_sys_attachment    ADD COLUMN IF NOT EXISTS tenant_id bigint NOT NULL DEFAULT 0;
ALTER TABLE hg_sys_log           ADD COLUMN IF NOT EXISTS tenant_id bigint NOT NULL DEFAULT 0;
ALTER TABLE hg_sys_login_log     ADD COLUMN IF NOT EXISTS tenant_id bigint NOT NULL DEFAULT 0;
ALTER TABLE hg_sys_sms_log       ADD COLUMN IF NOT EXISTS tenant_id bigint NOT NULL DEFAULT 0;
ALTER TABLE hg_sys_ems_log       ADD COLUMN IF NOT EXISTS tenant_id bigint NOT NULL DEFAULT 0;

COMMENT ON COLUMN hg_admin_order.tenant_id       IS '租户ID，0为平台';
COMMENT ON COLUMN hg_admin_cash.tenant_id        IS '租户ID，0为平台';
COMMENT ON COLUMN hg_admin_credits_log.tenant_id IS '租户ID，0为平台';
COMMENT ON COLUMN hg_pay_log.tenant_id           IS '租户ID，0为平台';
COMMENT ON COLUMN hg_pay_refund.tenant_id        IS '租户ID，0为平台';
COMMENT ON COLUMN hg_sys_attachment.tenant_id    IS '租户ID，0为平台';
COMMENT ON COLUMN hg_sys_log.tenant_id           IS '租户ID，0为平台';
COMMENT ON COLUMN hg_sys_login_log.tenant_id     IS '租户ID，0为平台';
COMMENT ON COLUMN hg_sys_sms_log.tenant_id       IS '租户ID，0为平台';
COMMENT ON COLUMN hg_sys_ems_log.tenant_id       IS '租户ID，0为平台';

-- 2. 回填：含 member_id 的表按成员归属
UPDATE hg_admin_order t SET tenant_id = m.tenant_id
FROM hg_admin_member m WHERE t.member_id = m.id AND t.tenant_id = 0 AND m.tenant_id > 0;

UPDATE hg_admin_cash t SET tenant_id = m.tenant_id
FROM hg_admin_member m WHERE t.member_id = m.id AND t.tenant_id = 0 AND m.tenant_id > 0;

UPDATE hg_admin_credits_log t SET tenant_id = m.tenant_id
FROM hg_admin_member m WHERE t.member_id = m.id AND t.tenant_id = 0 AND m.tenant_id > 0;

UPDATE hg_pay_log t SET tenant_id = m.tenant_id
FROM hg_admin_member m WHERE t.member_id = m.id AND t.tenant_id = 0 AND m.tenant_id > 0;

UPDATE hg_pay_refund t SET tenant_id = m.tenant_id
FROM hg_admin_member m WHERE t.member_id = m.id AND t.tenant_id = 0 AND m.tenant_id > 0;

UPDATE hg_sys_attachment t SET tenant_id = m.tenant_id
FROM hg_admin_member m WHERE t.member_id = m.id AND t.tenant_id = 0 AND m.tenant_id > 0;

UPDATE hg_sys_log t SET tenant_id = m.tenant_id
FROM hg_admin_member m WHERE t.member_id = m.id AND t.tenant_id = 0 AND m.tenant_id > 0;

UPDATE hg_sys_login_log t SET tenant_id = m.tenant_id
FROM hg_admin_member m WHERE t.member_id = m.id AND t.tenant_id = 0 AND m.tenant_id > 0;

-- 3. 回填：短信/邮件日志按 mobile/email 反查，跨租户歧义时保持平台归属
UPDATE hg_sys_sms_log s SET tenant_id = x.tenant_id
FROM (
  SELECT mobile, MIN(tenant_id) AS tenant_id
  FROM hg_admin_member
  WHERE tenant_id > 0 AND mobile IS NOT NULL AND mobile <> ''
  GROUP BY mobile
  HAVING COUNT(DISTINCT tenant_id) = 1
) x
WHERE s.tenant_id = 0 AND s.mobile = x.mobile;

UPDATE hg_sys_ems_log e SET tenant_id = x.tenant_id
FROM (
  SELECT email, MIN(tenant_id) AS tenant_id
  FROM hg_admin_member
  WHERE tenant_id > 0 AND email IS NOT NULL AND email <> ''
  GROUP BY email
  HAVING COUNT(DISTINCT tenant_id) = 1
) x
WHERE e.tenant_id = 0 AND e.email = x.email;

-- 4. 复合索引（tenant_id 前导，覆盖各表主要查询路径）
CREATE INDEX IF NOT EXISTS idx_admin_order_tenant_member       ON hg_admin_order       (tenant_id, member_id);
CREATE INDEX IF NOT EXISTS idx_admin_order_tenant_sn           ON hg_admin_order       (tenant_id, order_sn);
CREATE INDEX IF NOT EXISTS idx_admin_cash_tenant_member        ON hg_admin_cash        (tenant_id, member_id);
CREATE INDEX IF NOT EXISTS idx_admin_cash_tenant_status        ON hg_admin_cash        (tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_admin_credits_tenant_member     ON hg_admin_credits_log (tenant_id, member_id);
CREATE INDEX IF NOT EXISTS idx_admin_credits_tenant_group      ON hg_admin_credits_log (tenant_id, credit_group);
CREATE INDEX IF NOT EXISTS idx_pay_log_tenant_member           ON hg_pay_log           (tenant_id, member_id);
CREATE INDEX IF NOT EXISTS idx_pay_log_tenant_sn               ON hg_pay_log           (tenant_id, order_sn);
CREATE INDEX IF NOT EXISTS idx_pay_refund_tenant_member        ON hg_pay_refund        (tenant_id, member_id);
CREATE INDEX IF NOT EXISTS idx_pay_refund_tenant_sn            ON hg_pay_refund        (tenant_id, order_sn);
CREATE INDEX IF NOT EXISTS idx_sys_attachment_tenant_member    ON hg_sys_attachment    (tenant_id, member_id);
CREATE INDEX IF NOT EXISTS idx_sys_attachment_tenant_cate      ON hg_sys_attachment    (tenant_id, cate_id);
CREATE INDEX IF NOT EXISTS idx_sys_log_tenant_member           ON hg_sys_log           (tenant_id, member_id);
CREATE INDEX IF NOT EXISTS idx_sys_log_tenant_merchant         ON hg_sys_log           (tenant_id, merchant_id);
CREATE INDEX IF NOT EXISTS idx_sys_login_log_tenant_member     ON hg_sys_login_log     (tenant_id, member_id);
CREATE INDEX IF NOT EXISTS idx_sys_login_log_tenant_username   ON hg_sys_login_log     (tenant_id, username);
CREATE INDEX IF NOT EXISTS idx_sys_sms_log_tenant_mobile       ON hg_sys_sms_log       (tenant_id, mobile);
CREATE INDEX IF NOT EXISTS idx_sys_sms_log_tenant_event        ON hg_sys_sms_log       (tenant_id, event);
CREATE INDEX IF NOT EXISTS idx_sys_ems_log_tenant_email        ON hg_sys_ems_log       (tenant_id, email);
CREATE INDEX IF NOT EXISTS idx_sys_ems_log_tenant_event        ON hg_sys_ems_log       (tenant_id, event);

-- 5. 核对（执行后人工确认）
-- SELECT 'order' t, tenant_id, count(*) FROM hg_admin_order GROUP BY tenant_id
-- UNION ALL SELECT 'cash', tenant_id, count(*) FROM hg_admin_cash GROUP BY tenant_id
-- UNION ALL SELECT 'credits', tenant_id, count(*) FROM hg_admin_credits_log GROUP BY tenant_id
-- UNION ALL SELECT 'sys_log', tenant_id, count(*) FROM hg_sys_log GROUP BY tenant_id
-- UNION ALL SELECT 'login_log', tenant_id, count(*) FROM hg_sys_login_log GROUP BY tenant_id
-- UNION ALL SELECT 'sms_log', tenant_id, count(*) FROM hg_sys_sms_log GROUP BY tenant_id
-- UNION ALL SELECT 'ems_log', tenant_id, count(*) FROM hg_sys_ems_log GROUP BY tenant_id;