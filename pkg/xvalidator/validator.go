// Package xvalidator 把 go-playground/validator 的英文错误翻成可直接展示的中文。
//
// go-zero 的 httpx.Parse 只做类型绑定，不做业务校验，
// 所以校验统一放在 logic 入口：if err := xvalidator.Struct(req); err != nil { return nil, err }
package xvalidator

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"

	"github.com/291700351/brick-go/pkg/xerr"
)

var validate = validator.New()

func init() {
	// 报错里用 json 字段名（phone / name），而不是 Go 字段名（Phone / Name）
	validate.RegisterTagNameFunc(func(field reflect.StructField) string {
		name := strings.SplitN(field.Tag.Get("json"), ",", 2)[0]
		if name == "" || name == "-" {
			return field.Name
		}
		return name
	})
}

// RegisterValidation 允许业务注册自定义校验 tag。
func RegisterValidation(tag string, fn validator.Func) error {
	return validate.RegisterValidation(tag, fn)
}

// Struct 校验结构体，失败直接返回可直接展示的 *xerr.Error。
func Struct(v any) error {
	if err := validate.Struct(v); err != nil {
		return Translate(err)
	}
	return nil
}

// Var 校验单个值，例如分页大小、状态枚举。
func Var(value any, tag string) error {
	if err := validate.Var(value, tag); err != nil {
		return Translate(err)
	}
	return nil
}

// Translate 把校验错误转成业务错误；非校验错误按参数错误兜底。
func Translate(err error) error {
	if err == nil {
		return nil
	}
	var validationErrs validator.ValidationErrors
	if !errors.As(err, &validationErrs) || len(validationErrs) == 0 {
		return xerr.WithCause(xerr.ErrParamInvalid, err)
	}
	// 只返回第一条，避免一次弹一堆提示
	return xerr.New(xerr.CodeParamInvalid, messageOf(validationErrs[0]))
}

func messageOf(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return fmt.Sprintf("%s不能为空", fe.Field())
	case "min":
		if isString(fe) {
			return fmt.Sprintf("%s长度不能小于%s", fe.Field(), fe.Param())
		}
		return fmt.Sprintf("%s不能小于%s", fe.Field(), fe.Param())
	case "max":
		if isString(fe) {
			return fmt.Sprintf("%s长度不能大于%s", fe.Field(), fe.Param())
		}
		return fmt.Sprintf("%s不能大于%s", fe.Field(), fe.Param())
	case "len":
		return fmt.Sprintf("%s长度必须为%s", fe.Field(), fe.Param())
	case "gt", "gte", "lt", "lte":
		operator := map[string]string{"gt": "大于", "gte": "大于等于", "lt": "小于", "lte": "小于等于"}[fe.Tag()]
		return fmt.Sprintf("%s必须%s%s", fe.Field(), operator, fe.Param())
	case "email":
		return "邮箱格式不正确"
	case "url":
		return "链接格式不正确"
	case "numeric", "number":
		return fmt.Sprintf("%s必须是数字", fe.Field())
	case "oneof":
		return fmt.Sprintf("%s必须是 %s 之一", fe.Field(), strings.ReplaceAll(fe.Param(), " ", " / "))
	case "e164":
		return "手机号格式不正确"
	case "alphanum":
		return fmt.Sprintf("%s只能包含字母和数字", fe.Field())
	case "containsany", "excludesall":
		return fmt.Sprintf("%s包含不允许的字符", fe.Field())
	case "dive":
		return fmt.Sprintf("%s存在非法元素", fe.Field())
	default:
		return fmt.Sprintf("%s参数不合法", fe.Field())
	}
}

func isString(fe validator.FieldError) bool {
	typ := fe.Type()
	return typ != nil && typ.Kind() == reflect.String
}
