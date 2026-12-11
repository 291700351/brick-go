// Package xrpc 把 pkg/xerr 的业务错误与 gRPC status 对齐：
// 服务端只返回 xerr，拦截器统一转成 status；客户端拦截器再把 status 还原成 *xerr.Error。
//
// 业务 code 通过 status message 的 "[30001] " 前缀透传，客户端解析回来，
// 所以 api 层看到的 code 与 rpc 内部一致（不需要客户端查表猜）。
package xrpc

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"

	"github.com/291700351/brick-go/pkg/xerr"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// codePrefixRE 匹配 "[30001] xxx"。
var codePrefixRE = regexp.MustCompile(`^\[(\d+)\]\s*`)

// ToStatus 把业务错误转成 gRPC status。已是 status 的直接透传。
func ToStatus(err error) error {
	if err == nil {
		return nil
	}
	if s, ok := status.FromError(err); ok && s.Code() != codes.Unknown {
		return err
	}
	if xe, ok := errors.AsType[*xerr.Error](err); ok {
		return status.Error(grpcCodeOf(xe.Code), fmt.Sprintf("[%d] %s", xe.Code, xe.Msg))
	}
	switch {
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, fmt.Sprintf("[%d] 请求已取消", xerr.CodeInternal))
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, fmt.Sprintf("[%d] 请求超时", xerr.CodeInternal))
	}
	// 未归一化的错误不把原始信息暴露给调用方，只留在服务端日志里。
	return status.Error(codes.Internal, fmt.Sprintf("[%d] %s", xerr.CodeInternal, xerr.ErrInternal.Msg))
}

// FromStatus 把 gRPC status 还原成 *xerr.Error；非 status 错误原样返回。
func FromStatus(err error) error {
	if err == nil {
		return nil
	}
	s, ok := status.FromError(err)
	if !ok || s.Code() == codes.OK {
		return err
	}
	code, msg := xerrCodeOf(s.Code()), s.Message()
	if m := codePrefixRE.FindStringSubmatch(msg); m != nil {
		if c, err := strconv.Atoi(m[1]); err == nil {
			code = c
			msg = msg[len(m[0]):]
		}
	}
	if msg == "" {
		msg = s.Code().String()
	}
	return xerr.New(code, msg)
}

func grpcCodeOf(code int) codes.Code {
	switch {
	case code == xerr.CodeParamInvalid, code == xerr.CodeParamMissing, code == xerr.CodeParamTypeError:
		return codes.InvalidArgument
	case code == xerr.CodeUnauthorized, code == xerr.CodeInvalidCred:
		return codes.Unauthenticated
	case code == xerr.CodeForbidden, code == xerr.CodeAccountDisabled:
		return codes.PermissionDenied
	case code == xerr.CodeNotFound:
		return codes.NotFound
	case code == xerr.CodeConflict:
		return codes.AlreadyExists
	case code == xerr.CodeTooManyRequests:
		return codes.ResourceExhausted
	case code == xerr.CodeInternal:
		return codes.Internal
	case code == xerr.CodeBadGateway:
		return codes.Unavailable
	}
	return codes.Unknown
}

func xerrCodeOf(c codes.Code) int {
	switch c {
	case codes.InvalidArgument, codes.OutOfRange:
		return xerr.CodeParamInvalid
	case codes.NotFound:
		return xerr.CodeNotFound
	case codes.AlreadyExists, codes.Aborted:
		return xerr.CodeConflict
	case codes.PermissionDenied:
		return xerr.CodeForbidden
	case codes.Unauthenticated:
		return xerr.CodeUnauthorized
	case codes.ResourceExhausted:
		return xerr.CodeTooManyRequests
	case codes.Unavailable, codes.DeadlineExceeded:
		return xerr.CodeBadGateway
	}
	return xerr.CodeInternal
}
