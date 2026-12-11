package xerr

import (
	"encoding/json"
	"errors"
	"testing"
)

var errSentinelUserNotFound = errors.New("user not found")

func TestRegisterSentinel(t *testing.T) {
	ResetRegistry()
	t.Cleanup(ResetRegistry)

	Register(errSentinelUserNotFound, New(CodeNotFound, "用户不存在"))

	e := Cause(errSentinelUserNotFound)
	if e.Code != CodeNotFound || e.Msg != "用户不存在" {
		t.Fatalf("code=%d msg=%s", e.Code, e.Msg)
	}

	// 包装一层也要命中（errors.Is 语义）
	e = Cause(errors.Join(errors.New("repo"), errSentinelUserNotFound))
	if e.Code != CodeNotFound {
		t.Fatalf("包装后 code=%d", e.Code)
	}

	// 未登记的错误仍然是系统错误，默认不泄露
	if got := Cause(errors.New("boom")).Code; got != CodeInternal {
		t.Fatalf("未登记 code=%d", got)
	}
}

func TestRegisterType(t *testing.T) {
	ResetRegistry()
	t.Cleanup(ResetRegistry)

	RegisterType[*json.UnmarshalTypeError](ErrParamInvalid)

	e := Cause(&json.UnmarshalTypeError{Field: "age", Value: "abc"})
	if e.Code != CodeParamInvalid {
		t.Fatalf("code=%d", e.Code)
	}
}

func TestRegisterMessage(t *testing.T) {
	ResetRegistry()
	t.Cleanup(ResetRegistry)

	RegisterMessage("record not found", ErrRecordNotFound)

	if got := Cause(errors.New("record not found")).Code; got != CodeNotFound {
		t.Fatalf("code=%d", got)
	}
	// 前缀不同不命中，避免文案匹配过宽
	if got := Cause(errors.New("record not found in cache")).Code; got != CodeInternal {
		t.Fatalf("code=%d", got)
	}
}

func TestRegisterOrder(t *testing.T) {
	ResetRegistry()
	t.Cleanup(ResetRegistry)

	first := New(CodeNotFound, "first")
	second := New(CodeConflict, "second")
	Register(errSentinelUserNotFound, first)
	Register(errSentinelUserNotFound, second)

	if got := Cause(errSentinelUserNotFound); got.Code != first.Code || got.Msg != first.Msg {
		t.Fatalf("先登记的应优先: code=%d msg=%s", got.Code, got.Msg)
	}
}

func TestMap(t *testing.T) {
	ResetRegistry()
	t.Cleanup(ResetRegistry)

	Register(errSentinelUserNotFound, ErrRecordNotFound)

	if got := Map(errSentinelUserNotFound); !errors.Is(got, ErrRecordNotFound) {
		t.Fatalf("命中应返回目标错误: %v", got)
	}
	plain := errors.New("plain")
	if got := Map(plain); !errors.Is(got, plain) {
		t.Fatalf("未登记应原样返回: %v", got)
	}
	if got := Map(nil); got != nil {
		t.Fatalf("nil 应返回 nil: %v", got)
	}
}
