-- FireGo 审批中心部署：gflow-engine 引擎表 + 审批业务表 + 菜单与种子（MySQL，幂等）
-- 引擎表来源：github.com/rulego/gflow-engine@v1.4.1 scripts/00.init_bpm_mysql.sql

-- ============================================================
-- GFlow 工作流表建表脚本（MySQL 8.0.13+）
--
-- 建表清单：wf_process / wf_instance / wf_hi_instance /
--           wf_task / wf_task_assignee / wf_hi_task / wf_task_comment
-- 仅包含工作流引擎自身的表；用户/角色/部门等系统表由宿主应用负责。
--
-- 用法：
--   mysql -u root -p gflow < scripts/00.init_bpm_mysql.sql
--   （或 bash scripts/init-db.sh）
--
-- 说明：
--   - 脚本幂等（CREATE TABLE IF NOT EXISTS，索引内联）：重复执行只建缺失
--     的表，不会改动已有表和数据，也不会更新已有表结构。需要重置时请
--     重建数据库；已有实例的结构升级按 gflow 仓库 scripts/patch/ 的补丁手工执行。
--   - 字段约定：主键 VARCHAR(36)；引用列（*_id/*_by，含 tenant_id）统一
--     VARCHAR(64)；时间列 DATETIME(3)（PG 版为 TIMESTAMPTZ），由应用层
--     维护写入；排序规则 utf8mb4_unicode_ci。
--   - 修改表结构时：同步更新两个方言脚本，存量库差异补丁落 gflow 仓库
--     scripts/patch/，并重新同步 gflow 仓库的 scripts/engine/ 快照。
-- ============================================================

-- 1. 流程定义表（同一租户内 process_key 按 version 递增，保留多个发布版本）
CREATE TABLE IF NOT EXISTS wf_process (
    id VARCHAR(36) PRIMARY KEY COMMENT '主键UUID',
    process_key VARCHAR(100) NOT NULL COMMENT '流程键（业务唯一标识）',
    name VARCHAR(200) NOT NULL COMMENT '流程名称',
    version INT NOT NULL COMMENT '版本号（从 1 开始递增）',
    category VARCHAR(100) COMMENT '分类（可用于权限/报表筛选）',
    description VARCHAR(500) COMMENT '流程描述',
    definition_json JSON NOT NULL COMMENT '流程定义DSL',
    status VARCHAR(20) NOT NULL DEFAULT 'active' COMMENT '状态：active=生效，retired=已停用',
    publish_time DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '版本发布时间',
    icon VARCHAR(200) NOT NULL DEFAULT '' COMMENT '流程图标',
    process_type VARCHAR(20) NOT NULL DEFAULT 'main' COMMENT '流程定义类型：main 主流程、sub 子流程',
    tenant_id VARCHAR(64) NOT NULL DEFAULT '' COMMENT '租户ID',
    created_by VARCHAR(64) NOT NULL DEFAULT '' COMMENT '创建人',
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    updated_by VARCHAR(64) COMMENT '更新人',
    updated_at DATETIME(3) NULL DEFAULT NULL COMMENT '更新时间',
    ext JSON DEFAULT ('{}') COMMENT '结构化扩展字段',
    UNIQUE KEY uq_process_key_version (tenant_id, process_key, version),
    KEY idx_process_category (category),
    KEY idx_process_status (status),
    KEY idx_process_publish (publish_time DESC)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='流程定义主表（唯一约束带 tenant_id：多租户可使用相同 process_key）';

-- 2. 运行时流程实例表
CREATE TABLE IF NOT EXISTS wf_instance (
    id VARCHAR(36) PRIMARY KEY COMMENT '主键UUID',
    process_id VARCHAR(64) NOT NULL COMMENT '流程定义ID',
    business_key VARCHAR(200) COMMENT '业务键,业务系统唯一编号',
    name VARCHAR(200) NOT NULL COMMENT '实例名称',
    start_user_id VARCHAR(64) NOT NULL DEFAULT '' COMMENT '流程发起人用户ID；系统触发时为空字符串',
    status VARCHAR(20) NOT NULL DEFAULT 'active' COMMENT '生命周期状态：draft / active / completed / suspended / terminated / cancelled / failed',
    variables MEDIUMTEXT DEFAULT ('{}') COMMENT '流程变量',
    current_activity VARCHAR(100) COMMENT '当前运行到的节点定义ID',
    priority INT NOT NULL DEFAULT 50 COMMENT '优先级（数值越大越优先）',
    parent_id VARCHAR(64) COMMENT '父流程实例ID（用于子流程）',
    tenant_id VARCHAR(64) NOT NULL DEFAULT '' COMMENT '租户ID',
    created_by VARCHAR(64) NOT NULL DEFAULT '' COMMENT '发起人用户ID',
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '实例创建时间',
    updated_by VARCHAR(64) COMMENT '最后更新人',
    updated_at DATETIME(3) NULL DEFAULT NULL COMMENT '最后更新时间',
    end_reason VARCHAR(2000) COMMENT '完成/终止原因（包含错误信息）',
    duration BIGINT COMMENT '运行时长（毫秒）',
    ended_at DATETIME(3) COMMENT '结束时间',
    KEY idx_instance_status (status),
    KEY idx_instance_tenant (tenant_id),
    KEY idx_instance_biz_key (business_key),
    KEY idx_instance_parent (parent_id),
    KEY idx_instance_created_at (created_at DESC),
    KEY idx_instance_priority (priority DESC, created_at ASC),
    KEY idx_instance_tenant_status (tenant_id, status, created_at DESC),
    KEY idx_instance_tenant_starter (tenant_id, start_user_id),
    KEY idx_instance_process (process_id, created_at DESC),
    -- businessKey 唯一兜底：同租户下 (tenant_id, business_key) 唯一，拦截并发
    -- 双发起（先查+插入的竞态窗口）。空 business_key 不参与唯一（引擎自动生成）。
    UNIQUE KEY uq_wf_instance_tenant_bizkey (tenant_id, business_key)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='运行时流程实例表';

-- 3. 历史流程实例表
CREATE TABLE IF NOT EXISTS wf_hi_instance (
    id VARCHAR(36) PRIMARY KEY COMMENT '主键UUID',
    process_id VARCHAR(64) NOT NULL COMMENT '流程定义ID',
    business_key VARCHAR(200) COMMENT '业务键',
    name VARCHAR(200) NOT NULL COMMENT '实例名称',
    start_user_id VARCHAR(64) NOT NULL DEFAULT '' COMMENT '流程发起人用户ID；系统触发时为空字符串',
    status VARCHAR(20) NOT NULL COMMENT '生命周期状态：draft / active / completed / suspended / terminated / cancelled / failed',
    variables MEDIUMTEXT DEFAULT ('{}') COMMENT '流程变量',
    current_activity VARCHAR(100) COMMENT '最后停留节点',
    priority INT NOT NULL DEFAULT 50 COMMENT '优先级',
    parent_id VARCHAR(64) COMMENT '父流程实例ID',
    tenant_id VARCHAR(64) NOT NULL DEFAULT '' COMMENT '租户ID',
    created_by VARCHAR(64) NOT NULL DEFAULT '' COMMENT '发起人',
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '实例创建时间',
    updated_by VARCHAR(64) COMMENT '最后更新人',
    updated_at DATETIME(3) COMMENT '最后更新时间',
    end_reason VARCHAR(2000) COMMENT '完成/终止原因（包含错误信息）',
    duration BIGINT COMMENT '运行时长（毫秒）',
    ended_at DATETIME(3) COMMENT '流程结束时间',
    KEY idx_hist_instance_tenant (tenant_id),
    KEY idx_hist_instance_status (status),
    KEY idx_hist_instance_biz_key (business_key),
    KEY idx_hist_instance_parent (parent_id),
    KEY idx_hist_instance_created (created_at DESC),
    KEY idx_hist_instance_ended (ended_at DESC),
    KEY idx_hist_instance_duration (duration),
    KEY idx_hist_inst_tenant_status (tenant_id, status, created_at DESC),
    KEY idx_hist_inst_tenant_starter (tenant_id, start_user_id),
    KEY idx_hist_instance_process (process_id, created_at DESC)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='历史流程实例表';

-- 4. 运行时任务表（仅进行中任务）
CREATE TABLE IF NOT EXISTS wf_task (
    id VARCHAR(36) PRIMARY KEY COMMENT '任务主键UUID',
    process_instance_id VARCHAR(64) COMMENT '流程实例ID（独立任务可以为空）',
    process_id VARCHAR(64) NOT NULL COMMENT '流程定义ID',
    task_type VARCHAR(50) NOT NULL DEFAULT 'user_task' COMMENT '任务类型',
    task_def_key VARCHAR(100) NOT NULL COMMENT '节点定义ID',
    name VARCHAR(200) NOT NULL COMMENT '任务名称',
    description VARCHAR(1024) COMMENT '任务描述',
    parent_id VARCHAR(64) COMMENT '父任务ID（会签/加签场景）',
    status VARCHAR(20) NOT NULL DEFAULT 'created' COMMENT '状态：created | assigned | pending | active | delegated | suspended | completed | returned | withdrawn | terminated',
    assignee VARCHAR(64) COMMENT '当前办理人',
    owner VARCHAR(64) COMMENT '拥有人（委托前）',
    due_date DATETIME(3) COMMENT '截止时间',
    priority INT NOT NULL DEFAULT 50 COMMENT '优先级',
    form_key VARCHAR(200) COMMENT '表单Key',
    variables MEDIUMTEXT DEFAULT ('{}') COMMENT '任务级变量（运行时可改）',
    claimed_at DATETIME(3) COMMENT '签收时间（空=未签收）',
    sequence_order INT NOT NULL DEFAULT 0 COMMENT '会签序号（顺序会签排序，0表示主任务或非会签任务）',
    approval_type VARCHAR(20) NOT NULL DEFAULT 'single' COMMENT '审批类型：single、any、all、sequential、vote',
    approval_rule TEXT DEFAULT ('{}') COMMENT '会签规则 JSON',
    delegate_from VARCHAR(64) COMMENT '委托人ID',
    delegate_reason VARCHAR(500) COMMENT '委托原因',
    delegate_time DATETIME(3) COMMENT '委托时间',
    ended_at DATETIME(3) COMMENT '完成时间',
    comment VARCHAR(1024) COMMENT '处理意见',
    end_reason VARCHAR(1000) COMMENT '完成/终止原因',
    duration BIGINT COMMENT '耗时（毫秒）',
    tenant_id VARCHAR(64) NOT NULL DEFAULT '' COMMENT '租户ID',
    created_by VARCHAR(64) NOT NULL DEFAULT '' COMMENT '创建人',
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    updated_by VARCHAR(64) COMMENT '更新人',
    updated_at DATETIME(3) NULL DEFAULT NULL COMMENT '最后更新时间',
    KEY idx_task_proc_id (process_instance_id),
    KEY idx_task_assignee (assignee),
    KEY idx_task_status (status),
    KEY idx_task_asg_status (tenant_id, assignee, status),
    KEY idx_task_due (due_date),
    KEY idx_task_tenant (tenant_id),
    KEY idx_task_priority (priority DESC, created_at ASC),
    KEY idx_task_parent_sequence (parent_id, sequence_order),
    KEY idx_task_proc_def_sequence (process_instance_id, task_def_key, sequence_order)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='运行时任务表（仅进行中任务）';

-- 4.1 任务候选人池（存原始角色/部门引用，查询时展开）
CREATE TABLE IF NOT EXISTS wf_task_assignee (
    id VARCHAR(36) PRIMARY KEY COMMENT '主键UUID',
    task_id VARCHAR(64) NOT NULL COMMENT '任务实例ID',
    entity_type VARCHAR(20) NOT NULL DEFAULT 'role' COMMENT '实体类型：role/department/person',
    entity_id VARCHAR(64) NOT NULL COMMENT '实体ID（roleId/deptId/userId）',
    tenant_id VARCHAR(64) NOT NULL DEFAULT '' COMMENT '租户ID',
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    KEY idx_assignee_task (task_id),
    KEY idx_assignee_entity (entity_type, entity_id),
    KEY idx_assignee_tenant (tenant_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='任务候选人池（存原始角色/部门引用，查询时展开）';

-- 5. 历史任务实例表（已结束）
CREATE TABLE IF NOT EXISTS wf_hi_task (
    id VARCHAR(36) PRIMARY KEY COMMENT '任务主键UUID',
    process_instance_id VARCHAR(64) COMMENT '流程实例ID',
    process_id VARCHAR(64) NOT NULL COMMENT '流程定义ID',
    task_def_key VARCHAR(100) COMMENT '任务节点ID',
    task_type VARCHAR(50) NOT NULL DEFAULT 'user_task' COMMENT '任务类型',
    name VARCHAR(200) NOT NULL COMMENT '任务名称',
    description VARCHAR(1024) COMMENT '任务描述',
    parent_id VARCHAR(64) COMMENT '父任务ID（会签场景）',
    status VARCHAR(20) NOT NULL COMMENT '状态：created | assigned | pending | active | delegated | suspended | completed | returned | withdrawn | terminated',
    assignee VARCHAR(64) COMMENT '最终办理人',
    owner VARCHAR(64) COMMENT '任务拥有人（委托前）',
    due_date DATETIME(3) COMMENT '到期时间',
    priority INT NOT NULL DEFAULT 50 COMMENT '优先级',
    form_key VARCHAR(200) COMMENT '表单Key',
    variables MEDIUMTEXT DEFAULT ('{}') COMMENT '任务变量（结束瞬间快照）',
    claimed_at DATETIME(3) COMMENT '签收时间',
    sequence_order INT NOT NULL DEFAULT 0 COMMENT '会签序号（顺序会签排序，0表示主任务或非会签任务）',
    approval_type VARCHAR(20) NOT NULL DEFAULT 'single' COMMENT '审批类型：single、any、all、sequential、vote',
    approval_rule TEXT DEFAULT ('{}') COMMENT '会签规则JSON',
    delegate_from VARCHAR(64) COMMENT '委托人ID',
    delegate_reason VARCHAR(500) COMMENT '委托原因',
    delegate_time DATETIME(3) COMMENT '委托时间',
    ended_at DATETIME(3) COMMENT '完成时间',
    comment VARCHAR(1024) COMMENT '处理意见',
    end_reason VARCHAR(1000) COMMENT '完成/终止原因',
    duration BIGINT COMMENT '耗时（毫秒）',
    tenant_id VARCHAR(64) NOT NULL DEFAULT '' COMMENT '租户ID',
    created_by VARCHAR(64) NOT NULL DEFAULT '' COMMENT '创建人',
    prev_assignee VARCHAR(64) NULL COMMENT '前一任办理人：流转轨迹行（转办/委派/归还/改派）动作生效前刚持有该任务的人，仅轨迹行写入、本体归档行保持 NULL',
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    updated_by VARCHAR(64) COMMENT '更新人',
    updated_at DATETIME(3) COMMENT '最后更新时间',
    KEY idx_hi_task_proc_id (process_instance_id),
    KEY idx_hi_task_assignee (assignee),
    KEY idx_hi_task_status (status),
    KEY idx_hi_task_asg_status (tenant_id, assignee, status),
    KEY idx_hi_task_completed (ended_at DESC),
    KEY idx_hi_task_tenant (tenant_id),
    KEY idx_hi_task_duration (duration),
    -- 流转动作轨迹行（转办/委派/归还/改派）按类型+操作人检索：已办列表的
    -- 转办人分支与详情可见性判定经此索引命中，轨迹行占比极小、选择性高
    KEY idx_hi_task_trace (task_type, created_by),
    -- 流转轨迹行按类型+前一任办理人检索：已办列表第三分支与改派后原受理人的
    -- 详情可见性经此索引命中（未签收改派行为 NULL，不参与该检索）
    KEY idx_hi_task_trace_prev (task_type, prev_assignee)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='历史任务实例表（已结束）';

-- 6. 任务审批意见表（任务归档后仍可读写）
CREATE TABLE IF NOT EXISTS wf_task_comment (
    id VARCHAR(36) PRIMARY KEY COMMENT '主键UUID',
    task_id VARCHAR(64) NOT NULL COMMENT '任务实例ID',
    process_instance_id VARCHAR(64) NOT NULL DEFAULT '' COMMENT '流程实例ID',
    tenant_id VARCHAR(64) NOT NULL DEFAULT '' COMMENT '租户ID',
    user_id VARCHAR(64) NOT NULL COMMENT '评论人ID',
    user_name VARCHAR(100) NOT NULL DEFAULT '' COMMENT '评论人姓名（冗余，避免联表）',
    content TEXT NOT NULL COMMENT '评论内容',
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    KEY idx_comment_task (task_id),
    KEY idx_comment_tenant (tenant_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='任务审批意见（任务归档后仍可读写）';

-- ============================================================================
-- FireGo 审批中心业务表与种子（MySQL，幂等）
-- 事务由外层迁移器管理，本文件不得再自行 COMMIT。
-- ============================================================================

CREATE TABLE IF NOT EXISTS hg_approval_flow_def (
    id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    tenant_id BIGINT NOT NULL DEFAULT 0,
    flow_key VARCHAR(100) NOT NULL,
    name VARCHAR(200) NOT NULL DEFAULT '',
    category VARCHAR(100) NOT NULL DEFAULT '',
    description VARCHAR(500) NOT NULL DEFAULT '',
    nodes_json MEDIUMTEXT NOT NULL,
    dsl_json MEDIUMTEXT NOT NULL,
    version INT NOT NULL DEFAULT 1,
    status TINYINT NOT NULL DEFAULT 1,
    sort INT NOT NULL DEFAULT 0,
    created_by BIGINT NOT NULL DEFAULT 0,
    updated_by BIGINT NOT NULL DEFAULT 0,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    deleted_at DATETIME(3) NULL DEFAULT NULL,
    active_key TINYINT GENERATED ALWAYS AS (IF(deleted_at IS NULL, 1, NULL)) STORED,
    UNIQUE KEY uk_hg_approval_flow_def_tenant_key (tenant_id, flow_key, active_key),
    KEY idx_hg_approval_flow_def_tenant_status (tenant_id, status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='租户审批流定义';

CREATE TABLE IF NOT EXISTS hg_approval_biz_record (
    id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    tenant_id BIGINT NOT NULL DEFAULT 0,
    instance_id VARCHAR(64) NOT NULL,
    flow_key VARCHAR(100) NOT NULL DEFAULT '',
    flow_name VARCHAR(200) NOT NULL DEFAULT '',
    biz_type VARCHAR(100) NOT NULL DEFAULT '',
    biz_id BIGINT NOT NULL DEFAULT 0,
    biz_title VARCHAR(300) NOT NULL DEFAULT '',
    summary VARCHAR(500) NOT NULL DEFAULT '',
    jump_path VARCHAR(500) NOT NULL DEFAULT '',
    submitter_id BIGINT NOT NULL DEFAULT 0,
    submitter_name VARCHAR(100) NOT NULL DEFAULT '',
    current_node VARCHAR(200) NOT NULL DEFAULT '',
    status VARCHAR(30) NOT NULL DEFAULT 'active',
    last_comment TEXT,
    finished_at DATETIME(3) NULL DEFAULT NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    KEY idx_hg_approval_biz_record_biz (tenant_id, biz_type, biz_id),
    UNIQUE KEY uk_hg_approval_biz_record_instance (tenant_id, instance_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='业务审批台账与回调映射';

INSERT INTO hg_admin_menu
  (pid, level, tree, title, name, path, icon, type, redirect, permissions, permission_name,
   component, always_show, active_menu, is_root, is_frame, frame_src, keep_alive, hidden, affix,
   sort, remark, status, created_at, updated_at)
SELECT 0, 1, '', '审批中心', 'addon_approval', '/approval', 'AuditOutlined', 1, '/approval/task', '', '',
       'LAYOUT', 1, '', 0, 0, '', 0, 0, 0,
       110, '审批中心插件根菜单', 1, now(), now()
FROM DUAL
WHERE NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_admin_menu) x WHERE x.name = 'addon_approval');

INSERT INTO hg_admin_menu
  (pid, level, tree, title, name, path, icon, type, redirect, permissions, permission_name,
   component, always_show, active_menu, is_root, is_frame, frame_src, keep_alive, hidden, affix,
   sort, remark, status, created_at, updated_at)
SELECT p.id, p.level + 1, CONCAT(p.tree, 'tr_', p.id, ' '), '审批工作台', 'approval_task', 'task', 'CarryOutOutlined', 2, '',
       '/approval/task/todo,/approval/task/done,/approval/task/approve,/approval/task/reject,/approval/task/transfer,/approval/task/transferOptions,/approval/instance/my,/approval/instance/list,/approval/instance/detail,/approval/instance/cancel',
       '审批工作台', '/addons/approval/task/index', 0, '', 0, 0, '', 0, 0, 0,
       10, '待办/已办/我发起的/全部台账', 1, now(), now()
FROM hg_admin_menu p
WHERE p.name = 'addon_approval'
  AND NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_admin_menu) x WHERE x.name = 'approval_task');

INSERT INTO hg_admin_menu
  (pid, level, tree, title, name, path, icon, type, redirect, permissions, permission_name,
   component, always_show, active_menu, is_root, is_frame, frame_src, keep_alive, hidden, affix,
   sort, remark, status, created_at, updated_at)
SELECT p.id, p.level + 1, CONCAT(p.tree, 'tr_', p.id, ' '), '流程定义', 'approval_flow', 'flow', 'NodeIndexOutlined', 2, '',
       '/approval/flow/list,/approval/flow/view,/approval/flow/edit,/approval/flow/status,/approval/flow/delete,/approval/flow/options,/approval/flow/approverOptions',
       '流程定义管理', '/addons/approval/flow/index', 0, '', 0, 0, '', 0, 0, 0,
       20, '租户审批流配置', 1, now(), now()
FROM hg_admin_menu p
WHERE p.name = 'addon_approval'
  AND NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_admin_menu) x WHERE x.name = 'approval_flow');

INSERT INTO hg_admin_role_menu (role_id, menu_id)
SELECT r.id, m.id
FROM hg_admin_role r, hg_admin_menu m
WHERE r.tenant_id = 8 AND r.`key` = 'tenant'
  AND m.name IN ('addon_approval', 'approval_task', 'approval_flow')
  AND NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_admin_role_menu) rm WHERE rm.role_id = r.id AND rm.menu_id = m.id);

INSERT INTO hg_admin_role_menu (role_id, menu_id)
SELECT r.id, m.id
FROM hg_admin_role r, hg_admin_menu m
WHERE r.tenant_id = 8 AND r.`key` IN ('merchant', 'user')
  AND m.name IN ('addon_approval', 'approval_task')
  AND NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_admin_role_menu) rm WHERE rm.role_id = r.id AND rm.menu_id = m.id);

INSERT INTO hg_approval_flow_def
  (tenant_id, flow_key, name, category, description, nodes_json, dsl_json, version, status, sort, created_by, updated_by, created_at, updated_at)
SELECT 8, 'gov_single_publish', '政务信息发布单级审批', 'gov', '政务信息发布单级审批流程',
       '[{"nodeKey":"node_review","name":"政务信息发布审核","signMode":1,"approverType":"user","userIds":[8],"roleIds":[]}]', '{"ruleChain":{"id":"gov_single_publish","name":"政务信息发布单级审批","root":true,"debugMode":false,"additionalInfo":{"description":"政务信息发布单级审批流程"}},"metadata":{"firstNodeIndex":0,"nodes":[{"id":"node_start","type":"startTask","name":"发起"},{"id":"node_review","type":"userTask","name":"政务信息发布审核","debugMode":false,"configuration":{"approver":{"type":"user","userIds":["8"]},"approveMode":"any","reject":{"strategy":"terminate"}}},{"id":"end","type":"end","name":"结束"}],"connections":[{"fromId":"node_start","toId":"node_review","type":"Success"},{"fromId":"node_review","toId":"end","type":"Success"}]}}', 1, 1, 10, 8, 8, now(), now()
FROM DUAL
WHERE NOT EXISTS (
  SELECT 1 FROM (SELECT * FROM hg_approval_flow_def) x WHERE x.tenant_id = 8 AND x.flow_key = 'gov_single_publish' AND x.deleted_at IS NULL
);

INSERT INTO hg_approval_flow_def
  (tenant_id, flow_key, name, category, description, nodes_json, dsl_json, version, status, sort, created_by, updated_by, created_at, updated_at)
SELECT 8, 'gov_two_level_publish', '政务信息发布双级复审', 'gov', '政务信息发布初审→终审双级复审流程',
       '[{"nodeKey":"node_first_review","name":"初审","signMode":1,"approverType":"user","userIds":[8],"roleIds":[]},{"nodeKey":"node_final_review","name":"终审","signMode":1,"approverType":"user","userIds":[11],"roleIds":[]}]', '{"ruleChain":{"id":"gov_two_level_publish","name":"政务信息发布双级复审","root":true,"debugMode":false,"additionalInfo":{"description":"政务信息发布双级复审流程"}},"metadata":{"firstNodeIndex":0,"nodes":[{"id":"node_start","type":"startTask","name":"发起"},{"id":"node_first_review","type":"userTask","name":"初审","debugMode":false,"configuration":{"approver":{"type":"user","userIds":["8"]},"approveMode":"any","reject":{"strategy":"terminate"}}},{"id":"node_final_review","type":"userTask","name":"终审","debugMode":false,"configuration":{"approver":{"type":"user","userIds":["11"]},"approveMode":"any","reject":{"strategy":"terminate"}}},{"id":"end","type":"end","name":"结束"}],"connections":[{"fromId":"node_start","toId":"node_first_review","type":"Success"},{"fromId":"node_first_review","toId":"node_final_review","type":"Success"},{"fromId":"node_final_review","toId":"end","type":"Success"}]}}', 1, 1, 20, 8, 8, now(), now()
FROM DUAL
WHERE NOT EXISTS (
  SELECT 1 FROM (SELECT * FROM hg_approval_flow_def) x WHERE x.tenant_id = 8 AND x.flow_key = 'gov_two_level_publish' AND x.deleted_at IS NULL
);
