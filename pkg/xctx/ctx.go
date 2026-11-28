package xctx

import "context"

type contextKey int

const (
	keyRequestID contextKey = iota + 1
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
