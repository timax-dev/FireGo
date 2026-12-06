// Package hgorm
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package hgorm

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"hotgo/utility/convert"
)

// TenantConfig 多租户运行期开关
// 配置缺失时按安全默认值处理：隔离与审计开启，审计仅告警不阻断。
type TenantConfig struct {
	Enable         bool // 多租户总开关，关闭后回滚为单租户行为
	AuditSelect    bool // Select 兜底审计开关
	BlockOnMissing bool // 审计发现缺失租户条件时是否阻断（默认仅告警）
}

// defaultTenantConfig 安全默认值：宁可多过滤，不可漏隔离
func defaultTenantConfig() TenantConfig {
	return TenantConfig{
		Enable:         true,
		AuditSelect:    true,
		BlockOnMissing: false,
	}
}

// GetTenantConfig 读取多租户开关
// 仅覆盖配置中显式出现的键，未配置项保留安全默认值。
func GetTenantConfig(ctx context.Context) TenantConfig {
	c := defaultTenantConfig()
	v, err := g.Cfg().Get(ctx, "multiTenant")
	if err != nil {
		g.Log().Errorf(ctx, "读取 multiTenant 配置失败，按安全默认值处理: %+v", err)
		return c
	}
	if v != nil && !v.IsNil() {
		if err = v.Scan(&c); err != nil {
			g.Log().Errorf(ctx, "解析 multiTenant 配置失败，按安全默认值处理: %+v", err)
			return defaultTenantConfig()
		}
	}
	return c
}

// TableFieldsSafe 安全获取模型主表的字段名集合
// gdb.Model.GetFieldsStr() 内部依赖 TableFields()，元数据缺失时会直接 panic，
// 这里统一 recover 转为错误，由调用方按 fail-closed 处理，避免异常场景放行全量数据。
// 同时兼容 MySQL 反引号与 PostgreSQL 双引号两种字段转义。
func TableFieldsSafe(m *gdb.Model) (fields []string, err error) {
	defer func() {
		if r := recover(); r != nil {
			fields = nil
			err = gerror.Newf("表字段元数据不可用: %v", r)
		}
	}()
	fields = convert.EscapeFieldsToSlice(m.GetFieldsStr())
	return
}
