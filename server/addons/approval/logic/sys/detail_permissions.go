package sys

import (
	"encoding/json"
	"strings"

	gflowmodel "github.com/rulego/gflow-engine/model"
	"github.com/rulego/gflow-engine/types/enums"

	"hotgo/addons/approval/engine"
)

// nodePermissionsFromTree 从流程定义 tree_json 中按节点 id 提取 actionPermissions 与 formPermissions。
func nodePermissionsFromTree(treeJSON, nodeId string) (map[string]interface{}, map[string]string) {
	actionPerms := map[string]interface{}{}
	formPerms := map[string]string{}
	nodeId = strings.TrimSpace(nodeId)
	if nodeId == "" || strings.TrimSpace(treeJSON) == "" {
		return actionPerms, formPerms
	}
	var root map[string]interface{}
	if err := json.Unmarshal([]byte(treeJSON), &root); err != nil {
		return actionPerms, formPerms
	}
	var walk func(list interface{}) bool
	walk = func(list interface{}) bool {
		arr, ok := list.([]interface{})
		if !ok {
			return false
		}
		for _, item := range arr {
			node, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			if strings.TrimSpace(asString(node["id"])) == nodeId {
				if ap, ok := node["actionPermissions"].(map[string]interface{}); ok {
					for k, v := range ap {
						actionPerms[k] = v
					}
				}
				if fp, ok := node["formPermissions"].(map[string]interface{}); ok {
					for k, v := range fp {
						if s, ok := v.(string); ok && s != "" {
							formPerms[k] = s
						}
					}
				}
				return true
			}
			if walk(node["nodes"]) {
				return true
			}
			if branches, ok := node["branches"].([]interface{}); ok {
				for _, b := range branches {
					bm, ok := b.(map[string]interface{})
					if !ok {
						continue
					}
					if walk(bm["nodes"]) {
						return true
					}
				}
			}
		}
		return false
	}
	walk(root["nodes"])
	return actionPerms, formPerms
}

func asString(v interface{}) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func designerDisabledPerm(actionPermissions map[string]interface{}, key string) bool {
	if actionPermissions == nil {
		return false
	}
	v, ok := actionPermissions[key]
	if !ok {
		return false
	}
	b, ok := v.(bool)
	return ok && !b
}

func designerEnabledPerm(actionPermissions map[string]interface{}, key string) bool {
	if actionPermissions == nil {
		return false
	}
	v, ok := actionPermissions[key]
	if !ok {
		return false
	}
	b, ok := v.(bool)
	return ok && b
}

// fallbackTaskActionPermissions 在引擎详情缺失当前用户任务时，按任务状态与节点设计器权限补齐按钮位。
func fallbackTaskActionPermissions(task *gflowmodel.WfTask, nodeAP map[string]interface{}, instanceActive bool) map[string]interface{} {
	out := map[string]interface{}{}
	if task == nil {
		return out
	}
	switch strings.ToLower(strings.TrimSpace(task.Status)) {
	case string(enums.TaskStatusActive):
		out["approve"] = true
		out["reject"] = true
		if !designerDisabledPerm(nodeAP, "addComment") {
			out["addComment"] = true
		}
		if task.ClaimedAt != nil {
			out["unclaim"] = true
		}
		for _, k := range []string{"transfer", "return", "delegate", "addSign", "reduceSign", "urge", "uploadAttachment"} {
			if designerEnabledPerm(nodeAP, k) {
				out[k] = true
			}
		}
	case string(enums.TaskStatusPending):
		out["claim"] = true
	case string(enums.TaskStatusSuspended):
		if instanceActive && !designerDisabledPerm(nodeAP, "awaken") {
			out["awaken"] = true
		}
	}
	return out
}

func parseTaskVariablesSnapshot(raw *string) map[string]interface{} {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil
	}
	var out map[string]interface{}
	if err := json.Unmarshal([]byte(*raw), &out); err != nil {
		return nil
	}
	return out
}

// flowProxyAuditEnabled 流程高级设置 proxyAudit 缺省开启，仅显式 false 关闭。
func flowProxyAuditEnabled(def *FlowDefRow) bool {
	if def == nil || strings.TrimSpace(def.AdvancedJson) == "" {
		return true
	}
	var adv engine.AdvancedConfig
	if err := json.Unmarshal([]byte(def.AdvancedJson), &adv); err != nil {
		return true
	}
	return !designerDisabledPerm(adv.ActionPermissions, "proxyAudit")
}
