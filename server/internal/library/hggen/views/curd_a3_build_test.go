package views

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"hotgo/internal/consts"
	"hotgo/internal/model/input/sysin"
)

// TestWriteAndImportSqlFileFailureKeepsFile A3-04：菜单 SQL 导入失败不得吞错或删除 SQL 文件。
func TestWriteAndImportSqlFileFailureKeepsFile(t *testing.T) {
	orig := importSQLForBuild
	defer func() { importSQLForBuild = orig }()
	importSQLForBuild = func(ctx context.Context, path string) error {
		return errors.New("mock import failure")
	}

	dir := t.TempDir()
	sqlPath := filepath.Join(dir, "demo_menu.sql")
	vi := &sysin.GenFile{
		Path:    sqlPath,
		Content: "SELECT 1;",
		Meth:    consts.GenCodesBuildMethCreate,
	}
	err := writeAndImportSqlFile(context.Background(), vi)
	var se *SideEffectError
	if !errors.As(err, &se) || se.Name != "menu_sql" || se.File != sqlPath {
		t.Fatalf("期望 SideEffectError(menu_sql, %s)，实际 %v", sqlPath, err)
	}
	content, readErr := os.ReadFile(sqlPath)
	if readErr != nil {
		t.Fatalf("导入失败后 SQL 文件必须保留: %v", readErr)
	}
	if string(content) != "SELECT 1;" {
		t.Fatalf("保留的 SQL 内容异常: %q", string(content))
	}

	// 跳过/忽略的文件不写盘、不导入
	vi.Meth = consts.GenCodesBuildMethSkip
	if err = writeAndImportSqlFile(context.Background(), vi); err != nil {
		t.Fatalf("skip 应无副作用: %v", err)
	}
}
