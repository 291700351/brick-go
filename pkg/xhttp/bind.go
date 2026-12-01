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

// Bind 有请求体、响应被忽略的变体。
//
// Deprecated: goctl 没写 returns 的接口用 BindNoResp；只有在 logic 确实返回
// (Resp, error) 而又不想回传响应时才用它。：call 仍是 (Resp, error)，用于 logic 有返回值
// 但接口不想要的场景。goctl 没写 returns 的接口请用 BindNoResp，否则编译不过。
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

// BindEmpty 无请求体、响应被忽略的变体。
//
// Deprecated: 无返回值的接口用 BindEmptyNoResp。。goctl 没写 returns 的接口请用 BindEmptyNoResp。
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

// BindNoResp 有请求体、无响应体，对应 goctl 里没写 returns 的接口：
// 生成的 logic 签名是 func(*L, *Req) error（没有 Resp 返回值）。
//
// 这正是 handler.tpl 的无响应分支要用的函数：用 Bind 绑这种 logic 会编译失败，
// 因为 Bind 的 call 参数要求 (Resp, error)。
func BindNoResp[S, L, Req any](
	svcCtx *S,
	newLogic func(ctx context.Context, svcCtx *S) *L,
	call func(*L, *Req) error,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		Handle(w, r, func(ctx context.Context, req *Req) error {
			return call(newLogic(ctx, svcCtx), req)
		})
	}
}

// BindEmptyNoResp 无请求体、无响应体，对应既没 (req) 也没 returns 的接口：
// logic 签名是 func(*L) error。
func BindEmptyNoResp[S, L any](
	svcCtx *S,
	newLogic func(ctx context.Context, svcCtx *S) *L,
	call func(*L) error,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		HandleEmpty(w, r, func(ctx context.Context) error {
			return call(newLogic(ctx, svcCtx))
		})
	}
}
