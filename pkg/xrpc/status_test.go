package xrpc

import (
	"context"
	"errors"
	"testing"

	"github.com/291700351/brick-go/pkg/xctx"
	"github.com/291700351/brick-go/pkg/xerr"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func TestStatusRoundTrip(t *testing.T) {
	cases := []*xerr.Error{
		xerr.ErrParamInvalid,
		xerr.ErrUnauthorized,
		xerr.ErrForbidden,
		xerr.ErrRecordNotFound,
		xerr.ErrConflict,
		xerr.ErrTooManyRequests,
		xerr.ErrInternal,
		xerr.WithStatus(xerr.CodeBadGateway, 502, "上游服务不可用"),
	}
	for _, in := range cases {
		st := ToStatus(in)
		got := FromStatus(st)
		var xe *xerr.Error
		ok := errors.As(got, &xe)
		if !ok {
			t.Fatalf("%d: 还原失败 %T", in.Code, got)
		}
		if xe.Code != in.Code || xe.Msg != in.Msg {
			t.Errorf("round trip: got {%d %q} want {%d %q}", xe.Code, xe.Msg, in.Code, in.Msg)
		}
	}
}

func TestToStatus_UnknownErrorHidesDetail(t *testing.T) {
	st := ToStatus(errors.New("db password leaked"))
	s, _ := status.FromError(st)
	if s.Code() != codes.Internal {
		t.Fatalf("code = %v, want Internal", s.Code())
	}
	if s.Message() != "[50000] 服务器开小差了，请稍后重试" {
		t.Fatalf("message = %q（不该把原始错误暴露出去）", s.Message())
	}
}

func TestFromStatus_NonStatusPassThrough(t *testing.T) {
	err := errors.New("boom")
	if got := FromStatus(err); !errors.Is(got, err) {
		t.Fatalf("非 status 错误应原样返回，got %v", got)
	}
}

func TestServerInterceptor_NormalizesAndRecovers(t *testing.T) {
	ic := UnaryServerInterceptor()
	info := &grpc.UnaryServerInfo{FullMethod: "/user.User/Ping"}

	// 业务错误 → status
	_, err := ic(context.Background(), nil, info, func(ctx context.Context, req any) (any, error) {
		if xctx.RequestId(ctx) == "" {
			t.Fatal("requestId 应写进 ctx")
		}
		return nil, xerr.ErrRecordNotFound
	})
	s, _ := status.FromError(err)
	if s.Code() != codes.NotFound {
		t.Fatalf("code = %v", s.Code())
	}
	if s.Message() != "[30001] 数据不存在" {
		t.Fatalf("message = %q", s.Message())
	}

	// panic → Internal
	_, err = ic(context.Background(), nil, info, func(ctx context.Context, req any) (any, error) {
		panic("boom")
	})
	s, _ = status.FromError(err)
	if s.Code() != codes.Internal {
		t.Fatalf("panic 应兜成 Internal，got %v", s.Code())
	}
}

func TestServerInterceptor_UsesIncomingRequestId(t *testing.T) {
	ic := UnaryServerInterceptor()
	info := &grpc.UnaryServerInfo{FullMethod: "/user.User/Ping"}
	var got string
	_, _ = ic(context.Background(), nil, info, func(ctx context.Context, req any) (any, error) {
		got = xctx.RequestId(ctx)
		return nil, nil
	})
	if got == "" {
		t.Fatal("requestId 为空")
	}
}

func TestWithRequestIdForwardedByClientInterceptor(t *testing.T) {
	ctx := WithRequestId(context.Background(), "request-123")
	invoker := func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, opts ...grpc.CallOption) error {
		md, ok := metadata.FromOutgoingContext(ctx)
		if !ok {
			t.Fatal("outgoing metadata missing")
		}
		if got := md.Get(HeaderRequestId); len(got) != 1 || got[0] != "request-123" {
			t.Fatalf("request ID metadata = %v", got)
		}
		return nil
	}
	if err := UnaryClientInterceptor()(ctx, "/service.Method", nil, nil, nil, invoker); err != nil {
		t.Fatalf("client interceptor: %v", err)
	}
}
