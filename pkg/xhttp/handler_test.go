package xhttp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/icelee/brick_server/pkg/xerr"
	"github.com/icelee/brick_server/pkg/xresp"
)

type testReq struct {
	Name string `json:"name"`
}

type testResp struct {
	Echo string `json:"echo"`
}

func post(body string) (*http.Request, *httptest.ResponseRecorder) {
	r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	return r, httptest.NewRecorder()
}

func decode(t *testing.T, w *httptest.ResponseRecorder) xresp.Resp {
	t.Helper()
	var got xresp.Resp
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("响应体不是合法的统一结构: %v (%s)", err, w.Body.String())
	}
	return got
}

func TestHandleJSON_OK(t *testing.T) {
	r, w := post(`{"name":"ice"}`)
	HandleJSON(w, r, func(ctx context.Context, req *testReq) (*testResp, error) {
		return &testResp{Echo: req.Name}, nil
	})

	if w.Code != http.StatusOK {
		t.Fatalf("状态码 = %d, want 200", w.Code)
	}
	got := decode(t, w)
	if got.Code != xerr.CodeOK {
		t.Fatalf("code = %d, want 0", got.Code)
	}
}

func TestHandleJSON_BadParam(t *testing.T) {
	r, w := post(`{"name":123}`) // 类型不对，解析必失败
	HandleJSON(w, r, func(ctx context.Context, req *testReq) (*testResp, error) {
		t.Fatal("解析失败时不该走到业务")
		return nil, nil
	})

	if w.Code != http.StatusBadRequest {
		t.Fatalf("状态码 = %d, want 400", w.Code)
	}
	if got := decode(t, w); got.Code != xerr.CodeParamInvalid {
		t.Fatalf("code = %d, want %d", got.Code, xerr.CodeParamInvalid)
	}
}

func TestHandleJSON_BusinessErr(t *testing.T) {
	r, w := post(`{"name":"ice"}`)
	HandleJSON(w, r, func(ctx context.Context, req *testReq) (*testResp, error) {
		return nil, xerr.ErrRecordNotFound
	})

	got := decode(t, w)
	if got.Code != xerr.CodeNotFound {
		t.Fatalf("code = %d, want %d", got.Code, xerr.CodeNotFound)
	}
	if w.Code != http.StatusOK {
		t.Fatalf("业务错误默认 HTTP 200，实际 %d", w.Code)
	}
}

func TestHandleJSON_PlainErrAsInternal(t *testing.T) {
	r, w := post(`{"name":"ice"}`)
	HandleJSON(w, r, func(ctx context.Context, req *testReq) (*testResp, error) {
		return nil, errors.New("boom")
	})

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("未包装的错误应按 500，实际 %d", w.Code)
	}
	if got := decode(t, w); got.Code != xerr.CodeInternal {
		t.Fatalf("code = %d, want %d", got.Code, xerr.CodeInternal)
	}
}

func TestHandleGet_OK(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	HandleGet(w, r, func(ctx context.Context) (*testResp, error) {
		return &testResp{Echo: "hi"}, nil
	})

	if w.Code != http.StatusOK {
		t.Fatalf("状态码 = %d, want 200", w.Code)
	}
}

func TestHandleEmpty_OK(t *testing.T) {
	r, w := post(`{"name":"ice"}`)
	Handle(w, r, func(ctx context.Context, req *testReq) error {
		return nil
	})

	got := decode(t, w)
	if got.Code != xerr.CodeOK {
		t.Fatalf("code = %d, want 0", got.Code)
	}
	// 无返回体时 data 不应序列化出来
	if strings.Contains(w.Body.String(), `"data"`) {
		t.Fatalf("OkEmpty 不该带 data: %s", w.Body.String())
	}
}
