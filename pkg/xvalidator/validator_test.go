package xvalidator

import (
	"errors"
	"testing"

	"github.com/go-playground/validator/v10"

	"github.com/291700351/brick-go/pkg/xerr"
)

type loginReq struct {
	Phone    string `json:"phone" validate:"required,len=11"`
	Password string `json:"password" validate:"required,min=6,max=32"`
	Email    string `json:"email" validate:"omitempty,email"`
	Status   int    `json:"status" validate:"oneof=1 2"`
}

func TestStruct_OK(t *testing.T) {
	req := loginReq{Phone: "13800138000", Password: "123456", Status: 1}
	if err := Struct(req); err != nil {
		t.Fatalf("合法请求不该报错: %v", err)
	}
}

func TestStruct_Required(t *testing.T) {
	err := Struct(loginReq{Status: 1})
	if xerr.Code(err) != xerr.CodeParamInvalid {
		t.Fatalf("code = %d", xerr.Code(err))
	}
	if !contains(err, "phone不能为空") {
		t.Fatalf("文案应使用 json 名并提示必填: %v", err)
	}
}

func TestStruct_Len(t *testing.T) {
	err := Struct(loginReq{Phone: "123", Password: "123456", Status: 1})
	if !contains(err, "phone长度必须为11") {
		t.Fatalf("文案 = %v", err)
	}
}

func TestStruct_MinMax(t *testing.T) {
	err := Struct(loginReq{Phone: "13800138000", Password: "123", Status: 1})
	if !contains(err, "password长度不能小于6") {
		t.Fatalf("文案 = %v", err)
	}
}

func TestStruct_Email(t *testing.T) {
	err := Struct(loginReq{Phone: "13800138000", Password: "123456", Email: "not-an-email", Status: 1})
	if !contains(err, "邮箱格式不正确") {
		t.Fatalf("文案 = %v", err)
	}
}

func TestStruct_Oneof(t *testing.T) {
	err := Struct(loginReq{Phone: "13800138000", Password: "123456", Status: 3})
	if !contains(err, "status必须是 1 / 2 之一") {
		t.Fatalf("文案 = %v", err)
	}
}

func TestStruct_OnlyFirstError(t *testing.T) {
	err := Struct(loginReq{})
	// 缺 phone 与 password，只应报第一条
	if contains(err, "password") {
		t.Fatalf("应只返回第一条错误: %v", err)
	}
}

func TestVar(t *testing.T) {
	if err := Var("", "required"); xerr.Code(err) != xerr.CodeParamInvalid {
		t.Fatalf("code = %d", xerr.Code(err))
	}
	if err := Var(10, "gte=1,lte=100"); err != nil {
		t.Fatalf("合法值不该报错: %v", err)
	}
}

func TestTranslate_NonValidationError(t *testing.T) {
	err := Translate(errors.New("not a validation error"))
	if xerr.Code(err) != xerr.CodeParamInvalid {
		t.Fatalf("非校验错误应兜底 10001，实际 %d", xerr.Code(err))
	}
	if !errors.Is(err, xerr.ErrParamInvalid) {
		t.Fatalf("应保留 cause 以便 errors.Is 命中 ErrParamInvalid")
	}
}

func TestTranslate_Nil(t *testing.T) {
	if err := Translate(nil); err != nil {
		t.Fatalf("Translate(nil) = %v, want nil", err)
	}
}

func TestStruct_Nil(t *testing.T) {
	if err := Struct(nil); xerr.Code(err) != xerr.CodeParamInvalid {
		t.Fatalf("nil 应兜底 10001，实际 %d", xerr.Code(err))
	}
}

func TestRegisterValidation(t *testing.T) {
	if err := RegisterValidation("even", func(fl validator.FieldLevel) bool {
		return fl.Field().Int()%2 == 0
	}); err != nil {
		t.Fatalf("RegisterValidation: %v", err)
	}

	type req struct {
		N int `json:"n" validate:"even"`
	}
	if err := Struct(req{N: 3}); !contains(err, "n参数不合法") {
		t.Fatalf("未映射的自定义 tag 应走兜底文案: %v", err)
	}
	if err := Struct(req{N: 4}); err != nil {
		t.Fatalf("偶数应通过: %v", err)
	}
}

func contains(err error, sub string) bool {
	if err == nil {
		return false
	}
	e := xerr.Cause(err)
	return len(e.Msg) > 0 && (e.Msg == sub || indexOf(e.Msg, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
