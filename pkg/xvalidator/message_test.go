package xvalidator

import (
	"errors"
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
)

func firstFieldError(t *testing.T, v any) validator.FieldError {
	t.Helper()
	err := validate.Struct(v)
	if err == nil {
		t.Fatalf("期望校验失败，实际通过")
	}
	var errs validator.ValidationErrors
	if !errors.As(err, &errs) || len(errs) == 0 {
		t.Fatalf("期望 ValidationErrors，实际 %T", err)
	}
	return errs[0]
}

// 逐条钉住中文文案，避免以后调 tag 时前端提示语悄悄变样
func TestMessageOf_AllTags(t *testing.T) {
	tests := []struct {
		name string
		v    any
		want string
	}{
		{
			"required",
			struct {
				F string `json:"f" validate:"required"`
			}{},
			"f不能为空",
		},
		{
			"min 字符串",
			struct {
				F string `json:"f" validate:"min=3"`
			}{F: "ab"},
			"f长度不能小于3",
		},
		{
			"max 字符串",
			struct {
				F string `json:"f" validate:"max=3"`
			}{F: "abcd"},
			"f长度不能大于3",
		},
		{
			"min 数字",
			struct {
				F int `json:"f" validate:"min=3"`
			}{F: 2},
			"f不能小于3",
		},
		{
			"max 数字",
			struct {
				F int `json:"f" validate:"max=3"`
			}{F: 4},
			"f不能大于3",
		},
		{
			"len",
			struct {
				F string `json:"f" validate:"len=3"`
			}{F: "ab"},
			"f长度必须为3",
		},
		{
			"gt",
			struct {
				F int `json:"f" validate:"gt=3"`
			}{F: 3},
			"f必须大于3",
		},
		{
			"gte",
			struct {
				F int `json:"f" validate:"gte=3"`
			}{F: 2},
			"f必须大于等于3",
		},
		{
			"lt",
			struct {
				F int `json:"f" validate:"lt=3"`
			}{F: 3},
			"f必须小于3",
		},
		{
			"lte",
			struct {
				F int `json:"f" validate:"lte=3"`
			}{F: 4},
			"f必须小于等于3",
		},
		{
			"email",
			struct {
				F string `json:"f" validate:"email"`
			}{F: "x"},
			"邮箱格式不正确",
		},
		{
			"url",
			struct {
				F string `json:"f" validate:"url"`
			}{F: "x"},
			"链接格式不正确",
		},
		{
			"numeric",
			struct {
				F string `json:"f" validate:"numeric"`
			}{F: "x"},
			"f必须是数字",
		},
		{
			"oneof",
			struct {
				F string `json:"f" validate:"oneof=a b"`
			}{F: "c"},
			"f必须是 a / b 之一",
		},
		{
			"e164",
			struct {
				F string `json:"f" validate:"e164"`
			}{F: "x"},
			"手机号格式不正确",
		},
		{
			"alphanum",
			struct {
				F string `json:"f" validate:"alphanum"`
			}{F: "中文"},
			"f只能包含字母和数字",
		},
		{
			"containsany",
			struct {
				F string `json:"f" validate:"containsany=ab"`
			}{F: "xyz"},
			"f包含不允许的字符",
		},
		{
			"excludesall",
			struct {
				F string `json:"f" validate:"excludesall=ab"`
			}{F: "xa"},
			"f包含不允许的字符",
		},
		{
			"dive 元素非法",
			struct {
				F []string `json:"f" validate:"dive,required"`
			}{F: []string{""}},
			"f[0]不能为空",
		},
		{
			"未映射 tag 走兜底",
			struct {
				F string `json:"f" validate:"uppercase"`
			}{F: "x"},
			"f参数不合法",
		},
		{
			"无 json tag 用 Go 字段名",
			struct {
				F string `validate:"required"`
			}{},
			"F不能为空",
		},
		{
			"json:\"-\" 也用 Go 字段名",
			struct {
				F string `json:"-" validate:"required"`
			}{},
			"F不能为空",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg := messageOf(firstFieldError(t, tt.v))
			if !strings.Contains(msg, tt.want) {
				t.Fatalf("文案 = %q, 期望包含 %q", msg, tt.want)
			}
		})
	}
}
