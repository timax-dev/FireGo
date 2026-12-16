// Package engine 审批中心对 gflow-engine 的适配层（完全隔离在 addons/approval 内部）。
package engine

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"hotgo/addons/approval/consts"
)

// NodeSpec 前端友好的审批环节描述（编译为 gflow-engine 规则链 JSON DSL）。
type NodeSpec struct {
	NodeKey      string  `json:"nodeKey"      dc:"节点唯一标识"`
	Name         string  `json:"name"         dc:"节点名称"`
	SignMode     int     `json:"signMode"     dc:"审批方式：1或签 2会签"`
	ApproverType string  `json:"approverType" dc:"审批人类型：user/role"`
	UserIds      []int64 `json:"userIds"      dc:"指定审批人成员ID列表"`
	RoleIds      []int64 `json:"roleIds"      dc:"指定审批人角色ID列表"`
}

// NormalizeNodes 规范化节点列表并校验合法性。
func NormalizeNodes(nodes []*NodeSpec) ([]*NodeSpec, error) {
	if len(nodes) == 0 {
		return nil, gerror.New("至少需要配置一个审批环节")
	}
	out := make([]*NodeSpec, 0, len(nodes))
	seen := map[string]bool{}
	for i, node := range nodes {
		if node == nil {
			return nil, gerror.Newf("第 %d 个审批环节不能为空", i+1)
		}
		cp := *node
		cp.Name = strings.TrimSpace(cp.Name)
		if cp.Name == "" {
			return nil, gerror.Newf("第 %d 个审批环节名称不能为空", i+1)
		}
		if cp.NodeKey == "" {
			cp.NodeKey = fmt.Sprintf("node_%d", i+1)
		}
		if seen[cp.NodeKey] {
			return nil, gerror.Newf("审批环节标识重复：%s", cp.NodeKey)
		}
		seen[cp.NodeKey] = true
		if cp.SignMode == 0 {
			cp.SignMode = consts.ApprovalSignModeAny
		}
		if cp.SignMode != consts.ApprovalSignModeAny && cp.SignMode != consts.ApprovalSignModeAll {
			return nil, gerror.Newf("第 %d 个审批环节审批方式不合法：%d", i+1, cp.SignMode)
		}
		if cp.ApproverType == "" {
			cp.ApproverType = "user"
		}
		switch cp.ApproverType {
		case "user":
			if len(cp.UserIds) == 0 {
				return nil, gerror.Newf("审批环节「%s」至少需要指定一名审批人", cp.Name)
			}
		case "role":
			if len(cp.RoleIds) == 0 {
				return nil, gerror.Newf("审批环节「%s」至少需要指定一个审批角色", cp.Name)
			}
		default:
			return nil, gerror.Newf("审批环节「%s」审批人类型不合法：%s", cp.Name, cp.ApproverType)
		}
		out = append(out, &cp)
	}
	return out, nil
}

