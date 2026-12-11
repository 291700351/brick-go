package xerr

import (
	"errors"
	"fmt"
	"testing"
)

func TestNew(t *testing.T) {
	e := New(CodeConflict, "冲突")
	if e.Code != CodeConflict || e.Msg != "冲突" {
		t.Fatalf("New = %+v", e)
	}
	if e.HTTPStatus() != 200 {
		t.Fatalf("业务错误默认 HTTP 200，实际 %d", e.HTTPStatus())
	}
}

func TestNewf(t *testing.T) {
	e := Newf(CodeConflict, "订单 %d 已存在", 42)
	if e.Msg != "订单 42 已存在" {
		t.Fatalf("Msg = %q", e.Msg)
	}
}

func TestWithStatus(t *testing.T) {
	e := WithStatus(CodeNotFound, 404, "找不到")
	if e.HTTPStatus() != 404 {
		t.Fatalf("HTTPStatus = %d", e.HTTPStatus())
	}
}

func TestHTTPStatus_NilAndZero(t *testing.T) {
	var e *Error
	if got := e.HTTPStatus(); got != 200 {
		t.Fatalf("nil 应返回 200，实际 %d", got)
	}
	if got := (&Error{Code: 1}).HTTPStatus(); got != 200 {
		t.Fatalf("Status<=0 应返回 200，实际 %d", got)
	}
}

func TestWithCause_NoMutation(t *testing.T) {
	cause := errors.New("boom")
	e := WithCause(ErrParamInvalid, cause)

	if e.Code != ErrParamInvalid.Code || e.Msg != ErrParamInvalid.Msg || e.HTTPStatus() != 400 {
		t.Fatalf("clone 丢字段: %+v", e)
	}
	if !errors.Is(e, cause) {
		t.Fatalf("cause 没挂上")
	}
	if ErrParamInvalid.cause != nil {
		t.Fatalf("WithCause 不该污染全局错误，ErrParamInvalid.cause = %v", ErrParamInvalid.cause)
	}
}

func TestWithCause_NilBase(t *testing.T) {
	e := WithCause(nil, errors.New("x"))
	if e.Code != CodeInternal {
		t.Fatalf("nil base 应回退 ErrInternal，实际 %d", e.Code)
	}
}

func TestCause(t *testing.T) {
	if Cause(nil) != nil {
		t.Fatalf("nil 应返回 nil")
	}

	orig := New(CodeConflict, "冲突")
	if got := Cause(orig); got != orig {
		t.Fatalf("*Error 应原样返回")
	}

	plain := errors.New("db down")
	got := Cause(plain)
	if got.Code != CodeInternal || got.HTTPStatus() != 500 {
		t.Fatalf("普通错误应归一成 50000/500，实际 %d/%d", got.Code, got.HTTPStatus())
	}
	if !errors.Is(got, plain) {
		t.Fatalf("原始错误应保留在 cause")
	}
}

func TestCode(t *testing.T) {
	if got := Code(nil); got != CodeOK {
		t.Fatalf("nil 应为 0，实际 %d", got)
	}
	if got := Code(ErrUnauthorized); got != CodeUnauthorized {
		t.Fatalf("Code = %d", got)
	}
	if got := Code(errors.New("x")); got != CodeInternal {
		t.Fatalf("未知错误应为 %d，实际 %d", CodeInternal, got)
	}
}

func TestIsCode(t *testing.T) {
	if !IsCode(nil, CodeOK) {
		t.Fatal("nil 应匹配成功码")
	}
	if !IsCode(fmt.Errorf("wrapped: %w", ErrUnauthorized), CodeUnauthorized) {
		t.Fatal("包装后的错误应匹配业务码")
	}
	if IsCode(errors.New("unknown"), CodeUnauthorized) {
		t.Fatal("不同业务码不应匹配")
	}
}

func TestIs_ByCode(t *testing.T) {
	wrapped := WithCause(ErrUnauthorized, errors.New("token expired"))
	if !errors.Is(wrapped, ErrUnauthorized) {
		t.Fatalf("包装后仍应 errors.Is 命中同码错误")
	}
	if errors.Is(wrapped, ErrForbidden) {
		t.Fatalf("不同业务码不应命中")
	}
}

func TestError_String(t *testing.T) {
	if got := New(CodeConflict, "冲突").Error(); got != "[30002] 冲突" {
		t.Fatalf("Error() = %q", got)
	}
	e := WithCause(ErrInternal, errors.New("io"))
	if got := e.Error(); got != "[50000] 服务器开小差了，请稍后重试: io" {
		t.Fatalf("Error() = %q", got)
	}
	var nilErr *Error
	if got := nilErr.Error(); got != "<nil>" {
		t.Fatalf("nil Error() = %q", got)
	}
}
