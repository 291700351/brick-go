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
	"api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"

	"github.com/icelee/brick_server/pkg/xerr"
	"github.com/icelee/brick_server/pkg/xresp"
)

func UpdateUserHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.UpdateUserReq
		if err := httpx.Parse(r, &req); err != nil {
			// 解析失败算参数错误：前端拿到的 code 稳定，框架内部文案(field/type)不外露
			xresp.Fail(w, r, xerr.WithCause(xerr.ErrParamInvalid, err))
			return
		}

		l := user.NewUpdateUserLogic(r.Context(), svcCtx)
		resp, err := l.UpdateUser(&req)
		if err != nil {
			// 业务码与 http 状态由 *xerr.Error 决定，未包装的错误按 500 处理
			xresp.Fail(w, r, err)
			return
		}
		xresp.Ok(w, r, resp)
	}
}