// CompileNodes 将审批环节数组确定性编译为 gflow-engine 规则链 JSON DSL。
func CompileNodes(flowKey, flowName, description string, nodes []*NodeSpec) (dsl string, normalized []*NodeSpec, err error) {
	if strings.TrimSpace(flowKey) == "" {
		return "", nil, gerror.New("流程标识不能为空")
	}
	if strings.TrimSpace(flowName) == "" {
		flowName = flowKey
	}
	normalized, err = NormalizeNodes(nodes)
	if err != nil {
		return "", nil, err
	}

	type ruleChain struct {
		ID             string                 `json:"id"`
		Name           string                 `json:"name"`
		Root           bool                   `json:"root"`
		DebugMode      bool                   `json:"debugMode"`
		AdditionalInfo map[string]interface{} `json:"additionalInfo"`
	}
	type node struct {
		ID             string                 `json:"id"`
		Type           string                 `json:"type"`
		Name           string                 `json:"name"`
		DebugMode      bool                   `json:"debugMode,omitempty"`
		Configuration  map[string]interface{} `json:"configuration,omitempty"`
		AdditionalInfo map[string]interface{} `json:"additionalInfo,omitempty"`
	}
	type connection struct {
		FromID string `json:"fromId"`
		ToID   string `json:"toId"`
		Type   string `json:"type"`
	}
	type metadata struct {
		FirstNodeIndex int          `json:"firstNodeIndex"`
		Nodes          []node       `json:"nodes"`
		Connections    []connection `json:"connections"`
	}
	type definition struct {
		RuleChain ruleChain `json:"ruleChain"`
		Metadata  metadata  `json:"metadata"`
	}

	dslNodes := make([]node, 0, len(normalized)+2)
	conns := make([]connection, 0, len(normalized)+1)
	dslNodes = append(dslNodes, node{ID: "node_start", Type: "startTask", Name: "发起"})
	prev := "node_start"
	for _, spec := range normalized {
		approver := map[string]interface{}{"type": spec.ApproverType}
		if spec.ApproverType == "role" {
			ids := make([]string, 0, len(spec.RoleIds))
			for _, id := range spec.RoleIds {
				ids = append(ids, fmt.Sprintf("%d", id))
			}
			approver["roleIds"] = ids
		} else {
			ids := make([]string, 0, len(spec.UserIds))
			for _, id := range spec.UserIds {
				ids = append(ids, fmt.Sprintf("%d", id))
			}
			approver["userIds"] = ids
		}
		approveMode := "any"
		if spec.SignMode == consts.ApprovalSignModeAll {
			approveMode = "all"
		}
		dslNodes = append(dslNodes, node{
			ID:        spec.NodeKey,
			Type:      "userTask",
			Name:      spec.Name,
			DebugMode: false,
			Configuration: map[string]interface{}{
				"approver":    approver,
				"approveMode": approveMode,
				"reject":      map[string]interface{}{"strategy": "terminate"},
			},
		})
		conns = append(conns, connection{FromID: prev, ToID: spec.NodeKey, Type: "Success"})
		prev = spec.NodeKey
	}
	dslNodes = append(dslNodes, node{ID: "end", Type: "end", Name: "结束"})
	conns = append(conns, connection{FromID: prev, ToID: "end", Type: "Success"})

	def := definition{
		RuleChain: ruleChain{
			ID:        flowKey,
			Name:      flowName,
			Root:      true,
			DebugMode: false,
			AdditionalInfo: map[string]interface{}{
				"description": description,
			},
		},
		Metadata: metadata{
			FirstNodeIndex: 0,
			Nodes:          dslNodes,
			Connections:    conns,
		},
	}
	raw, err := json.Marshal(def)
	if err != nil {
		return "", nil, gerror.Wrap(err, "编译审批流 DSL 失败")
	}
	return string(raw), normalized, nil
}

// ValidateDSL 校验 gflow-engine 规则链 JSON DSL 的最小合法性。
func ValidateDSL(dsl string) error {
	if strings.TrimSpace(dsl) == "" {
		return gerror.New("流程 DSL 不能为空")
	}
	var doc struct {
		RuleChain struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"ruleChain"`
		Metadata struct {
			Nodes []struct {
				ID   string `json:"id"`
				Type string `json:"type"`
				Name string `json:"name"`
			} `json:"nodes"`
			Connections []struct {
				FromID string `json:"fromId"`
				ToID   string `json:"toId"`
				Type   string `json:"type"`
			} `json:"connections"`
		} `json:"metadata"`
	}
	if err := json.Unmarshal([]byte(dsl), &doc); err != nil {
		return gerror.Wrap(err, "流程 DSL 不是合法 JSON")
	}
	if strings.TrimSpace(doc.RuleChain.ID) == "" {
		return gerror.New("流程 DSL 缺少 ruleChain.id")
	}
	if len(doc.Metadata.Nodes) == 0 {
		return gerror.New("流程 DSL 至少需要一个节点")
	}
	nodeIds := map[string]bool{}
	hasUserTask := false
	for _, n := range doc.Metadata.Nodes {
		if n.ID == "" {
			return gerror.New("流程 DSL 存在空节点ID")
		}
		if nodeIds[n.ID] {
			return gerror.Newf("流程 DSL 节点ID重复：%s", n.ID)
		}
		nodeIds[n.ID] = true
		if n.Type == "userTask" {
			hasUserTask = true
		}
	}
	if !hasUserTask {
		return gerror.New("流程 DSL 至少需要一个 userTask 审批节点")
	}
	for _, c := range doc.Metadata.Connections {
		if !nodeIds[c.FromID] || !nodeIds[c.ToID] {
			return gerror.Newf("流程 DSL 连线引用了不存在的节点：%s -> %s", c.FromID, c.ToID)
		}
	}
	return nil
}

// ParseNodes 从 nodes_json 解析审批环节数组。
func ParseNodes(nodesJSON string) ([]*NodeSpec, error) {
	if strings.TrimSpace(nodesJSON) == "" {
		return nil, gerror.New("审批环节配置不能为空")
	}
	var nodes []*NodeSpec
	if err := json.Unmarshal([]byte(nodesJSON), &nodes); err != nil {
		return nil, gerror.Wrap(err, "解析审批环节配置失败")
	}
	return NormalizeNodes(nodes)
}

// MarshalNodes 序列化审批环节数组。
func MarshalNodes(nodes []*NodeSpec) (string, error) {
	raw, err := json.Marshal(nodes)
	if err != nil {
		return "", gerror.Wrap(err, "序列化审批环节配置失败")
	}
	return string(raw), nil
}
