package migrate

import (
	"sort"
	"testing"
)

func TestCompareMigrationName(t *testing.T) {
	names := []string{
		"biz_kb_001_init_pgsql.sql",
		"biz_crm_002_add_owner_pgsql.sql",
		"p21_final_pgsql.sql",
		"p10_mid_pgsql.sql",
		"p9_guard_pgsql.sql",
		"biz_crm_001_init_pgsql.sql",
		"p2_columns_pgsql.sql",
		"p1_base_pgsql.sql",
	}
	sort.Slice(names, func(i, j int) bool { return compareMigrationName(names[i], names[j]) })
	want := []string{
		"p1_base_pgsql.sql",
		"p2_columns_pgsql.sql",
		"p9_guard_pgsql.sql",
		"p10_mid_pgsql.sql",
		"p21_final_pgsql.sql",
		"biz_crm_001_init_pgsql.sql",
		"biz_crm_002_add_owner_pgsql.sql",
		"biz_kb_001_init_pgsql.sql",
	}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("迁移排序错误：got=%v want=%v", names, want)
		}
	}

	if !compareMigrationName("p2_a_pgsql.sql", "p2_b_pgsql.sql") {
		t.Error("同编号底座脚本应按文件名升序")
	}
	if compareMigrationName("biz_crm_001_init_pgsql.sql", "p21_final_pgsql.sql") {
		t.Error("业务迁移不得早于任何底座迁移")
	}
	if compareMigrationName("p2_a_pgsql.sql", "p2_a_pgsql.sql") {
		t.Error("同名文件比较必须保持 false")
	}
}
