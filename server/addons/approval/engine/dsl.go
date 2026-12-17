// Package engine 审批中心对 gflow-engine 的适配层（完全隔离在 addons/approval 内部）。
package engine

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	gflowmodel "github.com/rulego/gflow-engine/model"
	gflowservice "github.com/rulego/gflow-engine/service"

	"hotgo/addons/approval/consts"
)

// NodeSpec 前端友好的审批环节描述（1.0 线性模型，编译为 gflow-engine 规则链 JSON DSL）。
type NodeSpec struct {
	NodeKey      string  `json:"nodeKey"      dc:"节点唯一标识"`
	Name         string  `json:"name"         dc:"节点名称"`
	SignMode     int     `json:"signMode"     dc:"审批方式：1或签 2会签"`
	ApproverType string  `json:"approverType" dc:"审批人类型：user/role"`
	UserIds      []int64 `json:"userIds"      dc:"指定审批人成员ID列表"`
	RoleIds      []int64 `json:"roleIds"      dc:"指定审批人角色ID列表"`
}

// ==================== 2.0 树形设计器模型 ====================

// FlowTree 树形流程设计器源 JSON。
type FlowTree struct {
	Nodes []*TreeNode `json:"nodes"`
}

// TreeNode 树形节点：start/approver/cc/conditionGroup。
type TreeNode struct {
	Id                string              `json:"id"`
	Type              string              `json:"type"` // start / approver / cc / conditionGroup
	Name              string              `json:"name"`
	Description       string              `json:"description,omitempty"`
	Approver          *ApproverNodeConfig `json:"approver,omitempty"`
	CC                *CCNodeConfig       `json:"cc,omitempty"`
	Nodes             []*TreeNode         `json:"nodes,omitempty"`
	Branches          []*ConditionBranch  `json:"branches,omitempty"`
	Timeout           *TimeoutSpec        `json:"timeout,omitempty"`
	ActionPermissions map[string]bool     `json:"actionPermissions,omitempty"`
	FormPermissions   map[string]string   `json:"formPermissions,omitempty"`
}

// ApproverNodeConfig 审批节点配置。
type ApproverNodeConfig struct {
	Type                string        `json:"type"`
	UserIds             []string      `json:"userIds,omitempty"`
	RoleIds             []string      `json:"roleIds,omitempty"`
	DeptIds             []string      `json:"deptIds,omitempty"`
	Levels              int           `json:"levels,omitempty"`
	Expression          string        `json:"expression,omitempty"`
	ApproveMode         string        `json:"approveMode,omitempty"`
	VoteRule            *VoteRuleSpec `json:"voteRule,omitempty"`
	SelfApproval        string        `json:"selfApproval,omitempty"`
	EmptyApproverPolicy string        `json:"emptyApproverPolicy,omitempty"`
	RejectStrategy      string        `json:"rejectStrategy,omitempty"`
	RejectTarget        string        `json:"rejectTarget,omitempty"`
	Timeout             *TimeoutSpec  `json:"timeout,omitempty"`
}

// VoteRuleSpec 票签阈值。
type VoteRuleSpec struct {
	Type  string  `json:"type"`
	Value float64 `json:"value,omitempty"`
}

// TimeoutSpec 超时策略。
type TimeoutSpec struct {
	DueInMinutes int    `json:"dueInMinutes"`
	Action       string `json:"action"`
}

// CCNodeConfig 抄送节点配置。
type CCNodeConfig struct {
	UserIds []string `json:"userIds"`
}

// ConditionBranch 条件分支。
type ConditionBranch struct {
	Key        string      `json:"key"`
	Name       string      `json:"name"`
	Expression string      `json:"expression"`
	IsDefault  bool        `json:"isDefault"`
	Nodes      []*TreeNode `json:"nodes"`
}

// BizBindingConfig 流程绑定的外部业务模块配置（外部业务免表单模式使用）。
type BizBindingConfig struct {
	BizType     string `json:"bizType,omitempty"`
	AddonName   string `json:"addonName,omitempty"`
	ModuleLabel string `json:"moduleLabel,omitempty"`
}

// AdvancedConfig 流程级高级设置（对应 ruleChain.additionalInfo）。
type AdvancedConfig struct {
	StarterScope      map[string]interface{} `json:"starterScope,omitempty"`
	ActionPermissions map[string]interface{} `json:"actionPermissions,omitempty"`
	BizBinding        *BizBindingConfig      `json:"bizBinding,omitempty"`
}

// PreviewNode 审批流程实时预览节点。
type PreviewNode struct {
	NodeId       string   `json:"nodeId"`
	NodeName     string   `json:"nodeName"`
	NodeType     string   `json:"nodeType"` // approver / cc / conditionGroup
	BranchKey    string   `json:"branchKey,omitempty"`
	BranchName   string   `json:"branchName,omitempty"`
	Expression   string   `json:"expression,omitempty"`
	Matched      bool     `json:"matched,omitempty"`
	ApproverType string   `json:"approverType,omitempty"`
	ApproveMode  string   `json:"approveMode,omitempty"`
	Approvers    []string `json:"approvers,omitempty"`
	Summary      string   `json:"summary,omitempty"`
}

