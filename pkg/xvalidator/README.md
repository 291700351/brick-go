# xvalidator

参数校验 + 中文错误文案，错误直接是 `xerr.Error`。

```bash
go get github.com/icelee/brick_server/pkg/xvalidator@v0.1.0
```

```go
type LoginReq struct {
    Phone    string `json:"phone" validate:"required,len=11"`
    Password string `json:"password" validate:"required,min=6,max=32"`
}

if err := xvalidator.Struct(req); err != nil {
    return nil, err            // code 10001, 400，msg："phone 长度必须为 11"
}
```

## 三个行为

- 字段名用 **json tag**（`phone`），不是 `LoginReq.Phone`——直接对前端的字段名报错。
- 只返回**第一条**错误，前端一次改一个，不至于糊一屏。
- 内置中文映射：`required/min/max/len/gt/gte/lt/lte/email/url/numeric/oneof/e164/alphanum/containsany/dive`，没映射的走「xxx 参数不合法」。

自定义规则：

```go
xvalidator.RegisterValidation("phone", func(fl validator.FieldLevel) bool {
    return regexp.MustCompile(`^1[3-9]\d{9}$`).MatchString(fl.Field().String())
})
```

`httpx.Parse` 只做类型绑定，业务校验统一放 logic 第一行——handler 保持「取参 → 调 logic → 写响应」三行。
