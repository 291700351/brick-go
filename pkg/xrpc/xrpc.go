package xrpc

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"runtime/debug"

	"github.com/291700351/brick-go/pkg/xctx"
	"github.com/291700351/brick-go/pkg/xerr"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// HeaderRequestId 是 api 与 rpc 之间透传请求 id 的 metadata key。
const HeaderRequestId = "x-request-id"

// UnaryServerInterceptor 统一 rpc 服务端的错误与上下文：
//   - 从 metadata 取 requestId（没有就生成），写进 ctx，logic 里 xctx.RequestId(ctx) 可取
//   - panic 兜成 codes.Internal，不让整个进程被一个 handler 带走
//   - handler 返回的业务错误统一走 ToStatus，客户端拿到的是同一套 code
//   - 失败打一行日志（带 requestId、完整方法名）
func UnaryServerInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		ctx = withRequestId(ctx)
		logger := logx.WithContext(ctx)

		defer func() {
			if r := recover(); r != nil {
				logger.Errorf("panic in %s: %v\n%s", info.FullMethod, r, debug.Stack())
				resp, err = nil, status.Error(codes.Internal,
					fmt.Sprintf("[%d] %s", xerr.CodeInternal, xerr.ErrInternal.Msg))
			}
		}()

		resp, err = handler(ctx, req)
		if err != nil {
			logger.Errorf("%s failed: %v", info.FullMethod, err)
			return nil, ToStatus(err)
		}
		return resp, nil
	}
}

// UnaryClientInterceptor 把 ctx 里的 requestId 带到下游，并把下游的 status 还原成 *xerr.Error。
func UnaryClientInterceptor() grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		if rid := xctx.RequestId(ctx); rid != "" {
			ctx = metadata.AppendToOutgoingContext(ctx, HeaderRequestId, rid)
		}
		return FromStatus(invoker(ctx, method, req, reply, cc, opts...))
	}
}

// RequestId 取 ctx 里的 requestId（服务端拦截器已保证非空）。
func RequestId(ctx context.Context) string { return xctx.RequestId(ctx) }

// WithRequestId returns a context whose request ID is forwarded by the client
// interceptor as outgoing gRPC metadata.
func WithRequestId(ctx context.Context, requestID string) context.Context {
	return xctx.WithRequestId(ctx, requestID)
}

// withRequestId 优先用调用方传的 requestId，缺失时生成一个 16 位十六进制。
func withRequestId(ctx context.Context) context.Context {
	if id := xctx.RequestId(ctx); id != "" {
		return ctx
	}
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		if v := md.Get(HeaderRequestId); len(v) > 0 && v[0] != "" {
			return xctx.WithRequestId(ctx, v[0])
		}
	}
	return xctx.WithRequestId(ctx, newRequestId())
}

func newRequestId() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "0000000000000000"
	}
	return hex.EncodeToString(b[:])
}
