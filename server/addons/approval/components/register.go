// Package components 封装 gflow-engine 组件注册，避免业务层直接依赖第三方包。
package components

import (
	"github.com/rulego/gflow-engine/components"
	"github.com/rulego/gflow-engine/service"
)

// RegisterFromEngineWithEngine 注册全部 BPM 节点组件（幂等）。
func RegisterFromEngineWithEngine(engine service.WorkflowEngine) error {
	return components.RegisterFromEngine(engine)
}
