# xerr

统一错误模型：**业务码给客户端分支，HTTP 状态给网关/监控**。

```bash
go get github.com/291700351/brick-go/pkg/xerr@v0.3.12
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
xerr.IsCode(err, xerr.CodeNotFound) // 直接判断归一后的业务码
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

## 已知错误映射：Register / RegisterType / RegisterMessage

`Cause` 默认只认 `*xerr.Error`，其它一律 `50000`（不泄露内部细节）。存量代码里那些
"有业务含义但还没包成 `*Error`"的错误，可以显式登记成对外错误，**不改任何调用点**：

```go
func init() {
    // 哨兵 error（errors.Is 匹配，包装几层都能命中）
    xerr.Register(ErrUserNotFound, xerr.New(xerr.CodeNotFound, "用户不存在"))

    // 类型化错误（errors.As 匹配），适合 SDK / json / 下游客户端
    xerr.RegisterType[*json.UnmarshalTypeError](xerr.ErrParamInvalid)

    // 固定文案（精确匹配），只用于收尾存量代码；文案一改就失效
    xerr.RegisterMessage("record not found", xerr.ErrRecordNotFound)
}
```

规则：

- 先登记的优先，同一个错误重复登记不会覆盖前者；
- 已注册的错误直接返回登记的 `*Error`，不会重复包 cause；
- 未登记的错误行为不变：`CodeInternal / 50000`；
- `xerr.Map(err)` 是"只做映射、不做兜底"的版本，未命中原样返回；
- 注册表是进程级全局，测试里用 `xerr.ResetRegistry()` 清理。

为什么不在 `xerr` 里硬编码 gorm 错误：那会让基础包依赖 gorm，而且 gorm 的错误文案
（SQL 片段、表名）可能被带进响应体。`xdao.TranslateGormErr` 已经在 dao/repo 层做了
安全的那部分转换（NotFound / 唯一键冲突 / 参数错误），不需要再注册。
