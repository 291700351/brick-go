// Package xerr 统一错误模型。
//
// 约定：
//   - Code 给客户端做分支（0 成功，1xxx 参数，2xxx 认证/权限，3xxx 业务，5xxx 系统）
//   - Msg 直接可以展示给用户
//   - Status 决定 HTTP 状态码，业务错误默认 200，鉴权错误 401
//
// 业务代码只需要 return xerr.ErrRecordNotFound 或 xerr.Newf(...)，
// handler 层由 xresp.Fail 统一翻译成响应体。
package xerr

import (
	"errors"
	"fmt"
	"net/http"
)

// Error 是可携带业务码的错误，实现 Unwrap，因此可以 errors.Is / errors.As。
type Error struct {
	Code   int    `json:"code"`
	Msg    string `json:"msg"`
	Status int    `json:"-"`
	cause  error
}

func (e *Error) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.cause != nil {
		return fmt.Sprintf("[%d] %s: %v", e.Code, e.Msg, e.cause)
	}
	return fmt.Sprintf("[%d] %s", e.Code, e.Msg)
}

func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.cause
}

// Is 让 errors.Is(err, xerr.ErrUnauthorized) 按业务码匹配，
// 不依赖指针相等，跨层包装后依然成立。
func (e *Error) Is(target error) bool {
	t, ok := errors.AsType[*Error](target)
	if !ok || t == nil || e == nil {
		return false
	}
	return e.Code == t.Code
}

// HTTPStatus 返回该错误对应的 HTTP 状态码。
func (e *Error) HTTPStatus() int {
	if e == nil || e.Status <= 0 {
		return http.StatusOK
	}
	return e.Status
}

// ---------------------------------------------------------------- 构造

// New 业务错误，HTTP 200。
func New(code int, msg string) *Error {
	return &Error{Code: code, Msg: msg, Status: http.StatusOK}
}

// Newf 带格式化的业务错误。
func Newf(code int, format string, args ...any) *Error {
	return &Error{Code: code, Msg: fmt.Sprintf(format, args...), Status: http.StatusOK}
}

// WithStatus 指定 HTTP 状态码的错误。
func WithStatus(code, status int, msg string) *Error {
	return &Error{Code: code, Msg: msg, Status: status}
}

// WithCause 复制 base 并挂上底层原因（不会修改全局变量）。
func WithCause(base *Error, cause error) *Error {
	if base == nil {
		base = ErrInternal
	}
	clone := *base
	clone.cause = cause
	return &clone
}

// Cause 把任意 error 归一成 *Error：
//   - 已是 *Error：原样返回
//   - 命中 Register/RegisterType/RegisterMessage 登记过的规则：返回登记的目标错误
//   - 其它（gorm/sql/json/panic 包装等）：归为 ErrInternal，原因留在 cause 里打日志
func Cause(err error) *Error {
	if err == nil {
		return nil
	}
	if e, ok := errors.AsType[*Error](err); ok && e != nil {
		return e
	}
	if e := lookup(err); e != nil {
		return e
	}
	return WithCause(ErrInternal, err)
}

// Code 取业务码，未知错误返回系统错误码。
func Code(err error) int {
	e := Cause(err)
	if e == nil {
		return CodeOK
	}
	return e.Code
}

// IsCode reports whether err resolves to the given business code.
func IsCode(err error, code int) bool {
	return Code(err) == code
}
