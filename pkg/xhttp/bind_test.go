package xhttp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/291700351/brick-go/pkg/xerr"
)

type fakeSvc struct{ Prefix string }

type fakeLogic struct{ svc *fakeSvc }

func newFakeLogic(_ context.Context, svc *fakeSvc) *fakeLogic { return &fakeLogic{svc: svc} }

func (l *fakeLogic) Do(req *testReq) (*testResp, error) {
	if req.Name == "" {
		return nil, xerr.ErrParamInvalid
	}
	return &testResp{Echo: l.svc.Prefix + req.Name}, nil
}

// 一次性钉住四个变体的泛型推导与 goctl 方法表达式签名
func TestBindVariants(t *testing.T) {
	svc := &fakeSvc{Prefix: "hi "}

	t.Run("Bind legacy", func(t *testing.T) {
		r, w := post(`{"name":"ice"}`)
		Bind(svc, newFakeLogic, (*fakeLogic).Do)(w, r)
		if got := decode(t, w); got.Code != xerr.CodeOK {
			t.Fatalf("code=%d", got.Code)
		}
	})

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

	t.Run("BindEmpty legacy", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodPost, "/", nil)
		w := httptest.NewRecorder()
		BindEmpty(svc, newFakeLogic, func(l *fakeLogic) (*testResp, error) {
			return l.Do(&testReq{Name: "ice"})
		})(w, r)
		if got := decode(t, w); got.Code != xerr.CodeOK {
			t.Fatalf("code=%d", got.Code)
		}
	})
}

type fakeNoRespLogic struct{ svc *fakeSvc }

func newFakeNoRespLogic(_ context.Context, svc *fakeSvc) *fakeNoRespLogic {
	return &fakeNoRespLogic{svc: svc}
}

func (l *fakeNoRespLogic) DoNoResp(req *testReq) error {
	if req.Name == "" {
		return xerr.ErrParamInvalid
	}
	return nil
}

func (l *fakeNoRespLogic) DoEmpty() error { return nil }

// goctl 不写 returns 时 logic 签名是 func(*L,*Req) error / func(*L) error，
// 这里钉住对应的两个绑定函数，避免模板再退回 Bind/BindEmpty 编译不过。
func TestBindNoRespVariants(t *testing.T) {
	svc := &fakeSvc{}

	t.Run("BindNoResp ok", func(t *testing.T) {
		r, w := post(`{"name":"ice"}`)
		BindNoResp(svc, newFakeNoRespLogic, (*fakeNoRespLogic).DoNoResp)(w, r)
		if got := decode(t, w); got.Code != xerr.CodeOK {
			t.Fatalf("code=%d", got.Code)
		}
	})

	t.Run("BindNoResp 业务错误", func(t *testing.T) {
		r, w := post(`{"name":""}`)
		BindNoResp(svc, newFakeNoRespLogic, (*fakeNoRespLogic).DoNoResp)(w, r)
		if got := decode(t, w); got.Code != xerr.CodeParamInvalid {
			t.Fatalf("code=%d", got.Code)
		}
	})

	t.Run("BindEmptyNoResp", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodPost, "/", nil)
		w := httptest.NewRecorder()
		BindEmptyNoResp(svc, newFakeNoRespLogic, (*fakeNoRespLogic).DoEmpty)(w, r)
		if got := decode(t, w); got.Code != xerr.CodeOK {
			t.Fatalf("code=%d", got.Code)
		}
	})
}
