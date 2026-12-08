// 迁移 checksum 中止测试（P0-09 验收，对应测试矩阵 MT-09）
//
// 运行：server 目录下 go test ./internal/library/migrate/ -run TestVerifyChecksum -v
//
// 直接验证 verifyChecksum 语义（无需数据库）：
//   - checksum 一致：放行；
//   - checksum 不一致：返回错误，且错误信息提示「已应用但内容已变更」「新增增量脚本」；
//   - 空文件名/空记录值的边界不 panic。
package migrate

import (
	"strings"
	"testing"
)

func TestVerifyChecksum(t *testing.T) {
	same := file{name: "p1_x_pgsql.sql", checksum: "abc123"}

	if err := verifyChecksum(same, "abc123"); err != nil {
		t.Fatalf("checksum 一致时应放行: %+v", err)
	}

	err := verifyChecksum(same, "different")
	if err == nil {
		t.Fatal("checksum 不一致时必须返回错误（中止启动）")
	}
	msg := err.Error()
	if !strings.Contains(msg, "内容已变更") {
		t.Errorf("错误信息应说明内容已变更，实际: %s", msg)
	}
	if !strings.Contains(msg, same.name) {
		t.Errorf("错误信息应包含脚本名 %s，实际: %s", same.name, msg)
	}
	if !strings.Contains(msg, "新增增量脚本") {
		t.Errorf("错误信息应提示新增增量脚本，实际: %s", msg)
	}

	// 边界：空记录值视为不一致（首次记录缺失时也应拒绝静默继续）
	if err := verifyChecksum(file{name: "x.sql", checksum: "h"}, ""); err == nil {
		t.Error("记录为空应与当前不一致，返回错误")
	}
}
