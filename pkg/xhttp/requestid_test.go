package xhttp

import (
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/icelee/brick_server/pkg/xctx"
	"github.com/icelee/brick_server/pkg/xresp"
)

func TestRequestId_Passthrough(t *testing.T) {
	var seen string

	h := RequestId()(func(w http.ResponseWriter, r *http.Request) {
		seen = xctx.RequestId(r.Context())
	})

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set(xresp.HeaderRequestId, "gw-123")
	w := httptest.NewRecorder()
	h(w, r)

	if seen != "gw-123" {
		t.Fatalf("ctx requestId = %q", seen)
	}
	if got := w.Header().Get(xresp.HeaderRequestId); got != "gw-123" {
		t.Fatalf("响应头未透传，实际 %q", got)
	}
}

func TestRequestId_GenerateWhenMissing(t *testing.T) {
	var seen string

	h := RequestId()(func(w http.ResponseWriter, r *http.Request) {
		seen = xctx.RequestId(r.Context())
	})

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	h(w, r)

	if len(seen) != 32 {
		t.Fatalf("生成的 requestId 应为 32 位 hex，实际 %q", seen)
	}
	if _, err := hex.DecodeString(seen); err != nil {
		t.Fatalf("不是合法 hex: %q", seen)
	}
	if got := w.Header().Get(xresp.HeaderRequestId); got != seen {
		t.Fatalf("响应头 = %q，ctx = %q，应一致", got, seen)
	}
}

func TestNewID_Unique(t *testing.T) {
	const n = 100
	set := make(map[string]struct{}, n)
	for i := 0; i < n; i++ {
		id := NewID()
		if _, ok := set[id]; ok {
			t.Fatalf("NewID 出现重复: %q", id)
		}
		set[id] = struct{}{}
	}
}
