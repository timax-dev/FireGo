// WebSocket 身份失效测试（P0-10 验收，对应测试矩阵 MT-10）
//
// 运行：server 目录下 go test ./internal/websocket/ -run TestRevalidateClient -v
//
// 通过可注入的 IdentityVerifier 验证「消息级身份重验」语义：
//   - 身份有效的连接：返回最新身份，消息可继续；
//   - 身份失效（账号停用/成员删除/租户到期）：返回错误，调用方应拒绝并关闭；
//   - 连接无身份：立即拒绝；
//   - 校验器返回 nil 身份：视为失效。
//
// 真实的端到端行为（失效后服务端关闭旧连接、重连后使用新身份）依赖真实 WS 握手与
// 数据库变更，由运维手册的断连演练与 P2 的账号版本失效用例共同覆盖。

package websocket

import (
	"context"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"

	"hotgo/internal/consts"
	"hotgo/internal/library/contexts"
	"hotgo/internal/model"
)

func newTestClient(user *model.Identity) *Client {
	return &Client{ID: "test", User: user}
}

func TestRevalidateClient(t *testing.T) {
	orig := identityVerifier
	t.Cleanup(func() { identityVerifier = orig })

	t.Run("无身份连接立即拒绝", func(t *testing.T) {
		identityVerifier = func(ctx context.Context, u *model.Identity) (*model.Identity, error) {
			t.Fatal("无身份时不应调用校验器")
			return u, nil
		}
		if _, err := revalidateClient(newTestClient(nil)); err == nil {
			t.Fatal("无身份连接应被拒绝")
		}
	})

	t.Run("身份有效返回最新身份", func(t *testing.T) {
		identityVerifier = func(ctx context.Context, u *model.Identity) (*model.Identity, error) {
			cp := *u
			cp.RoleKey = "tenant"
			return &cp, nil
		}
		latest, err := revalidateClient(newTestClient(&model.Identity{Id: 8}))
		if err != nil {
			t.Fatalf("有效身份不应报错: %+v", err)
		}
		if latest == nil || latest.RoleKey != "tenant" {
			t.Fatalf("应返回最新身份，got=%+v", latest)
		}
	})

	t.Run("账号停用等失效返回错误", func(t *testing.T) {
		identityVerifier = func(ctx context.Context, u *model.Identity) (*model.Identity, error) {
			return nil, gerror.New("账号已被禁用")
		}
		if _, err := revalidateClient(newTestClient(&model.Identity{Id: 8})); err == nil {
			t.Fatal("身份失效应返回错误，调用方将拒绝消息并关闭连接")
		}
	})

	t.Run("校验器返回 nil 身份视为失效", func(t *testing.T) {
		identityVerifier = func(ctx context.Context, u *model.Identity) (*model.Identity, error) {
			return nil, nil
		}
		if _, err := revalidateClient(newTestClient(&model.Identity{Id: 8})); err == nil {
			t.Fatal("nil 身份应视为失效")
		}
	})
}

// TestDefaultIdentityVerifierKeepsVersion 确认默认重验器会把账号/成员版本传给
// BindUserContext，避免返回身份版本归零导致 sameVersion 误判会话失效。
func TestDefaultIdentityVerifierKeepsVersion(t *testing.T) {
	origBinder := binder
	t.Cleanup(func() { binder = origBinder })

	binder = func(ctx context.Context, identity *model.Identity) error {
		contexts.SetUser(ctx, &model.Identity{
			AccountId:     identity.AccountId,
			Id:            identity.Id,
			App:           identity.App,
			LoginAt:       identity.LoginAt,
			AuthVersion:   identity.AuthVersion,
			MemberVersion: identity.MemberVersion,
		})
		return nil
	}

	user := &model.Identity{
		AccountId:     8,
		Id:            8,
		App:           consts.AppAdmin,
		AuthVersion:   1,
		MemberVersion: 0,
	}
	latest, err := defaultIdentityVerifier(context.Background(), user)
	if err != nil {
		t.Fatalf("默认重验器不应报错: %+v", err)
	}
	if latest == nil || latest.AccountId != 8 || latest.AuthVersion != 1 || latest.MemberVersion != 0 {
		t.Fatalf("重验结果应保留账号版本字段，got=%+v", latest)
	}
	if !sameVersion(user, latest) {
		t.Fatalf("版本一致的会话不应被误判失效: user=%+v latest=%+v", user, latest)
	}
}

// TestSetIdentityVerifierIgnoreNil 确认注入 nil 不会破坏默认校验器。
func TestSetIdentityVerifierIgnoreNil(t *testing.T) {
	orig := identityVerifier
	SetIdentityVerifier(nil)
	if identityVerifier == nil {
		t.Fatal("SetIdentityVerifier(nil) 不应置空校验器")
	}
	identityVerifier = orig
}
