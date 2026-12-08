// AssertAffected 写操作影响行数校验的单元测试。
//
// 运行：server 目录下 go test ./internal/library/hgorm/ -run TestAssertAffected -v
//
// 背景：项目所有业务查询都经 handler.Model 带租户过滤，「操作他租户的数据」会命中 0 行。
// 但 gf 的 Update/Delete 在 0 行时仍返回 nil error，接口于是对越权操作返回「操作成功」；
// 个别接口（成员状态变更）后续还会用裸 ID 继续双写，把假成功升级为真实越权。
//
// AssertAffected 是所有按 id 写操作的统一出口：affected != 1 即报错。
// 本测试锁定它在 0 行、1 行、多行、nil 结果下的行为。

package hgorm_test

import (
	"database/sql"
	"testing"

	"hotgo/internal/library/hgorm"
)

// fakeResult 实现 sql.Result，用于构造不同的影响行数。
type fakeResult struct {
	rows int64
	err  error
}

func (f fakeResult) LastInsertId() (int64, error) { return 0, nil }
func (f fakeResult) RowsAffected() (int64, error) { return f.rows, f.err }

func TestAssertAffected(t *testing.T) {
	var pass, fail int
	check := func(name string, ok bool, detail string) {
		if ok {
			pass++
			t.Logf("  [PASS] %-52s %s", name, detail)
			return
		}
		fail++
		t.Errorf("  [FAIL] %-52s %s", name, detail)
	}

	msg := "数据不存在或无权操作"

	// 影响 1 行：正常，不报错
	check("A01 影响 1 行通过", hgorm.AssertAffected(fakeResult{rows: 1}, msg) == nil, "")

	// 影响 0 行：越权/并发删除，必须报错
	err0 := hgorm.AssertAffected(fakeResult{rows: 0}, msg)
	check("A02 影响 0 行被拒", err0 != nil && err0.Error() == msg, errString(err0))

	// 影响多行：不是「按 id 更新」的预期，同样报错（防止误用全表更新）
	errN := hgorm.AssertAffected(fakeResult{rows: 3}, msg)
	check("A03 影响多行被拒", errN != nil, errString(errN))

	// nil 结果（驱动未返回）：视为失败
	errNil := hgorm.AssertAffected(nil, msg)
	check("A04 nil 结果被拒", errNil != nil, errString(errNil))

	// RowsAffected 返回错误：包装后上抛，不当成功
	errE := hgorm.AssertAffected(fakeResult{rows: 1, err: sql.ErrConnDone}, msg)
	check("A05 取行数出错被拒", errE != nil, errString(errE))

	t.Logf("AssertAffected：PASS=%d FAIL=%d", pass, fail)
}

func aaErrString(err error) string {
	if err == nil {
		return "<nil>"
	}
	return err.Error()
}
