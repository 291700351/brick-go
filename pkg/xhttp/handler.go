package xhttp

import (
	"context"
	"net/http"

	"github.com/icelee/brick_server/pkg/xerr"
	"github.com/icelee/brick_server/pkg/xresp"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 这一组函数是 goctl handler 模板里那段胶水的收敛点：
// “解析请求 → 调 logic → 写统一响应体”这三步每接口都一样，留在生成物里
// 只会让每个 handler 重复十几行（IDE 也就满屏 Duplicated code fragment）。
//
// handler 里从此只保留真正有差异的部分：请求/响应类型、logic 构造、业务方法名。
// 业务错误照旧交给 *xerr.Error 决定 HTTP 状态与业务码；解析失败统一 10001。

// HandleJSON 有请求体、有响应体的接口（POST/PUT 的常规形态）。
func HandleJSON[Req, Resp any](
	w http.ResponseWriter,
	r *http.Request,
	fn func(ctx context.Context, req *Req) (Resp, error),
) {
	var req Req
	if err := httpx.Parse(r, &req); err != nil {
		// 参数错误：code 稳定，框架内部文案(field/type)不外露
		xresp.Fail(w, r, xerr.WithCause(xerr.ErrParamInvalid, err))
		return
	}

	resp, err := fn(r.Context(), &req)
	if err != nil {
		xresp.Fail(w, r, err)
		return
	}
	xresp.Ok(w, r, resp)
}

// Handle 有请求体、无响应体的接口（删除、状态变更这类只关心 err）。
func Handle[Req any](
	w http.ResponseWriter,
	r *http.Request,
	fn func(ctx context.Context, req *Req) error,
) {
	var req Req
	if err := httpx.Parse(r, &req); err != nil {
		xresp.Fail(w, r, xerr.WithCause(xerr.ErrParamInvalid, err))
		return
	}

	if err := fn(r.Context(), &req); err != nil {
		xresp.Fail(w, r, err)
		return
	}
	xresp.OkEmpty(w, r)
}

// HandleGet 无请求体、有响应体的接口（GET /xxx/info）。
func HandleGet[Resp any](
	w http.ResponseWriter,
	r *http.Request,
	fn func(ctx context.Context) (Resp, error),
) {
	resp, err := fn(r.Context())
	if err != nil {
		xresp.Fail(w, r, err)
		return
	}
	xresp.Ok(w, r, resp)
}

// HandleEmpty 无请求体、无响应体。
func HandleEmpty(
	w http.ResponseWriter,
	r *http.Request,
	fn func(ctx context.Context) error,
) {
	if err := fn(r.Context()); err != nil {
		xresp.Fail(w, r, err)
		return
	}
	xresp.OkEmpty(w, r)
}
