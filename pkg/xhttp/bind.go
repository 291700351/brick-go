package xhttp

import (
	"context"
	"net/http"
)

// Bind* 系列把“解析 → new logic → 调方法 → 写响应”整条链路压成一行，
// goctl 生成的 handler 因此只剩一条 return 语句，不再是一段到处复制的骨架。
//
// 四个变体对应 api 定义里请求体/响应体的四种组合。
// 注意：这里用方法表达式 `(*x.Logic).Method` 传业务方法，receiver 必须是
// goctl 默认的指针接收者。

// BindJSON 有请求体、有响应体。
func BindJSON[S, L, Req, Resp any](
	svcCtx *S,
	newLogic func(ctx context.Context, svcCtx *S) *L,
	call func(*L, *Req) (Resp, error),
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		HandleJSON(w, r, func(ctx context.Context, req *Req) (Resp, error) {
			return call(newLogic(ctx, svcCtx), req)
		})
	}
}

// Bind 有请求体、无响应体（删除、状态变更这类只关心 err）。
func Bind[S, L, Req, Resp any](
	svcCtx *S,
	newLogic func(ctx context.Context, svcCtx *S) *L,
	call func(*L, *Req) (Resp, error),
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		Handle(w, r, func(ctx context.Context, req *Req) error {
			_, err := call(newLogic(ctx, svcCtx), req)
			return err
		})
	}
}

// BindGet 无请求体、有响应体（GET /xxx/info）。
func BindGet[S, L, Resp any](
	svcCtx *S,
	newLogic func(ctx context.Context, svcCtx *S) *L,
	call func(*L) (Resp, error),
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		HandleGet(w, r, func(ctx context.Context) (Resp, error) {
			return call(newLogic(ctx, svcCtx))
		})
	}
}

// BindEmpty 无请求体、无响应体。
func BindEmpty[S, L, Resp any](
	svcCtx *S,
	newLogic func(ctx context.Context, svcCtx *S) *L,
	call func(*L) (Resp, error),
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		HandleEmpty(w, r, func(ctx context.Context) error {
			_, err := call(newLogic(ctx, svcCtx))
			return err
		})
	}
}