// NormalizeNodes 规范化节点列表并校验合法性（1.0 兼容）。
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
			cp.ApproverType = consts.ApproverTypeUser
		}
		switch cp.ApproverType {
		case consts.ApproverTypeUser:
			if len(cp.UserIds) == 0 {
				return nil, gerror.Newf("审批环节「%s」至少需要指定一名审批人", cp.Name)
			}
		case consts.ApproverTypeRole:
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

type dslRuleChain struct {
	ID             string                 `json:"id"`
	Name           string                 `json:"name"`
	Root           bool                   `json:"root"`
	DebugMode      bool                   `json:"debugMode"`
	AdditionalInfo map[string]interface{} `json:"additionalInfo"`
}
type dslNode struct {
	ID             string                 `json:"id"`
	Type           string                 `json:"type"`
	Name           string                 `json:"name"`
	DebugMode      bool                   `json:"debugMode,omitempty"`
	Configuration  map[string]interface{} `json:"configuration,omitempty"`
	AdditionalInfo map[string]interface{} `json:"additionalInfo,omitempty"`
}
type dslConnection struct {
	FromID string `json:"fromId"`
	ToID   string `json:"toId"`
	Type   string `json:"type"`
}
type dslMetadata struct {
	FirstNodeIndex int             `json:"firstNodeIndex"`
	Nodes          []dslNode       `json:"nodes"`
	Connections    []dslConnection `json:"connections"`
}
type dslDefinition struct {
	RuleChain dslRuleChain `json:"ruleChain"`
	Metadata  dslMetadata  `json:"metadata"`
}

// CompileNodes 将审批环节数组确定性编译为 gflow-engine 规则链 JSON DSL（1.0 兼容）。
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

	dslNodes := make([]dslNode, 0, len(normalized)+2)
	conns := make([]dslConnection, 0, len(normalized)+1)
	dslNodes = append(dslNodes, dslNode{ID: "node_start", Type: "startTask", Name: "发起"})
	prev := "node_start"
	for _, spec := range normalized {
		approver := map[string]interface{}{"type": spec.ApproverType}
		if spec.ApproverType == consts.ApproverTypeRole {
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
		approveMode := consts.ApproveModeAny
		if spec.SignMode == consts.ApprovalSignModeAll {
			approveMode = consts.ApproveModeAll
		}
		dslNodes = append(dslNodes, dslNode{
			ID:        spec.NodeKey,
			Type:      "userTask",
			Name:      spec.Name,
			DebugMode: false,
			Configuration: map[string]interface{}{
				"approver":    approver,
				"approveMode": approveMode,
				"reject":      map[string]interface{}{"strategy": consts.RejectStrategyTerminate},
			},
		})
		conns = append(conns, dslConnection{FromID: prev, ToID: spec.NodeKey, Type: "Success"})
		prev = spec.NodeKey
	}
	dslNodes = append(dslNodes, dslNode{ID: "end", Type: "end", Name: "结束"})
	conns = append(conns, dslConnection{FromID: prev, ToID: "end", Type: "Success"})

	def := dslDefinition{
		RuleChain: dslRuleChain{
			ID:        flowKey,
			Name:      flowName,
			Root:      true,
			DebugMode: false,
			AdditionalInfo: map[string]interface{}{
				"description": description,
			},
		},
		Metadata: dslMetadata{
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

// ParseTree 解析树形流程设计器 JSON。
func ParseTree(treeJSON string) (*FlowTree, error) {
	if strings.TrimSpace(treeJSON) == "" || strings.TrimSpace(treeJSON) == "{}" {
		return nil, gerror.New("树形流程配置不能为空")
	}
	var tree FlowTree
	if err := json.Unmarshal([]byte(treeJSON), &tree); err != nil {
		return nil, gerror.Wrap(err, "解析树形流程配置失败")
	}
	if len(tree.Nodes) == 0 {
		return nil, gerror.New("树形流程至少需要一个节点")
	}
	return &tree, nil
}

type treeCompiler struct {
	nodes []dslNode
	conns []dslConnection
	ids   map[string]bool
	order []string
}

func (c *treeCompiler) registerID(id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return gerror.New("流程节点缺少唯一标识")
	}
	if c.ids[id] {
		return gerror.Newf("流程节点标识重复：%s", id)
	}
	c.ids[id] = true
	return nil
}

// compileList 编译顺序节点列表并连接到 nextID；返回列表入口节点 ID。
func (c *treeCompiler) compileList(nodes []*TreeNode, nextID string) (string, error) {
	if len(nodes) == 0 {
		return nextID, nil
	}
	// 先编译子列表（从后向前），以便连接下游 nextID。
	next := nextID
	entries := make([]string, len(nodes))
	for i := len(nodes) - 1; i >= 0; i-- {
		entry, err := c.compileNode(nodes[i], next)
		if err != nil {
			return "", err
		}
		entries[i] = entry
		next = entry
	}
	return entries[0], nil
}

func (c *treeCompiler) compileNode(n *TreeNode, nextID string) (string, error) {
	if n == nil {
		return "", gerror.New("流程节点不能为空")
	}
	typ := strings.TrimSpace(n.Type)
	// start 节点仅作为设计器占位，实际统一由 node_start 承载。
	if typ == "start" {
		return c.compileList(n.Nodes, nextID)
	}
	if err := c.registerID(strings.TrimSpace(n.Id)); err != nil {
		return "", err
	}
	nodeID := strings.TrimSpace(n.Id)
	name := strings.TrimSpace(n.Name)
	if name == "" {
		name = nodeID
	}
	switch typ {
	case "approver":
		if n.Approver == nil {
			return "", gerror.Newf("审批节点「%s」缺少审批人配置", name)
		}
		cfg, err := buildApproverConfig(n)
		if err != nil {
			return "", err
		}
		act := defaultApproverActionPermissions()
		for k, v := range n.ActionPermissions {
			act[k] = v
		}
		fp := map[string]interface{}{}
		for k, v := range n.FormPermissions {
			fp[k] = v
		}
		ai := map[string]interface{}{
			"description":       n.Description,
			"actionPermissions": act,
			"formPermissions":   fp,
		}
		c.nodes = append(c.nodes, dslNode{
			ID: nodeID, Type: "userTask", Name: name, DebugMode: false,
			Configuration: cfg, AdditionalInfo: ai,
		})
		c.order = append(c.order, nodeID)
		if len(n.Nodes) > 0 {
			childEntry, err := c.compileList(n.Nodes, nextID)
			if err != nil {
				return "", err
			}
			c.conns = append(c.conns, dslConnection{FromID: nodeID, ToID: childEntry, Type: "Success"})
		} else {
			c.conns = append(c.conns, dslConnection{FromID: nodeID, ToID: nextID, Type: "Success"})
		}
		return nodeID, nil
	case "cc":
		if n.CC == nil || len(cleanStrings(n.CC.UserIds)) == 0 {
			return "", gerror.Newf("抄送节点「%s」至少需要配置一名抄送人", name)
		}
		c.nodes = append(c.nodes, dslNode{
			ID: nodeID, Type: "ccTask", Name: name, DebugMode: false,
			Configuration:  map[string]interface{}{"ccUserIds": cleanStrings(n.CC.UserIds)},
			AdditionalInfo: map[string]interface{}{"description": n.Description},
		})
		c.order = append(c.order, nodeID)
		if len(n.Nodes) > 0 {
			childEntry, err := c.compileList(n.Nodes, nextID)
			if err != nil {
				return "", err
			}
			c.conns = append(c.conns, dslConnection{FromID: nodeID, ToID: childEntry, Type: "Success"})
		} else {
			c.conns = append(c.conns, dslConnection{FromID: nodeID, ToID: nextID, Type: "Success"})
		}
		return nodeID, nil
	case "conditionGroup":
		if len(n.Branches) == 0 {
			return "", gerror.Newf("条件分支「%s」至少需要一个分支", name)
		}
		cases := make([]map[string]interface{}, 0, len(n.Branches))
		type branchRoute struct {
			key   string
			entry string
			isDef bool
		}
		routes := make([]branchRoute, 0, len(n.Branches))
		hasDefault := false
		afterID := nextID
		if len(n.Nodes) > 0 {
			var cerr error
			afterID, cerr = c.compileList(n.Nodes, nextID)
			if cerr != nil {
				return "", cerr
			}
		}
		for i, br := range n.Branches {
			if br == nil {
				return "", gerror.Newf("条件分支「%s」第 %d 个分支不能为空", name, i+1)
			}
			key := strings.TrimSpace(br.Key)
			if key == "" {
				key = fmt.Sprintf("branch_%d", i+1)
			}
			entry, err := c.compileList(br.Nodes, afterID)
			if err != nil {
				return "", err
			}
			if br.IsDefault {
				if hasDefault {
					return "", gerror.Newf("条件分支「%s」只能配置一个默认分支", name)
				}
				hasDefault = true
			} else {
				expr := strings.TrimSpace(br.Expression)
				if expr == "" {
					return "", gerror.Newf("条件分支「%s」分支「%s」缺少条件表达式", name, br.Name)
				}
				cases = append(cases, map[string]interface{}{"case": expr, "then": key})
			}
			routes = append(routes, branchRoute{key: key, entry: entry, isDef: br.IsDefault})
		}
		c.nodes = append(c.nodes, dslNode{
			ID: nodeID, Type: "switch", Name: name, DebugMode: false,
			Configuration:  map[string]interface{}{"cases": cases},
			AdditionalInfo: map[string]interface{}{"description": n.Description},
		})
		c.order = append(c.order, nodeID)
		for _, rt := range routes {
			connType := rt.key
			if rt.isDef {
				connType = "Default"
			}
			if rt.entry != "" {
				c.conns = append(c.conns, dslConnection{FromID: nodeID, ToID: rt.entry, Type: connType})
			}
		}
		if !hasDefault {
			// 未配置默认分支时显式兜底到后续节点，避免非穷尽条件卡死。
			if afterID != "" {
				c.conns = append(c.conns, dslConnection{FromID: nodeID, ToID: afterID, Type: "Default"})
			}
		}
		return nodeID, nil
	default:
		return "", gerror.Newf("不支持的流程节点类型：%s", typ)
	}
}

func buildApproverConfig(n *TreeNode) (map[string]interface{}, error) {
	a := n.Approver
	name := strings.TrimSpace(n.Name)
	typ := strings.TrimSpace(a.Type)
	if typ == "" {
		typ = consts.ApproverTypeUser
	}
	switch typ {
	case consts.ApproverTypeUser:
		if len(cleanStrings(a.UserIds)) == 0 {
			return nil, gerror.Newf("审批节点「%s」至少需要指定一名审批人", name)
		}
	case consts.ApproverTypeRole:
		if len(cleanStrings(a.RoleIds)) == 0 {
			return nil, gerror.Newf("审批节点「%s」至少需要指定一个审批角色", name)
		}
	case consts.ApproverTypeDept:
		if len(cleanStrings(a.DeptIds)) == 0 {
			return nil, gerror.Newf("审批节点「%s」至少需要指定一个审批部门", name)
		}
	case consts.ApproverTypeManager, consts.ApproverTypeMultiLevelManager:
		if a.Levels == 0 {
			a.Levels = 1
		}
		if a.Levels < -1 || a.Levels > 20 {
			return nil, gerror.Newf("审批节点「%s」主管层级不合法：%d", name, a.Levels)
		}
	case consts.ApproverTypeInitiatorSelect:
		// gflow-engine v1.4.1 的 initiatorSelect 要求 expression 非空（模板按流程变量求值审批人ID列表）。
		// 兼容历史空配置：默认从 msg.approverId/approverIds 读取发起人提交时选择的审批人。
		if strings.TrimSpace(a.Expression) == "" {
			a.Expression = "${msg.approverId}"
		}
	case consts.ApproverTypeInitiatorSelf:
	default:
		return nil, gerror.Newf("审批节点「%s」审批人类型不合法：%s", name, typ)
	}
	approver := map[string]interface{}{
		"type":       typ,
		"userIds":    cleanStrings(a.UserIds),
		"roleIds":    cleanStrings(a.RoleIds),
		"deptIds":    cleanStrings(a.DeptIds),
		"levels":     a.Levels,
		"expression": strings.TrimSpace(a.Expression),
	}
	approveMode := strings.TrimSpace(a.ApproveMode)
	if approveMode == "" {
		approveMode = consts.ApproveModeSingle
	}
	switch approveMode {
	case consts.ApproveModeSingle, consts.ApproveModeAny, consts.ApproveModeAll,
		consts.ApproveModeSequential, consts.ApproveModeVote:
	default:
		return nil, gerror.Newf("审批节点「%s」审批方式不合法：%s", name, approveMode)
	}
	selfApproval := strings.TrimSpace(a.SelfApproval)
	if selfApproval == "" {
		selfApproval = consts.SelfApprovalNone
	}
	switch selfApproval {
	case consts.SelfApprovalNone, consts.SelfApprovalSkip, consts.SelfApprovalAutoApprove,
		consts.SelfApprovalDelegateToManager, consts.SelfApprovalDelegateToDeptManager:
	default:
		return nil, gerror.Newf("审批节点「%s」自审策略不合法：%s", name, selfApproval)
	}
	emptyPolicy := strings.TrimSpace(a.EmptyApproverPolicy)
	if emptyPolicy == "" {
		emptyPolicy = consts.EmptyPolicyTenantAdmin
	}
	switch emptyPolicy {
	case consts.EmptyPolicyTenantAdmin, consts.EmptyPolicyAutoApprove, consts.EmptyPolicyPark:
	default:
		return nil, gerror.Newf("审批节点「%s」空审批人策略不合法：%s", name, emptyPolicy)
	}
	rejectStrategy := strings.TrimSpace(a.RejectStrategy)
	if rejectStrategy == "" {
		rejectStrategy = consts.RejectStrategyTerminate
	}
	rejectTarget := strings.TrimSpace(a.RejectTarget)
	switch rejectStrategy {
	case consts.RejectStrategyTerminate, consts.RejectStrategyToStarter, consts.RejectStrategyToPrev:
	case consts.RejectStrategyToNode:
		if rejectTarget == "" {
			return nil, gerror.Newf("审批节点「%s」驳回策略为退回指定节点时必须配置目标节点", name)
		}
	default:
		return nil, gerror.Newf("审批节点「%s」驳回策略不合法：%s", name, rejectStrategy)
	}
	cfg := map[string]interface{}{
		"approver":            approver,
		"approveMode":         approveMode,
		"selfApproval":        selfApproval,
		"emptyApproverPolicy": emptyPolicy,
		"reject": map[string]interface{}{
			"strategy": rejectStrategy,
			"target":   rejectTarget,
		},
	}
	if approveMode == consts.ApproveModeVote {
		vr := a.VoteRule
		if vr == nil {
			vr = &VoteRuleSpec{Type: "majority"}
		}
		vt := strings.TrimSpace(vr.Type)
		if vt == "" {
			vt = "majority"
		}
		cfg["voteRule"] = map[string]interface{}{"type": vt, "value": vr.Value}
	}
	timeout := a.Timeout
	if timeout == nil {
		timeout = n.Timeout
	}
	if timeout != nil {
		if timeout.DueInMinutes <= 0 {
			return nil, gerror.Newf("审批节点「%s」超时时长必须大于0", name)
		}
		act := strings.TrimSpace(timeout.Action)
		if act == "" {
			act = "remind"
		}
		switch act {
		case "remind", "autoReject":
		case "autoApprove", "autoPass":
			// 兼容外部口径 autoPass，统一写入 gflow-engine 支持的 autoApprove。
			act = "autoApprove"
		default:
			return nil, gerror.Newf("审批节点「%s」超时动作不合法：%s", name, act)
		}
		cfg["timeout"] = map[string]interface{}{"dueInMinutes": timeout.DueInMinutes, "action": act}
	}
	return cfg, nil
}

func defaultApproverActionPermissions() map[string]bool {
	return map[string]bool{
		"addComment": true, "transfer": true, "delegate": true, "return": true,
		"addSign": true, "reduceSign": true, "urge": true, "uploadAttachment": true,
	}
}

func cleanStrings(in []string) []string {
	out := make([]string, 0, len(in))
	for _, s := range in {
		v := strings.TrimSpace(s)
		if v != "" {
			out = append(out, v)
		}
	}
	return out
}

// CompileTree 将树形流程设计器 JSON + 高级设置 + 表单 Schema 编译为 gflow-engine 规则链 DSL。
func CompileTree(flowKey, flowName, description, treeJSON, advancedJSON, formSchemaJSON, formKey string) (string, error) {
	if strings.TrimSpace(flowKey) == "" {
		return "", gerror.New("流程标识不能为空")
	}
	if strings.TrimSpace(flowName) == "" {
		flowName = flowKey
	}
	tree, err := ParseTree(treeJSON)
	if err != nil {
		return "", err
	}
	// 先编译主体节点：先插入结束节点占位，再编译列表。
	c := &treeCompiler{ids: map[string]bool{"node_start": true, "end": true}}
	entry, err := c.compileList(tree.Nodes, "end")
	if err != nil {
		return "", err
	}
	if entry == "" || entry == "end" {
		return "", gerror.New("树形流程至少需要配置一个审批节点")
	}
	approverCount := 0
	for _, n := range c.nodes {
		if n.Type == "userTask" {
			approverCount++
		}
	}
	if approverCount == 0 {
		return "", gerror.New("树形流程至少需要一个审批节点")
	}
	start := dslNode{ID: "node_start", Type: "startTask", Name: "发起", DebugMode: false}
	end := dslNode{ID: "end", Type: "end", Name: "结束", DebugMode: false}
	nodes := make([]dslNode, 0, len(c.nodes)+2)
	nodes = append(nodes, start)
	nodes = append(nodes, c.nodes...)
	nodes = append(nodes, end)
	conns := make([]dslConnection, 0, len(c.conns)+1)
	conns = append(conns, dslConnection{FromID: "node_start", ToID: entry, Type: "Success"})
	conns = append(conns, c.conns...)

	additional := map[string]interface{}{"description": description}
	var adv AdvancedConfig
	if strings.TrimSpace(advancedJSON) != "" && strings.TrimSpace(advancedJSON) != "{}" {
		if err := json.Unmarshal([]byte(advancedJSON), &adv); err != nil {
			return "", gerror.Wrap(err, "解析流程高级设置失败")
		}
	}
	if adv.StarterScope != nil {
		additional["starterScope"] = adv.StarterScope
	} else {
		additional["starterScope"] = map[string]interface{}{"type": "all"}
	}
	if adv.ActionPermissions != nil {
		additional["actionPermissions"] = adv.ActionPermissions
	} else {
		additional["actionPermissions"] = map[string]interface{}{
			"withdraw": true, "suspend": true, "urge": true, "terminate": true,
			"resubmit": true, "recall": true, "recallWindowDays": 7, "proxyAudit": true,
		}
	}
	if strings.TrimSpace(formKey) != "" {
		additional["formKey"] = formKey
	}
	if strings.TrimSpace(formSchemaJSON) != "" && strings.TrimSpace(formSchemaJSON) != "[]" && strings.TrimSpace(formSchemaJSON) != "{}" {
		var formVal interface{}
		if err := json.Unmarshal([]byte(formSchemaJSON), &formVal); err != nil {
			return "", gerror.Wrap(err, "解析表单 Schema 失败")
		}
		additional["form"] = formVal
	}
	def := dslDefinition{
		RuleChain: dslRuleChain{
			ID: flowKey, Name: flowName, Root: true, DebugMode: false,
			AdditionalInfo: additional,
		},
		Metadata: dslMetadata{FirstNodeIndex: 0, Nodes: nodes, Connections: conns},
	}
	raw, err := json.Marshal(def)
	if err != nil {
		return "", gerror.Wrap(err, "编译审批流 DSL 失败")
	}
	return string(raw), nil
}

// ValidateDSL 校验 gflow-engine 规则链 JSON DSL 合法性，并调用引擎原生配置/表达式校验。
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
	proc := &gflowmodel.WfProcess{DefinitionJSON: dsl}
	chain, err := proc.ToRuleChain()
	if err != nil {
		return gerror.Wrap(err, "流程 DSL 结构非法")
	}
	if issues := gflowservice.ValidateChainExpressions(chain); len(issues) > 0 {
		return gerror.Newf("流程 DSL 条件表达式非法：%s", gflowservice.FormatConditionIssues(issues))
	}
	if issues := gflowservice.ValidateChainConfigurations(chain); len(issues) > 0 {
		return gerror.Newf("流程 DSL 节点配置非法：%s", gflowservice.FormatConfigIssues(issues))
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

// TreeFirstApproverNodeName 读取树形配置中的首个审批节点名称。
func TreeFirstApproverNodeName(treeJSON string) string {
	tree, err := ParseTree(treeJSON)
	if err != nil {
		return ""
	}
	var walk func([]*TreeNode) string
	walk = func(nodes []*TreeNode) string {
		for _, n := range nodes {
			if n == nil {
				continue
			}
			if n.Type == "approver" {
				return n.Name
			}
			if n.Type == "conditionGroup" {
				for _, br := range n.Branches {
					if br != nil {
						if name := walk(br.Nodes); name != "" {
							return name
						}
					}
				}
				continue
			}
			if name := walk(n.Nodes); name != "" {
				return name
			}
		}
		return ""
	}
	return walk(tree.Nodes)
}

// TreeApproverNodes 返回树形配置中按声明顺序排列的审批节点快照（用于预览）。
func TreeApproverNodes(treeJSON string) []*TreeNode {
	tree, err := ParseTree(treeJSON)
	if err != nil {
		return nil
	}
	out := make([]*TreeNode, 0)
	var walk func([]*TreeNode)
	walk = func(nodes []*TreeNode) {
		for _, n := range nodes {
			if n == nil {
				continue
			}
			if n.Type == "approver" {
				out = append(out, n)
			}
			if n.Type == "conditionGroup" {
				for _, br := range n.Branches {
					if br != nil {
						walk(br.Nodes)
					}
				}
				continue
			}
			walk(n.Nodes)
		}
	}
	walk(tree.Nodes)
	return out
}

// PreviewBranch 条件分支预览项（全部分支 + 命中标记）。
type PreviewBranch struct {
	Key        string
	Name       string
	Expression string
	IsDefault  bool
	Matched    bool
	Nodes      []*PreviewNode
}

func approverPreviewNode(n *TreeNode) *PreviewNode {
	pn := &PreviewNode{NodeId: n.Id, NodeName: n.Name, NodeType: "approver"}
	if n.Approver != nil {
		pn.ApproverType = n.Approver.Type
		pn.ApproveMode = n.Approver.ApproveMode
		if pn.ApproveMode == "" {
			pn.ApproveMode = consts.ApproveModeSingle
		}
		ids := append([]string{}, n.Approver.UserIds...)
		ids = append(ids, n.Approver.RoleIds...)
		ids = append(ids, n.Approver.DeptIds...)
		pn.Approvers = ids
		pn.Summary = approverSummary(n.Approver)
	}
	return pn
}

func ccPreviewNode(n *TreeNode) *PreviewNode {
	pn := &PreviewNode{NodeId: n.Id, NodeName: n.Name, NodeType: "cc"}
	if n.CC != nil {
		pn.Approvers = append([]string{}, n.CC.UserIds...)
		pn.Summary = fmt.Sprintf("抄送 %s", strings.Join(n.CC.UserIds, "、"))
	}
	return pn
}

func matchedBranchIndex(branches []*ConditionBranch, variables map[string]interface{}) int {
	matchedBranch := -1
	defaultIdx := -1
	for i, br := range branches {
		if br == nil {
			continue
		}
		if br.IsDefault {
			defaultIdx = i
			continue
		}
		if matchedBranch < 0 && evalConditionExpr(br.Expression, variables) {
			matchedBranch = i
		}
	}
	if matchedBranch < 0 {
		matchedBranch = defaultIdx
	}
	return matchedBranch
}

// collectPreviewNodes 收集节点列表在给定表单变量下的预览链路（条件分支仅展开命中分支）。
func collectPreviewNodes(nodes []*TreeNode, variables map[string]interface{}) []*PreviewNode {
	out := make([]*PreviewNode, 0)
	var walk func([]*TreeNode)
	walk = func(list []*TreeNode) {
		for _, n := range list {
			if n == nil {
				continue
			}
			switch n.Type {
			case "start":
				walk(n.Nodes)
			case "approver":
				out = append(out, approverPreviewNode(n))
				walk(n.Nodes)
			case "cc":
				out = append(out, ccPreviewNode(n))
				walk(n.Nodes)
			case "conditionGroup":
				matched := matchedBranchIndex(n.Branches, variables)
				pn := &PreviewNode{NodeId: n.Id, NodeName: n.Name, NodeType: "conditionGroup"}
				if matched >= 0 && matched < len(n.Branches) && n.Branches[matched] != nil {
					br := n.Branches[matched]
					pn.BranchKey = br.Key
					pn.BranchName = br.Name
					pn.Expression = br.Expression
					pn.Matched = true
				}
				out = append(out, pn)
				if matched >= 0 && matched < len(n.Branches) && n.Branches[matched] != nil {
					walk(n.Branches[matched].Nodes)
				}
				walk(n.Nodes)
			}
		}
	}
	walk(nodes)
	return out
}

// PreviewFlowPathWithBranches 依据表单变量模拟评估条件分支，返回命中链路与全部分支命中状态。
func PreviewFlowPathWithBranches(treeJSON string, variables map[string]interface{}) ([]*PreviewNode, []*PreviewBranch, error) {
	tree, err := ParseTree(treeJSON)
	if err != nil {
		return nil, nil, err
	}
	out := make([]*PreviewNode, 0)
	branches := make([]*PreviewBranch, 0)
	var walk func([]*TreeNode)
	walk = func(nodes []*TreeNode) {
		for _, n := range nodes {
			if n == nil {
				continue
			}
			switch n.Type {
			case "start":
				walk(n.Nodes)
			case "approver":
				out = append(out, approverPreviewNode(n))
				walk(n.Nodes)
			case "cc":
				out = append(out, ccPreviewNode(n))
				walk(n.Nodes)
			case "conditionGroup":
				matchedBranch := matchedBranchIndex(n.Branches, variables)
				pn := &PreviewNode{NodeId: n.Id, NodeName: n.Name, NodeType: "conditionGroup"}
				if matchedBranch >= 0 && matchedBranch < len(n.Branches) && n.Branches[matchedBranch] != nil {
					br := n.Branches[matchedBranch]
					pn.BranchKey = br.Key
					pn.BranchName = br.Name
					pn.Expression = br.Expression
					pn.Matched = true
				}
				out = append(out, pn)
				for i, br := range n.Branches {
					if br == nil {
						continue
					}
					branches = append(branches, &PreviewBranch{
						Key:        br.Key,
						Name:       br.Name,
						Expression: br.Expression,
						IsDefault:  br.IsDefault,
						Matched:    i == matchedBranch,
						Nodes:      collectPreviewNodes(br.Nodes, variables),
					})
				}
				if matchedBranch >= 0 && matchedBranch < len(n.Branches) && n.Branches[matchedBranch] != nil {
					walk(n.Branches[matchedBranch].Nodes)
				}
				walk(n.Nodes)
			}
		}
	}
	walk(tree.Nodes)
	return out, branches, nil
}

// PreviewFlowPath 依据表单变量模拟评估条件分支，返回审批链路预览（向后兼容）。
func PreviewFlowPath(treeJSON string, variables map[string]interface{}) ([]*PreviewNode, error) {
	nodes, _, err := PreviewFlowPathWithBranches(treeJSON, variables)
	if err != nil {
		return nil, err
	}
	return nodes, nil
}

func approverSummary(a *ApproverNodeConfig) string {
	if a == nil {
		return ""
	}
	switch a.Type {
	case consts.ApproverTypeUser:
		return fmt.Sprintf("指定成员(%s)", strings.Join(a.UserIds, "、"))
	case consts.ApproverTypeRole:
		return fmt.Sprintf("指定角色(%s)", strings.Join(a.RoleIds, "、"))
	case consts.ApproverTypeDept:
		return fmt.Sprintf("指定部门(%s)", strings.Join(a.DeptIds, "、"))
	case consts.ApproverTypeManager:
		return fmt.Sprintf("直接主管(%d级)", maxInt(a.Levels, 1))
	case consts.ApproverTypeMultiLevelManager:
		return fmt.Sprintf("多级主管(%d级)", a.Levels)
	case consts.ApproverTypeInitiatorSelect:
		return "发起人自选"
	case consts.ApproverTypeInitiatorSelf:
		return "发起人自己"
	}
	return a.Type
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// evalConditionExpr 轻量条件表达式求值：支持 && / ||、括号、比较运算与 msg.xxx 变量。
func evalConditionExpr(expr string, vars map[string]interface{}) bool {
	e := strings.TrimSpace(expr)
	if e == "" {
		return false
	}
	e = strings.TrimSpace(stripOuterParens(e))
	// 顶层 || 优先（短路）。
	if parts := splitTopLevel(e, "||"); len(parts) > 1 {
		for _, p := range parts {
			if evalConditionExpr(p, vars) {
				return true
			}
		}
		return false
	}
	// 顶层 &&。
	if parts := splitTopLevel(e, "&&"); len(parts) > 1 {
		for _, p := range parts {
			if !evalConditionExpr(p, vars) {
				return false
			}
		}
		return true
	}
	// 比较运算（跳过单/双引号包裹的字符串字面量，避免 'a<=b' 误切分）
	for _, op := range []string{"<=", ">=", "==", "!=", "<", ">"} {
		if idx := indexTopLevelOp(e, op); idx > 0 {
			left := strings.TrimSpace(e[:idx])
			right := strings.TrimSpace(e[idx+len(op):])
			lv := evalValue(left, vars)
			rv := evalValue(right, vars)
			return compareValues(lv, rv, op)
		}
	}
	v := evalValue(e, vars)
	return truthy(v)
}

func stripOuterParens(s string) string {
	for len(s) >= 2 && s[0] == '(' && s[len(s)-1] == ')' {
		depth := 0
		enclosed := true
		for i := 0; i < len(s); i++ {
			switch s[i] {
			case '(':
				depth++
			case ')':
				depth--
				if depth == 0 && i < len(s)-1 {
					enclosed = false
				}
			}
			if !enclosed {
				break
			}
		}
		if !enclosed || depth != 0 {
			break
		}
		s = strings.TrimSpace(s[1 : len(s)-1])
	}
	return s
}

func splitTopLevel(s, sep string) []string {
	parts := make([]string, 0, 2)
	depth := 0
	start := 0
	var quote byte
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if quote != 0 {
			if ch == '\\' && i+1 < len(s) {
				i++
				continue
			}
			if ch == quote {
				quote = 0
			}
			continue
		}
		switch ch {
		case '\'', '"':
			quote = ch
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		default:
			if depth == 0 && strings.HasPrefix(s[i:], sep) {
				parts = append(parts, s[start:i])
				i += len(sep) - 1
				start = i + 1
			}
		}
	}
	parts = append(parts, s[start:])
	if len(parts) == 1 && strings.TrimSpace(parts[0]) == strings.TrimSpace(s) && sep == ")" {
		return nil
	}
	return parts
}

func indexTopLevelOp(s, op string) int {
	depth := 0
	var quote byte
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if quote != 0 {
			if ch == '\\' && i+1 < len(s) {
				i++
				continue
			}
			if ch == quote {
				quote = 0
			}
			continue
		}
		switch ch {
		case '\'', '"':
			quote = ch
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		default:
			if depth == 0 && strings.HasPrefix(s[i:], op) {
				return i
			}
		}
	}
	return -1
}

func evalValue(token string, vars map[string]interface{}) interface{} {
	t := strings.TrimSpace(token)
	if strings.HasPrefix(t, "msg.") {
		key := strings.TrimPrefix(t, "msg.")
		// 支持 msg.a.b 逐层读取
		var cur interface{} = vars
		for _, seg := range strings.Split(key, ".") {
			m, ok := cur.(map[string]interface{})
			if !ok {
				return nil
			}
			cur, ok = m[seg]
			if !ok {
				return nil
			}
		}
		return cur
	}
	if (strings.HasPrefix(t, "'") && strings.HasSuffix(t, "'")) || (strings.HasPrefix(t, "\"") && strings.HasSuffix(t, "\"")) {
		if len(t) >= 2 {
			return t[1 : len(t)-1]
		}
	}
	if t == "true" {
		return true
	}
	if t == "false" {
		return false
	}
	if f, err := strconv.ParseFloat(t, 64); err == nil {
		return f
	}
	return t
}

func toFloat(v interface{}) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case float32:
		return float64(x), true
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	case json.Number:
		f, err := x.Float64()
		return f, err == nil
	case string:
		f, err := strconv.ParseFloat(strings.TrimSpace(x), 64)
		return f, err == nil
	}
	return 0, false
}

func compareValues(lv, rv interface{}, op string) bool {
	// 任一侧为 nil 时绝不能按 "<nil>" 做字典序比较（防止未填金额误命中 > / >= 高额分支）。
	if lv == nil || rv == nil {
		switch op {
		case "==":
			return lv == nil && rv == nil
		case "!=":
			return !(lv == nil && rv == nil)
		default:
			return false
		}
	}
	if lf, ok := toFloat(lv); ok {
		if rf, ok := toFloat(rv); ok {
			switch op {
			case "<":
				return lf < rf
			case "<=":
				return lf <= rf
			case ">":
				return lf > rf
			case ">=":
				return lf >= rf
			case "==":
				return lf == rf
			case "!=":
				return lf != rf
			}
		}
	}
	ls := fmt.Sprintf("%v", lv)
	rs := fmt.Sprintf("%v", rv)
	switch op {
	case "==":
		return ls == rs
	case "!=":
		return ls != rs
	case "<":
		return ls < rs
	case "<=":
		return ls <= rs
	case ">":
		return ls > rs
	case ">=":
		return ls >= rs
	}
	return false
}

func truthy(v interface{}) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case string:
		return x != "" && x != "false" && x != "0"
	default:
		if f, ok := toFloat(v); ok {
			return f != 0
		}
	}
	return true
}

// SortStringsUnique 去重排序工具（测试/预览辅助）。
func SortStringsUnique(in []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for _, s := range in {
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}
