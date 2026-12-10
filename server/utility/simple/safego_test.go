package simple

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/i18n/gi18n"
	"github.com/gogf/gf/v2/net/gtrace"
	"github.com/gogf/gf/v2/os/gctx"

	"hotgo/internal/consts"
	"hotgo/internal/model"
)

func TestSafeGoDetachedPreservesValuesAndCancellationSemantics(t *testing.T) {
	parent := context.WithValue(context.Background(), safeGoTestKey{}, "request-value")
	parent = context.WithValue(parent, consts.ContextHTTPKey, &model.Context{Data: g.Map{"request.id": "req-1"}})
	parent = gi18n.WithLanguage(parent, "zh-CN")
	parent, err := gtrace.WithTraceID(parent, "0123456789abcdef0123456789abcdef")
	if err != nil {
		t.Fatalf("注入 traceID 失败: %v", err)
	}
	ctx, cancel := context.WithCancel(parent)
	cancel()

	valuesDone := make(chan error, 1)
	SafeGoDetached(ctx, func(detached context.Context) {
		if detached.Err() != nil {
			valuesDone <- detached.Err()
			return
		}
		if detached.Done() != nil {
			valuesDone <- errors.New("脱离后的 Done channel 应为 nil")
			return
		}
		if got := detached.Value(safeGoTestKey{}); got != "request-value" {
			valuesDone <- errors.New("脱离后普通 context value 丢失")
			return
		}
		if custom := detached.Value(consts.ContextHTTPKey).(*model.Context); custom.Data["request.id"] != "req-1" {
			valuesDone <- errors.New("脱离后 FireGo contexts 丢失")
			return
		}
		if gctx.CtxId(detached) != gctx.CtxId(parent) {
			valuesDone <- errors.New("脱离后 traceID 丢失")
			return
		}
		if gi18n.LanguageFromCtx(detached) != "zh-CN" {
			valuesDone <- errors.New("脱离后语言丢失")
			return
		}
		valuesDone <- nil
	})
	if err := waitSafeGoTest(t, valuesDone); err != nil {
		t.Fatal(err)
	}

	safeGoDone := make(chan error, 1)
	SafeGo(ctx, func(inherited context.Context) {
		safeGoDone <- inherited.Err()
	})
	if err := waitSafeGoTest(t, safeGoDone); !errors.Is(err, context.Canceled) {
		t.Fatalf("SafeGo 原语义应保留父级取消，实际为 %v", err)
	}
}

func TestSafeGoDetachedRecoversPanic(t *testing.T) {
	if os.Getenv("FIREGO_SAFEGO_TEST_PANIC") == "1" {
		SafeGoDetached(context.Background(), func(context.Context) {
			panic("detached panic recovered")
		})
		time.Sleep(200 * time.Millisecond)
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestSafeGoDetachedRecoversPanic$", "-test.v")
	cmd.Env = append(os.Environ(), "FIREGO_SAFEGO_TEST_PANIC=1")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("脱离协程 panic 未被 SafeGo 捕获: %v\n%s", err, output)
	}
}

type safeGoTestKey struct{}

func waitSafeGoTest(t *testing.T, done <-chan error) error {
	t.Helper()
	select {
	case err := <-done:
		return err
	case <-time.After(5 * time.Second):
		t.Fatal("等待 SafeGo 执行超时")
		return nil
	}
}
