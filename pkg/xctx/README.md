# xctx

请求级 context 键：链路 Id、登录用户 Id、角色。**零第三方依赖**。

```bash
<<<<<<< HEAD
go get github.com/291700351/brick-go/pkg/xctx@v0.2.3
=======
go get github.com/291700351/brick-go/pkg/xctx@v0.2.4
>>>>>>> brick-20
```

## 用法

```go
import "github.com/291700351/brick-go/pkg/xctx"

// 链路 Id：由 xhttp.RequestID 中间件写入，响应头与 SQL 日志都用它串
id := xctx.RequestId(ctx)          // 没有则 ""

// 登录用户：只有挂了 xhttp.JWTAuth 的路由才有值
uid := xctx.UserID(ctx)            // 0 表示未登录（自增/雪花都从 1 开始，0 不可能是真实用户）
role := xctx.Role(ctx)             // 未登录返回 ""
```

写入方：

| 键 | 谁写 | 什么时候 |
| --- | --- | --- |
| requestId | `xhttp.RequestID` 中间件 | 每个请求 |
| userId / role | `xhttp.ClaimsToCtx`（`JWTAuth` 的默认 claimsDo） | JWT 校验通过后 |

读取方：

| 读取方 | 用途 |
| --- | --- |
| `xresp` | 响应头 `X-Request-Id` + 响应体 `requestId` |
| `xdao` 日志 | 每条 SQL 日志带同一个 id，和 HTTP 日志对得上 |
| `logic` | `xctx.UserID(l.ctx)` 取当前用户，不用再解 token |

## 为什么不用字符串键

`context.WithValue` 用字符串键时，两个包写了同名 key 会静默串数据，取出来还得断言两次。
这里 key 是私有类型 `contextKey`，别的包构造不出同类型值，天然不会撞。

## 行为

| 情况 | 返回 |
| --- | --- |
| 键不存在 | `""` / `0`（不返回 `(v, ok)`，调用方判零值即可） |
| 子 ctx 写入 | 不影响父 ctx（标准 ctx 语义，测试有断言） |
| 重复写同一个键 | 后写的生效，只影响该分支 |

## 测试

```bash
cd pkg/xctx && go test -cover ./...     # 当前 100%
```
