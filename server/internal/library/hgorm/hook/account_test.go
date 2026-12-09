// Package hook
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2024 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package hook

import (
	"context"
	"testing"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/util/gconv"

	"hotgo/internal/consts"
	"hotgo/internal/model"
)

// TestFillAccountOwnership 账号归属填充的纯函数测试（不访问数据库）。
//
// 覆盖：服务端覆盖客户端值、无身份不介入、有身份无账号ID拒绝、非账号表不介入。
func TestFillAccountOwnership(t *testing.T) {
	ctxWith := func(accountId int64) context.Context {
		return context.WithValue(context.Background(), consts.ContextHTTPKey, &model.Context{
			User: &model.Identity{Id: 12, AccountId: accountId, TenantId: 8, DeptType: consts.DeptTypeTenant},
		})
	}
	accountFields := []string{"id", "account_id", "name"}

	t.Run("有身份时覆盖客户端提交值", func(t *testing.T) {
		// 客户端伪造 account_id=999，必须被服务端覆盖为身份账号
		data := gdb.Map{"account_id": 999, "name": "device"}
		got, filled, err := fillAccountOwnership(ctxWith(7), data, accountFields)
		if err != nil {
			t.Fatalf("意外错误: %+v", err)
		}
		if !filled {
			t.Fatal("账号表应被判定为已填充")
		}
		m := got.(gdb.Map)
		if m["account_id"] != int64(7) {
			t.Errorf("account_id = %v, want 7（必须忽略客户端伪造值）", m["account_id"])
		}
	})

	t.Run("gdb.List 批量同样覆盖", func(t *testing.T) {
		data := gdb.List{
			{"account_id": 1, "name": "a"},
			{"name": "b"},
		}
		got, filled, err := fillAccountOwnership(ctxWith(7), data, accountFields)
		if err != nil || !filled {
			t.Fatalf("filled=%v err=%+v", filled, err)
		}
		for i, row := range got.(gdb.List) {
			if row["account_id"] != int64(7) {
				t.Errorf("第 %d 行 account_id = %v, want 7", i, row["account_id"])
			}
		}
	})

	t.Run("结构体形态转 map 填充", func(t *testing.T) {
		type row struct {
			Name string `json:"name"`
		}
		got, filled, err := fillAccountOwnership(ctxWith(7), &row{Name: "x"}, accountFields)
		if err != nil || !filled {
			t.Fatalf("filled=%v err=%+v", filled, err)
		}
		m := got.(gdb.Map)
		if gconv.Int64(m["account_id"]) != 7 {
			t.Errorf("结构体填充 account_id = %v, want 7", m["account_id"])
		}
	})

	t.Run("无身份不介入", func(t *testing.T) {
		data := gdb.Map{"name": "system"}
		got, filled, err := fillAccountOwnership(context.Background(), data, accountFields)
		if err != nil {
			t.Fatalf("无身份不应报错: %+v", err)
		}
		if filled {
			t.Error("无身份系统调用不应被填充")
		}
		if _, ok := got.(gdb.Map)["account_id"]; ok {
			t.Error("无身份时不应写入 account_id")
		}
	})

	t.Run("有身份但缺账号ID必须拒绝", func(t *testing.T) {
		// 这是 fail-closed 关键：不允许退化为 account_id=0
		_, _, err := fillAccountOwnership(ctxWith(0), gdb.Map{"name": "x"}, accountFields)
		if err == nil {
			t.Error("有身份但 AccountId=0 时必须拒绝写入")
		}
	})

	t.Run("非账号表不介入", func(t *testing.T) {
		data := gdb.Map{"name": "x"}
		_, filled, err := fillAccountOwnership(ctxWith(7), data, []string{"id", "tenant_id", "name"})
		if err != nil || filled {
			t.Errorf("非账号表不应介入: filled=%v err=%+v", filled, err)
		}
	})
}

// TestAccountOwnedModelRouting 账号表判定：未登记表不得走账号填充路径。
func TestAccountOwnedModelRouting(t *testing.T) {
	if isAccountOwnedModel(nil, "any_table") {
		t.Error("nil model 不应判为账号表")
	}
	if isAccountOwnedModel(nil, "") {
		t.Error("空表名不应判为账号表")
	}
}
