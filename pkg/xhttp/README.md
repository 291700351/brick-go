# xhttp

HTTP 层：中间件 + handler 胶水。go-zero rest 专用。

```bash
go get github.com/icelee/brick_server/pkg/xhttp@v0.1.0
```

依赖 `go-zero/rest` 与同仓库的 `xctx/xresp/xjwt/xerr`；只想要错误码和响应体的话别引这个包，引 `xerr` + `xresp` 就够。

## handler 胶水：Handle* / Bind*

goctl 生成的 handler 骨架在每个接口都复制一遍"解析 → new logic → 调方法 → 写响应"。
这一组函数把它收敛掉：

| 请求体 | 响应体 | 函数 | 典型场景 |
| --- | --- | --- | --- |
| 有 | 有 | `HandleJSON` / `BindJSON` | POST/PUT 返回数据 |
| 有 | 无 | `Handle` / `Bind` | 删除、状态变更 |
| 无 | 有 | `HandleGet` / `BindGet` | `GET /xxx/info` |
| 无 | 无 | `HandleEmpty` / `BindEmpty` | 登出、ping |

`Handle*` 只接"解析 + 调用 + 写响应"的回调：

```go
func LoginHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        xhttp.HandleJSON(w, r, func(ctx context.Context, req *types.LoginReq) (*types.LoginResp, error) {
            return user.NewLoginLogic(ctx, svcCtx).Login(req)
        })
    }
}
```

`Bind*` 连 "new logic" 也接上，用方法表达式指业务方法：

```go
func LoginHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
    return xhttp.BindJSON(svcCtx, user.NewLoginLogic, (*user.LoginLogic).Login)
}
```

`template/api/handler.tpl` 生成的就是后者，新接口只有 1 行、没有重复骨架。

行为统一在 `Handle*` 里，`Bind*` 只是它的薄包装：

- 解析失败 → `10001 / 400`，框架的 field/type 文案不外露。
- 回调返回 `*xerr.Error` → 按它的 code 与 HTTP 状态。
- 回调返回普通 error → `50000 / 500`，底层文案不外露。
- 成功 → `xresp.Ok`；无响应体 → `xresp.OkEmpty`（不带 `data`）。

> 用 `Bind*` 时业务方法必须是**指针接收者**（goctl 默认如此），否则方法表达式类型对不上，编译期就会报出来。

## RequestID

```go
server.Use(xhttp.RequestId())   // 透传 X-Request-Id，没有就生成 32 位 hex
```

写入两处：context（`xctx.RequestId`）和响应头（`xresp.HeaderRequestId`）。`NewID()` 单独可用，纯 hex、不依赖雪花。

## 访问日志

```go
server.Use(xhttp.AccessLog(
    xhttp.SkipPaths("/health", "/metrics"),
    xhttp.WithSlowThreshold(500*time.Millisecond),
))
```

输出一行：`GET /api/v1/user/info 200 12ms ip=1.2.3.4`。
分级：5xx → `Errorf`，超过 `WithSlowThreshold` → `Slowf`，其余 `Infof`。
已实现 `http.Flusher`，SSE 不会被 statusWriter 吞掉。

## JWTAuth

```go
jwtManager := xjwt.NewManager(xjwt.Config{Secret: c.JwtAuth.Secret, Expire: c.JwtAuth.Expire})
server.AddRoutes(
    rest.WithMiddlewares(
        []rest.Middleware{xhttp.JWTAuth(jwtManager, func(ctx context.Context, claims *xjwt.Claims) {
            // 校验通过后的副作用：审计、埋点、打日志
        })},
        protected...,
    ),
    rest.WithPrefix("/api/v1"),
)
```

- 解析失败 → `xresp.Fail(w, r, err)`，xjwt 已把错误包成 `xerr.ErrUnauthorized`（401 / 20001）。
- `claimsDo` 是**旁路回调**，它拿到的 ctx 不会传给下一个 handler。想把用户信息带到 logic，
  自己在 `claimsDo` 里做业务侧缓存，或在 logic 里用 `xhttp` 之外的方式解析一次；不要期待"写进 ctx 就自动生效"。

## CORS

```go
server := rest.MustNewServer(c.RestConf,
    xhttp.CorsOption([]string{"https://a.com"}, true, []string{"X-Request-Id"}),
)
```

**必须是 `RunOption`，不能写成 `server.Use`。** go-zero 的 CORS 在路由之前处理 `OPTIONS` 预检，
挂在路由内部的中间件拦不到预检请求，浏览器会直接报跨域失败。

`origins` 传 `"*"` 时不能再 `allowCredentials: true`（浏览器规范禁止）；要带 cookie 就写具体域名。

## 测试

```bash
cd pkg/xhttp && go test -cover ./...
```

覆盖：`RequestId` 透传/生成、`NewID` 唯一性、四个 `Handle*` 的成功/解析失败/业务错误/未包装错误/空返回体、
四个 `Bind*` 的泛型推导与调用、`JWTAuth` 放行/无 token/签名错误。
