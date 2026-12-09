package hggen_test

import (
	"os"
	"testing"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/gfile"

	"hotgo/internal/library/hggen"
	"hotgo/internal/model/input/sysin"

	_ "hotgo/internal/logic/admin"
	_ "hotgo/internal/logic/sys"
)

func TestP8Regen(t *testing.T) {
	root := gfile.Pwd()
	for !gfile.Exists(gfile.Join(root, "go.mod")) {
		parent := gfile.Dir(root)
		if parent == root {
			t.Fatal("未找到 go.mod")
		}
		root = parent
	}
	old := gfile.Pwd()
	_ = os.Chdir(root)
	t.Cleanup(func() { _ = os.Chdir(old) })

	ctx := gctx.New()
	hggen.InIt(ctx)

	opt, _ := gjson.EncodeString(map[string]any{
		"headOps":    []string{"add", "batchDel", "export"},
		"columnOps":  []string{"edit", "del", "view", "status", "check"},
		"autoOps":    []string{"runService", "forcedCover"},
		"join":       []any{},
		"menu":       map[string]any{"pid": int64(2366), "icon": "MenuOutlined", "sort": 10},
		"tree":       map[string]any{"titleColumn": nil, "styleType": 1},
		"funcDict":   map[string]any{"valueColumn": nil, "labelColumn": nil},
		"presetStep": map[string]any{"formGridCols": 1},
		"dataScope":  "tenant",
	})
	in := &sysin.GenCodesBuildInp{}
	in.GenType = 10
	in.GenTemplate = 0
	in.VarName = "MtGoods"
	in.DbName = "default"
	in.TableName = "hg_test_mt_goods"
	in.TableComment = "多租户商品"
	in.DaoName = "TestMtGoods"
	in.Options = gjson.New(opt)

	if err := hggen.Build(ctx, in); err != nil {
		t.Fatalf("Build 失败: %+v", err)
	}
	t.Log("重建完成")
}
