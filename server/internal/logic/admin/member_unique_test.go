// 用户名/手机号全局唯一错误翻译测试（G-05 验收，决策 D1）
//
// 运行：server 目录下 go test ./internal/logic/admin/ -run TestTranslateMemberUnique -v
//
// translateMemberUniqueErr 为包内函数，故用内部测试包直接验证，无需连库。
// 覆盖两种方言的重复键报文、非唯一性错误的原样透传，以及 nil 安全。

package admin

import (
	"errors"
	"strings"
	"testing"
)

func TestTranslateMemberUniqueErr(t *testing.T) {
	cases := []struct {
		name    string
		raw     error
		wantHit bool   // 是否应被翻译
		wantSub string // 翻译后应包含的关键字
	}{
		{
			name:    "U13 PG用户名重复键翻译为友好提示",
			raw:     errors.New(`pq: duplicate key value violates unique constraint "uk_admin_member_username"`),
			wantHit: true,
			wantSub: "用户名已被使用",
		},
		{
			name:    "U14 MySQL用户名重复键翻译为友好提示",
			raw:     errors.New("Error 1062: Duplicate entry 'admin' for key 'hg_admin_member.uk_admin_member_username'"),
			wantHit: true,
			wantSub: "用户名已被使用",
		},
		{
			name:    "U15 PG手机号重复键翻译为友好提示",
			raw:     errors.New(`pq: duplicate key value violates unique constraint "uk_admin_member_mobile"`),
			wantHit: true,
			wantSub: "手机号已被使用",
		},
		{
			name:    "U16 MySQL手机号重复键翻译为友好提示",
			raw:     errors.New("Error 1062: Duplicate entry '15303830571' for key 'hg_admin_member.uk_admin_member_mobile'"),
			wantHit: true,
			wantSub: "手机号已被使用",
		},
		{
			name:    "U17 非唯一性错误原样透传",
			raw:     errors.New("pq: connection reset by peer"),
			wantHit: false,
		},
		{
			name:    "U18 其他表唯一约束不误翻译",
			raw:     errors.New(`pq: duplicate key value violates unique constraint "uk_admin_dept_name"`),
			wantHit: false,
		},
	}

	fail := 0
	for _, cs := range cases {
		got := translateMemberUniqueErr(cs.raw)
		hit := got != cs.raw
		ok := hit == cs.wantHit
		if ok && cs.wantHit {
			ok = strings.Contains(got.Error(), cs.wantSub)
		}
		if ok {
			t.Logf("  [PASS] %s", cs.name)
		} else {
			fail++
			t.Errorf("  [FAIL] %s hit=%v want=%v got=%v", cs.name, hit, cs.wantHit, got)
		}
	}

	// nil 安全：不得把 nil 变成非 nil 错误
	if translateMemberUniqueErr(nil) != nil {
		fail++
		t.Errorf("  [FAIL] U19 nil输入应返回nil")
	} else {
		t.Logf("  [PASS] U19 nil输入返回nil")
	}

	if fail > 0 {
		t.Errorf("错误翻译断言失败 %d 项", fail)
	}
}
