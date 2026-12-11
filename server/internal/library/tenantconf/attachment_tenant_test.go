// 附件读写租户隔离测试（实施清单 P3-5 验收，对应测试矩阵 T20e～T20l）
//
// 运行：server 目录下 go test ./internal/library/tenantconf/ -run TestTenantAttachment -v
//
// 放在本包（外部测试包）是因为写入钩子 SaveTenant 需要 service 层已注册，
// 而 hgorm 内部测试包导入 storager 会形成导入环。此处复用配置测试的 910 夹具。
// 物理文件落在 server/.temp 下，用完即删，不触碰真实附件数据。

package tenantconf_test

import (
	"bytes"
	"context"
	"fmt"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"hotgo/internal/consts"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/storager"
	"hotgo/internal/model"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
)

const attMd5Prefix = "p3att"

// attUploadFile 构造一个真实可读取的上传文件
func attUploadFile(t *testing.T, name string, content []byte) *ghttp.UploadFile {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fw, err := w.CreateFormFile("file", name)
	if err != nil {
		t.Fatalf("构造上传文件失败: %+v", err)
	}
	if _, err = fw.Write(content); err != nil {
		t.Fatalf("写入上传内容失败: %+v", err)
	}
	_ = w.Close()

	req, err := http.NewRequest("POST", "/", &buf)
	if err != nil {
		t.Fatalf("构造请求失败: %+v", err)
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	if err = req.ParseMultipartForm(1 << 20); err != nil {
		t.Fatalf("解析上传表单失败: %+v", err)
	}
	files := req.MultipartForm.File["file"]
	if len(files) == 0 {
		t.Fatal("上传表单中没有文件")
	}
	return &ghttp.UploadFile{FileHeader: files[0]}
}

// 最小合法 PNG，用于通过图片类型校验
var attPNG = []byte{
	0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a,
	0, 0, 0, 0x0d, 'I', 'H', 'D', 'R',
	0, 0, 0, 1, 0, 0, 0, 1, 8, 6, 0, 0, 0,
	0x1f, 0x15, 0xc4, 0x89,
	0, 0, 0, 0x0a, 'I', 'D', 'A', 'T',
	0x78, 0x9c, 0x63, 0, 1, 0, 0, 5, 0, 1,
	0x0d, 0x0a, 0x2d, 0xb4,
	0, 0, 0, 0, 'I', 'E', 'N', 'D', 0xae, 0x42, 0x60, 0x82,
}

func TestTenantAttachment(t *testing.T) {
	ctx := tcCtx()
	if !tcSeedReady(ctx) {
		t.Fatal("标准种子数据未就绪，跳过附件隔离基线")
	}
	if !tcFixtureFree(ctx) {
		t.Fatal("夹具 910 已被占用，跳过附件隔离基线")
	}
	if tcCount(ctx, "hg_sys_attachment", "name", attMd5Prefix+"a.png") != 0 ||
		tcCount(ctx, "hg_sys_attachment", "name", attMd5Prefix+"b.png") != 0 {
		t.Fatal("附件夹具已被占用，跳过以免污染现有数据")
	}

	// 物理文件落在 server/.temp 下，测试结束整体删除
	tempRoot := "../../../.temp"
	if err := os.MkdirAll(tempRoot, 0o755); err != nil {
		t.Fatalf("创建临时根目录失败: %+v", err)
	}
	dir, err := os.MkdirTemp(tempRoot, "p3att-")
	if err != nil {
		t.Fatalf("创建临时上传目录失败: %+v", err)
	}
	absDir, _ := filepath.Abs(dir)

	t.Cleanup(func() {
		bg := tcCtx()
		_, _ = g.DB().Model("hg_sys_attachment").Ctx(bg).WhereLike("name", attMd5Prefix+"%").Delete()
		_ = os.RemoveAll(absDir)
		tcCleanup(bg)
	})
	if err = tcSetup(ctx); err != nil {
		t.Fatalf("夹具创建失败: %+v", err)
	}

	// 上传配置仅在内存中改写，用例结束恢复
	savedCfg := storager.GetConfig()
	storager.SetConfig(&model.UploadConfig{
		Drive:     "local",
		LocalPath: absDir + string(os.PathSeparator),
		ImageSize: 10 << 20,
		ImageType: "png,jpg,jpeg,gif",
		FileSize:  10 << 20,
		FileType:  "png,jpg,jpeg,gif,txt",
	})
	t.Cleanup(func() { storager.SetConfig(savedCfg) })

	c := &tcChecker{t: t}
	aLeader := attWithModule(tcMustBind(t, "ameng(8)", tcTenantA))
	bLeader := attWithModule(tcMustBind(t, "p3_tenant_b(910)", tcTenantB))
	platform := attWithModule(tcMustBind(t, "admin(1)", 1))

	// ---------------- 上传写入带租户归属 ----------------
	rowA, err := storager.DoUpload(aLeader, "image", attUploadFile(t, attMd5Prefix+"a.png", attPNG))
	okA := err == nil && rowA != nil && rowA.TenantId == tcTenantA
	c.check("T20e 租户上传记录自动带本租户归属", okA, fmt.Sprintf("tenantId=%v err=%v", attTenantOf(rowA), err))
	if !okA {
		t.Fatalf("租户A 上传失败，后续断言无法进行: %+v", err)
	}

	c.check("T20f 上传物理路径按租户分目录", strings.Contains(rowA.Path, "tenant/8/"), rowA.Path)

	// ---------------- md5 秒传不跨租户命中 ----------------
	hitA, err := storager.HasFile(aLeader, rowA.Md5)
	c.check("T20g 本租户可命中自己的附件", err == nil && hitA != nil && hitA.Id == rowA.Id, fmt.Sprintf("err=%v", err))

	hitB, err := storager.HasFile(bLeader, rowA.Md5)
	c.check("T20h 其他租户 md5 不命中（跨租户附件隔离）", err == nil && hitB == nil, fmt.Sprintf("hit=%v err=%v", attTenantOf(hitB), err))

	hitP, err := storager.HasFile(platform, rowA.Md5)
	c.check("T20i 平台默认范围 md5 不跨租户命中附件(P0-03)", err == nil && hitP == nil,
		fmt.Sprintf("hit=%v err=%v", attTenantOf(hitP), err))

	opsView, errOps := service.SysAttachment().View(platform, &sysin.AttachmentViewInp{Id: rowA.Id})
	c.check("T20i2 平台超管运维视图可查看租户附件", errOps == nil && opsView != nil && opsView.Id == rowA.Id,
		fmt.Sprintf("err=%v", errOps))

	// ---------------- 同内容不同租户各自独立 ----------------
	rowB, err := storager.DoUpload(bLeader, "image", attUploadFile(t, attMd5Prefix+"b.png", attPNG))
	okB := err == nil && rowB != nil && rowB.TenantId == tcTenantB && rowB.Id != rowA.Id
	c.check("T20j 租户B 同内容上传独立成记录，不复用租户A", okB, fmt.Sprintf("tenantId=%v err=%v", attTenantOf(rowB), err))

	if okB {
		c.check("T20k 两租户物理路径互不重叠",
			strings.Contains(rowB.Path, "tenant/910/") && rowB.Path != rowA.Path, rowB.Path)
	}

	total := tcCount(ctx, "hg_sys_attachment", "md5", rowA.Md5)
	c.check("T20l 同 md5 两条记录分属不同租户", total == 2, fmt.Sprintf("total=%d want=2", total))

	t.Logf("P3-5 附件读写隔离断言：通过 %d，失败 %d", c.pass, c.fail)
}

// attWithModule 补齐请求模块，真实请求由路由中间件设置；
// 缺少时 app_id 为空会被 OmitEmptyData 丢弃并触发非空约束。
func attWithModule(ctx context.Context) context.Context {
	if mc := contexts.Get(ctx); mc != nil {
		mc.Module = consts.AppAdmin
	}
	return ctx
}

func attTenantOf(row *entity.SysAttachment) any {
	if row == nil {
		return nil
	}
	return row.TenantId
}
