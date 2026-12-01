# xvalidator

参数校验 + 中文文案，错误直接是 `*xerr.Error`（code 10001）。

```bash
<<<<<<< HEAD
go get github.com/291700351/brick-go/pkg/xvalidator@v0.2.3
=======
go get github.com/291700351/brick-go/pkg/xvalidator@v0.2.4
>>>>>>> brick-20
```

## 用法

```go
type LoginReq struct {
    Phone    string `json:"phone" validate:"required,len=11"`
    Password string `json:"password" validate:"required,min=6,max=32"`
}

// logic 第一行
if err := xvalidator.Struct(req); err != nil {
    return nil, err      // code 10001 / 400，msg："phone长度必须为11"
}
```

校验单个值（分页大小、状态枚举）：

```go
if err := xvalidator.Var(req.Size, "gte=1,lte=100"); err != nil {
    return nil, err
}
```

`httpx.Parse` 只做类型绑定，业务校验放 logic 入口——handler 保持"取参 → 调 logic → 写响应"三行。

## 三条行为

- 字段名用 **json tag**（`phone`），不是 `LoginReq.Phone`，报错文案直接对得上前端字段。
  `json:"-"` 或没写 tag 时退回 Go 字段名。
- 只返回**第一条**错误，前端一次改一个，不至于糊一屏。
- 非校验错误（`Struct(nil)`、传了不支持的入参）统一兜底成 `10001`，并保留 cause 便于排查。

## 内置文案

| tag | 文案 |
| --- | --- |
| `required` | `xxx不能为空` |
| `min` / `max` | 字符串：`xxx长度不能小于/大于N`；数字：`xxx不能小于/大于N` |
| `len` | `xxx长度必须为N` |
| `gt` / `gte` / `lt` / `lte` | `xxx必须大于/大于等于/小于/小于等于N` |
| `email` | `邮箱格式不正确` |
| `url` | `链接格式不正确` |
| `numeric` | `xxx必须是数字` |
| `oneof` | `xxx必须是 a / b 之一` |
| `e164` | `手机号格式不正确` |
| `alphanum` | `xxx只能包含字母和数字` |
| `containsany` / `excludesall` | `xxx包含不允许的字符` |
| `dive` 元素级错误 | 按元素字段报，如 `list[0]不能为空` |
| 其它 | `xxx参数不合法` |

## 自定义规则

```go
err := xvalidator.RegisterValidation("phone", func(fl validator.FieldLevel) bool {
    return regexp.MustCompile(`^1[3-9]\d{9}$`).MatchString(fl.Field().String())
})
```

注册后即可在 struct tag 里写 `validate:"phone"`。未映射文案的自定义 tag 会走"参数不合法"兜底，
想给专属文案就在 `Translate` 里加分支。

## 测试

```bash
cd pkg/xvalidator && go test -cover ./...
```

覆盖：合法/必填/长度/邮箱/枚举、只报第一条、`Var`、`Translate` 兜底、`Struct(nil)`、自定义注册，以及全部 tag 的中文文案。
