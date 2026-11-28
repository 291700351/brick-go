package xresp

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/icelee/brick_server/pkg/xctx"
	"github.com/icelee/brick_server/pkg/xerr"
)

// HeaderRequestId 链路 Id 响应头，前端报错时带上便于查日志。
const HeaderRequestId = "X-Request-Id"

type Resp struct {
	Code      int    `json:"code"`
	Msg       string `json:"msg"`
	Data      any    `json:"data,omitempty"`
	RequestId string `json:"requestId,omitempty"`
}

// write 响应数据，不对外，外部使用 [Ok]/或者[Fail]
func write(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	resp Resp,
) {
	if resp.RequestId == "" {
		resp.RequestId = xctx.RequestId(r.Context())
	}
	if resp.RequestId != "" {
		w.Header().Set(HeaderRequestId, resp.RequestId)
	}
	h := w.Header()
	h.Set("Content-Type", "application/json; charset=utf-8")
	h.Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(resp)
}

func Ok(w http.ResponseWriter, r *http.Request, data any) {
	write(w, r, http.StatusOK, Resp{
		Code: xerr.CodeOK,
		Msg:  "ok",
		Data: data,
	})
}

// OkEmpty 无返回体的成功响应（登出、删除这类）。
func OkEmpty(w http.ResponseWriter, r *http.Request) {
	Ok(w, r, nil)
}

// Fail 失败响应：状态码与业务码都由 *xerr.Error 决定。
func Fail(w http.ResponseWriter, r *http.Request, err error) {
	e := xerr.Cause(err)
	if e == nil {
		e = xerr.ErrInternal
	}
	write(w, r, e.HTTPStatus(), Resp{
		Code: e.Code,
		Msg:  e.Msg,
		Data: nil,
	})
}

// ErrorHandler 注册到 httpx.SetErrorHandler，
// 兜住 go-zero 框架内部（限流、超时、404/405 等）产生的 error。
func ErrorHandler(err error) (int, any) {
	e := xerr.Cause(err)
	if e == nil {
		e = xerr.ErrInternal
	}
	return e.HTTPStatus(), Resp{
		Code: e.Code,
		Msg:  e.Msg,
		Data: nil,
	}
}

// ErrorHandlerCtx 注册到 httpx.SetErrorHandlerCtx 时用，能带上 requestId。
// go-zero 的回调只给 context.Context（不是 *http.Request），requestId 从 ctx 里取。
func ErrorHandlerCtx(ctx context.Context, err error) (int, any) {
	e := xerr.Cause(err)
	if e == nil {
		e = xerr.ErrInternal
	}
	return e.HTTPStatus(), Resp{
		Code:      e.Code,
		Msg:       e.Msg,
		RequestId: xctx.RequestId(ctx),
	}
}
