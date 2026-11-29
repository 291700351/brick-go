package xhttp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/icelee/brick_server/pkg/xerr"
)

type fakeSvc struct{ Prefix string }

type fakeLogic struct{ svc *fakeSvc }

func newFakeLogic(ctx context.Context, svc *fakeSvc) *fakeLogic { return &fakeLogic{svc: svc} }

func (l *fakeLogic) Do(req *testReq) (*testResp, error) {
	if req.Name == "" {
		return nil, xerr.ErrParamInvalid
	}
	return &testResp{Echo: l.svc.Prefix + req.Name}, nil
}

// 一次性钉住四个变体的泛型推导与 goctl 方法表达式签名
func TestBindVariants(t *testing.T) {
	svc := &fakeSvc{Prefix: "hi "}

	t.Run("BindJSON ok", func(t *testing.T) {
		r, w := post(`{"name":"ice"}`)
		BindJSON(svc, newFakeLogic, (*fakeLogic).Do)(w, r)
		if w.Code != http.StatusOK {
			t.Fatalf("status=%d", w.Code)
		}
	})

	t.Run("BindJSON 业务错误", func(t *testing.T) {
		r, w := post(`{"name":""}`)
		BindJSON(svc, newFakeLogic, (*fakeLogic).Do)(w, r)
		if got := decode(t, w); got.Code != xerr.CodeParamInvalid {
			t.Fatalf("code=%d", got.Code)
		}
	})

	t.Run("Bind 忽略返回体", func(t *testing.T) {
		r, w := post(`{"name":"ice"}`)
		Bind(svc, newFakeLogic, (*fakeLogic).Do)(w, r)
		if got := decode(t, w); got.Code != xerr.CodeOK {
			t.Fatalf("code=%d", got.Code)
		}
	})

	t.Run("BindGet", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		w := httptest.NewRecorder()
		type svcAlias = fakeSvc
		BindGet[svcAlias, fakeLogic, *testResp](svc, newFakeLogic,
			func(l *fakeLogic) (*testResp, error) { return l.Do(&testReq{Name: "go"}) })(w, r)
		if w.Code != http.StatusOK {
			t.Fatalf("status=%d", w.Code)
		}
	})

	t.Run("BindEmpty", func(t *testing.T) {
		r, _ := post(`{}`)
		w := httptest.NewRecorder()
		BindEmpty[fakeSvc, fakeLogic, *testResp](svc, newFakeLogic,
			func(l *fakeLogic) (*testResp, error) { return l.Do(&testReq{Name: "x"}) })(w, r)
		if got := decode(t, w); got.Code != xerr.CodeOK {
			t.Fatalf("code=%d", got.Code)
		}
	})
}
