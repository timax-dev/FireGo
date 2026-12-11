package sys

import (
	"context"
	"testing"

	"hotgo/internal/service"
)

func TestDualPlaneAccessLogModules(t *testing.T) {
	config, err := service.SysConfig().GetLoadLog(context.Background())
	if err != nil {
		t.Fatalf("读取访问日志配置失败: %v", err)
	}
	for _, module := range []string{"platform", "tenant"} {
		found := false
		for _, configured := range config.Module {
			if configured == module {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("访问日志未覆盖双面模块 %s，代理审计将无法落库", module)
		}
	}
}
