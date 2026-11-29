package xctx

import (
	"context"
	"testing"
)

func TestRequestId_RoundTrip(t *testing.T) {
	ctx := WithRequestId(context.Background(), "9f2c8a")
	if got := RequestId(ctx); got != "9f2c8a" {
		t.Fatalf("RequestId = %q, want 9f2c8a", got)
	}
}

func TestRequestId_Missing(t *testing.T) {
	if got := RequestId(context.Background()); got != "" {
		t.Fatalf("没有写入时应返回空串，实际 %q", got)
	}
}

func TestRequestId_Override(t *testing.T) {
	ctx := WithRequestId(context.Background(), "outer")
	ctx = WithRequestId(ctx, "inner")
	if got := RequestId(ctx); got != "inner" {
		t.Fatalf("后写入的应覆盖，实际 %q", got)
	}
}

func TestRequestId_DoesNotLeakToParent(t *testing.T) {
	parent := context.Background()
	_ = WithRequestId(parent, "child-only")
	if got := RequestId(parent); got != "" {
		t.Fatalf("子 context 不应污染父 context，实际 %q", got)
	}
}

func TestUserIDAndRole(t *testing.T) {
	ctx := context.Background()
	if got := UserID(ctx); got != 0 {
		t.Fatalf("空 ctx 的 UserID = %d, want 0", got)
	}
	if got := Role(ctx); got != "" {
		t.Fatalf("空 ctx 的 Role = %q, want 空", got)
	}

	ctx = WithUserID(ctx, 42)
	ctx = WithRole(ctx, "admin")
	if got := UserID(ctx); got != 42 {
		t.Fatalf("UserID = %d, want 42", got)
	}
	if got := Role(ctx); got != "admin" {
		t.Fatalf("Role = %q, want admin", got)
	}

	// 覆盖写：后写的生效，不影响父 ctx
	child := WithUserID(ctx, 43)
	if got := UserID(child); got != 43 {
		t.Fatalf("覆盖写后 UserID = %d, want 43", got)
	}
	if got := UserID(ctx); got != 42 {
		t.Fatalf("父 ctx 被污染: %d", got)
	}
}

func TestWithUserID_IndependentKeys(t *testing.T) {
	// 用户 Id 与角色、requestId 各用各的 key，不能串
	ctx := WithRequestId(context.Background(), "rid")
	ctx = WithUserID(ctx, 9)
	if RequestId(ctx) != "rid" || UserID(ctx) != 9 || Role(ctx) != "" {
		t.Fatalf("key 串了: rid=%q uid=%d role=%q", RequestId(ctx), UserID(ctx), Role(ctx))
	}
}
