# xctx

请求级 context 键，目前只放链路 ID（requestId）。**零第三方依赖**。

```bash
go get github.com/icelee/brick_server/pkg/xctx@v0.1.0
```

## 用法

```go
import "github.com/icelee/brick_server/pkg/xctx"

ctx = xctx.WithRequestId(ctx, "9f2c...")   // 写
id := xctx.RequestId(ctx)                  // 读，没有则返回 ""
```

两个函数就是全部 API。写入方是 `xhttp.RequestId()` 中间件（透传网关的 `X-Request-Id`，没有就生成 32 位 hex），
读取方有两个：

| 读取方 | 用途 |
| --- | --- |
| `xresp.write` | 响应头 `X-Request-Id` + 响应体 `requestId` 字段 |
| `xdao.Logger` | 每条 SQL 日志带上同一个 id，HTTP 日志与 SQL 日志可串起来 |

## 为什么不用字符串键

`context.WithValue` 用字符串键时，两个包写了同名 key 会静默串数据，且取出来还得断言两次。
这里 key 是私有类型 `contextKey`，别的包构造不出同类型值，天然不会撞。

## 行为

- 取不到时返回空串，不返回 `(value, ok)`——调用方判空即可。
- 子 context 写入不影响父 context（标准 ctx 语义，测试有断言）。

## 测试

```bash
cd pkg/xctx && go test -cover ./...
```
