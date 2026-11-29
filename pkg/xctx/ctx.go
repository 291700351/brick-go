package xctx

import "context"

type contextKey int

const (
	keyRequestID contextKey = iota + 1
	keyUserID
	keyRole
)

// WithRequestId 写入链路 Id（由 xhttp.RequestID 中间件产生）。
func WithRequestId(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, keyRequestID, requestID)
}

// RequestId 获取链路 Id
func RequestId(ctx context.Context) string {
	requestId, ok := ctx.Value(keyRequestID).(string)
	if !ok {
		return ""
	}
	return requestId
}

// WithUserID 写入登录用户 Id。
//
// 只有走 xhttp.JWTAuth 的路由才有值（middleware 校验通过后写进 ctx），
// logic 里直接 xctx.UserID(l.ctx) 取，不用再解一遍 token。
func WithUserID(ctx context.Context, uid int64) context.Context {
	return context.WithValue(ctx, keyUserID, uid)
}

// UserID 取登录用户 Id；未登录、或该路由没挂 JWT 中间件时返回 0。
// 0 不是合法用户 Id（自增与雪花都从 1 开始），可以直接当"没登录"用。
func UserID(ctx context.Context) int64 {
	uid, ok := ctx.Value(keyUserID).(int64)
	if !ok {
		return 0
	}
	return uid
}

// WithRole 写入登录用户角色。
func WithRole(ctx context.Context, role string) context.Context {
	return context.WithValue(ctx, keyRole, role)
}

// Role 取登录用户角色；未登录返回空串。
func Role(ctx context.Context) string {
	role, ok := ctx.Value(keyRole).(string)
	if !ok {
		return ""
	}
	return role
}
