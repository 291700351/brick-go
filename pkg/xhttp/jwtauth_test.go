package xhttp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/icelee/brick_server/pkg/xctx"
	"github.com/icelee/brick_server/pkg/xerr"
	"github.com/icelee/brick_server/pkg/xjwt"
	"github.com/icelee/brick_server/pkg/xresp"
)

func newJWTManager() *xjwt.Manager {
	return xjwt.NewManager(xjwt.Config{Secret: "test-secret", Expire: int64(time.Hour)})
}

func TestJWTAuth_ClaimsToCtx(t *testing.T) {
	m := newJWTManager()
	token, err := m.Generate(11, "admin")
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	var (
		gotUID  int64
		gotRole string
		nextRun bool
	)
	h := JWTAuth(m, ClaimsToCtx)(func(w http.ResponseWriter, r *http.Request) {
		nextRun = true
		// 下游 handler 拿到的应该是注入过的 ctx
		gotUID, gotRole = xctx.UserID(r.Context()), xctx.Role(r.Context())
		w.WriteHeader(http.StatusOK)
	})

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	h(w, r)

	if !nextRun {
		t.Fatalf("校验通过后应放行")
	}
	if gotUID != 11 || gotRole != "admin" {
		t.Fatalf("claims 未注入下游 ctx: uid=%d role=%q", gotUID, gotRole)
	}
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d", w.Code)
	}
}

func TestJWTAuth_CustomDoReturnsNewCtx(t *testing.T) {
	m := newJWTManager()
	token, err := m.Generate(7, "")
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	type ctxKey struct{}
	h := JWTAuth(m, func(ctx context.Context, claims *xjwt.Claims) context.Context {
		return context.WithValue(ctx, ctxKey{}, "tenant-a")
	})(func(w http.ResponseWriter, r *http.Request) {
		if v, _ := r.Context().Value(ctxKey{}).(string); v != "tenant-a" {
			t.Errorf("自定义 claimsDo 返回的 ctx 没传下去: %v", v)
		}
	})

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("Authorization", "Bearer "+token)
	h(httptest.NewRecorder(), r)
}

func TestJWTAuth_NilClaimsDo(t *testing.T) {
	m := newJWTManager()
	token, err := m.Generate(3, "")
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	ok := false
	h := JWTAuth(m, nil)(func(w http.ResponseWriter, r *http.Request) {
		ok = true
		if xctx.UserID(r.Context()) != 0 {
			t.Errorf("没有 claimsDo 不该有用户信息")
		}
	})

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("Authorization", "Bearer "+token)
	h(httptest.NewRecorder(), r)
	if !ok {
		t.Fatal("只校验不注入时也应该放行")
	}
}

func TestJWTAuth_DoReturnsNilKeepsCtx(t *testing.T) {
	m := newJWTManager()
	token, err := m.Generate(4, "")
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	h := JWTAuth(m, func(ctx context.Context, claims *xjwt.Claims) context.Context {
		return nil // 写错返回了 nil，不该 panic，也不该丢原 ctx
	})(func(w http.ResponseWriter, r *http.Request) {
		if r.Context() == nil {
			t.Fatal("ctx 被置空")
		}
	})

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("Authorization", "Bearer "+token)
	h(httptest.NewRecorder(), r)
}

func TestJWTAuth_MissingToken(t *testing.T) {
	h := JWTAuth(newJWTManager(), ClaimsToCtx)(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("没有 token 不该放行")
	})

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	h(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", w.Code)
	}
	var got xresp.Resp
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("响应体不是统一结构: %v (%s)", err, w.Body.String())
	}
	if got.Code != xerr.CodeUnauthorized {
		t.Fatalf("code = %d, want %d", got.Code, xerr.CodeUnauthorized)
	}
	if xctx.UserID(r.Context()) != 0 {
		t.Fatal("401 之后不该有用户信息")
	}
}

func TestJWTAuth_BadSignature(t *testing.T) {
	token, err := xjwt.NewManager(xjwt.Config{Secret: "other", Expire: int64(time.Hour)}).Generate(1, "")
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	h := JWTAuth(newJWTManager(), ClaimsToCtx)(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("签名不对不该放行")
	})

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	h(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", w.Code)
	}
}

func TestClaimsToCtx_NilClaims(t *testing.T) {
	ctx := ClaimsToCtx(context.Background(), nil)
	if xctx.UserID(ctx) != 0 || xctx.Role(ctx) != "" {
		t.Fatal("nil claims 不该写入任何信息")
	}
}
