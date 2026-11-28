# xhttp

HTTP 中间件 + CORS，go-zero rest 专用。

```bash
go get github.com/icelee/brick_server/pkg/xhttp@v0.1.0
```

依赖 `go-zero/rest` + 本仓库的 `xctx/xresp/xjwt`，所以会带进 rest 那一套依赖树；只想要错误码/响应体的话别引这个包。

## RequestID

```go
server.Use(xhttp.RequestID())   // 透传 X-Request-Id，没有就生成 32 位 hex
```

写入两处：context（`xctx.RequestID`，日志和响应体都读它）和响应头 `X-Request-Id`。

## 访问日志

```go
server.Use(xhttp.AccessLog(
    xhttp.SkipPaths("/health", "/metrics"),
    xhttp.WithSlowThreshold(500*time.Millisecond),
))
```

输出：`GET /api/v1/user/info 200 12ms ip=1.2.3.4`。
分级：5xx → `Errorf`，超过阈值 → `Slowf`，其余 `Infof`。已处理 `http.Flusher`，SSE 不会被吞。

## JWTAuth（鉴权中间件）

```go
jwtManager := xjwt.NewManager(c.JWT.AccessSecret, time.Duration(c.JWT.AccessExpire)*time.Second)
serverCtx.JWTAuth = xhttp.JWTAuth(jwtManager)
server.AddRoutes(
    rest.WithMiddlewares([]rest.Middleware{serverCtx.JWTAuth}, protected...),
    rest.WithPrefix("/api/v1"),
)
```

做的事只有两件：`ParseRequest(ctx, r)` 失败 → `xresp.Fail(ctx, xerr.WithCause(xerr.ErrTokenExpired, err))`
（HTTP 401，code 20001），成功 → `xctx.WithUserID/WithUserRole` 再 `next`。
业务里 `xctx.UserID(ctx)` 直接取，不用再关心 header 拼写。

goctl 生成的代码里，api 文件写 `jwt: JwtAuth` 就会自动带上这个中间件（见 [goctl/README.md](../../goctl/README.md)）。

## CORS

```go
server := rest.MustNewServer(c.RestConf,
    xhttp.CorsOption([]string{"https://a.com"}, true, []string{"X-Request-Id"}),
)
```

**必须是 `RunOption`，不能写成 `server.Use`。** go-zero 的 CORS 处理器在路由之前拦 `OPTIONS` 预检，
而 `Use` 的中间件挂在每条路由内部——写成中间件，预检请求会先被路由匹配成 405，浏览器直接报跨域失败。

`AllowOrigins` 用 `"*"` 时不能同时 `AllowCredentials: true`（浏览器规范禁止），需要带 cookie 就写具体域名。
