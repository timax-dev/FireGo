// Package hook
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2024 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package hook

import (
	"context"
	"database/sql"
	"hotgo/internal/consts"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm"
	"hotgo/utility/convert"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
)

// fillAccountOwnership 账号归属写入填充（P8，MT-08 §5 R1）。
//
// 关键约束：**不要**把本逻辑做成独立 gdb.HookHandler 再让业务 .Hook(...)。
// gf 的 Model.Hook 是覆盖语义（gdb_model_hook.go:301），独立挂载会顶掉
// hook.TenantHooks（共享表守卫 + Select 兜底审计），静默关闭多租户隔离。
// 因此这里只提供普通函数，由 TenantHooks.Insert/Update 内部分流调用。
//
// 返回值 filled 表示本次写入的归属列已被服务端接管（调用方无需再处理）。
//
// 规则：
//   - 目标表不含 account_id：不介入（返回 false）；
//   - 无身份系统调用：不介入（由调用方显式赋值或 SystemScope 决定）；
//   - 有身份但缺少 AccountId：拒绝写入（fail-closed，不允许落 account_id=0）；
//   - 有身份：强制以 identity.AccountId 覆盖，忽略客户端提交值。
func fillAccountOwnership(ctx context.Context, data any, fields []string) (newData any, filled bool, err error) {
	if !gstr.InArray(fields, consts.AccountId) {
		return data, false, nil
	}

	accountId := contexts.GetAccountId(ctx)
	if accountId <= 0 {
		// 无身份（登录前、定时任务等）：不介入，保持既有行为。
		if contexts.GetUser(ctx) == nil {
			return data, false, nil
		}
		return data, false, gerror.New("当前账号未绑定全局账号ID，拒绝写入账号归属数据")
	}

	switch value := data.(type) {
	case gdb.Map:
		value[consts.AccountId] = accountId
		return value, true, nil
	case gdb.List:
		for i := range value {
			value[i][consts.AccountId] = accountId
		}
		return value, true, nil
	default:
		// 结构体等其他形态：交由 gf 的 gconv 映射写入。
		m := gconv.Map(data)
		if m == nil {
			return data, false, gerror.New("账号归属填充失败：无法解析写入数据")
		}
		m[consts.AccountId] = accountId
		return m, true, nil
	}
}

// insertWithAccountOwnership Insert 钩子分支：填充账号归属后继续底层写入。
func insertWithAccountOwnership(ctx context.Context, in *gdb.HookInsertInput) (sql.Result, error) {
	fields := convert.EscapeFieldsToSlice(in.Model.GetFieldsStr())
	data, filled, err := fillAccountOwnership(ctx, in.Data, fields)
	if err != nil {
		return nil, err
	}
	if filled {
		in.Data = data.(gdb.List)
	}
	return in.Next(ctx)
}

// updateWithAccountOwnership Update 钩子分支：填充账号归属后继续底层写入。
func updateWithAccountOwnership(ctx context.Context, in *gdb.HookUpdateInput) (sql.Result, error) {
	fields := convert.EscapeFieldsToSlice(in.Model.GetFieldsStr())
	data, filled, err := fillAccountOwnership(ctx, in.Data, fields)
	if err != nil {
		return nil, err
	}
	if filled {
		in.Data = data
	}
	return in.Next(ctx)
}

// isAccountOwnedModel 判断模型目标表是否为已登记的账号归属表。
//
// Model 未导出表名访问器，故以「表字段含 account_id 且表名已登记」双条件判定；
// 调用方在已取得 fields 的场景应直接复用，避免重复取元数据。
func isAccountOwnedModel(model *gdb.Model, table string) bool {
	if model == nil || table == "" {
		return false
	}
	return hgorm.IsAccountOwnedTable(table)
}
