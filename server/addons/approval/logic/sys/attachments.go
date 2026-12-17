package sys

import (
	"context"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	gflowmodel "github.com/rulego/gflow-engine/model"
	gflowservice "github.com/rulego/gflow-engine/service"

	"hotgo/addons/approval/consts"
	"hotgo/addons/approval/engine"
	"hotgo/addons/approval/model/input/sysin"
	"hotgo/internal/library/hgorm/handler"
	mainsysin "hotgo/internal/model/input/sysin"
)

const maxTaskAttachments = 10

var attachmentSchemePattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*:`)

// validateTaskAttachments 校验审批意见附件数量与地址协议。
func validateTaskAttachments(attachments []sysin.TaskAttachmentInp) error {
	if len(attachments) > maxTaskAttachments {
		return gerror.Newf("审批意见附件最多上传%d个", maxTaskAttachments)
	}
	for i := range attachments {
		att := attachments[i]
		rawUrl := strings.TrimSpace(att.FileUrl)
		if rawUrl == "" {
			return gerror.Newf("第 %d 个附件缺少文件地址", i+1)
		}
		if len(rawUrl) > 512 {
			return gerror.Newf("第 %d 个附件地址过长（最多512字符）", i+1)
		}
		if !isAllowedAttachmentURL(rawUrl) {
			return gerror.Newf("第 %d 个附件地址不合法：仅允许本站相对路径或 http(s) 链接", i+1)
		}
		if strings.TrimSpace(att.FileName) == "" {
			if base := attachmentFileNameFromURL(rawUrl); base != "" {
				attachments[i].FileName = base
			}
		}
		if len([]rune(strings.TrimSpace(attachments[i].FileName))) > 255 {
			return gerror.Newf("第 %d 个附件文件名过长（最多255字符）", i+1)
		}
		if len([]rune(strings.TrimSpace(attachments[i].MimeType))) > 128 {
			return gerror.Newf("第 %d 个附件类型标识过长（最多128字符）", i+1)
		}
		if attachments[i].FileSize < 0 {
			attachments[i].FileSize = 0
		}
	}
	return nil
}

// isAllowedAttachmentURL 仅允许本站相对路径（以 / 开头）或合法 http(s) URL，防 XSS 与开放重定向。
func isAllowedAttachmentURL(raw string) bool {
	u := strings.TrimSpace(raw)
	if u == "" {
		return false
	}
	// 拒绝反斜杠（防 /\evil.com 浏览器规范化为 //evil.com 开放重定向）与控制字符/空白。
	for _, r := range u {
		if r == '\\' || r < 0x20 || r == 0x7f {
			return false
		}
	}
	lower := strings.ToLower(u)
	if strings.HasPrefix(lower, "javascript:") || strings.HasPrefix(lower, "data:") ||
		strings.HasPrefix(lower, "vbscript:") || strings.HasPrefix(lower, "file:") {
		return false
	}
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
		parsed, err := url.Parse(u)
		return err == nil && parsed.Host != ""
	}
	if strings.HasPrefix(u, "//") || strings.HasPrefix(u, "/\\") {
		return false
	}
	if attachmentSchemePattern.MatchString(u) {
		return false
	}
	if !strings.HasPrefix(u, "/") {
		return false
	}
	parsed, err := url.Parse(u)
	return err == nil && parsed.Scheme == "" && parsed.Host == ""
}

func attachmentFileNameFromURL(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	base := path.Base(parsed.Path)
	if base == "/" || base == "." {
		return ""
	}
	if decoded, derr := url.PathUnescape(base); derr == nil && decoded != "" {
		return decoded
	}
	return base
}

// nodeUploadAttachmentAllowed 读取节点 additionalInfo.actionPermissions.uploadAttachment。
// 未配置 actionPermissions 的历史流程（1.0 DSL）按允许处理，仅显式 false 拒绝。
func nodeUploadAttachmentAllowed(ctx context.Context, e *engine.Engine, task *gflowmodel.WfTask) (bool, error) {
	if task == nil || task.ProcessID == "" || task.TaskDefKey == "" {
		return false, nil
	}
	procDef, err := e.WF.GetProcessService().Get(ctx, task.ProcessID)
	if err != nil || procDef == nil {
		return false, gerror.New("无法读取审批流定义，不能校验审批意见附件上传权限")
	}
	rc, err := procDef.ToRuleChain()
	if err != nil || rc == nil {
		return false, gerror.New("审批流定义解析失败，不能校验审批意见附件上传权限")
	}
	node, ok := rc.GetNode(task.TaskDefKey)
	if !ok {
		return false, nil
	}
	raw, ok := node.GetAdditionalInfo("actionPermissions")
	if !ok {
		return true, nil
	}
	ap, ok := raw.(map[string]interface{})
	if !ok {
		return false, nil
	}
	val, exists := ap["uploadAttachment"]
	if !exists {
		return true, nil
	}
	b, ok := val.(bool)
	if !ok {
		return false, nil
	}
	return b, nil
}

// prepareTaskAttachments 校验入参并在动作执行前校验节点上传开关；无附件返回 nil task。
func prepareTaskAttachments(ctx context.Context, e *engine.Engine, actor gflowservice.Actor, taskId string, attachments []sysin.TaskAttachmentInp) (*gflowmodel.WfTask, error) {
	if len(attachments) == 0 {
		return nil, nil
	}
	if err := validateTaskAttachments(attachments); err != nil {
		return nil, err
	}
	task, err := e.WF.GetTaskService().GetTask(ctx, actor, taskId)
	if err != nil {
		return nil, gerror.Wrap(err, "读取审批任务失败")
	}
	if task == nil {
		return nil, gerror.New("审批任务不存在")
	}
	allowed, perr := nodeUploadAttachmentAllowed(ctx, e, task)
	if perr != nil {
		return nil, perr
	}
	if !allowed {
		return nil, gerror.New("当前节点未开启审批意见附件上传")
	}
	return task, nil
}

// saveTaskAttachments 动作成功后写入 hg_approval_task_attachment（handler.Model 已内置 SaveTenant 钩子）。
func saveTaskAttachments(ctx context.Context, tenantId, uploaderId int64, uploaderName, instanceId, taskId, nodeId, nodeName, action string, attachments []sysin.TaskAttachmentInp) error {
	if len(attachments) == 0 {
		return nil
	}
	if strings.TrimSpace(instanceId) == "" || strings.TrimSpace(taskId) == "" {
		return gerror.New("审批实例或任务标识缺失，无法保存意见附件")
	}
	if strings.TrimSpace(uploaderName) == "" {
		uploaderName = "系统"
	}
	sysCtx := systemTenantCtx(tenantId, "approval-task-attachment")
	now := gtime.Now()
	rows := make([]g.Map, 0, len(attachments))
	for _, att := range attachments {
		rows = append(rows, g.Map{
			"tenant_id":     tenantId,
			"instance_id":   instanceId,
			"task_id":       taskId,
			"node_id":       nodeId,
			"node_name":     nodeName,
			"action":        action,
			"uploader_id":   uploaderId,
			"uploader_name": uploaderName,
			"file_name":     strings.TrimSpace(att.FileName),
			"file_url":      strings.TrimSpace(att.FileUrl),
			"file_size":     att.FileSize,
			"mime_type":     strings.TrimSpace(att.MimeType),
			"created_at":    now,
		})
	}
	if _, err := handler.Model(g.DB().Model(consts.TableTaskAttachment).Ctx(sysCtx), &handler.Option{FilterAuth: false}).Data(rows).Insert(); err != nil {
		return gerror.Wrap(err, "保存审批意见附件失败")
	}
	return nil
}

func saveAttachmentsForTask(ctx context.Context, tenantId, uploaderId int64, uploaderName, action, taskId string, task *gflowmodel.WfTask, attachments []sysin.TaskAttachmentInp) error {
	if len(attachments) == 0 {
		return nil
	}
	instanceId, nodeId, nodeName := "", "", ""
	if task != nil {
		if task.ProcessInstanceID != nil {
			instanceId = strings.TrimSpace(*task.ProcessInstanceID)
		}
		nodeId = strings.TrimSpace(task.TaskDefKey)
		nodeName = strings.TrimSpace(task.Name)
	}
	if instanceId == "" {
		return gerror.New("审批实例标识缺失，无法保存意见附件")
	}
	return saveTaskAttachments(ctx, tenantId, uploaderId, uploaderName, instanceId, taskId, nodeId, nodeName, action, attachments)
}

// loadInstanceAttachments 按租户 + 实例读取附件并按上传时间升序返回。
func loadInstanceAttachments(ctx context.Context, tenantId int64, instanceId string) ([]*sysin.TaskAttachmentModel, error) {
	if tenantId <= 0 || strings.TrimSpace(instanceId) == "" {
		return []*sysin.TaskAttachmentModel{}, nil
	}
	sysCtx := systemTenantCtx(tenantId, "approval-instance-attachments")
	var rows []*sysin.TaskAttachmentModel
	if err := handler.Model(g.DB().Model(consts.TableTaskAttachment).Ctx(sysCtx), &handler.Option{FilterAuth: false}).
		Where("tenant_id", tenantId).Where("instance_id", instanceId).
		OrderAsc("created_at").OrderAsc("id").Scan(&rows); err != nil {
		return nil, gerror.Wrap(err, "读取审批意见附件失败")
	}
	if rows == nil {
		rows = []*sysin.TaskAttachmentModel{}
	}
	return rows, nil
}

func toBridgeAttachments(rows []*sysin.TaskAttachmentModel) []*mainsysin.BizApprovalAttachment {
	if len(rows) == 0 {
		return nil
	}
	out := make([]*mainsysin.BizApprovalAttachment, 0, len(rows))
	for _, row := range rows {
		if row == nil {
			continue
		}
		out = append(out, &mainsysin.BizApprovalAttachment{
			Id: row.Id, InstanceId: row.InstanceId, TaskId: row.TaskId,
			NodeId: row.NodeId, NodeName: row.NodeName, Action: row.Action,
			UploaderId: row.UploaderId, UploaderName: row.UploaderName,
			FileName: row.FileName, FileUrl: row.FileUrl, FileSize: row.FileSize,
			MimeType: row.MimeType, CreatedAt: row.CreatedAt,
		})
	}
	return out
}

// buildFallbackNotice 根据审批人为空兜底留痕变量生成可读告警提示。
func buildFallbackNotice(ctx context.Context, tenantId int64, vars map[string]interface{}) string {
	if vars == nil {
		return ""
	}
	policy := strings.TrimSpace(stringFromVars(vars, "fallback_policy"))
	from := strings.TrimSpace(stringFromVars(vars, "fallback_from"))
	reason := strings.TrimSpace(stringFromVars(vars, "fallback_reason"))
	if policy == "" && from == "" && reason == "" {
		return ""
	}
	if policy == "" {
		policy = consts.EmptyPolicyTenantAdmin
	}
	suffix := "已自动兜底转交租户管理员处理"
	switch policy {
	case consts.EmptyPolicyTenantAdmin:
		suffix = "已自动兜底转交租户管理员处理"
	case consts.EmptyPolicyAutoApprove:
		suffix = "已自动通过"
	case consts.EmptyPolicyPark:
		suffix = "任务已挂起待指派"
	default:
		suffix = "已按兜底策略处理"
	}
	if from != "" {
		return "原审批人配置（" + describeFallbackFrom(ctx, tenantId, from) + "）解析为空，" + suffix
	}
	if reason != "" {
		return reason + "，" + suffix
	}
	return "审批人为空，" + suffix
}

func describeFallbackFrom(ctx context.Context, tenantId int64, from string) string {
	parts := strings.SplitN(strings.TrimSpace(from), ":", 2)
	kind := strings.ToLower(strings.TrimSpace(parts[0]))
	idsRaw := ""
	if len(parts) == 2 {
		idsRaw = strings.TrimSpace(parts[1])
	}
	kindLabel := kind
	switch kind {
	case "role":
		kindLabel = "角色"
	case "dept", "department":
		kindLabel = "部门"
	case "user", "person":
		kindLabel = "成员"
	}
	if idsRaw == "" {
		return kindLabel
	}
	idParts := strings.Split(idsRaw, ",")
	labels := make([]string, 0, len(idParts))
	for _, raw := range idParts {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		name := resolveFallbackEntityName(ctx, tenantId, kind, raw)
		if name == "" {
			name = raw
		}
		labels = append(labels, name)
	}
	if len(labels) == 0 {
		return kindLabel
	}
	return kindLabel + "：" + strings.Join(labels, "、")
}

func resolveFallbackEntityName(ctx context.Context, tenantId int64, kind, idRaw string) string {
	id, err := strconv.ParseInt(idRaw, 10, 64)
	if err != nil || id <= 0 {
		return ""
	}
	sysCtx := systemTenantCtx(tenantId, "approval-fallback-notice")
	switch kind {
	case "role":
		val, qerr := handler.Model(g.DB().Model("hg_admin_role").Ctx(sysCtx), &handler.Option{FilterAuth: false}).
			Where("tenant_id", tenantId).Where("id", id).Value("name")
		if qerr == nil {
			return strings.TrimSpace(val.String())
		}
	case "dept", "department":
		val, qerr := handler.Model(g.DB().Model("hg_admin_dept").Ctx(sysCtx), &handler.Option{FilterAuth: false}).
			Where("tenant_id", tenantId).Where("id", id).Value("name")
		if qerr == nil {
			return strings.TrimSpace(val.String())
		}
	case "user", "person":
		if m, ok := loadMemberMap(ctx, tenantId, []string{idRaw})[idRaw]; ok && m != nil {
			return m.displayName()
		}
	}
	return ""
}
