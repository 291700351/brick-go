package xhttp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/icelee/brick_server/pkg/xerr"
	"github.com/icelee/brick_server/pkg/xjwt"
	"github.com/icelee/brick_server/pkg/xresp"
)

func newJWTManager() *xjwt.Manager {
	return xjwt.NewManager(xjwt.Config{Secret: "test-secret", Expire: int64(time.Hour)})
}

func TestJWTAuth_OK(t *testing.T) {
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
	h := JWTAuth(m, func(ctx context.Context, claims *xjwt.Claims) {
		gotUID, gotRole = claims.UserID, claims.Role
	})(func(w http.ResponseWriter, r *http.Request) {
		nextRun = true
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
		t.Fatalf("claims 未回传: uid=%d role=%q", gotUID, gotRole)
	}
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d", w.Code)
	}
}

func TestJWTAuth_MissingToken(t *testing.T) {
	m := newJWTManager()

	h := JWTAuth(m, func(ctx context.Context, claims *xjwt.Claims) {})(func(w http.ResponseWriter, r *http.Request) {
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
}

func TestJWTAuth_BadSignature(t *testing.T) {
	token, err := xjwt.NewManager(xjwt.Config{Secret: "other", Expire: int64(time.Hour)}).Generate(1, "")
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	h := JWTAuth(newJWTManager(), func(ctx context.Context, claims *xjwt.Claims) {
		t.Fatal("签名不对不该放行")
	})(func(w http.ResponseWriter, r *http.Request) {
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
