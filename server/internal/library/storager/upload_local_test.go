package storager

import (
	"crypto/md5"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// TestMergePartFile 分片合并测试（G-06 测试卫生）
//
// 原实现依赖仓库中不存在的 1.zip，必然失败；且比对时误用源哈希（hash 而非 hash2），
// 使断言恒成立、形同虚设。现改为自包含：在 t.TempDir() 内生成确定性内容，
// 切分后合并并比对真实哈希，覆盖数值序、末片不足、空文件与错误路径。
//
// 运行：server 目录下 go test ./internal/library/storager/ -run TestMergePartFile -v

// mergeSrcBytes 生成确定性内容，逐字节变化以便分片顺序错误必然导致哈希不一致。
func mergeSrcBytes(size int) []byte {
	b := make([]byte, size)
	for i := range b {
		b[i] = byte(i % 251)
	}
	return b
}

func mergeMD5(b []byte) string {
	sum := md5.Sum(b)
	return fmt.Sprintf("%x", sum)
}

// mergeRun 把 src 按 chunkSize 切分写入临时目录后合并，返回合并结果内容。
// createOrder 指定分片的创建顺序（用于验证合并只依赖文件名数值序，与创建顺序无关）。
func mergeRun(t *testing.T, src []byte, chunkSize int, createOrder []int) []byte {
	t.Helper()
	base := t.TempDir()
	srcDir := filepath.Join(base, "parts")
	if err := os.MkdirAll(srcDir, 0o755); err != nil {
		t.Fatalf("建分片目录失败: %v", err)
	}

	total := len(src)
	chunks := total / chunkSize
	if total%chunkSize != 0 {
		chunks++
	}
	if chunks == 0 {
		chunks = 1 // 空文件也产出一个空分片
	}

	order := createOrder
	if order == nil {
		order = make([]int, chunks)
		for i := range order {
			order[i] = i
		}
	}

	for _, j := range order {
		start := j * chunkSize
		end := start + chunkSize
		if end > total {
			end = total
		}
		var part []byte
		if start < total {
			part = src[start:end]
		}
		if err := os.WriteFile(filepath.Join(srcDir, fmt.Sprintf("%d", j+1)), part, 0o644); err != nil {
			t.Fatalf("写分片 %d 失败: %v", j+1, err)
		}
	}

	dst := filepath.Join(base, "merged.bin")
	if err := MergePartFile(srcDir, dst); err != nil {
		t.Fatalf("MergePartFile 失败: %v", err)
	}
	got, err := os.ReadFile(dst)
	if err != nil {
		t.Fatalf("读合并结果失败: %v", err)
	}
	return got
}

func TestMergePartFile(t *testing.T) {
	pass, fail := 0, 0
	check := func(name string, ok bool, detail string) {
		if ok {
			pass++
			t.Logf("  [PASS] %s  %s", name, detail)
		} else {
			fail++
			t.Errorf("  [FAIL] %s  %s", name, detail)
		}
	}

	// H01 单分片
	src := mergeSrcBytes(1024)
	got := mergeRun(t, src, 4096, nil)
	check("H01 单分片合并内容一致", mergeMD5(got) == mergeMD5(src), fmt.Sprintf("size=%d", len(got)))

	// H02 多分片整除
	src = mergeSrcBytes(4096)
	got = mergeRun(t, src, 1024, nil)
	check("H02 多分片整除合并一致", mergeMD5(got) == mergeMD5(src), fmt.Sprintf("size=%d", len(got)))

	// H03 末片不足一个分片
	src = mergeSrcBytes(4096 + 777)
	got = mergeRun(t, src, 1024, nil)
	check("H03 末片不足时合并一致", mergeMD5(got) == mergeMD5(src), fmt.Sprintf("size=%d", len(got)))

	// H04 分片数>9：数值序而非字典序（字典序会把 10 排到 2 之前）
	src = mergeSrcBytes(12 * 64)
	got = mergeRun(t, src, 64, nil)
	check("H04 12分片按数值序合并一致", mergeMD5(got) == mergeMD5(src), fmt.Sprintf("size=%d", len(got)))

	// H05 乱序创建仍按数值序合并
	src = mergeSrcBytes(12 * 64)
	scrambled := []int{10, 2, 11, 0, 5, 1, 9, 3, 7, 4, 8, 6}
	got = mergeRun(t, src, 64, scrambled)
	check("H05 乱序创建仍按数值序合并", mergeMD5(got) == mergeMD5(src), fmt.Sprintf("size=%d", len(got)))

	// H06 空文件
	got = mergeRun(t, []byte{}, 1024, nil)
	check("H06 空文件合并结果为空", len(got) == 0, fmt.Sprintf("size=%d", len(got)))

	// H07 合并结果字节数与源一致（独立于哈希的长度校验）
	src = mergeSrcBytes(9999)
	got = mergeRun(t, src, 1000, nil)
	check("H07 合并字节数与源一致", len(got) == len(src), fmt.Sprintf("got=%d want=%d", len(got), len(src)))

	// H08 源目录不存在应返回错误而非静默成功
	err := MergePartFile(filepath.Join(t.TempDir(), "not-exist"), filepath.Join(t.TempDir(), "out.bin"))
	check("H08 源目录不存在返回错误", err != nil, fmt.Sprintf("err=%v", err))

	if fail > 0 {
		t.Errorf("分片合并断言失败 %d 项（通过 %d 项）", fail, pass)
	}
}
