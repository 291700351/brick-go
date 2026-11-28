# xctx

请求级 context 键。**零第三方依赖**。

```bash
go get github.com/icelee/brick_server/pkg/xctx@v0.1.0
```

不用各处裸写 `context.WithValue(ctx, "userID", ...)`——字符串键撞了就静默串数据，
而且取出来还得断言两次。

```go
import "github.com/icelee/brick_server/pkg/xctx"

ctx = xctx.WithRequestID(ctx, "9f2c...")
id := xctx.RequestID(ctx)

```

键是私有类型 `contextKey`，别的包无法构造同名键，所以不会冲突。
`UserID` 返回 0 表示「没有登录信息」，业务里用它判断 401 比取 `(int64, bool)` 省事。
