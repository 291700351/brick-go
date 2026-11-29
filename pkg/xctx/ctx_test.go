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
