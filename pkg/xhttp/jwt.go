package xhttp

import (
	"context"
	"net/http"

	"github.com/zeromicro/go-zero/rest"

	"github.com/icelee/brick_server/pkg/xctx"
	"github.com/icelee/brick_server/pkg/xjwt"
	"github.com/icelee/brick_server/pkg/xresp"
)

// JWTAuth 校验 Authorization 头（认 "Bearer xxx" 也认裸 token），
// 通过后调用 claimsDo 拿到注入过用户信息的 ctx，再交给下游 handler。
//
//	svcCtx.JWTAuth = xhttp.JWTAuth(manager, xhttp.ClaimsToCtx)   // 常规用法
//	xctx.UserID(ctx)                                            // logic 里取用户
//
// claimsDo 返回 nil 时按"没改动"处理，用原 ctx 继续，不会 panic。
func JWTAuth(manager *xjwt.Manager,
	claimsDo func(ctx context.Context, claims *xjwt.Claims) context.Context,
) rest.Middleware {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			claims, err := manager.ParseRequest(r)
			if err != nil {
				// xjwt 已经把错误包成 xerr.ErrUnauthorized（401）
				xresp.Fail(w, r, err)
				return
			}

			ctx := r.Context()
			if claimsDo != nil {
				if c := claimsDo(ctx, claims); c != nil {
					ctx = c
				}
			}
			next(w, r.WithContext(ctx))
		}
	}
}

// ClaimsToCtx 是 JWTAuth 的默认 claimsDo：把用户 Id 与角色写进 ctx。
// 需要往 ctx 里多塞东西（租户、权限位）时，自己写一个同样形状的函数即可。
func ClaimsToCtx(ctx context.Context, claims *xjwt.Claims) context.Context {
	if claims == nil {
		return ctx
	}
	ctx = xctx.WithUserID(ctx, claims.UserID)
	if claims.Role != "" {
		ctx = xctx.WithRole(ctx, claims.Role)
	}
	return ctx
}
