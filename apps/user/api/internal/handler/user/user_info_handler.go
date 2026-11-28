// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2
//
// 本模板已接入 xresp：成功/失败都走统一响应体 {code,msg,data,requestId}，
// 逻辑层只管返回 (resp, err)，不再自己拼 JSON、也不再区分 http 状态码。

package user

import (
	"net/http"

	"api/internal/logic/user"
	"api/internal/svc"

	"github.com/icelee/brick_server/pkg/xresp"
)

func UserInfoHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := user.NewUserInfoLogic(r.Context(), svcCtx)
		resp, err := l.UserInfo()
		if err != nil {
			// 业务码与 http 状态由 *xerr.Error 决定，未包装的错误按 500 处理
			xresp.Fail(w, r, err)
			return
		}
		xresp.Ok(w, r, resp)
	}
}
