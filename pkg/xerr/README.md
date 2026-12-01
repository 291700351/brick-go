# xerr

统一错误模型：**业务码给客户端分支，HTTP 状态给网关/监控**。

```bash
<<<<<<< HEAD
go get github.com/291700351/brick-go/pkg/xerr@v0.2.3
=======
go get github.com/291700351/brick-go/pkg/xerr@v0.2.4
>>>>>>> brick-20
```

## 一句话用法

```go
// logic 里
if user == nil {
    return nil, xerr.ErrRecordNotFound          // code 30001，HTTP 200
}
return nil, xerr.Newf(xerr.CodeConflict, "订单 %s 已存在", no)
return nil, xerr.WithCause(xerr.ErrInternal, err)   // 保留底层原因打日志，前端只看到通用文案
```

handler 层不用管——`xresp.Fail` / `xresp.ErrorHandlerCtx` 会把它翻译成统一响应体。

## 业务码分区

| 区间 | 含义 | 常量 |
| --- | --- | --- |
| `0` | 成功 | `CodeOK` |
| `1xxxx` | 参数 | `CodeParamInvalid(10001)` / `CodeParamMissing(10002)` / `CodeParamTypeError(10003)` |
| `2xxxx` | 认证与权限 | `CodeUnauthorized(20001)` / `CodeInvalidCred(20002)` / `CodeForbidden(20003)` / `CodeAccountDisabled(20004)` |
| `3xxxx` | 业务 | `CodeNotFound(30001)` / `CodeConflict(30002)` |
| `42901` | 限流 | `CodeTooManyRequests` |
| `5xxxx` | 系统 | `CodeInternal(50000)` / `CodeBadGateway(50200)` |

常用错误已内置，直接 `return`：

```go
xerr.ErrParamInvalid     // 10001 / 400  参数错误
xerr.ErrParamMissing     // 10002 / 400
xerr.ErrUnauthorized     // 20001 / 401  登录过期
xerr.ErrInvalidCred      // 20002 / 200  手机号或密码错误
xerr.ErrForbidden        // 20003 / 403
xerr.ErrAccountDisabled  // 20004 / 200
xerr.ErrRecordNotFound   // 30001 / 200  数据不存在
xerr.ErrConflict         // 30002 / 200
xerr.ErrTooManyRequests  // 42901 / 429
xerr.ErrInternal         // 50000 / 500
xerr.ErrNotImplemented   // 50100 / 501
```

规则：**业务错误默认 HTTP 200**（前端按 code 分支即可），只有"客户端该走特定分支"的（401/403/429）才带非 200 状态。

## 构造

| 函数 | HTTP | 说明 |
| --- | --- | --- |
| `New(code, msg)` | 200 | 业务错误 |
| `Newf(code, format, args...)` | 200 | 带格式化 |
| `WithStatus(code, status, msg)` | 指定 | 需要非 200 时用 |
| `WithCause(base, cause)` | 同 base | **复制** base 并挂底层原因，不改全局变量 |

```go
e := xerr.WithCause(xerr.ErrParamInvalid, err)  // e.Msg 不变，err 进 cause
e.Code          // 10001
e.HTTPStatus()  // 400
errors.Unwrap(e) == err                          // true
```

`WithCause` 是浅拷贝，所以并发下往内置错误上挂 cause 也不会串。

## 归一与判定

```go
xerr.Cause(err)   // 任意 error → *xerr.Error；已是 *Error 原样返回；其它归为 ErrInternal(500) 并保留 cause
xerr.Code(err)    // 取业务码；nil → 0；未知 → 50000
errors.Is(err, xerr.ErrUnauthorized)   // 按业务码匹配，跨层包装后仍成立
```

`Is` 按 code 比较（不是指针相等），所以 `WithCause` 之后、甚至被 `fmt.Errorf("%w")` 包一层，`errors.Is` 照样命中。

## 扩展

新业务码直接加常量，别复用别人的号段：

```go
const CodeOrderClosed = 30101

var ErrOrderClosed = New(CodeOrderClosed, "订单已关闭")
```

需要 4xx 语义就 `WithStatus`；需要给前端更细的提示就用 `Newf` 带上具体值（如"余额不足，还差 12 元"）。

## 测试

```bash
cd pkg/xerr && go test -cover ./...
```

覆盖：构造、`HTTPStatus`（含 nil 与 Status<=0）、`WithCause` 不污染全局、`Cause` 归一、`Code`、`Is` 按码匹配、`Error()` 文案。
