package xresp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/icelee/brick_server/pkg/xctx"
	"github.com/icelee/brick_server/pkg/xerr"
)

func newReq(t *testing.T, requestId string) *http.Request {
	t.Helper()
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	if requestId != "" {
		r = r.WithContext(xctx.WithRequestId(r.Context(), requestId))
	}
	return r
}

func decode(t *testing.T, w *httptest.ResponseRecorder) Resp {
	t.Helper()
	var got Resp
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("响应体不是统一结构: %v (%s)", err, w.Body.String())
	}
	return got
}

func TestOk(t *testing.T) {
	w := httptest.NewRecorder()
	Ok(w, newReq(t, ""), map[string]any{"id": 1})

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q", ct)
	}
	if w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("缺 nosniff")
	}

	got := decode(t, w)
	if got.Code != xerr.CodeOK || got.Msg != "ok" {
		t.Fatalf("code/msg = %d/%q", got.Code, got.Msg)
	}
	var data map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &struct {
		Data *map[string]any `json:"data"`
	}{Data: &data}); err != nil {
		t.Fatalf("data 解析失败: %v", err)
	}
	if data["id"] != float64(1) {
		t.Fatalf("data = %v", data)
	}
}

func TestOkEmpty_NoDataField(t *testing.T) {
	w := httptest.NewRecorder()
	OkEmpty(w, newReq(t, ""))

	if body := w.Body.String(); strings.Contains(body, `"data"`) {
		t.Fatalf("无返回体时不该出现 data 字段: %s", body)
	}
	if got := decode(t, w); got.Code != xerr.CodeOK {
		t.Fatalf("code = %d", got.Code)
	}
}

func TestFail_BusinessCode(t *testing.T) {
	w := httptest.NewRecorder()
	Fail(w, newReq(t, ""), xerr.ErrParamInvalid)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}
	got := decode(t, w)
	if got.Code != xerr.CodeParamInvalid || got.Msg != xerr.ErrParamInvalid.Msg {
		t.Fatalf("code/msg = %d/%q", got.Code, got.Msg)
	}
	if strings.Contains(w.Body.String(), `"data"`) {
		t.Fatalf("失败响应不该带 data: %s", w.Body.String())
	}
}

func TestFail_PlainErrorIsInternal(t *testing.T) {
	w := httptest.NewRecorder()
	Fail(w, newReq(t, ""), errors.New("boom"))

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", w.Code)
	}
	if got := decode(t, w); got.Code != xerr.CodeInternal {
		t.Fatalf("code = %d", got.Code)
	}
	// 内部细节不外露
	if strings.Contains(w.Body.String(), "boom") {
		t.Fatalf("不该把底层错误文案返回给前端: %s", w.Body.String())
	}
}

func TestFail_NilError(t *testing.T) {
	w := httptest.NewRecorder()
	Fail(w, newReq(t, ""), nil)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("nil error 应按 500，实际 %d", w.Code)
	}
}

func TestRequestId_HeaderAndBody(t *testing.T) {
	w := httptest.NewRecorder()
	Ok(w, newReq(t, "trace-1"), nil)

	if got := w.Header().Get(HeaderRequestId); got != "trace-1" {
		t.Fatalf("响应头 %s = %q", HeaderRequestId, got)
	}
	if got := decode(t, w).RequestId; got != "trace-1" {
		t.Fatalf("响应体 requestId = %q", got)
	}
}

func TestRequestId_OmittedWhenEmpty(t *testing.T) {
	w := httptest.NewRecorder()
	Ok(w, newReq(t, ""), nil)

	if got := w.Header().Get(HeaderRequestId); got != "" {
		t.Fatalf("没有 requestId 时不该写响应头，实际 %q", got)
	}
	if strings.Contains(w.Body.String(), "requestId") {
		t.Fatalf("没有 requestId 时不该出现在响应体: %s", w.Body.String())
	}
}

func TestErrorHandler(t *testing.T) {
	status, body := ErrorHandler(xerr.ErrUnauthorized)
	if status != http.StatusUnauthorized {
		t.Fatalf("status = %d", status)
	}
	resp, ok := body.(Resp)
	if !ok {
		t.Fatalf("body 类型 = %T", body)
	}
	if resp.Code != xerr.CodeUnauthorized {
		t.Fatalf("code = %d", resp.Code)
	}

	status, body = ErrorHandler(errors.New("x"))
	if status != http.StatusInternalServerError {
		t.Fatalf("未知错误 status = %d", status)
	}
	if resp := body.(Resp); resp.Code != xerr.CodeInternal {
		t.Fatalf("未知错误 code = %d", resp.Code)
	}
}

func TestErrorHandlerCtx_CarriesRequestId(t *testing.T) {
	ctx := xctx.WithRequestId(context.Background(), "req-9")
	status, body := ErrorHandlerCtx(ctx, xerr.ErrForbidden)

	if status != http.StatusForbidden {
		t.Fatalf("status = %d", status)
	}
	if resp := body.(Resp); resp.RequestId != "req-9" {
		t.Fatalf("requestId = %q", resp.RequestId)
	}
}
