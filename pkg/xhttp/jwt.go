package xhttp

import (
	"context"
	"net/http"

	"github.com/zeromicro/go-zero/rest"

	"github.com/icelee/brick_server/pkg/xjwt"
	"github.com/icelee/brick_server/pkg/xresp"
)

// JWTAuth 校验 Authorization 头（认 "Bearer xxx" 也认裸 token），
// 通过后把 userID / role 写进 context，后续 logic 直接用 xctx.UserID 取。
//
//	server.AddRoutes(rest.WithMiddlewares([]rest.Middleware{svcCtx.JWTAuth}, routes...))
func JWTAuth(manager *xjwt.Manager,
	claimsDo func(ctx context.Context, claims *xjwt.Claims),
) rest.Middleware {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			claims, err := manager.ParseRequest(r)
			if err != nil {
				// xjwt 已经把错误包成 xerr.ErrUnauthorized（401）
				xresp.Fail(w, r, err)
				return
			}
			claimsDo(r.Context(), claims)
			next(w, r.WithContext(r.Context()))
		}
	}
}
